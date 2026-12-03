package library

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tmdb"
)

// TitleRef names a movie, a series, or an episode by its series and
// numbers, by the identifiers another service knows it by, as a watch
// history gives them.
type TitleRef struct {
	// Episode names an episode of the series the identifiers name, Series
	// the series itself; neither names a movie.
	Episode, Series bool
	// IMDb ("tt…"), TMDB and TVDB identify the movie or the series; any
	// may be missing. Movies are not looked up by TVDB.
	IMDb       string
	TMDB, TVDB int
	// Season and Number place an episode in its series. When Absolute,
	// Number counts the episode among the regular episodes of its series,
	// from the first of its first season, across its seasons (TVDB's
	// absolute numbering), and Season is not read. When TMDBNumbered,
	// they are TMDB's numbers of the episode, as aired, which the addon
	// may number otherwise (see EpisodeNumbering).
	Season, Number int
	Absolute       bool
	TMDBNumbered   bool
	// Anime names the anime entry as anime catalogs list it, when the
	// ref is of one.
	Anime AnimeRef
	// Source, for an episode another media server numbers, lists the
	// episodes that server holds of the series: the episode is the one
	// of them Season and Number name, placed among the addon's as the
	// comment on episodes another media server holds tells. Refs of one
	// series share it.
	Source *SourceEpisodes
	// Name is the title's name as the other service gives it, the series'
	// for an episode; empty when it gives none. It names the record of a
	// title Polyfin had none of until its addons describe it.
	Name string
}

// AnimeRef names an anime entry, as AniDB, Kitsu and MyAnimeList split
// series into entries, the way anime catalogs list them: "kitsu:<id>",
// "mal:<id>" or "anidb:<id>", and an episode as the entry numbers it,
// from 1, "kitsu:<id>:<episode>". Zero identifiers are unknown.
type AnimeRef struct {
	Kitsu, MyAnimeList, AniDB int
	// Episode is the episode's number in the entry, for an episode ref.
	Episode int
}

// animePrefixes begin the Stremio identifiers of anime catalogs' titles.
var animePrefixes = [...]string{"kitsu:", "mal:", "anidb:"}

// ids are the Stremio identifiers of the entry.
func (a AnimeRef) ids() []string {
	var ids []string
	for i, id := range [...]int{a.Kitsu, a.MyAnimeList, a.AniDB} {
		if id > 0 {
			ids = append(ids, animePrefixes[i]+strconv.Itoa(id))
		}
	}
	return ids
}

// animeNamed reports whether an anime catalog names the title id.
func animeNamed(id string) bool {
	return slices.ContainsFunc(animePrefixes[:], func(prefix string) bool { return strings.HasPrefix(id, prefix) })
}

// kind is the kind of the title the identifiers of r name: a movie, or a
// series for an episode or a series.
func (r TitleRef) kind() Kind {
	if r.Episode || r.Series {
		return KindSeries
	}
	return KindMovie
}

// TitleTarget is an item a TitleRef designates, as Polyfin keeps the
// user's data of it: an episode with its series and season, which it is
// numbered Number of, SeasonNumber. Runtime is the title's runtime when
// the addons told it, zero otherwise. Anime is set for an item an anime
// catalog listed under the ref's AnimeRef.
type TitleTarget struct {
	ID, Series, Season   accounts.ID
	SeasonNumber, Number int
	Runtime              time.Duration
	Anime                bool
}

var (
	imdbID = regexp.MustCompile(`^tt\d+$`)
	// conventionalVideo matches the video identifiers of episodes that
	// metadata addons make of their series' identifier and the episode's
	// numbers: "<series>:<season>:<episode>".
	conventionalVideo = regexp.MustCompile(`^(.+):(\d+):(\d+)$`)
)

// describedFetches bounds the titles Resolve asks the addons to describe
// at a time.
const describedFetches = 4

