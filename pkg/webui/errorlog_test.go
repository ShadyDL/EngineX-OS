package webui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestErrorLogKeepsWarningsAndErrorsOnly(t *testing.T) {
	l := newErrorLog()
	fmt.Fprintln(l, `2026/12/16 20:01:02 stream-sync: load track=7 provider=spotify step=stream result=ready elapsed=1s canceled=false mime=audio/flac`)
	fmt.Fprintln(l, `2026/12/16 20:01:03 stream-sync: load track=8 provider=spotify step=stream result=failed elapsed=2s canceled=false error_type=*fmt.wrapError cause="beatport: login expired: provider: HTTP 401"`)
	fmt.Fprintln(l, `2026/12/16 20:01:04 stems: live stems segment retry 3 of deck 1`)
	fmt.Fprintln(l, `2026/12/16 20:01:05 rb-bridge: converted 12 playlists`)
	got := l.since(0, "")
	if len(got) != 2 {
		t.Fatalf("want the failure and the retry, got %+v", got)
	}
	if got[0].Level != "error" || got[0].Component != "spotify" || !strings.Contains(got[0].Message, "HTTP 401") || strings.HasPrefix(got[0].Message, "2026/") {
		t.Errorf("failed load: %+v", got[0])
	}
	if got[1].Level != "warning" || got[1].Component != "stems" {
		t.Errorf("retry: %+v", got[1])
	}
	if only := l.since(0, "error"); len(only) != 1 || only[0].Seq != got[0].Seq {
		t.Errorf("level=error: %+v", only)
	}
	if later := l.since(got[0].Seq, ""); len(later) != 1 || later[0].Seq != got[1].Seq {
		t.Errorf("since: %+v", later)
	}
}

// Nothing that can sign a request may reach the ring, the file or the page.
func TestErrorLogMasksCredentials(t *testing.T) {
	secrets := []string{"s3cr3t-token-value", "sid=abcdef0123456789", "hunter2", "owner@example.com", "eyJhbGciOi.payload.sig"}
	causes := []error{
		errors.New(`beatport: stream refused: HTTP 403 https://cdn.example.com/a/b.m3u8?token=s3cr3t-token-value&expires=1`),
		errors.New(`tidal: HTTP 401 Authorization: Bearer eyJhbGciOi.payload.sig`),
		errors.New(`deezer: Cookie: sid=abcdef0123456789 rejected`),
		errors.New(`netease: login failed for owner@example.com`),
		errors.New(`soundcloud: password=hunter2 refused`),
	}
	dir := t.TempDir()
	l := newErrorLog()
	l.open(dir)
	for _, err := range causes {
		cause := logCause(err)
		for _, s := range secrets {
			if strings.Contains(cause, s) {
				t.Errorf("logCause leaks %q: %s", s, cause)
			}
		}
		// A caller that forgets logCause is still masked when the line is stored.
		fmt.Fprintf(l, "2026/12/16 20:00:00 stream-sync: spotify track=1 source=x step=match result=failed cause=%q\n", err.Error())
	}
	if got := logCause(errors.New("beatport: stream refused: HTTP 403 https://cdn.example.com/a/b.m3u8?token=s3cr3t-token-value")); !strings.Contains(got, "REDACTED") {
		t.Errorf("a URL with a key must be visibly masked: %s", got)
	}
	if got := logCause(errors.New("beatport: login expired: provider: HTTP 401")); got != "beatport: login expired: provider: HTTP 401" {
		t.Errorf("a plain cause must stay readable: %s", got)
	}
	file, err := os.ReadFile(filepath.Join(dir, errorLogFileName))
	if err != nil {
		t.Fatal(err)
	}
	page, _ := json.Marshal(l.since(0, ""))
	if len(l.since(0, "")) != len(causes) {
		t.Fatalf("every failure must be kept, masked: %s", page)
	}
	for _, s := range secrets {
		if strings.Contains(string(file), s) || strings.Contains(string(page), s) {
			t.Errorf("%q reached the error log:\nfile: %s\npage: %s", s, file, page)
		}
	}
}

