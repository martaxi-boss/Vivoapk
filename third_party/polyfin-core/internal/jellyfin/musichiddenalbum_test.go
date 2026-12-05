package jellyfin

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// A clean song without artwork on an explicit album: the album is hidden
// from a child, its cover should not reach them as the song's album image.
func TestSongsNameNoHiddenAlbumCover(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "dark")
	url := borrowAddon(t, images, func(art func(string) string) (any, map[string]any) {
		return map[string]any{
			"tracks": []any{map[string]any{"id": "c1", "title": "Clean Verse", "artist": "Noor Hale", "album": "Night Ink", "albumId": "ni", "duration": 10}},
			"albums": []any{map[string]any{"id": "ni", "title": "Night Ink", "artist": "Noor Hale", "artworkURL": art("dark"), "explicit": true}},
		}, map[string]any{}
	})
	if _, err := s.addons.Install(t.Context(), addons.Shared(), url, false); err != nil {
		t.Fatal(err)
	}
	// An adult lists the album first: its record, explicit, holds its cover.
	adult := s.user("adult", nil)
	adultToken := s.signIn("adult", "web")
	var listed QueryResult
	s.get(t, "/Items?userId="+adult.ID.String()+"&searchTerm=night&IncludeItemTypes=Audio,MusicAlbum&Recursive=true", adultToken, &listed)
	if _, ok := borrowNamed(listed.Items)["Night Ink"]; !ok {
		t.Fatalf("the adult's search: %v", itemNames(listed.Items))
	}
	child := s.user("child", func(c *accounts.UserChanges) { c.Parental = &accounts.ParentalControl{MaxRating: new(10)} })
	token := s.signIn("child", "web")
	for round := 1; round <= 2; round++ {
		var found QueryResult
		s.get(t, "/Items?userId="+child.ID.String()+"&searchTerm=night&IncludeItemTypes=Audio,MusicAlbum&Recursive=true", token, &found)
		items := borrowNamed(found.Items)
		if _, shown := items["Night Ink"]; shown {
			t.Fatalf("the child sees the explicit album")
		}
		song := items["Clean Verse"]
		if song.AlbumPrimaryImageTag == "" {
			t.Logf("listing %d: Clean Verse names no album image", round)
			continue
		}
		status, body := borrowImage(t, s, song.AlbumId, song.AlbumPrimaryImageTag)
		if status == http.StatusOK && bytes.Equal(body, images["dark"]) {
			t.Errorf("listing %d: Clean Verse names the cover of the explicit album hidden from the child", round)
		}
	}
}