// Resolve finds the items each ref designates, in order: the titles
// Polyfin listed under one of the ref's identifiers (a title listed by
// several catalogs, under several identifiers, gives several items), else
// the one its IMDb identifier names as the usual metadata addons name
// titles ("tt…" for a movie or series, "tt…:<season>:<episode>" for an
// episode). An episode of a series listed under another identifier is
// found among the episodes Polyfin listed, else named the way the listed
// ones of its series are. An episode numbered as TVDB's absolute
// numbering is the one of that place among the regular episodes Polyfin
// listed of its series, in order. An episode TMDB numbers is the one the
// addon numbers as its EpisodeNumbering tells, and none when it tells the
// addon has none. An episode another media server numbers (Source) is
// the one of the addon's it is placed on, as the comment on episodes
// another media server holds tells, and none when it is placed on none.
// The titles an anime catalog listed under the ref's AnimeRef are found
// too, an episode by its number in the entry ("kitsu:<id>:<episode>"),
// and only once listed. A ref nothing designates gets no target.
//
// A ref Polyfin listed nothing under, which has no IMDb identifier but a
// TMDB one, or for a series a TVDB one, is the title the server's
// metadata addons describe as "tmdb:<id>", else "tvdb:<id>", when one of
// them does (see describeUnlisted): it is found by the identifiers the
// description gives too, else named by its IMDb identifier, else by the
// one asked, an episode then by the description's video of its season and
// number. The addons are asked for nothing else.
//
// A ref still found by nothing, which has a TMDB identifier but no IMDb
// one and which no addon described, takes the IMDb identifier TMDB gives
// it when the server has a TMDB key (see imdbFromTMDB), and is then found
// or recorded as a ref with that IMDb identifier is.
//
// The items Resolve names that Polyfin has no record of, as a title no
// catalog listed, are recorded as the addons would name them: a movie or
// series by its identifier and the ref's name, or the description's, and
// an episode with its season. The users' data of them then shows in their
// lists at once, and the addons describe them when asked. A record
// already kept is left as it is, and a later listing replaces these with
// full ones.
func (s *Service) Resolve(ctx context.Context, refs []TitleRef) ([][]TitleTarget, error) {
	targets, _, err := s.ResolveFromSource(ctx, refs)
	return targets, err
}

// ResolveFromSource finds the items each ref designates as Resolve does,
// and reports the episode refs with a Source that no episode the addon
// lists of a series found is surely (see the comment on episodes another
// media server holds): they have no target, and none was recorded for
// them.
func (s *Service) ResolveFromSource(ctx context.Context, refs []TitleRef) ([][]TitleTarget, []bool, error) {
	ctx = stremio.WithOrigin(ctx, stremio.OriginImports)
	result, unplaced, unlisted, err := s.resolve(ctx, refs)
	if err != nil {
		return nil, nil, err
	}
	return result, unplaced, s.saveNew(ctx, unlisted)
}

