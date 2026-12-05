package jellyfin

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// Listings without a folder.
//
// Jellyfin lists the whole server when /Items has no ParentId, and every
// library when /Items/Latest has no parentId. A remote catalog cannot be
// listed whole, so Polyfin answers such listings from what it reads of
// each of the user's libraries, when they ask for titles and a Limit, as
// apps' home rows do:
//   - movies and series: the first page of each library (see firstPages),
//     each title once, narrowed and sorted as asked (see poolListing);
//   - sorted by DatePlayed: what the user played or started (see
//     playedListing);
//   - episodes at one place, such as each series' first: those of the
//     pool's series whose episodes Polyfin knows (see placedEpisodes);
//   - /Items/Latest: each library's latest in turn (see latestAcross).
//
// A listing sorted by name, as an A to Z grid asks, or by none, a listing
// that asks for no Limit, as an app reading a whole library would, one
// narrowed to genres, studios, tags or years, which narrowedListing
// answers without a state filter, and the others are answered with none:
// the pool is not the whole catalog they stand for. A number or a date
// these listings narrow by that Polyfin cannot read narrows nothing, as
// none did before they were answered.

// placedEpisodeSeries bounds the series a listing of the episodes at one
// place reads the episodes of.
const placedEpisodeSeries = 50

// poolDrawParameters are what a listing from the pool keeps apart in its
// draws, besides the user, their limits and the types (see newDrawKey).
var poolDrawParameters = []string{"sortBy", "sortOrder", "filters", "isPlayed", "isFavorite", "minCommunityRating", "imageTypes",
	"minPremiereDate", "maxPremiereDate", "nameStartsWith", "nameStartsWithOrGreater", "nameLessThan", "parentIndexNumber", "indexNumber",
	"excludeItemTypes", "mediaTypes", "minOfficialRating", "maxOfficialRating", "hasParentalRating", "hasOfficialRating", "officialRatings"}

// stateSortKeys are the sort keys that read the user's state (see
// compareBy).
var stateSortKeys = []string{"DatePlayed", "SeriesDatePlayed", "PlayCount", "IsPlayed", "IsUnplayed", "IsFavoriteOrLiked"}

// parentlessListing answers the listings without a folder that Polyfin
// answers from the user's libraries (see the top of this file), and
// reports whether it did. f is the state filter the listing excludes
// items by (see excludingListing), none when it has none.
func (h *Handler) parentlessListing(w http.ResponseWriter, r *http.Request, user accounts.User, f stateFilter, start, limit int) bool {
	// The search page's suggestions are answered whatever their limit.
	if randomTitles(r) && f == (stateFilter{}) {
		h.poolListing(w, r, user, f, start, limit)
		return true
	}
	// Genres, studios, tags and years narrow a listing as the pool cannot
	// (see narrowedListing): with a state filter, it stays empty.
	if names, _ := nameFilterOf(r); names.requested() {
		return false
	}
	recursive, _ := boolQuery(r, "recursive")
	if !recursive || wholeListing(r) {
		return false
	}
	sorts := listQuery(r, "sortBy")
	season, number, placed := askedPlace(r)
	switch {
	case len(sorts) == 0 || strings.EqualFold(sorts[0], "SortName") || strings.EqualFold(sorts[0], "Name"):
		return false
	case strings.EqualFold(sorts[0], "DatePlayed") && f == (stateFilter{}) && onlyTypes(r, "Movie", "Series", "Episode", "Video"):
		h.playedListing(w, r, user, start, limit)
	case placed && onlyTypes(r, "Episode"):
		h.placedEpisodes(w, r, user, f, season, number, start, limit)
	case onlyTypes(r, "Movie", "Series"):
		h.poolListing(w, r, user, f, start, limit)
	default:
		return false
	}
	return true
}

// onlyTypes reports whether a listing asks for item types, all of them
// among names.
func onlyTypes(r *http.Request, names ...string) bool {
	include := listQuery(r, "includeItemTypes")
	return len(include) > 0 && !slices.ContainsFunc(include, func(t string) bool {
		return !slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, t) })
	})
}

// askedPlace returns the season and number a listing asks its episodes
// to be at, with ParentIndexNumber and IndexNumber; ok is false unless
// both are given.
func askedPlace(r *http.Request) (season, number int, ok bool) {
	b := bindErrors{}
	season, seasonSet := b.int32(r, "parentIndexNumber")
	number, numberSet := b.int32(r, "indexNumber")
	return season, number, seasonSet && numberSet
}

