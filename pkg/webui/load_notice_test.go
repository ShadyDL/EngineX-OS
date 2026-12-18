package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

// The load of 18-12-2026 11:30:59 on the SC Live 4: "Better Late Than Never" over the
// Spotify source, only Beatport logged in, and Beatport had no recording within 2 s.
func incidentSpotifyFailure() error {
	return &spotifyMatchError{
		Failures: []sourceFailure{
			{"deezer", errNoOtherService},
			{"netease", errNoOtherService},
			{"beatport", deemixclient.ErrNoMatch},
			{"applemusic", errNoOtherService},
			{"soundcloud", errNoOtherService},
		},
		err: errors.New(spotifyPlaybackHint),
	}
}

func TestLoadNoticeForTheSpotifyIncident(t *testing.T) {
	err := incidentSpotifyFailure()
	if err.Error() != spotifyPlaybackHint {
		t.Fatalf("the error text changed: %q", err.Error())
	}
	n := describeLoadFailure("spotify", err)
	want := "Not found on Beatport in the same length. Search it in Beatport or log in to Deezer or SoundCloud."
	if n.Kind != "spotify-not-found" || n.Message != want || n.Title != "Failed to load track" {
		t.Fatalf("got %+v", n)
	}
	if !strings.Contains(n.Cause, "direct Spotify playback is temporarily disabled") {
		t.Fatalf("raw cause lost: %q", n.Cause)
	}
}

func TestLoadNoticeSpotifyCases(t *testing.T) {
	rl := &providers.RateLimited{RetryAfter: 30 * time.Second}
	cases := []struct {
		name     string
		selected string
		failures []sourceFailure
		kind     string
		message  string
	}{
		{"nothing logged in", "", []sourceFailure{{"deezer", errNoOtherService}, {"netease", errNoOtherService}, {"beatport", errNoOtherService}, {"applemusic", errNoOtherService}, {"soundcloud", errNoOtherService}},
			"spotify-no-service", "Spotify tracks play through another service. Log in to Deezer, SoundCloud or Beatport on the deck."},
		{"selected source logged out", "beatport", []sourceFailure{{"beatport", errNoOtherService}},
			"spotify-source-logged-out", "Spotify plays through Beatport, which is not logged in. Log in to it on the deck, or set the Spotify source to Auto."},
		{"two services without the recording", "", []sourceFailure{{"deezer", deemixclient.ErrNoMatch}, {"netease", errNoOtherService}, {"beatport", deemixclient.ErrNoMatch}, {"applemusic", errNoOtherService}, {"soundcloud", errNoOtherService}},
			"spotify-not-found", "Not found on Deezer or Beatport in the same length. Search it in Deezer or log in to SoundCloud or NetEase."},
		{"every service logged in and none has it", "", []sourceFailure{{"deezer", deemixclient.ErrNoMatch}, {"soundcloud", deemixclient.ErrNoMatch}},
			"spotify-not-found", "Not found on Deezer or SoundCloud in the same length. Search it in Deezer."},
		{"search rate limited", "", []sourceFailure{{"deezer", errNoOtherService}, {"beatport", fmt.Errorf("search: %w", rl)}},
			"rate-limited", "Beatport is limiting searches right now (429). Try again in a minute."},
		{"plain 429 status", "", []sourceFailure{{"soundcloud", providers.StatusError(429)}},
			"rate-limited", "SoundCloud is limiting searches right now (429). Try again in a minute."},
		{"one not found, one broken download", "", []sourceFailure{{"deezer", errors.New("audio: HTTP 403")}, {"beatport", deemixclient.ErrNoMatch}, {"soundcloud", errNoOtherService}},
			"spotify-not-found", "Not found on Beatport in the same length, and Deezer failed (audio: HTTP 403). Search it in Beatport or log in to SoundCloud."},
		{"only a broken download", "", []sourceFailure{{"deezer", errors.New("audio: HTTP 403")}, {"beatport", errNoOtherService}},
			"spotify-source-failed", "Deezer could not deliver this track (audio: HTTP 403). Try again or log in to Beatport."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := describeLoadFailure("spotify", &spotifyMatchError{Selected: c.selected, Failures: c.failures, err: errors.New(spotifyPlaybackHint)})
			if n.Kind != c.kind || n.Message != c.message {
				t.Fatalf("got kind=%s message=%q\nwant kind=%s message=%q", n.Kind, n.Message, c.kind, c.message)
			}
		})
	}
}

