package library

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/database"
)

// SeriesHistory returns the user's played or resumable episode IDs in
// playback order when parent is a series or season. Use the episode's
// current series, since the user's saved folders can be missing or stale.
// The caller still checks access and the season in the user's episode order.
func (s *Service) SeriesHistory(ctx context.Context, user, parent accounts.ID, resumable bool) ([]accounts.ID, bool, error) {
	// A series key identifies it without loading its whole description.
	var key string
	var seasonOf *string
	err := s.db.QueryRow(ctx, `SELECT key, CASE WHEN kind = 'season' THEN data->>'seriesId' END
		FROM items WHERE id = $1 AND kind IN ('series', 'season')`, parent).Scan(&key, &seasonOf)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	series, ok := strings.CutPrefix(key, titleKey(KindSeries, ""))
	if seasonOf != nil {
		series = *seasonOf
	} else if !ok {
		return nil, false, nil
	}
	if series == "" {
		return nil, false, nil
	}
	condition := "u.played"
	if resumable {
		condition = "u.position_ticks > 0"
	}
	// Read the same projection as the store for a device-bound subscription.
	// Only the two server-selected relation names can enter this statement.
	history := "user_data"
	if _, scoped := accounts.SubscriptionSource(ctx, user); scoped {
		history = "vivoapk_user_data"
	}
	rows, err := s.db.Query(ctx, `SELECT u.item_id FROM items i JOIN `+history+` u ON u.item_id = i.id
		WHERE i.kind = 'episode' AND i.data->>'seriesId' = $2 AND u.user_id = $1 AND `+condition+`
		ORDER BY u.last_played_at DESC NULLS LAST, u.item_id`, user, series)
	if err != nil {
		return nil, true, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[accounts.ID])
	return ids, true, err
}

// SearchEpisodes lists up to count episodes whose name contains term,
// without regard to case, among those Polyfin knows from the series users
// opened, most recently seen first. Addons search titles, not episodes:
// this asks no addon to search, only to describe the series of the
// episodes found, as opening them would. Episodes of series the user does
// not reach, that their parental control or blocked genres hide, or that
// they hid, are left out.
func (s *Service) SearchEpisodes(ctx context.Context, user accounts.User, term string, count int) ([]Item, error) {
	term = strings.TrimSpace(term)
	if term == "" || count <= 0 {
		return nil, nil
	}
	// Twice as many as wanted leaves room for those the user cannot reach.
	rows, err := s.db.Query(ctx, `SELECT id, data->>'seriesId' FROM items WHERE kind = 'episode'
		AND `+episodeName+` LIKE lower($1)
		ORDER BY updated_at DESC, id LIMIT $2`, containing(term), 2*count)
	if err != nil {
		return nil, err
	}
	var ids, series []accounts.ID
	var id accounts.ID
	var seriesID *string
	if _, err := pgx.ForEachRow(rows, []any{&id, &seriesID}, func() error {
		ids = append(ids, id)
		if seriesID != nil {
			series = append(series, itemID(titleKey(KindSeries, *seriesID)))
		}
		return nil
	}); err != nil {
		return nil, err
	}
	// Each episode is described from its series: the series are read
	// together rather than one by one.
	if ctx, err = s.withPreloaded(ctx, series); err != nil {
		return nil, err
	}
	items, err := s.Items(ctx, user, ids)
	if err != nil {
		return nil, err
	}
	hidden, err := s.HiddenTitles(ctx, user)
	if err != nil {
		return nil, err
	}
	items = hidden.Without(items)
	return s.overridden(items[:min(count, len(items))]), nil
}

// episodeName is the name episodes are searched by.
const episodeName = `lower(coalesce(nullif(data->'video'->>'name', ''), data->'video'->>'title', ''))`

type preloadedKey struct{}

// preloadedRow is an items row read ahead: its key and data.
type preloadedRow struct {
	key  string
	data []byte
}

// itemsByIDs reads the rows of items, as withPreloaded and loadAll read
// them.
var itemsByIDs = database.Listing("SELECT id, key, data FROM items WHERE " + itemsWithIDs)

// itemsWithIDs is the condition on the rows of the items of $1.
const itemsWithIDs = "id = ANY($1::uuid[])"

// withPreloaded reads the rows of ids in one query, for load to find in
// the context it returns rather than reading them one by one. Each load
// decodes its own record, so callers may change it.
func (s *Service) withPreloaded(ctx context.Context, ids []accounts.ID) (context.Context, error) {
	if len(ids) == 0 {
		return ctx, nil
	}
	rows, err := s.db.Query(ctx, itemsByIDs, ids)
	if err != nil {
		return ctx, err
	}
	found := make(map[accounts.ID]preloadedRow, len(ids))
	var id accounts.ID
	var row preloadedRow
	if _, err := pgx.ForEachRow(rows, []any{&id, &row.key, &row.data}, func() error {
		found[id] = preloadedRow{key: row.key, data: slices.Clone(row.data)}
		return nil
	}); err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, preloadedKey{}, found), nil
}

// preloaded returns the record of id withPreloaded read ahead in ctx, and
// whether it did.
func preloaded(ctx context.Context, id accounts.ID) (record, bool, error) {
	found, _ := ctx.Value(preloadedKey{}).(map[accounts.ID]preloadedRow)
	row, ok := found[id]
	if !ok {
		return record{}, false, nil
	}
	r := record{Key: row.key}
	if err := json.Unmarshal(row.data, &r); err != nil {
		return record{}, true, err
	}
	r.ID = id
	return r, true, nil
}

// Years lists, in ascending order, the years the user's year pages offer
// titles of the given kinds for: the genre options of their catalogs that
// are years (see Narrowed), those of one library when libraryID is set. A
// library narrowed to a genre offers that one only.
// ErrNotFound is returned for a library the user does not see.
func (s *Service) Years(ctx context.Context, user accounts.User, libraryID *accounts.ID, kinds []Kind) ([]int, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	var catalogs []titleCatalog
	if libraryID != nil {
		l, ok := v.library(*libraryID)
		if !ok {
			return nil, ErrNotFound
		}
		catalogs = []titleCatalog{{addon: l.addon, catalog: l.catalog, genre: l.genre}}
	} else if catalogs, err = s.titleCatalogs(ctx, v); err != nil {
		return nil, err
	}
	var years []int
	for _, c := range catalogs {
		if kind, ok := titleKind(c.catalog.Type); !ok || !slices.Contains(kinds, kind) {
			continue
		}
		for _, option := range c.options() {
			option = strings.TrimSpace(option)
			// Only options a year page matches: the year as written.
			if year, err := strconv.Atoi(option); err == nil && year > 0 && strconv.Itoa(year) == option && !slices.Contains(years, year) {
				years = append(years, year)
			}
		}
	}
	slices.Sort(years)
	return years, nil
}
