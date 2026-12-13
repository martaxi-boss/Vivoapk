package jellyfin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/playback"
)

// A member who reports playing with another member's PlaySessionId
// changes only what their own device plays: the other member's session
// goes on with its own title.
func TestAnotherMembersPlaySessionLeavesTheirSessionAsItWas(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.testServer.user("other", nil)
	otherToken := p.signIn("other", "phone")
	p.testServer.user("admin", func(c *accounts.UserChanges) { c.IsAdministrator = new(true) })
	adminToken := p.signIn("admin", "dashboard")
	session := ownershipPlaybackInfo(t, p, p.token, p.movie, p.profile(t, "jellyfin-web-chrome"), nil).PlaySessionId
	if session == "" {
		t.Fatal("no play session")
	}
	report := func(token, path, item string) {
		t.Helper()
		if status, body := p.call(http.MethodPost, path, app("tv", token), map[string]any{"ItemId": item, "PlaySessionId": session}); status != http.StatusNoContent {
			t.Fatalf("%s: %d %s", path, status, body)
		}
	}
	report(p.token, "/Sessions/Playing", p.movie)
	report(otherToken, "/Sessions/Playing", p.remote)
	report(otherToken, "/Sessions/Playing/Progress", p.remote)
	var sessions []SessionInfo
	if status := p.get(t, "/Sessions", adminToken, &sessions); status != http.StatusOK {
		t.Fatalf("sessions: %d", status)
	}
	playing := map[string]string{}
	for _, s := range sessions {
		if s.NowPlayingItem != nil {
			playing[s.UserName] = s.NowPlayingItem.Id
		}
	}
	if playing["member"] != p.movie || playing["other"] != p.remote {
		t.Errorf("what each member plays: %v, want the member on %s and the other on %s", playing, p.movie, p.remote)
	}
}

// Stopping a play session, by its stop report or by DELETE
// /Videos/ActiveEncodings, or a start naming it followed by another
// title, stops its conversion for the user it was given to only: another
// member naming it leaves it running.
func TestAnotherMembersPlaySessionIsNotStopped(t *testing.T) {
	t.Parallel()
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set: the conversion runs FFmpeg")
	}
	p := playing(t)
	p.remuxable(t)
	p.testServer.user("other", nil)
	otherToken := p.signIn("other", "phone")
	answer := ownershipPlaybackInfo(t, p, p.token, p.movie, p.profile(t, "jellyfin-web-chrome"), map[string]any{"MediaSourceId": p.movie, "EnableDirectPlay": false})
	if len(answer.MediaSources) != 1 || answer.MediaSources[0].TranscodingUrl == "" {
		t.Fatalf("PlaybackInfo: %+v", answer)
	}
	target := p.url + answer.MediaSources[0].TranscodingUrl
	base, query, _ := strings.Cut(target, "master.m3u8?")
	if status, _, _ := fetchText(t, base+"hls1/main/0.mp4?"+query); status != http.StatusOK {
		t.Fatalf("the first segment: %d", status)
	}
	running := func() bool {
		return slices.ContainsFunc(p.handler.Playback.Encodings(), func(r hls.Running) bool { return r.Key.Session == answer.PlaySessionId })
	}
	if !running() {
		t.Fatal("the conversion does not run")
	}
	session := url.QueryEscape(answer.PlaySessionId)
	stop := map[string]struct {
		method, path string
		body         any
	}{
		"the stop report":                {http.MethodPost, "/Sessions/Playing/Stopped", map[string]any{"ItemId": p.movie, "PlaySessionId": answer.PlaySessionId}},
		"the older stop report":          {http.MethodDelete, "/PlayingItems/" + p.movie + "?playSessionId=" + session, nil},
		"DELETE /Videos/ActiveEncodings": {http.MethodDelete, "/Videos/ActiveEncodings?deviceId=phone-id&playSessionId=" + session, nil},
	}
	for name, s := range stop {
		if status, body := p.call(s.method, s.path, app("phone", otherToken), s.body); status != http.StatusNoContent {
			t.Errorf("%s by another member: %d %s", name, status, body)
		}
		if !running() {
			t.Fatalf("%s by another member stopped the conversion", name)
		}
	}
	// A start naming the play session, then one of another title, as a
	// device leaving a title it did not stop.
	for _, body := range []map[string]any{{"ItemId": p.movie, "PlaySessionId": answer.PlaySessionId}, {"ItemId": p.remote}} {
		if status, data := p.call(http.MethodPost, "/Sessions/Playing", app("phone", otherToken), body); status != http.StatusNoContent {
			t.Fatalf("a start by another member: %d %s", status, data)
		}
	}
	if !running() {
		t.Fatal("another member's start naming the play session, then one of another title, stopped the conversion")
	}
	if status, _ := p.call(http.MethodDelete, "/Videos/ActiveEncodings?deviceId=tv-id&playSessionId="+session, app("tv", p.token), nil); status != http.StatusNoContent {
		t.Fatalf("DELETE by its member: %d", status)
	}
	if running() {
		t.Error("the conversion runs on once its member stopped it")
	}
}

