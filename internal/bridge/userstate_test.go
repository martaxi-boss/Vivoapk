package bridge

import(
 "encoding/json"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestUserStatePersistentIsolation(t *testing.T){
 f:=setup(t);dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2")
 w:=call(f.b,"GET","/Items?IncludeItemTypes=Movie","","",a.AccessToken)
 var page struct{Items []struct{Id,Name string};TotalRecordCount int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||len(page.Items)!=3{t.Fatal("catalog")}
 id:=page.Items[0].Id
 if call(f.b,"POST","/UserFavoriteItems/"+id,"","",""+a.AccessToken).Code!=200{t.Fatal("favorite")}
 if call(f.b,"POST","/UserItems/"+id+"/UserData","{\"PlaybackPositionTicks\":500000000,\"PlayCount\":1}","",a.AccessToken).Code!=200{t.Fatal("resume mark")}
 w=call(f.b,"GET","/Items?IncludeItemTypes=Movie&Filters=IsFavorite&MediaTypes=Video","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||page.TotalRecordCount!=1||page.Items[0].Id!=id{t.Fatal("favorite listing")}
 if call(f.b,"POST","/UserFavoriteItems/"+id,"","",b.AccessToken).Code!=404{t.Fatal("foreign mark")}
 files,e:=readMarkFiles(dir);if e!=nil||len(files)!=1{t.Fatal("one private state file expected")}
 path:=filepath.Join(dir,files[0].Name());data,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 st,e:=os.Stat(path);if e!=nil||st.Mode().Perm()!=0600||len(data)>1024{t.Fatal("state size or mode")}
 for _,secret:=range []string{"alice","correct-password",f.server.URL,"movie","secret.invalid"}{if strings.Contains(string(data),secret){t.Fatal("state contains provider identity or content")}}
 // Simulate process restart: state loads only after provider login.
 p:=f.b.provider;f.b,e=New(p,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if e=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a=signIn(t,f,"alice","d3");b=signIn(t,f,"bob","d4")
 w=call(f.b,"GET","/Users/"+a.User.Id+"/Items/Resume?MediaTypes=Video","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||page.TotalRecordCount!=1||page.Items[0].Id!=id{t.Fatal("resume did not survive restart")}
 w=call(f.b,"GET","/UserItems/"+id+"/UserData","","",a.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),"\"IsFavorite\":true")||!strings.Contains(w.Body.String(),"500000000"){t.Fatal("restored user data")}
 if w=call(f.b,"GET","/Items/Resume","","",b.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"TotalRecordCount\":0"){t.Fatal("foreign state leakage")}
 if call(f.b,"POST","/Users/"+a.User.Id+"/PlayedItems/"+id,"","",a.AccessToken).Code!=200{t.Fatal("played mark")}
 if w=call(f.b,"GET","/Items/Resume","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"TotalRecordCount\":0"){t.Fatal("played remained resumable")}
 if call(f.b,"DELETE","/UserFavoriteItems/"+id,"","",a.AccessToken).Code!=200{t.Fatal("remove favorite")}
 if call(f.b,"DELETE","/UserPlayedItems/"+id,"","",a.AccessToken).Code!=200{t.Fatal("remove played")}
 if files,e=readMarkFiles(dir);e!=nil||len(files)!=0{t.Fatal("empty state file not removed")}
}
func TestPlaybackHistoryFromAuthorizedReport(t *testing.T){
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){w.WriteHeader(404)})
 a:=signIn(t,f,"alice","d1");b:=signIn(t,f,"bob","d2");s:=fixtureSession(t,f.b,a)
 id:=strings.Repeat("1",32);u,e:=f.b.provider.mediaURL(s.account,"Movie","1","mp4");if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,id,"mp4",u,f.b.now(),playMeta{kind:"Movie",runtime:1000000000});if e!=nil{t.Fatal(e)}
 if e=f.b.media.admit(g,1,time.Now());e!=nil{t.Fatal(e)}
 report:=func(pos int64,failed bool)string{return fmt.Sprintf("{\"PlaySessionId\":%q,\"ItemId\":%q,\"PositionTicks\":%d,\"Failed\":%t}",g.id,id,pos,failed)}
 if call(f.b,"POST","/Sessions/Playing/Progress",report(400000000,false),"",b.AccessToken).Code!=404{t.Fatal("foreign progress")}
 if call(f.b,"POST","/Sessions/Playing/Progress",report(400000000,false),"",a.AccessToken).Code!=204{t.Fatal("progress")}
 marks,e:=f.b.state.snapshot(s.scope);if e!=nil||marks[id].Position!=400000000{t.Fatal("resume position")}
 if call(f.b,"POST","/Sessions/Playing/Stopped",report(950000000,false),"",a.AccessToken).Code!=204{t.Fatal("completed stop")}
 marks,e=f.b.state.snapshot(s.scope);if e!=nil||!marks[id].Played||marks[id].Position!=0||marks[id].Count!=1{t.Fatal("completion not recorded")}
 g,e=f.b.media.issue(s,id,"mp4",u,f.b.now(),playMeta{kind:"Movie",runtime:1000000000});if e!=nil{t.Fatal(e)}
 if e=f.b.media.admit(g,1,time.Now());e!=nil{t.Fatal(e)}
 if call(f.b,"POST","/Sessions/Playing/Stopped",report(10000000,true),"",a.AccessToken).Code!=204{t.Fatal("failed stop")}
 marks,e=f.b.state.snapshot(s.scope);if e!=nil||!marks[id].Played||marks[id].Count!=1{t.Fatal("failed playback corrupted history")}
}
func TestStateDirectoryRefusesInsecureFiles(t *testing.T){
 f:=setup(t);d:=t.TempDir()
 if e:=os.Chmod(d,0755);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(d);e==nil{t.Fatal("public directory accepted")}
 if e:=os.Chmod(d,0700);e!=nil{t.Fatal(e)}
 if e:=os.Symlink("/etc/passwd",filepath.Join(d,strings.Repeat("a",32)+".json"));e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(d);e==nil{t.Fatal("state symlink accepted")}
}

// Keep the original assertion: exactly one account state record. The
// independently tested encrypted device-session snapshot is not a mark file.
func readMarkFiles(dir string)([]os.DirEntry,error){
 files,e:=os.ReadDir(dir);if e!=nil{return nil,e}
 out:=files[:0]
 for _,entry:=range files{if entry.Name()!=sessionStoreName{out=append(out,entry)}}
 return out,nil
}
