package mediasegments

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
)

// reply is a database's answer: a status, a JSON body and, if any, a
// Retry-After header.
type reply struct {
	status     int
	body       string
	retryAfter string
}

// The paths the fake databases answer on.
const (
	theIntroDBPath   = "/media"
	introDBPath      = "/segments"
	publicMetaDBPath = "/api/external/skips"
	skipDBPath       = "/api/segments"
)

// databases stands in for TheIntroDB (/media), IntroDB (/segments) and
// PublicMetaDB (/api/external/skips): it answers each with the reply set
// for it, or 401 to a key it refuses, and records what each was asked and
// with which Authorization header.
type databases struct {
	mu       sync.Mutex
	replies  map[string]reply
	refusing map[string]string
	asked    map[string][]url.Values
	auth     map[string][]string
	url      string
}

func newDatabases(t *testing.T) *databases {
	t.Helper()
	d := &databases{replies: map[string]reply{}, refusing: map[string]string{}, asked: map[string][]url.Values{}, auth: map[string][]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		d.asked[r.URL.Path] = append(d.asked[r.URL.Path], r.URL.Query())
		d.auth[r.URL.Path] = append(d.auth[r.URL.Path], r.Header.Get("Authorization"))
		answer, ok := d.replies[r.URL.Path]
		if refused := d.refusing[r.URL.Path]; refused != "" && r.Header.Get("Authorization") == "Bearer "+refused {
			answer, ok = reply{status: http.StatusUnauthorized, body: `{"error":"Unauthorized"}`}, true
		}
		d.mu.Unlock()
		if !ok {
			answer = reply{status: http.StatusNotFound, body: `{"error":"media not found"}`}
		}
		w.Header().Set("Content-Type", "application/json")
		if answer.retryAfter != "" {
			w.Header().Set("Retry-After", answer.retryAfter)
		}
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, answer.body)
	}))
	t.Cleanup(server.Close)
	d.url = server.URL
	return d
}

func (d *databases) reply(path string, status int, body string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.replies[path] = reply{status: status, body: body}
}

// limit makes the database at path answer 429 with a Retry-After.
func (d *databases) limit(path, retryAfter string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.replies[path] = reply{status: http.StatusTooManyRequests, body: `{"error":"Too Many Requests"}`, retryAfter: retryAfter}
}

// refuse makes the database at path answer 401 to key.
func (d *databases) refuse(path, key string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.refusing[path] = key
}

// authorizations returns the Authorization headers the database at path
// was asked with, one a request.
func (d *databases) authorizations(path string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.auth[path])
}

// calls returns how many times each database was asked: TheIntroDB, then
// IntroDB.
func (d *databases) calls() (theIntroDB, introDB int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.asked[theIntroDBPath]), len(d.asked[introDBPath])
}

// publicMetaDB returns the Authorization headers PublicMetaDB was asked
// with, one a request.
func (d *databases) publicMetaDB() []string {
	return d.authorizations(publicMetaDBPath)
}

func (d *databases) last(path string) url.Values {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.asked[path]) == 0 {
		return nil
	}
	return d.asked[path][len(d.asked[path])-1]
}

// clock is a time tests move forward.
type clock struct{ now time.Time }

func (c *clock) advance(d time.Duration) { c.now = c.now.Add(d) }

// service returns a service asking the fake databases in the order named,
// on a fresh database, at a time the test controls.
func service(t *testing.T, d *databases, names ...string) (*Service, *clock) {
	t.Helper()
	pool := migrated.New(t)
	var sources []Source
	for _, name := range names {
		sources = append(sources, Source{Name: name, URL: d.url})
	}
	s := New(pool, sources, "test", slog.New(slog.NewTextHandler(io.Discard, nil)), func() accounts.Settings { return accounts.Settings{} })
	c := &clock{now: time.Date(2026, 10, 3, 12, 0, 0, 0, time.UTC)}
	s.now = func() time.Time { return c.now }
	return s, c
}

// useKey saves key as the server's PublicMetaDB key, empty for none.
func useKey(s *Service, key string) {
	useSettings(s, accounts.Settings{PublicMetaDBKey: key})
}

// useSettings saves settings as the server's.
func useSettings(s *Service, settings accounts.Settings) {
	s.settings = func() accounts.Settings { return settings }
}

var episode = Title{Item: accounts.ID{1}, IMDb: "tt0910000", TMDB: "1366", Season: 1, Episode: 2, Runtime: time.Hour}

func at(seconds float64) time.Duration { return time.Duration(seconds * float64(time.Second)) }

// spans are segments without where they come from, which
// TestSegmentsTellWhereTheyComeFrom checks.
func spans(segments []Segment) []Segment {
	if segments == nil {
		return nil
	}
	plain := make([]Segment, len(segments))
	for i, segment := range segments {
		plain[i] = Segment{Type: segment.Type, Start: segment.Start, End: segment.End}
	}
	return plain
}

func TestSegmentsMergeTheDatabasesByPreference(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	// TheIntroDB has an intro from the start, credits to the end, and
	// says there is no recap and no preview.
	d.reply("/media", http.StatusOK, `{"tmdb_id":1366,"type":"tv","season":1,"episode":2,
		"intro":[{"start_ms":null,"end_ms":30500}],
		"recap":[{"start_ms":null,"end_ms":0}],
		"credits":[{"start_ms":3431000,"end_ms":null}],
		"preview":[{"start_ms":0,"end_ms":null}]}`)
	// IntroDB has a recap, an intro and an outro of its own, and a scene
	// after the credits.
	d.reply("/segments", http.StatusOK, `{"imdb_id":"tt0910000","media_type":"tv","is_movie":false,"season":1,"episode":2,
		"intro":{"start_ms":40000,"end_ms":70000,"start_sec":40,"end_sec":70,"confidence":1,"submission_count":3},
		"recap":{"start_ms":0,"end_ms":25000,"start_sec":0,"end_sec":25,"confidence":1,"submission_count":1},
		"outro":{"start_ms":3400000,"end_ms":3500000,"start_sec":3400,"end_sec":3500,"confidence":1,"submission_count":1},
		"post_credits":{"start_ms":3550000,"end_ms":3590000,"start_sec":3550,"end_sec":3590,"confidence":1,"submission_count":1}}`)

	s, _ := service(t, d, TheIntroDB, IntroDB)
	got := spans(s.Segments(t.Context(), episode))
	want := []Segment{
		{Type: Recap, Start: 0, End: at(25)},
		{Type: Intro, Start: 0, End: at(30.5)},
		{Type: Outro, Start: at(3431), End: time.Hour},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	// An episode is asked by its series' identifiers and its numbers;
	// TheIntroDB by TMDB identifier, which it prefers, and runtime.
	if q := d.last("/media"); q.Get("tmdb_id") != "1366" || q.Has("imdb_id") || q.Get("season") != "1" || q.Get("episode") != "2" ||
		q.Get("duration_ms") != "3600000" {
		t.Errorf("TheIntroDB was asked %v", q)
	}
	if q := d.last("/segments"); q.Get("imdb_id") != "tt0910000" || q.Get("season") != "1" || q.Get("episode") != "2" || q.Has("is_movie") {
		t.Errorf("IntroDB was asked %v", q)
	}

	// Preferring IntroDB, its intro and outro win, from the same answers.
	s, _ = service(t, d, IntroDB, TheIntroDB)
	want = []Segment{
		{Type: Recap, Start: 0, End: at(25)},
		{Type: Intro, Start: at(40), End: at(70)},
		{Type: Outro, Start: at(3400), End: at(3500)},
	}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("preferring IntroDB: got %+v, want %+v", got, want)
	}
}

