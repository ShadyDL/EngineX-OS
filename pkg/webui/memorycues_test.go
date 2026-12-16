package webui

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testfixture"
	"github.com/Cd1s/EngineX-OS/pkg/bridge"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

const memoryCueANLZ = "PIONEER/USBANLZ/P001/ANLZ0000"

// memoryCueStick is a drive under a fresh media root holding the Pioneer export of
// testfixture.LargeExport: MP3 files under Contents/<artist>/<album>/, all sharing one
// ANLZ with hot cues, a memory cue at 250 ms and a memory loop from 750 to 1000 ms.
func memoryCueStick(t *testing.T) (s *Server, stick string) {
	t.Helper()
	mediaRoot := t.TempDir()
	stick = filepath.Join(mediaRoot, "STICK")
	testfixture.LargeExport(t, stick, 3)
	s = New(Config{AccessToken: "test-token", MediaRoot: mediaRoot, UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	t.Cleanup(s.Close)
	return s, stick
}

// memoryCueList is n PCP2 entries as a PCO2 section: kind 0 is the memory list, 1 the hot cues.
func memoryCueList(kind uint32, entries ...[]byte) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b, kind)
	binary.BigEndian.PutUint16(b[4:], uint16(len(entries)))
	for _, e := range entries {
		b = append(b, e...)
	}
	return testfixture.Section("PCO2", 20, b)
}

// memoryCueOnlyEXT leaves the track with nothing but the given .EXT sections.
func memoryCueOnlyEXT(t *testing.T, stick string, sections ...[]byte) {
	t.Helper()
	if err := os.Remove(filepath.Join(stick, filepath.FromSlash(memoryCueANLZ+".DAT"))); err != nil {
		t.Fatal(err)
	}
	testfixture.Write(t, stick, memoryCueANLZ+".EXT", testfixture.PMAI(sections...))
}

func memoryCueGet(t *testing.T, s *Server, trackPath string) memoryCuesResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/enginex/memory-cues?path="+url.QueryEscape(trackPath), nil)
	req.RemoteAddr = "127.0.0.1:41234"
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("path %q: status %d %s", trackPath, rec.Code, rec.Body.String())
	}
	// The deck's QML reads cues.length: the list is [] and never null.
	if !strings.Contains(rec.Body.String(), `"cues":[`) {
		t.Fatalf("path %q: cues is not a JSON list: %s", trackPath, rec.Body.String())
	}
	var res memoryCuesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("path %q: %v in %s", trackPath, err, rec.Body.String())
	}
	return res
}

