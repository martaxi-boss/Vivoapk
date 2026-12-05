// Package playback plays the versions addons offer: it analyzes them with
// ffprobe, decides whether a Jellyfin app can play them as they are, and
// delivers their bytes, by redirecting the app to the source or relaying it.
package playback

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/singleflight"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/container"
	"github.com/moodiness/polyfin/internal/database"
	"github.com/moodiness/polyfin/internal/episodename"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/source"
	"github.com/moodiness/polyfin/internal/subtitles"
	"github.com/moodiness/polyfin/internal/torrent"
)

const (
	// failureTTL is how long a version that could not be analyzed or
	// reached is not tried again.
	failureTTL = 15 * time.Minute
	// slowFailureTTL is how long a version whose source sent no headers in
	// time (see slow), or answered an error file (see
	// source.ErrErrorFile), is not tried again: long enough that an app
	// trying again at once, as a player does on an error, or a user
	// pressing Play again, does not wait as long once more for nothing;
	// short enough that a host that prepares the file on the first
	// request, as an addon's service fetching it, plays once it is ready,
	// within a minute or two.
	slowFailureTTL = time.Minute
	// liveTTL is how long a source that answered is redirected to without
	// checking it again.
	liveTTL      = 2 * time.Minute
	checkTimeout = 10 * time.Second
)

// ErrStandIn reports a source that is a short clip standing in for the
// title, such as the videos debrid proxies serve while a file downloads or
// after it failed. It may become the title later, so it is retried like
// other failures and its analysis is not kept.
var ErrStandIn = errors.New("the source is a short clip, not the title")

// ErrPlaylistReplay reports a replay whose provider's archive answers an
// HLS playlist. Replays play as titles' files do, read through the source
// cache, and the HLS path Polyfin has for sources is the live one, which
// keeps a sliding window of an endless stream: neither plays a finite
// playlist, so such a replay is refused rather than played wrong.
var ErrPlaylistReplay = errors.New("the provider's archive answered an HLS playlist, which a replay cannot play")

// Renewer asks the addon that listed a version for a fresh link to the
// same file; library.Service.Renew is one.
type Renewer func(ctx context.Context, version library.Version) (library.Version, error)

// Service plays versions.
type Service struct {
	db       *pgxpool.Pool
	opener   source.Opener
	physical subscriptionConnections
	prober   media.Prober
	settings func() accounts.Settings
	sources  *source.Cache
	segments *hls.Manager
	loopback *loopback
	renew    Renewer
	signer   Signer
	logger   *slog.Logger

	flight   singleflight.Group
	analyses *cache.Cache[accounts.ID, media.Analysis]
	// failures are why versions could not be analyzed or reached, kept
	// for failureTTL, or slowFailureTTL (see fail), dated by now, which
	// tests set.
	failures *cache.Cache[accounts.ID, versionFailure]
	now      func() time.Time
	// unanswered are the channels' streams whose source sent nothing in
	// time or refused them lately, which starts try after the others
	// (see TallestFirst).
	unanswered *cache.Cache[accounts.ID, struct{}]
	// unmastered are the versions whose first HDR frame could not be read
	// (see LearnMasteringDisplay).
	unmastered *cache.Cache[accounts.ID, error]
	live       *cache.Cache[accounts.ID, struct{}]
	// hashes are the video hashes of versions' files, and unhashed
	// the versions whose ends could not be read for it (see SubtitleHints).
	hashes   *cache.Cache[accounts.ID, hashedVideo]
	unhashed *cache.Cache[accounts.ID, error]
	// silent are the versions whose analysis was logged as finding video
	// and no audio, so that it is logged once (see keepAnalysis).
	silent sync.Map
	hosts  *cache.Cache[string, bool]
	// indexes are keyframe times, unindexed the versions whose index
	// cannot be read, unscanned those whose keyframes could not be read
	// from the whole file (see scannedKeyframes), and offsets where the
	// keyframes start in the file. indexReads and hostIndexReads bound the
	// container indexes read at once, over every host and from each, as
	// for tracks: maxTrackReads and hostTrackReads. An index of as many
	// keyframes as are read from one takes about 96 MiB while read, so
	// the reads under way hold about 384 MiB at most.
	indexes        *cache.Cache[accounts.ID, []time.Duration]
	unindexed      *cache.Cache[accounts.ID, error]
	unscanned      *cache.Cache[accounts.ID, error]
	offsets        *cache.Cache[accounts.ID, []container.Keyframe]
	indexReads     chan struct{}
	hostIndexReads hostSlots
	// playPlans are the plans the plays of files whose keyframes are read
	// from the whole file started with, which they keep (see playPlan).
	playPlansMu sync.Mutex
	playPlans   *cache.Cache[playPlanKey, hls.Plan]
	// warming are the warms under way, by version, and warmed the start
	// each version was warmed from lately (see Warm).
	warmMu  sync.Mutex
	warming map[accounts.ID]*warmRun
	warmed  *cache.Cache[accounts.ID, time.Duration]
	// extractions are the subtitles remuxes extract, shared by the remuxes
	// of a version.
	extractedMu sync.Mutex
	extractions *cache.Cache[accounts.ID, *extracted]
	// locations are what versions' indexes tell of their subtitle streams,
	// and unlocated the versions whose index could not be read. locateTime
	// is locateTime, which tests shorten.
	locations  *cache.Cache[accounts.ID, subtitleIndex]
	unlocated  *cache.Cache[accounts.ID, error]
	locateTime time.Duration
	// numbered are the container's own numbers of versions' tracks, by
	// FFmpeg index (see ContainerTracks), and unnumbered the versions whose
	// numbers could not be read.
	numbered   *cache.Cache[accounts.ID, map[int]uint64]
	unnumbered *cache.Cache[accounts.ID, error]
	// tracks are subtitle tracks read whole through indexes, untracked
	// those that could not be, and trackReads and hostReads bound the
	// reads under way, over every host and from each. trackShare is
	// trackRequests, which tests lower.
	tracks     *cache.Cache[trackKey, Track]
	untracked  *cache.Cache[trackKey, error]
	trackReads chan struct{}
	hostReads  hostSlots
	trackShare int
	// rangeHosts tells, by host, whether it serves several ranges with one
	// request.
	rangeHosts *cache.Cache[string, bool]
	// trackCues are the cues of tracks read whole, for their HLS segments.
	trackCues *cache.Cache[trackKey, []subtitles.Cue]
	// attached are the files versions carry, read once for the fonts a
	// track asks for together.
	attached *cache.Cache[accounts.ID, []container.Attachment]
	// feeds are the live streams being read (see feed.go).
	feeds liveState
	// dash is what ffprobe's DASH demuxer can do (see dashDemuxer).
	dash dashSupport
	// speech is what is known of versions' speech, and of the subtitles
	// synced to it (see speech.go).
	speech speechState
	// pictures reads picture subtitles into text (see pictures.go).
	pictures pictureReader
	// torrents plays the versions that are torrents' files, nil when
	// Polyfin plays none (see Torrents).
	torrents *torrent.Engine
	// torrentFiles are the subtitle files inside the torrents of versions
	// (see torrentsubtitles.go).
	torrentFiles torrentSubtitleState
	// switches are the versions play sessions went on from once theirs
	// failed (see switch.go).
	switches switchState
	// received counts the bytes the versions' sources send, nil when
	// nothing is counted (see CountReceived).
	received *bandwidth.Meters
	// analyzed is told each version analyzed (see OnAnalyzed).
	analyzed atomic.Pointer[func(version library.Version)]
	// fills read the subtitle tracks awaited into the source cache (see
	// subtitlefill.go).
	fills fillState
}

