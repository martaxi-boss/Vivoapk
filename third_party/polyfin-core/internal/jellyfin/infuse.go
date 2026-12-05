package jellyfin

import (
	"slices"
	"strings"

	"github.com/moodiness/polyfin/internal/playback"
)

// infuseClients are the client names of Infuse that play files as they
// are (see playsFiles): Infuse-Direct, its Direct Mode, the default since
// Infuse 7.7, which reads the server's library as it browses; and
// Infuse-Library, its Library Mode, which keeps a library of its own. Its
// other client names are left as other apps: Infuse-Download, its
// downloads; and Infuse, before 7.7 (Firecore's "Connection Info for
// Emby, Jellyfin, and Plex"). Their requests were never seen.
var infuseClients = []string{"Infuse-Direct", "Infuse-Library"}

// playsFiles reports whether the app c names plays a version's file as it
// is for request, whatever PlaybackInfo answers, reading its embedded
// subtitles itself. The app is the one the request's own headers name
// (see caller.Client), for PlaybackInfo and for the requests Polyfin
// makes up from a device's known profile alike (see knownPlay).
//
// Infuse in its Direct Mode and its Library Mode does (8.5.11), at its
// Original quality: its device profile, the same in both modes, lists no
// direct-play profile and only subtitle files (vtt, ass and ssa,
// External), yet it played the version's Path, the stream of its file,
// never the TranscodingUrl, and showed the file's own subtitle tracks,
// asking for no subtitle. Polyfin then answers it what it does (see
// filePlayed), rather than an HLS play and subtitle tracks read into files
// for nothing. Its Transcoding option, from Infuse 8.5, asks for a
// conversion with a lower bitrate: it keeps the usual answer (see
// playsOriginal).
//
// request is read as the app sent it, before the user's bitrate limit
// lowers it (see limitBitrate).
func playsFiles(c caller, request playbackInfoRequest) bool {
	return slices.ContainsFunc(infuseClients, func(name string) bool { return strings.EqualFold(c.Client, name) }) && playsOriginal(request)
}

// playsOriginal reports whether request asks for the file at the app's
// full quality, Infuse's Original: a MaxStreamingBitrate not below its
// profile's MaxStaticBitrate, as Infuse sent both at 200000000. A lower
// pick asks the server for a conversion, which the app plays from the
// TranscodingUrl.
func playsOriginal(request playbackInfoRequest) bool {
	profile := request.DeviceProfile
	return profile == nil || profile.MaxStaticBitrate == nil || !request.MaxStreamingBitrate.set ||
		request.MaxStreamingBitrate.value >= *profile.MaxStaticBitrate
}

// filePlayed is the device profile of an app that plays files as they are
// (see playsFiles), for a version with streams: profile, playing any file
// as it is, and taking each subtitle track inside it embedded, as it is,
// before the subtitle profiles of its own, which subtitle files keep. The
// profile sent is not modified. Its bitrate limit stays: the user's bitrate
// limit and quality group, and a disc read from its input, still refuse
// the version as it is (see decideTracks).
func filePlayed(profile *playback.DeviceProfile, streams []playback.MediaStream) *playback.DeviceProfile {
	out := *profile
	out.DirectPlayProfiles = []playback.DirectPlayProfile{{Type: "Video"}}
	out.SubtitleProfiles = make([]playback.SubtitleProfile, 0, len(streams)+len(profile.SubtitleProfiles))
	for _, stream := range streams {
		if stream.Type == "Subtitle" && !stream.IsExternal {
			out.SubtitleProfiles = append(out.SubtitleProfiles, playback.SubtitleProfile{Format: stream.Codec, Method: "Embed"})
		}
	}
	out.SubtitleProfiles = append(out.SubtitleProfiles, profile.SubtitleProfiles...)
	return &out
}
