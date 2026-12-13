package playback

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/container"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/source"
	"github.com/moodiness/polyfin/internal/subtitles"
)

// Subtitle tracks read whole through a version's Matroska index.
//
// Some apps, jellyfin-web first, take subtitles only as files they download
// whole when they show them. The tracks inside a version reached them only
// once remuxes had read the whole version. The Cues of a Matroska file,
// though, usually list every block of its subtitle tracks: a whole track is
// read from the file's head and Cues, one Cluster to check that the Cues
// list every block, and small spans around the blocks, rather than the
// whole file. A host that serves several ranges at once takes a few
// requests; one that serves a range at a time takes about one per block.

const (
	// locateTime bounds reading a version's head and Cues: a few large
	// reads.
	locateTime = 30 * time.Second
	// trackReadTime bounds reading a track's blocks: a few requests, at
	// most trackRequests, take seconds; a slow host, or one that asks to
	// wait, minutes. The track is kept once read, for later playbacks.
	trackReadTime = 15 * time.Minute
	// hostTrackReads bounds the tracks read at once from one host, to stay
	// gentle with it, and maxTrackReads those read at once from every host:
	// a slow host delays its own tracks only.
	hostTrackReads = 2
	maxTrackReads  = 4
	// maxTrackBytes bounds a track's file: dialogue takes a few hundred
	// kilobytes, heavy ASS typesetting a few megabytes, PGS images a few
	// to tens of megabytes; a larger track is not offered as a file.
	maxTrackBytes = 32 << 20
	// maxKeptTracks bounds the bytes of the tracks kept in memory.
	maxKeptTracks = 128 << 20
)

// ErrNotLocated reports a subtitle stream its version's index does not
// list block by block.
var ErrNotLocated = errors.New("the subtitle track is not located by the index")

// Track is a subtitle track read whole: the file it makes, in its format.
type Track struct {
	// Format is "srt", "vtt" or "ass" for text, "sup" for PGS images.
	Format string
	Data   []byte
}

// trackKey names a version's subtitle stream, by its FFmpeg index.
type trackKey struct {
	version accounts.ID
	stream  int
}

// indexedCodecs maps the Matroska codecs of the subtitle tracks read whole
// to the FFmpeg codecs analyses name them by. FFmpeg reads SSA as ASS, and
// plain text tracks as text, which is written out as SubRip. It cannot
// read mkvmerge's WebVTT tracks, S_TEXT/WEBVTT, and names their codec
// unknown: they are not read whole, as no app is told what they hold. PGS
// tracks are read whole for the apps that draw them, as a SUP file.
var indexedCodecs = map[string]string{
	"S_TEXT/UTF8":        "subrip",
	"S_TEXT/ASCII":       "text",
	"D_WEBVTT/SUBTITLES": "webvtt",
	"D_WEBVTT/CAPTIONS":  "webvtt",
	"S_TEXT/ASS":         "ass",
	"S_TEXT/SSA":         "ass",
	"S_ASS":              "ass",
	"S_SSA":              "ass",
	"S_HDMV/PGS":         "hdmv_pgs_subtitle",
}

// matroska reports whether an analysis is of a Matroska or WebM file.
func matroska(analysis media.Analysis) bool {
	return slices.Contains(strings.Split(analysis.Format, ","), "matroska")
}

// streamTracks pairs a version's FFmpeg streams with its Matroska tracks.
// FFmpeg makes a stream of each video, audio, subtitle and metadata track
// that names its codec, in track order, then of its attachments: the first
// streams are the tracks. Nothing pairs when the two disagree on a track,
// so that a track is never read for another.
func streamTracks(analysis media.Analysis, tracks []container.Track) map[int]container.Track {
	var kept []container.Track
	for _, track := range tracks {
		switch track.Type {
		case trackVideo, trackAudio, trackSubtitle, trackMetadata:
			if track.CodecID != "" {
				kept = append(kept, track)
			}
		}
	}
	streams := slices.SortedFunc(slices.Values(analysis.Streams), func(a, b media.Stream) int { return cmp.Compare(a.Index, b.Index) })
	if len(streams) < len(kept) {
		return nil
	}
	pairs := make(map[int]container.Track, len(kept))
	for i, track := range kept {
		if stream := streams[i]; stream.Index == i && sameTrack(stream, track) {
			pairs[i] = track
			continue
		}
		return nil
	}
	return pairs
}

