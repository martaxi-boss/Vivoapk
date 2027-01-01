package jellyfin

import (
	"slices"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/plays"
)

// maxTitleSessions bounds the play sessions remembered for a device's
// title: an app replaying a title, or changing its audio track, starts a
// new one each time. maxSeenSessions bounds those remembered of every
// title, to know a late report of one the device left.
const (
	maxTitleSessions = 8
	maxSeenSessions  = 16
)

// titleSessions remembers, by device, the title it plays and the play
// sessions it reported for it, so that a device moving on to another title
// without stopping the one before ends the repackaging and conversions of
// that playback (see leaveTitle).
type titleSessions struct {
	mu    sync.Mutex
	plays map[accounts.ID]*titlePlay
}

// titlePlay remembers the current title and its conversions, the
// recently ended titles and a bounded set of session IDs for this device.
// A player may reopen a title without first stopping its previous stream.
type titlePlay struct {
	mu    sync.Mutex
	ended []endedTitle
	title accounts.ID
	// conversionTitle stays put until a start or a named session
	// confirms a change of title.
	conversionTitle accounts.ID
	sessions        []string
	latest          string
	offered         string
	seen            []string
}

// A delayed timer on a player without session IDs can outlive the next
// playback too. Keep each title's own deadline, bounded like seen.
type endedTitle struct {
	title      accounts.ID
	at         time.Time
	keptResume bool
}

func (p *titlePlay) rememberEnd(title accounts.ID, now time.Time) {
	p.ended = slices.DeleteFunc(p.ended, func(e endedTitle) bool {
		return e.title == title || now.Sub(e.at) >= plays.TrailingAfterEnd
	})
	if len(p.ended) == maxSeenSessions {
		p.ended = slices.Delete(p.ended, 0, 1)
	}
	p.ended = append(p.ended, endedTitle{title: title, at: now})
}

func newTitleSessions() *titleSessions {
	return &titleSessions{plays: map[accounts.ID]*titlePlay{}}
}

// A device's reports must update its session, resume point and history in
// the same order. No other device waits while those changes are saved.
func (s *titleSessions) device(id accounts.ID) *titlePlay {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.plays[id] == nil {
		s.plays[id] = new(titlePlay)
	}
	return s.plays[id]
}

// offered remembers a new PlaybackInfo on a device already reporting.
// Some players send only a stop for a new selection. The offer alone
// never changes which stream the device is playing.
func (s *titleSessions) offered(device accounts.ID, session string) {
	s.mu.Lock()
	p := s.plays[device]
	s.mu.Unlock()
	if p != nil {
		p.mu.Lock()
		p.offered = session
		p.mu.Unlock()
	}
}

// accept filters overtaken reports before they change the live session
// or the resume point. Positions cannot order reports, as users seek.
// A fresh session may first report progress or even stop (after a server
// restart). Remember that stop too.
func (p *titlePlay) accept(event playbackEvent, session string, title accounts.ID, active bool, now time.Time) bool {
	recent := len(p.ended) > 0 && now.Sub(p.ended[len(p.ended)-1].at) < plays.TrailingAfterEnd
	known := session != "" && slices.Contains(p.seen, session)
	switch {
	case active && known && session != p.latest:
		return false
	case active && event == playbackStopped:
		if title != (accounts.ID{}) && p.title != (accounts.ID{}) && title != p.title {
			return false
		}
		if session != "" && p.latest != "" && session != p.latest && session != p.offered {
			return false
		}
	case session == "" && event == playbackProgressed && (!active || title != p.title):
		// An early stop that preserved an older resume point can be
		// followed by the player's actual seek. Never let it displace
		// a different title that has started in the meantime.
		if slices.ContainsFunc(p.ended, func(e endedTitle) bool {
			return e.title == title && now.Sub(e.at) < plays.TrailingAfterEnd && (active || p.title != title || !e.keptResume)
		}) {
			return false
		}
	case !active && known && recent && event != playbackStarted:
		return false
	}
	if session != "" && !known {
		p.seen = append(p.seen, session)
		if len(p.seen) > maxSeenSessions {
			p.seen = slices.Delete(p.seen, 0, len(p.seen)-maxSeenSessions)
		}
	}
	if event == playbackStopped {
		p.rememberEnd(title, now)
		p.latest, p.offered = "", ""
		return true
	}
	if active && title != p.title {
		p.rememberEnd(p.title, now)
	}
	if !active || title != p.title || event == playbackStarted || session != "" && session != p.latest {
		p.latest, p.offered = session, ""
	}
	p.title = title
	return true
}

// leaveTitle notes an accepted start or progress report. Switching titles
// ends the conversions the device left behind, but replaying the same
// title (for example to change audio tracks) leaves them to the player.
// The device lock is held throughout.
func (h *Handler) leaveTitle(played *titlePlay, title accounts.ID, event playbackEvent, session string) (current, switched bool) {
	sameTitle := played.conversionTitle == title
	if !sameTitle && session == "" && event == playbackProgressed && len(played.sessions) > 0 {
		// Without a start or a session ID, do not stop a known conversion.
		return false, false
	}
	var left []string
	if !sameTitle {
		left = slices.DeleteFunc(played.sessions, func(s string) bool { return s == session })
		played.conversionTitle, played.sessions = title, nil
	}
	if session != "" && !slices.Contains(played.sessions, session) {
		played.sessions = append(played.sessions, session)
		if len(played.sessions) > maxTitleSessions {
			played.sessions = slices.Delete(played.sessions, 0, len(played.sessions)-maxTitleSessions)
		}
	}
	for _, session := range left {
		h.Playback.StopRemux(session)
	}
	return true, !sameTitle
}
