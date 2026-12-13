package playback

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/container"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/localization"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/ocr"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/subtitles"
)

// Picture subtitles, PGS and VobSub, are read into text in the background,
// with the setting on, so that the apps that take only text get them
// without the video being converted to burn them in (see package ocr).
// The tracks of a version are queued the first time an app that cannot
// draw them plays it, the chosen one first, and, with the setting saying
// so, the tracks of the local files a scan finds new or changed. No more
// tracks than the setting allows are read at once, each by one Tesseract
// process. The text is kept in the database by what Polyfin knows the
// track's file by, as seek lookbacks are (see seekFileOf): a track of a
// local file or disc by its folder and path, with its size and
// modification time, which change with what it holds; a track of an
// addon's file by its version; a picture file beside a local file by its
// folder and path, with its size and modification time. A copy is listed
// once its text is kept, after the version's tracks (see TextCopies).

// TextReader reads pictures into text: *ocr.Tesseract.
type TextReader interface {
	// Languages lists the languages it has data for, by Tesseract's codes.
	Languages(ctx context.Context) ([]string, error)
	// Read reads the pictures with the data of language.
	Read(ctx context.Context, pictures []ocr.Picture, language string) ([]subtitles.Cue, error)
}

// LanguageFetcher downloads the data of languages the reader lacks:
// *ocr.Downloader.
type LanguageFetcher interface {
	// Downloadable reports whether the data of language can be downloaded.
	Downloadable(language string) bool
	// Download downloads the data of language where the reader finds it.
	Download(ctx context.Context, language string) error
}

const (
	// ocrReadTime bounds the reading of a track: copying it out of its
	// file, and Tesseract reading a movie's pictures, a thousand or two,
	// which takes minutes.
	ocrReadTime = time.Hour
	// maxPictureBytes bounds a picture file read whole, or a track copied
	// out of its file.
	maxPictureBytes = 256 << 20
	// ocrBatchBytes bounds the pixels of the pictures of a track held at
	// once: they are decoded, read and dropped by batches of at most so
	// many, a movie's in a few.
	ocrBatchBytes = 64 << 20
	// readyFor is how long the copies found ready for a version are
	// remembered: a track read since shows from then on.
	readyFor = time.Minute
	// ocrFailureTTL is how long a track that could not be read is not
	// queued again.
	ocrFailureTTL = 6 * time.Hour
	// fetchRetry is how long after a failed download of a language's data
	// it is not downloaded again by itself.
	fetchRetry = time.Hour
	// maxWaiting bounds the tracks remembered as waiting for a language's
	// data, read once it is there.
	maxWaiting = 1000
)

// The kinds of files the text of a track is kept by (see seekFileOf).
const (
	ocrLocal   = "local"
	ocrVersion = "version"
	ocrFile    = "file"
)

// ocrKey is what the text of a track is kept by: kind and name, as the
// subtitle_ocr table has them, and the track's FFmpeg index, -1 for a
// picture file.
type ocrKey struct {
	kind, name string
	stream     int
}

// pictureTrack is a picture subtitle track, inside a version or a file
// beside it.
type pictureTrack struct {
	key ocrKey
	// state is that of a local file, its size and modification time.
	state    string
	language string
	// slot is its place among the version's picture tracks, files first,
	// which its copy's index follows.
	slot int
	// index is its index among the version's streams.
	index int
	// file is the picture file it is; nil for a track inside the version.
	file *library.ExternalSubtitle
}

// ocrJob is a track to read, or for a local file a scan found, its
// tracks to queue.
type ocrJob struct {
	track pictureTrack
	// version is the version the track belongs to, analyzed, for a track
	// queued as it plays.
	version  library.Version
	analysis media.Analysis
	// input is what FFmpeg reads a local file or disc from, and zeroAt the
	// track its timestamps are shifted to start at zero by, -1 for none
	// (see zeroOf).
	input  media.Input
	zeroAt int
	// scanned is a video a scan found, for a job queuing its tracks.
	scanned *stremio.Stream
}

// pictureReader is the state of the reads of picture subtitles.
type pictureReader struct {
	mu     sync.Mutex
	ffmpeg string
	// dir is the folder the tracks FFmpeg copies out are written to, the
	// system's temporary folder when empty.
	dir     string
	reader  TextReader
	queue   []ocrJob
	queued  map[ocrKey]bool
	running int
	// batchBytes bounds the pixels of the pictures of a track held at
	// once: ocrBatchBytes, which tests lower.
	batchBytes int
	// missing are the languages tracks were in without data, by their
	// Tesseract code, with the track's code for those Tesseract has none.
	missing map[string]bool
	// waiting are the tracks left unread for want of a language's data, by
	// language, read once it is there.
	waiting map[string][]ocrJob
	// languagesAdded counts the languages whose data arrived, downloaded
	// or added by hand, which tells a read that found its language
	// missing whether data arrived since it began.
	languagesAdded int
	// fetcher downloads the data of missing languages, nil for none;
	// fetching are the languages it downloads by itself, and fetchFailed
	// how their last download failed, which now times.
	fetcher     LanguageFetcher
	fetching    map[string]bool
	fetchFailed map[string]fetchFailure
	now         func() time.Time
	failed      *cache.Cache[ocrKey, error]
	// ready remembers the copies found for a version, until generation
	// changes, as a track is read.
	ready      *cache.Cache[readyKey, readyCopies]
	generation int
	texts      *cache.Cache[ocrKey, []subtitles.Cue]
}