// New returns a playback service running ffprobe from ffprobePath, reading
// sources through sources, remuxing them with segments, and renewing
// expired links with renew, which may be nil. settings returns the server
// settings, read as they apply: the analysis timeout as each analysis
// starts, the tuning of conversions as each encoding opens, and, which it
// sets on segments, the limit of the playbacks converting video, whenever
// one more would start, the segments made ahead of the player, and whether
// converted video is kept when the audio track changes, as each request
// comes, and what channels watched keep for pause and rewind, as each of
// their segments comes. The versions sources refused for their host's
// error file are tried again as soon as the host answers its files (see
// retryRefused).
func New(db *pgxpool.Pool, opener source.Opener, ffprobePath string, signer Signer, sources *source.Cache, segments *hls.Manager, renew Renewer, logger *slog.Logger,
	settings func() accounts.Settings) (*Service, error) {
	server, err := newLoopback()
	if err != nil {
		return nil, fmt.Errorf("start the source server: %w", err)
	}
	segments.LimitConversions(func() int { return settings().MaxConversions })
	segments.LimitAhead(func() time.Duration { return time.Duration(settings().AheadSeconds) * time.Second })
	segments.KeepVideo(func() bool { return settings().KeepConvertedVideo })
	segments.BufferLives(func() hls.LiveBuffer {
		current := settings()
		return hls.LiveBuffer{Length: time.Duration(current.LiveTvBufferMinutes) * time.Minute,
			Bytes: int64(current.LiveTvBufferGigabytes) * 1_000_000_000}
	})
	s := &Service{
		db:          db,
		opener:      opener,
		settings:    settings,
		prober:      media.Prober{Path: ffprobePath},
		sources:     sources,
		segments:    segments,
		loopback:    server,
		renew:       renew,
		signer:      signer,
		logger:      logger,
		analyses:    cache.New[accounts.ID, media.Analysis](2000, time.Hour),
		failures:    cache.New[accounts.ID, versionFailure](2000, failureTTL),
		unanswered:  cache.New[accounts.ID, struct{}](2000, failureTTL),
		now:         time.Now,
		unmastered:  cache.New[accounts.ID, error](2000, failureTTL),
		live:        cache.New[accounts.ID, struct{}](2000, liveTTL),
		hashes:      cache.New[accounts.ID, hashedVideo](4000, 24*time.Hour),
		unhashed:    cache.New[accounts.ID, error](2000, failureTTL),
		hosts:       cache.New[string, bool](500, 5*time.Minute),
		indexes:     cache.New[accounts.ID, []time.Duration](200, time.Hour).Sized(maxKeptIndexes, indexBytes),
		unindexed:   cache.New[accounts.ID, error](2000, failureTTL),
		unscanned:   cache.New[accounts.ID, error](2000, scanFailureTTL),
		playPlans:   cache.New[playPlanKey, hls.Plan](2000, scanFailureTTL),
		offsets:     cache.New[accounts.ID, []container.Keyframe](50, time.Hour).Sized(maxKeptOffsets, offsetBytes),
		indexReads:  make(chan struct{}, maxTrackReads),
		warming:     map[accounts.ID]*warmRun{},
		warmed:      cache.New[accounts.ID, time.Duration](500, warmedFor),
		extractions: cache.New[accounts.ID, *extracted](200, 6*time.Hour),
		locations:   cache.New[accounts.ID, subtitleIndex](2000, time.Hour),
		unlocated:   cache.New[accounts.ID, error](2000, failureTTL),
		locateTime:  locateTime,
		numbered:    cache.New[accounts.ID, map[int]uint64](2000, time.Hour),
		unnumbered:  cache.New[accounts.ID, error](2000, failureTTL),
		tracks:      cache.New[trackKey, Track](100, time.Hour).Sized(maxKeptTracks, func(t Track) int { return len(t.Data) }),
		untracked:   cache.New[trackKey, error](2000, failureTTL),
		trackReads:  make(chan struct{}, maxTrackReads),
		trackShare:  trackRequests,
		rangeHosts:  cache.New[string, bool](500, 24*time.Hour),
		trackCues:   cache.New[trackKey, []subtitles.Cue](50, time.Hour),
		attached:    cache.New[accounts.ID, []container.Attachment](8, 10*time.Minute).Sized(maxKeptAttached, attachedSize),
		speech:      newSpeechState(),
		switches:    newSwitchState(),
		fills:       newFillState(),
	}
	server.live = s.serveLive
	sources.OnRecovered(s.retryRefused)
	return s, nil
}

// Close stops the source server, and the fills under way.
func (s *Service) Close() error {
	s.stopFills()
	return s.loopback.Close()
}

// open opens a version's source in the cache, renewing its link when it
// expires, with its mirrors, the same file other addons list, which the
// cache reads on from once it fails (see source.Location.Mirrors). The
// caller releases it.
func (s *Service) open(version library.Version) *source.Source {
	if version.Torrent != nil {
		src := s.sources.Open(version.ID, s.torrentLocation(version), nil)
		// A torrent that failed for its route is tried again as soon as the
		// route is back, not after the source's cooldown.
		if failure := src.Failure(); failure != nil && torrent.RouteFailure(failure) && s.torrentReady(version) == nil {
			src.Retry()
		}
		return src
	}
	analyzed := s.analyzedSize(version)
	location, renew := s.location(version, analyzed)
	for _, mirror := range version.Mirrors {
		at, renewMirror := s.location(mirror, analyzed)
		location.Mirrors = append(location.Mirrors, source.Mirror{Location: at, Renew: renewMirror})
	}
	return s.sources.Open(version.ID, location, renew)
}

// analyzedSize is the size a remote version's analysis found, which the
// source cache checks its host's first answer against, so that an error
// file is refused at its first byte (see source.Location.Analyzed), when
// its addon announced a size within 1% of it; 0 otherwise. An analysis
// that the addon does not side with may be of another file, such as one
// made of an error page, or of a file the link no longer names: the file
// is then read as before, its size corrected (see readSized). The server's
// own files get none. The analyses remembered are looked at, not the
// database: a play analyzes its version before it reads it, which
// remembers its analysis.
func (s *Service) analyzedSize(version library.Version) int64 {
	analysis, _ := s.analyses.Get(version.ID)
	if !s.remote(version) || version.Size <= 0 || math.Abs(float64(analysis.Size-version.Size)) > 0.01*float64(version.Size) {
		return 0
	}
	return analysis.Size
}

// location is where the source cache reads a version's link, and how it
// renews it: through its addon, but for a local folder's file. analyzed
// is the size the file's analysis found, 0 when unknown.
func (s *Service) location(version library.Version, analyzed int64) (source.Location, source.Renewer) {
	if location, ok := s.storedLocation(version); ok {
		return location, nil
	}
	var renew source.Renewer
	if s.renew != nil {
		renew = func(ctx context.Context) (source.Location, error) {
			fresh, err := s.renew(ctx, version)
			return s.mediaLocation(fresh, analyzed), err
		}
	}
	return s.mediaLocation(version, analyzed), renew
}

// storedLookup bounds finding where a local file is read from (see
// LocalSources): one query, for reads that have their own deadlines.
const storedLookup = 10 * time.Second

// storedLocation is where the source cache reads a version of a local
// folder read straight from its storage (see LocalSources).
func (s *Service) storedLocation(version library.Version) (source.Location, bool) {
	key, ok := strings.CutPrefix(version.URL, s.localBase())
	if !ok || key == "" {
		return source.Location{}, false
	}
	s.loopback.mu.Lock()
	find := s.loopback.stored
	s.loopback.mu.Unlock()
	if find == nil {
		return source.Location{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), storedLookup)
	defer cancel()
	return find(ctx, key)
}

// locationOf is where a version's bytes are, with the size its addon
// announced and the one its analysis found, analyzed, 0 when unknown: the
// source cache refuses another file at the first byte, once the addon's
// sizes prove right, or as soon as the file was analyzed.
func locationOf(version library.Version, analyzed int64) source.Location {
	return source.Location{URL: version.URL, Headers: version.RequestHeaders(), Confined: version.Confined, Size: version.Size,
		Announcer: announcerOf(version), Analyzed: analyzed}
}

// announcerOf names, for the source cache's record of whose sizes prove
// right, the addon that listed version by its ID: a rename keeps its
// record, and two installs of one addon keep one each. Empty for a
// version no addon listed, whose size is never trusted, and for an addon's
// stream whose filename names no video, as a release's name does: the
// size it announces may be the whole release's, recovery and small files
// included, which its file answers less than. Such an answer is neither
// refused nor counted against the addon; the size still tells the host's
// error file and sides with the file's analysis (see source.Location). A
// file of the server's own folders, named by its path, keeps its record.
func announcerOf(version library.Version) string {
	if version.Origin.Addon == (accounts.ID{}) {
		return ""
	}
	if version.Filename != "" && !version.LocalFolder && !episodename.Video(version.Filename) {
		return ""
	}
	return version.Origin.Addon.String()
}

