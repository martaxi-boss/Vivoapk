package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/moodiness/polyfin/internal/basepath"
	"github.com/moodiness/polyfin/internal/relayed"
)

type database struct{ err error }

func (d database) Ping(context.Context) error { return d.err }

// owner answers with its name, so tests see which handler served a path.
func owner(name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(name)) })
}

func handler(db Pinger) http.Handler {
	return New(Options{
		Database: db,
		Admin: fstest.MapFS{
			"index.html":         {Data: []byte("<!doctype html><title>Polyfin</title>")},
			"polyfin.svg":        {Data: []byte("<svg/>")},
			"assets/app-1a2b.js": {Data: []byte("console.log(1)")},
		},
		AdminAPI: owner("admin api"),
		Jellyfin: owner("jellyfin"),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func get(h http.Handler, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestAdminApplicationRouting(t *testing.T) {
	t.Parallel()
	h := handler(database{})
	for _, tc := range []struct {
		target string
		status int
		body   string
		cache  string
	}{
		{"/admin/", http.StatusOK, "<!doctype html>", "no-cache"},
		{"/admin/users/42", http.StatusOK, "<!doctype html>", "no-cache"},
		{"/admin/assets/app-1a2b.js", http.StatusOK, "console.log", immutableCache},
		{"/admin/polyfin.svg", http.StatusOK, "<svg/>", "no-cache"},
		{"/admin/assets/app-old.js", http.StatusNotFound, "", ""},
	} {
		response := get(h, tc.target)
		if response.Code != tc.status {
			t.Errorf("%s: status %d, want %d", tc.target, response.Code, tc.status)
			continue
		}
		if !strings.Contains(response.Body.String(), tc.body) {
			t.Errorf("%s: body %q does not contain %q", tc.target, response.Body, tc.body)
		}
		if tc.cache != "" && response.Header().Get("Cache-Control") != tc.cache {
			t.Errorf("%s: Cache-Control %q, want %q", tc.target, response.Header().Get("Cache-Control"), tc.cache)
		}
		if response.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: no Content-Security-Policy", tc.target)
		}
	}
}

func TestRootAndBareAdminRedirectToTheApplication(t *testing.T) {
	t.Parallel()
	h := handler(database{})
	for _, target := range []string{"/", "/admin"} {
		response := get(h, target)
		if response.Code/100 != 3 || response.Header().Get("Location") != "/admin/" {
			t.Errorf("%s: got %d to %q, want a redirect to /admin/", target, response.Code, response.Header().Get("Location"))
		}
	}
}

// Silo's TV apps send people to /activate, with the code in the QR code's
// address: it leads to the admin app's Quick Connect page, with the code
// when it is one. Under /jellyfin, the Jellyfin API answers.
func TestActivateLeadsToQuickConnect(t *testing.T) {
	t.Parallel()
	h := handler(database{})
	for target, want := range map[string]string{
		"/activate":                "/admin/me/quick-connect",
		"/activate?code=48217730":  "/admin/me/quick-connect?code=48217730",
		"/activate?code=4821-7730": "/admin/me/quick-connect?code=48217730",
		"/activate?code=%3Cb%3E":   "/admin/me/quick-connect",
		"/activate?code=123456789": "/admin/me/quick-connect",
	} {
		response := get(h, target)
		if response.Code != http.StatusFound || response.Header().Get("Location") != want {
			t.Errorf("%s: got %d to %q, want %q", target, response.Code, response.Header().Get("Location"), want)
		}
	}
	if got := get(h, "/jellyfin/activate").Body.String(); got != "jellyfin" {
		t.Errorf("/jellyfin/activate served by %q", got)
	}
}

func TestReadinessFollowsTheDatabase(t *testing.T) {
	t.Parallel()
	if code := get(handler(database{}), "/readyz").Code; code != http.StatusOK {
		t.Errorf("ready database: /readyz = %d", code)
	}
	down := handler(database{err: errors.New("connection refused")})
	if code := get(down, "/readyz").Code; code != http.StatusServiceUnavailable {
		t.Errorf("unreachable database: /readyz = %d", code)
	}
	// Liveness must not depend on the database, or a supervisor restarts a
	// healthy process while PostgreSQL is briefly away.
	if code := get(down, "/healthz").Code; code != http.StatusOK {
		t.Errorf("unreachable database: /healthz = %d", code)
	}
}

func TestPathsReachTheirOwner(t *testing.T) {
	t.Parallel()
	h := handler(database{})
	for target, want := range map[string]string{
		"/admin/api/users":   "admin api",
		"/admin/api/missing": "admin api",
		// An addon's configure link, which needs no session.
		"/admin/configure/token": "admin api",
		"/Users/Me":              "jellyfin",
		"/System/Info/Public":    "jellyfin",
		// Without a web client, as before it.
		"/web/index.html": "jellyfin",
		"/web":            "jellyfin",
		"/robots.txt":     "jellyfin",
	} {
		if got := get(h, target).Body.String(); got != want {
			t.Errorf("%s served by %q, want %q", target, got, want)
		}
	}
}

// Apps given an address without a path try it under /jellyfin first, where
// Jellyfin behind a reverse proxy often lives, and keep whichever answers
// as the base of every request: Polyfin answers there as at the root, with
// the path the routes know. The admin app and the probes stay at the root.
func TestJellyfinBaseAnswersAsTheRoot(t *testing.T) {
	t.Parallel()
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" && r.URL.Path == "/Users/Me" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Base", basepath.Of(r))
		_, _ = io.WriteString(w, "jellyfin "+r.URL.Path)
	})
	h := New(Options{
		Database:      database{},
		Admin:         fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Polyfin</title>")}},
		AdminAPI:      owner("admin api"),
		Jellyfin:      api,
		Web:           webFiles,
		SetupRequired: setupState{}.SetupRequired,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	for target, want := range map[string]string{
		"/jellyfin/System/Info/Public": "jellyfin /System/Info/Public",
		"/JellyFin/system/info/public": "jellyfin /system/info/public",
		"/jellyfin/socket":             "jellyfin /socket",
		"/jellyfin/web/themes":         "jellyfin /web/themes",
		"/jellyfin/admin/":             "jellyfin /admin/",
		"/jellyfin/admin/users":        "jellyfin /admin/users",
		"/jellyfin/admin/api/users":    "jellyfin /admin/api/users",
		"/jellyfin/healthz":            "jellyfin /healthz",
		"/jellyfin/readyz":             "jellyfin /readyz",
		// Not under the base.
		"/jellyfinx/System/Info/Public": "jellyfin /jellyfinx/System/Info/Public",
		"/admin/api/users":              "admin api",
	} {
		response := get(h, target)
		if got := response.Body.String(); got != want {
			t.Errorf("%s served %q, want %q", target, got, want)
		}
		// The API's answers are sandboxed, as at the root, but those of the
		// web client's folder.
		policy := relayed.Policy
		if strings.HasPrefix(want, "jellyfin /web/") {
			policy = ""
		}
		if got := response.Header().Get("Content-Security-Policy"); strings.HasPrefix(want, "jellyfin") && got != policy {
			t.Errorf("%s: Content-Security-Policy %q, want %q", target, got, policy)
		}
		// The routes learn the base as the app wrote it, for the addresses
		// they send back (see basepath).
		wantBase := ""
		if strings.HasPrefix(strings.ToLower(target), jellyfinBase+"/") {
			wantBase = target[:len(jellyfinBase)]
		}
		if base := response.Header().Get("Base"); strings.HasPrefix(want, "jellyfin") && base != wantBase {
			t.Errorf("%s: the API saw the base %q, want %q", target, base, wantBase)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/jellyfin/Users/Me", nil)
	request.Header.Set("Authorization", `MediaBrowser Client="App", Token="t"`)
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.String() != "jellyfin /Users/Me" {
		t.Errorf("signed in, /jellyfin/Users/Me: %d %q", recorder.Code, recorder.Body)
	}

	if body := get(h, "/jellyfin/web/").Body.String(); !strings.Contains(body, string(webScriptTag)) {
		t.Errorf("/jellyfin/web/: %q, want the web client's page", body)
	}
	for target, want := range map[string]string{
		"/jellyfin":            "/jellyfin/web/",
		"/jellyfin/":           "/jellyfin/web/",
		"/Jellyfin/web":        "/Jellyfin/web/",
		"/jellyfin/robots.txt": "/jellyfin/web/robots.txt",
		"/web":                 "/web/",
	} {
		if response := get(h, target); response.Code/100 != 3 || response.Header().Get("Location") != want {
			t.Errorf("%s: %d to %q, want a redirect to %s", target, response.Code, response.Header().Get("Location"), want)
		}
	}
}

// What is no page of the admin app or of the web client, the files the
// Jellyfin API serves among the rest, is sandboxed: opened as a page, it
// runs no script in Polyfin's origin. A page served there sets its own
// policy; the web client and the browser script get none.
func TestAnswersOutsideTheAppsAreSandboxed(t *testing.T) {
	t.Parallel()
	h := New(Options{
		Database: database{},
		Admin:    fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Polyfin</title>")}},
		AdminAPI: owner("admin api"),
		Jellyfin: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
		}),
		Share: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
		}),
		Web:           webFiles,
		SetupRequired: setupState{}.SetupRequired,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	for target, want := range map[string]string{
		"/Items/1/Images/Primary":            relayed.Policy,
		"/Videos/1/1/Subtitles/0/Stream.vtt": relayed.Policy,
		"/Videos/1/1/Attachments/0":          relayed.Policy,
		"/jellyfin/Users/1/Images/Primary":   relayed.Policy,
		"/jellyfin/admin/":                   relayed.Policy,
		"/dlna/description.xml":              relayed.Policy,
		"/admin/":                            adminPolicy,
		"/admin/api/users":                   adminPolicy,
		"/share/token":                       "default-src 'self'",
		"/web/":                              "",
		webPrefix + webScript:                "",
		companionScriptPath:                  "",
	} {
		if got := get(h, target).Header().Get("Content-Security-Policy"); got != want {
			t.Errorf("%s: Content-Security-Policy %q, want %q", target, got, want)
		}
	}
}