// An API key's caller stops the play session it was given for a user, as
// an app stops its own.
func TestAnAPIKeyStopsThePlaySessionItWasGiven(t *testing.T) {
	t.Parallel()
	if os.Getenv("POLYFIN_TEST_FFMPEG") == "" {
		t.Skip("POLYFIN_TEST_FFMPEG is not set: the conversion runs FFmpeg")
	}
	p := playing(t)
	p.remuxable(t)
	_, key, err := p.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	answer := ownershipPlaybackInfoPath(t,p,key,p.movie+"?userId="+p.user.ID.String(),p.profile(t,"jellyfin-web-chrome"),map[string]any{"EnableDirectPlay":false})
	if answer.MediaSources[0].TranscodingUrl == "" {
		t.Fatalf("PlaybackInfo: %+v", answer)
	}
	base, query, _ := strings.Cut(p.url+answer.MediaSources[0].TranscodingUrl, "master.m3u8?")
	if status, _, _ := fetchText(t, base+"hls1/main/0.mp4?"+query); status != http.StatusOK {
		t.Fatalf("the first segment: %d", status)
	}
	running := func() bool {
		return slices.ContainsFunc(p.handler.Playback.Encodings(), func(r hls.Running) bool { return r.Key.Session == answer.PlaySessionId })
	}
	if !running() {
		t.Fatal("the conversion does not run")
	}
	if status, _ := p.call(http.MethodDelete, "/Videos/ActiveEncodings?playSessionId="+url.QueryEscape(answer.PlaySessionId), app("script", key), nil); status != http.StatusNoContent {
		t.Fatalf("DELETE by the key: %d", status)
	}
	if running() {
		t.Error("the conversion runs on once the key that was given it stopped it")
	}
}

// Who may stop or keep alive a play session: its own user, the API key it
// was given to, and for a track's conversion asked with no play session,
// keyed by its user, that user alone. One Polyfin did not sign otherwise
// is the caller's own.
func TestWhoOwnsAPlaySession(t *testing.T) {
	t.Parallel()
	p := playing(t)
	other := p.testServer.user("other", nil)
	created, token, err := p.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	key, err := p.store.APIKeyByToken(t.Context(), token)
	if err != nil || key.ID != created.ID {
		t.Fatalf("the key: %+v %v", key, err)
	}
	member, stranger, script := caller{User: p.user}, caller{User: other}, caller{User: keyUser, APIKey: &key}
	version := p.versions[0].ID
	ofMember := p.handler.grant(playback.Grant{Version: version, User: p.user.ID})
	track := p.user.ID.String() + "|" + version.String()
	for _, c := range []struct {
		name, session string
		caller        caller
		owns          bool
	}{
		{"the member's, by the member", ofMember, member, true},
		{"the member's, by another member", ofMember, stranger, false},
		{"the member's, by a key", ofMember, script, false},
		{"a key's for the member, by the key", p.handler.grant(playback.Grant{Version: version, User: p.user.ID, Key: key.ID}), script, true},
		{"a key's for the server, by the key", p.handler.grant(playback.Grant{Version: version, Key: key.ID}), script, true},
		{"a track's, by its user", track, member, true},
		{"a track's, by another member", track, stranger, false},
		{"one made up, by anyone", "a-download-id", stranger, true},
	} {
		if got := p.handler.ownsPlaySession(context.WithValue(t.Context(), callerKey{}, c.caller), c.session); got != c.owns {
			t.Errorf("%s: %v, want %v", c.name, got, c.owns)
		}
	}
}

// Backport fixture: use the same PlaybackInfo route and profile as the
// existing server tests. Native APIs, no external services or users.
func ownershipPlaybackInfo(t *testing.T,p playbackSetup,token,item string,profile json.RawMessage,extra map[string]any) playbackInfoResponse {
	t.Helper()
	return ownershipPlaybackInfoPath(t,p,token,item,profile,extra)
}
func ownershipPlaybackInfoPath(t *testing.T,p playbackSetup,token,item string,profile json.RawMessage,extra map[string]any) playbackInfoResponse {
	t.Helper()
	body:=map[string]any{"DeviceProfile":profile,"IsPlayback":true}
	for k,v:=range extra {body[k]=v}
	path,query,has:=strings.Cut(item,"?")
	target:="/Items/"+path+"/PlaybackInfo"
	if has{target+="?"+query}
	status,data:=p.call(http.MethodPost,target,app("tv",token),body)
	var answer playbackInfoResponse
	if status!=http.StatusOK||json.Unmarshal(data,&answer)!=nil||len(answer.MediaSources)==0 {t.Fatalf("native PlaybackInfo: HTTP %d",status)}
	return answer
}

// Same user, different sealed devices: a device can select a different
// subscription source, so its native signed grants cannot be controlled
// by another device. Ordinary Polyfin ownership tests remain unchanged.
func TestVivoAPKSealedPlaySessionOwnership(t *testing.T) {
	p:=playing(t)
	p.handler.SubscriptionUser=func(u accounts.User)bool{return true}
	one,two:=accounts.ID{1},accounts.ID{2}
	other:=accounts.ID{3}
	c:=caller{User:p.user,Device:accounts.Device{ID:one}}
	own:=p.handler.grant(playback.Grant{User:p.user.ID,Device:one,Version:p.versions[0].ID})
	otherDevice:=p.handler.grant(playback.Grant{User:p.user.ID,Device:two,Version:p.versions[0].ID})
	otherUser:=p.handler.grant(playback.Grant{User:other,Device:one,Version:p.versions[0].ID})
	ctx:=context.WithValue(t.Context(),callerKey{},c)
	for _,tc:=range []struct{name,session string;want bool}{
		{"own sealed session",own,true},
		{"other bound device",otherDevice,false},
		{"other account",otherUser,false},
		{"another user's track",other.String()+"|"+p.versions[0].ID.String(),false},
		{"own native track",p.user.ID.String()+"|"+p.versions[0].ID.String(),true},
	} {
		if got:=p.handler.ownsPlaySession(ctx,tc.session);got!=tc.want{t.Errorf("%s: got %t want %t",tc.name,got,tc.want)}
	}
}
