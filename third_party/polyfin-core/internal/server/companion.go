package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/updates"
)

const (
	// companionScriptPath is the browser script's address, its name
	// ending in .user.js so that userscript managers offer to install it
	// (see docs/browser-script.md).
	companionScriptPath = "/companion/polyfin-companion.user.js"
	// companionScriptFile is the script the admin app's build makes, in
	// the admin app's files (web/companion/).
	companionScriptFile = "companion/polyfin-companion.js"
)

// companionMatches are the pages of the five sites the script runs on:
// their title and episode pages, and the whole of IMDb and Trakt, which
// open a title from any of their pages without loading a page, as the
// script's adapters (web/companion/src/sites/) expect.
var companionMatches = []string{
	"https://www.imdb.com/*",
	"https://www.themoviedb.org/movie/*",
	"https://www.themoviedb.org/tv/*",
	"https://app.trakt.tv/*",
	"https://letterboxd.com/film/*",
	"https://thetvdb.com/series/*",
	"https://thetvdb.com/movies/*",
}

// companionGrants are the manager's functions the script uses: requests
// to the server, made outside the page, and the values it keeps.
var companionGrants = []string{
	"GM.xmlHttpRequest",
	"GM_xmlhttpRequest",
	"GM.getValue",
	"GM.setValue",
	"GM.deleteValue",
}

const (
	companionDescription   = "A Polyfin button on the title pages of IMDb, TMDB, Trakt, Letterboxd and TheTVDB: find the title in your Polyfin, play it, prepare it, or add it to your lists."
	companionDescriptionFr = "Un bouton Polyfin sur les pages de titres d’IMDb, TMDB, Trakt, Letterboxd et TheTVDB\u202f: retrouvez le titre dans votre Polyfin, lisez-le, préparez-le ou ajoutez-le à vos listes."
)

