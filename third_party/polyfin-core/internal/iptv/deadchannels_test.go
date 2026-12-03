package iptv

import (
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// A channel plays nothing now only while every one of its streams is left
// out: a merged channel with one stream that may play is not, nor is one
// whose stream was refused or silent once; it is again once a backoff
// ends. A channel of no line-up is never among them.
func TestDeadChannelsHaveEveryStreamLeftOut(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	merged := ChannelsMerged
	list := newPlaylistServer(t, "#EXTM3U\n"+entry("News", "Zeb One FHD", "fhd.ts")+entry("News", "Zeb One HD", "hd.ts")+
		entry("News", "Zeb One SD", "sd.ts")+entry("Kids", "Orbe", "orbe.ts"))
	addon := must(e.service.Add(t.Context(), addons.Shared(), NewSource{Name: "TV", Account: Account{Kind: addons.KindM3U, URL: list.url},
		Options: &OptionsPatch{Channels: &merged}}, false))
	metas := must(e.service.Channels(t.Context(), addon.ID))
	lineup := e.lineup(addon.ID)
	zeb, orbe := lineup[0].ID, lineup[1].ID
	dead := func(when string, want ...accounts.ID) {
		t.Helper()
		got := must(e.service.DeadChannels(t.Context(), []accounts.ID{zeb, orbe, {1}}))
		if len(got) != len(want) {
			t.Errorf("%s: dead %v, want %v", when, got, want)
		}
		for _, id := range want {
			if !got[id] {
				t.Errorf("%s: dead %v, want %v", when, got, want)
			}
		}
	}
	base := "https://live.example/"
	report := func(channel, stream, failure string) {
		t.Helper()
		if err := e.service.ReportStream(t.Context(), addon.ID, channel, base+stream, failure); err != nil {
			t.Fatal(err)
		}
	}
	dead("at first")
	report(metas[0].ID, "fhd.ts", FailureDead)
	report(metas[0].ID, "hd.ts", FailureDead)
	report(metas[1].ID, "orbe.ts", FailureRefused)
	dead("one stream of three left, the other channel refused")
	report(metas[0].ID, "sd.ts", FailureTimeout)
	report(metas[1].ID, "orbe.ts", FailureTimeout)
	dead("silent once")
	report(metas[0].ID, "sd.ts", FailureTimeout)
	dead("every stream left out", zeb)
	e.later(61 * time.Minute)
	dead("past the backoffs")
}