// Matroska TrackTypes.
const (
	trackVideo    = 1
	trackAudio    = 2
	trackSubtitle = 0x11
	trackMetadata = 0x21
)

// sameTrack reports whether an FFmpeg stream is what a Matroska track
// makes: the same kind, and for the subtitles read whole, the same codec.
func sameTrack(stream media.Stream, track container.Track) bool {
	switch track.Type {
	case trackVideo:
		return stream.Type == "video"
	case trackAudio:
		return stream.Type == "audio"
	case trackSubtitle:
		codec, indexed := indexedCodecs[track.CodecID]
		return stream.Type == "subtitle" && (!indexed || codec == stream.Codec)
	default:
		return stream.Type == "data"
	}
}

// indexedStreams reports whether an analysis has subtitle streams that can
// be read whole through a Matroska index.
func indexedStreams(analysis media.Analysis) bool {
	if MP4TimedText(analysis) { return true }
	return matroska(analysis) && slices.ContainsFunc(analysis.Streams, func(stream media.Stream) bool {
		return stream.Type == "subtitle" && slices.Contains(slices.Collect(maps.Values(indexedCodecs)), stream.Codec)
	})
}

// subtitleIndex is what a version's Matroska index tells of its text and
// PGS subtitle streams, by FFmpeg index: located are those whose blocks it
// lists, offered as files, and awaiting those whose blocks it lists but
// that its host would take too many requests to serve, offered once a fill
// read them into the source cache (see subtitlefill.go).
type subtitleIndex struct {
	located, awaiting []int
}

// placed returns the index with stream among the streams located when
// located is set, among those awaiting when awaiting is, and else neither.
func (x subtitleIndex) placed(stream int, located, awaiting bool) subtitleIndex {
	other := func(i int) bool { return i == stream }
	placed := subtitleIndex{located: slices.DeleteFunc(slices.Clone(x.located), other), awaiting: slices.DeleteFunc(slices.Clone(x.awaiting), other)}
	if located {
		placed.located = append(placed.located, stream)
		slices.Sort(placed.located)
	}
	if awaiting {
		placed.awaiting = append(placed.awaiting, stream)
		slices.Sort(placed.awaiting)
	}
	return placed
}

// SubtitlesLocated returns the text and PGS subtitle streams of a version,
// by FFmpeg index, whose blocks its Matroska index lists, so that they can
// be read whole: remembered, kept, or read from the version's head and Cues
// now. None when the version is not a Matroska file or its index lists
// none. Those awaiting a fill are not: an app asking for one would wait
// for the fill.
func (s *Service) SubtitlesLocated(ctx context.Context, version library.Version, analysis media.Analysis) map[int]bool {
	index, ok := s.subtitleIndex(ctx, version, analysis)
	if !ok {
		return nil
	}
	located := make(map[int]bool, len(index.located))
	for _, stream := range index.located {
		if _, failed := s.untracked.Get(trackKey{version.ID, stream}); !failed {
			located[stream] = true
		}
	}
	return located
}

// subtitleIndex returns what a version's index tells of its subtitle
// streams: remembered, kept, or read from the version's head and Cues now.
// False when the version is not a Matroska file with such streams, or its
// index could not be read lately.
func (s *Service) subtitleIndex(ctx context.Context, version library.Version, analysis media.Analysis) (subtitleIndex, bool) {
	if !indexedStreams(analysis) {
		return subtitleIndex{}, false
	}
	if index, ok := s.locations.Get(version.ID); ok {
		return index, true
	}
	if _, failed := s.unlocated.Get(version.ID); failed {
		return subtitleIndex{}, false
	}
	result, err, _ := s.flight.Do("located "+version.ID.String(), func() (any, error) {
		// Kept like an analysis: read to the end even once the request
		// that started it is canceled.
		return s.locate(context.WithoutCancel(ctx), version, analysis)
	})
	if err != nil {
		return subtitleIndex{}, false
	}
	return result.(subtitleIndex), true
}

