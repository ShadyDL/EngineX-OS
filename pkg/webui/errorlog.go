package webui

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The journal that GET /api/logs exports is volatile: it holds the current boot only.
// errorLog keeps the suite's own warnings and errors (everything it writes through the
// standard logger) in a small ring and in a size-bounded file under the state directory,
// so the cause of a failed load is still readable after the deck restarted.

const (
	errorLogRing     = 300
	errorLogFileMax  = 256 << 10 // one generation; with error-log.txt.1 at most twice this on /data
	errorLogLineMax  = 600
	errorLogFileName = "error-log.txt"
	// errorLogBurst entries may be written at once; after that one per errorLogRefill.
	// A component that fails in a loop must not wear /data or push everything else out.
	errorLogBurst  = 60
	errorLogRefill = 2 * time.Second
)

// ErrorLogEntry is one warning or error of the suite, already redacted.
type ErrorLogEntry struct {
	Seq       uint64 `json:"seq"`
	Time      string `json:"time"` // RFC 3339, UTC
	Level     string `json:"level"`
	Component string `json:"component"`
	Message   string `json:"message"`
	Previous  bool   `json:"previousBoot,omitempty"` // read back from the file at start
}

type errorLog struct {
	mu      sync.Mutex
	seq     uint64
	entries []ErrorLogEntry
	partial []byte
	path    string
	size    int64
	tokens  float64
	last    time.Time
	dropped int
	now     func() time.Time
}

func newErrorLog() *errorLog { return &errorLog{now: time.Now, tokens: errorLogBurst} }

// suiteErrors is fed by StartErrorLog; without it (tests, tools) it stays empty.
var suiteErrors = newErrorLog()

// StartErrorLog tees the standard logger into the error log and keeps it in stateDir.
// Call it once, before the services start logging.
func StartErrorLog(stateDir string) {
	suiteErrors.open(stateDir)
	log.SetOutput(io.MultiWriter(log.Writer(), suiteErrors))
}

