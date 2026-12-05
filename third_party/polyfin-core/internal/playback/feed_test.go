package playback

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/process"
)

// tsChunk is 16 MPEG-TS packets.
var tsChunk = func() []byte {
	packet := make([]byte, tsPacket)
	packet[0] = 0x47
	return bytes.Repeat(packet, 16)
}()

// liveSource answers like an IPTV provider: each address behaves as its
// path says, and it counts the connections open.
type liveSource struct {
	// interval paces the bytes of TS streams; zero sends them at once.
	interval time.Duration
	// refuse answers 429 to so many opens first.
	refuse int
	// closing, when set, holds each stream's connection, its request
	// ended, until it is closed in turn: a connection slow to close.
	closing chan struct{}
	// more paces the streams of "paced" addresses: each sends enough at
	// once for readers to start, then as many chunks as each value on
	// more asks for, telling sent once they were read, and nothing else.
	more chan int
	sent chan struct{}
	// late holds the first bytes of "late" addresses, which answer at
	// once, until it is closed: a proxy that answers before it has
	// buffered the channel.
	late chan struct{}

	mu     sync.Mutex
	open   int
	opened int
	most   int
}

func (l *liveSource) Open(ctx context.Context, _, target string, _ http.Header, _ bool) (*http.Response, error) {
	l.mu.Lock()
	l.opened++
	if l.refuse > 0 {
		l.refuse--
		l.mu.Unlock()
		return answer(http.StatusTooManyRequests, "text/plain", strings.NewReader("max connections")), nil
	}
	l.mu.Unlock()
	name := target[strings.LastIndexByte(target, '/')+1:]
	switch {
	case strings.HasPrefix(name, "html"):
		return answer(http.StatusOK, "text/html", strings.NewReader("<html>"+strings.Repeat("x", 5000)+"</html>")), nil
	case strings.HasPrefix(name, "missing"):
		return answer(http.StatusNotFound, "application/json", strings.NewReader(`{"error":"no such stream"}`)), nil
	case strings.HasPrefix(name, "empty"):
		return answer(http.StatusOK, "video/mp2t", strings.NewReader("")), nil
	case strings.HasPrefix(name, "forbidden"):
		return answer(http.StatusForbidden, "text/plain", strings.NewReader("max connections reached")), nil
	case strings.HasPrefix(name, "unavailable"):
		return answer(http.StatusServiceUnavailable, "application/json", strings.NewReader(`{"error":"all connections in use"}`)), nil
	case strings.HasPrefix(name, "garbage"):
		return answer(http.StatusOK, "video/mp2t", bytes.NewReader(bytes.Repeat([]byte{1, 2, 3, 4}, 512))), nil
	case strings.HasPrefix(name, "playlist"):
		return answer(http.StatusOK, "application/vnd.apple.mpegurl", strings.NewReader("#EXTM3U\n#EXTINF:2,\nsegment.ts\n")), nil
	case strings.HasPrefix(name, "silent"):
		return l.stream(ctx, 0), nil
	case strings.HasPrefix(name, "stall"):
		return l.stream(ctx, 64), nil
	case strings.HasPrefix(name, "reset"):
		return answer(http.StatusOK, "video/mp2t", io.MultiReader(bytes.NewReader(bytes.Repeat(tsChunk, 4)), failing{})), nil
	case strings.HasPrefix(name, "paced"):
		return l.paced(ctx), nil
	case strings.HasPrefix(name, "ending"):
		// What readers start from, then the end of the stream, as a
		// source ending it: the feed ends by itself.
		return l.counted(ctx, io.NopCloser(bytes.NewReader(bytes.Repeat(tsChunk, keyframeWait/len(tsChunk)+1)))), nil
	case strings.HasPrefix(name, "late"):
		response := l.stream(ctx, -1)
		body := response.Body
		response.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(heldUntil(ctx, l.late), body), body}
		return response, nil
	default:
		return l.stream(ctx, -1), nil
	}
}

type failing struct{}

func (failing) Read([]byte) (int, error) { return 0, errors.New("connection reset by peer") }

func answer(status int, contentType string, body io.Reader) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(body)}
}

