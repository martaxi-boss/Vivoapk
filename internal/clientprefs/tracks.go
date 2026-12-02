// Pure track ranking and remembered choices from Polyfin v0.100.1
// internal/jellyfin/{tracks,trackmemory}.go and
// internal/preferences/trackchoices.go (MIT, third_party/polyfin/LICENSE).
// MediaStream is only the subset read by those original functions.
package clientprefs

type MediaStream struct{
 Index int
 Type,Language,Title string
 IsDefault,IsForced,IsHearingImpaired,IsExternal,OwnFile,IsTextSubtitleStream bool
 CopyOf *int
}
func intPointer(n int)*int{return &n}
func NewTrackPreferences(c UserConfiguration,choice TrackChoice)TrackPreferences{
 t:=baseTrackPreferences(c)
 t.audioRegion=TagVariant(t.audioLanguage)
 t.region=t.audioRegion
 t.rememberAudio,t.rememberSubtitles=c.RememberAudioSelections,c.RememberSubtitleSelections
 if t.rememberAudio{t.remembered.AudioLanguage,t.remembered.AudioVariant=choice.AudioLanguage,choice.AudioVariant}
 if t.rememberSubtitles{t.remembered.Subtitle=choice.Subtitle}
 return t
}
func(t TrackPreferences) Audio(s []MediaStream)*int{return t.audio(s)}
func(t TrackPreferences) Subtitle(s []MediaStream,a *int)*int{return t.subtitle(s,a)}
func(t TrackPreferences) Chosen(s []MediaStream,a,b *int)TrackChoice{return t.chosen(s,a,b)}
type TrackPreferences struct {
	audioLanguage string
	// audioRegion is the regional variant of audioLanguage preferred, of
	// AudioVariants, empty for none (see
	// accounts.User.AudioRegion).
	audioRegion string
	// region is the user's audio region whatever their audio language,
	// which ranks the tracks in a language they chose on a title (see
	// rememberedAudio).
	region string
	// playDefaultAudio plays the audio track flagged default whatever its
	// language.
	playDefaultAudio bool
	subtitleLanguage string
	// subtitleMode is one of subtitleModes.
	subtitleMode string
	// remembered is what the user chose of the title's tracks, which comes
	// before their languages, for the kinds of selection their
	// configuration remembers (see titleTracks).
	remembered                       TrackChoice
	rememberAudio, rememberSubtitles bool
}

func baseTrackPreferences(configuration UserConfiguration) TrackPreferences {
	preferences := TrackPreferences{
		playDefaultAudio: configuration.PlayDefaultAudioTrack,
		subtitleLanguage: configuration.SubtitleLanguagePreference,
		subtitleMode:     configuration.SubtitleMode,
	}
	if configuration.AudioLanguagePreference != nil {
		preferences.audioLanguage = *configuration.AudioLanguagePreference
	}
	return preferences
}

// audio is the audio track played unless the app asks for another, as
// Jellyfin chooses it: one in the preferred language, then the one flagged
// default, then the first; a user who plays the default track whatever its
// language gets the one flagged default first. Among the tracks in the
// preferred language, those of the preferred region come first, then
// those of no known region, then those of another. nil when there is
// none. A language the user chose on the title comes before all of these
// (see rememberedAudio), as their subtitle choice does in subtitle (see
// rememberedSubtitle).
func (t TrackPreferences) audio(streams []MediaStream) *int {
	if remembered := t.rememberedAudio(streams); remembered != nil {
		return remembered
	}
	rank := func(stream MediaStream) int {
		preferred, flagged := t.audioRank(stream), 0
		if stream.IsDefault {
			flagged = 1
		}
		if t.playDefaultAudio {
			return flagged<<2 | preferred
		}
		return preferred<<1 | flagged
	}
	best, bestRank := -1, -1
	for _, stream := range streams {
		if stream.Type != "Audio" {
			continue
		}
		if r := rank(stream); r > bestRank {
			best, bestRank = stream.Index, r
		}
	}
	if best < 0 {
		return nil
	}
	return intPointer(best)
}

// audioRank ranks an audio track for the preferred language and region,
// higher first, in 2 bits: 0 in another language; in the language, 3 in
// the region or without a region preferred, 2 of no known region (see
// AudioVariant), 1 of another region.
func (t TrackPreferences) audioRank(stream MediaStream) int {
	if !SameLanguage(stream.Language, t.audioLanguage) {
		return 0
	}
	if t.audioRegion == "" {
		return 3
	}
	switch AudioVariant(stream.Language, stream.Title) {
	case t.audioRegion:
		return 3
	case "":
		return 2
	}
	return 1
}