var (
	logStamp      = regexp.MustCompile(`^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d(?:\.\d+)? `)
	logComponent  = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9 ._-]{0,30}?):\s`)
	logErrorWords = regexp.MustCompile(`(?i)\b(?:errors?|fail(?:ed|ure|s)?|panic|fatal|cannot|could not|refused|denied|timed out|timeout|unusable|not started|invalid|corrupt(?:ed)?|unavailable|unreachable|no space)\b`)
	logWarnWords  = regexp.MustCompile(`(?i)\b(?:warn(?:ing)?|retry(?:ing)?|skipp(?:ed|ing)|fallback|falling back|expired|missing|not found|disabled|keeping|dropped|slow)\b`)
	// What a line is about, when the prefix only names the process.
	logTopics = []struct{ word, component string }{
		{"live stems", "live-stems"}, {"stems", "stems"}, {"memory cue", "memory-cues"}, {"spotify", "spotify"},
		{"beatport", "beatport"}, {"tidal", "tidal"}, {"deezer", "deezer"}, {"netease", "netease"},
		{"soundcloud", "soundcloud"}, {"apple music", "applemusic"}, {"applemusic", "applemusic"},
	}
)

// classifyLog returns "" for a line that is neither a warning nor an error.
func classifyLog(line string) (level, component, message string) {
	message = strings.TrimSpace(logStamp.ReplaceAllString(line, ""))
	if message == "" {
		return "", "", ""
	}
	// A successful step is not an error because it reports canceled=false or errors=0.
	switch {
	case strings.Contains(message, "result=ready"):
		return "", "", ""
	case logErrorWords.MatchString(message):
		level = "error"
	case logWarnWords.MatchString(message):
		level = "warning"
	default:
		return "", "", ""
	}
	component = "suite"
	if m := logComponent.FindStringSubmatch(message); m != nil {
		component = strings.ToLower(m[1])
	}
	if component == "stream-sync" || component == "suite" || component == "gateway" || component == "webui" {
		lower := strings.ToLower(message)
		for _, t := range logTopics {
			if strings.Contains(lower, t.word) {
				component = t.component
				break
			}
		}
	}
	return level, component, message
}

// logCause is the text of err as it may appear in a log line: one line, bounded, and
// without credentials. redactLog hides a whole message that looks credential-related;
// the error's type is kept then, so the line still says that something failed and where.
func logCause(err error) string {
	if err == nil {
		return ""
	}
	text := strings.Join(strings.Fields(err.Error()), " ")
	if len(text) > errorLogLineMax {
		text = text[:errorLogLineMax] + "..."
	}
	return redactLog(text, "")
}

// Write takes what the standard logger writes: whole lines, usually one per call.
func (l *errorLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.partial = append(l.partial, p...)
	for {
		i := bytes.IndexByte(l.partial, '\n')
		if i < 0 {
			break
		}
		l.addLocked(string(l.partial[:i]))
		l.partial = l.partial[i+1:]
	}
	if len(l.partial) > 4*errorLogLineMax { // a line without an end: never grow without bound
		l.partial = l.partial[:0]
	}
	return len(p), nil
}

func (l *errorLog) addLocked(line string) {
	level, component, message := classifyLog(line)
	if level == "" {
		return
	}
	now := l.now()
	if !l.last.IsZero() {
		l.tokens += float64(now.Sub(l.last)) / float64(errorLogRefill)
		if l.tokens > errorLogBurst {
			l.tokens = errorLogBurst
		}
	}
	l.last = now
	if l.tokens < 1 {
		l.dropped++
		return
	}
	l.tokens--
	if l.dropped > 0 {
		n := l.dropped
		l.dropped = 0
		l.appendLocked(ErrorLogEntry{Time: now.UTC().Format(time.RFC3339), Level: "warning", Component: "error-log",
			Message: strconv.Itoa(n) + " messages dropped: too many in a short time"}, true)
	}
	if len(message) > errorLogLineMax {
		message = message[:errorLogLineMax] + "..."
	}
	l.appendLocked(ErrorLogEntry{Time: now.UTC().Format(time.RFC3339), Level: level, Component: component, Message: redactLog(message, "")}, true)
}

func (l *errorLog) appendLocked(e ErrorLogEntry, persist bool) {
	l.seq++
	e.Seq = l.seq
	l.entries = append(l.entries, e)
	if len(l.entries) > errorLogRing {
		l.entries = append(l.entries[:0], l.entries[len(l.entries)-errorLogRing:]...)
	}
	if !persist || l.path == "" {
		return
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	b = append(b, '\n')
	if l.size+int64(len(b)) > errorLogFileMax {
		// One older generation is kept. A failed rename only means this file grows no further.
		if os.Rename(l.path, l.path+".1") != nil {
			return
		}
		l.size = 0
	}
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	n, _ := f.Write(b)
	f.Close()
	l.size += int64(n)
}

// open reads back what earlier boots left and starts appending to dir. An empty dir
// keeps the log in memory only.
func (l *errorLog) open(dir string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	path := filepath.Join(dir, errorLogFileName)
	for _, p := range []string{path + ".1", path} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(io.LimitReader(f, 2*errorLogFileMax))
		sc.Buffer(make([]byte, 0, 4096), 8*errorLogLineMax)
		for sc.Scan() {
			var e ErrorLogEntry
			if json.Unmarshal(sc.Bytes(), &e) != nil || e.Message == "" {
				continue
			}
			e.Previous = true
			// The file was written redacted; redact again in case the rules grew since.
			e.Message = redactLog(e.Message, "")
			l.appendLocked(e, false)
		}
		f.Close()
	}
	l.path = path
	if st, err := os.Stat(path); err == nil {
		l.size = st.Size()
	}
}

// since returns the entries after seq, oldest first. level "error" leaves the warnings out.
func (l *errorLog) since(seq uint64, level string) []ErrorLogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []ErrorLogEntry{}
	for _, e := range l.entries {
		if e.Seq > seq && (level != "error" || e.Level == "error") {
			out = append(out, e)
		}
	}
	return out
}

// recentErrors answers GET /api/logs?recent=1: the error log as JSON for the console's
// panel. since is the last seq the page has; level=error leaves the warnings out.
func (s *Server) recentErrors(w http.ResponseWriter, r *http.Request) {
	seq, _ := strconv.ParseUint(r.URL.Query().Get("since"), 10, 64)
	entries := suiteErrors.since(seq, r.URL.Query().Get("level"))
	for i := range entries {
		entries[i].Message = redactLog(entries[i].Message, s.cfg.AccessToken)
	}
	respond(w, map[string]any{"entries": entries, "now": time.Now().UTC().Format(time.RFC3339)})
}

// previousErrorsText is the part of the error log that the journal no longer has, for the
// log download.
func previousErrorsText(accessCode string, limit int) []byte {
	var out bytes.Buffer
	for _, e := range suiteErrors.since(0, "") {
		if !e.Previous {
			continue
		}
		line := e.Time + " " + e.Level + " " + e.Component + ": " + redactLog(e.Message, accessCode) + "\n"
		if out.Len()+len(line) > limit {
			break
		}
		out.WriteString(line)
	}
	if out.Len() == 0 {
		return nil
	}
	return append([]byte("[EngineX warnings and errors from before this boot]\n"), append(out.Bytes(), '\n')...)
}