// fetchFailure is how a language's data last failed to download.
type fetchFailure struct {
	at  time.Time
	err error
}

// MissingLanguage is a language tracks were in without its data: its
// Tesseract code, whether its data can be downloaded, and why its last
// download failed, empty when none did.
type MissingLanguage struct {
	Language     string
	Downloadable bool
	Error        string
}

// readyKey names a version with its count of subtitle files, which its
// copies' indexes follow.
type readyKey struct {
	version accounts.ID
	files   int
}

// readyCopies are the copies found for a version, in a generation.
type readyCopies struct {
	generation int
	copies     []TextCopy
}

// UseTesseract has picture subtitles read into text by reader, which
// FFmpeg, ffmpeg, copies out of local files into dir. Until it is called,
// none is.
func (s *Service) UseTesseract(ffmpeg, dir string, reader TextReader) {
	s.pictures.mu.Lock()
	defer s.pictures.mu.Unlock()
	s.pictures.ffmpeg, s.pictures.dir, s.pictures.reader = ffmpeg, dir, reader
	if s.pictures.queued == nil {
		s.pictures.queued = map[ocrKey]bool{}
		s.pictures.missing = map[string]bool{}
		s.pictures.waiting = map[string][]ocrJob{}
		s.pictures.fetching = map[string]bool{}
		s.pictures.fetchFailed = map[string]fetchFailure{}
		s.pictures.now = time.Now
		s.pictures.batchBytes = ocrBatchBytes
		s.pictures.failed = cache.New[ocrKey, error](2000, ocrFailureTTL)
		s.pictures.ready = cache.New[readyKey, readyCopies](2000, readyFor)
		s.pictures.texts = cache.New[ocrKey, []subtitles.Cue](200, time.Hour)
	}
}

// FetchLanguagesWith has the data of missing languages downloaded by
// fetcher: from Health, and by itself with the setting on. Until it is
// called, none is.
func (s *Service) FetchLanguagesWith(fetcher LanguageFetcher) {
	s.pictures.mu.Lock()
	defer s.pictures.mu.Unlock()
	s.pictures.fetcher = fetcher
}

// ocrMode is the setting, "off" while nothing reads pictures.
func (s *Service) ocrMode() string {
	s.pictures.mu.Lock()
	reader := s.pictures.reader
	s.pictures.mu.Unlock()
	if reader == nil {
		return "off"
	}
	return s.settings().SubtitleOCR
}

// pictureTracks lists a version's picture subtitles: the picture files
// beside its local file, then the PGS and VobSub tracks inside it, those
// of an addon's file only when it is a Matroska file, which its index
// lets read. A track whose file cannot be told is left out, keeping its
// slot; err tells that one could not be, and the list may lack it.
func (s *Service) pictureTracks(ctx context.Context, version library.Version, analysis media.Analysis,
	files []library.ExternalSubtitle) (tracks []pictureTrack, err error) {
	slot := 0
	for i := range files {
		file := &files[i]
		if file.Format != "sup" && file.Format != "idx" {
			continue
		}
		if key, ok := strings.CutPrefix(file.URL, s.localBase()); ok {
			if name, state, lookup := s.localIdentity(ctx, key); lookup == nil {
				tracks = append(tracks, pictureTrack{key: ocrKey{ocrFile, name, -1}, state: state, language: file.Language, slot: slot, index: i,
					file: file})
			} else if !errors.Is(lookup, ErrGone) {
				err = cmp.Or(err, lookup)
			}
		}
		slot++
	}
	var where seekFile
	var known bool
	for _, stream := range analysis.Streams {
		if stream.Type != "subtitle" || !PictureSubtitle(stream.Codec) {
			continue
		}
		if !known {
			var lookup error
			if where, lookup = s.seekFileOf(ctx, version); lookup != nil {
				where.kind = ""
				if !errors.Is(lookup, ErrGone) {
					err = cmp.Or(err, lookup)
				}
			}
			known = true
		}
		if where.kind == ocrLocal || where.kind == ocrVersion && matroska(analysis) {
			tracks = append(tracks, pictureTrack{key: ocrKey{where.kind, where.name, stream.Index}, state: where.state, language: stream.Language,
				slot: slot, index: len(files) + stream.Index})
		}
		slot++
	}
	return tracks, err
}

