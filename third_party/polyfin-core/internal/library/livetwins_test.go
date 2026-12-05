package library

import (
	"slices"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// A catalog lists one channel under an identifier of its own in each of
// two sections, both mapped by name to one guide channel (#1613). A
// listing of each programme once puts it on the first of them that plays
// for the user: a play that found nothing for one user alone passes over
// the channel for them only, one that found its streams at fault for
// everyone; when none plays, the first carries it. A channel that plays
// again carries it back, and what a play found is forgotten after
// unplayableFor. Listings by channel still give each its programmes.
func TestOneTwinCarriesAProgrammeThatPlays(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	now := time.Now().UTC().Truncate(time.Minute)
	clock := now
	e.service.now = func() time.Time { return clock }
	key := e.tvCatalog(addons.Shared(),
		stremio.Meta{ID: "tv:zeb-news", Type: "tv", Name: "Zeb"},
		stremio.Meta{ID: "tv:info", Type: "tv", Name: "Info"},
		stremio.Meta{ID: "tv:zeb-sport", Type: "tv", Name: "Zeb"},
	)
	guide := newGuideServer(t, `<?xml version="1.0" encoding="UTF-8"?><tv>
		<channel id="zeb.zz"><display-name>Zeb</display-name></channel>
		<channel id="info.zz"><display-name>Info</display-name></channel>`+
		programme("zeb.zz", now.Add(-time.Hour), now.Add(10*time.Hour), "Zeb Live")+
		programme("info.zz", now.Add(-time.Hour), now.Add(10*time.Hour), "Info Live")+`</tv>`)
	if _, err := e.addons.SetGuide(t.Context(), addons.Shared(), key, guide.url); err != nil {
		t.Fatal(err)
	}
	if err := e.service.RefreshGuide(t.Context(), addons.Shared(), key); err != nil {
		t.Fatal(err)
	}
	channels, err := e.service.Channels(t.Context(), e.member)
	if err != nil || len(channels) != 3 {
		t.Fatalf("channels: %+v %v", channels, err)
	}
	news, sport := channels[0], channels[2]
	listing := func(who string, oneTwin bool) []string {
		t.Helper()
		user := e.member
		if who == "admin" {
			user = e.admin
		}
		programs, err := e.service.Guide(t.Context(), user, GuideQuery{From: clock, To: clock.Add(time.Second), ByChannel: true, Limit: 24,
			OneTwin: oneTwin})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range programs {
			got = append(got, p.Name+" on "+p.Channel.Number+" "+p.Channel.StremioID)
		}
		return got
	}
	const onNews, onSport = "1 tv:zeb-news", "3 tv:zeb-sport"
	// check tells which channel carries Zeb Live, listed by channel number.
	check := func(when, who, zeb string) {
		t.Helper()
		want := []string{"Zeb Live on " + zeb, "Info Live on 2 tv:info"}
		if zeb == onSport {
			want[0], want[1] = want[1], want[0]
		}
		if got := listing(who, true); !slices.Equal(got, want) {
			t.Errorf("%s, %s's programmes once: %q, want %q", when, who, got, want)
		}
	}
	check("at first", "member", onNews)
	all := []string{"Zeb Live on " + onNews, "Info Live on 2 tv:info", "Zeb Live on " + onSport}
	if got := listing("member", false); !slices.Equal(got, all) {
		t.Errorf("every channel's programmes: %q", got)
	}

	e.service.ChannelUnplayable(e.member.ID, news.ID, false)
	check("the member's play found nothing", "member", onSport)
	check("the member's play found nothing", "admin", onNews)
	if got := listing("member", false); !slices.Equal(got, all) {
		t.Errorf("every channel's programmes, a channel unplayable: %q", got)
	}
	e.service.ChannelUnplayable(e.admin.ID, sport.ID, true)
	check("neither plays", "member", onNews)
	check("the other's streams are at fault", "admin", onNews)
	e.service.ChannelUnplayable(e.admin.ID, news.ID, true)
	e.service.ChannelPlayed(e.member.ID, sport.ID)
	check("the other played", "admin", onSport)
	check("the other played", "member", onSport)

	clock = clock.Add(unplayableFor + time.Second)
	check("past what plays found", "member", onNews)
}
