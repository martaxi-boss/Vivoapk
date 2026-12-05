package source

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// A source whose file changed is read anew once discarded; one still read
// is kept.
func TestADiscardedSourceIsReadAnew(t *testing.T) {
	t.Parallel()
	o, server := newOrigin(t, 3*blockSize+100)
	cache := newCache(t, 1<<30)
	id := accounts.ID{7}
	s := cache.Open(id, Location{URL: server.URL + "/file"}, nil)
	readAll(t, s)
	if !cache.Read(id) || cache.Discard(id) {
		t.Fatal("a source still read was discarded")
	}
	s.Release()
	if cache.Read(id) {
		t.Error("a released source is still read")
	}
	changed := make([]byte, len(o.data))
	_, _ = rand.Read(changed)
	o.mu.Lock()
	o.data = changed
	o.mu.Unlock()
	if !cache.Discard(id) {
		t.Fatal("a released source was kept")
	}
	if usage := cache.Usage(); usage.Used != 0 || usage.Kept != 0 || usage.Open != 0 {
		t.Errorf("after the discard: %+v", usage)
	}
	s = cache.Open(id, Location{URL: server.URL + "/file"}, nil)
	defer s.Release()
	if got := readAll(t, s); !bytes.Equal(got, changed) {
		t.Error("the file read is the one it replaced")
	}
}

// Closing the cache while a block is being written waits for it: nothing
// is written in the cache's folder once Close returns, which a test's
// temporary folder removed after it would find not empty.
func TestCloseWaitsForTheBlockBeingWritten(t *testing.T) {
	t.Parallel()
	_, server := newOrigin(t, 3*blockSize)
	cache := newCache(t, 1<<30)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	cache.storing = func() {
		once.Do(func() {
			close(entered)
			<-release
		})
	}
	s := cache.Open(accounts.ID{8}, Location{URL: server.URL + "/file"}, nil)
	defer s.Release()
	// The reader gets the block, or that the source was closed: never
	// waits for a block nothing fetches any more.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	read := make(chan error, 1)
	go func() {
		_, err := s.ReadAt(ctx, make([]byte, 10), 0)
		read <- err
	}()
	<-entered
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		_ = cache.Close()
	}()
	close(release)
	<-closed
	if err := <-read; errors.Is(err, context.DeadlineExceeded) {
		t.Error("the read waited for good")
	}
	entries, err := os.ReadDir(cache.dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("the cache's folder after Close: %d entries, %v", len(entries), err)
	}
}

// A read of a source the cache's Close discarded fails at once: no
// connection fetches its blocks any more, and it would wait for good.
func TestAReadOfAClosedSourceFails(t *testing.T) {
	t.Parallel()
	_, server := newOrigin(t, 3*blockSize)
	cache := newCache(t, 1<<30)
	s := cache.Open(accounts.ID{9}, Location{URL: server.URL + "/file"}, nil)
	defer s.Release()
	if _, err := s.ReadAt(t.Context(), make([]byte, 10), 0); err != nil {
		t.Fatal(err)
	}
	if err := cache.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := s.ReadAt(ctx, make([]byte, 10), 2*blockSize); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a read of a closed source: %v", err)
	}
}

// A source opened once the cache closed reads nothing either, as background
// work still under way when a server stops, or when a test's cleanup runs,
// opens one: its reads fail at once, as those of the sources Close stopped,
// its host is not asked, and nothing is written in the cache's folder,
// which a test's temporary folder removed after Close would find not empty.
func TestASourceOpenedOnceTheCacheClosedReadsNothing(t *testing.T) {
	t.Parallel()
	o, server := newOrigin(t, 3*blockSize)
	cache := newCache(t, 1<<30)
	if err := cache.Close(); err != nil {
		t.Fatal(err)
	}
	s := cache.Open(accounts.ID{10}, Location{URL: server.URL + "/file"}, nil)
	defer s.Release()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := s.Size(ctx); !errors.Is(err, ErrUnavailable) {
		t.Errorf("the size of a source opened once the cache closed: %v", err)
	}
	if _, err := s.ReadAt(ctx, make([]byte, 10), 0); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a read of a source opened once the cache closed: %v", err)
	}
	if requests := o.requests.Load(); requests != 0 {
		t.Errorf("its host was asked %d times", requests)
	}
	entries, err := os.ReadDir(cache.dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("the cache's folder: %d entries, %v", len(entries), err)
	}
}
