package playback

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/source"
)

// slowHost answers a file's headers only once the file is ready, as a link
// an addon resolves through a service that fetches the file on the first
// request: until then, a request waits for it, or for its own end.
type slowHost struct {
	data     []byte
	ready    chan struct{}
	requests atomic.Int32
}

func newSlowHost(size int) *slowHost {
	return &slowHost{data: make([]byte, size), ready: make(chan struct{})}
}

func (h *slowHost) Open(ctx context.Context, method, target string, header http.Header, _ bool) (*http.Response, error) {
	h.requests.Add(1)
	select {
	case <-h.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	request := httptest.NewRequestWithContext(ctx, method, target, nil)
	request.Header = header.Clone()
	recorder := httptest.NewRecorder()
	http.ServeContent(recorder, request, "", time.Time{}, bytes.NewReader(h.data))
	response := recorder.Result()
	response.Request = request
	return response, nil
}

// readingProbe stands for ffprobe: it reads the head of the file at target,
// through the loopback interface as ffprobe does, and finds an hour of
// video in it.
func readingProbe(_ media.Prober, ctx context.Context, target string) (media.Analysis, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return media.Analysis{}, err
	}
	request.Header.Set("Range", "bytes=0-9")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return media.Analysis{}, err
	}
	defer func() { _ = response.Body.Close() }()
	if _, err := io.Copy(io.Discard, response.Body); err != nil || response.StatusCode != http.StatusPartialContent {
		return media.Analysis{}, fmt.Errorf("the probe read HTTP %d: %v", response.StatusCode, err)
	}
	return media.Analysis{Format: "matroska", Duration: time.Hour}, nil
}

// clockAhead is a clock that a test moves forward.
type clockAhead struct{ ahead atomic.Int64 }

func (c *clockAhead) now() time.Time { return time.Now().Add(time.Duration(c.ahead.Load())) }

func (c *clockAhead) advance(d time.Duration) { c.ahead.Add(int64(d)) }