// subtitle is the subtitle shown unless the app asks for another, -1 for
// none, following the subtitle mode as Jellyfin 12.2 does, with tracks
// ranked as subtitleRank ranks them:
//
//   - Default shows the first track flagged default or forced.
//   - Always shows the first full (not forced) track in the preferred
//     language, else what OnlyForced shows.
//   - OnlyForced shows a forced track in the preferred language, else one
//     of no stated language.
//   - Smart shows the first track in the preferred language when the audio
//     is in another one, and none when no track is; when the audio is in
//     the preferred language, what OnlyForced shows.
//   - None shows none.
//
// When no language is preferred, every track counts as in the preferred
// language, as in Jellyfin.
//
// Polyfin differs from Jellyfin with subtitle files: Jellyfin shows the
// files next to a video before any embedded track, as somebody put them
// there for it. Addons find files for the title, not for the version, so
// Polyfin offers them but shows one only when it is in the preferred
// language (Always, Smart) and no embedded track is. Among files equal
// otherwise, those made for the video come first: those users added, and
// the version's own, beside a local file, listed with its stream or inside
// its torrent (see MediaStream.OwnFile), before the addons' files
// for the title. Among equal tracks, a text one in the same language is
// preferred to an image one, as an app may only take an image one burned
// into converted video. audio is the audio track that plays. The subtitle
// is absent when there are no subtitles at all, as Jellyfin reports it.
//
// The text copy of a picture subtitle (see playback.TextCopy) counts as
// its original: the original is chosen, and gives way to its copy only on
// an app that would need it burned in (see Handler.trackDecision).
func (t TrackPreferences) subtitle(streams []MediaStream, audio *int) *int {
	audioLanguage := ""
	var subtitles []MediaStream
	for _, stream := range streams {
		switch {
		case stream.Type == "Subtitle" && stream.CopyOf == nil:
			subtitles = append(subtitles, stream)
		case stream.Type == "Audio" && audio != nil && stream.Index == *audio:
			audioLanguage = stream.Language
		}
	}
	if len(subtitles) == 0 {
		return nil
	}
	if remembered := t.rememberedSubtitle(subtitles, audioLanguage); remembered != nil {
		return remembered
	}
	ranked := func(keep func(MediaStream) bool) *MediaStream {
		return bestSubtitle(subtitles, func(s MediaStream) int {
			if !keep(s) {
				return -1
			}
			return t.subtitleRank(s, audioLanguage)
		})
	}
	// onlyForced ranks forced tracks in the preferred language first, then
	// those of no stated language.
	onlyForced := func() *MediaStream {
		return bestSubtitle(subtitles, func(s MediaStream) int {
			matches, undetermined := t.matches(s), Undetermined(s.Language)
			if s.IsExternal || !s.IsForced || !matches && !undetermined {
				return -1
			}
			r := t.subtitleRank(s, audioLanguage)
			if undetermined {
				r |= 1 << subtitleRankBits
			}
			if matches {
				r |= 1 << (subtitleRankBits + 1)
			}
			return r
		})
	}
	// shown leaves out the files in another language than the preferred one.
	shown := func(s MediaStream) bool {
		return !s.IsExternal || SameLanguage(s.Language, t.subtitleLanguage)
	}
	var choice *MediaStream
	switch t.subtitleMode {
	case "None":
	case "Always":
		if choice = ranked(func(s MediaStream) bool { return !s.IsForced && t.matches(s) && shown(s) }); choice == nil {
			choice = onlyForced()
		}
	case "OnlyForced":
		choice = onlyForced()
	case "Smart":
		if SameLanguage(audioLanguage, t.subtitleLanguage) {
			choice = onlyForced()
		} else {
			choice = ranked(func(s MediaStream) bool { return t.matches(s) && shown(s) })
		}
	default:
		choice = ranked(func(s MediaStream) bool { return !s.IsExternal && (s.IsForced || s.IsDefault) })
	}
	if choice == nil {
		return intPointer(-1)
	}
	return intPointer(choice.Index)
}

// matches reports whether a subtitle counts as in the preferred language:
// every one does when no language is preferred.
func (t TrackPreferences) matches(s MediaStream) bool {
	return t.subtitleLanguage == "" || SameLanguage(s.Language, t.subtitleLanguage)
}

