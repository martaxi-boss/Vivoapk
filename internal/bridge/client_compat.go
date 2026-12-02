// Client compatibility adapted from Polyfin v0.100.1
// internal/jellyfin/{androidplayer,iosplayer,root,sessions,playback}.go
// and internal/accounts/devices.go (MIT; third_party/polyfin/LICENSE).
package bridge

import (
 "encoding/hex"
 "net/http"
 "slices"
 "strconv"
 "strings"
 "time"
)

// Accept compact and hyphenated Jellyfin GUIDs without changing identity.
func clientGUID(value string)string{
 if len(value)==36&&value[8]=='-'&&value[13]=='-'&&value[18]=='-'&&value[23]=='-'{
  v:=strings.ReplaceAll(value,"-","")
  if len(v)==32{if _,e:=hex.DecodeString(v);e==nil{return strings.ToLower(v)}}
 }
 if len(value)==32{if _,e:=hex.DecodeString(value);e==nil{return strings.ToLower(value)}}
 return value
}
func clientGUIDList(value string)string{
 parts:=strings.Split(value,",")
 for i,part:=range parts{
  ids:=strings.Split(part,"|")
  for j,id:=range ids{ids[j]=clientGUID(id)}
  parts[i]=strings.Join(ids,"|")
 }
 return strings.Join(parts,",")
}

// Polyfin integratedPlayer: use the current request's client/version,
// not the old login. Every play is already relayed by its opaque grant.
const (
 nativeAndroidApp="Jellyfin for Android"
 nativeAndroidBefore27="Jellyfin Android"
)
func nativeAndroidPlayer(r *http.Request,profile *deviceProfile)(integrated,tokenless bool){
 if profile==nil{return false,false}
 app:=readCredentials(r)
 switch{
 case profile.Name==nativeAndroidApp:return strings.EqualFold(app.Client,nativeAndroidApp),false
 case profile.Name!=nativeAndroidBefore27||!strings.EqualFold(app.Client,nativeAndroidBefore27):return false,false
 case clientVersionAtLeast(app.Version,2,6,3):return true,false
 case clientVersionAtLeast(app.Version,2,4,0):return true,true
 }
 return false,false
}
func clientVersionAtLeast(version string,major,minor,patch int)bool{
 want:=[]int{major,minor,patch}
 core,_,_:=strings.Cut(version,"-")
 parts:=strings.Split(core,".")
 if len(parts)!=len(want){return false}
 for i,part:=range parts{
  n,e:=strconv.Atoi(part);if e!=nil{return false}
  if n!=want[i]{return n>want[i]}
 }
 return true
}
// Polyfin asFile. Do not describe a playlist, live feed or unverified
// finite file as File. The signed path still points to this bridge.
func nativeDirectProtocol(r *http.Request,p *deviceProfile,kind,ext string,size,runtime int64)string{
 if kind!="TvChannel"&&ext!="m3u8"&&size>0&&runtime>0{
  if integrated,_:=nativeAndroidPlayer(r,p);integrated{return "File"}
 }
 return "Http"
}

var nativeIOSApps=[]string{"Jellyfin iOS","Jellyfin iPadOS"}
var nativeIOSProfiles=[]string{"iOS 11+ Native Profile","iOS 13+ Native Profile","iOS 13+ Native Profile + fMP4"}
func nativeIOSPlayer(r *http.Request,profile *deviceProfile)bool{
 if profile==nil||!slices.Contains(nativeIOSProfiles,profile.Name){return false}
 client:=readCredentials(r).Client
 return slices.ContainsFunc(nativeIOSApps,func(app string)bool{return strings.EqualFold(client,app)})
}
func clientStreamingContext(t transcodeProfile)bool{return t.Context==""||strings.EqualFold(t.Context,"Streaming")}
// Original iosNativeOverHLS: progressive video profiles become HLS in
// the first HLS container. Preserve codecs/conditions and saved profile.
// Retain the requested initial window. Cuts remain independent/keyframe
// aligned even if the client permits BreakOnNonKeyFrames.
func iosNativeHLSProfile(profile *deviceProfile)*deviceProfile{
 hls:=transcodeProfile{Container:"ts"}
 for _,t:=range profile.TranscodingProfiles{
  if strings.EqualFold(t.Type,"Video")&&strings.EqualFold(t.Protocol,"hls")&&clientStreamingContext(t){hls=t;break}
 }
 out:=*profile
 out.TranscodingProfiles=slices.Clone(profile.TranscodingProfiles)
 for i:=range out.TranscodingProfiles{
  t:=&out.TranscodingProfiles[i]
  if strings.EqualFold(t.Type,"Video")&&strings.EqualFold(t.Protocol,"http")&&clientStreamingContext(*t){t.Protocol,t.Container,t.MinSegments,t.BreakOnNonKeyFrames="hls",hls.Container,hls.MinSegments,hls.BreakOnNonKeyFrames}
 }
 return &out
}