func TestMoviesAreAskedAsMovies(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply("/media", http.StatusOK, `{"tmdb_id":1,"type":"movie","credits":[{"start_ms":6000000,"end_ms":null}],
		"preview":[{"start_ms":100000,"end_ms":160000}]}`)
	d.reply("/segments", http.StatusOK, `{"imdb_id":"tt0120000","media_type":"movie","is_movie":true,"season":0,"episode":0,
		"intro":null,"recap":null,"outro":{"start_ms":5900000,"end_ms":6100000},"post_credits":null}`)
	s, _ := service(t, d, TheIntroDB, IntroDB)
	// Without a TMDB identifier, TheIntroDB is asked by IMDb identifier.
	// The runtime is unknown: the credits lasting until the end cannot be
	// placed, and IntroDB's outro, which ends, takes their place.
	movie := Title{Item: accounts.ID{2}, IMDb: "tt0120000"}
	want := []Segment{
		{Type: Preview, Start: at(100), End: at(160)},
		{Type: Outro, Start: at(5900), End: at(6100)},
	}
	if got := spans(s.Segments(t.Context(), movie)); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if q := d.last("/media"); q.Get("imdb_id") != "tt0120000" || q.Has("tmdb_id") || q.Has("season") || q.Has("duration_ms") {
		t.Errorf("TheIntroDB was asked %v", q)
	}
	if q := d.last("/segments"); q.Get("imdb_id") != "tt0120000" || q.Get("is_movie") != "true" || q.Has("season") {
		t.Errorf("IntroDB was asked %v", q)
	}
}

func TestAnswersAreKeptUntilTheyExpire(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply("/media", http.StatusOK, `{"tmdb_id":1366,"type":"tv","season":1,"episode":2,"intro":[{"start_ms":1000,"end_ms":31000}]}`)
	s, c := service(t, d, TheIntroDB, IntroDB)
	first := spans(s.Segments(t.Context(), episode))
	if len(first) != 1 {
		t.Fatalf("segments %+v", first)
	}
	// IntroDB knew nothing (404); TheIntroDB found an intro.
	if a, b := d.calls(); a != 1 || b != 1 {
		t.Fatalf("asked %d and %d times", a, b)
	}
	if again := spans(s.Segments(t.Context(), episode)); !slices.Equal(again, first) {
		t.Errorf("kept segments %+v, first %+v", again, first)
	}
	if a, b := d.calls(); a != 1 || b != 1 {
		t.Errorf("a kept answer was asked again: %d and %d times", a, b)
	}
	// A day later, IntroDB is asked again, not TheIntroDB.
	c.advance(24*time.Hour + time.Minute)
	spans(s.Segments(t.Context(), episode))
	if a, b := d.calls(); a != 1 || b != 2 {
		t.Errorf("after a day: asked %d and %d times", a, b)
	}
	// After 30 days, TheIntroDB is asked again.
	c.advance(29 * 24 * time.Hour)
	spans(s.Segments(t.Context(), episode))
	if a, _ := d.calls(); a != 2 {
		t.Errorf("after 30 days: TheIntroDB asked %d times", a)
	}
}

func TestEmptyAnswersCountAsNothingFound(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	// IntroDB answers null segments for titles it has no data on.
	d.reply("/segments", http.StatusOK, `{"imdb_id":"tt0910000","media_type":"tv","is_movie":false,"season":1,"episode":2,
		"intro":null,"recap":null,"outro":null,"post_credits":null}`)
	s, c := service(t, d, TheIntroDB, IntroDB)
	if got := spans(s.Segments(t.Context(), episode)); len(got) != 0 {
		t.Errorf("segments %+v", got)
	}
	c.advance(23 * time.Hour)
	spans(s.Segments(t.Context(), episode))
	if a, b := d.calls(); a != 1 || b != 1 {
		t.Errorf("nothing found was asked again within a day: %d and %d times", a, b)
	}
}

func TestAFailingDatabaseLeavesTheOtherAnswering(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply("/media", http.StatusTooManyRequests, `{"error":"Too Many Requests"}`)
	d.reply("/segments", http.StatusOK, `{"imdb_id":"tt0910000","intro":{"start_ms":40000,"end_ms":70000},"recap":null,"outro":null}`)
	s, c := service(t, d, TheIntroDB, IntroDB)
	want := []Segment{{Type: Intro, Start: at(40), End: at(70)}}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	// The refusal is not repeated within the hour.
	c.advance(59 * time.Minute)
	spans(s.Segments(t.Context(), episode))
	if a, b := d.calls(); a != 1 || b != 1 {
		t.Errorf("within the hour: asked %d and %d times", a, b)
	}
	// After it, only the database that failed is asked again; it answers
	// now, and its intro is preferred.
	d.reply("/media", http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":20000}]}`)
	c.advance(2 * time.Minute)
	want = []Segment{{Type: Intro, Start: 0, End: at(20)}}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("after the hour: got %+v, want %+v", got, want)
	}
	if a, b := d.calls(); a != 2 || b != 1 {
		t.Errorf("after the hour: asked %d and %d times", a, b)
	}
	// When it fails again once its answer expired, what it found before
	// is still used.
	d.reply("/media", http.StatusInternalServerError, `{"error":"down"}`)
	c.advance(31 * 24 * time.Hour)
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("after a failure: got %+v, want %+v", got, want)
	}
	// A body that is not the expected JSON is a failure too.
	d.reply("/media", http.StatusOK, `<html>maintenance</html>`)
	c.advance(2 * time.Hour)
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("after a broken answer: got %+v, want %+v", got, want)
	}
}

