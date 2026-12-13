package jellyfin

import (
	"cmp"
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// The stored-state listing in Polyfin #1703 filters and sorts the complete
// authorized name order before materializing its page. Commercial stored
// orders deliberately hold compact keys, not library.Item records. Keep
// that representation and the existing device-scoped native materializer.
// Other library kinds and narrowed listings retain their original routes.
func (h *Handler) commercialStateListing(w http.ResponseWriter, r *http.Request, user accounts.User, filter stateFilter, parent accounts.ID, start, limit int) bool {
	keep := itemTypeFilter(r)
	if !titlesThrough(r) || keep(library.Item{Kind: library.KindEpisode}) || keep(library.Item{Kind: library.KindSeason}) {
		return false
	}
	if names, _ := nameFilterOf(r); names.requested() {
		return false
	}
	ctx := r.Context()
	kind := h.Library.SubscriptionLibraryType(ctx, user, parent)
	if kind != "movies" && kind != "tvshows" {
		return false
	}
	stored, err := h.Library.Stores(ctx, user, parent)
	if err != nil {
		h.browseError(w, r, err)
		return true
	}
	if !stored {
		return false
	}
	order, err := h.storedOrder(ctx, user, parent, "", ratingFilterOf(bindErrors{}, r), titleSort{key: "SortName"})
	switch {
	case ctx.Err() != nil:
		return true
	case errors.Is(err, errNotLibrary) || errors.Is(err, errNotStored):
		return false
	case err != nil:
		h.browseError(w, r, err)
		return true
	case order.commercial == nil || !order.whole:
		return false
	}
	places, err := h.commercialStatePlaces(ctx, r, user, order, filter, keep, letterRange(r))
	if err != nil {
		h.internalError(w, r, err)
		return true
	}
	sortCommercialStatePlaces(r, order, places)
	start = max(start, 0)
	shown := window(places, start, limit)
	keys := make([]library.CommercialTitleOrder, len(shown))
	for i, place := range shown {
		keys[i] = order.commercial.titles[place.index]
	}
	page, err := h.Library.CommercialOrderItems(ctx, user, order.commercial.parent, order.commercial.genre, keys)
	if err != nil {
		h.browseError(w, r, err)
		return true
	}
	items, err := h.dtos(r, user, page, requestedFields(r), keep)
	if err != nil {
		h.internalError(w, r, err)
		return true
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: len(places), StartIndex: start})
	return true
}

// Only the request's compact positions and sort values survive each marks
// batch. User state is never stored in the shared name-order cache.
type commercialStatePlace struct {
	index int
	played, favoriteOrLiked bool
	playCount int
	lastPlayed *time.Time
	sortKey, nameKey string
}

func commercialStateItem(key library.CommercialTitleOrder) library.Item {
	item := key.SortItem()
	item.Name, item.CriticRating = key.Name, key.CriticRating
	return item
}

func commercialStateSorted(r *http.Request) bool {
	keys := listQuery(r, "sortBy")
	if len(keys) == 0 {
		return false
	}
	switch strings.ToLower(keys[0]) {
	case "dateplayed", "seriesdateplayed", "playcount", "isplayed", "isunplayed", "isfavoriteorliked":
		return true
	}
	return false
}

