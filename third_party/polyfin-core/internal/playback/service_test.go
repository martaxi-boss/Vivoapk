package playback

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/process"
	"github.com/moodiness/polyfin/internal/source"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
)

// fakeSource answers like a remote file server, recording requests. Links
// listed in expired answer 403.
type fakeSource struct {
	status  int
	body    []byte
	expired map[string]bool

	mu       sync.Mutex
	requests []http.Header
	targets  []string
	confined []bool
}

func (f *fakeSource) Open(_ context.Context, _, target string, header http.Header, confined bool) (*http.Response, error) {
	f.mu.Lock()
	f.requests = append(f.requests, header.Clone())
	f.targets = append(f.targets, target)
	f.confined = append(f.confined, confined)
	f.mu.Unlock()
	status := f.status
	if status == 0 {
		status = http.StatusPartialContent
	}
	if f.expired[target] {
		status = http.StatusForbidden
	}
	return &http.Response{
		StatusCode: status,
		Header: http.Header{
			"Content-Type":   {"application/octet-stream"},
			"Content-Range":  {"bytes 0-3/1000"},
			"Content-Length": {"4"},
			"Accept-Ranges":  {"bytes"},
			"Set-Cookie":     {"secret=1"},
		},
		Body: io.NopCloser(bytes.NewReader(f.body)),
	}, nil
}

// fileSource serves a file the way a host does, byte ranges included,
// counting requests.
type fileSource struct {
	data  []byte
	count atomic.Int32
}

func (f *fileSource) Open(ctx context.Context, method, target string, header http.Header, _ bool) (*http.Response, error) {
	f.count.Add(1)
	request := httptest.NewRequestWithContext(ctx, method, target, nil)
	request.Header = header.Clone()
	recorder := httptest.NewRecorder()
	http.ServeContent(recorder, request, "", time.Time{}, bytes.NewReader(f.data))
	response := recorder.Result()
	response.Request = request
	return response, nil
}

func newService(t *testing.T, opener source.Opener, ffprobe string, renew Renewer) *Service {
	t.Helper()
	return newServiceOn(t, migrated.New(t), opener, ffprobe, renew)
}

