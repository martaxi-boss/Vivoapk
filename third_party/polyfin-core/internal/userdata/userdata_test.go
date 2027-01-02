package userdata

import (
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
)

func setup(t *testing.T) (*Store, accounts.ID, accounts.ID) {
	t.Helper()
	pool := migrated.New(t)
	users, err := accounts.Open(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	var ids [2]accounts.ID
	for i, name := range []string{"alice", "bob"} {
		user, err := users.CreateUser(t.Context(), accounts.NewUser{Name: name, Password: "correct horse"})
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = user.ID
	}
	return New(pool), ids[0], ids[1]
}

func TestDataIsKeptPerUser(t *testing.T) {
	t.Parallel()
	store, alice, bob := setup(t)
	movie := accounts.ID{1}
	now := time.Date(2026, 10, 2, 20, 0, 0, 0, time.UTC)
	changed, err := store.Change(t.Context(), alice, []Item{{ID: movie}}, func(d *Data) {
		d.Start(now, true)
		d.Reach(time.Hour, 2*time.Hour, jellyfin)
		d.Favorite = true
		d.Like(true)
	})
	if err != nil || len(changed) != 1 || changed[0].Position != time.Hour {
		t.Fatalf("change: %+v %v", changed, err)
	}
	stored, err := store.Get(t.Context(), alice, []accounts.ID{movie, {2}})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := stored[movie]
	if !ok || got.PlayCount != 1 || got.Position != time.Hour || got.Runtime != 2*time.Hour || !got.Favorite ||
		got.Rating == nil || *got.Rating != 10 || got.LastPlayed == nil || !got.LastPlayed.Equal(now) {
		t.Errorf("stored: %+v", got)
	}
	if _, ok := stored[accounts.ID{2}]; ok {
		t.Error("an untouched item has data")
	}
	if others, _ := store.Get(t.Context(), bob, []accounts.ID{movie}); len(others) != 0 {
		t.Errorf("another user sees %+v", others)
	}
}

func TestSeriesAndSeasonsCountTheirEpisodes(t *testing.T) {
	t.Parallel()
	store, alice, _ := setup(t)
	series, first, second := accounts.ID{10}, accounts.ID{11}, accounts.ID{12}
	episodes := []Item{
		{ID: accounts.ID{1}, Series: series, Season: first},
		{ID: accounts.ID{2}, Series: series, Season: first},
		{ID: accounts.ID{3}, Series: series, Season: second},
	}
	if _, err := store.Change(t.Context(), alice, episodes, func(d *Data) { d.Played = true }); err != nil {
		t.Fatal(err)
	}
	// A started episode is not played, but can be resumed.
	if _, err := store.Change(t.Context(), alice, []Item{{ID: accounts.ID{4}, Series: series, Season: second}}, func(d *Data) {
		d.Reach(time.Minute*10, time.Hour, jellyfin)
	}); err != nil {
		t.Fatal(err)
	}
	counts, err := store.EpisodeCounts(t.Context(), alice, []accounts.ID{series, first, second, {99}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[accounts.ID]Counts{series: {Played: 3, Resumable: 1}, first: {Played: 2}, second: {Played: 1, Resumable: 1}}
	if !maps.Equal(counts, want) {
		t.Errorf("counts: %v", counts)
	}
}

func TestListsFollowWhatUsersDid(t *testing.T) {
	t.Parallel()
	store, alice, bob := setup(t)
	start := time.Date(2026, 10, 2, 20, 0, 0, 0, time.UTC)
	resume := func(item Item, at time.Time) {
		t.Helper()
		if _, err := store.Change(t.Context(), alice, []Item{item}, func(d *Data) {
			d.Start(at, true)
			d.Reach(time.Hour, 2*time.Hour, jellyfin)
		}); err != nil {
			t.Fatal(err)
		}
	}
	resume(Item{ID: accounts.ID{1}}, start)
	resume(Item{ID: accounts.ID{2}, Series: accounts.ID{9}}, start.Add(time.Hour))
	// A position reported without a start has no date: it comes last.
	if _, err := store.Change(t.Context(), alice, []Item{{ID: accounts.ID{3}}}, func(d *Data) { d.Reach(time.Hour, 2*time.Hour, jellyfin) }); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Change(t.Context(), alice, []Item{{ID: accounts.ID{4}}}, func(d *Data) { d.Favorite = true; d.Played = true }); err != nil {
		t.Fatal(err)
	}
	resumable, err := store.Resumable(t.Context(), alice)
	if err != nil {
		t.Fatal(err)
	}
	if ids := entryIDs(resumable); len(ids) != 3 || ids[0] != (accounts.ID{2}) || ids[1] != (accounts.ID{1}) || ids[2] != (accounts.ID{3}) {
		t.Errorf("resumable: %v", ids)
	}
	if ids, err := store.ResumeIDs(t.Context(), alice, true); err != nil || !slices.Equal(ids, entryIDs(resumable)) {
		t.Errorf("resume IDs: %v, %v", ids, err)
	}
	if ids, err := store.ResumeIDs(t.Context(), alice, false); err != nil || !slices.Equal(ids, []accounts.ID{{1}, {3}}) {
		t.Errorf("resume IDs without episodes: %v, %v", ids, err)
	}
	if ids, err := store.ResumeIDs(t.Context(), bob, true); err != nil || len(ids) != 0 {
		t.Errorf("another user's resume IDs: %v, %v", ids, err)
	}
	if favorites, err := store.Favorites(t.Context(), alice); err != nil || len(favorites) != 1 || favorites[0].Item != (accounts.ID{4}) {
		t.Errorf("favorites: %v %v", entryIDs(favorites), err)
	}
	if played, err := store.Played(t.Context(), alice); err != nil || len(played) != 1 || played[0].Item != (accounts.ID{4}) {
		t.Errorf("played: %v %v", entryIDs(played), err)
	}
}

func TestLikedStartsAtSixAndAHalf(t *testing.T) {
	t.Parallel()
	store, alice, _ := setup(t)
	for i, rating := range []float64{5, 6.4, 6.5, 8} {
		if _, err := store.Change(t.Context(), alice, []Item{{ID: accounts.ID{byte(i + 1)}}}, func(d *Data) { d.Rating = new(rating) }); err != nil {
			t.Fatal(err)
		}
	}
	liked, err := store.Liked(t.Context(), alice)
	if ids := entryIDs(liked); err != nil || len(ids) != 2 || ids[0] != (accounts.ID{3}) || ids[1] != (accounts.ID{4}) {
		t.Errorf("liked: %v %v", ids, err)
	}
}

func TestConcurrentChangesAreNotLost(t *testing.T) {
	t.Parallel()
	store, alice, _ := setup(t)
	item := []Item{{ID: accounts.ID{1}}}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := store.Change(t.Context(), alice, item, func(d *Data) { d.PlayCount++ }); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if stored, _ := store.Get(t.Context(), alice, []accounts.ID{{1}}); stored[accounts.ID{1}].PlayCount != 8 {
		t.Errorf("play count: %d", stored[accounts.ID{1}].PlayCount)
	}
}

func entryIDs(entries []Entry) []accounts.ID {
	ids := make([]accounts.ID, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.Item)
	}
	return ids
}

// What users did with items follows them to others as an import adds it:
// played marks are added, the newer resume point is kept, favorites are
// set, nothing is taken back from the items it goes to, each user's apart.
// A resume point moves: the item it comes from loses it, unless the items
// it goes to were played before it and so take none; played marks and
// favorites stay.
func TestDataFollowsAsAnImport(t *testing.T) {
	t.Parallel()
	store, alice, bob := setup(t)
	older := time.Date(2026, 9, 1, 20, 0, 0, 0, time.UTC)
	newer := older.Add(48 * time.Hour)
	played, resumed, favorite, resumedAfter := accounts.ID{1}, accounts.ID{2}, accounts.ID{3}, accounts.ID{4}
	wasResumed, resumedLater, untouched, wasPlayed, playedBefore := accounts.ID{11}, accounts.ID{12}, accounts.ID{13}, accounts.ID{14}, accounts.ID{15}
	set := func(user, id accounts.ID, change func(*Data)) {
		t.Helper()
		if _, err := store.Change(t.Context(), user, []Item{{ID: id}}, change); err != nil {
			t.Fatal(err)
		}
	}
	set(alice, played, func(d *Data) { d.MarkPlayed(&newer, newer); d.PlayCount = 3 })
	set(alice, resumed, func(d *Data) { d.Position, d.Runtime, d.LastPlayed = 30*time.Minute, 2*time.Hour, &older })
	set(alice, favorite, func(d *Data) { d.Favorite = true })
	set(alice, resumedAfter, func(d *Data) { d.Position, d.Runtime, d.LastPlayed = 20*time.Minute, 2*time.Hour, &newer })
	set(alice, wasResumed, func(d *Data) { d.Position, d.Runtime, d.LastPlayed = 10*time.Minute, 2*time.Hour, &older })
	set(alice, resumedLater, func(d *Data) { d.Position, d.Runtime, d.LastPlayed = time.Hour, 2*time.Hour, &newer })
	set(alice, wasPlayed, func(d *Data) { d.MarkPlayed(&newer, newer) })
	set(alice, playedBefore, func(d *Data) { d.MarkPlayed(&older, older) })
	set(bob, favorite, func(d *Data) { d.Favorite = true })
	if err := store.Follow(t.Context(), []Move{
		{From: []accounts.ID{played}, To: []Item{{ID: wasResumed}}},
		{From: []accounts.ID{resumed}, To: []Item{{ID: resumedLater}, {ID: untouched}}},
		{From: []accounts.ID{favorite}, To: []Item{{ID: wasPlayed}}},
		{From: []accounts.ID{resumedAfter}, To: []Item{{ID: playedBefore}}},
	}, jellyfin); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(t.Context(), alice, []accounts.ID{wasResumed, resumedLater, untouched, wasPlayed, playedBefore})
	if err != nil {
		t.Fatal(err)
	}
	if d := got[wasResumed]; !d.Played || d.PlayCount != 3 || d.Position != 0 {
		t.Errorf("played over a resume point: %+v", d)
	}
	if d := got[resumedLater]; d.Played || d.Position != time.Hour {
		t.Errorf("an older resume point over a newer one: %+v", d)
	}
	if d := got[untouched]; d.Played || d.Position != 30*time.Minute || d.LastPlayed == nil || !d.LastPlayed.Equal(older) {
		t.Errorf("a resume point: %+v", d)
	}
	if d := got[wasPlayed]; !d.Played || !d.Favorite {
		t.Errorf("a favorite over a played mark: %+v", d)
	}
	if d := got[playedBefore]; !d.Played || d.Position != 0 {
		t.Errorf("a newer resume point over a played mark: %+v", d)
	}
	theirs, err := store.Get(t.Context(), bob, []accounts.ID{wasResumed, resumedLater, untouched, wasPlayed})
	if err != nil || len(theirs) != 1 || !theirs[wasPlayed].Favorite || theirs[wasPlayed].Played {
		t.Errorf("another user's: %+v %v", theirs, err)
	}
	// What the items come from: the resume point given has moved, the one
	// no item took stays, and played marks and favorites stay.
	left, err := store.Get(t.Context(), alice, []accounts.ID{played, resumed, favorite, resumedAfter})
	if err != nil {
		t.Fatal(err)
	}
	if d := left[played]; !d.Played || d.PlayCount != 3 {
		t.Errorf("a played mark given: %+v", d)
	}
	if d := left[resumed]; d.Position != 0 || d.Played {
		t.Errorf("a resume point given: %+v", d)
	}
	if d := left[favorite]; !d.Favorite {
		t.Errorf("a favorite given: %+v", d)
	}
	if d := left[resumedAfter]; d.Position != 20*time.Minute {
		t.Errorf("a resume point no item took: %+v", d)
	}
	if theirs, err := store.Get(t.Context(), bob, []accounts.ID{favorite}); err != nil || !theirs[favorite].Favorite {
		t.Errorf("another user's favorite given: %+v %v", theirs, err)
	}
}

// What one user did with items follows them alone when the moves are
// theirs, as those of their own library are: another user's data on the
// same items stays where it is.
func TestOneUsersDataFollowsAlone(t *testing.T) {
	t.Parallel()
	store, alice, bob := setup(t)
	at := time.Date(2026, 9, 1, 20, 0, 0, 0, time.UTC)
	from, to := accounts.ID{1}, accounts.ID{2}
	for _, user := range []accounts.ID{alice, bob} {
		if _, err := store.Change(t.Context(), user, []Item{{ID: from}}, func(d *Data) {
			d.Position, d.Runtime, d.LastPlayed, d.Favorite = 30*time.Minute, 2*time.Hour, &at, true
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.FollowOf(t.Context(), alice, []Move{{From: []accounts.ID{from}, To: []Item{{ID: to}}}}, jellyfin); err != nil {
		t.Fatal(err)
	}
	hers, err := store.Get(t.Context(), alice, []accounts.ID{from, to})
	if err != nil || hers[from].Position != 0 || !hers[from].Favorite || hers[to].Position != 30*time.Minute || !hers[to].Favorite {
		t.Errorf("the user's own: %+v %v", hers, err)
	}
	his, err := store.Get(t.Context(), bob, []accounts.ID{from, to})
	if _, moved := his[to]; err != nil || moved || his[from].Position != 30*time.Minute || !his[from].Favorite {
		t.Errorf("another user's: %+v %v", his, err)
	}
}

// A title taken off Continue Watching keeps its played state, plays and
// date, and an import brings back only a resume point set after that.
func TestARemovedResumePointComesBackOnlyNewer(t *testing.T) {
	t.Parallel()
	store, alice, _ := setup(t)
	movie := accounts.ID{1}
	played := time.Date(2026, 10, 1, 20, 0, 0, 0, time.UTC)
	removed := played.Add(24 * time.Hour)
	change := func(change func(*Data)) Data {
		t.Helper()
		if _, err := store.Change(t.Context(), alice, []Item{{ID: movie}}, change); err != nil {
			t.Fatal(err)
		}
		got, err := store.Get(t.Context(), alice, []accounts.ID{movie})
		if err != nil {
			t.Fatal(err)
		}
		return got[movie]
	}
	change(func(d *Data) { d.PlayCount, d.Position, d.Runtime, d.LastPlayed = 1, time.Hour, 2*time.Hour, &played })
	d := change(func(d *Data) { d.RemoveResume(removed) })
	if d.Played || d.PlayCount != 1 || d.Position != 0 || d.LastPlayed == nil || !d.LastPlayed.Equal(played) ||
		d.ResumeRemoved == nil || !d.ResumeRemoved.Equal(removed) {
		t.Fatalf("after the removal: %+v", d)
	}
	// Set elsewhere after the play here, but before the removal: the very
	// point taken off, as a service keeps it.
	var outcome int
	d = change(func(d *Data) {
		outcome = d.ImportResume(ImportedResume{Position: 40 * time.Minute, Runtime: 2 * time.Hour, At: removed.Add(-time.Hour)}, jellyfin)
	})
	if outcome != ResumeKept || d.Position != 0 {
		t.Errorf("an older import: %d, %+v", outcome, d)
	}
	d = change(func(d *Data) {
		outcome = d.ImportResume(ImportedResume{Position: 50 * time.Minute, Runtime: 2 * time.Hour, At: removed.Add(time.Hour)}, jellyfin)
	})
	if outcome != ResumeSet || d.Position != 50*time.Minute || d.PlayCount != 1 {
		t.Errorf("a newer import: %d, %+v", outcome, d)
	}
}

// A point another service keeps before the resume threshold is dropped,
// which tells it apart from one Polyfin's newer data keeps out.
func TestAnImportedResumePointTooEarlyIsDropped(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 10, 1, 20, 0, 0, 0, time.UTC)
	var d Data
	if outcome := d.ImportResume(ImportedResume{Position: time.Minute, Runtime: 2 * time.Hour, At: at}, jellyfin); outcome != ResumeDropped || d.Position != 0 {
		t.Errorf("too early: %d, %+v", outcome, d)
	}
	d = Data{Position: time.Hour, Runtime: 2 * time.Hour, LastPlayed: new(at.Add(time.Hour))}
	if outcome := d.ImportResume(ImportedResume{Position: 40 * time.Minute, Runtime: 2 * time.Hour, At: at}, jellyfin); outcome != ResumeKept {
		t.Errorf("older than Polyfin's: %d, %+v", outcome, d)
	}
}

func TestHiddenTitlesArePerUserLatestFirst(t *testing.T) {
	t.Parallel()
	store, alice, bob := setup(t)
	first, second := accounts.ID{1}, accounts.ID{2}
	at := time.Date(2026, 10, 1, 20, 0, 0, 0, time.UTC)
	for i, id := range []accounts.ID{first, second, first} {
		if err := store.Hide(t.Context(), alice, id, at.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.Hidden(t.Context(), alice)
	if err != nil || len(got) != 2 || got[0].ID != second || got[1].ID != first || !got[1].At.Equal(at) {
		t.Errorf("hidden: %+v %v", got, err)
	}
	if theirs, err := store.Hidden(t.Context(), bob); err != nil || len(theirs) != 0 {
		t.Errorf("another user's: %+v %v", theirs, err)
	}
	if shown, err := store.Show(t.Context(), alice, first); err != nil || !shown {
		t.Errorf("showing: %v %v", shown, err)
	}
	if shown, err := store.Show(t.Context(), alice, first); err != nil || shown {
		t.Errorf("showing again: %v %v", shown, err)
	}
	if got, err := store.Hidden(t.Context(), alice); err != nil || len(got) != 1 || got[0].ID != second {
		t.Errorf("once shown: %+v %v", got, err)
	}
}
