package library

import (
	"bytes"
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
)

// Twins: channels mapped to the same guide channel.
//
// Several channels take their programmes from one guide channel: an IPTV
// list's quality variants of a channel ("Zeb FHD", "Zeb HD", "Zeb SD")
// sharing a tvg-id, in categories by quality that Merge quality variants
// does not merge, or a channel two catalogs, or two sections of one,
// list under identifiers of their own, mapped by name. Each one airs the
// guide channel's programmes, and the guide and the programme listings
// give each its own, which apps show on its row.
//
// What airs now (On Now) and the other recommended programmes, which
// apps show as cards without a channel name and play the channel of, list
// a guide channel's programme once instead: on the first of its twins
// that plays, the user's favorites first when the listing puts them
// first (see GuideQuery.First), then by channel number, among those the
// user's channel rule shows, as any channel listed. A twin plays unless
// it is known to play nothing now: an IPTV channel every stream of which
// is left out as found dead or silent (see iptv.Service.DeadChannels),
// or a channel whose last play found no stream that plays (see
// ChannelUnplayable). When none plays, the first one carries it. The
// programme is the one the guide lists on that twin's row, by the same
// identifier.

// unplayableFor is how long a channel whose play found no stream that
// plays is passed over for its twins (see ChannelUnplayable), unless it
// plays meanwhile.
const unplayableFor = 6 * time.Hour

// unplayableKey is a channel whose play found nothing that plays, for one
// user, or for every user with a zero user.
type unplayableKey struct {
	user, channel accounts.ID
}

// ChannelUnplayable notes that a play of channel by user found no stream
// that plays: for every user when its streams are at fault (it has none,
// or they all failed or were left out), for user alone when only what
// they may play is (a conversion they may not have, their bitrate or
// quality group). Until the channel plays, or for unplayableFor, its
// twins carry the programmes of their guide channel (see livetwins.go).
func (s *Service) ChannelUnplayable(user, channel accounts.ID, everyone bool) {
	if everyone {
		user = accounts.ID{}
	}
	s.unplayable.Put(unplayableKey{user, channel}, struct{}{})
}

// ChannelPlayed notes that a play of channel by user found a stream that
// plays (see ChannelUnplayable).
func (s *Service) ChannelPlayed(user, channel accounts.ID) {
	s.unplayable.Delete(unplayableKey{channel: channel})
	s.unplayable.Delete(unplayableKey{user, channel})
}

// StreamsWithheld reports whether one of the server's addons that would
// list streams of item is one user does not use: one its Used by leaves
// them out of, or every server addon for a user who browses their own
// only. What their play found then tells nothing of what others find,
// and is noted for them alone (see ChannelUnplayable).
func (s *Service) StreamsWithheld(ctx context.Context, user accounts.User, item accounts.ID) (bool, error) {
	t, v, err := s.target(ctx, user, item)
	if err != nil {
		return false, err
	}
	used := make(map[accounts.ID]bool, len(v.addons))
	for _, entry := range v.addons {
		used[entry.addon.ID] = true
	}
	list, err := s.addons.Addons(ctx, addons.Shared())
	if err != nil {
		return false, err
	}
	for _, addon := range list {
		// An IPTV source's channel is only its source's to play.
		if !addon.Enabled || used[addon.ID] || addon.Stremio() && strings.HasPrefix(t.id, iptv.IDPrefix) {
			continue
		}
		if serves(installed{addon: addon, shared: true}, "stream", t.metaType, t.id) {
			return true, nil
		}
	}
	return false, nil
}

// unplayableBy reports whether a play of channel found nothing that plays
// lately, for every user or for user.
func (s *Service) unplayableBy(user, channel accounts.ID) bool {
	if _, ok := s.unplayable.Get(unplayableKey{channel: channel}); ok {
		return true
	}
	_, ok := s.unplayable.Get(unplayableKey{user, channel})
	return ok
}

// twins are the channels of a listing of each programme once (see
// GuideQuery.OneTwin) that share their guide channel, by guide channel,
// each group in the order its carrier is looked for in (the channels of
// GuideQuery.First first, as the listing orders them, then by number),
// and the carriers chosen so far. A listing that reads a part of its
// channels at a time (see firstChannelsPrograms) chooses the carriers of
// the groups of that part only, reading the stream health of their
// channels alone.
type twins struct {
	s       *Service
	user    accounts.ID
	groups  [][]Item
	groupOf map[string]int
	chosen  []bool
	leftOut map[string]bool
}

// twinsOf groups the channels of channels, but those of skip, that share
// their guide channel, those of first first; nil when none do.
func (s *Service) twinsOf(ctx context.Context, v view, user accounts.User, channels map[string]Item, skip map[string]bool,
	first map[accounts.ID]bool) (*twins, error) {
	mapped, byID, err := s.guideMappings(ctx, v, channels, skip)
	if err != nil {
		return nil, err
	}
	type guideChannel struct {
		guide   accounts.ID
		xmltvID string
	}
	groups := map[guideChannel][]Item{}
	for id, m := range mapped {
		key := guideChannel{m.guide, m.xmltvID}
		groups[key] = append(groups[key], byID[id])
	}
	t := &twins{s: s, user: user.ID, groupOf: map[string]int{}, leftOut: map[string]bool{}}
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		slices.SortFunc(group, func(a, b Item) int {
			return cmp.Or(compareFirst(first, a.ID, b.ID), CompareChannelNumbers(a.Number, b.Number), bytes.Compare(a.ID[:], b.ID[:]))
		})
		for _, channel := range group {
			t.groupOf[channel.StremioID] = len(t.groups)
		}
		t.groups = append(t.groups, group)
	}
	if len(t.groups) == 0 {
		return nil, nil
	}
	t.chosen = make([]bool, len(t.groups))
	return t, nil
}

// skip returns the channels whose XMLTV programmes a part of the listing
// does not list: those of skip, and the twins of the part's channels
// that leave theirs to another. It chooses the carriers of the part's
// groups not chosen yet: the first of each that plays, else its first.
func (t *twins) skip(ctx context.Context, part map[string]Item, skip map[string]bool) (map[string]bool, error) {
	if t == nil {
		return skip, nil
	}
	var choosing []int
	var ids []accounts.ID
	for stremioID := range part {
		i, ok := t.groupOf[stremioID]
		if !ok || t.chosen[i] {
			continue
		}
		t.chosen[i] = true
		choosing = append(choosing, i)
		for _, channel := range t.groups[i] {
			ids = append(ids, channel.ID)
		}
	}
	if len(choosing) > 0 {
		var dead map[accounts.ID]bool
		if t.s.iptv != nil {
			var err error
			if dead, err = t.s.iptv.DeadChannels(ctx, ids); err != nil {
				return nil, err
			}
		}
		for _, i := range choosing {
			group := t.groups[i]
			carrier := 0
			for j, channel := range group {
				if !dead[channel.ID] && !t.s.unplayableBy(t.user, channel.ID) {
					carrier = j
					break
				}
			}
			for j, channel := range group {
				if j != carrier {
					t.leftOut[channel.StremioID] = true
				}
			}
		}
	}
	if len(t.leftOut) == 0 {
		return skip, nil
	}
	merged := maps.Clone(skip)
	if merged == nil {
		merged = map[string]bool{}
	}
	maps.Copy(merged, t.leftOut)
	return merged, nil
}
