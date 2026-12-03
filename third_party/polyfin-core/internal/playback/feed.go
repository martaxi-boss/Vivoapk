package playback

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/relayed"
	"github.com/moodiness/polyfin/internal/source"
)

const (
	// feedBuffer is how much of a live stream a feed keeps for its
	// readers: about 8 seconds at 6 Mb/s. A reader that falls further
	// behind is dropped rather than holding the others back.
	feedBuffer = 6 << 20
	// feedJoin is how far back in what it keeps a reader joining a running
	// feed starts at least: at the first keyframe since (see tsIndex), or
	// there on a packet when its keyframes are not known.
	feedJoin = 3 << 20
	// feedLookback is how far back, in the stream's own time, a reader
	// joining a running feed may start before feedJoin: at the oldest
	// keyframe kept within feedLookback of the latest one, as long as
	// feedSlack of the ring is left before the feed overwrites it.
	feedLookback = 6 * time.Second
	feedSlack    = 1 << 20
	// keyframeWait is how much of an MPEG-TS stream is read for its first
	// keyframe before readers start without one.
	keyframeWait = 2 << 20
	// A source must send sniffSize bytes; fewer than sniffLeast is no
	// stream.
	sniffSize  = 4 << 10
	sniffLeast = 1 << 10
	// tsPacket is the size of an MPEG-TS packet.
	tsPacket = 188
)

// liveTimes are the times of live streams.
type liveTimes struct {
	// grace is how long a feed stays open after its last reader left, so
	// that a player switching back, or FFmpeg started after the analysis,
	// finds it running.
	grace time.Duration
	// stall ends a feed that received nothing for that long: its readers
	// see the stream end, and FFmpeg reads it again.
	stall time.Duration
	// A source must answer, and send its first sniffSize bytes, within
	// answer of the request; its bytes have body at least once it answered.
	answer, body time.Duration
	// slotWait is how long an open refused right after Polyfin closed
	// another stream of the same source is tried again: providers count a
	// connection a few seconds after it closed.
	slotWait time.Duration
	// probe is how long a live stream's analysis goes on while nothing of
	// the stream comes, liveProbeCap when zero (see probeLive).
	probe time.Duration
}

// defaultLiveTimes are the times of live streams; tests shorten them.
// Providers that redirect to the stream take a few seconds to answer, more
// when busy; proxies that share a provider's stream between apps answer
// once they hold a buffer of it, which a low bitrate channel fills in ten
// seconds or more, or once they gave up a silent stream for the next one.
// answer is as long as apps wait for PlaybackInfo, which waits for the
// first bytes then analyzes them (liveProbeCap, or an HLS playlist whose
// files keep coming within answer and liveProbeCap together from the
// request: see probeLive): the Android apps' client gives a request 30
// seconds in all, and Swiftfin gives up after 20 seconds without a byte,
// which PlaybackInfo's spaces keep from happening.
var defaultLiveTimes = liveTimes{grace: 20 * time.Second, stall: 10 * time.Second, answer: 20 * time.Second, body: 3 * time.Second,
	slotWait: 5 * time.Second, probe: liveProbeCap}

// timingLocked returns the times of the service's live streams. The
// caller holds st.mu.
func (st *liveState) timingLocked() liveTimes {
	if st.times == (liveTimes{}) {
		return defaultLiveTimes
	}
	return st.times
}

// timing returns the times of the service's live streams.
func (st *liveState) timing() liveTimes {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.timingLocked()
}

// Codes of the ways a live stream failed, as iptv.ReportStream records
// them.
const (
	// LiveDead is an answer that is no live stream: an error status, a
	// web page, an empty or short body, bytes of no known container.
	LiveDead = "dead"
	// LiveRefused is a source that would not serve the stream now: 401,
	// 403, 429, 458, 503, or its connections all in use.
	LiveRefused = "refused"
	// LiveTimeout is a source from which nothing came in time.
	LiveTimeout = "timeout"
	// LiveDRM is a stream that needs a DRM Polyfin does not support, and
	// LiveKeys one its list's ClearKey keys do not decrypt (see dash.go).
	LiveDRM  = "drm"
	LiveKeys = "keys"
)

var (
	// ErrLiveDead, ErrLiveRefused and ErrLiveTimeout are the failures of a
	// live stream (see LiveFailure).
	ErrLiveDead    = errors.New("the source answered no live stream")
	ErrLiveRefused = errors.New("the source refused to serve the stream now")
	ErrLiveTimeout = errors.New("nothing came from the source in time")
	// ErrSlotsInUse reports a source whose connections Polyfin uses all,
	// for channels others watch.
	ErrSlotsInUse = fmt.Errorf("%w: all the provider's connections are in use", ErrLiveRefused)
	// ErrTunersBusy reports a tuner that answered that all its tuners are
	// in use (HDHomeRun's error 805), by Polyfin or another app.
	ErrTunersBusy = fmt.Errorf("%w: all the tuners are in use", ErrLiveRefused)
	// ErrTunersInUse is ErrSlotsInUse for a tuner, whose connections are
	// its tuners: it says so to users and in the log.
	ErrTunersInUse error = tunersInUse{}
	// ErrSlowReader reports a reader that fell behind what a feed keeps.
	ErrSlowReader = errors.New("a reader fell behind the live stream")
	// errManifest reports a stream that is an HLS playlist or a DASH
	// manifest, which has no feed: its files are relayed one by one.
	// errDASH is a DASH manifest's.
	errManifest = errors.New("the stream is an HLS playlist or a DASH manifest")
	errDASH     = fmt.Errorf("%w: a DASH manifest", errManifest)
)

// tunersInUse is ErrTunersInUse: an ErrSlotsInUse, and an ErrLiveRefused.
type tunersInUse struct{}

func (tunersInUse) Error() string {
	return ErrLiveRefused.Error() + ": all the tuners are in use by Polyfin"
}

func (tunersInUse) Is(target error) bool { return target == ErrSlotsInUse }

