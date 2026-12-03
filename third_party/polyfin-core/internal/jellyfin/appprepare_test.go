package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
)

// prepareAsked asks, as the app signed in on device with token, to
// prepare item, with query, and answers the status.
func (s testServer) prepareAsked(t *testing.T, device, token, item, query string) int {
	t.Helper()
	status, _ := s.call(http.MethodPost, "/Polyfin/Items/"+item+"/Prepare"+query, app(device, token), nil)
	return status
}

// deviceOf is the user's device whose DeviceId is deviceID.
func (p playbackSetup) deviceOf(t *testing.T, deviceID string) accounts.Device {
	t.Helper()
	devices, err := p.store.Devices(t.Context(), p.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range devices {
		if device.DeviceID == deviceID {
			return device
		}
	}
	t.Fatalf("no device %s", deviceID)
	return accounts.Device{}
}

// earlyFor is the play started early kept for the user's device whose
// DeviceId is deviceID.
func (p playbackSetup) earlyFor(t *testing.T, deviceID string) (earlyPlay, bool) {
	t.Helper()
	owner := earlyOwner{user: p.user.ID, device: p.deviceOf(t, deviceID).ID}
	pr := p.handler.preparations
	pr.mu.Lock()
	defer pr.mu.Unlock()
	play := pr.early[owner]
	if play == nil {
		return earlyPlay{}, false
	}
	return *play, true
}

// withoutDirectPlay is the profile named name, as the tests keep it,
// without the direct play profiles of any of containers.
func (p playbackSetup) withoutDirectPlay(t *testing.T, name string, containers ...string) json.RawMessage {
	t.Helper()
	var profile map[string]any
	if err := json.Unmarshal(p.profile(t, name), &profile); err != nil {
		t.Fatal(err)
	}
	var plays []any
	for _, play := range profile["DirectPlayProfiles"].([]any) {
		container, _ := play.(map[string]any)["Container"].(string)
		if !slices.ContainsFunc(containers, func(c string) bool { return strings.Contains(container, c) }) {
			plays = append(plays, play)
		}
	}
	profile["DirectPlayProfiles"] = plays
	data, _ := json.Marshal(profile)
	return data
}

// An app that plays nothing, as a browser extension, asks for a movie to
// be prepared: with the setting off nothing is; on, a version analyzed
// already answers 204 without anything run, and the movie's first version
// is analyzed, nothing starting for the app's device; asked again within
// preparedFor, nothing more. An item the user does not reach, one Polyfin
// does not prepare, a device that is not the user's and an API key that
// names no user are refused.
func TestAnAppAsksForAMovieToBePrepared(t *testing.T) {
	t.Parallel()
	probe := newFakeProbe(t, true)
	p := playingOn(t, newProbingServer(t, 10, probe.path))
	t.Cleanup(func() { p.settle(t) })
	extension := p.signIn("member", "extension")
	analyzed := func(i int) bool {
		_, ok := p.handler.Playback.Analyzed(t.Context(), p.versions[i].ID)
		return ok
	}

	if status := p.prepareAsked(t, "extension", extension, p.movie, ""); status != http.StatusNoContent {
		t.Fatalf("switched off: %d, want 204", status)
	}
	time.Sleep(200 * time.Millisecond)
	p.settle(t)
	if probe.runs() != 0 || analyzed(0) {
		t.Fatalf("switched off, the movie was prepared: %d runs", probe.runs())
	}

	p.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	// The second version, analyzed already, asks for nothing.
	if status := p.prepareAsked(t, "extension", extension, p.versions[1].ID.String(), ""); status != http.StatusNoContent {
		t.Errorf("a version analyzed: %d, want 204", status)
	}
	if status := p.prepareAsked(t, "extension", extension, p.movie, ""); status != http.StatusAccepted {
		t.Fatalf("prepare: %d, want 202", status)
	}
	eventually(t, "the first version to be analyzed", func() bool { return analyzed(0) })
	p.settle(t)
	time.Sleep(200 * time.Millisecond)
	if probe.runs() != 1 || p.earlyPlays() != 0 {
		t.Errorf("%d analyses, want 1; %d plays started early, want none", probe.runs(), p.earlyPlays())
	}
	if status := p.prepareAsked(t, "extension", extension, p.movie, ""); status != http.StatusNoContent {
		t.Errorf("prepared lately: %d, want 204", status)
	}
	p.settle(t)
	if probe.runs() != 1 {
		t.Errorf("prepared again: %d analyses", probe.runs())
	}

	var views QueryResult
	p.get(t, "/UserViews", extension, &views)
	p.testServer.user("other", nil)
	p.signIn("other", "phone")
	for _, refused := range []struct {
		item, query string
		status      int
	}{
		{accounts.ID{1}.String(), "", http.StatusNotFound},
		{views.Items[0].Id, "", http.StatusBadRequest},
		{"nothing", "", http.StatusBadRequest},
		{p.movie, "?DeviceId=phone-id", http.StatusForbidden},
		{p.movie, "?DeviceId=elsewhere", http.StatusForbidden},
	} {
		if status := p.prepareAsked(t, "extension", extension, refused.item, refused.query); status != refused.status {
			t.Errorf("%s%s: %d, want %d", refused.item, refused.query, status, refused.status)
		}
	}
	if status := p.prepareAsked(t, "extension", "", p.movie, ""); status != http.StatusUnauthorized {
		t.Errorf("without a token: %d, want 401", status)
	}
	_, key, err := p.store.CreateAPIKey(t.Context(), "Script", nil)
	if err != nil {
		t.Fatal(err)
	}
	if status, _ := p.call(http.MethodPost, "/Polyfin/Items/"+p.movie+"/Prepare", `MediaBrowser Token="`+key+`"`, nil); status != http.StatusNotFound {
		t.Errorf("an API key without a user: %d, want 404", status)
	}
}

// An app asking again and again for a title whose addon has not answered
// yet queues one preparation, which lists the title once: the asks
// waiting or running are merged, and no work is left per ask.
//
//nolint:paralleltest // counts the goroutines the whole test binary runs
func TestAnAppAskingAgainQueuesOnePreparation(t *testing.T) {
	probe := newFakeProbe(t, true)
	p := playingOn(t, newProbingServer(t, 10, probe.path))
	t.Cleanup(func() { p.settle(t) })
	held := newListsAddon(t)
	if _, err := p.addons.Install(t.Context(), addons.Shared(), held.url, false); err != nil {
		t.Fatal(err)
	}
	p.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	extension := p.signIn("member", "extension")
	remote, _ := accounts.ParseID(p.remote)
	if status := p.prepareAsked(t, "extension", extension, p.remote, ""); status != http.StatusAccepted {
		t.Fatalf("prepare: %d, want 202", status)
	}
	eventually(t, "the held addon to be asked", func() bool { return held.asked.Load() == 1 })
	time.Sleep(100 * time.Millisecond)
	before := runtime.NumGoroutine()
	for range 200 {
		if status := p.prepareAsked(t, "extension", extension, p.remote, ""); status != http.StatusAccepted {
			t.Fatalf("asked again: %d, want 202", status)
		}
	}
	time.Sleep(300 * time.Millisecond)
	after := runtime.NumGoroutine()
	pr := p.handler.preparations
	pr.mu.Lock()
	preparing := 0
	for key := range pr.running {
		if key.title == remote {
			preparing++
		}
	}
	for _, waiting := range pr.queue {
		if waiting.key.title == remote {
			preparing++
		}
	}
	pr.mu.Unlock()
	if preparing != 1 || after-before > 20 || held.asked.Load() != 1 {
		t.Errorf("after 200 asks: %d preparations of the title, %d goroutines more, the addon asked %d times", preparing, after-before, held.asked.Load())
	}
	held.replies <- []string{"A"}
	eventually(t, "the title to be prepared", func() bool { return pr.preparedLately(p.user.ID, remote) })
}

// A device named while the title's preparation, asked without one, runs
// is not lost: its play starts early once the preparation ends.
func TestADeviceNamedWhileItsTitleIsPreparedGetsItsPlay(t *testing.T) {
	t.Parallel()
	probe := newFakeProbe(t, true)
	p := playingOn(t, newProbingServer(t, 10, probe.path))
	t.Cleanup(func() { p.settle(t) })
	held := newListsAddon(t)
	if _, err := p.addons.Install(t.Context(), addons.Shared(), held.url, false); err != nil {
		t.Fatal(err)
	}
	p.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	extension := p.signIn("member", "extension")
	if status := p.prepareAsked(t, "extension", extension, p.remote, ""); status != http.StatusAccepted {
		t.Fatalf("prepare: %d, want 202", status)
	}
	eventually(t, "the held addon to be asked", func() bool { return held.asked.Load() == 1 })
	if status := p.prepareAsked(t, "extension", extension, p.remote, "?DeviceId=tv-id"); status != http.StatusAccepted {
		t.Fatalf("prepare for the TV while it runs: %d, want 202", status)
	}
	held.replies <- []string{"A"}
	eventually(t, "the TV's play started early", func() bool { play, ok := p.earlyFor(t, "tv-id"); return ok && play.title.String() == p.remote })
}

// With DeviceId, the play of a title analyzed already is started early for
// that device of the user, as if it had opened the title, not for the app
// asking, which is answered 204; without, for no device.
func TestAnAppPreparesAPlayForAnotherDevice(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	p.setting(t, func(settings *accounts.Settings) { settings.PrepareAhead = true })
	extension := p.signIn("member", "extension")

	if status := p.prepareAsked(t, "extension", extension, p.movie, ""); status != http.StatusNoContent {
		t.Fatalf("prepare an analyzed movie: %d, want 204", status)
	}
	time.Sleep(200 * time.Millisecond)
	if p.earlyPlays() != 0 {
		t.Fatal("a play started early without a device named")
	}

	if status := p.prepareAsked(t, "extension", extension, p.movie, "?DeviceId=tv-id"); status != http.StatusNoContent {
		t.Fatalf("prepare for the TV: %d, want 204", status)
	}
	eventually(t, "a play started early", func() bool { return p.earlyPlays() == 1 })
	if play, ok := p.earlyFor(t, "tv-id"); !ok || play.title.String() != p.movie {
		t.Errorf("started early for the TV: %v, title %s; want the movie %s", ok, play.title, p.movie)
	}
}

// The TV told its profile: the play started early for it by another app
// is decided as its own PlaybackInfo decides it, which goes on from it.
func TestTheDevicesPlaybackInfoGoesOnFromThePlayAnAppPrepared(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	p.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	profile := p.noMatroska(t)
	p.call(http.MethodPost, "/Items/"+p.remote+"/PlaybackInfo", app("tv", p.token),
		map[string]any{"UserId": p.user.ID.String(), "MaxStreamingBitrate": 120_000_000, "DeviceProfile": profile})
	extension := p.signIn("member", "extension")
	if status := p.prepareAsked(t, "extension", extension, p.movie, "?DeviceId=tv-id"); status != http.StatusNoContent {
		t.Fatalf("prepare: %d, want 204", status)
	}
	started := p.startedEarly(t)
	if answer := p.playInfo(t, profile, nil); answer.PlaySessionId != started.session {
		t.Errorf("the TV's PlaybackInfo did not go on from the play started early: %s, want %s", answer.PlaySessionId, started.session)
	}
}

// The play started early for a device named is decided under the app the
// device signed in as: Infuse, which plays the file as it is, gets no
// encoding (see playsFiles), as from its own details.
func TestAnInfuseDeviceNamedGetsNoEncodingAhead(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	p.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	header := infuseHeader("Infuse-Direct", p.signInAs(t, "member", infuseHeader("Infuse-Direct", "")))
	p.infuseAsk(t, "Authorization", header, p.remote, p.remote, 200_000_000)
	extension := p.signIn("member", "extension")
	if status := p.prepareAsked(t, "extension", extension, p.movie, "?DeviceId=infuse-iphone"); status != http.StatusNoContent {
		t.Fatalf("prepare: %d, want 204", status)
	}
	eventually(t, "a play kept for Infuse", func() bool { _, ok := p.earlyFor(t, "infuse-iphone"); return ok })
	time.Sleep(time.Second)
	if play, _ := p.earlyFor(t, "infuse-iphone"); play.session != "" {
		t.Errorf("an encoding was reserved ahead for Infuse: %s", play.session)
	}
}

// The play started early for a device named is decided with the header
// the device sends: the Jellyfin app for Android 2.5's integrated player,
// which fetches its stream with its play session alone, is granted a
// relayed play, as its own PlaybackInfo is (see integratedPlayer).
func TestAPlayPreparedForADeviceTakesItsAppsHeader(t *testing.T) {
	t.Parallel()
	p := playing(t)
	p.remuxable(t)
	p.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	token := p.signInAs(t, "member", androidHeaderOf(androidAppBefore27, "2.5.0", ""))
	profile := p.withoutDirectPlay(t, "jellyfin-android-integrated", "mkv", "webm")
	if status, body := p.call(http.MethodPost, "/Items/"+p.remote+"/PlaybackInfo", androidHeaderOf(androidAppBefore27, "2.5.0", token),
		map[string]any{"UserId": p.user.ID.String(), "MaxStreamingBitrate": 120_000_000, "DeviceProfile": profile}); status != http.StatusOK {
		t.Fatalf("PlaybackInfo: %d %s", status, body)
	}
	extension := p.signIn("member", "extension")
	if status := p.prepareAsked(t, "extension", extension, p.movie, "?DeviceId=android-838"); status != http.StatusNoContent {
		t.Fatalf("prepare: %d, want 204", status)
	}
	var play earlyPlay
	eventually(t, "a play reserved for the app", func() bool { play, _ = p.earlyFor(t, "android-838"); return play.session != "" })
	if !play.grant.Relay {
		t.Errorf("the play started early for the app is not relayed: %+v", play.grant)
	}
}

// A device named is taken to reach Polyfin as its last PlaybackInfo did,
// which tells whether an https source is relayed to it (see mustRelay):
// a player that refuses redirects from http to https, over http, though
// the app asking comes over https. A device that told none since the
// server started is marked unknown.
func TestADeviceNamedKeepsItsOwnConnection(t *testing.T) {
	t.Parallel()
	p := playing(t)
	body := strings.NewReader(`{"UserId":"` + p.user.ID.String() + `","DeviceProfile":` + string(p.profile(t, "minimal")) + `}`)
	request, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, p.url+"/Items/"+p.remote+"/PlaybackInfo", body)
	request.Header.Set("Authorization", app("tv", p.token))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "Dalvik/2.1.0 (Linux; U; Android 14)")
	response, err := testClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	p.signIn("member", "extension")

	asked := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://polyfin.example/Polyfin/Items/"+p.movie+"/Prepare", nil)
	asked.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_7) Chrome/142.0")
	source := library.Version{URL: "https://files.example/movie.mkv"}
	if mustRelay(asked, source) {
		t.Fatal("the app asking would be relayed")
	}
	tv := p.handler.asDevice(asked, p.user, p.deviceOf(t, "tv-id"))
	if !mustRelay(tv, source) || connectionUnknown(tv.Context()) {
		t.Errorf("the TV's play: relayed %v, connection unknown %v; want relayed, known", mustRelay(tv, source), connectionUnknown(tv.Context()))
	}
	if other := p.handler.asDevice(asked, p.user, p.deviceOf(t, "extension-id")); !connectionUnknown(other.Context()) {
		t.Error("a device that told nothing is taken to reach Polyfin as the app asking")
	}
}

