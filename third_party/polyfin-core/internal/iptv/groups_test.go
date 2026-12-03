package iptv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/userdata"
)

// A group's episode identifier names its leader, whatever it holds, and
// its numbers.
func TestGroupEpisodeIdentifiersAreReadBack(t *testing.T) {
	t.Parallel()
	source := accounts.ID{1}
	for _, leader := range []string{"81", "a:b", "x"} {
		id := groupEpisodeID(source, leader, episodeNumbers{2, 13})
		rest, ok := strings.CutPrefix(id, prefix(source)+"gep:")
		got, season, episode, parsed := groupEpisodeParts(rest)
		if !ok || !parsed || got != leader || season != 2 || episode != 13 {
			t.Errorf("%q: %q %d %d %v", id, got, season, episode, parsed)
		}
	}
	for _, rest := range []string{"", "81", "81:1", ":1:2", "81:x:2", "81:1:-2"} {
		if _, _, _, ok := groupEpisodeParts(rest); ok {
			t.Errorf("%q read", rest)
		}
	}
}

// A group's episodes are matched by numbers: each once, from the first
// entry that has it; an episode without a number, or a second of the
// same numbers in one entry, keeps its entry's identifier.
func TestGroupEpisodesAreMatchedByNumber(t *testing.T) {
	t.Parallel()
	source := accounts.ID{1}
	first := groupMember{title: Title{Key: "81"}, details: &details{Episodes: []episodeDetails{
		{Key: "a1", Season: 1, Episode: 1, Title: "First"}, {Key: "a2", Season: 1, Episode: 2}, {Key: "a2b", Season: 1, Episode: 2}}}}
	second := groupMember{title: Title{Key: "82"}, details: &details{Episodes: []episodeDetails{
		{Key: "b3", Season: 1, Episode: 3}, {Key: "b1", Season: 1, Episode: 1, Title: "Other"}, {Key: "b0", Season: 1}, {Key: "c1", Season: 2, Episode: 1}}}}
	var got []string
	for _, v := range groupVideos(source, "81", []groupMember{first, second, {title: Title{Key: "83"}}}) {
		got = append(got, fmt.Sprintf("%dx%d %s %s", v.Season, v.Episode, v.ID[len(prefix(source)):], v.Title))
	}
	want := []string{"1x0 ep:82:b0 ", "1x1 gep:81:1:1 First", "1x2 gep:81:1:2 ", "1x2 ep:81:a2b ", "1x3 gep:81:1:3 ", "2x1 gep:81:2:1 "}
	if !slices.Equal(got, want) {
		t.Errorf("videos\n%q\nwant\n%q", got, want)
	}
}

// Versions are told apart by quality and category, then by name, then by
// the provider's identifier.
func TestGroupVersionsAreLabelledApart(t *testing.T) {
	t.Parallel()
	versions := []groupVersion{
		{title: Title{Key: "1", Name: "Mesa", Category: "4K"}, quality: "4K"},
		{title: Title{Key: "2", Name: "Mesa", Category: "Movies"}, quality: "FHD"},
		{title: Title{Key: "3", Name: "Mesa Part One", Category: "Movies"}, quality: "FHD"},
		{title: Title{Key: "4", Name: "Mesa", Category: ""}, quality: ""},
		{title: Title{Key: "5", Name: "Mesa", Category: ""}, quality: ""},
	}
	var got []string
	for _, s := range labelled(versions) {
		got = append(got, s.Description)
	}
	want := []string{"4K · 4K", "FHD · Movies · Mesa", "FHD · Movies · Mesa Part One", "#4", "#5"}
	if !slices.Equal(got, want) {
		t.Errorf("labels %q, want %q", got, want)
	}
}

// groupsProvider is an Xtream account (user / secret) of movies, each by
// its key with its name, category and TMDB id, which may change.
type groupsProvider struct {
	url    string
	mu     sync.Mutex
	movies map[string][3]string
	order  []string
}

func (p *groupsProvider) set(key, name, category, tmdb string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.movies[key]; !ok {
		p.order = append(p.order, key)
	}
	p.movies[key] = [3]string{name, category, tmdb}
}