// resolve is ResolveFromSource, which records nothing: it returns the
// records of the items it names that Polyfin had none of, for the caller
// to record.
func (s *Service) resolve(ctx context.Context, refs []TitleRef) ([][]TitleTarget, []bool, []record, error) {
	unplaced := make([]bool, len(refs))
	titles, err := s.knownTitles(ctx, refs)
	if err != nil {
		return nil, nil, nil, err
	}
	refs, titles, described, err := s.describeUnlisted(ctx, refs, titles)
	if err != nil {
		return nil, nil, nil, err
	}
	refs, titles, err = s.imdbFromTMDB(ctx, refs, titles, described)
	if err != nil {
		return nil, nil, nil, err
	}
	// The Stremio identifiers of the series each episode ref belongs to,
	// and of those an anime catalog listed under its AnimeRef, and the
	// TMDB identifiers of the series TMDB numbers refs of, 0 for unknown.
	seriesOf := make([][]string, len(refs))
	animeOf := make([][]string, len(refs))
	tmdbNumbered := map[string]int{}
	var seriesIDs []string
	var unlisted []record
	result := make([][]TitleTarget, len(refs))
	addSeries := func(id string) {
		if !slices.Contains(seriesIDs, id) {
			seriesIDs = append(seriesIDs, id)
		}
	}
	runtimes := map[string]time.Duration{}
	for _, title := range titles {
		if title.kind == KindSeries {
			runtimes[title.stremioID] = title.runtime
		}
	}
	// The videos the descriptions give of the series recorded under the
	// identifier asked.
	videos := map[string][]stremio.Video{}
	for i, ref := range refs {
		kind := ref.kind()
		found, anime := ref.listedAmong(titles)
		// An episode numbered absolutely is placed among those listed only.
		if len(found) == 0 && !(ref.Episode && ref.Absolute) {
			var title knownTitle
			switch {
			case imdbID.MatchString(ref.IMDb):
				title = knownTitle{kind: kind, stremioID: ref.IMDb}
			case described[i] != nil:
				title = knownTitle{kind: kind, stremioID: described[i].id}
				videos[title.stremioID] = described[i].meta.Videos
			}
			if title.stremioID != "" {
				if described[i] != nil {
					title.runtime = parseRuntime(string(described[i].meta.Runtime))
					if kind == KindSeries {
						runtimes[title.stremioID] = title.runtime
					}
				}
				found = append(found, title)
				unlisted = append(unlisted, unlistedTitle(kind, title.stremioID, ref))
			}
		}
		for _, title := range found {
			if !ref.Episode {
				result[i] = append(result[i], TitleTarget{ID: itemID(titleKey(kind, title.stremioID)), Runtime: title.runtime})
				continue
			}
			seriesOf[i] = append(seriesOf[i], title.stremioID)
			addSeries(title.stremioID)
			if ref.TMDBNumbered && !ref.Absolute {
				tmdbNumbered[title.stremioID] = cmp.Or(tmdbNumbered[title.stremioID], ref.TMDB, describedNumber(stremio.Text(title.tmdb)))
			}
		}
		for _, title := range anime {
			switch {
			case !ref.Episode:
				result[i] = append(result[i], TitleTarget{ID: itemID(titleKey(kind, title.stremioID)), Runtime: title.runtime, Anime: true})
			case ref.Anime.Episode > 0:
				animeOf[i] = append(animeOf[i], title.stremioID)
				addSeries(title.stremioID)
			}
		}
	}
	if len(seriesIDs) == 0 {
		return result, unplaced, unlisted, nil
	}
	known, err := s.knownEpisodes(ctx, seriesIDs)
	if err != nil {
		return nil, nil, nil, err
	}
	// A lookup waits for the numberings until its deadline (see bounded):
	// one that comes later is kept for the next lookup, and this one finds
	// no episode by TMDB's numbers rather than guess.
	var numberings map[string]EpisodeNumbering
	var numbered map[string]EpisodeNumbering
	var numberingErr error
	late := !s.bounded(ctx, func(ctx context.Context) { numbered, numberingErr = s.numberings(ctx, tmdbNumbered, known) })
	if !late {
		if numberingErr != nil {
			return nil, nil, nil, numberingErr
		}
		numberings = numbered
	}
	var sourced []string
	for i, ref := range refs {
		if ref.Source == nil || ref.Absolute || ref.TMDBNumbered {
			continue
		}
		for _, series := range seriesOf[i] {
			if !slices.Contains(sourced, series) {
				sourced = append(sourced, series)
			}
		}
	}
	var lists map[string]addonList
	if len(sourced) > 0 {
		if lists, err = s.addonLists(ctx, sourced, known, videos); err != nil {
			return nil, nil, nil, err
		}
	}
	placements := map[sourceKey]placement{}
	for i, ref := range refs {
		for _, series := range seriesOf[i] {
			episodes := known[series]
			season, number := ref.Season, ref.Number
			switch {
			case ref.Absolute:
				episode, ok := episodes.absolute(ref.Number)
				if !ok {
					continue
				}
				season, number = episode.season, episode.number
			case ref.TMDBNumbered:
				var ok bool
				if late {
					continue
				}
				if season, number, ok = numberings[series].FromTMDB(season, number); !ok {
					continue
				}
			case ref.Source != nil:
				key := sourceKey{series, ref.Source}
				p, placed := placements[key]
				if !placed {
					p = placeSource(lists[series].episodes, ref.Source)
					placements[key] = p
				}
				place, ok := p.place(season, number)
				// An episode the addon's description does not list is not
				// made up.
				if !ok || lists[series].described && !lists[series].lists(place) {
					unplaced[i] = true
					continue
				}
				season, number = place.season, place.number
			}
			target := TitleTarget{Series: itemID(titleKey(KindSeries, series)), Season: itemID(seasonKey(series, season)),
				SeasonNumber: season, Number: number, Runtime: runtimes[series]}
			if episode, ok := episodes.find(season, number); ok {
				target.ID = episode.id
				if episode.runtime > 0 {
					target.Runtime = episode.runtime
				}
				result[i] = append(result[i], target)
				continue
			}
			var videoID string
			if j := slices.IndexFunc(videos[series], func(v stremio.Video) bool {
				return v.ID != "" && int(v.Season) == season && v.EpisodeNumber() == number
			}); j >= 0 {
				videoID = videos[series][j].ID
				target.Runtime = cmp.Or(parseRuntime(string(videos[series][j].Runtime)), target.Runtime)
			} else if imdbID.MatchString(series) || len(episodes) > 0 && episodes.conventional(series) {
				videoID = series + ":" + strconv.Itoa(season) + ":" + strconv.Itoa(number)
			} else {
				continue
			}
			target.ID = itemID(episodeKey(videoID))
			// Recorded as Episodes records the episodes of a series.
			video := &stremio.Video{ID: videoID, Season: stremio.Number(season), Episode: stremio.Number(number)}
			unlisted = append(unlisted,
				record{ID: target.Season, Key: seasonKey(series, season), Kind: KindSeason, Parent: new(target.Series),
					SeriesID: series, Season: season},
				record{ID: target.ID, Key: episodeKey(videoID), Kind: KindEpisode, Parent: new(target.Season), SeriesID: series,
					Season: season, Video: video})
			result[i] = append(result[i], target)
		}
		for _, series := range animeOf[i] {
			episode, ok := known[series].video(series + ":" + strconv.Itoa(ref.Anime.Episode))
			if !ok {
				continue
			}
			target := TitleTarget{ID: episode.id, Series: itemID(titleKey(KindSeries, series)), Season: itemID(seasonKey(series, episode.season)),
				SeasonNumber: episode.season, Number: episode.number, Runtime: cmp.Or(episode.runtime, runtimes[series]), Anime: true}
			result[i] = append(result[i], target)
		}
		// A ref another series it belongs to places is found.
		unplaced[i] = unplaced[i] && len(result[i]) == 0
	}
	return result, unplaced, unlisted, nil
}

