package playback

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
)

// liveOf is the analysis of a live HLS stream of one variant, of the
// height given (none for 0).
func liveOf(height int) media.Analysis {
	return media.Analysis{Format: "hls", Remote: true, Streams: []media.Stream{
		{Index: 0, Type: "video", Codec: "h264", Width: height * 16 / 9, Height: height},
		{Index: 1, Type: "audio", Codec: "aac", Channels: 2},
	}}
}

// twoVariants is the analysis of a live HLS master playlist listing a
// 720p variant, with MP3 audio, before a 1080p one, with AAC audio, as
// ffprobe lists them: each variant's tracks together, in its order.
func twoVariants() media.Analysis {
	return media.Analysis{Format: "hls", Remote: true, Streams: []media.Stream{
		{Index: 0, Type: "video", Codec: "h264", Profile: "High", Level: 31, Width: 1280, Height: 720, Variant: 2_890_800},
		{Index: 1, Type: "audio", Codec: "mp3", Channels: 2, Variant: 2_890_800},
		{Index: 2, Type: "video", Codec: "h264", Profile: "High", Level: 40, Width: 1920, Height: 1080, Variant: 5_640_800},
		{Index: 3, Type: "audio", Codec: "aac", Channels: 2, Variant: 5_640_800},
	}}
}

// A channel's streams are tried from the tallest down: by the height of
// their video once analyzed, in memory or kept in the database, else by
// their labels; the same height keeps the addon's order, and an unknown
// one comes last. An IPTV channel's streams keep their line-up's order.
func TestAChannelsStreamsAreTriedTallestFirst(t *testing.T) {
	t.Parallel()
	s := newService(t, &fakeSource{}, "ffprobe-not-installed", nil)
	stream := func(n byte, label int) library.Version {
		return library.Version{ID: accounts.ID{n}, Height: label, URL: "http://10.0.0.1/live/" + strconv.Itoa(int(n)) + ".m3u8"}
	}
	hd, full, unknown := stream(1, 720), stream(2, 1080), stream(3, 0)
	// Labelled 4K, analyzed 576p; labelled nothing, kept as 1080p.
	mislabelled, kept := stream(4, 2160), stream(5, 0)
	s.analyses.Put(mislabelled.ID, liveOf(576))
	s.saveShape(t.Context(), kept.ID, liveOf(1080))
	got := s.TallestFirst(t.Context(), []library.Version{hd, unknown, full, mislabelled, kept})
	want := []accounts.ID{full.ID, kept.ID, hd.ID, mislabelled.ID, unknown.ID}
	if len(got) != len(want) {
		t.Fatalf("%d streams, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].ID != want[i] {
			t.Errorf("stream %d is %v, want %v", i, got[i].ID, want[i])
		}
	}
	// The kept analysis was read without reaching the source.
	if _, ok := s.Analyzed(t.Context(), kept.ID); !ok {
		t.Error("the kept analysis was not remembered")
	}
	iptvStreams := []library.Version{hd, full}
	for i := range iptvStreams {
		iptvStreams[i].Origin.ID = "polyfin-iptv:" + accounts.ID{9}.String() + ":zeb"
	}
	if got := s.TallestFirst(t.Context(), iptvStreams); got[0].ID != hd.ID || got[1].ID != full.ID {
		t.Errorf("an IPTV channel's streams were reordered: %v %v", got[0].ID, got[1].ID)
	}
}

