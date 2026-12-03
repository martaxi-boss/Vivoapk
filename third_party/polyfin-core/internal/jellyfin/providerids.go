package jellyfin

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// Apps find titles by the identifiers other services give them with
// AnyProviderIdEquals on /Items, as Emby takes it (Jellyfin 12.4 has no
// such parameter): comma-separated "<provider>.<id>" values, the provider
// matched without regard to case.
//
//   - "imdb.tt…" and "tmdb.<n>" name a movie or a series; "tvdb.<n>" a
//     series, as Polyfin keeps no TVDB identifier of movies. TMDB numbers
//     movies and series apart: IncludeItemTypes tells which, else both
//     are tried.
//   - "trakt.<slug>" names the movie or show of that slug on Trakt, whose
//     identifiers the server's Trakt app gives (see
//     trackers.Service.TraktTitle); without one it is skipped.
//   - "<provider>.<series>:<season>:<episode>" names an episode of the
//     series the value names: by TMDB's numbers for TMDB and Trakt, which
//     number episodes alike (as their pages give them), by the addons'
//     for the others.
//   - With IncludeItemTypes naming Episode, "imdb.tt…" and "tvdb.<n>"
//     without numbers name an episode by its own identifier too.
//
// Values that do not parse are skipped; more than maxProviderIDs answer a
// validation problem. The answer lists the titles the user reaches (see
// library.Service.LookUp) of the types asked, as a listing describes them.

// maxProviderIDs bounds the values of AnyProviderIdEquals.
const maxProviderIDs = 50

// traktFetches bounds the Trakt slugs a lookup asks about at a time.
const traktFetches = 4

