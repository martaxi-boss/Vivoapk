package source

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// The cache tells the host a source is read from: its origin's, then,
// once the origin redirected and the address is pinned, the one it
// redirected to, without its port.
func TestCachedTellsTheHostRead(t *testing.T) {
	t.Parallel()
	data := randomData(4 * blockSize)
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(target.Close)
	address, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://localhost:"+address.Port()+"/file", http.StatusFound)
	}))
	t.Cleanup(origin.Close)
	cache := newCache(t, 1<<30)
	s := cache.Open(accounts.ID{1}, Location{URL: origin.URL + "/resolve"}, nil)
	defer s.Release()
	cached, ok := cache.Cached(accounts.ID{1})
	if !ok {
		t.Fatal("the source is not in the cache")
	}
	if host := cached.Host(); host != "127.0.0.1" {
		t.Errorf("before a read: %q, want the origin's 127.0.0.1", host)
	}
	if _, err := s.ReadAt(t.Context(), make([]byte, 100), 0); err != nil {
		t.Fatal(err)
	}
	if host := cached.Host(); host != "localhost" {
		t.Errorf("after the redirection: %q, want localhost", host)
	}
}
