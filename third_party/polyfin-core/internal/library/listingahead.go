package library

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/database"
	"github.com/moodiness/polyfin/internal/stremio"
)

// A listing that shows its titles' versions (see CachedVersions) reads,
// for each title, its record and its series' or folder's, the
// descriptions kept of it and the stream lists saved before a restart:
// one by one, a statement each, page after page. ListingAhead reads them
// for the whole page first, a statement for each kind.

// aheadAtOnce bounds the titles whose stream lists ListingAhead finds at
// once: as many as a listing describes at once.
const aheadAtOnce = 4

// ListingAhead reads ahead what the versions of items, a page of a
// listing, read from the database (see CachedVersions): the records of
// the movies, videos and episodes and of their series and folders, the
// descriptions kept of them, and the stream lists saved for them. It
// returns the context to ask for their versions under, which holds the
// records and the descriptions read (see metasAhead); the stream lists
// are kept as each title's own read keeps them. Nothing is read twice: a
// failure leaves each title to read its own.
func (s *Service) ListingAhead(ctx context.Context, user accounts.User, items []Item) context.Context {
	if s.db == nil {
		return ctx
	}
	titles := make([]accounts.ID, 0, len(items))
	ids := make([]accounts.ID, 0, 2*len(items))
	for _, item := range items {
		switch item.Kind {
		case KindMovie:
		case KindVideo:
			ids = append(ids, item.FolderID)
		case KindEpisode:
			ids = append(ids, item.SeriesID)
		default:
			continue
		}
		titles = append(titles, item.ID)
		ids = append(ids, item.ID)
	}
	ids = slices.DeleteFunc(ids, func(id accounts.ID) bool { return id == (accounts.ID{}) })
	slices.SortFunc(ids, func(a, b accounts.ID) int { return bytes.Compare(a[:], b[:]) })
	ids = slices.Compact(ids)
	if len(titles) == 0 {
		return ctx
	}
	ahead, err := s.withPreloaded(ctx, ids)
	if err != nil {
		if ctx.Err() == nil {
			s.logger.Debug("A listing's records could not be read ahead", "error", err)
		}
		return ctx
	}
	v, err := s.view(ahead, user)
	if err != nil {
		return ahead
	}
	records := make([]record, 0, len(ids))
	for _, id := range ids {
		if r, ok, err := preloaded(ahead, id); ok && err == nil {
			records = append(records, r)
		}
	}
	ahead = s.metasAhead(ahead, describedAhead(v, records))
	var (
		g    errgroup.Group
		mu   sync.Mutex
		keys []streamKey
	)
	g.SetLimit(aheadAtOnce)
	for _, id := range titles {
		g.Go(func() error {
			t, v, err := s.target(ahead, user, id)
			if err != nil {
				return nil
			}
			serving := s.streamServing(ahead, v, t)
			mu.Lock()
			defer mu.Unlock()
			for _, source := range serving {
				if !own(source.addon) {
					keys = append(keys, source.key())
				}
			}
			return nil
		})
	}
	_ = g.Wait()
	s.restoreStreams(ahead, keys)
	return ahead
}

// metasAheadKey holds the descriptions a listing read ahead (see
// metasAhead).
type metasAheadKey struct{}

// readAhead holds the descriptions a listing read ahead from the
// database, by key: those found, and nil for those it found missing.
type readAhead map[metaKey]*fetched[stremio.Meta]

// keptAhead returns the description of key metasAhead read under ctx,
// whether it read it, and whether it found it kept.
func keptAhead(ctx context.Context, key metaKey) (fetched[stremio.Meta], bool, bool) {
	ahead, _ := ctx.Value(metasAheadKey{}).(readAhead)
	kept, read := ahead[key]
	if kept == nil {
		return fetched[stremio.Meta]{}, read, false
	}
	return *kept, true, true
}

// keptMetasOf reads the descriptions kept of the titles of keys, by
// their place among them, kept since $5 (see metasAhead).
var keptMetasOf = database.Listing(`SELECT k.n, m.meta, m.fetched_at
	FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[]) WITH ORDINALITY AS k(addon_id, meta_type, meta_id, config, n)
	JOIN metas m ON m.addon_id = k.addon_id AND m.meta_type = k.meta_type AND m.meta_id = k.meta_id
	WHERE m.config = k.config AND m.fetched_at > $5`)