// listedAmong finds among titles the movies or series r names: found by
// one of its identifiers, and anime, those an anime catalog listed under
// its AnimeRef.
func (r TitleRef) listedAmong(titles []knownTitle) (found, anime []knownTitle) {
	kind := r.kind()
	animeIDs := r.Anime.ids()
	for _, title := range titles {
		switch {
		case title.kind != kind:
		case slices.Contains(animeIDs, title.stremioID):
			anime = append(anime, title)
		// An anime catalog numbers the episodes of each entry apart:
		// another entry's are not those of the series' seasons.
		case len(animeIDs) > 0 && r.Episode && animeNamed(title.stremioID):
		case title.matches(r):
			found = append(found, title)
		}
	}
	return found, anime
}

// describedID is the Stremio identifier the addons are asked to describe
// the title of r by when Polyfin listed nothing under it: "tmdb:<id>",
// else for a series "tvdb:<id>"; empty for a ref with an IMDb identifier,
// or neither.
func (r TitleRef) describedID() string {
	switch {
	case r.IMDb != "":
		return ""
	case r.TMDB > 0:
		return "tmdb:" + strconv.Itoa(r.TMDB)
	case r.TVDB > 0 && r.kind() == KindSeries:
		return "tvdb:" + strconv.Itoa(r.TVDB)
	}
	return ""
}

// askedTitle is a movie or series the addons are asked to describe, by
// its Stremio identifier.
type askedTitle struct {
	kind Kind
	id   string
}

// description is an addon's description of a title, asked by id.
type description struct {
	id   string
	meta stremio.Meta
}