func (tunersInUse) Unwrap() error { return ErrLiveRefused }

// errUnavailable is an ErrLiveRefused answered by a plain 503, without
// HDHomeRun's error 805.
var errUnavailable error = unavailable{}

// unavailable is errUnavailable.
type unavailable struct{}

func (unavailable) Error() string { return ErrLiveRefused.Error() }

func (unavailable) Unwrap() error { return ErrLiveRefused }

// LiveFailure classifies an error of a live stream: LiveDead, LiveRefused,
// LiveTimeout, LiveDRM, LiveKeys, or "" for none of these.
func LiveFailure(err error) string {
	switch {
	case errors.Is(err, ErrLiveDRM):
		return LiveDRM
	case errors.Is(err, ErrLiveKeys):
		return LiveKeys
	case errors.Is(err, ErrLiveRefused):
		return LiveRefused
	case errors.Is(err, ErrLiveTimeout), errors.Is(err, context.DeadlineExceeded):
		return LiveTimeout
	case errors.Is(err, ErrLiveDead):
		return LiveDead
	}
	return ""
}

// liveState is what a Service shares of live streams: one feed per
// channel stream, the holds of replays (see Hold), the limits of the
// sources' connections, and who is told how streams answer. Its zero
// value is ready.
type liveState struct {
	mu    sync.Mutex
	feeds map[accounts.ID]*feed
	// closing holds the feeds closed whose connection is not closed yet:
	// their source still counts it (see makeRoom).
	closing map[*feed]bool
	// holds are the connections replays take, by version.
	holds map[accounts.ID]*hold
	// manifests are the streams found to be HLS playlists.
	manifests map[accounts.ID]bool
	// connections and health are set by LiveSources.
	connections func(ctx context.Context, source accounts.ID) (iptv.Limit, error)
	health      func(ctx context.Context, version library.Version, failure string)
	// times are the times of live streams, defaultLiveTimes when unset.
	times liveTimes
	// opens counts the occupants opened (see openingLocked).
	opens uint64
	// awaiting, when set, hears each makeRoom about to wait for the
	// connections of feeds closing, for tests.
	awaiting func(closing []*feed)
}

// opening is when an occupant took its source's connection: at, by the
// clock, and n, the order it did among the service's occupants, which
// tells apart two the clock gives the same time, as Windows' does within
// one of its ticks.
type opening struct {
	at time.Time
	n  uint64
}

// compare orders openings from the first to the last.
func (o opening) compare(other opening) int {
	return cmp.Or(o.at.Compare(other.at), cmp.Compare(o.n, other.n))
}

// openingLocked is the opening of an occupant opening now. The caller
// holds st.mu.
func (st *liveState) openingLocked() opening {
	st.opens++
	return opening{at: time.Now(), n: st.opens}
}

// LiveSources sets how many streams a source may play at once
// (connections, 0 for no limit, and whether its are a tuner's), and what
// is told how a channel's stream answered when opened (health; failure is
// "" when it played, iptv.TunerFailureBusy when every tuner or connection
// was in use). It is called before the service is used.
func (s *Service) LiveSources(connections func(ctx context.Context, source accounts.ID) (iptv.Limit, error),
	health func(ctx context.Context, version library.Version, failure string)) {
	s.feeds.mu.Lock()
	defer s.feeds.mu.Unlock()
	s.feeds.connections, s.feeds.health = connections, health
}

// report tells LiveSources' health how a stream answered. A tuner's plain
// 503 is busy, as its error 805 is: proxies acting as a tuner answer so
// once their connections are all in use. A start stopped or replaced as it
// opened (context.Canceled) tells nothing of the stream, and is not told.
func (s *Service) report(ctx context.Context, version library.Version, err error) {
	s.feeds.mu.Lock()
	health, connections := s.feeds.health, s.feeds.connections
	s.feeds.mu.Unlock()
	if health == nil || errors.Is(err, context.Canceled) {
		return
	}
	failure := LiveFailure(err)
	switch {
	case errors.Is(err, ErrSlotsInUse), errors.Is(err, ErrTunersBusy):
		failure = iptv.TunerFailureBusy
	case errors.Is(err, errUnavailable) && connections != nil:
		if limit, err := connections(ctx, version.Origin.Addon); err == nil && limit.Tuners {
			failure = iptv.TunerFailureBusy
		}
	case err != nil && failure == "":
		failure = LiveDead
	}
	health(context.WithoutCancel(ctx), version, failure)
}

// manifest reports whether a stream was found to be an HLS playlist.
func (s *Service) manifest(version accounts.ID) bool {
	if analysis, ok := s.analyses.Get(version); ok {
		return Manifest(analysis)
	}
	s.feeds.mu.Lock()
	defer s.feeds.mu.Unlock()
	return s.feeds.manifests[version]
}

// feed is the one connection to a live stream that every reader of it
// shares: the analysis, FFmpeg and players relayed. It keeps the last
// feedBuffer bytes in a ring, and stays open liveTimes.grace after its last
// reader left.
type feed struct {
	s       *Service
	version library.Version
	source  accounts.ID
	subscription accounts.ID // guarded by the live-state mutex
	opened  opening
	times   liveTimes
	// closed is closed once the connection to the source is.
	closed chan struct{}
	// ready is closed once the source answered, err set before.
	ready  chan struct{}
	err    error
	cancel context.CancelFunc

	mu       sync.Mutex
	buf      []byte
	received int64
	// changed is closed, then replaced, when bytes arrive or the feed ends.
	changed chan struct{}
	done    bool
	end     error
	readers map[*feedReader]bool
	grace   *time.Timer
	// evicted is why the feed was ended for another stream of its source
	// (see evict), nil while it was not.
	evicted error
	// closing is set once close found no reader: the feed takes none
	// from then on (see join).
	closing bool
	// index finds the stream's keyframes and tables as it arrives.
	index tsIndex
}