// newServiceOn is newService on the database of pool, which a service
// started again shares.
func newServiceOn(t *testing.T, pool *pgxpool.Pool, opener source.Opener, ffprobe string, renew Renewer) *Service {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	sources, err := source.New(t.TempDir(), func() source.Policy { return source.Policy{Limit: 1 << 30} }, opener, logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sources.Close() })
	segments, err := hls.NewManager("ffmpeg", t.TempDir(), logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(segments.Close)
	store, err := accounts.Open(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(pool, opener, ffprobe, NewSigner([]byte("test secret")), sources, segments, renew, logger, store.Settings)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	// A warm Plan started reads its version into the cache in the
	// background (see warm): it is stopped, and waited for, before the
	// cache closes. Left running, it could wait for blocks the closed
	// cache no longer fetches, until its own bound.
	t.Cleanup(func() {
		for {
			s.warmMu.Lock()
			for _, run := range s.warming {
				run.cancel()
			}
			left := len(s.warming)
			s.warmMu.Unlock()
			if left == 0 {
				return
			}
			time.Sleep(time.Millisecond)
		}
	})
	return s
}

func TestServeRedirectsOnlyWhenThePlayerCanFetchTheSource(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		version  library.Version
		relay    bool
		redirect bool
	}{
		{"public source", library.Version{URL: "https://93.184.216.34/movie.mkv"}, false, true},
		{"source needing headers", library.Version{URL: "https://93.184.216.34/movie.mkv", Headers: map[string]string{"Referer": "https://site.example/"}}, false, false},
		{"source on the local network", library.Version{URL: "http://192.168.0.10:3000/movie.mkv"}, false, false},
		{"player that cannot follow redirects", library.Version{URL: "https://93.184.216.34/movie.mkv"}, true, false},
		// An IPTV source's default user agent is Polyfin's own: the player
		// is still sent to the source, with its own.
		{"source with Polyfin's user agent", library.Version{URL: "https://93.184.216.34/movie.mkv", UserAgent: "Browser/1"}, false, true},
		{"source with Polyfin's user agent, relayed", library.Version{URL: "https://93.184.216.34/movie.mkv", UserAgent: "Browser/1"}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			origin := &fakeSource{body: []byte("\x1a\x45\xdf\xa3")}
			s := newService(t, origin, "ffprobe", nil)
			tc.version.ID = accounts.ID{1}
			request := httptest.NewRequest(http.MethodGet, "/Videos/x/stream", nil)
			request.Header.Set("Range", "bytes=0-3")
			response := httptest.NewRecorder()
			// Downloads name the file in both cases.
			delivery := Delivery{Relay: tc.relay, ContentType: "video/x-matroska", Attachment: "Movie (2008) é.mkv"}
			if err := s.Serve(response, request, tc.version, delivery); err != nil {
				t.Fatal(err)
			}
			if got, want := response.Header().Get("Content-Disposition"), `attachment; filename="Movie (2008) _.mkv"; filename*=UTF-8''Movie%20%282008%29%20%C3%A9.mkv`; got != want {
				t.Errorf("Content-Disposition: %q, want %q", got, want)
			}
			if tc.redirect {
				if response.Code != http.StatusFound || response.Header().Get("Location") != tc.version.URL {
					t.Fatalf("got %d to %q", response.Code, response.Header().Get("Location"))
				}
				// The source was checked before the player was sent to it.
				if len(origin.requests) != 1 || origin.requests[0].Get("Range") != "bytes=0-0" || origin.requests[0].Get("User-Agent") != tc.version.UserAgent {
					t.Errorf("checks: %v", origin.requests)
				}
				return
			}
			if response.Code != http.StatusPartialContent || response.Body.String() != "\x1a\x45\xdf\xa3" ||
				response.Header().Get("Content-Range") != "bytes 0-3/1000" || response.Header().Get("Content-Type") != "video/x-matroska" {
				t.Fatalf("relay: %d %v %q", response.Code, response.Header(), response.Body.String())
			}
			if response.Header().Get("Set-Cookie") != "" {
				t.Error("a source's cookie reached the player")
			}
			sent := origin.requests[0]
			if sent.Get("Range") != "bytes=0-3" || sent.Get("Referer") != tc.version.Headers["Referer"] || sent.Get("User-Agent") != tc.version.UserAgent {
				t.Errorf("headers sent to the source: %v", sent)
			}
		})
	}
}

func TestServeRefusesSourcesThatDoNotAnswer(t *testing.T) {
	t.Parallel()
	origin := &fakeSource{status: http.StatusNotFound}
	s := newService(t, origin, "ffprobe", nil)
	version := library.Version{ID: accounts.ID{2}, URL: "https://93.184.216.34/gone.mkv"}
	response := httptest.NewRecorder()
	err := s.Serve(response, httptest.NewRequest(http.MethodGet, "/", nil), version, Delivery{Attachment: "gone.mkv"})
	if !errors.Is(err, ErrSourceUnavailable) || response.Code != http.StatusBadGateway {
		t.Fatalf("got %d, %v", response.Code, err)
	}
	if !s.Failed(version.ID) {
		t.Error("a dead source is not remembered as failed")
	}
	// The error is not saved as the file.
	if response.Header().Get("Content-Disposition") != "" {
		t.Errorf("error answered as an attachment: %v", response.Header())
	}
}