// A version whose source sent no headers in time is slow, not broken. An
// app trying again at once finds it failed, its host not asked again; a
// play once the failure's short time is over, the host ready meanwhile,
// analyzes and plays it, rather than finding it refused for 15 minutes.
func TestSlowSourcesPlayOnceTheirHostIsReady(t *testing.T) {
	t.Parallel()
	host := newSlowHost(1 << 20)
	s := newService(t, host, "ffprobe-not-installed", nil)
	s.sources.SetHeaderTimeout(200 * time.Millisecond)
	var clock clockAhead
	s.now = clock.now
	version := library.Version{ID: accounts.ID{61}, URL: "https://93.184.216.34/prepared.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}

	_, err := s.analyze(t.Context(), version, readingProbe)
	if !errors.Is(err, source.ErrNoAnswer) || source.Answer(err) != "no answer in time" {
		t.Fatalf("the first analysis: %v (%q)", err, source.Answer(err))
	}
	if !s.Failed(version.ID) || s.Failure(version.ID) == nil {
		t.Fatal("the version is not kept as failed while its host prepares the file")
	}
	// An app trying again at once is answered at once, its host not asked.
	started := time.Now()
	if _, again := s.analyze(t.Context(), version, readingProbe); again == nil || again.Error() != err.Error() {
		t.Fatalf("tried again at once: %v", again)
	}
	if took := time.Since(started); took > time.Second || host.requests.Load() != 1 {
		t.Errorf("tried again at once: %v, %d requests", took, host.requests.Load())
	}

	// A minute later the file is ready, and the source's own cooldown, half
	// a minute, is over too.
	close(host.ready)
	clock.advance(slowFailureTTL)
	src := s.OpenSource(version)
	src.Retry()
	src.Release()
	if s.Failed(version.ID) {
		t.Fatal("the version is still skipped")
	}
	analysis, err := s.analyze(t.Context(), version, readingProbe)
	if err != nil || analysis.Duration != time.Hour {
		t.Fatalf("the play once the host is ready: %+v, %v", analysis, err)
	}
	if s.Failed(version.ID) {
		t.Error("the version that played is kept as failed")
	}
}

// What tells of the version rather than of a slow host stays its failure
// for 15 minutes, as before: a refusal, a host error, a file that is no
// video.
func TestOtherFailuresAreKeptAsLongAsBefore(t *testing.T) {
	t.Parallel()
	notMedia := fmt.Errorf("%w: no stream found", media.ErrNotMedia)
	for _, tc := range []struct {
		name   string
		opener source.Opener
		probe  func(media.Prober, context.Context, string) (media.Analysis, error)
	}{
		{"refused", &fakeSource{status: http.StatusNotFound}, readingProbe},
		{"host error", &fakeSource{status: http.StatusInternalServerError}, readingProbe},
		{"no video", &fileSource{data: make([]byte, 1<<20)}, func(media.Prober, context.Context, string) (media.Analysis, error) {
			return media.Analysis{}, notMedia
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newService(t, tc.opener, "ffprobe-not-installed", nil)
			var clock clockAhead
			s.now = clock.now
			version := library.Version{ID: accounts.ID{62}, URL: "https://93.184.216.34/movie.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
			_, err := s.analyze(t.Context(), version, tc.probe)
			if err == nil || slow(err) {
				t.Fatalf("the analysis: %v", err)
			}
			clock.advance(slowFailureTTL + time.Second)
			if !s.Failed(version.ID) {
				t.Errorf("forgotten after %v: %v", slowFailureTTL, err)
			}
		})
	}
}

// The check before a player is sent to a source keeps a host that took
// the request and sent no headers within the check's time as failed for a
// minute only, and why. One that could not be reached at all, its
// connection not made in time, stays failed for 15 minutes, as the source
// cache keeps it.
func TestChecksOutOfTimeAreKeptBriefly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		dialed bool
		slow   bool
	}{
		{"no headers", true, true},
		{"unreachable", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newService(t, unansweredCheck{dialed: tc.dialed}, "ffprobe-not-installed", nil)
			var clock clockAhead
			s.now = clock.now
			version := library.Version{ID: accounts.ID{63}, URL: "https://93.184.216.34/movie.mkv"}
			// The check's 10 seconds, shortened: they run out as the request's
			// deadline does.
			ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
			defer cancel()
			_, err := s.check(ctx, version)
			if err == nil || errors.Is(err, source.ErrNoAnswer) != tc.slow {
				t.Fatalf("the check: %v", err)
			}
			if tc.slow && (!errors.Is(err, ErrSourceUnavailable) || !errors.Is(s.Failure(version.ID), source.ErrNoAnswer)) {
				t.Fatalf("the check: %v, kept: %v", err, s.Failure(version.ID))
			}
			clock.advance(slowFailureTTL)
			if s.Failed(version.ID) == tc.slow {
				t.Errorf("failed after a minute: %v", s.Failed(version.ID))
			}
		})
	}
}

// unansweredCheck answers no request: its requests end with their
// deadline, once sent when dialed, else while connecting.
type unansweredCheck struct{ dialed bool }

func (u unansweredCheck) Open(ctx context.Context, method, target string, _ http.Header, _ bool) (*http.Response, error) {
	<-ctx.Done()
	err := ctx.Err()
	if !u.dialed {
		err = &net.OpError{Op: "dial", Net: "tcp", Err: err}
	}
	return nil, &url.Error{Op: method, URL: target, Err: err}
}

// timedProbe is readingProbe within the prober's timeout, as ffprobe runs.
func timedProbe(p media.Prober, ctx context.Context, target string) (media.Analysis, error) {
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()
	return readingProbe(p, ctx, target)
}

