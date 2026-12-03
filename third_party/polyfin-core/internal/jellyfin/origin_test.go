package jellyfin

import (
	"testing"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/torrent"
)

// An origin names the host a version is read from, never its path, query,
// port or credentials, and none for a torrent, whose route it tells
// instead, a local folder or an S3 bucket.
func TestOriginTellsTheSourceHostOrTheTorrentRoute(t *testing.T) {
	t.Parallel()
	key := "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk="
	wireGuard := torrent.Settings{WireGuard: "[Interface]\nPrivateKey = " + key + "\nAddress = 10.2.0.2/32\n[Peer]\nPublicKey = " + key +
		"\nEndpoint = vpn.example.com:51820\nAllowedIPs = 0.0.0.0/0\n"}
	stremio := addons.Addon{Kind: addons.KindStremio, ChosenName: "Demo Catalog"}
	local := func(address string) addons.Addon {
		return addons.Addon{Kind: addons.KindLocal, ManifestURL: address, ChosenName: "Shelf"}
	}
	for _, c := range []struct {
		name     string
		version  library.Version
		addon    addons.Addon
		settings torrent.Settings
		want     Origin
	}{
		{"a link", library.Version{URL: "https://user:secret@cdn.example.net:8443/play/file.mkv?token=abc"}, stremio, torrent.Settings{},
			Origin{Kind: OriginAddon, Name: "Demo Catalog", Host: "cdn.example.net"}},
		{"a torrent over WireGuard", library.Version{URL: "magnet:?xt=urn:btih:abc&tr=http://tracker.example.org", Torrent: &library.Torrent{InfoHash: "abc"}},
			stremio, wireGuard, Origin{Kind: OriginTorrent, Name: "Demo Catalog", Route: torrent.RouteWireGuard, RouteName: "vpn.example.com:51820"}},
		{"a torrent through a proxy", library.Version{Torrent: &library.Torrent{InfoHash: "abc"}}, stremio,
			torrent.Settings{Proxy: "10.0.0.2:1080", ProxyUser: "user", ProxyPassword: "secret"},
			Origin{Kind: OriginTorrent, Name: "Demo Catalog", Route: torrent.RouteProxy, RouteName: "10.0.0.2:1080"}},
		{"a torrent with no route", library.Version{Torrent: &library.Torrent{InfoHash: "abc"}}, stremio, torrent.Settings{},
			Origin{Kind: OriginTorrent, Name: "Demo Catalog"}},
		{"a local folder", library.Version{URL: "/media/movies/file.mkv", LocalFolder: true}, local("/media/movies"), wireGuard,
			Origin{Kind: OriginLocalFolder, Name: "Shelf"}},
		{"an SMB share", library.Version{URL: "smb://nas.lan/movies/file.mkv", LocalFolder: true}, local("smb://nas.lan:445/movies"), torrent.Settings{},
			Origin{Kind: OriginNetworkShare, Name: "Shelf", Host: "nas.lan"}},
		{"an S3 bucket", library.Version{URL: "s3://bucket/file.mkv", LocalFolder: true}, local("s3://bucket/movies"), torrent.Settings{},
			Origin{Kind: OriginNetworkShare, Name: "Shelf"}},
		{"an IPTV stream", library.Version{URL: "http://iptv.example.com/live/1.ts"}, addons.Addon{Kind: addons.KindM3U, ChosenName: "Channels"},
			torrent.Settings{}, Origin{Kind: OriginIPTV, Name: "Channels", Host: "iptv.example.com"}},
	} {
		read := false
		settings := func() torrent.Settings {
			read = true
			return c.settings
		}
		if got := originOf(c.version, c.addon, true, false, settings); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
		// The settings are copied for a torrent only.
		if torrentPlay := c.version.Torrent != nil; read != torrentPlay {
			t.Errorf("%s: settings read %v", c.name, read)
		}
	}
}
