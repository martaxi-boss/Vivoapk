package admin

import (
	"net/http"

	"github.com/moodiness/polyfin/internal/accounts"
)

// onNowJSON is the caller's choice for On Now (see
// accounts.User.OnNowFavoritesOnly), and whether they have Live TV, which
// My account shows it for.
type onNowJSON struct {
	FavoritesOnly bool `json:"favoritesOnly"`
	Available     bool `json:"available"`
}

func newOnNowJSON(user accounts.User) onNowJSON {
	return onNowJSON{FavoritesOnly: user.OnNowFavoritesOnly, Available: user.LiveTv}
}

// ownOnNow answers the caller's choice for On Now.
func (h *handler) ownOnNow(w http.ResponseWriter, r *http.Request) {
	user, err := h.Accounts.User(r.Context(), sessionFrom(r.Context()).User.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newOnNowJSON(user))
}

// setOwnOnNow turns on or off whether On Now lists only the caller's
// favorite channels.
func (h *handler) setOwnOnNow(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FavoritesOnly *bool `json:"favoritesOnly"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.FavoritesOnly == nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	session := sessionFrom(r.Context())
	user, err := h.Accounts.UpdateUser(r.Context(), session.User.ID, accounts.UserChanges{OnNowFavoritesOnly: body.FavoritesOnly}, session.TokenHash)
	if accountError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newOnNowJSON(user))
}
