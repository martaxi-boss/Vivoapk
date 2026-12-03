package playback

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// renditionsStream encodes four seconds of a live HLS stream whose master
// playlist offers its French and English audio as renditions, apart from
// its video, as FFmpeg's HLS muxer writes them, and returns its folder
// and the ffprobe beside POLYFIN_TEST_FFMPEG. Every file is in the one
// folder, named after its variant (video, fr, en): FFmpeg on Windows
// would name a variant's own folder with a backslash in the master.
func renditionsStream(t *testing.T) (dir, ffprobe string) {
	t.Helper()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	dir = t.TempDir()
	command := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=160x90:rate=25:duration=4",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=4", "-f", "lavfi", "-i", "sine=frequency=1000:duration=4",
		"-map", "0:v", "-map", "1:a", "-map", "2:a", "-c:v", "libx264", "-preset", "ultrafast", "-g", "25", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-f", "hls", "-hls_time", "1", "-hls_list_size", "0", "-hls_flags", "omit_endlist", "-master_pl_name", "master.m3u8",
		"-var_stream_map", "v:0,agroup:audio,name:video a:0,agroup:audio,language:fra,name:fr,default:yes a:1,agroup:audio,language:eng,name:en",
		"-hls_segment_filename", filepath.Join(dir, "%v_%d.ts"), filepath.Join(dir, "%v.m3u8"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("encoding: %v %s", err, output)
	}
	return dir, filepath.Join(filepath.Dir(ffmpeg), "ffprobe")
}

// slowFiles is a source answering the files of dir under /live/, each
// after delay; those stalled names never answers, those refused names it
// refuses at once, as a source whose segment tokens expired does.
type slowFiles struct {
	dir              string
	delay            time.Duration
	stalled, refused func(name string) bool
}

func (f slowFiles) Open(ctx context.Context, _, target string, _ http.Header, _ bool) (*http.Response, error) {
	address, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	name := strings.TrimPrefix(address.Path, "/live/")
	if f.refused != nil && f.refused(name) {
		return sized(http.StatusForbidden, "text/plain", []byte("forbidden")), nil
	}
	wait := f.delay
	if f.stalled != nil && f.stalled(name) {
		wait = time.Hour
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(wait):
	}
	if strings.ContainsAny(name, `/\`) {
		return sized(http.StatusNotFound, "text/plain", []byte("no such file")), nil
	}
	data, err := os.ReadFile(filepath.Join(f.dir, name))
	if err != nil {
		return sized(http.StatusNotFound, "text/plain", []byte("no such file")), nil
	}
	contentType := "video/mp2t"
	if strings.HasSuffix(name, ".m3u8") {
		contentType = "application/vnd.apple.mpegurl"
	}
	return sized(http.StatusOK, contentType, data), nil
}

// A slow source of an HLS stream offering its languages as audio
// renditions answers its master playlist, its three media playlists and
// their segments one at a time, past liveProbeCap in all though each
// comes in 0.8 seconds: the analysis goes on while they come, and finds
// both languages.
func TestSlowHLSRenditionsAreAnalyzed(t *testing.T) {
	t.Parallel()
	dir, ffprobe := renditionsStream(t)
	s := newService(t, slowFiles{dir: dir, delay: 800 * time.Millisecond}, ffprobe, nil)
	version := channelVersion(1, "master.m3u8", accounts.ID{})
	started := time.Now()
	analysis, err := s.AnalyzeLive(t.Context(), version)
	t.Logf("analysis in %s", time.Since(started).Round(time.Millisecond))
	if err != nil {
		t.Fatalf("analysis: %v", err)
	}
	var languages []string
	for _, stream := range analysis.Streams {
		if stream.Type == "audio" {
			languages = append(languages, stream.Language)
		}
	}
	if strings.Join(languages, ",") != "fra,eng" {
		t.Errorf("audio tracks %v after %s: want fra and eng", languages, time.Since(started).Round(time.Millisecond))
	}
}

// A playlist one of whose files never comes still fails liveProbeCap
// after the last one that came, long before its analysis's bound, timed
// out, and is not tried again for a while.
func TestStalledHLSRenditionFailsAtTheProbeCap(t *testing.T) {
	t.Parallel()
	dir, ffprobe := renditionsStream(t)
	s := newService(t, slowFiles{dir: dir, stalled: func(name string) bool { return strings.HasPrefix(name, "en") }}, ffprobe, nil)
	version := channelVersion(1, "master.m3u8", accounts.ID{})
	started := time.Now()
	_, err := s.AnalyzeLive(t.Context(), version)
	waited := time.Since(started)
	if !errors.Is(err, ErrLiveTimeout) || !errors.Is(err, context.DeadlineExceeded) || waited < liveProbeCap || waited > liveProbeCap+4*time.Second {
		t.Errorf("analysis of a stalled rendition: %v after %s, want a timeout after about %s", err, waited.Round(time.Millisecond), liveProbeCap)
	}
	if !s.Failed(version.ID) {
		t.Error("a stalled rendition is tried again at once")
	}
}

// A stream whose playlists answer but whose segments are all refused
// gives ffprobe nothing new, though it reloads the media playlists while
// it waits: its analysis fails liveProbeCap after its last new playlist,
// as before, not at its bound.
func TestRefusedHLSSegmentsFailAtTheProbeCap(t *testing.T) {
	t.Parallel()
	dir, ffprobe := renditionsStream(t)
	s := newService(t, slowFiles{dir: dir, refused: func(name string) bool { return strings.HasSuffix(name, ".ts") }}, ffprobe, nil)
	settings := s.settings()
	settings.AnalysisTimeout = 60
	s.settings = func() accounts.Settings { return settings }
	version := channelVersion(1, "master.m3u8", accounts.ID{})
	started := time.Now()
	_, err := s.AnalyzeLive(t.Context(), version)
	waited := time.Since(started)
	if !errors.Is(err, ErrLiveTimeout) || waited > liveProbeCap+4*time.Second {
		t.Errorf("analysis of a stream whose segments are refused: %v after %s, want a timeout after about %s", err, waited.Round(time.Millisecond), liveProbeCap)
	}
}

// Files that keep coming keep an HLS analysis going no further than the
// time the source has to answer and the probe time together, from its
// start, whatever the settings' analysis time allows.
func TestHLSAnalysisStaysWithinItsBound(t *testing.T) {
	t.Parallel()
	dir, ffprobe := renditionsStream(t)
	s := newService(t, slowFiles{dir: dir, delay: 1500 * time.Millisecond}, ffprobe, nil)
	times := shortLiveTimes
	times.answer, times.probe = 2*time.Second, 2*time.Second
	s.feeds.times = times
	settings := s.settings()
	settings.AnalysisTimeout = 60
	s.settings = func() accounts.Settings { return settings }
	version := channelVersion(1, "master.m3u8", accounts.ID{})
	started := time.Now()
	_, err := s.AnalyzeLive(t.Context(), version)
	waited := time.Since(started)
	bound := times.answer + times.probe
	if !errors.Is(err, ErrLiveTimeout) || waited < bound || waited > bound+2*time.Second {
		t.Errorf("analysis of files that keep coming: %v after %s, want a timeout after about %s", err, waited.Round(time.Millisecond), bound)
	}
}
