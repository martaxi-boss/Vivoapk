package jellyfin

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/localfiles"
	"github.com/moodiness/polyfin/internal/stremio"
)

// A playlist whose page gains artwork after it borrowed its first song's:
// docs/music.md says an opened playlist shows its page's artwork.
func TestAnOpenedPlaylistShowsItsPageArtwork(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	images := borrowArt(t, "song", "cover")
	var server *httptest.Server
	art := func(name string) string { return server.URL + "/art/" + name + ".png" }
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		track := map[string]any{"id": "s1", "title": "Late Signal", "artist": "Ray Moss", "duration": 10, "artworkURL": art("song")}
		switch path := r.URL.Path; {
		case path == "/manifest.json":
			answer(map[string]any{"id": "com.example.pages", "name": "Pages", "version": "1.0.0", "resources": []string{"search", "stream", "settings"},
				"types": []string{"track", "playlist"}, "catalogs": []any{},
				"settings": []any{map[string]any{"key": "edition", "type": "select", "label": "Edition", "default": "one",
					"options": []any{map[string]string{"value": "one", "label": "One"}, map[string]string{"value": "two", "label": "Two"}}}}})
		case path == "/search":
			answer(map[string]any{"tracks": []any{track}, "playlists": []any{map[string]any{"id": "pl", "title": "Signal Set", "creator": "Ray Moss"}}})
		case path == "/playlist/pl":
			page := map[string]any{"id": "pl", "title": "Signal Set", "creator": "Ray Moss", "tracks": []any{track}}
			if r.URL.Query().Get("edition") == "two" {
				// The addon now gives the playlist its own artwork.
				page["artworkURL"] = art("cover")
			}
			answer(page)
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
	shown := func(when string) string {
		t.Helper()
		var found QueryResult
		s.get(t, "/Items?userId="+user+"&searchTerm=signal&IncludeItemTypes=Playlist&Recursive=true", token, &found)
		list := borrowNamed(found.Items)["Signal Set"]
		var details BaseItemDto
		s.get(t, "/Users/"+user+"/Items/"+list.Id, token, &details)
		tag := details.ImageTags["Primary"]
		status, body := borrowImage(t, s, list.Id, tag)
		for name, picture := range images {
			if status == http.StatusOK && bytes.Equal(body, picture) {
				t.Logf("%s: the playlist shows %q", when, name)
				return name
			}
		}
		t.Logf("%s: %d", when, status)
		return ""
	}
	if got := shown("page without artwork"); got != "song" {
		t.Fatalf("before: %q", got)
	}
	if _, err := s.addons.SetSettings(t.Context(), addons.Shared(), installed.ID, map[string]string{"edition": "two"}); err != nil {
		t.Fatal(err)
	}
	if got := shown("page with artwork"); got != "cover" {
		t.Errorf("the opened playlist shows %q, not its page's artwork", got)
	}
}

// A music folder's artist credited on songs only, with no picture of
// their own: docs/music.md says music folders choose their own artwork.
func TestMusicFolderArtistsBorrowNoArtwork(t *testing.T) {
	t.Parallel()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	ffprobe := filepath.Join(filepath.Dir(ffmpeg), "ffprobe")
	var folders *localfiles.Service
	s := newProbingServer(t, 10, ffprobe, func(o *Options, pool *pgxpool.Pool) {
		folders = localfiles.New(pool, addons.New(pool, stremio.NewClient("test")), o.Library, slog.New(slog.DiscardHandler), o.Accounts.Settings, nil)
		t.Cleanup(folders.Close)
		o.Library.UseLocal(folders)
		folders.UseFiles(o.Playback.LocalFiles(folders.Open), o.Playback.LocalInputs(folders))
		folders.UseTools(ffprobe, ffmpeg)
	})
	dir := t.TempDir()
	create := func(rel string, args ...string) {
		t.Helper()
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		args = append([]string{"-v", "error", "-y"}, append(args, path)...)
		if out, err := exec.Command(ffmpeg, args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	create("Tone Quartet/Sines/01 Filed.flac", "-f", "lavfi", "-i", "sine=duration=3", "-metadata", "album=Sines", "-metadata",
		"album_artist=Tone Quartet", "-metadata", "title=Filed", "-metadata", "artist=Tone Quartet feat. Square", "-metadata",
		"ARTISTS=Tone Quartet;Square", "-metadata", "track=1")
	create("Tone Quartet/Sines/cover.png", "-f", "lavfi", "-i", "color=c=red:s=64x64", "-frames:v", "1")
	addon, err := folders.Add(t.Context(), localfiles.NewFolder{Name: "Records", Path: dir, Kind: localfiles.KindMusic})
	if err != nil {
		t.Fatal(err)
	}
	if err := folders.Scan(t.Context(), addon.ID); err != nil {
		t.Fatal(err)
	}
	s.user("listener", nil)
	token := s.signIn("listener", "web")
	var views QueryResult
	s.get(t, "/UserViews", token, &views)
	albumAndSquare := func() (BaseItemDto, BaseItemDto) {
		t.Helper()
		var albums QueryResult
		s.get(t, "/Items?ParentId="+views.Items[0].Id+"&IncludeItemTypes=MusicAlbum&Recursive=true", token, &albums)
		if len(albums.Items) != 1 {
			t.Fatalf("albums: %v", itemNames(albums.Items))
		}
		var songs QueryResult
		s.get(t, "/Items?ParentId="+albums.Items[0].Id, token, &songs)
		if len(songs.Items) != 1 || songs.Items[0].ArtistItems == nil || len(*songs.Items[0].ArtistItems) != 2 {
			t.Fatalf("songs: %+v", songs.Items)
		}
		var square BaseItemDto
		s.get(t, "/Items/"+(*songs.Items[0].ArtistItems)[1].Id, token, &square)
		return albums.Items[0], square
	}
	album, square := albumAndSquare()
	t.Logf("album tag %q; Square (credited on a song only) tag %q", album.ImageTags["Primary"], square.ImageTags["Primary"])
	if square.ImageTags["Primary"] != "" {
		t.Errorf("Square, credited on a song only, with no picture or album of their own, shows a picture: the album's cover %v",
			square.ImageTags["Primary"] == album.ImageTags["Primary"])
	}
	// The album's cover changes; a rescan chooses it again.
	time.Sleep(1100 * time.Millisecond)
	create("Tone Quartet/Sines/cover.png", "-f", "lavfi", "-i", "color=c=blue:s=96x96", "-frames:v", "1")
	if err := folders.Scan(t.Context(), addon.ID); err != nil {
		t.Fatal(err)
	}
	rescanned, squareAfter := albumAndSquare()
	t.Logf("after the rescan: album tag %q; Square tag %q", rescanned.ImageTags["Primary"], squareAfter.ImageTags["Primary"])
	if squareAfter.ImageTags["Primary"] != "" && rescanned.ImageTags["Primary"] != squareAfter.ImageTags["Primary"] {
		t.Errorf("after the rescan Square keeps the old cover's tag %v while the album's changed",
			squareAfter.ImageTags["Primary"] == album.ImageTags["Primary"])
	}
}