func TestExpiredLinksAreRenewedBeforeServing(t *testing.T) {
	t.Parallel()
	const old, fresh = "https://93.184.216.34/old.mkv", "https://93.184.216.34/new.mkv"
	for _, relay := range []bool{false, true} {
		origin := &fakeSource{body: []byte("\x1a\x45\xdf\xa3"), expired: map[string]bool{old: true}}
		renewals := 0
		s := newService(t, origin, "ffprobe", func(_ context.Context, version library.Version) (library.Version, error) {
			renewals++
			version.URL = fresh
			return version, nil
		})
		response := httptest.NewRecorder()
		version := library.Version{ID: accounts.ID{3}, URL: old}
		if err := s.Serve(response, httptest.NewRequest(http.MethodGet, "/", nil), version, Delivery{Relay: relay}); err != nil {
			t.Fatalf("relay %v: %v", relay, err)
		}
		switch {
		case renewals != 1:
			t.Errorf("relay %v: %d renewals", relay, renewals)
		case !relay && (response.Code != http.StatusFound || response.Header().Get("Location") != fresh):
			t.Errorf("redirect: %d to %q", response.Code, response.Header().Get("Location"))
		case relay && (response.Code != http.StatusPartialContent || origin.targets[len(origin.targets)-1] != fresh):
			t.Errorf("relay: %d from %v", response.Code, origin.targets)
		}
	}
}

// fakeProbe writes an ffprobe stand-in that prints output and counts its
// runs, or fails.
func fakeProbe(t *testing.T, output string, fail bool) (string, func() int) {
	skipWithoutShell(t)
	t.Helper()
	dir := t.TempDir()
	runs := filepath.Join(dir, "runs")
	result := filepath.Join(dir, "output.json")
	if err := os.WriteFile(result, []byte(output), 0o600); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho run >> " + runs + "\n"
	if fail {
		script += "echo 'Invalid data found when processing input' >&2\nexit 1\n"
	} else {
		script += "cat " + result + "\n"
	}
	path := filepath.Join(dir, "ffprobe")
	if err := process.WriteExecutable(path, strings.NewReader(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path, func() int {
		data, _ := os.ReadFile(runs)
		return strings.Count(string(data), "run")
	}
}

func TestAnalysesAreKept(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, runs := fakeProbe(t, string(probe), false)
	s := newService(t, &fileSource{data: make([]byte, 1000)}, path, nil)
	version := library.Version{ID: accounts.ID{3}, URL: "https://93.184.216.34/movie.mp4", Size: 1234}
	first, err := s.Analyze(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	if first.Format == "" || len(first.Streams) == 0 {
		t.Fatalf("analysis: %+v", first)
	}
	again, err := s.Analyze(t.Context(), version)
	if err != nil || runs() != 1 || len(again.Streams) != len(first.Streams) {
		t.Fatalf("second analysis ran ffprobe again: %d runs, %v", runs(), err)
	}
	// Another process finds it in the database.
	other, err := New(s.db, &fakeSource{}, path, s.signer, s.sources, s.segments, nil, s.logger, s.settings)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if stored, ok := other.Analyzed(t.Context(), version.ID); !ok || stored.Format != first.Format {
		t.Errorf("stored analysis: %+v %v", stored, ok)
	}
}

func TestAnalysesAreSavedWhenTheAppStopsWaiting(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, runs := fakeProbe(t, string(probe), false)
	// ffprobe answers once released.
	released := filepath.Join(t.TempDir(), "released")
	script, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	held := strings.Replace(string(script), "cat ", "while [ ! -f "+released+" ]; do sleep 0.05; done\ncat ", 1)
	if err := process.WriteExecutable(path, strings.NewReader(held), 0o700); err != nil {
		t.Fatal(err)
	}
	s := newService(t, &fileSource{data: make([]byte, 1000)}, path, nil)
	version := library.Version{ID: accounts.ID{8}, URL: "https://93.184.216.34/movie.mp4", Size: 1234}
	// The app stops waiting once the analysis started, before it ended.
	ctx, cancel := context.WithCancel(t.Context())
	analyzed := make(chan error, 1)
	go func() {
		_, err := s.Analyze(ctx, version)
		analyzed <- err
	}()
	for deadline := time.Now().Add(time.Minute); runs() == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("ffprobe did not start")
		}
	}
	cancel()
	if err := <-analyzed; !errors.Is(err, context.Canceled) {
		t.Fatalf("the request that stopped waiting got %v", err)
	}
	if err := os.WriteFile(released, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// Polyfin, once restarted, finds it in the database.
	restarted, err := New(s.db, &fakeSource{}, path, s.signer, s.sources, s.segments, nil, s.logger, s.settings)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(20 * time.Millisecond) {
		if _, ok := restarted.Analyzed(t.Context(), version.ID); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the analysis was not saved")
		}
	}
}

// An analysis whose caller stopped waiting before it started, as a play
// that answered with another version before reaching this one, still runs
// and is kept, as the play promised: the caller is told it stopped
// waiting, and nothing is kept as the version's failure.
func TestAnAnalysisWhoseCallerLeftBeforeItStartedStillRuns(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, runs := fakeProbe(t, string(probe), false)
	s := newService(t, &fileSource{data: make([]byte, 1000)}, path, nil)
	version := library.Version{ID: accounts.ID{9}, URL: "https://93.184.216.34/movie.mp4", Size: 1234}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Analyze(ctx, version); !errors.Is(err, context.Canceled) {
		t.Fatalf("the request that stopped waiting got %v", err)
	}
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(20 * time.Millisecond) {
		if _, ok := s.Analyzed(t.Context(), version.ID); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the analysis did not run (ffprobe ran %d times)", runs())
		}
	}
	if s.Failed(version.ID) {
		t.Error("the version is kept as failed")
	}
	if _, err := s.Analyze(t.Context(), version); err != nil || runs() != 1 {
		t.Errorf("the next play: %v, ffprobe ran %d times", err, runs())
	}
}

