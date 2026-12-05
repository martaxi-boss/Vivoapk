package source

import (
	"bytes"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/container"
)

// The bytes a source receives are counted under its identifier, once:
// reading its cached blocks again receives nothing, and another source
// counts apart.
func TestSourcesCountTheBytesTheyReceive(t *testing.T) {
	t.Parallel()
	o, server := newOrigin(t, 5*blockSize+12345)
	cache := newCache(t, 1<<30)
	received := bandwidth.New()
	cache.Count(received)
	s := cache.Open(accounts.ID{1}, Location{URL: server.URL + "/file"}, nil)
	defer s.Release()
	if got := readAll(t, s); !bytes.Equal(got, o.data) {
		t.Fatal("content differs")
	}
	id := accounts.ID{1}.String()
	if got := received.Total(id); got != int64(len(o.data)) {
		t.Fatalf("received %d bytes, not the file's %d", got, len(o.data))
	}
	readAll(t, s)
	if got := received.Total(id); got != int64(len(o.data)) {
		t.Errorf("read again from the cache: %d bytes received", got)
	}
	other := cache.Open(accounts.ID{2}, Location{URL: server.URL + "/other"}, nil)
	defer other.Release()
	head := make([]byte, 1000)
	if _, err := other.ReadAt(t.Context(), head, 0); err != nil {
		t.Fatal(err)
	}
	if got := received.Total(accounts.ID{2}.String()); got == 0 || got > blockSize*int64(cache.readahead+1) {
		t.Errorf("the other source received %d bytes", got)
	}
	if got := received.Total(id); got != int64(len(o.data)) {
		t.Errorf("the first source's count moved with the other's: %d", got)
	}
}

// Ranges read together, with one request answered in parts, are received
// as any other bytes: those of the parts, with their few headers.
func TestRangesReadTogetherCountTheBytesTheyReceive(t *testing.T) {
	t.Parallel()
	o, server := newOrigin(t, 5*blockSize)
	cache := newCache(t, 1<<30)
	received := bandwidth.New()
	cache.Count(received)
	s := cache.Open(accounts.ID{1}, Location{URL: server.URL + "/file"}, nil)
	defer s.Release()
	const n = 40 << 10
	got, err := s.FetchRanges(t.Context(), []container.Range{{Off: 0, N: n}, {Off: 3 * blockSize, N: n}})
	if err != nil || !bytes.Equal(got[0], o.data[:n]) || !bytes.Equal(got[1], o.data[3*blockSize:3*blockSize+n]) {
		t.Fatalf("ranges: %v", err)
	}
	if served, _ := s.ServesRanges(); !served {
		t.Fatal("the origin did not answer in parts")
	}
	if total := received.Total(accounts.ID{1}.String()); total < 2*n || total > 2*n+1000 {
		t.Errorf("received %d bytes for two ranges of %d", total, n)
	}
}

// A source a previous run kept counts what it receives once opened again,
// as a source opened for the first time does.
func TestKeptSourcesCountTheBytesTheyReceive(t *testing.T) {
	t.Parallel()
	o, server := newOrigin(t, 5*blockSize+12345)
	dir := t.TempDir()
	location := Location{URL: server.URL + "/file"}
	before := keptCache(t, dir, 1<<30)
	// Only the first blocks are read before the restart.
	before.readahead, before.aheadBudget = 1, func() int64 { return 1 }
	s := before.Open(accounts.ID{1}, location, nil)
	head := make([]byte, 1000)
	if _, err := s.ReadAt(t.Context(), head, 0); err != nil {
		t.Fatal(err)
	}
	s.Release()
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}

	after := keptCache(t, dir, 1<<30)
	if usage := after.Usage(); usage.Kept != 1 || usage.Used >= int64(len(o.data)) {
		t.Fatalf("after the restart: %+v", usage)
	}
	received := bandwidth.New()
	after.Count(received)
	s = after.Open(accounts.ID{1}, location, nil)
	defer s.Release()
	if got := readAll(t, s); !bytes.Equal(got, o.data) {
		t.Fatal("content differs")
	}
	if got := received.Total(accounts.ID{1}.String()); got == 0 || got >= int64(len(o.data)) {
		t.Errorf("the kept source received %d bytes of %d", got, len(o.data))
	}
}