// titleKind reports whether items of kind are titles, or their episodes,
// as Jellyfin's latest items without types are.
func titleKind(kind library.Kind) bool {
	switch kind {
	case library.KindMovie, library.KindSeries, library.KindEpisode, library.KindVideo:
		return true
	}
	return false
}

// hasImage reports whether item has an image of one of types, as
// Jellyfin's ImageTypes keeps items; any item when none is asked.
func hasImage(item library.Item, types []string) bool {
	return len(types) == 0 || slices.ContainsFunc(types, func(t string) bool { return item.Images.URL(t) != "" })
}

// interleaved lists the libraries' titles round by round: the first of
// each library in their order, then the second of each, and so on.
func interleaved(libraries [][]library.Item) []library.Item {
	total := 0
	for _, titles := range libraries {
		total += len(titles)
	}
	result := make([]library.Item, 0, total)
	for rank := 0; len(result) < total; rank++ {
		for _, titles := range libraries {
			if rank < len(titles) {
				result = append(result, titles[rank])
			}
		}
	}
	return result
}

// titleFilter is what a listing without a folder keeps of the titles, or
// episodes, it reads: those of its types and letters, rated at least
// MinCommunityRating, with one of the ImageTypes, and released within
// MinPremiereDate and MaxPremiereDate. As in Jellyfin, an item without a
// rating or a release date is left out by a bound on it. A bound Polyfin
// cannot read, such as a number written with a decimal comma, narrows
// nothing, as Polyfin read none before these listings were answered.
func titleFilter(r *http.Request) func(library.Item) bool {
	keep, inRange := itemTypeFilter(r), letterRange(r)
	floor, floored := queryNumber(r, "minCommunityRating")
	images := listQuery(r, "imageTypes")
	from, fromSet := parseTime(query(r, "minPremiereDate"))
	to, toSet := parseTime(query(r, "maxPremiereDate"))
	return func(item library.Item) bool {
		premiere := item.PremiereDate
		return keep(item) && inRange(sortName(item)) && (!floored || item.CommunityRating >= floor) && hasImage(item, images) &&
			(!fromSet || premiere != nil && !premiere.Before(from)) && (!toSet || premiere != nil && !premiere.After(to))
	}
}

// queryNumber reads a number of the query, ok false when it is missing or
// not one.
func queryNumber(r *http.Request, name string) (value float64, ok bool) {
	value, err := strconv.ParseFloat(strings.TrimSpace(query(r, name)), 64)
	return value, err == nil
}

// poolListing answers a listing of movies and series without a folder
// with the titles of the first page of each of the user's libraries (see
// suggestionCandidates), within their parental control, blocked genres,
// hidden titles and libraries, that the request keeps (see titleFilter)
// and f keeps, sorted as asked (see writePool). Jellyfin lists the whole
// server, which a remote catalog cannot: its first titles are those it
// puts forward.
func (h *Handler) poolListing(w http.ResponseWriter, r *http.Request, user accounts.User, f stateFilter, start, limit int) {
	libraries, err := h.suggestionCandidates(r.Context(), user, titleFilter(r))
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	h.writePool(w, r, user, libraries, f, start, limit)
}

