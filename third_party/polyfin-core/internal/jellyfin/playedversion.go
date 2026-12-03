package jellyfin

import (
	"context"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/playback"
)

// chosenKey names a device's choice for a title.
type chosenKey struct{ device, title accounts.ID }

// Device choices are kept by device and title, so that a device playing
// another title keeps its choice for the first: the version its last
// PlaybackInfo for the title chose, or its last play of the title with no
// play session started with (see lastChosen). Apps playing a title's
// first version as it is, as jellyfin-web does, report the title's own
// identifier and no play session, which name no version (see
// playedVersion). The choices are kept a day, and at most
// maxChosenVersions of them, the least recently used dropped first.
const (
	maxChosenVersions = 10000
	chosenVersionsTTL = 24 * time.Hour
)

func newChosenVersions() *cache.Cache[chosenKey, accounts.ID] {
	return cache.New[chosenKey, accounts.ID](maxChosenVersions, chosenVersionsTTL)
}

// choseVersion notes the version chosen for a device's play of a title.
func (h *Handler) choseVersion(device, title, version accounts.ID) {
	if device == (accounts.ID{}) {
		return
	}
	h.chosen.Put(chosenKey{device, title}, version)
}

// chosenFor is the device's choice for a title (see choseVersion).
func (h *Handler) chosenFor(device, title accounts.ID) (accounts.ID, bool) {
	return h.chosen.Get(chosenKey{device, title})
}

// playedVersion is the version a device's playback reads: the one its
// play session names; else its media source, when that is a version
// listed; else the version the device's last PlaybackInfo chose for the
// title it plays. jellyfin-web playing a title's first version as it is
// reports no play session, and the title's own identifier as its media
// source, which stands for the first version PlaybackInfo offered, not
// always the title's first. Failing those, the media source as reported;
// ok is false when it names nothing.
func (h *Handler) playedVersion(device accounts.ID, playing playback.NowPlaying) (accounts.ID, bool) {
	if grant, err := h.Playback.Signer().Verify(playing.PlaySessionID); err == nil {
		return grant.Version, true
	}
	source, err := accounts.ParseID(playing.MediaSourceID)
	if err == nil && h.Library != nil {
		if _, known := h.Library.KnownVersion(source); known {
			return source, true
		}
	}
	if chosen, ok := h.chosenFor(device, h.titleOf(playing.Item)); ok {
		return chosen, true
	}
	return source, err == nil
}

// versionPlaying is the version the device asking plays now, when it
// plays item (see playedVersion): ok is false when it plays nothing, or
// another title, or a version Polyfin cannot tell apart from the title's
// first, as a media source named after the title, with no play session
// and no PlaybackInfo choice of the device to tell it.
func (h *Handler) versionPlaying(ctx context.Context, item library.Item) (accounts.ID, bool) {
	device := callerFrom(ctx).Device.ID
	if device == (accounts.ID{}) {
		return accounts.ID{}, false
	}
	playing, ok := h.sessions.Playing(device)
	if !ok || h.titleOf(playing.Item) != item.ID {
		return accounts.ID{}, false
	}
	version, ok := h.playedVersion(device, playing)
	return version, ok && version != item.ID
}
