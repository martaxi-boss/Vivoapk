package bridge

import(
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/martaxi-boss/Vivoapk/internal/clientprefs"
)

func preferenceCall(b *Bridge,method,path,body,token string)*httptest.ResponseRecorder{
 r:=httptest.NewRequest(method,path,strings.NewReader(body))
 r.Header.Set("Content-Type","application/json")
 r.Header.Set("X-Emby-Token",token)
 w:=httptest.NewRecorder();b.ServeHTTP(w,r);return w
}

func TestClientPreferencesUnifiedStateAndIsolation(t *testing.T){
 f:=setup(t)
 dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1")
 other:=signIn(t,f,"bob","d2")
 type view struct{Id,Type,Name string}
 type views struct{Items []view;TotalRecordCount int}
 getViews:=func(path,token string)views{
  t.Helper();w:=call(f.b,"GET",path,"","",token)
  var v views
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("views",path,w.Code,w.Body.String())}
  return v
 }
 initial:=getViews("/UserViews",a.AccessToken)
 if len(initial.Items)!=3{t.Fatal("initial views")}
 movieView,seriesView,tvView:=initial.Items[0].Id,initial.Items[1].Id,initial.Items[2].Id
 movies:=getViews("/Items?IncludeItemTypes=Movie",a.AccessToken)
 item:=movies.Items[0].Id
 if call(f.b,"POST","/UserFavoriteItems/"+item,"","",a.AccessToken).Code!=200{t.Fatal("favorite")}
 entries,e:=readMarkFiles(dir);if e!=nil||len(entries)!=1{t.Fatal("one legacy state file")}
 filename:=filepath.Join(dir,entries[0].Name())
 previous,e:=os.ReadFile(filename);if e!=nil||!strings.Contains(string(previous),item)||strings.Contains(string(previous),"\"v\":"){t.Fatal("mark-only encoding")}
 // An actual restart reads the previous bare mark-map format.
 restart:=func(){
  t.Helper()
  var e error
  f.b,e=New(f.b.provider,[]byte(strings.Repeat("x",32)),"https://bridge.invalid")
  if e!=nil{t.Fatal(e)}
  if e=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 }
 restart()
 a=signIn(t,f,"alice","d1");other=signIn(t,f,"bob","d2")
 if w:=call(f.b,"GET","/UserItems/"+item+"/UserData","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"IsFavorite\":true"){t.Fatal("legacy mark lost")}
 configuration:=func(token string)clientprefs.UserConfiguration{
  t.Helper()
  w:=call(f.b,"GET","/Users/Me","","",token)
  var v struct{Configuration clientprefs.UserConfiguration}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("user configuration",w.Code)}
  return v.Configuration
 }
 if c:=configuration(a.AccessToken);c.SubtitleMode!="Default"||!c.HidePlayedInLatest||!c.PlayDefaultAudioTrack{t.Fatal("original defaults")}
 body,_:=json.Marshal(map[string]any{
  "AudioLanguagePreference":"por","SubtitleLanguagePreference":"eng","SubtitleMode":3,
  "PlayDefaultAudioTrack":false,"OrderedViews":[]string{tvView,movieView},
  "MyMediaExcludes":[]string{seriesView},"LatestItemsExcludes":[]string{seriesView},
  "EnableLocalPassword":true,"DisplayCollectionsView":true,
 })
 if w:=preferenceCall(f.b,"POST","/Users/Configuration",string(body),a.AccessToken);w.Code!=204{t.Fatal("save configuration",w.Code,w.Body.String())}
 c:=configuration(a.AccessToken)
 if c.AudioLanguagePreference==nil||*c.AudioLanguagePreference!="por"||c.SubtitleLanguagePreference!="eng"||c.SubtitleMode!="None"||c.PlayDefaultAudioTrack||c.EnableLocalPassword||c.DisplayCollectionsView{t.Fatal("configuration mismatch",c)}
 if w:=getViews("/UserViews",a.AccessToken);len(w.Items)!=2||w.Items[0].Id!=tvView||w.Items[1].Id!=movieView{t.Fatal("view ordering/hiding",w)}
 if w:=getViews("/UserViews?IncludeHidden=true",a.AccessToken);len(w.Items)!=3{t.Fatal("settings cannot list hidden view")}
 if w:=getViews("/Items?ParentId="+f.b.rootID(),a.AccessToken);len(w.Items)!=2{t.Fatal("root children")}
 if w:=call(f.b,"GET","/Items/Root","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"ChildCount\":2"){t.Fatal("root count")}
 if len(getViews("/UserViews",other.AccessToken).Items)!=3||configuration(other.AccessToken).SubtitleMode!="Default"{t.Fatal("foreign configuration changed")}
 if preferenceCall(f.b,"POST","/Users/"+other.User.Id+"/Configuration",string(body),a.AccessToken).Code!=403{t.Fatal("foreign configuration route")}
 if preferenceCall(f.b,"POST","/Users/Configuration?UserId="+other.User.Id,string(body),a.AccessToken).Code!=403{t.Fatal("foreign configuration query")}
 if preferenceCall(f.b,"POST","/Users/Configuration","{\"SubtitleMode\":99}",a.AccessToken).Code!=400{t.Fatal("invalid subtitle mode")}
 if call(f.b,"POST","/Users/Configuration","{}","",a.AccessToken).Code!=415{t.Fatal("non-JSON body accepted")}
 // Hidden views stay authorized; latest rows honor exclusion and play marks.
 if call(f.b,"GET","/Items/"+seriesView,"","",a.AccessToken).Code!=200{t.Fatal("hidden view became forbidden")}
 if call(f.b,"POST","/UserPlayedItems/"+item,"","",a.AccessToken).Code!=200{t.Fatal("played mark")}
 w:=call(f.b,"GET","/Items/Latest","","",a.AccessToken)
 var latest []view
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&latest)!=nil||len(latest)!=2{t.Fatal("latest exclusion/unplayed",w.Code,w.Body.String())}
 w=call(f.b,"GET","/Items/Latest?IncludeItemTypes=Movie&IsPlayed=true","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&latest)!=nil||len(latest)!=1||latest[0].Id!=item{t.Fatal("explicit played override")}
 path:="/DisplayPreferences/usersettings?client=emby"
 display:=func(path,token string)struct{Id,SortBy,SortOrder,Client string;CustomPrefs map[string]*string}{
  t.Helper()
  w:=call(f.b,"GET",path,"","",token)
  var v struct{Id,SortBy,SortOrder,Client string;CustomPrefs map[string]*string}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("display",w.Code,w.Body.String())}
  return v
 }
 d:=display(path,a.AccessToken)
 if d.SortBy!="SortName"||d.SortOrder!="Ascending"||d.Client!="emby"||len(d.Id)!=36||d.CustomPrefs["skipForwardLength"]==nil||*d.CustomPrefs["skipForwardLength"]!="30000"{t.Fatal("display defaults")}
 payload:="{\"SortBy\":\"DateCreated\",\"SortOrder\":1,\"CustomPrefs\":{\"homesection0\":\"livetv\",\"skipForwardLength\":\"45000\"}}"
 if w:=preferenceCall(f.b,"POST",path,payload,a.AccessToken);w.Code!=204{t.Fatal("save display",w.Code,w.Body.String())}
 d=display(path,a.AccessToken)
 if d.SortBy!="DateCreated"||d.SortOrder!="Descending"||d.CustomPrefs["homesection0"]==nil||*d.CustomPrefs["homesection0"]!="livetv"||*d.CustomPrefs["skipForwardLength"]!="45000"{t.Fatal("display round-trip",d)}
 // The second update merges home sections according to the original codec.
 payload="{\"CustomPrefs\":{\"homesection1\":\"resume\"}}"
 if w:=preferenceCall(f.b,"POST",path,payload,a.AccessToken);w.Code!=204{t.Fatal("merge display",w.Code)}
 d=display(path,a.AccessToken)
 if d.CustomPrefs["homesection0"]==nil||*d.CustomPrefs["homesection0"]!="livetv"||d.CustomPrefs["homesection1"]==nil||*d.CustomPrefs["homesection1"]!="resume"{t.Fatal("home sections not merged")}
 if same:=display("/DisplayPreferences/"+d.Id+"?client=emby",a.AccessToken);same.Id!=d.Id||same.CustomPrefs["homesection0"]==nil{t.Fatal("normalized preference ID")}
 if display(path,other.AccessToken).CustomPrefs["homesection0"]!=nil||display("/DisplayPreferences/usersettings?client=other",a.AccessToken).CustomPrefs["homesection0"]!=nil{t.Fatal("display isolation")}
 if preferenceCall(f.b,"POST",path+"&UserId="+other.User.Id,payload,a.AccessToken).Code!=403{t.Fatal("foreign display")}
 if call(f.b,"GET",path,"","","").Code!=401||call(f.b,"GET","/DisplayPreferences/usersettings","","",a.AccessToken).Code!=400{t.Fatal("display auth and client")}
 if preferenceCall(f.b,"POST",path,"{\"CustomPrefs\":null}",a.AccessToken).Code!=400{t.Fatal("invalid prefs")}
 entries,e=readMarkFiles(dir);if e!=nil||len(entries)!=1||entries[0].Name()!=filepath.Base(filename){t.Fatal("preferences duplicated state file")}
 raw,e:=os.ReadFile(filename);if e!=nil||len(raw)>int(maxStateFile)||!strings.Contains(string(raw),"\"v\":1"){t.Fatal("versioned state file")}
 for _,secret:=range []string{"correct-password",f.server.URL,"secret.invalid"}{if strings.Contains(string(raw),secret){t.Fatal("origin secret in state")}}
 restart()
 a=signIn(t,f,"alice","d3")
 if configuration(a.AccessToken).SubtitleMode!="None"||display(path,a.AccessToken).CustomPrefs["homesection1"]==nil||len(getViews("/UserViews",a.AccessToken).Items)!=2{t.Fatal("preferences lost after restart")}
 if w:=call(f.b,"GET","/UserItems/"+item+"/UserData","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"IsFavorite\":true")||!strings.Contains(w.Body.String(),"\"Played\":true"){t.Fatal("old marks lost after preference save")}
}

func TestClientPreferencesAggregateBound(t *testing.T){
 f:=setup(t);a:=signIn(t,f,"alice","d1")
 raw,_:=json.Marshal(map[string]any{"CustomPrefs":map[string]string{"value":strings.Repeat("x",60<<10)}})
 for i:=0;i<4;i++{
  path:="/DisplayPreferences/"+string(rune('a'+i))+"?client=emby"
  if w:=preferenceCall(f.b,http.MethodPost,path,string(raw),a.AccessToken);w.Code!=204{t.Fatal("bounded preference",i,w.Code,w.Body.String())}
 }
 if w:=preferenceCall(f.b,"POST","/DisplayPreferences/e?client=emby",string(raw),a.AccessToken);w.Code!=413{t.Fatal("aggregate account limit",w.Code)}
 if w:=call(f.b,"GET","/DisplayPreferences/a?client=emby","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),strings.Repeat("x",100)){t.Fatal("previous settings removed on rejection")}
 if w:=preferenceCall(f.b,"POST","/DisplayPreferences/a?client=emby",strings.Repeat("x",maxPreferenceBytes+1),a.AccessToken);w.Code!=413{t.Fatal("body limit",w.Code)}
}
