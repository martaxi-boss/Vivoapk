package admin

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
)

// LibraryRefreshes reads the descriptions of the server's libraries again,
// paced (see library.Service.RefreshLibrary).
type LibraryRefreshes interface {
	RefreshLibrary(ctx context.Context, id accounts.ID) (library.DescriptionRun, error)
	StopLibraryRefresh(id accounts.ID) bool
	LibraryRefreshes() map[accounts.ID]library.DescriptionRun
}

// ShownTitles gives what users did with the titles of the libraries that
// switch between home videos and movies and shows to the items they
// become (see library.Service.FollowTitles), and decides how the libraries
// of other videos for which none chose show their titles (see
// library.Service.DecideShowAs).
type ShownTitles interface {
	FollowTitles(ctx context.Context, before, after []addons.Library) error
	DecideShowAs(ctx context.Context, scope addons.Scope) error
}

// descriptionRunJSON is how a run describing titles in the background
// stands, the refresh of a library's descriptions or the description of
// an IPTV source's titles (see library.DescriptionRun): State is
// "queued", "running", "done", "stopped" or "failed"; Titles counts the
// titles it describes, Done those described, NotFound those no addon has
// a description of (0 for a library refresh, which counts them failed),
// Failed those no addon described; StartedAt and EndedAt are null until
// it starts and ends.
type descriptionRunJSON struct {
	State     string     `json:"state"`
	Titles    int        `json:"titles"`
	Done      int        `json:"done"`
	NotFound  int        `json:"notFound"`
	Failed    int        `json:"failed"`
	StartedAt *time.Time `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt"`
}

func newDescriptionRunJSON(r library.DescriptionRun) *descriptionRunJSON {
	result := &descriptionRunJSON{State: r.State, Titles: r.Titles, Done: r.Done, NotFound: r.NotFound, Failed: r.Failed}
	if !r.Started.IsZero() {
		result.StartedAt = new(r.Started)
	}
	if !r.Ended.IsZero() {
		result.EndedAt = new(r.Ended)
	}
	return result
}

// refreshedLibrary finds the server's enabled library a request names by
// its addon and catalog, answering an error when there is none.
func (h *handler) refreshedLibrary(w http.ResponseWriter, r *http.Request) (accounts.ID, bool) {
	if h.LibraryRefreshes == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return accounts.ID{}, false
	}
	var body struct {
		AddonID     string `json:"addonId"`
		CatalogType string `json:"catalogType"`
		CatalogID   string `json:"catalogId"`
	}
	if !decode(w, r, &body) {
		return accounts.ID{}, false
	}
	addonID, err := accounts.ParseID(body.AddonID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_library")
		return accounts.ID{}, false
	}
	catalogs, err := h.Addons.Libraries(r.Context(), addons.Shared())
	if err != nil {
		h.internalError(w, r, err)
		return accounts.ID{}, false
	}
	index := slices.IndexFunc(catalogs, func(l addons.Library) bool {
		return l.Enabled && l.AddonID == addonID && l.Catalog.Type == body.CatalogType && l.Catalog.ID == body.CatalogID
	})
	if index < 0 {
		writeError(w, http.StatusBadRequest, "invalid_library")
		return accounts.ID{}, false
	}
	return library.LibraryID(catalogs[index]), true
}

// refreshLibrary has the descriptions of one of the server's libraries read
// again in the background, and answers how its refresh stands.
func (h *handler) refreshLibrary(w http.ResponseWriter, r *http.Request) {
	id, ok := h.refreshedLibrary(w, r)
	if !ok {
		return
	}
	state, err := h.LibraryRefreshes.RefreshLibrary(r.Context(), id)
	switch {
	case errors.Is(err, library.ErrNotRefreshable):
		writeError(w, http.StatusBadRequest, "library_not_refreshable")
	case errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusBadRequest, "invalid_library")
	case err != nil:
		h.internalError(w, r, err)
	default:
		writeJSON(w, http.StatusAccepted, newDescriptionRunJSON(state))
	}
}

// stopLibraryRefresh stops the refresh of one of the server's libraries,
// running or waiting.
func (h *handler) stopLibraryRefresh(w http.ResponseWriter, r *http.Request) {
	id, ok := h.refreshedLibrary(w, r)
	if !ok {
		return
	}
	if !h.LibraryRefreshes.StopLibraryRefresh(id) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
