package library

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// describingShelf is Shelf, which describes its titles as a local folder
// does, from what their files tell: without a rating.
type describingShelf struct{ *shelfLocal }

func (l describingShelf) Meta(_ context.Context, _ accounts.ID, id string) (stremio.Meta, error) {
	for _, title := range l.titles {
		if title.ID == id {
			return title, nil
		}
	}
	return stremio.Meta{}, stremio.ErrNotFound
}

// A local folder's own description carries no rating: when the metadata
// addon that rates its titles fails, a child does not see them as
// unrated, but once that addon answers, by the rating it gives.
func TestAFolderTitleWaitsForItsRatingWhenTheAddonFails(t *testing.T) {
	t.Parallel()
	const stored = 20
	shelf := make([]stremio.Meta, 0, stored)
	rater := &fakeAddon{
		manifest: stremio.Manifest{ID: "rater", Name: "Rater", Version: "1", Types: []string{"movie"}, IDPrefixes: []string{"tt8"},
			Resources: []stremio.Resource{{Name: "meta"}}},
		metas:     map[string]stremio.Meta{},
		metaFails: true,
	}
	for i := range stored {
		meta := stremio.Meta{ID: fmt.Sprintf("tt8%06d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)}
		shelf = append(shelf, meta)
		meta.Extras = &stremio.Extras{Certification: "R"}
		rater.metas["movie/"+meta.ID] = meta
	}
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Ridge", 0, "1")}, shelf, nil)
	e.service.UseLocal(describingShelf{e.shelf})
	e.install(addons.Shared(), rater)
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	folder := e.library(child, "Shelf")
	shown := func() int {
		page, err := e.service.Children(t.Context(), child, folder.ID, 0, 100, "")
		if err != nil {
			t.Fatal(err)
		}
		return page.Total
	}
	if total := shown(); total != 0 {
		t.Errorf("the addon failing: %d of the %d titles it rates R shown", total, stored)
	}
	rater.mu.Lock()
	rater.metaFails = false
	for key, meta := range rater.metas {
		meta.Extras = &stremio.Extras{Certification: "PG"}
		rater.metas[key] = meta
	}
	rater.mu.Unlock()
	if total := shown(); total != stored {
		t.Errorf("the addon rating them PG: %d of the %d titles shown", total, stored)
	}
}

// An addon that answers a page that is not a description, as a proxy
// does while the addon is down, has not said it has none of a title: a
// local folder's title it may describe waits for its rating.
func TestAFolderTitleWaitsForItsRatingWhenTheAddonAnswersAPage(t *testing.T) {
	t.Parallel()
	const stored = 20
	shelf := make([]stremio.Meta, 0, stored)
	for i := range stored {
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("tt8%06d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)})
	}
	rater := &fakeAddon{
		manifest: stremio.Manifest{ID: "rater", Name: "Rater", Version: "1", Types: []string{"movie"}, IDPrefixes: []string{"tt8"},
			Resources: []stremio.Resource{{Name: "meta"}}},
		metas: map[string]stremio.Meta{},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/meta/") {
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html><body>Down for maintenance</body></html>")
			return
		}
		rater.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Ridge", 0, "1")}, shelf, nil)
	e.service.UseLocal(describingShelf{e.shelf})
	if _, err := e.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false); err != nil {
		t.Fatal(err)
	}
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	page, err := e.service.Children(t.Context(), child, e.library(child, "Shelf").ID, 0, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 {
		t.Errorf("%d of the %d titles shown while the addon answers a page", page.Total, stored)
	}
}

// A local folder's title that every addon that may describe it has no
// description of counts as unrated: a child whose control lets unrated
// titles through sees it.
func TestAFolderTitleNoAddonDescribesCountsAsUnrated(t *testing.T) {
	t.Parallel()
	const stored = 20
	shelf := make([]stremio.Meta, 0, stored)
	for i := range stored {
		shelf = append(shelf, stremio.Meta{ID: fmt.Sprintf("tt8%06d", i), Type: "movie", Name: fmt.Sprintf("Shelf %03d", i)})
	}
	rater := &fakeAddon{
		manifest: stremio.Manifest{ID: "rater", Name: "Rater", Version: "1", Types: []string{"movie"}, IDPrefixes: []string{"tt8"},
			Resources: []stremio.Resource{{Name: "meta"}}},
		metas: map[string]stremio.Meta{},
	}
	e := newScopeEnv(t, []map[string]any{xtreamMovie(1, "Ridge", 0, "1")}, shelf, nil)
	e.service.UseLocal(describingShelf{e.shelf})
	e.install(addons.Shared(), rater)
	e.service.SetRatingWaitEnd(everyLookup)
	child := e.restrict("child", accounts.ParentalControl{MaxRating: new(13)})
	page, err := e.service.Children(t.Context(), child, e.library(child, "Shelf").ID, 0, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != stored {
		t.Errorf("%d of the %d titles no addon describes", page.Total, stored)
	}
}