// An analysis whose own time is shorter than the wait for the source's
// headers, as Maximum time to analyze a version may be, runs out first on
// a link that never answered: that link is slow, not broken, as if its
// headers had not come in time.
func TestAnalysesOutOfTimeBeforeTheHeadersAreSlow(t *testing.T) {
	t.Parallel()
	host := newSlowHost(1 << 20)
	s := newService(t, host, "ffprobe-not-installed", nil)
	s.sources.SetHeaderTimeout(2 * time.Second)
	settings := s.settings
	s.settings = func() accounts.Settings {
		current := settings()
		current.AnalysisTimeout = 1
		return current
	}
	var clock clockAhead
	s.now = clock.now
	version := library.Version{ID: accounts.ID{64}, URL: "https://93.184.216.34/prepared.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
	_, err := s.analyze(t.Context(), version, timedProbe)
	if !errors.Is(err, context.DeadlineExceeded) || !slow(err) {
		t.Fatalf("the analysis: %v", err)
	}
	if !s.Failed(version.ID) {
		t.Fatal("not kept as failed")
	}
	clock.advance(slowFailureTTL)
	if s.Failed(version.ID) {
		t.Errorf("failed after a minute: %v", s.Failure(version.ID))
	}
}

// stoppingHost answers a file's first request, then no other: a host that
// stops answering while the file plays.
type stoppingHost struct {
	data     []byte
	answered atomic.Bool
}

func (h *stoppingHost) Open(ctx context.Context, method, target string, header http.Header, _ bool) (*http.Response, error) {
	if h.answered.Swap(true) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	request := httptest.NewRequestWithContext(ctx, method, target, nil)
	request.Header = header.Clone()
	recorder := httptest.NewRecorder()
	http.ServeContent(recorder, request, "", time.Time{}, bytes.NewReader(h.data))
	response := recorder.Result()
	response.Request = request
	return response, nil
}

// A host that answered the file, then sends no headers for it as a play
// reads on, stopped answering: it is not preparing the file, and the
// version stays failed for 15 minutes, as before.
func TestHostsThatStopAnsweringAreKeptAsLongAsBefore(t *testing.T) {
	t.Parallel()
	host := &stoppingHost{data: make([]byte, 32<<20)}
	s := newService(t, host, "ffprobe-not-installed", nil)
	s.sources.SetHeaderTimeout(200 * time.Millisecond)
	var clock clockAhead
	s.now = clock.now
	version := library.Version{ID: accounts.ID{65}, URL: "https://93.184.216.34/movie.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
	src := s.OpenSource(version)
	defer src.Release()
	if _, err := src.ReadAt(t.Context(), make([]byte, 10), 0); err != nil {
		t.Fatal(err)
	}
	// Further on, as a seek: a new request, which gets no headers.
	if _, err := src.ReadAt(t.Context(), make([]byte, 10), 24<<20); !errors.Is(err, source.ErrNoAnswer) {
		t.Fatalf("the read further on: %v", err)
	}
	// As the play's watch keeps it.
	s.watchSource(version, src, make(chan struct{}))
	clock.advance(slowFailureTTL)
	if !s.Failed(version.ID) {
		t.Error("forgotten after a minute")
	}
}

// A version relayed to a player, whose host takes the request and sends no
// headers, fails it with a 502 once the source cache's wait for headers is
// over, rather than holding it until the player gives up, and is passed
// over a while, as a check before a redirect would: a player trying again
// for the title alone gets another version.
func TestRelayedSourcesWithoutHeadersFailInTime(t *testing.T) {
	t.Parallel()
	host := newSlowHost(1 << 20)
	s := newService(t, host, "ffprobe-not-installed", nil)
	s.sources.SetHeaderTimeout(200 * time.Millisecond)
	version := library.Version{ID: accounts.ID{65}, URL: "https://93.184.216.34/prepared.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	request.Header.Set("Range", "bytes=0-")
	recorder := httptest.NewRecorder()
	started := time.Now()
	err := s.Serve(recorder, request, version, Delivery{Relay: true, ContentType: "video/x-matroska"})
	if !errors.Is(err, source.ErrNoAnswer) || recorder.Code != http.StatusBadGateway {
		t.Fatalf("after %v: %d, %v", time.Since(started), recorder.Code, err)
	}
	if !s.Failed(version.ID) {
		t.Error("the version is not passed over")
	}
}

// A version relayed through the source cache whose source fails, as a
// host refusing it or a torrent that does not start, is passed over a
// while, as when a play meets the failure: a player trying again for the
// title alone gets another version rather than the same failure.
func TestRelayedSourcesThatFailArePassedOver(t *testing.T) {
	t.Parallel()
	s := newService(t, &fakeSource{status: http.StatusInternalServerError}, "ffprobe-not-installed", nil)
	version := library.Version{ID: accounts.ID{66}, URL: "https://93.184.216.34/broken.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
	s.analyses.Put(version.ID, media.Analysis{Duration: time.Hour, Size: 1 << 20, Format: "matroska,webm"})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Range", "bytes=0-")
	recorder := httptest.NewRecorder()
	if err := s.Serve(recorder, request, version, Delivery{Relay: true}); err == nil || recorder.Code != http.StatusBadGateway {
		t.Fatalf("%d, %v", recorder.Code, err)
	}
	if !s.Failed(version.ID) {
		t.Error("the version is not passed over")
	}
}

// cutSource serves its file once, cut after cut bytes, then refuses it, as
// a host that fails partway through a play.
type cutSource struct {
	fileSource
	cut int64
}

func (c *cutSource) Open(ctx context.Context, method, target string, header http.Header, confined bool) (*http.Response, error) {
	if c.count.Load() > 0 {
		c.count.Add(1)
		return &http.Response{StatusCode: http.StatusInternalServerError, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	}
	response, err := c.fileSource.Open(ctx, method, target, header, confined)
	if err == nil {
		response.Body = io.NopCloser(io.MultiReader(io.LimitReader(response.Body, c.cut), errorReader{io.ErrUnexpectedEOF}))
	}
	return response, err
}

type errorReader struct{ err error }

func (r errorReader) Read([]byte) (int, error) { return 0, r.err }

// A relayed source that fails once it sent some of the file, or that sends
// no headers for a request further into it, as a play under way seeks,
// marks nothing: the version played, and the play's next requests, as its
// next plays, keep it.
func TestRelayedSourcesFailingPastTheStartAreKept(t *testing.T) {
	t.Parallel()
	host := &cutSource{fileSource: fileSource{data: make([]byte, 8<<20)}, cut: 2 << 20}
	s := newService(t, host, "ffprobe-not-installed", nil)
	cut := library.Version{ID: accounts.ID{67}, URL: "https://93.184.216.34/cut.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
	s.analyses.Put(cut.ID, media.Analysis{Duration: time.Hour, Size: int64(len(host.data)), Format: "matroska,webm"})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Range", "bytes=0-")
	recorder := httptest.NewRecorder()
	if err := s.Serve(recorder, request, cut, Delivery{Relay: true}); err == nil || recorder.Body.Len() == 0 {
		t.Fatalf("the cut play: %d, %d bytes, %v", recorder.Code, recorder.Body.Len(), err)
	}
	if s.Failed(cut.ID) {
		t.Error("a source failing once it sent the file is passed over")
	}

	slow := newSlowHost(1 << 20)
	t.Cleanup(func() { close(slow.ready) })
	s = newService(t, slow, "ffprobe-not-installed", nil)
	s.sources.SetHeaderTimeout(200 * time.Millisecond)
	seeked := library.Version{ID: accounts.ID{68}, URL: "https://93.184.216.34/prepared.mkv", Origin: library.Origin{Addon: accounts.ID{9}}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request = httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	request.Header.Set("Range", "bytes=1000-")
	recorder = httptest.NewRecorder()
	if err := s.Serve(recorder, request, seeked, Delivery{Relay: true}); !errors.Is(err, source.ErrNoAnswer) || recorder.Code != http.StatusBadGateway {
		t.Fatalf("the seek: %d, %v", recorder.Code, err)
	}
	if s.Failed(seeked.ID) {
		t.Error("a seek with no headers passes the version over")
	}
}