func TestNothingIsAskedWithoutDatabasesOrIdentifiers(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	s, _ := service(t, d)
	if got := spans(s.Segments(t.Context(), episode)); got != nil {
		t.Errorf("disabled: %+v", got)
	}
	s, _ = service(t, d, TheIntroDB, IntroDB)
	for _, title := range []Title{
		{Item: accounts.ID{3}, IMDb: "tt12", TMDB: "abc"},
		{Item: accounts.ID{4}, IMDb: "tt0910000", Season: 0, Episode: 3},
	} {
		if got := spans(s.Segments(t.Context(), title)); got != nil {
			t.Errorf("%+v: %+v", title, got)
		}
	}
	// IntroDB knows titles by IMDb identifier only.
	spans(s.Segments(t.Context(), Title{Item: accounts.ID{5}, TMDB: "515"}))
	if a, b := d.calls(); a != 1 || b != 0 {
		t.Errorf("asked %d and %d times", a, b)
	}
}

const goodKey = "pm-Good4mN2pQrS7tUvWx3yZaB4cD5eF6gH7iJ8kL9mN0oP1qR2sT3uV4wXyZ5aB"

// episodeRecords are PublicMetaDB's records for the episode, one a contributor
// and release. The physical release's gives every segment; of the streaming
// releases', s2 and s1 give three (s2 the more recent), s3 one, and s0 none.
var episodeRecords = []string{
	`{"id":"p1","tmdb_id":1366,"media_type":"tv","season":1,"episode":2,"source":"physical","created":"2026-01-01T00:00:00Z",
		"intro_start_ms":1000,"intro_end_ms":2000,"credits_start_ms":3000000,"credits_end_ms":3100000,
		"recap_start_ms":0,"recap_end_ms":500,"preview_start_ms":3500000,"preview_end_ms":3550000}`,
	`{"id":"s2","tmdb_id":1366,"media_type":"tv","season":1,"episode":2,"source":"streaming","created":"2025-06-01T00:00:00Z",
		"intro_start_ms":15000,"intro_end_ms":62000,"credits_start_ms":null,"credits_end_ms":null,
		"recap_start_ms":0,"recap_end_ms":15000,"preview_start_ms":3540000,"preview_end_ms":3570000}`,
	`{"id":"s3","tmdb_id":1366,"media_type":"tv","season":1,"episode":2,"source":"streaming","created":"2026-02-01T00:00:00Z",
		"intro_start_ms":20000,"intro_end_ms":50000,"credits_start_ms":null,"credits_end_ms":null,
		"recap_start_ms":null,"recap_end_ms":null,"preview_start_ms":null,"preview_end_ms":null}`,
	`{"id":"s1","tmdb_id":1366,"media_type":"tv","season":1,"episode":2,"source":"streaming","created":"2024-01-01T00:00:00Z",
		"intro_start_ms":10000,"intro_end_ms":40000,"credits_start_ms":null,"credits_end_ms":null,
		"recap_start_ms":0,"recap_end_ms":10000,"preview_start_ms":3500000,"preview_end_ms":3560000}`,
	`{"id":"s0","tmdb_id":1366,"media_type":"tv","season":1,"episode":2,"source":"streaming","created":"2026-09-01T00:00:00Z",
		"intro_start_ms":null,"intro_end_ms":null,"credits_start_ms":null,"credits_end_ms":null,
		"recap_start_ms":null,"recap_end_ms":null,"preview_start_ms":null,"preview_end_ms":null}`,
}

// skipPage is PublicMetaDB's answer listing records.
func skipPage(records ...string) string {
	return `{"items":[` + strings.Join(records, ",") + `],"total":` + strconv.Itoa(len(records)) + `,"page":1,"perPage":200,"totalPages":1}`
}