// feedReader reads a feed from where it joined: once placed, from the
// stream's tables (prefix), then its latest keyframe.
type feedReader struct {
	f    *feed
	user accounts.ID
	// recording tells a recording's reader, whose feed a tuner keeps
	// for it (see makeRoom).
	recording bool
	ctx       context.Context
	pos       int64
	placed    bool
	prefix    []byte
	// from is how much the feed had received when the reader joined.
	from int64
}

type userKey struct{}

type recordingKey struct{}

// ForUser marks ctx as a request of user, whose oldest stream of a source
// may be replaced when the source's connections are all in use.
func ForUser(ctx context.Context, user accounts.ID) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func userOf(ctx context.Context) accounts.ID {
	user, _ := ctx.Value(userKey{}).(accounts.ID)
	return user
}

// forRecording marks ctx as a recording's: on a tuner, it takes the tuner
// of a channel only watched, and its channel's tuner is not taken for
// another channel (see makeRoom).
func forRecording(ctx context.Context) context.Context {
	return context.WithValue(ctx, recordingKey{}, true)
}

func recordingOf(ctx context.Context) bool {
	recording, _ := ctx.Value(recordingKey{}).(bool)
	return recording
}

// openFeed returns a reader of a version's live stream, sharing its feed
// when one runs: else it opens one, checking that the source answers with
// a live stream (see sniff). An HLS playlist is errManifest.
func (s *Service) openFeed(ctx context.Context, version library.Version) (*feedReader, error) {
	user := userOf(ctx)
	for {
		st := &s.feeds
		st.mu.Lock()
		if st.feeds == nil {
			st.feeds, st.manifests = map[accounts.ID]*feed{}, map[accounts.ID]bool{}
		}
		f := st.feeds[version.ID]
		if f != nil && f.finished() {
			delete(st.feeds, version.ID)
			f = nil
		}
		if f == nil {
			f = &feed{s: s, version: version, source: version.Origin.Addon, opened: st.openingLocked(), times: st.timingLocked(),
				ready: make(chan struct{}), closed: make(chan struct{}), buf: make([]byte, feedBuffer), changed: make(chan struct{}),
				readers: map[*feedReader]bool{}, index: newTSIndex()}
			st.feeds[version.ID] = f
			st.mu.Unlock()
			go f.open(user, recordingOf(ctx))
		} else {
			st.mu.Unlock()
		}
		r := f.join(ctx, user)
		select {
		case <-f.ready:
		case <-ctx.Done():
			r.Close()
			return nil, ctx.Err()
		}
		if f.err != nil {
			r.Close()
			return nil, f.err
		}
		// A feed that ended, or was closed or evicted, since it was found
		// is opened again.
		if r == nil {
			continue
		}
		return r, nil
	}
}

