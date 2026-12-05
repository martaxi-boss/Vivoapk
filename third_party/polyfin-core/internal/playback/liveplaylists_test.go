package playback

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// playlistsAnywhere answers any .m3u8 address with a live playlist naming
// one segment, and any other with MPEG-TS packets.
type playlistsAnywhere struct{}

func (playlistsAnywhere) Open(_ context.Context, _, target string, _ http.Header, _ bool) (*http.Response, error) {
	if strings.HasSuffix(target, ".m3u8") {
		return sized(http.StatusOK, "application/vnd.apple.mpegurl", []byte("#EXTM3U\n#EXT-X-TARGETDURATION:2\n#EXTINF:2,\nseg.ts\n")), nil
	}
	packets := make([]byte, 188*20)
	for i := 0; i < len(packets); i += 188 {
		packets[i], packets[i+1], packets[i+2], packets[i+3] = 0x47, 0x1f, 0xff, 0x10
	}
	return sized(http.StatusOK, "video/mp2t", packets), nil
}

// A playlist counts as progress of the analysis the first time its
// address is served, a reload of it does not, and a segment counts each
// time. New playlist addresses count up to maxNewPlaylists in all, so a
// source naming new ones forever cannot keep an analysis going.
func TestNewPlaylistsCountUpToTheirBound(t *testing.T) {
	t.Parallel()
	s := newService(t, playlistsAnywhere{}, "ffprobe-not-installed", nil)
	live := s.loopback.registerLiveFor(channelVersion(1, "master.m3u8", accounts.ID{}), accounts.ID{})
	defer live.release()
	u, _ := url.Parse(live.target)
	key := strings.Split(strings.TrimPrefix(u.Path, "/live/"), "/")[0]
	get := func(target, name string) {
		t.Helper()
		resp, err := http.Get(s.loopback.liveURL(key, target, name))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", target, resp.StatusCode)
		}
	}
	moved := func(target, name string) bool {
		before := live.served()
		time.Sleep(2 * time.Millisecond)
		get(target, name)
		return live.served().After(before)
	}
	if !moved("http://10.0.0.1/live/a.m3u8", "a.m3u8") {
		t.Error("a new playlist did not count")
	}
	if moved("http://10.0.0.1/live/a.m3u8", "a.m3u8") {
		t.Error("a reloaded playlist counted")
	}
	if !moved("http://10.0.0.1/live/seg1.ts", "seg1.ts") || !moved("http://10.0.0.1/live/seg2.ts", "seg2.ts") {
		t.Error("a segment did not count")
	}
	counted := 1
	for i := range maxNewPlaylists + 5 {
		if moved(fmt.Sprintf("http://10.0.0.1/live/p%d.m3u8", i), "p.m3u8") {
			counted++
		}
	}
	if counted != maxNewPlaylists {
		t.Errorf("%d playlist addresses counted of %d served, want %d", counted, maxNewPlaylists+6, maxNewPlaylists)
	}
	if !moved("http://10.0.0.1/live/seg3.ts", "seg3.ts") {
		t.Error("a segment did not count past the bound")
	}
}