func TestShortClipsStandingInForTheTitleAreRefused(t *testing.T) {
	t.Parallel()
	clip := `{"format": {"filename": "http://127.0.0.1/x", "format_name": "mov,mp4", "duration": "30.000000"},
		"streams": [{"index": 0, "codec_type": "video", "codec_name": "h264", "width": 3840, "height": 2160}]}`
	path, runs := fakeProbe(t, clip, false)
	s := newService(t, &fileSource{data: make([]byte, 1000)}, path, nil)
	movie := library.Version{ID: accounts.ID{5}, URL: "https://93.184.216.34/movie.mkv", Runtime: 2 * time.Hour}
	if _, err := s.Analyze(t.Context(), movie); !errors.Is(err, ErrStandIn) {
		t.Fatalf("a 30 s clip for a 2 h movie: %v", err)
	}
	if _, stored := s.Analyzed(t.Context(), movie.ID); stored || !s.Failed(movie.ID) || runs() != 1 {
		t.Errorf("stored %v, failed %v, runs %d", stored, s.Failed(movie.ID), runs())
	}
	// A short title, or one without a known runtime, is what it is.
	for _, version := range []library.Version{
		{ID: accounts.ID{6}, URL: "https://93.184.216.34/short.mp4", Runtime: 4 * time.Minute},
		{ID: accounts.ID{7}, URL: "https://93.184.216.34/unknown.mp4"},
	} {
		if _, err := s.Analyze(t.Context(), version); err != nil {
			t.Errorf("runtime %s: %v", version.Runtime, err)
		}
	}
}