// finished reports whether a feed ended or failed: it takes no reader.
func (f *feed) finished() bool {
	select {
	case <-f.ready:
		if f.err != nil {
			return true
		}
	default:
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.done
}

// join adds a reader, placed on its first read (see place); nil when the
// feed ended, or is closing.
func (f *feed) join(ctx context.Context, user accounts.ID) *feedReader {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.done && f.received > 0 || f.closing || f.evicted != nil {
		return nil
	}
	r := &feedReader{f: f, user: user, recording: recordingOf(ctx), ctx: ctx, from: f.received}
	f.readers[r] = true
	if f.grace != nil {
		f.grace.Stop()
		f.grace = nil
	}
	return r
}

// place sets where a reader starts, f.mu held: an MPEG-TS stream at a
// keyframe, after its PAT and PMT, so that a reader joining at any time,
// the first included, decodes from its first bytes, and has a few seconds
// to read at once: FFmpeg cuts its first segments from them without
// waiting for the stream's next keyframes, and the first live playlist
// has its lead sooner (see hls.Manager.LivePlaylist). The keyframe is the
// oldest the feed keeps within feedLookback of the latest one, when the
// stream's times are known, else the first within feedJoin of where the
// reader joined, whichever comes first.
// It reports false while the first keyframe is awaited, keyframeWait at
// most; a stream of no keyframe known starts feedJoin back, on a packet.
func (r *feedReader) place() bool {
	f := r.f
	oldest := max(f.received-int64(len(f.buf)), 0)
	if at, prefix, ok := f.index.start(oldest, max(r.from-feedJoin, oldest)); ok {
		if kept, ok := f.index.kept(max(f.received-int64(len(f.buf))+feedSlack, 0)); ok && kept < at {
			at = kept
		}
		r.pos, r.prefix, r.placed = at, prefix, true
		return true
	}
	if !f.done && f.index.awaiting(f.received) {
		return false
	}
	start := max(f.received-feedJoin, oldest)
	if sync := f.index.sync; sync >= 0 && start > sync {
		start = sync + (start-sync+tsPacket-1)/tsPacket*tsPacket
	} else if sync >= 0 {
		start = sync
	}
	r.pos, r.placed = start, true
	return true
}

// Read reads the feed, waiting for its next bytes.
func (r *feedReader) Read(p []byte) (int, error) {
	f := r.f
	for {
		f.mu.Lock()
		if !f.readers[r] {
			evicted := f.evicted
			f.mu.Unlock()
			if evicted != nil {
				return 0, evicted
			}
			return 0, ErrSlowReader
		}
		if !r.placed && !r.place() {
			changed := f.changed
			f.mu.Unlock()
			select {
			case <-changed:
			case <-r.ctx.Done():
				return 0, r.ctx.Err()
			}
			continue
		}
		if len(r.prefix) > 0 {
			n := copy(p, r.prefix)
			r.prefix = r.prefix[n:]
			f.mu.Unlock()
			return n, nil
		}
		if oldest := f.received - int64(len(f.buf)); r.pos < oldest {
			f.mu.Unlock()
			r.Close()
			return 0, ErrSlowReader
		}
		if r.pos < f.received {
			n := int(min(int64(len(p)), f.received-r.pos))
			at := int(r.pos % int64(len(f.buf)))
			n = min(n, len(f.buf)-at)
			copy(p, f.buf[at:at+n])
			r.pos += int64(n)
			f.mu.Unlock()
			return n, nil
		}
		if f.done {
			end := f.end
			f.mu.Unlock()
			if end == nil {
				end = io.EOF
			}
			return 0, end
		}
		changed := f.changed
		f.mu.Unlock()
		select {
		case <-changed:
		case <-r.ctx.Done():
			return 0, r.ctx.Err()
		}
	}
}

// Close leaves the feed; the last reader leaving starts its grace.
func (r *feedReader) Close() error {
	if r == nil {
		return nil
	}
	f := r.f
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.readers[r] {
		return nil
	}
	delete(f.readers, r)
	if len(f.readers) == 0 && !f.done && f.grace == nil {
		f.grace = time.AfterFunc(f.times.grace, f.close)
	}
	return nil
}

// close ends the feed and its connection, which its source counts until it
// is closed (see makeRoom). It decides under both locks, so that a reader
// joining as the grace runs out either keeps the feed, or finds it closing
// and opens the stream again.
func (f *feed) close() {
	st := &f.s.feeds
	st.mu.Lock()
	f.mu.Lock()
	if len(f.readers) > 0 && f.evicted == nil {
		f.mu.Unlock()
		st.mu.Unlock()
		return
	}
	f.closing = true
	f.mu.Unlock()
	if st.feeds[f.version.ID] == f {
		delete(st.feeds, f.version.ID)
	}
	st.closingLocked(f)
	st.mu.Unlock()
	if f.cancel != nil {
		f.cancel()
	}
	f.finish(nil)
}

// closingLocked counts a feed among those closing, until its connection
// is closed (see makeRoom). The caller holds st.mu.
func (st *liveState) closingLocked(f *feed) {
	select {
	case <-f.closed:
	default:
		if st.closing == nil {
			st.closing = map[*feed]bool{}
		}
		st.closing[f] = true
	}
}

// evict closes a feed for another channel's stream: its readers end with
// cause, ErrSlotsInUse or ErrTunersInUse. It returns once the connection
// is closed, a second at most.
func (f *feed) evict(cause error) {
	f.mu.Lock()
	f.evicted = cause
	for r := range f.readers {
		delete(f.readers, r)
	}
	f.mu.Unlock()
	f.close()
	f.awaitClosed()
}

// awaitClosed returns once the feed's connection is closed, a second at
// most.
func (f *feed) awaitClosed() {
	select {
	case <-f.closed:
	case <-time.After(time.Second):
	}
}

// finish records the end of the feed and wakes its readers.
func (f *feed) finish(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.done {
		return
	}
	f.done, f.end = true, err
	if f.grace != nil {
		f.grace.Stop()
		f.grace = nil
	}
	close(f.changed)
	f.changed = make(chan struct{})
}

// open connects to the source, within the source's connections, checks
// that it answers with a live stream, then reads it until it ends, stalls
// or its last reader left for liveTimes.grace. recording tells a feed a
// recording opens (see makeRoom).
func (f *feed) open(user accounts.ID, recording bool) {
	ctx, cancel := context.WithCancel(context.Background())
	f.cancel = cancel
	defer func() {
		st := &f.s.feeds
		st.mu.Lock()
		delete(st.closing, f)
		close(f.closed)
		st.mu.Unlock()
	}()
	freed, err := f.s.makeRoom(ctx, f.source, f, user, recording)
	var body io.ReadCloser
	var head []byte
	if err == nil {
		deadline := time.Now().Add(f.times.slotWait)
		for {
			body, head, err = f.s.sniff(ctx, f.version, f.times)
			if errors.Is(err, ErrLiveRefused) && !freed {
				// A source of unknown limit refusing: the streams no one
				// reads any more, kept for their grace, may be why.
				freed = f.s.closeIdle(f)
			}
			if !freed || !errors.Is(err, ErrLiveRefused) || time.Now().After(deadline) {
				break
			}
			// The provider still counts the stream just closed.
			time.Sleep(time.Second)
		}
	}
	if err != nil && ctx.Err() != nil {
		// The feed was closed as it opened: its readers left, or another
		// stream took its connection. That tells nothing of the stream.
		err = fmt.Errorf("the stream was closed as it opened: %w", context.Canceled)
		if evicted := f.evictedBy(); evicted != nil {
			err = fmt.Errorf("%w: %w", evicted, err)
		}
	}
	if errors.Is(err, errManifest) {
		f.s.feeds.mu.Lock()
		f.s.feeds.manifests[f.version.ID] = true
		f.s.feeds.mu.Unlock()
	}
	if err != nil {
		cancel()
		f.err = err
		f.finish(err)
		close(f.ready)
		f.close()
		return
	}
	f.write(head)
	close(f.ready)
	if _, known := f.s.analyses.Get(f.version.ID); known {
		// A stream analyzed before is not analyzed again, which would tell
		// how it answered: it played once it answered with a live stream.
		f.s.report(ctx, f.version, nil)
	}
	defer body.Close()
	stall := time.AfterFunc(f.times.stall, cancel)
	defer stall.Stop()
	chunk := make([]byte, 64<<10)
	for {
		n, err := body.Read(chunk)
		if n > 0 {
			stall.Reset(f.times.stall)
			f.write(chunk[:n])
		}
		if err != nil {
			switch {
			case ctx.Err() != nil && f.evictedBy() != nil:
				err = f.evictedBy()
			case ctx.Err() != nil:
				err = fmt.Errorf("%w: nothing for %s", ErrLiveTimeout, f.times.stall)
			case errors.Is(err, io.EOF):
				err = nil
			}
			// The connection closes as open returns: the source counts it
			// until then, while the readers read what the feed kept.
			st := &f.s.feeds
			st.mu.Lock()
			st.closingLocked(f)
			st.mu.Unlock()
			f.finish(err)
			f.close()
			return
		}
	}
}

// evictedBy is why the feed was evicted, nil if it was not.
func (f *feed) evictedBy() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.evicted
}

