// Package media analyzes video sources with ffprobe: their container,
// duration, bitrate, tracks and chapters.
package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	neturl "net/url"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrNotMedia reports a source ffprobe could not read as a video.
var ErrNotMedia = errors.New("not a playable video")

// ErrUnreadable is an ErrNotMedia of a source ffprobe could not read at
// all, as when it holds no media: ffprobe failed, where a source read
// without a video track is only an ErrNotMedia. It reads as ErrNotMedia.
var ErrUnreadable error = unreadable{}

type unreadable struct{}

func (unreadable) Error() string { return ErrNotMedia.Error() }

func (unreadable) Unwrap() error { return ErrNotMedia }

// Analysis is what ffprobe found in a source.
type Analysis struct {
	// Format is ffprobe's container name list, such as "matroska,webm" or
	// "mov,mp4,m4a,3gp,3g2,mj2".
	Format   string        `json:"format"`
	Duration time.Duration `json:"duration"`
	Size     int64         `json:"size,omitempty"`
	// Bitrate is the overall bitrate in bits per second.
	Bitrate int64    `json:"bitrate,omitempty"`
	Streams []Stream `json:"streams"`
	// Chapters are in the order of the file, which is by start.
	Chapters []Chapter `json:"chapters,omitempty"`
	// Remote marks a source ffprobe read over the network rather than from
	// a file: Jellyfin describes the tracks of such sources a little
	// differently.
	Remote bool `json:"remote,omitempty"`
}

// Chapter is a chapter of a source, as its container marks it.
type Chapter struct {
	Start time.Duration `json:"start"`
	End   time.Duration `json:"end"`
	// Title is the chapter's name in the file, empty when it has none.
	Title string `json:"title,omitempty"`
}