// Every cause stream-sync names on a failed load gets its own text; the kinds are
// distinct so the journal says which one the deck showed.
func TestLoadNoticeEveryKnownCause(t *testing.T) {
	cases := []struct {
		provider string
		err      error
		kind     string
		message  string
	}{
		{"spotify", fmt.Errorf("search: %w", &providers.RateLimited{}), "rate-limited", "Spotify is limiting requests right now (429). Try again in a minute."},
		{"deezer", providers.StatusError(429), "rate-limited", "Deezer is limiting requests right now (429). Try again in a minute."},
		{"deezer", context.DeadlineExceeded, "timeout", "The download from Deezer took too long. Check the network and try again."},
		{"netease", deemixclient.ErrNoMatch, "no-match", "Not found on NetEase in the same length. Search it there directly, or log in to another service."},
		{"soundcloud", errNoOtherService, "no-service", "No logged-in service has this track. Log in to Deezer, SoundCloud or Beatport on the deck."},
		{"soundcloud", errors.New(soundCloudLoginHint), "soundcloud-preview", "SoundCloud only has a preview of this track. Log in to SoundCloud Go+, or to Deezer or Beatport."},
		{"soundcloud", providers.ErrNoFullStream, "soundcloud-preview", "SoundCloud only has a preview of this track. Log in to SoundCloud Go+, or to Deezer or Beatport."},
		{"netease", providers.ErrNoFullAudio, "netease-preview", "NetEase has no full-length audio of this track for your account. Log in to Deezer or Beatport."},
		{"deezer", errDeezerLogin, "deezer-login", "Log in to Deezer on the deck first: scan the QR code in Sources."},
		{"netease", errNeteaseLogin, "netease-login", "Log in to NetEase Cloud Music on the deck first."},
		{"applemusic", errAppleMusicHelper, "applemusic-helper", "Apple Music needs its download helper. Set it up in the EngineX console."},
		{"soundcloud", errSoundCloudNotConnected, "soundcloud-login", "Log in to SoundCloud on the deck first."},
		{"beatport", errBeatportNotConnected, "beatport-login", "Log in to Beatport on the deck first."},
		{"webdav", providers.ErrCloudSignIn, "cloud-login", "Sign in to WebDAV again in the EngineX console."},
		{"webdav", providers.ErrCloudGrant, "cloud-login", "Sign in to WebDAV again in the EngineX console."},
		{"spotify", providers.ErrSpotifyAuthentication, "spotify-login", "The Spotify login has expired. Log in to Spotify again."},
		{"spotify", providers.ErrSpotifyDeviceAuthExpired, "spotify-login", "The Spotify login has expired. Log in to Spotify again."},
		{"webdav", errServerGone, "server-gone", "The server of this track is off or no longer set up. Turn it on in Sources."},
		{"nas", errNASChanged, "nas-changed", "The NAS changed since this list was opened. Open the list again and reload."},
		{"beatport", errDurationDiffers, "duration-differs", "The version Beatport delivered is a different length than this track. Try another service."},
		{"deezer", errDownloadQueueFull, "busy", "Too many downloads at once. Wait a moment and try again."},
		{"deezer", errJobHistoryFull, "busy", "Too many downloads at once. Wait a moment and try again."},
		{"webdav", providers.ErrDownloadTooLarge, "too-large", "This file is too large to stream to the deck."},
		{"tidal", fmt.Errorf("%s: no audio source for this service", "tidal"), "no-audio-source", "TIDAL tracks cannot be played on the deck."},
		{"deezer", fmt.Errorf("provider: HTTP transport failed: %w", errors.New("dial tcp: i/o timeout")), "offline", "No connection to Deezer. Check the network and try again."},
	}
	for _, c := range cases {
		n := describeLoadFailure(c.provider, c.err)
		if n.Kind != c.kind || n.Message != c.message {
			t.Errorf("%s %v:\n got kind=%s message=%q\nwant kind=%s message=%q", c.provider, c.err, n.Kind, n.Message, c.kind, c.message)
		}
		if n.Cause == "" || n.Title == "" || n.Provider != c.provider {
			t.Errorf("%s %v: incomplete notice %+v", c.provider, c.err, n)
		}
	}
}

func TestLoadNoticeUnknownCauseKeepsTheRawCause(t *testing.T) {
	n := describeLoadFailure("beatport", errors.New("beatport: something new broke"))
	if n.Kind != "unknown" || n.Message != "Could not load this Beatport track. Cause: beatport: something new broke" {
		t.Fatalf("got %+v", n)
	}
}