// describeUnlisted asks the server's metadata addons to describe, as
// TitleMeta does, the titles of the refs titles has none of, by their
// describedID: each title once, a few at a time, from the kept
// descriptions when they are (see keptMeta). It returns the refs with the
// identifiers the descriptions give, IMDb, TMDB and, for a series, TVDB,
// and the description's name, titles with those Polyfin listed under
// them, and the description of each ref, nil for the refs not described.
// An addon that fails leaves its refs as they are.
func (s *Service) describeUnlisted(ctx context.Context, refs []TitleRef, titles []knownTitle) ([]TitleRef, []knownTitle, []*description, error) {
	var asked []askedTitle
	// The title each ref asks for, by its place in asked, -1 for none.
	asks := make([]int, len(refs))
	for i, ref := range refs {
		asks[i] = -1
		id := ref.describedID()
		if id == "" {
			continue
		}
		if found, anime := ref.listedAmong(titles); len(found) > 0 || len(anime) > 0 {
			continue
		}
		title := askedTitle{ref.kind(), id}
		asks[i] = slices.Index(asked, title)
		if asks[i] < 0 {
			asks[i], asked = len(asked), append(asked, title)
		}
	}
	described := make([]*description, len(refs))
	if len(asked) == 0 {
		return refs, titles, described, nil
	}
	// A view without a user is the server's addons'.
	v, err := s.view(ctx, accounts.User{})
	if err != nil {
		return nil, nil, nil, err
	}
	descriptions := make([]*description, len(asked))
	// A lookup waits for the addons a while only (see LookUp).
	waiting, stop := describing(ctx)
	defer stop()
	var group errgroup.Group
	group.SetLimit(describedFetches)
	for j, title := range asked {
		group.Go(func() error {
			if meta, ok := s.serverMeta(waiting, v, string(title.kind), title.id); ok {
				descriptions[j] = &description{id: title.id, meta: meta}
			}
			return nil
		})
	}
	_ = group.Wait()
	refs = slices.Clone(refs)
	var completed []TitleRef
	for i, j := range asks {
		if j < 0 || descriptions[j] == nil {
			continue
		}
		meta, ref := descriptions[j].meta, &refs[i]
		described[i] = descriptions[j]
		ref.Name = cmp.Or(meta.Name, ref.Name)
		if imdbID.MatchString(meta.ImdbID) {
			ref.IMDb = meta.ImdbID
		} else if imdbID.MatchString(meta.ID) {
			ref.IMDb = meta.ID
		}
		ids := s.providerIDs(itemID(titleKey(asked[j].kind, asked[j].id)), meta)
		if tmdb := describedNumber(stremio.Text(ids["Tmdb"])); tmdb > 0 && ref.TMDB == 0 {
			ref.TMDB = tmdb
		}
		if tvdb := describedNumber(stremio.Text(ids["Tvdb"])); tvdb > 0 && ref.TVDB == 0 && ref.kind() == KindSeries {
			ref.TVDB = tvdb
		}
		completed = append(completed, *ref)
	}
	more, err := s.knownTitles(ctx, completed)
	if err != nil {
		return nil, nil, nil, err
	}
	return refs, withTitles(titles, more), described, nil
}

// withTitles adds to titles those of more it does not hold.
func withTitles(titles, more []knownTitle) []knownTitle {
	for _, title := range more {
		if !slices.ContainsFunc(titles, func(t knownTitle) bool { return t.kind == title.kind && t.stremioID == title.stremioID }) {
			titles = append(titles, title)
		}
	}
	return titles
}

// imdbFromTMDB completes, when the server has a TMDB key, the refs that
// have a TMDB identifier and no IMDb one, that Polyfin listed nothing
// under and that no addon described (described[i] nil), with the IMDb
// identifier TMDB gives their title: the answer kept, found or not (see
// learntIMDb), else TMDB's, asked a few at a time and kept (see
// lookUpIMDb). It returns the refs completed, and titles with those
// Polyfin listed under the IMDb identifiers found. A lookup that fails
// leaves its ref as it is, for the next time. A lookup's (see LookUp)
// waits for TMDB as long as for the addons: the answers that come later
// are kept for the next one.
func (s *Service) imdbFromTMDB(ctx context.Context, refs []TitleRef, titles []knownTitle, described []*description) ([]TitleRef, []knownTitle, error) {
	if !s.tmdb.Enabled() {
		return refs, titles, nil
	}
	// The TMDB title of each ref asked for, zero for the others.
	of := make([]tmdbTitle, len(refs))
	var asked []personCredit
	for i, ref := range refs {
		if ref.IMDb != "" || ref.TMDB <= 0 || described[i] != nil {
			continue
		}
		if found, anime := ref.listedAmong(titles); len(found) > 0 || len(anime) > 0 {
			continue
		}
		of[i] = tmdbTitle{tmdb.Movie, ref.TMDB}
		if ref.kind() == KindSeries {
			of[i].kind = tmdb.TV
		}
		if !slices.ContainsFunc(asked, func(c personCredit) bool { return c.title() == of[i] }) {
			asked = append(asked, personCredit{Kind: string(of[i].kind), ID: ref.TMDB})
		}
	}
	if len(asked) == 0 {
		return refs, titles, nil
	}
	known, err := s.learntIMDb(ctx, asked)
	if err != nil {
		return nil, nil, err
	}
	unknown := slices.DeleteFunc(slices.Clone(asked), func(c personCredit) bool { return hasKey(known, c.title()) })
	if len(unknown) > 0 {
		var mu sync.Mutex
		var failures []error
		finished := s.bounded(ctx, func(ctx context.Context) {
			var group errgroup.Group
			group.SetLimit(describedFetches)
			for _, c := range unknown {
				group.Go(func() error {
					if err := s.lookUpIMDb(ctx, c.title()); err != nil {
						mu.Lock()
						failures = append(failures, err)
						mu.Unlock()
					}
					return nil
				})
			}
			_ = group.Wait()
		})
		if finished {
			if err := errors.Join(failures...); err != nil && ctx.Err() == nil {
				s.logger.Warn("TMDB did not give the IMDb identifiers of titles known by their TMDB one: they are asked again the next time",
					"error", err)
			}
		}
		if known, err = s.learntIMDb(ctx, asked); err != nil {
			return nil, nil, err
		}
	}
	refs = slices.Clone(refs)
	var completed []TitleRef
	for i, t := range of {
		if imdb := known[t]; t.id > 0 && imdb != "" {
			refs[i].IMDb = imdb
			completed = append(completed, refs[i])
		}
	}
	more, err := s.knownTitles(ctx, completed)
	if err != nil {
		return nil, nil, err
	}
	return refs, withTitles(titles, more), nil
}

