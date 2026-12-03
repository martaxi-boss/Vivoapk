// Jellyfin WebSocket contract from Polyfin v0.100.1
// internal/jellyfin/socket.go (MIT; third_party/polyfin/LICENSE).
// Transport is the exact original github.com/coder/websocket v1.8.15.
// Only keepalives and this subscriber's user data are supported.
// No remote control, SyncPlay, server-wide session feed or provider URLs.
package bridge

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "strings"
 "time"

 "github.com/coder/websocket"
)

const (
 clientSocketLost=60*time.Second
 clientSocketBatch=500*time.Millisecond
 clientSocketWrite=10*time.Second
 // Bound multiple browser tabs/reconnects per already limited session.
 // Socket slots are independent of playback and short HTTP requests.
 clientSocketsPerSession=4
 clientSocketQueue=16
)
type clientSocketMessage struct{
 Data any `json:",omitempty"`
 MessageId string `json:",omitempty"`
 MessageType string
}
type clientSocket struct{
 cancel context.CancelFunc
 events chan string
}

func clientSocketPayload(kind string,data any)[]byte{
 var id [16]byte
 _,_=rand.Read(id[:])
 p,_:=json.Marshal(clientSocketMessage{Data:data,MessageId:hex.EncodeToString(id[:]),MessageType:kind})
 return p
}
func isClientSocket(r *http.Request)bool{
 if r.Method!=http.MethodGet||!strings.EqualFold(r.Header.Get("Upgrade"),"websocket"){return false}
 for _,value:=range r.Header.Values("Connection"){
  for _,token:=range strings.Split(value,","){
   if strings.EqualFold(strings.TrimSpace(token),"upgrade"){return true}
  }
 }
 return false
}

func(b *Bridge) serveClientSocket(w http.ResponseWriter,r *http.Request){
 // Only the handshake uses a request slot, not the long-lived socket.
 select{case b.requestGate<-struct{}{}:default:w.WriteHeader(503);return}
 s,e:=b.lookup(r)
 <-b.requestGate
 if e!=nil{if e==ErrDenied{w.WriteHeader(403)}else{failure(w,e)};return}
 // The token owns the socket, not the client-supplied device identifier.
 // Keep the duplicate/invalid query guard.
 if _,_,e:=singleParam(r,"deviceId");e!=nil{w.WriteHeader(403);return}
 select{case b.socketGate<-struct{}{}:defer func(){<-b.socketGate}();default:w.WriteHeader(503);return}

 ctx,cancel:=context.WithCancel(r.Context())
 defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 socket:=&clientSocket{cancel:cancel,events:make(chan string,clientSocketQueue)}
 s.mu.Lock()
 if s.ctx.Err()!=nil||s.expired(b.now()){s.mu.Unlock();w.WriteHeader(403);return}
 if len(s.sockets)>=clientSocketsPerSession{s.mu.Unlock();w.WriteHeader(429);return}
 if s.sockets==nil{s.sockets=map[*clientSocket]struct{}{}}
 s.sockets[socket]=struct{}{}
 s.mu.Unlock()
 defer func(){s.mu.Lock();delete(s.sockets,socket);s.mu.Unlock()}()

 // As in Polyfin, credentials are explicit tokens, never cookies.
 // Browser origins need not match; the token is validated before upgrade.
 conn,e:=websocket.Accept(w,r,&websocket.AcceptOptions{InsecureSkipVerify:true,CompressionMode:websocket.CompressionDisabled})
 if e!=nil{return}
 // Retain the transport's original 32 KiB message limit.
 kinds:=make(chan string)
 done:=make(chan struct{})
 go func(){
  defer close(done);defer close(kinds)
  for{
   typ,data,e:=conn.Read(ctx);if e!=nil{return}
   if typ!=websocket.MessageText{continue}
   var message clientSocketMessage
   if json.Unmarshal(data,&message)!=nil{continue}
   select{case kinds<-message.MessageType:case <-ctx.Done():return}
  }
 }()
 defer func(){cancel();_=conn.CloseNow();<-done}()
 send:=func(kind string,data any)bool{
  if ctx.Err()!=nil{return false}
  writeCtx,stop:=context.WithTimeout(ctx,clientSocketWrite);defer stop()
  return conn.Write(writeCtx,websocket.MessageText,clientSocketPayload(kind,data))==nil
 }
 lost:=int(clientSocketLost/time.Second)
 if !send("ForceKeepAlive",lost){return}
 alive:=time.Now()
 check:=time.NewTicker(clientSocketLost/5);defer check.Stop()

 // Same 500 ms grouping as Polyfin. Keep IDs only; read the actual
 // latest state at flush, so concurrent writes cannot send stale marks.
 pending:=map[string]bool{}
 order:=make([]string,0,clientSocketQueue)
 var timer *time.Timer
 var batch <-chan time.Time
 defer func(){if timer!=nil{timer.Stop()}}()
 flush:=func()bool{
  if timer!=nil{timer.Stop();timer=nil};batch=nil
  if len(order)==0{return true}
  if ctx.Err()!=nil{return false}
  marks,e:=b.state.snapshot(s.stateScope());if e!=nil{return false}
  items:=make([]map[string]any,0,len(order))
  for _,item:=range order{items=append(items,userDataDTO(item,marks[item]))}
  clear(pending);order=order[:0]
  return send("UserDataChanged",map[string]any{"UserId":s.uid,"UserDataList":items})
 }
 for{
  select{
  case <-ctx.Done():return
  case kind,open:=<-kinds:
   if !open{return}
   if strings.EqualFold(kind,"KeepAlive"){
    alive=time.Now()
    if !send("KeepAlive",nil){return}
   }
  case <-check.C:
   // Revalidate the provider even if the device makes no HTTP requests.
   // Revocation and expiry cancel this socket and its media grants.
   if _,e:=b.validateSession(ctx,s);e!=nil{return}
   silent:=time.Since(alive)
   if silent>=clientSocketLost{return}
   if silent>clientSocketLost*3/4&&!send("ForceKeepAlive",lost){return}
  case item:=<-socket.events:
   if ctx.Err()!=nil{return}
   if !pending[item]{order=append(order,item);pending[item]=true}
   if len(order)>=clientSocketQueue{if !flush(){return};continue}
   if timer==nil{timer=time.NewTimer(clientSocketBatch);batch=timer.C}
  case <-batch:if !flush(){return}
  }
 }
}

// The existing state store remains the sole source of favorites/history.
// Fan out only to live sessions of the same credential scope. A slow
// socket is canceled rather than retaining unbounded history or blocking.
func(b *Bridge) notifyUserData(s *session,item string){
 if s.ctx.Err()!=nil{return}
 b.mu.Lock()
 own:=make([]*session,0)
 for _,other:=range b.sessions{if other.scope==s.scope{own=append(own,other)}}
 b.mu.Unlock()
 for _,other:=range own{
  other.mu.Lock()
  if !other.expired(b.now()){
   for socket:=range other.sockets{
    select{case socket.events<-item:default:socket.cancel()}
   }
  }
  other.mu.Unlock()
 }
}
