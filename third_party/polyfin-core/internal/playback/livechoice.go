package playback

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/localization"
	"github.com/moodiness/polyfin/internal/media"
)

// KnownLive returns what a live stream was found to hold, without reaching
// its source: its analysis, else the one kept for it (see shape) while it
// is trusted, which it then keeps in memory as AnalyzeLive does.
func (s *Service) KnownLive(ctx context.Context, version accounts.ID) (media.Analysis, bool) {
	if analysis, ok := s.Analyzed(ctx, version); ok {
		return analysis, true
	}
	if analysis, at, ok := s.shape(ctx, version); ok && time.Since(at) < shapeLife {
		s.analyses.Put(version, analysis)
		return analysis, true
	}
	return media.Analysis{}, false
}

// TallestFirst orders a channel's streams for a start, a play's or a
// recording's: from the tallest down, by the height of the video a live
// encoding reads (see LiveVideo) when the stream was found to hold it
// (see KnownLive), else by the height its labels give (see
// library.LabelHeight). Streams of the same height keep their order, and
// those of no known height come last, in theirs. A stream whose source
// sent nothing in time or refused it lately, which no start leaves out,
// comes after the others (see liveFailed). An IPTV channel's streams keep
// their order: its line-up's, best quality first after the
// administrator's order (see iptv.Service.Streams).
func (s *Service) TallestFirst(ctx context.Context, versions []library.Version) []library.Version {
	if len(versions) < 2 || slices.ContainsFunc(versions, func(v library.Version) bool { return strings.HasPrefix(v.Origin.ID, iptv.IDPrefix) }) {
		return versions
	}
	heights := make(map[accounts.ID]int, len(versions))
	unanswered := make(map[accounts.ID]int, len(versions))
	for _, version := range versions {
		heights[version.ID] = version.Height
		if analysis, ok := s.KnownLive(ctx, version.ID); ok {
			if video, ok := LiveVideo(analysis); ok && video.Height > 0 {
				heights[version.ID] = video.Height
			}
		}
		if _, ok := s.unanswered.Get(version.ID); ok {
			unanswered[version.ID] = 1
		}
	}
	ordered := slices.Clone(versions)
	slices.SortStableFunc(ordered, func(a, b library.Version) int {
		return cmp.Or(cmp.Compare(unanswered[a.ID], unanswered[b.ID]), cmp.Compare(heights[b.ID], heights[a.ID]))
	})
	return ordered
}

// variantAudio is the audio track a live encoding reads with video, given
// the one asked for: that one, unless the stream is an HLS master playlist
// and it belongs to another variant than video's (see media.Stream.Variant),
// whose segments FFmpeg would then read as well. It is then the track of
// video's variant in its language, the one of the same codec and channels
// if there is one, else the first; the track asked for stays when video's
// variant has none in its language. A track several variants share, or
// none (-1), stays as it is.
func variantAudio(analysis media.Analysis, video media.Stream, audio int) int {
	asked, ok := streamOf(analysis, audio)
	if !ok || asked.Type != "audio" || !HLS(analysis) || video.Variant == 0 || asked.Variant == 0 || asked.Variant == video.Variant {
		return audio
	}
	var same []media.Stream
	for _, stream := range analysis.Streams {
		if stream.Type == "audio" && stream.Variant == video.Variant && sameAudioLanguage(stream.Language, asked.Language) {
			same = append(same, stream)
		}
	}
	if len(same) == 0 {
		return audio
	}
	if i := slices.IndexFunc(same, func(s media.Stream) bool { return s.Codec == asked.Codec && s.Channels == asked.Channels }); i >= 0 {
		return same[i].Index
	}
	return same[0].Index
}

// PlayedAudio is the audio track a live encoding reads when audio is
// asked: of an HLS master playlist, its match in the variant of the video
// it reads (see variantAudio), which the decision to copy it or convert it
// is to check; the track asked otherwise.
func PlayedAudio(analysis media.Analysis, audio int) int {
	video, ok := LiveVideo(analysis)
	if !ok {
		return audio
	}
	return variantAudio(analysis, video, audio)
}

// sameAudioLanguage reports whether two audio tracks speak the same
// language: the same one, or none told for either.
func sameAudioLanguage(a, b string) bool {
	if localization.Undetermined(a) || localization.Undetermined(b) {
		return localization.Undetermined(a) && localization.Undetermined(b)
	}
	return localization.SameLanguage(a, b)
}

// PlayedVariant is what a live HLS analysis plays as a live encoding reads
// it: the video it reads (see LiveVideo) first, then the other tracks of
// its variant and those several variants share, those of the other
// variants left out. Any other analysis is as it is: a title plays its
// first video (see videoOf), and a live stream of one variant is read
// whole.
func PlayedVariant(analysis media.Analysis) media.Analysis {
	video, ok := LiveVideo(analysis)
	if !ok || !HLS(analysis) || !Endless(analysis) {
		return analysis
	}
	streams := make([]media.Stream, 0, len(analysis.Streams))
	streams = append(streams, video)
	for _, stream := range analysis.Streams {
		if stream.Index != video.Index && (video.Variant == 0 || stream.Variant == 0 || stream.Variant == video.Variant) {
			streams = append(streams, stream)
		}
	}
	played := analysis
	played.Streams = streams
	return played
}