// locate reads which text subtitle streams of a version its index lists,
// from the database or the version itself. An index kept before streams
// awaited fills, whose awaiting is NULL, left out the streams its host
// would take too many requests to serve: it is read again when it does not
// locate every stream that may be. A read again that fails keeps the
// streams it located, for a while: they were read through it before.
func (s *Service) locate(ctx context.Context, version library.Version, analysis media.Analysis) (subtitleIndex, error) {
	var located, awaiting []int32
	var before bool
	err := s.db.QueryRow(ctx, "SELECT located, coalesce(awaiting, '{}'), awaiting IS NULL FROM media_subtitle_index WHERE version_id = $1",
		version.ID).Scan(&located, &awaiting, &before)
	kept := err == nil
	if kept && (!before || !unlocatedStreams(analysis, located)) {
		index := subtitleIndex{located: ints(located), awaiting: ints(awaiting)}
		s.locations.Put(version.ID, index)
		return index, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.logger.Warn("Reading a subtitle index failed", "error", err)
	}
	ctx, cancel := context.WithTimeout(ctx, s.locateTime)
	defer cancel()
	index, err := s.readLocations(ctx, version, analysis)
	if err != nil {
		// The host or the network failed: asked again a while later; a
		// torrent that did not send in time, at the next play (see
		// passing).
		s.logger.Info("The subtitles of a version could not be located", "addon", version.AddonLog, "error", err)
		if kept {
			index := subtitleIndex{located: ints(located), awaiting: []int{}}
			s.locations.Put(version.ID, index)
			return index, nil
		}
		if !passing(version, err) {
			s.unlocated.Put(version.ID, err)
		}
		return subtitleIndex{}, err
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO media_subtitle_index (version_id, located, awaiting) VALUES ($1, $2, $3)
		ON CONFLICT (version_id) DO UPDATE SET located = excluded.located, awaiting = excluded.awaiting, indexed_at = now()`,
		version.ID, index.located, index.awaiting); err != nil {
		s.logger.Warn("Saving a subtitle index failed", "error", err)
	}
	s.locations.Put(version.ID, index)
	return index, nil
}

// unlocatedStreams reports whether an analysis has a subtitle stream that
// may be read whole through an index and is not among located.
func unlocatedStreams(analysis media.Analysis, located []int32) bool {
	if MP4TimedText(analysis) {
		return slices.ContainsFunc(analysis.Streams,func(stream media.Stream) bool {
			_,ok:=mp4TextID(stream)
			return ok&&!slices.Contains(located,int32(stream.Index))
		})
	}
	codecs := slices.Collect(maps.Values(indexedCodecs))
	return slices.ContainsFunc(analysis.Streams, func(stream media.Stream) bool {
		return stream.Type == "subtitle" && slices.Contains(codecs, stream.Codec) && !slices.Contains(located, int32(stream.Index))
	})
}

// ints converts the integers of a database array.
func ints(values []int32) []int {
	converted := make([]int, len(values))
	for i, value := range values {
		converted[i] = int(value)
	}
	return converted
}

// readLocations reads a version's head and Cues. A file without an index,
// or with one that cannot be read, locates nothing, for good. A track
// whose blocks its host would take too many requests to serve awaits a
// fill.
func (s *Service) readLocations(ctx context.Context, version library.Version, analysis media.Analysis) (subtitleIndex, error) {
	if MP4TimedText(analysis) {
		return s.mp4TextLocations(ctx,version,analysis)
	}
	src := s.open(version)
	defer src.Release()
	var m *container.Matroska
	var counts map[uint64]int
	err := s.readSized(ctx, version, analysis, src, func(size int64) error {
		var err error
		if m, err = container.OpenMatroska(ctx, src, size); err == nil {
			counts, err = m.SubtitleLocations(ctx)
		}
		return err
	})
	none := subtitleIndex{located: []int{}, awaiting: []int{}}
	switch {
	case errors.Is(err, container.ErrNoIndex):
		return none, nil
	case errors.Is(err, container.ErrUnreadable):
		s.logger.Info("The index of a version cannot be read", "addon", version.AddonLog, "error", err)
		return none, nil
	case err != nil:
		return subtitleIndex{}, err
	}
	// A host serving a range per request takes a request for nearly every
	// block of a track, but those the source cache holds: one taking more
	// than its share is located only from a host serving several ranges at
	// once, and else awaits a fill.
	cached := func(start, end int64) bool { return src.Missing(source.Span{Off: start, End: end}) == 0 }
	located, costly := []int{}, []int{}
	for stream, track := range streamTracks(analysis, m.Tracks()) {
		if _, indexed := indexedCodecs[track.CodecID]; !indexed || track.Type != trackSubtitle || !track.Decodable || counts[track.Number] == 0 {
			continue
		}
		requests, err := m.SingleRangeRequests(ctx, track.Number, cached)
		if err != nil {
			return subtitleIndex{}, err
		}
		if requests > s.trackShare {
			costly = append(costly, stream)
		} else {
			located = append(located, stream)
		}
	}
	awaiting := []int{}
	if len(costly) > 0 {
		served, err := s.servesRanges(ctx, version, src)
		switch {
		case err != nil:
			return subtitleIndex{}, err
		case served:
			located = append(located, costly...)
		default:
			// Offered as files, these tracks would fail the apps asking for
			// them; once a fill or a remux has read them whole, they are.
			awaiting = costly
			slices.Sort(awaiting)
			s.logger.Info("Subtitle tracks inside a version are offered as files once a play has them read into the source cache "+
				"while nothing plays: its host serves one range per request, and reading them whole would take it too many requests",
				"addon", version.AddonLog, "tracks", len(costly))
		}
	}
	slices.Sort(located)
	return subtitleIndex{located: located, awaiting: awaiting}, nil
}

// servesRanges reports whether the host of a version serves several ranges
// with one request: as the host's sources told before, as its source
// recorded, or as it answers one request for two small ranges, which is
// sent once and not again for a while.
func (s *Service) servesRanges(ctx context.Context, version library.Version, src *source.Source) (bool, error) {
	host := hostOf(version.URL)
	if served, ok := s.rangeHosts.Get(host); ok {
		return served, nil
	}
	served, known := src.ServesRanges()
	if !known {
		size, ok := src.KnownSize()
		if !ok || size < 2 {
			return false, nil
		}
		_, err := src.Once().FetchRanges(ctx, []container.Range{{Off: 0, N: 1}, {Off: size / 2, N: 1}})
		switch {
		case err == nil:
			served = true
		case errors.Is(err, container.ErrMultiRangeUnsupported):
		default:
			return false, err
		}
	}
	s.rangeHosts.Put(host, served)
	return served, nil
}

// noteRanges keeps what a version's source learned of its host serving
// several ranges with one request.
func (s *Service) noteRanges(version library.Version, src *source.Source) {
	if served, known := src.ServesRanges(); known {
		s.rangeHosts.Put(hostOf(version.URL), served)
	}
}

// readSized runs read, a read of a version's file through src given its
// size: the analyzed one, else the source's. An analysis made while the
// host answered an error page took the page's length for the file's size
// (see source.errOtherFile), which leaves the file unreadable: when the
// host has since told another size, read runs again with it, and the
// analysis keeps it.
func (s *Service) readSized(ctx context.Context, version library.Version, analysis media.Analysis, src *source.Source, read func(size int64) error) error {
	size := analysis.Size
	if size <= 0 {
		var err error
		if size, err = src.Size(ctx); err != nil {
			return err
		}
		return read(size)
	}
	err := read(size)
	if !errors.Is(err, container.ErrUnreadable) {
		return err
	}
	told, known := src.KnownSize()
	if !known || told == size {
		return err
	}
	s.logger.Info("The analysis of a version had a wrong size, corrected from its host", "addon", version.AddonLog,
		"analyzed", size, "size", told)
	s.correctSize(ctx, version.ID, analysis, told)
	return read(told)
}

// correctSize replaces the size of a version's analysis, and forgets what
// was read with the wrong one: that its subtitle index could not be read.
func (s *Service) correctSize(ctx context.Context, version accounts.ID, analysis media.Analysis, size int64) {
	analysis.Size = size
	data, err := json.Marshal(analysis)
	if err != nil {
		return
	}
	if _, err := s.db.Exec(ctx, "UPDATE media_analyses SET analysis = $2 WHERE version_id = $1", version, data); err != nil {
		s.logger.Warn("Saving a media analysis failed", "error", err)
	}
	s.analyses.Put(version, analysis)
	if _, err := s.db.Exec(ctx, "DELETE FROM media_subtitle_index WHERE version_id = $1", version); err != nil {
		s.logger.Warn("Saving a subtitle index failed", "error", err)
	}
	s.unindexed.Delete(version)
}

// SubtitleTrack returns a version's text or PGS subtitle stream, by FFmpeg
// index, read whole through its index: remembered, kept, or read now, which
// may take a while. ErrNotLocated when the index does not list its blocks.
// A track its host would take too many requests to serve awaits a fill,
// which the ask queues (see FillSubtitles): errTrackAwaited meanwhile.
func (s *Service) SubtitleTrack(ctx context.Context, version library.Version, analysis media.Analysis, stream int) (Track, error) {
	key := trackKey{version.ID, stream}
	if track, ok := s.tracks.Get(key); ok {
		return track, nil
	}
	if track, ok := s.keptTrack(ctx, key); ok {
		return track, nil
	}
	if err, failed := s.untracked.Get(key); failed {
		return Track{}, err
	}
	index, ok := s.subtitleIndex(ctx, version, analysis)
	switch {
	case ok && slices.Contains(index.awaiting, stream):
		s.queueFill(version, analysis)
		return Track{}, errTrackAwaited
	case !ok || !slices.Contains(index.located, stream):
		return Track{}, ErrNotLocated
	}
	track, err := s.sharedTrack(ctx, version, analysis, stream)
	if errors.Is(err, errTrackRequests) {
		s.queueFill(version, analysis)
	}
	return track, err
}

// sharedTrack reads a track whole through its index, once for those
// asking at once.
func (s *Service) sharedTrack(ctx context.Context, version library.Version, analysis media.Analysis, stream int) (Track, error) {
	results := s.doShared("track "+version.ID.String()+" "+strconv.Itoa(stream), func() (any, error) {
		// Read to the end even when the request that started it gives up:
		// the app asks again, or the next one does.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), trackReadTime)
		defer cancel()
		return s.readTrack(ctx, version, analysis, stream)
	})
	select {
	case result := <-results:
		if result.Err != nil {
			return Track{}, result.Err
		}
		return result.Val.(Track), nil
	case <-ctx.Done():
		return Track{}, ctx.Err()
	}
}

// PrefetchSubtitle reads a track whole in the background, so that it is
// ready when the app asks for it.
func (s *Service) PrefetchSubtitle(version library.Version, analysis media.Analysis, stream int) {
	go func() {
		// SubtitlesLocated reads the version's index before the shared
		// read (see doShared).
		defer s.logPanic("Reading a subtitle track ahead ended on a panic", "addon", version.AddonLog, "stream", stream)
		_, _ = s.SubtitleTrack(context.Background(), version, analysis, stream)
	}()
}

// keptTrack reads a track read whole before from the database. A use
// keeps it TrackKeepDays more (see SweepSubtitleTracks): its read_at is
// set again, once a day at most.
func (s *Service) keptTrack(ctx context.Context, key trackKey) (Track, bool) {
	var track Track
	var stale bool
	err := s.db.QueryRow(ctx, "SELECT format, data, read_at < now() - interval '1 day' FROM media_subtitle_tracks WHERE version_id = $1 AND stream = $2",
		key.version, key.stream).Scan(&track.Format, &track.Data, &stale)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			s.logger.Warn("Reading a subtitle track failed", "error", err)
		}
		return Track{}, false
	}
	if stale {
		if _, err := s.db.Exec(ctx, "UPDATE media_subtitle_tracks SET read_at = now() WHERE version_id = $1 AND stream = $2",
			key.version, key.stream); err != nil && ctx.Err() == nil {
			s.logger.Warn("Saving a subtitle track's use failed", "error", err)
		}
	}
	s.tracks.Put(key, track)
	return track, true
}

// readTrack reads a track's blocks through the version's index and keeps
// the file they make. A track that cannot be read so, for what its file
// holds, is not offered anymore; one that would take its host too many
// requests awaits a fill; one its host failed to serve is not offered for
// a while.
func (s *Service) readTrack(ctx context.Context, version library.Version, analysis media.Analysis, stream int) (Track, error) {
	// The host's slot first: a read waiting for a slot over every host
	// holds up only its own host's reads.
	release, err := s.hostReads.acquire(ctx, hostOf(version.URL))
	if err != nil {
		return Track{}, err
	}
	defer release()
	select {
	case s.trackReads <- struct{}{}:
		defer func() { <-s.trackReads }()
	case <-ctx.Done():
		return Track{}, ctx.Err()
	}
	key := trackKey{version.ID, stream}
	started := time.Now()
	track, err := s.readBlocks(ctx, version, analysis, stream)
	if err != nil {
		s.logger.Info("A subtitle track could not be read through its index", "addon", version.AddonLog, "error", err)
		if errors.Is(err, errTrackRequests) {
			s.place(ctx, version.ID, stream, false, true)
			return Track{}, err
		}
		if !passing(version, err) {
			s.untracked.Put(key, err)
		}
		if lasting(err) {
			s.place(ctx, version.ID, stream, false, false)
		}
		return Track{}, err
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO media_subtitle_tracks (version_id, stream, format, data) VALUES ($1, $2, $3, $4)
		ON CONFLICT (version_id, stream) DO UPDATE SET format = excluded.format, data = excluded.data, read_at = now()`,
		version.ID, stream, track.Format, track.Data); err != nil {
		s.logger.Warn("Saving a subtitle track failed", "error", err)
	}
	s.tracks.Put(key, track)
	s.logger.Debug("Read a subtitle track through its index", "addon", version.AddonLog, "format", track.Format,
		"bytes", len(track.Data), "duration", time.Since(started))
	return track, nil
}

