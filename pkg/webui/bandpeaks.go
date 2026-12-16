package webui

import (
	"context"
	"database/sql"
	"encoding/binary"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
)

const (
	bandPeaksVersion = 1
	bandPeaksMaxBins = 1024
	bandPeaksTimeout = 2 * time.Second
	// Engine writes at most 16384 bins of three bytes after a 24-byte head.
	bandPeaksMaxRaw = 24 + (16384+1)*3
)

// bandPeaksResponse is a track's overview as three bands of peaks: what the deck's own
// waveform layer draws from. Each list has Bins values of 0..255; no data is Bins 0.
type bandPeaksResponse struct {
	Version int    `json:"version"`
	Bins    int    `json:"bins"`
	Low     []int  `json:"low"`
	Mid     []int  `json:"mid"`
	High    []int  `json:"high"`
	Source  string `json:"source,omitempty"`
}

// handleBandPeaks answers GET /v1/enginex/band-peaks?path=<file of the loaded track>.
// The peaks are the ones Engine's analysis stored in the drive's own library
// (PerformanceData.overviewWaveFormData), read-only. A track without them, or a path
// outside the media root, gives an empty answer and never an error: the layer then
// leaves Engine's overview as it is.
func (s *Server) handleBandPeaks(w http.ResponseWriter, r *http.Request) {
	res := bandPeaksResponse{Version: bandPeaksVersion, Low: []int{}, Mid: []int{}, High: []int{}}
	ctx, cancel := context.WithTimeout(r.Context(), bandPeaksTimeout)
	defer cancel()
	if mount, rel, ok := s.memoryCueTrack(r.URL.Query().Get("path")); ok {
		if raw := engineOverviewAt(ctx, mount, rel); raw != nil {
			if low, mid, high := bandPeaksOf(raw, bandPeaksMaxBins); len(low) > 0 {
				res.Bins, res.Source = len(low), "engine"
				res.Low, res.Mid, res.High = bandInts(low), bandInts(mid), bandInts(high)
			}
		}
	}
	respond(w, res)
}

func bandInts(b []byte) []int {
	out := make([]int, len(b))
	for i, v := range b {
		out[i] = int(v)
	}
	return out
}

// engineOverviewAt is the unpacked overviewWaveFormData of the track at rel on the drive
// mounted at mount, from that drive's Engine library. nil when there is none.
func engineOverviewAt(ctx context.Context, mount, rel string) []byte {
	mdb := filepath.Join(mount, "Engine Library", "Database2", "m.db")
	if st, err := os.Stat(mdb); err != nil || !st.Mode().IsRegular() {
		return nil
	}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: mdb}).String()+"?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(500)")
	if err != nil {
		return nil
	}
	defer db.Close()
	// Track.path is relative to the Engine Library folder.
	var blob []byte
	if db.QueryRowContext(ctx, `SELECT substr(p.overviewWaveFormData,1,8388609) FROM Track t JOIN PerformanceData p ON p.trackId=t.id
		WHERE t.path=? AND length(p.overviewWaveFormData)>4 ORDER BY t.id DESC LIMIT 1`, "../"+filepath.ToSlash(rel)).Scan(&blob) != nil {
		return nil
	}
	raw, err := enginedb.QUncompress(blob, bandPeaksMaxRaw)
	if err != nil {
		return nil
	}
	return raw
}

// bandPeaksOf turns Engine's overview (a 24-byte head carrying the bin count twice, then
// low, mid and high per bin, then the three maxima) into at most maxBins peaks per band,
// each the largest value of the bins it covers.
func bandPeaksOf(raw []byte, maxBins int) (low, mid, high []byte) {
	if len(raw) < 27 || maxBins < 1 {
		return nil, nil, nil
	}
	n := binary.BigEndian.Uint64(raw[8:])
	if n == 0 || n > 16384 || binary.BigEndian.Uint64(raw) != n || uint64(len(raw)) != 24+(n+1)*3 {
		return nil, nil, nil
	}
	bins := min(int(n), maxBins)
	out := [3][]byte{make([]byte, bins), make([]byte, bins), make([]byte, bins)}
	for i := range int(n) {
		b := i * bins / int(n)
		for c := range 3 {
			out[c][b] = max(out[c][b], raw[24+i*3+c])
		}
	}
	return out[0], out[1], out[2]
}