// Stream is a track of a source.
type Stream struct {
	Index int `json:"index"`
	// ID is the stream's identifier in its container, as FFmpeg writes it,
	// such as "0x80" for a DVD's first AC-3 track; empty when it has none.
	ID string `json:"id,omitempty"`
	// Type is "video", "audio", "subtitle", "attachment" or "data".
	Type     string `json:"type"`
	Codec    string `json:"codec,omitempty"`
	CodecTag string `json:"codecTag,omitempty"`
	Profile  string `json:"profile,omitempty"`
	Bitrate  int64  `json:"bitrate,omitempty"`
	Language string `json:"language,omitempty"`
	Title    string `json:"title,omitempty"`
	Default  bool   `json:"default,omitempty"`
	Forced   bool   `json:"forced,omitempty"`
	// Variant is the BANDWIDTH of the variant of an HLS master playlist
	// the track belongs to, as FFmpeg tags it: 0 for a track several
	// variants share, and for one of a media playlist.
	Variant int64 `json:"variant,omitempty"`
	// HearingImpaired marks subtitles for the deaf and hard of hearing.
	HearingImpaired bool `json:"hearingImpaired,omitempty"`
	// Original marks a track in the work's original language.
	Original bool `json:"original,omitempty"`
	// AttachedPicture marks cover art stored as a video track.
	AttachedPicture bool `json:"attachedPicture,omitempty"`
	// TimeBase is the unit of the track's timestamps, such as "1/1000".
	TimeBase string `json:"timeBase,omitempty"`
	// FileName, MimeType and Comment describe an attached file, such as a
	// font an ASS track uses, or cover art.
	FileName string `json:"fileName,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Comment  string `json:"comment,omitempty"`

	// Video.
	Level          int     `json:"level,omitempty"`
	Width          int     `json:"width,omitempty"`
	Height         int     `json:"height,omitempty"`
	PixelFormat    string  `json:"pixelFormat,omitempty"`
	BitDepth       int     `json:"bitDepth,omitempty"`
	FrameRate      float64 `json:"frameRate,omitempty"`
	AverageRate    float64 `json:"averageRate,omitempty"`
	AspectRatio    string  `json:"aspectRatio,omitempty"`
	SampleAspect   string  `json:"sampleAspect,omitempty"`
	ColorRange     string  `json:"colorRange,omitempty"`
	ColorSpace     string  `json:"colorSpace,omitempty"`
	ColorTransfer  string  `json:"colorTransfer,omitempty"`
	ColorPrimaries string  `json:"colorPrimaries,omitempty"`
	FieldOrder     string  `json:"fieldOrder,omitempty"`
	RefFrames      int     `json:"refFrames,omitempty"`
	IsAVC          bool    `json:"isAvc,omitempty"`
	// NalLengthSize is the size of H.264 and HEVC NAL unit lengths, such
	// as "4", when the stream stores them so.
	NalLengthSize string `json:"nalLengthSize,omitempty"`
	// DolbyVision is the Dolby Vision configuration, when present.
	DolbyVision *DolbyVision `json:"dolbyVision,omitempty"`
	// HDR10Plus marks dynamic HDR10+ metadata.
	HDR10Plus bool `json:"hdr10Plus,omitempty"`
	// MasteringDisplay tells whether the frames of a PQ (HDR10) video track
	// carry the static metadata of the display it was mastered on (SMPTE
	// ST 2086), which Intel's tone mapping requires: from the container at
	// analysis, or from the first frame, read once for an Intel GPU. Nil is
	// unknown: the container told nothing and no first frame was read yet,
	// a track of another transfer, or a frame that could not be read.
	MasteringDisplay *bool `json:"masteringDisplay,omitempty"`

	// Audio.
	Channels      int    `json:"channels,omitempty"`
	ChannelLayout string `json:"channelLayout,omitempty"`
	SampleRate    int    `json:"sampleRate,omitempty"`
	SampleBits    int    `json:"sampleBits,omitempty"`
}

// DolbyVision is a Dolby Vision configuration record.
type DolbyVision struct {
	VersionMajor int `json:"versionMajor"`
	VersionMinor int `json:"versionMinor"`
	Profile      int `json:"profile"`
	Level        int `json:"level"`
	// Compatibility is the base layer signal compatibility: 1 HDR10, 2 SDR,
	// 4 HLG, 6 Blu-ray HDR10, 0 none.
	Compatibility int  `json:"compatibility"`
	RPU           bool `json:"rpu"`
	EL            bool `json:"el"`
	BL            bool `json:"bl"`
}

// Prober runs ffprobe.
type Prober struct {
	// Path is the ffprobe executable.
	Path    string
	Timeout time.Duration
	// Reads is what Polyfin found the source ffprobe reads on its loopback
	// interface to be: a file unless set (see Opens).
	Reads Reading
}

// probeRequest is how many bytes each of ffprobe's HTTP requests of a
// file asks for, its first included: one block of the source cache, which
// fetches whole blocks. Asked open-ended, a request had the loopback
// interface send what the socket's buffers take, megabytes past what
// ffprobe reads, which the cache then fetched from the file's host.
const probeRequest = 1 << 20

// Probe analyzes the source at url, which ffprobe reads over HTTP. A PQ
// video track's mastering display is known only when its container tells
// it: reading its first frame (see MasteringDisplay) is left to the Intel
// GPUs that need it. A file is read probeRequest bytes a request; a
// playlist or a manifest, whose segments are files of their own, as each
// asks.
func (p Prober) Probe(ctx context.Context, url string) (Analysis, error) {
	// Enough to find every track of a remote file without reading far.
	options := []string{"-probesize", "20M", "-analyzeduration", "10M"}
	if p.Reads == File {
		size := strconv.Itoa(probeRequest)
		options = append(options, "-initial_request_size", size, "-request_size", size)
	}
	return p.probe(ctx, url, options...)
}

// Input is what FFmpeg and ffprobe read a version from when it is not one
// file they read over HTTP: a disc on the server's disk, read by one of
// FFmpeg's demuxers or protocols.
type Input struct {
	// Format is the demuxer, such as dvdvideo; empty lets FFmpeg choose,
	// as it does for a protocol's address.
	Format string
	// Options are the demuxer's or the protocol's, such as -title 2.
	Options []string
	// Path is what FFmpeg opens: a folder, an image file, or a protocol's
	// address.
	Path string
	// Languages are the languages of its tracks, ISO 639-1 codes by their
	// stream's identifier (see Stream.ID), as a disc's own tables tell them
	// where its demuxer does not.
	Languages map[string]string
	// Duration is how long it plays, as a disc's own tables tell it where
	// its demuxer cannot; 0 when the demuxer tells it.
	Duration time.Duration
}

// Args are FFmpeg's options for reading the input, which go before its -i.
func (in Input) Args() []string {
	var args []string
	if in.Format != "" {
		args = append(args, "-f", in.Format)
	}
	return append(args, in.Options...)
}

// Opens are Opens' options for reading the input as reads: none for a
// disc's path, read by the demuxer Polyfin chose for it, which opens the
// disc's files itself.
func (in Input) Opens(reads Reading) []string {
	if in.Format != "" && filePath(in.Path) {
		return nil
	}
	return Opens(in.Path, reads)
}

// ProbeInput analyzes the version FFmpeg reads from in, as Probe does a
// file over HTTP.
func (p Prober) ProbeInput(ctx context.Context, in Input) (Analysis, error) {
	data, err := p.run(ctx, in, false, slices.Concat(analysisSections, []string{"-probesize", "20M", "-analyzeduration", "10M"}, in.Args())...)
	if err != nil {
		return Analysis{}, err
	}
	return Parse(data)
}

// NeedsMasteringProbe reports whether stream is a PQ video track whose
// mastering display is not known yet.
func NeedsMasteringProbe(stream Stream) bool {
	return stream.Type == "video" && !stream.AttachedPicture && stream.ColorTransfer == "smpte2084" && stream.MasteringDisplay == nil
}

// MasteringDisplay reports whether the first frame of the video track at
// index in the source in carries the mastering display metadata of HDR10:
// from the video's own SEI, or from its container, which FFmpeg's decoder
// passes on to every frame. ffprobe opens the source as Probe does a URL,
// or ProbeInput an input of its own, then reads that track's first packet
// and decodes its frame.
func (p Prober) MasteringDisplay(ctx context.Context, in Input, index int) (bool, error) {
	// A file over HTTP is read again when the connection drops.
	remote := strings.Contains(in.Path, "://")
	data, err := p.run(ctx, in, remote, slices.Concat(in.Args(), []string{"-select_streams", strconv.Itoa(index), "-show_frames",
		"-read_intervals", "%+#1", "-show_entries", "frame=stream_index:frame_side_data=side_data_type"})...)
	if err != nil {
		return false, err
	}
	var frames struct {
		Frames []struct {
			SideData []sideData `json:"side_data_list"`
		} `json:"frames"`
	}
	if err := json.Unmarshal(data, &frames); err != nil {
		return false, err
	}
	if len(frames.Frames) == 0 {
		return false, fmt.Errorf("%w: no frame of track %d", ErrNotMedia, index)
	}
	return slices.ContainsFunc(frames.Frames[0].SideData, func(s sideData) bool { return s.Type == masteringDisplayType }), nil
}

// sideData is the side data of a frame, as ffprobe names it.
type sideData struct {
	Type string `json:"side_data_type"`
}

// masteringDisplayType is FFmpeg's name of the mastering display metadata,
// in a track's side data and in a frame's alike.
const masteringDisplayType = "Mastering display metadata"

// LiveOptions are the options FFmpeg and ffprobe read a live HLS stream
// with: segments of any name, as some live sources name them oddly. The
// demuxer still checks that each segment's content matches its name.
var LiveOptions = []string{"-allowed_extensions", "ALL", "-allowed_segment_extensions", "ALL"}

// ProbeLive analyzes a live stream at url, an HLS playlist, a DASH
// manifest or an endless stream, reading about a second of it, with
// options for its demuxer after LiveOptions, such as a DASH stream's keys.
// It never reconnects: a live stream that ends while it is read is a
// failure, told at once.
func (p Prober) ProbeLive(ctx context.Context, url string, options ...string) (Analysis, error) {
	data, err := p.run(ctx, Input{Path: url}, false, slices.Concat(analysisSections, []string{"-probesize", "1M", "-analyzeduration", "1M"}, LiveOptions, options)...)
	if err != nil {
		return Analysis{}, err
	}
	return Parse(data)
}

// decodedPackets is how many packets of a track Decodes reads.
const decodedPackets = 8

// Decodes reports whether the first packets ffprobe reads of the track at
// index in the source, decodedPackets of them, all decode into frames
// without an error: an encrypted track does not, read with a wrong key.
// The garbage a wrong key makes of a picture sometimes decodes, but not
// of several pictures in a row. The decoder runs on one thread and gives
// up at the first error, so that the answer is the same however busy the
// host is.
func (p Prober) Decodes(ctx context.Context, in Input, index int) (bool, error) {
	data, err := p.run(ctx, in, false, slices.Concat(in.Args(), []string{"-threads", "1", "-err_detect", "explode",
		"-select_streams", strconv.Itoa(index), "-show_frames", "-read_intervals", "%+#" + strconv.Itoa(decodedPackets),
		"-show_entries", "frame=decode_error_flags"})...)
	if err != nil {
		return false, err
	}
	var frames struct {
		Frames []struct {
			Errors int `json:"decode_error_flags"`
		} `json:"frames"`
	}
	if err := json.Unmarshal(data, &frames); err != nil {
		return false, err
	}
	for _, frame := range frames.Frames {
		if frame.Errors != 0 {
			return false, nil
		}
	}
	return len(frames.Frames) >= decodedPackets, nil
}

// DASHKeys reports whether ffprobe's DASH demuxer is there (dash), and
// takes decryption keys by key ID (keys), as FFmpeg's builds Polyfin
// ships do: those built without libxml2 have no DASH demuxer.
func (p Prober) DASHKeys(ctx context.Context) (dash, keys bool) {
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, p.Path, "-hide_banner", "-h", "demuxer=dash").Output()
	if err != nil {
		return false, false
	}
	dash = bytes.Contains(out, []byte("Demuxer dash"))
	return dash, dash && bytes.Contains(out, []byte("cenc_decryption_keys"))
}

// probe runs ffprobe on url with options, reconnecting when the
// connection drops, as remote files need.
func (p Prober) probe(ctx context.Context, url string, options ...string) (Analysis, error) {
	data, err := p.run(ctx, Input{Path: url}, true, append(slices.Clone(analysisSections), options...)...)
	if err != nil {
		return Analysis{}, err
	}
	return Parse(data)
}

// analysisSections are the sections of ffprobe's output an analysis reads.
var analysisSections = []string{"-show_format", "-show_streams", "-show_chapters"}

// run runs ffprobe on the input in with options, which choose what it
// shows, and returns its JSON output, reconnecting when asked. It names
// what ffprobe may open for it (see Input.Opens).
func (p Prober) run(ctx context.Context, in Input, reconnect bool, options ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()
	url := in.Path
	args := slices.Concat([]string{"-v", "error", "-print_format", "json"}, options, in.Opens(p.Reads))
	if reconnect {
		args = append(args, "-reconnect", "1", "-reconnect_streamed", "1")
	}
	command := exec.CommandContext(ctx, p.Path, append(args, "-i", url)...)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("ffprobe: %w", ctx.Err())
		}
		// Only an ffprobe that ran says something of the source: one that
		// could not start, missing, says nothing.
		if _, ran := errors.AsType[*exec.ExitError](err); !ran {
			return nil, fmt.Errorf("ffprobe: %w", err)
		}
		// ffprobe's message may quote the URL: keep only its last line, and
		// only once the URL is removed. It may quote an option's value too,
		// one it refused: a decryption key's never shows.
		message := strings.TrimSpace(stderr.String())
		if i := strings.LastIndexByte(message, '\n'); i >= 0 {
			message = message[i+1:]
		}
		message = strings.ReplaceAll(message, url, "<source>")
		for i, option := range options[:max(len(options)-1, 0)] {
			if slices.Contains(secretOptions, option) && options[i+1] != "" {
				message = strings.ReplaceAll(message, options[i+1], "<keys>")
			}
		}
		if mismatch := segmentMismatch(stderr.String()); mismatch != "" {
			message += " (" + mismatch + ")"
		}
		return nil, fmt.Errorf("%w: ffprobe: %v: %s", ErrUnreadable, err, message)
	}
	return stdout.Bytes(), nil
}

// secretOptions are the demuxer options whose values are secrets: the
// keys that decrypt a stream.
var secretOptions = []string{"-cenc_decryption_keys", "-cenc_decryption_key", "-decryption_key", "-decryption_keys"}

// mismatchLine is how FFmpeg's HLS demuxer says it refused a segment
// whose name is none of those of the format it found in it.
const mismatchLine = " mismatches allowed extensions in url "

// segmentMismatch is the line of stderr in which FFmpeg's HLS demuxer
// refused a segment by its name, its address cut to its file name, ""
// for none: the only line that says why it found invalid data.
func segmentMismatch(stderr string) string {
	for line := range strings.Lines(stderr) {
		before, address, found := strings.Cut(strings.TrimSpace(line), mismatchLine)
		if !found {
			continue
		}
		// The line starts with the demuxer, such as "[hls @ 0x7f…] ".
		if _, rest, ok := strings.Cut(before, "] "); ok && strings.HasPrefix(before, "[") {
			before = rest
		}
		if i := strings.IndexAny(address, "?#"); i >= 0 {
			address = address[:i]
		}
		name := address[strings.LastIndexByte(address, '/')+1:]
		if unescaped, err := neturl.PathUnescape(name); err == nil {
			name = unescaped
		}
		return before + mismatchLine + name
	}
	return ""
}

// Parse reads ffprobe's JSON output of a video: one without a video track
// is not one.
func Parse(data []byte) (Analysis, error) {
	analysis, err := parse(data)
	if err != nil {
		return Analysis{}, err
	}
	if !slices.ContainsFunc(analysis.Streams, func(s Stream) bool { return s.Type == "video" && !s.AttachedPicture }) {
		return Analysis{}, fmt.Errorf("%w: no video track", ErrNotMedia)
	}
	return analysis, nil
}

// parse reads ffprobe's JSON output, whatever its tracks.
func parse(data []byte) (Analysis, error) {
	var raw probeOutput
	if err := json.Unmarshal(data, &raw); err != nil {
		return Analysis{}, fmt.Errorf("%w: unreadable ffprobe output: %v", ErrNotMedia, err)
	}
	analysis := Analysis{
		Format:   raw.Format.FormatName,
		Remote:   strings.Contains(raw.Format.Filename, "://"),
		Duration: seconds(raw.Format.Duration),
		Size:     integer(raw.Format.Size),
		Bitrate:  integer(raw.Format.BitRate),
	}
	for _, s := range raw.Streams {
		stream := Stream{
			Index:           s.Index,
			ID:              s.ID,
			Type:            s.CodecType,
			Codec:           s.CodecName,
			CodecTag:        s.CodecTagString,
			Profile:         s.Profile,
			Bitrate:         integer(s.BitRate),
			Language:        tag(s.Tags, "language"),
			Title:           tag(s.Tags, "title"),
			Variant:         integer(tag(s.Tags, "variant_bitrate")),
			Default:         s.Disposition["default"] == 1,
			Forced:          s.Disposition["forced"] == 1,
			HearingImpaired: s.Disposition["hearing_impaired"] == 1,
			Original:        s.Disposition["original"] == 1,
			AttachedPicture: s.Disposition["attached_pic"] == 1,
			TimeBase:        s.TimeBase,
			FileName:        tag(s.Tags, "filename"),
			MimeType:        tag(s.Tags, "mimetype"),
			Comment:         tag(s.Tags, "comment"),
			Level:           s.Level,
			Width:           s.Width,
			Height:          s.Height,
			PixelFormat:     s.PixFmt,
			BitDepth:        int(integer(s.BitsPerRawSample)),
			FrameRate:       rate(s.RFrameRate),
			AverageRate:     rate(s.AvgFrameRate),
			AspectRatio:     s.DisplayAspectRatio,
			SampleAspect:    s.SampleAspectRatio,
			ColorRange:      s.ColorRange,
			ColorSpace:      s.ColorSpace,
			ColorTransfer:   s.ColorTransfer,
			ColorPrimaries:  s.ColorPrimaries,
			FieldOrder:      s.FieldOrder,
			RefFrames:       s.Refs,
			IsAVC:           s.IsAVC == "true",
			NalLengthSize:   s.NalLengthSize,
			Channels:        s.Channels,
			ChannelLayout:   s.ChannelLayout,
			SampleRate:      int(integer(s.SampleRate)),
			SampleBits:      s.BitsPerSample,
		}
		if stream.Bitrate == 0 {
			// Matroska keeps track statistics in tags written by mkvmerge.
			stream.Bitrate = integer(tag(s.Tags, "BPS"))
		}
		if stream.Type == "video" && stream.BitDepth == 0 {
			stream.BitDepth = pixelBitDepth(stream.PixelFormat)
		}
		for _, side := range s.SideDataList {
			switch side.Type {
			case "DOVI configuration record":
				stream.DolbyVision = &DolbyVision{
					VersionMajor:  side.DVVersionMajor,
					VersionMinor:  side.DVVersionMinor,
					Profile:       side.DVProfile,
					Level:         side.DVLevel,
					Compatibility: side.DVBLSignalCompatibilityID,
					RPU:           side.RPUPresentFlag == 1,
					EL:            side.ELPresentFlag == 1,
					BL:            side.BLPresentFlag == 1,
				}
			case "HDR Dynamic Metadata SMPTE2094-40 (HDR10+)":
				stream.HDR10Plus = true
			case masteringDisplayType:
				stream.MasteringDisplay = new(true)
			}
		}
		analysis.Streams = append(analysis.Streams, stream)
	}
	for _, c := range raw.Chapters {
		analysis.Chapters = append(analysis.Chapters, Chapter{
			Start: seconds(c.StartTime),
			End:   seconds(c.EndTime),
			Title: tag(c.Tags, "title"),
		})
	}
	// ffprobe tells, of an HLS playlist, the playlist's own bytes and the
	// bitrate they make over the stream's duration: neither is the
	// stream's. Its size stays unknown, and its bitrate is that of the
	// variant Polyfin plays, its first video.
	if hlsFormat(analysis.Format) {
		analysis.Size = 0
		played, _ := firstTrack(analysis.Streams)
		analysis.Bitrate = VariantBitrate(analysis, played)
	}
	return analysis, nil
}

type probeOutput struct {
	Format struct {
		FormatName string `json:"format_name"`
		Filename   string `json:"filename"`
		Duration   string `json:"duration"`
		Size       string `json:"size"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
	Streams []struct {
		Index              int               `json:"index"`
		ID                 string            `json:"id"`
		CodecName          string            `json:"codec_name"`
		CodecType          string            `json:"codec_type"`
		CodecTagString     string            `json:"codec_tag_string"`
		Profile            string            `json:"profile"`
		Level              int               `json:"level"`
		Width              int               `json:"width"`
		Height             int               `json:"height"`
		PixFmt             string            `json:"pix_fmt"`
		BitsPerRawSample   string            `json:"bits_per_raw_sample"`
		RFrameRate         string            `json:"r_frame_rate"`
		AvgFrameRate       string            `json:"avg_frame_rate"`
		SampleAspectRatio  string            `json:"sample_aspect_ratio"`
		DisplayAspectRatio string            `json:"display_aspect_ratio"`
		ColorRange         string            `json:"color_range"`
		ColorSpace         string            `json:"color_space"`
		ColorTransfer      string            `json:"color_transfer"`
		ColorPrimaries     string            `json:"color_primaries"`
		FieldOrder         string            `json:"field_order"`
		Refs               int               `json:"refs"`
		IsAVC              string            `json:"is_avc"`
		NalLengthSize      string            `json:"nal_length_size"`
		TimeBase           string            `json:"time_base"`
		BitRate            string            `json:"bit_rate"`
		Channels           int               `json:"channels"`
		ChannelLayout      string            `json:"channel_layout"`
		SampleRate         string            `json:"sample_rate"`
		BitsPerSample      int               `json:"bits_per_sample"`
		Disposition        map[string]int    `json:"disposition"`
		Tags               map[string]string `json:"tags"`
		SideDataList       []struct {
			Type                      string `json:"side_data_type"`
			DVProfile                 int    `json:"dv_profile"`
			DVVersionMajor            int    `json:"dv_version_major"`
			DVVersionMinor            int    `json:"dv_version_minor"`
			DVLevel                   int    `json:"dv_level"`
			RPUPresentFlag            int    `json:"rpu_present_flag"`
			ELPresentFlag             int    `json:"el_present_flag"`
			BLPresentFlag             int    `json:"bl_present_flag"`
			DVBLSignalCompatibilityID int    `json:"dv_bl_signal_compatibility_id"`
		} `json:"side_data_list"`
	} `json:"streams"`
	Chapters []struct {
		StartTime string            `json:"start_time"`
		EndTime   string            `json:"end_time"`
		Tags      map[string]string `json:"tags"`
	} `json:"chapters"`
}

