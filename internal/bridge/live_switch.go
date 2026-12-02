// Polyfin v0.100.1 docs/live-tv.md: a provider may keep counting a
// just-closed stream for a few seconds. Retry only a 503 after this
// same authenticated device closed its live grant, never 401/403/429.
package bridge

import(
 "context"
 "net/http"
 "net/url"
 "time"
)
const liveSwitchGrace=5*time.Second
func(b *Bridge) openAfterLiveClose(ctx context.Context,s *session,u *url.URL)(*http.Response,error){
 deadline:=time.Now().Add(liveSwitchGrace)
 closed:=s.lastLiveClose.Load()
 recent:=closed>0&&time.Since(time.Unix(0,closed))>=0&&time.Since(time.Unix(0,closed))<liveSwitchGrace
 for{
  res,e:=b.sourceFor(s).openMedia(ctx,"GET",u,"")
  if e!=nil{return nil,e}
  if res.StatusCode!=http.StatusServiceUnavailable||!recent||time.Until(deadline)<=time.Second{return res,nil}
  res.Body.Close()
  if !waitLiveRestart(ctx,time.Second){return nil,ErrOrigin}
 }
}
