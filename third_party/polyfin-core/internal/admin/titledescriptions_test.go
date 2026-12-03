package admin

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/stremio"
)

// describedProvider serves an Xtream account (user / secret-pw) of two
// movies with an id, Zeb Quest (tt0000001) and Orb Tale (TMDB 9002), and
// one without, and an M3U playlist of one movie.
func describedProvider(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get.php":
			_, _ = io.WriteString(w, "#EXTM3U\n#EXTINF:-1 group-title=\"Movies\",Lumo Road\nhttps://tv.example/movie/user/pass/7.mkv\n")
		case "/player_api.php":
			switch r.URL.Query().Get("action") {
			case "":
				_, _ = io.WriteString(w, `{"user_info": {"auth": 1}}`)
			case "get_vod_categories":
				_, _ = io.WriteString(w, `[{"category_id": "5", "category_name": "Movies"}]`)
			case "get_vod_streams":
				_, _ = io.WriteString(w, `[{"name": "Zeb Quest", "stream_id": 31, "category_id": "5", "imdb": "tt0000001", "container_extension": "mkv"},
					{"name": "Orb Tale", "stream_id": 32, "category_id": "5", "tmdb": "9002", "container_extension": "mkv"},
					{"name": "Plain One", "stream_id": 33, "category_id": "5", "container_extension": "mkv"}]`)
			default:
				_, _ = io.WriteString(w, `[]`)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// An administrator has an Xtream account's titles described from its
// page: a source added with Describe new titles after each download
// starts at once; its page tells how many there are to describe, and how
// the run goes; it can be stopped. Only administrators start and stop
// runs and turn the option on: a member sees the counts of their own
// source, no more. An M3U playlist's titles, and those of a source that
// does not describe its titles, are not described, nor may a playlist
// take the option, and a run that ended cannot be stopped. Titles that
// keep failing show in Health while the source describes its titles.
func TestAdministratorsDescribeAnIPTVSourcesTitles(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	metadata := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "metadata", Name: "Metadata", Version: "1", Types: []string{"movie"},
				Resources: []stremio.Resource{{Name: "meta", Types: []string{"movie"}, IDPrefixes: []string{"tt", "tmdb:"}}}})
			return
		}
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/meta/movie/"), ".json")
		_ = json.NewEncoder(w).Encode(map[string]any{"meta": stremio.Meta{ID: id, Type: "movie", Name: "Made Up " + id}})
	}))
	t.Cleanup(metadata.Close)
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	var channels *iptv.Service
	api := newTestAPI(t, 10, func(o *Options, _ testDeps) { channels = o.IPTV })
	admin := api.signedIn("root", true)
	member := api.signedIn("member", false)
	if status, body, _ := admin.call(http.MethodPost, "/scopes/shared/addons", map[string]string{"manifestUrl": metadata.URL + "/manifest.json"}); status != http.StatusCreated {
		t.Fatalf("install: %d %v", status, body)
	}
	provider := describedProvider(t)
	status, body, _ := admin.call(http.MethodPost, "/scopes/shared/iptv", map[string]any{"name": "Box", "kind": "xtream", "server": provider,
		"username": "user", "password": "secret-pw", "options": map[string]any{"liveTv": false, "movies": true, "metadataNames": true,
			"describeAfterDownload": true}})
	if status != http.StatusCreated {
		t.Fatalf("adding: %d %v", status, body)
	}
	id := body["id"].(string)
	if options := body["source"].(map[string]any)["options"].(map[string]any); options["describeAfterDownload"] != true {
		t.Errorf("options: %v", options)
	}
	path := "/scopes/shared/iptv/" + id + "/descriptions"
	descriptions := func(as browser, path string) map[string]any {
		t.Helper()
		var d map[string]any
		if status := as.raw(http.MethodGet, path, "", &d); status != http.StatusOK {
			t.Fatalf("descriptions of %s: %d", path, status)
		}
		return d
	}
	// Added with the option on, its titles are described at once.
	waitUntil(t, func() bool {
		r, _ := descriptions(admin, path)["run"].(map[string]any)
		return r != nil && r["state"] == "running" && r["titles"] == 2.0
	})
	if d := descriptions(admin, path); fmt.Sprint(d["titles"], d["waiting"], d["noId"], d["described"], d["pace"]) != "2 2 1 0 2" {
		t.Errorf("while running: %v", d)
	}

	if status, _, _ := member.call(http.MethodPost, path, nil); status != http.StatusForbidden {
		t.Errorf("a member asked: %d", status)
	}
	status, run, _ := admin.call(http.MethodPost, path, nil)
	if status != http.StatusAccepted || run["state"] != "running" {
		t.Fatalf("asked while running: %d %v", status, run)
	}
	if status, _, _ := member.call(http.MethodPost, path+"/stop", nil); status != http.StatusForbidden {
		t.Errorf("a member stopped: %d", status)
	}
	if status, body, _ := admin.call(http.MethodPost, path+"/stop", nil); status != http.StatusNoContent {
		t.Errorf("stopping: %d %v", status, body)
	}
	waitUntil(t, func() bool {
		r, _ := descriptions(admin, path)["run"].(map[string]any)
		return r != nil && r["state"] == "stopped" && r["endedAt"] != nil
	})
	if status, _, _ := admin.call(http.MethodPost, path+"/stop", nil); status != http.StatusNotFound {
		t.Errorf("stopping again: %d", status)
	}

	// A member sees how describing their own source's titles stands, and
	// may neither describe them nor turn the option on.
	users, err := api.store.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var memberID accounts.ID
	for _, u := range users {
		if u.Name == "member" {
			memberID = u.ID
		}
	}
	on, off := true, false
	own, err := channels.Add(t.Context(), addons.Personal(memberID), iptv.NewSource{Name: "Mine", Account: iptv.Account{Kind: addons.KindXtream,
		Server: provider, Username: "user", Password: "secret-pw"}, Options: &iptv.OptionsPatch{LiveTv: &off, Movies: &on}}, false)
	if err != nil {
		t.Fatal(err)
	}
	ownPath := "/scopes/me/iptv/" + own.ID.String()
	if d := descriptions(member, ownPath+"/descriptions"); fmt.Sprint(d["titles"], d["waiting"], d["run"]) != "2 2 <nil>" {
		t.Errorf("a member's own source: %v", d)
	}
	if status, _, _ := member.call(http.MethodPost, ownPath+"/descriptions", nil); status != http.StatusForbidden {
		t.Errorf("a member described their own source: %d", status)
	}
	if status, body, _ := member.call(http.MethodPatch, ownPath, map[string]any{"options": map[string]any{"describeAfterDownload": true}}); status != http.StatusForbidden {
		t.Errorf("a member turned the option on: %d %v", status, body)
	}

	// Not described: an M3U playlist's titles, and those of a source that
	// does not describe its titles.
	playlist := map[string]any{"name": "List", "kind": "m3u", "url": provider + "/get.php?username=user&password=secret-pw",
		"options": map[string]any{"liveTv": false, "movies": true, "describeAfterDownload": true}}
	if status, body, _ := admin.call(http.MethodPost, "/scopes/shared/iptv", playlist); status != http.StatusBadRequest || body["error"] != "invalid_options" {
		t.Errorf("a playlist describing its titles after each download: %d %v", status, body)
	}
	playlist["options"] = map[string]any{"liveTv": false, "movies": true}
	status, body, _ = admin.call(http.MethodPost, "/scopes/shared/iptv", playlist)
	if status != http.StatusCreated {
		t.Fatalf("adding a playlist: %d %v", status, body)
	}
	if status, body, _ := admin.call(http.MethodPost, "/scopes/shared/iptv/"+body["id"].(string)+"/descriptions", nil); status != http.StatusBadRequest ||
		body["error"] != "titles_not_described" {
		t.Errorf("a playlist: %d %v", status, body)
	}

	// A title that failed twice in a row shows in Health, while the source
	// describes its titles.
	sourceID, err := accounts.ParseID(id)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := channels.RecordDescription(t.Context(), sourceID, iptv.IDPrefix+id+":vod:31", nil, iptv.DescriptionFailed, true); err != nil {
			t.Fatal(err)
		}
	}
	failing := func() bool {
		t.Helper()
		var answer struct {
			Problems []healthProblemJSON `json:"problems"`
		}
		if status := admin.raw(http.MethodGet, "/health/problems?language=en", "", &answer); status != http.StatusOK {
			t.Fatalf("problems: %d", status)
		}
		for _, p := range answer.Problems {
			if p.Code == problemIPTVDescriptions {
				if p.Titles != 1 || p.Name != "Box" || p.To != "/sources/shared/"+id || p.Tone != "warning" {
					t.Errorf("problem: %+v", p)
				}
				return true
			}
		}
		return false
	}
	if !failing() {
		t.Error("no problem for the titles failing")
	}
	if status, body, _ := admin.call(http.MethodPatch, "/scopes/shared/iptv/"+id, map[string]any{"options": map[string]any{"enrichment": false}}); status != http.StatusOK {
		t.Fatalf("enrichment off: %d %v", status, body)
	}
	if failing() {
		t.Error("a problem for the titles failing while they are not described")
	}
	if status, body, _ := admin.call(http.MethodPost, path, nil); status != http.StatusBadRequest || body["error"] != "titles_not_described" {
		t.Errorf("without enrichment: %d %v", status, body)
	}
}
