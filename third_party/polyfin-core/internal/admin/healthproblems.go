package admin

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/diskspace"
	"github.com/moodiness/polyfin/internal/https"
	"github.com/moodiness/polyfin/internal/i18n"
	"github.com/moodiness/polyfin/internal/localization"
	"github.com/moodiness/polyfin/internal/notifications"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tasks"
	"github.com/moodiness/polyfin/internal/torrent"
)

// Below this much free space, or this share of the disk, a folder's disk is
// short of room.
const (
	lowDiskBytes = 2_000_000_000
	lowDiskShare = 0.05
)

// lowOnSpace reports whether a disk with free and used bytes is short of
// room; free is -1 when the disk could not be measured.
func lowOnSpace(free, used int64) bool {
	return free >= 0 && (free < lowDiskBytes || float64(free) < float64(free+used)*lowDiskShare)
}

// The codes of the problems System › Health shows as needing attention.
const (
	problemDatabase          = "database"
	problemDisk              = "disk"
	problemAddon             = "addon"
	problemConversionsFull   = "conversions_full"
	problemThumbnailsPaused  = "thumbnails_paused"
	problemSecretsUnreadable = "secrets_unreadable"
	problemSecretsPlaintext  = "secrets_plaintext"
	problemBackupFailed      = "backup_failed"
	problemBackupStale       = "backup_stale"
	// A destination's last upload failed, or its newest backup is old.
	problemDestinationFailed = "backup_destination_failed"
	problemDestinationStale  = "backup_destination_stale"
	problemIPTV              = "iptv"
	// The metadata addons failed to describe Titles of an IPTV source's
	// movies and series more than once in a row, while it describes its
	// titles (see iptv.Service.FailingDescriptions): they are tried again
	// at a later description, once their wait passed.
	problemIPTVDescriptions = "iptv_descriptions"
	// A tuner does not answer, or refused a stream for another reason
	// than its tuners being in use.
	problemTuner             = "tuner"
	problemFolder            = "folder"
	problemFolderUnwatched   = "folder_unwatched"
	problemGuide             = "guide"
	problemTask              = "task"
	problemUnknownProxy      = "unknown_proxy"
	problemDiscoveryPort     = "discovery_port"
	problemDiscoveryAddress  = "discovery_address"
	problemDLNAPort          = "dlna_port"
	problemProxyName         = "proxy_name_unresolved"
	problemConnectionStopped = "connection_stopped"
	// HTTPS cannot listen on its port; its certificate files are missing,
	// unreadable or mismatched; the last attempt to obtain or renew the
	// certificate of Let's Encrypt failed; the certificate served ends
	// within https.ExpiresSoon.
	problemHTTPSPort    = "https_port"
	problemHTTPSFiles   = "https_files"
	problemHTTPSRenewal = "https_renewal"
	problemHTTPSExpiry  = "https_expiry"
	// Picture subtitles in a language Tesseract has no data for are not
	// read into text.
	problemOCRLanguage = "subtitle_ocr_language"
	// Torrent streams do not play: their route cannot carry them, Failure
	// tells why (a torrent.RouteError's kind, or "no_route"), Name the
	// interface or the proxy, and Grace, while torrents playing ride the
	// outage out, how long they go on for; or their proxy offers no UDP ASSOCIATE, so
	// UDP trackers and the DHT are off; or a torrent did not start in time
	// lately, Failure telling why (see torrentStartFailure) and Peers, when
	// some were found, why they did not connect; or a torrent stopped while
	// it played lately, At, as its route did not answer through the grace
	// (see torrent.RouteGrace), Failure telling why (a torrent.RouteError's
	// kind, or "route") and Name the interface, the proxy or the WireGuard
	// server.
	problemTorrentRoute   = "torrent_route"
	problemTorrentUDP     = "torrent_udp"
	problemTorrentStart   = "torrent_start"
	problemTorrentStopped = "torrent_stopped"
	// A host answers the same error file instead of the files asked, since
	// At: Host names it, by name only (see source.Cache.ErrorFiles).
	problemHostErrorFile = "host_error_file"
	// Every metadata addon of the server has a language: Name and To are
	// the first one's, whose Language of its descriptions should be None.
	problemMetadataLanguages = "metadata_languages"
	// A local folder's files are left unmatched as their titles'
	// searches failed: Addon names the addon that failed most of them,
	// empty for another failure, and Failure tells why (see
	// searchFailureJSON).
	problemFolderSearch = "folder_search"
	// The searches leave out an addon's search catalog, or a music addon's
	// search, for a few minutes, as it did not answer a search in time:
	// Name and Owner are the addon's. It comes and goes with the searches:
	// transient.
	problemSearchLate = "search_late"
	// A local folder's files are left unmatched as no addon of the server
	// describes and searches titles of its kind: one is to be added under
	// Content › Sources, a user's own addons not counting.
	problemFolderNoSearch = "folder_no_search"
	// A folder the settings chose for conversion, files being read or
	// the cache could not be written into at start: Folder names it
	// (config.ConversionFolder and the others), Path is the folder and
	// Error why; the data folder's cache keeps its files until the next.
	problemFolderUnwritable = "folder_unwritable"
	// A folder the settings chose held at start, under the name of a
	// folder Polyfin empties, files it did not make, and was left as it
	// is: Folder names the setting, Path is the folder and Name what it
	// holds, as "torrents"; the data folder's cache keeps Polyfin's files
	// until the next start.
	problemFolderOccupied = "folder_occupied"
	// NVENC needs a newer NVIDIA driver than the GPU's: Name is the
	// version it needs.
	problemNVIDIADriver = "nvidia_driver"
	// NVENC cannot use the FFmpeg for NVIDIA drivers older than 610:
	// Failure is "download" when it could not be downloaded, "encode"
	// when NVENC failed with it too, and Error why.
	problemOlderDriverFFmpeg = "nvidia_older_ffmpeg"
	// The copy kept of the Custom theme's files misses some of them, as
	// after a backup restored on another system: Missing counts them, out
	// of Files. While the Custom theme is chosen and loads the copy only.
	problemThemeCopyMissing = "theme_copy_missing"
	// The data folder is the default one of earlier versions, in the
	// system's temporary folder, which the system may empty: Path is the
	// folder, MoveTo the default one, where its files are to be moved.
	problemDataFolderTemporary = "data_folder_temporary"
	// Another account of the system can change the data folder, which an
	// administrator chose: Path is the folder, Failure "owner" when
	// another user owns it, "mode" when its group or others can write
	// into it, and Command the command that mends it.
	problemDataFolderShared = "data_folder_shared"
	// Polyfin Desktop went back to the version that runs, as the new
	// one's server stopped before it answered: Name is the version that
	// did not start, Previous the one put back, and Error why. It lasts
	// while an older version than Name runs.
	problemDesktopRolledBack = "desktop_rolled_back"
	// The collation version of the server's database changed since
	// PostgreSQL recorded it (see database.Collation): Name is the
	// database, Previous the version recorded, Version the one the system
	// provides now and Kind the locale provider ("libc", "icu",
	// "builtin").
	problemCollationVersion = "collation_version"
)

// healthProblemJSON is something System › Health shows as needing
// attention. Key names it for as long as it lasts; Code tells what it is,
// with the fields it fills: Folder and Free (bytes) for a disk; Name and
// Owner (nil for the server's) for an addon, IPTV source, local folder or
// guide, Name alone for a host name of Known proxies that resolves to
// nothing, for the server's metadata addon whose language should be None,
// or for the NVIDIA driver version NVENC needs, with Failure, the
// failure's code, for an addon or a local folder, or why a local folder
// is not watched, and Share, the kind of network share a folder is
// ("smb", "webdav"); Copies, for an addon, the other copies told with it,
// those of its address whose requests it shares (see addonGroup); Until,
// for an addon whose server's background requests pause as it did not
// answer requests for streams in time, when the pause ends, To its page
// for the server's; Host for paused thumbnails, and with At for a host
// answering an error file since then; Address for an address that sends
// forwarded headers without being a known proxy, or for a container's
// address discovery announces; Port for the UDP port discovery cannot
// listen on, or the TCP port HTTPS cannot; Task,
// in the language asked, for a task; Secrets for those the key cannot
// decrypt; Kind ("app" or "tracking"), Name, the app or service as the API
// names it, and Owner, its user, for a stopped connection; Failure
// ("missing", "unreadable", "mismatch") and File for certificate files;
// Error, Let's Encrypt's, for a renewal that failed; Expires for a
// certificate close to its end, an error once it ended; Addon, with Name
// and Failure, for a local folder whose searches failed; Peers for a
// torrent that did not start; Grace for torrents playing through a route
// that does not answer; At, Failure and Name for a torrent its
// route stopped while it played; Missing and Files for a theme copy missing
// files; Folder, Path and Error for a folder of the settings that cannot
// be written into; Name, Previous and Error for Polyfin Desktop's return
// to its previous version; Name, Previous, Version and Kind for the
// database's collation version. To is the admin app's page that describes
// it, with its anchor. Transient ones are not told as health problems:
// they come and go with the load, or, for stopped connections, the
// connection_stopped event told them already.
type healthProblemJSON struct {
	Key       string           `json:"key"`
	Code      string           `json:"code"`
	Tone      string           `json:"tone"`
	To        string           `json:"to"`
	Transient bool             `json:"transient"`
	Folder    string           `json:"folder,omitempty"`
	Path      string           `json:"path,omitempty"`
	Free      *int64           `json:"free,omitempty"`
	Name      string           `json:"name,omitempty"`
	Owner     *ownerJSON       `json:"owner,omitempty"`
	Copies    int              `json:"copies,omitempty"`
	Failure   string           `json:"failure,omitempty"`
	Addon     string           `json:"addon,omitempty"`
	Share     string           `json:"share,omitempty"`
	Host      string           `json:"host,omitempty"`
	Address   string           `json:"address,omitempty"`
	Port      int              `json:"port,omitempty"`
	Task      string           `json:"task,omitempty"`
	Secrets   []unreadableJSON `json:"secrets,omitempty"`
	Kind      string           `json:"kind,omitempty"`
	File      string           `json:"file,omitempty"`
	Error     string           `json:"error,omitempty"`
	Expires   *time.Time       `json:"expires,omitempty"`
	At        *time.Time       `json:"at,omitempty"`
	Until     *time.Time       `json:"until,omitempty"`
	Peers     *peerCountsJSON  `json:"peers,omitempty"`
	// Grace, for a route that does not answer while torrents play, is the
	// seconds they go on for, the most (see torrent.RouteGrace).
	Grace    int    `json:"grace,omitempty"`
	Missing  int    `json:"missing,omitempty"`
	Files    int    `json:"files,omitempty"`
	Previous string `json:"previous,omitempty"`
	Version  string `json:"version,omitempty"`
	// Titles counts the titles of an IPTV source the metadata addons keep
	// failing to describe.
	Titles int `json:"titles,omitempty"`
	// MoveTo, for a data folder in the system's temporary folder, is the
	// folder its files are to be moved to.
	MoveTo string `json:"moveTo,omitempty"`
	// Command, for a data folder another account can change, is the
	// command that mends it.
	Command string `json:"command,omitempty"`
	// Download offers to download the data of a language Tesseract lacks.
	Download bool `json:"download,omitempty"`
}

// peerCountsJSON counts the peers a torrent that did not start found:
// those connected, and the others by how their last dial or connection
// ended (see torrent.PeerFailures).
type peerCountsJSON struct {
	Found       int `json:"found"`
	Connected   int `json:"connected"`
	TimedOut    int `json:"timedOut,omitempty"`
	Refused     int `json:"refused,omitempty"`
	Unreachable int `json:"unreachable,omitempty"`
	Proxy       int `json:"proxy,omitempty"`
	Closed      int `json:"closed,omitempty"`
	Left        int `json:"left,omitempty"`
	Other       int `json:"other,omitempty"`
	Untried     int `json:"untried,omitempty"`
}

// newPeerCountsJSON counts the peers err found, nil for none.
func newPeerCountsJSON(err *torrent.StartError) *peerCountsJSON {
	if err.Found == 0 {
		return nil
	}
	f := err.Unconnected
	return &peerCountsJSON{Found: err.Found, Connected: err.Connected, TimedOut: f.TimedOut, Refused: f.Refused, Unreachable: f.Unreachable,
		Proxy: f.Proxy, Closed: f.Closed, Left: f.Left, Other: f.Other, Untried: f.Untried}
}

// healthProblemsRoute answers the problems System › Health shows, errors
// first, with the tasks named in the language asked, the server's by
// default.
func (h *handler) healthProblemsRoute(w http.ResponseWriter, r *http.Request) {
	language := r.URL.Query().Get("language")
	if language == "" {
		language = h.Accounts.Settings().Language
	}
	problems, err := h.healthProblems(r.Context(), language, false)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Problems []healthProblemJSON `json:"problems"`
	}{problems})
}