// evictedBy is why the reader's feed was evicted, nil if it was not or
// there is no reader.
func (r *feedReader) evictedBy() error {
	if r == nil {
		return nil
	}
	return r.f.evictedBy()
}

// write adds bytes to the ring, indexes them, and wakes the readers.
func (f *feed) write(data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.index.add(f.received, data, f.received-int64(len(f.buf))+int64(len(data)))
	for len(data) > 0 {
		at := int(f.received % int64(len(f.buf)))
		n := copy(f.buf[at:], data)
		data = data[n:]
		f.received += int64(n)
	}
	close(f.changed)
	f.changed = make(chan struct{})
}

// closeIdle closes the source's other feeds that no one reads, kept for
// their grace, and reports whether it closed one.
func (s *Service) closeIdle(f *feed) bool {
	st := &s.feeds
	st.mu.Lock()
	var idle []*feed
	for _, other := range st.feeds {
		if other != f && other.source == f.source && !other.finished() {
			other.mu.Lock()
			if len(other.readers) == 0 {
				idle = append(idle, other)
			}
			other.mu.Unlock()
		}
	}
	st.mu.Unlock()
	for _, other := range idle {
		other.evict(ErrSlotsInUse)
	}
	return len(idle) > 0
}

// occupant takes one of a source's connections: a feed, or a hold (see
// Hold).
type occupant interface {
	// since is when it took the connection.
	since() opening
	// unread reports whether no one uses it: it only lingers for its
	// grace.
	unread() bool
	// onlyFor reports whether user alone uses it, and it may be ended for
	// another of their streams.
	onlyFor(user accounts.ID) bool
	// recorded reports whether a recording uses it: a recording due on a
	// tuner never takes it.
	recorded() bool
	// evict ends it for another stream of its source, its readers failing
	// with cause.
	evict(cause error)
}

func (f *feed) since() opening { return f.opened }

func (f *feed) unread() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.readers) == 0
}

func (f *feed) onlyFor(user accounts.ID) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for r := range f.readers {
		if r.user != user || r.recording {
			return false
		}
	}
	return user != (accounts.ID{})
}

func (f *feed) recorded() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for r := range f.readers {
		if r.recording {
			return true
		}
	}
	return false
}

// makeRoom keeps a source within its connections before self takes one:
// the feeds of the source still closing are waited for, as the source
// counts their connections until they are closed; then feeds and holds of
// the source that no one uses are ended, then the oldest feed only user
// reads; else it fails with ErrSlotsInUse, ErrTunersInUse for a tuner. A
// recording on a tuner ends, after those no one uses, the oldest feed no
// recording reads, whoever watches it, and fails with iptv.ErrTunersRecording when every tuner
// records. It reports whether it closed or waited for one, which the
// provider may still count a moment.
func (s *Service) makeRoom(ctx context.Context, source accounts.ID, self occupant, user accounts.ID, recording bool) (bool, error) {
	st := &s.feeds
	st.mu.Lock()
	limits := st.connections
	st.mu.Unlock()
	if limits == nil || source == (accounts.ID{}) {
		return false, nil
	}
	bound, err := limits(ctx, source)
	limit, tuner := bound.Connections, recording && bound.Tuners
	if err != nil || limit <= 0 {
		return false, err
	}
	inUse := ErrSlotsInUse
	if bound.Tuners {
		inUse = ErrTunersInUse
	}
	st.mu.Lock()
	// The same commercial entitlement applies across both assigned origins.
	switch current := self.(type) {
	case *feed:
		current.subscription = bound.Subscription
	case *hold:
		current.subscription = bound.Subscription
	}
	same := func(id, subscription accounts.ID) bool {
		return id == source || (bound.Subscription != (accounts.ID{}) && subscription == bound.Subscription)
	}
	awaiting := st.awaiting
	var open []occupant
	var closing []*feed
	for _, other := range st.feeds {
		if other != self && same(other.source, other.subscription) && !other.finished() && !st.closing[other] {
			open = append(open, other)
		}
	}
	for _, other := range st.holds {
		if other != self && same(other.source, other.subscription) {
			open = append(open, other)
		}
	}
	for other := range st.closing {
		if same(other.source, other.subscription) {
			closing = append(closing, other)
		}
	}
	st.mu.Unlock()
	if len(open)+len(closing) < limit {
		return false, nil
	}
	if len(closing) > 0 && awaiting != nil {
		awaiting(closing)
	}
	for _, other := range closing {
		other.awaitClosed()
	}
	freed := len(closing) > 0
	if len(open) < limit {
		return freed, nil
	}
	slices.SortFunc(open, func(a, b occupant) int { return a.since().compare(b.since()) })
	idle := func(other occupant) bool { return other.unread() }
	mine := func(other occupant) bool { return other.onlyFor(user) }
	if tuner {
		mine = func(other occupant) bool { return !other.recorded() }
	}
	for _, choose := range []func(occupant) bool{idle, mine} {
		for _, other := range open {
			if len(open) < limit {
				return freed, nil
			}
			if choose(other) {
				other.evict(inUse)
				open = slices.DeleteFunc(open, func(o occupant) bool { return o == other })
				freed = true
			}
		}
	}
	if len(open) < limit {
		return freed, nil
	}
	if tuner {
		return freed, fmt.Errorf("%w: %w", inUse, iptv.ErrTunersRecording)
	}
	return freed, inUse
}

