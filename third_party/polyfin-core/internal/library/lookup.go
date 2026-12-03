package library

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tmdb"
)

// LookupRef names a title an app looks up by the identifiers another
// service knows it by (see LookUp): the movie, series or episode Title
// names, or, when EpisodeIMDb or EpisodeTVDB is set, the episode with
// that IMDb or TVDB identifier of its own, Title then unread.
type LookupRef struct {
	Title       TitleRef
	EpisodeIMDb string
	EpisodeTVDB int
}

// own reports whether r names an episode by its own identifier.
func (r LookupRef) own() bool { return r.EpisodeIMDb != "" || r.EpisodeTVDB > 0 }

// LookupWait bounds how long a lookup waits for the addons and TMDB to
// describe the titles it finds (see LookUp), and for the services that
// give their identifiers: one slow to answer is not found this time, and
// found the next, its answer kept meanwhile.
const LookupWait = 3 * time.Second

type describeUntilKey struct{}

// WithLookupDeadline gives ctx the time until which a lookup waits (see
// LookUp), when its caller already waited for other services: the wait is
// one for them all.
func WithLookupDeadline(ctx context.Context, until time.Time) context.Context {
	return context.WithValue(ctx, describeUntilKey{}, until)
}

// lookingUp reports whether ctx is an app's lookup's (see LookUp).
func lookingUp(ctx context.Context) bool {
	_, ok := ctx.Value(describeUntilKey{}).(time.Time)
	return ok
}

// describing returns ctx bounded by the time LookUp gives the addons and
// TMDB to answer, with what ends it; other work's ctx is left unbounded.
func describing(ctx context.Context) (context.Context, context.CancelFunc) {
	if until, ok := ctx.Value(describeUntilKey{}).(time.Time); ok {
		return context.WithDeadline(ctx, until)
	}
	return ctx, func() {}
}

// bounded runs work and reports whether it ended. Under a lookup, work
// runs on its own, on a context the server stopping ends (see detached),
// and is waited for until the lookup's deadline (see describing): what it
// keeps, past the deadline, serves the next lookup. Other work runs it on
// ctx and waits for it.
func (s *Service) bounded(ctx context.Context, work func(context.Context)) bool {
	if !lookingUp(ctx) {
		work(ctx)
		return true
	}
	waiting, stop := describing(ctx)
	defer stop()
	fetching, release := s.detached(ctx)
	done := make(chan struct{})
	go func() {
		defer release()
		work(fetching)
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-waiting.Done():
		return false
	}
}

type describingOnlyKey struct{}

// describingOnly marks ctx as a lookup's description of titles, which
// keeps nothing of them (see learnTraits): a title is recorded only once
// found, with what its description tells, and the record of a title the
// user does not reach, another user's own addon's, is left as it is.
func describingOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, describingOnlyKey{}, true)
}

// keepsTraits reports whether a description under ctx keeps the traits it
// gives (see describingOnly).
func keepsTraits(ctx context.Context) bool {
	only, _ := ctx.Value(describingOnlyKey{}).(bool)
	return !only
}

// episodesByTVDBQuery reads the series and TVDB identifier of the
// episodes listed with one of the TVDB identifiers of their own $1,
// through the index and statistics of the expression it compares
// (items_episode_tvdb).
const episodesByTVDBQuery = `SELECT id, data->>'seriesId', data->'video'->>'tvdb_id' FROM items
	WHERE kind = 'episode' AND data->'video'->>'tvdb_id' = ANY($1)`

// lookupCandidate is an item a LookupRef names: a movie or series, its own
// holder, or an episode, held by its series, of season and number.
type lookupCandidate struct {
	id, holder     accounts.ID
	episode        bool
	season, number int
}

