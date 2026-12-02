package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

func TestRealMediaPreparedLiveHandoff(t *testing.T){
 ff,fp:=realTools(t)
 original:=generatedLiveTS(t,ff,"aac","h264",16)
 if len(original)<livePreparedBytes{t.Fatal("short handoff fixture")}
 for _,remux:=range []bool{false,true}{
  t.Run(fmt.Sprint(remux),func(t *testing.T){
   var requests atomic.Int32
   closed:=make(chan struct{})
   stopFixture:=make(chan struct{})
   defer close(stopFixture)
   f:=&fixture{}
   f.server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/player_api.php"{
     q:=r.URL.Query();if q.Get("password")!="correct-password"{w.WriteHeader(403);return}
     switch q.Get("action"){
     case "":fmt.Fprint(w,"{\"user_info\":{\"auth\":1,\"status\":\"Active\",\"exp_date\":null,\"max_connections\":1,\"allowed_output_formats\":[\"ts\"]}}")
     case "get_live_categories","get_vod_categories","get_series_categories","get_vod_streams","get_series":fmt.Fprint(w,"[]")
     case "get_live_streams":fmt.Fprint(w,"[{\"stream_id\":1,\"name\":\"Authorized handoff fixture\",\"num\":1}]")
     default:w.WriteHeader(400)
     };return
    }
    if r.URL.Path!="/live/alice/correct-password/1.ts"{w.WriteHeader(404);return}
    if requests.Add(1)!=1{w.WriteHeader(503);return}
    w.Header().Set("Content-Type","video/mp2t")
    _,_=w.Write(original);w.(http.Flusher).Flush()
    select{case <-r.Context().Done():close(closed);case <-stopFixture:}
   }))
   t.Cleanup(f.server.Close)
   provider,e:=NewProvider(f.server.URL,true);if e!=nil{t.Fatal(e)}
   f.b,e=New(provider,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
   if e:=f.b.ConfigureProbe(fp);e!=nil{t.Fatal(e)}
   if e:=f.b.ConfigureRemux(ff);e!=nil{t.Fatal(e)}
   a:=signIn(t,f,"alice","d1")
   w:=call(f.b,"GET","/LiveTv/Channels","","",a.AccessToken)
   var list struct{Items []struct{Id string}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&list)!=nil||len(list.Items)!=1{t.Fatal("channel fixture")}
   id:=list.Items[0].Id
   profile:=&deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}},TranscodingProfiles:[]transcodeProfile{{Type:"Video",Protocol:"hls",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}
   if remux{profile.DirectPlayProfiles=nil}
   raw,_:=json.Marshal(playbackRequest{IsPlayback:true,DeviceProfile:profile})
   w=call(f.b,"POST","/Items/"+id+"/PlaybackInfo",string(raw),"",a.AccessToken)
   var reply struct{PlaySessionId string;MediaSources []struct{Path,TranscodingUrl string}}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1{t.Fatal("prepared playback rejected",w.Code,w.Body.String())}
   f.b.media.mu.Lock();g:=f.b.media.grants[reply.PlaySessionId];ready:=g!=nil&&g.prepared!=nil&&f.b.media.total==1;f.b.media.mu.Unlock()
   if !ready||requests.Load()!=1{t.Fatal("analysis not handed off")}
   srv:=httptest.NewServer(f.b);defer srv.Close()
   ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
   get:=func(path string)*http.Response{
    t.Helper();req,e:=http.NewRequestWithContext(ctx,"GET",srv.URL+path,nil);if e!=nil{t.Fatal(e)}
    res,e:=http.DefaultClient.Do(req);if e!=nil{t.Fatal(e)}
    if res.StatusCode!=200{res.Body.Close();t.Fatal("playback",res.StatusCode)}
    return res
   }
   if remux{
    res:=get(reply.MediaSources[0].TranscodingUrl);manifest,e:=io.ReadAll(res.Body);res.Body.Close();if e!=nil{t.Fatal(e)}
    segment:="";for _,line:=range strings.Split(string(manifest),"\n"){if strings.HasPrefix(line,"/Videos/"){segment=line;break}}
    if segment==""{t.Fatal("no remux segment")}
    res=get(segment);media,e:=io.ReadAll(res.Body);res.Body.Close();if e!=nil{t.Fatal(e)}
    v,au,width,height:=inspectTS(t,fp,media);if v!="h264"||au!="aac"||width!=320||height!=180{t.Fatal("wrong media")}
   }else{
    res:=get(strings.TrimPrefix(reply.MediaSources[0].Path,"https://bridge.invalid"));defer res.Body.Close()
    got:=make([]byte,len(original));if _,e:=io.ReadFull(res.Body,got);e!=nil||!bytes.Equal(got,original){t.Fatal("probe prefix lost or duplicated",e)}
   }
   if requests.Load()!=1{t.Fatal("second upstream connection")}
   payload,_:=json.Marshal(map[string]string{"PlaySessionId":g.id,"ItemId":id})
   if call(f.b,"POST","/Sessions/Playing/Stopped",string(payload),"",a.AccessToken).Code!=204{t.Fatal("stop")}
   select{case <-closed:case <-time.After(5*time.Second):t.Fatal("prepared origin not cancelled")}
   deadline:=time.Now().Add(5*time.Second)
   for{f.b.media.mu.Lock();active:=f.b.media.total;f.b.media.mu.Unlock();if active==0{break};if time.Now().After(deadline){t.Fatal("lease leaked")};time.Sleep(10*time.Millisecond)}
  })
 }
}

func TestPreparedHandoffUnusedExpiryAndRevocation(t *testing.T){
 for _,stop:=range []bool{false,true}{
  f:=setup(t);a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a)
  g:=issueFixture(t,f,s,strings.Repeat("a",32),"TvChannel","1","ts")
  lease,e:=f.b.media.acquire(context.Background(),s,nil,1);if e!=nil{t.Fatal(e)}
  if !f.b.budget.reserve(livePreparedBytes){lease();t.Fatal("budget")}
  ctx,cancel:=context.WithCancel(s.ctx)
  released:=make(chan struct{})
  p:=&preparedLive{address:g.source.String(),owner:s,body:io.NopCloser(bytes.NewReader(nil)),prefix:make([]byte,livePreparedBytes),cancel:cancel,release:func(){lease();f.b.budget.release(livePreparedBytes);close(released)}}
  delay:=50*time.Millisecond;if stop{delay=time.Second}
  p.mu.Lock();p.timer=time.AfterFunc(delay,p.expire);p.mu.Unlock()
  f.b.media.attachPrepared(g,p)
  if stop{payload,_:=json.Marshal(map[string]string{"PlaySessionId":g.id,"ItemId":g.item});if call(f.b,"POST","/Sessions/Playing/Stopped",string(payload),"",a.AccessToken).Code!=204{t.Fatal("stop")}}
  select{case <-released:case <-time.After(2*time.Second):t.Fatal("abandoned handoff retained connection")}
  if ctx.Err()==nil||f.b.media.takePrepared(context.Background(),g)!=nil{t.Fatal("expired handoff revived")}
 }
}