func newGroupsProvider(t *testing.T) *groupsProvider {
	t.Helper()
	p := &groupsProvider{movies: map[string][3]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var answer any
		switch r.URL.Query().Get("action") {
		case "":
			answer = map[string]any{"user_info": map[string]any{"auth": 1}}
		case "get_vod_categories":
			answer = []any{map[string]any{"category_id": "A", "category_name": "4K Movies"}, map[string]any{"category_id": "B", "category_name": "Movies"}}
		case "get_vod_streams":
			p.mu.Lock()
			var movies []any
			for _, key := range p.order {
				m := p.movies[key]
				movies = append(movies, map[string]any{"name": m[0], "stream_id": key, "category_id": m[1], "tmdb": m[2], "container_extension": "mkv"})
			}
			p.mu.Unlock()
			answer = movies
		default:
			answer = []any{}
		}
		_ = json.NewEncoder(w).Encode(answer)
	}))
	t.Cleanup(server.Close)
	p.url = server.URL
	return p
}

// A source's groups follow its list and its administrator: listed once,
// in the category of their face; a leader kept apart is its own title
// again, with what users did with the group, while the others form a new
// group, to which what users did with them moves; a title whose TMDB id
// changes leaves its group.
func TestTitleGroupsFollowTheListAndTheAdministrator(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newGroupsProvider(t)
	p.set("51", "EN - Mesa (2021) 4K", "A", "434343")
	p.set("52", "EN - Mesa (2021) FHD", "B", "434343")
	p.set("53", "EN - Mesa (2021) HD", "B", "434343")
	p.set("54", "EN - Landfall (2016)", "B", "323232")
	on := true
	source := must(e.service.Add(ctx, addons.Shared(), NewSource{Name: "Box", Account: Account{Kind: addons.KindXtream, Server: p.url,
		Username: "user", Password: "secret"}, Options: &OptionsPatch{Movies: &on, TitleVersions: &on, VODLibraries: new(LibrariesByGroup)}},
		false)).ID
	listed := func(category string) []string {
		t.Helper()
		metas, _ := must2(e.service.CatalogWindow(ctx, source, typeMovie, categoryCatalogID(typeMovie, category), "", "", 0, 10))
		var ids []string
		for _, m := range metas {
			ids = append(ids, m.ID[len(prefix(source)):]+" "+m.Name)
		}
		return ids
	}
	if a, b := listed("4K Movies"), listed("Movies"); !slices.Equal(a, []string{"vod:51 Mesa"}) || !slices.Equal(b, []string{"vod:54 Landfall"}) {
		t.Errorf("catalogs: %q and %q", a, b)
	}
	if c := must(e.service.vodCounts(ctx, source)); c.Movies != 4 || c.ShownMovies != 2 {
		t.Errorf("counts: %+v", c)
	}
	streams := must(e.service.Streams(ctx, source, titleID(source, typeMovie, "51")))
	var labels []string
	for _, s := range streams {
		labels = append(labels, s.Description)
	}
	if !slices.Equal(labels, []string{"4K · 4K Movies", "FHD · Movies", "HD · Movies"}) {
		t.Errorf("streams: %q", labels)
	}
	if s, err := e.service.Streams(ctx, source, titleID(source, typeMovie, "52")); len(s) != 0 || err != nil {
		t.Errorf("a member's own streams: %+v %v", s, err)
	}
	if _, err := e.service.Meta(ctx, source, titleID(source, typeMovie, "53")); err != stremio.ErrNotFound {
		t.Errorf("a member's own description: %v", err)
	}
	if id := must(e.service.Grouped(ctx, source, titleID(source, typeMovie, "53"))); id != titleID(source, typeMovie, "51") {
		t.Errorf("a member is grouped as %q", id)
	}

	// What a user did with the group stays with the leader kept apart;
	// what they did with a member moves to the new group.
	member := must(e.users.CreateUser(ctx, accounts.NewUser{Name: "member", Password: "correct horse"}))
	store := userdata.New(e.service.db)
	at := time.Date(2026, 11, 20, 20, 0, 0, 0, time.UTC)
	item := func(key string) accounts.ID { return titleItem(source, typeMovie, key).ID }
	_ = must(store.Change(ctx, member.ID, []userdata.Item{{ID: item("51")}}, func(d *userdata.Data) { d.MarkPlayed(&at, at) }))
	_ = must(store.Change(ctx, member.ID, []userdata.Item{{ID: item("53")}}, func(d *userdata.Data) { d.Favorite = true }))
	if err := e.service.KeepApart(ctx, source, typeMovie, "51", true); err != nil {
		t.Fatal(err)
	}
	if a, b := listed("4K Movies"), listed("Movies"); !slices.Equal(a, []string{"vod:51 Mesa"}) || !slices.Equal(b, []string{"vod:52 Mesa", "vod:54 Landfall"}) {
		t.Errorf("catalogs once the leader is kept apart: %q and %q", a, b)
	}
	data := must(store.Get(ctx, member.ID, []accounts.ID{item("51"), item("52")}))
	if !data[item("51")].Played || data[item("52")].Played || !data[item("52")].Favorite {
		t.Errorf("data once the leader is kept apart: %+v", data)
	}
	_, _, entries := must3(e.service.TitleEntries(ctx, titleID(source, typeMovie, "52")))
	var keys []string
	for _, entry := range entries {
		keys = append(keys, fmt.Sprintf("%s %v %v %v", entry.Key, entry.Leader, entry.Member, entry.Apart))
	}
	if !slices.Equal(keys, []string{"52 true true false", "53 false true false", "51 false false true"}) {
		t.Errorf("entries: %q", keys)
	}

	// Another TMDB id: the title leaves its group, which lasts with its
	// leader alone.
	p.set("53", "EN - Mesa (2021) HD", "B", "1")
	if err := e.service.Refresh(ctx, addons.Shared(), source, false); err != nil {
		t.Fatal(err)
	}
	if b := listed("Movies"); !slices.Equal(b, []string{"vod:52 Mesa", "vod:53 Mesa", "vod:54 Landfall"}) {
		t.Errorf("catalog once a TMDB id changed: %q", b)
	}
	if s := must(e.service.Streams(ctx, source, titleID(source, typeMovie, "52"))); len(s) != 1 {
		t.Errorf("the group's streams: %+v", s)
	}
}

