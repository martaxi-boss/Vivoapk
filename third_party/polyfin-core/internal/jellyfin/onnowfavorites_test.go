package jellyfin

import (
	"net/http"
	"slices"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
)

// favoriteChannel marks the channel named name as one of the user's
// favorites.
func favoriteChannel(t *testing.T, s testServer, token, user, name string) {
	t.Helper()
	var channels QueryResult
	s.get(t, "/LiveTv/Channels", token, &channels)
	i := slices.IndexFunc(channels.Items, func(c BaseItemDto) bool { return c.Name == name })
	if i < 0 {
		t.Fatalf("no channel %q in %+v", name, channels.Items)
	}
	if status, _ := s.call(http.MethodPost, "/Users/"+user+"/FavoriteItems/"+channels.Items[i].Id, app("web", token), nil); status != http.StatusOK {
		t.Fatalf("favorite %s: %d", name, status)
	}
}

// onlyFavoriteChannels turns on the user's Favorite channels only.
func onlyFavoriteChannels(t *testing.T, s testServer, user string) {
	t.Helper()
	id, err := accounts.ParseID(user)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.store.UpdateUser(t.Context(), id, accounts.UserChanges{OnNowFavoritesOnly: new(true)}, nil); err != nil {
		t.Fatal(err)
	}
}

// onNowPage is a page of what airs now, as jellyfin-web's home and Live TV
// page ask for it.
func onNowPage(t *testing.T, s testServer, token, query string) ([]string, int) {
	t.Helper()
	var page QueryResult
	s.get(t, "/LiveTv/Programs/Recommended?isAiring=true&fields=ChannelInfo"+query, token, &page)
	return programNames(page), page.TotalRecordCount
}

// On Now lists the programmes of the user's favorite channels first, then
// the others', each by channel number, page after page, counted as
// without favorites.
func TestOnNowListsFavoriteChannelsFirst(t *testing.T) {
	t.Parallel()
	s, token, user := guidedTV(t)
	airingNow(t, s, token, "Now", "Talk Show")
	favoriteChannel(t, s, token, user, "Two")
	for query, want := range map[string][]string{
		"":                                      {"Talk Show", "Now"},
		"&limit=24":                             {"Talk Show", "Now"},
		"&limit=1":                              {"Talk Show"},
		"&limit=1&startIndex=1":                 {"Now"},
		"&limit=1&startIndex=2":                 {},
		"&limit=24&startIndex=1":                {"Now"},
		"&limit=1&enableTotalRecordCount=false": {"Talk Show"},
	} {
		if got, total := onNowPage(t, s, token, query); !slices.Equal(got, want) || total != 2 {
			t.Errorf("%q: %q (%d), want %q (2)", query, got, total, want)
		}
	}
}

// With Favorite channels only, On Now lists the favorites' programmes
// alone, page after page, and counts only them.
func TestOnNowListsOnlyFavoriteChannels(t *testing.T) {
	t.Parallel()
	s, token, user := guidedTV(t)
	airingNow(t, s, token, "Now", "Talk Show")
	favoriteChannel(t, s, token, user, "Two")
	onlyFavoriteChannels(t, s, user)
	for query, want := range map[string][]string{
		"":                      {"Talk Show"},
		"&limit=1":              {"Talk Show"},
		"&limit=1&startIndex=1": {},
	} {
		if got, total := onNowPage(t, s, token, query); !slices.Equal(got, want) || total != 1 {
			t.Errorf("%q: %q (%d), want %q (1)", query, got, total, want)
		}
	}
}

// With Favorite channels only, a favorite channel that airs nothing leaves
// On Now listing every channel's programmes: jellyfin-web's home asks for
// one programme and draws its Live TV section only when it comes.
func TestOnNowListsEveryChannelWhenTheFavoritesAirNothing(t *testing.T) {
	t.Parallel()
	addon := newTVAddon(t, true, "")
	s, token, member := tuned(t, addon)
	user := member.ID.String()
	airingNow(t, s, token, "Now")
	favoriteChannel(t, s, token, user, "Two")
	onlyFavoriteChannels(t, s, user)
	for _, query := range []string{"", "&limit=1"} {
		if got, total := onNowPage(t, s, token, query); !slices.Equal(got, []string{"Now"}) || total != 1 {
			t.Errorf("%q: %q (%d), want every channel's", query, got, total)
		}
	}
}

// Favorite channels only and the favorites are those of the user listed:
// another user, an API key without a user, and an API key or an
// administrator asking for a user (userId) get that user's listing.
func TestOnNowListsTheFavoritesOfTheUserListed(t *testing.T) {
	t.Parallel()
	s, token, member := guidedTV(t)
	airingNow(t, s, token, "Now", "Talk Show")
	other := s.user("other", nil)
	otherToken := s.signIn("other", "tv")
	s.user("boss", func(c *accounts.UserChanges) { c.IsAdministrator = new(true) })
	bossToken := s.signIn("boss", "dashboard")
	favoriteChannel(t, s, token, member, "Two")
	onlyFavoriteChannels(t, s, member)
	_, key, err := s.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, token, query string
		want               []string
	}{
		{"the member", token, "", []string{"Talk Show"}},
		{"another user", otherToken, "", []string{"Now", "Talk Show"}},
		{"an API key", key, "", []string{"Now", "Talk Show"}},
		{"an API key for the member", key, "&userId=" + member, []string{"Talk Show"}},
		{"an administrator for the member", bossToken, "&userId=" + member, []string{"Talk Show"}},
		{"an administrator for another user", bossToken, "&userId=" + other.ID.String(), []string{"Now", "Talk Show"}},
	} {
		if got, _ := onNowPage(t, s, test.token, test.query); !slices.Equal(got, test.want) {
			t.Errorf("%s: %q, want %q", test.name, got, test.want)
		}
	}
}

// Favorite channels only changes On Now alone: the guide's listings and the
// recommended programmes to come list what they listed.
func TestFavoriteChannelsOnlyLeavesTheOtherListings(t *testing.T) {
	t.Parallel()
	s, token, member := guidedTV(t)
	airingNow(t, s, token, "Now", "Talk Show")
	listings := []string{"/LiveTv/Programs?isAiring=true", "/LiveTv/Programs?hasAired=false",
		"/LiveTv/Programs?hasAired=false&limit=1&enableTotalRecordCount=false", "/LiveTv/Programs/Recommended?hasAired=false"}
	before := map[string][]string{}
	for _, path := range listings {
		var page QueryResult
		s.get(t, path, token, &page)
		before[path] = programNames(page)
	}
	favoriteChannel(t, s, token, member, "Two")
	onlyFavoriteChannels(t, s, member)
	for _, path := range listings {
		var page QueryResult
		s.get(t, path, token, &page)
		if got := programNames(page); len(got) == 0 || !slices.Equal(got, before[path]) {
			t.Errorf("%s: %q, before %q", path, got, before[path])
		}
	}
}
