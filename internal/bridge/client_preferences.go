// Polyfin preference codecs are shared by all client routes. Only their
// storage is adapted: the existing per-subscription atomic state record.
package bridge

import (
 "encoding/json"
 "io"
 "net/http"
 "slices"
 "sort"
 "strings"

 "github.com/martaxi-boss/Vivoapk/internal/clientprefs"
)

// Original Polyfin preferences.MaxValueBytes, MaxClientBytes, MaxPerUser.
// The existing 256 KiB aggregate account-state ceiling still applies.
const maxPreferenceBytes=64<<10
const maxPreferenceClient=64
const maxDisplayPerUser=250

func(s *userStateStore) configuration(scope string)(clientprefs.UserConfiguration,error){
 s.mu.Lock();defer s.mu.Unlock()
 v,e:=s.loadLocked(scope)
 if e!=nil||v.Configuration==nil{return clientprefs.DefaultConfiguration(),e}
 return *v.Configuration,nil
}
func(s *userStateStore) setConfiguration(scope string,value clientprefs.UserConfiguration)error{
 s.mu.Lock();defer s.mu.Unlock()
 v,e:=s.loadLocked(scope);if e!=nil{return e}
 data,e:=json.Marshal(value);if e!=nil{return ErrOrigin};if len(data)>maxPreferenceBytes{return ErrLimit}
 v.Configuration=&value
 return s.saveLocked(scope,v)
}
func(s *userStateStore) display(scope,key string)(clientprefs.DisplayState,error){
 s.mu.Lock();defer s.mu.Unlock()
 v,e:=s.loadLocked(scope);if e!=nil{return clientprefs.DefaultDisplay(),e}
 if entry,ok:=v.Displays[key];ok{return entry.Value,nil}
 return clientprefs.DefaultDisplay(),nil
}
func(s *userStateStore) setDisplay(scope,key string,update clientprefs.DisplayUpdate,now int64)(int,error){
 s.mu.Lock();defer s.mu.Unlock()
 v,e:=s.loadLocked(scope);if e!=nil{return 0,e}
 previous:=clientprefs.DefaultDisplay()
 if entry,ok:=v.Displays[key];ok{previous=entry.Value}
 value,status:=update.Apply(previous);if status!=0{return status,nil}
 data,e:=json.Marshal(value);if e!=nil{return 0,ErrOrigin};if len(data)>maxPreferenceBytes{return 400,nil}
 displays:=make(map[string]storedDisplay,len(v.Displays)+1)
 for id,d:=range v.Displays{displays[id]=d}
 if _,exists:=displays[key];!exists&&len(displays)>=maxDisplayPerUser{
  oldest:=""
  for id,d:=range displays{
   if oldest==""||d.Updated<displays[oldest].Updated||d.Updated==displays[oldest].Updated&&id<oldest{oldest=id}
  }
  delete(displays,oldest)
 }
 displays[key]=storedDisplay{Value:value,Updated:now}
 v.Displays=displays
 return 0,s.saveLocked(scope,v)
}

func containsViewID(ids []string,id string)bool{return slices.Contains(ids,id)}
func(b *Bridge) userConfiguration(s *session)clientprefs.UserConfiguration{
 c,_:=b.state.configuration(s.stateScope())
 return c
}