func TestPublicMetaDBJoinsTheOtherDatabasesByPreference(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"tmdb_id":1366,"type":"tv","season":1,"episode":2,
		"intro":[{"start_ms":null,"end_ms":30500}],"recap":[{"start_ms":null,"end_ms":0}],
		"credits":[{"start_ms":3431000,"end_ms":null}],"preview":[{"start_ms":0,"end_ms":null}]}`)
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(episodeRecords...))

	s, _ := service(t, d, TheIntroDB, IntroDB, PublicMetaDB)
	useKey(s, goodKey)
	// TheIntroDB's intro and credits are preferred; PublicMetaDB brings
	// the recap and the preview TheIntroDB says there are none of, from
	// the fullest record of a streaming release.
	want := []Segment{
		{Type: Recap, Start: 0, End: at(15)},
		{Type: Intro, Start: 0, End: at(30.5)},
		{Type: Outro, Start: at(3431), End: time.Hour},
		{Type: Preview, Start: at(3540), End: at(3570)},
	}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if q := d.last(publicMetaDBPath); q.Get("tmdb_id") != "1366" || q.Get("media_type") != "tv" || q.Get("season") != "1" || q.Get("episode") != "2" {
		t.Errorf("PublicMetaDB was asked %v", q)
	}
	if auth := d.publicMetaDB(); !slices.Equal(auth, []string{"Bearer " + goodKey}) {
		t.Errorf("PublicMetaDB was asked with %q", auth)
	}

	// Preferring PublicMetaDB, its intro wins too; its record has no
	// credits, which TheIntroDB keeps giving. The records listed in
	// another order give the same segments.
	reversed := slices.Clone(episodeRecords)
	slices.Reverse(reversed)
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(reversed...))
	s, _ = service(t, d, PublicMetaDB, TheIntroDB, IntroDB)
	useKey(s, goodKey)
	want = []Segment{
		{Type: Recap, Start: 0, End: at(15)},
		{Type: Intro, Start: at(15), End: at(62)},
		{Type: Outro, Start: at(3431), End: time.Hour},
		{Type: Preview, Start: at(3540), End: at(3570)},
	}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("preferring PublicMetaDB: got %+v, want %+v", got, want)
	}
}

func TestPublicMetaDBIsAskedOnlyWithAKey(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(episodeRecords...))
	s, _ := service(t, d, TheIntroDB, PublicMetaDB)
	theIntroDBOnly := []Segment{{Type: Intro, Start: 0, End: at(30.5)}}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, theIntroDBOnly) {
		t.Errorf("without a key: got %+v", got)
	}
	if auth := d.publicMetaDB(); len(auth) != 0 {
		t.Fatalf("PublicMetaDB was asked without a key: %q", auth)
	}
	// The title's answers were kept before the key was saved: PublicMetaDB
	// was not asked, which is not that it found nothing. It is asked once
	// a key is saved, without TheIntroDB being asked again.
	useKey(s, goodKey)
	withPublicMetaDB := []Segment{
		{Type: Recap, Start: 0, End: at(15)},
		{Type: Intro, Start: 0, End: at(30.5)},
		{Type: Preview, Start: at(3540), End: at(3570)},
	}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, withPublicMetaDB) {
		t.Errorf("once a key is saved: got %+v, want %+v", got, withPublicMetaDB)
	}
	spans(s.Segments(t.Context(), episode))
	if a, _ := d.calls(); a != 1 || !slices.Equal(d.publicMetaDB(), []string{"Bearer " + goodKey}) {
		t.Errorf("asked TheIntroDB %d times, PublicMetaDB with %q", a, d.publicMetaDB())
	}
	// Once the key is removed, PublicMetaDB's segments go and it is not
	// asked; saved again, they come back from what it answered.
	useKey(s, "")
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, theIntroDBOnly) {
		t.Errorf("key removed: got %+v", got)
	}
	useKey(s, goodKey)
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, withPublicMetaDB) || len(d.publicMetaDB()) != 1 {
		t.Errorf("key saved again: got %+v, PublicMetaDB asked %d times", got, len(d.publicMetaDB()))
	}
}

func TestPublicMetaDBKnowsTitlesByTMDBIdentifier(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(`{"id":"m1","tmdb_id":515,"media_type":"movie","source":"streaming",
		"created":"2025-01-01T00:00:00Z","intro_start_ms":null,"intro_end_ms":null,
		"credits_start_ms":7900000,"credits_end_ms":8300000,"recap_start_ms":null,"recap_end_ms":null,
		"preview_start_ms":null,"preview_end_ms":null}`))
	s, _ := service(t, d, IntroDB, PublicMetaDB)
	useKey(s, goodKey)
	movie := Title{Item: accounts.ID{2}, IMDb: "tt0140000", TMDB: "515"}
	if got, want := spans(s.Segments(t.Context(), movie)), []Segment{{Type: Outro, Start: at(7900), End: at(8300)}}; !slices.Equal(got, want) {
		t.Errorf("movie: got %+v, want %+v", got, want)
	}
	if q := d.last(publicMetaDBPath); q.Get("tmdb_id") != "515" || q.Get("media_type") != "movie" || q.Has("season") || q.Has("episode") {
		t.Errorf("PublicMetaDB was asked %v", q)
	}
	// Without a TMDB identifier, only IntroDB is asked.
	spans(s.Segments(t.Context(), Title{Item: accounts.ID{3}, IMDb: "tt0910000", Season: 1, Episode: 1}))
	if _, b := d.calls(); b != 2 || len(d.publicMetaDB()) != 1 {
		t.Errorf("asked IntroDB %d times and PublicMetaDB %d times", b, len(d.publicMetaDB()))
	}
}

func TestTheLatestRecordWinsWithDatesWrittenWithASpace(t *testing.T) {
	t.Parallel()
	// PublicMetaDB writes its dates with a space between the day and the
	// time. The two records give as many segments: the newer one, m2,
	// wins although m1 has the smaller identifier.
	record := func(id, created string, creditsStart int) string {
		return `{"id":"` + id + `","tmdb_id":515,"media_type":"movie","source":"streaming","created":"` + created + `",
			"intro_start_ms":null,"intro_end_ms":null,"credits_start_ms":` + strconv.Itoa(creditsStart) + `,
			"credits_end_ms":8300000,"recap_start_ms":null,"recap_end_ms":null,"preview_start_ms":null,"preview_end_ms":null}`
	}
	movie := Title{Item: accounts.ID{2}, IMDb: "tt0140000", TMDB: "515"}
	want := []Segment{{Type: Outro, Start: at(7950), End: at(8300)}}
	for _, records := range [][]string{
		{record("m1", "2025-01-01 00:00:00.000Z", 7900000), record("m2", "2026-03-04 05:06:07.890Z", 7950000)},
		{record("m2", "2026-03-04 05:06:07Z", 7950000), record("m1", "2025-01-01 00:00:00+02:00", 7900000)},
	} {
		d := newDatabases(t)
		d.reply(publicMetaDBPath, http.StatusOK, skipPage(records...))
		s, _ := service(t, d, PublicMetaDB)
		useKey(s, goodKey)
		if got := spans(s.Segments(t.Context(), movie)); !slices.Equal(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

func TestARefusedKeyIsNotAskedWithAgain(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(publicMetaDBPath, http.StatusUnauthorized, `{"error":"Invalid or missing API key"}`)
	s, c := service(t, d, PublicMetaDB)
	var log strings.Builder
	s.logger = slog.New(slog.NewTextHandler(&log, nil))
	const refused = "pm-Refused00000000000000000000000000000000000000000000000000000"
	useKey(s, refused)
	titles := []Title{
		episode,
		{Item: accounts.ID{2}, TMDB: "515"},
		{Item: accounts.ID{3}, TMDB: "1366", Season: 1, Episode: 3},
	}
	for _, title := range titles {
		spans(s.Segments(t.Context(), title))
	}
	c.advance(48 * time.Hour)
	spans(s.Segments(t.Context(), episode))
	if asked := len(d.publicMetaDB()); asked != 1 {
		t.Errorf("a refused key was asked with %d times", asked)
	}
	if warnings := strings.Count(log.String(), "level=WARN"); warnings != 1 {
		t.Errorf("%d warnings for a refused key", warnings)
	}
	// Another key is asked with, once, and refused (403) in turn.
	d.reply(publicMetaDBPath, http.StatusForbidden, `{"error":"Forbidden"}`)
	useKey(s, goodKey+"2")
	for _, title := range titles {
		spans(s.Segments(t.Context(), title))
	}
	if asked := len(d.publicMetaDB()); asked != 2 {
		t.Errorf("with a second key: asked %d times", asked)
	}
	// A key PublicMetaDB accepts asks about every title: those it refused
	// to answer were not asked.
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(episodeRecords...))
	useKey(s, goodKey)
	if got := spans(s.Segments(t.Context(), episode)); len(got) != 3 {
		t.Errorf("with an accepted key: %+v", got)
	}
	if auth := d.publicMetaDB(); len(auth) != 3 || auth[2] != "Bearer "+goodKey {
		t.Errorf("asked with %q", auth)
	}
	// A key refused, then accepted by the check of the settings, as once
	// PublicMetaDB allows it again, is asked with.
	const restored = "pm-Restored0000000000000000000000000000000000000000000000000000"
	d.reply(publicMetaDBPath, http.StatusUnauthorized, `{"error":"Invalid or missing API key"}`)
	useKey(s, restored)
	spans(s.Segments(t.Context(), titles[1]))
	d.reply(publicMetaDBPath, http.StatusOK, skipPage())
	if err := s.CheckKey(t.Context(), PublicMetaDB, restored); err != nil {
		t.Fatal(err)
	}
	spans(s.Segments(t.Context(), titles[1]))
	if auth := d.publicMetaDB(); len(auth) != 6 || auth[5] != "Bearer "+restored {
		t.Errorf("after the check: %d requests", len(auth))
	}
	if strings.Contains(log.String(), refused) || strings.Contains(log.String(), goodKey) {
		t.Error("a key was logged")
	}
}

func TestARateLimitHoldsForEveryTitle(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.limit(publicMetaDBPath, "120")
	s, c := service(t, d, TheIntroDB, PublicMetaDB)
	useKey(s, goodKey)
	movie := Title{Item: accounts.ID{2}, TMDB: "515"}
	spans(s.Segments(t.Context(), episode))
	spans(s.Segments(t.Context(), movie))
	if asked := len(d.publicMetaDB()); asked != 1 {
		t.Errorf("during the rate limit: asked %d times", asked)
	}
	// The other database is not held back.
	if a, _ := d.calls(); a != 2 {
		t.Errorf("TheIntroDB asked %d times", a)
	}
	// After Retry-After, the titles not asked yet are; the one refused is
	// asked again an hour later, as after any failure.
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(episodeRecords...))
	c.advance(3 * time.Minute)
	spans(s.Segments(t.Context(), movie))
	spans(s.Segments(t.Context(), episode))
	if asked := len(d.publicMetaDB()); asked != 2 {
		t.Errorf("after the rate limit: asked %d times", asked)
	}
	c.advance(time.Hour)
	if got := spans(s.Segments(t.Context(), episode)); len(got) != 3 || len(d.publicMetaDB()) != 3 {
		t.Errorf("an hour later: %+v, asked %d times", got, len(d.publicMetaDB()))
	}
	// Retry-After may be a date.
	d.limit(publicMetaDBPath, c.now.Add(10*time.Minute).Format(http.TimeFormat))
	spans(s.Segments(t.Context(), Title{Item: accounts.ID{3}, TMDB: "1366", Season: 2, Episode: 1}))
	spans(s.Segments(t.Context(), Title{Item: accounts.ID{4}, TMDB: "1366", Season: 2, Episode: 2}))
	c.advance(11 * time.Minute)
	spans(s.Segments(t.Context(), Title{Item: accounts.ID{4}, TMDB: "1366", Season: 2, Episode: 2}))
	if asked := len(d.publicMetaDB()); asked != 5 {
		t.Errorf("with a date: asked %d times", asked)
	}
}

func TestTheSavedOrderChangesWhichDatabaseWins(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	// Each database has an intro of its own; PublicMetaDB also a recap.
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.reply(introDBPath, http.StatusOK, `{"imdb_id":"tt0910000","intro":{"start_ms":40000,"end_ms":70000},"recap":null,"outro":null}`)
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(episodeRecords...))
	s, _ := service(t, d, TheIntroDB, IntroDB, PublicMetaDB)
	intro := func(order ...string) Segment {
		t.Helper()
		useSettings(s, accounts.Settings{PublicMetaDBKey: goodKey, SegmentOrder: order})
		for _, segment := range spans(s.Segments(t.Context(), episode)) {
			if segment.Type == Intro {
				return segment
			}
		}
		t.Fatalf("no intro with the order %v", order)
		return Segment{}
	}
	theIntroDB := Segment{Type: Intro, Start: 0, End: at(30.5)}
	introDB := Segment{Type: Intro, Start: at(40), End: at(70)}
	publicMetaDB := Segment{Type: Intro, Start: at(15), End: at(62)}
	for _, tc := range []struct {
		order []string
		want  Segment
	}{
		{nil, theIntroDB},
		{[]string{PublicMetaDB, IntroDB, TheIntroDB}, publicMetaDB},
		{[]string{IntroDB, PublicMetaDB, TheIntroDB}, introDB},
		{[]string{}, theIntroDB},
	} {
		if got := intro(tc.order...); got != tc.want {
			t.Errorf("order %v: intro %+v, want %+v", tc.order, got, tc.want)
		}
	}
	// Reordering asks no database again: the answers kept are merged anew.
	if a, b := d.calls(); a != 1 || b != 1 || len(d.publicMetaDB()) != 1 {
		t.Errorf("asked %d, %d and %d times", a, b, len(d.publicMetaDB()))
	}

	// The order does not bring PublicMetaDB in without a key.
	s, _ = service(t, d, TheIntroDB, IntroDB, PublicMetaDB)
	useSettings(s, accounts.Settings{SegmentOrder: []string{PublicMetaDB, IntroDB, TheIntroDB}})
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, []Segment{introDB}) || len(d.publicMetaDB()) != 1 {
		t.Errorf("without a key: %+v, asked %d times", got, len(d.publicMetaDB()))
	}
}

func TestOnlyTheDatabasesTurnedOnAreAsked(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.reply(introDBPath, http.StatusOK, `{"imdb_id":"tt0910000","intro":{"start_ms":40000,"end_ms":70000},"recap":null,"outro":null}`)
	d.reply(publicMetaDBPath, http.StatusOK, skipPage(episodeRecords...))
	s, _ := service(t, d, TheIntroDB, IntroDB, PublicMetaDB)
	order := []string{PublicMetaDB, TheIntroDB, IntroDB}
	// PublicMetaDB, first in the order but turned off, is never asked:
	// TheIntroDB, the next one on, wins.
	useSettings(s, accounts.Settings{PublicMetaDBKey: goodKey, SegmentOrder: order, SegmentSourcesOff: []string{PublicMetaDB}})
	if !s.Asks() {
		t.Error("asks nothing with two databases on")
	}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, []Segment{{Type: Intro, Start: 0, End: at(30.5)}}) ||
		len(d.publicMetaDB()) != 0 {
		t.Errorf("PublicMetaDB off: %+v, asked %d times", got, len(d.publicMetaDB()))
	}
	if a, b := d.calls(); a != 1 || b != 1 {
		t.Errorf("asked %d and %d times", a, b)
	}
	// Turned back on, it is asked, and wins where it has segments.
	useSettings(s, accounts.Settings{PublicMetaDBKey: goodKey, SegmentOrder: order, SegmentSourcesOff: []string{}})
	if got := spans(s.Segments(t.Context(), episode)); len(got) == 0 || got[1] != (Segment{Type: Intro, Start: at(15), End: at(62)}) ||
		len(d.publicMetaDB()) != 1 {
		t.Errorf("PublicMetaDB back on: %+v, asked %d times", got, len(d.publicMetaDB()))
	}
	// With every database off, nothing is asked nor found.
	useSettings(s, accounts.Settings{PublicMetaDBKey: goodKey, SegmentOrder: order, SegmentSourcesOff: order})
	if s.Asks() {
		t.Error("asks with every database off")
	}
	if got := spans(s.Segments(t.Context(), Title{Item: accounts.ID{9}, IMDb: "tt0120000"})); got != nil {
		t.Errorf("every database off: %+v", got)
	}
	if a, b := d.calls(); a != 1 || b != 1 || len(d.publicMetaDB()) != 1 {
		t.Errorf("every database off: asked %d, %d and %d times", a, b, len(d.publicMetaDB()))
	}
	if (*Service)(nil).Asks() {
		t.Error("no service asks")
	}
}

func TestTheIntroDBKeyIsUsedUntilRefused(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	s, _ := service(t, d, TheIntroDB)
	var log strings.Builder
	s.logger = slog.New(slog.NewTextHandler(&log, nil))
	want := []Segment{{Type: Intro, Start: 0, End: at(30.5)}}
	title := func(n byte) Title { return Title{Item: accounts.ID{n}, TMDB: "1366", Season: 1, Episode: int(n)} }

	spans(s.Segments(t.Context(), title(1)))
	const key = "tidb-Accepted"
	useSettings(s, accounts.Settings{TheIntroDBKey: key})
	spans(s.Segments(t.Context(), title(2)))
	if auth := d.authorizations(theIntroDBPath); !slices.Equal(auth, []string{"", "Bearer " + key}) {
		t.Fatalf("without, then with a key: %q", auth)
	}

	// A key refused later is logged once, and the question asked again
	// without it: the segments are still found, and later titles are
	// asked without it at once.
	const refused = "tidb-Revoked"
	d.refuse(theIntroDBPath, refused)
	useSettings(s, accounts.Settings{TheIntroDBKey: refused})
	for n := byte(3); n <= 5; n++ {
		if got := spans(s.Segments(t.Context(), title(n))); !slices.Equal(got, want) {
			t.Errorf("episode %d with a refused key: %+v", n, got)
		}
	}
	if auth := d.authorizations(theIntroDBPath)[2:]; !slices.Equal(auth, []string{"Bearer " + refused, "", "", ""}) {
		t.Errorf("with a refused key: %q", auth)
	}
	if warnings := strings.Count(log.String(), "level=WARN"); warnings != 1 {
		t.Errorf("%d warnings", warnings)
	}
	// Another key is sent at once.
	useSettings(s, accounts.Settings{TheIntroDBKey: key})
	spans(s.Segments(t.Context(), title(6)))
	if auth := d.authorizations(theIntroDBPath); auth[len(auth)-1] != "Bearer "+key {
		t.Errorf("with another key: %q", auth[len(auth)-1])
	}
	if strings.Contains(log.String(), key) || strings.Contains(log.String(), refused) {
		t.Error("a key was logged")
	}
}

func TestTheIntroDBKeyIsCheckedBySubmittingNothing(t *testing.T) {
	t.Parallel()
	// TheIntroDB's media answers ignore a key they do not know: only a
	// submission tells. It refuses the key before reading the body, and
	// an empty body once the key is accepted. Submissions are /v4's alone:
	// the frozen /v3, the address Polyfin reads media at, answers 404.
	var mu sync.Mutex
	var asked []string
	var status int
	theIntroDB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		asked = append(asked, r.Method+" "+r.URL.Path+" "+string(body)+" "+r.Header.Get("Authorization"))
		answer := status
		mu.Unlock()
		switch {
		case r.Method != http.MethodPost || r.URL.Path != "/v4/submit":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "Cannot "+r.Method+" "+r.URL.Path)
		case r.Header.Get("Authorization") != "Bearer good":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"Invalid or expired token"}`)
		default:
			w.WriteHeader(answer)
			_, _ = io.WriteString(w, `{"error":"invalid request body"}`)
		}
	}))
	t.Cleanup(theIntroDB.Close)
	s := New(nil, []Source{{Name: TheIntroDB, URL: theIntroDB.URL + "/v3"}}, "test", slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	for _, tc := range []struct {
		key      string
		answer   int
		accepted bool
		refused  bool
	}{
		{"good", http.StatusBadRequest, true, false},
		{"good", http.StatusUnprocessableEntity, true, false},
		{"made-up", http.StatusBadRequest, false, true},
		{"good", http.StatusTooManyRequests, false, false},
		{"good", http.StatusBadGateway, false, false},
		// An answer that cannot be told apart does not accept the key.
		{"good", http.StatusOK, false, false},
		{"good", http.StatusNotFound, false, false},
	} {
		mu.Lock()
		status = tc.answer
		mu.Unlock()
		err := s.CheckKey(t.Context(), TheIntroDB, tc.key)
		if (err == nil) != tc.accepted || errors.Is(err, ErrKeyRefused) != tc.refused {
			t.Errorf("%s, answering %d: %v", tc.key, tc.answer, err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if asked[0] != "POST /v4/submit {} Bearer good" || asked[2] != "POST /v4/submit {} Bearer made-up" || len(asked) != 7 {
		t.Errorf("asked %q", asked)
	}
	// Unreachable, the key is not accepted either.
	theIntroDB.Close()
	if err := s.CheckKey(t.Context(), TheIntroDB, "good"); err == nil || errors.Is(err, ErrKeyRefused) {
		t.Errorf("unreachable: %v", err)
	}
}

// skipDBEpisode is SkipDB's answer for the episode: an intro matched to the
// duration asked with, credits shifted to it, a recap never submitted, a
// preview timed on a release too far from it, and a type Polyfin does not
// know.
const skipDBEpisode = `{"imdb_id":"tt0910000","season":1,"episode":2,"segments":{
	"intro":{"start_ms":61000,"end_ms":91000,"adjusted":false,"offset_ms":0,"match":"exact","confidence":0.93},
	"recap":null,
	"outro":{"start_ms":3420000.4,"end_ms":3540000,"adjusted":true,"offset_ms":-3000,"match":"shifted","confidence":0.8},
	"preview":{"start_ms":3550000,"end_ms":3580000,"adjusted":false,"offset_ms":-680000,"match":"out-of-range","confidence":0.6},
	"post_credits":{"start_ms":3590000,"end_ms":3595000,"match":"exact","confidence":1}},
	"intro_length_estimate_ms":30000}`

func TestSkipDBGivesItsSegmentsButThoseOutOfRange(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(skipDBPath, http.StatusOK, skipDBEpisode)
	s, _ := service(t, d, SkipDB)
	want := []Segment{
		{Type: Intro, Start: at(61), End: at(91)},
		{Type: Outro, Start: at(3420), End: at(3540)},
	}
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	// An episode is asked by its series' IMDb identifier, its numbers and
	// the runtime in seconds, without a key.
	if q := d.last(skipDBPath); q.Get("imdb_id") != "tt0910000" || q.Get("season") != "1" || q.Get("episode") != "2" ||
		q.Get("duration") != "3600" || q.Has("tmdb_id") || len(q) != 4 {
		t.Errorf("SkipDB was asked %v", q)
	}
	if auth := d.authorizations(skipDBPath); !slices.Equal(auth, []string{""}) {
		t.Errorf("SkipDB was asked with %q", auth)
	}

	// A movie is asked without numbers, and without a duration when its
	// runtime is unknown. Credits without an end last until the end, which
	// is unknown here; a type confirmed missing (0 to 0) gives nothing.
	d.reply(skipDBPath, http.StatusOK, `{"imdb_id":"tt0120000","season":null,"episode":null,"segments":{
		"intro":{"start_ms":0,"end_ms":0,"match":"agnostic","confidence":1},"recap":null,
		"outro":{"start_ms":6000000,"end_ms":null,"match":"agnostic","confidence":1},
		"preview":{"start_ms":100000,"end_ms":160000,"match":"agnostic","confidence":0.5}}}`)
	movie := Title{Item: accounts.ID{2}, IMDb: "tt0120000"}
	if got := spans(s.Segments(t.Context(), movie)); !slices.Equal(got, []Segment{{Type: Preview, Start: at(100), End: at(160)}}) {
		t.Errorf("movie: %+v", got)
	}
	if q := d.last(skipDBPath); q.Get("imdb_id") != "tt0120000" || len(q) != 1 {
		t.Errorf("SkipDB was asked %v", q)
	}
	movie.Item, movie.Runtime = accounts.ID{3}, 6100*time.Second
	if got := spans(s.Segments(t.Context(), movie)); !slices.Equal(got, []Segment{
		{Type: Preview, Start: at(100), End: at(160)}, {Type: Outro, Start: at(6000), End: at(6100)},
	}) {
		t.Errorf("movie with its runtime: %+v", got)
	}

	// A title known by its TMDB identifier only is not asked about.
	before := len(d.authorizations(skipDBPath))
	if got := spans(s.Segments(t.Context(), Title{Item: accounts.ID{4}, TMDB: "1366", Season: 1, Episode: 2})); got != nil {
		t.Errorf("TMDB only: %+v", got)
	}
	if asked := len(d.authorizations(skipDBPath)); asked != before {
		t.Errorf("TMDB only: SkipDB asked %d times", asked-before)
	}
}

func TestSkipDBTakesItsPlaceInTheOrder(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.reply(skipDBPath, http.StatusOK, skipDBEpisode)
	s, _ := service(t, d, TheIntroDB, IntroDB, PublicMetaDB, SkipDB)
	theIntroDB := Segment{Type: Intro, Start: 0, End: at(30.5)}
	skipDB := Segment{Type: Intro, Start: at(61), End: at(91)}
	credits := Segment{Type: Outro, Start: at(3420), End: at(3540)}
	// Last, SkipDB fills the gaps: the credits TheIntroDB lacks.
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, []Segment{theIntroDB, credits}) {
		t.Errorf("last: %+v", got)
	}
	// First, its intro wins too.
	useSettings(s, accounts.Settings{SegmentOrder: []string{SkipDB, TheIntroDB, IntroDB, PublicMetaDB}})
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, []Segment{skipDB, credits}) {
		t.Errorf("first: %+v", got)
	}
	// Turned off, it gives nothing, and a title is not asked about.
	useSettings(s, accounts.Settings{SegmentOrder: []string{SkipDB, TheIntroDB, IntroDB, PublicMetaDB}, SegmentSourcesOff: []string{SkipDB}})
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, []Segment{theIntroDB}) {
		t.Errorf("off: %+v", got)
	}
	s.Segments(t.Context(), Title{Item: accounts.ID{5}, IMDb: "tt0910000", Season: 1, Episode: 3})
	if asked := len(d.authorizations(skipDBPath)); asked != 1 {
		t.Errorf("SkipDB asked %d times", asked)
	}
}

