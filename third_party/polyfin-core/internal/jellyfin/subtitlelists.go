package jellyfin

import (
	"maps"
	"slices"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// listedKey names the subtitle files of an item described for a user:
// users see different sources (see addons.UsedBy), and so different files,
// at different indexes, and the description for one user does not replace
// another's.
type listedKey struct {
	User, Item accounts.ID
}

// listedSubtitles are a title's subtitle files as they were described for
// a user. Its fields are exported for the cache to size them (see
// cache.JSONSize).
type listedSubtitles struct {
	Files []library.ExternalSubtitle
	// Added counts the last of Files, kept after the list was first
	// described: they come after the tracks of each version (see
	// titleSubtitles).
	Added int
	// Tails are, by version, what was listed after its tracks, in order
	// (see tailOrder).
	Tails map[string][]int `json:",omitempty"`
}

// titleSubtitles are a title's subtitle files as described for user, when
// they are kept for one. The first come before each version's own files
// and tracks among its streams; the others, listed since, come after them
// (see versionFiles), so that a version's own streams keep the indexes an
// app was given.
type titleSubtitles struct {
	files []library.ExternalSubtitle
	first int
	user  accounts.ID
}

// allFirst describes files as listed at once, kept for nobody: all before
// the versions' own streams.
func allFirst(files []library.ExternalSubtitle) titleSubtitles {
	return titleSubtitles{files: files, first: len(files)}
}

// keepSubtitles remembers the subtitle files of item described for user,
// and returns those to describe: the files kept before, at their index
// still, then those of files not among them, in their order. An index an
// app was given thus names the same file for as long as the list is kept,
// whatever the addons list meanwhile: its subtitle and stream requests,
// which name files by index, come after the PlaybackInfo that described
// them. The files not in the list first kept come after each version's
// own files and tracks, which keep their indexes too. A file an addon no
// longer lists stays in place; a file a user adds or deletes forgets the
// lists of its title (see forgetSubtitles).
func (h *Handler) keepSubtitles(user accounts.User, item accounts.ID, files []library.ExternalSubtitle) titleSubtitles {
	described := titleSubtitles{user: user.ID}
	// A list too large for the cache is described all the same, unkept.
	h.subtitleFiles.Update(listedKey{user.ID, item}, func(kept listedSubtitles, ok bool) (listedSubtitles, bool) {
		all := appendNewFiles(kept.Files, files)
		added := 0
		if ok {
			added = kept.Added + len(all) - len(kept.Files)
		}
		described.files, described.first = all, len(all)-added
		return listedSubtitles{Files: all, Added: added, Tails: kept.Tails}, true
	})
	return described
}

// tailOrder returns the order of what the version of identifier version
// lists after its tracks for user (see playback.AppendTail), each entry a
// text copy of one of its picture subtitles, -1-slot, or the place of a
// file of its title listed later: those listed before, in their order,
// then those of copies, slots of copies listed now, and of the later
// files listed now, later of them, not among them, the copies by slot
// first. The order is kept with the user's list of item, if there is one,
// when persist is set, as for a description: an entry is never removed,
// so that one an answer lacks for a while, as a copy whose text could not
// be read, comes back at its place (see tailItems).
func (h *Handler) tailOrder(user, item, version accounts.ID, copies []int, later int, persist bool) []int {
	appendNew := func(before []int) []int {
		order := before[:len(before):len(before)]
		for _, slot := range copies {
			if !slices.Contains(order, -1-slot) {
				order = append(order, -1-slot)
			}
		}
		for place := range later {
			if !slices.Contains(order, place) {
				order = append(order, place)
			}
		}
		return order
	}
	if user == (accounts.ID{}) {
		return appendNew(nil)
	}
	if !persist {
		kept, _ := h.subtitleFiles.Get(listedKey{user, item})
		return appendNew(kept.Tails[version.String()])
	}
	var order []int
	h.subtitleFiles.Update(listedKey{user, item}, func(kept listedSubtitles, ok bool) (listedSubtitles, bool) {
		before := kept.Tails[version.String()]
		order = appendNew(before)
		if !ok || len(order) == len(before) {
			return kept, false
		}
		kept.Tails = maps.Clone(kept.Tails)
		if kept.Tails == nil {
			kept.Tails = map[string][]int{}
		}
		kept.Tails[version.String()] = order
		return kept, true
	})
	return order
}

// shownSubtitles returns the subtitle files of item to describe for user
// where nothing plays, as item details: those kept, then the others of
// files, as keepSubtitles would keep them, but kept only when none were,
// and complete, a list missing no addon's. The files a play was described
// with are thus served by their indexes whatever the details listed
// since; the next PlaybackInfo keeps the new ones at the indexes shown.
func (h *Handler) shownSubtitles(user accounts.User, item accounts.ID, files []library.ExternalSubtitle, complete bool) titleSubtitles {
	if kept, ok := h.subtitleFiles.Get(listedKey{user.ID, item}); ok {
		return titleSubtitles{files: appendNewFiles(kept.Files, files), first: len(kept.Files) - kept.Added, user: user.ID}
	}
	if complete {
		return h.keepSubtitles(user, item, files)
	}
	return allFirst(files)
}

// appendNewFiles returns kept, its files updated with those of files of
// the same identifier, followed by the other files of files in order.
func appendNewFiles(kept, files []library.ExternalSubtitle) []library.ExternalSubtitle {
	if len(kept) == 0 {
		return files
	}
	at := make(map[accounts.ID]int, len(kept)+len(files))
	result := make([]library.ExternalSubtitle, len(kept), len(kept)+len(files))
	copy(result, kept)
	for i, file := range kept {
		at[file.ID] = i
	}
	for _, file := range files {
		if i, ok := at[file.ID]; ok {
			result[i] = file
			continue
		}
		at[file.ID] = len(result)
		result = append(result, file)
	}
	return slices.Clip(result)
}

// keptSubtitles returns the subtitle files of item remembered for user,
// and whether they were: those described for another user are not theirs.
func (h *Handler) keptSubtitles(user accounts.User, item accounts.ID) (titleSubtitles, bool) {
	kept, ok := h.subtitleFiles.Get(listedKey{user.ID, item})
	return titleSubtitles{files: kept.Files, first: len(kept.Files) - kept.Added, user: user.ID}, ok
}

// forgetSubtitles forgets the subtitle files of item described for every
// user, and returns them.
func (h *Handler) forgetSubtitles(item accounts.ID) []library.ExternalSubtitle {
	var forgotten []library.ExternalSubtitle
	h.subtitleFiles.DeleteFunc(func(key listedKey, kept listedSubtitles) bool {
		if key.Item != item {
			return false
		}
		forgotten = append(forgotten, kept.Files...)
		return true
	})
	return forgotten
}