func (h *Handler) commercialStatePlaces(ctx context.Context, r *http.Request, user accounts.User, order nameOrder, filter stateFilter, keep func(library.Item) bool, inRange func(string) bool) ([]commercialStatePlace, error) {
	const batchSize = 4096
	titles := order.commercial.titles
	keeps := byKind(keep)
	readsPlayed := filter.played || filter.unplayed || slices.ContainsFunc(listQuery(r, "sortBy"), func(key string) bool {
		return strings.EqualFold(key, "IsPlayed") || strings.EqualFold(key, "IsUnplayed")
	})
	places := make([]commercialStatePlace, 0, len(titles))
	for begin := 0; begin < len(titles); begin += batchSize {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := min(begin+batchSize, len(titles))
		ids := make([]accounts.ID, 0, end-begin)
		parents := make([]accounts.ID, 0, end-begin)
		selected := make([]int, 0, end-begin)
		for index := begin; index < end; index++ {
			key := titles[index]
			if !keeps(key.Kind) || !inRange(sortName(commercialStateItem(key))) {
				continue
			}
			selected = append(selected, index)
			ids = append(ids, key.ID)
			if key.Kind == library.KindSeries {
				parents = append(parents, key.ID)
			}
		}
		data, err := h.UserData.Get(ctx, user.ID, ids)
		if err != nil {
			return nil, err
		}
		counts, err := h.UserData.EpisodeCounts(ctx, user.ID, parents)
		if err != nil {
			return nil, err
		}
		marks := userState{reader: user.ID, data: data, counts: counts, contents: map[accounts.ID]*library.Contents{}}
		if readsPlayed {
			// A series is played only when its released episodes are played,
			// as userState.of decides. Only touched series need their contents.
			var started []accounts.ID
			for _, id := range parents {
				if counts[id].Played > 0 {
					started = append(started, id)
				}
			}
			if len(started) != 0 {
				series, err := h.Library.Items(ctx, user, started)
				if err != nil {
					return nil, err
				}
				for _, item := range series {
					marks.contents[item.ID] = item.Contents
				}
			}
		}
		for _, index := range selected {
			item := commercialStateItem(titles[index])
			mark := marks.of(item)
			if !filter.keepsData(mark, marks.resumable(item)) {
				continue
			}
			places = append(places, commercialStatePosition(index, item, marks, mark.Played))
		}
	}
	return places, nil
}

func commercialStatePosition(index int, item library.Item, marks userState, played bool) commercialStatePlace {
	d := marks.data[item.ID]
	likes := d.Likes()
	return commercialStatePlace{index: index, played: played,
		favoriteOrLiked: d.Favorite || likes != nil && *likes, playCount: d.PlayCount,
		lastPlayed: d.LastPlayed, sortKey: sortName(item), nameKey: strings.ToLower(item.Name)}
}

func sortCommercialStatePlaces(r *http.Request, order nameOrder, places []commercialStatePlace) {
	keys, orders := listQuery(r, "sortBy"), listQuery(r, "sortOrder")
	if len(keys) == 0 {
		keys = []string{"SortName"}
	}
	for i := range keys {
		keys[i] = strings.ToLower(keys[i])
	}
	titles := order.commercial.titles
	compare := func(key string, a, b commercialStatePlace) int {
		switch key {
		case "sortname":
			return cmp.Compare(a.sortKey, b.sortKey)
		case "name", "seriessortname":
			return cmp.Compare(a.nameKey, b.nameKey)
		case "dateplayed", "seriesdateplayed":
			return compareDates(a.lastPlayed, b.lastPlayed)
		case "playcount":
			return cmp.Compare(a.playCount, b.playCount)
		case "isplayed":
			return compareBool(a.played, b.played)
		case "isunplayed":
			return compareBool(!a.played, !b.played)
		case "isfavoriteorliked":
			return compareBool(a.favoriteOrLiked, b.favoriteOrLiked)
		default:
			// IPTV titles are not dated by addon first-seen tracking. Reuse
			// the original comparison for their date, rating and other keys.
			return compareBy(key, commercialStateItem(titles[a.index]), commercialStateItem(titles[b.index]), userState{})
		}
	}
	slices.SortStableFunc(places, func(a, b commercialStatePlace) int {
		for i, key := range keys {
			result := compare(key, a, b)
			if descendingAt(orders, i) {
				result = -result
			}
			if result != 0 {
				return result
			}
		}
		return cmp.Compare(a.sortKey, b.sortKey)
	})
	if slices.Contains(keys, "random") {
		rand.Shuffle(len(places), func(i, j int) { places[i], places[j] = places[j], places[i] })
	}
}