// healthProblems finds the problems System › Health shows, errors first,
// from what the server's parts record: nothing is requested outside the
// server, but for the SOCKS5 proxy of torrents, checked as their kill
// switch checks it. With the database down, that alone is told: the rest
// is read from it. hold keeps the addons that failed past failureTold
// whose failures went on since they were told (see addonHeld), for
// notifications.
func (h *handler) healthProblems(ctx context.Context, language string, hold bool) ([]healthProblemJSON, error) {
	problems := []healthProblemJSON{}
	add := func(p healthProblemJSON) { problems = append(problems, p) }
	warning := func(key, code, anchor string) healthProblemJSON {
		return healthProblemJSON{Key: key, Code: code, Tone: notifications.SeverityWarning, To: "/system/health#" + anchor}
	}

	pingCtx, cancel := context.WithTimeout(ctx, readyWait)
	reachable := h.Database.Ping(pingCtx) == nil
	cancel()
	if !reachable {
		return []healthProblemJSON{{Key: "database", Code: problemDatabase, Tone: notifications.SeverityError, To: "/system/health#database"}}, nil
	}
	// A query that fails, as on a PostgreSQL whose provider cannot load
	// the database's locale, tells nothing: no false alarm.
	if h.Health.Collation != nil {
		if c, err := h.Health.Collation(ctx); err == nil && c.Changed() {
			add(healthProblemJSON{Key: problemCollationVersion, Code: problemCollationVersion, Tone: notifications.SeverityWarning,
				To: "/system/health", Name: c.Database, Previous: c.Recorded, Version: c.Actual, Kind: c.Provider})
		}
	}

	for _, folder := range h.measuredFolders() {
		if folder.path == "" {
			continue
		}
		if free, used, _, ok := diskspace.Measure(folder.path); ok && lowOnSpace(free, used) {
			p := warning("disk:"+folder.name, problemDisk, "disks")
			p.Folder, p.Free = folder.name, &free
			add(p)
		}
	}
	// A folder the settings chose that could not be written into at
	// start, whose files the data folder's cache keeps until the next.
	for _, unwritable := range h.Health.Folders.Unwritable {
		p := warning("folder_unwritable:"+unwritable.Name, problemFolderUnwritable, "")
		p.To = workFolderAnchors[unwritable.Name]
		p.Folder, p.Path, p.Error = unwritable.Name, unwritable.Folder, unwritable.Err.Error()
		add(p)
	}
	// A folder the settings chose that Polyfin left as it is at start,
	// as it would have emptied files it did not make there: told while
	// the setting names that folder, another one applying at the next
	// start.
	settings := h.Accounts.Settings()
	chosen := map[string]string{"conversion": settings.ConversionFolder, "reading": settings.ReadingFolder, "cache": settings.CacheFolder}
	for _, occupied := range h.Health.Folders.Occupied {
		if chosen[occupied.Name] != occupied.Folder {
			continue
		}
		p := warning("folder_occupied:"+occupied.Name+":"+occupied.Holds, problemFolderOccupied, "")
		p.To = workFolderAnchors[occupied.Name]
		p.Folder, p.Path, p.Name = occupied.Name, occupied.Folder, occupied.Holds
		add(p)
	}

	// The server's addons, sources and guides come first, then each
	// user's own: those of addons, then of sources, then of guides.
	scopes, err := h.ownedScopes(ctx)
	if err != nil {
		return nil, err
	}
	var sources, guides []healthProblemJSON
	// The problem told of each group of addon copies, by its index in
	// problems: the copies after the first are counted in it.
	told := map[addonGroup]int{}
	for _, scope := range scopes {
		list, err := h.Addons.Addons(ctx, scope.Scope)
		if err != nil {
			return nil, err
		}
		if scope.Owner == nil {
			if p, ok := metadataLanguagesProblem(list); ok {
				add(p)
			}
		}
		for _, addon := range list {
			if !addon.Enabled {
				continue
			}
			if addon.Stremio() || addon.Eclipse() {
				if h.Health.Addons != nil {
					confined := addon.Confined(scope.Member)
					if p, ok := h.addonProblem(addon, scope, confined, hold); ok {
						group := addonGroup{base: stremio.BaseURL(addon.ManifestURL), confined: confined}
						if p.Until != nil {
							group.until = p.Until.UnixNano()
						}
						if i, ok := told[group]; ok {
							problems[i].Copies++
						} else {
							told[group] = len(problems)
							add(p)
						}
					}
				}
				if h.Health.SearchesLeaveOut != nil && h.Health.SearchesLeaveOut(addon.ID) {
					p := warning("search_late:"+addon.ID.String(), problemSearchLate, "addons")
					p.Name, p.Owner, p.Transient = addon.Name(), scope.Owner, true
					add(p)
				}
				continue
			}
			if addon.Local() {
				if h.Folders == nil {
					continue
				}
				folder, err := h.Folders.Folder(ctx, addon.ID)
				if err != nil {
					return nil, err
				}
				if folder.Error != "" {
					sources = append(sources, healthProblemJSON{Key: "folder:" + addon.ID.String(), Code: problemFolder,
						Tone: notifications.SeverityError, To: "/sources/shared/" + addon.ID.String(), Name: addon.Name(),
						Failure: folder.Error, Share: folder.Share})
				} else if folder.Unwatched != "" {
					sources = append(sources, healthProblemJSON{Key: "folder_unwatched:" + addon.ID.String(), Code: problemFolderUnwatched,
						Tone: notifications.SeverityWarning, To: "/sources/shared/" + addon.ID.String(), Name: addon.Name(),
						Failure: folder.Unwatched, Share: folder.Share})
				}
				if folder.SearchFailed > 0 {
					sources = append(sources, healthProblemJSON{Key: "folder_search:" + addon.ID.String(), Code: problemFolderSearch,
						Tone: notifications.SeverityWarning, To: "/sources/shared/" + addon.ID.String(), Name: addon.Name(),
						Addon: folder.SearchAddon, Failure: folder.SearchFailure})
				}
				if folder.NoSearch > 0 {
					sources = append(sources, healthProblemJSON{Key: "folder_no_search:" + addon.ID.String(), Code: problemFolderNoSearch,
						Tone: notifications.SeverityWarning, To: "/sources", Name: addon.Name()})
				}
				continue
			}
			if h.IPTV == nil {
				continue
			}
			source, err := h.IPTV.Source(ctx, scope.Scope, addon.ID)
			if err != nil {
				return nil, err
			}
			switch {
			case addon.Tuner() && (source.Error != "" || source.Tuner != nil && source.Tuner.Failure != ""):
				failure := "unreachable"
				if source.Error == "" {
					failure = source.Tuner.Failure
				}
				sources = append(sources, healthProblemJSON{Key: "tuner:" + addon.ID.String(), Code: problemTuner,
					Tone: notifications.SeverityWarning, To: "/sources/shared/" + addon.ID.String(), Name: addon.Name(), Failure: failure})
			case source.Error != "":
				p := warning("iptv:"+addon.ID.String(), problemIPTV, "iptv")
				p.Name, p.Owner = addon.Name(), scope.Owner
				sources = append(sources, p)
			}
			// Titles the metadata addons failed to describe more than once
			// in a row, while the source describes its titles: they are
			// tried again at a later description, once their wait passed.
			if addon.Kind != addons.KindXtream || !source.Options.Movies && !source.Options.Series {
				continue
			}
			failing, err := h.IPTV.FailingDescriptions(ctx, addon.ID)
			if err != nil {
				return nil, err
			}
			if failing > 0 {
				p := warning("iptv_descriptions:"+addon.ID.String(), problemIPTVDescriptions, "iptv")
				if scope.Owner == nil {
					p.To = "/sources/shared/" + addon.ID.String()
				}
				p.Name, p.Owner, p.Titles = addon.Name(), scope.Owner, failing
				sources = append(sources, p)
			}
		}
		libraries, err := h.Addons.Libraries(ctx, scope.Scope)
		if err != nil {
			return nil, err
		}
		for _, l := range libraries {
			if !slices.ContainsFunc(l.Guides, func(g addons.Guide) bool { return g.Error != "" }) {
				continue
			}
			p := warning("guide:"+l.AddonID.String()+":"+l.Catalog.Type+":"+l.Catalog.ID, problemGuide, "guides")
			p.Name, p.Owner = l.Catalog.Name, scope.Owner
			if l.Name != nil && *l.Name != "" {
				p.Name = *l.Name
			}
			guides = append(guides, p)
		}
	}

	if encoder := h.Health.Encoder; encoder != nil {
		if conversions, limit := encoder.Conversions(); limit > 0 && conversions >= limit {
			p := warning("conversions", problemConversionsFull, "transcoder")
			p.Transient = true
			add(p)
		}
	}
	if h.Health.NVIDIADriver != nil {
		if version := h.Health.NVIDIADriver(); version != "" {
			p := warning("nvidia_driver", problemNVIDIADriver, "transcoder")
			p.Name = version
			add(p)
		}
	}
	if h.Health.OlderDriverFFmpeg != nil {
		switch status := h.Health.OlderDriverFFmpeg(); status.State {
		case "failed", "unusable":
			p := warning("nvidia_older_ffmpeg", problemOlderDriverFFmpeg, "transcoder")
			p.Failure, p.Error = "download", status.Error
			if status.State == "unusable" {
				p.Failure = "encode"
			}
			add(p)
		}
	}
	if back := h.desktopRolledBack(); back != nil {
		p := warning("desktop_rolled_back:"+back.Version, problemDesktopRolledBack, "process")
		p.Name, p.Previous, p.Error = back.Version, back.Previous, back.Reason
		add(p)
	}
	if to := h.Health.MoveDataDirTo; to != "" {
		add(healthProblemJSON{Key: problemDataFolderTemporary, Code: problemDataFolderTemporary, Tone: notifications.SeverityWarning,
			To: "/system/health", Path: h.DataDir, MoveTo: to})
	}
	if fault := h.Health.DataFolderFault; fault != nil {
		p := healthProblemJSON{Key: problemDataFolderShared, Code: problemDataFolderShared, Tone: notifications.SeverityWarning,
			To: "/system/health", Path: fault.Dir, Failure: "mode", Command: fault.Command()}
		if fault.OtherOwner() {
			p.Failure = "owner"
		}
		add(p)
	}
	if h.ThemeCopier != nil && h.Accounts.Settings().WebTheme == accounts.WebThemeCustom {
		status, err := h.ThemeCopier.Status(ctx)
		if err != nil {
			return nil, err
		}
		if status.Copy != nil && status.InUse && len(status.Missing) > 0 {
			p := healthProblemJSON{Key: "theme_copy_missing:" + status.Copy.ID, Code: problemThemeCopyMissing, Tone: notifications.SeverityWarning,
				To: "/settings/web-player#theme-copy", Missing: len(status.Missing), Files: len(status.Copy.Files)}
			add(p)
		}
	}
	if h.Health.Thumbnails != nil {
		for _, paused := range h.Health.Thumbnails.Status().Paused {
			p := warning("thumbnails:"+paused.Host, problemThumbnailsPaused, "thumbnails")
			p.Host, p.Transient = paused.Host, true
			add(p)
		}
	}
	if h.Health.Cache != nil {
		for _, e := range h.Health.Cache.ErrorFiles() {
			p := warning("host_error_file:"+e.Host, problemHostErrorFile, "cache")
			p.Host, p.At = e.Host, &e.Since
			add(p)
		}
	}
	if h.Health.Proxies != nil {
		for _, address := range h.Health.Proxies.Unknown() {
			p := healthProblemJSON{Key: "unknown_proxy:" + address.String(), Code: problemUnknownProxy, Tone: notifications.SeverityWarning,
				To: "/settings/security#known-proxies", Address: address.String()}
			add(p)
		}
		for _, name := range h.Health.Proxies.Names() {
			if len(name.Addresses) == 0 {
				add(healthProblemJSON{Key: "proxy_name:" + name.Name, Code: problemProxyName, Tone: notifications.SeverityWarning,
					To: "/settings/security#known-proxies", Name: name.Name})
			}
		}
	}
	if h.Health.Discovery != nil {
		status := h.Health.Discovery()
		if status.Unavailable {
			add(healthProblemJSON{Key: "discovery:port", Code: problemDiscoveryPort, Tone: notifications.SeverityWarning,
				To: "/settings/general#local-discovery", Port: status.Port})
		}
		if status.ContainerAddress != "" {
			add(healthProblemJSON{Key: "discovery:address", Code: problemDiscoveryAddress, Tone: notifications.SeverityWarning,
				To: "/settings/general#local-address", Address: status.ContainerAddress})
		}
	}
	if h.Health.DLNA != nil {
		if status := h.Health.DLNA(); status.Unavailable {
			add(healthProblemJSON{Key: "dlna:port", Code: problemDLNAPort, Tone: notifications.SeverityWarning,
				To: "/settings/dlna#dlna", Port: status.Port})
		}
	}
	if h.Health.HTTPS != nil {
		problems = append(problems, httpsProblems(h.Health.HTTPS(), h.now())...)
	}
	if h.Health.Torrents != nil {
		// The route's check has Health's deadline. A WireGuard tunnel tells
		// its last check at once, the next running in the background: only
		// the first, for a server that does not answer, waits out that
		// deadline, and the admin app asks for the problems every few seconds.
		routeCtx, cancelRoute := context.WithTimeout(ctx, readyWait)
		status := h.Health.Torrents.Status(routeCtx)
		cancelRoute()
		if status.Enabled {
			if status.RouteError != nil {
				p := healthProblemJSON{Key: "torrents:route", Code: problemTorrentRoute, Tone: notifications.SeverityError,
					To: "/settings/torrents#torrent-route", Failure: "no_route"}
				var routeErr *torrent.RouteError
				if errors.As(status.RouteError, &routeErr) {
					p.Failure, p.Name = routeErr.Kind, routeErr.Route
				}
				if !status.RouteDownSince.IsZero() && status.Playing > 0 {
					// The torrents playing ride the outage out, for their grace.
					p.Grace = int(torrent.RouteGrace / time.Second)
				}
				add(p)
			} else if status.NoUDP {
				add(healthProblemJSON{Key: "torrents:udp", Code: problemTorrentUDP, Tone: notifications.SeverityWarning,
					To: "/settings/torrents#torrent-route", Name: h.Accounts.Settings().TorrentProxy})
			}
			if u := status.Unstarted; u != nil && status.RouteError == nil && h.now().Sub(status.UnstartedAt) < unstartedFor {
				failure, to := u.Why(), "/settings/torrents#torrent-route"
				if failure == "no_trackers" {
					// Trackers of the settings would be asked.
					to = "/settings/torrents#torrent-trackers"
				}
				add(healthProblemJSON{Key: "torrents:start", Code: problemTorrentStart, Tone: notifications.SeverityWarning,
					To: to, Failure: failure, Peers: newPeerCountsJSON(u)})
			}
			if stopped := status.Stopped; stopped != nil && status.RouteError == nil && h.now().Sub(status.StoppedAt) < routeStoppedFor {
				// While the route does not answer, its own problem tells it.
				at := status.StoppedAt
				p := healthProblemJSON{Key: "torrents:stopped", Code: problemTorrentStopped, Tone: notifications.SeverityWarning,
					To: "/settings/torrents#torrent-route", Failure: "route", At: &at}
				var routeErr *torrent.RouteError
				if errors.As(stopped, &routeErr) {
					p.Failure, p.Name = routeErr.Kind, routeErr.Route
				}
				add(p)
			}
		}
	}
	if h.Health.MissingLanguages != nil {
		// A language whose data can be downloaded has the Download button,
		// and tells why its last download failed.
		for _, l := range h.Health.MissingLanguages(ctx) {
			add(healthProblemJSON{Key: "subtitle_ocr_language:" + l.Language, Code: problemOCRLanguage, Tone: notifications.SeverityWarning,
				To: "/settings/conversion#subtitle-ocr", Name: ocrLanguageName(l.Language), File: l.Language + ".traineddata",
				Download: l.Downloadable, Error: l.Error})
		}
	}

	if h.Health.Secrets != nil {
		report, err := h.secretsReport(ctx)
		if err != nil {
			return nil, err
		}
		if len(report.Unreadable) > 0 {
			p := healthProblemJSON{Key: "secrets:unreadable", Code: problemSecretsUnreadable, Tone: notifications.SeverityError,
				To: "/system/health#secrets"}
			for _, unreadable := range report.Unreadable {
				p.Secrets = append(p.Secrets, newUnreadableJSON(unreadable))
			}
			add(p)
		}
		// Before the first secret too: whatever is saved next is stored as is.
		if !h.Health.SecretKey {
			add(warning("secrets:plaintext", problemSecretsPlaintext, "secrets"))
		}
	}

	backup, err := h.backupStatus(ctx)
	if err != nil {
		return nil, err
	}
	if backup != nil && backup.Problem {
		if backup.Error != "" {
			add(healthProblemJSON{Key: "backup", Code: problemBackupFailed, Tone: notifications.SeverityError, To: "/system/health#backups"})
		} else {
			add(warning("backup", problemBackupStale, "backups"))
		}
	}
	if backup != nil {
		for _, d := range backup.Destinations {
			switch {
			case d.Problem == nil:
			case *d.Problem == "failed":
				add(healthProblemJSON{Key: "backup_destination:" + d.ID, Code: problemDestinationFailed, Tone: notifications.SeverityError,
					To: "/system/health#backups", Name: d.Name})
			default:
				p := warning("backup_destination:"+d.ID, problemDestinationStale, "backups")
				p.Name = d.Name
				add(p)
			}
		}
	}
	problems = append(problems, sources...)
	problems = append(problems, guides...)
	leftovers, err := h.leftoverProblems(ctx)
	if err != nil {
		return nil, err
	}
	problems = append(problems, leftovers...)

	if h.Tasks != nil {
		for _, task := range h.Tasks.Tasks(language) {
			// A failed backup is told above, with what failed.
			if task.Key == "BackUpDatabase" && backup != nil && backup.Error != "" {
				continue
			}
			if task.Last != nil && task.Last.Status == tasks.Failed {
				add(healthProblemJSON{Key: "task:" + task.Key, Code: problemTask, Tone: notifications.SeverityWarning,
					To: "/system/schedule", Task: task.Name})
			}
		}
	}

	stopped, err := h.stoppedConnections(ctx)
	if err != nil {
		return nil, err
	}
	problems = append(problems, stopped...)

	slices.SortStableFunc(problems, func(a, b healthProblemJSON) int {
		return cmp.Compare(toneRank(a.Tone), toneRank(b.Tone))
	})
	return problems, nil
}

// addonGroup is the copies of an addon told as one problem: those that
// share the record of their requests (see stremio.Client.Health), its base
// URL and whether they are confined to public addresses, the server's and
// users' own copies that reach the same networks, and whose background
// requests pause alike: until, in Unix nanoseconds, is when the pause for
// their timeouts ends, 0 when none runs.
type addonGroup struct {
	base     string
	confined bool
	until    int64
}

const (
	// failuresToTell is how many requests in a row an addon fails before
	// Health tells it: a single failure, a passing refusal or a title the
	// addon cannot give, is not told, unless it came of a check by hand.
	failuresToTell = 2
	// failureTold is how long after its last failure an addon that no
	// request answered since is told: the hour over which Health counts
	// recent failures, and two failures make a run (see
	// stremio.FailureRun).
	failureTold = stremio.FailureRun
)

