package admin

import (
	"context"
	"errors"
	"net/http"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
)

// TitleDescriptions describes the titles of IPTV sources with the
// metadata addons in the background, paced (see
// library.Service.DescribeTitles).
type TitleDescriptions interface {
	DescribeTitles(ctx context.Context, source accounts.ID) (library.DescriptionRun, error)
	StopDescribingTitles(ctx context.Context, source accounts.ID) (bool, error)
	TitleDescriptions() map[accounts.ID]library.DescriptionRun
}

// descriptionsJSON is how describing an Xtream account's movies and
// series with the metadata addons stands (see iptv.DescriptionCounts): a
// group of titles counts once. Titles counts those whose list gives a
// TMDB or IMDb id, Described, NotFound and Failed how they went, NoID
// those whose list gives none, Waiting those to describe now; Pace is the
// seconds between two titles described; Run is the last description of
// the source since the server started, null for none.
type descriptionsJSON struct {
	Titles    int                 `json:"titles"`
	Described int                 `json:"described"`
	NotFound  int                 `json:"notFound"`
	Failed    int                 `json:"failed"`
	NoID      int                 `json:"noId"`
	Waiting   int                 `json:"waiting"`
	Pace      int                 `json:"pace"`
	Run       *descriptionRunJSON `json:"run"`
}

// titleDescriptions answers how describing the titles of an IPTV source
// of the scope stands, which its page shows: members see their own
// sources'. The counts of a source being described are reused for a few
// seconds (see iptv.Service.DescribedLately), as its page follows it.
func (h *handler) titleDescriptions(w http.ResponseWriter, r *http.Request) {
	source, ok := h.describedSource(w, r, false)
	if !ok {
		return
	}
	var run *descriptionRunJSON
	if state, ok := h.TitleDescriptions.TitleDescriptions()[source]; ok {
		run = newDescriptionRunJSON(state)
	}
	count := h.IPTV.Described
	if run != nil && (run.State == library.RefreshQueued || run.State == library.RefreshRunning) {
		count = h.IPTV.DescribedLately
	}
	c, err := count(r.Context(), source)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, descriptionsJSON{Titles: c.Titles, Described: c.Described, NotFound: c.NotFound, Failed: c.Failed, NoID: c.NoID,
		Waiting: c.Waiting, Pace: int(library.LibraryRefreshPace.Seconds()), Run: run})
}

// describeTitles has the titles of an IPTV source of the scope described
// with the metadata addons in the background, and answers how the run
// stands. Administrators only.
func (h *handler) describeTitles(w http.ResponseWriter, r *http.Request) {
	source, ok := h.describedSource(w, r, true)
	if !ok {
		return
	}
	run, err := h.TitleDescriptions.DescribeTitles(r.Context(), source)
	switch {
	case errors.Is(err, library.ErrNotDescribed):
		writeError(w, http.StatusBadRequest, "titles_not_described")
	case errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case err != nil:
		h.internalError(w, r, err)
	default:
		writeJSON(w, http.StatusAccepted, newDescriptionRunJSON(run))
	}
}

// stopDescribingTitles stops the description of an IPTV source's titles,
// running or waiting. Administrators only.
func (h *handler) stopDescribingTitles(w http.ResponseWriter, r *http.Request) {
	source, ok := h.describedSource(w, r, true)
	if !ok {
		return
	}
	stopped, err := h.TitleDescriptions.StopDescribingTitles(r.Context(), source)
	switch {
	case err != nil:
		h.internalError(w, r, err)
	case !stopped:
		writeError(w, http.StatusNotFound, "not_found")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// describedSource finds the IPTV source of the scope a request names,
// answering an error when there is none; write tells a request that
// changes something.
func (h *handler) describedSource(w http.ResponseWriter, r *http.Request, write bool) (accounts.ID, bool) {
	scope, source, ok := h.lineupTarget(w, r, write)
	if !ok {
		return accounts.ID{}, false
	}
	if h.TitleDescriptions == nil || h.IPTV == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return accounts.ID{}, false
	}
	addon, err := h.Addons.InScope(r.Context(), scope, source)
	if err == nil && !addon.IPTV() {
		err = addons.ErrNotFound
	}
	if h.answerFailure(w, r, err) {
		return accounts.ID{}, false
	}
	return source, true
}

// describeAfterDownloadRefused answers 403 and reports true when options
// turn on the description of titles after each download for a caller who
// is no administrator: only administrators run descriptions.
func describeAfterDownloadRefused(w http.ResponseWriter, r *http.Request, options *iptv.OptionsPatch) bool {
	if sessionFrom(r.Context()).User.IsAdministrator || options == nil || options.DescribeAfterDownload == nil || !*options.DescribeAfterDownload {
		return false
	}
	writeError(w, http.StatusForbidden, "forbidden")
	return true
}
