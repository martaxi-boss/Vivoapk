package iptv

import (
	"fmt"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/secrets"
)

// The original independently imported lists must share their physical
// rows even though their artwork is encrypted using random nonces.
func TestVivoAPKPrivateCatalogueArtwork(t *testing.T) {
	e, data, a, user, _, _ := newPrivateCatalogueFixture(t, 12, 4, 50, 5)
	ctx := t.Context()
	const marker = "fixture-artwork-private"
	logo := "https://posters.example/live/user/"+marker+"/logo.png"
	movie := "https://posters.example/movie.jpg?password="+marker
	series := "https://user:"+marker+"@posters.example/series.jpg"
	background := "https://posters.example/background.jpg?token=fixture%2Dartwork%2Dprivate"
	trailer := "https://www.youtube.com/watch?v=abcdefghijk&token="+marker
	data.streams[0].Logo = logo
	data.movies[0].Poster = movie
	data.series[0].Poster = series
	data.series[0].Background = background
	data.series[0].Trailer = trailer
	if err := e.service.RefreshPending(ctx); err != nil {
		t.Fatal(err)
	}
	b, _ := matchingVariant(t, e, data, a, user)
	assertTitleStorage(t, e, user.ID, 2, 4, 16, 32)
	live := len(data.streams)
	assertLiveStorage(t, e, user.ID, 1, 2, live, 2*live)
	for _, source := range []accounts.ID{a.ID,b.ID} {
		movieKey := fmt.Sprint(data.movies[0].ID)
		seriesKey := fmt.Sprint(data.series[0].ID)
		m, err := e.service.Meta(ctx,source,titleID(source,typeMovie,movieKey))
		if err != nil || m.Poster != movie {
			t.Fatal("movie artwork not restored",err)
		}
		s, err := e.service.Meta(ctx,source,titleID(source,typeSeries,seriesKey))
		if err != nil || s.Poster != series || s.Background != background ||
			len(s.Trailers) != 1 || s.Trailers[0].Source != "abcdefghijk" {
			t.Fatal("series artwork not restored",err)
		}
		page, _, err := e.service.CatalogWindow(ctx,source,typeSeries,"series","","",0,10)
		found := false
		for _, meta := range page {
			if meta.ID == titleID(source,typeSeries,seriesKey) && meta.Poster == series && meta.Background == background {
				found = true
			}
		}
		if err != nil || !found {
			t.Fatal("listing artwork not restored",err)
		}
		channels, err := e.service.Channels(ctx,source)
		found = false
		for _, channel := range channels {
			if channel.Logo == logo {
				found = true
				var item accounts.ID
				if err := e.service.db.QueryRow(ctx, "SELECT item_id FROM iptv_lineup WHERE addon_id=$1 AND id=$2",source,
					strings.TrimPrefix(channel.ID,prefix(source))).Scan(&item); err != nil {
					t.Fatal(err)
				}
				got, confined, err := e.service.Logo(ctx,item)
				if err != nil || got != logo || !confined {
					t.Fatal("private channel logo relay input not restored",err)
				}
			}
		}
		if err != nil || !found {
			t.Fatal("channel logo not restored",err)
		}
		var poster, backdrop, ref, storedLogo string
		if err := e.service.db.QueryRow(ctx,"SELECT poster,listing->>'background',listing->>'trailer' FROM vivoapk_iptv_titles WHERE addon_id=$1 AND type=$2 AND key=$3",
			source,typeSeries,seriesKey).Scan(&poster,&backdrop,&ref); err != nil {
			t.Fatal(err)
		}
		if err := e.service.db.QueryRow(ctx,"SELECT logo FROM vivoapk_iptv_entries WHERE addon_id=$1 AND key=$2",source,
			fmt.Sprint(data.streams[0].ID)).Scan(&storedLogo); err != nil {
			t.Fatal(err)
		}
		for _, value := range []string{poster,backdrop,ref,storedLogo} {
			if !secrets.Sealed(value) {
				t.Fatal("private catalogue artwork not sealed")
			}
		}
		for _, table := range []string{"iptv_titles","vivoapk_iptv_titles","iptv_entries","vivoapk_iptv_entries","iptv_lineup"} {
			var n int
			q := "SELECT count(*) FROM "+table+" r WHERE addon_id=$1 AND (strpos(to_jsonb(r)::text,$2)>0 OR strpos(to_jsonb(r)::text,$3)>0)"
			if err := e.service.db.QueryRow(ctx,q,source,marker,"fixture%2Dartwork%2Dprivate").Scan(&n); err != nil || n != 0 {
				t.Fatal("clear artwork in "+table,err)
			}
		}
		assertVariantMovie(t,e,addons.Addon{ID:source},user.ID,"Unique Movie Needle")
	}
}