// A group ends once its first entry shows under another TMDB id, as when
// it is kept apart: each entry is its own title again, the first keeping
// what users did with the group. A group none of whose entries is shown
// lasts, so that they come back under its identifiers.
func TestTitleGroupsEndWithTheirFirstEntrysTMDBID(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newGroupsProvider(t)
	p.set("61", "EN - Orb Tale 4K", "A", "77")
	p.set("62", "EN - Orb Tale FHD", "B", "77")
	on := true
	source := must(e.service.Add(ctx, addons.Shared(), NewSource{Name: "Box", Account: Account{Kind: addons.KindXtream, Server: p.url,
		Username: "user", Password: "secret"}, Options: &OptionsPatch{Movies: &on, TitleVersions: &on}}, false)).ID
	listed := func() []string {
		t.Helper()
		metas, _ := must2(e.service.CatalogWindow(ctx, source, typeMovie, typeCatalogID(typeMovie), "", "", 0, 10))
		var ids []string
		for _, m := range metas {
			ids = append(ids, m.ID[len(prefix(source)):])
		}
		slices.Sort(ids)
		return ids
	}
	refresh := func() {
		t.Helper()
		if err := e.service.Refresh(ctx, addons.Shared(), source, false); err != nil {
			t.Fatal(err)
		}
	}
	if ids := listed(); !slices.Equal(ids, []string{"vod:61"}) {
		t.Fatalf("grouped: %q", ids)
	}

	// None shown: the group lasts, and takes its entries back as they were.
	p.set("61", "EN - Orb Tale 4K", "C", "77")
	p.set("62", "EN - Orb Tale FHD", "C", "77")
	refresh()
	if err := e.service.Update(ctx, addons.Shared(), source, Changes{Options: &OptionsPatch{VODExcluded: &[]string{"movie:"}}}, false); err != nil {
		t.Fatal(err)
	}
	if ids := listed(); len(ids) != 0 {
		t.Fatalf("nothing shown: %q", ids)
	}
	p.set("61", "EN - Orb Tale 4K", "B", "77")
	refresh()
	if ids := listed(); !slices.Equal(ids, []string{"vod:61"}) {
		t.Errorf("shown again: %q", ids)
	}

	// The first entry under another TMDB id: each is its own title.
	p.set("61", "EN - Orb Tale 4K", "B", "78")
	p.set("62", "EN - Orb Tale FHD", "B", "77")
	refresh()
	if ids := listed(); !slices.Equal(ids, []string{"vod:61", "vod:62"}) {
		t.Errorf("the first entry's TMDB id changed: %q", ids)
	}
	if s := must(e.service.Streams(ctx, source, titleID(source, typeMovie, "61"))); len(s) != 1 {
		t.Errorf("the first entry's streams: %+v", s)
	}
	_, _, entries := must3(e.service.TitleEntries(ctx, titleID(source, typeMovie, "62")))
	if len(entries) != 1 || entries[0].Member || !entries[0].Listed {
		t.Errorf("the other entry: %+v", entries)
	}
}