// Torrents has the source cache read the versions that are torrents'
// files from engine.
func (s *Service) Torrents(engine *torrent.Engine) {
	s.torrents = engine
}

// EndTorrent ends the linger of the torrent of infoHash, as versions name
// it: a playback of another title took the place of the one that read it
// (see torrent.Engine.End).
func (s *Service) EndTorrent(infoHash string) {
	if hash, err := torrent.ParseHash(infoHash); err == nil && s.torrents != nil {
		s.torrents.End(hash)
	}
}

// TorrentRunning reports whether the torrent of infoHash, as versions name
// it, runs: a playback joined it, and it did not stop.
func (s *Service) TorrentRunning(infoHash string) bool {
	hash, err := torrent.ParseHash(infoHash)
	return err == nil && s.torrents != nil && s.torrents.Running(hash)
}

// TorrentSettings are the torrent engine's settings among the server's.
func TorrentSettings(s accounts.Settings) torrent.Settings {
	return torrent.Settings{Enabled: s.TorrentStreams, Interface: s.TorrentInterface, Proxy: s.TorrentProxy,
		ProxyUser: s.TorrentProxyUser, ProxyPassword: s.TorrentProxyPassword, WireGuard: s.TorrentWireGuard,
		DownloadMbps: s.TorrentDownloadMbps, UploadMbps: s.TorrentUploadMbps, AtOnce: s.TorrentsAtOnce,
		Trackers: s.TorrentTrackers}
}

// errNoTorrents reports a torrent's file read without an engine.
var errNoTorrents = errors.New("this server plays no torrent")

// torrentLocation is where the source cache reads a torrent's file: from
// its swarm, which the playbacks reading it join (see source.Location's
// Playing) and nothing else. A swarm is given longer than a host to
// answer (see torrent.StartTimeout and pieceWait): the engine
// tells why a torrent did not start before the cache stops waiting. Its
// blocks are not kept across restarts, as its pieces are not. The bytes
// its peers send count for the version as they arrive (see playTorrent),
// not as the cache reads them.
func (s *Service) torrentLocation(version library.Version) source.Location {
	spec, err := torrentSpec(version)
	if err == nil && s.torrents == nil {
		err = errNoTorrents
	}
	engine := s.torrents
	location := source.Location{URL: version.URL, Size: version.Size, Announcer: announcerOf(version), Transient: true,
		HeaderTimeout: torrentHeaders, StallTimeout: s.pieceWait(), CountsItself: true,
		Opener: source.FileOpener(func(ctx context.Context, _ string) (source.RandomFile, int64, error) {
			if err != nil {
				return nil, 0, err
			}
			r, err := engine.Open(ctx, spec)
			var unstarted *torrent.StartError
			if errors.As(err, &unstarted) || errors.Is(err, torrent.ErrAtCap) || errors.Is(err, torrent.ErrInfoRefused) {
				// The swarm was waited for as long as a start may take, or the
				// torrent may not start now, or ever, as its info dictionary is
				// refused: trying again would not help.
				return nil, 0, source.Final(err)
			}
			if err != nil {
				return nil, 0, err
			}
			return r, r.Size(), nil
		})}
	if err == nil {
		location.Playing = func() func() { return s.playTorrent(version.ID, spec) }
	}
	return location
}

// playTorrent joins the torrent of spec for a read of version, until stop
// is called (see torrent.Engine.Play): the bytes its peers send meanwhile
// count as received from the version's source.
func (s *Service) playTorrent(version accounts.ID, spec torrent.Spec) (stop func()) {
	if s.received == nil {
		return s.torrents.Play(spec)
	}
	spec.Received = s.received.Hold(version.String())
	played := s.torrents.Play(spec)
	return func() {
		played()
		s.received.Release(spec.Received)
	}
}

// torrentSpec names the file of a torrent a version plays. Without the
// file's index, the stream's filename, the episode, and a movie's title
// and year tell the file (see torrent.Info.File).
func torrentSpec(version library.Version) (torrent.Spec, error) {
	spec, err := torrent.NewSpec(version.Torrent.InfoHash, version.Torrent.FileIdx, version.Torrent.Sources)
	spec.Name, spec.Season, spec.Episode = version.Filename, version.Torrent.Season, version.Torrent.Episode
	spec.Title, spec.Year = version.Torrent.Title, version.Torrent.Year
	return spec, err
}

// torrentHeaders bounds the wait for a torrent's file to open, past the
// engine's own bound on its start.
const torrentHeaders = torrent.StartTimeout + 15*time.Second

// pieceWait is how long a read of a torrent waits for a piece before it is
// taken as stalled: the engine's (see torrent.Engine.PieceTimeout), or
// torrent.PieceTimeout without one.
func (s *Service) pieceWait() time.Duration {
	if s.torrents == nil {
		return torrent.PieceTimeout
	}
	return s.torrents.PieceTimeout()
}

// TorrentPlayCheck is how often a wait for a torrent past its start and a
// piece looks whether the torrent still receives its pieces (see
// TorrentReceiving).
const TorrentPlayCheck = 5 * time.Second

// errTorrentSlow reports a torrent whose pieces did not come in time for
// a play: it received none for a piece's wait past its start, or it still
// had not sent what a play needs once the play's wait ran out (see
// TorrentPlayMost). It did not start in time, as far as the play goes: the
// next play tries it again (see TorrentUnstarted).
var errTorrentSlow = errors.New("the torrent's pieces did not come in time for the play")

// TorrentPlayWait is how long a play waits for the torrent versions it
// tries: their start, then a piece. A torrent version whose analysis takes
// longer is passed over, unless its torrent keeps receiving its pieces
// (see TorrentReceiving), and goes on being analyzed for the next play
// (see TorrentUnstarted). 0 without torrents.
func (s *Service) TorrentPlayWait() time.Duration {
	if s.torrents == nil {
		return 0
	}
	return s.torrents.StartTimeout() + s.torrents.PieceTimeout()
}

// TorrentPlayMost bounds how long a play waits for a torrent version whose
// torrent keeps receiving its pieces: twice its start and a piece's wait,
// 3 minutes by default, for its analysis and the read of its index over a
// slow swarm. The web client sets no time limit on PlaybackInfo, nor do
// Traefik and Caddy by default; nginx's default (proxy_read_timeout, 60
// seconds) is below the start's wait already. The analysis's and the
// index's waits for the torrent follow it (see torrentPatience). 0
// without torrents.
func (s *Service) TorrentPlayMost() time.Duration {
	return 2 * s.TorrentPlayWait()
}

// torrentPatience returns ctx, canceled with errTorrentSlow once a wait
// for the torrent of version begun now is over (see torrentWaited): a read
// of it waits as the play does. stop ends the watch.
func (s *Service) torrentPatience(ctx context.Context, version library.Version) (patient context.Context, stop func()) {
	patient, cancel := context.WithCancelCause(ctx)
	if s.torrents == nil {
		return patient, func() { cancel(nil) }
	}
	started, most := time.Now(), s.TorrentPlayMost()
	go func() {
		// A panic of the watch, of what reads the torrent's state, ends
		// the wait at once with it, logged with its stack.
		var err error
		defer func() {
			if err != nil {
				cancel(err)
			}
		}()
		defer s.panicked(&err, "Watching a torrent's wait ended on a panic", "addon", version.AddonLog)
		timer := time.NewTimer(min(s.torrentGrace(), most))
		defer timer.Stop()
		for {
			select {
			case <-patient.Done():
				return
			case <-timer.C:
			}
			if s.torrentWaited(version, started) {
				cancel(errTorrentSlow)
				return
			}
			timer.Reset(min(TorrentPlayCheck, most-time.Since(started)))
		}
	}()
	return patient, func() { cancel(nil) }
}

// torrentGrace is how long a wait for a torrent goes on before it looks
// whether the torrent receives its pieces: its start, then a piece's wait
// and a half, 105 seconds by default.
func (s *Service) torrentGrace() time.Duration {
	return s.torrents.StartTimeout() + s.torrents.PieceTimeout()*3/2
}

// torrentWaited reports whether a wait for the torrent of version begun at
// since is over, as a play's is: at TorrentPlayMost, or past torrentGrace
// once the torrent receives nothing (see TorrentReceiving). Always without
// torrents.
func (s *Service) torrentWaited(version library.Version, since time.Time) bool {
	if s.torrents == nil {
		return true
	}
	waited := time.Since(since)
	return waited >= s.TorrentPlayMost() || waited >= s.torrentGrace() && !s.TorrentReceiving(version)
}

