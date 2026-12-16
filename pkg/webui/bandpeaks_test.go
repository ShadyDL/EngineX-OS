package webui

import (
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
)

// engineOverview is overviewWaveFormData as Engine writes it: the bin count twice, the
// samples per bin, then low, mid and high per bin and the three maxima.
func engineOverview(bins ...[3]byte) []byte {
	raw := make([]byte, 24, 24+(len(bins)+1)*3)
	binary.BigEndian.PutUint64(raw, uint64(len(bins)))
	binary.BigEndian.PutUint64(raw[8:], uint64(len(bins)))
	var top [3]byte
	for _, b := range bins {
		raw = append(raw, b[:]...)
		for c := range top {
			top[c] = max(top[c], b[c])
		}
	}
	return append(raw, top[:]...)
}

// bandPeakStick is a drive under a fresh media root with an Engine library holding one
// analysed track and one track without an overview.
func bandPeakStick(t *testing.T, overview []byte) (s *Server, stick string) {
	t.Helper()
	mediaRoot := t.TempDir()
	stick = filepath.Join(mediaRoot, "STICK")
	dir := filepath.Join(stick, "Engine Library", "Database2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	blob, err := enginedb.QCompress(overview)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE Track (id INTEGER PRIMARY KEY, path TEXT)`,
		`CREATE TABLE PerformanceData (trackId INTEGER PRIMARY KEY, overviewWaveFormData BLOB)`,
		`INSERT INTO Track VALUES (1, '../Contents/A/B/one.mp3'), (2, '../Contents/A/B/two.mp3')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO PerformanceData VALUES (1, ?), (2, NULL)`, blob); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s = New(Config{AccessToken: "test-token", MediaRoot: mediaRoot, UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	t.Cleanup(s.Close)
	return s, stick
}

func bandPeaksGet(t *testing.T, s *Server, trackPath string) bandPeaksResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/enginex/band-peaks?path="+url.QueryEscape(trackPath), nil)
	req.RemoteAddr = "127.0.0.1:41234"
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("path %q: status %d %s", trackPath, rec.Code, rec.Body.String())
	}
	// The deck's QML reads the lists' length: they are [] and never null.
	for _, want := range []string{`"low":[`, `"mid":[`, `"high":[`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("path %q: no %s in %s", trackPath, want, rec.Body.String())
		}
	}
	var res bandPeaksResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("path %q: %v in %s", trackPath, err, rec.Body.String())
	}
	return res
}

func TestBandPeaksFromTheDrivesEngineLibrary(t *testing.T) {
	s, stick := bandPeakStick(t, engineOverview([3]byte{10, 20, 30}, [3]byte{200, 100, 50}, [3]byte{0, 255, 1}))
	got := bandPeaksGet(t, s, filepath.Join(stick, "Contents", "A", "B", "one.mp3"))
	want := bandPeaksResponse{Version: 1, Bins: 3, Low: []int{10, 200, 0}, Mid: []int{20, 100, 255}, High: []int{30, 50, 1}, Source: "engine"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for name, p := range map[string]string{
		"no overview":      filepath.Join(stick, "Contents", "A", "B", "two.mp3"),
		"unknown track":    filepath.Join(stick, "Contents", "A", "B", "three.mp3"),
		"outside the root": "/etc/passwd",
		"climbing out":     filepath.Join(stick, "..", "..", "etc", "passwd"),
		"empty":            "",
	} {
		if got := bandPeaksGet(t, s, p); got.Bins != 0 || len(got.Low)+len(got.Mid)+len(got.High) != 0 {
			t.Errorf("%s: got %+v, want no peaks", name, got)
		}
	}
}

func TestBandPeaksKeepTheLargestValueOfEachBin(t *testing.T) {
	bins := make([][3]byte, 4000)
	for i := range bins {
		bins[i] = [3]byte{byte(i % 7), 1, 2}
	}
	bins[3999] = [3]byte{250, 1, 9}
	low, mid, high := bandPeaksOf(engineOverview(bins...), 1024)
	if len(low) != 1024 || len(mid) != 1024 || len(high) != 1024 {
		t.Fatalf("got %d %d %d bins, want 1024 each", len(low), len(mid), len(high))
	}
	if low[0] != 3 || low[1023] != 250 || mid[500] != 1 || high[1023] != 9 {
		t.Errorf("low[0]=%d low[1023]=%d mid[500]=%d high[1023]=%d", low[0], low[1023], mid[500], high[1023])
	}
	ok := engineOverview([3]byte{1, 2, 3})
	for name, raw := range map[string][]byte{
		"short":            ok[:26],
		"counts disagree":  append(binary.BigEndian.AppendUint64(nil, 2), ok[8:]...),
		"length disagrees": ok[:len(ok)-3],
		"no bins":          engineOverview(),
	} {
		if low, _, _ := bandPeaksOf(raw, 1024); low != nil {
			t.Errorf("%s: got %d bins, want none", name, len(low))
		}
	}
}

func TestBandPeaksAreLocalToTheDeck(t *testing.T) {
	s, stick := bandPeakStick(t, engineOverview([3]byte{1, 2, 3}))
	target := "/v1/enginex/band-peaks?path=" + url.QueryEscape(filepath.Join(stick, "Contents", "A", "B", "one.mp3"))
	lan := httptest.NewRequest(http.MethodGet, target, nil)
	lan.RemoteAddr = "192.0.2.10:41234"
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, lan)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("a LAN caller got %d %s, want 403", rec.Code, rec.Body.String())
	}
}