// describedNumber reads an identifier a description gives as a number,
// zero when it gives none.
func describedNumber(id stremio.Text) int {
	n, err := strconv.Atoi(strings.TrimSpace(string(id)))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// unlistedTitle is the record of the movie or series of kind that ref
// names, by the Stremio identifier id, which no catalog listed: what ref
// tells of it, which the addons complete when asked to describe it.
func unlistedTitle(kind Kind, id string, ref TitleRef) record {
	meta := &stremio.Meta{ID: id, Type: string(kind), Name: ref.Name, ImdbID: ref.IMDb}
	if ref.TMDB > 0 {
		meta.TmdbID = stremio.Text(strconv.Itoa(ref.TMDB))
	}
	if ref.TVDB > 0 && kind == KindSeries {
		meta.TvdbID = stremio.Text(strconv.Itoa(ref.TVDB))
	}
	return record{ID: itemID(titleKey(kind, id)), Key: titleKey(kind, id), Kind: kind, Meta: meta}
}

// knownTitle is a movie or series Polyfin listed.
type knownTitle struct {
	id               accounts.ID
	kind             Kind
	stremioID        string
	imdb, tmdb, tvdb string
	runtime          time.Duration
}

// matches reports whether the title is the one ref names, by one of their
// identifiers. When ref names an IMDb identifier, a title with another
// IMDb identifier is not it, whatever its TMDB or TVDB identifier: an
// addon may give a title another title's (see stremio.Meta's
// TmdbFromMoviedb), and a mark taken once is never taken back.
func (t knownTitle) matches(ref TitleRef) bool {
	tmdb, tvdb := "", ""
	if ref.TMDB > 0 {
		tmdb = strconv.Itoa(ref.TMDB)
	}
	if ref.TVDB > 0 && ref.kind() == KindSeries {
		tvdb = strconv.Itoa(ref.TVDB)
	}
	imdb := t.imdb
	if imdb == "" && imdbID.MatchString(t.stremioID) {
		imdb = t.stremioID
	}
	switch {
	case ref.IMDb != "" && (t.stremioID == ref.IMDb || t.imdb == ref.IMDb):
		return true
	case ref.IMDb != "" && imdb != "":
		return false
	case tmdb != "" && (t.stremioID == "tmdb:"+tmdb || t.tmdb == tmdb):
		return true
	case tvdb != "" && (t.stremioID == "tvdb:"+tvdb || t.tvdb == tvdb):
		return true
	}
	return false
}

// knownTitlesQuery returns the statement that reads the movies and series
// listed under one of keys, or with one of the IMDb (imdbs), TMDB (tmdbs)
// or TVDB (tvdbs) identifiers, or whose items are among edited, and its
// arguments. Each identifier is compared with the very expression of its
// index and statistics (items_title_*), so that PostgreSQL looks each one
// up and combines them in one read of the table: each title once, in the
// order of the table, which decides the title found first when several
// match a ref. A kind of identifier with none to look up, nil or empty,
// gets no condition: PostgreSQL takes a comparison with an empty array for
// false, and false lets any partial index of items stand for it, read
// whole (items_person_tmdb, for one).
func knownTitlesQuery(keys, imdbs, tmdbs, tvdbs []string, edited []accounts.ID) (string, []any) {
	var query strings.Builder
	query.Grow(256)
	query.WriteString(`SELECT id, kind, key, data->'meta', data->'addon' FROM items WHERE kind IN ('movie', 'series') AND (key = ANY($1)`)
	args := make([]any, 1, 5)
	args[0] = keys
	for _, by := range [...]struct {
		expression string
		ids        any
		count      int
	}{{`data->'meta'->>'imdb_id'`, imdbs, len(imdbs)}, {`data->'meta'->>'_tmdbId'`, tmdbs, len(tmdbs)},
		{`data->'meta'->>'_tvdbId'`, tvdbs, len(tvdbs)}, {`id`, edited, len(edited)}} {
		if by.count == 0 {
			continue
		}
		args = append(args, by.ids)
		query.WriteString(" OR ")
		query.WriteString(by.expression)
		query.WriteString(" = ANY($")
		query.WriteString(strconv.Itoa(len(args)))
		query.WriteString(")")
	}
	query.WriteString(")")
	return query.String(), args
}

// knownTitles loads the movies and series Polyfin listed under one of the
// identifiers of refs, or that an anime catalog listed under their
// AnimeRef. A title whose TMDB or TVDB identifier an administrator set is
// known by that one, and no longer by its source's (see providerIDs).
// Under a lookup (see reachingOnly), the titles its user does not reach
// are left out: they are as unknown to them as any.
func (s *Service) knownTitles(ctx context.Context, refs []TitleRef) ([]knownTitle, error) {
	set := s.overridesNow()
	var keys, imdbs, tmdbs, tvdbs []string
	var edited []accounts.ID
	for _, ref := range refs {
		kind := ref.kind()
		if ref.IMDb != "" {
			keys, imdbs = append(keys, titleKey(kind, ref.IMDb)), append(imdbs, ref.IMDb)
		}
		if ref.TMDB > 0 {
			id := strconv.Itoa(ref.TMDB)
			keys, tmdbs = append(keys, titleKey(kind, "tmdb:"+id)), append(tmdbs, id)
			edited = append(edited, set.identified["Tmdb:"+id]...)
		}
		if ref.TVDB > 0 && kind == KindSeries {
			id := strconv.Itoa(ref.TVDB)
			keys, tvdbs = append(keys, titleKey(kind, "tvdb:"+id)), append(tvdbs, id)
			edited = append(edited, set.identified["Tvdb:"+id]...)
		}
		for _, id := range ref.Anime.ids() {
			keys = append(keys, titleKey(kind, id))
		}
	}
	if len(keys) == 0 {
		return nil, nil
	}
	query, args := knownTitlesQuery(keys, imdbs, tmdbs, tvdbs, edited)
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	reaches, _ := ctx.Value(reachingOnlyKey{}).(func(record) bool)
	var unreached []accounts.ID
	titles, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (knownTitle, error) {
		var id accounts.ID
		var kind, key string
		var raw, addon []byte
		if err := row.Scan(&id, &kind, &key, &raw, &addon); err != nil {
			return knownTitle{}, err
		}
		title := knownTitle{id: id, kind: Kind(kind), stremioID: strings.TrimPrefix(key, kind+"|")}
		var meta stremio.Meta
		if len(raw) > 0 && json.Unmarshal(raw, &meta) == nil {
			title.imdb, title.runtime = meta.ImdbID, parseRuntime(string(meta.Runtime))
		}
		// The identifiers set win, as wherever titles' identifiers are read.
		meta.ID = title.stremioID
		if reaches != nil {
			r := record{ID: id, Kind: Kind(kind), Meta: &meta}
			if len(addon) > 0 && string(addon) != "null" {
				r.Addon = new(accounts.ID)
				if err := json.Unmarshal(addon, r.Addon); err != nil {
					return knownTitle{}, err
				}
			}
			if !reaches(r) {
				unreached = append(unreached, id)
			}
		}
		ids := set.fields[id].identifiers(meta)
		title.tmdb, title.tvdb = strings.TrimSpace(ids["Tmdb"]), strings.TrimSpace(ids["Tvdb"])
		return title, nil
	})
	return slices.DeleteFunc(titles, func(t knownTitle) bool { return slices.Contains(unreached, t.id) }), err
}