// CopyOriginal is the Index, among a version's streams, of its picture
// subtitle of slot slot (see pictureTracks), files being its subtitle
// files before its tracks, and whether it has one.
func CopyOriginal(analysis media.Analysis, files []library.ExternalSubtitle, slot int) (int, bool) {
	for i, file := range files {
		if file.Format == "sup" || file.Format == "idx" {
			if slot == 0 {
				return i, true
			}
			slot--
		}
	}
	for _, stream := range analysis.Streams {
		if stream.Type == "subtitle" && PictureSubtitle(stream.Codec) {
			if slot == 0 {
				return len(files) + stream.Index, true
			}
			slot--
		}
	}
	return 0, false
}

// localIdentity tells the file of a local folder a key names (see
// Inputs.Identity).
func (s *Service) localIdentity(ctx context.Context, key string) (path, state string, err error) {
	s.loopback.mu.Lock()
	inputs := s.loopback.inputs
	s.loopback.mu.Unlock()
	if inputs == nil {
		return "", "", errors.New("no local folders")
	}
	return inputs.Identity(ctx, key)
}

// TextCopies returns the text copies of a version's picture subtitles
// whose text is kept, with the setting on: files, those beside it after
// its title's. A copy is listed only when its pictures held text. What is
// found is remembered for a moment, until a track is read. An error tells
// that what is kept could not be read: the copies are then unknown, which
// is not remembered.
func (s *Service) TextCopies(ctx context.Context, version library.Version, analysis media.Analysis, files []library.ExternalSubtitle) ([]TextCopy, error) {
	if s.ocrMode() == "off" || !hasPictures(analysis, files) {
		return nil, nil
	}
	key := readyKey{version.ID, len(files)}
	s.pictures.mu.Lock()
	generation := s.pictures.generation
	s.pictures.mu.Unlock()
	if kept, ok := s.pictures.ready.Get(key); ok && kept.generation == generation {
		return kept.copies, nil
	}
	tracks, err := s.pictureTracks(ctx, version, analysis, files)
	var ready []pictureTrack
	if err == nil {
		ready, err = s.readyTracks(ctx, tracks)
	}
	if err != nil {
		if ctx.Err() == nil {
			s.logger.Warn("Reading the text copies of picture subtitles failed", "error", err)
		}
		return nil, err
	}
	copies := make([]TextCopy, len(ready))
	for i, track := range ready {
		copies[i] = TextCopy{Original: track.index, Slot: track.slot}
	}
	s.pictures.ready.Put(key, readyCopies{generation, copies})
	return copies, nil
}

// hasPictures reports whether a version has picture subtitles, inside it
// or beside it.
func hasPictures(analysis media.Analysis, files []library.ExternalSubtitle) bool {
	return slices.ContainsFunc(analysis.Streams, func(s media.Stream) bool { return s.Type == "subtitle" && PictureSubtitle(s.Codec) }) ||
		slices.ContainsFunc(files, func(f library.ExternalSubtitle) bool { return f.Format == "sup" || f.Format == "idx" })
}

// readyTracks lists the tracks whose text is kept for their file as it
// is, in slot order.
func (s *Service) readyTracks(ctx context.Context, tracks []pictureTrack) ([]pictureTrack, error) {
	if len(tracks) == 0 {
		return nil, nil
	}
	kinds, names, streams := make([]string, len(tracks)), make([]string, len(tracks)), make([]int32, len(tracks))
	for i, t := range tracks {
		kinds[i], names[i], streams[i] = t.key.kind, t.key.name, int32(t.key.stream)
	}
	rows, err := s.db.Query(ctx, `SELECT o.kind, o.name, o.stream, o.file FROM subtitle_ocr o
		JOIN unnest($1::text[], $2::text[], $3::integer[]) AS k (kind, name, stream) ON o.kind = k.kind AND o.name = k.name AND o.stream = k.stream
		WHERE o.text <> ''`, kinds, names, streams)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ready []pictureTrack
	for rows.Next() {
		var key ocrKey
		var state string
		if err := rows.Scan(&key.kind, &key.name, &key.stream, &state); err != nil {
			return nil, err
		}
		for _, t := range tracks {
			if t.key == key && t.state == state {
				ready = append(ready, t)
			}
		}
	}
	slices.SortFunc(ready, func(a, b pictureTrack) int { return a.slot - b.slot })
	return ready, rows.Err()
}

