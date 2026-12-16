package stemsd

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

// segmentLog writes one line per realtime segment request: its running number, the
// caller, the answer and how long it took. A deck sends one request per segment it wants
// ahead of the playhead, so the lines are the measure of what Instant Stems asks of this
// computer. Renders (/v1/engine) already log from the worker and pass through untouched.
type segmentLog struct {
	next http.Handler
	out  io.Writer
	n    atomic.Uint64
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytes += int64(n)
	return n, err
}

// Unwrap keeps http.ResponseController working on the wrapped writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (l *segmentLog) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/stems/segment" {
		l.next.ServeHTTP(w, r)
		return
	}
	n, start, sw := l.n.Add(1), time.Now(), &statusWriter{ResponseWriter: w}
	l.next.ServeHTTP(sw, r)
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	fmt.Fprintf(l.out, "%s segment: n=%d from=%s status=%d bytes=%d ms=%d\n",
		time.Now().Format(time.RFC3339), n, host, sw.status, sw.bytes, time.Since(start).Milliseconds())
}
