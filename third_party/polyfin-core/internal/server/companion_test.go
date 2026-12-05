package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/moodiness/polyfin/internal/forwarded"
)

// testScript stands for the built script, which starts with "(" as the
// build's IIFE does: without the semicolon after the values, the two would
// parse as a call of the values' object.
const testScript = "(function() {\n\tconsole.log('companion')\n})();\n"

// companionHeadFile is the start of the script as served for
// scriptRequest("192.168.1.10:8096"): its metadata block and its values.
// The browser script's tests run it with the built script after it, as a
// manager runs the script (web/companion/test/served.test.ts).
// companionSafariHeadFile is the same start as Safari gets it, without
// the update lines.
const (
	companionHeadFile       = "testdata/companion-head.user.js"
	companionSafariHeadFile = "testdata/companion-head-safari.user.js"
)

// User-Agent headers of the browsers the script's route tells apart.
const (
	safariMac     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15"
	safariIPhone  = "Mozilla/5.0 (iPhone; CPU iPhone OS 27_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Mobile/15E148 Safari/604.1"
	chromeMac     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36"
	edgeWindows   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36 Edg/153.0.0.0"
	firefoxMac    = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:140.0) Gecko/20100101 Firefox/140.0"
	chromeIPhone  = "Mozilla/5.0 (iPhone; CPU iPhone OS 27_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/153.0.0.0 Mobile/15E148 Safari/604.1"
	firefoxIPhone = "Mozilla/5.0 (iPhone; CPU iPhone OS 27_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/140.0 Mobile/15E148 Safari/605.1.15"
	edgeIPhone    = "Mozilla/5.0 (iPhone; CPU iPhone OS 27_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.0 EdgiOS/153.0.0.0 Mobile/15E148 Safari/605.1.15"
	operaWindows  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36 OPR/120.0.0.0"
	chromium      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chromium/153.0.0.0 Safari/537.36"
)

// companionHandler serves Polyfin with the built script, at version and
// public address, behind the known proxies of proxies when not nil.
func companionHandler(version, public string, proxies *forwarded.Proxies) http.Handler {
	return New(Options{
		Database: database{},
		Admin: fstest.MapFS{
			"index.html":                     {Data: []byte("<!doctype html><title>Polyfin</title>")},
			"companion/polyfin-companion.js": {Data: []byte(testScript)},
		},
		AdminAPI:      owner("admin api"),
		Jellyfin:      owner("jellyfin"),
		ServerID:      testServerID,
		Version:       version,
		PublicAddress: func() string { return public },
		Proxies:       proxies,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func scriptRequest(host string, header map[string]string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "http://"+host+companionScriptPath, nil)
	r.Host = host
	r.RemoteAddr = "192.0.2.10:52000"
	for name, value := range header {
		r.Header.Set(name, value)
	}
	return r
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, r)
	return recorder
}

// metadata returns the values of the script's metadata block by key, in
// their order.
func metadata(t *testing.T, body string) map[string][]string {
	t.Helper()
	block, _, found := strings.Cut(body, "// ==/UserScript==\n")
	if !found || !strings.HasPrefix(block, "// ==UserScript==\n") {
		t.Fatalf("no metadata block in %q", body)
	}
	values := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSuffix(block, "\n"), "\n")[1:] {
		rest, ok := strings.CutPrefix(line, "// @")
		if !ok {
			t.Fatalf("line %q is not a metadata line", line)
		}
		key, value, _ := strings.Cut(rest, " ")
		values[key] = append(values[key], strings.TrimSpace(value))
	}
	return values
}