func must3[T, U, V any](t T, u U, v V, err error) (T, U, V) {
	if err != nil {
		panic(err)
	}
	return t, u, v
}

// groupReads counts the reads of a source's groups (see readGroups) and
// steers them: while held (see hold), one waits to start until released
// or its context ends; while failing, one fails, as a canceled statement;
// the one told to wait at its end (see holdEnd) waits there, its rows
// read, telling atEnd. failed tells each read that ended with an error.
type groupReads struct {
	reads   atomic.Int32
	failing atomic.Bool
	failed  chan struct{}
	atEnd   chan struct{}
	mu      sync.Mutex
	start   chan struct{}
	held    chan struct{}
	end     chan struct{}
}

// groupsRead marks the context of a read of groups.
type groupsRead struct{}

func (g *groupReads) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !strings.Contains(data.SQL, "FROM iptv_sources i LEFT JOIN iptv_title_groups g") {
		return ctx
	}
	g.reads.Add(1)
	g.mu.Lock()
	start, held := g.start, g.held
	g.mu.Unlock()
	if start != nil {
		select {
		case held <- struct{}{}:
		default:
		}
		select {
		case <-start:
		case <-ctx.Done():
		}
	}
	ctx = context.WithValue(ctx, groupsRead{}, true)
	if g.failing.Load() {
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		return canceled
	}
	return ctx
}

func (g *groupReads) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	if ctx.Value(groupsRead{}) == nil {
		return
	}
	g.mu.Lock()
	end := g.end
	g.end = nil
	g.mu.Unlock()
	if end != nil {
		g.atEnd <- struct{}{}
		<-end
	}
	if data.Err != nil {
		select {
		case g.failed <- struct{}{}:
		default:
		}
	}
}

// hold makes the reads starting wait until release, or the test's end;
// the channel it returns tells each read that waits.
func (g *groupReads) hold(t *testing.T) <-chan struct{} {
	held := make(chan struct{}, 64)
	g.mu.Lock()
	g.start, g.held = make(chan struct{}), held
	g.mu.Unlock()
	t.Cleanup(g.release)
	return held
}

func (g *groupReads) release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.start != nil {
		close(g.start)
		g.start = nil
	}
}

// holdEnd makes the next read wait once its rows are read until the
// function it returns, or the test's end, releases it.
func (g *groupReads) holdEnd(t *testing.T) func() {
	end := make(chan struct{})
	g.mu.Lock()
	g.end = end
	g.mu.Unlock()
	release := sync.OnceFunc(func() { close(end) })
	t.Cleanup(release)
	return release
}

// forgetFailed forgets the reads that failed so far.
func (g *groupReads) forgetFailed() {
	for len(g.failed) > 0 {
		<-g.failed
	}
}

// groupedMovies is a source whose movies 71, 72 and 73 are versions of
// one title, its groups not kept yet, and its state, on an env whose
// reads of groups the groupReads returned steers.
func groupedMovies(t *testing.T) (env, *groupReads, accounts.ID, sourceState) {
	t.Helper()
	reads := &groupReads{failed: make(chan struct{}, 64), atEnd: make(chan struct{}, 1)}
	e := tracedEnv(t, reads)
	ctx := t.Context()
	p := newGroupsProvider(t)
	p.set("71", "EN - Orb Tale 4K", "A", "77")
	p.set("72", "EN - Orb Tale FHD", "B", "77")
	p.set("73", "EN - Orb Tale HD", "B", "77")
	on := true
	source := must(e.service.Add(ctx, addons.Shared(), NewSource{Name: "Box", Account: Account{Kind: addons.KindXtream, Server: p.url,
		Username: "user", Password: "secret"}, Options: &OptionsPatch{Movies: &on, TitleVersions: &on}}, false)).ID
	e.service.mu.Lock()
	delete(e.service.groups, source)
	e.service.mu.Unlock()
	reads.reads.Store(0)
	reads.forgetFailed()
	return e, reads, source, must(e.service.readSourceState(ctx, source))
}