// addonProblem is the problem of addon, of scope, whose requests are
// confined to public addresses or not: its failure as addonFailing tells
// it, or as addonHeld does too when hold is set, or, while its server's
// background requests pause for its timeouts, that it did not answer in
// time, whatever it answered since but streams.
func (h *handler) addonProblem(addon addons.Addon, scope ownedScope, confined, hold bool) (healthProblemJSON, bool) {
	failure := ""
	if health, ok := h.Health.Addons.Health(addon.ManifestURL, confined); ok {
		failure = addonFailing(health, h.now())
		if failure == "" && hold && addonHeld(health) {
			failure = health.Failure
		}
	}
	var until *time.Time
	if h.Health.StreamsTimingOut != nil {
		if end, ok := h.Health.StreamsTimingOut(addon); ok {
			failure, until = stremio.FailureTimeout, &end
		}
	}
	if failure == "" {
		return healthProblemJSON{}, false
	}
	p := healthProblemJSON{Key: "addon:" + addon.ID.String(), Code: problemAddon, Tone: notifications.SeverityWarning,
		To: "/system/health#addons", Name: addon.Name(), Owner: scope.Owner, Failure: failure, Until: until}
	if until != nil && scope.Owner == nil {
		p.To = "/sources/shared/" + addon.ID.String()
	}
	return p, true
}

// addonFailing is the failure of an addon Health tells at now, from the
// record of its requests, empty when none: that of its last request once
// failuresToTell failed in a row, or a check by hand did, for failureTold
// after it, and its refusal for its rate as long as the wait its server
// asked for runs. The other addons of that server wait too, untold: their
// details say until when (see addonHealthJSON.CatalogsWaitUntil).
func addonFailing(health stremio.Health, now time.Time) string {
	switch {
	case health.Failure == "":
		return ""
	case health.Failure == stremio.FailureRateLimited && !health.CatalogsWaitUntil.IsZero():
		return health.Failure
	case health.FailuresInRow < failuresToTell && !health.ByHand:
		return ""
	case now.Sub(health.LastFailure) > failureTold:
		return ""
	}
	return health.Failure
}

// addonHeld reports whether an addon that addonFailing no longer tells,
// as it failed past failureTold, still fails as when it was told: no
// request went through since a run of failuresToTell failures, or a check
// by hand, told it. Notifications keep telling it, so that it is not told
// solved, then found again at its next failures, while nothing changed.
func addonHeld(health stremio.Health) bool {
	return health.Failure != "" && (health.MostInRow >= failuresToTell || health.CheckFailed)
}

// toneRank orders errors before warnings.
func toneRank(tone string) int {
	if tone == notifications.SeverityError {
		return 0
	}
	return 1
}

// metadataLanguagesProblem tells, from the server's addons, when every
// enabled metadata addon among them has a language: they then describe
// titles in their language for every user, whatever the user's (see
// library's languages.go). It opens the first one's page.
func metadataLanguagesProblem(list []addons.Addon) (healthProblemJSON, bool) {
	var first *addons.Addon
	for i, addon := range list {
		if !addon.Enabled || !addon.Stremio() || !addon.Manifest.HasResource("meta") {
			continue
		}
		if addon.Language == "" {
			return healthProblemJSON{}, false
		}
		if first == nil {
			first = &list[i]
		}
	}
	if first == nil {
		return healthProblemJSON{}, false
	}
	return healthProblemJSON{Key: "metadata_languages", Code: problemMetadataLanguages, Tone: notifications.SeverityWarning,
		To: "/sources/shared/" + first.ID.String(), Name: first.Name()}, true
}

// stoppedConnections lists the app connections and tracking services that
// stopped, the apps or services having refused what Polyfin kept, by user
// name, then app or service. Each opens its user's page.
func (h *handler) stoppedConnections(ctx context.Context) ([]healthProblemJSON, error) {
	var stopped []healthProblemJSON
	add := func(user accounts.ID, name, kind, service string) {
		stopped = append(stopped, healthProblemJSON{Key: "connection_stopped:" + kind + ":" + service + ":" + user.String(),
			Code: problemConnectionStopped, Tone: notifications.SeverityWarning, To: "/users/" + user.String(), Transient: true,
			Name: service, Owner: &ownerJSON{ID: user.String(), Name: name}, Kind: kind})
	}
	if h.AppImport != nil {
		apps, err := h.AppImport.Stopped(ctx)
		if err != nil {
			return nil, err
		}
		for _, c := range apps {
			add(c.User, c.UserName, notifications.ConnectionApp, c.App)
		}
	}
	if h.Trackers != nil {
		services, err := h.Trackers.Stopped(ctx)
		if err != nil {
			return nil, err
		}
		for _, c := range services {
			add(c.User, c.UserName, notifications.ConnectionTracking, c.Service)
		}
	}
	slices.SortStableFunc(stopped, func(a, b healthProblemJSON) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Owner.Name), strings.ToLower(b.Owner.Name)), cmp.Compare(a.Owner.ID, b.Owner.ID),
			cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name))
	})
	return stopped, nil
}

// HealthProblems returns what finds, for notifications, the problems System
// › Health shows, named in the server language, but for the transient ones:
// those that come and go with the load, and the stopped connections, which
// their own event tells. An addon Health no longer tells an hour after its
// last failure is kept while its failures go on (see addonHeld).
func HealthProblems(options Options) func(context.Context) ([]notifications.Problem, error) {
	h := &handler{Options: options, now: time.Now}
	if options.Now != nil {
		h.now = options.Now
	}
	return func(ctx context.Context) ([]notifications.Problem, error) {
		language := h.Accounts.Settings().Language
		found, err := h.healthProblems(ctx, language, true)
		if err != nil {
			return nil, err
		}
		problems := []notifications.Problem{}
		for _, p := range found {
			if !p.Transient {
				problems = append(problems, notifications.Problem{Key: p.Key, Severity: p.Tone, Text: p.text(language), Page: p.To})
			}
		}
		return problems, nil
	}
}

// addonFailures name the failures of addons' requests, as System › Health
// names them.
var addonFailures = map[string]i18n.Text{
	"unreachable":      {"could not be reached", "injoignable", "war nicht erreichbar", "no se pudo contactar", "non è raggiungibile", "não pôde ser acessado"},
	"timeout":          {"did not answer in time", "n’a pas répondu à temps", "hat nicht rechtzeitig geantwortet", "no respondió a tiempo", "non ha risposto in tempo", "não respondeu a tempo"},
	"private_network":  {"is on a local network", "est sur un réseau local", "befindet sich in einem lokalen Netzwerk", "está en una red local", "si trova su una rete locale", "está em uma rede local"},
	"rate_limited":     {"asked to slow down (too many requests)", "a demandé de ralentir (trop de requêtes)", "hat um Verlangsamung gebeten (zu viele Anfragen)", "pidió reducir el ritmo (demasiadas solicitudes)", "ha chiesto di rallentare (troppe richieste)", "pediu para diminuir o ritmo (requisições demais)"},
	"server_error":     {"answered with a server error", "a répondu par une erreur serveur", "hat mit einem Serverfehler geantwortet", "respondió con un error del servidor", "ha risposto con un errore del server", "respondeu com um erro do servidor"},
	"http_error":       {"refused the request", "a refusé la requête", "hat die Anfrage abgelehnt", "rechazó la solicitud", "ha rifiutato la richiesta", "recusou a requisição"},
	"invalid_response": {"sent an answer too large", "a envoyé une réponse trop grande", "hat eine zu große Antwort gesendet", "envió una respuesta demasiado grande", "ha inviato una risposta troppo grande", "enviou uma resposta grande demais"},
}

// searchFailures name the failures of search catalogs' requests, as the
// folder pages name them: an answer that could not be read is too large
// or not of the expected form.
var searchFailures = map[string]i18n.Text{
	"unreachable":      {"could not be reached", "est injoignable", "war nicht erreichbar", "no se pudo contactar", "non è raggiungibile", "não pôde ser acessado"},
	"timeout":          {"did not answer in time", "n’a pas répondu à temps", "hat nicht rechtzeitig geantwortet", "no respondió a tiempo", "non ha risposto in tempo", "não respondeu a tempo"},
	"private_network":  {"is on a local network", "est sur un réseau local", "befindet sich in einem lokalen Netzwerk", "está en una red local", "si trova su una rete locale", "está em uma rede local"},
	"rate_limited":     {"asked to slow down (too many requests)", "a demandé de ralentir (trop de requêtes)", "hat um Verlangsamung gebeten (zu viele Anfragen)", "pidió reducir el ritmo (demasiadas solicitudes)", "ha chiesto di rallentare (troppe richieste)", "pediu para diminuir o ritmo (requisições demais)"},
	"server_error":     {"answered with a server error", "a répondu par une erreur serveur", "hat mit einem Serverfehler geantwortet", "respondió con un error del servidor", "ha risposto con un errore del server", "respondeu com um erro do servidor"},
	"http_error":       {"refused the request", "a refusé la requête", "hat die Anfrage abgelehnt", "rechazó la solicitud", "ha rifiutato la richiesta", "recusou a requisição"},
	"invalid_response": {"sent an answer Polyfin cannot read", "a envoyé une réponse que Polyfin ne sait pas lire", "hat eine Antwort gesendet, die Polyfin nicht lesen kann", "envió una respuesta que Polyfin no puede leer", "ha inviato una risposta che Polyfin non riesce a leggere", "enviou uma resposta que o Polyfin não consegue ler"},
}

// diskFolders name the folders whose disks are measured.
var diskFolders = map[string]i18n.Text{
	"cache":      {"cache", "du cache", "den Cache", "la caché", "la cache", "o cache"},
	"conversion": {"conversion folder", "de conversion", "den Konvertierungsordner", "la carpeta de conversión", "la cartella di conversione", "a pasta de conversão"},
	"reading":    {"files being read", "des fichiers en cours de lecture", "die gelesenen Dateien", "los archivos en lectura", "i file in lettura", "os arquivos em leitura"},
	"recordings": {"recordings", "des enregistrements", "die Aufnahmen", "las grabaciones", "le registrazioni", "as gravações"},
	"backups":    {"backups", "des sauvegardes", "die Backups", "las copias de seguridad", "i backup", "os backups"},
}

// workFolders name the folders of the settings a folder_unwritable
// problem tells, at the start of a sentence, and workFolderAnchors are
// where the admin app sets them.
var (
	workFolders = map[string]i18n.Text{
		"conversion": {"The conversion folder", "Le dossier de conversion", "Der Konvertierungsordner", "La carpeta de conversión", "La cartella di conversione", "A pasta de conversão"},
		"reading": {"The folder for files being read", "Le dossier des fichiers en cours de lecture", "Der Ordner für gelesene Dateien", "La carpeta de archivos en lectura",
			"La cartella dei file in lettura", "A pasta de arquivos em leitura"},
		"cache": {"The cache folder", "Le dossier du cache", "Der Cache-Ordner", "La carpeta de caché", "La cartella della cache", "A pasta de cache"},
	}
	workFolderAnchors = map[string]string{
		"conversion": "/settings/conversion#conversion-folder",
		"reading":    "/settings/playback#reading-folder",
		"cache":      "/settings/general#cache-folder",
	}
)