func TestErrorLogSurvivesRestartWithinSizeLimit(t *testing.T) {
	dir := t.TempDir()
	l := newErrorLog()
	clock := time.Unix(1_800_000_000, 0)
	l.now = func() time.Time { clock = clock.Add(time.Minute); return clock } // never rate limited
	l.open(dir)
	line := "stream-sync: Beatport file of track %d unusable: " + strings.Repeat("x", 200) + "\n"
	for i := 0; i < 3000; i++ { // far more than both generations hold
		fmt.Fprintf(l, line, i)
	}
	var total int64
	for _, name := range []string{errorLogFileName, errorLogFileName + ".1"} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if st.Size() > errorLogFileMax {
			t.Errorf("%s is %d bytes, limit %d", name, st.Size(), errorLogFileMax)
		}
		if st.Mode().Perm() != 0o600 {
			t.Errorf("%s mode %v", name, st.Mode().Perm())
		}
		total += st.Size()
	}
	if names, _ := os.ReadDir(dir); len(names) != 2 || total > 2*errorLogFileMax {
		t.Fatalf("%d files, %d bytes", len(names), total)
	}

	next := newErrorLog() // the deck restarted
	next.open(dir)
	got := next.since(0, "")
	if len(got) != errorLogRing {
		t.Fatalf("read back %d entries", len(got))
	}
	last := got[len(got)-1]
	if !last.Previous || !strings.Contains(last.Message, "track 2999 unusable") {
		t.Errorf("newest entry of the previous boot: %+v", last)
	}
	fmt.Fprintln(next, "stems: render failed: no space left on device")
	got = next.since(last.Seq, "")
	if len(got) != 1 || got[0].Previous || got[0].Component != "stems" {
		t.Errorf("first entry of this boot: %+v", got)
	}
	suite := suiteErrors
	suiteErrors = next
	defer func() { suiteErrors = suite }()
	text := string(previousErrorsText("", 4<<10))
	if !strings.Contains(text, "before this boot") || !strings.Contains(text, "unusable") || strings.Contains(text, "no space left") || len(text) > 4<<10+100 {
		t.Errorf("download section (%d bytes): %.300s", len(text), text)
	}
}

func TestErrorLogRateLimit(t *testing.T) {
	l := newErrorLog()
	clock := time.Unix(1_800_000_000, 0)
	l.now = func() time.Time { return clock }
	l.open(t.TempDir())
	for i := 0; i < 10*errorLogBurst; i++ {
		fmt.Fprintf(l, "prolink: send failed %d\n", i)
	}
	if n := len(l.since(0, "")); n != errorLogBurst {
		t.Fatalf("a loop wrote %d entries, burst is %d", n, errorLogBurst)
	}
	clock = clock.Add(time.Minute)
	fmt.Fprintln(l, "prolink: send failed again")
	got := l.since(0, "")
	if n := len(got); n != errorLogBurst+2 || !strings.Contains(got[n-2].Message, "messages dropped") || !strings.Contains(got[n-1].Message, "again") {
		t.Fatalf("after the pause: %d entries, tail %+v", n, got[max(0, n-2):])
	}
	if st, err := os.Stat(l.path); err != nil || st.Size() > 64<<10 {
		t.Fatalf("file after a loop: %v %v", st, err)
	}
}

func TestRecentErrorsRouteNeedsConsoleLogin(t *testing.T) {
	suite := suiteErrors
	suiteErrors = newErrorLog()
	defer func() { suiteErrors = suite }()
	fmt.Fprintln(suiteErrors, "stream-sync: load track=3 provider=spotify step=stream result=failed cause=\"beatport: not connected\"")
	fmt.Fprintln(suiteErrors, "stream-sync: pairing refused, code console-code shown on the deck")

	// A journalctl on PATH proves the panel never starts one.
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	if err := os.WriteFile(filepath.Join(dir, "journalctl"), []byte("#!/bin/sh\n: > '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	s := New(Config{AccessToken: "console-code", UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	defer s.Close()
	get := func(target, code string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", target, nil)
		if code != "" {
			req.Header.Set("Authorization", "Bearer "+code)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		return w
	}
	for _, code := range []string{"", "wrong"} {
		if w := get("/api/logs?recent=1", code); w.Code != http.StatusUnauthorized || strings.Contains(w.Body.String(), "beatport") {
			t.Fatalf("code %q: %d %s", code, w.Code, w.Body.String())
		}
	}
	w := get("/api/logs?recent=1", "console-code")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("%d %v %s", w.Code, w.Header(), w.Body.String())
	}
	var out struct {
		Entries []ErrorLogEntry `json:"entries"`
		Now     string          `json:"now"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Entries) != 2 || out.Entries[0].Component != "spotify" || !strings.Contains(out.Entries[0].Message, "beatport: not connected") || out.Now == "" {
		t.Fatalf("%s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), "console-code") {
		t.Fatalf("the console code is in the answer: %s", w.Body.String())
	}
	w = get(fmt.Sprintf("/api/logs?recent=1&since=%d", out.Entries[1].Seq), "console-code")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) == "" || strings.Contains(w.Body.String(), `"seq"`) {
		t.Fatalf("since the last entry: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("the panel route ran journalctl")
	}
}
