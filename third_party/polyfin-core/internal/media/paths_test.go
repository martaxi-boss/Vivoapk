package media

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// makeSample writes a file at path with the FFmpeg of POLYFIN_TEST_FFMPEG,
// from args, its inputs and its output's options.
func makeSample(t *testing.T, path string, args ...string) {
	t.Helper()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(ffmpeg, append(append([]string{"-v", "error", "-y"}, args...), path)...).CombinedOutput(); err != nil {
		t.Fatalf("making %s: %v: %s", filepath.Base(path), err, out)
	}
}

// formatOf is the demuxer ffprobe reads the file at path with, given
// options, empty when it reads none.
func formatOf(t *testing.T, prober Prober, path string, options ...string) string {
	t.Helper()
	command := exec.Command(prober.Path, append(append([]string{"-v", "error", "-print_format", "json", "-show_format"}, options...), "-i", path)...)
	out, err := command.Output()
	if err != nil {
		return ""
	}
	var probe struct {
		Format struct {
			Name string `json:"format_name"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &probe); err != nil {
		t.Fatal(err)
	}
	return probe.Format.Name
}

// A file on the disk whose bytes are a list of files to join or a
// playlist is not read: the videos it names, beside it, are not read in
// its place.
func TestAFileOnTheDiskIsNotReadAsTheFilesItNames(t *testing.T) {
	t.Parallel()
	prober := testProber(t)
	dir := t.TempDir()
	vid := []string{"-f", "lavfi", "-i", "testsrc=duration=2:size=64x64:rate=10", "-c:v", "mpeg2video"}
	makeSample(t, filepath.Join(dir, "other.ts"), append(vid, "-f", "mpegts")...)
	makeSample(t, filepath.Join(dir, "sub", "deep.ts"), append(vid, "-f", "mpegts")...)
	for _, tc := range []struct {
		name, file, body string
	}{
		{"a list of files to join", "movie.mkv", "ffconcat version 1.0\nfile 'other.ts'\nfile 'sub/deep.ts'\n"},
		{"a list of files to join under a recording's name", "movie.ts", "ffconcat version 1.0\nfile 'other.ts'\n"},
		{"an HLS playlist", "movie.m3u8", "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:2\n#EXTINF:2.000,\nother.ts\n#EXT-X-ENDLIST\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(dir, tc.file)
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			analysis, err := prober.ProbeInput(t.Context(), Input{Path: path})
			t.Logf("ffprobe: %v", err)
			if err == nil {
				t.Errorf("the file was analyzed as %s, of %d tracks", analysis.Format, len(analysis.Streams))
			}
		})
	}
}

// Every file a local folder's scan takes is read with the options of its
// path as without them, by the same demuxer: its videos, songs and
// subtitles, made by FFmpeg.
func TestTheFilesOfLocalFoldersAreReadAsBefore(t *testing.T) {
	t.Parallel()
	prober := testProber(t)
	dir := t.TempDir()
	vid := []string{"-f", "lavfi", "-i", "testsrc=duration=1:size=64x64:rate=25", "-f", "lavfi", "-i", "sine=duration=1", "-shortest"}
	aud := []string{"-f", "lavfi", "-i", "sine=duration=1"}
	srt := filepath.Join(dir, "source.srt")
	if err := os.WriteFile(srt, []byte("1\n00:00:00,000 --> 00:00:01,000\nHello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := []string{"-i", srt}
	for _, tc := range []struct {
		file string
		args []string
	}{
		{"movie.mkv", append(vid, "-c:v", "mpeg4", "-c:a", "aac", "-f", "matroska")},
		{"movie.mp4", append(vid, "-c:v", "mpeg4", "-c:a", "aac", "-f", "mp4")},
		{"movie.m4v", append(vid, "-c:v", "mpeg4", "-c:a", "aac", "-f", "mp4")},
		{"movie.mov", append(vid, "-c:v", "mpeg4", "-c:a", "aac", "-f", "mov")},
		{"movie.avi", append(vid, "-c:v", "mpeg4", "-c:a", "mp2", "-f", "avi")},
		{"movie.ts", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpegts")},
		{"movie.m2ts", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpegts", "-mpegts_m2ts_mode", "1")},
		{"movie.mts", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpegts", "-mpegts_m2ts_mode", "1")},
		{"movie.m2t", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpegts")},
		{"movie.tp", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpegts")},
		{"movie.trp", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpegts")},
		{"movie.webm", append(vid, "-c:v", "libvpx", "-c:a", "libvorbis", "-f", "webm")},
		{"movie.wmv", append(vid, "-c:v", "wmv2", "-c:a", "wmav2", "-f", "asf")},
		{"movie.mpg", append(vid, "-c:v", "mpeg1video", "-c:a", "mp2", "-f", "mpeg")},
		{"movie.mpeg", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "mpeg")},
		{"movie.vob", append(vid, "-c:v", "mpeg2video", "-c:a", "mp2", "-f", "vob")},
		{"movie.flv", append(vid, "-c:v", "flv", "-c:a", "aac", "-f", "flv")},
		{"movie.ogv", append(vid, "-c:v", "libtheora", "-c:a", "libvorbis", "-f", "ogg")},
		{"song.mp3", append(aud, "-c:a", "libmp3lame", "-f", "mp3")},
		{"song.flac", append(aud, "-c:a", "flac", "-f", "flac")},
		{"song.m4a", append(aud, "-c:a", "aac", "-f", "ipod")},
		{"song.m4b", append(aud, "-c:a", "aac", "-f", "ipod")},
		{"song.alac", append(aud, "-c:a", "alac", "-f", "mp4")},
		{"song.aac", append(aud, "-c:a", "aac", "-f", "adts")},
		{"song.ogg", append(aud, "-c:a", "libvorbis", "-f", "ogg")},
		{"song.oga", append(aud, "-c:a", "flac", "-f", "ogg")},
		{"song.opus", append(aud, "-c:a", "libopus", "-f", "opus")},
		{"song.wav", append(aud, "-c:a", "pcm_s16le", "-f", "wav")},
		{"song.aif", append(aud, "-c:a", "pcm_s16be", "-f", "aiff")},
		{"song.aiff", append(aud, "-c:a", "pcm_s16be", "-f", "aiff")},
		{"song.wma", append(aud, "-c:a", "wmav2", "-f", "asf")},
		{"song.wv", append(aud, "-c:a", "wavpack", "-f", "wv")},
		{"cover.mp3", append(append(aud, "-f", "lavfi", "-i", "color=size=32x32:duration=1", "-map", "0", "-map", "1", "-frames:v", "1"),
			"-c:a", "libmp3lame", "-c:v", "mjpeg", "-disposition:v", "attached_pic", "-f", "mp3")},
		{"movie.srt", append(sub, "-c:s", "subrip", "-f", "srt")},
		{"movie.ass", append(sub, "-c:s", "ass", "-f", "ass")},
		{"movie.ssa", append(sub, "-c:s", "ssa", "-f", "ass")},
		{"movie.vtt", append(sub, "-c:s", "webvtt", "-f", "webvtt")},
		{"movie.sup", []string{"-i", filepath.Join("..", "container", "testdata", "pgs.mkv"), "-map", "0:s:0", "-c", "copy", "-f", "sup"}},
	} {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(dir, tc.file)
			makeSample(t, path, tc.args...)
			before := formatOf(t, prober, path)
			if before == "" {
				t.Fatal("ffprobe reads no sample")
			}
			if got := formatOf(t, prober, path, Opens(path, File)...); got != before {
				t.Errorf("the sample is read as %q, want %q", got, before)
			}
		})
	}
}