// heldUntil reads nothing until released is closed, or ctx ends.
func heldUntil(ctx context.Context, released <-chan struct{}) io.Reader {
	return readerFunc(func([]byte) (int, error) {
		select {
		case <-released:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
		return 0, io.EOF
	})
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// stream answers an MPEG-TS stream sending chunks chunks, then nothing
// (keeping the connection open); -1 sends forever. It counts as open until
// its request ends, which closes it.
func (l *liveSource) stream(ctx context.Context, chunks int) *http.Response {
	reader, writer := io.Pipe()
	go func() {
		defer writer.Close()
		for n := 0; chunks < 0 || n < chunks; n++ {
			if _, err := writer.Write(tsChunk); err != nil {
				return
			}
			if l.interval > 0 {
				time.Sleep(l.interval)
			}
		}
		<-ctx.Done()
	}()
	return l.counted(ctx, reader)
}

// counted answers an MPEG-TS stream's body, counted as open until its
// request ends or the body is closed, which closes it, as an HTTP
// response's body closes its connection.
func (l *liveSource) counted(ctx context.Context, reader io.ReadCloser) *http.Response {
	l.mu.Lock()
	l.open++
	l.most = max(l.most, l.open)
	l.mu.Unlock()
	body := &countedBody{ReadCloser: reader, close: func() {
		if l.closing != nil {
			<-l.closing
		}
		l.mu.Lock()
		l.open--
		l.mu.Unlock()
	}}
	context.AfterFunc(ctx, func() { _ = body.Close() })
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"video/mp2t"}}, Body: body}
}

// paced answers an MPEG-TS stream the test paces (see liveSource.more),
// counted as open until its request ends.
func (l *liveSource) paced(ctx context.Context) *http.Response {
	reader, writer := io.Pipe()
	go func() {
		defer writer.Close()
		send := func(chunks int) bool {
			for range chunks {
				if _, err := writer.Write(tsChunk); err != nil {
					return false
				}
			}
			return true
		}
		// Readers start without a keyframe once that much came.
		if !send(keyframeWait/len(tsChunk) + 1) {
			return
		}
		for {
			select {
			case chunks := <-l.more:
				if !send(chunks) {
					return
				}
				l.sent <- struct{}{}
			case <-ctx.Done():
				return
			}
		}
	}()
	return l.counted(ctx, reader)
}

// countedBody stops counting its connection when closed, then closes it:
// its reader sees it end once it no longer counts, as a connection is
// closed before its reads fail.
type countedBody struct {
	io.ReadCloser
	once  sync.Once
	close func()
}

func (b *countedBody) Close() error {
	b.once.Do(b.close)
	return b.ReadCloser.Close()
}

func (l *liveSource) counts() (open, opened, most int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.open, l.opened, l.most
}

// shortLiveTimes are the times of live streams in tests.
var shortLiveTimes = liveTimes{grace: 200 * time.Millisecond, stall: 300 * time.Millisecond, answer: time.Second,
	body: 400 * time.Millisecond, slotWait: 2 * time.Second}

// liveService returns a service with shortLiveTimes.
func liveService(t *testing.T, opener *liveSource, ffprobe string) *Service {
	t.Helper()
	s := newService(t, opener, ffprobe, nil)
	s.feeds.times = shortLiveTimes
	return s
}

func channelVersion(n byte, name string, source accounts.ID) library.Version {
	return library.Version{ID: accounts.ID{n}, URL: "http://10.0.0.1/live/" + name, Origin: library.Origin{Addon: source}}
}

