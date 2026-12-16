package webui

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/offsetengine"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

// Memory cues are the cues of a rekordbox/Pioneer export that have no hot cue
// pad (ANLZ PCOB/PCO2 entries with hot cue number 0). The import keeps only the
// earliest one, as Engine's main CUE (pkg/enginedb encodePerformance); the others
// stay in the ANLZ files on the drive. This endpoint reads them from there for
// the deck's overview waveform. It never writes, and it never opens m.db.

const (
	memoryCueTimeout = 3 * time.Second
	memoryCueLimit   = 64 // rekordbox itself stores 10 per track
)

// MemoryCue is one memory cue on Engine's timeline of the track, in milliseconds.
type MemoryCue struct {
	TimeMS float64 `json:"timeMs"`
	EndMS  float64 `json:"endMs,omitempty"` // a memory loop's end
	Loop   bool    `json:"loop,omitempty"`
	Name   string  `json:"name,omitempty"`
	Color  string  `json:"color,omitempty"` // #rrggbb, when the export gives the cue one
}

type memoryCuesResponse struct {
	Cues []MemoryCue `json:"cues"` // ordered by time; never null

	// Source is how the track's ANLZ files were found: "bridge" (the rb-bridge
	// snapshot beside m.db) or "export" (PIONEER/rekordbox/export.pdb by file path).
	Source string `json:"source,omitempty"`
}

// handleMemoryCues answers GET /v1/enginex/memory-cues?path=<the deck's track>.
// path is Engine's TrackNetworkPath ("net://<uuid>/<volume>/<path>") or the file's
// path under the media root. A track without memory cues is the normal case, so
// every miss (no export, unknown track, unreadable ANLZ) is an empty list.
func (s *Server) handleMemoryCues(w http.ResponseWriter, r *http.Request) {
	res := memoryCuesResponse{Cues: []MemoryCue{}}
	ctx, cancel := context.WithTimeout(r.Context(), memoryCueTimeout)
	defer cancel()
	if mount, rel, ok := s.memoryCueTrack(r.URL.Query().Get("path")); ok {
		if cues, source := memoryCuesAt(ctx, mount, rel); len(cues) > 0 {
			res.Cues, res.Source = cues, source
		}
	}
	respond(w, res)
}

// memoryCueTrack maps the request's path to a drive under the media root and
// the track's path on that drive. Nothing outside the media root is accepted.
func (s *Server) memoryCueTrack(raw string) (mount, rel string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 4096 || strings.ContainsRune(raw, 0) {
		return "", "", false
	}
	mediaRoot := s.onDemandMediaRoot()
	f := raw
	if strings.HasPrefix(raw, "net://") {
		dataRoot := ""
		if s.shadow != nil {
			dataRoot = s.shadow.dataRoot
		}
		f = resolveNetPathFile(raw, dataRoot, mediaRoot, false)
		// Engine gives both plain and URL-escaped names (resolvePeerNetAudioFile).
		if f == "" {
			if plain, err := url.PathUnescape(raw); err == nil && plain != raw && !strings.ContainsRune(plain, 0) {
				f = resolveNetPathFile(plain, dataRoot, mediaRoot, false)
			}
		}
	}
	if f == "" || !filepath.IsAbs(f) {
		return "", "", false
	}
	inside, err := filepath.Rel(mediaRoot, filepath.Clean(f))
	if err != nil || !filepath.IsLocal(inside) {
		return "", "", false
	}
	volume, rest, found := strings.Cut(inside, string(filepath.Separator))
	if !found || volume == "" || rest == "" {
		return "", "", false
	}
	return filepath.Join(mediaRoot, volume), filepath.ToSlash(rest), true
}

// memoryCuesAt reads the memory cues of the track at rel on the drive mounted at
// mount. The ANLZ files are found as bridgeDisplayWave finds them, through the
// bridge's snapshot, and else through the Pioneer export's own track table: on a
// drive that holds an Engine export and a Pioneer export of the same audio, the
// bridge leaves the library alone and has no snapshot.
func memoryCuesAt(ctx context.Context, mount, rel string) ([]MemoryCue, string) {
	res, err := compat.NewResolver(mount)
	if err != nil {
		return nil, ""
	}
	root, err := os.OpenRoot(mount)
	if err != nil {
		return nil, ""
	}
	defer root.Close()

	source := "bridge"
	files, exportRate := bridgeCueFiles(mount, rel)
	a := readCueAnalysis(ctx, root, res, files)
	if a == nil {
		source = "export"
		files, exportRate = exportCueFiles(ctx, root, res, rel)
		a = readCueAnalysis(ctx, root, res, files)
	}
	if a == nil {
		return nil, ""
	}
	shiftMS := 0.0
	if audio, err := res.ResolveContext(ctx, rel); err == nil {
		shiftMS = memoryCueShiftMS(res.FullPath(audio), exportRate)
	}
	return memoryCuesOf(a, shiftMS), source
}

// cueAnalysisFiles are the ANLZ files that hold cues, beside the export's .DAT:
// the .DAT has the old list (PCOB), the .EXT the one with names and colors (PCO2).
func cueAnalysisFiles(analysisPath string) []string {
	ap := strings.TrimLeft(strings.ReplaceAll(analysisPath, "\\", "/"), "/")
	if ap == "" {
		return nil
	}
	base := strings.TrimSuffix(ap, path.Ext(ap))
	return []string{base + ".DAT", base + ".EXT"}
}