// sniff opens a live stream and checks it is one before anything reads
// it: the source must answer, and send its first sniffSize bytes, within
// times.answer (its bytes have times.body at least once it answered), and
// they must start an HLS playlist (errManifest, the connection closed), a
// DASH manifest (errDASH, the same), MPEG-TS packets or an MP4 box. It
// returns the body and the bytes already read of it.
func (s *Service) sniff(ctx context.Context, version library.Version, times liveTimes) (io.ReadCloser, []byte, error) {
	header := http.Header{}
	for name, value := range version.RequestHeaders() {
		header.Set(name, value)
	}
	asked := time.Now()
	answerCtx, cancelAnswer := context.WithCancel(ctx)
	answered := time.AfterFunc(times.answer, cancelAnswer)
	response, err := s.openVersion(answerCtx, version, http.MethodGet, version.URL, header, version.Confined)
	if !answered.Stop() {
		if err == nil {
			response.Body.Close()
		}
		cancelAnswer()
		return nil, nil, fmt.Errorf("%w: no answer in %s", ErrLiveTimeout, times.answer)
	}
	if err != nil {
		cancelAnswer()
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		if errors.Is(err, source.ErrConnectionQuota) {
			return nil, nil, err
		}
		return nil, nil, fmt.Errorf("%w: %v", ErrLiveTimeout, err)
	}
	// The connection lives on with ctx; answerCtx only bounded the wait.
	stopAfter := context.AfterFunc(ctx, cancelAnswer)
	var body io.ReadCloser = &closer{ReadCloser: s.countReceived(version.ID, response.Body), done: func() { stopAfter(); cancelAnswer() }}
	if err := statusFailure(response); err != nil {
		body.Close()
		return nil, nil, err
	}
	head, rest, err := s.readHead(body, max(times.body, times.answer-time.Since(asked)))
	if err != nil {
		body.Close()
		return nil, nil, err
	}
	body = rest
	trimmed := bytes.TrimPrefix(head, []byte("\xef\xbb\xbf"))
	if bytes.HasPrefix(trimmed, []byte("#EXTM3U")) {
		body.Close()
		return nil, nil, errManifest
	}
	if dashStart(head) {
		body.Close()
		return nil, nil, errDASH
	}
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	switch mediaType {
	case "text/html", "application/json", "text/plain", "application/xml", "text/xml":
		body.Close()
		return nil, nil, fmt.Errorf("%w: a %s answer", ErrLiveDead, mediaType)
	}
	if len(head) < sniffLeast {
		body.Close()
		return nil, nil, fmt.Errorf("%w: %d bytes", ErrLiveDead, len(head))
	}
	if offset, ok := tsStart(head); ok {
		return body, head[offset:], nil
	}
	if mp4Box(head) {
		return body, head, nil
	}
	body.Close()
	return nil, nil, fmt.Errorf("%w: bytes of no known container", ErrLiveDead)
}

// closer runs done once its body is closed.
type closer struct {
	io.ReadCloser
	done func()
	once sync.Once
}

func (c *closer) Close() error {
	err := c.ReadCloser.Close()
	c.once.Do(c.done)
	return err
}

// statusFailure classifies an answer that is not a success. An HDHomeRun
// tuner tells its tuners all in use by its error 805.
func statusFailure(response *http.Response) error {
	switch status := response.StatusCode; {
	case status >= 200 && status < 300:
		return nil
	case status == http.StatusServiceUnavailable && strings.HasPrefix(strings.TrimSpace(response.Header.Get("X-HDHomeRun-Error")), "805"):
		return fmt.Errorf("%w: HTTP %d", ErrTunersBusy, status)
	case status == http.StatusServiceUnavailable:
		return fmt.Errorf("%w: HTTP %d", errUnavailable, status)
	case status == http.StatusUnauthorized, status == http.StatusForbidden, status == http.StatusTooManyRequests, status == 458:
		return fmt.Errorf("%w: HTTP %d", ErrLiveRefused, status)
	case status >= 500:
		return fmt.Errorf("%w: HTTP %d", ErrLiveTimeout, status)
	default:
		return fmt.Errorf("%w: HTTP %d", ErrLiveDead, status)
	}
}

// readHead reads the first sniffSize bytes of a body, waiting wait at
// most: fewer is a short body when the body ended, a timeout when fewer
// than sniffLeast came. It returns the body to read on, which first gives
// what a read under way when the time ran out brings. A panic of a read
// is logged and ends the body as a failed read does.
func (s *Service) readHead(body io.ReadCloser, wait time.Duration) ([]byte, io.ReadCloser, error) {
	head := make([]byte, sniffSize)
	results := make(chan readResult, 1)
	got := 0
	timeout := time.NewTimer(wait)
	defer timeout.Stop()
	for got < sniffSize {
		go func(at int) {
			var r readResult
			defer func() { results <- r }()
			defer s.panicked(&r.err, "Reading the first bytes of a feed ended on a panic")
			r.n, r.err = body.Read(head[at:])
		}(got)
		select {
		case r := <-results:
			got += r.n
			if r.err != nil {
				if got >= sniffLeast || bytes.HasPrefix(head[:got], []byte("#EXTM3U")) || dashStart(head[:got]) {
					return head[:got:got], body, nil
				}
				return nil, nil, fmt.Errorf("%w: %d bytes before the end", ErrLiveDead, got)
			}
		case <-timeout.C:
			if got < sniffLeast {
				return nil, nil, fmt.Errorf("%w: %d bytes in %s", ErrLiveTimeout, got, wait)
			}
			return head[:got:got], &pendingReader{ReadCloser: body, pending: results, data: head[got:]}, nil
		}
	}
	return head, body, nil
}

type readResult struct {
	n   int
	err error
}

// pendingReader reads first what a read started before brings, into
// data, then its body.
type pendingReader struct {
	io.ReadCloser
	pending <-chan readResult
	data    []byte
	err     error
}

func (r *pendingReader) Read(p []byte) (int, error) {
	if r.pending != nil {
		result := <-r.pending
		r.pending, r.data, r.err = nil, r.data[:result.n], result.err
	}
	if len(r.data) > 0 {
		n := copy(p, r.data)
		r.data = r.data[n:]
		return n, nil
	}
	if r.err != nil {
		return 0, r.err
	}
	return r.ReadCloser.Read(p)
}

