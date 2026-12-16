package stemsd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestSegmentLogCountsOnlySegmentRequests(t *testing.T) {
	var out bytes.Buffer
	var controller bool
	h := &segmentLog{out: &out, next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/stems/segment" {
			controller = http.NewResponseController(w).Flush() == nil
			if r.Header.Get("X-Fail") != "" {
				http.Error(w, "busy", http.StatusServiceUnavailable)
				return
			}
			w.Write([]byte("12345"))
			return
		}
		w.Write([]byte("ok"))
	})}
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/healthz", nil),
		httptest.NewRequest(http.MethodPost, "/v1/engine", nil),
		httptest.NewRequest(http.MethodGet, "/v1/stems/segment", nil),
		httptest.NewRequest(http.MethodPost, "/v1/stems/segment?token=secret", nil),
		func() *http.Request {
			r := httptest.NewRequest(http.MethodPost, "/v1/stems/segment", nil)
			r.Header.Set("X-Fail", "1")
			r.Header.Set("Authorization", "Bearer secret")
			return r
		}(),
	} {
		req.RemoteAddr = "192.168.2.21:40000"
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("want two lines, got %q", out.String())
	}
	for i, want := range []string{
		` segment: n=1 from=192\.168\.2\.21 status=200 bytes=5 ms=\d+$`,
		` segment: n=2 from=192\.168\.2\.21 status=503 bytes=5 ms=\d+$`,
	} {
		if !regexp.MustCompile(want).MatchString(lines[i]) {
			t.Errorf("line %d = %q, want %s", i, lines[i], want)
		}
	}
	if strings.Contains(out.String(), "secret") {
		t.Errorf("log carries a credential: %q", out.String())
	}
	if !controller {
		t.Error("the wrapped writer hides the response controller")
	}
}