// Like Polyfin arrangeViews, only presentation changes. The view IDs
// still resolve to their own libraries when hidden; no access rule changes.
func(b *Bridge) displayViews(s *session,includeHidden bool)[]map[string]any{
 v:=b.views(s)
 c:=b.userConfiguration(s)
 if !includeHidden{v=slices.DeleteFunc(v,func(view map[string]any)bool{return containsViewID(c.MyMediaExcludes,view["Id"].(string))})}
 position:=func(view map[string]any)int{
  i:=slices.Index(c.OrderedViews,view["Id"].(string));if i>=0{return i};return len(c.OrderedViews)
 }
 sort.SliceStable(v,func(i,j int)bool{return position(v[i])<position(v[j])})
 return v
}
func(b *Bridge) writeUserViews(w http.ResponseWriter,r *http.Request,s *session){
 include,_,e:=navigationBool(r,"includeHidden")
 if e!=nil{w.WriteHeader(400);return}
 v:=b.displayViews(s,include);writeJSON(w,200,result(v,len(v),0))
}
func(b *Bridge) normalizeConfiguration(s *session,c *clientprefs.UserConfiguration){
 // Only our three view IDs can enter these arrays, not foreign IDs.
 own:=[]string{};for _,v:=range b.views(s){own=append(own,v["Id"].(string))}
 filter:=func(values []string)[]string{
  out:=[]string{}
  for _,id:=range values{if slices.Contains(own,id)&&!slices.Contains(out,id){out=append(out,id)}}
  return out
 }
 c.GroupedFolders=filter(c.GroupedFolders)
 c.OrderedViews=filter(c.OrderedViews)
 c.LatestItemsExcludes=filter(c.LatestItemsExcludes)
 c.MyMediaExcludes=filter(c.MyMediaExcludes)
 // Saving the server's own order is not a custom order.
 if slices.Equal(c.OrderedViews,own){c.OrderedViews=[]string{}}
 // This bridge has no local password, missing episodes or collections.
 c.EnableLocalPassword=false
 c.DisplayMissingEpisodes=false
 c.DisplayCollectionsView=false
}
func preferenceBody(w http.ResponseWriter,r *http.Request)([]byte,bool){
 if !clientprefs.JSONContent(r.Header.Get("Content-Type")){w.WriteHeader(415);return nil,false}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxPreferenceBytes))
 if e!=nil{if _,ok:=e.(*http.MaxBytesError);ok{w.WriteHeader(413)}else{w.WriteHeader(400)};return nil,false}
 return raw,true
}
func preferenceProblem(w http.ResponseWriter,errs map[string][]string){
 writeJSON(w,400,map[string]any{"status":400,"title":"One or more validation errors occurred.","errors":errs})
}
func preferenceFailure(w http.ResponseWriter,e error){
 if e==ErrLimit{w.WriteHeader(413)}else{failure(w,e)}
}
func(b *Bridge) clientPreferenceRoute(w http.ResponseWriter,r *http.Request,s *session,parts []string,p string)bool{
 if p=="users/configuration"||p=="configuration"{
  if r.Method!="POST"{w.WriteHeader(405);return true}
  raw,ok:=preferenceBody(w,r);if !ok{return true}
  c,errs:=clientprefs.ParseConfiguration(raw)
  if len(errs)!=0{preferenceProblem(w,errs);return true}
  b.normalizeConfiguration(s,&c)
  if s.ctx.Err()!=nil{w.WriteHeader(401);return true}
  if e:=b.state.setConfiguration(s.stateScope(),c);e!=nil{preferenceFailure(w,e);return true}
  w.WriteHeader(204);return true
 }
 if len(parts)!=2||!strings.EqualFold(parts[0],"DisplayPreferences"){return false}
 if r.Method!="GET"&&r.Method!="HEAD"&&r.Method!="POST"{w.WriteHeader(405);return true}
 client,present,e:=singleParam(r,"client")
 if e!=nil||!present||strings.TrimSpace(client)==""||len(client)>maxPreferenceClient||len(parts[1])>1024{
  w.WriteHeader(400);return true
 }
 id:=clientprefs.DisplayID(parts[1])
 // The MD5-format ID is only the Jellyfin UI key, not authorization.
 // Store under our existing keyed ID, inside the authenticated scope.
 key:=stableID(b.key,"display-preference",id,client)
 if r.Method!="POST"{
  display,e:=b.state.display(s.stateScope(),key)
  if e!=nil{preferenceFailure(w,e);return true}
  if s.ctx.Err()!=nil{w.WriteHeader(401);return true}
  writeJSON(w,200,display.DTO(id,client));return true
 }
 raw,ok:=preferenceBody(w,r);if !ok{return true}
 update,errs:=clientprefs.ParseDisplay(raw)
 if len(errs)!=0{preferenceProblem(w,errs);return true}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return true}
 status,e:=b.state.setDisplay(s.stateScope(),key,update,b.now().UnixNano())
 if e!=nil{preferenceFailure(w,e);return true}
 if status!=0{w.WriteHeader(status);return true}
 w.WriteHeader(204);return true
}