// wantedMeta is a description a listing reads ahead: that of key, kept
// for addon.
type wantedMeta struct {
	addon installed
	key   metaKey
}

// describedAhead lists the descriptions the addons of v may keep of the
// titles of records, as describedMeta looks for them.
func describedAhead(v view, records []record) []wantedMeta {
	var want []wantedMeta
	for _, r := range records {
		for _, candidate := range describers(v, r, false) {
			if own(candidate.addon) {
				if r.Addon != nil && candidate.addon.ID == *r.Addon {
					break
				}
				continue
			}
			want = append(want, wantedMeta{candidate, metaKey{candidate.addon.ID, r.Meta.Type, r.Meta.ID}})
		}
	}
	return want
}

// enrichedAhead lists the descriptions the addons of v may keep of the
// movies and series of records an IPTV source lists, which complete the
// source's (see enrich).
func (s *Service) enrichedAhead(ctx context.Context, v view, records []record) []wantedMeta {
	if s.iptv == nil {
		return nil
	}
	var want []wantedMeta
	for _, r := range records {
		if r.Meta == nil || r.Addon == nil || r.Meta.Type != "movie" && r.Meta.Type != "series" {
			continue
		}
		if source, ok := v.addon(*r.Addon); !ok || !source.addon.IPTV() {
			continue
		}
		if enriching, _ := s.iptv.Enrichment(ctx, *r.Addon); !enriching {
			continue
		}
		for candidate, id := range enrichers(v, *r.Meta, false) {
			want = append(want, wantedMeta{candidate, metaKey{candidate.addon.ID, r.Meta.Type, id}})
		}
	}
	return want
}

// metasAhead reads, in one statement, the descriptions of want kept in
// the database, as keptDescription would read each of them when none is
// kept in memory. The context returned holds them, found or missing, for
// this request (see keptAhead): loadMeta and keptMeta find them there
// rather than reading each again. Those that fit in the memory cache
// beside what it holds are kept there too, as loadMeta keeps a
// description, but none pushes another out (see cache.PutIfRoom): a
// listing of any length reads each description once, keeps the following
// listings warm while they fit, and leaves the descriptions the title
// pages read where they are.
func (s *Service) metasAhead(ctx context.Context, want []wantedMeta) context.Context {
	earlier, _ := ctx.Value(metasAheadKey{}).(readAhead)
	seen := make(map[metaKey]bool, len(want))
	want = slices.DeleteFunc(want, func(w wantedMeta) bool {
		if _, read := earlier[w.key]; read || seen[w.key] {
			return true
		}
		seen[w.key] = true
		_, kept := s.metas.Get(w.key)
		return kept
	})
	if len(want) == 0 {
		return ctx
	}
	addonIDs := make([]accounts.ID, len(want))
	types := make([]string, len(want))
	metaIDs := make([]string, len(want))
	configs := make([]string, len(want))
	for i, w := range want {
		addonIDs[i], types[i], metaIDs[i], configs[i] = w.key.addon, w.key.metaType, w.key.id, configOf(w.addon.addon)
	}
	rows, err := s.db.Query(ctx, keptMetasOf, addonIDs, types, metaIDs, configs, s.now().Add(-metaKept))
	if err != nil {
		if ctx.Err() == nil {
			s.logger.Debug("A listing's kept descriptions could not be read ahead", "error", err)
		}
		return ctx
	}
	ahead := make(readAhead, len(earlier)+len(want))
	maps.Copy(ahead, earlier)
	for _, w := range want {
		ahead[w.key] = nil
	}
	var (
		n    int
		data []byte
		at   time.Time
	)
	if _, err := pgx.ForEachRow(rows, []any{&n, &data, &at}, func() error {
		w := want[n-1]
		if kept, ok := s.decodedMeta(w.key, data, at); ok {
			ahead[w.key] = &kept
			s.absent.Delete(w.key)
			s.metas.PutIfRoom(w.key, kept)
		}
		return nil
	}); err != nil {
		if ctx.Err() == nil {
			s.logger.Debug("A listing's kept descriptions could not be read ahead", "error", err)
		}
		return ctx
	}
	return context.WithValue(ctx, metasAheadKey{}, ahead)
}
