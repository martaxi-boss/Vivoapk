package hls

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// FFmpeg's HLS muxer writes the initialization segment of fragmented MP4
// beside its playlist only when the playlist's path holds a slash, and
// else in the folder it runs in. A live channel's initialization segments,
// its first run's and that of the run after it resumed, are in the
// encoding's folder all the same, where a player's request finds them, on
// Windows too.
func TestALiveChannelInFragmentedMP4ServesItsInitializationSegments(t *testing.T) {
	t.Parallel()
	ffmpeg, _ := tools(t)
	channel := filepath.Join(t.TempDir(), "channel.ts")
	if out, err := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=160x90:rate=25",
		"-t", "120", "-c:v", "libx264", "-preset", "ultrafast", "-g", "25", "-f", "mpegts", channel).CombinedOutput(); err != nil {
		t.Fatalf("the channel: %v: %s", err, out)
	}
	m := bufferedManager(t, ffmpeg, time.Minute, 1<<40)
	open := func(context.Context) (Remux, func(), error) {
		return Remux{Input: channel, InputOptions: []string{"-readrate", "4"}, Video: 0, Audio: -1, Format: FMP4}, func() {}, nil
	}
	// A player's first playlist, and the initialization segment it names.
	play := func(session string) string {
		t.Helper()
		key := Key{Session: session, Audio: -1, Format: FMP4, User: "alice", Version: "channel"}
		playlist, err := m.LivePlaylist(t.Context(), key, open, func(name string) string { return name }, 1)
		if err != nil {
			t.Fatal(err)
		}
		found := liveMap.FindSubmatch(playlist)
		if found == nil {
			t.Fatalf("the playlist names no initialization segment: %s", playlist)
		}
		name := string(found[1])
		file, err := m.LiveSegment(key, name)
		if err != nil {
			t.Fatalf("%s, which the playlist names: %v", name, err)
		}
		startsWithFtyp(t, name, file)
		return name
	}
	if name := play("first"); name != liveInit {
		t.Errorf("the first run's initialization segment is %s, want %s", name, liveInit)
	}
	// The player stops, which suspends the encoding for its buffer; the
	// next one resumes it as a run after another, with an initialization
	// segment of its own.
	m.Stop("first")
	if name := play("next"); name == liveInit {
		t.Errorf("the resumed run's initialization segment is %s, want one of its own", name)
	}
}

// An audio track converted into fragmented MP4 serves its initialization
// segment from its conversion's folder too.
func TestAnAudioTrackInFragmentedMP4ServesItsInitializationSegment(t *testing.T) {
	t.Parallel()
	ffmpeg, _ := tools(t)
	track := filepath.Join(t.TempDir(), "track.mka")
	if out, err := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
		"-t", "20", "-c:a", "flac", track).CombinedOutput(); err != nil {
		t.Fatalf("the track: %v: %s", err, out)
	}
	m, err := NewManager(ffmpeg, t.TempDir(), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	open := func(context.Context) (Audio, Plan, func(), error) {
		return Audio{Input: track, Encoder: "aac", Bitrate: 96000}, AudioPlan(20 * time.Second), func() {}, nil
	}
	// The segment comes within a second: the wait only bounds a failure.
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	file, err := m.AudioInit(ctx, AudioKey{Session: "session", Format: FMP4}, open)
	if err != nil {
		t.Fatalf("the initialization segment: %v", err)
	}
	startsWithFtyp(t, "the initialization segment", file)
}

// startsWithFtyp fails the test unless file, named name, starts with an
// MP4 ftyp box, as an initialization segment does, and closes it.
func startsWithFtyp(t *testing.T, name string, file *os.File) {
	t.Helper()
	head := make([]byte, 8)
	_, err := io.ReadFull(file, head)
	_ = file.Close()
	if err != nil || string(head[4:]) != "ftyp" {
		t.Errorf("%s starts with %q (%v), want an ftyp box", name, head, err)
	}
}
