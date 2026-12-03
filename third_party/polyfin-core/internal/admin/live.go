package admin

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/jellyfin"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

// Sessions are the playbacks under way, and the commands administrators
// send to the apps playing: the Jellyfin handler's.
type Sessions interface {
	LiveSessions(ctx context.Context) ([]jellyfin.LiveSession, error)
	StopPlayback(ctx context.Context, by accounts.User, session accounts.ID) error
	SendMessage(ctx context.Context, by accounts.User, session accounts.ID, header, text string, timeout time.Duration) error
	// Bandwidth is what every playback moves now, in bytes per second:
	// sent to apps, and received from sources; and the playbacks whose app
	// reads the source itself, which neither counts.
	Bandwidth() (sent, received float64, redirected int)
	// BandwidthHistory is what every playback moved over the span before
	// now, step by step: sent to apps, and received from sources.
	BandwidthHistory(span time.Duration, now time.Time) (sent, received bandwidth.History)
}

// How a playback reaches its app, as liveSessionJSON.Delivery tells it.
const (
	// deliveryDirectPlay: the app reads the file as it is.
	deliveryDirectPlay = "directPlay"
	// deliveryRemux: Polyfin streams the file over HLS, copying its tracks.
	deliveryRemux = "remux"
	// deliveryConversion: Polyfin converts the video or the audio.
	deliveryConversion = "conversion"
	// deliveryStream: Polyfin streams over HLS, its encoding stopped while
	// the app pauses or between requests: how is not known now.
	deliveryStream = "stream"
)

type liveSessionJSON struct {
	// ID is the session's, as Jellyfin apps know it: the device's sign-in.
	ID           string         `json:"id"`
	User         liveUserJSON   `json:"user"`
	Device       liveDeviceJSON `json:"device"`
	Controllable bool           `json:"controllable"`
	// Shared is true for a guest playing through a share link of the
	// user's; Download, for a converted download, whose position is how
	// far its file has been made.
	Shared   bool          `json:"shared"`
	Download bool          `json:"download"`
	Item     *liveItemJSON `json:"item"`
	// Position is in seconds.
	Position  float64   `json:"position"`
	Paused    bool      `json:"paused"`
	StartedAt time.Time `json:"startedAt"`
	// PlayMethod is what the app reported: DirectPlay, DirectStream or
	// Transcode.
	PlayMethod string `json:"playMethod"`
	Delivery   string `json:"delivery"`
	// Reasons are Jellyfin's TranscodeReasons, when the session streams
	// over HLS for some.
	Reasons []string `json:"reasons"`
	// Source is the version played, as analyzed; Sent, what reaches the
	// app. Either is null when not known.
	Source *streamJSON `json:"source"`
	Sent   *streamJSON `json:"sent"`
	// Video and Audio tell what is converted, null when copied.
	Video *videoConversionJSON `json:"video"`
	Audio *audioConversionJSON `json:"audio"`
	// SwitchedVersion names the version the play went on from once its
	// version's source failed, empty when it did not.
	SwitchedVersion string `json:"switchedVersion"`
	// Bandwidth is what the play moves now; Origin, where its version is
	// read from, null when not known.
	Bandwidth bandwidthJSON `json:"bandwidth"`
	Origin    *originJSON   `json:"origin"`
}

// bandwidthJSON is what a play moves, in bytes per second averaged over
// the last 10 seconds: Sent to the app, Received from its source; and
// Redirected, true when the app was sent to read the source itself, none
// of its bytes passing through Polyfin.
type bandwidthJSON struct {
	Sent       float64 `json:"sent"`
	Received   float64 `json:"received"`
	Redirected bool    `json:"redirected"`
}

// originJSON is where a play's version is read from: Kind is addon,
// torrent, localFolder, networkShare or iptv; Name the addon, folder or
// IPTV source as installed; Peers, for a torrent, the peers connected.
// Host is the host name the version is read from, with no port, path or
// query, empty for a torrent, a local folder and when not known; Route,
// for a torrent, how its sockets go out, interface, proxy or wireguard,
// and RouteName the interface's name, the SOCKS5 proxy's or the WireGuard
// server's address, both empty for no route. Host, Route and RouteName
// are the administrators' (see liveSessions).
type originJSON struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Peers     int    `json:"peers"`
	Host      string `json:"host"`
	Route     string `json:"route"`
	RouteName string `json:"routeName"`
}