// TorrentReceiving reports whether the torrent of a torrent version
// receives its pieces: a byte of them arrived within a piece's wait, the
// time a read waits before it is taken as stalled (see pieceWait), or its
// route, found down within a piece's wait, is still within its grace (see
// torrent.Engine.Received).
func (s *Service) TorrentReceiving(version library.Version) bool {
	if version.Torrent == nil || s.torrents == nil {
		return false
	}
	hash, err := torrent.ParseHash(version.Torrent.InfoHash)
	if err != nil {
		return false
	}
	return time.Since(s.torrents.Received(hash)) < s.torrents.PieceTimeout()
}

// TorrentProgress tells how the start of a torrent version's torrent goes
// (see torrent.Engine.Progress); false for a link, or a torrent that does
// not run.
func (s *Service) TorrentProgress(version library.Version) (torrent.Progress, bool) {
	if version.Torrent == nil || s.torrents == nil {
		return torrent.Progress{}, false
	}
	hash, err := torrent.ParseHash(version.Torrent.InfoHash)
	if err != nil {
		return torrent.Progress{}, false
	}
	return s.torrents.Progress(hash)
}

// TorrentUnstarted reports whether err tells of a torrent that could not
// start: its route cannot carry it, torrents are off, no peer sent it in
// time, or as many torrents run as Torrents at once allows. It may play later: a play finding nothing else answers that
// the title cannot be played now, rather than that it suits no app.
func TorrentUnstarted(err error) bool {
	var unstarted *torrent.StartError
	return torrent.RouteFailure(err) || errors.As(err, &unstarted) || errors.Is(err, errNoTorrents) || errors.Is(err, torrent.ErrAtCap) ||
		errors.Is(err, source.ErrStalled) || errors.Is(err, errTorrentSlow)
}

// Unstarted reports whether a version is kept as failed for a torrent
// that could not start (see TorrentUnstarted).
func (s *Service) Unstarted(version accounts.ID) bool {
	failure, failed := s.failedLately(version)
	return failed && TorrentUnstarted(failure.err)
}

// routeCheck bounds the check of the torrents' route before a read.
const routeCheck = 10 * time.Second

// torrentReady reports why the torrent of version cannot play now, nil
// when it can: a torrent version is skipped meanwhile, as one that cannot
// be read, without that counting as its failure. A torrent that runs can
// at once: it watches its route itself, and plays on through an outage
// (see torrent.Engine.ReadyFor).
func (s *Service) torrentReady(version library.Version) error {
	if s.torrents == nil {
		return errNoTorrents
	}
	ctx, cancel := context.WithTimeout(context.Background(), routeCheck)
	defer cancel()
	hash, err := torrent.ParseHash(version.Torrent.InfoHash)
	if err != nil {
		return s.torrents.Ready(ctx)
	}
	return s.torrents.ReadyFor(ctx, hash)
}

// TorrentAdmitted reports why a torrent version cannot start now:
// torrent.ErrAtCap when its torrent does not run and as many others run
// as Torrents at once allows; nil otherwise, and for a link.
func (s *Service) TorrentAdmitted(version library.Version) error {
	if version.Torrent == nil || s.torrents == nil {
		return nil
	}
	hash, err := torrent.ParseHash(version.Torrent.InfoHash)
	if err != nil {
		return nil
	}
	return s.torrents.Admits(hash)
}

// TorrentAdmittedWithin is TorrentAdmitted, waiting at most wait, or until
// ctx is done, for the torrents running to make room (see
// torrent.Engine.AdmitsWithin).
func (s *Service) TorrentAdmittedWithin(ctx context.Context, version library.Version, wait time.Duration) error {
	if version.Torrent == nil || s.torrents == nil {
		return nil
	}
	hash, err := torrent.ParseHash(version.Torrent.InfoHash)
	if err != nil {
		return nil
	}
	return s.torrents.AdmitsWithin(ctx, hash, wait)
}

// ErrTorrentIdle reports background work on a torrent's file no playback
// reads now: only a playback joins a torrent's swarm, so the version is
// read once played. It is not the version's failure.
var ErrTorrentIdle = errors.New("a torrent's file is read only while it plays")

// idleTorrent reports background work on a torrent's file whose swarm no
// playback joined.
func (s *Service) idleTorrent(ctx context.Context, version library.Version) bool {
	if version.Torrent == nil || !background(ctx) {
		return false
	}
	hash, err := torrent.ParseHash(version.Torrent.InfoHash)
	return err != nil || s.torrents == nil || !s.torrents.Running(hash)
}

// OpenSource opens a version's source as playback reads it, through the
// shared cache, renewing its link when it expires. The caller releases it.
func (s *Service) OpenSource(version library.Version) *source.Source {
	return s.open(version)
}

// CachedSource reads what the shared cache holds of a version's source,
// with no request; false when it holds nothing of it.
func (s *Service) CachedSource(version library.Version) (source.Cached, bool) {
	return s.sources.Cached(version.ID)
}

// Signer returns the service's grant signer.
func (s *Service) Signer() Signer {
	return s.signer
}

// analysisOf reads a version's analysis, as listings read it (see
// database.Listing).
var analysisOf = database.Listing("SELECT analysis FROM media_analyses WHERE version_id = $1")

// analysesOf reads the analyses of versions, as listings read them (see
// AnalyzedAhead).
var analysesOf = database.Listing("SELECT version_id, analysis FROM media_analyses WHERE version_id = ANY($1::uuid[])")

// unanalyzedAheadKey holds the versions a listing found no analysis of in
// the database (see AnalyzedAhead).
type unanalyzedAheadKey struct{}

// AnalyzedAhead reads, in one statement, the analyses of versions, the
// versions a listing shows, that are not kept in memory, as Analyzed
// would read each of them: those found are kept in memory; the context
// returned holds those the database has none of, which Analyzed then does
// not look for again under it. A failure leaves each version to be read
// on its own.
func (s *Service) AnalyzedAhead(ctx context.Context, versions []accounts.ID) context.Context {
	versions = slices.DeleteFunc(slices.Clone(versions), func(version accounts.ID) bool {
		_, kept := s.analyses.Get(version)
		return kept
	})
	if len(versions) == 0 {
		return ctx
	}
	rows, err := s.db.Query(ctx, analysesOf, versions)
	if err != nil {
		if ctx.Err() == nil {
			s.logger.Warn("Reading media analyses failed", "error", err)
		}
		return ctx
	}
	unanalyzed := make(map[accounts.ID]bool, len(versions))
	for _, version := range versions {
		unanalyzed[version] = true
	}
	var (
		version accounts.ID
		data    []byte
	)
	if _, err := pgx.ForEachRow(rows, []any{&version, &data}, func() error {
		delete(unanalyzed, version)
		var analysis media.Analysis
		if json.Unmarshal(data, &analysis) == nil {
			s.analyses.Put(version, analysis)
		}
		return nil
	}); err != nil {
		if ctx.Err() == nil {
			s.logger.Warn("Reading media analyses failed", "error", err)
		}
		return ctx
	}
	return context.WithValue(ctx, unanalyzedAheadKey{}, unanalyzed)
}

// Analyzed returns the analysis of a version if it was analyzed before.
func (s *Service) Analyzed(ctx context.Context, version accounts.ID) (media.Analysis, bool) {
	if analysis, ok := s.analyses.Get(version); ok {
		return analysis, true
	}
	if unanalyzed, _ := ctx.Value(unanalyzedAheadKey{}).(map[accounts.ID]bool); unanalyzed[version] {
		return media.Analysis{}, false
	}
	var data []byte
	err := s.db.QueryRow(ctx, analysisOf, version).Scan(&data)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			s.logger.Warn("Reading a media analysis failed", "error", err)
		}
		return media.Analysis{}, false
	}
	var analysis media.Analysis
	if err := json.Unmarshal(data, &analysis); err != nil {
		return media.Analysis{}, false
	}
	s.analyses.Put(version, analysis)
	return analysis, true
}

