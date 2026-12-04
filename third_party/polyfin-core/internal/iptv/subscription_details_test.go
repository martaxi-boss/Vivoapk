package iptv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/secrets"
)

// The private synthetic fixture supplies credential-bearing artwork in
// each URL form, then uses the actual native detail parser and SQL path.
type detailArtworkFixture struct {
	sourceOpener
	body string
}

func (f detailArtworkFixture) OpenSource(ctx context.Context, method, address string, headers http.Header, confined bool) (*http.Response, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	if confined && method == http.MethodGet && u.Path == "/player_api.php" && u.Query().Get("action") == "get_series_info" {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(f.body))}, nil
	}
	return f.sourceOpener.OpenSource(ctx, method, address, headers, confined)
}

func TestVivoAPKPrivateDetailArtwork(t *testing.T) {
	e, data, a, user, _, _ := newPrivateCatalogueFixture(t, 12, 4, 50, 5)
	ctx := t.Context()
	if err := e.service.RefreshPending(ctx); err != nil {
		t.Fatal(err)
	}
	const marker = "vivoapk-fixture-secret"
	poster := "https://posters.example/series/user/"+marker+"/poster.jpg"
	background := "https://posters.example/background.jpg?password="+marker
	season := "https://posters.example/season.jpg?token=vivoapk%2Dfixture%2Dsecret"
	thumbnail := "https://posters.example/episode/user/"+marker+"/1.jpg"
	trailer := "https://www.youtube.com/watch?v=abcdefghijk&token="+marker
	body, err := json.Marshal(map[string]any{
		"info": map[string]any{"cover": poster, "backdrop_path": []string{background}, "youtube_trailer": trailer},
		"seasons": []map[string]any{{"season_number": 1, "cover": season}},
		"episodes": map[string]any{"1": []map[string]any{{"id": "9001", "episode_num": 1, "season": 1,
			"title": "Part 1", "container_extension": "mkv", "info": map[string]any{"movie_image": thumbnail}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	e.service.client = detailArtworkFixture{sourceOpener:e.service.client, body:string(body)}
	key := fmt.Sprint(data.series[0].ID)
	id := titleID(a.ID, typeSeries, key)
	// First result and SQL/cache-backed second result must look identical.
	for _, request := range []context.Context{Opening(ctx), ctx, Opening(ctx)} {
		meta, err := e.service.Meta(request, a.ID, id)
		if err != nil || meta.Poster != poster || meta.Background != background || meta.Extras == nil ||
			meta.Extras.SeasonPosterByNumber["1"] != season || len(meta.Videos) != 1 || meta.Videos[0].Thumbnail != thumbnail {
			t.Fatal("private detail artwork not restored", err)
		}
	}
	var raw string
	var stored *details
	if err := e.service.db.QueryRow(ctx, "SELECT details::text, details FROM iptv_details WHERE addon_id=$1 AND type=$2 AND key=$3",
		a.ID, typeSeries, key).Scan(&raw,&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(raw, marker) || strings.Contains(raw, "vivoapk%2Dfixture%2Dsecret") || strings.Contains(raw, "posters.example") ||
		stored == nil || len(stored.Episodes) != 1 {
		t.Fatal("plaintext artwork in persisted details")
	}
	for _, value := range []string{stored.Poster, stored.Background, stored.Trailer, stored.Seasons["1"], stored.Episodes[0].Thumbnail} {
		if !secrets.Sealed(value) {
			t.Fatal("private artwork field not sealed")
		}
	}
	// A userinfo URL is also sealed if it reaches the storage boundary.
	userinfo := "https://user:"+marker+"@posters.example/image.jpg"
	original := &details{Poster:userinfo}
	sealed, err := e.service.sealDetailArtwork(original)
	if err != nil || original.Poster != userinfo || !secrets.Sealed(sealed.Poster) {
		t.Fatal("userinfo artwork not safely copied and sealed", err)
	}
	e.service.openDetailArtwork(sealed)
	if sealed.Poster != userinfo {
		t.Fatal("userinfo artwork could not be reopened")
	}
	// A download started under the previous entitlement cannot republish
	// details after revocation and renewal even if the source is unchanged.
	title, err := e.service.title(ctx,a.ID,typeSeries,key)
	if err != nil {
		t.Fatal(err)
	}
	epoch, err := e.service.commercialDetailEpoch(ctx,a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.users.EndProviderSubscription(ctx,user.ID,accounts.MegaOTTIssuer,"fixture-private-scale",time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.users.UpdateUser(ctx,user.ID,accounts.UserChanges{EndsAt:new(time.Now().Add(time.Hour))},nil); err != nil {
		t.Fatal(err)
	}
	if err := e.service.publishCommercialDetails(ctx,a.ID,title,epoch,stored); !errors.Is(err,errPublicationRevoked) {
		t.Fatal("stale authorization permitted detail publication",err)
	}
}