func (s *Service) readBlocks(ctx context.Context, version library.Version, analysis media.Analysis, stream int) (Track, error) {
	if MP4TimedText(analysis) {
		return s.readMP4TextBlocks(ctx,version,analysis,stream)
	}
	src := s.open(version)
	defer src.Release()
	var m *container.Matroska
	err := s.readSized(ctx, version, analysis, src, func(size int64) error {
		var err error
		m, err = container.OpenMatroska(ctx, src, size)
		return err
	})
	if err != nil {
		return Track{}, err
	}
	track, ok := streamTracks(analysis, m.Tracks())[stream]
	if _, indexed := indexedCodecs[track.CodecID]; !ok || !indexed || !track.Decodable {
		return Track{}, ErrNotLocated
	}
	blocks, err := m.SubtitleBlocks(ctx, newBoundedFetcher(src, s.trackShare), track.Number)
	s.noteRanges(version, src)
	if err != nil {
		return Track{}, err
	}
	file, err := trackFile(track, blocks)
	if err != nil {
		return Track{}, fmt.Errorf("%w: %v", errTrackFile, err)
	}
	if len(file.Data) > maxTrackBytes {
		return Track{}, fmt.Errorf("%w: %d bytes", errTrackFile, len(file.Data))
	}
	return file, nil
}