// subtitleRankBits is how many bits subtitleRank's ranks fit in.
const subtitleRankBits = 8

// subtitleRank places a subtitle in Jellyfin 12.2's order, higher first:
// embedded before files (Polyfin's, see subtitle), flagged default, full
// in the preferred language, forced in the preferred language, forced of
// no stated language, forced, then a forced track in the audio's language,
// where Jellyfin keeps the tracks' order. Last comes a file made for the
// video before an addon's for the title (Polyfin's, see subtitle).
func (t TrackPreferences) subtitleRank(s MediaStream, audioLanguage string) int {
	matches := t.matches(s)
	r := 0
	for _, criterion := range [...]bool{
		!s.IsExternal,
		s.IsDefault,
		!s.IsForced && matches,
		s.IsForced && matches,
		s.IsForced && Undetermined(s.Language),
		s.IsForced,
		s.IsForced && SameLanguage(s.Language, audioLanguage),
		s.OwnFile,
	} {
		r <<= 1
		if criterion {
			r |= 1
		}
	}
	return r
}

// bestSubtitle returns the subtitle score places highest, the first of
// equals; a negative score leaves a track out. nil when every track is
// left out. An image track gives way to the text track score places
// highest among those in the same language, equally forced, that are not
// left out: an embedded one before a file.
func bestSubtitle(subtitles []MediaStream, score func(MediaStream) int) *MediaStream {
	var best *MediaStream
	bestScore := -1
	for i, s := range subtitles {
		if r := score(s); r > bestScore {
			best, bestScore = &subtitles[i], r
		}
	}
	if best == nil || best.IsTextSubtitleStream {
		return best
	}
	var text *MediaStream
	textScore := -1
	for i, s := range subtitles {
		if !s.IsTextSubtitleStream || s.IsForced != best.IsForced ||
			s.Language != best.Language && !SameLanguage(s.Language, best.Language) {
			continue
		}
		if r := score(s); r > textScore {
			text, textScore = &subtitles[i], r
		}
	}
	if text == nil {
		return best
	}
	return text
}

// chosen returns the track choice t remembers once the user plays audio
// and subtitle among streams, either nil when not reported. A track
// counts as chosen when the title would not play it by default: it
// replaces the choice, unless its language is not stated; one the user's
// preferences play by themselves forgets it. An audio track's regional
// variant is kept only when it differs from the user's region in its
// language (see chosenVariant). A subtitle's text copy counts as its
// original. Only the kinds of selection t remembers change.
func (t TrackPreferences) chosen(streams []MediaStream, audio, subtitle *int) TrackChoice {
	choice := t.remembered
	plain := t
	plain.remembered = TrackChoice{}
	if t.rememberAudio && audio != nil {
		if stream, ok := streamAt(streams, "Audio", *audio); ok && !equalIndex(t.audio(streams), audio) {
			switch {
			case equalIndex(plain.audio(streams), audio):
				choice.AudioLanguage, choice.AudioVariant = "", ""
			case !Undetermined(stream.Language):
				choice.AudioLanguage, choice.AudioVariant = stream.Language, t.chosenVariant(stream)
			}
		}
	}
	if !t.rememberSubtitles || subtitle == nil {
		return choice
	}
	playing := audio
	if playing == nil {
		playing = t.audio(streams)
	}
	index := *subtitle
	var stream MediaStream
	if index >= 0 {
		var ok bool
		if stream, ok = streamAt(streams, "Subtitle", index); !ok {
			return choice
		}
		if stream.CopyOf != nil {
			index = *stream.CopyOf
		}
	}
	if shownSubtitle(t.subtitle(streams, playing)) == index {
		return choice
	}
	switch {
	case shownSubtitle(plain.subtitle(streams, playing)) == index:
		choice.Subtitle = SubtitleChoice{}
	case index < 0:
		choice.Subtitle = SubtitleChoice{Off: true}
	case !Undetermined(stream.Language):
		choice.Subtitle = SubtitleChoice{Language: stream.Language, Forced: stream.IsForced, HearingImpaired: stream.IsHearingImpaired}
	}
	return choice
}

