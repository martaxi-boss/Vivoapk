package jellyfin

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/moodiness/polyfin/internal/eclipse"
)

// an albums view derived from songs (My music) shows the
// first listed song's own artwork in place of the album's cover.
func TestDerivedAlbumsKeepTheirCover(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "cover", "own")
	url := borrowAddon(t, images, func(art func(string) string) (any, map[string]any) {
		track := func(id, title, artwork string) map[string]any {
			return map[string]any{"id": id, "title": title, "artist": "Ada Fenn", "album": "Paper Lights", "albumId": "pl", "duration": 10,
				"artworkURL": art(artwork)}
		}
		album := map[string]any{"id": "pl", "title": "Paper Lights", "artist": "Ada Fenn", "artworkURL": art("cover")}
		return map[string]any{"tracks": []any{track("p1", "Paper One", "own"), track("p2", "Paper Two", "")}, "albums": []any{album}},
			map[string]any{"/album/pl": map[string]any{"id": "pl", "title": "Paper Lights", "artist": "Ada Fenn", "artworkURL": art("cover"),
				"tracks": []any{track("p1", "Paper One", "own"), track("p2", "Paper Two", "")}}}
	})
	token, user, views := listening(t, s, url)
	var found QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=paper&IncludeItemTypes=Audio,MusicAlbum&Recursive=true", token, &found)
	items := borrowNamed(found.Items)
	which := func(where, id, tag string) string {
		t.Helper()
		status, body := borrowImage(t, s, id, tag)
		for name, picture := range images {
			if status == http.StatusOK && bytes.Equal(body, picture) {
				t.Logf("%s: %s", where, name)
				return name
			}
		}
		t.Logf("%s: %d", where, status)
		return ""
	}
	album := items["Paper Lights"]
	which("the album in search", album.Id, album.ImageTags["Primary"])
	if status, body := s.call(http.MethodPost, "/UserFavoriteItems/"+items["Paper One"].Id, app("web", token), nil); status != http.StatusOK {
		t.Fatalf("favorite: %d %s", status, body)
	}
	var mine QueryResult
	s.get(t, "/Items?userId="+user+"&ParentId="+views[eclipse.MyMusicName]+"&IncludeItemTypes=MusicAlbum&Recursive=true", token, &mine)
	derived := borrowNamed(mine.Items)["Paper Lights"]
	if got := which("the album in My music", derived.Id, derived.ImageTags["Primary"]); got != "cover" {
		t.Errorf("My music's albums view shows the album with %q, not its cover", got)
	}
	var songs QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=paper&IncludeItemTypes=Audio&Recursive=true", token, &songs)
	two := borrowNamed(songs.Items)["Paper Two"]
	which("Paper Two's AlbumPrimaryImageTag afterwards", two.AlbumId, two.AlbumPrimaryImageTag)
}