// writePool answers a listing of the items of libraries, each library's
// in its order, that f keeps given the user's state:
//   - at random (Random among the sort keys), as topPicks orders them, the
//     user's favorite and liked ones first when IsFavoriteOrLiked is
//     asked; a listing from its first item draws anew, and keeps the
//     identifiers drawn for drawLife: its next pages list them, as
//     libraries list them then, those gone or hidden since left out;
//   - otherwise sorted as asked (see compareKeys), from the libraries'
//     items in turn, which keep that order among equals: a library's
//     first titles first. A title's date added is the one it tells (see
//     dateAdded): when Polyfin first saw it in one of the user's
//     catalogs (see library.Service.FirstSeen), as every listing has it.
//
// The titles answered tell that date as their DateCreated, as every
// listing has them tell it (see withFirstSeen). The user's state is read
// for every item only when f or a sort key needs it, else for the page's.
// TotalRecordCount counts every item kept.
func (h *Handler) writePool(w http.ResponseWriter, r *http.Request, user accounts.User, libraries [][]library.Item, f stateFilter, start, limit int) {
	ctx := r.Context()
	sorts := listQuery(r, "sortBy")
	asks := func(keys ...string) bool {
		return slices.ContainsFunc(sorts, func(s string) bool {
			return slices.ContainsFunc(keys, func(key string) bool { return strings.EqualFold(s, key) })
		})
	}
	random, liked := asks("Random"), asks("IsFavoriteOrLiked")
	var key drawKey
	if random {
		var err error
		if key, err = h.newDrawKey(r, user, accounts.ID{}, ""); err != nil {
			h.browseError(w, r, err)
			return
		}
		key.order = poolDraw(r)
	}
	var page []library.Item
	var total int
	var state userState
	stated := false
	drawn, drew := draw{}, false
	if random && start > 0 {
		drawn, drew = h.draws.Get(key)
	}
	if drew {
		// The page's titles, found in one pass over the pool.
		ids := window(drawn.ids, start, limit)
		at := make(map[accounts.ID]int, len(ids))
		for i, id := range ids {
			at[id] = i
		}
		found := make([]*library.Item, len(ids))
		for _, items := range libraries {
			for j := range items {
				if i, ok := at[items[j].ID]; ok {
					found[i] = &items[j]
				}
			}
		}
		page = make([]library.Item, 0, len(ids))
		for _, item := range found {
			if item != nil {
				page = append(page, *item)
			}
		}
		total = len(drawn.ids)
	} else {
		var order []library.Item
		if random {
			order = topPicks(libraries)
		} else {
			order = interleaved(libraries)
		}
		if f != (stateFilter{}) || asks(stateSortKeys...) {
			var err error
			if state, err = h.userState(ctx, user, order); err != nil {
				h.internalError(w, r, err)
				return
			}
			stated = true
			order = slices.DeleteFunc(order, func(item library.Item) bool { return !f.keeps(item, state) })
		}
		sorted := !random && asks("DateCreated")
		switch {
		case !random:
			if sorted {
				if err := h.Library.FirstSeen(ctx, user, order); err != nil {
					h.internalError(w, r, err)
					return
				}
			}
			orders := listQuery(r, "sortOrder")
			slices.SortStableFunc(order, func(a, b library.Item) int { return compareKeys(sorts, orders, a, b, state) })
		case liked:
			slices.SortStableFunc(order, func(a, b library.Item) int { return compareBy("IsFavoriteOrLiked", b, a, state) })
		}
		if random {
			ids := make([]accounts.ID, len(order))
			for i, item := range order {
				ids[i] = item.ID
			}
			h.draws.Put(key, draw{ids: ids})
		}
		page, total = window(order, start, limit), len(order)
	}
	if !stated {
		var err error
		if state, err = h.userState(ctx, user, page); err != nil {
			h.internalError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: h.listDtos(r, user, page, requestedFields(r), state), TotalRecordCount: total, StartIndex: start})
}

// poolDraw names the draws of listings from the pool by what they ask
// (see poolDrawParameters), apart from a library's (see drawKey).
func poolDraw(r *http.Request) string {
	var b strings.Builder
	b.WriteString("pool")
	for _, name := range poolDrawParameters {
		b.WriteString("|")
		b.WriteString(strings.ToLower(strings.Join(listQuery(r, name), ",")))
	}
	return b.String()
}