type reachingOnlyKey struct{}

// reachingOnly marks ctx as a lookup's for the user of v: knownTitles
// leaves out the titles v does not reach (see view.reaches), whatever
// lists them, so that a title only another user's own addon lists is
// found, or not, as one no catalog listed.
func reachingOnly(ctx context.Context, v view) context.Context {
	return context.WithValue(ctx, reachingOnlyKey{}, v.reaches)
}

// knownEpisode is an episode Polyfin listed: day is the day it aired, in
// UTC, zero when unknown, name its name, normalized (see airedName), and
// tmdb and tvdb its own identifiers, zero when the addon gave none.
type knownEpisode struct {
	id             accounts.ID
	videoID        string
	season, number int
	runtime        time.Duration
	day            time.Time
	name           string
	tmdb, tvdb     int
}

type episodeList []knownEpisode

func (l episodeList) find(season, number int) (knownEpisode, bool) {
	i := slices.IndexFunc(l, func(e knownEpisode) bool { return e.season == season && e.number == number })
	if i < 0 {
		return knownEpisode{}, false
	}
	return l[i], true
}

// video finds the episode whose video identifier is id.
func (l episodeList) video(id string) (knownEpisode, bool) {
	i := slices.IndexFunc(l, func(e knownEpisode) bool { return e.videoID == id })
	if i < 0 {
		return knownEpisode{}, false
	}
	return l[i], true
}