type liveUserJSON struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	ImageTag *string `json:"imageTag"`
	// QualityGroup is the tallest video the user is offered, 0 for any.
	QualityGroup int `json:"qualityGroup"`
}

// liveDeviceJSON is the device playing. Address is the address its app
// last reached Polyfin from, as Known proxies resolve it, and Local tells
// that it is on the local network: the administrators' (see
// liveSessions).
type liveDeviceJSON struct {
	Name       string `json:"name"`
	App        string `json:"app"`
	AppVersion string `json:"appVersion"`
	Address    string `json:"address"`
	Local      bool   `json:"local"`
}

type liveItemJSON struct {
	ID string `json:"id"`
	// Kind is movie, episode, channel or recording.
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	SeriesName string `json:"seriesName"`
	Season     int    `json:"season"`
	Episode    int    `json:"episode"`
	Year       int    `json:"year"`
	Runtime    int64  `json:"runtime"`
	// PosterID is the item whose Primary image is the poster: the series
	// of an episode.
	PosterID string `json:"posterId"`
	// Linked is true when the item's page opens in the web player for the
	// user reading: the web player is served and the user reaches the
	// item, as for the titles of Recent activity (see linkTitles).
	Linked bool `json:"linked"`
}

// streamJSON describes a video: its size, codecs and bitrate in bits per
// second, any of them 0 or empty when not known.
type streamJSON struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	VideoCodec string `json:"videoCodec"`
	AudioCodec string `json:"audioCodec"`
	Bitrate    int64  `json:"bitrate"`
}