// A title of unknown runtime is told from a debrid service's error clip by
// the file: a short clip whose file is too small for a video, and under a
// tenth of the release its addon announced, is refused as one. A clip of
// the size announced, of no size announced, or a longer video, is what it
// is.
func TestErrorClipsFarUnderTheAnnouncedSizeAreRefused(t *testing.T) {
	t.Parallel()
	probed := func(duration, size string) string {
		t.Helper()
		path, _ := fakeProbe(t, `{"format": {"filename": "http://127.0.0.1/x", "format_name": "mov,mp4", "duration": "`+duration+`", "size": "`+size+`"},
			"streams": [{"index": 0, "codec_type": "video", "codec_name": "h264", "width": 1280, "height": 720}]}`, false)
		return path
	}
	// Each version on its own host: a host answering one size for two
	// files is a host error file (see source.ErrorFiles).
	version := func(id byte, size int64) library.Version {
		return library.Version{ID: accounts.ID{id}, URL: fmt.Sprintf("https://93.184.216.%d/release.mkv", id), Size: size}
	}
	for _, tc := range []struct {
		name     string
		duration string
		size     string
		version  library.Version
		refused  bool
	}{
		{"an 8 s clip for an 8 GB release", "8.000000", "1822520", version(10, 8_350_994_751), true},
		{"a clip of the size announced", "8.000000", "1822520", version(11, 1_822_520), false},
		{"a clip of no size announced", "8.000000", "1822520", version(12, 0), false},
		{"a clip a fifth of the size announced", "8.000000", "1822520", version(13, 9_000_000), false},
		{"a 10 min video for an 8 GB release", "600.000000", "40000000", version(14, 8_350_994_751), false},
		{"a 60 MB clip for an 8 GB release", "8.000000", "60000000", version(15, 8_350_994_751), false},
	} {
		s := newService(t, &fileSource{data: make([]byte, 1000)}, probed(tc.duration, tc.size), nil)
		_, err := s.Analyze(t.Context(), tc.version)
		if refused := errors.Is(err, ErrStandIn); refused != tc.refused || !refused && err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if refused := s.Failed(tc.version.ID); refused != tc.refused {
			t.Errorf("%s: failed %v", tc.name, refused)
		}
	}
}

func TestUnreadableVersionsAreNotAnalyzedAgain(t *testing.T) {
	t.Parallel()
	path, runs := fakeProbe(t, "", true)
	s := newService(t, &fileSource{data: make([]byte, 1000)}, path, nil)
	version := library.Version{ID: accounts.ID{4}, URL: "https://93.184.216.34/page.html"}
	for range 2 {
		if _, err := s.Analyze(t.Context(), version); !errors.Is(err, media.ErrNotMedia) {
			t.Fatalf("got %v", err)
		}
	}
	if runs() != 1 || !s.Failed(version.ID) {
		t.Errorf("runs %d, failed %v", runs(), s.Failed(version.ID))
	}
}

func TestSessionsFollowReports(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 10, 2, 20, 0, 0, 0, time.UTC)
	sessions := NewSessions(func() time.Time { return now })
	device, user, item := accounts.ID{1}, accounts.ID{2}, accounts.ID{3}
	sessions.Start(device, user, PlayState{Item: item, MediaSourceID: "source", PlayMethod: "DirectPlay", CanSeek: true, Position: time.Minute})

	now = now.Add(10 * time.Second)
	playing, ok := sessions.Playing(device)
	if !ok || playing.Position != time.Minute+10*time.Second || playing.RepeatMode != "RepeatNone" {
		t.Fatalf("while playing: %+v", playing)
	}
	// A progress report keeps what it does not repeat, except CanSeek.
	sessions.Progress(device, user, PlayState{Position: 2 * time.Minute, Paused: true}, true)
	pausedAt := now
	now = now.Add(time.Minute)
	sessions.Progress(device, user, PlayState{Position: 2 * time.Minute, Paused: true}, true)
	now = now.Add(time.Minute)
	playing, _ = sessions.Playing(device)
	if playing.Position != 2*time.Minute || playing.MediaSourceID != "source" || playing.PlayMethod != "DirectPlay" || playing.CanSeek {
		t.Errorf("paused: %+v", playing)
	}
	// The pause dates from its first report, and ends with playback.
	if !playing.PausedAt.Equal(pausedAt) {
		t.Errorf("paused at %v, want %v", playing.PausedAt, pausedAt)
	}
	sessions.Progress(device, user, PlayState{Position: 2 * time.Minute}, true)
	if playing, _ := sessions.Playing(device); !playing.PausedAt.IsZero() {
		t.Errorf("still paused since %v", playing.PausedAt)
	}
	// A report for another item starts it.
	sessions.Progress(device, user, PlayState{Item: accounts.ID{9}}, false)
	if playing, _ := sessions.Playing(device); playing.Item != (accounts.ID{9}) || playing.MediaSourceID != "" || playing.Progressed {
		t.Errorf("next item: %+v", playing)
	}
	sessions.Stop(device)
	if _, ok := sessions.Playing(device); ok {
		t.Error("still playing after the stop report")
	}
}

