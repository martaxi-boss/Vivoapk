package admin

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// newProvider serves an M3U playlist, and an Xtream Codes account (user /
// secret-pw) with its XMLTV guide, all naming one channel.
func newProvider(t *testing.T) string {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		switch r.URL.Path {
		case "/get.php":
			_, _ = fmt.Fprintf(w, "#EXTM3U\n#EXTINF:-1 tvg-id=\"zeb.zz\" group-title=\"News\",Zeb One\n%s/live/1.ts\n"+
				"#EXTINF:-1 group-title=\"Kids\",Orbe Junior\n%s/live/2.ts\n", server.URL, server.URL)
		case "/player_api.php":
			if query.Get("username") != "user" || query.Get("password") != "secret-pw" {
				_, _ = io.WriteString(w, `{"user_info": {"auth": 0}}`)
				return
			}
			switch query.Get("action") {
			case "":
				_, _ = io.WriteString(w, `{"user_info": {"auth": 1, "allowed_output_formats": ["m3u8"]}}`)
			case "get_live_categories":
				_, _ = io.WriteString(w, `[{"category_id": "1", "category_name": "News"}]`)
			case "get_live_streams":
				_, _ = io.WriteString(w, `[{"num": 1, "name": "Zeb One", "stream_id": 7, "epg_channel_id": "zeb.zz", "category_id": "1"}]`)
			case "get_vod_categories":
				_, _ = io.WriteString(w, `[{"category_id": "5", "category_name": "Action"}, {"category_id": "6", "category_name": "Kids"}]`)
			case "get_vod_streams":
				_, _ = io.WriteString(w, `[{"name": "EN - Orb Quest (2019)", "stream_id": 31, "category_id": "5", "container_extension": "mkv"},
					{"name": "Lumo Cartoon", "stream_id": 32, "category_id": "6", "container_extension": "mp4"}]`)
			case "get_series_categories":
				_, _ = io.WriteString(w, `[{"category_id": "8", "category_name": "Drama"}]`)
			case "get_series":
				_, _ = io.WriteString(w, `[{"name": "Quill Days", "series_id": 9, "category_id": "8"}]`)
			}
		case "/xmltv.php":
			now := time.Now().UTC()
			_, _ = fmt.Fprintf(w, `<tv><channel id="zeb.zz"><display-name>Elsewhere</display-name></channel>
				<programme channel="zeb.zz" start="%s" stop="%s"><title>News</title></programme></tv>`,
				now.Add(-time.Hour).Format("20060102150405 -0700"), now.Add(time.Hour).Format("20060102150405 -0700"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func (b browser) libraries(scope string) []map[string]any {
	b.api.t.Helper()
	response, err := b.client.Get(b.api.url + "/admin/api/scopes/" + scope + "/libraries")
	if err != nil {
		b.api.t.Fatal(err)
	}
	defer response.Body.Close()
	var libraries []map[string]any
	_ = json.NewDecoder(response.Body).Decode(&libraries)
	return libraries
}

// IPTV sources are added beside addons and listed among them, their
// credentials never shown; their groups are chosen and their list
// refreshed from the same rows.
func TestIPTVSources(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	provider := newProvider(t)
	administrator := api.signedIn("administrator", true)

	status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/iptv", map[string]any{"name": "Playlist", "kind": "m3u",
		"url": provider + "/get.php?username=user&password=secret-pw"})
	if status != http.StatusCreated {
		t.Fatalf("adding a playlist: %d %v", status, body)
	}
	encoded, _ := json.Marshal(body)
	if strings.Contains(string(encoded), "secret-pw") || strings.Contains(string(encoded), "username") {
		t.Errorf("credentials shown: %s", encoded)
	}
	source, _ := body["source"].(map[string]any)
	options, _ := source["options"].(map[string]any)
	if body["kind"] != "m3u" || body["manifestUrl"] != provider+"/…" || source == nil || source["address"] != provider+"/…" || source["addressWhole"] != false ||
		source["channels"] != 2.0 || source["error"] != "" || source["nextAt"] == nil || options["categories"] != "original" || options["newChannels"] != true {
		t.Errorf("source: %v", body)
	}
	id := body["id"].(string)

	// Groups from v0.8 are refused: categories replaced them.
	if status, body, _ := administrator.call(http.MethodPatch, "/scopes/shared/iptv/"+id, map[string]any{"groups": []string{"Kids"}}); status != http.StatusBadRequest ||
		body["error"] != "invalid_request" {
		t.Errorf("choosing groups: %d %v", status, body)
	}
	if status, body, _ := administrator.call(http.MethodPatch, "/scopes/shared/iptv/"+id, map[string]any{"options": map[string]any{"excluded": []string{"g:News"}}}); status != http.StatusOK ||
		fmt.Sprint(body["source"].(map[string]any)["lineup"].(map[string]any)["shownChannels"]) != "1" ||
		fmt.Sprint(body["source"].(map[string]any)["options"].(map[string]any)["excluded"]) != "[g:News]" {
		t.Errorf("excluding a group: %d %v", status, body)
	}
	if status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/addons/"+id+"/refresh", nil); status != http.StatusOK ||
		body["source"].(map[string]any)["channels"] != 2.0 {
		t.Errorf("refreshing the list: %d %v", status, body)
	}
	// It is not a Stremio addon: it has no manifest to replace.
	if status, body, _ := administrator.call(http.MethodPatch, "/scopes/shared/addons/"+id, map[string]any{"manifestUrl": provider + "/manifest.json"}); status != http.StatusBadRequest {
		t.Errorf("replacing its manifest: %d %v", status, body)
	}
	response, err := administrator.client.Get(api.url + "/admin/api/scopes/shared/addons")
	if err != nil {
		t.Fatal(err)
	}
	listed, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if !strings.Contains(string(listed), `"kind":"m3u"`) || !strings.Contains(string(listed), `"channels":2`) || strings.Contains(string(listed), "secret-pw") {
		t.Errorf("listed among the addons: %s", listed)
	}

	// An Xtream account, with the provider's own guide, fetched at once.
	status, body, _ = administrator.call(http.MethodPost, "/scopes/shared/iptv", map[string]any{"name": "Account", "kind": "xtream",
		"server": provider, "username": "user", "password": "secret-pw", "providerGuide": true})
	if status != http.StatusCreated || body["kind"] != "xtream" {
		t.Fatalf("adding an account: %d %v", status, body)
	}
	var guide map[string]any
	for _, l := range administrator.libraries("shared") {
		if l["addonId"] == body["id"] {
			guide, _ = l["guide"].(map[string]any)
		}
	}
	if guide == nil || guide["url"] != provider+"/…" || guide["matched"] != 1.0 || guide["nextAt"] == nil {
		t.Errorf("the provider's guide: %v", guide)
	}
	for _, tc := range []struct {
		body map[string]any
		code string
	}{
		{map[string]any{"name": "Wrong", "kind": "xtream", "server": provider, "username": "user", "password": "nope"}, "iptv_login_refused"},
		{map[string]any{"name": "Page", "kind": "m3u", "url": provider + "/xmltv.php"}, "invalid_channel_list"},
		{map[string]any{"name": "Bad", "kind": "m3u", "url": "ftp://lists.example/list.m3u"}, "invalid_source_address"},
		{map[string]any{"name": "Kind", "kind": "other", "url": provider + "/get.php"}, "invalid_source_address"},
		{map[string]any{"name": "", "kind": "m3u", "url": provider + "/get.php?x"}, "invalid_source_name"},
		{map[string]any{"name": "Again", "kind": "m3u", "url": provider + "/get.php?username=user&password=secret-pw"}, "addon_exists"},
	} {
		if status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/iptv", tc.body); body["error"] != tc.code {
			t.Errorf("%v: %d %v", tc.body, status, body)
		}
	}
}

// An IPTV source's user agent, set on adding it or later, is the one its
// list is downloaded with, previews included, and shows with the source.
func TestIPTVSourcesTakeAUserAgent(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	administrator := api.signedIn("administrator", true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "Panel/1" {
			http.Error(w, "unknown player", http.StatusForbidden)
			return
		}
		_, _ = io.WriteString(w, "#EXTM3U\n#EXTINF:-1 group-title=\"News\",Zeb One\nhttps://live.example/1.ts\n")
	}))
	t.Cleanup(server.Close)
	account := map[string]any{"name": "Panel", "kind": "m3u", "url": server.URL + "/get.php"}
	if status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/iptv", account); status == http.StatusCreated {
		t.Fatalf("a list its provider refuses Polyfin: %v", body)
	}
	account["userAgent"] = "Panel/1"
	preview := maps.Clone(account)
	preview["by"] = "group"
	if status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/iptv/preview", preview); status != http.StatusOK || body["total"] != 1.0 {
		t.Errorf("preview with the user agent: %d %v", status, body)
	}
	status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/iptv", account)
	source, _ := body["source"].(map[string]any)
	if status != http.StatusCreated || source["userAgent"] != "Panel/1" || source["channels"] != 1.0 {
		t.Fatalf("added with the user agent: %d %v", status, body)
	}
	id := body["id"].(string)
	if status, body, _ := administrator.call(http.MethodPatch, "/scopes/shared/iptv/"+id, map[string]any{"userAgent": "Bell\u0007"}); status != http.StatusBadRequest ||
		body["error"] != "invalid_user_agent" {
		t.Errorf("a user agent with a control character: %d %v", status, body)
	}
	status, body, _ = administrator.call(http.MethodPatch, "/scopes/shared/iptv/"+id, map[string]any{"name": "Renamed"})
	if source, _ := body["source"].(map[string]any); status != http.StatusOK || source["userAgent"] != "Panel/1" {
		t.Errorf("renamed, the user agent kept: %d %v", status, body)
	}
}

