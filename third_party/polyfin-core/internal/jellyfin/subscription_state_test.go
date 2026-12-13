package jellyfin

import (
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/userdata"
)

// Compare compact state ordering with the original native comparator.
func TestVivoAPKCompactStateSortMatchesNative(t *testing.T) {
	day := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)
	later := day.Add(24*time.Hour)
	liked, critic := 8.0, 3.0
	pool := []library.Item{
		{ID: accounts.ID{1}, Kind: library.KindMovie, Name: "Élan", Added: &day, PremiereDate: &day, CommunityRating: 5},
		{ID: accounts.ID{2}, Kind: library.KindMovie, Name: "elan", SortName: "ELAN", PremiereDate: &later, CommunityRating: 5},
		{ID: accounts.ID{3}, Kind: library.KindMovie, Name: "Alpha", Runtime: time.Hour},
		{ID: accounts.ID{4}, Kind: library.KindMovie, Name: "漢字", Runtime: time.Minute, CriticRating: &critic},
		{ID: accounts.ID{5}, Kind: library.KindMovie, Name: "Élan", PremiereDate: &day},
	}
	state := userState{data: map[accounts.ID]userdata.Data{
		{1}: {Played: true, PlayCount: 2, LastPlayed: &day},
		{2}: {Favorite: true, LastPlayed: &later, Position: time.Minute},
		{5}: {Played: true, PlayCount: 1, Rating: &liked, LastPlayed: &day},
	}}
	keys := make([]library.CommercialTitleOrder, len(pool))
	items := make(map[accounts.ID]library.Item, len(pool))
	for i,p := range pool {
		items[p.ID] = p
		keys[i] = library.CommercialTitleOrder{ID:p.ID, Kind:p.Kind, Name:p.Name, Folded:library.NameKey(p),
			SortName:p.SortName, Added:p.Added, PremiereDate:p.PremiereDate, Year:p.ProductionYear,
			Rating:p.CommunityRating, CriticRating:p.CriticRating, Runtime:p.Runtime, Rank:int32(i)}
	}
	order := compactNameOrder(accounts.ID{}, "", keys)
	for _,sortBy := range []string{"SortName", "Name", "DatePlayed,SortName", "SeriesDatePlayed,Name", "PlayCount,SortName", "IsPlayed,SortName", "IsUnplayed,Name", "IsFavoriteOrLiked,SortName", "DateCreated,SortName", "PremiereDate,SortName", "ProductionYear,SortName", "CommunityRating,SortName", "CriticRating,SortName", "Runtime,SortName"} {
		for _,sortOrder := range []string{"Ascending", "Descending", "Descending,Ascending", "Ascending,Descending"} {
			r := httptest.NewRequest("GET", "/Items?"+url.Values{"SortBy":{sortBy},"SortOrder":{sortOrder}}.Encode(), nil)
			want := make([]library.Item, len(pool))
			places := make([]commercialStatePlace, len(pool))
			for i,key := range order.commercial.titles {
				want[i] = items[key.ID]
				compact := commercialStateItem(key)
				places[i] = commercialStatePosition(i, compact, state, state.of(compact).Played)
			}
			sortItems(r, want, state)
			sortCommercialStatePlaces(r, order, places)
			for i,place := range places {
				if got := order.commercial.titles[place.index].ID; got != want[i].ID {
					t.Fatalf("%s %s at %d: compact ID %v, native ID %v",sortBy,sortOrder,i,got,want[i].ID)
				}
			}
		}
	}
}
