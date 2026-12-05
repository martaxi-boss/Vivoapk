package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/addons"
)

// newCatalogs lists the catalogs of scope that are told new.
func newCatalogs(t *testing.T, store *addons.Store, scope addons.Scope) []string {
	t.Helper()
	libraries, err := store.Libraries(t.Context(), scope)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, library := range libraries {
		if library.New {
			ids = append(ids, library.Catalog.ID)
		}
	}
	return ids
}

// A save of the libraries clears the marks of the catalogs its page showed
// as new, those of shownNew, and no other: not without shownNew, as an
// older page saves, nor those of another scope a member's save names.
func TestSavingTheLibrariesClearsTheNewCatalogsShown(t *testing.T) {
	t.Parallel()
	var store *addons.Store
	api := newTestAPI(t, 10, func(_ *Options, deps testDeps) { store = deps.addons })
	var grown atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		catalogs := `{"type": "tv", "id": "fr", "name": "French"}`
		if grown.Load() {
			catalogs += `, {"type": "tv", "id": "later", "name": "Later"}`
		}
		_, _ = w.Write([]byte(`{"id": "org.example.tv", "name": "TV", "version": "1.0.0", "resources": ["catalog"], "catalogs": [` + catalogs + `]}`))
	}))
	defer server.Close()
	administrator := api.signedIn("administrator", true)
	status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/addons", map[string]string{"manifestUrl": server.URL + "/manifest.json"})
	if status != http.StatusCreated {
		t.Fatalf("install: %d %v", status, body)
	}
	id := body["id"].(string)
	grown.Store(true)
	if status, body, _ := administrator.call(http.MethodPost, "/scopes/shared/addons/"+id+"/refresh", nil); status != http.StatusOK {
		t.Fatalf("refresh: %d %v", status, body)
	}
	if got := newCatalogs(t, store, addons.Shared()); len(got) != 1 || got[0] != "later" {
		t.Fatalf("after the refresh: %v", got)
	}
	libraries := []map[string]any{{"addonId": id, "catalogType": "tv", "catalogId": "fr"}}
	later := []map[string]string{{"addonId": id, "catalogType": "tv", "catalogId": "later"}}

	if status, _, _ := administrator.call(http.MethodPut, "/scopes/shared/libraries", map[string]any{"libraries": libraries}); status != http.StatusOK {
		t.Fatalf("save without shownNew: %d", status)
	}
	if got := newCatalogs(t, store, addons.Shared()); len(got) != 1 {
		t.Errorf("after a save without shownNew: %v", got)
	}
	member := api.signedIn("member", false)
	if status, _, _ := member.call(http.MethodPut, "/scopes/me/libraries", map[string]any{"libraries": []any{}, "shownNew": later}); status != http.StatusOK {
		t.Fatalf("member's save: %d", status)
	}
	if got := newCatalogs(t, store, addons.Shared()); len(got) != 1 {
		t.Errorf("after a member's save naming the server's catalog: %v", got)
	}
	if status, _, _ := administrator.call(http.MethodPut, "/scopes/shared/libraries", map[string]any{"libraries": libraries, "shownNew": later}); status != http.StatusOK {
		t.Fatalf("save with shownNew: %d", status)
	}
	if got := newCatalogs(t, store, addons.Shared()); len(got) != 0 {
		t.Errorf("after a save that showed it: %v", got)
	}
}

// A save names every catalog its page showed as new: thousands of them,
// as the update marks every TV catalog off, still save. Any signed-in
// user saves their own scope, so a save naming thousands of addons the
// scope does not hold costs no statement for each, and one larger than a
// page can send is refused.
func TestSavingTheLibrariesTakesThousandsOfNewCatalogs(t *testing.T) {
	t.Parallel()
	api := newTestAPI(t, 10)
	member := api.signedIn("member", false)
	shown := make([]map[string]string, 15000)
	for i := range shown {
		shown[i] = map[string]string{"addonId": fmt.Sprintf("%08x-0000-4000-8000-000000000000", i), "catalogType": "tv",
			"catalogId": "a-catalog-of-an-addon-with-many"}
	}
	encoded, _ := json.Marshal(map[string]any{"libraries": []any{}, "shownNew": shown})
	if len(encoded) < 16*maxBody || len(encoded) > maxLibrariesBody {
		t.Fatalf("the body is %d bytes", len(encoded))
	}
	start := time.Now()
	if status, body, _ := member.call(http.MethodPut, "/scopes/me/libraries", json.RawMessage(encoded)); status != http.StatusOK {
		t.Fatalf("save of %d bytes: %d %v", len(encoded), status, body)
	}
	// One statement per addon named took 7.6 s for 15,000 here, without the
	// race detector. Read in one statement, the save took 2.1 s on CI under
	// the race detector, mostly decoding the body: the bound sits between.
	if took := time.Since(start); took > 6*time.Second {
		t.Errorf("a save naming %d addons the scope does not hold took %v", len(shown), took)
	}
	padded, _ := json.Marshal(map[string]any{"libraries": []any{}, "shownNew": []any{}, "padding": strings.Repeat("x", maxLibrariesBody)})
	if status, body, _ := member.call(http.MethodPut, "/scopes/me/libraries", json.RawMessage(padded)); status != http.StatusBadRequest {
		t.Errorf("save of %d bytes: %d %v", len(padded), status, body)
	}
}