// LookUp finds the movies, series and episodes refs name that user
// reaches, in the order of refs, each once: what Resolve finds of their
// Title among the titles the user reaches (see view.reaches), those
// listed by a catalog, and those no catalog listed that one of the user's
// addons describes (an episode among the videos of its series), but the
// titles the user hid. A title only other users' own addons hold is, to
// this user, as unknown as one Polyfin has no record of. Parental control
// and blocked genres are left to the caller, which describes the items.
//
// A title or episode Polyfin had no record of is recorded only once found
// (see reachedCandidates): nothing is recorded of what is not found, nor
// is TMDB's answer that it does not know a title.
//
// An episode named by its own TVDB identifier is the one Polyfin listed
// with it, else, as one named by its own IMDb identifier, the one TMDB
// finds by it when the server has a TMDB key: the episode of TMDB's
// numbers in the series of TMDB's identifier, found as Resolve finds it.
//
// The addons, asked as imports ask them, and TMDB are waited for until
// the deadline of ctx (see WithLookupDeadline), else LookupWait.
func (s *Service) LookUp(ctx context.Context, user accounts.User, refs []LookupRef) ([]accounts.ID, error) {
	ctx = stremio.WithOrigin(ctx, stremio.OriginImports)
	if !lookingUp(ctx) {
		ctx = WithLookupDeadline(ctx, time.Now().Add(LookupWait))
	}
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	ctx = reachingOnly(ctx, v)
	candidates := make([][]lookupCandidate, len(refs))
	titleRefs, err := s.ownEpisodes(ctx, v, refs, candidates)
	if err != nil {
		return nil, err
	}
	resolved := make([]TitleRef, len(titleRefs))
	for i, at := range titleRefs {
		resolved[i] = at.ref
	}
	targets, _, unlisted, err := s.resolve(ctx, resolved)
	if err != nil {
		return nil, err
	}
	for i, at := range titleRefs {
		for _, t := range targets[i] {
			if t.Series == (accounts.ID{}) {
				candidates[at.index] = append(candidates[at.index], lookupCandidate{id: t.ID, holder: t.ID})
				continue
			}
			candidates[at.index] = append(candidates[at.index], lookupCandidate{id: t.ID, holder: t.Series, episode: true,
				season: t.SeasonNumber, number: t.Number})
		}
	}
	var ordered []lookupCandidate
	for _, list := range candidates {
		for _, c := range list {
			if !slices.ContainsFunc(ordered, func(o lookupCandidate) bool { return o.id == c.id }) {
				ordered = append(ordered, c)
			}
		}
	}
	if len(ordered) == 0 {
		return []accounts.ID{}, nil
	}
	kept, err := s.reachedCandidates(ctx, v, ordered, unlisted)
	if err != nil {
		return nil, err
	}
	ids := make([]accounts.ID, len(kept))
	for i, c := range kept {
		ids[i] = c.id
	}
	return ids, nil
}

// lookupTitleRef is a TitleRef LookUp resolves, of refs[index].
type lookupTitleRef struct {
	ref   TitleRef
	index int
}

// ownEpisodes adds to candidates the episodes Polyfin listed with the own
// TVDB identifier of a ref, of series v reaches, and returns the
// TitleRefs to resolve: those of the refs that have one, and those TMDB
// gives of the episodes named by their own identifier that Polyfin listed
// none of (see LookUp). A TMDB lookup that fails, or answers after the
// lookup's deadline, leaves its ref unfound, for the next time.
func (s *Service) ownEpisodes(ctx context.Context, v view, refs []LookupRef, candidates [][]lookupCandidate) ([]lookupTitleRef, error) {
	var result []lookupTitleRef
	var tvdbs []string
	for i, ref := range refs {
		switch {
		case !ref.own():
			result = append(result, lookupTitleRef{ref.Title, i})
		case ref.EpisodeTVDB > 0:
			tvdbs = append(tvdbs, strconv.Itoa(ref.EpisodeTVDB))
		}
	}
	listed, err := s.episodesByTVDB(ctx, v, tvdbs)
	if err != nil {
		return nil, err
	}
	// The refs TMDB is asked about, by their place in refs.
	var asked []int
	for i, ref := range refs {
		if !ref.own() {
			continue
		}
		if found := listed[strconv.Itoa(ref.EpisodeTVDB)]; ref.EpisodeTVDB > 0 && len(found) > 0 {
			candidates[i] = append(candidates[i], found...)
			continue
		}
		asked = append(asked, i)
	}
	if len(asked) == 0 || !s.tmdb.Enabled() {
		return result, nil
	}
	// TMDB's answers that come after the deadline are kept by its client
	// for the next lookup; once the server stops, no find starts, as the
	// client goes on whatever its context.
	var mu sync.Mutex
	found := make([]tmdb.FoundEpisode, len(asked))
	s.bounded(ctx, func(ctx context.Context) {
		var group errgroup.Group
		group.SetLimit(describedFetches)
		for j, i := range asked {
			group.Go(func() error {
				if ctx.Err() != nil {
					return nil
				}
				var answer tmdb.Found
				var err error
				if refs[i].EpisodeIMDb != "" {
					answer, err = s.tmdb.FoundByIMDb(ctx, refs[i].EpisodeIMDb)
				} else {
					answer, err = s.tmdb.FoundByTVDB(ctx, strconv.Itoa(refs[i].EpisodeTVDB))
				}
				if err != nil {
					s.logger.Debug("TMDB did not find an episode by its own identifier", "error", err)
				}
				mu.Lock()
				found[j] = answer.Episode
				mu.Unlock()
				return nil
			})
		}
		_ = group.Wait()
	})
	mu.Lock()
	defer mu.Unlock()
	for j, i := range asked {
		if e := found[j]; e.Series > 0 {
			result = append(result, lookupTitleRef{TitleRef{Episode: true, TMDB: e.Series, Season: e.Season, Number: e.Number,
				TMDBNumbered: true}, i})
		}
	}
	return result, nil
}