// The selected-source error keeps wrapping the service's own failure, as before.
func TestSpotifyMatchErrorStillWrapsTheSelectedFailure(t *testing.T) {
	inner := deemixclient.ErrNoMatch
	err := &spotifyMatchError{Selected: "beatport", Failures: []sourceFailure{{"beatport", inner}}, err: fmt.Errorf("spotify: beatport is not logged in or has no playable match: %w", inner)}
	if !errors.Is(err, deemixclient.ErrNoMatch) {
		t.Fatal("errors.Is lost the wrapped failure")
	}
	var sm *spotifyMatchError
	if !errors.As(fmt.Errorf("fetch: %w", err), &sm) || sm.Selected != "beatport" {
		t.Fatal("errors.As does not find the match error through a wrap")
	}
}

func TestLoadNoticeIsTakenOnceAndOnlyWhileFresh(t *testing.T) {
	var b loadNoticeBox
	now := time.Now()
	if b.take(now) != nil {
		t.Fatal("empty box gave a notice")
	}
	b.put(loadNotice{Kind: "busy", At: now})
	if n := b.take(now.Add(time.Second)); n == nil || n.Kind != "busy" {
		t.Fatalf("fresh notice not given: %+v", n)
	}
	if b.take(now.Add(time.Second)) != nil {
		t.Fatal("a notice was given twice")
	}
	b.put(loadNotice{Kind: "busy", At: now})
	if b.take(now.Add(loadNoticeMaxAge+time.Second)) != nil {
		t.Fatal("a stale notice was given to a later warning")
	}
}

func TestLoadNoticeEndpoint(t *testing.T) {
	s := &Server{}
	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.handleLoadNoticeTake(w, httptest.NewRequest(http.MethodPost, "/v1/enginex/load-notice/take", nil))
		return w
	}
	if w := call(); w.Code != http.StatusNoContent {
		t.Fatalf("no failure: %d", w.Code)
	}
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	// A load the deck gave up itself is not explained.
	s.noteLoadFailure(7, "spotify", incidentSpotifyFailure(), true)
	s.noteLoadFailure(8, "spotify", context.Canceled, false)
	if w := call(); w.Code != http.StatusNoContent {
		t.Fatalf("a canceled load left a notice: %d %s", w.Code, w.Body)
	}
	s.noteLoadFailure(2143, "spotify", incidentSpotifyFailure(), false)
	if !strings.Contains(logged.String(), "stream-sync: load track=2143 provider=spotify step=notice kind=spotify-not-found") {
		t.Fatalf("no journal line:\n%s", logged.String())
	}
	w := call()
	if w.Code != http.StatusOK {
		t.Fatalf("failure not given: %d", w.Code)
	}
	var n loadNotice
	if err := json.Unmarshal(w.Body.Bytes(), &n); err != nil {
		t.Fatal(err)
	}
	if n.Track != 2143 || n.Kind != "spotify-not-found" || !strings.HasPrefix(n.Message, "Not found on Beatport") || n.Title != "Failed to load track" {
		t.Fatalf("got %+v", n)
	}
	if w := call(); w.Code != http.StatusNoContent {
		t.Fatalf("notice given twice: %d", w.Code)
	}
}

// acquire hands the gateway a match error it can read, for auto and for one source.
func TestAcquireSpotifyReturnsTheMatchFailures(t *testing.T) {
	j, _, tr := cacheTestJobs(t)
	j.deezerReady, j.netease, j.beatport, j.soundcloud, j.applemusic = nil, nil, nil, nil, nil
	tr.Provider, tr.ID = "spotify", "noticeauto"
	j.spotifySource = func() string { return "auto" }
	_, _, err := j.acquire(context.Background(), "review", tr, false, nil)
	var sm *spotifyMatchError
	if !errors.As(err, &sm) || err.Error() != spotifyPlaybackHint {
		t.Fatalf("auto: %T %v", err, err)
	}
	if len(sm.Failures) != 5 || sm.Selected != "" {
		t.Fatalf("auto failures: %+v", sm)
	}
	if n := describeLoadFailure("spotify", err); n.Kind != "spotify-no-service" {
		t.Fatalf("auto notice: %+v", n)
	}
	j.spotifySource = func() string { return "beatport" }
	tr.ID = "noticebeatport"
	_, _, err = j.acquire(context.Background(), "review", tr, false, nil)
	if !errors.As(err, &sm) || sm.Selected != "beatport" || !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("selected: %T %v", err, err)
	}
	if n := describeLoadFailure("spotify", err); n.Kind != "spotify-source-logged-out" {
		t.Fatalf("selected notice: %+v", n)
	}
}
