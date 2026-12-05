package localfiles

import (
	"fmt"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// ExtraCounts counts for each listed title the trailers and special
// features Extras lists of it, an extra shared by two movies and a
// season's included, theme media left out. It reads them in a moment
// however many extras the folders hold: 507 titles among 5,000 movies
// with 10,000 extras, where pairing each title with every extra took
// seconds. Extras itself pairs a title with every extra of its folders,
// so it checks the titles of small folders beside the large one.
func TestExtraCountsFollowTheListedTitles(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	large, _ := e.folder(KindMovies, nil)
	movies, _ := e.folder(KindMovies, nil)
	shows, _ := e.folder(KindShows, nil)
	const count = 5000
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.pool.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// In the large folder, each movie's file, with a trailer and a
	// featurette beside it.
	exec(`INSERT INTO local_files (addon_id, path, size, modified, unit, title, stremio_id, imdb_id, name, matched_by)
		SELECT $1, 'm' || i || '/m.mkv', 1, now(), 'm' || i || '/m.mkv', 'm', 'tt' || (1000000 + i), 'tt' || (1000000 + i), 'm', 'name'
		FROM generate_series(1, $2) i`, large.ID, count)
	exec(`INSERT INTO local_extras (id, addon_id, path, size, modified, extra_type, name, units)
		SELECT gen_random_uuid(), $1, 'm' || i || '/' || x || '.mkv', 1, now(), x, x, ARRAY['m' || i || '/m.mkv']
		FROM generate_series(1, $2) i, unnest(ARRAY['Trailer', 'Featurette']) x`, large.ID, count)
	// In a small one, three movies, each with a featurette: a trailer of
	// the first two, and a theme video of the third.
	exec(`INSERT INTO local_files (addon_id, path, size, modified, unit, title, stremio_id, imdb_id, name, matched_by)
		SELECT $1, 's' || i || '/s.mkv', 1, now(), 's' || i || '/s.mkv', 's', 'tt' || (2000000 + i), 'tt' || (2000000 + i), 's', 'name'
		FROM generate_series(1, 3) i`, movies.ID)
	exec(`INSERT INTO local_extras (id, addon_id, path, size, modified, extra_type, name, units) VALUES
		(gen_random_uuid(), $1, 's1/s-featurette.mkv', 1, now(), 'Featurette', 'f1', ARRAY['s1/s.mkv']),
		(gen_random_uuid(), $1, 's2/s-featurette.mkv', 1, now(), 'Featurette', 'f2', ARRAY['s2/s.mkv']),
		(gen_random_uuid(), $1, 's3/s-featurette.mkv', 1, now(), 'Featurette', 'f3', ARRAY['s3/s.mkv']),
		(gen_random_uuid(), $1, 'shared-trailer.mkv', 1, now(), 'Trailer', 'shared', ARRAY['s1/s.mkv', 's2/s.mkv']),
		(gen_random_uuid(), $1, 's3/backdrops/intro.mkv', 1, now(), 'ThemeVideo', 'intro', ARRAY['s3/s.mkv'])`, movies.ID)
	// A show with a trailer of its own, and its first season's trailer and
	// deleted scene.
	exec(`INSERT INTO local_files (addon_id, path, size, modified, unit, title, season, episode, stremio_id, imdb_id, name, matched_by)
		VALUES ($1, 'Show/Season 01/Show S01E01.mkv', 1, now(), 'Show', 'Show', 1, 1, 'tt9000001', 'tt9000001', 'Show', 'name')`, shows.ID)
	exec(`INSERT INTO local_extras (id, addon_id, path, size, modified, extra_type, name, units, season) VALUES
		(gen_random_uuid(), $1, 'Show/trailer.mkv', 1, now(), 'Trailer', 'trailer', ARRAY['Show'], NULL),
		(gen_random_uuid(), $1, 'Show/Season 01/trailer.mkv', 1, now(), 'Trailer', 'trailer', ARRAY['Show'], 1),
		(gen_random_uuid(), $1, 'Show/Season 01/Deleted Scenes/cut.mkv', 1, now(), 'DeletedScene', 'cut', ARRAY['Show'], 1)`, shows.ID)

	var owners []library.ExtraOwner
	want := map[int]library.ExtraCount{}
	for i := 1; i <= count; i += 10 {
		want[len(owners)] = library.ExtraCount{Trailers: 1, Features: 1}
		owners = append(owners, library.ExtraOwner{Kind: library.KindMovie, StremioID: fmt.Sprintf("tt%d", 1000000+i)})
	}
	small := []struct {
		owner library.ExtraOwner
		count library.ExtraCount
	}{
		{library.ExtraOwner{Kind: library.KindMovie, StremioID: "tt2000001"}, library.ExtraCount{Trailers: 1, Features: 1}},
		{library.ExtraOwner{Kind: library.KindMovie, StremioID: "tt2000002"}, library.ExtraCount{Trailers: 1, Features: 1}},
		{library.ExtraOwner{Kind: library.KindMovie, StremioID: "tt2000003"}, library.ExtraCount{Features: 1}},
		{library.ExtraOwner{Kind: library.KindSeries, StremioID: "tt9000001"}, library.ExtraCount{Trailers: 1}},
		{library.ExtraOwner{Kind: library.KindSeries, StremioID: "tt9000001", Season: new(1)}, library.ExtraCount{Trailers: 1, Features: 1}},
		{library.ExtraOwner{Kind: library.KindSeries, StremioID: "tt9000001", Season: new(2)}, library.ExtraCount{}},
		{library.ExtraOwner{Kind: library.KindMovie, StremioID: "tt8888888"}, library.ExtraCount{}},
	}
	first := len(owners)
	for _, s := range small {
		want[len(owners)] = s.count
		owners = append(owners, s.owner)
	}
	started := time.Now()
	counts, err := e.service.ExtraCounts(t.Context(), []accounts.ID{large.ID, movies.ID, shows.ID}, owners)
	took := time.Since(started)
	if err != nil || len(counts) != len(owners) {
		t.Fatalf("%d counts for %d titles: %v", len(counts), len(owners), err)
	}
	t.Logf("%d titles among %d movies counted in %v", len(owners), count, took)
	if took > 2*time.Second {
		t.Errorf("%d titles counted in %v", len(owners), took)
	}
	for i, owner := range owners {
		if counts[i] != want[i] {
			t.Errorf("%s season %v: %+v, want %+v", owner.StremioID, owner.Season, counts[i], want[i])
		}
	}
	// The small folders' titles count what Extras lists of them.
	for i, owner := range owners[first:] {
		extras, err := e.service.Extras(t.Context(), []accounts.ID{movies.ID, shows.ID}, owner)
		if err != nil {
			t.Fatal(err)
		}
		var listed library.ExtraCount
		for _, extra := range extras {
			switch {
			case extra.Type == library.ExtraTrailer:
				listed.Trailers++
			case library.SpecialFeature(library.Item{ExtraType: extra.Type}):
				listed.Features++
			}
		}
		if counts[first+i] != listed {
			t.Errorf("%s season %v: %+v, Extras gives %+v", owner.StremioID, owner.Season, counts[first+i], listed)
		}
	}
}