// TextCopyCues returns the text of the copy of the picture subtitle of
// slot slot among a version's (see TextCopies), and whether it is kept.
func (s *Service) TextCopyCues(ctx context.Context, version library.Version, analysis media.Analysis, files []library.ExternalSubtitle, slot int) ([]subtitles.Cue, bool) {
	if s.ocrMode() == "off" {
		return nil, false
	}
	tracks, _ := s.pictureTracks(ctx, version, analysis, files)
	i := slices.IndexFunc(tracks, func(t pictureTrack) bool { return t.slot == slot })
	if i < 0 {
		return nil, false
	}
	return s.keptText(ctx, tracks[i])
}

// keptText reads the text kept of a track, for its file as it is.
func (s *Service) keptText(ctx context.Context, track pictureTrack) ([]subtitles.Cue, bool) {
	if cues, ok := s.pictures.texts.Get(track.key); ok {
		return cues, true
	}
	var state, text string
	err := s.db.QueryRow(ctx, "SELECT file, text FROM subtitle_ocr WHERE kind = $1 AND name = $2 AND stream = $3",
		track.key.kind, track.key.name, track.key.stream).Scan(&state, &text)
	if err != nil || state != track.state || text == "" {
		return nil, false
	}
	cues, err := subtitles.Parse([]byte(text))
	if err != nil {
		return nil, false
	}
	s.pictures.texts.Put(track.key, cues)
	return cues, true
}

// QueueTextCopies queues the reading of a version's picture subtitles, as
// an app that cannot draw them plays it: the one of index chosen first,
// among its streams; -1 for none. It returns at once. A file that holds
// one of its source's connections is read by its play alone (see Hold).
func (s *Service) QueueTextCopies(ctx context.Context, version library.Version, analysis media.Analysis, files []library.ExternalSubtitle, chosen int) {
	if version.HoldsConnection || commercialSource(version) || s.ocrMode() == "off" || !hasPictures(analysis, files) {
		return
	}
	files = slices.Clone(files)
	go func() {
		defer s.logPanic("Queueing a version's picture subtitles ended on a panic", "addon", version.AddonLog)
		s.queueTracks(context.WithoutCancel(ctx), version, analysis, files, chosen)
	}()
}

// queueTracks queues the reading of a version's picture subtitles, the one
// of index chosen first.
func (s *Service) queueTracks(ctx context.Context, version library.Version, analysis media.Analysis, files []library.ExternalSubtitle, chosen int) {
	// A track whose file cannot be told now is read at a later play.
	tracks, _ := s.pictureTracks(ctx, version, analysis, files)
	slices.SortStableFunc(tracks, func(a, b pictureTrack) int {
		switch {
		case a.index == chosen && b.index != chosen:
			return -1
		case b.index == chosen && a.index != chosen:
			return 1
		}
		return 0
	})
	input := media.Input{Path: version.URL}
	if s.ReadsInput(version) {
		var err error
		if input, err = s.input(ctx, version); err != nil {
			s.logger.Info("A disc's picture subtitles cannot be read into text", "error", err)
			return
		}
	}
	jobs := make([]ocrJob, len(tracks))
	for i, track := range tracks {
		jobs[i] = ocrJob{track: track, version: version, analysis: analysis, input: input, zeroAt: s.zeroOf(version, analysis)}
	}
	s.enqueue(jobs...)
}

// zeroOf is the FFmpeg index of the video track by which the remuxes of a
// version shift its timestamps to start at zero, as the text copies of its
// tracks must: those of a disc's title, read from its input, and of a file
// of a container whose index Polyfin does not read, such as a Blu-ray's
// .m2ts file or a .vob file (see unindexedFormat, remuxOpener and
// progressiveOpener). FFmpeg starts at zero the tracks it reads, the video
// and audio for a remux: the video's start stands for theirs. -1 for a
// version whose remuxes keep its timestamps.
func (s *Service) zeroOf(version library.Version, analysis media.Analysis) int {
	video, ok := videoOf(analysis)
	if !ok || !s.ReadsInput(version) && !unindexedFormat(analysis) {
		return -1
	}
	return video.Index
}

// QueueScanned queues the reading of the picture subtitles of local
// files a scan found new or changed, with the setting saying so: the
// tracks inside each and the picture files beside it, as Streams lists
// them.
func (s *Service) QueueScanned(videos []stremio.Stream) {
	if s.ocrMode() != "scans" {
		return
	}
	jobs := make([]ocrJob, len(videos))
	for i := range videos {
		jobs[i] = ocrJob{scanned: &videos[i], track: pictureTrack{key: ocrKey{"scan", videos[i].URL, -1}}}
	}
	s.enqueue(jobs...)
}

// enqueue adds jobs to the queue, but for tracks queued or read already,
// or that recently failed, and starts what the setting allows.
func (s *Service) enqueue(jobs ...ocrJob) {
	s.pictures.mu.Lock()
	defer s.pictures.mu.Unlock()
	s.queueJobs(jobs)
}