var (
	// scriptHost is a host name, an IPv4 address or a bracketed IPv6 one,
	// with a port or without.
	scriptHost = regexp.MustCompile(`^(\[[0-9A-Fa-f:.]+\]|[A-Za-z0-9](?:[A-Za-z0-9.-]{0,251}[A-Za-z0-9])?)(:[0-9]{1,5})?$`)
	// scriptPath is the path of a public address, such as /polyfin.
	scriptPath = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)*$`)
	// scriptServerID is the server's identifier, as database.ServerID
	// gives it.
	scriptServerID = regexp.MustCompile(`^[0-9A-Za-z]{1,64}$`)
)

// scriptAddress is the address the script calls Polyfin at, without a
// trailing slash: the public address the settings give, else the one the
// request reached, as other absolute links take it (see
// forwarded.Origin). ok is false for one the script's header cannot hold
// as it is: anything but http or https with a plain host, an optional
// port and a plain path.
func scriptAddress(r *http.Request, public string) (*url.URL, bool) {
	address := strings.TrimRight(strings.TrimSpace(public), "/")
	if address == "" {
		address = forwarded.Origin(r)
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" || parsed.RawPath != "" ||
		!scriptHost.MatchString(parsed.Host) || !scriptPath.MatchString(parsed.Path) {
		return nil, false
	}
	return parsed, true
}

// scriptVersion is the version the script's header gives: Polyfin's, a
// release's as it is numbered, without a leading v or build metadata; a
// build of no release, such as "dev", gives 0.0.0-dev and the time the
// server started, so that managers see a newer script after each start of
// a development server.
func scriptVersion(version string, started time.Time) string {
	version, _, _ = strings.Cut(strings.TrimPrefix(version, "v"), "+")
	if updates.Valid(version) {
		return version
	}
	return "0.0.0-dev." + started.UTC().Format("20060102150405")
}

// companionHeader writes the script's metadata block, for the address it
// is installed from. Every value is one the block can hold: the address
// and the server's identifier are checked first, the version comes from
// scriptVersion, the rest are constants. Without selfUpdate, the block
// names no update address (see companionScript).
func companionHeader(address *url.URL, serverID, version string, selfUpdate bool) []byte {
	base := address.String()
	var b bytes.Buffer
	line := func(key, value string) {
		b.WriteString("// @")
		b.WriteString(key)
		if value != "" {
			b.WriteString(strings.Repeat(" ", max(1, 16-len(key))))
			b.WriteString(value)
		}
		b.WriteByte('\n')
	}
	b.WriteString("// ==UserScript==\n")
	line("name", "Polyfin Companion")
	line("namespace", "polyfin-"+serverID)
	line("version", version)
	line("description", companionDescription)
	line("description:fr", companionDescriptionFr)
	for _, match := range companionMatches {
		line("match", match)
	}
	line("connect", address.Hostname())
	for _, grant := range companionGrants {
		line("grant", grant)
	}
	// Away from the page's own scripts: Violentmonkey, Greasemonkey and
	// the Userscripts app follow @inject-into. Tampermonkey reads @sandbox
	// but refuses DOM in its default settings and runs the script in the
	// page's world, where the script stays off and says so (see
	// apartFromPage in web/companion/src/gm.ts).
	line("inject-into", "content")
	line("sandbox", "DOM")
	line("noframes", "")
	line("run-at", "document-idle")
	line("icon", base+adminPrefix+"polyfin.png")
	if selfUpdate {
		line("updateURL", base+companionScriptPath)
		line("downloadURL", base+companionScriptPath)
	}
	b.WriteString("// ==/UserScript==\n\n")
	return b.Bytes()
}

// companionScript serves the browser script with its metadata block,
// written for each request, then the values the script reads from the
// server: its address, its identifier and the script's version, as JSON,
// which escapes what could end the line (see web/companion/src/main.ts).
// The values' statement ends with a semicolon: the built script starts
// with "(", which would otherwise call the object.
// Managers check updateURL for a newer version: the answer is checked
// again at each request, by its ETag.
//
// Safari's manager, the Userscripts app, fetches an http update address
// over https instead, and gives up its whole update check, the user's
// other scripts included, at the first fetch that fails
// (getRemoteFileContents and checkForRemoteUpdates in its
// xcode/Ext-Safari/Functions.swift, 4.8.6). So Safari, asking for a
// script whose address is http, gets one that names no update address:
// the manager never checks it, and the user installs it again after
// updating Polyfin (see docs/browser-script.md).
func companionScript(files fs.FS, serverID string, version string, publicAddress func() string, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		public := ""
		if publicAddress != nil {
			public = publicAddress()
		}
		address, ok := scriptAddress(r, public)
		if !ok {
			http.Error(w, "The browser script cannot be served at this address.", http.StatusBadRequest)
			return
		}
		if !scriptServerID.MatchString(serverID) {
			logger.Error("The browser script needs the server's identifier", "id", serverID)
			http.Error(w, "The browser script is not available.", http.StatusInternalServerError)
			return
		}
		script, err := fs.ReadFile(files, companionScriptFile)
		if err != nil {
			logger.Error("The browser script is missing; build it with `make web`", "error", err)
			http.Error(w, "The browser script is not built.", http.StatusInternalServerError)
			return
		}
		values, err := json.Marshal(struct {
			Address string `json:"address"`
			ID      string `json:"id"`
			Version string `json:"version"`
		}{address.String(), serverID, version})
		if err != nil {
			logger.Error("The browser script's values", "error", err)
			http.Error(w, "The browser script is not available.", http.StatusInternalServerError)
			return
		}
		// The block depends on the browser for an http address only.
		selfUpdate := address.Scheme != "http" || !safari(r.UserAgent())
		var body bytes.Buffer
		body.Write(companionHeader(address, serverID, version, selfUpdate))
		body.WriteString("const polyfinServer = ")
		body.Write(values)
		body.WriteString(";\n\n")
		body.Write(script)
		sum := sha256.Sum256(body.Bytes())
		header := w.Header()
		if address.Scheme == "http" {
			header.Add("Vary", "User-Agent")
		}
		header.Set("Content-Type", "text/javascript; charset=utf-8")
		header.Set("Cache-Control", "no-cache")
		header.Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body.Bytes()))
	})
}

// safari reports whether userAgent is Safari's, on the Mac, the iPhone or
// the iPad: it names Safari/, as every browser built on WebKit or
// Chromium does, and none of the others' own names.
func safari(userAgent string) bool {
	if !strings.Contains(userAgent, "Safari/") {
		return false
	}
	for _, other := range []string{"Chrome/", "Chromium/", "CriOS/", "FxiOS/", "EdgiOS/", "Edg/", "OPR/"} {
		if strings.Contains(userAgent, other) {
			return false
		}
	}
	return true
}