// bridgeCueFiles is bridgeDisplayWave's lookup, for the files that hold cues.
func bridgeCueFiles(mount, rel string) (files []string, exportRate int) {
	snap := bridgeSnapshot(filepath.Join(mount, "Engine Library", "Database2"))
	if snap == nil {
		return nil, 0
	}
	t, ok := snap.TrackAt(rel)
	if !ok || t == nil {
		return nil, 0
	}
	for _, ext := range []string{".DAT", ".EXT"} {
		for _, f := range t.Built.ANLZ {
			if strings.EqualFold(path.Ext(f.Rel), ext) {
				files = append(files, f.Rel)
			}
		}
	}
	if len(files) == 0 {
		files = cueAnalysisFiles(t.AnalysisPath)
	}
	return files, t.SampleRate
}

type memoryCueReaderAt struct {
	ctx context.Context
	r   io.ReaderAt
}

func (c memoryCueReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.ReadAt(p, off)
}

// exportCueFiles finds the track in PIONEER/rekordbox/export.pdb by its file
// path (rbstate.FoldPath, the equivalence the bridge matches paths by). Only
// the Track table is read.
func exportCueFiles(ctx context.Context, root *os.Root, res *compat.Resolver, rel string) (files []string, exportRate int) {
	pdb, err := res.ResolveContext(ctx, "PIONEER/rekordbox/export.pdb")
	if err != nil {
		return nil, 0
	}
	f, err := root.Open(filepath.FromSlash(pdb))
	if err != nil {
		return nil, 0
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return nil, 0
	}
	key := rbstate.FoldPath(rel)
	t, ok, err := rekordbox.FindPDBTrack(memoryCueReaderAt{ctx, f}, st.Size(), func(_ uint32, trackPath string) bool {
		return rbstate.FoldPath(trackPath) == key
	})
	if err != nil || !ok {
		return nil, 0
	}
	return cueAnalysisFiles(t.AnalysisPath), t.SampleRate
}

// readCueAnalysis parses the cue sections of files with pkg/rekordbox, leaving
// the waveforms on the drive unread. nil when none of the files could be read.
func readCueAnalysis(ctx context.Context, root *os.Root, res *compat.Resolver, files []string) *rekordbox.Analysis {
	var merged *rekordbox.Analysis
	for _, rel := range files {
		resolved, err := res.ResolveContext(ctx, rel)
		if err != nil {
			continue
		}
		f, err := root.Open(filepath.FromSlash(resolved))
		if err != nil {
			continue
		}
		var a *rekordbox.Analysis
		if st, serr := f.Stat(); serr == nil && st.Mode().IsRegular() {
			a, _, err = rekordbox.ReadAnalysisFile(f, func(string) bool { return true })
		}
		f.Close()
		if err != nil || a == nil {
			continue
		}
		if merged == nil {
			merged = a
		} else {
			merged.Merge(a) // the .EXT's extended cue replaces the .DAT's
		}
	}
	return merged
}

// memoryCueShiftMS is how much earlier Engine's decoder places a rekordbox
// position in this file. It is the import's own correction: the header facts of
// compat.AudioHeader given to offsetengine.RekordboxOffset, in samples, which
// pkg/enginedb subtracts from every cue it writes (trackbuild.go sets
// StartOffsetSamples, encodePerformance applies it). It is not zero for MP3
// (encoder delay, tag frame) and AAC (priming); 0 when the header cannot be read.
func memoryCueShiftMS(audio string, exportRate int) float64 {
	info, err := compat.AudioHeader(audio)
	if err != nil || info.SampleRate <= 0 {
		return 0
	}
	rate := info.SampleRate
	if info.Format == "aac" && exportRate > 0 && exportRate != rate {
		// Implicit SBR: the header has the core rate, the offset counts decoded samples.
		rate = exportRate
	}
	return float64(offsetengine.RekordboxOffset(info)) * 1000 / float64(rate)
}

// memoryCuesOf filters a's cues down to the memory cues, shifted to Engine's
// timeline and ordered by time: the order a previous/next control steps through.
func memoryCuesOf(a *rekordbox.Analysis, shiftMS float64) []MemoryCue {
	out := []MemoryCue{}
	for _, c := range a.Cues {
		if c.HotCue != 0 {
			continue
		}
		m := MemoryCue{TimeMS: max(0, float64(c.TimeMS)-shiftMS), Name: c.Name}
		if c.Loop {
			if c.EndMS <= c.TimeMS {
				continue
			}
			m.Loop, m.EndMS = true, m.TimeMS+float64(c.EndMS-c.TimeMS)
		}
		if c.Color != [4]byte{} || (c.ColorID >= 1 && c.ColorID <= 8) {
			rgb := enginedb.CueColor(c)
			m.Color = fmt.Sprintf("#%02x%02x%02x", rgb[1], rgb[2], rgb[3])
		}
		out = append(out, m)
	}
	slices.SortStableFunc(out, func(x, y MemoryCue) int { return cmp.Compare(x.TimeMS, y.TimeMS) })
	if len(out) > memoryCueLimit {
		out = out[:memoryCueLimit]
	}
	return out
}