// text tells a problem notifications send in a server language. The
// transient ones are never sent: they have none.
func (p healthProblemJSON) text(language string) string {
	say := func(text i18n.Text, args ...any) string {
		return fmt.Sprintf(text.In(language), args...)
	}
	name := p.Name
	if p.Owner != nil {
		name = say(i18n.Text{"%s (%s’s addons)", "%s (Addons de %s)", "%s (Add-ons von %s)", "%s (Extensiones de %s)", "%s (Add-on di %s)", "%s (Complementos de %s)"},
			p.Name, p.Owner.Name)
	}
	switch p.Code {
	case problemDatabase:
		return say(i18n.Text{"The database does not answer.", "La base de données ne répond pas.", "Die Datenbank antwortet nicht.", "La base de datos no responde.", "Il database non risponde.", "O banco de dados não responde."})
	case problemDisk:
		return say(i18n.Text{"Little space left for the %s: %s free.", "Il reste peu de place pour le dossier %s\u202f: %s libres.",
			"Wenig Speicherplatz für %s: %s frei.", "Queda poco espacio para %s: %s libres.", "Poco spazio rimasto per %s: %s liberi.", "Pouco espaço restante para %s: %s livres."},
			diskFolders[p.Folder].In(language), gigabytes(*p.Free, language))
	case problemAddon:
		// The other copies of its address are counted after its name, apart
		// from the sentence, whose subject stays the addon.
		if p.Copies == 1 {
			name = say(i18n.Text{"%s (and 1 other copy)", "%s (et 1 autre copie)", "%s (und 1 weitere Kopie)", "%s (y 1 copia más)", "%s (e 1 altra copia)", "%s (e mais 1 cópia)"}, name)
		} else if p.Copies > 1 {
			name = say(i18n.Text{"%s (and %d other copies)", "%s (et %d autres copies)", "%s (und %d weitere Kopien)", "%s (y %d copias más)", "%s (e altre %d copie)", "%s (e mais %d cópias)"},
				name, p.Copies)
		}
		if p.Until != nil {
			return say(i18n.Text{"%s does not answer in time when asked for versions: Polyfin’s background requests to its server pause until %s. Plays still ask it. " +
				"If it gathers other addons’ versions, turn off the one that no longer answers there, or shorten how long it waits for them; otherwise turn it off.",
				"%s ne répond pas à temps quand on lui demande des versions\u202f: les requêtes de Polyfin en arrière-plan vers son serveur sont suspendues jusqu’à %s. Les lectures l’interrogent toujours. " +
					"S’il rassemble les versions d’autres addons, désactivez-y celui qui ne répond plus, ou raccourcissez le temps qu’il leur accorde\u202f; sinon, désactivez-le.",
				"%s antwortet nicht rechtzeitig auf Anfragen nach Versionen: Polyfins Hintergrundanfragen an seinen Server pausieren bis %s. Wiedergaben fragen es weiterhin. " +
					"Wenn es die Versionen anderer Add-ons sammelt, schalte dort das ab, das nicht mehr antwortet, oder verkürze, wie lange es auf sie wartet; sonst schalte es ab.",
				"%s no responde a tiempo cuando se le piden versiones: las solicitudes en segundo plano de Polyfin a su servidor se pausan hasta las %s. Las reproducciones siguen consultándola. " +
					"Si reúne las versiones de otras extensiones, desactive allí la que ya no responde o acorte el tiempo que las espera; si no, desactívela.",
				"%s non risponde in tempo quando gli si chiedono le versioni: le richieste in background di Polyfin al suo server sono in pausa fino alle %s. Le riproduzioni lo interrogano comunque. " +
					"Se raccoglie le versioni di altri add-on, disattiva lì quello che non risponde più o accorcia il tempo che li attende; altrimenti disattivalo.",
				"%s não responde a tempo quando versões são pedidas: as requisições em segundo plano do Polyfin ao servidor dele estão pausadas até as %s. As reproduções continuam consultando-o. " +
					"Se ele reúne as versões de outros complementos, desative nele o que não responde mais ou encurte o tempo que ele espera por eles; caso contrário, desative-o."},
				name, p.Until.Local().Format("15:04"))
		}
		failure, known := addonFailures[p.Failure]
		if !known {
			return say(i18n.Text{"%s: %s", "%s\u202f: %s", "%s: %s", "%s: %s", "%s: %s", "%s: %s"}, name, p.Failure)
		}
		return say(i18n.Text{"%s: %s", "%s\u202f: %s", "%s: %s", "%s: %s", "%s: %s", "%s: %s"}, name, failure.In(language))
	case problemIPTV:
		return say(i18n.Text{"%s: the last channel list download failed.", "%s\u202f: le dernier téléchargement de la liste a échoué.", "%s: Der letzte Download der Kanalliste ist fehlgeschlagen.", "%s: ha fallado la última descarga de la lista de canales.", "%s: l’ultimo download dell’elenco canali non è riuscito.", "%s: o último download da lista de canais falhou."}, name)
	case problemIPTVDescriptions:
		if p.Titles == 1 {
			return say(i18n.Text{"%s: 1 title could not be described with the metadata addons, several times in a row. It is tried again at a later description, once its wait has passed.",
				"%s\u202f: 1 titre n’a pas pu être décrit par les addons de métadonnées, plusieurs fois de suite. Il est réessayé à une prochaine description, une fois son délai passé.",
				"%s: 1 Titel konnte mehrmals hintereinander nicht mit den Metadaten-Add-ons beschrieben werden. Er wird bei einer späteren Beschreibung erneut versucht, sobald seine Wartezeit abgelaufen ist.",
				"%s: 1 título no se ha podido describir con las extensiones de metadatos, varias veces seguidas. Se volverá a intentar en una descripción posterior, una vez pasada su espera.",
				"%s: 1 titolo non è stato descritto dagli add-on dei metadati, più volte di seguito. Verrà riprovato in una descrizione successiva, trascorsa la sua attesa.",
				"%s: 1 título não pôde ser descrito pelos complementos de metadados, várias vezes seguidas. Ele será tentado de novo em uma descrição posterior, passada a sua espera."}, name)
		}
		return say(i18n.Text{"%s: %d titles could not be described with the metadata addons, several times in a row. They are tried again at a later description, once their wait has passed.",
			"%s\u202f: %d titres n’ont pas pu être décrits par les addons de métadonnées, plusieurs fois de suite. Ils sont réessayés à une prochaine description, une fois leur délai passé.",
			"%s: %d Titel konnten mehrmals hintereinander nicht mit den Metadaten-Add-ons beschrieben werden. Sie werden bei einer späteren Beschreibung erneut versucht, sobald ihre Wartezeit abgelaufen ist.",
			"%s: %d títulos no se han podido describir con las extensiones de metadatos, varias veces seguidas. Se volverán a intentar en una descripción posterior, una vez pasada su espera.",
			"%s: %d titoli non sono stati descritti dagli add-on dei metadati, più volte di seguito. Verranno riprovati in una descrizione successiva, trascorsa la loro attesa.",
			"%s: %d títulos não puderam ser descritos pelos complementos de metadados, várias vezes seguidas. Eles serão tentados de novo em uma descrição posterior, passada a sua espera."},
			name, p.Titles)
	case problemTuner:
		if p.Failure == "unreachable" {
			return say(i18n.Text{"%s: the tuner does not answer.", "%s\u202f: le tuner ne répond pas.", "%s: Der Tuner antwortet nicht.", "%s: el sintonizador no responde.", "%s: il sintonizzatore non risponde.", "%s: o sintonizador não responde."}, name)
		}
		return say(i18n.Text{"%s: the tuner failed to play a channel.", "%s\u202f: le tuner n’a pas pu lire une chaîne.", "%s: Der Tuner konnte einen Kanal nicht abspielen.", "%s: el sintonizador no ha podido reproducir un canal.", "%s: il sintonizzatore non è riuscito a riprodurre un canale.", "%s: o sintonizador não conseguiu reproduzir um canal."}, name)
	case problemFolder:
		switch {
		case p.Failure == "unreachable":
			return say(i18n.Text{"%s: Polyfin cannot reach this network share.", "%s\u202f: Polyfin ne peut pas joindre ce partage réseau.", "%s: Polyfin kann diese Netzwerkfreigabe nicht erreichen.", "%s: Polyfin no puede acceder a este recurso compartido de red.", "%s: Polyfin non riesce a raggiungere questa condivisione di rete.", "%s: o Polyfin não consegue acessar este compartilhamento de rede."}, name)
		case p.Failure == "refused":
			return say(i18n.Text{"%s: the network share refuses Polyfin’s user or password.",
				"%s\u202f: le partage réseau refuse l’utilisateur ou le mot de passe de Polyfin.", "%s: Die Netzwerkfreigabe lehnt den Benutzer oder das Passwort von Polyfin ab.", "%s: el recurso compartido de red rechaza el usuario o la contraseña de Polyfin.", "%s: la condivisione di rete rifiuta l’utente o la password di Polyfin.", "%s: o compartilhamento de rede recusa o usuário ou a senha do Polyfin."}, name)
		case p.Failure == "too_deep" || p.Failure == "too_many_folders" || p.Failure == "too_many_files" || p.Failure == "listing_too_large":
			return say(i18n.Text{"%s: this network share holds more than Polyfin reads in one scan. Its page tells which limit it met.",
				"%s\u202f: ce partage réseau contient plus que ce que Polyfin lit en une analyse. Sa page indique la limite atteinte.",
				"%s: Diese Netzwerkfreigabe enthält mehr, als Polyfin in einem Scan liest. Ihre Seite nennt das erreichte Limit.",
				"%s: este recurso compartido de red contiene más de lo que Polyfin lee en un escaneo. Su página indica el límite alcanzado.",
				"%s: questa condivisione di rete contiene più di quanto Polyfin legga in una scansione. La sua pagina indica il limite raggiunto.",
				"%s: este compartilhamento de rede contém mais do que o Polyfin lê em um rastreamento. A página dele indica o limite atingido."}, name)
		case p.Failure == "too_slow":
			return say(i18n.Text{"%s: a scan of this network share lasted more than 12 hours and was stopped. The next scan goes on from there.",
				"%s\u202f: une analyse de ce partage réseau a duré plus de 12 heures et a été arrêtée. La prochaine analyse reprend à partir de là.",
				"%s: Ein Scan dieser Netzwerkfreigabe dauerte länger als 12 Stunden und wurde angehalten. Der nächste Scan macht dort weiter.",
				"%s: un escaneo de este recurso compartido de red duró más de 12 horas y se detuvo. El próximo escaneo continúa desde ahí.",
				"%s: una scansione di questa condivisione di rete è durata più di 12 ore ed è stata interrotta. La prossima scansione riprende da lì.",
				"%s: um rastreamento deste compartilhamento de rede durou mais de 12 horas e foi interrompido. O próximo rastreamento continua a partir daí."}, name)
		case p.Share != "":
			return say(i18n.Text{"%s: Polyfin cannot read this network share. Check its address, and that its user may read it.",
				"%s\u202f: Polyfin ne peut pas lire ce partage réseau. Vérifiez son adresse, et que son utilisateur peut le lire.", "%s: Polyfin kann diese Netzwerkfreigabe nicht lesen. Prüfe ihre Adresse und ob ihr Benutzer sie lesen darf.", "%s: Polyfin no puede leer este recurso compartido de red. Compruebe su dirección y que su usuario tiene permiso de lectura.", "%s: Polyfin non riesce a leggere questa condivisione di rete. Verifica il suo indirizzo e che il suo utente possa leggerla.", "%s: o Polyfin não consegue ler este compartilhamento de rede. Verifique o endereço dele e se o usuário dele tem permissão de leitura."}, name)
		}
		return say(i18n.Text{"%s: Polyfin cannot read this local folder. Check that it is mounted and readable by user 65532.",
			"%s\u202f: Polyfin ne peut pas lire ce dossier local. Vérifiez qu’il est monté et lisible par l’utilisateur 65532.", "%s: Polyfin kann diesen lokalen Ordner nicht lesen. Prüfe, ob er eingehängt und für den Benutzer 65532 lesbar ist.", "%s: Polyfin no puede leer esta carpeta local. Compruebe que está montada y que el usuario 65532 puede leerla.", "%s: Polyfin non riesce a leggere questa cartella locale. Verifica che sia montata e leggibile dall’utente 65532.", "%s: o Polyfin não consegue ler esta pasta local. Verifique se ela está montada e pode ser lida pelo usuário 65532."}, name)
	case problemFolderUnwatched:
		if p.Share != "" {
			switch p.Failure {
			case "unreachable":
				return say(i18n.Text{"%s: Polyfin cannot watch this network share for changes: it cannot be reached. " +
					"It is scanned on its schedule, and again once it answers.",
					"%s\u202f: Polyfin ne peut pas surveiller les changements de ce partage réseau\u202f: il est injoignable. " +
						"Il est analysé selon sa planification, et de nouveau dès qu’il répond.", "%s: Polyfin kann diese Netzwerkfreigabe nicht auf Änderungen überwachen: Sie ist nicht erreichbar. Sie wird nach ihrem Zeitplan gescannt und erneut, sobald sie antwortet.", "%s: Polyfin no puede vigilar los cambios de este recurso compartido de red: no se puede acceder a él. Se escanea según su programación, y de nuevo en cuanto responda.", "%s: Polyfin non riesce a monitorare le modifiche di questa condivisione di rete: non è raggiungibile. Viene scansionata secondo la sua pianificazione e di nuovo non appena risponde.", "%s: o Polyfin não consegue monitorar alterações neste compartilhamento de rede: ele está inacessível. Ele é rastreado conforme o agendamento e novamente assim que responder."}, name)
			case "refused":
				return say(i18n.Text{"%s: Polyfin cannot watch this network share for changes: it refuses Polyfin’s user or password. " +
					"Check them, and enter them again.",
					"%s\u202f: Polyfin ne peut pas surveiller les changements de ce partage réseau\u202f: il refuse l’utilisateur ou le mot de passe de Polyfin. " +
						"Vérifiez-les, et saisissez-les à nouveau.", "%s: Polyfin kann diese Netzwerkfreigabe nicht auf Änderungen überwachen: Sie lehnt den Benutzer oder das Passwort von Polyfin ab. Prüfe beides und gib es erneut ein.", "%s: Polyfin no puede vigilar los cambios de este recurso compartido de red: rechaza el usuario o la contraseña de Polyfin. Compruébelos e introdúzcalos de nuevo.", "%s: Polyfin non riesce a monitorare le modifiche di questa condivisione di rete: rifiuta l’utente o la password di Polyfin. Verificali e inseriscili di nuovo.", "%s: o Polyfin não consegue monitorar alterações neste compartilhamento de rede: ele recusa o usuário ou a senha do Polyfin. Verifique-os e digite-os novamente."}, name)
			}
			return say(i18n.Text{"%s: Polyfin cannot watch this network share for changes. It is still scanned on its schedule.",
				"%s\u202f: Polyfin ne peut pas surveiller les changements de ce partage réseau. Il est toujours analysé selon sa planification.", "%s: Polyfin kann diese Netzwerkfreigabe nicht auf Änderungen überwachen. Sie wird weiterhin nach ihrem Zeitplan gescannt.", "%s: Polyfin no puede vigilar los cambios de este recurso compartido de red. Se sigue escaneando según su programación.", "%s: Polyfin non riesce a monitorare le modifiche di questa condivisione di rete. Viene comunque scansionata secondo la sua pianificazione.", "%s: o Polyfin não consegue monitorar alterações neste compartilhamento de rede. Ele continua sendo rastreado conforme o agendamento."}, name)
		}
		switch p.Failure {
		case "watch_limit":
			return say(i18n.Text{"%s: Polyfin cannot watch this local folder for changes: the system’s limit of watched folders is reached. " +
				"It is still scanned on its schedule. Raise fs.inotify.max_user_watches on the host.",
				"%s\u202f: Polyfin ne peut pas surveiller les changements de ce dossier local\u202f: la limite de dossiers surveillés du système est atteinte. " +
					"Il est toujours analysé selon sa planification. Augmentez fs.inotify.max_user_watches sur l’hôte.", "%s: Polyfin kann diesen lokalen Ordner nicht auf Änderungen überwachen: Das Systemlimit für überwachte Ordner ist erreicht. Er wird weiterhin nach seinem Zeitplan gescannt. Erhöhe fs.inotify.max_user_watches auf dem Host.", "%s: Polyfin no puede vigilar los cambios de esta carpeta local: se ha alcanzado el límite de carpetas vigiladas del sistema. Se sigue escaneando según su programación. Aumente fs.inotify.max_user_watches en el host.", "%s: Polyfin non riesce a monitorare le modifiche di questa cartella locale: è stato raggiunto il limite di cartelle monitorate del sistema. Viene comunque scansionata secondo la sua pianificazione. Aumenta fs.inotify.max_user_watches sull’host.", "%s: o Polyfin não consegue monitorar alterações nesta pasta local: o limite de pastas monitoradas do sistema foi atingido. Ela continua sendo rastreada conforme o agendamento. Aumente fs.inotify.max_user_watches no host."}, name)
		case "instance_limit":
			return say(i18n.Text{"%s: Polyfin cannot watch this local folder for changes: the system’s limit of watchers or of open files is reached. " +
				"It is still scanned on its schedule. Raise fs.inotify.max_user_instances on the host, or the container’s limit of open files.",
				"%s\u202f: Polyfin ne peut pas surveiller les changements de ce dossier local\u202f: la limite d’observateurs ou de fichiers ouverts du système est atteinte. " +
					"Il est toujours analysé selon sa planification. Augmentez fs.inotify.max_user_instances sur l’hôte, ou la limite de fichiers ouverts du conteneur.", "%s: Polyfin kann diesen lokalen Ordner nicht auf Änderungen überwachen: Das Systemlimit für Überwachungsinstanzen oder offene Dateien ist erreicht. Er wird weiterhin nach seinem Zeitplan gescannt. Erhöhe fs.inotify.max_user_instances auf dem Host oder das Limit für offene Dateien des Containers.", "%s: Polyfin no puede vigilar los cambios de esta carpeta local: se ha alcanzado el límite de observadores o de archivos abiertos del sistema. Se sigue escaneando según su programación. Aumente fs.inotify.max_user_instances en el host, o el límite de archivos abiertos del contenedor.", "%s: Polyfin non riesce a monitorare le modifiche di questa cartella locale: è stato raggiunto il limite di osservatori o di file aperti del sistema. Viene comunque scansionata secondo la sua pianificazione. Aumenta fs.inotify.max_user_instances sull’host, oppure il limite di file aperti del container.", "%s: o Polyfin não consegue monitorar alterações nesta pasta local: o limite de monitores ou de arquivos abertos do sistema foi atingido. Ela continua sendo rastreada conforme o agendamento. Aumente fs.inotify.max_user_instances no host, ou o limite de arquivos abertos do contêiner."}, name)
		case "open_files_limit":
			return say(i18n.Text{"%s: Polyfin cannot watch this local folder for changes: the system’s limit of open files is reached, as macOS watches each folder and file through one. " +
				"It is still scanned on its schedule. Raise kern.maxfilesperproc and kern.maxfiles with sysctl.",
				"%s\u202f: Polyfin ne peut pas surveiller les changements de ce dossier local\u202f: la limite de fichiers ouverts du système est atteinte, macOS surveillant chaque dossier et fichier par l’un d’eux. " +
					"Il est toujours analysé selon sa planification. Augmentez kern.maxfilesperproc et kern.maxfiles avec sysctl.", "%s: Polyfin kann diesen lokalen Ordner nicht auf Änderungen überwachen: Das Systemlimit für offene Dateien ist erreicht, da macOS jeden Ordner und jede Datei über eine offene Datei überwacht. Er wird weiterhin nach seinem Zeitplan gescannt. Erhöhe kern.maxfilesperproc und kern.maxfiles mit sysctl.", "%s: Polyfin no puede vigilar los cambios de esta carpeta local: se ha alcanzado el límite de archivos abiertos del sistema, ya que macOS vigila cada carpeta y archivo mediante uno. Se sigue escaneando según su programación. Aumente kern.maxfilesperproc y kern.maxfiles con sysctl.", "%s: Polyfin non riesce a monitorare le modifiche di questa cartella locale: è stato raggiunto il limite di file aperti del sistema, poiché macOS monitora ogni cartella e ogni file tramite uno di essi. Viene comunque scansionata secondo la sua pianificazione. Aumenta kern.maxfilesperproc e kern.maxfiles con sysctl.", "%s: o Polyfin não consegue monitorar alterações nesta pasta local: o limite de arquivos abertos do sistema foi atingido, pois o macOS monitora cada pasta e arquivo por meio de um deles. Ela continua sendo rastreada conforme o agendamento. Aumente kern.maxfilesperproc e kern.maxfiles com sysctl."}, name)
		}
		return say(i18n.Text{"%s: Polyfin cannot watch this local folder for changes. It is still scanned on its schedule.",
			"%s\u202f: Polyfin ne peut pas surveiller les changements de ce dossier local. Il est toujours analysé selon sa planification.", "%s: Polyfin kann diesen lokalen Ordner nicht auf Änderungen überwachen. Er wird weiterhin nach seinem Zeitplan gescannt.", "%s: Polyfin no puede vigilar los cambios de esta carpeta local. Se sigue escaneando según su programación.", "%s: Polyfin non riesce a monitorare le modifiche di questa cartella locale. Viene comunque scansionata secondo la sua pianificazione.", "%s: o Polyfin não consegue monitorar alterações nesta pasta local. Ela continua sendo rastreada conforme o agendamento."}, name)
	case problemFolderSearch:
		why := ""
		if failure, known := searchFailures[p.Failure]; known && p.Addon != "" {
			why = say(i18n.Text{" (%s: %s)", " (%s\u202f: %s)", " (%s: %s)", " (%s: %s)", " (%s: %s)", " (%s: %s)"}, p.Addon, failure.In(language))
		} else if p.Addon != "" {
			why = " (" + p.Addon + ")"
		}
		return say(i18n.Text{"%s: the titles of its files could not be searched%s. They stay unmatched until a search goes through, which Polyfin tries again on its own, after a few minutes, then less often.",
			"%s\u202f: les titres de ses fichiers n’ont pas pu être recherchés%s. Ils restent non associés jusqu’à ce qu’une recherche aboutisse, ce que Polyfin réessaie de lui-même, après quelques minutes, puis moins souvent.",
			"%s: Die Titel seiner Dateien konnten nicht gesucht werden%s. Sie bleiben nicht zugeordnet, bis eine Suche gelingt, was Polyfin von selbst erneut versucht, erst nach ein paar Minuten, dann seltener.",
			"%s: no se pudieron buscar los títulos de sus archivos%s. Siguen sin asociar hasta que una búsqueda salga bien, lo que Polyfin vuelve a intentar por sí solo, al cabo de unos minutos y luego con menos frecuencia.",
			"%s: non è stato possibile cercare i titoli dei suoi file%s. Restano non associati finché una ricerca non va a buon fine, cosa che Polyfin riprova da solo, dopo qualche minuto, poi meno spesso.",
			"%s: não foi possível pesquisar os títulos dos arquivos%s. Eles continuam sem associação até que uma pesquisa dê certo, o que o Polyfin tenta de novo sozinho, depois de alguns minutos e, então, com menos frequência."},
			name, why)
	case problemFolderNoSearch:
		return say(i18n.Text{"%s: no addon of the server describes and searches the titles of its files, so they stay unmatched. Add one under Content › Sources: users’ own addons, under My sources, do not count.",
			"%s\u202f: aucun addon du serveur ne décrit ni ne recherche les titres de ses fichiers, qui restent donc non associés. Ajoutez-en un dans Contenu › Sources\u202f: les addons propres aux utilisateurs, dans Mes sources, ne comptent pas.",
			"%s: Kein Add-on des Servers beschreibt und sucht die Titel seiner Dateien, daher bleiben sie nicht zugeordnet. Füge eines unter Inhalte › Quellen hinzu: Die eigenen Add-ons der Benutzer unter „Meine Quellen“ zählen nicht.",
			"%s: ninguna extensión del servidor describe ni busca los títulos de sus archivos, así que siguen sin asociar. Añada una en Contenido › Fuentes: las extensiones propias de los usuarios, en Mis fuentes, no cuentan.",
			"%s: nessun add-on del server descrive e cerca i titoli dei suoi file, che quindi restano non associati. Aggiungine uno in Contenuti › Origini: gli add-on personali degli utenti, in Le mie origini, non contano.",
			"%s: nenhum complemento do servidor descreve e pesquisa os títulos dos arquivos, então eles continuam sem associação. Adicione um em Conteúdo › Fontes: os complementos próprios dos usuários, em Minhas fontes, não contam."}, name)
	case problemGuide:
		return say(i18n.Text{"%s: the last programme guide fetch failed.", "%s\u202f: la dernière récupération du guide a échoué.", "%s: Der letzte Abruf des Fernsehprogramms ist fehlgeschlagen.", "%s: ha fallado la última obtención de la guía de programación.", "%s: l’ultimo recupero della guida TV non è riuscito.", "%s: a última obtenção do guia de programação falhou."}, name)
	case problemSecretsUnreadable:
		if len(p.Secrets) == 1 {
			return say(i18n.Text{"1 stored key cannot be decrypted with POLYFIN_SECRET_KEY and counts as not set.",
				"1 clé enregistrée ne peut pas être déchiffrée avec POLYFIN_SECRET_KEY et compte comme absente.",
				"1 gespeicherter Schlüssel kann mit POLYFIN_SECRET_KEY nicht entschlüsselt werden und gilt als nicht festgelegt.",
				"1 clave guardada no se puede descifrar con POLYFIN_SECRET_KEY y se considera no definida.",
				"1 chiave salvata non può essere decifrata con POLYFIN_SECRET_KEY e viene considerata non impostata.",
				"1 chave armazenada não pode ser descriptografada com POLYFIN_SECRET_KEY e é considerada não definida."})
		}
		return say(i18n.Text{"%d stored keys cannot be decrypted with POLYFIN_SECRET_KEY and count as not set.",
			"%d clés enregistrées ne peuvent pas être déchiffrées avec POLYFIN_SECRET_KEY et comptent comme absentes.",
			"%d gespeicherte Schlüssel können mit POLYFIN_SECRET_KEY nicht entschlüsselt werden und gelten als nicht festgelegt.",
			"%d claves guardadas no se pueden descifrar con POLYFIN_SECRET_KEY y se consideran no definidas.",
			"%d chiavi salvate non possono essere decifrate con POLYFIN_SECRET_KEY e vengono considerate non impostate.",
			"%d chaves armazenadas não podem ser descriptografadas com POLYFIN_SECRET_KEY e são consideradas não definidas."}, len(p.Secrets))
	case problemSecretsPlaintext:
		return say(i18n.Text{"Keys and tokens are stored unencrypted. Set POLYFIN_SECRET_KEY to encrypt them.",
			"Les clés et jetons sont enregistrés sans chiffrement. Définissez POLYFIN_SECRET_KEY pour les chiffrer.", "Schlüssel und Tokens werden unverschlüsselt gespeichert. Lege POLYFIN_SECRET_KEY fest, um sie zu verschlüsseln.", "Las claves y los tokens se guardan sin cifrar. Defina POLYFIN_SECRET_KEY para cifrarlos.", "Chiavi e token sono salvati senza cifratura. Imposta POLYFIN_SECRET_KEY per cifrarli.", "Chaves e tokens são armazenados sem criptografia. Defina POLYFIN_SECRET_KEY para criptografá-los."})
	case problemBackupFailed:
		return say(i18n.Text{"The last database backup failed.", "La dernière sauvegarde de la base de données a échoué.", "Das letzte Datenbank-Backup ist fehlgeschlagen.", "Ha fallado la última copia de seguridad de la base de datos.", "L’ultimo backup del database non è riuscito.", "O último backup do banco de dados falhou."})
	case problemBackupStale:
		return say(i18n.Text{"The last database backup is older than two runs of its schedule, or two days.", "La dernière sauvegarde de la base de données est plus ancienne que deux exécutions de sa planification, ou deux jours.", "Das letzte Datenbank-Backup ist älter als zwei Läufe seines Zeitplans oder zwei Tage.", "La última copia de seguridad de la base de datos es más antigua que dos ejecuciones de su programación, o dos días.", "L’ultimo backup del database è più vecchio di due esecuzioni della sua pianificazione, o di due giorni.", "O último backup do banco de dados é mais antigo que duas execuções do seu agendamento, ou dois dias."})
	case problemDestinationFailed:
		return say(i18n.Text{"%s: the last upload of the database backups failed.", "%s\u202f: le dernier envoi des sauvegardes de la base de données a échoué.",
			"%s: Der letzte Upload der Datenbank-Backups ist fehlgeschlagen.", "%s: ha fallado la última subida de las copias de seguridad de la base de datos.", "%s: l’ultimo caricamento dei backup del database non è riuscito.", "%s: o último envio dos backups do banco de dados falhou."}, name)
	case problemDestinationStale:
		return say(i18n.Text{"%s: the newest database backup there is older than two runs of the backup schedule, or two days.",
			"%s\u202f: la sauvegarde de la base de données la plus récente qui s’y trouve est plus ancienne que deux exécutions de la planification des sauvegardes, ou deux jours.", "%s: Das neueste Datenbank-Backup dort ist älter als zwei Läufe des Backup-Zeitplans oder zwei Tage.", "%s: la copia de seguridad de la base de datos más reciente que hay ahí es más antigua que dos ejecuciones de la programación de las copias, o dos días.", "%s: il backup del database più recente presente lì è più vecchio di due esecuzioni della pianificazione dei backup, o di due giorni.", "%s: o backup do banco de dados mais recente nesse destino é mais antigo que duas execuções do agendamento dos backups, ou dois dias."}, name)
	case problemTask:
		return say(i18n.Text{"The task “%s” failed.", "La tâche «\u202f%s\u202f» a échoué.", "Die Aufgabe „%s“ ist fehlgeschlagen.", "Ha fallado la tarea «%s».", "L’operazione «%s» non è riuscita.", "A tarefa “%s” falhou."}, p.Task)
	case problemUnknownProxy:
		return say(i18n.Text{"%s forwards requests (X-Forwarded-For) but is not a known proxy, so requests through it count as coming from outside the local network. " +
			"Users who may only connect from the local network are refused through it, and its clients share one limit of failed sign-ins. " +
			"If it is your reverse proxy, add it to Known proxies under Settings › Security.",
			"%s transmet des requêtes (X-Forwarded-For) sans être un proxy connu\u202f: les requêtes qui passent par lui comptent donc comme venant de l’extérieur du réseau local. " +
				"Les utilisateurs qui ne peuvent se connecter que depuis le réseau local sont refusés à travers lui, et ses clients partagent une même limite de connexions échouées. " +
				"Si c’est votre proxy inverse, ajoutez-le aux Proxys connus dans Paramètres › Sécurité.",
			"%s leitet Anfragen weiter (X-Forwarded-For), ist aber kein bekannter Proxy, daher zählen Anfragen über ihn als von außerhalb des lokalen Netzwerks. Benutzer, die sich nur aus dem lokalen Netzwerk verbinden dürfen, werden über ihn abgewiesen, und seine Clients teilen sich ein Limit für fehlgeschlagene Anmeldungen. Wenn es dein Reverse-Proxy ist, füge ihn unter Einstellungen › Sicherheit zu „Bekannte Proxys“ hinzu.",
			"%s reenvía solicitudes (X-Forwarded-For) pero no es un proxy conocido, así que las solicitudes que pasan por él cuentan como procedentes de fuera de la red local. Los usuarios que solo pueden conectarse desde la red local son rechazados a través de él, y sus clientes comparten un mismo límite de inicios de sesión fallidos. Si es su proxy inverso, añádalo a «Proxies conocidos» en Ajustes › Seguridad.",
			"%s inoltra richieste (X-Forwarded-For) ma non è un proxy noto, quindi le richieste che passano da lì vengono considerate provenienti dall’esterno della rete locale. Gli utenti che possono connettersi solo dalla rete locale vengono rifiutati attraverso di esso, e i suoi client condividono un unico limite di accessi non riusciti. Se è il tuo reverse proxy, aggiungilo a Proxy noti in Impostazioni › Sicurezza.",
			"%s encaminha requisições (X-Forwarded-For), mas não é um proxy conhecido, então as requisições que passam por ele contam como vindas de fora da rede local. Os usuários que só podem se conectar da rede local são recusados por meio dele, e os clientes dele compartilham um único limite de falhas de login. Se for o seu proxy reverso, adicione-o em Proxies conhecidos, em Configurações › Segurança."}, p.Address)
	case problemProxyName:
		return say(i18n.Text{"The known proxy %s resolves to no address, so no request is trusted to come from it. " +
			"Check its name under Settings › Security, and that Polyfin shares a network with it.",
			"Le proxy connu %s ne correspond à aucune adresse\u202f: aucune requête n’est donc reconnue comme venant de lui. " +
				"Vérifiez son nom dans Paramètres › Sécurité, et que Polyfin partage un réseau avec lui.", "Der bekannte Proxy %s wird zu keiner Adresse aufgelöst, daher wird keiner Anfrage vertraut, die von ihm kommt. Prüfe seinen Namen unter Einstellungen › Sicherheit und ob Polyfin ein Netzwerk mit ihm teilt.", "El proxy conocido %s no se resuelve en ninguna dirección, así que no se confía en que ninguna solicitud proceda de él. Compruebe su nombre en Ajustes › Seguridad y que Polyfin comparte una red con él.", "Il proxy noto %s non corrisponde a nessun indirizzo, quindi nessuna richiesta viene considerata attendibile come proveniente da esso. Verifica il suo nome in Impostazioni › Sicurezza e che Polyfin condivida una rete con esso.", "O proxy conhecido %s não resolve para nenhum endereço, então nenhuma requisição é considerada confiável como vinda dele. Verifique o nome dele em Configurações › Segurança e se o Polyfin compartilha uma rede com ele."}, p.Name)
	case problemDiscoveryPort:
		return say(i18n.Text{"Polyfin cannot listen on UDP port %d, so Jellyfin apps on the local network do not find it by themselves. " +
			"Another program probably uses it, such as a Jellyfin server on the same host. Saving the settings tries again.",
			"Polyfin ne peut pas écouter sur le port UDP %d\u202f: les applications Jellyfin du réseau local ne le trouvent donc pas d’elles-mêmes. " +
				"Un autre programme l’utilise sans doute, comme un serveur Jellyfin sur le même hôte. Enregistrer les paramètres réessaie.", "Polyfin kann nicht auf UDP-Port %d lauschen, daher finden Jellyfin-Apps im lokalen Netzwerk den Server nicht von selbst. Wahrscheinlich nutzt ein anderes Programm den Port, etwa ein Jellyfin-Server auf demselben Host. Beim Speichern der Einstellungen wird es erneut versucht.", "Polyfin no puede escuchar en el puerto UDP %d, así que las aplicaciones de Jellyfin de la red local no lo encuentran por sí solas. Probablemente otro programa lo está usando, como un servidor Jellyfin en el mismo host. Al guardar los ajustes se vuelve a intentar.", "Polyfin non riesce a mettersi in ascolto sulla porta UDP %d, quindi le applicazioni Jellyfin sulla rete locale non lo trovano da sole. Probabilmente la usa un altro programma, ad esempio un server Jellyfin sullo stesso host. Salvando le impostazioni si riprova.", "O Polyfin não consegue escutar na porta UDP %d, então os aplicativos Jellyfin na rede local não o encontram sozinhos. Provavelmente outro programa a está usando, como um servidor Jellyfin no mesmo host. Salvar as configurações tenta novamente."}, p.Port)
	case problemTorrentRoute:
		var why i18n.Text
		switch p.Failure {
		case torrent.InterfaceMissing:
			why = i18n.Text{"the network interface " + p.Name + " is missing", "l’interface réseau " + p.Name + " est absente", "die Netzwerkschnittstelle " + p.Name + " fehlt", "no se encuentra la interfaz de red " + p.Name, "l’interfaccia di rete " + p.Name + " non esiste", "a interface de rede " + p.Name + " não existe"}
		case torrent.InterfaceDown:
			why = i18n.Text{"the network interface " + p.Name + " is down", "l’interface réseau " + p.Name + " est désactivée", "die Netzwerkschnittstelle " + p.Name + " ist deaktiviert", "la interfaz de red " + p.Name + " está desactivada", "l’interfaccia di rete " + p.Name + " è disattivata", "a interface de rede " + p.Name + " está inativa"}
		case torrent.InterfaceNoAddress:
			why = i18n.Text{"the network interface " + p.Name + " has no address", "l’interface réseau " + p.Name + " n’a pas d’adresse", "die Netzwerkschnittstelle " + p.Name + " hat keine Adresse", "la interfaz de red " + p.Name + " no tiene dirección", "l’interfaccia di rete " + p.Name + " non ha un indirizzo", "a interface de rede " + p.Name + " não tem endereço"}
		case torrent.InterfaceUnsupported:
			why = i18n.Text{"a network interface works on Linux only", "une interface réseau ne fonctionne que sous Linux", "eine Netzwerkschnittstelle funktioniert nur unter Linux", "las interfaces de red solo funcionan en Linux", "un’interfaccia di rete funziona solo su Linux", "uma interface de rede só funciona no Linux"}
		case torrent.ProxyUnreachable:
			why = i18n.Text{"the SOCKS5 proxy " + p.Name + " does not answer", "le proxy SOCKS5 " + p.Name + " ne répond pas", "der SOCKS5-Proxy " + p.Name + " antwortet nicht", "el proxy SOCKS5 " + p.Name + " no responde", "il proxy SOCKS5 " + p.Name + " non risponde", "o proxy SOCKS5 " + p.Name + " não responde"}
		case torrent.ProxyRefused:
			why = i18n.Text{"the SOCKS5 proxy " + p.Name + " refused the user and password", "le proxy SOCKS5 " + p.Name + " a refusé l’utilisateur et le mot de passe", "der SOCKS5-Proxy " + p.Name + " hat Benutzer und Passwort abgelehnt", "el proxy SOCKS5 " + p.Name + " ha rechazado el usuario y la contraseña", "il proxy SOCKS5 " + p.Name + " ha rifiutato l’utente e la password", "o proxy SOCKS5 " + p.Name + " recusou o usuário e a senha"}
		case torrent.WireGuardEndpoint:
			why = i18n.Text{"the WireGuard server " + p.Name + " cannot be looked up", "le serveur WireGuard " + p.Name + " est introuvable",
				"der WireGuard-Server " + p.Name + " kann nicht aufgelöst werden", "no se encuentra el servidor WireGuard " + p.Name,
				"il server WireGuard " + p.Name + " non può essere risolto", "o servidor WireGuard " + p.Name + " não pode ser encontrado"}
		case torrent.WireGuardDown:
			why = i18n.Text{"the WireGuard tunnel to " + p.Name + " cannot start", "le tunnel WireGuard vers " + p.Name + " ne peut pas démarrer",
				"der WireGuard-Tunnel zu " + p.Name + " kann nicht starten", "el túnel WireGuard hacia " + p.Name + " no puede iniciarse",
				"il tunnel WireGuard verso " + p.Name + " non può avviarsi", "o túnel WireGuard para " + p.Name + " não pode iniciar"}
		case torrent.WireGuardHandshake:
			why = i18n.Text{"the WireGuard server " + p.Name + " does not answer the handshake: it is unreachable, or a key of the configuration is wrong",
				"le serveur WireGuard " + p.Name + " ne répond pas à la négociation\u202f: il est injoignable, ou une clé de la configuration est erronée",
				"der WireGuard-Server " + p.Name + " antwortet nicht auf den Handshake: Er ist nicht erreichbar, oder ein Schlüssel der Konfiguration ist falsch",
				"el servidor WireGuard " + p.Name + " no responde a la negociación: no se puede contactar o una clave de la configuración es incorrecta",
				"il server WireGuard " + p.Name + " non risponde all’handshake: non è raggiungibile oppure una chiave della configurazione è errata",
				"o servidor WireGuard " + p.Name + " não responde ao handshake: ele está inacessível ou uma chave da configuração está errada"}
		default:
			why = i18n.Text{"no route is set", "aucune route n’est définie", "es ist keine Route festgelegt", "no hay ninguna ruta definida", "nessun percorso impostato", "nenhuma rota está definida"}
		}
		if p.Grace > 0 {
			return say(i18n.Text{"%s. The torrents playing go on for up to %d s; new ones cannot start. Nothing is sent another way; check the route under Settings › Torrents.",
				"%s. Les torrents en lecture continuent jusqu’à %d s\u202f; les nouveaux ne peuvent pas démarrer. Rien n’est envoyé par un autre chemin\u202f; vérifiez la route dans Paramètres › Torrents.",
				"%s. Laufende Torrents spielen bis zu %d s weiter; neue können nicht starten. Es wird nichts auf anderem Weg gesendet; prüfe die Route unter Einstellungen › Torrents.",
				"%s. Los torrents en reproducción continúan hasta %d s; los nuevos no pueden iniciarse. No se envía nada por otra vía; compruebe la ruta en Ajustes › Torrents.",
				"%s. I torrent in riproduzione continuano fino a %d s; quelli nuovi non possono partire. Nulla viene inviato per altra via; verifica il percorso in Impostazioni › Torrent.",
				"%s. Os torrents em reprodução continuam por até %d s; os novos não podem começar. Nada é enviado por outro caminho; verifique a rota em Configurações › Torrents."},
				upperFirst(why.In(language)), p.Grace)
		}
		return say(i18n.Text{"Torrent streams do not play: %s. Nothing is sent another way; check the route under Settings › Torrents.",
			"Les flux torrent ne sont pas lus\u202f: %s. Rien n’est envoyé par un autre chemin\u202f; vérifiez la route dans Paramètres › Torrents.", "Torrent-Streams werden nicht abgespielt: %s. Es wird nichts auf anderem Weg gesendet; prüfe die Route unter Einstellungen › Torrents.", "Las transmisiones torrent no se reproducen: %s. No se envía nada por otra vía; compruebe la ruta en Ajustes › Torrents.", "Gli stream torrent non vengono riprodotti: %s. Nulla viene inviato per altra via; verifica il percorso in Impostazioni › Torrent.", "As streams de torrent não são reproduzidas: %s. Nada é enviado por outro caminho; verifique a rota em Configurações › Torrents."}, why.In(language))
	case problemTorrentUDP:
		return say(i18n.Text{"The SOCKS5 proxy %s does not offer UDP ASSOCIATE: torrents play over TCP, with UDP trackers and the DHT off.",
			"Le proxy SOCKS5 %s ne propose pas UDP ASSOCIATE\u202f: les torrents sont lus en TCP, sans trackers UDP ni DHT.", "Der SOCKS5-Proxy %s bietet kein UDP ASSOCIATE an: Torrents werden über TCP abgespielt, ohne UDP-Tracker und DHT.", "El proxy SOCKS5 %s no ofrece UDP ASSOCIATE: los torrents se reproducen por TCP, sin trackers UDP ni DHT.", "Il proxy SOCKS5 %s non supporta UDP ASSOCIATE: i torrent vengono riprodotti tramite TCP, con tracker UDP e DHT disattivati.", "O proxy SOCKS5 %s não oferece UDP ASSOCIATE: os torrents são reproduzidos via TCP, com os trackers UDP e o DHT desligados."}, p.Name)
	case problemTorrentStart:
		why := map[string]i18n.Text{
			"no_udp": {"no peer was found, and the route carries no UDP, which the DHT and UDP trackers need",
				"aucun pair n’a été trouvé, et la route ne transporte pas l’UDP, dont ont besoin le DHT et les trackers UDP",
				"es wurde kein Peer gefunden, und die Route überträgt kein UDP, das DHT und UDP-Tracker brauchen",
				"no se encontró ningún par y la ruta no transporta UDP, que necesitan la DHT y los trackers UDP",
				"non è stato trovato nessun peer e il percorso non trasporta UDP, necessario alla DHT e ai tracker UDP",
				"nenhum peer foi encontrado, e a rota não transporta UDP, de que a DHT e os trackers UDP precisam"},
			"refused": {"its trackers refused the announce or did not answer, and the DHT found no peer",
				"ses trackers ont refusé l’annonce ou n’ont pas répondu, et le DHT n’a trouvé aucun pair",
				"seine Tracker haben die Ankündigung abgelehnt oder nicht geantwortet, und das DHT hat keinen Peer gefunden",
				"sus trackers rechazaron el anuncio o no respondieron, y la DHT no encontró ningún par",
				"i suoi tracker hanno rifiutato l’annuncio o non hanno risposto, e la DHT non ha trovato nessun peer",
				"os trackers recusaram o anúncio ou não responderam, e a DHT não encontrou nenhum peer"},
			"no_peers": {"its trackers and the DHT found no peer", "ses trackers et le DHT n’ont trouvé aucun pair",
				"seine Tracker und das DHT haben keinen Peer gefunden", "sus trackers y la DHT no encontraron ningún par",
				"i suoi tracker e la DHT non hanno trovato nessun peer", "os trackers e a DHT não encontraram nenhum peer"},
			"no_trackers": {"the addon named no tracker, and the DHT found no peer",
				"l’addon n’a indiqué aucun tracker, et le DHT n’a trouvé aucun pair",
				"das Add-on hat keinen Tracker genannt, und das DHT hat keinen Peer gefunden",
				"la extensión no indicó ningún tracker, y la DHT no encontró ningún par",
				"l’add-on non ha indicato nessun tracker, e la DHT non ha trovato nessun peer",
				"o complemento não indicou nenhum tracker, e a DHT não encontrou nenhum peer"},
			"silent": {"peers were found, but none sent it", "des pairs ont été trouvés, mais aucun ne l’a envoyé",
				"es wurden Peers gefunden, aber keiner hat ihn gesendet", "se encontraron pares, pero ninguno lo envió",
				"sono stati trovati dei peer, ma nessuno l’ha inviato", "foram encontrados peers, mas nenhum o enviou"},
		}[p.Failure]
		return say(i18n.Text{"A torrent did not start in time: %s. Check that the route reaches the internet; the log tells each tracker’s answer at debug level.",
			"Un torrent n’a pas démarré à temps\u202f: %s. Vérifiez que la route atteint Internet\u202f; le journal donne la réponse de chaque tracker au niveau débogage.",
			"Ein Torrent ist nicht rechtzeitig gestartet: %s. Prüfe, ob die Route das Internet erreicht; das Protokoll nennt auf der Debug-Stufe die Antwort jedes Trackers.",
			"Un torrent no se inició a tiempo: %s. Compruebe que la ruta llega a Internet; el registro indica la respuesta de cada tracker en el nivel de depuración.",
			"Un torrent non è partito in tempo: %s. Verifica che il percorso raggiunga Internet; il log riporta la risposta di ogni tracker a livello di debug.",
			"Um torrent não começou a tempo: %s. Verifique se a rota alcança a internet; o registro mostra a resposta de cada tracker no nível de depuração."},
			why.In(language))
	case problemTorrentStopped:
		why, known := map[string]i18n.Text{
			torrent.InterfaceMissing: {"the network interface " + p.Name + " went missing", "l’interface réseau " + p.Name + " a disparu",
				"die Netzwerkschnittstelle " + p.Name + " ist verschwunden", "la interfaz de red " + p.Name + " desapareció",
				"l’interfaccia di rete " + p.Name + " è scomparsa", "a interface de rede " + p.Name + " desapareceu"},
			torrent.InterfaceDown: {"the network interface " + p.Name + " went down", "l’interface réseau " + p.Name + " s’est désactivée",
				"die Netzwerkschnittstelle " + p.Name + " wurde deaktiviert", "la interfaz de red " + p.Name + " se desactivó",
				"l’interfaccia di rete " + p.Name + " è stata disattivata", "a interface de rede " + p.Name + " ficou inativa"},
			torrent.InterfaceNoAddress: {"the network interface " + p.Name + " lost its address", "l’interface réseau " + p.Name + " a perdu son adresse",
				"die Netzwerkschnittstelle " + p.Name + " hat ihre Adresse verloren", "la interfaz de red " + p.Name + " perdió su dirección",
				"l’interfaccia di rete " + p.Name + " ha perso il suo indirizzo", "a interface de rede " + p.Name + " perdeu o endereço"},
			torrent.ProxyUnreachable: {"the SOCKS5 proxy " + p.Name + " did not answer", "le proxy SOCKS5 " + p.Name + " n’a pas répondu",
				"der SOCKS5-Proxy " + p.Name + " hat nicht geantwortet", "el proxy SOCKS5 " + p.Name + " no respondió",
				"il proxy SOCKS5 " + p.Name + " non ha risposto", "o proxy SOCKS5 " + p.Name + " não respondeu"},
			torrent.ProxyRefused: {"the SOCKS5 proxy " + p.Name + " refused the user and password", "le proxy SOCKS5 " + p.Name + " a refusé l’utilisateur et le mot de passe",
				"der SOCKS5-Proxy " + p.Name + " hat Benutzer und Passwort abgelehnt", "el proxy SOCKS5 " + p.Name + " rechazó el usuario y la contraseña",
				"il proxy SOCKS5 " + p.Name + " ha rifiutato l’utente e la password", "o proxy SOCKS5 " + p.Name + " recusou o usuário e a senha"},
			torrent.WireGuardEndpoint: {"the WireGuard server " + p.Name + " could not be looked up", "le serveur WireGuard " + p.Name + " est devenu introuvable",
				"der WireGuard-Server " + p.Name + " konnte nicht aufgelöst werden", "no se pudo encontrar el servidor WireGuard " + p.Name,
				"non è stato possibile risolvere il server WireGuard " + p.Name, "não foi possível encontrar o servidor WireGuard " + p.Name},
			torrent.WireGuardDown: {"the WireGuard tunnel to " + p.Name + " stopped", "le tunnel WireGuard vers " + p.Name + " s’est arrêté",
				"der WireGuard-Tunnel zu " + p.Name + " wurde beendet", "el túnel WireGuard hacia " + p.Name + " se detuvo",
				"il tunnel WireGuard verso " + p.Name + " si è fermato", "o túnel WireGuard para " + p.Name + " parou"},
			torrent.WireGuardHandshake: {"the WireGuard server " + p.Name + " did not answer the handshake", "le serveur WireGuard " + p.Name + " n’a pas répondu à la négociation",
				"der WireGuard-Server " + p.Name + " hat nicht auf den Handshake geantwortet", "el servidor WireGuard " + p.Name + " no respondió a la negociación",
				"il server WireGuard " + p.Name + " non ha risposto all’handshake", "o servidor WireGuard " + p.Name + " não respondeu ao handshake"},
		}[p.Failure]
		if !known {
			why = i18n.Text{"its route did not answer", "sa route n’a pas répondu", "seine Route hat nicht geantwortet", "su ruta no respondió",
				"il suo percorso non ha risposto", "a rota não respondeu"}
		}
		return say(i18n.Text{"A torrent stopped while playing at %s: %s. Nothing was sent another way. Check that the route stays reachable; the next play starts the torrent again.",
			"Un torrent s’est arrêté pendant la lecture à %s\u202f: %s. Rien n’a été envoyé par un autre chemin. Vérifiez que la route reste joignable\u202f; la prochaine lecture relance le torrent.",
			"Ein Torrent wurde um %s während der Wiedergabe beendet: %s. Es wurde nichts auf anderem Weg gesendet. Prüfe, ob die Route erreichbar bleibt; die nächste Wiedergabe startet den Torrent erneut.",
			"Un torrent se detuvo durante la reproducción a las %s: %s. No se envió nada por otra vía. Compruebe que la ruta sigue accesible; la próxima reproducción vuelve a iniciar el torrent.",
			"Un torrent si è fermato durante la riproduzione alle %s: %s. Nulla è stato inviato per altra via. Verifica che il percorso resti raggiungibile; la prossima riproduzione riavvia il torrent.",
			"Um torrent parou durante a reprodução às %s: %s. Nada foi enviado por outro caminho. Verifique se a rota continua acessível; a próxima reprodução inicia o torrent de novo."},
			p.At.Local().Format("15:04"), why.In(language))
	case problemHostErrorFile:
		return say(i18n.Text{"The host %s answers an error file instead of the videos, since %s. " +
			"This often means the account at that service needs attention (a password change, a subscription, a limit reached), that the files asked are not available on it right now, or that the service is down: check it on its site.",
			"L’hôte %s répond par un fichier d’erreur au lieu des vidéos, depuis %s. " +
				"Cela signifie souvent que le compte auprès de ce service demande votre attention (un changement de mot de passe, un abonnement, une limite atteinte), que les fichiers demandés n’y sont pas disponibles pour l’instant, ou que le service est en panne\u202f: vérifiez-le sur son site.",
			"Der Host %s liefert seit %s eine Fehlerdatei statt der Videos. " +
				"Das bedeutet oft, dass das Konto bei diesem Dienst Aufmerksamkeit braucht (eine Passwortänderung, ein Abonnement, ein erreichtes Limit), dass die angefragten Dateien dort gerade nicht verfügbar sind oder dass der Dienst ausgefallen ist: Prüfe es auf seiner Website.",
			"El host %s responde con un archivo de error en lugar de los vídeos, desde las %s. " +
				"Esto suele significar que la cuenta en ese servicio requiere atención (un cambio de contraseña, una suscripción, un límite alcanzado), que los archivos pedidos no están disponibles en él por ahora o que el servicio no funciona: compruébelo en su sitio.",
			"L’host %s risponde con un file di errore invece dei video, dalle %s. " +
				"Spesso significa che l’account presso quel servizio richiede attenzione (un cambio di password, un abbonamento, un limite raggiunto), che i file richiesti non vi sono disponibili al momento o che il servizio non funziona: verificalo sul suo sito.",
			"O host %s responde com um arquivo de erro em vez dos vídeos, desde as %s. " +
				"Isso costuma significar que a conta nesse serviço precisa de atenção (uma troca de senha, uma assinatura, um limite atingido), que os arquivos pedidos não estão disponíveis nele no momento ou que o serviço está fora do ar: verifique no site dele."},
			p.Host, p.At.Local().Format("15:04"))
	case problemDLNAPort:
		return say(i18n.Text{"Polyfin cannot listen on UDP port %d, so DLNA devices on the local network do not find it by themselves. " +
			"Another program probably uses it, such as another DLNA server on the same host. Saving the settings tries again.",
			"Polyfin ne peut pas écouter sur le port UDP %d\u202f: les appareils DLNA du réseau local ne le trouvent donc pas d’eux-mêmes. " +
				"Un autre programme l’utilise sans doute, comme un autre serveur DLNA sur le même hôte. Enregistrer les paramètres réessaie.", "Polyfin kann nicht auf UDP-Port %d lauschen, daher finden DLNA-Geräte im lokalen Netzwerk den Server nicht von selbst. Wahrscheinlich nutzt ein anderes Programm den Port, etwa ein anderer DLNA-Server auf demselben Host. Beim Speichern der Einstellungen wird es erneut versucht.", "Polyfin no puede escuchar en el puerto UDP %d, así que los dispositivos DLNA de la red local no lo encuentran por sí solos. Probablemente otro programa lo está usando, como otro servidor DLNA en el mismo host. Al guardar los ajustes se vuelve a intentar.", "Polyfin non riesce a mettersi in ascolto sulla porta UDP %d, quindi i dispositivi DLNA sulla rete locale non lo trovano da soli. Probabilmente la usa un altro programma, ad esempio un altro server DLNA sullo stesso host. Salvando le impostazioni si riprova.", "O Polyfin não consegue escutar na porta UDP %d, então os dispositivos DLNA na rede local não o encontram sozinhos. Provavelmente outro programa a está usando, como outro servidor DLNA no mesmo host. Salvar as configurações tenta novamente."}, p.Port)
	case problemDiscoveryAddress:
		return say(i18n.Text{"Jellyfin apps that look for servers on the local network are given %s, an address of Polyfin’s container they cannot reach. " +
			"Set Address on the local network under Settings › General.",
			"Les applications Jellyfin qui cherchent des serveurs sur le réseau local reçoivent %s, une adresse du conteneur de Polyfin qu’elles ne peuvent pas joindre. " +
				"Renseignez Adresse sur le réseau local dans Paramètres › Général.", "Jellyfin-Apps, die im lokalen Netzwerk nach Servern suchen, erhalten %s, eine Adresse des Polyfin-Containers, die sie nicht erreichen können. Lege „Adresse im lokalen Netzwerk“ unter Einstellungen › Allgemein fest.", "Las aplicaciones de Jellyfin que buscan servidores en la red local reciben %s, una dirección del contenedor de Polyfin a la que no pueden acceder. Defina «Dirección en la red local» en Ajustes › General.", "Le applicazioni Jellyfin che cercano server sulla rete locale ricevono %s, un indirizzo del container di Polyfin che non possono raggiungere. Imposta Indirizzo sulla rete locale in Impostazioni › Generale.", "Os aplicativos Jellyfin que procuram servidores na rede local recebem %s, um endereço do contêiner do Polyfin que eles não conseguem acessar. Defina Endereço na rede local em Configurações › Geral."}, p.Address)
	case problemHTTPSPort:
		return say(i18n.Text{"Polyfin cannot listen on TCP port %d, so HTTPS is not served. HTTP keeps working. " +
			"Another program probably uses it, or it is below 1024. Choose another HTTPS port under Settings › Security.",
			"Polyfin ne peut pas écouter sur le port TCP %d\u202f: HTTPS n’est donc pas servi. HTTP fonctionne toujours. " +
				"Un autre programme l’utilise sans doute, ou il est inférieur à 1024. Choisissez un autre port HTTPS dans Paramètres › Sécurité.", "Polyfin kann nicht auf TCP-Port %d lauschen, daher wird HTTPS nicht bereitgestellt. HTTP funktioniert weiterhin. Wahrscheinlich nutzt ein anderes Programm den Port, oder er liegt unter 1024. Wähle unter Einstellungen › Sicherheit einen anderen HTTPS-Port.", "Polyfin no puede escuchar en el puerto TCP %d, así que no se sirve HTTPS. HTTP sigue funcionando. Probablemente otro programa lo está usando, o es inferior a 1024. Elija otro puerto HTTPS en Ajustes › Seguridad.", "Polyfin non riesce a mettersi in ascolto sulla porta TCP %d, quindi HTTPS non è disponibile. HTTP continua a funzionare. Probabilmente la usa un altro programma, oppure è inferiore a 1024. Scegli un’altra porta HTTPS in Impostazioni › Sicurezza.", "O Polyfin não consegue escutar na porta TCP %d, então o HTTPS não é servido. O HTTP continua funcionando. Provavelmente outro programa a está usando, ou ela é inferior a 1024. Escolha outra porta HTTPS em Configurações › Segurança."}, p.Port)
	case problemHTTPSFiles:
		switch p.Failure {
		case https.FilesMissing:
			return say(i18n.Text{"The HTTPS certificate file %s does not exist. The certificate last read stays in use.",
				"Le fichier de certificat HTTPS %s n’existe pas. Le dernier certificat lu reste utilisé.", "Die HTTPS-Zertifikatsdatei %s existiert nicht. Das zuletzt gelesene Zertifikat bleibt in Verwendung.", "El archivo de certificado HTTPS %s no existe. Se sigue usando el último certificado leído.", "Il file del certificato HTTPS %s non esiste. Resta in uso l’ultimo certificato letto.", "O arquivo de certificado HTTPS %s não existe. O último certificado lido continua em uso."}, p.File)
		case https.FilesMismatch:
			return say(i18n.Text{"The HTTPS private key does not belong to the certificate. The certificate last read stays in use.",
				"La clé privée HTTPS ne correspond pas au certificat. Le dernier certificat lu reste utilisé.", "Der private HTTPS-Schlüssel gehört nicht zum Zertifikat. Das zuletzt gelesene Zertifikat bleibt in Verwendung.", "La clave privada HTTPS no corresponde al certificado. Se sigue usando el último certificado leído.", "La chiave privata HTTPS non corrisponde al certificato. Resta in uso l’ultimo certificato letto.", "A chave privada HTTPS não corresponde ao certificado. O último certificado lido continua em uso."})
		}
		return say(i18n.Text{"Polyfin cannot read the HTTPS certificate file %s, or it holds no PEM certificate or key it reads. " +
			"The certificate last read stays in use.",
			"Polyfin ne peut pas lire le fichier de certificat HTTPS %s, ou il ne contient aucun certificat ou clé PEM qu’il sait lire. " +
				"Le dernier certificat lu reste utilisé.", "Polyfin kann die HTTPS-Zertifikatsdatei %s nicht lesen, oder sie enthält kein lesbares PEM-Zertifikat bzw. keinen lesbaren PEM-Schlüssel. Das zuletzt gelesene Zertifikat bleibt in Verwendung.", "Polyfin no puede leer el archivo de certificado HTTPS %s, o no contiene ningún certificado ni clave PEM que pueda leer. Se sigue usando el último certificado leído.", "Polyfin non riesce a leggere il file del certificato HTTPS %s, oppure non contiene un certificato o una chiave PEM leggibile. Resta in uso l’ultimo certificato letto.", "O Polyfin não consegue ler o arquivo de certificado HTTPS %s, ou ele não contém nenhum certificado ou chave PEM que o Polyfin consiga ler. O último certificado lido continua em uso."}, p.File)
	case problemHTTPSRenewal:
		return say(i18n.Text{"Let’s Encrypt did not give the HTTPS certificate: %s", "Let’s Encrypt n’a pas délivré le certificat HTTPS\u202f: %s", "Let’s Encrypt hat das HTTPS-Zertifikat nicht ausgestellt: %s", "Let’s Encrypt no ha emitido el certificado HTTPS: %s", "Let’s Encrypt non ha rilasciato il certificato HTTPS: %s", "O Let’s Encrypt não emitiu o certificado HTTPS: %s"}, p.Error)
	case problemHTTPSExpiry:
		if p.Tone == notifications.SeverityError {
			return say(i18n.Text{"The HTTPS certificate expired on %s.", "Le certificat HTTPS a expiré le %s.", "Das HTTPS-Zertifikat ist am %s abgelaufen.", "El certificado HTTPS caducó el %s.", "Il certificato HTTPS è scaduto il %s.", "O certificado HTTPS expirou em %s."}, p.Expires.Format(time.DateOnly))
		}
		return say(i18n.Text{"The HTTPS certificate expires on %s.", "Le certificat HTTPS expire le %s.", "Das HTTPS-Zertifikat läuft am %s ab.", "El certificado HTTPS caduca el %s.", "Il certificato HTTPS scade il %s.", "O certificado HTTPS expira em %s."}, p.Expires.Format(time.DateOnly))
	case problemOCRLanguage:
		failed := ""
		if p.Error != "" {
			failed = " " + say(i18n.Text{"The last download of its data failed: %s", "Le dernier téléchargement de ses données a échoué\u202f: %s",
				"Der letzte Download der Daten ist fehlgeschlagen: %s", "La última descarga de sus datos falló: %s",
				"L’ultimo download dei suoi dati non è riuscito: %s", "O último download dos dados falhou: %s"}, p.Error)
		}
		return say(i18n.Text{"Picture subtitles in %s are not read into text: Tesseract has no data for this language. " +
			"Add the file %s to the folder POLYFIN_TESSDATA_DIR names.",
			"Les sous-titres en images en %s ne sont pas lus en texte\u202f: Tesseract n’a pas de données pour cette langue. " +
				"Ajoutez le fichier %s au dossier que nomme POLYFIN_TESSDATA_DIR.", "Bilduntertitel in %s werden nicht in Text umgewandelt: Tesseract hat keine Daten für diese Sprache. Füge die Datei %s dem Ordner hinzu, den POLYFIN_TESSDATA_DIR angibt.", "Los subtítulos en imagen en %s no se convierten a texto: Tesseract no tiene datos para este idioma. Añada el archivo %s a la carpeta que indica POLYFIN_TESSDATA_DIR.", "I sottotitoli grafici in %s non vengono convertiti in testo: Tesseract non ha dati per questa lingua. Aggiungi il file %s alla cartella indicata da POLYFIN_TESSDATA_DIR.", "As legendas em imagem em %s não são convertidas em texto: o Tesseract não tem dados para este idioma. Adicione o arquivo %s à pasta indicada por POLYFIN_TESSDATA_DIR."}, p.Name, p.File) + failed
	case problemMetadataLanguages:
		return say(i18n.Text{"%s: every metadata addon of the server has a language, so they describe titles in their language for every user, whatever their metadata language. " +
			"Keep Language of its descriptions at None on this addon, or on one more metadata addon.",
			"%s\u202f: chaque addon de métadonnées du serveur a une langue\u202f: ils décrivent donc les titres dans leur langue pour tous les utilisateurs, quelle que soit leur langue des métadonnées. " +
				"Laissez Langue de ses descriptions sur Aucune pour cet addon, ou pour un addon de métadonnées de plus.", "%s: Jedes Metadaten-Add-on des Servers hat eine Sprache, daher beschreiben sie Titel für jeden Benutzer in ihrer Sprache, unabhängig von seiner Metadatensprache. Belasse „Sprache der Beschreibungen“ bei diesem Add-on oder bei einem weiteren Metadaten-Add-on auf „Keine“.", "%s: todas las extensiones de metadatos del servidor tienen un idioma, así que describen los títulos en su idioma para todos los usuarios, sea cual sea su idioma de los metadatos. Deje «Idioma de sus descripciones» en «Ninguno» en esta extensión o en otra extensión de metadatos más.", "%s: ogni add-on di metadati del server ha una lingua, quindi descrivono i titoli nella propria lingua per tutti gli utenti, qualunque sia la loro lingua dei metadati. Lascia Lingua delle descrizioni su Nessuna in questo add-on, o in un altro add-on di metadati.", "%s: todos os complementos de metadados do servidor têm um idioma, então eles descrevem os títulos no idioma deles para todos os usuários, seja qual for o idioma dos metadados de cada um. Mantenha Idioma das descrições como Nenhum neste complemento, ou em mais um complemento de metadados."}, p.Name)
	case problemFolderUnwritable:
		return say(i18n.Text{"%s, %s, cannot be written into: Polyfin keeps these files in its data folder’s cache meanwhile. Make the folder writable or choose another, then restart Polyfin.",
			"%s, %s, n’est pas accessible en écriture\u202f: Polyfin garde ces fichiers dans le cache de son dossier de données en attendant. Rendez le dossier accessible en écriture ou choisissez-en un autre, puis redémarrez Polyfin.",
			"%s, %s, ist nicht beschreibbar: Polyfin legt diese Dateien bis dahin im Cache seines Datenordners ab. Mache den Ordner beschreibbar oder wähle einen anderen, und starte Polyfin dann neu.",
			"%s, %s, no admite escritura: mientras tanto, Polyfin guarda estos archivos en la caché de su carpeta de datos. Haga que la carpeta admita escritura o elija otra, y luego reinicie Polyfin.",
			"%s, %s, non è scrivibile: nel frattempo Polyfin tiene questi file nella cache della sua cartella dei dati. Rendi la cartella scrivibile o scegline un’altra, poi riavvia Polyfin.",
			"%s, %s, não pode ser gravada: enquanto isso, o Polyfin guarda esses arquivos no cache da sua pasta de dados. Torne a pasta gravável ou escolha outra, depois reinicie o Polyfin."},
			workFolders[p.Folder].In(language), p.Path)
	case problemFolderOccupied:
		return say(i18n.Text{"%s, %s, already holds “%s”, which Polyfin did not make: Polyfin leaves it as it is, and keeps its own files in its data folder’s cache meanwhile. Choose another folder, or move “%[3]s” elsewhere, then restart Polyfin.",
			"%s, %s, contient déjà «\u202f%s\u202f», que Polyfin n’a pas créé\u202f: Polyfin le laisse tel quel, et garde ses propres fichiers dans le cache de son dossier de données en attendant. Choisissez un autre dossier, ou déplacez «\u202f%[3]s\u202f» ailleurs, puis redémarrez Polyfin.",
			"%s, %s, enthält bereits „%s“, das Polyfin nicht angelegt hat: Polyfin lässt es unverändert und legt seine eigenen Dateien bis dahin im Cache seines Datenordners ab. Wähle einen anderen Ordner oder verschiebe „%[3]s“ an einen anderen Ort, und starte Polyfin dann neu.",
			"%s, %s, ya contiene «%s», que Polyfin no creó: Polyfin lo deja como está y, mientras tanto, guarda sus propios archivos en la caché de su carpeta de datos. Elija otra carpeta, o mueva «%[3]s» a otro lugar, y luego reinicie Polyfin.",
			"%s, %s, contiene già «%s», che Polyfin non ha creato: Polyfin lo lascia com’è e nel frattempo tiene i propri file nella cache della sua cartella dei dati. Scegli un’altra cartella, oppure sposta «%[3]s» altrove, poi riavvia Polyfin.",
			"%s, %s, já contém “%s”, que o Polyfin não criou: o Polyfin o deixa como está e, enquanto isso, guarda seus próprios arquivos no cache da sua pasta de dados. Escolha outra pasta, ou mova “%[3]s” para outro lugar, depois reinicie o Polyfin."},
			workFolders[p.Folder].In(language), p.Path, p.Name)
	case problemDesktopRolledBack:
		return say(i18n.Text{"Polyfin Desktop went back to version %s, as version %s did not start: %s. That version is no longer offered; the next one will be.",
			"Polyfin Desktop est revenu à la version %s, car la version %s n’a pas démarré\u202f: %s. Cette version n’est plus proposée\u202f; la suivante le sera.",
			"Polyfin Desktop ist zu Version %s zurückgekehrt, da Version %s nicht gestartet ist: %s. Diese Version wird nicht mehr angeboten, die nächste schon.",
			"Polyfin Desktop volvió a la versión %s, ya que la versión %s no se inició: %s. Esa versión ya no se ofrece; la siguiente sí.",
			"Polyfin Desktop è tornato alla versione %s, perché la versione %s non si è avviata: %s. Quella versione non viene più proposta; la prossima sì.",
			"O Polyfin Desktop voltou para a versão %s, pois a versão %s não iniciou: %s. Essa versão não é mais oferecida; a próxima será."},
			p.Previous, p.Name, p.Error)
	case problemDataFolderTemporary:
		return say(i18n.Text{"Polyfin keeps its files in %s, the default data folder of earlier versions, in the system’s temporary folder, which the system may empty. " +
			"Stop Polyfin, move this folder to %s, then start Polyfin again; or name the folder to use in POLYFIN_DATA_DIR.",
			"Polyfin garde ses fichiers dans %s, le dossier de données par défaut des versions précédentes, dans le dossier temporaire du système, que le système peut vider. " +
				"Arrêtez Polyfin, déplacez ce dossier vers %s, puis redémarrez Polyfin\u202f; ou indiquez le dossier à utiliser dans POLYFIN_DATA_DIR.",
			"Polyfin legt seine Dateien in %s ab, dem Standard-Datenordner früherer Versionen im temporären Ordner des Systems, den das System leeren kann. " +
				"Stoppe Polyfin, verschiebe diesen Ordner nach %s und starte Polyfin dann neu; oder gib den zu verwendenden Ordner in POLYFIN_DATA_DIR an.",
			"Polyfin guarda sus archivos en %s, la carpeta de datos predeterminada de las versiones anteriores, en la carpeta temporal del sistema, que el sistema puede vaciar. " +
				"Detenga Polyfin, mueva esta carpeta a %s y vuelva a iniciar Polyfin; o indique la carpeta que se debe usar en POLYFIN_DATA_DIR.",
			"Polyfin tiene i suoi file in %s, la cartella dei dati predefinita delle versioni precedenti, nella cartella temporanea del sistema, che il sistema può svuotare. " +
				"Arresta Polyfin, sposta questa cartella in %s, poi riavvia Polyfin; oppure indica la cartella da usare in POLYFIN_DATA_DIR.",
			"O Polyfin guarda seus arquivos em %s, a pasta de dados padrão das versões anteriores, na pasta temporária do sistema, que o sistema pode esvaziar. " +
				"Pare o Polyfin, mova essa pasta para %s e inicie o Polyfin novamente; ou indique a pasta a usar em POLYFIN_DATA_DIR."},
			p.Path, p.MoveTo)
	case problemDataFolderShared:
		if p.Failure == "owner" {
			return say(i18n.Text{"Polyfin’s data folder, %s, belongs to another user of this system, who can change the files Polyfin keeps and runs there. " +
				"Give it to the user Polyfin runs as with %s, then restart Polyfin.",
				"Le dossier de données de Polyfin, %s, appartient à un autre utilisateur de ce système, qui peut modifier les fichiers que Polyfin y garde et y exécute. " +
					"Donnez-le à l’utilisateur sous lequel Polyfin s’exécute avec %s, puis redémarrez Polyfin.",
				"Der Datenordner von Polyfin, %s, gehört einem anderen Benutzer dieses Systems, der die Dateien ändern kann, die Polyfin dort ablegt und ausführt. " +
					"Übergib ihn mit %s dem Benutzer, unter dem Polyfin läuft, und starte Polyfin dann neu.",
				"La carpeta de datos de Polyfin, %s, pertenece a otro usuario de este sistema, que puede cambiar los archivos que Polyfin guarda y ejecuta allí. " +
					"Désela al usuario con el que se ejecuta Polyfin mediante %s y luego reinicie Polyfin.",
				"La cartella dei dati di Polyfin, %s, appartiene a un altro utente di questo sistema, che può modificare i file che Polyfin vi tiene ed esegue. " +
					"Assegnala all’utente con cui Polyfin è in esecuzione con %s, poi riavvia Polyfin.",
				"A pasta de dados do Polyfin, %s, pertence a outro usuário deste sistema, que pode alterar os arquivos que o Polyfin guarda e executa nela. " +
					"Passe-a para o usuário com que o Polyfin é executado usando %s, depois reinicie o Polyfin."},
				p.Path, p.Command)
		}
		return say(i18n.Text{"Polyfin’s data folder, %s, can be written by its group or by others: another account of this system can change the files Polyfin keeps and runs there. " +
			"Take that away with %s, then restart Polyfin.",
			"Le dossier de données de Polyfin, %s, est accessible en écriture à son groupe ou aux autres\u202f: un autre compte de ce système peut modifier les fichiers que Polyfin y garde et y exécute. " +
				"Retirez ce droit avec %s, puis redémarrez Polyfin.",
			"Der Datenordner von Polyfin, %s, ist für seine Gruppe oder für andere beschreibbar: Ein anderes Konto dieses Systems kann die Dateien ändern, die Polyfin dort ablegt und ausführt. " +
				"Entferne dieses Recht mit %s und starte Polyfin dann neu.",
			"La carpeta de datos de Polyfin, %s, admite escritura de su grupo o de otros: otra cuenta de este sistema puede cambiar los archivos que Polyfin guarda y ejecuta allí. " +
				"Quite ese permiso con %s y luego reinicie Polyfin.",
			"La cartella dei dati di Polyfin, %s, è scrivibile dal suo gruppo o da altri: un altro account di questo sistema può modificare i file che Polyfin vi tiene ed esegue. " +
				"Togli questo permesso con %s, poi riavvia Polyfin.",
			"A pasta de dados do Polyfin, %s, pode ser gravada pelo grupo dela ou por outros: outra conta deste sistema pode alterar os arquivos que o Polyfin guarda e executa nela. " +
				"Retire essa permissão com %s, depois reinicie o Polyfin."},
			p.Path, p.Command)
	case problemCollationVersion:
		reindex, refresh := collationCommands(p.Name)
		return say(i18n.Text{"The collation version of the database %[1]s changed: PostgreSQL recorded %[2]s, and the system’s collation library now provides %[3]s. " +
			"Its text indexes may be out of order, which can hide rows or duplicate them. " +
			"To repair them, stop Polyfin, then, connected as the database’s owner, run %[4]s and then %[5]s",
			"La version de collation de la base de données %[1]s a changé\u202f: PostgreSQL a enregistré %[2]s, et la bibliothèque de collation du système fournit maintenant %[3]s. " +
				"Ses index de texte peuvent ne plus être dans l’ordre, ce qui peut masquer des lignes ou les dupliquer. " +
				"Pour les réparer, arrêtez Polyfin, puis, connecté en tant que propriétaire de la base, exécutez %[4]s puis %[5]s",
			"Die Collation-Version der Datenbank %[1]s hat sich geändert: PostgreSQL hat %[2]s vermerkt, und die Collation-Bibliothek des Systems liefert jetzt %[3]s. " +
				"Ihre Textindizes sind womöglich nicht mehr richtig sortiert, wodurch Zeilen verborgen oder doppelt vorhanden sein können. " +
				"Zur Reparatur stoppe Polyfin und führe dann, als Eigentümer mit der Datenbank verbunden, Folgendes aus: %[4]s, danach %[5]s",
			"La versión de intercalación (collation) de la base de datos %[1]s cambió: PostgreSQL registró %[2]s, y la biblioteca de intercalación del sistema ahora proporciona %[3]s. " +
				"Sus índices de texto pueden estar desordenados, lo que puede ocultar filas o duplicarlas. " +
				"Para repararlos, detenga Polyfin y luego, conectado como propietario de la base de datos, ejecute %[4]s y después %[5]s",
			"La versione di collation del database %[1]s è cambiata: PostgreSQL ha registrato %[2]s, e la libreria di collation del sistema ora fornisce %[3]s. " +
				"I suoi indici di testo potrebbero non essere più in ordine, il che può nascondere righe o duplicarle. " +
				"Per ripararli, arresta Polyfin, poi, connesso come proprietario del database, esegui %[4]s e poi %[5]s",
			"A versão de collation do banco de dados %[1]s mudou: o PostgreSQL registrou %[2]s, e a biblioteca de collation do sistema agora fornece %[3]s. " +
				"Os índices de texto dele podem estar fora de ordem, o que pode esconder linhas ou duplicá-las. " +
				"Para repará-los, pare o Polyfin e depois, conectado como dono do banco de dados, execute %[4]s e depois %[5]s"},
			p.Name, p.Previous, p.Version, reindex, refresh)
	case problemThemeCopyMissing:
		return say(i18n.Text{"The copy of the web player theme misses %d of its %d files in Polyfin’s data folder, as after a backup restored on another system: browsers load them from their original addresses meanwhile, which needs the internet. Update the copy under Settings › Web player, or choose another theme.",
			"La copie du thème du lecteur web n’a plus %d de ses %d fichiers dans le dossier de données de Polyfin, comme après la restauration d’une sauvegarde sur un autre système\u202f: les navigateurs les chargent en attendant depuis leurs adresses d’origine, ce qui demande internet. Mettez la copie à jour dans Paramètres › Lecteur web, ou choisissez un autre thème.",
			"Der Kopie des Web-Player-Themes fehlen %d ihrer %d Dateien im Datenordner von Polyfin, wie nach dem Wiederherstellen einer Sicherung auf einem anderen System: Browser laden sie bis dahin von ihren ursprünglichen Adressen, was Internet braucht. Aktualisiere die Kopie unter Einstellungen › Web-Player oder wähle ein anderes Theme.",
			"A la copia del tema del reproductor web le faltan %d de sus %d archivos en la carpeta de datos de Polyfin, como tras restaurar una copia de seguridad en otro sistema: mientras tanto, los navegadores los cargan desde sus direcciones originales, lo que requiere internet. Actualice la copia en Ajustes › Reproductor web, o elija otro tema.",
			"Alla copia del tema del lettore web mancano %d dei suoi %d file nella cartella dei dati di Polyfin, come dopo il ripristino di un backup su un altro sistema: nel frattempo i browser li caricano dai loro indirizzi originali, il che richiede internet. Aggiorna la copia in Impostazioni › Lettore web, oppure scegli un altro tema.",
			"Faltam à cópia do tema do player web %d dos seus %d arquivos na pasta de dados do Polyfin, como depois de restaurar um backup em outro sistema: enquanto isso, os navegadores os carregam dos endereços originais, o que exige internet. Atualize a cópia em Configurações › Player web, ou escolha outro tema."}, p.Missing, p.Files)
	case problemNVIDIADriver:
		return say(i18n.Text{"The NVIDIA graphics card does not convert video: its driver is older than version %s, which FFmpeg needs for NVENC. Update the driver to use the card.",
			"La carte graphique NVIDIA ne convertit pas la vidéo\u202f: son pilote est antérieur à la version %s, dont FFmpeg a besoin pour NVENC. Mettez à jour le pilote pour utiliser la carte.",
			"Die NVIDIA-Grafikkarte konvertiert keine Videos: Ihr Treiber ist älter als Version %s, die FFmpeg für NVENC braucht. Aktualisiere den Treiber, um die Karte zu nutzen.",
			"La tarjeta gráfica NVIDIA no convierte el vídeo: su controlador es anterior a la versión %s, que FFmpeg necesita para NVENC. Actualice el controlador para usar la tarjeta.",
			"La scheda grafica NVIDIA non converte i video: il suo driver è precedente alla versione %s, necessaria a FFmpeg per NVENC. Aggiorna il driver per usare la scheda.",
			"A placa de vídeo NVIDIA não converte vídeo: o driver dela é anterior à versão %s, de que o FFmpeg precisa para o NVENC. Atualize o driver para usar a placa."}, p.Name)
	case problemOlderDriverFFmpeg:
		if p.Failure == "encode" {
			return say(i18n.Text{"The NVIDIA graphics card does not convert video, with the FFmpeg for drivers older than version 610 either: %s",
				"La carte graphique NVIDIA ne convertit pas la vidéo, même avec le FFmpeg pour les pilotes antérieurs à la version 610\u202f: %s",
				"Die NVIDIA-Grafikkarte konvertiert keine Videos, auch nicht mit dem FFmpeg für Treiber älter als Version 610: %s",
				"La tarjeta gráfica NVIDIA no convierte el vídeo, tampoco con el FFmpeg para controladores anteriores a la versión 610: %s",
				"La scheda grafica NVIDIA non converte i video, nemmeno con l’FFmpeg per i driver precedenti alla versione 610: %s",
				"A placa de vídeo NVIDIA não converte vídeo, nem com o FFmpeg para drivers anteriores à versão 610: %s"}, p.Error)
		}
		return say(i18n.Text{"The NVIDIA graphics card does not convert video: its driver is older than version 610, and the FFmpeg for such drivers could not be downloaded: %s. Polyfin tries again at its next start, or when the conversion settings are saved.",
			"La carte graphique NVIDIA ne convertit pas la vidéo\u202f: son pilote est antérieur à la version 610, et le FFmpeg pour ces pilotes n’a pas pu être téléchargé\u202f: %s. Polyfin réessaie à son prochain démarrage, ou quand les réglages de conversion sont enregistrés.",
			"Die NVIDIA-Grafikkarte konvertiert keine Videos: Ihr Treiber ist älter als Version 610, und das FFmpeg für solche Treiber konnte nicht heruntergeladen werden: %s. Polyfin versucht es beim nächsten Start erneut oder wenn die Konvertierungseinstellungen gespeichert werden.",
			"La tarjeta gráfica NVIDIA no convierte el vídeo: su controlador es anterior a la versión 610 y no se pudo descargar el FFmpeg para esos controladores: %s. Polyfin lo vuelve a intentar en su próximo inicio o cuando se guardan los ajustes de conversión.",
			"La scheda grafica NVIDIA non converte i video: il suo driver è precedente alla versione 610 e non è stato possibile scaricare l’FFmpeg per questi driver: %s. Polyfin riprova al prossimo avvio o quando vengono salvate le impostazioni di conversione.",
			"A placa de vídeo NVIDIA não converte vídeo: o driver dela é anterior à versão 610, e não foi possível baixar o FFmpeg para esses drivers: %s. O Polyfin tenta de novo na próxima inicialização, ou quando as configurações de conversão são salvas."}, p.Error)
	}
	return leftoverProblemText(p, language)
}

