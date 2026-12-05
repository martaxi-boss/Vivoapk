package playback

import (
	"crypto/rand"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/source"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
	"github.com/moodiness/polyfin/internal/torrent"
	"github.com/moodiness/polyfin/internal/torrent/torrenttest"
)

// What a torrent receives is what its peers send, as it arrives: a second
// version of the same torrent, read whole while the torrent lingers, reads
// the pieces Polyfin holds and receives nothing more, though its source
// reads every byte of them again.
func TestTorrentsCountWhatTheirPeersSend(t *testing.T) {
	t.Parallel()
	data := make([]byte, 4<<20)
	_, _ = rand.Read(data)
	p := newSlowTorrent(t, "ffprobe-not-installed", 35, data, media.Analysis{})
	received := bandwidth.New()
	p.CountReceived(received)
	p.seeder.Release()
	other := p.version
	other.ID = accounts.ID{36}
	for _, version := range []library.Version{p.version, other} {
		src := p.OpenSource(version)
		done := src.Urge()
		buf := make([]byte, 64<<10)
		for off := int64(0); off < int64(len(data)); off += int64(len(buf)) {
			if _, err := src.ReadAt(t.Context(), buf, off); err != nil {
				t.Fatalf("version %v at %d: %v", version.ID, off, err)
			}
		}
		done()
		src.Release()
	}
	sent := p.seeder.Sent()
	// The peer's messages around the pieces weigh a little more.
	if counted := received.Counted(); counted < sent || counted > sent+sent/50 {
		t.Errorf("received %d bytes, the peer sent %d of pieces", counted, sent)
	}
	if first := received.Total(p.version.ID.String()); first < sent {
		t.Errorf("the first version received %d bytes of the %d sent", first, sent)
	}
}

// The bytes a torrent's peers send count for the play still reading it:
// once a play of another of its files, as the next episode of a pack, read
// its own and ended, what the first play reads next counts for that play,
// not for the one that ended.
func TestATorrentCountsForThePlayStillReadingIt(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	sources, err := source.New(t.TempDir(), func() source.Policy { return source.Policy{Limit: 1 << 30} }, &fakeSource{}, logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sources.Close() })
	segments, err := hls.NewManager("ffmpeg", t.TempDir(), logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(segments.Close)
	settings := accounts.DefaultSettings()
	s, err := New(migrated.New(t), &fakeSource{}, "ffprobe-not-installed", NewSigner([]byte("test secret")), sources, segments, nil, logger,
		func() accounts.Settings { return settings })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	first, second := make([]byte, 4<<20), make([]byte, 4<<20)
	_, _ = rand.Read(first)
	_, _ = rand.Read(second)
	tor := torrenttest.Build("A Pack", 64<<10, torrenttest.File{Name: "episode-1.mkv", Data: first},
		torrenttest.File{Name: "episode-2.mkv", Data: second})
	seeder := torrenttest.Seed(t, tor, "127.0.0.1")
	tracker := torrenttest.HTTPTracker(t, "127.0.0.1", seeder.Address())
	proxy := torrenttest.StartProxy(t, true, "", "")
	engine, err := torrent.New(torrent.Config{Settings: func() torrent.Settings { return torrent.Settings{Enabled: true, Proxy: proxy.Address()} },
		Dir: t.TempDir(), Budget: func() int64 { return 256 << 20 }, StartTimeout: 5 * time.Second, Public: torrenttest.OnLoopback,
		Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(engine.Close)
	s.Torrents(engine)
	received := bandwidth.New()
	s.CountReceived(received)
	listed := []string{"tracker:" + tracker.URL()}
	version := func(id byte, index int, name string, size int) library.Version {
		return library.Version{ID: accounts.ID{id}, URL: "magnet:?xt=urn:btih:" + tor.HashHex(), Addon: "Torrents", Filename: name,
			Size: int64(size), Torrent: &library.Torrent{InfoHash: tor.HashHex(), FileIdx: &index, Sources: listed}}
	}
	one, two := version(41, 0, "episode-1.mkv", len(first)), version(42, 1, "episode-2.mkv", len(second))
	read := func(src *source.Source, size int) {
		buf := make([]byte, 64<<10)
		for off := int64(0); off < int64(size); off += int64(len(buf)) {
			if _, err := src.ReadAt(t.Context(), buf, off); err != nil {
				t.Fatalf("at %d: %v", off, err)
			}
		}
	}

	// The first episode's play joins the torrent; the second episode's
	// play reads its file and ends.
	src := s.OpenSource(one)
	defer src.Release()
	defer src.Urge()()
	other := s.OpenSource(two)
	done := other.Urge()
	read(other, len(second))
	done()
	other.Release()
	before := received.Total(two.ID.String())

	// The first episode, the only play left, reads its file.
	read(src, len(first))
	if got := received.Total(one.ID.String()); got < int64(len(first)) {
		t.Errorf("the play reading the first episode received %d bytes of its %d", got, len(first))
	}
	if got := received.Total(two.ID.String()) - before; got > int64(len(first))/50 {
		t.Errorf("the play that ended received %d bytes more", got)
	}
}
