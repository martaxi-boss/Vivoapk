package jellyfin

import (
	"net/http"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/plays"
)

// A DLNA device's converted playback is followed as a conversion, of what
// the decision converts: the history names it, where it had no method.
func TestDLNAConversionsAreFollowedAsConversions(t *testing.T) {
	t.Parallel()
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	var mu sync.Mutex
	var started []plays.Playback
	tracker := plays.NewTracker(func(c plays.Change) {
		if c.Kind == plays.Started {
			mu.Lock()
			started = append(started, c.Playback)
			mu.Unlock()
		}
	})
	p := playingOn(t, newProbingServer(t, 10, "ffprobe-not-installed", func(o *Options, _ *pgxpool.Pool) { o.Plays = tracker }))
	p.remuxable(t)
	s := shareOverDLNA(t, p.testServer)
	s.playbackSetup = p
	s.browse(t, "0", "BrowseDirectChildren", 0, 0)
	s.show(t, s.user)
	_, address := s.movieRes(t)
	if response, _ := fetch(t, address, map[string]string{"TimeSeekRange.dlna.org": "npt=5.000-"}); response.StatusCode != http.StatusOK {
		t.Fatalf("conversion: %d", response.StatusCode)
	}
	mu.Lock()
	defer mu.Unlock()
	// The movie's H.264 video is taken as it is; its Opus audio is not.
	if len(started) != 1 || started[0].Method != plays.Conversion || started[0].Converted != (plays.Converted{Audio: true}) {
		t.Errorf("playbacks started %+v, want one converting the audio alone", started)
	}
}

// A time seek on a file the device takes as it is is not served as it is:
// the reports after the start carry how it is served, here converted.
func TestDLNATimeSeeksAreFollowedAsServed(t *testing.T) {
	t.Parallel()
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	var mu sync.Mutex
	var reported []plays.Playback
	tracker := plays.NewTracker(func(c plays.Change) {
		mu.Lock()
		reported = append(reported, c.Playback)
		mu.Unlock()
	})
	p := playingOn(t, newProbingServer(t, 10, "ffprobe-not-installed", func(o *Options, _ *pgxpool.Pool) { o.Plays = tracker }))
	p.remuxable(t)
	s := shareOverDLNA(t, p.testServer)
	s.playbackSetup = p
	s.browse(t, "0", "BrowseDirectChildren", 0, 0)
	s.show(t, s.user)
	s.force(t, takingProfile)
	_, address := s.movieRes(t)
	if response, _ := fetch(t, address, map[string]string{"TimeSeekRange.dlna.org": "npt=5.000-"}); response.StatusCode != http.StatusOK {
		t.Fatalf("time seek: %d", response.StatusCode)
	}
	// The last report is made once the handler has sent the stream, which
	// can come just after the client read it.
	eventually(t, "a report after the start", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(reported) > 1
	})
	mu.Lock()
	defer mu.Unlock()
	if first, last := reported[0], reported[len(reported)-1]; first.Method != plays.DirectPlay || last.Method != plays.Conversion {
		t.Errorf("reported %q then %q, want direct play at the start, then the file converted from the time asked", first.Method, last.Method)
	}
}
