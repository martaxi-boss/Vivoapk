package jellyfin

import (
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/localfiles"
	"github.com/moodiness/polyfin/internal/stremio"
)

// A music folder's album whose cover is deleted: a rescan leaves it
// without one, which its listing should then show.
func TestAMusicFolderAlbumLosesItsDeletedCover(t *testing.T) {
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
		"album_artist=Tone Quartet", "-metadata", "title=Filed", "-metadata", "artist=Tone Quartet", "-metadata", "track=1")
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
	album := func() BaseItemDto {
		t.Helper()
		var albums QueryResult
		s.get(t, "/Items?ParentId="+views.Items[0].Id+"&IncludeItemTypes=MusicAlbum&Recursive=true", token, &albums)
		if len(albums.Items) != 1 {
			t.Fatalf("albums: %v", itemNames(albums.Items))
		}
		return albums.Items[0]
	}
	before := album()
	if before.ImageTags["Primary"] == "" {
		t.Fatal("no cover at first")
	}
	if err := os.Remove(filepath.Join(dir, "Tone Quartet/Sines/cover.png")); err != nil {
		t.Fatal(err)
	}
	if err := folders.Scan(t.Context(), addon.ID); err != nil {
		t.Fatal(err)
	}
	after := album()
	if tag := after.ImageTags["Primary"]; tag != "" {
		status, _ := borrowImage(t, s, after.Id, tag)
		t.Errorf("after its cover was deleted and the folder rescanned, the album still names a cover (same as before: %v), which answers %d",
			tag == before.ImageTags["Primary"], status)
	}
}