// A live encoding of an HLS master playlist given the audio track of its
// largest video's variant, as the HLS request maps it (see PlayedAudio),
// reads one variant, whichever audio track the app asked for; its master
// playlist tells that audio.
func TestALiveEncodingReadsTheAudioOfItsVideosVariant(t *testing.T) {
	t.Parallel()
	s := newService(t, &fakeSource{}, "ffprobe-not-installed", nil)
	version := library.Version{ID: accounts.ID{1}, URL: "http://10.0.0.1/live/master.m3u8"}
	s.analyses.Put(version.ID, twoVariants())
	for _, asked := range []int{1, 3} {
		r, release, err := s.liveOpener(Remux{Version: version, Audio: PlayedAudio(twoVariants(), asked), Format: hls.TS})(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		release()
		if r.Video != 2 || r.Audio != 3 {
			t.Errorf("audio %d asked: video %d and audio %d read, want 2 and 3", asked, r.Video, r.Audio)
		}
	}
	// Given the track asked, as the HLS request keeps it for a user it may
	// not be taken for, the encoding reads that track.
	r, release, err := s.liveOpener(Remux{Version: version, Audio: 1, Format: hls.TS})(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	release()
	if r.Audio != 1 {
		t.Errorf("audio 1 given: audio %d read, want 1, the track the HLS request kept", r.Audio)
	}
	variant, err := s.LiveVariant(t.Context(), Remux{Version: version, Audio: PlayedAudio(twoVariants(), 1), Format: hls.TS})
	if err != nil {
		t.Fatal(err)
	}
	if variant.Height != 1080 || !strings.Contains(variant.Codecs, "mp4a.40.2") || strings.Contains(variant.Codecs, "mp4a.40.34") {
		t.Errorf("the master playlist tells %dp with %q, want 1080p with AAC", variant.Height, variant.Codecs)
	}
}

// The audio read with a variant's video is its match in that variant: of
// the same language, the same codec and channels first; a track of no
// variant, one of the same variant, or one whose language the variant
// lacks stays, and so does any track of a stream that is no HLS playlist.
func TestVariantAudio(t *testing.T) {
	t.Parallel()
	master := media.Analysis{Format: "hls", Streams: []media.Stream{
		{Index: 0, Type: "video", Width: 1280, Height: 720, Variant: 1},
		{Index: 1, Type: "audio", Codec: "aac", Channels: 2, Language: "fre", Variant: 1},
		{Index: 2, Type: "audio", Codec: "aac", Channels: 2, Language: "eng", Variant: 1},
		{Index: 3, Type: "audio", Codec: "ac3", Channels: 6, Language: "eng", Variant: 1},
		{Index: 4, Type: "audio", Codec: "aac", Channels: 2, Language: "ger", Variant: 1},
		{Index: 5, Type: "video", Width: 1920, Height: 1080, Variant: 2},
		{Index: 6, Type: "audio", Codec: "aac", Channels: 2, Language: "fr", Variant: 2},
		{Index: 7, Type: "audio", Codec: "ac3", Channels: 6, Language: "en", Variant: 2},
		{Index: 8, Type: "audio", Codec: "aac", Channels: 2, Language: "en", Variant: 2},
		{Index: 9, Type: "audio", Codec: "aac", Channels: 2, Language: "spa"},
	}}
	video := master.Streams[5]
	for asked, want := range map[int]int{1: 6, 2: 8, 3: 7, 4: 4, 7: 7, 9: 9, -1: -1, 0: 0} {
		if got := variantAudio(master, video, asked); got != want {
			t.Errorf("audio %d asked: %d, want %d", asked, got, want)
		}
	}
	file := master
	file.Format = "mpegts"
	if got := variantAudio(file, video, 1); got != 1 {
		t.Errorf("a stream that is no HLS playlist: %d, want 1", got)
	}
	unknown := twoVariants()
	for i := range unknown.Streams {
		unknown.Streams[i].Variant = 0
	}
	if got := variantAudio(unknown, unknown.Streams[2], 1); got != 1 {
		t.Errorf("a master that tells no variant: %d, want 1", got)
	}
	if got := PlayedAudio(unknown, 1); got != 1 {
		t.Errorf("the audio played of a master that tells no variant: %d, want 1", got)
	}
	if got := PlayedAudio(twoVariants(), 1); got != 3 {
		t.Errorf("the audio played for the smaller variant's track: %d, want 3", got)
	}
	// A track several variants share stays, though the video's variant
	// speaks its language; so does any track read with a video of no
	// known variant.
	partial := media.Analysis{Format: "hls", Streams: []media.Stream{
		{Index: 0, Type: "video", Width: 1920, Height: 1080, Variant: 2},
		{Index: 1, Type: "audio", Codec: "aac", Language: "fre", Variant: 2},
		{Index: 2, Type: "audio", Codec: "aac", Language: "fre"},
		{Index: 3, Type: "video", Width: 1280, Height: 720},
	}}
	if got := variantAudio(partial, partial.Streams[0], 2); got != 2 {
		t.Errorf("a shared track: %d, want 2", got)
	}
	if got := variantAudio(partial, partial.Streams[3], 1); got != 1 {
		t.Errorf("a video of no known variant: %d, want 1", got)
	}
}

// What a live HLS master playlist plays is its largest video's variant,
// with the tracks several variants share; a title, or a stream of one
// variant, is as it is.
func TestPlayedVariant(t *testing.T) {
	t.Parallel()
	shared := media.Stream{Index: 4, Type: "audio", Codec: "aac"}
	analysis := twoVariants()
	analysis.Streams = append(analysis.Streams, shared)
	played := PlayedVariant(analysis)
	var indexes []int
	for _, stream := range played.Streams {
		indexes = append(indexes, stream.Index)
	}
	if want := []int{2, 3, 4}; !slices.Equal(indexes, want) {
		t.Errorf("played tracks %v, want %v", indexes, want)
	}
	if len(analysis.Streams) != 5 {
		t.Error("the analysis given was changed")
	}
	title := twoVariants()
	title.Duration = 2 * time.Hour
	if got := PlayedVariant(title); len(got.Streams) != 4 || got.Streams[0].Index != 0 {
		t.Errorf("a title's tracks changed: %+v", got.Streams)
	}
	single := liveOf(720)
	if got := PlayedVariant(single); len(got.Streams) != 2 || got.Streams[0].Index != 0 {
		t.Errorf("a stream of one variant changed: %+v", got.Streams)
	}
	unknown := twoVariants()
	for i := range unknown.Streams {
		unknown.Streams[i].Variant = 0
	}
	indexes = indexes[:0]
	for _, stream := range PlayedVariant(unknown).Streams {
		indexes = append(indexes, stream.Index)
	}
	if want := []int{2, 0, 1, 3}; !slices.Equal(indexes, want) {
		t.Errorf("a master that tells no variant: played tracks %v, want all of them, its largest video first: %v", indexes, want)
	}
}

// variantFiles answers like a provider's live HLS channel of several
// variants, from the files in dir by their name, counting the requests
// for each variant's playlist and segments by the variant's name (the
// name's part before its first "." or "_").
type variantFiles struct {
	dir string
	mu  sync.Mutex
	n   map[string]int
}

func (v *variantFiles) Open(_ context.Context, _, target string, _ http.Header, _ bool) (*http.Response, error) {
	name := path.Base(target)
	data, err := os.ReadFile(filepath.Join(v.dir, name))
	if err != nil {
		return sized(http.StatusNotFound, "text/plain", []byte("no such file")), nil
	}
	v.mu.Lock()
	v.n[strings.FieldsFunc(name, func(r rune) bool { return r == '.' || r == '_' })[0]]++
	v.mu.Unlock()
	kind := "video/mp2t"
	if strings.HasSuffix(name, ".m3u8") {
		kind = "application/vnd.apple.mpegurl"
	}
	return sized(http.StatusOK, kind, data), nil
}

// counts returns the requests counted since the last call, by variant.
func (v *variantFiles) counts() map[string]int {
	v.mu.Lock()
	defer v.mu.Unlock()
	n := v.n
	v.n = map[string]int{}
	return n
}

// A recording of a live HLS master playlist reads one variant once FFmpeg
// opened it: the largest video's, its audio included. FFmpeg reads the
// first segment of each variant as it opens the stream; it then reloads
// only the playlist of the variant it reads, where it read both variants
// throughout when the recording kept the first variant's audio.
func TestARecordingReadsOneVariantOfAMasterPlaylist(t *testing.T) {
	t.Parallel()
	ffmpeg := os.Getenv("POLYFIN_TEST_FFMPEG")
	if ffmpeg == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set")
	}
	dir := t.TempDir()
	// Six segments of a second in each variant, the small one listed
	// first, without an end: FFmpeg reads the last three of the variant
	// it reads, then reloads its playlist, waiting for more.
	if output, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=640x360:rate=25:duration=6",
		"-f", "lavfi", "-i", "sine=duration=6", "-filter_complex", "[0:v]split=2[a][b];[a]scale=320:180[small]",
		"-map", "[small]", "-map", "1:a", "-map", "[b]", "-map", "1:a",
		"-c:v", "libx264", "-g", "25", "-keyint_min", "25", "-sc_threshold", "0", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-f", "hls", "-hls_time", "1", "-hls_list_size", "0", "-hls_flags", "omit_endlist+independent_segments",
		"-hls_segment_filename", filepath.Join(dir, "%v_%d.ts"), "-master_pl_name", "master.m3u8",
		"-var_stream_map", "v:0,a:0,name:small v:1,a:1,name:large", filepath.Join(dir, "%v.m3u8")).CombinedOutput(); err != nil {
		t.Fatalf("encoding: %v %s", err, output)
	}
	provider := &variantFiles{dir: dir, n: map[string]int{}}
	s := newService(t, provider, filepath.Join(filepath.Dir(ffmpeg), "ffprobe"), nil)
	segments, err := hls.NewManager(ffmpeg, t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(segments.Close)
	s.segments = segments
	version := library.Version{ID: accounts.ID{1}, Name: "Two variants", URL: "http://10.0.0.1/live/master.m3u8"}
	analysis, err := s.AnalyzeLive(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	if video, ok := LiveVideo(analysis); !ok || video.Height != 360 || video.Variant == 0 {
		t.Fatalf("analysis: %+v", analysis.Streams)
	}
	provider.counts()
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	recording := filepath.Join(t.TempDir(), "recording.ts")
	if err := s.Record(ctx, accounts.ID{9}, version, "variants", recording); err != nil && ctx.Err() == nil {
		t.Fatal(err)
	}
	read := provider.counts()
	t.Logf("requests while recording: %v", read)
	if info, err := os.Stat(recording); err != nil || info.Size() == 0 {
		t.Fatalf("nothing recorded: %v", err)
	}
	// Its playlist and first segment as FFmpeg opens the stream, and a
	// reload or two as it finds the tracks.
	if read["small"] > 4 || read["large"] < 2*read["small"] {
		t.Errorf("the small variant was read %d times, the large one %d", read["small"], read["large"])
	}
}

// A stream whose source sent nothing in time, or refused it, is tried
// again at the next start, but after the channel's other streams: the
// first start tries the tallest, the next one the stream that answered.
func TestAStreamThatDidNotAnswerIsTriedAfterTheOthers(t *testing.T) {
	t.Parallel()
	s := newService(t, &fakeSource{}, "ffprobe-not-installed", nil)
	for i, failure := range []error{ErrLiveTimeout, ErrLiveRefused} {
		tall := library.Version{ID: accounts.ID{byte(10 + i)}, Name: "1080p", Height: 1080, URL: "http://10.0.0.1/live/tall.m3u8"}
		small := library.Version{ID: accounts.ID{byte(20 + i)}, Name: "720p", Height: 720, URL: "http://10.0.0.1/live/small.m3u8"}
		if first := s.TallestFirst(t.Context(), []library.Version{small, tall}); first[0].ID != tall.ID {
			t.Fatalf("%v, first start: %s first, want the tallest", failure, first[0].Name)
		}
		s.liveFailed(t.Context(), tall, failure, failure != ErrLiveTimeout)
		next := s.TallestFirst(t.Context(), []library.Version{small, tall})
		if len(next) != 2 || next[0].ID != small.ID || next[1].ID != tall.ID {
			t.Errorf("%v, next start: %+v, want the 720p stream first, then the 1080p one", failure, next)
		}
	}
}
