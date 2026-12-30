package jellyfin

import (
	"bytes"
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

func androidSubtitleMovie(t *testing.T, mediaPath string) (playbackSetup, string) {
	t.Helper()
	ctx := t.Context()
	var user accounts.User
	var origin addons.Addon
	var network *reachtest.Network
	box, err := secrets.New(bytes.Repeat([]byte{7}, secrets.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	s := newServerSealingAddons(t, 10, "ffprobe-not-installed", "ffmpeg-not-installed", nil, box, true, func(o *Options, _ *pgxpool.Pool) {
		network = reachtest.New(o.Stremio)
		o.SubscriptionUser = func(u accounts.User) bool {
			return u.ProviderOnly && u.ProviderIssuer == accounts.MegaOTTIssuer && !u.Refused(time.Now())
		}
		o.SubscriptionLogin = func(_ context.Context, name, password string, _ accounts.DeviceInfo, _ string) (accounts.User, error) {
			if name != "subtitle-test" || password != "correct horse" {
				return accounts.User{}, accounts.ErrInvalidCredentials
			}
			u := user
			u.LoginSource = origin.ID
			return u, nil
		}
	})
	s.setting(t, func(settings *accounts.Settings) {
		settings.PersonalAddons = true
		settings.PreferDirectPlay = true
	})
	user, _, err = s.store.ProviderUser(ctx, accounts.ProviderIdentity{
		Issuer: accounts.MegaOTTIssuer, Subject: "subtitle-test", Name: "subtitle-test", ExactSubjectOnly: true,
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	user, err = s.store.UpdateUser(ctx, user.ID, accounts.UserChanges{
		PersonalAddons: new(true), UseSharedAddons: new(false), RemoteAccess: new(true),
		MaxPlaybacks: new(1), EndsAt: new(time.Now().Add(time.Hour)),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	title := "Zeb"
	if mediaPath == "" {
		mediaPath = filepath.Join("..", "container", "testdata", "forced.mkv")
	} else {
		title = "Orb"
	}
	provider := newVODProvider(t, mediaPath, 0)
	scope := addons.Personal(user.ID)
	origin, err = s.iptv.Add(ctx, scope, iptv.NewSource{
		Name: "Subtitle fixture", InitiallyDisabled: true, StableSubscription: true,
		Account: iptv.Account{Kind: addons.KindXtream, Server: network.Public(t, provider.url), Username: "user", Password: "secret"},
		Options: &iptv.OptionsPatch{LiveTv: new(false), Movies: new(true), Series: new(true)},
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	origin, err = s.addons.SetEnabled(ctx, scope, origin.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	s.handler.Playback.LiveSources(s.iptv.Connections, nil)
	token := s.signInAndroid(t, "subtitle-test")
	views := s.viewsByType(t, token)
	var movies QueryResult
	if code := s.get(t, "/Items?ParentId="+views["movies"]+"&Limit=10", token, &movies); code != http.StatusOK {
		t.Fatalf("listing returned %d", code)
	}
	var movie string
	for _, item := range movies.Items {
		if strings.Contains(item.Name, title) {
			movie = item.Id
		}
	}
	id, err := accounts.ParseID(movie)
	if err != nil {
		t.Fatal("fixture movie missing", err)
	}
	versions, err := s.library.Versions(accounts.WithSubscriptionSource(ctx, user.ID, origin.ID), user, id)
	if err != nil || len(versions) != 1 {
		t.Fatalf("fixture versions: %d, %v", len(versions), err)
	}
	p := playbackSetup{testServer: s, user: user, movie: movie, versions: versions}
	return p, token
}

func TestAndroidPreparedSubRipKeepsIndexAndServesSelectedVersion(t *testing.T) {
	t.Parallel()
	p, token := androidSubtitleMovie(t, "")
	p.remuxable(t, media.Stream{Index: 2, Type: "subtitle", Codec: "subrip", Language: "eng"},
		media.Stream{Index: 3, Type: "subtitle", Codec: "subrip", Language: "por"})
	version := p.versions[0].ID
	if _, err := p.pool.Exec(t.Context(), "INSERT INTO media_subtitles (version_id, extracted) VALUES ($1, $2)", version,
		`{"covered":[[0,15008]],"tracks":{"3":[{"s":1000,"e":2500,"t":"Legenda de teste"}]}}`); err != nil {
		t.Fatal(err)
	}
	response := p.androidPlaybackInfo(t, androidHeader(token), p.movie, version.String(), "jellyfin-android-2.7.3-integrated", 0)
	source := response.MediaSources[0]
	if !source.SupportsDirectPlay || len(source.MediaStreams) <= 3 {
		t.Fatalf("unexpected source: %+v", source)
	}
	// The English track has no stored cues; only Portuguese is prepared.
	if source.MediaStreams[2].DeliveryMethod != "Embed" {
		t.Fatalf("unprepared English track: %s", source.MediaStreams[2].DeliveryMethod)
	}
	track := source.MediaStreams[3]
	if track.Index != 3 || track.DeliveryMethod != "External" || track.Codec != "subrip" ||
		!strings.Contains(track.DeliveryUrl, "/"+version.String()+"/Subtitles/3/0/Stream.srt") {
		t.Fatalf("incorrect prepared track: %+v", track)
	}
	status, _, body := fetchText(t, p.url+track.DeliveryUrl)
	if status != http.StatusOK || !strings.Contains(body, "00:00:01,000 --> 00:00:02,500") || !strings.Contains(body, "Legenda de teste") {
		t.Errorf("SRT delivery: %d %q", status, body)
	}
}