var (
	providerIMDb = regexp.MustCompile(`^tt\d+$`)
	// providerEpisode is "<series>:<season>:<episode>".
	providerEpisode = regexp.MustCompile(`^(.+):(\d{1,4}):(\d{1,5})$`)
	// traktSlugValue is a Trakt slug, as its pages' addresses end.
	traktSlugValue = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,199}$`)
)

// providerValue is a value of AnyProviderIdEquals: the identifiers of
// title, or a Trakt slug, and an episode's numbers when numbered.
type providerValue struct {
	title          library.TitleRef
	traktSlug      string
	numbered       bool
	season, number int
}

// traktTitle names a movie or a show by its Trakt slug.
type traktTitle struct {
	show bool
	slug string
}

// providerValues reads AnyProviderIdEquals, the values that parse; asked
// is false when the request has no such parameter. Too many values are an
// error in b.
func providerValues(r *http.Request, b bindErrors) (values []providerValue, asked bool) {
	if _, asked = queryParam(r, "anyProviderIdEquals"); !asked {
		return nil, false
	}
	raw := listQuery(r, "anyProviderIdEquals")
	if len(raw) > maxProviderIDs {
		b.add("AnyProviderIdEquals", "At most "+strconv.Itoa(maxProviderIDs)+" identifiers are taken.")
		return nil, true
	}
	for _, value := range raw {
		provider, id, ok := strings.Cut(value, ".")
		if !ok {
			continue
		}
		var v providerValue
		if parts := providerEpisode.FindStringSubmatch(id); parts != nil {
			id, v.numbered = parts[1], true
			v.season, _ = strconv.Atoi(parts[2])
			v.number, _ = strconv.Atoi(parts[3])
			if v.number <= 0 {
				continue
			}
		}
		switch strings.ToLower(strings.TrimSpace(provider)) {
		case "imdb":
			if !providerIMDb.MatchString(id) {
				continue
			}
			v.title.IMDb = id
		case "tmdb":
			// Identifiers are 32-bit, as Polyfin keeps them.
			n, err := strconv.ParseInt(id, 10, 32)
			if err != nil || n <= 0 {
				continue
			}
			v.title.TMDB, v.title.TMDBNumbered = int(n), v.numbered
		case "tvdb":
			n, err := strconv.ParseInt(id, 10, 32)
			if err != nil || n <= 0 {
				continue
			}
			v.title.TVDB = int(n)
		case "trakt":
			if !traktSlugValue.MatchString(id) {
				continue
			}
			v.traktSlug = id
		default:
			continue
		}
		values = append(values, v)
	}
	return values, true
}

// providerKinds are the kinds of items a lookup looks for: those keep
// keeps, and episodes by their own identifier only when the request names
// them, as TVDB numbers series and episodes apart.
type providerKinds struct {
	movies, series, episodes, ownEpisodes bool
}

func providerKindsOf(r *http.Request, keep func(library.Item) bool) providerKinds {
	k := providerKinds{movies: keep(library.Item{Kind: library.KindMovie}), series: keep(library.Item{Kind: library.KindSeries}),
		episodes: keep(library.Item{Kind: library.KindEpisode})}
	k.ownEpisodes = k.episodes && slices.ContainsFunc(listQuery(r, "includeItemTypes"), func(t string) bool { return strings.EqualFold(t, "Episode") })
	return k
}

// traktTitles lists, each once, the Trakt titles values name, of kinds.
func (k providerKinds) traktTitles(values []providerValue) []traktTitle {
	var titles []traktTitle
	add := func(t traktTitle) {
		if !slices.Contains(titles, t) {
			titles = append(titles, t)
		}
	}
	for _, v := range values {
		switch {
		case v.traktSlug == "":
		case v.numbered:
			if k.episodes {
				add(traktTitle{true, v.traktSlug})
			}
		default:
			if k.movies {
				add(traktTitle{false, v.traktSlug})
			}
			if k.series {
				add(traktTitle{true, v.traktSlug})
			}
		}
	}
	return titles
}

// refs are the refs values name of kinds, a Trakt slug by the identifiers
// trakt gives its title.
func (k providerKinds) refs(values []providerValue, trakt map[traktTitle]library.TitleRef) []library.LookupRef {
	var refs []library.LookupRef
	for _, v := range values {
		of := func(show bool) (library.TitleRef, bool) {
			if v.traktSlug == "" {
				return v.title, true
			}
			title, ok := trakt[traktTitle{show, v.traktSlug}]
			return title, ok
		}
		if v.numbered {
			if title, ok := of(true); k.episodes && ok {
				title.Episode, title.Season, title.Number = true, v.season, v.number
				// Trakt numbers episodes as TMDB does.
				title.TMDBNumbered = title.TMDBNumbered || v.traktSlug != ""
				refs = append(refs, library.LookupRef{Title: title})
			}
			continue
		}
		if title, ok := of(false); k.movies && ok && title.TVDB == 0 {
			refs = append(refs, library.LookupRef{Title: title})
		}
		if title, ok := of(true); k.series && ok {
			title.Series = true
			refs = append(refs, library.LookupRef{Title: title})
		}
		if k.ownEpisodes && v.traktSlug == "" && v.title.TMDB == 0 {
			refs = append(refs, library.LookupRef{EpisodeIMDb: v.title.IMDb, EpisodeTVDB: v.title.TVDB})
		}
	}
	return refs
}

// traktIdentifiers gives the identifiers of the Trakt titles, as the
// server's Trakt app finds them, a few at a time until ctx ends: those
// found by then. Once ctx ended, no request starts (see
// trackers.Service.TraktTitle). A title Trakt does not know, or that it
// failed to give, is missing.
func (h *Handler) traktIdentifiers(ctx context.Context, titles []traktTitle) map[traktTitle]library.TitleRef {
	found := map[traktTitle]library.TitleRef{}
	if len(titles) == 0 || !h.traktLookup() {
		return found
	}
	var mu sync.Mutex
	var group errgroup.Group
	group.SetLimit(traktFetches)
	for _, t := range titles {
		group.Go(func() error {
			ids, ok, err := h.Trackers.TraktTitle(ctx, t.show, t.slug)
			if err != nil {
				h.Logger.Debug("Trakt did not give the identifiers of a title", "slug", t.slug, "error", err)
			}
			ref := library.TitleRef{TMDB: ids.TMDB, TVDB: ids.TVDB}
			if providerIMDb.MatchString(ids.IMDb) {
				ref.IMDb = ids.IMDb
			}
			if ok && (ref.IMDb != "" || ref.TMDB > 0 || ref.TVDB > 0) {
				mu.Lock()
				found[t] = ref
				mu.Unlock()
			}
			return nil
		})
	}
	_ = group.Wait()
	return found
}

// traktLookup reports whether the server can look Trakt slugs up: it has
// a Trakt app.
func (h *Handler) traktLookup() bool {
	return h.Trackers != nil && h.Trackers.TraktLookup()
}

// providerResult is the answer of a lookup: a listing's, which tells
// TraktLookup false when the request names a Trakt slug the server cannot
// look up, for want of a Trakt app.
type providerResult struct {
	QueryResult
	TraktLookup *bool `json:",omitempty"`
}

// providerListing answers the titles values name that user reaches, of
// the types keep keeps, as a page of a listing. Finding them waits for
// Trakt, the addons and TMDB library.LookupWait in all; the titles found
// are then described as item details describe them.
func (h *Handler) providerListing(w http.ResponseWriter, r *http.Request, user accounts.User, values []providerValue, fields fieldSet,
	keep func(library.Item) bool, start, limit int) {
	until := time.Now().Add(library.LookupWait)
	ctx := library.WithLookupDeadline(r.Context(), until)
	kinds := providerKindsOf(r, keep)
	asking, cancel := context.WithDeadline(ctx, until)
	trakt := h.traktIdentifiers(asking, kinds.traktTitles(values))
	cancel()
	var found []library.Item
	if refs := kinds.refs(values, trakt); len(refs) > 0 {
		ids, err := h.Library.LookUp(ctx, user, refs)
		if err == nil {
			found, err = h.Library.Items(r.Context(), user, ids)
		}
		if err == nil {
			found, err = h.Library.RatingFiltered(r.Context(), user, found)
		}
		if err != nil {
			h.browseError(w, r, err)
			return
		}
	}
	items, err := h.dtos(r, user, found, fields, keep)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	result := providerResult{QueryResult: pageOf(items, start, limit, len(items))}
	if slices.ContainsFunc(values, func(v providerValue) bool { return v.traktSlug != "" }) && !h.traktLookup() {
		result.TraktLookup = new(false)
	}
	writeJSON(w, http.StatusOK, result)
}