// playedListing answers a listing without a folder sorted by DatePlayed
// first, with no state filter: what the user played or started, as
// Filters=IsPlayed and Filters=IsResumable list it (see stateCandidates),
// kept and sorted as asked (see writeUserListing): with
// SortOrder=Descending, the last played first. Jellyfin lists every
// other item after them, never played; Polyfin cannot list everything,
// and lists what was played.
func (h *Handler) playedListing(w http.ResponseWriter, r *http.Request, user accounts.User, start, limit int) {
	played, _, err := h.stateCandidates(r.Context(), user, stateFilter{played: true})
	var started []library.Item
	if err == nil {
		started, _, err = h.stateCandidates(r.Context(), user, stateFilter{resumable: true})
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	seen := make(map[accounts.ID]bool, len(played))
	for _, item := range played {
		seen[item.ID] = true
	}
	items := played
	for _, item := range started {
		if !seen[item.ID] {
			seen[item.ID] = true
			items = append(items, item)
		}
	}
	h.writeUserListing(w, r, user, items, func(item library.Item, state userState) bool {
		return state.of(item).Played || state.resumable(item)
	}, accounts.ID{}, false, start, limit)
}

// placedEpisodes answers a listing without a folder of the episodes at
// one place, season and number, as apps ask for each series' first
// episode: that of each of the series of the first page of the user's
// libraries whose episodes Polyfin knows without asking an addon, up to
// placedEpisodeSeries of them (see library.Service.KnownSeries), kept by
// the request (see titleFilter) and f, then sorted as asked (see
// writePool). The series the user dropped on a tracking service are left
// out, as Upcoming leaves them out. The others are read in the
// background, the libraries' top ones first, so that a later listing
// lists them: none waits for an addon. An episode is at its place in its
// series' order, as listed.
func (h *Handler) placedEpisodes(w http.ResponseWriter, r *http.Request, user accounts.User, f stateFilter, season, number, start, limit int) {
	ctx := r.Context()
	dropped, err := h.UserData.DroppedSeries(ctx, user.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	libraries, err := h.suggestionCandidates(ctx, user, func(item library.Item) bool { return item.Kind == library.KindSeries && !dropped[item.ID] })
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	pool := interleaved(libraries)
	ids := make([]accounts.ID, len(pool))
	for i, series := range pool {
		ids[i] = series.ID
	}
	known, err := h.Library.KnownSeries(ctx, user, ids)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	known = known[:min(len(known), placedEpisodeSeries)]
	picked, err := h.Library.PickedEpisodes(ctx, user, known, func(_ accounts.ID, episodes []library.EpisodeOutline) []int {
		at := slices.IndexFunc(episodes, func(e library.EpisodeOutline) bool { return e.Place.Season == season && e.Place.Episode == number })
		if at < 0 {
			return nil
		}
		return []int{at}
	})
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// The episodes go with their series' libraries, for the libraries to
	// be mixed as their titles are.
	keep := titleFilter(r)
	episodes := make([][]library.Item, len(libraries))
	for i, titles := range libraries {
		for _, series := range titles {
			for _, episode := range picked[series.ID] {
				if keep(episode) {
					episodes[i] = append(episodes[i], episode)
				}
			}
		}
	}
	h.writePool(w, r, user, episodes, f, start, limit)
}

// latestAcross lists the latest titles of each of the user's libraries, as
// /Items/Latest without a parentId asks for them, Jellyfin listing those
// of every library: each library's (see library.Service.Latest), count of
// them at most, that keep keeps, in the libraries' order. The answer takes
// them in turn, the first of each library, then the second of each, and
// so on, each title once (see distinct). The libraries the user left out
// of their home screen sections (LatestItemsExcludes) are left out, as in
// Jellyfin, and so are music and books libraries, whose latest are albums
// and books. A library that cannot be read is left out.
func (h *Handler) latestAcross(ctx context.Context, user accounts.User, excludes []string, keep func(library.Item) bool, count int) ([][]library.Item, error) {
	libraries, err := h.Library.Libraries(ctx, user)
	if err != nil {
		return nil, err
	}
	excluded := make(map[accounts.ID]bool, len(excludes))
	for _, text := range excludes {
		if id, ok := parseGUID(text); ok {
			excluded[id] = true
		}
	}
	lists := make([][]library.Item, len(libraries))
	var g errgroup.Group
	g.SetLimit(4)
	for i, l := range libraries {
		if excluded[l.ID] || l.CollectionType == "music" || l.CollectionType == "books" {
			continue
		}
		g.Go(func() (err error) {
			defer recoverInto(h.Logger, &err, "A library's latest titles ended on a panic", "library", l.ID.String())
			page, err := h.Library.Latest(ctx, user, l.ID, count)
			if err != nil {
				h.Logger.Debug("A library's latest titles could not be read", "library", l.ID.String(), "error", err)
				return nil
			}
			lists[i] = slices.DeleteFunc(slices.Clone(page.Items), func(item library.Item) bool { return !keep(item) })
			return nil
		})
	}
	_ = g.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return lists, nil
}

// distinct is items, each once, where it comes first.
func distinct(items []library.Item) []library.Item {
	seen := make(map[accounts.ID]bool, len(items))
	return slices.DeleteFunc(items, func(item library.Item) bool {
		if seen[item.ID] {
			return true
		}
		seen[item.ID] = true
		return false
	})
}
