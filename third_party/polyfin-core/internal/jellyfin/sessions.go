package jellyfin

import (
	"cmp"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/quickconnect"
	"github.com/moodiness/polyfin/internal/throttle"
)

const quickConnectDisabled = "Quick connect is disabled"

// polyfinName is what an app's name holds, folded (see foldAppName), when it
// names Polyfin: the browser script names itself Polyfin Companion
// (web/companion/src/api.ts).
const polyfinName = "polyfin"

// foldAppName keeps the letters and digits of an app's name, in NFKC and
// case folded, so that names that read alike fold alike: spaces of any
// kind, format characters such as a zero-width space, punctuation and
// full-width letters make no difference.
func foldAppName(name string) string {
	var b strings.Builder
	for _, r := range norm.NFKC.String(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return cases.Fold().String(b.String())
}

// webPage is the web page a request came from, as its Origin header names
// it: a site's origin, such as https://www.imdb.com, or "null" for a page
// that hides it, as a sandboxed frame does. It is empty for a request
// without Origin, as apps send them and as the userscript managers send
// the browser script's, for a browser extension's origin, and for
// Polyfin's own pages (see ownHost).
func (h *Handler) webPage(r *http.Request) string {
	origin := r.Header.Get("Origin")
	if origin == "null" {
		return origin
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Host == "" ||
		ownHost(r, parsed.Host, h.Accounts.Settings().PublicAddress) {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

// ownHost reports whether host, an origin's, is where Polyfin's own pages
// are served: the Host the request reached, or the public address's,
// neither of which a page can set. X-Forwarded-Host does not count, even
// from a known proxy: a page's own request may carry it, and a proxy that
// does not set it passes the page's on. Behind a proxy that rewrites Host,
// the public address names Polyfin's pages (see docs/reverse-proxy.md).
func ownHost(r *http.Request, host, publicAddress string) bool {
	if strings.EqualFold(host, r.Host) {
		return true
	}
	public, err := url.Parse(publicAddress)
	return publicAddress != "" && err == nil && public.Host != "" && strings.EqualFold(host, public.Host)
}

func newQuickConnectResult(request quickconnect.Request) QuickConnectResult {
	return QuickConnectResult{
		Authenticated: request.State == quickconnect.Approved,
		Secret:        request.Secret,
		Code:          request.Code,
		DeviceId:      request.DeviceID,
		DeviceName:    request.DeviceName,
		AppName:       request.AppName,
		AppVersion:    request.AppVersion,
		DateAdded:     Time(request.CreatedAt),
	}
}

func (h *Handler) quickConnectEnabled(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.Accounts.Settings().QuickConnectEnabled)
}

func (h *Handler) quickConnectInitiate(w http.ResponseWriter, r *http.Request) {
	if !h.Accounts.Settings().QuickConnectEnabled {
		writeJSON(w, http.StatusUnauthorized, quickConnectDisabled)
		return
	}
	c := readCredentials(r, h.Accounts.Settings().LegacyAuthorization)
	if !c.complete() {
		processingError(w, http.StatusBadRequest)
		return
	}
	site := h.webPage(r)
	// The browser script asks through its userscript manager, never from a
	// web page: a page that names it, or any Polyfin app, poses as it, so
	// that the user approves the page's own sign-in for the script's. The
	// name is folded, as one that reads the same, with a zero-width space
	// or a no-break space, would show the same on the approval page.
	if site != "" && strings.Contains(foldAppName(c.Client), polyfinName) {
		processingError(w, http.StatusForbidden)
		return
	}
	// The request keeps where it was asked from, which the approver is
	// shown, and which bounds the requests one client holds.
	from := quickconnect.Origin{Address: forwarded.Client(r), Local: forwarded.InLocalNetwork(r), Site: site}
	request, err := h.QuickConnect.Initiate(from, c.DeviceID, c.Device, c.Client, c.Version)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newQuickConnectResult(request))
}

// quickConnectConnect answers an app's poll of its request. One that waits
// for its approval is no refusal; an unknown secret, or a poll while Quick
// Connect is off, is, and is logged (see quickConnectRefusals).
func (h *Handler) quickConnectConnect(w http.ResponseWriter, r *http.Request) {
	if !h.Accounts.Settings().QuickConnectEnabled {
		h.quickConnectRefusals.poll(r, refusedOff)
		writeJSON(w, http.StatusUnauthorized, quickConnectDisabled)
		return
	}
	request, err := h.QuickConnect.BySecret(query(r, "secret"))
	if err != nil {
		h.quickConnectRefusals.poll(r, quickconnect.RefusedExpired)
		writeJSON(w, http.StatusNotFound, "Unknown secret")
		return
	}
	writeJSON(w, http.StatusOK, newQuickConnectResult(request))
}

// quickConnectAttempt counts a code before it is looked up, toward the
// attempts of the user who gives it and of their client's address, as a
// password is counted (see reserve), or answers 429 when one of them
// exhausted its failed attempts, and then returns nil. An unknown code is
// a failed attempt; a known one is taken back.
func (h *Handler) quickConnectAttempt(w http.ResponseWriter, r *http.Request, user accounts.ID) *throttle.Attempt {
	attempt, wait := h.SignIns.Reserve(forwarded.Client(r), quickconnect.AttemptKey(user))
	if attempt == nil {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		processingError(w, http.StatusTooManyRequests)
	}
	return attempt
}

// quickConnectAuthorize approves a code for the caller or, for an
// administrator, for the user named by userId. A code is approved once, as
// Jellyfin refuses a request already authorized
// (Emby.Server.Implementations/QuickConnect/QuickConnectManager.cs,
// AuthorizeRequest, lines 146-149 at v12.4). Codes that no request waits
// with count toward the caller's attempts (see quickConnectAttempt): past
// them the answer is 429, and the requests waiting stay as they are. Each
// is logged with why, never with the code, as the admin app's are: the
// attempts bound how many.
func (h *Handler) quickConnectAuthorize(w http.ResponseWriter, r *http.Request) {
	if !h.Accounts.Settings().QuickConnectEnabled {
		writeJSON(w, http.StatusUnauthorized, quickConnectDisabled)
		return
	}
	caller := callerFrom(r.Context())
	user := caller.User.ID
	if raw := query(r, "userId"); raw != "" {
		id, err := accounts.ParseID(raw)
		if err != nil {
			processingError(w, http.StatusBadRequest)
			return
		}
		if id != user && !caller.User.IsAdministrator {
			processingError(w, http.StatusForbidden)
			return
		}
		user = id
	}
	attempt := h.quickConnectAttempt(w, r, caller.User.ID)
	if attempt == nil {
		return
	}
	defer attempt.Cancel()
	code := query(r, "code")
	if err := h.QuickConnect.Authorize(code, user); err != nil {
		attempt.Fail()
		request, err := h.QuickConnect.ByCode(code)
		h.Logger.Info("A Quick Connect code was refused", "reason", quickconnect.Refusal(request, err), "user", caller.User.Name,
			"address", forwarded.Client(r))
		processingError(w, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, true)
}

// authenticateWithQuickConnect signs in the app holding an approved
// request's secret, under the device ID it signs in with. Like Jellyfin,
// which looks the approval up by its secret alone
// (Emby.Server.Implementations/QuickConnect/QuickConnectManager.cs,
// GetAuthorizedRequest, lines 173-184 at v12.4), it does not ask for the
// device ID that started the request: the secret is the credential, and an
// app may start under one device ID and sign in under another (Jellyfin
// for Android TV 0.20.1 does). The first device to sign in keeps the
// request: the secret of a Jellyfin app's request stays valid until the
// request expires, for that device ID only, so an app retrying after a
// network error is not refused; that of one of Silo's apps signs in once
// (see quickconnect.Store.Redeem). And no device signs in once the
// approver's account was signed out everywhere (see
// quickconnect.Store.Withdraw). Each refusal is logged with its reason
// (see quickConnectRefusals).
func (h *Handler) authenticateWithQuickConnect(w http.ResponseWriter, r *http.Request) {
	c := readCredentials(r, h.Accounts.Settings().LegacyAuthorization)
	var body struct{ Secret string }
	if !c.complete() || decode(r, &body) != nil {
		processingError(w, http.StatusBadRequest)
		return
	}
	if !h.Accounts.Settings().QuickConnectEnabled {
		h.quickConnectRefusals.signIn(r, c, refusedOff, "")
		writeJSON(w, http.StatusUnauthorized, quickConnectDisabled)
		return
	}
	request, err := h.QuickConnect.BySecret(body.Secret)
	if reason := signInRefusal(request, err, c.DeviceID); reason != "" {
		h.quickConnectRefusals.signIn(r, c, reason, "")
		processingError(w, http.StatusNotFound)
		return
	}
	user, err := h.Accounts.User(r.Context(), *request.User)
	if errors.Is(err, accounts.ErrNotFound) {
		h.quickConnectRefusals.signIn(r, c, refusedRemoved, "")
		processingError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if user.Refused(h.now()) {
		h.quickConnectRefusals.signIn(r, c, refusedAccount, user.Name)
		processingError(w, http.StatusForbidden)
		return
	}
	// The approval came from where the approver may connect (see
	// authorized); the app signing in must be too.
	if h.signInRefusedRemote(w, r, user) {
		h.quickConnectRefusals.signIn(r, c, refusedNetwork, user.Name)
		return
	}
	// Redeemed last, so that a refused account leaves it as it was; it
	// decides between devices that race with one secret, and the request
	// is read again to tell why one lost.
	if _, err := h.QuickConnect.Redeem(body.Secret, c.DeviceID); err != nil {
		request, err := h.QuickConnect.BySecret(body.Secret)
		h.quickConnectRefusals.signIn(r, c, cmp.Or(signInRefusal(request, err, c.DeviceID), refusedDevice), user.Name)
		processingError(w, http.StatusNotFound)
		return
	}
	h.signIn(w, r, user, c)
}

// logout signs the caller's device out, which ends its session (see
// signedOut).
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.Accounts.SignOutDevice(r.Context(), callerFrom(r.Context()).Token); err != nil {
		h.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// signedOut ends the sessions of devices signed out, however they were, as
// Jellyfin does: their sockets close, and they leave their SyncPlay group.
// Their last PlaybackInfo profile is forgotten, in memory: the database
// forgets it with the device.
func (h *Handler) signedOut(out accounts.SignOut) {
	for _, device := range out.Devices {
		if h.SubscriptionUser!=nil{
			h.subscriptionMedia.revoke(device.ID)
			h.stopSubscriptionPlayback(device)
		}
		h.sockets.close(device.ID)
		h.syncPlay.sessionLeft(device.ID)
		h.plays.Delete(device.ID)
	}
}

// capabilities records the capabilities an app reports in query parameters.
func (h *Handler) capabilities(w http.ResponseWriter, r *http.Request) {
	capabilities := accounts.Capabilities{
		PlayableMediaTypes:           listQuery(r, "playableMediaTypes"),
		SupportedCommands:            listQuery(r, "supportedCommands"),
		SupportsPersistentIdentifier: true,
	}
	if value, set := boolQuery(r, "supportsMediaControl"); set {
		capabilities.SupportsMediaControl = value
	}
	if value, set := boolQuery(r, "supportsPersistentIdentifier"); set {
		capabilities.SupportsPersistentIdentifier = value
	}
	h.saveCapabilities(w, r, capabilities)
}

// fullCapabilities records the capabilities an app reports in a JSON body,
// and the device profile it may carry, as Jellyfin's ClientCapabilitiesDto
// does (see rememberCapabilities). Capabilities past their bounds are
// refused before the profile is kept (see saveCapabilities).
func (h *Handler) fullCapabilities(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ClientCapabilities
		DeviceProfile *playback.DeviceProfile
	}
	if err := decode(r, &body); err != nil {
		processingError(w, http.StatusBadRequest)
		return
	}
	capabilities := accounts.Capabilities{
		PlayableMediaTypes:           body.PlayableMediaTypes,
		SupportedCommands:            body.SupportedCommands,
		SupportsMediaControl:         body.SupportsMediaControl,
		SupportsPersistentIdentifier: body.SupportsPersistentIdentifier,
	}
	if !capabilities.Bounded() {
		processingError(w, http.StatusBadRequest)
		return
	}
	h.rememberCapabilities(r.Context(), body.DeviceProfile)
	h.saveCapabilities(w, r, capabilities)
}

// saveCapabilities records the capabilities of the caller's device. Lists
// longer than Jellyfin's media types and commands make, or with a longer
// entry (see accounts.Capabilities.Bounded), are a bad request, as a body
// Jellyfin cannot read is, and the device keeps the capabilities it had.
func (h *Handler) saveCapabilities(w http.ResponseWriter, r *http.Request, capabilities accounts.Capabilities) {
	err := h.Accounts.SetCapabilities(r.Context(), callerFrom(r.Context()).Device.ID, capabilities)
	if errors.Is(err, accounts.ErrInvalidCapabilities) {
		processingError(w, http.StatusBadRequest)
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// An app that takes messages now shows the suggestions told while none
	// of the user's did.
	if h.Suggestions != nil && capabilities.SupportsMediaControl {
		h.Suggestions.Connected(callerFrom(r.Context()).User.ID)
	}
	w.WriteHeader(http.StatusNoContent)
}

// listQuery reads an array parameter sent repeated or comma-separated, as
// ASP.NET accepts both.
func listQuery(r *http.Request, name string) []string {
	values := []string{}
	for key, raw := range r.URL.Query() {
		if !strings.EqualFold(key, name) {
			continue
		}
		for _, value := range raw {
			for item := range strings.SplitSeq(value, ",") {
				if item = strings.TrimSpace(item); item != "" {
					values = append(values, item)
				}
			}
		}
	}
	return values
}
