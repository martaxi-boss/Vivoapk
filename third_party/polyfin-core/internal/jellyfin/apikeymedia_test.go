package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/source"
)

// keyedPlaybackInfo asks PlaybackInfo for the movie with an API key, the
// query being "" or "?userId=...": with direct play, for its second
// version, which gives the version's Path and its subtitle file's
// DeliveryUrl; without, as jellyfin-web asks again once a play as it is
// failed, for its first, which gives an HLS playlist.
func keyedPlaybackInfo(t *testing.T, p playbackSetup, key, query string, directPlay bool) playbackInfoResponse {
	t.Helper()
	body := map[string]any{"MediaSourceId": p.versions[1].ID.String(), "MaxStreamingBitrate": 120_000_000, "EnableDirectPlay": directPlay}
	if !directPlay {
		body["MediaSourceId"] = p.movie
		body["DeviceProfile"] = p.profile(t, "jellyfin-web-chrome")
	}
	status, data := p.call(http.MethodPost, "/Items/"+p.movie+"/PlaybackInfo"+query, app("script", key), body)
	var answer playbackInfoResponse
	if err := json.Unmarshal(data, &answer); status != http.StatusOK || err != nil || len(answer.MediaSources) != 1 {
		t.Fatalf("PlaybackInfo with an API key%s: %d %s", query, status, data)
	}
	return answer
}

// subtitleDelivery is the DeliveryUrl of a source's subtitle file.
func subtitleDelivery(t *testing.T, source MediaSourceInfo) string {
	t.Helper()
	for _, stream := range source.MediaStreams {
		if stream.Type == "Subtitle" && stream.IsExternal && stream.DeliveryUrl != "" {
			return stream.DeliveryUrl
		}
	}
	t.Fatalf("no subtitle file delivered: %+v", source.MediaStreams)
	return ""
}

// withParameter is address with its query parameter name set to value.
func withParameter(t *testing.T, address, name, value string) string {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	values := parsed.Query()
	values.Set(name, value)
	parsed.RawQuery = values.Encode()
	return parsed.String()
}

