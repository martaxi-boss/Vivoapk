// Package plays follows what users play, from the reports Jellyfin apps
// send, and keeps a history of the videos played for the statistics.
//
// The Tracker turns the reports into playbacks, which start, pause, resume
// and stop, and tells each change once, and each position reported in
// between: the notifications send them, and the History keeps the videos
// that stopped.
package plays

import (
	"context"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// The kinds of what is played; HomeVideo is a video: a local folder's home
// video, or a title neither a movie nor a series, or one of its videos.
const (
	Movie     = "movie"
	Episode   = "episode"
	Channel   = "channel"
	Recording = "recording"
	Replay    = "replay"
	HomeVideo = "video"
	Song      = "song"
	Audiobook = "audiobook"
)

// Video reports whether kind is a video, which the history keeps; songs
// and audiobooks are only told.
func Video(kind string) bool {
	switch kind {
	case Movie, Episode, Channel, Recording, Replay, HomeVideo:
		return true
	}
	return false
}

// How a playback reaches its app, from the least to the most work for the
// server.
const (
	// DirectPlay: the app reads the file as it is.
	DirectPlay = "direct_play"
	// DirectStream: the file is remuxed for the app, its tracks copied.
	DirectStream = "direct_stream"
	// Conversion: the video or the audio is converted.
	Conversion = "conversion"
)

// Methods lists the play methods, from the least to the most work.
var Methods = []string{DirectPlay, DirectStream, Conversion}

// heavier returns the method of a and b that converts more: a playback
// that was converted for a while counts as converted.
func heavier(a, b string) string {
	rank := func(method string) int {
		for i, m := range Methods {
			if m == method {
				return i + 1
			}
		}
		return 0
	}
	if rank(b) > rank(a) {
		return b
	}
	return a
}

// Converted tells what a Conversion converts: its video, its audio, or
// both. A playback converted for a while counts what was converted at any
// time.
type Converted struct {
	Video, Audio bool
}

// Or is what c and d convert together.
func (c Converted) Or(d Converted) Converted {
	return Converted{Video: c.Video || d.Video, Audio: c.Audio || d.Audio}
}

// Title is what is played, as it was called when it played: its item, its
// kind (see Movie and the others), its name, its series, season and number
// for an episode, its channel for a channel, a Replay programme or a
// recording, and its artist for a song.
type Title struct {
	Item        accounts.ID
	Kind        string
	Name        string
	SeriesID    accounts.ID
	SeriesName  string
	Season      int
	Episode     int
	ChannelID   accounts.ID
	ChannelName string
	Artist      string
}

// The kinds of reports.
const (
	ReportStart = iota
	ReportProgress
	ReportStop
)

// Report is what an app reported about what it plays.
type Report struct {
	// Kind is ReportStart, ReportProgress or ReportStop.
	Kind int
	// Device is the sign-in the report comes from: one device plays one
	// thing at a time. DeviceID is the identifier the app gave its device
	// as it signed in.
	Device   accounts.ID
	DeviceID string
	User     accounts.ID
	UserName string
	// App and DeviceName name the app and the device, as they signed in.
	App        string
	DeviceName string
	Title      Title
	// Position is where the playback is, when PositionKnown.
	Position      time.Duration
	PositionKnown bool
	Paused        bool
	// Method is how the playback reaches the app, empty when the report
	// does not tell; Converted, for a Conversion, what it converts.
	Method    string
	Converted Converted
	// Shared is set for a guest playing through a share link of User's:
	// Device is then the guest's playback.
	Shared bool
	// Sent is the bytes Polyfin sent the device so far, as its meter
	// counts them (see the bandwidth package): a total that only grows,
	// but when the meter starts again, 0 when nothing is counted.
	Sent int64
}

// Playback is one playback of a title on a device, from its start to its
// end.
type Playback struct {
	// Device is the sign-in it plays on, DeviceID the identifier the app
	// gave its device.
	Device     accounts.ID
	DeviceID   string
	User       accounts.ID
	UserName   string
	App        string
	DeviceName string
	Title      Title
	Started    time.Time
	// LastReport is when the app last reported it; Ended is when it ended,
	// zero until then.
	LastReport time.Time
	Ended      time.Time
	// Played is how long it played, its pauses left out.
	Played   time.Duration
	Position time.Duration
	Paused   bool
	// Method is the method that converted most while it played (see
	// Methods), empty when no report told; Converted is what a Conversion
	// converted at any time while it played.
	Method    string
	Converted Converted
	// Shared is set for a guest's playback through a share link.
	Shared bool
	// Sent is the bytes Polyfin sent the app for it: those the device was
	// sent since its previous playback ended, as an app fetches the start
	// of a file before it reports the playback. sentFrom is the device's
	// total it counts from.
	Sent     int64
	sentFrom int64
}

// The changes of a playback. Progressed is a position reported while the
// playback neither paused nor resumed.
const (
	Started    = "started"
	Paused     = "paused"
	Resumed    = "resumed"
	Progressed = "progressed"
	Stopped    = "stopped"
)

// Change is a playback that started, paused, resumed, progressed or
// stopped, as it was then.
type Change struct {
	Kind     string
	Playback Playback
}

// At is when the change happened.
func (c Change) At() time.Time {
	switch c.Kind {
	case Started:
		return c.Playback.Started
	case Stopped:
		return c.Playback.Ended
	}
	return c.Playback.LastReport
}

const (
	// StaleAfter is how long after its last report a playback is ended,
	// at that report, as Jellyfin ends playbacks that stop reporting: an
	// app that closes without a stop report leaves one behind.
	StaleAfter = 5 * time.Minute
	// maxGap bounds the time counted played between two reports: an app
	// that went to sleep while playing does not count the night.
	maxGap = 2 * time.Minute
	// sweepEvery is how often stale playbacks are looked for.
	sweepEvery = 30 * time.Second
)

// Tracker follows the playback of each device.
type Tracker struct {
	now    func() time.Time
	listen func(Change)

	mu      sync.Mutex
	playing map[accounts.ID]*Playback
	// sentEnded is each device's total of bytes sent when its last
	// playback ended, which the next one counts from.
	sentEnded map[accounts.ID]int64
	// lastEnded is each device's playback that ended last, its stop
	// told, for an hour (see forgetEndedAfter).
	lastEnded map[accounts.ID]endedPlayback
	// telling keeps the changes told in order: it is taken before mu is
	// released.
	telling sync.Mutex
}

// endedPlayback is the title of a device's last playback, and when it
// ended.
type endedPlayback struct {
	item accounts.ID
	at   time.Time
}

const (
	// trailingAfterEnd is how long after a playback ended, by a stop
	// report or another title, a progress report of its title is the
	// app's last progress, overtaking or trailing the stop or the switch:
	// it starts nothing. A playback Sweep ended ended at its last report,
	// longer ago.
	trailingAfterEnd = time.Minute
	// forgetEndedAfter is how long a device's last ended playback is kept,
	// so that its late stop is not told twice; devices that play once, as
	// IPTV apps' streams, are forgotten then.
	forgetEndedAfter = time.Hour
)

// NewTracker returns a tracker that tells listen each change, one at a
// time, in order.
func NewTracker(listen func(Change)) *Tracker {
	return &Tracker{now: time.Now, listen: listen, playing: map[accounts.ID]*Playback{}, sentEnded: map[accounts.ID]int64{},
		lastEnded: map[accounts.ID]endedPlayback{}}
}

// Report applies an app's report. A start, or a progress report of
// another title than the one the device plays, ends the one it played; a
// report while the device plays nothing starts a playback, as when
// Polyfin started after the app's start report. A progress report of the
// title the device's last playback, just ended, played changes nothing
// (see trailingAfterEnd). A stop ends the playback of its title alone: a
// stop of what the device does not play is told as a playback that
// played nothing, as after Polyfin restarted, unless the device's last
// playback ended was of that title, whose stop was told. A progress
// report that neither pauses nor resumes is told as Progressed, with its
// position.
func (t *Tracker) Report(r Report) {
	if r.User == (accounts.ID{}) || r.Title.Item == (accounts.ID{}) {
		return
	}
	t.mu.Lock()
	now := t.now()
	var changes []Change
	p := t.playing[r.Device]
	held := p != nil && p.Title.Item == r.Title.Item
	last, ended := t.lastEnded[r.Device]
	ended = ended && last.item == r.Title.Item
	switch {
	case r.Kind == ReportStop && !held:
		if !ended {
			changes = append(changes, t.stopUnheld(r, now))
		}
		t.tell(changes)
		return
	case r.Kind == ReportProgress && !held && ended && now.Sub(last.at) < trailingAfterEnd:
		t.mu.Unlock()
		return
	}
	if p != nil && !held {
		changes = append(changes, t.end(r.Device, p, now))
		p = nil
	}
	switch {
	case r.Kind == ReportStop:
		p.apply(r)
		changes = append(changes, t.end(r.Device, p, now))
	case p == nil:
		p = &Playback{Device: r.Device, DeviceID: r.DeviceID, User: r.User, UserName: r.UserName, App: r.App, DeviceName: r.DeviceName,
			Title: r.Title, Started: now, LastReport: now, Paused: r.Paused, Shared: r.Shared}
		p.sentFrom = t.sentEnded[r.Device]
		delete(t.sentEnded, r.Device)
		if p.sentFrom > r.Sent {
			// The device's meter started again since.
			p.sentFrom = 0
		}
		p.apply(r)
		t.playing[r.Device] = p
		changes = append(changes, Change{Kind: Started, Playback: *p})
	default:
		wasPaused := p.Paused
		advance(p, now)
		p.apply(r)
		p.Paused = r.Paused
		switch {
		case p.Paused && !wasPaused:
			changes = append(changes, Change{Kind: Paused, Playback: *p})
		case !p.Paused && wasPaused:
			changes = append(changes, Change{Kind: Resumed, Playback: *p})
		case r.Kind == ReportProgress:
			changes = append(changes, Change{Kind: Progressed, Playback: *p})
		}
	}
	t.tell(changes)
}

// stopUnheld is the stop r reports of a title the device does not play:
// a playback that started and ended now, having played nothing, with what
// r tells of it but the bytes sent, which belong to no playback known. It
// is called with t.mu held.
func (t *Tracker) stopUnheld(r Report, now time.Time) Change {
	p := Playback{Device: r.Device, DeviceID: r.DeviceID, User: r.User, UserName: r.UserName, App: r.App, DeviceName: r.DeviceName,
		Title: r.Title, Started: now, LastReport: now, Ended: now, Paused: r.Paused, Shared: r.Shared, sentFrom: r.Sent}
	p.apply(r)
	t.lastEnded[r.Device] = endedPlayback{item: r.Title.Item, at: now}
	return Change{Kind: Stopped, Playback: p}
}

// apply takes what a report tells of a playback: its position, its method
// and what it converts, and the bytes sent. A meter started again, as one
// forgotten while a playback paused long, counts on from what was sent
// before.
func (p *Playback) apply(r Report) {
	if r.PositionKnown {
		p.Position = max(r.Position, 0)
	}
	p.Method = heavier(p.Method, r.Method)
	p.Converted = p.Converted.Or(r.Converted)
	if r.Sent < p.sentFrom+p.Sent {
		p.sentFrom = r.Sent - p.Sent
	}
	p.Sent = r.Sent - p.sentFrom
}

// advance counts the time played since the last report, unless paused,
// up to maxGap.
func advance(p *Playback, now time.Time) {
	if !p.Paused {
		p.Played += min(max(now.Sub(p.LastReport), 0), maxGap)
	}
	p.LastReport = now
}

// end ends the playback p of device now, after counting the time played
// since its last report. It is called with t.mu held.
func (t *Tracker) end(device accounts.ID, p *Playback, now time.Time) Change {
	advance(p, now)
	p.Ended = now
	t.ended(device, p)
	return Change{Kind: Stopped, Playback: *p}
}

// ended forgets the playback p of device, noting it as the device's last
// ended (see endedPlayback), and the device's total of bytes sent, which
// its next playback counts from; a guest's playback, whose device plays
// once, notes none. It is called with t.mu held.
func (t *Tracker) ended(device accounts.ID, p *Playback) {
	delete(t.playing, device)
	t.lastEnded[device] = endedPlayback{item: p.Title.Item, at: p.Ended}
	if !p.Shared {
		t.sentEnded[device] = p.sentFrom + p.Sent
	}
}

// tell releases t.mu and tells changes, in order.
func (t *Tracker) tell(changes []Change) {
	t.telling.Lock()
	t.mu.Unlock()
	defer t.telling.Unlock()
	for _, c := range changes {
		t.listen(c)
	}
}

// Sweep ends the playbacks whose app stopped reporting StaleAfter ago, at
// their last report, and forgets the playbacks that ended
// forgetEndedAfter ago.
func (t *Tracker) Sweep() {
	t.mu.Lock()
	now := t.now()
	var changes []Change
	for device, p := range t.playing {
		if now.Sub(p.LastReport) >= StaleAfter {
			changes = append(changes, t.endStale(device, p))
		}
	}
	for device, last := range t.lastEnded {
		if now.Sub(last.at) >= forgetEndedAfter {
			delete(t.lastEnded, device)
		}
	}
	t.tell(changes)
}

// endStale ends p at its last report, counting nothing after it. It is
// called with t.mu held.
func (t *Tracker) endStale(device accounts.ID, p *Playback) Change {
	p.Ended = p.LastReport
	t.ended(device, p)
	return Change{Kind: Stopped, Playback: *p}
}

// Playing reports whether a device plays item now, paused or not.
func (t *Tracker) Playing(item accounts.ID) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, p := range t.playing {
		if p.Title.Item == item {
			return true
		}
	}
	return false
}

// Run sweeps the stale playbacks until ctx ends.
func (t *Tracker) Run(ctx context.Context) {
	ticker := time.NewTicker(sweepEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.Sweep()
		}
	}
}

// Close ends every playback at its last report, as Polyfin stops.
func (t *Tracker) Close() {
	t.mu.Lock()
	var changes []Change
	for device, p := range t.playing {
		changes = append(changes, t.endStale(device, p))
	}
	t.tell(changes)
}
