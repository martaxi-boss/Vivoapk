package jellyfin

import "testing"

// A named album and one of its songs described together (Items?Ids=), the
// album opened for the first time: tracks' albums are now read ahead.
func TestAnAlbumOpenedWithItsSongShowsItsPage(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "cover", "own")
	url := borrowAddon(t, images, func(art func(string) string) (any, map[string]any) {
		song := map[string]any{"id": "l1", "title": "Lake Note", "artist": "Ivy Rowe", "album": "Lake Notes", "duration": 10, "artworkURL": art("own")}
		page := map[string]any{"id": "ln", "title": "Lake Notes", "artist": "Ivy Rowe", "description": "Quiet water.", "artworkURL": art("cover"),
			"tracks": []any{song}}
		return map[string]any{"tracks": []any{song}, "albums": []any{map[string]any{"id": "ln", "title": "Lake Notes", "artist": "Ivy Rowe"}}},
			map[string]any{"/album/ln": page}
	})
	token, user, _ := listening(t, s, url)
	var found QueryResult
	s.get(t, "/Items?userId="+user+"&searchTerm=lake&IncludeItemTypes=Audio&Recursive=true", token, &found)
	song := borrowNamed(found.Items)["Lake Note"]
	if song.AlbumId == "" {
		t.Fatalf("song: %+v", song)
	}
	var both QueryResult
	s.get(t, "/Users/"+user+"/Items?Ids="+song.Id+","+song.AlbumId+"&Fields=Overview", token, &both)
	overview := func(d BaseItemDto) string {
		if d.Overview == nil {
			return ""
		}
		return *d.Overview
	}
	album := borrowNamed(both.Items)["Lake Notes"]
	t.Logf("opened with its song: overview %q, tag %q", overview(album), album.ImageTags["Primary"])
	var alone BaseItemDto
	s.get(t, "/Users/"+user+"/Items/"+song.AlbumId, token, &alone)
	t.Logf("opened alone afterwards: overview %q", overview(alone))
	var resolved string
	if err := s.pool.QueryRow(t.Context(), "SELECT coalesce(data->'music'->>'resolved', '') FROM items WHERE id = $1", song.AlbumId).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	t.Logf("stored identifier found by the search: %q", resolved)
	if overview(album) != "Quiet water." {
		t.Errorf("opened together with its song, the album lacks what its page tells (overview %q)", overview(album))
	}
}
