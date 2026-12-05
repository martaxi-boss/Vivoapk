package jellyfin

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// checkFiles fails unless each subtitle file of source, the media source of
// item, says External at the address Polyfin serves it at, by the source's
// own identifier, in format, with a grant and never token, and that
// address serves the text texts gives for its index.
func checkFiles(t *testing.T, s testServer, token, item string, source MediaSourceInfo, format string, texts map[int]string) {
	t.Helper()
	id, _ := accounts.ParseID(item)
	files := 0
	for _, stream := range source.MediaStreams {
		if stream.Type != "Subtitle" || !stream.IsExternal {
			continue
		}
		files++
		want := "/Videos/" + hyphenated(id) + "/" + source.Id + "/Subtitles/" + strconv.Itoa(stream.Index) + "/0/Stream." + format
		if stream.DeliveryMethod != "External" || withoutGrant(t, stream.DeliveryUrl) != want || strings.Contains(stream.DeliveryUrl, token) {
			t.Fatalf("source %s, file %d: %q %q, want External %s with a grant", source.Id, stream.Index, stream.DeliveryMethod, stream.DeliveryUrl, want)
		}
		if status, _, body := fetchText(t, s.url+stream.DeliveryUrl); status != http.StatusOK || !strings.Contains(body, texts[stream.Index]) {
			t.Errorf("source %s, file %d at %s: %d %q, want %q", source.Id, stream.Index, stream.DeliveryUrl, status, body, texts[stream.Index])
		}
	}
	if files != len(texts) {
		t.Fatalf("source %s lists %d subtitle files, want %d", source.Id, files, len(texts))
	}
}

// insideDeliveries lists the deliveries of the subtitle tracks inside
// source's file, as "method url" each.
func insideDeliveries(source MediaSourceInfo) []string {
	var deliveries []string
	for _, stream := range source.MediaStreams {
		if stream.Type == "Subtitle" && !stream.IsExternal {
			deliveries = append(deliveries, strings.TrimSpace(stream.DeliveryMethod+" "+stream.DeliveryUrl))
		}
	}
	return deliveries
}

// reanalyzed replaces the analysis stored for a version with a recorded
// clip's.
func (p playbackSetup) reanalyzed(t *testing.T, version library.Version, clip string) {
	t.Helper()
	if _, err := p.pool.Exec(t.Context(), "DELETE FROM media_analyses WHERE version_id = $1", version.ID); err != nil {
		t.Fatal(err)
	}
	p.analyzed(t, version, clip)
}

// An app that sends no device profile is answered as playing the version
// as it is: its subtitle files reach it as files, at their DeliveryUrl,
// and the tracks inside the file embedded in what it plays.
func TestPlaybackInfoWithoutProfileTellsSubtitleDeliveries(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.analyzed(t, p.versions[0], "h264-ac3-srt-mkv")
	answer := p.playbackInfo(t, "tv", p.token, p.movie, map[string]any{"MediaSourceId": p.movie})
	if len(answer.MediaSources) != 1 {
		t.Fatalf("PlaybackInfo: %+v", answer)
	}
	source := answer.MediaSources[0]
	checkFiles(t, p.testServer, p.token, p.movie, source, "srt", map[int]string{0: "Bonjour"})
	if got := insideDeliveries(source); strings.Join(got, ",") != "Embed,Embed" {
		t.Errorf("tracks inside the file: %q, want both Embed without an address", got)
	}
}

// Without a device profile, a PGS file beside a local file goes out as it
// is, as a SUP file; a VobSub pair, which is not one file, gets no
// delivery.
func TestPlaybackInfoWithoutProfileTellsPictureFileDeliveries(t *testing.T) {
	t.Parallel()
	file, err := os.ReadFile(filepath.Join("..", "container", "testdata", "forced.mkv"))
	if err != nil {
		t.Fatal(err)
	}
	p, pgs, local := localPictureFiles(t, "ffprobe-not-installed", file)
	p.analyzed(t, localVersion(t, p, local), "h264-aac-mp4")
	answer := p.playbackInfo(t, "tv", p.token, p.movie, map[string]any{"MediaSourceId": local.Id})
	if len(answer.MediaSources) != 1 {
		t.Fatalf("PlaybackInfo: %+v", answer)
	}
	id, _ := accounts.ParseID(p.movie)
	var pictures []string
	for _, stream := range answer.MediaSources[0].MediaStreams {
		switch stream.Codec {
		case "PGSSUB":
			want := "/Videos/" + hyphenated(id) + "/" + local.Id + "/Subtitles/" + strconv.Itoa(stream.Index) + "/0/Stream.sup"
			if stream.DeliveryMethod != "External" || withoutGrant(t, stream.DeliveryUrl) != want {
				t.Fatalf("the PGS file: %q %q, want External %s with a grant", stream.DeliveryMethod, stream.DeliveryUrl, want)
			}
			if response, body := fetchURL(t, p.url+stream.DeliveryUrl, nil); response.StatusCode != http.StatusOK || body != string(pgs) {
				t.Errorf("the PGS file at its address: %d, %d bytes", response.StatusCode, len(body))
			}
			pictures = append(pictures, stream.Codec)
		case "DVDSUB":
			if stream.DeliveryMethod != "" || stream.DeliveryUrl != "" {
				t.Errorf("the VobSub pair: %q %q, want no delivery", stream.DeliveryMethod, stream.DeliveryUrl)
			}
			pictures = append(pictures, stream.Codec)
		}
	}
	if strings.Join(pictures, ",") != "PGSSUB,DVDSUB" {
		t.Fatalf("picture files listed: %q", pictures)
	}
}

