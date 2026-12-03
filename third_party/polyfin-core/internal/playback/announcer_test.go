package playback

import (
	"errors"
	"io"
	"log/slog"
	"strconv"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/source"
)

// The source cache's record of whose announced sizes prove right follows
// the addon itself: two installs of one addon, named alike, keep a record
// each, and a rename keeps the addon's. A version no addon listed has
// none.
func TestSizesAreTrustedByAddon(t *testing.T) {
	t.Parallel()
	version := func(addon accounts.ID, name string) library.Version {
		return library.Version{URL: "https://files.example/movie.mkv", Size: 1000, Addon: name, Origin: library.Origin{Addon: addon}}
	}
	first, second := accounts.ID{1}, accounts.ID{2}
	if a, b := locationOf(version(first, "Streams"), 0).Announcer, locationOf(version(second, "Streams"), 0).Announcer; a == b {
		t.Errorf("two installs named alike share the record %q", a)
	}
	if a, b := locationOf(version(first, "Streams"), 0).Announcer, locationOf(version(first, "Mine"), 0).Announcer; a != b || a == "" {
		t.Errorf("a rename moved the record from %q to %q", a, b)
	}
	if got := locationOf(version(accounts.ID{}, "Recording"), 0).Announcer; got != "" {
		t.Errorf("a version no addon listed: %q", got)
	}
}

// A stream named after its release rather than its video announces a
// size that may be the whole release's, recovery files included: it has
// no announcer, and keeps its size for the host's error file and the
// analysis. A video's name, no name at all, and a file of the server's
// own folders, whatever its name, keep the addon's record.
func TestReleaseNamedStreamsAreNotCheckedByTheirSize(t *testing.T) {
	t.Parallel()
	addon := accounts.ID{1}
	named := func(filename string, local bool) library.Version {
		return library.Version{URL: "https://files.example/resolve/1", Size: 1000, Filename: filename, LocalFolder: local,
			Origin: library.Origin{Addon: addon}}
	}
	for _, c := range []struct {
		filename string
		local    bool
		checked  bool
	}{
		{"Show.S01E01.1080p.WEB.H264-GRP", false, false},
		{"Show.S01E01.1080p.WEB.H264-GRP.mkv", false, true},
		{"Show.S01E01.1080p.WEB.H264-GRP.MP4", false, true},
		{"", false, true},
		{"Movie (2020).iso", true, true},
	} {
		location := locationOf(named(c.filename, c.local), 0)
		if got := location.Announcer != ""; got != c.checked {
			t.Errorf("%q (local %v): announcer %q", c.filename, c.local, location.Announcer)
		}
		if location.Size != 1000 {
			t.Errorf("%q: size %d, not the one announced", c.filename, location.Size)
		}
	}
}

// An addon whose streams of one kind announce their file's size, and of
// another the whole release's, named after the release: the release-named
// streams play while the addon's sizes are trusted, and count nothing
// against them, which still catch another file of a video-named stream.
func TestAReleaseNamedStreamPlaysWhileItsAddonsSizesAreTrusted(t *testing.T) {
	t.Parallel()
	const size = 1_000_000
	host := &fileSource{data: make([]byte, size)}
	cache, err := source.New(t.TempDir(), func() source.Policy { return source.Policy{Limit: 1 << 30} }, host,
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cache.Close() })
	addon := accounts.ID{1}
	// The size the report showed: the file answers 12.7% less.
	release := int64(size) * 424_795_679 / 370_649_429
	read := func(id byte, filename string, announced int64) error {
		version := library.Version{ID: accounts.ID{id}, URL: "https://files.example/resolve/" + strconv.Itoa(int(id)),
			Filename: filename, Size: announced, Origin: library.Origin{Addon: addon}}
		s := cache.Open(version.ID, locationOf(version, 0), nil)
		defer s.Release()
		_, err := s.ReadAt(t.Context(), make([]byte, 10), 0)
		return err
	}
	if err := read(1, "Show.S01E01.1080p.WEB.H264-GRP.mkv", size); err != nil {
		t.Fatal(err)
	}
	for id := byte(2); id <= 3; id++ {
		if err := read(id, "Show.S01E0"+strconv.Itoa(int(id))+".1080p.WEB.H264-GRP", release); err != nil {
			t.Fatalf("a release-named stream answering its video was refused: %v", err)
		}
	}
	err = read(4, "Show.S01E04.1080p.WEB.H264-GRP.mkv", release)
	if !errors.Is(err, source.ErrUnavailable) || source.Answer(err) != "an answer of another size than the file" {
		t.Fatalf("the addon's sizes no longer catch another file: %v", err)
	}
}
