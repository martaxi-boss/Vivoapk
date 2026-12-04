package playback

import (
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

func TestVivoAPKStableHLSPlaylist(t *testing.T) {
	s := NewSigner([]byte("fixture-stable-hls-key"))
	base, _ := url.Parse("https://private.example/live/user/password/master.m3u8")
	const grant = "fixture-play-grant"
	link := func(target, name string) string {
		sealed := s.StableLink(grant, target)
		if sealed == "" { return "" }
		return "https://relay.example/live/media?" + url.Values{"sealed": {sealed}}.Encode()
	}
	first := "#EXTM3U\n#EXT-X-TARGETDURATION:2\n#EXT-X-MEDIA-SEQUENCE:7\n#EXT-X-MAP:URI=\"init.mp4\"\n#EXT-X-KEY:METHOD=AES-128,URI=\"key.bin\"\n#EXTINF:2,\nchunk7.ts\n#EXTINF:2,\nchunk8.ts\n"
	second := strings.ReplaceAll(strings.ReplaceAll(first, "SEQUENCE:7", "SEQUENCE:8"), "chunk8.ts", "chunk9.ts")
	second = strings.ReplaceAll(second, "chunk7.ts", "chunk8.ts")
	a, err := rewritePlaylist([]byte(first), base, link)
	if err != nil { t.Fatal(err) }
	b, err := rewritePlaylist([]byte(second), base, link)
	if err != nil { t.Fatal(err) }
	for _, name := range []string{"chunk8.ts","init.mp4","key.bin"} {
		target, _ := base.Parse(name)
		uri := link(target.String(), name)
		if !strings.Contains(string(a), uri) || !strings.Contains(string(b), uri) {
			t.Fatalf("shared HLS address changed for %s", name)
		}
		u, _ := url.Parse(uri)
		sealed := u.Query().Get("sealed")
		if got, err := s.OpenLink(grant, sealed); err != nil || got != target.String() { t.Fatal("stable target not recoverable", err) }
		if _, err := s.OpenLink("another-grant", sealed); err == nil { t.Fatal("cross-grant target accepted") }
		if s.StableLink("another-grant", target.String()) == sealed { t.Fatal("grants shared ciphertext") }
	}
	if strings.Contains(string(a), "private.example") || strings.Contains(string(b), "password") { t.Fatal("private origin exposed") }
	const workers = 16
	var wg sync.WaitGroup
	results := make([]string, workers)
	for i := range results {
		wg.Add(1)
		go func(i int) { defer wg.Done(); results[i] = s.StableLink(grant, "https://private.example/concurrent.ts") }(i)
	}
	wg.Wait()
	for _, got := range results { if got == "" || got != results[0] { t.Fatal("concurrent reload generated unstable ciphertext") } }
	if _, err := rewritePlaylist([]byte(first), base, func(string,string)string{return ""}); err == nil { t.Fatal("unnameable HLS address was accepted") }
}

func TestVivoAPKStableFileGrant(t *testing.T) {
	s := NewSigner([]byte("fixture-stable-grant-key"))
	now := time.Now().Truncate(time.Second)
	g := Grant{Version:accounts.ID{1}, User:accounts.ID{2}, Device:accounts.ID{3}, Relay:true, Signed:now}
	a := s.StableFileGrant(g)
	g.Signed = now.Add(time.Second)
	if b:=s.StableFileGrant(g); b != a { t.Fatal("same authenticated play changed its file grant") }
	decoded,err:=s.Verify(a)
	if err!=nil || decoded.Version!=g.Version || decoded.User!=g.User || decoded.Device!=g.Device || !decoded.Signed.Equal(now) || !decoded.Relay {
		t.Fatal("original grant scope or signed time changed",err)
	}
	other:=g
	other.Device=accounts.ID{4}
	if s.StableFileGrant(other)==a { t.Fatal("different device reused grant") }
	other=g
	other.Version=accounts.ID{5}
	if s.StableFileGrant(other)==a { t.Fatal("different version reused grant") }
	g.Signed=now.Add(25*time.Hour)
	if s.StableFileGrant(g)==a { t.Fatal("old token-only grant not renewed within native life") }
}
