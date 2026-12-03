package hls

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/metrics"
)

const (
	// liveSegment is the length FFmpeg cuts live streams into, in seconds,
	// as Jellyfin does for live TV; copied video is cut on its keyframes.
	liveSegment = 3
	// liveWindow is how many segments FFmpeg's playlist lists, which the
	// first ones of a second each fill (see liveInitTime), and what a live
	// encoding keeps at least (see segmentBuffer).
	liveWindow = 10
	// liveIdle is how long a viewer of a live encoding counts as watching
	// after it last asked for anything (see viewer.active). Players reload
	// a live playlist every few seconds while they play, so a player that
	// went quiet has left, unless its app reports its progress.
	liveIdle = time.Minute
	// liveInitTime is the length of the first segments, in seconds, so
	// that a player starts a second after FFmpeg does.
	liveInitTime = 1
	// A run that ends, cleanly or not, is started again: after 1, 2, then
	// 4 seconds when the runs before it ended within liveQuickRun of their
	// start, at most liveRestarts times within liveRestartWindow, past
	// which the encoding gives up until a player asks again after it.
	liveQuickRun      = 10 * time.Second
	liveRestarts      = 5
	liveRestartWindow = 2 * time.Minute
	// liveWait bounds how long a request waits for the first segments.
	liveWait = time.Minute
	// liveLead and liveLeadSegments are what the first playlist of a live
	// encoding lists at least, besides the segments the app asks for (see
	// LivePlaylist): enough video for the player, which starts at its
	// first segment, to stay ahead of the next one FFmpeg finishes.
	liveLead         = (liveSegment + 1) * time.Second
	liveLeadSegments = 2
	livePlaylist     = "live.m3u8"
	liveInit         = "init.mp4"
	// userLives is how many channels one user plays at once through
	// FFmpeg, as many as a household's screens; serverLives, how many the
	// server runs in all.
	userLives   = 4
	serverLives = 16
	// liveStall ends a run that made no segment for that long, once the
	// encoding played, while players ask for its playlist: FFmpeg's HLS
	// demuxer skips the segments it cannot read, and waits on for good
	// when none can be, as when the source answers each with an error or
	// a page. The run ends with ErrLiveStalled, and is read again.
	liveStall = 20 * time.Second
)

// ErrInterrupted reports a live stream whose input ended: a live stream
// has no end, so it is read again.
var ErrInterrupted = errors.New("the live stream was interrupted")

// ErrLiveStalled reports a live run that made no segment for liveStall.
var ErrLiveStalled = errors.New("FFmpeg made no segment of the live stream")

// ErrBusy reports an encoding refused because the server runs as many as
// it may: live encodings, or playbacks whose video is converted.
var ErrBusy = errors.New("too many encodings")

// liveFile matches the files of a live encoding a player may fetch.
var liveFile = regexp.MustCompile(`^(\d+\.(ts|mp4)|init(-\d+)?\.mp4)$`)

// live is a live stream that FFmpeg converts into HLS segments as it
// comes, for the play sessions watching its channel (see Key.channel).
// Unlike a remux, it has no plan: FFmpeg's own HLS muxer cuts the stream,
// and the segments it makes are kept for pause and rewind (see
// livebuffer.go).
type live struct {
	m   *Manager
	key Key
	dir string

	mu      sync.Mutex
	opened  bool
	remux   Remux
	release func()
	// run is the current or last run of FFmpeg, nil before the first;
	// restarts are when runs started again lately, quick how many runs in
	// a row ended within liveQuickRun, ended how many ended since the
	// encoding started or resumed.
	run      *liveRun
	restarts []time.Time
	quick    int
	ended    int
	next     int
	buffer   segmentBuffer
	// stopped is set once the encoding is stopped for good.
	stopped bool
	// gaveUp is set once the encoding gave up after its restarts, and
	// told so.
	gaveUp bool
	// suspending tells, once closed, that the encoding's last suspension
	// stopped FFmpeg and released the input (see settleLocked), when they
	// were at suspendedAt.
	suspending  chan struct{}
	suspendedAt time.Time

	// vmu guards viewers and suspended. It is taken last, nothing being
	// taken under it, and never held long, so that the manager reads them
	// under its own lock while mu is held for an input being opened.
	vmu sync.Mutex
	// viewers are the play sessions watching, by session. A viewer's from
	// and answered are guarded by mu.
	viewers map[string]*viewer
	// suspended is set once no one watched for liveIdle, or the last
	// viewer stopped, while the buffer is kept: FFmpeg is stopped and the
	// input released, until the next playlist asked for resumes it. It is
	// written under mu too.
	suspended bool
}