// An Xtream account's edit keeps what it leaves empty, the server, the
// username or the password, each, as the edit form's hints say. A new
// password alone, as a provider changes an account's, is saved with the
// server and the username kept, and the provider is asked with all three.
// Nothing of the account but its server's host is in an answer.
// A server typed that is no web address, and an address alone, which is a
// playlist's, are refused, and change nothing.
func TestAnXtreamAccountKeepsWhatAnEditLeavesEmpty(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	administrator := api.signedIn("administrator", true)
	// The provider takes the usernames user-one and user-two with the
	// password it accepts now, and remembers the last login it was asked,
	// by which of its two addresses.
	var mu sync.Mutex
	accepted := "old-pw"
	var last [3]string // the address asked, its username and its password
	provider := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		mu.Lock()
		known := (query.Get("username") == "user-one" || query.Get("username") == "user-two") && query.Get("password") == accepted
		if r.URL.Path == "/player_api.php" && query.Get("action") == "" {
			last = [3]string{"http://" + r.Host, query.Get("username"), query.Get("password")}
		}
		mu.Unlock()
		switch {
		case r.URL.Path != "/player_api.php":
			http.NotFound(w, r)
		case !known:
			_, _ = io.WriteString(w, `{"user_info": {"auth": 0}}`)
		case query.Get("action") == "":
			_, _ = io.WriteString(w, `{"user_info": {"auth": 1}}`)
		case query.Get("action") == "get_live_categories":
			_, _ = io.WriteString(w, `[{"category_id": "1", "category_name": "News"}]`)
		case query.Get("action") == "get_live_streams":
			_, _ = io.WriteString(w, `[{"num": 1, "name": "Zeb One", "stream_id": 7, "category_id": "1"}]`)
		default:
			_, _ = io.WriteString(w, `[]`)
		}
	})
	first, second := httptest.NewServer(provider), httptest.NewServer(provider)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	lastLogin := func() [3]string {
		mu.Lock()
		defer mu.Unlock()
		return last
	}

	status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/iptv", map[string]any{"name": "Account", "kind": "xtream",
		"server": first.URL, "username": "user-one", "password": "old-pw"})
	if status != http.StatusCreated {
		t.Fatalf("adding the account: %d %v", status, body)
	}
	id := body["id"].(string)
	mu.Lock()
	accepted = "new-pw"
	mu.Unlock()

	for _, tc := range []struct {
		name   string
		change map[string]any
		want   [3]string
	}{
		{"a new password alone", map[string]any{"password": "new-pw"}, [3]string{first.URL, "user-one", "new-pw"}},
		{"a new password with the server and the username empty", map[string]any{"server": "", "username": "", "password": "new-pw"},
			[3]string{first.URL, "user-one", "new-pw"}},
		{"a new username alone", map[string]any{"username": "user-two"}, [3]string{first.URL, "user-two", "new-pw"}},
		{"a new server alone", map[string]any{"server": second.URL}, [3]string{second.URL, "user-two", "new-pw"}},
	} {
		tc.change["name"] = "Account"
		status, body, _ := administrator.call(http.MethodPatch, "/scopes/shared/iptv/"+id, tc.change)
		encoded, _ := json.Marshal(body)
		source, _ := body["source"].(map[string]any)
		if status != http.StatusOK || lastLogin() != tc.want || body["manifestUrl"] != tc.want[0]+"/…" || source == nil || source["addressWhole"] != false ||
			strings.Contains(string(encoded), "-pw") || strings.Contains(string(encoded), "user-") {
			t.Errorf("%s: %d %s, provider asked %v", tc.name, status, encoded, lastLogin())
		}
	}
	for name, change := range map[string]map[string]any{
		"an ftp server alone": {"server": "ftp://" + strings.TrimPrefix(second.URL, "http://")},
		"an address alone":    {"url": second.URL + "/get.php"},
	} {
		change["name"] = "Account"
		if status, body, _ := administrator.call(http.MethodPatch, "/scopes/shared/iptv/"+id, change); status != http.StatusBadRequest || body["error"] != "invalid_source_address" {
			t.Errorf("%s: %d %v", name, status, body)
		}
	}
	// The stored account is the one changed: a refresh asks with it.
	if status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/addons/"+id+"/refresh", nil); status != http.StatusOK ||
		lastLogin() != [3]string{second.URL, "user-two", "new-pw"} {
		t.Errorf("refreshed: %d %v, provider asked %v", status, body, lastLogin())
	}
}

