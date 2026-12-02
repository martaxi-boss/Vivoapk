// Jellyfin 12.4 client contract, following Polyfin v0.100.1
// internal/jellyfin/playback.go, requestbody.go, auxiliary.go, hls.go
// and jellyfin.go (MIT; see third_party/polyfin/LICENSE).
package bridge

import (
 "bytes"
 "crypto/rand"
 "encoding/json"
 "io"
 "net/http"
 "strconv"
 "strings"
)

// Protocol identifier expected by Jellyfin apps, not a claim that the
// actual Jellyfin Server executable is installed. ServerName is VivoAPK.
const jellyfinProduct="Jellyfin Server"
const playbackBodyLimit=1<<20
const maxBitrateTestSize=100000000

func enabled(v *bool)bool{return v==nil||*v}
func singleParam(r *http.Request,name string)(string,bool,error){
 var value string;found:=false
 for key,vs:=range r.URL.Query(){
  if !strings.EqualFold(key,name){continue}
  if found||len(vs)!=1{return "",false,ErrOrigin}
  value,found=vs[0],true
 }
 return value,found,nil
}

// Bind query first, then explicit non-null JSON values. Integer strings
// are accepted as Jellyfin's JsonNumberHandling.AllowReadingFromString
// accepts them. Preserve one canonical request for the decision engine;
// never re-read query overrides after binding.
func bindPlaybackRequest(w http.ResponseWriter,r *http.Request)(playbackRequest,error){
 var v playbackRequest
 fields:=map[string]byte{
  "userid":'s',"mediasourceid":'s',"deviceprofile":'p',
  "enabledirectplay":'b',"enabledirectstream":'b',"enabletranscoding":'b',
  "allowaudiostreamcopy":'b',"allowvideostreamcopy":'b',"isplayback":'b',
  "maxstreamingbitrate":'n',"audiostreamindex":'n',"subtitlestreamindex":'n',
  "secondarysubtitlestreamindex":'n',"starttimeticks":'n',
 }
 values:=map[string]json.RawMessage{}
 for name,kind:=range fields{
  if kind=='p'{continue}
  raw,present,e:=singleParam(r,name);if e!=nil{return v,e}
  if !present||raw==""{continue}
  if kind=='b'{
   switch strings.ToLower(raw){case "true":values[name]=json.RawMessage("true");case "false":values[name]=json.RawMessage("false");default:return v,ErrOrigin}
  }else{values[name],_=json.Marshal(raw)}
 }
 if r.Method=="POST"{
  body,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,playbackBodyLimit));if e!=nil{return v,e}
  body=bytes.TrimSpace(body)
  if len(body)>0{
   var posted map[string]json.RawMessage
   if body[0]!='{'||json.Unmarshal(body,&posted)!=nil{return v,ErrOrigin}
   seen:=map[string]bool{}
   for name,raw:=range posted{
    name=strings.ToLower(name);kind,ok:=fields[name];if !ok{continue}
    if seen[name]{return v,ErrOrigin};seen[name]=true
    if bytes.Equal(raw,[]byte("null")){continue}
    if (kind=='n'||kind=='s')&&bytes.Equal(raw,[]byte("\"\"")){continue}
    values[name]=raw
   }
  }
 }
 for name,raw:=range values{
  if fields[name]!='n'{continue}
  text:=string(raw)
  if len(raw)>0&&raw[0]=='"'{if json.Unmarshal(raw,&text)!=nil{return v,ErrOrigin}}
  n,e:=strconv.ParseInt(text,10,64);if e!=nil{return v,ErrOrigin}
  low,high:=int64(-1),int64(2147483647)
  switch name{
  case "maxstreamingbitrate":low=0
  case "starttimeticks":low,high=0,864000000000000
  }
  if n<low||n>high{return v,ErrOrigin}
  values[name]=json.RawMessage(strconv.FormatInt(n,10))
 }
 raw,e:=json.Marshal(values);if e!=nil{return v,e}
 if e=json.Unmarshal(raw,&v);e!=nil{return playbackRequest{},e}
 return v,nil
}

// Jellyfin Web 12.4 tests network speed in three requests (500k, 1M,
// 3M). Match the original Jellyfin/Polyfin byte count (next power of two,
// at least 16), with a single bounded buffer and no upstream media.
func bitrateTest(w http.ResponseWriter,r *http.Request){
 size:=102400
 raw,present,e:=singleParam(r,"size")
 if e!=nil{w.WriteHeader(400);return}
 if present{
  n,e:=strconv.Atoi(raw);if e!=nil||n<1||n>maxBitrateTestSize{w.WriteHeader(400);return};size=n
 }
 length:=16;for length<size{length*=2}
 sandbox(w);w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Length",strconv.Itoa(length))
 w.WriteHeader(200)
 if r.Method=="HEAD"{return}
 buf:=make([]byte,min(length,64<<10))
 for left:=length;left>0;{
  if r.Context().Err()!=nil{return}
  part:=buf[:min(left,len(buf))]
  if _,e:=rand.Read(part);e!=nil{return}
  n,e:=w.Write(part);if e!=nil||n!=len(part){return}
  left-=n
 }
}
func(b *Bridge) pingPlay(w http.ResponseWriter,r *http.Request,s *session){
 id,present,e:=singleParam(r,"playSessionId")
 if e!=nil||!present||len(id)!=64{w.WriteHeader(400);return}
 if !b.media.ping(s,id,b.now()){w.WriteHeader(404);return}
 w.WriteHeader(204)
}
func(b *Bridge) stopEncoding(w http.ResponseWriter,r *http.Request,s *session){
 id,_,e:=singleParam(r,"playSessionId")
 if e!=nil||id!=""&&len(id)!=64{w.WriteHeader(400);return}
 if !b.media.stopEncoding(s,id,b.now()){w.WriteHeader(404);return}
 w.WriteHeader(204)
}
