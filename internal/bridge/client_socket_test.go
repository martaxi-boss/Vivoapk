package bridge

import(
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"

 "github.com/coder/websocket"
)
func TestJellyfinSocketKeepaliveAndIsolation(t *testing.T){
 f:=setup(t)
 a:=signIn(t,f,"alice","d1")
 second:=signIn(t,f,"alice","d3")
 other:=signIn(t,f,"bob","d2")
 srv:=httptest.NewServer(f.b);defer srv.Close()
 address:="ws"+strings.TrimPrefix(srv.URL,"http")
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 open:=func(path,token,device string)(*websocket.Conn,*http.Response,error){
  return websocket.Dial(ctx,address+path+"?api_key="+token+"&deviceId="+device,nil)
 }
 if c,response,e:=open("/socket",strings.Repeat("x",64),"d1");e==nil||response==nil||response.StatusCode!=403{
  if c!=nil{_=c.CloseNow()};t.Fatalf("invalid token accepted: %v",e)
 }
 if c,response,e:=open("/socket",a.AccessToken,"d2");e==nil||response==nil||response.StatusCode!=403{
  if c!=nil{_=c.CloseNow()};t.Fatalf("foreign device accepted: %v",e)
 }
 if call(f.b,"GET","/socket","","",a.AccessToken).Code!=404{t.Fatal("plain socket route")}
 connected:=func(path string,reply loginReply,device string)*websocket.Conn{
  t.Helper();c,_,e:=open(path,reply.AccessToken,device);if e!=nil{t.Fatal(e)}
  t.Cleanup(func(){_=c.CloseNow()})
  return c
 }
 read:=func(c *websocket.Conn)clientSocketMessage{
  t.Helper();_,p,e:=c.Read(ctx);if e!=nil{t.Fatal(e)}
  var m clientSocketMessage
  if json.Unmarshal(p,&m)!=nil||m.MessageId==""{t.Fatal("invalid socket message")}
  return m
 }
 member:=connected("/socket",a,"d1");defer member.CloseNow()
 sibling:=connected("/JeLLyFiN/socket",second,"d3");defer sibling.CloseNow()
 foreign:=connected("/socket",other,"d2");defer foreign.CloseNow()
 for _,c:=range []*websocket.Conn{member,sibling,foreign}{
  m:=read(c);if m.MessageType!="ForceKeepAlive"||m.Data!=float64(60){t.Fatal("wrong initial keepalive")}
  if e:=c.Write(ctx,websocket.MessageText,[]byte("{\"MessageType\":\"KeepAlive\"}"));e!=nil{t.Fatal(e)}
  m=read(c);if m.MessageType!="KeepAlive"||m.Data!=nil{t.Fatal("wrong keepalive reply")}
 }
 w:=call(f.b,"GET","/Items?IncludeItemTypes=Movie","","",a.AccessToken)
 var page struct{Items []struct{Id string}}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||len(page.Items)==0{t.Fatal("catalog")}
 item:=page.Items[0].Id
 if call(f.b,"POST","/UserFavoriteItems/"+item,"","",a.AccessToken).Code!=200{t.Fatal("favorite")}
 for _,c:=range []*websocket.Conn{member,sibling}{
  m:=read(c)
  data,_:=json.Marshal(m.Data)
  var changed struct{UserId string;UserDataList []struct{ItemId string;IsFavorite bool}}
  if m.MessageType!="UserDataChanged"||json.Unmarshal(data,&changed)!=nil||changed.UserId!=a.User.Id||len(changed.UserDataList)!=1||changed.UserDataList[0].ItemId!=item||!changed.UserDataList[0].IsFavorite{t.Fatal("wrong user data event")}
 }
 // A separate subscriber receives no event from this subscription.
 quiet,stop:=context.WithTimeout(ctx,800*time.Millisecond)
 _,_,e:=foreign.Read(quiet)
 timedOut:=quiet.Err()==context.DeadlineExceeded;stop()
 if e==nil||!timedOut{t.Fatal("foreign socket delivered data or unexpectedly closed")}
 if call(f.b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=204{t.Fatal("logout")}
 closed,stop:=context.WithTimeout(ctx,3*time.Second)
 _,_,e=member.Read(closed)
 timedOut=closed.Err()!=nil;stop()
 if e==nil||timedOut{t.Fatal("revoked socket not closed")}
 if e=sibling.Write(ctx,websocket.MessageText,[]byte("{\"MessageType\":\"KeepAlive\"}"));e!=nil{t.Fatal("other authorized device closed",e)}
 if read(sibling).MessageType!="KeepAlive"{t.Fatal("other device lost")}
}