// Analyze returns what ffprobe finds in a version, analyzing it on its
// first use. A version that cannot be analyzed is not tried again for a
// while, unless its host held the reads back (see rateLimited). The
// keyframe index of a Matroska file is read meanwhile, as an HLS play
// reads it next (see indexAhead). An analysis for a playback, ctx not
// marked Background, reads its source as a playback, even when it joins
// one started in the background; a torrent's playback joins its swarm
// before anything reads it, the index read ahead included, and lists the
// subtitle files inside its torrent at its first play (see
// listTorrentSubtitles). A version read from its input is analyzed there
// (see LocalInputs).
func (s *Service) Analyze(ctx context.Context, version library.Version) (media.Analysis, error) {
	if version.Torrent != nil {
		// Over a route that cannot carry it, a torrent's file is not read:
		// it plays again once the route is back. Nor while as many torrents
		// run as the settings allow: it plays once one stops. A torrent
		// that runs plays on through an outage of its route.
		if err := s.torrentReady(version); err != nil {
			return media.Analysis{}, err
		}
		if err := s.TorrentAdmitted(version); err != nil {
			return media.Analysis{}, err
		}
	}
	if analysis, ok := s.Analyzed(ctx, version.ID); ok {
		if err := s.listTorrentSubtitles(ctx, version); err != nil {
			// The torrent's files are waited for as its stream would wait
			// for them: a torrent that did not start does not play now.
			s.fail(version, err)
			return media.Analysis{}, err
		}
		return analysis, nil
	}
	if err := ctx.Err(); err != nil {
		// Its caller stopped waiting before it started, as a play decided
		// without it: it runs all the same, alone (see alone).
		s.alone(ctx, func(ctx context.Context) { _, _ = s.Analyze(ctx, version) })
		return media.Analysis{}, err
	}
	if s.ReadsInput(version) {
		return s.analyzeInput(ctx, version)
	}
	if s.idleTorrent(ctx, version) {
		return media.Analysis{}, ErrTorrentIdle
	}
	if version.Torrent != nil && !background(ctx) {
		src := s.open(version)
		defer src.Release()
		defer src.Urge()()
	}
	if _, failed := s.failedLately(version.ID); !failed {
		s.indexAhead(version)
	}
	analysis, err := s.analyze(ctx, version, media.Prober.Probe)
	if err == nil {
		if err := s.listTorrentSubtitles(ctx, version); err != nil {
			s.logger.Info("The files of a torrent could not be listed", "addon", version.AddonLog, "error", err)
		}
	}
	return analysis, err
}

// analyze is Analyze, the version read with probe. ffprobe is stopped as
// soon as the version's source fails, rather than left to its deadline,
// and the source's failure is the analysis's: what is kept as the
// version's failure tells what its host answered. A version that holds
// one of its source's connections takes it meanwhile (see Hold): the
// source's connections all in use fail the analysis, which is not kept as
// the version's failure.
func (s *Service) analyze(ctx context.Context, version library.Version, probe func(media.Prober, context.Context, string) (media.Analysis, error)) (media.Analysis, error) {
	if analysis, ok := s.Analyzed(ctx, version.ID); ok {
		return analysis, nil
	}
	if err := ctx.Err(); err != nil {
		s.alone(ctx, func(ctx context.Context) { _, _ = s.analyze(ctx, version, probe) })
		return media.Analysis{}, err
	}
	if failure, failed := s.failedLately(version.ID); failed {
		return media.Analysis{}, failure.err
	}
	if s.idleTorrent(ctx, version) {
		return media.Analysis{}, ErrTorrentIdle
	}
	release, err := s.Hold(ctx, version)
	if err != nil {
		return media.Analysis{}, err
	}
	defer release()
	if !background(ctx) {
		src := s.open(version)
		defer src.Release()
		defer src.Urge()()
	}
	result, err := s.sharedRead(ctx, "analyze "+version.ID.String(), version, func() (any, error) {
		// Requests for the version share this analysis, and it is kept: it
		// runs to the end, and is saved, even once the request that started
		// it is canceled, as when an app stops waiting. Started for a
		// playback, it reads its source as a playback to its end, those
		// waiting for it gone or not: a torrent stays joined meanwhile.
		ctx := context.WithoutCancel(ctx)
		release, held := s.Hold(ctx, version)
		if held != nil {
			return nil, held
		}
		defer release()
		if !background(ctx) {
			src := s.open(version)
			defer src.Release()
			defer src.Urge()()
		}
		// ffprobe reads through the source cache, so that confined sources
		// stay confined, required headers are sent, and what it reads is
		// kept for playback. In the background, as ahead of a play, what
		// it reads alone is fetched, nothing ahead of it: the play may
		// never come, or choose another version. A torrent's file is read
		// ahead as it plays, its swarm joined.
		src := s.open(version)
		defer src.Release()
		register := s.loopback.register
		if background(ctx) && version.Torrent == nil {
			register = s.loopback.registerAsked
		}
		target, release := register(version, src)
		defer release()
		// A track's DASH manifest is read as it plays (see audioInput): at
		// the live stream's address, where the loopback interface rewrites
		// it.
		manifest := version.Audio != nil && version.Audio.Manifest == "dash"
		if manifest {
			var free func()
			target, free = s.loopback.registerLive(version)
			defer free()
		}
		started := time.Now()
		probing, stop := context.WithCancel(ctx)
		failed := src.Failed()
		go func() {
			defer s.logPanic("Watching a source's failure ended on a panic")
			select {
			case <-failed:
				stop()
			case <-probing.Done():
			}
		}()
		var analysis media.Analysis
		var err error
		if version.HoldsConnection {
			err = notPlaylist(probing, src)
		}
		reading, prober := probing, s.ffprobe()
		if version.Torrent != nil {
			// A torrent's swarm takes longer to start than ffprobe's timeout
			// allows, and may send slowly: the analysis waits for it as the
			// play does, its first bytes first, its size known or not, as
			// when a read of it stalled before, then what ffprobe reads.
			var patient func()
			reading, patient = s.torrentPatience(probing, version)
			defer patient()
			prober.Timeout = max(prober.Timeout, s.TorrentPlayMost())
			if _, err = src.ReadAt(reading, make([]byte, 1), 0); errors.Is(err, io.EOF) {
				err = nil
			}
		}
		if err == nil {
			// ffprobe reads a playlist as one only where Polyfin found one,
			// which the loopback interface then rewrites (see servePlaylist),
			// within the time ffprobe has; a torrent's file never is one.
			switch {
			case manifest:
				prober.Reads = s.loopback.manifestAt(target)
			case version.Torrent == nil:
				sniffed := time.Now()
				sniffing, cancel := context.WithTimeout(reading, prober.Timeout)
				if startsPlaylist(sniffing, src) {
					prober.Reads = media.Playlist
				}
				cancel()
				prober.Timeout -= time.Since(sniffed)
			}
			analysis, err = probe(prober, reading, target)
		}
		stop()
		if err != nil {
			if failure := failureOf(src, failed); failure != nil {
				err = failure
			} else if cause := context.Cause(reading); errors.Is(cause, errTorrentSlow) {
				err = cause
			} else if errors.Is(err, media.ErrUnreadable) && version.Torrent == nil {
				err = answeredWith(ctx, src, err)
			} else if errors.Is(err, context.DeadlineExceeded) && version.Torrent == nil && s.sources.Answered(version.ID, version.URL).IsZero() {
				// The analysis's own time, which may be shorter than the
				// wait for the source's headers, ran out before a link that
				// never answered sent them: slow, as if they had not come in
				// time (see slow). The error stays ffprobe's for rateLimited.
				err = fmt.Errorf("%w: %w", err, source.ErrNoAnswer)
			}
		}
		if err == nil && standIn(analysis, version) {
			err = standInError(analysis, version)
		}
		if err != nil {
			if !rateLimited(src, started, err) {
				s.fail(version, err)
			}
			return nil, err
		}
		if prober.Reads == media.Playlist && HLS(analysis) {
			analysis.Bitrate = playlistBitrate(ctx, src, analysis)
		}
		if analysis.Size == 0 {
			analysis.Size = version.Size
		}
		// A replay's MPEG-TS file, read from an IPTV archive that tells not
		// its length, lasts as long as its programme.
		if analysis.Duration <= 0 && version.HoldsConnection && version.Runtime > 0 && transportStream(analysis) {
			analysis.Duration = version.Runtime
		}
		return s.keepAnalysis(ctx, version, analysis, started), nil
	})
	if err != nil {
		return media.Analysis{}, err
	}
	return result.(media.Analysis), nil
}