// tsStart finds where MPEG-TS packets start in head: a sync byte repeated
// three times a packet apart, within the first packet.
func tsStart(head []byte) (int, bool) {
	for offset := 0; offset < tsPacket && offset+2*tsPacket < len(head); offset++ {
		if head[offset] == 0x47 && head[offset+tsPacket] == 0x47 && head[offset+2*tsPacket] == 0x47 {
			return offset, true
		}
	}
	return 0, false
}

// mp4Box reports whether head starts with an MP4 box a fragmented stream
// starts with.
func mp4Box(head []byte) bool {
	if len(head) < 8 {
		return false
	}
	switch string(head[4:8]) {
	case "ftyp", "styp", "moof", "sidx", "free", "moov":
		return true
	}
	return false
}

// liveReaders counts the readers of a version's feed, 0 without one.
func (s *Service) liveReaders(version accounts.ID) int {
	s.feeds.mu.Lock()
	f := s.feeds.feeds[version]
	s.feeds.mu.Unlock()
	if f == nil {
		return 0
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.readers)
}

// closeIdleFeed closes a version's feed when no reader uses it, before a
// player is sent to the source itself.
func (s *Service) closeIdleFeed(version accounts.ID) {
	s.feeds.mu.Lock()
	f := s.feeds.feeds[version]
	s.feeds.mu.Unlock()
	if f == nil {
		return
	}
	f.mu.Lock()
	idle := len(f.readers) == 0
	f.mu.Unlock()
	if idle {
		f.evict(ErrSlotsInUse)
	}
}

// ServeFeed relays a channel's MPEG-TS stream to a player from its feed,
// shared with whatever else reads it, until the player leaves or the
// stream ends. The request's context may carry the user (see ForUser). An
// HLS playlist is errManifest, nothing written.
func (s *Service) ServeFeed(w http.ResponseWriter, r *http.Request, version library.Version) error {
	reader, err := s.openFeed(r.Context(), version)
	if errors.Is(err, errManifest) {
		return err
	}
	if err != nil {
		http.Error(w, "source unavailable", http.StatusBadGateway)
		return err
	}
	defer reader.Close()
	relayed.Sandbox(w.Header())
	w.Header().Set("Content-Type", "video/mp2t")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return nil
	}
	buffer := copyBuffers.Get().(*[256 << 10]byte)
	defer copyBuffers.Put(buffer)
	_, err = io.CopyBuffer(flushing{w}, reader, buffer[:])
	if errors.Is(err, io.EOF) || r.Context().Err() != nil {
		return nil
	}
	return err
}

// flushing sends each write to the player at once: a live stream comes
// in small pieces.
type flushing struct{ w http.ResponseWriter }

func (f flushing) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if flusher, ok := f.w.(http.Flusher); ok {
		flusher.Flush()
	}
	return n, err
}

// tsIndex follows an MPEG-TS stream as a feed receives it: where its
// packets start, its latest PAT and PMT, and where its video's random
// access points start, by absolute position in the feed.
type tsIndex struct {
	// sync is where the first packet starts, -1 until known; off once the
	// stream is found not to be MPEG-TS, or loses its packet boundaries.
	sync int64
	off  bool
	// next is where the next packet starts; partial holds its first bytes.
	next    int64
	partial []byte
	// pat and pmt are the latest tables, a packet each; pmtPID is told by
	// the PAT, video and videoType by the PMT.
	pat, pmt  []byte
	pmtPID    int
	video     int
	videoType byte
	// indicated is set once the video's packets mark random access points
	// with the adaptation field's indicator: NAL units are no longer read.
	indicated bool
	// keys are the random access points within the ring, oldest first,
	// and times their presentation times, in 90 kHz units, -1 when their
	// packet does not tell it.
	keys  []int64
	times []int64
}

func newTSIndex() tsIndex {
	return tsIndex{sync: -1, pmtPID: -1, video: -1}
}

// awaiting reports whether readers should wait for the first keyframe:
// the stream is MPEG-TS, of a video whose keyframes can be found, and
// less than keyframeWait of it came.
func (x *tsIndex) awaiting(received int64) bool {
	if x.off || len(x.keys) > 0 || received >= keyframeWait {
		return false
	}
	// The PMT told of no video, or of a video of unknown keyframes.
	if x.pmt != nil && x.video < 0 {
		return false
	}
	return true
}

// start returns where a reader starts, and the PAT and PMT to read before
// it: the first keyframe at or after from, else the latest one at or after
// oldest.
func (x *tsIndex) start(oldest, from int64) (int64, []byte, bool) {
	if x.off || x.pat == nil || x.pmt == nil || len(x.keys) == 0 {
		return 0, nil, false
	}
	i, _ := slices.BinarySearch(x.keys, from)
	if i == len(x.keys) {
		i--
	}
	if x.keys[i] < oldest {
		return 0, nil, false
	}
	prefix := make([]byte, 0, 2*tsPacket)
	return x.keys[i], append(append(prefix, x.pat...), x.pmt...), true
}

// add indexes data, which starts at position at; keyframes before oldest,
// out of the ring once data is in, are forgotten.
func (x *tsIndex) add(at int64, data []byte, oldest int64) {
	if x.off {
		return
	}
	if x.sync < 0 {
		head := append(x.partial, data...)
		offset, ok := tsStart(head)
		if !ok {
			if len(head) >= sniffSize {
				x.off = true
				x.partial = nil
				return
			}
			x.partial = head
			return
		}
		x.sync = at - int64(len(x.partial)) + int64(offset)
		x.next = x.sync
		x.partial = nil
		data = head[offset:]
	}
	for len(data) > 0 && !x.off {
		if len(x.partial) > 0 || len(data) < tsPacket {
			n := min(tsPacket-len(x.partial), len(data))
			x.partial = append(x.partial, data[:n]...)
			data = data[n:]
			if len(x.partial) < tsPacket {
				break
			}
			x.packet(x.next, x.partial)
			x.partial = x.partial[:0]
			x.next += tsPacket
			continue
		}
		x.packet(x.next, data[:tsPacket])
		data = data[tsPacket:]
		x.next += tsPacket
	}
	drop := 0
	for drop < len(x.keys) && x.keys[drop] < oldest {
		drop++
	}
	x.keys, x.times = x.keys[drop:], x.times[drop:]
}

