package webui

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

// A streamed track that does not load shows only Engine's own "Failed to load track:
// File may be corrupt or format is unsupported." The real reason is in the journal.
// The load notice carries that reason to the deck: the stream handler keeps the last
// failure here, and the patched FileLoadErrorMessageBox takes it when Engine posts
// its warning, so the same stock prompt shows why and what to do.

// loadNoticeMaxAge is how long a failure may wait for Engine's warning. Engine posts
// it within the same second (journal of 18-12-2026: 11:30:59 for both); a failure
// older than this belongs to an earlier load and is not shown.
const loadNoticeMaxAge = 20 * time.Second

// sourceFailure is why one service did not deliver a Spotify track.
type sourceFailure struct {
	Source string
	Err    error
}

// spotifyMatchError is a Spotify track no service could deliver. Its text is the
// one the carrier always returned (spotifyPlaybackHint for "auto"), so the log, the
// HTTP answer and the tests stay as they were; the failures are for the notice.
type spotifyMatchError struct {
	Selected string // the one service chosen in the settings, "" for auto
	Failures []sourceFailure
	err      error
}

func (e *spotifyMatchError) Error() string { return e.err.Error() }
func (e *spotifyMatchError) Unwrap() error { return e.err }

// loadNotice is what the deck shows for a streamed track that did not load.
type loadNotice struct {
	Kind     string    `json:"kind"` // stable name of the cause, for tests and the journal
	Title    string    `json:"title"`
	Message  string    `json:"message"`
	Cause    string    `json:"cause"` // the raw cause, as the log has it
	Provider string    `json:"provider"`
	Track    int64     `json:"track"`
	At       time.Time `json:"at"`
}

type loadNoticeBox struct {
	mu   sync.Mutex
	last *loadNotice
}

func (b *loadNoticeBox) put(n loadNotice) {
	b.mu.Lock()
	b.last = &n
	b.mu.Unlock()
}

// take gives the last failure once, if it is recent enough to belong to this warning.
func (b *loadNoticeBox) take(now time.Time) *loadNotice {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := b.last
	b.last = nil
	if n == nil || now.Sub(n.At) > loadNoticeMaxAge || now.Before(n.At.Add(-time.Second)) {
		return nil
	}
	return n
}

// noteLoadFailure keeps why track id did not load. A load the deck gave up itself
// (another track was loaded, the request closed) is no failure to explain.
func (s *Server) noteLoadFailure(id int64, provider string, err error, canceled bool) {
	if err == nil || canceled || errors.Is(err, context.Canceled) {
		return
	}
	n := describeLoadFailure(provider, err)
	n.Track, n.At = id, time.Now()
	s.loadNotices.put(n)
	log.Printf("stream-sync: load track=%d provider=%s step=notice kind=%s", id, provider, n.Kind)
}

// handleLoadNoticeTake answers POST /v1/enginex/load-notice/take: the last failure,
// once, or 204 when there is none that fits.
func (s *Server) handleLoadNoticeTake(w http.ResponseWriter, r *http.Request) {
	n := s.loadNotices.take(time.Now())
	if n == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	respond(w, n)
}

// deckServiceName is a provider as the deck writes it.
func deckServiceName(provider string) string {
	switch strings.ToLower(provider) {
	case "spotify":
		return "Spotify"
	case "deezer":
		return "Deezer"
	case "netease":
		return "NetEase"
	case "beatport":
		return "Beatport"
	case "applemusic":
		return "Apple Music"
	case "soundcloud":
		return "SoundCloud"
	case "tidal":
		return "TIDAL"
	case "webdav":
		return "WebDAV"
	case "nas":
		return "NAS"
	case "subsonic":
		return "Subsonic"
	case "plex":
		return "Plex"
	case "":
		return "the service"
	}
	return strings.ToUpper(provider[:1]) + provider[1:]
}