type videoConversionJSON struct {
	Encoder string `json:"encoder"`
	// Hardware is the GPU method, cuda, vaapi, videotoolbox, qsv or amf;
	// empty for the CPU.
	Hardware string `json:"hardware"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Bitrate  int64  `json:"bitrate"`
	ToneMap  bool   `json:"toneMap"`
	Burn     bool   `json:"burnSubtitles"`
	// LimitedBy is what set the size: source when nothing made it smaller
	// than the source; gpu (4K), processor (1080p), toneMapping (HDR
	// converted on the processor) or gpuToneMapping (HDR converted on a
	// GPU only keeping up below), the server's own caps; qualityGroup,
	// the user's group; serverMax, the settings' maximum quality of
	// converted video; bitrate, the bitrate limit; app, the frame or the
	// codec level the app's profile allows. Empty when not known.
	// On a tie the group comes first, then serverMax, then app, then the
	// server's caps. MaxHeight is the height that capped it, 0 for source
	// and when not known.
	LimitedBy string `json:"limitedBy"`
	MaxHeight int    `json:"maxHeight"`
	// BitrateLimit is, for bitrate, the limit in bits per second, and
	// BitrateLimitOf whose it is: app, the app's MaxStreamingBitrate, or
	// user, the user's maximum quality (MaxBitrate). Else 0 and empty.
	BitrateLimit   int64  `json:"bitrateLimit"`
	BitrateLimitOf string `json:"bitrateLimitOf"`
	// Qualities are the heights of the qualities the app may switch
	// between, the one chosen then the lower ones, when it is offered
	// several (Several qualities when converting); else empty.
	// SteppedDownFrom is the first quality's height when the app plays a
	// lower one, else 0.
	Qualities       []int `json:"qualities"`
	SteppedDownFrom int   `json:"steppedDownFrom"`
}

type audioConversionJSON struct {
	Codec    string `json:"codec"`
	Channels int    `json:"channels"`
	Bitrate  int64  `json:"bitrate"`
}

// liveSessions lists the playbacks under way: every one to an
// administrator, and to a member only their own. A guest playing through a
// member's share link shows under the member, but its device is the
// guest's: it is left out too. Stopping and messaging stay the
// administrators' (stopSession, messageSession), and so do the addresses:
// the app's, and the source's host and torrent route, which a member is
// not told (see the Owners only of Send apps to the source).
func (h *handler) liveSessions(w http.ResponseWriter, r *http.Request) {
	result := []liveSessionJSON{}
	if h.Sessions == nil {
		writeJSON(w, http.StatusOK, result)
		return
	}
	sessions, err := h.Sessions.LiveSessions(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	user := sessionFrom(r.Context()).User
	// A reverse proxy missing from Known proxies stands for every app
	// behind it: its address is no app's, and tells nothing of the local
	// network, as forwarded.InLocalNetwork judges it.
	var unknown []netip.Addr
	if user.IsAdministrator && h.Health.Proxies != nil {
		unknown = h.Health.Proxies.Unknown()
	}
	for _, s := range sessions {
		if !user.IsAdministrator && (s.User.ID != user.ID || s.Shared) {
			continue
		}
		play := newLiveSessionJSON(s)
		if !user.IsAdministrator {
			play.Device.Address, play.Device.Local = "", false
			if play.Origin != nil {
				play.Origin.Host, play.Origin.Route, play.Origin.RouteName = "", "", ""
			}
		}
		if address, err := netip.ParseAddr(play.Device.Address); err == nil && play.Device.Local &&
			slices.ContainsFunc(unknown, func(proxy netip.Addr) bool { return proxy.Unmap() == address.Unmap() }) {
			play.Device.Local = false
		}
		result = append(result, play)
	}
	h.linkTitles(r.Context(), user, result)
	writeJSON(w, http.StatusOK, result)
}

func newLiveSessionJSON(s jellyfin.LiveSession) liveSessionJSON {
	result := liveSessionJSON{
		ID:   s.Device.ID.String(),
		User: liveUserJSON{ID: s.User.ID.String(), Name: s.User.Name, ImageTag: imageTag(s.User), QualityGroup: s.User.QualityGroup},
		Device: liveDeviceJSON{Name: s.Device.DeviceName, App: s.Device.Client, AppVersion: s.Device.ClientVersion, Address: s.Device.RemoteAddress,
			Local: forwarded.LocalAddress(s.Device.RemoteAddress)},
		Controllable: s.Controllable,
		Shared:       s.Shared,
		Download:     s.Download,
		Position:     s.Playing.Position.Seconds(),
		Paused:       s.Playing.Paused,
		StartedAt:    s.Playing.Started,
		PlayMethod:   s.Playing.PlayMethod,
		Reasons:      s.Reasons,
	}
	result.SwitchedVersion = s.Switched
	// A device may download while it plays, and download several titles:
	// each download is told apart by its version.
	if s.Download {
		result.ID = "download-" + result.ID + "-" + s.Playing.MediaSourceID
	}
	if result.Reasons == nil {
		result.Reasons = []string{}
	}
	if s.Found {
		result.Item = newLiveItemJSON(s.Item)
	}
	if s.Source != nil {
		result.Source = sourceStream(*s.Source)
	}
	result.Delivery = deliveryStream
	switch s.Playing.PlayMethod {
	case "DirectPlay":
		result.Delivery = deliveryDirectPlay
	case "DirectStream":
		result.Delivery = deliveryRemux
	}
	// The encoding of the play session tells best; one converting the
	// video describes it over one copying it, as an app switching audio
	// track runs both a moment, and of the qualities offered, the one
	// playing now.
	encodings := slices.Clone(s.Encodings)
	slices.SortStableFunc(encodings, func(a, b hls.Running) int {
		if a.Current == b.Current {
			return 0
		}
		if a.Current {
			return -1
		}
		return 1
	})
	for _, running := range encodings {
		if !running.Opened || result.Video != nil {
			continue
		}
		result.Delivery = deliveryRemux
		if running.Video != nil {
			v := running.Video
			result.Video = &videoConversionJSON{Encoder: v.Encoder, Width: v.Width, Height: v.Height, Bitrate: v.Bitrate,
				ToneMap: v.ToneMap, Burn: v.Burns(), Qualities: []int{}}
			if len(s.Qualities) > 1 {
				result.Video.Qualities = s.Qualities
				if running.Key.Variant > 0 {
					result.Video.SteppedDownFrom = s.Qualities[0]
				}
			}
			if v.Hardware != nil {
				result.Video.Hardware = v.Hardware.Method
			}
			if size := s.Size; size != nil {
				result.Video.LimitedBy, result.Video.MaxHeight = size.Reason, size.MaxHeight
				if size.Reason == playback.SizeBitrate {
					result.Video.BitrateLimit, result.Video.BitrateLimitOf = size.Bitrate, "app"
					if size.ByUser {
						result.Video.BitrateLimitOf = "user"
					}
				}
			}
		}
		result.Audio = nil
		if running.AudioCodec != "" {
			result.Audio = &audioConversionJSON{Codec: running.AudioCodec, Channels: running.AudioChannels, Bitrate: running.AudioBitrate}
		}
		if result.Video != nil || result.Audio != nil {
			result.Delivery = deliveryConversion
		}
	}
	result.Sent = sentStream(result)
	result.Bandwidth, result.Origin = playBandwidth(s)
	return result
}

func newLiveItemJSON(item library.Item) *liveItemJSON {
	result := &liveItemJSON{ID: item.ID.String(), Kind: string(item.Kind), Name: item.Name, Year: item.ProductionYear,
		Runtime: int64(item.Runtime.Seconds()), PosterID: item.ID.String()}
	if item.Kind == library.KindEpisode {
		result.SeriesName, result.Season, result.Episode = item.SeriesName, item.ParentIndexNumber, item.IndexNumber
		if item.SeriesID != (accounts.ID{}) {
			result.PosterID = item.SeriesID.String()
		}
	}
	return result
}

// sourceStream describes an analyzed version: its first video and audio
// tracks.
func sourceStream(analysis media.Analysis) *streamJSON {
	result := &streamJSON{Bitrate: analysis.Bitrate}
	for _, stream := range analysis.Streams {
		switch {
		case stream.Type == "video" && !stream.AttachedPicture && result.VideoCodec == "":
			result.Width, result.Height, result.VideoCodec = stream.Width, stream.Height, stream.Codec
		case stream.Type == "audio" && result.AudioCodec == "":
			result.AudioCodec = stream.Codec
		}
	}
	return result
}

// sentStream describes what reaches the app: the source, with what is
// converted replaced. Its bitrate is the converted video's and audio's,
// or the source's.
func sentStream(s liveSessionJSON) *streamJSON {
	if s.Source == nil && s.Video == nil {
		return nil
	}
	sent := &streamJSON{}
	if s.Source != nil {
		*sent = *s.Source
	}
	if s.Video != nil {
		sent.Width, sent.Height, sent.VideoCodec = s.Video.Width, s.Video.Height, hls.VideoCodecOf(s.Video.Encoder)
		sent.Bitrate = s.Video.Bitrate
		if s.Audio != nil {
			sent.Bitrate += s.Audio.Bitrate
		}
	}
	if s.Audio != nil {
		sent.AudioCodec = hls.AudioCodecOf(s.Audio.Codec)
	}
	return sent
}

// maxMessageLength bounds the messages administrators send to apps.
const maxMessageLength = 500

// stopSession asks the app of a session to stop playing.
func (h *handler) stopSession(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if h.Sessions == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	h.answerCommand(w, r, h.Sessions.StopPlayback(r.Context(), sessionFrom(r.Context()).User, id))
}

// messageSession has the app of a session show a message.
func (h *handler) messageSession(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Header string `json:"header"`
		Text   string `json:"text"`
		// Seconds the message shows for; 0 until it is dismissed.
		Timeout int `json:"timeout"`
	}
	if !decode(w, r, &body) {
		return
	}
	body.Text, body.Header = strings.TrimSpace(body.Text), strings.TrimSpace(body.Header)
	if body.Text == "" || utf8.RuneCountInString(body.Text) > maxMessageLength || utf8.RuneCountInString(body.Header) > 100 ||
		body.Timeout < 0 || body.Timeout > 3600 {
		writeError(w, http.StatusBadRequest, "invalid_message")
		return
	}
	if h.Sessions == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	h.answerCommand(w, r, h.Sessions.SendMessage(r.Context(), sessionFrom(r.Context()).User, id, body.Header, body.Text,
		time.Duration(body.Timeout)*time.Second))
}

// answerCommand answers a command sent to a session: 204 once sent.
func (h *handler) answerCommand(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, accounts.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, jellyfin.ErrControlRefused):
		writeError(w, http.StatusForbidden, "remote_control_refused")
	case errors.Is(err, jellyfin.ErrNotControllable):
		writeError(w, http.StatusConflict, "not_controllable")
	default:
		h.internalError(w, r, err)
	}
}

// playBandwidth tells what a play moves now, and where its version is read
// from: null when that is not known.
func playBandwidth(s jellyfin.LiveSession) (bandwidthJSON, *originJSON) {
	moved := bandwidthJSON{Sent: s.Sent, Received: s.Received, Redirected: s.Redirected}
	if s.Origin.Kind == "" {
		return moved, nil
	}
	return moved, &originJSON{Kind: s.Origin.Kind, Name: s.Origin.Name, Peers: s.Origin.Peers, Host: s.Origin.Host,
		Route: s.Origin.Route, RouteName: s.Origin.RouteName}
}

// totalBandwidthJSON is what every play moves now, in bytes per second
// averaged over the last 10 seconds: sent to apps, and received from
// sources; and Redirected, the plays whose app reads the source itself,
// which neither counts.
type totalBandwidthJSON struct {
	Sent       float64 `json:"sent"`
	Received   float64 `json:"received"`
	Redirected int     `json:"redirected"`
}

// bandwidth answers what every play moves now.
func (h *handler) bandwidth(w http.ResponseWriter, _ *http.Request) {
	var total totalBandwidthJSON
	if h.Sessions != nil {
		total.Sent, total.Received, total.Redirected = h.Sessions.Bandwidth()
	}
	writeJSON(w, http.StatusOK, total)
}

// historySpans are the spans of the bandwidth history, by the range that
// asks for them.
var historySpans = map[string]time.Duration{
	"15m": 15 * time.Minute,
	"1h":  time.Hour,
	"6h":  6 * time.Hour,
	"24h": 24 * time.Hour,
}

// bandwidthHistoryJSON is what every play moved over a span, step by step,
// the oldest first: Sent to apps and Received from sources, in bytes
// during each Step, in seconds, null for a step not recorded (before the
// server started, or while it was asleep); End is when the last step
// ended.
type bandwidthHistoryJSON struct {
	Step     int           `json:"step"`
	End      time.Time     `json:"end"`
	Sent     historyPoints `json:"sent"`
	Received historyPoints `json:"received"`
}

// historyPoints are the bytes of each step, -1 for a step not recorded,
// written null.
type historyPoints []int64

func (p historyPoints) MarshalJSON() ([]byte, error) {
	text := make([]byte, 0, 2+len(p)*8)
	text = append(text, '[')
	for i, bytes := range p {
		if i > 0 {
			text = append(text, ',')
		}
		if bytes < 0 {
			text = append(text, "null"...)
		} else {
			text = strconv.AppendInt(text, bytes, 10)
		}
	}
	return append(text, ']'), nil
}

// bandwidthHistory answers what every play moved over the range asked,
// 15m, 1h (the default), 6h or 24h, in MaxPoints steps at most.
func (h *handler) bandwidthHistory(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("range")
	if name == "" {
		name = "1h"
	}
	span, ok := historySpans[name]
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_range")
		return
	}
	var sent, received bandwidth.History
	if h.Sessions != nil {
		sent, received = h.Sessions.BandwidthHistory(span, h.now())
	} else {
		var none *bandwidth.Meters
		sent = none.History(span, h.now())
		received = sent
	}
	writeJSON(w, http.StatusOK, bandwidthHistoryJSON{Step: int(sent.Step / time.Second), End: sent.End.UTC(),
		Sent: sent.Bytes, Received: received.Bytes})
}