// Each segment tells the database it comes from, and SkipDB's its
// confidence in it, also once read back from the answers kept; those
// outside 0 to 1 are none.
func TestSegmentsTellWhereTheyComeFrom(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.reply(skipDBPath, http.StatusOK, `{"imdb_id":"tt0910000","season":1,"episode":2,"segments":{
		"intro":{"start_ms":61000,"end_ms":91000,"match":"exact","confidence":0.93},
		"outro":{"start_ms":3420000,"end_ms":3540000,"match":"shifted","confidence":0.8},
		"recap":{"start_ms":0,"end_ms":20000,"match":"exact","confidence":7}}}`)
	s, _ := service(t, d, TheIntroDB, SkipDB)
	type origin struct {
		Type       Type
		Database   string
		Confidence float64
		Rated      bool
	}
	origins := func(segments []Segment) []origin {
		var found []origin
		for _, segment := range segments {
			o := origin{Type: segment.Type, Database: segment.Origin.Database}
			if segment.Origin.Found != InDatabase {
				o.Database = "found " + string(segment.Origin.Found)
			}
			if c := segment.Origin.Confidence; c != nil {
				o.Confidence, o.Rated = *c, true
			}
			found = append(found, o)
		}
		return found
	}
	want := []origin{{Recap, SkipDB, 0, false}, {Intro, TheIntroDB, 0, false}, {Outro, SkipDB, 0.8, true}}
	if got := origins(s.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	again := New(s.db, s.sources, "test", s.logger, s.settings)
	again.now = s.now
	if got := origins(again.Segments(t.Context(), episode)); !slices.Equal(got, want) {
		t.Errorf("read back: got %+v, want %+v", got, want)
	}
	if asked := len(d.authorizations(skipDBPath)); asked != 1 {
		t.Errorf("SkipDB asked %d times", asked)
	}
}

func TestSkipDBRateLimitIsWaitedOut(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.limit(skipDBPath, "60")
	s, c := service(t, d, SkipDB, TheIntroDB)
	other := Title{Item: accounts.ID{6}, IMDb: "tt0910000", Season: 1, Episode: 3}
	// Limited, SkipDB leaves TheIntroDB's intro, and is asked about no
	// other title until Retry-After ends; TheIntroDB is not held back.
	if got := spans(s.Segments(t.Context(), episode)); !slices.Equal(got, []Segment{{Type: Intro, Start: 0, End: at(30.5)}}) {
		t.Errorf("limited: %+v", got)
	}
	spans(s.Segments(t.Context(), other))
	if asked, a := len(d.authorizations(skipDBPath)), len(d.authorizations(theIntroDBPath)); asked != 1 || a != 2 {
		t.Errorf("during the rate limit: SkipDB asked %d times, TheIntroDB %d", asked, a)
	}
	// After it, the title not asked yet is; the one refused waits the hour
	// after a failure.
	d.reply(skipDBPath, http.StatusOK, skipDBEpisode)
	c.advance(2 * time.Minute)
	if got := spans(s.Segments(t.Context(), other)); len(got) != 2 || got[0] != (Segment{Type: Intro, Start: at(61), End: at(91)}) {
		t.Errorf("after the rate limit: %+v", got)
	}
	spans(s.Segments(t.Context(), episode))
	if asked := len(d.authorizations(skipDBPath)); asked != 2 {
		t.Errorf("after the rate limit: asked %d times", asked)
	}
	c.advance(time.Hour)
	if got := spans(s.Segments(t.Context(), episode)); len(got) != 2 || len(d.authorizations(skipDBPath)) != 3 {
		t.Errorf("an hour later: %+v, asked %d times", got, len(d.authorizations(skipDBPath)))
	}
	// A failure later keeps what it found before.
	d.reply(skipDBPath, http.StatusServiceUnavailable, `{"error":"down"}`)
	c.advance(31 * 24 * time.Hour)
	if got := spans(s.Segments(t.Context(), episode)); len(got) != 2 || len(d.authorizations(skipDBPath)) != 4 {
		t.Errorf("after a failure: %+v, asked %d times", got, len(d.authorizations(skipDBPath)))
	}
}

// introSkips is PublicMetaDB's answer of one record, timed on a streaming
// release, giving an intro ending at seconds.
func introSkips(seconds int) string {
	return skipPage(`{"id":"r1","tmdb_id":1366,"media_type":"tv","source":"streaming","created":"2026-01-01T00:00:00Z",
		"intro_start_ms":0,"intro_end_ms":` + strconv.Itoa(seconds*1000) + `,"credits_start_ms":null,"credits_end_ms":null,
		"recap_start_ms":null,"recap_end_ms":null,"preview_start_ms":null,"preview_end_ms":null}`)
}

func TestTMDBsNumbersAreSetOnlyWhenTheyDiffer(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		season, number int
		ok             bool
		want           [2]int
	}{{1, 2, true, [2]int{0, 0}}, {2, 9, true, [2]int{2, 9}}, {0, 0, false, [2]int{0, -1}}} {
		title := episode
		title.SetTMDBNumbers(c.season, c.number, c.ok)
		if got := [2]int{title.TMDBSeason, title.TMDBEpisode}; got != c.want {
			t.Errorf("TMDB's S%dE%d %v: %v, want %v", c.season, c.number, c.ok, got, c.want)
		}
	}
	movie := Title{Item: accounts.ID{2}, TMDB: "515"}
	if movie.SetTMDBNumbers(0, 0, false); movie.TMDBEpisode != 0 {
		t.Errorf("a movie got TMDB's number %d", movie.TMDBEpisode)
	}
}