// OnAnalyzed has analyzed told each version analyzed, once its analysis
// is kept: the tracks item details list for it may have changed. analyzed
// runs on the goroutine that analyzed it, so it must return quickly.
func (s *Service) OnAnalyzed(analyzed func(version library.Version)) {
	s.analyzed.Store(&analyzed)
}

// keepAnalysis saves and remembers the analysis of a version, started at
// a time, tells it (see OnAnalyzed), and returns it.
func (s *Service) keepAnalysis(ctx context.Context, version library.Version, analysis media.Analysis, started time.Time) media.Analysis {
	data, err := json.Marshal(analysis)
	if err == nil {
		_, err = s.db.Exec(ctx, `INSERT INTO media_analyses (version_id, analysis) VALUES ($1, $2)
			ON CONFLICT (version_id) DO UPDATE SET analysis = excluded.analysis, analyzed_at = now()`, version.ID, data)
	}
	if err != nil {
		s.logger.Warn("Saving a media analysis failed", "error", err)
	}
	s.analyses.Put(version.ID, analysis)
	s.logger.Debug("Analyzed a version", "addon", version.AddonLog, "duration", time.Since(started))
	// A file with video and no audio plays silent everywhere: said once
	// per version, for a user who reports it to tell the file from a play.
	video := slices.ContainsFunc(analysis.Streams, func(s media.Stream) bool { return s.Type == "video" && !s.AttachedPicture })
	audio := slices.ContainsFunc(analysis.Streams, func(s media.Stream) bool { return s.Type == "audio" })
	if video && !audio {
		if _, logged := s.silent.LoadOrStore(version.ID, struct{}{}); !logged {
			s.logger.Info("A version has no audio track", "version", version.Name, "addon", version.AddonLog, "tracks", len(analysis.Streams))
		}
	}
	if analyzed := s.analyzed.Load(); analyzed != nil {
		(*analyzed)(version)
	}
	return analysis
}

// notPlaylist fails with ErrPlaylistReplay when src starts as an HLS
// playlist does. A source that cannot be read is left to the analysis,
// which tells why.
func notPlaylist(ctx context.Context, src *source.Source) error {
	if startsPlaylist(ctx, src) {
		return ErrPlaylistReplay
	}
	return nil
}

// startsPlaylist reports whether src starts as an HLS playlist does, as
// the loopback interface tells one it rewrites (see servePlaylist); not
// when it cannot be read.
func startsPlaylist(ctx context.Context, src *source.Source) bool {
	head := make([]byte, 16)
	n, _ := src.ReadAt(ctx, head, 0)
	return bytes.HasPrefix(bytes.TrimPrefix(head[:n], []byte("\xef\xbb\xbf")), []byte("#EXTM3U"))
}

// playlistBitrate is the bitrate of a version that is an HLS playlist,
// analysis what ffprobe found in it (see media.VariantBitrate), with
// what the playlist, read again from src, tells beyond (see
// media.PlaylistBitrate): the AVERAGE-BANDWIDTH of the variant it plays,
// which FFmpeg does not read; or, of a media playlist whose tracks tell
// no bitrate, its segments' bytes over its duration. A playlist that
// cannot be read within answerRead leaves analysis's own.
func playlistBitrate(ctx context.Context, src *source.Source, analysis media.Analysis) int64 {
	video, ok := videoOf(analysis)
	if !ok || video.Variant == 0 && analysis.Bitrate > 0 {
		return analysis.Bitrate
	}
	ctx, cancel := context.WithTimeout(ctx, answerRead)
	defer cancel()
	size, err := src.Size(ctx)
	if err != nil || size <= 0 || size > maxPlaylist {
		return analysis.Bitrate
	}
	playlist := make([]byte, size)
	if n, err := src.ReadAt(ctx, playlist, 0); n < len(playlist) && err != nil {
		return analysis.Bitrate
	}
	if bitrate := media.PlaylistBitrate(playlist, video.Variant); bitrate > 0 {
		return bitrate
	}
	return analysis.Bitrate
}

// failureOf is why src failed, when failed, its Failed channel, closed.
func failureOf(src *source.Source, failed <-chan struct{}) error {
	select {
	case <-failed:
		if failure := src.Failure(); failure != nil {
			return failure
		}
		return source.ErrUnavailable
	default:
		return nil
	}
}

// answerRead bounds the read of a source's first bytes, which its
// analysis read already, to tell what it answered.
const answerRead = 2 * time.Second

// answered is an error of ffprobe that could not read a source, with what
// the source answered (see source.Reply): a web page, JSON, an empty
// answer, which tells why, where ffprobe only says the data is invalid.
type answered struct {
	err   error
	reply source.Reply
}

func (e answered) Error() string {
	message := e.err.Error()
	if rest, ok := strings.CutPrefix(message, media.ErrNotMedia.Error()+": "); ok {
		return media.ErrNotMedia.Error() + ": the source answered " + e.reply.String() + ": " + rest
	}
	return message + ", the source answered " + e.reply.String()
}

func (e answered) Unwrap() error { return e.err }

// answeredWith is err, of ffprobe that could not read src, with what src
// answered: its status, type and size, and what its first bytes look
// like, never the bytes themselves.
func answeredWith(ctx context.Context, src *source.Source, err error) error {
	ctx, cancel := context.WithTimeout(ctx, answerRead)
	defer cancel()
	head := make([]byte, source.ReplyHead)
	n, readErr := src.ReadAt(ctx, head, 0)
	switch {
	case n > 0 || errors.Is(readErr, io.EOF):
		head = head[:n]
	default:
		head = nil
	}
	return answered{err: err, reply: src.Reply(head)}
}

// rateLimited reports whether err, met reading src since a time, comes of
// its host's limits rather than of the file: the host asked to slow down
// (429, 503), or, for what is not the source's own failure, as an
// analysis out of time, the reads were held back meanwhile. A version is
// not kept as failed for it.
func rateLimited(src *source.Source, since time.Time, err error) bool {
	return errors.Is(err, source.ErrSlowDown) || !errors.Is(err, source.ErrUnavailable) && src.HeldBack(since)
}

// backgroundKey marks a context as background work's (see Background).
type backgroundKey struct{}

// Background marks ctx as the context of background work: reading ahead
// of a play to come, or analyzing a version a play may not choose. The
// sources it reads wait for their hosts' other connections, and give way
// to the playbacks' (see source.Source.Urge).
func Background(ctx context.Context) context.Context {
	return context.WithValue(ctx, backgroundKey{}, true)
}

// background reports whether ctx is background work's.
func background(ctx context.Context) bool {
	marked, _ := ctx.Value(backgroundKey{}).(bool)
	return marked
}

// alone runs analysis, an analysis whose caller stopped waiting before it
// started, as a play that decided without the version: it runs all the
// same, as the caller would have had it run, with ctx's values but not its
// end, under its own bounds, and no one waits for it. Run under the ended
// ctx, its lookups cut short would take it for one never made, and its
// failure would be kept.
func (s *Service) alone(ctx context.Context, analysis func(context.Context)) {
	go func() {
		defer s.logPanic("An analysis no one waits for ended on a panic")
		analysis(context.WithoutCancel(ctx))
	}()
}

// logPanic, deferred at the top of a goroutine no one waits for, logs a
// panic of it, of what reads a file or its index, as msg with args and
// its stack, and lets the goroutine end: the server goes on.
func (s *Service) logPanic(msg string, args ...any) {
	if cause := recover(); cause != nil {
		s.logger.Error(msg, append(args, "panic", fmt.Sprint(cause), "stack", string(debug.Stack()))...)
	}
}

// panicked, deferred at the top of a goroutine whose waiter takes its
// error, logs a panic of it, of what reads a source, as msg with args and
// its stack, and has err report it (errSharedPanicked): the waiter fails
// as on a read that failed, and the server goes on.
func (s *Service) panicked(err *error, msg string, args ...any) {
	if cause := recover(); cause != nil {
		s.logger.Error(msg, append(args, "panic", fmt.Sprint(cause), "stack", string(debug.Stack()))...)
		*err = fmt.Errorf("%w: %v", errSharedPanicked, cause)
	}
}

