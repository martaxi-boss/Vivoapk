// Shared bounded live recovery, adapted from Polyfin v0.100.1
// internal/hls/live.go ensure/liveBackoff (MIT).
package bridge

import (
 "context"
 "net/http"
 "time"
)
const (
 liveQuickRun=10*time.Second
 liveRestarts=5
 liveRestartWindow=2*time.Minute
)
// Same rolling retry budget and quick-run backoff as Polyfin ensure().
// A failed authorization or subscription limit is not a retryable outage.
type liveRetryState struct{quick int;restarts []time.Time}
func(s *liveRetryState) next(started,ended time.Time)(time.Duration,bool){
 if ended.Sub(started)<liveQuickRun{s.quick++}else{s.quick=0}
 kept:=s.restarts[:0]
 for _,at:=range s.restarts{if ended.Sub(at)<=liveRestartWindow{kept=append(kept,at)}}
 s.restarts=kept
 if len(s.restarts)>=liveRestarts{return 0,false}
 s.restarts=append(s.restarts,ended)
 if s.quick==0{return 0,true}
 return time.Second<<min(s.quick-1,2),true
}
func waitLiveRestart(ctx context.Context,delay time.Duration)bool{
 if ctx.Err()!=nil{return false}
 timer:=time.NewTimer(delay);defer timer.Stop()
 select{case <-ctx.Done():return false;case <-timer.C:return ctx.Err()==nil}
}
func retryLiveStatus(status int)bool{return status==http.StatusRequestTimeout||status>=500&&status<600}
