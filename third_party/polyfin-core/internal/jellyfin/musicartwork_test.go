package jellyfin

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/eclipse"
)

// artAddon is a music addon whose items give artwork, or none, as many
// addons do: a song without its own on an album with one, albums and an
// artist without any, their songs with theirs.
type artAddon struct {
	url    string
	images map[string][]byte
}

func newArtAddon(t *testing.T) artAddon {
	t.Helper()
	a := artAddon{images: map[string][]byte{}}
	for i, name := range []string{"glass", "ember", "lantern", "choir", "dusk"} {
		picture := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for x := range 4 {
			for y := range 4 {
				picture.Set(x, y, color.RGBA{R: uint8(40 * i), G: 90, B: 160, A: 255})
			}
		}
		var out bytes.Buffer
		if err := png.Encode(&out, picture); err != nil {
			t.Fatal(err)
		}
		a.images[name] = out.Bytes()
	}
	var server *httptest.Server
	art := func(name string) string {
		if name == "" {
			return ""
		}
		return server.URL + "/art/" + name + ".png"
	}
	track := func(id, title, artist, album, albumID, artwork string) map[string]any {
		return map[string]any{"id": id, "title": title, "artist": artist, "album": album, "albumId": albumID, "duration": 10,
			"artworkURL": art(artwork)}
	}
	album := func(id, title, artist, artwork string, tracks ...any) map[string]any {
		return map[string]any{"id": id, "title": title, "artist": artist, "artworkURL": art(artwork), "tracks": tracks}
	}
	paleHour := func() any { return track("t1", "Pale Hour", "Lumen Drift", "Glass Tide", "glass", "") }
	slowEmber := func() any { return track("t2", "Slow Ember", "Lumen Drift", "Glass Tide", "glass", "ember") }
	lowLantern := func() any { return track("t3", "Low Lantern", "Cobalt Choir", "Night Rooms", "rooms", "lantern") }
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch path := r.URL.Path; {
		case path == "/manifest.json":
			answer(map[string]any{"id": "com.example.covers", "name": "Covers", "version": "1.0.0", "resources": []string{"search", "stream"},
				"types": []string{"track", "album", "artist", "playlist"}, "catalogs": []any{}})
		case path == "/search":
			// The album its songs name lists its artwork; the others none.
			answer(map[string]any{"tracks": []any{paleHour(), slowEmber(), lowLantern()},
				"albums": []any{album("glass", "Glass Tide", "Lumen Drift", "glass"), album("rooms", "Night Rooms", "Cobalt Choir", ""),
					album("dusk", "Dusk Lines", "Cobalt Choir", "")},
				"artists":   []any{map[string]any{"id": "cobalt", "name": "Cobalt Choir", "artworkURL": art("choir")}},
				"playlists": []any{map[string]any{"id": "mix", "title": "Rooms Mix", "creator": "Cobalt Choir"}}})
		case path == "/playlist/mix":
			answer(map[string]any{"id": "mix", "title": "Rooms Mix", "creator": "Cobalt Choir", "tracks": []any{lowLantern(), slowEmber()}})
		case path == "/album/glass":
			answer(album("glass", "Glass Tide", "Lumen Drift", "", paleHour(), slowEmber()))
		case path == "/album/rooms":
			answer(album("rooms", "Night Rooms", "Cobalt Choir", "", lowLantern()))
		case path == "/album/dusk":
			answer(album("dusk", "Dusk Lines", "Cobalt Choir", "", track("t4", "Grey Wire", "Cobalt Choir", "Dusk Lines", "dusk", "dusk")))
		case path == "/artist/cobalt":
			answer(map[string]any{"id": "cobalt", "name": "Cobalt Choir", "artworkURL": art("choir"), "topTracks": []any{lowLantern()},
				"albums": []any{album("rooms", "Night Rooms", "Cobalt Choir", ""), album("dusk", "Dusk Lines", "Cobalt Choir", "")}})
		case strings.HasPrefix(path, "/art/"):
			picture, ok := a.images[strings.TrimSuffix(strings.TrimPrefix(path, "/art/"), ".png")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	a.url = server.URL + "/manifest.json"
	return a
}

// primary downloads the Primary image of the item id, as apps ask for it,
// by its tag.
func primary(t *testing.T, s testServer, id, tag string) []byte {
	t.Helper()
	status, body := s.call(http.MethodGet, "/Items/"+id+"/Images/Primary?tag="+tag, "", nil)
	if status != http.StatusOK {
		t.Fatalf("the image of %s: %d %s", id, status, body)
	}
	return body
}

func byName(items []BaseItemDto) map[string]BaseItemDto {
	found := map[string]BaseItemDto{}
	for _, item := range items {
		found[item.Name] = item
	}
	return found
}

// A song without its own artwork shows its album's, as on Jellyfin: apps
// draw the album's image, which AlbumPrimaryImageTag names. A song with its
// own still names its album's there.
func TestSongsWithoutArtworkShowTheirAlbums(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	addon := newArtAddon(t)
	token, user, _ := listening(t, s, addon.url)
	var found QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=tide&IncludeItemTypes=Audio,MusicAlbum&Recursive=true", token, &found)
	items := byName(found.Items)
	album, pale, ember := items["Glass Tide"], items["Pale Hour"], items["Slow Ember"]
	cover := album.ImageTags["Primary"]
	if cover == "" || !bytes.Equal(primary(t, s, album.Id, cover), addon.images["glass"]) {
		t.Fatalf("the album's artwork: %v", album.ImageTags)
	}
	check := func(where string, song BaseItemDto, own bool) {
		t.Helper()
		if _, has := song.ImageTags["Primary"]; has != own {
			t.Errorf("%s: %s has its own image %v, want %v", where, song.Name, has, own)
		}
		if song.AlbumId != album.Id || song.AlbumPrimaryImageTag != cover {
			t.Errorf("%s: %s names album %s with tag %q, want %s with %q", where, song.Name, song.AlbumId, song.AlbumPrimaryImageTag, album.Id, cover)
			return
		}
		if !bytes.Equal(primary(t, s, song.AlbumId, song.AlbumPrimaryImageTag), addon.images["glass"]) {
			t.Errorf("%s: %s's album image is not the album's artwork", where, song.Name)
		}
	}
	check("search", pale, false)
	check("search", ember, true)
	// Listed on the album's page, which gives no artwork, and opened.
	var tracks QueryResult
	s.get(t, "/Items?userId="+user+"&ParentId="+album.Id, token, &tracks)
	check("album page", byName(tracks.Items)["Pale Hour"], false)
	var details BaseItemDto
	s.get(t, "/Users/"+user+"/Items/"+pale.Id, token, &details)
	check("details", details, false)
}

// An album, an artist or a playlist whose addon gives no artwork shows
// that of their songs: in lists, as the first song naming them showed it,
// and once opened, that of their page's first song or album. An artist's
// own picture, once found, stays in lists.
func TestAlbumsArtistsAndPlaylistsWithoutArtworkShowTheirSongs(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	addon := newArtAddon(t)
	token, user, views := listening(t, s, addon.url)
	tag := func(item BaseItemDto) string {
		t.Helper()
		var details BaseItemDto
		s.get(t, "/Users/"+user+"/Items/"+item.Id, token, &details)
		return details.ImageTags["Primary"]
	}
	shows := func(where string, item BaseItemDto, tag, want string) {
		t.Helper()
		if tag == "" {
			t.Errorf("%s: %s shows no artwork", where, item.Name)
			return
		}
		if !bytes.Equal(primary(t, s, item.Id, tag), addon.images[want]) {
			t.Errorf("%s: %s does not show %s", where, item.Name, want)
		}
	}
	var found QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=rooms&IncludeItemTypes=Audio,MusicAlbum,Playlist&Recursive=true", token, &found)
	items := byName(found.Items)
	rooms, dusk, mix := items["Night Rooms"], items["Dusk Lines"], items["Rooms Mix"]
	shows("search", rooms, rooms.ImageTags["Primary"], "lantern")
	shows("details", dusk, tag(dusk), "dusk")
	shows("details", mix, tag(mix), "lantern")
	var songs QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=tide&IncludeItemTypes=Audio&Recursive=true", token, &songs)
	pale := byName(songs.Items)["Pale Hour"]
	if pale.ArtistItems == nil || len(*pale.ArtistItems) != 1 {
		t.Fatalf("Pale Hour's artists: %v", pale.ArtistItems)
	}
	drift := BaseItemDto{Id: (*pale.ArtistItems)[0].Id, Name: (*pale.ArtistItems)[0].Name}
	// Opened, an artist the addon has no picture of borrows their first
	// album's artwork, which lists then keep.
	shows("details", drift, tag(drift), "glass")

	// The artists of the songs a user marked favorite, in their My music.
	for _, song := range []BaseItemDto{pale, byName(found.Items)["Low Lantern"]} {
		if status, body := s.call(http.MethodPost, "/UserFavoriteItems/"+song.Id, app("web", token), nil); status != http.StatusOK {
			t.Fatalf("%s: %d %s", song.Name, status, body)
		}
	}
	artists := func() map[string]BaseItemDto {
		t.Helper()
		var result QueryResult
		s.get(t, "/Artists/AlbumArtists?userId="+user+"&ParentId="+views[eclipse.MyMusicName], token, &result)
		return byName(result.Items)
	}
	listed := artists()
	shows("My music", listed["Lumen Drift"], listed["Lumen Drift"].ImageTags["Primary"], "glass")
	choir := listed["Cobalt Choir"]
	shows("details", choir, tag(choir), "choir")
	choir = artists()["Cobalt Choir"]
	shows("My music once opened", choir, choir.ImageTags["Primary"], "choir")
}

// A DLNA device gets the album's artwork for a song without its own.
func TestDLNASongsWithoutArtworkShowTheirAlbums(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	addon := newArtAddon(t)
	token, user, _ := listening(t, s, addon.url)
	var found QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=tide&IncludeItemTypes=MusicAlbum&Recursive=true", token, &found)
	album := byName(found.Items)["Glass Tide"]
	d := shareOverDLNA(t, s)
	if response, _ := fetch(t, d.site+"/dlna/description.xml", nil); response.StatusCode != http.StatusOK {
		t.Fatalf("description: %d", response.StatusCode)
	}
	id, err := accounts.ParseID(user)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := s.store.User(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	d.show(t, listener)
	result := d.browse(t, "M"+album.Id, "BrowseDirectChildren", 0, 10)
	var parsed struct {
		Items []struct {
			Title string `xml:"title"`
			Art   string `xml:"albumArtURI"`
		} `xml:"item"`
	}
	if err := xml.Unmarshal([]byte(result.didl), &parsed); err != nil {
		t.Fatalf("DIDL: %v\n%s", err, result.didl)
	}
	art := ""
	for _, item := range parsed.Items {
		if item.Title == "Pale Hour" {
			art = item.Art
		}
	}
	if art == "" {
		t.Fatalf("Pale Hour has no art: %s", result.didl)
	}
	if response, body := fetch(t, art, nil); response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "image/jpeg" || len(body) == 0 {
		t.Errorf("Pale Hour's art: %d %s", response.StatusCode, response.Header.Get("Content-Type"))
	}
}