// joinOr writes a, b or c.
func joinOr(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

const loadNoticeTitle = "Failed to load track"

// loginRank orders the services a login hint names: the widest catalogues first.
func loginRank(name string) int {
	if i := slices.Index([]string{"Deezer", "SoundCloud", "Beatport", "NetEase", "Apple Music"}, name); i >= 0 {
		return i
	}
	return 99
}

// describeLoadFailure turns the cause of a failed stream load into the deck's text.
// Every cause stream-sync names gets its own; anything else gets a general text
// with the raw cause, so the deck never says less than the log.
func describeLoadFailure(provider string, err error) loadNotice {
	n := loadNotice{Title: loadNoticeTitle, Provider: provider, Cause: logCause(err)}
	name := deckServiceName(provider)
	set := func(kind, msg string) loadNotice {
		n.Kind, n.Message = kind, msg
		return n
	}
	var sm *spotifyMatchError
	if errors.As(err, &sm) {
		return describeSpotifyMatch(n, sm)
	}
	var rl *providers.RateLimited
	if errors.As(err, &rl) || errors.Is(err, providers.StatusError(http.StatusTooManyRequests)) {
		return set("rate-limited", name+" is limiting requests right now (429). Try again in a minute.")
	}
	text := err.Error()
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return set("timeout", "The download from "+name+" took too long. Check the network and try again.")
	case errors.Is(err, deemixclient.ErrNoMatch):
		return set("no-match", "Not found on "+name+" in the same length. Search it there directly, or log in to another service.")
	case errors.Is(err, errNoOtherService):
		return set("no-service", "No logged-in service has this track. Log in to Deezer, SoundCloud or Beatport on the deck.")
	case text == soundCloudLoginHint || errors.Is(err, providers.ErrNoFullStream):
		return set("soundcloud-preview", "SoundCloud only has a preview of this track. Log in to SoundCloud Go+, or to Deezer or Beatport.")
	case errors.Is(err, providers.ErrNoFullAudio):
		return set("netease-preview", "NetEase has no full-length audio of this track for your account. Log in to Deezer or Beatport.")
	case errors.Is(err, errDeezerLogin):
		return set("deezer-login", "Log in to Deezer on the deck first: scan the QR code in Sources.")
	case errors.Is(err, errNeteaseLogin):
		return set("netease-login", "Log in to NetEase Cloud Music on the deck first.")
	case errors.Is(err, errAppleMusicHelper):
		return set("applemusic-helper", "Apple Music needs its download helper. Set it up in the EngineX console.")
	case errors.Is(err, errSoundCloudNotConnected):
		return set("soundcloud-login", "Log in to SoundCloud on the deck first.")
	case errors.Is(err, errBeatportNotConnected):
		return set("beatport-login", "Log in to Beatport on the deck first.")
	case errors.Is(err, providers.ErrCloudSignIn), errors.Is(err, providers.ErrCloudGrant):
		return set("cloud-login", "Sign in to "+name+" again in the EngineX console.")
	case errors.Is(err, providers.ErrSpotifyAuthentication), errors.Is(err, providers.ErrSpotifyDeviceAuthExpired):
		return set("spotify-login", "The Spotify login has expired. Log in to Spotify again.")
	case errors.Is(err, errServerGone):
		return set("server-gone", "The server of this track is off or no longer set up. Turn it on in Sources.")
	case errors.Is(err, errNASChanged):
		return set("nas-changed", "The NAS changed since this list was opened. Open the list again and reload.")
	case errors.Is(err, errDurationDiffers):
		return set("duration-differs", "The version "+name+" delivered is a different length than this track. Try another service.")
	case errors.Is(err, errDownloadQueueFull), errors.Is(err, errJobHistoryFull):
		return set("busy", "Too many downloads at once. Wait a moment and try again.")
	case errors.Is(err, providers.ErrDownloadTooLarge):
		return set("too-large", "This file is too large to stream to the deck.")
	case strings.HasSuffix(text, ": no audio source for this service"):
		return set("no-audio-source", name+" tracks cannot be played on the deck.")
	case strings.Contains(text, "HTTP transport failed"):
		return set("offline", "No connection to "+name+". Check the network and try again.")
	}
	return set("unknown", "Could not load this "+name+" track. Cause: "+n.Cause)
}

// describeSpotifyMatch says why no service delivered a Spotify track: which ones
// are logged in and did not have it, and which ones could be logged in to.
func describeSpotifyMatch(n loadNotice, e *spotifyMatchError) loadNotice {
	var tried, notFound, loggedOut, limited []string
	var other *sourceFailure
	for i, f := range e.Failures {
		name := deckServiceName(f.Source)
		var rl *providers.RateLimited
		switch {
		case errors.Is(f.Err, errNoOtherService):
			loggedOut = append(loggedOut, name)
			continue
		case errors.As(f.Err, &rl) || errors.Is(f.Err, providers.StatusError(http.StatusTooManyRequests)):
			limited = append(limited, name)
		case errors.Is(f.Err, deemixclient.ErrNoMatch):
			notFound = append(notFound, name)
		default:
			if other == nil {
				other = &e.Failures[i]
			}
		}
		tried = append(tried, name)
	}
	// A hint, not the whole list: the two services most likely to carry a club track.
	slices.SortStableFunc(loggedOut, func(a, b string) int { return loginRank(a) - loginRank(b) })
	if len(loggedOut) > 2 {
		loggedOut = loggedOut[:2]
	}
	alsoLogin := ""
	if len(loggedOut) > 0 {
		alsoLogin = " or log in to " + joinOr(loggedOut)
	}
	switch {
	case len(tried) == 0 && e.Selected != "":
		n.Kind = "spotify-source-logged-out"
		n.Message = "Spotify plays through " + deckServiceName(e.Selected) + ", which is not logged in. Log in to it on the deck, or set the Spotify source to Auto."
	case len(tried) == 0:
		n.Kind = "spotify-no-service"
		n.Message = "Spotify tracks play through another service. Log in to Deezer, SoundCloud or Beatport on the deck."
	case len(limited) > 0:
		n.Kind = "rate-limited"
		n.Message = joinOr(limited) + " is limiting searches right now (429). Try again in a minute."
	case len(notFound) == len(tried):
		n.Kind = "spotify-not-found"
		n.Message = "Not found on " + joinOr(notFound) + " in the same length. Search it in " + notFound[0] + alsoLogin + "."
	case len(notFound) > 0:
		n.Kind = "spotify-not-found"
		n.Message = "Not found on " + joinOr(notFound) + " in the same length, and " + deckServiceName(other.Source) + " failed (" + logCause(other.Err) + "). Search it in " + notFound[0] + alsoLogin + "."
	default:
		n.Kind = "spotify-source-failed"
		n.Message = deckServiceName(other.Source) + " could not deliver this track (" + logCause(other.Err) + "). Try again" + alsoLogin + "."
	}
	return n
}