func memoryCueNear(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestMemoryCuesFromPioneerExportByFilePath(t *testing.T) {
	s, stick := memoryCueStick(t)
	rel := testfixture.LargeTrackPath(2)
	file := filepath.Join(stick, filepath.FromSlash(rel))
	// The import's own rekordbox-to-Engine correction for this MP3 (LAME tag and delay).
	shift := memoryCueShiftMS(file, 44100)
	if shift < 0 || shift >= 250 {
		t.Fatalf("fixture MP3 shift = %v ms, want a correction below the first cue", shift)
	}
	t.Logf("rekordbox-to-Engine shift of the fixture MP3: %v ms", shift)

	res := memoryCueGet(t, s, file)
	if res.Source != "export" || len(res.Cues) != 2 {
		t.Fatalf("source %q, cues %+v: want the export's two memory cues", res.Source, res.Cues)
	}
	cue, loop := res.Cues[0], res.Cues[1]
	if !memoryCueNear(cue.TimeMS, 250-shift) || cue.Loop || cue.EndMS != 0 || cue.Name != "Mémoire" || cue.Color != "#37424d" {
		t.Fatalf("memory cue = %+v, want 250 ms less %v, named and colored as in the .EXT", cue, shift)
	}
	if !memoryCueNear(loop.TimeMS, 750-shift) || !loop.Loop || !memoryCueNear(loop.EndMS, 1000-shift) || loop.Name != "Memory Loop" || loop.Color != "#090807" {
		t.Fatalf("memory loop = %+v, want 750 to 1000 ms less %v", loop, shift)
	}

	// Engine's TrackNetworkPath of the same file, and the path in another case (FAT).
	for _, other := range []string{
		"net://0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0/STICK/" + rel,
		filepath.Join(stick, filepath.FromSlash(strings.ToUpper(rel))),
	} {
		if got := memoryCueGet(t, s, other); !reflect.DeepEqual(got, res) {
			t.Fatalf("path %q: %+v, want %+v", other, got, res)
		}
	}
}

func TestMemoryCuesAreOrderedByTime(t *testing.T) {
	s, stick := memoryCueStick(t)
	none := [3]byte{}
	memoryCueOnlyEXT(t, stick,
		memoryCueList(1, testfixture.CueExtended(1, 15000, 0, "A", none)),
		memoryCueList(0,
			testfixture.CueExtended(0, 30000, 0, "", none),
			testfixture.CueExtended(0, 10000, 0, "", none),
			testfixture.CueExtended(0, 20000, 24000, "", none)))
	file := filepath.Join(stick, filepath.FromSlash(testfixture.LargeTrackPath(1)))
	shift := memoryCueShiftMS(file, 44100)

	res := memoryCueGet(t, s, file)
	if len(res.Cues) != 3 {
		t.Fatalf("cues %+v: want the three memory cues and not the hot cue", res.Cues)
	}
	for i, want := range []float64{10000, 20000, 30000} {
		if !memoryCueNear(res.Cues[i].TimeMS, want-shift) {
			t.Fatalf("cue %d at %v ms, want %v: %+v", i, res.Cues[i].TimeMS, want-shift, res.Cues)
		}
	}
	if mid := res.Cues[1]; !mid.Loop || !memoryCueNear(mid.EndMS-mid.TimeMS, 4000) {
		t.Fatalf("memory loop = %+v, want an end 4000 ms after its start", mid)
	}
	if res.Cues[0].Loop || res.Cues[0].EndMS != 0 || res.Cues[2].Loop || res.Cues[2].EndMS != 0 {
		t.Fatalf("plain memory cues carry a loop end: %+v", res.Cues)
	}
}

func TestMemoryCuesHotCuesOnlyIsEmpty(t *testing.T) {
	s, stick := memoryCueStick(t)
	memoryCueOnlyEXT(t, stick, memoryCueList(1,
		testfixture.CueExtended(1, 1000, 0, "A", [3]byte{1, 2, 3}),
		testfixture.CueExtended(3, 5000, 9000, "C loop", [3]byte{4, 5, 6})))
	res := memoryCueGet(t, s, filepath.Join(stick, filepath.FromSlash(testfixture.LargeTrackPath(1))))
	if len(res.Cues) != 0 || res.Source != "" {
		t.Fatalf("a track with only hot cues gave %+v", res)
	}
}

func TestMemoryCuesUnknownPathIsEmpty(t *testing.T) {
	s, stick := memoryCueStick(t)
	mediaRoot := filepath.Dir(stick)
	if err := os.MkdirAll(filepath.Join(mediaRoot, "PLAIN", "Music"), 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "STICK")
	testfixture.LargeExport(t, outside, 1)
	for _, p := range []string{
		"",
		// Not in the export.
		filepath.Join(stick, "Contents", "Nobody", "Nothing", "missing.mp3"),
		// A drive without an export, and no such drive.
		filepath.Join(mediaRoot, "PLAIN", "Music", "song.mp3"),
		filepath.Join(mediaRoot, "GONE", "song.mp3"),
		// An export outside the media root, by its path and by traversal.
		filepath.Join(outside, filepath.FromSlash(testfixture.LargeTrackPath(1))),
		stick + "/../../" + filepath.Base(filepath.Dir(outside)) + "/STICK/" + testfixture.LargeTrackPath(1),
		// No drive or no file, and a path that is not absolute.
		mediaRoot,
		stick,
		"Contents/relative.mp3",
		// Network paths: traversal, the internal drive, another scheme.
		"net://0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0/STICK/../../etc/passwd",
		"net://0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0/(Unknown)/Music/internal.mp3",
		"streaming://TIDAL/Track/1",
	} {
		if res := memoryCueGet(t, s, p); len(res.Cues) != 0 {
			t.Fatalf("path %q gave %+v, want no cues", p, res)
		}
	}
}

func TestMemoryCuesAreLocalToTheDeck(t *testing.T) {
	s, stick := memoryCueStick(t)
	target := "/v1/enginex/memory-cues?path=" + url.QueryEscape(filepath.Join(stick, filepath.FromSlash(testfixture.LargeTrackPath(1))))

	lan := httptest.NewRequest(http.MethodGet, target, nil)
	lan.RemoteAddr = "192.0.2.10:41234"
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, lan)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("a LAN caller got %d %s, want 403", rec.Code, rec.Body.String())
	}

	relayed := httptest.NewRequest(http.MethodGet, target, nil)
	relayed.RemoteAddr = "127.0.0.1:41234"
	relayed.Header.Set("Cf-Connecting-Ip", "203.0.113.7")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, relayed)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("a tunnel's caller got %d %s, want 403", rec.Code, rec.Body.String())
	}

	post := httptest.NewRequest(http.MethodPost, target, nil)
	post.RemoteAddr = "127.0.0.1:41234"
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, post)
	// Another method falls to the gateway's empty page (g.emptyPage), never to the cue reader.
	if strings.Contains(rec.Body.String(), `"cues"`) {
		t.Fatalf("POST answered %d %s: the route only reads", rec.Code, rec.Body.String())
	}
}