// A series is prepared as its Next Up episode: the one after the episode
// played.
func TestAnAppAsksForASeriesToBePrepared(t *testing.T) {
	t.Parallel()
	probe := newFakeProbe(t, true)
	tr := trackingOn(t, newProbingServer(t, 10, probe.path))
	t.Cleanup(func() { tr.settle(t) })
	if _, err := tr.addons.Install(t.Context(), addons.Shared(), episodeStreams(t), false); err != nil {
		t.Fatal(err)
	}
	member, err := tr.store.Authenticate(t.Context(), "member", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	tr.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	tr.mark(t, http.MethodPost, "/UserPlayedItems/"+tr.episodes[0])
	listed := func(episode string) int {
		id, _ := accounts.ParseID(episode)
		versions, _ := tr.library.CachedVersions(t.Context(), member, id)
		return len(versions)
	}
	next, _ := accounts.ParseID(tr.episodes[1])

	if status := tr.prepareAsked(t, "tv", tr.token, tr.series, ""); status != http.StatusAccepted {
		t.Fatalf("prepare the series: %d, want 202", status)
	}
	eventually(t, "the Next Up episode to be prepared", func() bool { return tr.handler.preparations.preparedLately(member.ID, next) })
	tr.settle(t)
	if listed(tr.episodes[0]) != 0 || listed(tr.episodes[2]) != 0 || probe.runs() != 1 {
		t.Errorf("other episodes listed: %d %d; %d analyses, want 1", listed(tr.episodes[0]), listed(tr.episodes[2]), probe.runs())
	}
	if status := tr.prepareAsked(t, "tv", tr.token, tr.series, ""); status != http.StatusNoContent {
		t.Errorf("the series prepared lately: %d, want 204", status)
	}
}

// A season is prepared as the series' Next Up episode when it is one of
// its own, else as its first aired episode; a series with no Next Up, all
// its episodes played, as its first aired episode.
func TestAnAppAsksForASeasonToBePrepared(t *testing.T) {
	t.Parallel()
	probe := newFakeProbe(t, true)
	tr := trackingOn(t, newProbingServer(t, 10, probe.path))
	t.Cleanup(func() { tr.settle(t) })
	if _, err := tr.addons.Install(t.Context(), addons.Shared(), episodeStreams(t), false); err != nil {
		t.Fatal(err)
	}
	member, err := tr.store.Authenticate(t.Context(), "member", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.seasons) != 2 || len(tr.episodes) != 3 {
		t.Fatalf("seasons %v, episodes %v: want S1E1, S1E2 and S2E1", tr.seasons, tr.episodes)
	}
	tr.setting(t, func(s *accounts.Settings) { s.PrepareAhead = true })
	prepared := func(episode string) bool {
		id, _ := accounts.ParseID(episode)
		return tr.handler.preparations.preparedLately(member.ID, id)
	}
	prepares := func(item, episode, what string) {
		t.Helper()
		if status := tr.prepareAsked(t, "tv", tr.token, item, ""); status != http.StatusAccepted {
			t.Fatalf("prepare %s: %d, want 202", what, status)
		}
		eventually(t, what, func() bool { return prepared(episode) })
		tr.settle(t)
	}

	// Next Up is S1E2, out of the second season.
	tr.mark(t, http.MethodPost, "/UserPlayedItems/"+tr.episodes[0])
	prepares(tr.seasons[1], tr.episodes[2], "the second season as its first episode")
	if prepared(tr.episodes[1]) {
		t.Error("the second season prepared the series' Next Up of the first")
	}
	prepares(tr.seasons[0], tr.episodes[1], "the first season as the series' Next Up")

	// Every episode played: no Next Up.
	tr.mark(t, http.MethodPost, "/UserPlayedItems/"+tr.episodes[1])
	tr.mark(t, http.MethodPost, "/UserPlayedItems/"+tr.episodes[2])
	prepares(tr.series, tr.episodes[0], "the series without Next Up as its first episode")
}