// PublicMetaDB is asked with TMDB's numbers, and its answer is kept with
// them: an episode asked again with other numbers, as once its series'
// numbering is known or changes, never gets the segments of the episode
// asked before, kept, kept from before the numbers were written, or kept
// while PublicMetaDB fails.
func TestPublicMetaDBAnswersNeverMixTwoEpisodes(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	s, c := service(t, d, PublicMetaDB)
	useKey(s, goodKey)
	asked := func(want ...string) {
		t.Helper()
		var got []string
		d.mu.Lock()
		for _, q := range d.asked[publicMetaDBPath] {
			got = append(got, q.Get("season")+"x"+q.Get("episode"))
		}
		d.mu.Unlock()
		if !slices.Equal(got, want) {
			t.Errorf("PublicMetaDB asked about %v, want %v", got, want)
		}
	}
	intro := func(seconds float64) []Segment { return []Segment{{Type: Intro, Start: 0, End: at(seconds)}} }
	check := func(title Title, want []Segment) {
		t.Helper()
		if got := spans(s.Segments(t.Context(), title)); !slices.Equal(got, want) {
			t.Errorf("TMDB's S%dE%d: got %+v, want %+v", title.TMDBSeason, title.TMDBEpisode, got, want)
		}
	}

	// TMDB numbers the episode as the addon does.
	d.reply(publicMetaDBPath, http.StatusOK, introSkips(12))
	check(episode, intro(12))
	asked("1x2")
	// TMDB numbers it S1E3: that episode's answer replaces the one kept,
	// which has not expired.
	renumbered := episode
	renumbered.SetTMDBNumbers(1, 3, true)
	d.reply(publicMetaDBPath, http.StatusOK, introSkips(13))
	check(renumbered, intro(13))
	check(renumbered, intro(13))
	asked("1x2", "1x3")
	// No episode of TMDB is surely it: PublicMetaDB's segments go, and it
	// is not asked.
	unplaced := episode
	unplaced.SetTMDBNumbers(0, 0, false)
	check(unplaced, nil)
	asked("1x2", "1x3")
	// Numbered as the addon does again, while PublicMetaDB fails: the
	// segments kept of S1E3 are not given for S1E2.
	d.reply(publicMetaDBPath, http.StatusInternalServerError, `{"error":"down"}`)
	check(episode, nil)
	asked("1x2", "1x3", "1x2")
	c.advance(time.Hour)
	d.reply(publicMetaDBPath, http.StatusOK, introSkips(12))
	check(episode, intro(12))
	asked("1x2", "1x3", "1x2", "1x2")

	// Answers kept before the numbers asked with were written were asked
	// with the episode's own: they are given for those only.
	legacy := Title{Item: accounts.ID{9}, IMDb: "tt0910000", TMDB: "1366", Season: 1, Episode: 4, Runtime: time.Hour}
	if _, err := s.db.Exec(t.Context(), `INSERT INTO media_segments (item_id, answers) VALUES ($1, $2)`, legacy.Item,
		`{"publicmetadb":{"marks":[{"type":"Intro","start_ms":0,"end_ms":14000}],"expires":"`+
			c.now.Add(24*time.Hour).Format(time.RFC3339)+`"}}`); err != nil {
		t.Fatal(err)
	}
	check(legacy, intro(14))
	asked("1x2", "1x3", "1x2", "1x2")
	legacy.SetTMDBNumbers(2, 1, true)
	d.reply(publicMetaDBPath, http.StatusOK, introSkips(21))
	check(legacy, intro(21))
	asked("1x2", "1x3", "1x2", "1x2", "2x1")
}