// eventually waits for cond, failing after a second.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A channel's stream is read through one connection however many read it:
// the analysis, FFmpeg, players. It stays open a moment after the last
// reader left, so that a quick return finds it, then closes.
func TestLiveStreamsShareOneConnection(t *testing.T) {
	t.Parallel()
	src := &liveSource{interval: time.Millisecond}
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, runs := fakeProbe(t, string(probe), false)
	s := liveService(t, src, path)
	// Its readers wait for the stream's first keyframeWait bytes, a second
	// at this pace: bytes late meanwhile, slowed by the race detector or
	// other tests, must not end it as stalled.
	s.feeds.times.stall = time.Minute
	version := channelVersion(1, "1.ts", accounts.ID{9})
	if _, err := s.AnalyzeLive(t.Context(), version); err != nil {
		t.Fatal(err)
	}
	first, err := s.openFeed(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.openFeed(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []*feedReader{first, second} {
		buf := make([]byte, 4096)
		if n, err := io.ReadFull(r, buf); err != nil || buf[0] != 0x47 {
			t.Fatalf("reading the feed: %d %v", n, err)
		}
	}
	if open, opened, _ := src.counts(); open != 1 || opened != 1 || runs() != 1 {
		t.Errorf("connections open %d, opened %d, analyses %d: want one connection for all", open, opened, runs())
	}
	left := time.Now()
	_ = first.Close()
	_ = second.Close()
	eventually(t, "the connection to close after the grace", func() bool { open, _, _ := src.counts(); return open == 0 })
	if waited := time.Since(left); waited < shortLiveTimes.grace {
		t.Errorf("the connection closed %s after the last reader left, before its grace", waited)
	}
}

// A reader that joins a stream as its grace runs out keeps it open: the
// stream closes once no one reads it, never under a reader that joined.
func TestAStreamJoinedAsItsGraceRunsOutStaysOpen(t *testing.T) {
	t.Parallel()
	src := &liveSource{interval: 5 * time.Millisecond}
	s := liveService(t, src, "ffprobe-not-installed")
	s.feeds.times.stall = time.Minute
	version := channelVersion(1, "1.ts", accounts.ID{})
	left, err := s.openFeed(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	// A start finds the stream, as openFeed does, as its last reader
	// leaves; the streams' lock, held until it joins, keeps closing the
	// stream waiting once its grace ran out.
	s.feeds.mu.Lock()
	f := s.feeds.feeds[version.ID]
	_ = left.Close()
	time.Sleep(2 * shortLiveTimes.grace)
	joined := f.join(t.Context(), accounts.ID{})
	s.feeds.mu.Unlock()
	if joined == nil {
		t.Fatal("the running stream took no reader")
	}
	// Closing the stream had its turn.
	time.Sleep(2 * shortLiveTimes.grace)
	if open, opened, _ := src.counts(); open != 1 || opened != 1 || f.finished() {
		t.Errorf("connections open %d, opened %d: the stream closed under the reader that joined it", open, opened)
	}
	_ = joined.Close()
	eventually(t, "the connection to close once its reader left", func() bool { open, _, _ := src.counts(); return open == 0 })
}

// Each kind of dead answer fails within a second, before any analysis,
// classified as the stream health records it; a silent source within the
// time given to its first bytes.
func TestDeadLiveStreamsFailAtOnce(t *testing.T) {
	t.Parallel()
	path, runs := fakeProbe(t, "{}", false)
	s := liveService(t, &liveSource{}, path)
	var mu sync.Mutex
	reported := map[accounts.ID]string{}
	s.LiveSources(nil, func(_ context.Context, version library.Version, failure string) {
		mu.Lock()
		reported[version.ID] = failure
		mu.Unlock()
	})
	for n, tc := range []struct {
		name, failure string
		within        time.Duration
	}{
		{"html", LiveDead, time.Second},
		{"missing", LiveDead, time.Second},
		{"empty", LiveDead, time.Second},
		{"forbidden", LiveRefused, time.Second},
		{"garbage", LiveDead, time.Second},
		{"silent", LiveTimeout, shortLiveTimes.answer + time.Second},
	} {
		version := channelVersion(byte(n+1), tc.name+".ts", accounts.ID{})
		started := time.Now()
		_, err := s.AnalyzeLive(t.Context(), version)
		took := time.Since(started)
		if LiveFailure(err) != tc.failure || took > tc.within {
			t.Errorf("%s: %v (%s) after %s, want %s within %s", tc.name, err, LiveFailure(err), took, tc.failure, tc.within)
		}
		mu.Lock()
		if reported[version.ID] != tc.failure {
			t.Errorf("%s: reported %q", tc.name, reported[version.ID])
		}
		mu.Unlock()
		// A source that answered no live stream is not tried again for a
		// while; one that refused or sent nothing in time is at the next
		// start, its health deciding whether it is left out.
		if failed := s.Failed(version.ID); failed != (tc.failure == LiveDead) {
			t.Errorf("%s: remembered as failed: %v", tc.name, failed)
		}
	}
	if runs() != 0 {
		t.Errorf("ffprobe ran %d times for dead streams", runs())
	}
}

// A source that answers at once but sends its first bytes later, as a
// proxy does while it buffers the channel for its first viewer, plays when
// they come within the time the source has to answer, however long after
// its answer.
func TestLateFirstBytesStillPlay(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, _ := fakeProbe(t, string(probe), false)
	src := &liveSource{late: make(chan struct{})}
	s := newService(t, src, path, nil)
	s.feeds.times = liveTimes{grace: 200 * time.Millisecond, stall: time.Minute, answer: time.Minute, body: 100 * time.Millisecond,
		slotWait: 2 * time.Second}
	analyzed := make(chan error, 1)
	go func() {
		_, err := s.AnalyzeLive(t.Context(), channelVersion(1, "late.ts", accounts.ID{9}))
		analyzed <- err
	}()
	// Well past the time bytes have once the source answered, they are
	// still waited for.
	time.Sleep(time.Second)
	select {
	case err := <-analyzed:
		t.Fatalf("the analysis ended before the first bytes came: %v", err)
	default:
	}
	close(src.late)
	if err := <-analyzed; err != nil {
		t.Errorf("a stream whose first bytes came late: %v", err)
	}
}

// A stream that stops sending ends its feed after feedStall, and one cut
// mid-stream ends it at once: readers see the end rather than wait.
func TestStalledAndCutStreamsEndTheirFeed(t *testing.T) {
	t.Parallel()
	s := liveService(t, &liveSource{}, "ffprobe-not-installed")
	for n, name := range []string{"stall.ts", "reset.ts"} {
		reader, err := s.openFeed(t.Context(), channelVersion(byte(n+1), name, accounts.ID{}))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := io.Copy(io.Discard, reader)
			done <- err
		}()
		select {
		case err := <-done:
			if name == "stall.ts" && !errors.Is(err, ErrLiveTimeout) {
				t.Errorf("%s: %v, want a timeout", name, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s: the reader still waits", name)
		}
		_ = reader.Close()
	}
}

// A reader that falls further behind than the feed keeps is dropped; the
// others read on. The source moves on only when the test says, so neither
// reader's speed matters.
func TestSlowReadersAreDropped(t *testing.T) {
	t.Parallel()
	src := &liveSource{more: make(chan int), sent: make(chan struct{})}
	s := liveService(t, src, "ffprobe-not-installed")
	// The source pauses as long as the test takes between what it sends.
	s.feeds.times.stall = time.Minute
	version := channelVersion(1, "paced.ts", accounts.ID{})
	slow, err := s.openFeed(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	// The slow reader starts at the stream's start, then stops reading.
	if _, err := slow.Read(make([]byte, tsPacket)); err != nil {
		t.Fatalf("the slow reader's start: %v", err)
	}
	fast, err := s.openFeed(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	// The stream moves on by more than the feed keeps.
	src.more <- feedBuffer/len(tsChunk) + 1
	<-src.sent
	if _, err := io.CopyN(io.Discard, fast, feedJoin/2); err != nil {
		t.Fatalf("the fast reader: %v", err)
	}
	if _, err := io.ReadAll(slow); !errors.Is(err, ErrSlowReader) {
		t.Errorf("the slow reader: %v, want it dropped", err)
	}
	_ = fast.Close()
}

// A source that plays one stream at a time: a user switching channels
// replaces their own stream, idle ones are closed first, and another
// user's stream is never taken: the new one is refused at once.
func TestSourceConnectionsAreKept(t *testing.T) {
	t.Parallel()
	source := accounts.ID{7}
	src := &liveSource{interval: 5 * time.Millisecond}
	s := liveService(t, src, "ffprobe-not-installed")
	s.LiveSources(func(_ context.Context, id accounts.ID) (iptv.Limit, error) {
		if id == source {
			return iptv.Limit{Connections: 1}, nil
		}
		return iptv.Limit{}, nil
	}, nil)
	alice, bob := ForUser(t.Context(), accounts.ID{1}), ForUser(t.Context(), accounts.ID{2})
	first, err := s.openFeed(alice, channelVersion(1, "1.ts", source))
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.openFeed(alice, channelVersion(2, "2.ts", source))
	if err != nil {
		t.Fatalf("switching channels: %v", err)
	}
	if _, err := first.Read(make([]byte, 10)); !errors.Is(err, ErrSlotsInUse) {
		t.Errorf("the replaced stream: %v", err)
	}
	if _, err := s.openFeed(bob, channelVersion(3, "3.ts", source)); !errors.Is(err, ErrSlotsInUse) || LiveFailure(err) != LiveRefused {
		t.Errorf("another user's channel: %v, want refused", err)
	}
	// Once alice left, her stream waiting out its grace makes room.
	_ = second.Close()
	third, err := s.openFeed(bob, channelVersion(3, "3.ts", source))
	if err != nil {
		t.Fatalf("after the other stream was left: %v", err)
	}
	_ = third.Close()
	if _, _, most := src.counts(); most != 1 {
		t.Errorf("%d connections at once, want 1", most)
	}
}

// A stream closed at the end of its grace keeps its connection until it is
// closed, and the source counts it meanwhile: another stream of the source
// waits for it rather than opening a second connection.
func TestAStreamWaitsForAConnectionStillClosing(t *testing.T) {
	t.Parallel()
	source := accounts.ID{7}
	closing := make(chan struct{})
	src := &liveSource{interval: 5 * time.Millisecond, closing: closing}
	s := liveService(t, src, "ffprobe-not-installed")
	s.LiveSources(func(context.Context, accounts.ID) (iptv.Limit, error) { return iptv.Limit{Connections: 1}, nil }, nil)
	first := channelVersion(1, "1.ts", source)
	left, err := s.openFeed(ForUser(t.Context(), accounts.ID{1}), first)
	if err != nil {
		t.Fatal(err)
	}
	_ = left.Close()
	eventually(t, "the end of the stream's grace", func() bool {
		s.feeds.mu.Lock()
		defer s.feeds.mu.Unlock()
		return s.feeds.feeds[first.ID] == nil
	})
	release := sync.OnceFunc(func() { close(closing) })
	defer release()
	time.AfterFunc(100*time.Millisecond, release)
	next, err := s.openFeed(ForUser(t.Context(), accounts.ID{2}), channelVersion(2, "2.ts", source))
	if err != nil {
		t.Fatalf("the next stream: %v", err)
	}
	_ = next.Close()
	if _, _, most := src.counts(); most != 1 {
		t.Errorf("%d connections at once, want 1", most)
	}
}

// A provider still counting the connection Polyfin just closed refuses
// the next one for a moment: the open is tried again.
func TestAnOpenRefusedAfterARoomWasMadeIsTriedAgain(t *testing.T) {
	t.Parallel()
	source := accounts.ID{7}
	src := &liveSource{interval: 5 * time.Millisecond}
	s := liveService(t, src, "ffprobe-not-installed")
	s.LiveSources(func(context.Context, accounts.ID) (iptv.Limit, error) { return iptv.Limit{Connections: 1}, nil }, nil)
	ctx := ForUser(t.Context(), accounts.ID{1})
	first, err := s.openFeed(ctx, channelVersion(1, "1.ts", source))
	if err != nil {
		t.Fatal(err)
	}
	_ = first.Close()
	src.mu.Lock()
	src.refuse = 1
	src.mu.Unlock()
	second, err := s.openFeed(ctx, channelVersion(2, "2.ts", source))
	if err != nil {
		t.Fatalf("the refused open was not tried again: %v", err)
	}
	_ = second.Close()
}

// A source of unknown limit that refuses a stream while another, read by
// no one, waits out its grace has that one closed, and is asked again.
func TestARefusalClosesStreamsNoOneReads(t *testing.T) {
	t.Parallel()
	source := accounts.ID{7}
	src := &liveSource{interval: 5 * time.Millisecond}
	s := liveService(t, src, "ffprobe-not-installed")
	s.feeds.times.grace = time.Minute
	ctx := ForUser(t.Context(), accounts.ID{1})
	first, err := s.openFeed(ctx, channelVersion(1, "1.ts", source))
	if err != nil {
		t.Fatal(err)
	}
	_ = first.Close()
	src.mu.Lock()
	src.refuse = 1
	src.mu.Unlock()
	second, err := s.openFeed(ctx, channelVersion(2, "2.ts", source))
	if err != nil {
		t.Fatalf("refused while an idle stream was kept: %v", err)
	}
	_ = second.Close()
	s.feeds.mu.Lock()
	_, kept := s.feeds.feeds[channelVersion(1, "1.ts", source).ID]
	s.feeds.mu.Unlock()
	if kept {
		t.Error("the idle stream was kept")
	}
}

// What a channel's stream holds is kept: the next start, even after a
// restart, needs neither the source nor ffprobe.
func TestLiveShapesAreKept(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, runs := fakeProbe(t, string(probe), false)
	src := &liveSource{interval: 5 * time.Millisecond}
	s := liveService(t, src, path)
	version := channelVersion(1, "1.ts", accounts.ID{})
	first, err := s.AnalyzeLive(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := New(s.db, src, path, s.signer, s.sources, s.segments, nil, s.logger, s.settings)
	if err != nil {
		t.Fatal(err)
	}
	restarted.feeds.times = shortLiveTimes
	defer restarted.Close()
	_, opened, _ := src.counts()
	again, err := restarted.AnalyzeLive(t.Context(), version)
	if _, now, _ := src.counts(); err != nil || now != opened || runs() != 1 || len(again.Streams) != len(first.Streams) {
		t.Errorf("after a restart: %v, opens %d → %d, analyses %d", err, opened, now, runs())
	}
	// A shape found wrong is analyzed again.
	restarted.forgetShape(t.Context(), version.ID)
	if _, err := restarted.AnalyzeLive(t.Context(), version); err != nil || runs() != 2 {
		t.Errorf("after forgetting it: %v, analyses %d", err, runs())
	}
}

// An HLS playlist has no feed: it is told apart at its first bytes and
// relayed file by file.
func TestPlaylistsHaveNoFeed(t *testing.T) {
	t.Parallel()
	s := liveService(t, &liveSource{}, "ffprobe-not-installed")
	version := channelVersion(1, "playlist.m3u8", accounts.ID{})
	if _, err := s.openFeed(t.Context(), version); !errors.Is(err, errManifest) {
		t.Fatalf("a playlist: %v", err)
	}
	if !s.manifest(version.ID) {
		t.Errorf("the playlist is not remembered as one")
	}
}

// generatedTS encodes 4 seconds of padded video with a keyframe every second and
// audio, as MPEG-TS, with FFmpeg; without indicator, the random access
// indicators are cleared so that keyframes are found by their NAL units.
func generatedTS(t *testing.T, codec string, indicator bool) []byte {
	t.Helper()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	out := filepath.Join(t.TempDir(), "live.ts")
	command := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=25:duration=4",
		"-f", "lavfi", "-i", "sine=duration=4", "-c:v", codec, "-g", "25", "-bf", "0", "-pix_fmt", "yuv420p", "-c:a", "aac",
		// Padded to 1.5 MB a second, so that feedJoin spans several keyframes.
		"-muxrate", "12M",
		"-f", "mpegts", out)
	if output, err := command.CombinedOutput(); err != nil {
		if codec != "libx264" {
			t.Logf("%s cannot be encoded here: %v %s", codec, err, output)
			return nil
		}
		t.Fatalf("encoding: %v %s", err, output)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !indicator {
		for at := 0; at+tsPacket <= len(data); at += tsPacket {
			if p := data[at:]; p[3]&0x20 != 0 && p[4] > 0 {
				p[5] &^= 0x40
			}
		}
	}
	return data
}

// tsPID is the PID of the packet at at.
func tsPID(data []byte, at int64) int {
	return int(data[at+1]&0x1f)<<8 | int(data[at+2])
}

// tsVideo is the PID FFmpeg's muxer gives the first video.
const tsVideo = 0x100

// indicatedKeys lists the video packets the muxer marked as random access
// points (it marks audio ones too).
func indicatedKeys(data []byte) []int64 {
	var keys []int64
	for at := 0; at+tsPacket <= len(data); at += tsPacket {
		if p := data[at:]; p[3]&0x20 != 0 && p[4] > 0 && p[5]&0x40 != 0 && tsPID(data, int64(at)) == tsVideo {
			keys = append(keys, int64(at))
		}
	}
	return keys
}

// feedOf writes data to a new feed as a source would send it: after junk
// that is no packet, in chunks of odd sizes.
func feedOf(data []byte, junk int) *feed {
	f := &feed{buf: make([]byte, feedBuffer), changed: make(chan struct{}), readers: map[*feedReader]bool{}, index: newTSIndex(),
		ready: make(chan struct{})}
	f.write(bytes.Repeat([]byte{0xff}, junk))
	for len(data) > 0 {
		n := min(1000, len(data))
		f.write(data[:n])
		data = data[n:]
	}
	return f
}

// A feed finds where a stream's keyframes start, by their random access
// indicator or, without one, by their NAL units, packets split across
// writes included.
func TestFeedsFindTheKeyframesOfTheirStream(t *testing.T) {
	t.Parallel()
	marked := generatedTS(t, "libx264", true)
	want := indicatedKeys(marked)
	if len(want) != 4 {
		t.Fatalf("the generated stream has %d keyframes, want 4", len(want))
	}
	const junk = 100
	for _, test := range []struct {
		name string
		data []byte
	}{{"indicated", marked}, {"NAL units", generatedTS(t, "libx264", false)}} {
		f := feedOf(test.data, junk)
		var got []int64
		for _, key := range f.index.keys {
			got = append(got, key-junk)
		}
		if !slices.Equal(got, want) || f.index.sync != junk {
			t.Errorf("%s: keyframes at %v (sync %d), want %v", test.name, got, f.index.sync, want)
		}
	}
	if hevc := generatedTS(t, "libx265", false); hevc != nil {
		if f := feedOf(hevc, 0); len(f.index.keys) != 4 {
			t.Errorf("HEVC: %d keyframes found by their NAL units, want 4", len(f.index.keys))
		}
	}
}

// readSome reads n bytes of a reader.
func readSome(t *testing.T, r *feedReader, n int) []byte {
	t.Helper()
	got := make([]byte, n)
	if _, err := io.ReadFull(r, got); err != nil {
		t.Fatal(err)
	}
	return got
}

// A reader joining a running feed starts with the stream's PAT and PMT,
// then the oldest keyframe the feed keeps within feedLookback of the
// latest, feedSlack short of being overwritten, which is further back than
// feedJoin; the first reader of a new feed starts at its first keyframe,
// even once more came. What it reads decodes from its first bytes, with
// FFmpeg's short probe.
func TestReadersStartAtAKeyframe(t *testing.T) {
	t.Parallel()
	data := generatedTS(t, "libx264", true)
	keys := indicatedKeys(data)
	f := feedOf(data, 0)
	r := f.join(t.Context(), accounts.ID{1})
	head := readSome(t, r, 3*tsPacket)
	// The oldest keyframe kept, feedSlack away from being overwritten.
	want := keys[slices.IndexFunc(keys, func(at int64) bool { return at >= int64(len(data))-feedBuffer+feedSlack })]
	if joined := keys[slices.IndexFunc(keys, func(at int64) bool { return at >= int64(len(data))-feedJoin })]; want >= joined {
		t.Fatalf("the generated stream keeps no keyframe before feedJoin: %d bytes", len(data))
	}
	if tsPID(head, 0) != 0 || tsPID(head, tsPacket) != f.index.pmtPID || !bytes.Equal(head[2*tsPacket:], data[want:want+tsPacket]) {
		t.Fatalf("a joining reader starts with PIDs %d, %d, then %x, want 0, %d, then the keyframe at %d", tsPID(head, 0),
			tsPID(head, tsPacket), head[2*tsPacket:2*tsPacket+8], f.index.pmtPID, want)
	}
	if r.pos != want+tsPacket {
		t.Errorf("the reader is at %d, want just past the keyframe, %d", r.pos, want+tsPacket)
	}

	// A new feed: its first reader waits for the first keyframe.
	fresh := &feed{buf: make([]byte, feedBuffer), changed: make(chan struct{}), readers: map[*feedReader]bool{}, index: newTSIndex(),
		ready: make(chan struct{})}
	first := fresh.join(t.Context(), accounts.ID{1})
	go func() {
		for rest := data; len(rest) > 0; {
			n := min(1316, len(rest))
			fresh.write(rest[:n])
			rest = rest[n:]
		}
	}()
	head = readSome(t, first, 3*tsPacket)
	if !bytes.Equal(head[2*tsPacket:], data[keys[0]:keys[0]+tsPacket]) {
		t.Fatalf("the first reader does not start at the first keyframe")
	}

	// What the joining reader read decodes with FFmpeg's short probe.
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	joined := append(slices.Clone(head[:2*tsPacket]), data[want:r.pos]...)
	joined = append(joined, readSome(t, r, len(data)-int(r.pos))...)
	file := filepath.Join(t.TempDir(), "joined.ts")
	if err := os.WriteFile(file, joined, 0o600); err != nil {
		t.Fatal(err)
	}
	args := append([]string{"-v", "error"}, shortProbe...)
	output, err := exec.Command(ffmpeg, append(args, "-i", file, "-map", "0", "-c", "copy", "-f", "null", "-")...).CombinedOutput()
	if err != nil || bytes.Contains(output, []byte("non-existing PPS")) || bytes.Contains(output, []byte("no frame")) {
		t.Errorf("a joined stream read with the short probe: %v %s", err, output)
	}
}

// A live stream whose audio comes most of a second after its video, as a
// feed joined at a keyframe of a stream FFmpeg muxed gives it, is read
// with the short probe into HLS segments at the first try: its audio is
// found in time, where half a second of probing failed ("sample rate not
// set") and the stream was read again.
func TestTheShortProbeFindsLateAudio(t *testing.T) {
	t.Parallel()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "live.ts")
	// Padded to 1.5 MB a second, as a 12 Mb/s stream.
	if output, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=25", "-itsoffset", "0.8",
		"-f", "lavfi", "-i", "sine=sample_rate=48000", "-t", "4", "-c:v", "libx264", "-g", "25", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-muxrate", "12M", "-f", "mpegts", input).CombinedOutput(); err != nil {
		t.Fatalf("encoding: %v %s", err, output)
	}
	args := append([]string{"-v", "error"}, shortProbe...)
	args = append(args, "-i", input, "-map", "0:0", "-map", "0:1", "-c", "copy", "-bsf:a", "aac_adtstoasc", "-f", "hls",
		"-hls_segment_type", "fmp4", "-hls_segment_filename", filepath.Join(dir, "%d.mp4"), filepath.ToSlash(filepath.Join(dir, "live.m3u8")))
	if output, err := exec.Command(ffmpeg, args...).CombinedOutput(); err != nil {
		t.Errorf("a stream whose audio comes late, read with the short probe: %v %s", err, output)
	}
}

// Without a keyframe in its first keyframeWait bytes, or not MPEG-TS, a
// feed's readers start feedJoin back, on a packet.
func TestReadersOfStreamsWithoutKeyframesStillStart(t *testing.T) {
	t.Parallel()
	f := feedOf(bytes.Repeat([]byte("not a stream "), 1000), 0)
	if !f.index.off {
		t.Error("a stream of no packets is indexed")
	}
	r := f.join(t.Context(), accounts.ID{1})
	if got := readSome(t, r, 4); string(got) != "not " {
		t.Errorf("read %q", got)
	}
}

// healthReports records what LiveSources' health is told, by version.
type healthReports struct {
	mu       sync.Mutex
	reported map[accounts.ID][]string
}

func (h *healthReports) tell(_ context.Context, version library.Version, failure string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.reported == nil {
		h.reported = map[accounts.ID][]string{}
	}
	h.reported[version.ID] = append(h.reported[version.ID], failure)
}

func (h *healthReports) of(version accounts.ID) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.reported[version])
}

// heldProbe writes an ffprobe stand-in that tells it started by creating
// started, then fails once released exists.
func heldProbe(t *testing.T) (path, started, released string) {
	skipWithoutShell(t)
	t.Helper()
	dir := t.TempDir()
	started, released = filepath.Join(dir, "started"), filepath.Join(dir, "released")
	script := "#!/bin/sh\ntouch " + started + "\nwhile [ ! -e " + released + " ]; do sleep 0.05; done\n" +
		"echo 'Invalid data found when processing input' >&2\nexit 1\n"
	path = filepath.Join(dir, "ffprobe")
	if err := process.WriteExecutable(path, strings.NewReader(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path, started, released
}

// A channel's start that its user replaces by another channel of a tuner
// of one tuner, while the first opens or is analyzed, is no failure of
// the stream's: its health is told nothing, so the tuner shows no problem,
// and the next start tries it again at once.
func TestAReplacedStartIsNoFailure(t *testing.T) {
	t.Parallel()
	source := accounts.ID{7}
	for _, tc := range []struct {
		name string
		// stream is the first channel's: a "late" one sends nothing until
		// it is closed.
		stream string
		// held runs an ffprobe that waits until the channel is replaced,
		// then fails.
		held bool
	}{
		{name: "opening", stream: "late1.ts"},
		{name: "analyzed", stream: "1.ts", held: true},
	} {
		src := &liveSource{late: make(chan struct{}), interval: 5 * time.Millisecond}
		probe, started, released := "ffprobe-not-installed", "", ""
		if tc.held {
			probe, started, released = heldProbe(t)
		}
		s := newService(t, src, probe, nil)
		s.feeds.times = liveTimes{grace: 200 * time.Millisecond, stall: time.Minute, answer: time.Minute, body: time.Minute,
			slotWait: 2 * time.Second}
		health := &healthReports{}
		s.LiveSources(func(context.Context, accounts.ID) (iptv.Limit, error) {
			return iptv.Limit{Connections: 1, Tuners: true}, nil
		}, health.tell)
		alice := ForUser(t.Context(), accounts.ID{1})
		first := channelVersion(1, tc.stream, source)
		analyzed := make(chan error, 1)
		go func() {
			_, err := s.AnalyzeLive(alice, first)
			analyzed <- err
		}()
		if tc.held {
			eventually(t, tc.name+": the analysis to start", func() bool { _, err := os.Stat(started); return err == nil })
		} else {
			eventually(t, tc.name+": the stream to be asked for", func() bool { _, opened, _ := src.counts(); return opened == 1 })
		}
		second, err := s.openFeed(alice, channelVersion(2, "2.ts", source))
		if err != nil {
			t.Fatalf("%s: switching channels: %v", tc.name, err)
		}
		if tc.held {
			if err := os.WriteFile(released, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := <-analyzed; !errors.Is(err, ErrSlotsInUse) {
			t.Errorf("%s: the replaced start: %v, want the tuner in use", tc.name, err)
		}
		if reported := health.of(first.ID); len(reported) > 0 {
			t.Errorf("%s: the replaced start was told as %q", tc.name, reported)
		}
		if s.Failed(first.ID) {
			t.Errorf("%s: the replaced stream is left out", tc.name)
		}
		_ = second.Close()
		close(src.late)
	}
}

// A stream analyzed before plays without being analyzed again: its health
// is told it played once it answers, as the analysis would have told, so
// that a tuner's problem clears on any play.
func TestAPlayOfAStreamAnalyzedBeforeTellsItPlayed(t *testing.T) {
	t.Parallel()
	probe, err := os.ReadFile(filepath.Join(playbackFixtures, "probes", "h264-aac-mp4.json"))
	if err != nil {
		t.Fatal(err)
	}
	path, runs := fakeProbe(t, string(probe), false)
	src := &liveSource{interval: 5 * time.Millisecond}
	s := liveService(t, src, path)
	health := &healthReports{}
	s.LiveSources(nil, health.tell)
	version := channelVersion(1, "1.ts", accounts.ID{9})
	if _, err := s.AnalyzeLive(t.Context(), version); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the analysis's connection to close", func() bool { open, _, _ := src.counts(); return open == 0 })
	if reported := health.of(version.ID); !slices.Equal(reported, []string{""}) {
		t.Fatalf("the analysis told %q", reported)
	}
	if _, err := s.AnalyzeLive(t.Context(), version); err != nil || runs() != 1 {
		t.Fatalf("the stream was analyzed again: %d runs, %v", runs(), err)
	}
	reader, err := s.openFeed(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	eventually(t, "the play to be told", func() bool { return slices.Equal(health.of(version.ID), []string{"", ""}) })
}