// The script goes out with a metadata block written for the address it is
// installed from, the server's values as JSON, then the built script, as
// userscript managers install it: anonymously, and checked again at each
// request.
func TestCompanionScriptIsServedWithItsMetadata(t *testing.T) {
	t.Parallel()
	response := serve(companionHandler("0.95.0", "", nil), scriptRequest("192.168.1.10:8096", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, response.Body)
	}
	header := response.Header()
	if got := header.Get("Content-Type"); got != "text/javascript; charset=utf-8" {
		t.Errorf("Content-Type %q", got)
	}
	if got := header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control %q, want no-cache: managers must see a new version", got)
	}
	if !regexp.MustCompile(`^"[0-9a-f]{32}"$`).MatchString(header.Get("ETag")) {
		t.Errorf("ETag %q", header.Get("ETag"))
	}
	body := response.Body.String()
	values := metadata(t, body)
	base := "http://192.168.1.10:8096"
	for key, want := range map[string][]string{
		"name":           {"Polyfin Companion"},
		"namespace":      {"polyfin-" + testServerID},
		"version":        {"0.95.0"},
		"description":    {companionDescription},
		"description:fr": {companionDescriptionFr},
		"match":          companionMatches,
		"connect":        {"192.168.1.10"},
		"grant":          {"GM.xmlHttpRequest", "GM_xmlhttpRequest", "GM.getValue", "GM.setValue", "GM.deleteValue"},
		"inject-into":    {"content"},
		"sandbox":        {"DOM"},
		"noframes":       {""},
		"run-at":         {"document-idle"},
		"icon":           {base + "/admin/polyfin.png"},
		"updateURL":      {base + companionScriptPath},
		"downloadURL":    {base + companionScriptPath},
	} {
		if strings.Join(values[key], "|") != strings.Join(want, "|") {
			t.Errorf("@%s = %q, want %q", key, values[key], want)
		}
	}
	if len(values) != 15 {
		t.Errorf("metadata keys %v", values)
	}
	wantTail := `const polyfinServer = {"address":"` + base + `","id":"` + testServerID + `","version":"0.95.0"};` + "\n\n" + testScript
	if !strings.HasSuffix(body, wantTail) {
		t.Errorf("the script ends %q, want %q", body[strings.Index(body, "// ==/UserScript=="):], wantTail)
	}

	// The same answer again is not sent again.
	again := scriptRequest("192.168.1.10:8096", map[string]string{"If-None-Match": header.Get("ETag")})
	if response := serve(companionHandler("0.95.0", "", nil), again); response.Code != http.StatusNotModified {
		t.Errorf("If-None-Match answered %d, want 304", response.Code)
	}
	// Another version is another answer.
	other := serve(companionHandler("0.95.1", "", nil), scriptRequest("192.168.1.10:8096", nil))
	if other.Header().Get("ETag") == header.Get("ETag") {
		t.Error("two versions share an ETag")
	}
}