// A user's own sources follow the rules of their own addons: only an
// administrator's reach the local network, and none are added while the
// server turns users' own addons off.
func TestPersonalIPTVSources(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	provider := newProvider(t)
	member := api.signedIn("member", false)
	administrator := api.signedIn("administrator", true)
	playlist := map[string]any{"name": "Mine", "kind": "m3u", "url": provider + "/get.php"}
	if status, body, _ := member.call(http.MethodPost, "/scopes/me/iptv", playlist); status != http.StatusForbidden || body["error"] != "private_network" {
		t.Errorf("a member's local source: %d %v", status, body)
	}
	if status, body, _ := member.call(http.MethodPost, "/scopes/shared/iptv", playlist); status != http.StatusForbidden || body["error"] != "forbidden" {
		t.Errorf("a member adding a server source: %d %v", status, body)
	}
	status, body, _ := administrator.call(http.MethodPost, "/scopes/me/iptv", playlist)
	if status != http.StatusCreated {
		t.Fatalf("an administrator's own local source: %d %v", status, body)
	}
	id := body["id"].(string)
	settings := maps.Clone(map[string]any{"serverName": "Polyfin", "quickConnectEnabled": true, "language": "en", "personalAddons": false})
	if status, body, _ := administrator.call(http.MethodPut, "/settings", settings); status != http.StatusOK {
		t.Fatalf("turning users' own addons off: %d %v", status, body)
	}
	if status, body, _ := member.call(http.MethodPost, "/scopes/me/iptv", map[string]any{"name": "Other", "kind": "m3u", "url": "https://tv.example/list.m3u"}); status != http.StatusForbidden || body["error"] != "personal_addons_disabled" {
		t.Errorf("adding while own addons are off: %d %v", status, body)
	}
	if status, _, _ := member.call(http.MethodPatch, "/scopes/me/iptv/"+id, map[string]any{"groups": nil}); status != http.StatusForbidden && status != http.StatusNotFound {
		t.Errorf("changing another user's source: %d", status)
	}
}

