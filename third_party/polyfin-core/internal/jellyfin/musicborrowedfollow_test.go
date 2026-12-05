package jellyfin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/addons"
)

// Songs whose artwork the addon fixes: the artist only songs name keeps
// the old one. Also: the headers an album's borrowed image is served with.
func TestBorrowedArtworkFollowsTheSongs(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "wave", "cover")
	var server *httptest.Server
	art := func(name string) string { return server.URL + "/art/" + name + ".png" }
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		picture := "wave"
		if r.URL.Query().Get("edition") == "two" {
			// The addon now gives the songs their cover.
			picture = "cover"
		}
		track := map[string]any{"id": "w1", "title": "Tide Tape", "artist": "Oren Vale", "album": "Shore Tapes", "albumId": "st", "duration": 10,
			"artworkURL": art(picture)}
		switch path := r.URL.Path; {
		case path == "/manifest.json":
			answer(map[string]any{"id": "com.example.tapes", "name": "Tapes", "version": "1.0.0", "resources": []string{"search", "stream", "settings"},
				"types": []string{"track", "album", "artist"}, "catalogs": []any{},
				"settings": []any{map[string]any{"key": "edition", "type": "select", "label": "Edition", "default": "one",
					"options": []any{map[string]string{"value": "one", "label": "One"}, map[string]string{"value": "two", "label": "Two"}}}}})
		case path == "/search":
			answer(map[string]any{"tracks": []any{track}})
		case path == "/album/st":
			answer(map[string]any{"id": "st", "title": "Shore Tapes", "artist": "Oren Vale", "tracks": []any{track}})
		case strings.HasPrefix(path, "/art/"):
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(images[strings.TrimSuffix(strings.TrimPrefix(path, "/art/"), ".png")])
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	installed, err := s.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false)
	if err != nil {
		t.Fatal(err)
	}
	listener := s.user("listener", nil)
	token := s.signIn("listener", "web")
	user := listener.ID.String()
	which := func(id, tag string) string {
		t.Helper()
		status, body := borrowImage(t, s, id, tag)
		for name, picture := range images {
			if status == http.StatusOK && bytes.Equal(body, picture) {
				return name
			}
		}
		return ""
	}
	look := func(when string) {
		t.Helper()
		var found QueryResult
		s.get(t, "/Items?userId="+user+"&searchTerm=tape&IncludeItemTypes=Audio&Recursive=true", token, &found)
		song := borrowNamed(found.Items)["Tide Tape"]
		var artist, album BaseItemDto
		s.get(t, "/Users/"+user+"/Items/"+(*song.ArtistItems)[0].Id, token, &artist)
		s.get(t, "/Users/"+user+"/Items/"+song.AlbumId, token, &album)
		t.Logf("%s: song %q, its album %q, its artist %q", when, which(song.Id, song.ImageTags["Primary"]),
			which(album.Id, album.ImageTags["Primary"]), which(artist.Id, artist.ImageTags["Primary"]))
		if when == "after the fix" && which(artist.Id, artist.ImageTags["Primary"]) != "cover" {
			t.Errorf("after the addon fixed its songs' artwork, the artist only they name still shows the old picture")
		}
		if when == "after the fix" && which(album.Id, album.ImageTags["Primary"]) != "cover" {
			t.Errorf("after the addon fixed its songs' artwork, the album without its own still shows the old picture")
		}
		if when == "before" {
			response, err := testClient.Get(s.url + "/Items/" + album.Id + "/Images/Primary?tag=" + album.ImageTags["Primary"])
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			t.Logf("the album's borrowed image by tag: %d, ETag %s, Cache-Control %q, Content-Type %s", response.StatusCode,
				response.Header.Get("ETag"), response.Header.Get("Cache-Control"), response.Header.Get("Content-Type"))
		}
	}
	look("before")
	if _, err := s.addons.SetSettings(t.Context(), addons.Shared(), installed.ID, map[string]string{"edition": "two"}); err != nil {
		t.Fatal(err)
	}
	look("after the fix")
}