// iOS's progressive profile may preserve AC-3/E-AC-3 where HLS would
// convert to AAC. Give the original audio a chance first. Other clients
// retain the validated TS-before-fMP4 decisions.
func phase3PreferredHLS(p *deviceProfile,a *analysis,req playbackRequest,cap int64,encode bool,caps videoConversionCaps,nativeIOS bool)(remuxPlan,bool){
 if nativeIOS{
  for _,output:=range []string{"ts","mp4"}{
   if plan,ok:=hlsTrackPlanMode(p,a,req,cap,encode,caps,output,true);ok{return plan,true}
  }
 }
 for _,output:=range []string{"ts","mp4"}{
  if plan,ok:=hlsTrackPlan(p,a,req,cap,encode,caps,output);ok{return plan,true}
 }
 return remuxPlan{},false
}

// Root folder is derived from the three existing views, not a catalog copy.
func(b *Bridge) rootID()string{return stableID(b.key,"folder","root")}
func(b *Bridge) rootDTO(s *session)map[string]any{return map[string]any{
 "Id":b.rootID(),"ServerId":b.serverID,"Name":"Media Folders","Type":"UserRootFolder","IsFolder":true,"ChildCount":len(b.displayViews(s,false)),
}}
func(b *Bridge) rootChildren(w http.ResponseWriter,r *http.Request,s *session){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return}
 views:=b.displayViews(s,false)
 from:=min(start,len(views));to:=from+min(limit,len(views)-from)
 writeJSON(w,200,result(views[from:to],len(views),start))
}

// Polyfin capability limits. Report no remote-control support, since
// this bridge has no dispatcher. Retain the device's media types.
type sessionCapabilities struct{mediaTypes []string;persistent bool}
func boundedCapabilities(values []string)bool{
 if len(values)>64{return false}
 for _,v:=range values{if len(v)>64{return false}}
 return true
}
func capabilityList(r *http.Request,name string)[]string{
 values:=[]string{}
 for key,raw:=range r.URL.Query(){
  if !strings.EqualFold(key,name){continue}
  for _,value:=range raw{for _,item:=range strings.Split(value,","){
   if item=strings.TrimSpace(item);item!=""{values=append(values,item)}
  }}
 }
 return values
}
func(b *Bridge) capabilities(w http.ResponseWriter,r *http.Request,s *session){
 var v struct{
  DeviceProfile *deviceProfile
  PlayableMediaTypes,SupportedCommands []string
  SupportsPersistentIdentifier,SupportsMediaControl *bool
 }
 persistent:=true
 v.PlayableMediaTypes=capabilityList(r,"playableMediaTypes")
 v.SupportedCommands=capabilityList(r,"supportedCommands")
 for _,name:=range []string{"supportsPersistentIdentifier","supportsMediaControl"}{
  raw,present,e:=singleParam(r,name)
  if e!=nil{w.WriteHeader(400);return}
  if present{switch strings.ToLower(raw){
   case "true","false":if name=="supportsPersistentIdentifier"{persistent=strings.EqualFold(raw,"true")}
   default:w.WriteHeader(400);return
  }}
 }
 if r.ContentLength!=0{if e:=decodeRequest(w,r,&v,256<<10);e!=nil{w.WriteHeader(400);return}}
 if v.SupportsPersistentIdentifier!=nil{persistent=*v.SupportsPersistentIdentifier}
 if !boundedCapabilities(v.PlayableMediaTypes)||!boundedCapabilities(v.SupportedCommands)||v.DeviceProfile!=nil&&!profileBounded(v.DeviceProfile){w.WriteHeader(400);return}
 s.mu.Lock()
 if v.DeviceProfile!=nil{s.profile=v.DeviceProfile}
 s.caps=&sessionCapabilities{mediaTypes:slices.Clone(v.PlayableMediaTypes),persistent:persistent}
 s.mu.Unlock()
 w.WriteHeader(204)
}

// Original 10-minute session window, restricted to this subscriber.
// No remote control: a controllable-by query is empty after authorization.
func(b *Bridge) listSessions(w http.ResponseWriter,r *http.Request,s *session){
 window:=10*time.Minute
 raw,has,e:=singleParam(r,"activeWithinSeconds")
 if e!=nil{w.WriteHeader(400);return}
 if has{
  n,e:=strconv.ParseInt(raw,10,32);if e!=nil||n<0{w.WriteHeader(400);return}
  window=time.Duration(n)*time.Second
 }
 control,controlled,e:=singleParam(r,"controllableByUserId")
 if e!=nil{w.WriteHeader(400);return}
 if controlled&&clientGUID(control)!=s.uid{w.WriteHeader(403);return}
 out:=[]map[string]any{}
 if controlled{writeJSON(w,200,out);return}
 device:=query(r,"deviceId")
 b.mu.Lock()
 own:=make([]*session,0)
 for _,other:=range b.sessions{if other.scope==s.scope&&(device==""||other.device.DeviceID==device){own=append(own,other)}}
 b.mu.Unlock()
 now:=b.now()
 for _,other:=range own{
  other.mu.Lock()
  if !other.expired(now)&&now.Sub(other.lastActivity)<=window{out=append(out,b.sessionInfoLocked(other))}
  other.mu.Unlock()
 }
 writeJSON(w,200,out)
}