// An episode no episode of TMDB is surely is not asked of PublicMetaDB;
// the other databases, which know it by its own numbers, still are.
func TestAnEpisodeTMDBLacksIsAskedOfTheOtherDatabases(t *testing.T) {
	t.Parallel()
	d := newDatabases(t)
	d.reply(theIntroDBPath, http.StatusOK, `{"intro":[{"start_ms":null,"end_ms":30500}]}`)
	d.reply(publicMetaDBPath, http.StatusOK, introSkips(12))
	s, _ := service(t, d, PublicMetaDB, TheIntroDB)
	useKey(s, goodKey)
	if !s.AsksPublicMetaDB() {
		t.Error("PublicMetaDB is not asked with a key")
	}
	unplaced := episode
	unplaced.SetTMDBNumbers(0, 0, false)
	if got, want := spans(s.Segments(t.Context(), unplaced)), []Segment{{Type: Intro, Start: 0, End: at(30.5)}}; !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if q := d.last(theIntroDBPath); q.Get("season") != "1" || q.Get("episode") != "2" || len(d.publicMetaDB()) != 0 {
		t.Errorf("TheIntroDB asked %v, PublicMetaDB %d times", q, len(d.publicMetaDB()))
	}
	useKey(s, "")
	if s.AsksPublicMetaDB() || (*Service)(nil).AsksPublicMetaDB() {
		t.Error("PublicMetaDB is asked without a key")
	}
}