// On a stick the bridge imported, the snapshot beside m.db names the track's ANLZ
// files (bridgeDisplayWave's lookup): the cues are found without export.pdb.
func TestMemoryCuesThroughBridgeSnapshot(t *testing.T) {
	mediaRoot := t.TempDir()
	stick := filepath.Join(mediaRoot, "STICK")
	testfixture.LargeExport(t, stick, 1)
	if _, err := bridge.ConvertAtMount(context.Background(), stick, bridge.MountOptions{}); err != nil {
		t.Fatalf("ConvertAtMount: %v", err)
	}
	snap, err := rbstate.Load(filepath.Join(stick, "Engine Library", "Database2"))
	if err != nil {
		t.Fatal(err)
	}
	var tr *rbstate.Track
	for _, cand := range snap.Tracks {
		tr = cand
		break
	}
	if tr == nil || tr.AnalysisPath == "" {
		t.Fatalf("expected a bridged track with an AnalysisPath, got %+v", tr)
	}
	s := New(Config{AccessToken: "test-token", MediaRoot: mediaRoot, UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	t.Cleanup(s.Close)
	file := filepath.Join(stick, filepath.FromSlash(tr.Rel))

	first := memoryCueGet(t, s, file)
	if first.Source != "bridge" || len(first.Cues) != 2 {
		t.Fatalf("source %q, cues %+v: want the two memory cues through the snapshot", first.Source, first.Cues)
	}
	if err := os.Remove(filepath.Join(stick, "PIONEER", "rekordbox", "export.pdb")); err != nil {
		t.Fatal(err)
	}
	if got := memoryCueGet(t, s, file); !reflect.DeepEqual(got, first) {
		t.Fatalf("without export.pdb: %+v, want %+v", got, first)
	}
}

// A memory cue carries the colour rekordbox gives it: one of its eight colour IDs, or the
// cue's own RGB. One without a colour has none (the deck draws its default), and a hot cue
// on the same time is not in the list.
func TestMemoryCueColorsAndNames(t *testing.T) {
	a := &rekordbox.Analysis{Cues: []rekordbox.Cue{
		{TimeMS: 8000, Name: "Outro", ColorID: 8},
		{TimeMS: 1000, Name: "Intro", ColorID: 1},
		{TimeMS: 2000, Name: "Up", ColorID: 2},
		{TimeMS: 3000, Name: "Down", ColorID: 7},
		{TimeMS: 4000, Name: "Chorus", ColorID: 5},
		{TimeMS: 5000, Name: "Plain"},
		{TimeMS: 6000, Name: "Own", Color: [4]byte{255, 0x12, 0x34, 0x56}, ColorID: 2},
		{TimeMS: 7000, Name: "Out of range", ColorID: 9},
		{TimeMS: 1000, Name: "Hot A", HotCue: 1, ColorID: 3},
	}}
	got := memoryCuesOf(a, 0)
	want := []MemoryCue{
		{TimeMS: 1000, Name: "Intro", Color: "#ff007f"},
		{TimeMS: 2000, Name: "Up", Color: "#ff0000"},
		{TimeMS: 3000, Name: "Down", Color: "#0000ff"},
		{TimeMS: 4000, Name: "Chorus", Color: "#00ff00"},
		{TimeMS: 5000, Name: "Plain"},
		{TimeMS: 6000, Name: "Own", Color: "#123456"},
		{TimeMS: 7000, Name: "Out of range"},
		{TimeMS: 8000, Name: "Outro", Color: "#7f00ff"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("memory cues:\n got %+v\nwant %+v", got, want)
	}
}