// errTrackFile reports blocks that do not make a subtitle file Polyfin
// serves.
var errTrackFile = errors.New("the blocks of the subtitle track do not make a file")

// errTrackRequests reports a track that would take its host more requests
// than trackRequests.
var errTrackRequests = errors.New("reading the subtitle track would take its host too many requests")

// errTrackAwaited reports a track that awaits a fill before it is read.
var errTrackAwaited = errors.New("the subtitle track is read into the source cache first")

// trackRequests bounds the requests of a track read. A host that serves
// several ranges at once is asked by batches: a movie's track, a few
// thousand blocks, takes a few dozen. One that serves a range at a time
// would take a request for nearly every block, hundreds for a movie, which
// providers answer with 429 and which slows the video they serve too:
// such a track is read from the source cache, once a fill brought it
// there, unless it has few blocks.
const trackRequests = 64

// boundedFetcher reads the blocks of a track: those the source cache holds
// with no request, as a relayed playback or a fill brought them, and the
// others with requests, past whose share it fails. left is a typed atomic,
// which the compiler aligns on 32-bit targets too: a raw int64 there sat
// at offset 4, and atomic.AddInt64 panicked on it.
type boundedFetcher struct {
	src  *source.Source
	left atomic.Int64
}

func newBoundedFetcher(src *source.Source, share int) *boundedFetcher {
	f := &boundedFetcher{src: src}
	f.left.Store(int64(share))
	return f
}