// The refresh interval of lists and guides is a setting, 12 hours by
// default, from 1 to 168.
func TestSettingsLiveTvRefreshHours(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	administrator := api.signedIn("administrator", true)
	if _, body, _ := administrator.call(http.MethodGet, "/settings", nil); body["liveTvRefreshHours"] != 12.0 {
		t.Errorf("default: %v", body["liveTvRefreshHours"])
	}
	base := map[string]any{"serverName": "Polyfin", "quickConnectEnabled": true, "language": "en"}
	settings := maps.Clone(base)
	settings["liveTvRefreshHours"] = 6
	if status, body, _ := administrator.call(http.MethodPut, "/settings", settings); status != http.StatusOK || body["liveTvRefreshHours"] != 6.0 {
		t.Fatalf("saving: %d %v", status, body)
	}
	if status, body, _ := administrator.call(http.MethodPut, "/settings", base); status != http.StatusOK || body["liveTvRefreshHours"] != 6.0 {
		t.Errorf("left out: %d %v", status, body)
	}
	for _, hours := range []int{0, accounts.MaxLiveTvRefreshHours + 1} {
		refused := maps.Clone(base)
		refused["liveTvRefreshHours"] = hours
		if status, body, _ := administrator.call(http.MethodPut, "/settings", refused); status != http.StatusBadRequest || body["error"] != "invalid_live_tv_refresh_hours" {
			t.Errorf("%d hours: %d %v", hours, status, body)
		}
	}
}