// kept returns the oldest keyframe at or after from within feedLookback of
// the latest one, by their presentation times; false when either time is
// not known, or there is none.
func (x *tsIndex) kept(from int64) (int64, bool) {
	if x.off || len(x.keys) == 0 || x.times[len(x.times)-1] < 0 {
		return 0, false
	}
	latest := x.times[len(x.times)-1]
	lookback := int64(feedLookback / time.Second * ptsClock)
	for i, at := range x.keys {
		// Presentation times wrap around at 33 bits.
		if at >= from && x.times[i] >= 0 && (latest-x.times[i])&ptsWrap <= lookback {
			return at, true
		}
	}
	return 0, false
}

// The clock of MPEG-TS presentation times, and the mask of their 33 bits.
const (
	ptsClock = 90000
	ptsWrap  = 1<<33 - 1
)

// key records a keyframe at position at, its time told by the payload of
// its packet when it starts a PES.
func (x *tsIndex) key(at int64, start bool, payload []byte) {
	pts := int64(-1)
	if start {
		pts = pesTime(payload)
	}
	x.keys, x.times = append(x.keys, at), append(x.times, pts)
}

// pesTime returns the presentation time a PES header gives, in 90 kHz
// units, -1 without one.
func pesTime(payload []byte) int64 {
	if len(payload) < 14 || payload[0] != 0 || payload[1] != 0 || payload[2] != 1 || payload[7]&0x80 == 0 {
		return -1
	}
	p := payload[9:14]
	return int64(p[0]>>1&7)<<30 | int64(p[1])<<22 | int64(p[2]>>1)<<15 | int64(p[3])<<7 | int64(p[4]>>1)
}

// packet indexes one packet, which starts at position at.
func (x *tsIndex) packet(at int64, p []byte) {
	if p[0] != 0x47 {
		// Lost packet boundaries: readers start as if no keyframe were known.
		x.off = true
		x.keys, x.times = nil, nil
		return
	}
	pid := int(p[1]&0x1f)<<8 | int(p[2])
	start := p[1]&0x40 != 0
	payload := tsPayload(p)
	switch {
	case pid == 0 && start:
		x.pat = append(x.pat[:0], p...)
		if section := psiSection(payload); len(section) >= 12 {
			for i := 8; i+4 <= len(section)-4; i += 4 {
				if program := int(section[i])<<8 | int(section[i+1]); program != 0 {
					x.pmtPID = int(section[i+2]&0x1f)<<8 | int(section[i+3])
					break
				}
			}
		}
	case pid == x.pmtPID && start:
		x.pmt = append(x.pmt[:0], p...)
		x.video, x.videoType = pmtVideo(psiSection(payload))
	case pid == x.video && x.video >= 0:
		if adaptation := p[3]&0x20 != 0; adaptation && p[4] > 0 && p[5]&0x40 != 0 {
			x.indicated = true
			x.key(at, start, payload)
			return
		}
		if start && !x.indicated && pesKeyframe(payload, x.videoType) {
			x.key(at, start, payload)
		}
	}
}

// tsPayload returns a packet's payload, after its adaptation field.
func tsPayload(p []byte) []byte {
	control := p[3] >> 4 & 3
	if control&1 == 0 {
		return nil
	}
	offset := 4
	if control&2 != 0 {
		offset += 1 + int(p[4])
	}
	if offset >= len(p) {
		return nil
	}
	return p[offset:]
}

// psiSection returns the table section a packet starting one carries,
// within its section_length.
func psiSection(payload []byte) []byte {
	if len(payload) < 1 || 1+int(payload[0]) >= len(payload) {
		return nil
	}
	section := payload[1+int(payload[0]):]
	if len(section) < 3 {
		return nil
	}
	length := 3 + (int(section[1]&0x0f)<<8 | int(section[2]))
	return section[:min(length, len(section))]
}

// Stream types of the videos whose keyframes are found.
const (
	streamMPEG2 = 0x02
	streamH264  = 0x1b
	streamHEVC  = 0x24
)

// pmtVideo returns the PID and type of a PMT's first video, -1 without
// one: MPEG-2 video is marked by the random access indicator only.
func pmtVideo(section []byte) (int, byte) {
	if len(section) < 12 {
		return -1, 0
	}
	end := len(section) - 4
	i := 12 + (int(section[10]&0x0f)<<8 | int(section[11]))
	for i+5 <= end {
		kind, pid := section[i], int(section[i+1]&0x1f)<<8|int(section[i+2])
		switch kind {
		case streamH264, streamHEVC, streamMPEG2:
			return pid, kind
		}
		i += 5 + (int(section[i+3]&0x0f)<<8 | int(section[i+4]))
	}
	return -1, 0
}

// pesKeyframe reports whether the first packet of a video PES holds a
// parameter set or a keyframe: an H.264 SPS or IDR slice, an HEVC VPS, SPS
// or IRAP picture.
func pesKeyframe(payload []byte, kind byte) bool {
	if len(payload) < 9 || payload[0] != 0 || payload[1] != 0 || payload[2] != 1 {
		return false
	}
	es := payload[min(9+int(payload[8]), len(payload)):]
	for i := 0; i+3 < len(es); i++ {
		if es[i] != 0 || es[i+1] != 0 || es[i+2] != 1 {
			continue
		}
		nal := es[i+3]
		switch kind {
		case streamH264:
			if t := nal & 0x1f; t == 5 || t == 7 {
				return true
			}
		case streamHEVC:
			if t := nal >> 1 & 0x3f; t >= 16 && t <= 21 || t >= 32 && t <= 34 {
				return true
			}
		}
	}
	return false
}