// Every version PlaybackInfo lists tells how its subtitles reach an app
// playing it as it is, not only the version chosen: Findroid plays the
// version its user picks from the list, fetching the files at the
// DeliveryUrl given there. A track inside the file gets a delivery only
// when the profile takes it embedded; a version above the user's bitrate
// limit, not offered as it is, gets none.
func TestPlaybackInfoListsSubtitleDeliveriesOfEveryVersion(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.analyzed(t, p.versions[0], "h264-aac-mp4")
	p.reanalyzed(t, p.versions[1], "h264-ac3-srt-mkv")
	list := func(profile string) []MediaSourceInfo {
		t.Helper()
		answer := p.playbackInfo(t, "tv", p.token, p.movie, map[string]any{"UserId": p.user.ID.String(),
			"DeviceProfile": p.profile(t, profile), "MaxStreamingBitrate": 1000000000})
		if len(answer.MediaSources) != 2 || answer.MediaSources[0].Id != p.movie || answer.MediaSources[1].Id != p.versions[1].ID.String() {
			t.Fatalf("PlaybackInfo for %s: %+v", profile, answer)
		}
		return answer.MediaSources
	}
	findroid := list("findroid")
	for _, source := range findroid {
		checkFiles(t, p.testServer, p.token, p.movie, source, "srt", map[int]string{0: "Bonjour"})
	}
	if got := insideDeliveries(findroid[1]); strings.Join(got, ",") != "," {
		t.Errorf("tracks inside the other version, for a profile taking none embedded: %q, want no delivery", got)
	}
	exoPlayer := list("android-tv-exoplayer")
	// The profile names SubRip by its codec, which the address keeps.
	checkFiles(t, p.testServer, p.token, p.movie, exoPlayer[1], "subrip", map[int]string{0: "Bonjour"})
	if got := insideDeliveries(exoPlayer[1]); strings.Join(got, ",") != "Embed,Embed" {
		t.Errorf("tracks inside the other version, for a profile taking them embedded: %q, want both Embed", got)
	}

	// The other version's bitrate, 1.49 Mb/s, is above the limit; the
	// first's, 1.1 Mb/s, below.
	p.limit(t, p.user, func(c *accounts.UserChanges) { c.MaxBitrate = new(1_300_000) })
	over := list("android-tv-exoplayer")[1]
	if over.SupportsDirectPlay {
		t.Fatalf("the version above the limit is offered as it is")
	}
	for _, stream := range over.MediaStreams {
		if stream.Type == "Subtitle" && (stream.DeliveryMethod != "" || stream.DeliveryUrl != "") {
			t.Errorf("subtitle %d of the version above the limit: %q %q, want no delivery", stream.Index, stream.DeliveryMethod, stream.DeliveryUrl)
		}
	}
}

// A version's own subtitle files, listed with its stream, are served by
// that version's identifier: the other versions of a list answer name
// their own in their addresses.
func TestPlaybackInfoListsTheOwnFilesOfEveryVersion(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	token := s.signIn("member", "tv")
	var generation atomic.Int64
	generation.Store(1)
	movie, _ := installCaptioned(t, s, &generation, token)
	s.listed(t, user, movie)
	p := playbackSetup{testServer: s, token: token, user: user, movie: movie}
	plain, captioned := versionNamed(t, s, user, movie, "Plain link"), versionNamed(t, s, user, movie, "Captioned link")
	p.analyzed(t, plain, "h264-aac-mp4")
	p.analyzed(t, captioned, "h264-aac-mp4")
	id, _ := accounts.ParseID(movie)
	if err := s.handler.PinVersion(t.Context(), user, user, id, plain.ID); err != nil {
		t.Fatal(err)
	}
	answer := p.playbackInfo(t, "tv", token, movie, map[string]any{"UserId": user.ID.String(), "DeviceProfile": p.profile(t, "findroid")})
	if len(answer.MediaSources) != 2 || answer.MediaSources[0].Id != movie || answer.MediaSources[1].Id != captioned.ID.String() {
		t.Fatalf("PlaybackInfo: %+v", answer)
	}
	checkFiles(t, s, token, movie, answer.MediaSources[0], "srt", map[int]string{})
	checkFiles(t, s, token, movie, answer.MediaSources[1], "srt", map[int]string{0: "Hello 1", 1: "Bonjour 1"})
}