// queueJobs is enqueue for a caller holding s.pictures.mu.
func (s *Service) queueJobs(jobs []ocrJob) {
	for _, job := range jobs {
		if s.pictures.queued[job.track.key] {
			continue
		}
		if _, failed := s.pictures.failed.Get(job.track.key); failed {
			continue
		}
		s.pictures.queued[job.track.key] = true
		s.pictures.queue = append(s.pictures.queue, job)
	}
	s.startReads()
}

// startReads starts the jobs queued, as many at once as the setting
// allows. The caller holds s.pictures.mu.
func (s *Service) startReads() {
	for s.pictures.running < s.settings().SubtitleOCRTracks && len(s.pictures.queue) > 0 {
		job := s.pictures.queue[0]
		s.pictures.queue = s.pictures.queue[1:]
		s.pictures.running++
		added := s.pictures.languagesAdded
		go func() {
			missing := s.runJob(job)
			s.pictures.mu.Lock()
			s.pictures.running--
			delete(s.pictures.queued, job.track.key)
			// A track left unread for want of its language's data waits
			// for it in the same step as it stops counting as queued: the
			// download ending with the data queues the tracks waiting, and
			// would skip one still counted, leaving it unread. Data that
			// arrived since its read began came too late to queue it, and
			// may be its language's: it is queued again instead, as the
			// next read finds the data there or waits for it.
			if missing != "" && s.pictures.languagesAdded != added {
				s.queueJobs([]ocrJob{job})
				missing = ""
			}
			fetch := missing != "" && s.waitForLanguage(missing, job)
			s.startReads()
			s.pictures.mu.Unlock()
			switch {
			case fetch:
				s.fetchLanguage(missing)
			case missing != "":
				s.logger.Info("A picture subtitle track is not read into text: Tesseract has no data for its language", "language", missing)
			}
		}()
	}
}

// runJob reads a track, or queues those of a local file a scan found. It
// returns the language of a track left unread for want of its data, empty
// for any other.
func (s *Service) runJob(job ocrJob) string {
	ctx, cancel := context.WithTimeout(context.Background(), ocrReadTime)
	defer cancel()
	if s.ocrMode() == "off" {
		return ""
	}
	if job.scanned != nil {
		s.enqueue(s.scannedJobs(ctx, *job.scanned)...)
		return ""
	}
	missing, err := s.readPictures(ctx, job)
	if err != nil {
		// A torrent that did not send in time is read again when the track
		// is next queued (see passing).
		if !passing(job.version, err) {
			s.pictures.failed.Put(job.track.key, err)
		}
		s.logger.Info("A picture subtitle track could not be read into text", "addon", job.version.AddonLog, "error", err)
	}
	return missing
}

// scannedJobs are the tracks of a local file a scan found, those inside it
// as ffprobe tells them.
func (s *Service) scannedJobs(ctx context.Context, video stremio.Stream) []ocrJob {
	var jobs []ocrJob
	for i, subtitle := range video.Subtitles {
		if subtitle.Format != "sup" && subtitle.Format != "idx" {
			continue
		}
		key, ok := strings.CutPrefix(subtitle.URL, s.localBase())
		if !ok {
			continue
		}
		if name, state, err := s.localIdentity(ctx, key); err == nil {
			file := library.ExternalSubtitle{URL: subtitle.URL, Format: subtitle.Format, Language: subtitle.Lang}
			jobs = append(jobs, ocrJob{track: pictureTrack{key: ocrKey{ocrFile, name, -1}, state: state, language: subtitle.Lang, index: i, file: &file}})
		}
	}
	version := library.Version{URL: video.URL}
	key, local := strings.CutPrefix(video.URL, s.localBase())
	if !local {
		key, local = strings.CutPrefix(video.URL, s.inputBase())
	}
	name, state, err := s.localIdentity(ctx, key)
	if !local || err != nil {
		return jobs
	}
	in := media.Input{Path: video.URL}
	if s.ReadsInput(version) {
		if in, err = s.input(ctx, version); err != nil {
			return jobs
		}
	}
	analysis, err := s.ffprobe().ProbeInput(ctx, in)
	if err != nil {
		s.logger.Info("A local file's picture subtitles could not be listed", "error", err)
		return jobs
	}
	for _, stream := range analysis.Streams {
		if stream.Type != "subtitle" || !PictureSubtitle(stream.Codec) {
			continue
		}
		language := stream.Language
		if code := in.Languages[stream.ID]; language == "" && code != "" {
			language = code
		}
		jobs = append(jobs, ocrJob{track: pictureTrack{key: ocrKey{ocrLocal, name, stream.Index}, state: state, language: language}, input: in,
			zeroAt: s.zeroOf(version, analysis)})
	}
	return jobs
}