// absolute finds the episode numbered n in the absolute numbering of its
// series: the nth of its regular episodes listed, by season then number.
func (l episodeList) absolute(n int) (knownEpisode, bool) {
	regular := make([]knownEpisode, 0, len(l))
	for _, e := range l {
		if e.season > 0 && e.number > 0 {
			regular = append(regular, e)
		}
	}
	place := func(a, b knownEpisode) int {
		return cmp.Or(cmp.Compare(a.season, b.season), cmp.Compare(a.number, b.number))
	}
	slices.SortFunc(regular, place)
	regular = slices.CompactFunc(regular, func(a, b knownEpisode) bool { return place(a, b) == 0 })
	if n <= 0 || n > len(regular) {
		return knownEpisode{}, false
	}
	return regular[n-1], true
}

// conventional reports whether the episodes listed of series are named
// "<series>:<season>:<episode>", as the others then are.
func (l episodeList) conventional(series string) bool {
	for _, e := range l {
		parts := conventionalVideo.FindStringSubmatch(e.videoID)
		if parts == nil || parts[1] != series || parts[2] != strconv.Itoa(e.season) || parts[3] != strconv.Itoa(e.number) {
			return false
		}
	}
	return true
}

// knownEpisodesQuery reads the episodes listed of the series of the Stremio
// identifiers $1, through the index and statistics of the expression it
// compares (items_episode_series).
const knownEpisodesQuery = `SELECT id, data->>'seriesId', data->'video' FROM items
	WHERE kind = 'episode' AND data->>'seriesId' = ANY($1)`

// knownEpisodes loads the episodes Polyfin listed of the series, by their
// Stremio identifiers.
func (s *Service) knownEpisodes(ctx context.Context, series []string) (map[string]episodeList, error) {
	rows, err := s.db.Query(ctx, knownEpisodesQuery, series)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	known := map[string]episodeList{}
	for rows.Next() {
		var id accounts.ID
		var seriesID string
		var raw []byte
		if err := rows.Scan(&id, &seriesID, &raw); err != nil {
			return nil, err
		}
		var video stremio.Video
		if len(raw) == 0 || json.Unmarshal(raw, &video) != nil {
			continue
		}
		known[seriesID] = append(known[seriesID], knownEpisode{id: id, videoID: video.ID, season: int(video.Season),
			number: video.EpisodeNumber(), runtime: parseRuntime(string(video.Runtime)), day: episodeDay(video.Released),
			name: airedName(video.DisplayName()), tmdb: video.MoviedbID.ID(), tvdb: video.TvdbID.ID()})
	}
	return known, rows.Err()
}