// The script starts as testdata/companion-head.user.js keeps it, which the
// browser script's tests run, and as testdata/companion-head-safari.user.js
// keeps it for Safari (go test -run TestCompanionScriptHead -update writes
// them again).
func TestCompanionScriptHead(t *testing.T) {
	t.Parallel()
	for file, agent := range map[string]string{companionHeadFile: "", companionSafariHeadFile: safariMac} {
		response := serve(companionHandler("0.95.0", "", nil), scriptRequest("192.168.1.10:8096", map[string]string{"User-Agent": agent}))
		head, found := strings.CutSuffix(response.Body.String(), testScript)
		if response.Code != http.StatusOK || !found {
			t.Fatalf("%s: status %d, body %q", file, response.Code, response.Body)
		}
		if *updateScript {
			if err := os.WriteFile(file, []byte(head), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if head != string(want) {
			t.Errorf("the script starts\n%s\nwant, as %s keeps it\n%s", head, file, want)
		}
	}
}

// Safari's manager fetches an http update address over https and gives
// up its whole update check at the first fetch that fails: Safari, asking
// for a script whose address is http, gets one without update lines.
// Every other browser, and Safari at an https address, gets them.
func TestCompanionScriptUpdatesExceptSafariOverHTTP(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, agent, public, address string
		updates                      bool
	}{
		{"Safari over http", safariMac, "", "http://192.168.1.10:8096", false},
		{"Safari on the iPhone over http", safariIPhone, "", "http://192.168.1.10:8096", false},
		{"Safari over https", safariMac, "https://media.example.com", "https://media.example.com", true},
		{"Chrome", chromeMac, "", "http://192.168.1.10:8096", true},
		{"Edge", edgeWindows, "", "http://192.168.1.10:8096", true},
		{"Firefox", firefoxMac, "", "http://192.168.1.10:8096", true},
		{"Chrome on the iPhone", chromeIPhone, "", "http://192.168.1.10:8096", true},
		{"Firefox on the iPhone", firefoxIPhone, "", "http://192.168.1.10:8096", true},
		{"Edge on the iPhone", edgeIPhone, "", "http://192.168.1.10:8096", true},
		{"Opera", operaWindows, "", "http://192.168.1.10:8096", true},
		{"Chromium", chromium, "", "http://192.168.1.10:8096", true},
		{"no User-Agent", "", "", "http://192.168.1.10:8096", true},
	} {
		request := scriptRequest("192.168.1.10:8096", map[string]string{"User-Agent": tc.agent})
		response := serve(companionHandler("0.95.0", tc.public, nil), request)
		if response.Code != http.StatusOK {
			t.Errorf("%s: status %d", tc.name, response.Code)
			continue
		}
		values := metadata(t, response.Body.String())
		var want []string
		if tc.updates {
			want = []string{tc.address + companionScriptPath}
		}
		for _, key := range []string{"updateURL", "downloadURL"} {
			if strings.Join(values[key], "|") != strings.Join(want, "|") {
				t.Errorf("%s: @%s %q, want %q", tc.name, key, values[key], want)
			}
		}
		if got := len(values); got != 13+2*len(want) {
			t.Errorf("%s: %d metadata keys %v", tc.name, got, values)
		}
		// A cache keeps one answer per browser when the answer depends on it.
		vary := strings.Join(response.Header().Values("Vary"), ", ")
		if strings.HasPrefix(tc.address, "http:") != strings.Contains(vary, "User-Agent") {
			t.Errorf("%s: Vary %q", tc.name, vary)
		}
	}
}

// The script calls Polyfin at its public address when the settings give
// one, else at the address it was installed from: https only when the
// connection is, or when a known proxy says so.
func TestCompanionScriptCallsPolyfinWhereAbsoluteLinksPoint(t *testing.T) {
	t.Parallel()
	known := forwarded.New(func() []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix("192.0.2.10/32")} }, nil)
	stranger := forwarded.New(func() []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix("198.51.100.1/32")} }, nil)
	proto := map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-For": "203.0.113.5"}
	for _, tc := range []struct {
		name    string
		public  string
		proxies *forwarded.Proxies
		host    string
		header  map[string]string
		address string
		connect string
	}{
		{"the request's address", "", nil, "polyfin.lan:8096", nil, "http://polyfin.lan:8096", "polyfin.lan"},
		{"the public address", "https://media.example.com/polyfin/", nil, "192.168.1.10:8096", nil, "https://media.example.com/polyfin", "media.example.com"},
		{"https from a known proxy", "", known, "media.example.com", proto, "https://media.example.com", "media.example.com"},
		{"not from another address", "", stranger, "media.example.com", proto, "http://media.example.com", "media.example.com"},
		{"an IPv6 address", "", nil, "[fd00::10]:8096", nil, "http://[fd00::10]:8096", "fd00::10"},
	} {
		response := serve(companionHandler("0.95.0", tc.public, tc.proxies), scriptRequest(tc.host, tc.header))
		if response.Code != http.StatusOK {
			t.Errorf("%s: status %d", tc.name, response.Code)
			continue
		}
		body := response.Body.String()
		values := metadata(t, body)
		if got := values["updateURL"]; len(got) != 1 || got[0] != tc.address+companionScriptPath {
			t.Errorf("%s: @updateURL %q, want %q", tc.name, got, tc.address+companionScriptPath)
		}
		if got := values["connect"]; len(got) != 1 || got[0] != tc.connect {
			t.Errorf("%s: @connect %q, want %q", tc.name, got, tc.connect)
		}
		if !strings.Contains(body, `const polyfinServer = {"address":"`+tc.address+`"`) {
			t.Errorf("%s: the script's address is not %s", tc.name, tc.address)
		}
	}
}