func (f *boundedFetcher) take() error {
	if f.left.Add(-1) < 0 {
		return errTrackRequests
	}
	return nil
}

// cached reads the n bytes at off from the source cache, when it holds
// them all.
func (f *boundedFetcher) cached(ctx context.Context, off int64, n int) ([]byte, bool) {
	data, err := f.src.Cached().Fetch(ctx, off, n)
	return data, err == nil
}

func (f *boundedFetcher) Fetch(ctx context.Context, off int64, n int) ([]byte, error) {
	if data, ok := f.cached(ctx, off, n); ok {
		return data, nil
	}
	if err := f.take(); err != nil {
		return nil, err
	}
	return f.src.Fetch(ctx, off, n)
}

// FetchRanges reads the ranges the source cache holds from it, and the
// others with one request; with none from a source known to serve one
// range per request, which reads them one by one through Fetch then.
func (f *boundedFetcher) FetchRanges(ctx context.Context, ranges []container.Range) ([][]byte, error) {
	result := make([][]byte, len(ranges))
	var missing []int
	for i, r := range ranges {
		if data, ok := f.cached(ctx, r.Off, r.N); ok {
			result[i] = data
		} else {
			missing = append(missing, i)
		}
	}
	if len(missing) == 0 {
		return result, nil
	}
	if served, known := f.src.ServesRanges(); len(missing) > 1 && known && !served {
		return nil, container.ErrMultiRangeUnsupported
	}
	if err := f.take(); err != nil {
		return nil, err
	}
	asked := make([]container.Range, len(missing))
	for j, i := range missing {
		asked[j] = ranges[i]
	}
	data, err := f.src.FetchRanges(ctx, asked)
	if err != nil {
		return nil, err
	}
	for j, i := range missing {
		result[i] = data[j]
	}
	return result, nil
}