// asking is a caller's context that closes asked once the caller first
// asks whether it ended: as it waits for a read of groups, or reads them.
type asking struct {
	context.Context
	once  sync.Once
	asked chan struct{}
}

func (a *asking) Done() <-chan struct{} {
	a.once.Do(func() { close(a.asked) })
	return a.Context.Done()
}

// groupAnswer is what a caller of groupOf got: the group's leader and
// members, "none" for no group, or an error.
type groupAnswer struct {
	group string
	err   error
}

func described(g *titleGroup) string {
	if g == nil {
		return "none"
	}
	return g.leader + " " + strings.Join(g.members, ",")
}

// askGroups asks groupOf, at once for each of ctxs, the group of the
// source's movie 72 at state, and returns once each caller waits for a
// read of groups, reads them or got its answer; the function it returns
// waits for the answers.
func askGroups(t *testing.T, e env, source accounts.ID, state sourceState, ctxs ...context.Context) func() []groupAnswer {
	t.Helper()
	answers := make([]groupAnswer, len(ctxs))
	callers := make([]*asking, len(ctxs))
	returned := make([]chan struct{}, len(ctxs))
	var wg sync.WaitGroup
	for i, ctx := range ctxs {
		callers[i], returned[i] = &asking{Context: ctx, asked: make(chan struct{})}, make(chan struct{})
		wg.Go(func() {
			defer close(returned[i])
			g, err := e.service.groupOf(callers[i], state, source, typeMovie, "72")
			answers[i] = groupAnswer{described(g), err}
		})
	}
	for i := range ctxs {
		select {
		case <-callers[i].asked:
		case <-returned[i]:
		case <-time.After(time.Minute):
			t.Fatalf("caller %d neither waits for a read of groups nor reads them after a minute", i)
		}
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	return func() []groupAnswer {
		t.Helper()
		within(t, "the callers' answers", done)
		return answers
	}
}

// within waits for ch to tell, failing the test after a minute.
func within[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	var value T
	select {
	case value = <-ch:
	case <-time.After(time.Minute):
		t.Fatalf("%s: still waiting after a minute", what)
	}
	return value
}

// answered checks that each caller got the group want.
func answered(t *testing.T, answers []groupAnswer, want string) {
	t.Helper()
	for i, a := range answers {
		if a.err != nil || a.group != want {
			t.Errorf("caller %d got %q, %v; want %q", i, a.group, a.err, want)
		}
	}
}

// readsAre checks that the groups were read want times.
func readsAre(t *testing.T, reads *groupReads, when string, want int32) {
	t.Helper()
	if n := reads.reads.Load(); n != want {
		t.Errorf("%s: the groups were read %d times, want %d", when, n, want)
	}
}

// Callers that find no groups kept for their source share one read of
// them, which keeps them for the next callers.
func TestGroupsAreReadOnceForTheCallersAtOnce(t *testing.T) {
	t.Parallel()
	e, reads, source, state := groupedMovies(t)
	ctx := t.Context()
	reads.hold(t)
	answers := askGroups(t, e, source, state, ctx, ctx, ctx, ctx)
	reads.release()
	answered(t, answers(), "71 71,72,73")
	readsAre(t, reads, "4 callers at once", 1)
	answered(t, askGroups(t, e, source, state, ctx)(), "71 71,72,73")
	readsAre(t, reads, "a caller once they were read", 1)
}

// Callers that find the groups kept read nothing.
func TestKeptGroupsAreNotReadAgain(t *testing.T) {
	t.Parallel()
	e, reads, source, state := groupedMovies(t)
	ctx := t.Context()
	answered(t, askGroups(t, e, source, state, ctx)(), "71 71,72,73")
	answered(t, askGroups(t, e, source, state, ctx, ctx, ctx, ctx)(), "71 71,72,73")
	readsAre(t, reads, "a caller, then 4 at once", 1)
}

// Callers that find the groups kept at another version of their source
// share one read of them.
func TestGroupsOfANewVersionAreReadOnce(t *testing.T) {
	t.Parallel()
	e, reads, source, state := groupedMovies(t)
	ctx := t.Context()
	answered(t, askGroups(t, e, source, state, ctx)(), "71 71,72,73")
	if err := e.service.KeepApart(ctx, source, typeMovie, "73", true); err != nil {
		t.Fatal(err)
	}
	newer := must(e.service.readSourceState(ctx, source))
	if newer.version == state.version {
		t.Fatal("keeping a title apart kept the source's version")
	}
	reads.hold(t)
	answers := askGroups(t, e, source, newer, ctx, ctx, ctx, ctx)
	reads.release()
	answered(t, answers(), "71 71,72")
	readsAre(t, reads, "4 callers at once of the new version", 2)
	answered(t, askGroups(t, e, source, newer, ctx)(), "71 71,72")
	readsAre(t, reads, "a caller once they were read again", 2)
}

// A read that failed fails its callers and keeps nothing: the next caller
// reads the groups again.
func TestGroupsThatFailedAreReadAgain(t *testing.T) {
	t.Parallel()
	e, reads, source, state := groupedMovies(t)
	ctx := t.Context()
	reads.hold(t)
	reads.failing.Store(true)
	answers := askGroups(t, e, source, state, ctx, ctx, ctx, ctx)
	reads.release()
	for i, a := range answers() {
		if a.err == nil {
			t.Errorf("caller %d got %q from a read that failed", i, a.group)
		}
	}
	readsAre(t, reads, "4 callers at once of a read that fails", 1)
	reads.failing.Store(false)
	answered(t, askGroups(t, e, source, state, ctx)(), "71 71,72,73")
	readsAre(t, reads, "the next caller", 2)
	answered(t, askGroups(t, e, source, state, ctx)(), "71 71,72,73")
	readsAre(t, reads, "a caller once they were read again", 2)
}

// A caller whose context ends stops waiting for the groups, the read going
// on for the others, even the caller that started it; once none waits,
// the read ends, and the next caller reads them again.
func TestGroupsReadGoesOnWhileCallersWait(t *testing.T) {
	t.Parallel()
	e, reads, source, state := groupedMovies(t)
	ctx := t.Context()
	reads.hold(t)
	first, leave := context.WithCancel(ctx)
	firstAnswer := askGroups(t, e, source, state, first)
	others := askGroups(t, e, source, state, ctx, ctx, ctx)
	leave()
	if a := firstAnswer()[0]; !errors.Is(a.err, context.Canceled) {
		t.Errorf("the caller that left got %q, %v", a.group, a.err)
	}
	reads.release()
	answered(t, others(), "71 71,72,73")
	readsAre(t, reads, "4 callers at once, the first leaving", 1)

	if err := e.service.KeepApart(ctx, source, typeMovie, "73", true); err != nil {
		t.Fatal(err)
	}
	newer := must(e.service.readSourceState(ctx, source))
	reads.forgetFailed()
	held := reads.hold(t)
	release := reads.holdEnd(t)
	one, leaveOne := context.WithCancel(ctx)
	two, leaveTwo := context.WithCancel(ctx)
	left := askGroups(t, e, source, newer, one, two)
	within(t, "the read of the callers that leave", held)
	leaveOne()
	leaveTwo()
	for i, a := range left() {
		if !errors.Is(a.err, context.Canceled) {
			t.Errorf("caller %d that left got %q, %v", i, a.group, a.err)
		}
	}
	within(t, "the read no caller waits for to end", reads.atEnd)
	reads.release()
	answered(t, askGroups(t, e, source, newer, ctx)(), "71 71,72")
	release()
	within(t, "the read no caller waits for to fail", reads.failed)
	readsAre(t, reads, "2 callers at once that left, then the next caller", 3)
}

// A read of an older version of the source keeps nothing once a caller of
// a newer version started one: its callers get what it read, and the
// groups the newer read kept stay.
func TestGroupsOfAnOlderVersionAreNotKept(t *testing.T) {
	t.Parallel()
	e, reads, source, state := groupedMovies(t)
	ctx := t.Context()
	release := reads.holdEnd(t)
	older := askGroups(t, e, source, state, ctx, ctx)
	within(t, "the read of the older version", reads.atEnd)
	if err := e.service.KeepApart(ctx, source, typeMovie, "73", true); err != nil {
		t.Fatal(err)
	}
	newer := must(e.service.readSourceState(ctx, source))
	answered(t, askGroups(t, e, source, newer, ctx)(), "71 71,72")
	release()
	answered(t, older(), "71 71,72,73")
	readsAre(t, reads, "2 callers of the older version, then 1 of the newer", 2)
	answered(t, askGroups(t, e, source, newer, ctx)(), "71 71,72")
	readsAre(t, reads, "a caller of the newer version", 2)
}