// shared runs fn once for the requests asking the same key at once, as
// singleflight does, but a request whose ctx ends stops waiting for it:
// a play that gave up leaves no goroutine behind, while fn runs to its end
// for those still waiting and for the next play, within its own bound.
func (s *Service) shared(ctx context.Context, key string, fn func() (any, error)) (any, error) {
	select {
	case result := <-s.doShared(key, fn):
		return result.Val, result.Err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// errSharedPanicked reports work shared by requests that ended on a panic.
var errSharedPanicked = errors.New("the work ended on a panic")

// doShared is the flight's DoChan for key, fn run once for those asking
// at once. fn runs in no request's handler, which would recover a panic
// of it: such a panic, of what reads a file or its index, is the error
// every waiter gets instead, logged once with its stack, and the server
// goes on. The next request runs fn again.
func (s *Service) doShared(key string, fn func() (any, error)) <-chan singleflight.Result {
	return s.flight.DoChan(key, func() (val any, err error) {
		defer func() {
			if cause := recover(); cause != nil {
				s.logger.Error("Work shared by requests ended on a panic", "work", key, "panic", fmt.Sprint(cause),
					"stack", string(debug.Stack()))
				val, err = nil, fmt.Errorf("%w: %v", errSharedPanicked, cause)
			}
		}()
		return fn()
	})
}

// sharedRead is shared for a read of version's file that waits for its
// torrent as a play does (see torrentPatience). That wait begins with the
// read, which later requests join: when it gives up on the torrent, a
// request whose own wait, begun as it asked, is not over (see
// torrentWaited) is not handed a verdict on an earlier request's wait, as
// a play asked just as the previous one gave up, and the file is read
// again for it.
func (s *Service) sharedRead(ctx context.Context, key string, version library.Version, fn func() (any, error)) (any, error) {
	asked := time.Now()
	for {
		result, err := s.shared(ctx, key, fn)
		if !errors.Is(err, errTorrentSlow) || s.torrentWaited(version, asked) {
			return result, err
		}
	}
}

// Error clips: a debrid service answers a release it does not hold, or
// failed to fetch, with a short video saying so. Told from the title by
// its length, against the title's runtime; or, the runtime unknown, by its
// file, too small for a video and far under the release its addon
// announced: a clip under clipLongest, whose file is at most clipLargest
// and under a tenth of the size announced. The bounds are the host error
// files' (see source.ErrorFiles), which no analyzed video was under: such
// an answer for a single release is no coincidence once it is a clip.
const (
	clipLongest = 2 * time.Minute
	clipLargest = 50_000_000
)

// standIn reports whether an analysis of version is of a clip standing in
// for the title (see ErrStandIn): under a tenth of its runtime, which
// leaves room for runtimes that addons round or give per series rather
// than per episode; or an error clip far smaller than the release its
// addon announced (see clipLongest).
func standIn(analysis media.Analysis, version library.Version) bool {
	switch {
	case analysis.Duration <= 0:
		return false
	case version.Runtime > 0 && analysis.Duration*10 < version.Runtime:
		return true
	}
	return analysis.Duration < clipLongest && analysis.Size > 0 && analysis.Size <= clipLargest && analysis.Size*10 < version.Size
}

// standInError tells why an analysis of version is taken for a clip (see
// standIn).
func standInError(analysis media.Analysis, version library.Version) error {
	if version.Runtime > 0 && analysis.Duration*10 < version.Runtime {
		return fmt.Errorf("%w: %s long, where the title lasts %s", ErrStandIn, analysis.Duration.Round(time.Second), version.Runtime)
	}
	return fmt.Errorf("%w: %s long, a file of %d bytes, where its addon announced %d", ErrStandIn, analysis.Duration.Round(time.Second),
		analysis.Size, version.Size)
}

// Failed reports whether a version recently failed to be analyzed or
// reached.
func (s *Service) Failed(version accounts.ID) bool {
	_, failed := s.failedLately(version)
	return failed
}

// Failure is why a version recently failed to be analyzed or reached, nil
// when it did not (see Failed).
func (s *Service) Failure(version accounts.ID) error {
	failure, failed := s.failedLately(version)
	if !failed {
		return nil
	}
	return failure.err
}

// versionFailure is why a version could not be analyzed or reached, the
// addon that listed it and its item, and until when it is kept, zero for
// failureTTL (see fail).
type versionFailure struct {
	addon, item accounts.ID
	err         error
	until       time.Time
}

// failedLately is why a version recently failed to be analyzed or
// reached, while it is kept (see fail).
func (s *Service) failedLately(version accounts.ID) (versionFailure, bool) {
	failure, failed := s.failures.Get(version)
	if !failed || !failure.until.IsZero() && !s.now().Before(failure.until) {
		return versionFailure{}, false
	}
	return failure, true
}

// fail keeps err as why a version could not be analyzed or reached: it is
// not tried again for failureTTL, or slowFailureTTL when its source only
// sent no headers in time and never answered (see slow), or answered an
// error file (see source.ErrErrorFile), unless its addon changes or its
// item is tried again (see Retry and RetryItem), or its host answered an
// error file for it and answers its files again (see retryRefused). The
// short clip a link answered in place of the title (see ErrStandIn) is
// not kept either: tried again, the version asks its host anew, rather
// than reading the clip from the source cache.
func (s *Service) fail(version library.Version, err error) {
	if passing(version, err) {
		return
	}
	failure := versionFailure{addon: version.Origin.Addon, item: version.Item, err: err}
	if slow(err) && s.sources.Answered(version.ID, version.URL).IsZero() || errors.Is(err, source.ErrErrorFile) {
		failure.until = s.now().Add(slowFailureTTL)
	}
	if errors.Is(err, ErrStandIn) && version.Torrent == nil {
		s.sources.Forget(version.ID)
	}
	s.failures.Put(version.ID, failure)
}

// slow reports whether err, met reading a version, tells of a source that
// sent no headers in time: its host is slow, not the version broken, when
// that was its first answer awaited. Some hosts answer only once a remote
// service prepared the file, which the first request has it start, as an
// addon resolving a link through a service that fetches the file does:
// half a minute to a minute and a half later, the file plays. Such a
// failure of a link that never answered is kept for slowFailureTTL only
// (see fail). A host that answered the file, then stopped answering as it
// was read, as after a stall, is not preparing it: kept for failureTTL,
// as a host that refuses the file, answers another size, or sends what is
// no video. An error file, too small for a video, is kept for
// slowFailureTTL, as a host that prepares the file may answer one
// meanwhile (see source.ErrErrorFile).
func slow(err error) bool {
	return errors.Is(err, source.ErrNoAnswer)
}

// dialFailed reports whether err tells of a connection to the host that
// could not be made, as before any request is sent.
func dialFailed(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// retryRefused forgets the failures of the versions whose sources were
// refused for the error file their host answered, now that it answers its
// files: they are tried again at once, rather than after failureTTL (see
// source.Cache.OnRecovered).
func (s *Service) retryRefused(versions []accounts.ID) {
	for _, id := range versions {
		s.failures.Delete(id)
	}
}

// ErrorFile is the error file the host of a version answers instead of
// its file, if any (see source.Cache.ErrorFileOf).
func (s *Service) ErrorFile(version library.Version) (source.ErrorFile, bool) {
	if version.Torrent != nil {
		return source.ErrorFile{}, false
	}
	return s.sources.ErrorFileOf(version.ID, version.URL)
}

// passing reports whether err, met reading a version, tells of the moment
// rather than of the version: the torrents' route failed, or as many
// torrents ran as the settings allow, or the version's torrent did not
// send its pieces in time: its swarm sent nothing for a while, or too
// slowly for the play, or a read's own time ran out over it, or it was
// read while no playback played it. The version plays once that changes:
// what failed so is not remembered as its failure, and the next play tries
// it again. A torrent that never started (torrent.StartError) is the
// version's failure.
func passing(version library.Version, err error) bool {
	if errors.Is(err, source.ErrConnectionQuota) || errors.Is(err, ErrSlotsInUse) {
		return true
	}
	if torrent.RouteFailure(err) || errors.Is(err, torrent.ErrAtCap) {
		return true
	}
	return version.Torrent != nil && (errors.Is(err, source.ErrStalled) || errors.Is(err, errTorrentSlow) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrTorrentIdle) || errors.Is(err, torrent.ErrNotPlaying))
}

// Retry forgets the failures of the versions an addon listed, so that they
// are tried again at once: those of a local folder whose address,
// credentials or host key changed, which may have failed only for them.
func (s *Service) Retry(addon accounts.ID) {
	s.failures.DeleteFunc(func(_ accounts.ID, failure versionFailure) bool { return failure.addon == addon })
}

// RetryItem forgets the failures of the versions an addon listed for an
// item, so that they are tried again at once: those of a channel of an
// IPTV source whose streams an administrator asked to try again.
func (s *Service) RetryItem(addon, item accounts.ID) {
	s.failures.DeleteFunc(func(_ accounts.ID, failure versionFailure) bool {
		return failure.addon == addon && failure.item == item
	})
}

// RetryVersion forgets that a version failed lately, so that it is tried
// again at once, its source's cooldown included: an administrator asked to
// analyze it now.
func (s *Service) RetryVersion(version library.Version) {
	if _, failed := s.failedLately(version.ID); !failed {
		return
	}
	s.failures.Delete(version.ID)
	src := s.open(version)
	src.Retry()
	src.Release()
}

// RetryUnstarted forgets that a torrent version did not start (see
// Unstarted), so that it is tried again at once, its source's cooldown
// included: a user picked it. Other failures stay.
func (s *Service) RetryUnstarted(version library.Version) {
	if version.Torrent == nil || !s.Unstarted(version.ID) {
		return
	}
	s.failures.Delete(version.ID)
	src := s.open(version)
	src.Retry()
	src.Release()
}

// ffprobe is the prober, an analysis bounded by the settings' timeout when
// it starts: a change applies to the next analysis.
func (s *Service) ffprobe() media.Prober {
	prober := s.prober
	prober.Timeout = time.Duration(s.settings().AnalysisTimeout) * time.Second
	return prober
}

// Delivery is how a version's bytes reach a player.
type Delivery struct {
	// Relay sends the bytes through Polyfin even when the player could
	// fetch the source itself.
	Relay bool
	// ContentType, when set, replaces the source's.
	ContentType string
	// Attachment, when set, is the name of the file the bytes are saved
	// as: the player downloads them. A player sent to the source gets the
	// name too, though the source's answer decides there.
	Attachment string
	// Link names the files an HLS playlist the version answers refers to,
	// given each address and the name to give its file, for a player the
	// playlist is relayed to: Polyfin's addresses, which relay the files
	// with the headers the source needs (see ServeLive). Without it, a
	// playlist is relayed as it is.
	Link func(target, name string) string
}

// Serve answers a player's request for a version's bytes. The player is
// redirected to the source when it can fetch it itself: the source needs
// no headers, is on a public address, and answers now. Otherwise, or when
// the delivery says so, Polyfin relays the bytes, as it always does those
// of a version that holds one of its source's connections (see Hold), and
// to a browser that opens the address as a page (see navigation). An
// expired link is renewed once. A version that is not one file is refused
// with ErrNoFile.
func (s *Service) Serve(w http.ResponseWriter, r *http.Request, version library.Version, delivery Delivery) error {
	if s.ReadsInput(version) {
		http.Error(w, "not one file", http.StatusNotFound)
		return ErrNoFile
	}
	if !delivery.Relay && s.Redirects(r, version) {
		current, err := s.check(r.Context(), version)
		if err != nil {
			http.Error(w, "source unavailable", http.StatusBadGateway)
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		setAttachment(w, delivery.Attachment)
		http.Redirect(w, r, current.URL, http.StatusFound)
		return nil
	}
	return s.relay(w, r, version, delivery)
}

// Redirects reports whether Serve sends a player asking r for version to
// its source, unless the delivery asks to relay it: the source needs no
// headers, holds no connection, is no torrent, is on a public address,
// and the request is not a browser opening the address as a page.
func (s *Service) Redirects(r *http.Request, version library.Version) bool {
	return !commercialSource(version) && !s.ReadsInput(version) && !navigation(r) && !version.HoldsConnection && version.Torrent == nil && len(version.Headers) == 0 &&
		s.public(r.Context(), version.URL)
}

// navigation reports whether a browser asks for an address as a page, a
// link followed or an address typed, rather than a player or a <video>
// element as media: its Fetch metadata say so. A navigation is never
// redirected to the address a source chose: the link is one of Polyfin's.
func navigation(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Mode") == "navigate" || r.Header.Get("Sec-Fetch-Dest") == "document"
}

// setAttachment names the file an answer saves as, the way Jellyfin
// (ASP.NET) does: an ASCII name, quoted unless it is a token, for old
// clients, with other characters as underscores, and the exact name
// encoded as RFC 8187 asks.
func setAttachment(w http.ResponseWriter, name string) {
	if name == "" {
		return
	}
	ascii := []byte(strings.Map(func(c rune) rune {
		if c > 0x7e || c < ' ' {
			return '_'
		}
		return c
	}, name))
	plain := string(ascii)
	if slices.ContainsFunc(ascii, func(c byte) bool { return !tokenByte(c) }) {
		plain = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(plain) + `"`
	}
	var encoded strings.Builder
	for _, c := range []byte(name) {
		if tokenByte(c) && c != '%' && c != '\'' && c != '*' {
			encoded.WriteByte(c)
		} else {
			fmt.Fprintf(&encoded, "%%%02X", c)
		}
	}
	w.Header().Set("Content-Disposition", "attachment; filename="+plain+"; filename*=UTF-8''"+encoded.String())
}

// tokenByte reports whether c may appear in an HTTP token.
func tokenByte(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0
}

// check makes sure a source answers before a player is sent to it, as some
// players give up on the first failure, and returns the version with the
// link that answered. A source that answered the server's own reads at
// that link lately, as PlaybackInfo's analysis, is not asked again. A
// link that could not be renewed, or a host asking to slow down (429,
// 503), is not kept as the file's failure: that tells nothing of the file.
// Nor is, for long, a host that sent no headers within checkTimeout (see
// slow).
func (s *Service) check(ctx context.Context, version library.Version) (library.Version, error) {
	if _, ok := s.live.Get(version.ID); ok {
		return version, nil
	}
	if answered := s.sources.Answered(version.ID, version.URL); time.Since(answered) < liveTTL {
		return version, nil
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	status, err := s.firstByte(ctx, version)
	if err == nil && expired(status) && s.renew != nil {
		fresh, renewErr := s.renew(ctx, version)
		if renewErr != nil {
			return library.Version{}, fmt.Errorf("%w: HTTP %d, and the link could not be renewed: %v", ErrSourceUnavailable, status, renewErr)
		}
		version = fresh
		status, err = s.firstByte(ctx, version)
	}
	if err == nil && status != http.StatusOK && status != http.StatusPartialContent {
		err = fmt.Errorf("%w: HTTP %d", ErrSourceUnavailable, status)
		if status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable {
			return library.Version{}, err
		}
	}
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() != nil && !dialFailed(err) {
		// The request was sent, and no headers came within the check's
		// time. A host that could not be reached is no slow one.
		err = fmt.Errorf("%w: %w", ErrSourceUnavailable, source.ErrNoAnswer)
	}
	if err != nil {
		s.fail(version, err)
		return library.Version{}, err
	}
	s.live.Put(version.ID, struct{}{})
	return version, nil
}

// firstByte asks a source for its first byte and returns the status.
func (s *Service) firstByte(ctx context.Context, version library.Version) (int, error) {
	header := http.Header{"Range": {"bytes=0-0"}}
	for name, value := range version.RequestHeaders() {
		header.Set(name, value)
	}
	response, err := s.openVersion(ctx, version, http.MethodGet, version.URL, header, version.Confined)
	if err != nil {
		return 0, err
	}
	response.Body.Close()
	return response.StatusCode, nil
}

// public reports whether every address of the URL's host is public, so that
// a player outside the server's network can reach it.
func (s *Service) public(ctx context.Context, raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	if ip, err := netip.ParseAddr(host); err == nil {
		return publicAddress(ip)
	}
	if public, ok := s.hosts.Get(host); ok {
		return public
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return false
	}
	public := len(addresses) > 0
	for _, ip := range addresses {
		public = public && publicAddress(ip)
	}
	s.hosts.Put(host, public)
	return public
}

var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedAddressSpace.Contains(ip)
}