// tag reads a tag whatever its letter case, as containers differ: Matroska
// statistics tags may also carry a language suffix ("BPS-eng").
func tag(tags map[string]string, name string) string {
	for key, value := range tags {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	for key, value := range tags {
		if prefix, _, ok := strings.Cut(key, "-"); ok && strings.EqualFold(prefix, name) {
			return value
		}
	}
	return ""
}

func integer(value string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	return n
}

// MaxDuration is the longest a file is taken to last, ten days: well
// above the longest recordings, audiobooks and mixes, and short enough
// that what is counted from a duration, such as the segments a version is
// cut into, stays small.
const MaxDuration = 240 * time.Hour

// seconds reads a time ffprobe prints in seconds: zero for none, and for
// one that cannot be read, is negative or passes MaxDuration, which is a
// number its file states rather than a length. A version without a
// duration is not cut into segments, and its stream plays as one without
// an end does.
func seconds(value string) time.Duration {
	f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(f) || f < 0 || f > MaxDuration.Seconds() {
		return 0
	}
	return time.Duration(f * float64(time.Second))
}

// rate reads a frame rate written as a fraction.
func rate(value string) float64 {
	numerator, denominator, ok := strings.Cut(value, "/")
	n, err := strconv.ParseFloat(numerator, 64)
	if err != nil {
		return 0
	}
	if !ok {
		return n
	}
	d, err := strconv.ParseFloat(denominator, 64)
	if err != nil || d == 0 {
		return 0
	}
	return n / d
}

// pixelBitDepth infers the bit depth of a pixel format when ffprobe does
// not report it, from names such as "yuv420p10le".
func pixelBitDepth(format string) int {
	for _, depth := range []int{16, 14, 12, 10, 9} {
		if strings.Contains(format, "p"+strconv.Itoa(depth)) {
			return depth
		}
	}
	if format != "" {
		return 8
	}
	return 0
}
