package jellyfin

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/forwarded"
)

// credentials are what a request carries in its Authorization header (or
// legacy equivalents): the calling app and, once signed in, its token.
type credentials struct {
	Client   string
	Device   string
	DeviceID string
	Version  string
	Token    string
}

// complete reports whether the app identified itself fully, which Jellyfin
// requires before signing a device in.
func (c credentials) complete() bool {
	return c.Client != "" && c.Device != "" && c.DeviceID != "" && c.Version != ""
}

// readCredentials extracts credentials the way Jellyfin 12.2 does. The
// official forms are the "MediaBrowser" Authorization scheme and the ApiKey
// query parameter. Legacy forms (the "Emby" scheme, X-Emby-Authorization,
// X-Emby-Token, X-MediaBrowser-Token and api_key) count only when legacy is
// true. A token in the query string counts only on the routes marked
// tokensInQuery.
func readCredentials(r *http.Request, legacy bool) credentials {
	var c credentials
	header := r.Header.Get("Authorization")
	scheme, params, _ := strings.Cut(strings.TrimSpace(header), " ")
	switch {
	case strings.EqualFold(scheme, "MediaBrowser"), legacy && strings.EqualFold(scheme, "Emby"):
		c = parseParameters(params)
	case legacy && r.Header.Get("X-Emby-Authorization") != "":
		scheme, params, _ = strings.Cut(strings.TrimSpace(r.Header.Get("X-Emby-Authorization")), " ")
		if strings.EqualFold(scheme, "MediaBrowser") || strings.EqualFold(scheme, "Emby") {
			c = parseParameters(params)
		}
	}
	inQuery := tokenInQuery(r)
	if c.Token == "" && inQuery {
		c.Token = query(r, "ApiKey")
	}
	if c.Token == "" && legacy {
		c.Token = cmp.Or(r.Header.Get("X-Emby-Token"), r.Header.Get("X-MediaBrowser-Token"))
	}
	// api_key counts where ApiKey does, legacy authorization or not: the
	// routes that take a token in the address are those apps load without
	// their headers, and Odin opens its WebSocket with api_key.
	if c.Token == "" && inQuery {
		c.Token = query(r, "api_key")
	}
	return c
}

type tokenInQueryKey struct{}

// tokensInQuery marks the routes that read a token from the query string,
// ApiKey, and api_key as readCredentials and mediaToken take it: those
// apps fetch without their headers, at addresses they build themselves.
// They are the media routes, with their subtitles, fonts and scrubbing
// thumbnails, the images, the downloads, the WebSocket, and the play stop
// Moonfin's web app reports as its page closes. Elsewhere a token in the
// address counts for nothing, and the request is answered as one without
// a token: an address seen in a log, a browser's history or a Referer
// opens no account, session, setting or administration route.
func tokensInQuery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenInQueryKey{}, true)))
	})
}

// tokenInQuery reports whether r's route reads a token from the query
// string (see tokensInQuery).
func tokenInQuery(r *http.Request) bool {
	accepted, _ := r.Context().Value(tokenInQueryKey{}).(bool)
	return accepted
}

// parseParameters reads comma-separated key=value pairs whose keys match
// without regard to case and whose values may be quoted. Values are
// form-decoded, as apps escape spaces and punctuation in device names.
// What names the app or its device past the bound a sign-in keeps (see
// accounts.DeviceInfo.Bounded) reads as not sent: a sign-in is then
// refused as one that does not name its device, and a signed-in request,
// served for the device its token signed in, carries it no further.
func parseParameters(input string) credentials {
	var c credentials
	for input != "" {
		input = strings.TrimLeft(input, " ,")
		key, rest, found := strings.Cut(input, "=")
		if !found {
			break
		}
		key = strings.TrimSpace(key)
		rest = strings.TrimLeft(rest, " ")
		var value string
		if strings.HasPrefix(rest, `"`) {
			end := strings.IndexByte(rest[1:], '"')
			if end < 0 {
				value, input = rest[1:], ""
			} else {
				value, input = rest[1:end+1], rest[end+2:]
			}
		} else {
			value, input, _ = strings.Cut(rest, ",")
			value = strings.TrimSpace(value)
		}
		if decoded, err := url.QueryUnescape(value); err == nil {
			value = decoded
		}
		switch strings.ToLower(key) {
		case "client":
			c.Client = atMost(value, accounts.MaxDeviceTextBytes)
		case "device":
			c.Device = atMost(value, accounts.MaxDeviceTextBytes)
		case "deviceid":
			c.DeviceID = atMost(value, accounts.MaxDeviceIDBytes)
		case "version":
			c.Version = atMost(value, accounts.MaxDeviceTextBytes)
		case "token":
			c.Token = value
		}
	}
	return c
}

// atMost returns value, or nothing when it is longer than bound bytes.
func atMost(value string, bound int) string {
	if len(value) > bound {
		return ""
	}
	return value
}

// caller is the signed-in user and device of an authenticated request.
type caller struct {
	User   accounts.User
	Device accounts.Device
	Token  string
	// APIKey is set for a request made with an API key, which Jellyfin
	// serves with administrator rights and no user: User is then keyUser,
	// and Device the server itself, under the key's app name.
	APIKey *accounts.APIKey
	// Client is the app the request's own Authorization or
	// X-Emby-Authorization header names, whatever the token signed in
	// as: an app updated or set up again keeps its token. Empty when the
	// headers name none.
	Client        string
	ClientVersion string
}

