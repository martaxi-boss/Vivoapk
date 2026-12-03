package jellyfin

import (
	"net/http"
	"slices"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
)

// A channel the user marks favorite is the only favorite among channels of
// every kind of source: a TV addon's, a merged channel of an M3U line-up,
// whose streams share one item, and an Xtream account's. Every listing of
// channels narrowed to favorites lists those alone: Live TV's, the
// Favorites page's row of channels, which jellyfin-web asks of /Items,
// and the other users' listings, which list none.
func TestOnlyTheFavoriteChannelsAreFavorites(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	member := s.user("member", nil)
	stranger := s.user("other", nil)
	token, other := s.signIn("member", "web"), s.signIn("other", "web")
	if _, err := s.addons.Install(t.Context(), addons.Shared(), newTVAddon(t, false, "").url, false); err != nil {
		t.Fatal(err)
	}
	merged := iptv.ChannelsMerged
	lineup, err := s.iptv.Add(t.Context(), addons.Shared(), iptv.NewSource{Name: "Provider",
		Account: iptv.Account{Kind: addons.KindM3U, URL: lineupProvider(t)}, Options: &iptv.OptionsPatch{Channels: &merged}}, false)
	if err != nil {
		t.Fatal(err)
	}
	addReplaySource(t, s, newReplayProvider(t, ""))

	var all QueryResult
	s.get(t, "/LiveTv/Channels", token, &all)
	_, m3u, err := s.iptv.ListChannels(t.Context(), addons.Shared(), lineup.ID, iptv.ChannelFilter{})
	if err != nil || len(m3u) == 0 || m3u[0].Name != "Zeb One" || len(all.Items) != 9 {
		t.Fatalf("channels %q, line-up %+v %v", itemNames(all.Items), m3u, err)
	}
	byName := func(name string) string {
		t.Helper()
		i := slices.IndexFunc(all.Items, func(c BaseItemDto) bool { return c.Name == name })
		if i < 0 {
			t.Fatalf("no channel %q in %q", name, itemNames(all.Items))
		}
		return all.Items[i].Id
	}
	// The TV addon's second channel, the merged channel and the Xtream
	// account's Orbe, each by one of the ways apps mark a favorite.
	two, zeb, orbe := byName("Two"), m3u[0].ID.String(), byName("Orbe")
	for path, body := range map[string]any{"/UserFavoriteItems/" + two: nil, "/Users/" + member.ID.String() + "/FavoriteItems/" + zeb: nil,
		"/UserItems/" + orbe + "/UserData": map[string]any{"IsFavorite": true}} {
		if status, answer := s.call(http.MethodPost, path, app("web", token), body); status != http.StatusOK {
			t.Fatalf("%s: %d %s", path, status, answer)
		}
	}
	favorites := []string{two, zeb, orbe}
	slices.Sort(favorites)
	ids := func(items []BaseItemDto) []string {
		result := make([]string, 0, len(items))
		for _, item := range items {
			result = append(result, item.Id)
		}
		slices.Sort(result)
		return result
	}
	marked := func(items []BaseItemDto) []string {
		return ids(slices.DeleteFunc(slices.Clone(items), func(item BaseItemDto) bool { return !item.UserData.IsFavorite }))
	}
	others := ids(slices.DeleteFunc(slices.Clone(all.Items), func(c BaseItemDto) bool { return slices.Contains(favorites, c.Id) }))

	// The request of the Favorites page's row of channels.
	favoritesRow := func(user accounts.ID) string {
		return "/Users/" + user.String() + "/Items?SortBy=SeriesSortName,SortName&SortOrder=Ascending&Filters=IsFavorite" +
			"&Recursive=true&Fields=PrimaryImageAspectRatio&CollapseBoxSetItems=false&ExcludeLocationTypes=Virtual&EnableTotalRecordCount=false" +
			"&Limit=20&IncludeItemTypes=LiveTVChannel"
	}
	for path, want := range map[string][]string{
		"/LiveTv/Channels":                 favorites,
		"/LiveTv/Channels?isFavorite=true": favorites,
		favoritesRow(member.ID):            favorites,
		"/Items?Recursive=true&IncludeItemTypes=TvChannel&IsFavorite=true": favorites,
		"/Items?Recursive=true&Filters=IsFavorite":                         favorites,
	} {
		var listed QueryResult
		if status := s.get(t, path, token, &listed); status != http.StatusOK {
			t.Fatalf("%s: %d", path, status)
		}
		if got := marked(listed.Items); !slices.Equal(got, want) {
			t.Errorf("%s marks %q, want %q", path, got, want)
		}
		if path != "/LiveTv/Channels" && !slices.Equal(ids(listed.Items), want) {
			t.Errorf("%s lists %q, want %q", path, itemNames(listed.Items), want)
		}
	}
	for _, path := range []string{"/LiveTv/Channels?isFavorite=false", "/Items?Recursive=true&IncludeItemTypes=TvChannel&IsFavorite=false"} {
		var listed QueryResult
		s.get(t, path, token, &listed)
		if got := ids(listed.Items); !slices.Equal(got, others) {
			t.Errorf("%s lists %q, want the %d others", path, itemNames(listed.Items), len(others))
		}
	}
	// Channels are never played: a listing of played channels lists none.
	var played QueryResult
	s.get(t, "/Items?Recursive=true&IncludeItemTypes=TvChannel&Filters=IsPlayed", token, &played)
	if len(played.Items) != 0 {
		t.Errorf("played channels: %q", itemNames(played.Items))
	}

	var page QueryResult
	if status := s.get(t, favoritesRow(stranger.ID), other, &page); status != http.StatusOK || len(page.Items) != 0 {
		t.Errorf("the favorites of a user who marked none: %d %q", status, itemNames(page.Items))
	}
	if status, _ := s.call(http.MethodDelete, "/UserFavoriteItems/"+two, app("web", token), nil); status != http.StatusOK {
		t.Fatalf("unmarking: %d", status)
	}
	s.get(t, favoritesRow(member.ID), token, &page)
	left := []string{zeb, orbe}
	slices.Sort(left)
	if got := ids(page.Items); !slices.Equal(got, left) {
		t.Errorf("favorites once one is unmarked: %q", itemNames(page.Items))
	}
}