// episodesByTVDB returns the episodes Polyfin listed with the TVDB
// identifiers of their own tvdbs, by identifier, but those of series v
// does not reach: to v, those are as unknown as any.
func (s *Service) episodesByTVDB(ctx context.Context, v view, tvdbs []string) (map[string][]lookupCandidate, error) {
	listed := map[string][]lookupCandidate{}
	if len(tvdbs) == 0 {
		return listed, nil
	}
	rows, err := s.db.Query(ctx, episodesByTVDBQuery, tvdbs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type episode struct {
		tvdb string
		c    lookupCandidate
	}
	var found []episode
	var series []accounts.ID
	for rows.Next() {
		var id accounts.ID
		var seriesID, tvdb *string
		if err := rows.Scan(&id, &seriesID, &tvdb); err != nil {
			return nil, err
		}
		if seriesID == nil || *seriesID == "" || tvdb == nil {
			continue
		}
		holder := itemID(titleKey(KindSeries, *seriesID))
		found = append(found, episode{*tvdb, lookupCandidate{id: id, holder: holder, episode: true}})
		series = append(series, holder)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	records, err := s.loadAll(ctx, series)
	if err != nil {
		return nil, err
	}
	reached := map[accounts.ID]bool{}
	for _, r := range records {
		reached[r.ID] = v.reaches(r)
	}
	for _, e := range found {
		if reached[e.c.holder] {
			listed[e.tvdb] = append(listed[e.tvdb], e.c)
		}
	}
	return listed, nil
}

// reachedCandidates keeps of candidates those whose title v has not
// hidden and, for a title no catalog listed, that one of v's addons
// describes, an episode among its series' videos (see LookUp). It records
// those of unlisted, the records resolve made, that it keeps: with the
// description's name, release and poster, and, a title only one of the
// user's own addons describes, as held by that addon, so that other users
// reach it only as their own addons describe it.
func (s *Service) reachedCandidates(ctx context.Context, v view, candidates []lookupCandidate, unlisted []record) ([]lookupCandidate, error) {
	pending := make(map[accounts.ID]record, len(unlisted))
	for _, r := range unlisted {
		pending[r.ID] = r
	}
	var stored []accounts.ID
	for _, c := range candidates {
		if _, ok := pending[c.holder]; !ok && !slices.Contains(stored, c.holder) {
			stored = append(stored, c.holder)
		}
	}
	loaded, err := s.loadAll(ctx, stored)
	if err != nil {
		return nil, err
	}
	holders := make(map[accounts.ID]record, len(loaded)+len(pending))
	for _, r := range loaded {
		holders[r.ID] = r
	}
	for id, r := range pending {
		holders[id] = r
	}
	// The descriptions keep nothing: a title not found is not recorded,
	// and one another user's own addon holds is left as it is.
	waiting, stop := describing(describingOnly(ctx))
	defer stop()
	var kept []lookupCandidate
	var recorded []record
	for _, c := range candidates {
		holder, ok := holders[c.holder]
		if !ok || holder.Meta == nil || v.hidden[c.holder] {
			continue
		}
		_, newHolder := pending[c.holder]
		episode, newEpisode := pending[c.id]
		newEpisode = newEpisode && c.episode
		if newHolder || newEpisode || holder.Addon == nil {
			meta, by, _, described := s.describeBy(waiting, v, holder, false)
			if !described || newEpisode && !slices.ContainsFunc(meta.Videos, func(video stremio.Video) bool {
				return int(video.Season) == c.season && video.EpisodeNumber() == c.number
			}) {
				continue
			}
			var news []record
			if newHolder {
				holder = describedRecord(holder, meta, by)
				holders[c.holder] = holder
				news = append(news, holder)
			}
			if newEpisode {
				news = append(news, episode)
				if season, ok := pending[deref(episode.Parent)]; ok {
					news = append(news, season)
				}
			}
			// Each is recorded once, and described already.
			for _, r := range news {
				delete(pending, r.ID)
			}
			recorded = append(recorded, news...)
		}
		kept = append(kept, c)
	}
	if err := s.saveNew(ctx, recorded); err != nil {
		return nil, err
	}
	return kept, nil
}

// describedRecord is r, the record of a title no catalog listed, with the
// name, release and poster of its description meta, which by gave: held
// by by when it is one of the user's own addons (see view.others).
func describedRecord(r record, meta stremio.Meta, by installed) record {
	preview := *r.Meta
	preview.Name = cmp.Or(preview.Name, meta.Name)
	preview.Released = cmp.Or(preview.Released, meta.Released)
	preview.ReleaseInfo = cmp.Or(preview.ReleaseInfo, meta.ReleaseInfo)
	preview.Poster = cmp.Or(preview.Poster, meta.Poster)
	r.Meta = &preview
	if !by.shared {
		r.Addon = new(by.addon.ID)
	}
	return r
}