// An API key plays the addresses it signs as other requests made with it
// are served: as the server when it names no user, for the user it names
// by userId otherwise. The video stream and the subtitle answer it, as
// they answer a user's token, and so do the Path, the subtitle's
// DeliveryUrl and the HLS playlist of a PlaybackInfo it asked, which
// never carry the key: their grants name it, and stand while it does. A
// user named who does not exist, is disabled, past their end date, or
// asked for from outside the local network they may only connect from
// gets nothing. Once the key is revoked, as for a key never made, the
// stream answers 401 and the subtitle 404, and so do the addresses given
// to its caller, whose grants no other key stands for.
func TestAPIKeysPlayMediaAddresses(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	_, key, err := p.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	stream := "/Videos/" + p.movie + "/stream?static=true&mediaSourceId=" + p.versions[1].ID.String()
	subtitle := "/Videos/" + p.movie + "/" + p.movie + "/Subtitles/0/Stream.srt"
	served := func(name, token, query string) {
		t.Helper()
		if got := mediaStatus(t, p.url+stream+"&ApiKey="+token+query); got != http.StatusPartialContent {
			t.Errorf("the stream for %s: %d, want 206", name, got)
		}
		for _, by := range []string{"ApiKey", "header"} {
			if got := askSigned(t, p.testServer, subtitle+strings.Replace(query, "&", "?", 1), by, token); got.status != http.StatusOK ||
				!strings.Contains(got.body, "Bonjour") {
				t.Errorf("the subtitle for %s, signed by %s: %d %q", name, by, got.status, got.body)
			}
		}
	}
	served("the user's token", p.token, "")
	served("an API key", key, "")
	served("an API key naming the user", key, "&userId="+p.user.ID.String())

	// The addresses of PlaybackInfo, for no user and for the user.
	type given struct{ path, delivery, playlist string }
	addresses := map[string]given{}
	for name, query := range map[string]string{"no user": "", "the user": "?userId=" + p.user.ID.String()} {
		played := keyedPlaybackInfo(t, p, key, query, true).MediaSources[0]
		converted := keyedPlaybackInfo(t, p, key, query, false).MediaSources[0]
		if converted.TranscodingUrl == "" {
			t.Fatalf("for %s, no HLS playlist: %+v", name, converted)
		}
		a := given{played.Path, p.url + subtitleDelivery(t, played), p.url + converted.TranscodingUrl}
		for what, address := range map[string]string{"Path": a.path, "DeliveryUrl": a.delivery, "TranscodingUrl": a.playlist} {
			if strings.Contains(address, key) {
				t.Errorf("the %s for %s carries the key: %s", what, name, address)
			}
		}
		addresses[name] = a
	}
	keys, err := p.store.APIKeys(t.Context())
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys: %+v %v", keys, err)
	}
	for name, user := range map[string]accounts.ID{"no user": {}, "the user": p.user.ID} {
		grant, err := p.handler.Playback.Signer().Verify(mustQuery(t, addresses[name].path, grantParameter))
		if err != nil || grant.User != user || grant.Device != (accounts.ID{}) || grant.Key != keys[0].ID {
			t.Errorf("the Path's grant for %s: %+v %v, want one for %s, naming the key and no device", name, grant, err, user)
		}
	}
	for name, a := range addresses {
		if got := mediaStatus(t, a.path); got != http.StatusPartialContent {
			t.Errorf("the Path for %s: %d, want 206", name, got)
		}
		if status, body := fetchURL(t, a.delivery, nil); status.StatusCode != http.StatusOK || !strings.Contains(body, "Bonjour") {
			t.Errorf("the subtitle's DeliveryUrl for %s: %d %q", name, status.StatusCode, body)
		}
		if status, _, master := fetchText(t, a.playlist); status != http.StatusOK || !strings.Contains(master, "\nmain.m3u8?") {
			t.Errorf("the HLS playlist for %s: %d %s", name, status, master)
		}
	}

	// Naming a user who does not exist, is disabled or past their end
	// date, the key plays nothing; nor, from outside the local network,
	// for a user who may only connect from it.
	disabled := p.testServer.user("disabled", func(c *accounts.UserChanges) { c.IsDisabled = new(true) })
	ended := p.testServer.user("ended", func(c *accounts.UserChanges) { c.EndsOn = new(time.Now()) })
	for name, id := range map[string]string{"an unknown user": "0123456789abcdef0123456789abcdef", "a disabled user": disabled.ID.String(),
		"a user past their end date": ended.ID.String()} {
		if got := mediaStatus(t, p.url+stream+"&ApiKey="+key+"&userId="+id); got != http.StatusUnauthorized {
			t.Errorf("the stream for %s: %d, want 401", name, got)
		}
		if got := askSigned(t, p.testServer, subtitle+"?userId="+id, "ApiKey", key); got.status != http.StatusNotFound {
			t.Errorf("the subtitle for %s: %d, want 404", name, got.status)
		}
	}
	local := p.testServer.user("local", func(c *accounts.UserChanges) { c.RemoteAccess = new(false) })
	internet := connected(t, p.testServer, "203.0.113.9:50000")
	named := "&ApiKey=" + key + "&userId=" + local.ID.String()
	if got, _ := internet(http.MethodGet, stream+named, "", nil); got != http.StatusUnauthorized {
		t.Errorf("the stream for a user without remote access, from the internet: %d, want 401", got)
	}
	if got, _ := internet(http.MethodGet, subtitle+"?"+named[1:], "", nil); got != http.StatusNotFound {
		t.Errorf("the subtitle for a user without remote access, from the internet: %d, want 404", got)
	}
	if got, _ := internet(http.MethodGet, stream+"&ApiKey="+key, "", nil); got != http.StatusPartialContent {
		t.Errorf("the stream for the server, from the internet: %d, want 206", got)
	}

	_, other, err := p.store.CreateAPIKey(t.Context(), "Other", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.store.RevokeAPIKeyByToken(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"a revoked key": key, "an unknown key": "0123456789abcdef0123456789abcdef"} {
		if got := mediaStatus(t, p.url+stream+"&ApiKey="+token); got != http.StatusUnauthorized {
			t.Errorf("the stream for %s: %d, want 401", name, got)
		}
		if got := askSigned(t, p.testServer, subtitle, "ApiKey", token); got.status != http.StatusNotFound {
			t.Errorf("the subtitle for %s: %d, want 404", name, got.status)
		}
	}
	// What the revoked key's caller was given ends with it, for the user
	// as for no user, and another valid key beside its play session, which
	// HLS playlists read alone, does not bring it back.
	for name, a := range addresses {
		if got := mediaStatus(t, a.path); got != http.StatusUnauthorized {
			t.Errorf("the Path for %s, once the key is revoked: %d, want 401", name, got)
		}
		if response, _ := fetchURL(t, a.delivery, nil); response.StatusCode != http.StatusNotFound {
			t.Errorf("the subtitle's DeliveryUrl for %s, once the key is revoked: %d, want 404", name, response.StatusCode)
		}
		if got, _, _ := fetchText(t, withParameter(t, a.playlist, "ApiKey", other)); got != http.StatusUnauthorized {
			t.Errorf("the HLS playlist for %s, once the key is revoked, with another key: %d, want 401", name, got)
		}
	}
}