// The pause and rewind buffer is 30 minutes per channel by default, from 0
// to 240, within 20 GB for all channels by default, from 1 to 1000.
func TestSettingsLiveTvBuffer(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	administrator := api.signedIn("administrator", true)
	if _, body, _ := administrator.call(http.MethodGet, "/settings", nil); body["liveTvBufferMinutes"] != 30.0 || body["liveTvBufferGigabytes"] != 20.0 {
		t.Errorf("default: %v %v", body["liveTvBufferMinutes"], body["liveTvBufferGigabytes"])
	}
	base := map[string]any{"serverName": "Polyfin", "quickConnectEnabled": true, "language": "en"}
	settings := maps.Clone(base)
	settings["liveTvBufferMinutes"], settings["liveTvBufferGigabytes"] = 0, 100
	if status, body, _ := administrator.call(http.MethodPut, "/settings", settings); status != http.StatusOK ||
		body["liveTvBufferMinutes"] != 0.0 || body["liveTvBufferGigabytes"] != 100.0 {
		t.Fatalf("saving: %d %v", status, body)
	}
	if status, body, _ := administrator.call(http.MethodPut, "/settings", base); status != http.StatusOK ||
		body["liveTvBufferMinutes"] != 0.0 || body["liveTvBufferGigabytes"] != 100.0 {
		t.Errorf("left out: %d %v", status, body)
	}
	for _, refused := range []struct {
		key   string
		value int
		code  string
	}{
		{"liveTvBufferMinutes", -1, "invalid_live_tv_buffer_minutes"},
		{"liveTvBufferMinutes", accounts.MaxLiveTvBufferMinutes + 1, "invalid_live_tv_buffer_minutes"},
		{"liveTvBufferGigabytes", 0, "invalid_live_tv_buffer_gigabytes"},
		{"liveTvBufferGigabytes", accounts.MaxLiveTvBufferGigabytes + 1, "invalid_live_tv_buffer_gigabytes"},
	} {
		body := maps.Clone(base)
		body[refused.key] = refused.value
		if status, answer, _ := administrator.call(http.MethodPut, "/settings", body); status != http.StatusBadRequest || answer["error"] != refused.code {
			t.Errorf("%s %d: %d %v", refused.key, refused.value, status, answer)
		}
	}
}