// collationCommands are the commands that rebuild the indexes of the
// database named name and then record its new collation version, the name
// quoted as an identifier. Run in this order: the version recorded first
// would hide indexes still out of order.
func collationCommands(name string) (reindex, refresh string) {
	quoted := `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	return "REINDEX DATABASE " + quoted + ";", "ALTER DATABASE " + quoted + " REFRESH COLLATION VERSION;"
}

// ocrLanguageName names a language by its Tesseract code, in English:
// "jpn" is Japanese. A code no language has is its own name.
func ocrLanguageName(code string) string {
	base, _, _ := strings.Cut(code, "_")
	bibliographic := localization.LanguageCode(base)
	for _, l := range localization.Languages() {
		if l.Bibliographic == bibliographic {
			return l.Name
		}
	}
	return code
}

// gigabytes writes bytes in gigabytes with one decimal, as language
// writes it: a decimal point in English, a comma in the others, and "Go"
// in French.
func gigabytes(bytes int64, language string) string {
	text := strconv.FormatFloat(float64(bytes)/1e9, 'f', 1, 64)
	switch language {
	case "en":
		return text + " GB"
	case "fr":
		return strings.Replace(text, ".", ",", 1) + " Go"
	}
	return strings.Replace(text, ".", ",", 1) + " GB"
}

// unstartedFor is how long Health tells of a torrent that did not start,
// unless a torrent starts meanwhile: as long as a play leaves its version
// out.
const unstartedFor = 15 * time.Minute

// routeStoppedFor is how long Health tells of a torrent its route stopped
// while it played, and of the outages of the route plays went on through:
// as long as of a torrent that did not start.
const routeStoppedFor = unstartedFor

// upperFirst is text with its first letter in capitals, as a sentence
// starts.
func upperFirst(text string) string {
	r, size := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(r)) + text[size:]
}