// A relayed HLS playlist asked with an API key names its files with a
// grant naming the key: they play, asked with the key in the header or
// from the Path PlaybackInfo gave the key's caller, for no user as for
// the user named, and end with the key.
func TestAPIKeysPlayTheFilesOfARelayedPlaylist(t *testing.T) {
	t.Parallel()
	c := tunedToARelayedChannel(t)
	_, key, err := c.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := url.Parse(c.path)
	channel := strings.Split(parsed.Path, "/")[2]
	profile, err := os.ReadFile(filepath.Join(playbackFixtures, "profiles", "jellyfin-web-chrome.json"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	files["the key in the header"], _ = c.file(t, c.asked(t, func(q url.Values) { q.Del(grantParameter) }), app("script", key))
	for name, query := range map[string]string{"no user": "", "the user": "?userId=" + c.device.UserID.String()} {
		status, body := c.call(http.MethodPost, "/Items/"+channel+"/PlaybackInfo"+query, app("script", key),
			map[string]any{"DeviceProfile": json.RawMessage(profile), "IsPlayback": true, "AutoOpenLiveStream": true})
		var info playbackInfoResponse
		if status != http.StatusOK || json.Unmarshal(body, &info) != nil || len(info.MediaSources) != 1 {
			t.Fatalf("PlaybackInfo of the channel with the key for %s: %d %s", name, status, body)
		}
		files["the Path for "+name], _ = c.file(t, info.MediaSources[0].Path, "")
	}
	for name, file := range files {
		if got := mediaStatus(t, file); got != http.StatusOK && got != http.StatusPartialContent {
			t.Errorf("a file of the playlist asked with %s: %d", name, got)
		}
	}
	if err := c.store.RevokeAPIKeyByToken(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	for name, file := range files {
		if got := mediaStatus(t, file); got != http.StatusUnauthorized {
			t.Errorf("a file of the playlist asked with %s, once the key is revoked: %d, want 401", name, got)
		}
	}
}

// A stream asked with an API key is relayed, never redirected to its
// source: a player sent on with the address could pass the key to the
// source's host, as Go's HTTP client does in the Referer. That holds for
// the addresses tools build themselves, with ApiKey or api_key, for the
// Path the key's caller was given, alone or with the key added, and for a
// play session naming the key, even one signed without relay, with the
// key beside it: from the start of the file or further into it.
func TestAPIKeyStreamsAreRelayed(t *testing.T) {
	t.Parallel()
	const file = "\x1a\x45\xdf\xa3 media bytes"
	manifest, host := directPlayAddon(t, file)
	s := newServerReaching(t, 10, "ffprobe-not-installed", func(o source.Opener) source.Opener { return reachedAt{Opener: o, local: host} })
	member := s.user("member", nil)
	if _, err := s.addons.Install(t.Context(), addons.Shared(), manifest, false); err != nil {
		t.Fatal(err)
	}
	s.setting(t, func(settings *accounts.Settings) { settings.SyncAddonSubtitles = false })
	token := s.signIn("member", "tv")
	var views, page QueryResult
	s.get(t, "/UserViews", token, &views)
	s.get(t, "/Items?ParentId="+views.Items[0].Id, token, &page)
	movie := page.Items[0].Id
	s.listed(t, member, movie)
	created, key, err := s.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	var details BaseItemDto
	if status := s.get(t, "/Items/"+movie, key, &details); status != http.StatusOK || details.MediaSources == nil {
		t.Fatalf("details with the key: %d %+v", status, details.MediaSources)
	}
	var path, id string
	for _, listed := range *details.MediaSources {
		if listed.Name == "Redirected" {
			path, id = listed.Path, listed.Id
		}
	}
	if id == "" {
		t.Fatalf("no Redirected source: %+v", *details.MediaSources)
	}
	version, err := accounts.ParseID(mustQuery(t, path, "Tag"))
	if err != nil {
		t.Fatal(err)
	}
	session := url.QueryEscape(s.handler.grant(playback.Grant{Version: version, Key: created.ID}))
	base := s.url + "/Videos/" + movie + "/stream?static=true&mediaSourceId=" + id
	client := &http.Client{Transport: testTransport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for name, address := range map[string]string{
		"the key as ApiKey":                           base + "&ApiKey=" + key,
		"the key as api_key":                          base + "&api_key=" + key,
		"the key's Path":                              path,
		"the key's Path with the key as ApiKey":       path + "&ApiKey=" + key,
		"the key's Path with the key as api_key":      path + "&api_key=" + key,
		"a play session naming the key, with ApiKey":  base + "&playSessionId=" + session + "&ApiKey=" + key,
		"a play session naming the key, with api_key": base + "&playSessionId=" + session + "&api_key=" + key,
	} {
		for _, from := range []string{"bytes=0-", "bytes=4-"} {
			request, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
			request.Header.Set("Range", from)
			response, err := client.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if response.StatusCode != http.StatusPartialContent {
				t.Errorf("%s, %s: %d %q, want 206 relayed", name, from, response.StatusCode, response.Header.Get("Location"))
			}
		}
	}
}
