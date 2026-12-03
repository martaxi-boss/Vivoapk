package jellyfin

import (
	"bytes"
	"net/http"
	"os"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/eclipse"
)

// Albums the addon lists with their own cover, which their songs show too,
// marked favorite before the upgrade: one with an explicit song, for an
// adult; one with clean songs only, for a child. Then migration 0300 runs
// on them, as at the upgrade.
func TestUpgradeKeepsTheAddonsCovers(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "ink", "sun")
	url := borrowAddon(t, images, func(art func(string) string) (any, map[string]any) {
		ink := map[string]any{"id": "x1", "title": "Loud Verse", "artist": "Noor Hale", "album": "Night Ink", "albumId": "ink", "duration": 10,
			"artworkURL": art("ink"), "explicit": true}
		sun := map[string]any{"id": "c1", "title": "Clean Verse", "artist": "Noor Hale", "album": "Day Sun", "albumId": "sun", "duration": 10,
			"artworkURL": art("sun")}
		return map[string]any{"tracks": []any{ink, sun},
				"albums": []any{map[string]any{"id": "ink", "title": "Night Ink", "artist": "Noor Hale", "artworkURL": art("ink")},
					map[string]any{"id": "sun", "title": "Day Sun", "artist": "Noor Hale", "artworkURL": art("sun")}}},
			map[string]any{}
	})
	token, user, views := listening(t, s, url)
	child := s.user("child", func(c *accounts.UserChanges) { c.Parental = &accounts.ParentalControl{MaxRating: new(10)} })
	childToken := s.signIn("child", "web")
	var found QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=verse&IncludeItemTypes=Audio,MusicAlbum&Recursive=true", token, &found)
	items := borrowNamed(found.Items)
	if items["Night Ink"].ImageTags["Primary"] == "" || items["Day Sun"].ImageTags["Primary"] == "" {
		t.Fatalf("the albums' own covers: %v %v", items["Night Ink"].ImageTags, items["Day Sun"].ImageTags)
	}
	favorite := func(token, id string) {
		t.Helper()
		if status, body := s.call(http.MethodPost, "/UserFavoriteItems/"+id, app("web", token), nil); status != http.StatusOK {
			t.Fatalf("favorite: %d %s", status, body)
		}
	}
	favorite(token, items["Night Ink"].Id)
	favorite(childToken, items["Day Sun"].Id)
	mine := func(who, token, userID, album string) string {
		t.Helper()
		var result QueryResult
		s.get(t, "/Items?userId="+userID+"&ParentId="+views[eclipse.MyMusicName]+"&IncludeItemTypes=MusicAlbum&Recursive=true", token, &result)
		item := borrowNamed(result.Items)[album]
		status, body := borrowImage(t, s, item.Id, item.ImageTags["Primary"])
		for name, picture := range images {
			if item.ImageTags["Primary"] != "" && status == http.StatusOK && bytes.Equal(body, picture) {
				return name
			}
		}
		return ""
	}
	t.Logf("before: the adult's My music shows Night Ink with %q, the child's Day Sun with %q",
		mine("adult", token, user, "Night Ink"), mine("child", childToken, child.ID.String(), "Day Sun"))
	sql, err := os.ReadFile("../database/migrations/0300_music_borrowed_artwork.sql")
	if err != nil {
		t.Fatal(err)
	}
	tag, err := s.pool.Exec(t.Context(), string(sql))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the migration updated %d albums", tag.RowsAffected())
	if got := mine("adult", token, user, "Night Ink"); got != "ink" {
		t.Errorf("after the upgrade the adult's My music shows Night Ink, whose cover the addon gives, with %q", got)
	}
	if got := mine("child", childToken, child.ID.String(), "Day Sun"); got != "sun" {
		t.Errorf("after the upgrade the child's My music shows Day Sun, a clean album whose cover the addon gives, with %q", got)
	}
}