// lasting reports whether reading a track failed for a reason reading it
// again would meet again, from any host: what its file holds.
func lasting(err error) bool {
	return errors.Is(err, container.ErrUnreadable) || errors.Is(err, container.ErrNoIndex) ||
		errors.Is(err, ErrNotLocated) || errors.Is(err, errTrackFile)
}

// place has a version's index hold stream among the streams located,
// offered as files, when located is set, among those awaiting a fill when
// awaiting is, and else neither, for good: its track cannot be read whole.
func (s *Service) place(ctx context.Context, version accounts.ID, stream int, located, awaiting bool) {
	s.locations.Update(version, func(index subtitleIndex, ok bool) (subtitleIndex, bool) {
		return index.placed(stream, located, awaiting), ok
	})
	if _, err := s.db.Exec(ctx, `UPDATE media_subtitle_index SET
		located = array_remove(located, $2::integer) || CASE WHEN $3 THEN ARRAY[$2::integer] ELSE '{}' END,
		awaiting = array_remove(coalesce(awaiting, '{}'), $2::integer) || CASE WHEN $4 THEN ARRAY[$2::integer] ELSE '{}' END
		WHERE version_id = $1`, version, stream, located, awaiting); err != nil {
		s.logger.Warn("Saving a subtitle index failed", "error", err)
	}
}

// hostSlots bounds the reads under way from each host.
type hostSlots struct {
	mu    sync.Mutex
	hosts map[string]chan struct{}
}