// rememberedAudio is the audio track in the language the user chose on
// the title. Its tracks rank as audio ranks those of the preferred
// language (see audioRank), for the variant the user chose against their
// region, else for their region when it is of that language: the
// variant's first, then those of no known region, then those of another;
// the one flagged default first among equals. With neither, the one
// flagged default comes first. nil when nothing was chosen, or no track
// is in that language.
func (t TrackPreferences) rememberedAudio(streams []MediaStream) *int {
	if t.remembered.AudioLanguage == "" {
		return nil
	}
	language := TrackPreferences{audioLanguage: t.remembered.AudioLanguage, audioRegion: t.remembered.AudioVariant}
	if language.audioRegion == "" {
		language.audioRegion = t.regionOf(t.remembered.AudioLanguage)
	}
	best, bestRank := -1, 0
	for _, stream := range streams {
		rank := language.audioRank(stream)
		if stream.Type != "Audio" || rank == 0 {
			continue
		}
		r := rank << 1
		if stream.IsDefault {
			r |= 1
		}
		if r > bestRank {
			best, bestRank = stream.Index, r
		}
	}
	if best < 0 {
		return nil
	}
	return intPointer(best)
}

// regionOf is the user's audio region when it is of language, else "".
func (t TrackPreferences) regionOf(language string) string {
	if t.region != "" && SameLanguage(VariantLanguage(t.region), language) {
		return t.region
	}
	return ""
}

// chosenVariant is the regional variant of an audio track the user
// picked that their next plays remember: the track's own when they have
// a region in its language and the track is of another. Otherwise
// nothing, as their region ranks the language's tracks by itself, and
// a user with no region there keeps the track flagged default first.
func (t TrackPreferences) chosenVariant(stream MediaStream) string {
	region := t.regionOf(stream.Language)
	if region == "" {
		return ""
	}
	if variant := AudioVariant(stream.Language, stream.Title); variant != region {
		return variant
	}
	return ""
}

// rememberedSubtitle is the subtitle the user chose on the title, among
// subtitles: -1 for none, else the best track in its language, equally
// forced, hearing-impaired like it first, ranked as subtitleRank ranks
// them. nil when nothing was chosen or no track matches. As in Jellyfin,
// the mode None shows none whatever was chosen, and OnlyForced no full
// track.
func (t TrackPreferences) rememberedSubtitle(subtitles []MediaStream, audioLanguage string) *int {
	chosen := t.remembered.Subtitle
	if !chosen.Chosen() || t.subtitleMode == "None" {
		return nil
	}
	if chosen.Off {
		return intPointer(-1)
	}
	if t.subtitleMode == "OnlyForced" && !chosen.Forced {
		return nil
	}
	best := bestSubtitle(subtitles, func(s MediaStream) int {
		if s.IsForced != chosen.Forced || !SameLanguage(s.Language, chosen.Language) {
			return -1
		}
		r := t.subtitleRank(s, audioLanguage)
		if s.IsHearingImpaired == chosen.HearingImpaired {
			r |= 1 << subtitleRankBits
		}
		return r
	})
	if best == nil {
		return nil
	}
	return intPointer(best.Index)
}

// streamAt returns the stream of a type at index among streams.
func streamAt(streams []MediaStream, kind string, index int) (MediaStream, bool) {
	for _, stream := range streams {
		if stream.Type == kind && stream.Index == index {
			return stream, true
		}
	}
	return MediaStream{}, false
}

// shownSubtitle is the subtitle a default subtitle shows, -1 for none, as
// when a version has no subtitles.
func shownSubtitle(subtitle *int) int {
	if subtitle == nil {
		return -1
	}
	return *subtitle
}

// equalIndex reports whether two track indices are the same, or both
// absent.
func equalIndex(a, b *int) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// TrackChoice is what a user chose of a title's tracks, a series for its
// episodes or a movie, for its next plays: languages, never tracks'
// indices, as versions number their tracks differently.
type TrackChoice struct {
	// AudioLanguage is the language of the audio track chosen, as the
	// track names it; empty when none was chosen.
	AudioLanguage string
	// AudioVariant is the regional variant of that track, one of
	// AudioVariants, kept only when it differs from the
	// user's audio region; empty otherwise, and without AudioLanguage.
	AudioVariant string
	Subtitle     SubtitleChoice
}

// SubtitleChoice is what a user chose of a title's subtitles: none when
// it is the zero value, no subtitles when Off, else a track in Language
// with its flags.
type SubtitleChoice struct {
	Off                     bool
	Language                string
	Forced, HearingImpaired bool
}

// Chosen reports whether a subtitle choice was made.
func (s SubtitleChoice) Chosen() bool {
	return s.Off || s.Language != ""
}

// Empty reports whether nothing was chosen.
func (c TrackChoice) Empty() bool {
	return c.AudioLanguage == "" && !c.Subtitle.Chosen()
}
