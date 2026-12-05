package jellyfin

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// borrowArt serves 4x4 PNGs by name under /art/<name>.png, 404 for "gone".
func borrowArt(t *testing.T, names ...string) map[string][]byte {
	t.Helper()
	images := map[string][]byte{}
	for i, name := range names {
		picture := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for x := range 4 {
			for y := range 4 {
				picture.Set(x, y, color.RGBA{R: uint8(50 * (i + 1)), G: 30, B: 200, A: 255})
			}
		}
		var out bytes.Buffer
		if err := png.Encode(&out, picture); err != nil {
			t.Fatal(err)
		}
		images[name] = out.Bytes()
	}
	return images
}

// borrowAddon is an Eclipse addon answering every search with search, and
// pages with pages[path].
func borrowAddon(t *testing.T, images map[string][]byte, answers func(art func(string) string) (search any, pages map[string]any)) string {
	t.Helper()
	var server *httptest.Server
	art := func(name string) string {
		if name == "" {
			return ""
		}
		return server.URL + "/art/" + name + ".png"
	}
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		search, pages := answers(art)
		switch path := r.URL.Path; {
		case path == "/manifest.json":
			answer(map[string]any{"id": "com.example.review", "name": "Review", "version": "1.0.0", "resources": []string{"search", "stream"},
				"types": []string{"track", "album", "artist", "playlist"}, "catalogs": []any{}})
		case path == "/search":
			answer(search)
		case strings.HasPrefix(path, "/art/"):
			picture, ok := images[strings.TrimSuffix(strings.TrimPrefix(path, "/art/"), ".png")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			if page, ok := pages[path]; ok {
				answer(page)
				return
			}
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/manifest.json"
}

func borrowImage(t *testing.T, s testServer, id, tag string) (int, []byte) {
	t.Helper()
	return s.call(http.MethodGet, "/Items/"+id+"/Images/Primary?tag="+tag, "", nil)
}

func borrowNamed(items []BaseItemDto) map[string]BaseItemDto {
	found := map[string]BaseItemDto{}
	for _, item := range items {
		found[item.Name] = item
	}
	return found
}

// A user whose parental control hides explicit songs must not be shown an
// explicit song's artwork on the album, artist or playlist it lends it to.
func TestExplicitSongsLendNoArtwork(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "red", "blue")
	url := borrowAddon(t, images, func(art func(string) string) (any, map[string]any) {
		track := func(id, title string, explicit bool, artwork string) map[string]any {
			return map[string]any{"id": id, "title": title, "artist": "Vesper Line", "album": "Night Glass", "albumId": "ng", "duration": 10,
				"artworkURL": art(artwork), "explicit": explicit}
		}
		loud, quiet := track("t1", "Loud Hour", true, "red"), track("t2", "Quiet Hour", false, "blue")
		search := map[string]any{"tracks": []any{loud, quiet},
			"albums":    []any{map[string]any{"id": "ng", "title": "Night Glass", "artist": "Vesper Line"}},
			"playlists": []any{map[string]any{"id": "mix", "title": "Hour Mix", "creator": "Vesper Line"}}}
		return search, map[string]any{
			"/album/ng":     map[string]any{"id": "ng", "title": "Night Glass", "artist": "Vesper Line", "tracks": []any{loud, quiet}},
			"/playlist/mix": map[string]any{"id": "mix", "title": "Hour Mix", "creator": "Vesper Line", "tracks": []any{loud, quiet}},
		}
	})
	if _, err := s.addons.Install(t.Context(), addons.Shared(), url, false); err != nil {
		t.Fatal(err)
	}
	child := s.user("child", func(c *accounts.UserChanges) { c.Parental = &accounts.ParentalControl{MaxRating: new(10)} })
	token := s.signIn("child", "web")
	var found QueryResult
	s.get(t, "/Items?userId="+child.ID.String()+"&searchTerm=hour&IncludeItemTypes=Audio,MusicAlbum,Playlist&Recursive=true", token, &found)
	items := borrowNamed(found.Items)
	if _, shown := items["Loud Hour"]; shown {
		t.Fatalf("the child sees the explicit song: %v", itemNames(found.Items))
	}
	quiet, ok := items["Quiet Hour"]
	if !ok || quiet.ArtistItems == nil || len(*quiet.ArtistItems) != 1 {
		t.Fatalf("songs: %v", itemNames(found.Items))
	}
	shows := func(where, id, tag string) {
		t.Helper()
		if tag == "" {
			t.Logf("%s: no artwork", where)
			return
		}
		status, body := borrowImage(t, s, id, tag)
		switch {
		case status != http.StatusOK:
			t.Logf("%s: image %d", where, status)
		case bytes.Equal(body, images["red"]):
			t.Errorf("%s shows the artwork of the explicit song the child may not see", where)
		case bytes.Equal(body, images["blue"]):
			t.Logf("%s: shows the visible song's artwork", where)
		default:
			t.Logf("%s: other image", where)
		}
	}
	details := func(id string) BaseItemDto {
		t.Helper()
		var item BaseItemDto
		if status := s.get(t, "/Users/"+child.ID.String()+"/Items/"+id, token, &item); status != http.StatusOK {
			t.Fatalf("details of %s: %d", id, status)
		}
		return item
	}
	album, playlist := items["Night Glass"], items["Hour Mix"]
	shows("the album in search", album.Id, album.ImageTags["Primary"])
	shows("the song's AlbumPrimaryImageTag", quiet.AlbumId, quiet.AlbumPrimaryImageTag)
	artist := (*quiet.ArtistItems)[0].Id
	shows("the artist's details", artist, details(artist).ImageTags["Primary"])
	shows("the playlist's details", playlist.Id, details(playlist.Id).ImageTags["Primary"])
	shows("the album's details", album.Id, details(album.Id).ImageTags["Primary"])
}

// A song's artwork an album or artist borrowed that its host no longer
// has: the album and artist should show another song's, and a song
// without its own artwork should not name a dead album image.
func TestDeadBorrowedArtworkGivesWay(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "green")
	url := borrowAddon(t, images, func(art func(string) string) (any, map[string]any) {
		track := func(id, title, artwork string) map[string]any {
			return map[string]any{"id": id, "title": title, "artist": "Mira Holt", "album": "Grey Coast", "albumId": "gc", "duration": 10,
				"artworkURL": art(artwork)}
		}
		// The first song's artwork is gone from its host (404).
		return map[string]any{"tracks": []any{track("d1", "Cold Rain", "gone"), track("d2", "Warm Rain", "green"), track("d3", "Soft Rain", "")}},
			map[string]any{"/album/gc": map[string]any{"id": "gc", "title": "Grey Coast", "artist": "Mira Holt",
				"tracks": []any{track("d1", "Cold Rain", "gone"), track("d2", "Warm Rain", "green"), track("d3", "Soft Rain", "")}}}
	})
	token, user, _ := listening(t, s, url)
	search := func() map[string]BaseItemDto {
		t.Helper()
		var found QueryResult
		s.get(t, "/Items?userId="+user+"&searchTerm=rain&IncludeItemTypes=Audio&Recursive=true", token, &found)
		return borrowNamed(found.Items)
	}
	details := func(id string) BaseItemDto {
		t.Helper()
		var item BaseItemDto
		if status := s.get(t, "/Users/"+user+"/Items/"+id, token, &item); status != http.StatusOK {
			t.Fatalf("details of %s: %d", id, status)
		}
		return item
	}
	soft := search()["Soft Rain"]
	if soft.AlbumId == "" || soft.ArtistItems == nil {
		t.Fatalf("Soft Rain: %+v", soft)
	}
	album, artist := soft.AlbumId, (*soft.ArtistItems)[0].Id
	first := details(artist).ImageTags["Primary"]
	if first == "" {
		t.Fatal("the artist shows no artwork at first")
	}
	// An app asks for it: its host answers 404, Polyfin finds it dead.
	if status, _ := borrowImage(t, s, artist, first); status != http.StatusNotFound {
		t.Fatalf("the artist's first artwork: %d, want 404", status)
	}
	soft = search()["Soft Rain"]
	if soft.AlbumPrimaryImageTag != "" {
		status, _ := borrowImage(t, s, soft.AlbumId, soft.AlbumPrimaryImageTag)
		t.Logf("Soft Rain (no artwork of its own) names its album's image %q, which answers %d", soft.AlbumPrimaryImageTag, status)
		if status != http.StatusOK {
			t.Errorf("a song without artwork names a dead album image, so apps draw a blank card instead of their placeholder")
		}
	}
	for name, id := range map[string]string{"the artist": artist, "the album": album} {
		tag := details(id).ImageTags["Primary"]
		if tag == "" {
			t.Errorf("%s, once its borrowed artwork is dead, shows none, though another of its songs has artwork", name)
			continue
		}
		if status, body := borrowImage(t, s, id, tag); status != http.StatusOK || !bytes.Equal(body, images["green"]) {
			t.Errorf("%s: %d", name, status)
		}
	}
}