// acquire waits for one of host's slots, which release gives back.
func (h *hostSlots) acquire(ctx context.Context, host string) (release func(), err error) {
	h.mu.Lock()
	slots, ok := h.hosts[host]
	if !ok {
		if h.hosts == nil {
			h.hosts = map[string]chan struct{}{}
		}
		slots = make(chan struct{}, hostTrackReads)
		h.hosts[host] = slots
	}
	h.mu.Unlock()
	select {
	case slots <- struct{}{}:
		return func() { <-slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// hostOf is the host a version's URL names.
func hostOf(target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Host)
}

// trackFile writes a track's blocks as the file they make: an ASS track's
// script as its muxer split it, header and events, styles kept; a PGS
// track's display sets as a SUP file.
func trackFile(track container.Track, blocks []container.Block) (Track, error) {
	switch indexedCodecs[track.CodecID] {
	case "subrip", "text":
		return Track{Format: "srt", Data: subtitles.SubRip(blockCues(blocks))}, nil
	case "webvtt":
		// WebM's WebVTT blocks, which FFmpeg writes in Matroska files too,
		// begin with the cue's identifier and settings lines, empty or not.
		cues := make([]container.Block, len(blocks))
		for i, block := range blocks {
			block.Data = cueText(block.Data)
			cues[i] = block
		}
		return Track{Format: "vtt", Data: subtitles.WebVTT(blockCues(cues))}, nil
	case "ass":
		events := make([]subtitles.MatroskaEvent, len(blocks))
		for i, block := range blocks {
			events[i] = subtitles.MatroskaEvent{Start: block.Start, Duration: block.Duration, Data: block.Data}
		}
		script, err := subtitles.MatroskaScript(track.CodecPrivate, events)
		if err != nil {
			return Track{}, err
		}
		return Track{Format: "ass", Data: script.Bytes()}, nil
	case "hdmv_pgs_subtitle":
		return Track{Format: "sup", Data: supFile(blocks)}, nil
	}
	return Track{}, ErrNotLocated
}

// supFile writes PGS blocks as FFmpeg's SUP muxer does: each segment of a
// block's display set behind a "PG" header with the block's time, as its
// presentation and decoding timestamps, in 90 kHz ticks. A segment running
// past its block ends the block.
func supFile(blocks []container.Block) []byte {
	segments := func(data []byte, each func(segment []byte)) {
		for len(data) >= 3 {
			n := 3 + int(binary.BigEndian.Uint16(data[1:3]))
			if n > len(data) {
				return
			}
			each(data[:n])
			data = data[n:]
		}
	}
	size := 0
	for _, block := range blocks {
		segments(block.Data, func(segment []byte) { size += 10 + len(segment) })
	}
	file := make([]byte, 0, size)
	for _, block := range blocks {
		ticks := uint32(block.Start.Microseconds() * 9 / 100)
		segments(block.Data, func(segment []byte) {
			file = append(file, 'P', 'G')
			file = binary.BigEndian.AppendUint32(file, ticks)
			file = binary.BigEndian.AppendUint32(file, ticks)
			file = append(file, segment...)
		})
	}
	return file
}

// cueText is the text of a WebM WebVTT block, after the cue's identifier
// and settings lines: nothing when the block lacks them.
func cueText(data []byte) []byte {
	for range 2 {
		_, rest, found := bytes.Cut(data, []byte("\n"))
		if !found {
			return nil
		}
		data = rest
	}
	return data
}

// blockCues are the cues text blocks hold. A block without a duration
// lasts until the next one starts.
func blockCues(blocks []container.Block) []subtitles.Cue {
	cues := make([]subtitles.Cue, 0, len(blocks))
	for i, block := range blocks {
		text := strings.TrimRight(strings.ReplaceAll(string(block.Data), "\r\n", "\n"), "\n")
		if strings.TrimSpace(text) == "" {
			continue
		}
		end := block.Start + block.Duration
		if block.Duration <= 0 && i+1 < len(blocks) {
			end = blocks[i+1].Start
		}
		cues = append(cues, subtitles.Cue{Start: block.Start, End: end, Lines: strings.Split(text, "\n")})
	}
	return cues
}

// keptCues returns the cues of a track read whole through its index, if
// one was.
func (s *Service) keptCues(ctx context.Context, key trackKey) ([]subtitles.Cue, bool) {
	if cues, ok := s.trackCues.Get(key); ok {
		return cues, true
	}
	track, ok := s.tracks.Get(key)
	if !ok {
		if track, ok = s.keptTrack(ctx, key); !ok {
			return nil, false
		}
	}
	// The file of a text track read whole is SubRip, WebVTT or ASS, which
	// Parse all reads.
	if track.Format == "sup" {
		return nil, false
	}
	cues, err := subtitles.Parse(track.Data)
	if err != nil {
		return nil, false
	}
	s.trackCues.Put(key, cues)
	return cues, true
}
