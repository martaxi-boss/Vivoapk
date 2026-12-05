package jellyfin

import (
	"net/http"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/playback"
)

// grantLife is how long a grant stands after it was signed. The play
// session of a PlaybackInfo and the grant of a media source's Path are
// given for a play that starts now, and apps ask again for the next one:
// two days let a movie paused one evening go on the next, and the
// downloads an app queued be fetched, while an address read later, in a
// player's history or a proxy's log, opens nothing.
const grantLife = 48 * time.Hour

// grantIdle is how long a grant past its life still stands after the last
// request it was accepted for: a play that goes on past two days, as a
// channel left on, is not cut while its app keeps asking, and is over
// once the app asked nothing for an hour. Only a grant that names a
// device goes on so: its device's sign-out ends it.
const grantIdle = time.Hour

// grant signs a grant as of the handler's clock, which granted reads its
// age on. Every grant the handler gives out is signed here: one signed
// without a time is refused.
func (h *Handler) grant(grant playback.Grant) string {
	grant.Signed = h.now()
	return h.Playback.Signer().Sign(grant)
}

// filesGrant signs the grant a relayed playlist names its files with (see
// liveLink), in a request streamAccess accepted with the grant accepted.
// The files are the same play's: their grant names the device the request
// was accepted for, its grant's or its token's, and ends with that
// device's sign-in, or the API key it was accepted for, and ends with
// that key. A request opened by a grant that names no device gives its
// files that grant's own time rather than the clock's: no sign-out ends
// such grants, so none renews another, and whatever they name is over two
// days after the first was signed.
func (h *Handler) filesGrant(accepted playback.Grant, user accounts.User, version library.Version) string {
	files := playback.Grant{Version: version.ID, User: user.ID, Device: accepted.Device, Key: accepted.Key, Relay: true, Signed: h.now()}
	if files.Device == (accounts.ID{}) && !accepted.Signed.IsZero() {
		files.Signed = accepted.Signed
	}
	return h.Playback.Signer().Sign(files)
}

// filesGrantForRequest preserves a commercial play's authenticated grant
// across reloads of its root HLS playlist. Never reuse a grant for another
// version, account or device. A token-only client gets a bounded, short-lived
// reuse of the same scoped child grant rather than a new URI at every reload.
func (h *Handler) filesGrantForRequest(r *http.Request, accepted playback.Grant, user accounts.User, version library.Version) string {
	if h.SubscriptionUser == nil || accepted.Device == (accounts.ID{}) || accepted.Key != (accounts.ID{}) {
		return h.filesGrant(accepted, user, version)
	}
	signer := h.Playback.Signer()
	if !accepted.Signed.IsZero() {
		for _, name := range []string{grantParameter, "playSessionId"} {
			token := query(r, name)
			g, err := signer.Verify(token)
			if err == nil && g.Version == version.ID && g.User == user.ID && g.Device == accepted.Device &&
				g.Key == accepted.Key && g.Signed.Equal(accepted.Signed) && g.Version == accepted.Version {
				// streamAccess already accepted this signed grant. liveFile
				// always relays and independently rechecks it on every request.
				return token
			}
		}
		// If no exact accepted token can be recovered, retain the native
		// child-grant path rather than trusting another request parameter.
		return h.filesGrant(accepted, user, version)
	}
	return signer.StableFileGrant(playback.Grant{Version: version.ID, User: user.ID, Device: accepted.Device,
		Relay: true, Signed: h.now()})
}

// granted reads the grant a media request carries as token, and the user
// it stands for. Every media route that takes a grant asks here, so that
// all refuse the same ones. A grant stands when Polyfin signed it, within
// its life, while the device it was given to is signed in, while the API
// key it was given to the caller of is not revoked, and while its user is
// enabled, within their allowed hours and network. Past its life, one
// that names a device stands while it is in use (see grantIdle); one that
// names none, as an API key's caller is given, is over, since nothing
// else would end it. A grant that carries no time, as those signed before
// grants carried one, stands no more: its app asks PlaybackInfo, or the
// item, again. A grant for no user stands for the server, and only when
// it names its API key, given to a key's caller that named no user (see
// keyedGrant). A grant naming a key is relayed, whatever it was signed
// with: the request may carry the key beside it, which a player sent on
// to the source could pass to its host (see streamAccess), and the grant
// itself plays while the key stands.
func (h *Handler) granted(r *http.Request, token string) (accounts.User, playback.Grant, bool) {
	grant, err := h.Playback.Signer().Verify(token)
	if err != nil || grant.Signed.IsZero() {
		return accounts.User{}, playback.Grant{}, false
	}
	// A grant signed further ahead of the clock than grants live comes
	// from a clock that was set wrong: it would stand until then.
	named := grant.Device != (accounts.ID{})
	age := h.now().Sub(grant.Signed)
	if age.Abs() > grantLife {
		if _, used := h.grantUses.Get(token); !named || !used {
			return accounts.User{}, playback.Grant{}, false
		}
	}
	// Signing a device out, removing it, or changing the password of its
	// account ends the grants given to it, as it ends its token. The
	// user's other devices play on.
	if named {
		if signedIn, err := h.Accounts.SignedIn(r.Context(), grant.Device); err != nil || !signedIn {
			return accounts.User{}, playback.Grant{}, false
		}
	}
	if grant.Key != (accounts.ID{}) {
		if found, err := h.Accounts.APIKeyExists(r.Context(), grant.Key); err != nil || !found {
			return accounts.User{}, playback.Grant{}, false
		}
		grant.Relay = true
	}
	user := keyUser
	if grant.User != (accounts.ID{}) {
		user, err = h.Accounts.User(r.Context(), grant.User)
		if err != nil || user.Refused(h.now()) || h.outsideHours(user) || remoteRefused(r, user) {
			return accounts.User{}, playback.Grant{}, false
		}
	} else if grant.Key == (accounts.ID{}) {
		return accounts.User{}, playback.Grant{}, false
	}
	if h.SubscriptionUser!=nil && (grant.Key!=(accounts.ID{}) || !h.bindSubscriptionMedia(r,user,grant.Device)){
		return accounts.User{},playback.Grant{},false
	}
	// Only the grants about to end, or past their life, need their uses
	// remembered, and only those a sign-out can end.
	if named && age > grantLife-grantIdle {
		h.grantUses.Put(token, struct{}{})
	}
	return user, grant, true
}
