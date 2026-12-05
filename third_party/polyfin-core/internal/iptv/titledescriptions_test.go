package iptv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// describedProvider is an Xtream account (user / secret) of movies, each
// by its key with its name, TMDB and IMDb ids, which may change; down
// fails its downloads while set.
type describedProvider struct {
	url    string
	mu     sync.Mutex
	movies map[string][3]string
	order  []string
	down   bool
}

func (p *describedProvider) set(key, name, tmdb, imdb string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.movies[key]; !ok {
		p.order = append(p.order, key)
	}
	p.movies[key] = [3]string{name, tmdb, imdb}
}

func (p *describedProvider) remove(key string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.movies, key)
	p.order = slices.DeleteFunc(p.order, func(k string) bool { return k == key })
}

func (p *describedProvider) fail(down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = down
}

func newDescribedProvider(t *testing.T) *describedProvider {
	t.Helper()
	p := &describedProvider{movies: map[string][3]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.down {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		var answer any
		switch r.URL.Query().Get("action") {
		case "":
			answer = map[string]any{"user_info": map[string]any{"auth": 1}}
		case "get_vod_categories":
			answer = []any{map[string]any{"category_id": "A", "category_name": "Movies"}}
		case "get_vod_streams":
			movies := []any{}
			for _, key := range p.order {
				m := p.movies[key]
				movies = append(movies, map[string]any{"name": m[0], "stream_id": key, "category_id": "A", "tmdb": m[1], "imdb": m[2],
					"container_extension": "mkv"})
			}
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

// addDescribed adds p as a server's source of movies, with options.
func (e env) addDescribed(p *describedProvider, options OptionsPatch) accounts.ID {
	e.t.Helper()
	on, off := true, false
	options.Movies, options.LiveTv = &on, &off
	return must(e.service.Add(e.t.Context(), addons.Shared(), NewSource{Name: "Box", Account: Account{Kind: addons.KindXtream, Server: p.url,
		Username: "user", Password: "secret"}, Options: &options}, false)).ID
}

// pendingKeys are the keys of the titles of a source to describe now,
// read one at a time, each after the previous one.
func (e env) pendingKeys(source accounts.ID) []string {
	e.t.Helper()
	var keys []string
	var after *PendingTitle
	for {
		page := must(e.service.PendingTitles(e.t.Context(), source, after, 1))
		if len(page) == 0 {
			break
		}
		after = &page[0]
		keys = append(keys, strings.TrimPrefix(after.Meta.ID, prefix(source)+"vod:"))
	}
	slices.Sort(keys)
	return keys
}

// record keeps how describing a source's movie of key went.
func (e env) record(source accounts.ID, key, outcome string, named bool) {
	e.t.Helper()
	if err := e.service.RecordDescription(e.t.Context(), source, titleID(source, typeMovie, key), nil, outcome, named); err != nil {
		e.t.Fatal(err)
	}
}

// A source's titles with a TMDB or IMDb id are to be described, but for
// those described, or not described and not due yet: a title no addon
// has is tried again after 30 days, one that failed after an hour, then
// 6 hours, a day, and a week at each further failure in a row. A title
// described before the source named its titles is described again once
// it does; none is while the source does not enrich its titles. A title
// whose list gives no id is counted apart.
func TestPendingTitlesFollowHowTheirDescriptionsWent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newDescribedProvider(t)
	p.set("1", "Zeb Quest", "101", "")
	p.set("2", "Orb Tale", "", "tt0000002")
	p.set("3", "Plain One", "", "")
	source := e.addDescribed(p, OptionsPatch{})
	pending := func(when string, want ...string) {
		t.Helper()
		if got := e.pendingKeys(source); !slices.Equal(got, want) {
			t.Errorf("%s: pending %q, want %q", when, got, want)
		}
	}
	counts := func(when string, want DescriptionCounts) {
		t.Helper()
		if got := must(e.service.Described(ctx, source)); got != want {
			t.Errorf("%s: counts %+v, want %+v", when, got, want)
		}
	}
	pending("at first", "1", "2")
	counts("at first", DescriptionCounts{Titles: 2, NoID: 1, Waiting: 2})

	e.record(source, "1", DescriptionDescribed, false)
	e.record(source, "2", DescriptionNotFound, false)
	pending("described and not found")
	counts("described and not found", DescriptionCounts{Titles: 2, Described: 1, NotFound: 1, NoID: 1})
	e.later(30*24*time.Hour - time.Second)
	pending("not found, 30 days later but a second")
	e.later(time.Second)
	pending("not found, 30 days later", "2")

	for i, wait := range []time.Duration{time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour, 7 * 24 * time.Hour} {
		e.record(source, "2", DescriptionFailed, false)
		e.later(wait - time.Second)
		pending("failed, but a second before its wait")
		if c := must(e.service.Described(ctx, source)); c.Failed != 1 || c.Failing != min(i, 1) {
			t.Errorf("failure %d: counts %+v", i+1, c)
		}
		e.later(time.Second)
		pending("failed, after its wait", "2")
	}
	e.record(source, "2", DescriptionDescribed, false)
	pending("described after its failures")

	// Names on: what was described without them is described again.
	on, off := true, false
	if err := e.service.Update(ctx, addons.Shared(), source, Changes{Options: &OptionsPatch{MetadataNames: &on}}, false); err != nil {
		t.Fatal(err)
	}
	pending("names on", "1", "2")
	e.record(source, "1", DescriptionDescribed, true)
	// Opening the title with the names off again does not forget that it
	// was named.
	e.record(source, "1", DescriptionDescribed, false)
	pending("named once", "2")

	if err := e.service.Update(ctx, addons.Shared(), source, Changes{Options: &OptionsPatch{Enrichment: &off}}, false); err != nil {
		t.Fatal(err)
	}
	pending("enrichment off")
	counts("enrichment off", DescriptionCounts{Titles: 2, Described: 2, NoID: 1})
}

// Health counts the failing titles the source shows only: a title whose
// category is excluded no longer warns.
func TestFailingDescriptionsAreThoseOfTitlesShown(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newDescribedProvider(t)
	p.set("1", "Zeb Quest", "101", "")
	source := e.addDescribed(p, OptionsPatch{})
	e.record(source, "1", DescriptionFailed, false)
	e.record(source, "1", DescriptionFailed, false)
	if n := must(e.service.FailingDescriptions(ctx, source)); n != 1 {
		t.Errorf("failing: %d", n)
	}
	excluded := []string{"movie:Movies"}
	if err := e.service.Update(ctx, addons.Shared(), source, Changes{Options: &OptionsPatch{VODExcluded: &excluded}}, false); err != nil {
		t.Fatal(err)
	}
	if n := must(e.service.FailingDescriptions(ctx, source)); n != 0 {
		t.Errorf("failing once their category is excluded: %d", n)
	}
}

// A title no addon served is due again once the addons that may describe
// titles changed since they were read, an IPTV source added aside; one
// the addons answered waits its 30 days.
func TestTitlesNoAddonServedAreDueOnceTheAddonsChange(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newDescribedProvider(t)
	p.set("1", "Zeb Quest", "101", "")
	p.set("2", "Orb Tale", "102", "")
	source := e.addDescribed(p, OptionsPatch{})
	unserved := func(generation int64) {
		t.Helper()
		if err := e.service.RecordUnserved(ctx, source, titleID(source, typeMovie, "1"), nil, false, generation); err != nil {
			t.Fatal(err)
		}
	}
	changed := func() {
		t.Helper()
		if _, err := e.service.db.Exec(ctx, "UPDATE metadata_addon_changes SET generation = generation + 1"); err != nil {
			t.Fatal(err)
		}
	}
	unserved(must(e.service.AddonsGeneration(ctx)))
	e.record(source, "2", DescriptionNotFound, false)
	if got := e.pendingKeys(source); len(got) != 0 {
		t.Errorf("pending at first: %q", got)
	}
	if c := must(e.service.Described(ctx, source)); c.NotFound != 2 || c.Waiting != 0 {
		t.Errorf("counts: %+v", c)
	}
	other := newDescribedProvider(t)
	other.set("1", "Lumo Road", "103", "")
	e.addDescribed(other, OptionsPatch{})
	if got := e.pendingKeys(source); len(got) != 0 {
		t.Errorf("pending once an IPTV source was added: %q", got)
	}
	changed()
	if got := e.pendingKeys(source); !slices.Equal(got, []string{"1"}) {
		t.Errorf("pending once the addons changed: %q", got)
	}
	// Checked against addons read before a change: still due.
	read := must(e.service.AddonsGeneration(ctx))
	changed()
	unserved(read)
	if got := e.pendingKeys(source); !slices.Equal(got, []string{"1"}) {
		t.Errorf("pending once checked against addons read before a change: %q", got)
	}
	unserved(must(e.service.AddonsGeneration(ctx)))
	if got := e.pendingKeys(source); len(got) != 0 {
		t.Errorf("pending once tried again: %q", got)
	}
}

// How describing a title went is forgotten once the provider gives it
// another id, or no longer lists it: it is described again under its new
// id. A title whose list gives no id keeps nothing.
func TestTitleDescriptionsGoWithTheirTitlesIDs(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newDescribedProvider(t)
	p.set("1", "Zeb Quest", "101", "")
	p.set("2", "Orb Tale", "102", "")
	p.set("3", "Plain One", "", "")
	source := e.addDescribed(p, OptionsPatch{})
	for _, key := range []string{"1", "2", "3"} {
		e.record(source, key, DescriptionDescribed, false)
	}
	rows := func() []string {
		t.Helper()
		var keys []string
		r, err := e.service.db.Query(ctx, "SELECT key || ' ' || tmdb FROM iptv_title_descriptions WHERE addon_id = $1 ORDER BY key", source)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		for r.Next() {
			var key string
			if err := r.Scan(&key); err != nil {
				t.Fatal(err)
			}
			keys = append(keys, key)
		}
		return keys
	}
	if got := rows(); !slices.Equal(got, []string{"1 101", "2 102"}) {
		t.Errorf("kept: %q", got)
	}
	p.set("1", "Zeb Quest", "201", "")
	p.remove("2")
	if err := e.service.Refresh(ctx, addons.Shared(), source, false); err != nil {
		t.Fatal(err)
	}
	if got := rows(); len(got) != 0 {
		t.Errorf("kept once the ids changed: %q", got)
	}
	if got := e.pendingKeys(source); !slices.Equal(got, []string{"1"}) {
		t.Errorf("pending once the ids changed: %q", got)
	}
	// What was described by the old id, as the list changed meanwhile,
	// is not kept; what is by the new one is.
	id := titleID(source, typeMovie, "1")
	if err := e.service.RecordDescription(ctx, source, id, &ListedIDs{TMDB: "101"}, DescriptionDescribed, false); err != nil {
		t.Fatal(err)
	}
	if got := rows(); len(got) != 0 {
		t.Errorf("kept by the old id: %q", got)
	}
	if err := e.service.RecordDescription(ctx, source, id, &ListedIDs{TMDB: "201"}, DescriptionDescribed, false); err != nil {
		t.Fatal(err)
	}
	if got := rows(); !slices.Equal(got, []string{"1 201"}) {
		t.Errorf("kept by the new id: %q", got)
	}
}

// A group of copies is described once, under its leader's identifier,
// which keeps how it went while the group lasts; a copy kept apart is a
// title of its own, to describe.
func TestTitleGroupsAreDescribedUnderTheirLeader(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newDescribedProvider(t)
	p.set("11", "Zeb Quest 4K", "301", "")
	p.set("12", "Zeb Quest FHD", "301", "tt0000012")
	p.set("13", "Orb Tale", "302", "")
	on := true
	source := e.addDescribed(p, OptionsPatch{TitleVersions: &on})
	if got := e.pendingKeys(source); !slices.Equal(got, []string{"11", "13"}) {
		t.Fatalf("pending: %q", got)
	}
	if c := must(e.service.Described(ctx, source)); c.Titles != 2 || c.Waiting != 2 {
		t.Errorf("counts: %+v", c)
	}
	e.record(source, "11", DescriptionDescribed, false)
	if got := e.pendingKeys(source); !slices.Equal(got, []string{"13"}) {
		t.Errorf("pending once the group was described: %q", got)
	}
	if err := e.service.KeepApart(ctx, source, typeMovie, "12", true); err != nil {
		t.Fatal(err)
	}
	if got := e.pendingKeys(source); !slices.Equal(got, []string{"12", "13"}) {
		t.Errorf("pending once a copy is kept apart: %q", got)
	}
}

// A source that describes its titles after each download, while it
// enriches them, is told to the library once a download succeeded, or
// its options changed; not after a download that failed, nor while the
// option or enrichment is off.
func TestDescriptionsAreAskedForAfterSuccessfulDownloads(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	p := newDescribedProvider(t)
	p.set("1", "Zeb Quest", "101", "")
	var mu sync.Mutex
	told := 0
	e.service.UseDescribe(func(accounts.ID) {
		mu.Lock()
		defer mu.Unlock()
		told++
	})
	toldSince := func() int {
		mu.Lock()
		defer mu.Unlock()
		n := told
		told = 0
		return n
	}
	source := e.addDescribed(p, OptionsPatch{})
	refresh := func() {
		t.Helper()
		if err := e.service.Refresh(ctx, addons.Shared(), source, false); err != nil {
			t.Fatal(err)
		}
	}
	update := func(patch OptionsPatch) {
		t.Helper()
		if err := e.service.Update(ctx, addons.Shared(), source, Changes{Options: &patch}, false); err != nil {
			t.Fatal(err)
		}
	}
	refresh()
	if n := toldSince(); n != 0 {
		t.Errorf("told %d times with the option off", n)
	}
	on, off := true, false
	update(OptionsPatch{DescribeAfterDownload: &on})
	if n := toldSince(); n != 1 {
		t.Errorf("told %d times as the option was turned on", n)
	}
	refresh()
	if n := toldSince(); n != 1 {
		t.Errorf("told %d times after a download", n)
	}
	p.fail(true)
	refresh()
	if n := toldSince(); n != 0 {
		t.Errorf("told %d times after a failed download", n)
	}
	p.fail(false)
	update(OptionsPatch{Enrichment: &off})
	toldSince()
	refresh()
	if n := toldSince(); n != 0 {
		t.Errorf("told %d times without enrichment", n)
	}
	if o := must(e.service.Source(ctx, addons.Shared(), source)).Options; !o.DescribeAfterDownload {
		t.Errorf("options: %+v", o)
	}
	// A source added with the option on is told at once: its titles are
	// known.
	other := newDescribedProvider(t)
	other.set("1", "Zeb Quest", "101", "")
	e.addDescribed(other, OptionsPatch{DescribeAfterDownload: &on})
	if n := toldSince(); n != 1 {
		t.Errorf("told %d times as a source was added with the option on", n)
	}
}

// The sources whose titles are described as the server starts are those
// an administrator asked for, until they are forgotten, and those that
// describe their titles after each download, while they enrich them and
// are enabled.
func TestDescriptionSourcesAreThoseAskedForAndThoseAfterDownloads(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()
	add := func(options OptionsPatch) accounts.ID {
		t.Helper()
		p := newDescribedProvider(t)
		p.set("1", "Zeb Quest", "101", "")
		return e.addDescribed(p, options)
	}
	on, off := true, false
	asked := add(OptionsPatch{})
	after := add(OptionsPatch{DescribeAfterDownload: &on})
	plain := add(OptionsPatch{DescribeAfterDownload: &on, Enrichment: &off})
	disabled := add(OptionsPatch{DescribeAfterDownload: &on})
	if _, err := e.addons.SetEnabled(ctx, addons.Shared(), disabled, false); err != nil {
		t.Fatal(err)
	}
	if err := e.service.RequestDescriptions(ctx, asked, true); err != nil {
		t.Fatal(err)
	}
	if err := e.service.RequestDescriptions(ctx, plain, true); err != nil {
		t.Fatal(err)
	}
	if got := must(e.service.DescriptionSources(ctx)); !slices.Equal(got, []accounts.ID{asked, after}) {
		t.Errorf("sources %v, want %v and %v", got, asked, after)
	}
	if err := e.service.RequestDescriptions(ctx, asked, false); err != nil {
		t.Fatal(err)
	}
	if got := must(e.service.DescriptionSources(ctx)); !slices.Equal(got, []accounts.ID{after}) {
		t.Errorf("sources once forgotten %v, want %v", got, after)
	}
}