// No value of the request or the settings can end a metadata line or the
// script's line of values: an address that could is refused, and so is a
// server identifier.
func TestCompanionScriptRefusesValuesThatBreakOut(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, public, host string
	}{
		{"a quote in the host", "", "polyfin'.lan"},
		{"a new line in the host", "", "polyfin.lan\n// @grant none"},
		{"a space in the host", "", "polyfin.lan @connect *"},
		{"a quote in the public address", `https://media.example.com/a"b`, "192.168.1.10"},
		{"a line separator in the public address", "https://media.example.com/a\u2028b", "192.168.1.10"},
		{"a query in the public address", "https://media.example.com/?x=1", "192.168.1.10"},
		{"user info in the public address", "https://user:pw@media.example.com", "192.168.1.10"},
		{"another scheme", "javascript://media.example.com", "192.168.1.10"},
	} {
		r := scriptRequest("192.168.1.10", nil)
		r.Host = tc.host
		if response := serve(companionHandler("0.95.0", tc.public, nil), r); response.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", tc.name, response.Code)
		}
	}
	h := New(Options{
		Database: database{},
		Admin:    fstest.MapFS{"companion/polyfin-companion.js": {Data: []byte(testScript)}},
		AdminAPI: owner("admin api"),
		Jellyfin: owner("jellyfin"),
		ServerID: `x","address":"https://elsewhere`,
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if response := serve(h, scriptRequest("192.168.1.10", nil)); response.Code != http.StatusInternalServerError {
		t.Errorf("an odd server identifier: status %d, want 500", response.Code)
	}
}

// A release's version is the script's; a development build's changes at
// each start of the server, so that managers update the script.
func TestCompanionScriptVersion(t *testing.T) {
	t.Parallel()
	started := time.Date(2026, 11, 30, 21, 5, 9, 0, time.FixedZone("CET", 3600))
	for version, want := range map[string]string{
		"0.95.0":           "0.95.0",
		"v0.96.0-rc.1":     "0.96.0-rc.1",
		"0.95.0+abc":       "0.95.0",
		"dev":              "0.0.0-dev.20261130200509",
		"":                 "0.0.0-dev.20261130200509",
		"0.95.0\n// @x":    "0.0.0-dev.20261130200509",
		"0.95.0-rc 1":      "0.0.0-dev.20261130200509",
		"0.95.0-rc.1+b\nx": "0.95.0-rc.1",
	} {
		if got := scriptVersion(version, started); got != want {
			t.Errorf("scriptVersion(%q) = %q, want %q", version, got, want)
		}
	}
	response := serve(companionHandler("dev", "", nil), scriptRequest("192.168.1.10:8096", nil))
	if got := metadata(t, response.Body.String())["version"]; len(got) != 1 || !regexp.MustCompile(`^0\.0\.0-dev\.\d{14}$`).MatchString(got[0]) {
		t.Errorf("a development build's @version %q", got)
	}
}

// The script is Polyfin's own, at the root only; the admin app does not
// serve the built file without its header; and a missing build says so.
func TestCompanionScriptRoute(t *testing.T) {
	t.Parallel()
	h := companionHandler("0.95.0", "", nil)
	under := httptest.NewRequest(http.MethodGet, "/jellyfin"+companionScriptPath, nil)
	if body := serve(h, under).Body.String(); body != "jellyfin" {
		t.Errorf("under /jellyfin, served by %q", body)
	}
	if response := serve(h, httptest.NewRequest(http.MethodGet, "/admin/companion/polyfin-companion.js", nil)); response.Code != http.StatusNotFound {
		t.Errorf("the admin app served the bare script: %d", response.Code)
	}
	head := httptest.NewRequest(http.MethodHead, companionScriptPath, nil)
	if response := serve(h, head); response.Code != http.StatusOK || response.Body.Len() != 0 {
		t.Errorf("HEAD answered %d with %d bytes", response.Code, response.Body.Len())
	}
	post := httptest.NewRequest(http.MethodPost, companionScriptPath, nil)
	if body := serve(h, post).Body.String(); body != "jellyfin" {
		t.Errorf("POST served by %q", body)
	}
	missing := New(Options{
		Database: database{},
		Admin:    fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}},
		AdminAPI: owner("admin api"),
		Jellyfin: owner("jellyfin"),
		ServerID: testServerID,
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if response := serve(missing, scriptRequest("192.168.1.10", nil)); response.Code != http.StatusInternalServerError {
		t.Errorf("without a build: status %d, want 500", response.Code)
	}
}
