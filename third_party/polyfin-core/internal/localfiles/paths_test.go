package localfiles

import (
	"os"
	"path/filepath"
	"testing"
)

// A video of a folder on the disk whose bytes are a list of files to join
// is not read as the videos it names, beside it: the scan makes no frame
// of it, while it does of the video it names.
func TestAScanReadsAFileOnTheDiskAsItself(t *testing.T) {
	t.Parallel()
	ffmpeg, ffprobe := musicTools(t)
	e := newEnv(t)
	e.service.UseTools(ffprobe, ffmpeg)
	dir := t.TempDir()
	clip(t, ffmpeg, filepath.Join(dir, "beach.mp4"), nil)
	if err := os.WriteFile(filepath.Join(dir, "joined.mkv"), []byte("ffconcat version 1.0\nfile 'beach.mp4'\nfile 'beach.mp4'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	addon, err := e.service.Add(t.Context(), NewFolder{Name: "Family", Path: dir, Kind: KindHomeVideos})
	if err != nil {
		t.Fatal(err)
	}
	e.idle(addon.ID)
	for rel, framed := range map[string]bool{"beach.mp4": true, "joined.mkv": false} {
		var seconds float64
		var frame bool
		if err := e.pool.QueryRow(t.Context(), "SELECT coalesce(duration, 0), frame IS NOT NULL FROM local_videos WHERE addon_id = $1 AND path = $2",
			addon.ID, rel).Scan(&seconds, &frame); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if frame != framed || (!framed && seconds != 0) {
			t.Errorf("%s: a frame made: %t, a length of %vs", rel, frame, seconds)
		}
	}
}