// A version that could not be analyzed is not tried again for a while,
// unless the addon that listed it asks for it, as a local folder does once
// an administrator accepts its server's new host key or changes its
// credentials: it is analyzed again at once. Those of other addons keep
// their failures.
func TestRetryForgetsTheFailuresOfAnAddon(t *testing.T) {
	t.Parallel()
	s := newService(t, &fileSource{data: make([]byte, 1000)}, "ffprobe-not-installed", nil)
	refused := errors.New("the SFTP server's host key is not the one saved")
	var broken atomic.Bool
	broken.Store(true)
	var probes atomic.Int32
	probe := func(media.Prober, context.Context, string) (media.Analysis, error) {
		probes.Add(1)
		if broken.Load() {
			return media.Analysis{}, refused
		}
		return media.Analysis{Format: "matroska", Duration: time.Hour}, nil
	}
	folder, other := accounts.ID{41}, accounts.ID{42}
	version := library.Version{ID: accounts.ID{43}, URL: "https://93.184.216.34/a.mkv", Origin: library.Origin{Addon: folder}}
	elsewhere := library.Version{ID: accounts.ID{44}, URL: "https://93.184.216.34/b.mkv", Origin: library.Origin{Addon: other}}
	for _, v := range []library.Version{version, elsewhere} {
		if _, err := s.analyze(t.Context(), v, probe); !errors.Is(err, refused) {
			t.Fatalf("version %v: %v", v.ID, err)
		}
	}
	broken.Store(false)
	if _, err := s.analyze(t.Context(), version, probe); !errors.Is(err, refused) || !s.Failed(version.ID) {
		t.Fatalf("the failure was not kept: %v", err)
	}
	s.Retry(folder)
	if s.Failed(version.ID) || !s.Failed(elsewhere.ID) {
		t.Errorf("failed after the retry: %v, the other addon's %v", s.Failed(version.ID), s.Failed(elsewhere.ID))
	}
	if analysis, err := s.analyze(t.Context(), version, probe); err != nil || analysis.Duration != time.Hour {
		t.Errorf("analyzed again: %+v %v", analysis, err)
	}
	if _, err := s.analyze(t.Context(), elsewhere, probe); !errors.Is(err, refused) {
		t.Errorf("the other addon's version: %v", err)
	}
	if got := probes.Load(); got != 3 {
		t.Errorf("%d analyses, want 3", got)
	}
}

// A channel whose streams an administrator tries again forgets their
// failures, not those of the source's other channels, nor those another
// addon listed for it.
func TestRetryItemForgetsTheFailuresOfAChannel(t *testing.T) {
	t.Parallel()
	s := newService(t, &fileSource{data: make([]byte, 1000)}, "ffprobe-not-installed", nil)
	source, other, channel, elsewhere := accounts.ID{51}, accounts.ID{52}, accounts.ID{53}, accounts.ID{54}
	versions := []library.Version{
		{ID: accounts.ID{55}, Item: channel, Origin: library.Origin{Addon: source}},
		{ID: accounts.ID{56}, Item: channel, Origin: library.Origin{Addon: source}},
		{ID: accounts.ID{57}, Item: elsewhere, Origin: library.Origin{Addon: source}},
		{ID: accounts.ID{58}, Item: channel, Origin: library.Origin{Addon: other}},
	}
	for _, v := range versions {
		s.fail(v, ErrLiveDead)
	}
	s.RetryItem(source, channel)
	for i, want := range []bool{false, false, true, true} {
		if s.Failed(versions[i].ID) != want {
			t.Errorf("version %d: failed %v, want %v", i, !want, want)
		}
	}
}

// skipWithoutShell skips a test whose fake ffprobe is a shell script, which
// Windows cannot run; internal/process tests how Polyfin runs and stops
// programs there.
func skipWithoutShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake ffprobe is a shell script")
	}
}
