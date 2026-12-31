package jellyfin

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/media"
)

// Follow the negotiated URL, including its grant, without sending the
// account token a second time. No operator data or traffic to a provider.
// The sparse extraction and keyframe index stand in for the existing remux.
func TestHostedCaptionRoute(t *testing.T) {
	for _, tc := range []struct {
		name       string
		info       media.Analysis
		first, last int
	}{
		{"subrip", mkvWithVideoPNG(), 3, 4},
		{"mov_text", androidCoveredMP4(), 21, 22},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := androidSubtitleMovie(t, "")
			v := p.versions[0]
			a := tc.info
			a.Duration = 750 * time.Second
			p.storeAnalysis(t, v, a)
			var frames []byte
			for i := 0; i < 375; i++ {
				delta := int64(2000000)
				if i == 0 {
					delta = 0
				}
				frames = binary.AppendVarint(frames, delta)
			}
			sql := func(query string, values ...any) {
				t.Helper()
				if _, err := p.pool.Exec(t.Context(), query, values...); err != nil {
					t.Fatal(err)
				}
			}
			sql("INSERT INTO media_keyframes(version_id,keyframes) VALUES ($1,$2)", v.ID, frames)
			sql("INSERT INTO media_subtitle_index(version_id,located,awaiting) VALUES ($1,'{}',$2)", v.ID, []int32{int32(tc.first),int32(tc.last)})
			data := fmt.Sprintf(`{"covered":[[0,5000],[600000,635000]],"tracks":{"%d":[{"s":1000,"e":2500,"t":"inicio"},{"s":605000,"e":609500,"t":"depois"}],"%d":[{"s":603100,"e":609800,"t":"segunda"}]}}`, tc.first, tc.last)
			sql("INSERT INTO media_subtitles(version_id,extracted) VALUES ($1,$2)", v.ID, data)

			token := p.signIn("subtitle-test", "browser")
			auth := strings.Replace(strings.Replace(app("browser", token), "Test App", "Jellyfin Web", 1), "1.0.0", "12.4.0", 1)
			profile := p.profile(t, "jellyfin-web-12.4-chrome")
			for _, index := range []int{tc.first, tc.last, -1} {
				body, err := json.Marshal(map[string]any{
					"DeviceProfile": profile, "MediaSourceId": v.ID.String(),
					"SubtitleStreamIndex": index, "IsPlayback": true,
					"MaxStreamingBitrate": 120000000, "StartTimeTicks": 6060000000,
				})
				if err != nil {
					t.Fatal(err)
				}
				req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, p.url+"/Items/"+p.movie+"/PlaybackInfo", bytes.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", auth)
				req.Header.Set("Content-Type", "application/json")
				req.AddCookie(&http.Cookie{Name:"__Host-VivoText", Value:"1"})
				resp, err := testClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				var info playbackInfoResponse
				err = json.NewDecoder(resp.Body).Decode(&info)
				resp.Body.Close()
				if err != nil || resp.StatusCode != 200 || len(info.MediaSources) != 1 {
					t.Fatalf("PlaybackInfo status=%d sources=%d",resp.StatusCode,len(info.MediaSources))
				}
				src := info.MediaSources[0]
				if src.DefaultSubtitleStreamIndex == nil || *src.DefaultSubtitleStreamIndex != index || src.TranscodingSubProtocol!="hls" {
					t.Fatalf("expected HLS with choice %d, got protocol=%q direct=%t", index,src.TranscodingSubProtocol,src.SupportsDirectPlay)
				}
				for _, physical := range []int{tc.first,tc.last} {
					track := src.MediaStreams[physical]
					u, err := url.Parse(track.DeliveryUrl)
					if err != nil || u.Host!="" || u.Scheme!="" || !strings.HasSuffix(u.Path,fmt.Sprintf("/%s/Subtitles/%d/0/Stream.vtt",v.ID.String(),physical)) ||
						u.Query().Get("vivoWindow")!="1" || track.DeliveryMethod!="External" || strings.Contains(track.DeliveryUrl,token) {
						t.Fatalf("missing guarded Web URL for %d method=%q",physical,track.DeliveryMethod)
					}
					u.Path = strings.TrimSuffix(u.Path, ".vtt")+".js"
					q := u.Query()
					q.Set("vivoAt","606000")
					u.RawQuery=q.Encode()
					got, err := testClient.Get(p.url+u.RequestURI())
					if err!=nil { t.Fatal("failed to retrieve subtitle") }
					raw, err := io.ReadAll(got.Body)
					got.Body.Close()
					want:="depois"
					if physical==tc.last {want="segunda"}
					if err!=nil || got.StatusCode!=200 || !json.Valid(raw) || !bytes.Contains(raw,[]byte(want)) || bytes.Contains(raw,[]byte("inicio")) || got.Header.Get("X-Vivo-Ready")!="true" {
						t.Fatalf("wrong window: track=%d status=%d bytes=%d",physical,got.StatusCode,len(raw))
					}
				}
				report := map[string]any{"ItemId":p.movie, "MediaSourceId":src.Id, "PlaySessionId":info.PlaySessionId}
				if code,_:=p.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report);code!=204 {t.Fatalf("stop %d",code)}
				t.Logf("HOSTED_ROUTE kind=%s start=606 choice=%d tracks=2 grant=true stop=204",tc.name,index)
			}
		})
	}
}