// liveRun is one run of FFmpeg.
type liveRun struct {
	started, ended time.Time
	cancel         context.CancelFunc
	// done is closed when FFmpeg exits, err set before.
	done chan struct{}
	err  error
	// refused tells a run that failed because its source refused the
	// stream (see Remux.Refused).
	refused bool
	// stalled is why the run was ended for its stall (see watchStall),
	// nil otherwise. It is guarded by the live's mu.
	stalled error
}

// channel is the key of the live encoding key's play session watches: its
// play session, user and device left out, so that every play session
// watching the same stream converted alike shares one FFmpeg and one
// buffer.
func (k Key) channel() Key {
	k.Session, k.User, k.Device = "", "", ""
	return k
}

// LivePlaylist returns the media playlist of the live encoding of key's
// channel for key's play session, starting FFmpeg when it does not run.
// uri names each file the playlist refers to.
//
// The first playlist of a play session is answered once it lists the
// segments the app asks for (minSegments, as Jellyfin waits for
// MinSegments before answering a live playlist:
// DynamicHlsController.GetLiveHlsStream, Jellyfin 12.4), and at least
// liveLeadSegments segments of liveLead in all. Players start a live
// stream at the first segment its playlist lists: with only one, they
// play right behind FFmpeg, and any pause of the source stalls them. A
// source the encoding read ahead, as a feed opened before, or a channel
// someone watches already, fills the lead at once. The next playlists are
// answered once they list a segment, as after a restart, and go back to
// where the play session joined, the buffer's length at most (see
// window).
func (m *Manager) LivePlaylist(ctx context.Context, key Key, open Opener, uri func(name string) string, minSegments int) ([]byte, error) {
	l, replaced, err := m.watch(key)
	if err != nil {
		return nil, err
	}
	if replaced != nil {
		m.leaveLives(func(other *live, _ string, v *viewer) bool { return other == replaced && v.user == key.User })
	}
	ctx, cancel := context.WithTimeout(ctx, liveWait)
	defer cancel()
	for {
		// A run that ended is started again (see ensure): the playlist
		// keeps listing the last segments meanwhile.
		run, err := l.ensure(ctx, open)
		if err != nil {
			return nil, err
		}
		data, err := l.answer(key.Session, minSegments, uri)
		if data != nil || err != nil {
			return data, err
		}
		select {
		case <-run.done:
			// A stream that never played, even reopened with a full
			// probe, fails at once: the next request starts it again. A
			// first run may fail on a short probe, as when it joins a
			// feed between keyframes.
			// Nor does one whose source refused it: the player hears it
			// at once, and asks again.
			if run.err != nil && !errors.Is(run.err, ErrInterrupted) && (run.refused || !l.played() && l.reopened()) {
				return nil, run.err
			}
			select {
			case <-ctx.Done():
				return nil, l.late(ctx.Err())
			case <-time.After(200 * time.Millisecond):
			}
		case <-ctx.Done():
			return nil, l.late(ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// watch makes key's play session a viewer of its channel's live encoding,
// which it makes when there is none, and returns it, with the live
// encoding the user leaves for it, if any.
//
// Each live encoding reads its source as it comes, until its viewers
// leave. A user watching one more channel than userLives leaves their
// oldest, and none starts past serverLives. Recordings count too, but are
// never left: past userLives with recordings only, none starts. Joining a
// channel another user watches costs the server nothing more, and so is
// never refused past serverLives, nor past the conversions allowed.
func (m *Manager) watch(key Key) (l, replaced *live, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, nil, ErrStopped
	}
	now := time.Now()
	channel := key.channel()
	l = m.lives[channel]
	if l == nil || !l.watchedBy(key.User, now) {
		mine, oldest := m.userLives(key.User)
		switch {
		case mine >= userLives && oldest == nil:
			return nil, nil, ErrBusy
		case mine >= userLives:
			replaced = oldest
		}
	}
	if l == nil || l.isSuspended() {
		if replaced == nil && m.runningLives()+len(m.recordings)+len(m.playouts) >= serverLives {
			return nil, nil, ErrBusy
		}
		// Nor does one converting the video of a playback past the limit.
		if !m.admits(key, replaced) {
			return nil, nil, ErrBusy
		}
	}
	if l == nil {
		// A folder of its own: one of the same key started as this one
		// stops does not have its segments removed with this one's (see
		// stop).
		dir, err := os.MkdirTemp(m.dir, "live-")
		if err != nil {
			return nil, nil, err
		}
		l = &live{m: m, key: channel, dir: dir, viewers: map[string]*viewer{}, buffer: segmentBuffer{last: -1}}
		m.lives[channel] = l
	}
	l.vmu.Lock()
	defer l.vmu.Unlock()
	v := l.viewers[key.Session]
	if v == nil {
		v = &viewer{user: key.User, device: key.Device, joined: now}
		l.viewers[key.Session] = v
	}
	v.used = now
	return l, replaced, nil
}

// answer is the playlist of session, nil until it may be answered (see
// window), or ErrStopped once session left the encoding.
func (l *live) answer(session string, minSegments int, uri func(name string) string) ([]byte, error) {
	l.vmu.Lock()
	v := l.viewers[session]
	l.vmu.Unlock()
	l.mu.Lock()
	added := l.takeIn()
	var data []byte
	var err error
	if v == nil {
		err = ErrStopped
	} else if start, ok := l.window(v, minSegments); ok {
		data = l.playlist(start, uri)
	}
	l.mu.Unlock()
	if added {
		l.m.capBuffers()
	}
	return data, err
}

// watchedBy reports whether an active viewer of the encoding, which runs,
// is user's.
func (l *live) watchedBy(user string, now time.Time) bool {
	_, ok := l.userJoined(user, now)
	return ok
}

// userJoined is when user's first active viewer of the encoding joined,
// and whether it has one and the encoding runs.
func (l *live) userJoined(user string, now time.Time) (time.Time, bool) {
	l.vmu.Lock()
	defer l.vmu.Unlock()
	var joined time.Time
	found := false
	if l.suspended {
		return joined, false
	}
	for _, v := range l.viewers {
		if v.user == user && v.active(now) && (!found || v.joined.Before(joined)) {
			joined, found = v.joined, true
		}
	}
	return joined, found
}

// converter is the user whose playback a running live encoding counts as
// toward the conversions at once (see converting): shared's user when they
// watch it, else whoever joined first of its active viewers. leaving
// leaves out shared's user, whose viewers leave the encoding. It reports
// false for an encoding that runs no FFmpeg, or is left unwatched.
func (l *live) converter(shared *userVersion, leaving bool) (string, bool) {
	l.vmu.Lock()
	defer l.vmu.Unlock()
	if l.suspended {
		return "", false
	}
	now := time.Now()
	var first *viewer
	for _, v := range l.viewers {
		if !v.active(now) || shared != nil && v.user == shared.user && leaving {
			continue
		}
		if shared != nil && v.user == shared.user {
			return v.user, true
		}
		if first == nil || v.joined.Before(first.joined) {
			first = v
		}
	}
	if first == nil {
		return "", false
	}
	return first.user, true
}

// isSuspended reports whether the encoding is suspended (see
// live.suspended).
func (l *live) isSuspended() bool {
	l.vmu.Lock()
	defer l.vmu.Unlock()
	return l.suspended
}

// runningLives counts the live encodings running: those suspended run no
// FFmpeg and hold no source. The caller holds m.mu.
func (m *Manager) runningLives() int {
	n := 0
	for _, l := range m.lives {
		if !l.isSuspended() {
			n++
		}
	}
	return n
}

// LiveSegment opens a file of the live encoding of key's channel: a
// segment its buffer lists, or the initialization segment of fragmented
// MP4.
func (m *Manager) LiveSegment(key Key, name string) (*os.File, error) {
	m.mu.Lock()
	l := m.lives[key.channel()]
	m.mu.Unlock()
	if l == nil || !liveFile.MatchString(name) {
		return nil, ErrNotFound
	}
	// A play session that left, or was never a viewer, gets nothing of
	// the buffer that lingers.
	l.vmu.Lock()
	v := l.viewers[key.Session]
	if v != nil {
		v.used = time.Now()
	}
	l.vmu.Unlock()
	if v == nil {
		return nil, ErrNotFound
	}
	l.mu.Lock()
	stopped := l.stopped
	l.mu.Unlock()
	if stopped {
		return nil, ErrStopped
	}
	file, err := os.Open(filepath.Join(l.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return file, err
}

// ensure opens the encoding's input on first use and starts FFmpeg unless
// it runs. A run that ended, as a live stream should not, is started again
// once its backoff passed (see liveQuickRun): it returns the ended run
// until then. Past liveRestarts within liveRestartWindow, it fails with
// the last run's error, and so does the next request until the window
// moved on. After a run that failed quickly the input is opened again,
// which analyzes the stream again. A suspended encoding resumes, once its
// last run ended, as one starting: its input opened again, and its
// segments numbered on after a discontinuity.
func (l *live) ensure(ctx context.Context, open Opener) (*liveRun, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stopped {
		return nil, ErrStopped
	}
	if l.suspended {
		select {
		case <-l.suspending:
		default:
			// Its FFmpeg is being stopped: the next request resumes it.
			return l.run, nil
		}
		l.vmu.Lock()
		l.suspended = false
		l.vmu.Unlock()
		l.run, l.restarts, l.quick, l.ended, l.gaveUp = nil, nil, 0, 0, false
		l.m.logger.Debug("A live encoding resumes", "channel", l.remux.Channel)
	}
	reopen := false
	run := l.run
	if run != nil {
		select {
		case <-run.done:
		default:
			l.watchStall(run)
			return run, nil
		}
		ended := time.Now()
		if run.ended.Sub(run.started) < liveQuickRun {
			if wait := liveBackoff(l.quick); ended.Before(run.ended.Add(wait)) {
				return run, nil
			}
			reopen = run.err != nil && !errors.Is(run.err, ErrInterrupted)
		}
		l.restarts = slices.DeleteFunc(l.restarts, func(at time.Time) bool { return ended.Sub(at) > liveRestartWindow })
		if len(l.restarts) >= liveRestarts {
			err := fmt.Errorf("%w after %d restarts: %w", ErrStopped, len(l.restarts), run.err)
			// A source that refused the stream, as when a recording took
			// its tuner, is a normal event: the player hears it, and the
			// request tells it (see Remux.Refused).
			if !l.gaveUp && !run.refused {
				l.m.logger.Warn("A live encoding gave up: its stream failed too often", "channel", l.remux.Channel, "error", err)
			}
			l.gaveUp = true
			return nil, err
		}
		l.gaveUp = false
		l.restarts = append(l.restarts, ended)
		l.m.logger.Info("A live stream is read again", "channel", l.remux.Channel, "reason", run.err, "restarts", len(l.restarts))
	}
	if reopen && l.opened {
		l.release()
		l.opened = false
	}
	if !l.opened {
		remux, release, err := open(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		l.remux, l.release, l.opened = remux, release, true
	}
	return l.start(), nil
}

// liveBackoff is how long after a run that ended quickly, the quick-th in
// a row, the next one starts: 1, 2, then 4 seconds.
func liveBackoff(quick int) time.Duration {
	return time.Second << min(max(quick-1, 0), 2)
}

// start runs FFmpeg into the encoding's directory, numbering segments on
// from the last run's, so that a player that reloads the playlist does not
// see the stream go back; a run after another, or after the encoding
// resumed, starts with a discontinuity, and writes its own initialization
// segment. Its segments are taken into the buffer as they come (see
// follow). The caller holds l.mu.
func (l *live) start() *liveRun {
	ctx, cancel := context.WithCancel(context.Background())
	restart := l.run != nil || l.next > 0
	run := &liveRun{started: time.Now(), cancel: cancel, done: make(chan struct{})}
	l.run = run
	b := &l.buffer
	b.runFirst, b.discontinue = b.end(), restart && b.last >= 0
	if l.remux.Format == FMP4 {
		b.init = liveInitName(l.next, restart)
	}
	args, method := l.remux.runArgs(l.dir, l.next, restart), l.remux.Encode.method()
	refused, answered, channel := l.remux.Refused, l.remux.Answered, l.remux.Channel
	go l.follow(run)
	go func() {
		defer cancel()
		cmd := exec.CommandContext(ctx, l.m.ffmpegPath(), args...)
		cmd.WaitDelay = 5 * time.Second
		stderr := &tail{limit: 4096}
		cmd.Stderr = stderr
		l.m.logger.Debug("Started a live encoding", "channel", channel, "from", l.next)
		err := cmd.Run()
		l.mu.Lock()
		stalled := run.stalled
		l.mu.Unlock()
		switch {
		case stalled != nil:
			// Ended for its stall, which watchStall told.
			err = stalled
		case ctx.Err() != nil:
			err = ErrStopped
			l.m.logger.Debug("A live encoding was stopped", "channel", channel)
		case err != nil && refused != nil && refused() != nil:
			// Its source refused the stream, as when a recording took its
			// tuner: the playlist tells the player so (see LivePlaylist).
			err = fmt.Errorf("%w: FFmpeg failed: %w", refused(), err)
			run.refused = true
			l.m.logger.Info("A live encoding stopped: its source refused the stream", "channel", channel, "error", err)
		case err != nil:
			// What FFmpeg writes names the files it read by their address
			// on the loopback interface, which holds the source's: only
			// their names are kept.
			err = fmt.Errorf("FFmpeg failed: %w: %s", err, cutAddresses(string(bytes.TrimSpace(stderr.bytes()))))
			err = withAnswer(err, answered, l.progressed(run))
			l.m.logger.Warn("A live encoding failed", "channel", channel, "error", err)
			metrics.EncodingFailed(method)
		default:
			// A live stream does not end: its input was interrupted.
			err = withAnswer(ErrInterrupted, answered, l.progressed(run))
			l.m.logger.Debug("A live stream was interrupted", "channel", channel, "error", err)
		}
		l.mu.Lock()
		l.next = max(l.next, lastSegment(l.dir)+1)
		l.takeIn()
		l.ended++
		run.ended = time.Now()
		if run.ended.Sub(run.started) < liveQuickRun {
			l.quick++
		} else {
			l.quick = 0
		}
		run.err = err
		close(run.done)
		l.mu.Unlock()
	}()
	return run
}

// watchStall ends run, which runs, once it made no segment for the
// manager's liveStall after the encoding played: FFmpeg waits on for good
// for a source whose segments all answer no media. The run fails with
// ErrLiveStalled and what the source answered since its last segment,
// which is logged, and is read again (see ensure). The caller holds l.mu.
func (l *live) watchStall(run *liveRun) {
	if run.stalled != nil || !l.playedLocked() {
		return
	}
	progressed := l.progressed(run)
	stalled := time.Since(progressed)
	if stalled < l.m.liveStall {
		return
	}
	run.stalled = withAnswer(fmt.Errorf("%w for %s", ErrLiveStalled, stalled.Round(time.Second)), l.remux.Answered, progressed)
	l.m.logger.Warn("A live encoding stalled", "channel", l.remux.Channel, "error", run.stalled)
	run.cancel()
}

// progressed is when run last made a segment, its start for none: FFmpeg
// writes its playlist anew with each segment it makes.
func (l *live) progressed(run *liveRun) time.Time {
	info, err := os.Stat(filepath.Join(l.dir, livePlaylist))
	if err != nil || !info.ModTime().After(run.started) {
		return run.started
	}
	return info.ModTime()
}

// late is err, a wait for the encoding's first segments that ran out,
// with what its source answered, if it answered no media.
func (l *live) late(err error) error {
	l.mu.Lock()
	answered := l.remux.Answered
	l.mu.Unlock()
	return withAnswer(err, answered, time.Time{})
}

// withAnswer is err followed by what answered tells, the last file of the
// source that answered no media since a time; err alone when none did.
// The answer is told, not wrapped: what failed is the encoding.
func withAnswer(err error, answered func(since time.Time) error, since time.Time) error {
	if answered == nil {
		return err
	}
	if answer := answered(since); answer != nil {
		return fmt.Errorf("%w; %v", err, answer)
	}
	return err
}

// ffmpegAddress matches an address in what FFmpeg writes, and
// ffmpegHost a host and port it connects to, as it names them when the
// connection fails.
var (
	ffmpegAddress = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s'"<>]+`)
	ffmpegHost    = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}:\d+\b|\[[0-9a-fA-F:.]+\]:\d+`)
)

// cutAddresses replaces each address in text with the name of its file,
// as the analysis does (see fileAnswer in package playback): a name
// without an extension, which may be a token, is not kept. A host and
// port, which on the loopback interface tell nothing, are left out too.
func cutAddresses(text string) string {
	text = ffmpegAddress.ReplaceAllStringFunc(text, func(found string) string {
		if i := strings.IndexAny(found, "?#"); i >= 0 {
			found = found[:i]
		}
		found = strings.TrimRight(found, ".,;:)")
		name := found[strings.LastIndexByte(found, '/')+1:]
		if unescaped, err := url.PathUnescape(name); err == nil {
			name = unescaped
		}
		if path.Ext(name) == "" {
			return "a file named without an extension"
		}
		return name
	})
	return ffmpegHost.ReplaceAllString(text, "Polyfin's relay")
}

// lastSegment is the number of the last segment in a directory, -1 for
// none.
func lastSegment(dir string) int {
	last := -1
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		name, _, _ := strings.Cut(entry.Name(), ".")
		if n, err := strconv.Atoi(name); err == nil {
			last = max(last, n)
		}
	}
	return last
}

// reopened reports whether the input was opened again after a run failed.
func (l *live) reopened() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.restarts) > 0
}

// played reports whether a run wrote a segment.
func (l *live) played() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.playedLocked()
}

// playedLocked is played, l.mu held.
func (l *live) playedLocked() bool {
	return l.next > 0 || l.buffer.last >= 0 || lastSegment(l.dir) >= 0
}

// leave removes the viewers match picks, and suspends the encoding once
// none is active (see settleLocked).
func (l *live) leave(match func(session string, v *viewer) bool, now time.Time) {
	l.vmu.Lock()
	removed := false
	for session, v := range l.viewers {
		if match(session, v) {
			delete(l.viewers, session)
			removed = true
		}
	}
	l.vmu.Unlock()
	// One watched still waits for no input being opened.
	if !removed && l.watched(now) {
		return
	}
	l.mu.Lock()
	finish := l.settleLocked(now)
	l.mu.Unlock()
	if finish != nil {
		finish()
	}
}

// settleLocked suspends the encoding, which runs, once no viewer is
// active, when it keeps a buffer: it then lingers for liveLinger (see
// expired). It returns what finishes the suspension, to call once l.mu
// is released, nil when it does not suspend. The caller holds l.mu.
func (l *live) settleLocked(now time.Time) func() {
	if l.stopped || l.suspended || l.watched(now) || !l.keepsLocked() {
		return nil
	}
	l.vmu.Lock()
	l.suspended = true
	l.vmu.Unlock()
	l.suspendedAt = now
	done := make(chan struct{})
	l.suspending = done
	run, release := l.run, l.release
	l.opened, l.release = false, nil
	l.m.logger.Debug("A live encoding no one watches was suspended, its buffer kept", "channel", l.remux.Channel)
	return func() {
		if run != nil {
			run.cancel()
			<-run.done
		}
		if release != nil {
			release()
		}
		close(done)
	}
}

// expired reports whether the encoding is to be stopped for good: no
// viewer is active, and it keeps no buffer, or it was suspended
// liveLinger ago, or buffers were turned off since.
func (l *live) expired(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.watched(now) {
		return false
	}
	if l.suspended {
		return now.Sub(l.suspendedAt) > liveLinger || l.m.bufferSettings().Length <= 0
	}
	return !l.keepsLocked()
}

// stop ends the encoding and removes its segments.
func (l *live) stop() {
	l.mu.Lock()
	if l.stopped {
		l.mu.Unlock()
		return
	}
	l.stopped = true
	run := l.run
	l.mu.Unlock()
	if run != nil {
		run.cancel()
		<-run.done
	}
	if l.release != nil {
		l.release()
	}
	if err := removeAllShared(l.dir); err != nil {
		l.m.logger.Warn("The segments of a live encoding could not be removed", "error", err)
	}
}

func (m *Manager) stopLives(match func(Key, *live) bool) {
	m.mu.Lock()
	var stopping []*live
	for key, l := range m.lives {
		if match(key, l) {
			stopping = append(stopping, l)
			delete(m.lives, key)
		}
	}
	m.mu.Unlock()
	for _, l := range stopping {
		l.stop()
	}
}

// liveList is the live encodings, suspended ones included.
func (m *Manager) liveList() []*live {
	m.mu.Lock()
	defer m.mu.Unlock()
	lives := make([]*live, 0, len(m.lives))
	for _, l := range m.lives {
		lives = append(lives, l)
	}
	return lives
}

// leaveLives removes the viewers match picks from every live encoding,
// suspends those left unwatched that keep a buffer, and stops the others
// (see expired).
func (m *Manager) leaveLives(match func(l *live, session string, v *viewer) bool) {
	now := time.Now()
	for _, l := range m.liveList() {
		l.leave(func(session string, v *viewer) bool { return match(l, session, v) }, now)
	}
	m.stopLives(func(_ Key, l *live) bool { return l.expired(now) })
}

// tendLives forgets the viewers quiet for liveIdle and liveLinger, which
// will not come back to their play session's window, suspends the live
// encodings no one watches that keep a buffer, and stops those no one
// watches that keep none, or lingered long enough.
func (m *Manager) tendLives() {
	m.leaveLives(func(_ *live, _ string, v *viewer) bool { return time.Since(v.used) > liveIdle+liveLinger })
}

// liveMap is the initialization segment an FFmpeg playlist names.
var liveMap = regexp.MustCompile(`URI="(init(?:-\d+)?\.mp4)"`)

// liveInitName is the initialization segment a run of a live encoding
// writes, its first segment numbered start (see runArgs).
func liveInitName(start int, restart bool) string {
	if restart {
		return "init-" + strconv.Itoa(start) + ".mp4"
	}
	return liveInit
}

// hlsPlaylistPath is the path of the playlist name in dir as FFmpeg's HLS
// muxer is given it: with slashes, which FFmpeg takes on Windows too. The
// muxer writes the initialization segment of fragmented MP4 beside its
// playlist only when the playlist's path holds a slash, and else in the
// folder FFmpeg runs in (hls_init, libavformat/hlsenc.c), where no request
// looks for it: Windows paths hold backslashes.
func hlsPlaylistPath(dir, name string) string {
	return filepath.ToSlash(filepath.Join(dir, name))
}

// liveArgs is FFmpeg's command line for the first run of a live encoding
// writing into dir, its first segment numbered start (see runArgs).
func (r Remux) liveArgs(dir string, start int) []string {
	return r.runArgs(dir, start, false)
}

// runArgs is FFmpeg's command line for a run of a live encoding writing
// into dir, its first segment numbered start; restart marks a run after
// another. The playlist never ends: a live stream that does is read
// again. FFmpeg leaves its segments in place: the buffer removes them
// (see segmentBuffer).
func (r Remux) runArgs(dir string, start int, restart bool) []string {
	args := []string{"-hide_banner", "-nostdin", "-loglevel", "error"}
	if r.Encode != nil {
		args = append(args, r.Encode.inputs()...)
	}
	args = append(args, r.InputOptions...)
	args = append(args, r.decoderArgs()...)
	args = append(args, "-i", r.Input, "-map", "0:"+strconv.Itoa(r.Video))
	if r.Audio >= 0 {
		args = append(args, "-map", "0:"+strconv.Itoa(r.Audio))
	}
	args = append(args, "-map_metadata", "-1", "-map_chapters", "-1", "-c", "copy")
	if r.Encode != nil {
		// A keyframe starts every segment of converted video.
		args = append(args, r.Encode.encoderArgs("expr:gte(t,n_forced*"+strconv.Itoa(liveSegment)+")", "")...)
	}
	if r.VideoTag != "" {
		args = append(args, "-tag:v", r.VideoTag)
	}
	if r.Audio >= 0 && r.AudioCodec != "" {
		args = append(args, r.audioArgs()...)
	} else if r.Audio >= 0 && r.ADTS && r.Format == FMP4 {
		args = append(args, "-bsf:a", "aac_adtstoasc")
	}
	args = append(args, r.threadArgs()...)
	flags := "independent_segments+temp_file+omit_endlist"
	if restart {
		flags += "+discont_start"
	}
	init := liveInitName(start, restart)
	args = append(args, "-f", "hls", "-hls_init_time", strconv.Itoa(liveInitTime), "-hls_time", strconv.Itoa(liveSegment),
		"-hls_list_size", strconv.Itoa(liveWindow), "-hls_flags", flags, "-start_number", strconv.Itoa(start))
	if r.Format == FMP4 {
		args = append(args, "-hls_segment_type", "fmp4", "-hls_fmp4_init_filename", init)
	} else {
		args = append(args, "-hls_segment_type", "mpegts")
	}
	return append(args, "-hls_segment_filename", filepath.Join(dir, "%d."+r.Format.Extension()), hlsPlaylistPath(dir, livePlaylist))
}

// decoderArgs are FFmpeg's input options for the decoder of the converted
// audio, for the Audio stream alone: none when it is copied.
func (r Remux) decoderArgs() []string {
	if r.Audio < 0 || r.AudioCodec == "" {
		return nil
	}
	args := make([]string, 0, len(r.AudioDecoder))
	for i := 0; i+1 < len(r.AudioDecoder); i += 2 {
		args = append(args, "-"+r.AudioDecoder[i]+":"+strconv.Itoa(r.Audio), r.AudioDecoder[i+1])
	}
	return args
}

// audioArgs are FFmpeg's options converting the audio, none when it is
// copied.
func (r Remux) audioArgs() []string {
	if r.Audio < 0 || r.AudioCodec == "" {
		return nil
	}
	args := []string{"-c:a", r.AudioCodec, "-ac", strconv.Itoa(r.AudioChannels)}
	if r.AudioBitrate > 0 {
		args = append(args, "-b:a", strconv.FormatInt(r.AudioBitrate, 10))
	}
	if r.AudioRate > 0 {
		args = append(args, "-ar", strconv.Itoa(r.AudioRate))
	}
	if r.AudioFilter != "" {
		args = append(args, "-af", r.AudioFilter)
	}
	return args
}

// threadArgs bound the threads of a conversion; a copy needs none.
func (r Remux) threadArgs() []string {
	if r.Threads <= 0 || r.Encode == nil && (r.Audio < 0 || r.AudioCodec == "") {
		return nil
	}
	return []string{"-threads", strconv.Itoa(r.Threads)}
}