type callerKey struct{}

func callerFrom(ctx context.Context) caller {
	value, _ := ctx.Value(callerKey{}).(caller)
	return value
}

// keyUser is the user of API key requests: an administrator without
// identifier, allowed everything, at any hour and from anywhere. Endpoints
// that act for a user act for the one the request names by userId, as
// Jellyfin's do (see targetUser); without one, they browse the server's
// libraries as no one.
var keyUser = accounts.User{IsAdministrator: true, VideoTranscoding: true, AudioTranscoding: true, ContentDownloading: true,
	LiveTv: true, SyncPlay: accounts.SyncPlayCreateAndJoin, RemoteControl: true, RemoteAccess: true}

// signedInCaller is the user and device of the access token r carries, or
// the API key it carries. ok is false when r carries none, or none of an
// enabled user.
func (h *Handler) signedInCaller(r *http.Request) (c caller, ok bool, err error) {
	credentials := readCredentials(r, h.Accounts.Settings().LegacyAuthorization)
	if credentials.Token == "" {
		return caller{}, false, nil
	}
	device, user, err := h.Accounts.DeviceByToken(r.Context(), credentials.Token, forwarded.Client(r))
	if errors.Is(err, accounts.ErrNotFound) {
		if h.SubscriptionUser != nil {
			return caller{}, false, nil
		}
		return h.keyCaller(r, credentials)
	}
	if err != nil {
		return caller{}, false, err
	}
	if h.SubscriptionUser != nil && (!h.SubscriptionUser(user)||!h.attachSubscriptionSource(r,user,device)) {
		return caller{}, false, nil
	}
	header := readCredentials(r, true)
	return caller{User: user, Device: device, Token: credentials.Token, Client: header.Client, ClientVersion: header.Version}, true, nil
}

// keyCaller resolves an API key. Like Jellyfin, the request comes from the
// device, app version and device name the app sent, else from the server
// itself, and the app is the key's.
func (h *Handler) keyCaller(r *http.Request, c credentials) (caller, bool, error) {
	key, err := h.Accounts.APIKeyByToken(r.Context(), c.Token)
	if errors.Is(err, accounts.ErrNotFound) {
		return caller{}, false, nil
	}
	if err != nil {
		return caller{}, false, err
	}
	device := accounts.Device{
		DeviceInfo: accounts.DeviceInfo{
			DeviceID:      cmp.Or(c.DeviceID, h.ServerID),
			DeviceName:    cmp.Or(c.Device, h.Accounts.Settings().ServerName),
			Client:        key.App,
			ClientVersion: cmp.Or(c.Version, Version),
			RemoteAddress: forwarded.Client(r),
		},
		Capabilities: accounts.DefaultCapabilities(),
	}
	return caller{User: keyUser, Device: device, Token: c.Token, APIKey: &key, Client: readCredentials(r, true).Client}, true, nil
}

// authenticated serves next only for a valid access token of an enabled
// user, from where they may connect, within their allowed hours. Like
// Jellyfin, a request without a valid token gets an empty 401, and one from
// outside the local network or outside the hours an empty 403.
func (h *Handler) authenticated(next http.HandlerFunc) http.Handler {
	return h.authorized(next, true)
}

// authenticatedAnyHour is authenticated for the endpoints Jellyfin serves
// whatever the user's allowed hours (its IgnoreParentalControl policy).
// They are refused from outside the local network all the same.
func (h *Handler) authenticatedAnyHour(next http.HandlerFunc) http.Handler {
	return h.authorized(next, false)
}

func (h *Handler) authorized(next http.HandlerFunc, hours bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok, err := h.signedInCaller(r)
		switch {
		case err != nil:
			h.internalError(w, r, err)
		case !ok:
			w.WriteHeader(http.StatusUnauthorized)
		case c.APIKey == nil && remoteRefused(r, c.User):
			w.WriteHeader(http.StatusForbidden)
		case hours && h.outsideHours(c.User):
			w.WriteHeader(http.StatusForbidden)
		default:
			// An app back online is told once served, within its hours:
			// checked above already when the endpoint keeps to them.
			if c.APIKey == nil && (hours || !h.outsideHours(c.User)) {
				h.Accounts.TellBackOnline(c.User, c.Device)
			}
			next(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, c)))
		}
	})
}

// outsideHours reports whether a user's requests are refused for now
// being outside their allowed hours. Like Jellyfin, administrators are
// served at any hour once signed in; signing in is refused to everyone
// (see authenticateByName).
func (h *Handler) outsideHours(user accounts.User) bool {
	return !user.IsAdministrator && !user.AllowedAt(h.now())
}

// remoteRefused reports whether a request of user is refused for coming
// from outside the local network, which they may not connect from (see
// accounts.User.AllowedFrom). Like Jellyfin, administrators are refused
// too, whatever the endpoint, the hours' exceptions included
// (DefaultAuthorizationHandler.cs, lines 58 to 71); API keys, which are no
// user, never are.
func remoteRefused(r *http.Request, user accounts.User) bool {
	return !user.AllowedFrom(forwarded.InLocalNetwork(r))
}