// readPictures reads a track into text and keeps it, unless it was read
// already for its file as it is. A track whose language has no data is
// not read: it returns that language, which the track then waits for
// (see waitForLanguage).
func (s *Service) readPictures(ctx context.Context, job ocrJob) (string, error) {
	track := job.track
	var state string
	err := s.db.QueryRow(ctx, "SELECT file FROM subtitle_ocr WHERE kind = $1 AND name = $2 AND stream = $3",
		track.key.kind, track.key.name, track.key.stream).Scan(&state)
	if err == nil && state == track.state {
		return "", nil
	}
	s.pictures.mu.Lock()
	reader, ffmpeg, dir, batchBytes := s.pictures.reader, s.pictures.ffmpeg, s.pictures.dir, s.pictures.batchBytes
	s.pictures.mu.Unlock()
	language := ocr.Language(track.language, s.settings().Language)
	available, err := reader.Languages(ctx)
	if err != nil {
		return "", err
	}
	if !slices.Contains(available, language) {
		return cmp.Or(language, localization.LanguageCode(track.language)), nil
	}
	started := time.Now()
	cues, pictures, err := s.readPictureTrack(ctx, job, ffmpeg, dir, reader, language, batchBytes)
	if err != nil {
		return "", err
	}
	text := ""
	if len(cues) > 0 {
		text = string(subtitles.SubRip(cues))
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO subtitle_ocr (kind, name, stream, file, language, text) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (kind, name, stream) DO UPDATE SET file = excluded.file, language = excluded.language, text = excluded.text, read_at = now()`,
		track.key.kind, track.key.name, track.key.stream, track.state, language, text); err != nil {
		return "", err
	}
	s.pictures.texts.Delete(track.key)
	s.pictures.mu.Lock()
	s.pictures.generation++
	s.pictures.mu.Unlock()
	s.logger.Info("Read a picture subtitle track into text", "addon", job.version.AddonLog, "language", language, "pictures", pictures,
		"cues", len(cues), "duration", time.Since(started).Round(time.Millisecond))
	return "", nil
}

// readPictureTrack reads a track's pictures into text with the data of
// language, by batches of at most batchBytes of pictures, each dropped
// once read: a track's pictures are never all held at once. It returns
// the cues, and how many pictures there were.
func (s *Service) readPictureTrack(ctx context.Context, job ocrJob, ffmpeg, dir string, reader TextReader, language string, batchBytes int) ([]subtitles.Cue, int, error) {
	var cues []subtitles.Cue
	var batch []ocr.Picture
	held, pictures := 0, 0
	readBatch := func() error {
		if len(batch) == 0 {
			return nil
		}
		read, err := reader.Read(ctx, batch, language)
		if err != nil {
			return err
		}
		cues = append(cues, read...)
		clear(batch)
		batch, held = batch[:0], 0
		return nil
	}
	err := s.trackPictures(ctx, job, ffmpeg, dir, func(picture ocr.Picture) error {
		size := len(picture.Image.Pix)
		if held+size > batchBytes {
			if err := readBatch(); err != nil {
				return err
			}
		}
		batch, held, pictures = append(batch, picture), held+size, pictures+1
		return nil
	})
	if err == nil {
		err = readBatch()
	}
	return cues, pictures, err
}

// trackPictures decodes a track's pictures, handing each to emit: a
// picture file read whole, a track of an addon's Matroska file read
// through its index, or a track of a local file or disc that FFmpeg copies
// out without conversion into dir.
func (s *Service) trackPictures(ctx context.Context, job ocrJob, ffmpeg, dir string, emit func(ocr.Picture) error) error {
	track := job.track
	switch {
	case track.file != nil:
		key := strings.TrimPrefix(track.file.URL, s.localBase())
		data, err := s.readLocal(ctx, key)
		if err != nil {
			return err
		}
		if track.file.Format == "sup" {
			return ocr.PGS(ctx, data, emit)
		}
		// A VobSub pair is named by its .idx file; the same key with the
		// .sub extension opens its .sub file.
		sub, err := s.readLocal(ctx, strings.TrimSuffix(key, path.Ext(key))+".sub")
		if err != nil {
			return err
		}
		return ocr.VobSub(ctx, data, sub, emit)
	case track.key.kind == ocrVersion:
		t, blocks, err := s.pictureBlocks(ctx, job.version, job.analysis, track.key.stream)
		if err != nil {
			return err
		}
		return decodePictureBlocks(ctx, t, blocks, emit)
	default:
		t, blocks, err := copyPictures(ctx, ffmpeg, dir, job.input, track.key.stream, job.zeroAt)
		if err != nil {
			return err
		}
		return decodePictureBlocks(ctx, t, blocks, emit)
	}
}

// readLocal reads a file of a local folder whole.
func (s *Service) readLocal(ctx context.Context, key string) ([]byte, error) {
	s.loopback.mu.Lock()
	open := s.loopback.local
	s.loopback.mu.Unlock()
	if open == nil {
		return nil, errors.New("no local folders")
	}
	file, _, err := open(ctx, key)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPictureBytes+1))
	if err == nil && len(data) > maxPictureBytes {
		err = errors.New("the picture subtitle file is too large")
	}
	return data, err
}

// decodePictureBlocks decodes the blocks of a Matroska PGS or VobSub track,
// handing each picture to emit, until ctx ends.
func decodePictureBlocks(ctx context.Context, track container.Track, blocks []container.Block, emit func(ocr.Picture) error) error {
	switch track.CodecID {
	case "S_HDMV/PGS":
		return ocr.PGSBlocks(ctx, blocks, emit)
	case "S_VOBSUB":
		return ocr.VobSubBlocks(ctx, track.CodecPrivate, blocks, emit)
	}
	return fmt.Errorf("not a picture subtitle track: %s", track.CodecID)
}

// pictureBlocks reads the blocks of a picture subtitle track of an addon's
// Matroska file through its index, as text and PGS tracks are read whole
// (see readBlocks): within the same bounds of requests, and of reads at
// once from its host and from every host.
func (s *Service) pictureBlocks(ctx context.Context, version library.Version, analysis media.Analysis, stream int) (container.Track, []container.Block, error) {
	release, err := s.hostReads.acquire(ctx, hostOf(version.URL))
	if err != nil {
		return container.Track{}, nil, err
	}
	defer release()
	select {
	case s.trackReads <- struct{}{}:
		defer func() { <-s.trackReads }()
	case <-ctx.Done():
		return container.Track{}, nil, ctx.Err()
	}
	src := s.open(version)
	defer src.Release()
	var m *container.Matroska
	err = s.readSized(ctx, version, analysis, src, func(size int64) error {
		var err error
		m, err = container.OpenMatroska(ctx, src, size)
		return err
	})
	if err != nil {
		return container.Track{}, nil, err
	}
	track, ok := streamTracks(analysis, m.Tracks())[stream]
	if !ok || !track.Decodable {
		return container.Track{}, nil, ErrNotLocated
	}
	blocks, err := m.SubtitleBlocks(ctx, newBoundedFetcher(src, s.trackShare), track.Number)
	s.noteRanges(version, src)
	return track, blocks, err
}

// copyPictures has FFmpeg copy a track, stream, out of a local file or
// disc, without conversion, into a Matroska file in dir, and reads its
// blocks. With zeroAt a track, not -1, its timestamps are shifted to start
// at zero by that track's start, as the remuxes of the file do.
func copyPictures(ctx context.Context, ffmpeg, dir string, in media.Input, stream, zeroAt int) (container.Track, []container.Block, error) {
	out, err := os.CreateTemp(dir, "polyfin-pictures-*.mks")
	if err != nil {
		return container.Track{}, nil, err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	// The track keeps the source's timestamps as the remuxes of the file
	// read them (-copyts, from zero for those that shift them), so that its
	// cues are on the timeline of the track's other deliveries.
	args := slices.Concat([]string{"-nostdin", "-v", "error", "-copyts"}, in.Args(), in.Opens(media.File))
	if zeroAt >= 0 {
		args = append(args, "-start_at_zero")
	}
	args = append(args, "-i", in.Path, "-map", "0:"+strconv.Itoa(stream), "-c", "copy", "-avoid_negative_ts", "disabled",
		"-fs", strconv.Itoa(maxPictureBytes), "-f", "matroska", "-y", out.Name())
	if zeroAt >= 0 {
		// FFmpeg shifts by the start of the tracks it reads: the track
		// counted from is read too, into nothing.
		args = append(args, "-map", "0:"+strconv.Itoa(zeroAt), "-c", "copy", "-f", "null", "-")
	}
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return container.Track{}, nil, fmt.Errorf("copy the track out: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	info, err := out.Stat()
	if err != nil {
		return container.Track{}, nil, err
	}
	r := fileReader{out}
	m, err := container.OpenMatroska(ctx, r, info.Size())
	if err != nil {
		return container.Track{}, nil, err
	}
	for _, track := range m.Tracks() {
		if track.Type == trackSubtitle {
			blocks, err := m.SubtitleBlocks(ctx, r, track.Number)
			return track, blocks, err
		}
	}
	return container.Track{}, nil, errors.New("FFmpeg copied no subtitle track")
}

// fileReader reads a file on disk as container reads files.
type fileReader struct{ file *os.File }

func (f fileReader) ReadAt(_ context.Context, p []byte, off int64) (int, error) {
	return f.file.ReadAt(p, off)
}

func (f fileReader) Fetch(_ context.Context, off int64, n int) ([]byte, error) {
	data := make([]byte, n)
	read, err := f.file.ReadAt(data, off)
	if errors.Is(err, io.EOF) && read > 0 {
		err = nil
	}
	return data[:read], err
}

// waitForLanguage remembers a track left unread for want of the data of
// language, to read it once the data is there, and reports whether that
// data is to be downloaded now: with the setting on, when it can be, is
// not being downloaded, and did not fail to within fetchRetry. It then
// counts as being downloaded. The caller holds s.pictures.mu.
func (s *Service) waitForLanguage(language string, job ocrJob) bool {
	s.pictures.missing[language] = true
	waiting := s.pictures.waiting[language]
	if len(waiting) < maxWaiting && !slices.ContainsFunc(waiting, func(j ocrJob) bool { return j.track.key == job.track.key }) {
		s.pictures.waiting[language] = append(waiting, job)
	}
	fetcher := s.pictures.fetcher
	if !s.settings().SubtitleOCRDownload || fetcher == nil || s.pictures.fetching[language] || !fetcher.Downloadable(language) {
		return false
	}
	if failure, failed := s.pictures.fetchFailed[language]; failed && s.pictures.now().Sub(failure.at) < fetchRetry {
		return false
	}
	s.pictures.fetching[language] = true
	return true
}

// fetchLanguage downloads the data of a missing language by itself, then
// reads the tracks waiting for it.
func (s *Service) fetchLanguage(language string) {
	s.pictures.mu.Lock()
	fetcher := s.pictures.fetcher
	s.pictures.mu.Unlock()
	s.logger.Info("Downloading Tesseract's data for a language picture subtitles are in", "language", language)
	ctx, cancel := context.WithTimeout(context.Background(), ocrReadTime)
	defer cancel()
	s.languageFetched(language, fetcher.Download(ctx, language), true)
}

// DownloadLanguage downloads the data of language, a Tesseract code, as
// Health's Download button asks, then reads the tracks waiting for it.
func (s *Service) DownloadLanguage(ctx context.Context, language string) error {
	s.pictures.mu.Lock()
	fetcher := s.pictures.fetcher
	s.pictures.mu.Unlock()
	if fetcher == nil {
		return ocr.ErrNoDataDir
	}
	err := fetcher.Download(ctx, language)
	s.languageFetched(language, err, false)
	return err
}

// languageFetched records how the download of a language's data went,
// a download by itself when byItself: a failure for a missing language,
// which Health tells and which holds the next download by itself back for
// fetchRetry, or the data there, whose waiting tracks are read. A
// download by itself stops counting as being downloaded in the same
// step, so that a track needing the language meanwhile waits for it, and
// starts no second download that its failure would have held back.
func (s *Service) languageFetched(language string, err error, byItself bool) {
	if err == nil {
		s.logger.Info("Downloaded Tesseract's data for a language", "language", language)
	} else {
		s.logger.Warn("Tesseract's data for a language could not be downloaded", "language", language, "error", err)
	}
	s.pictures.mu.Lock()
	defer s.pictures.mu.Unlock()
	if byItself {
		delete(s.pictures.fetching, language)
	}
	if err == nil {
		s.languageAdded(language)
	} else if s.pictures.missing[language] {
		s.pictures.fetchFailed[language] = fetchFailure{s.pictures.now(), err}
	}
}

// languageAdded queues the tracks waiting for the data of language, now
// there, downloaded or added by hand, and counts it among the languages
// added. The caller holds s.pictures.mu.
func (s *Service) languageAdded(language string) {
	s.pictures.languagesAdded++
	s.queueJobs(s.pictures.waiting[language])
	delete(s.pictures.waiting, language)
	delete(s.pictures.missing, language)
	delete(s.pictures.fetchFailed, language)
}

// MissingLanguages lists the languages, by Tesseract's codes, of the
// tracks left unread for want of their data, which Tesseract still lacks.
// The tracks of those it no longer lacks, their data added, are read.
func (s *Service) MissingLanguages(ctx context.Context) []MissingLanguage {
	s.pictures.mu.Lock()
	reader := s.pictures.reader
	missing := make([]string, 0, len(s.pictures.missing))
	for language := range s.pictures.missing {
		missing = append(missing, language)
	}
	s.pictures.mu.Unlock()
	if reader == nil || len(missing) == 0 {
		return nil
	}
	available, err := reader.Languages(ctx)
	if err != nil {
		return nil
	}
	slices.Sort(missing)
	var languages []MissingLanguage
	for _, language := range missing {
		if slices.Contains(available, language) {
			s.pictures.mu.Lock()
			s.languageAdded(language)
			s.pictures.mu.Unlock()
			continue
		}
		s.pictures.mu.Lock()
		l := MissingLanguage{Language: language, Downloadable: s.pictures.fetcher != nil && s.pictures.fetcher.Downloadable(language)}
		if failure, failed := s.pictures.fetchFailed[language]; failed {
			l.Error = failure.err.Error()
		}
		s.pictures.mu.Unlock()
		languages = append(languages, l)
	}
	return languages
}
