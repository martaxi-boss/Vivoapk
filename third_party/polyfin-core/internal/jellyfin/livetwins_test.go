package jellyfin

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
)

// An IPTV list's quality variants of a channel share its tvg-id, in
// categories by quality that Merge quality variants does not merge: both
// channels take the guide channel's programmes (#1613). What airs now,
// which apps show as cards without a channel name and play the channel
// of, lists the programme once, on the first of them that plays, while
// the guide still gives each its own. A variant every stream of which was
// found dead, or whose last play found nothing that plays, leaves it to
// the next one, which plays; tried again and played, it takes it back.
func TestOnNowPlaysAVariantThatPlays(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get.php":
			_, _ = fmt.Fprintf(w, "#EXTM3U\r\n"+
				"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"FHD\",Zeb FHD\r\n%[1]s/live/fhd.ts\r\n"+
				"#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"HD\",Zeb HD\r\n%[1]s/live/hd.ts\r\n"+
				"#EXTINF:-1 tvg-id=\"orbe.zz\" group-title=\"HD\",Orbe\r\n%[1]s/live/orbe.ts\r\n", server.URL)
		case "/epg.xml":
			start, stop := now.Add(-time.Hour).Format("20060102150405 -0700"), now.Add(time.Hour).Format("20060102150405 -0700")
			_, _ = fmt.Fprintf(w, `<tv><channel id="zeb.zz"><display-name>Zeb</display-name></channel>
				<channel id="orbe.zz"><display-name>Orbe</display-name></channel>
				<programme channel="zeb.zz" start="%[1]s" stop="%[2]s"><title>Zeb Tonight</title></programme>
				<programme channel="orbe.zz" start="%[1]s" stop="%[2]s"><title>Orbe Tonight</title></programme></tv>`, start, stop)
		default:
			// The streams answer no live stream: a stream plays once its
			// analysis is seeded.
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	s := newTestServer(t, 10)
	user := s.user("member", nil)
	token := s.signIn("member", "tv")
	s.handler.Playback.LiveSources(s.iptv.Connections, func(ctx context.Context, v library.Version, failure string) {
		_ = s.iptv.ReportStream(ctx, v.Origin.Addon, v.Origin.ID, v.URL, failure)
	})
	addon, err := s.iptv.Add(t.Context(), addons.Shared(), iptv.NewSource{Name: "Provider", Guide: server.URL + "/epg.xml",
		Account: iptv.Account{Kind: addons.KindM3U, URL: server.URL + "/get.php"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.library.RefreshGuide(t.Context(), addons.Shared(), addons.LibraryKey{AddonID: addon.ID, CatalogType: "tv", CatalogID: "channels"}); err != nil {
		t.Fatal(err)
	}
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	if names := programNames(channels); !slices.Equal(names, []string{"Zeb FHD", "Zeb HD", "Orbe"}) {
		t.Fatalf("channels: %q", names)
	}
	fhd, hd := channels.Items[0], channels.Items[1]
	names := map[string]string{}
	versions := map[string]library.Version{}
	for _, channel := range channels.Items {
		names[channel.Id] = channel.Name
		id, _ := accounts.ParseID(channel.Id)
		listed, err := s.library.Versions(t.Context(), user, id)
		if err != nil || len(listed) != 1 {
			t.Fatalf("streams of %s: %v %v", channel.Name, listed, err)
		}
		versions[channel.Id] = listed[0]
	}
	seedLiveAnalysis(t, s, versions[hd.Id].ID)

	// What airs now, as jellyfin-web's home asks it, and the guide's
	// programme on each variant's row.
	onNow := func(when string, carrier BaseItemDto) {
		t.Helper()
		var programs QueryResult
		s.get(t, "/LiveTv/Programs/Recommended?isAiring=true&limit=24&enableTotalRecordCount=false&fields=ChannelInfo", token, &programs)
		var got []string
		for _, p := range programs.Items {
			got = append(got, p.Name+" on "+names[*p.ChannelId])
		}
		if want := []string{"Zeb Tonight on " + carrier.Name, "Orbe Tonight on Orbe"}; !slices.Equal(got, want) {
			t.Fatalf("%s, what airs now: %q, want %q", when, got, want)
		}
		var rows QueryResult
		s.get(t, "/LiveTv/Programs?channelIds="+fhd.Id+","+hd.Id, token, &rows)
		var guide []string
		for _, p := range rows.Items {
			guide = append(guide, p.Name+" on "+names[*p.ChannelId])
			if *p.ChannelId == carrier.Id && p.Id != programs.Items[0].Id {
				t.Errorf("%s, the guide's programme on %s is %s, what airs now's %s", when, carrier.Name, p.Id, programs.Items[0].Id)
			}
		}
		if slices.Sort(guide); !slices.Equal(guide, []string{"Zeb Tonight on Zeb FHD", "Zeb Tonight on Zeb HD"}) {
			t.Errorf("%s, the guide: %q", when, guide)
		}
	}
	unplayable := func(channel BaseItemDto) bool {
		t.Helper()
		status, body := s.call(http.MethodPost, "/Items/"+channel.Id+"/PlaybackInfo", app("tv", token), map[string]any{"IsPlayback": true})
		return status == http.StatusOK && strings.Contains(string(body), `"ErrorCode":"NoCompatibleStream"`)
	}

	// Nothing is known of the variants: the first one carries it.
	onNow("at first", fhd)
	// Its stream was found dead, as by a recording or a provider's check.
	fhdID, _ := accounts.ParseID(fhd.Id)
	if err := s.iptv.ReportStream(t.Context(), addon.ID, versions[fhd.Id].Origin.ID, versions[fhd.Id].URL, iptv.FailureDead); err != nil {
		t.Fatal(err)
	}
	onNow("its stream found dead", hd)
	if source := livePlaybackInfo(t, s, token, hd.Id, "jellyfin-web-chrome"); source.ETag != versions[hd.Id].ID.String() {
		t.Errorf("the variant what airs now plays: %+v", source)
	}
	// Tried again, it carries it back until a play finds it dead.
	if err := s.iptv.ForgetStreamHealth(t.Context(), addons.Shared(), addon.ID, fhdID); err != nil {
		t.Fatal(err)
	}
	onNow("tried again", fhd)
	if !unplayable(fhd) {
		t.Fatal("the dead variant played")
	}
	onNow("after a play found nothing", hd)
	// Tried again and played: it carries it.
	if err := s.iptv.ForgetStreamHealth(t.Context(), addons.Shared(), addon.ID, fhdID); err != nil {
		t.Fatal(err)
	}
	seedLiveAnalysis(t, s, versions[fhd.Id].ID)
	if unplayable(fhd) {
		t.Fatal("the variant tried again did not play")
	}
	onNow("played", fhd)
}
