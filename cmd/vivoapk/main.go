package main

import (
 "context"
 "encoding/hex"
 "errors"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "strconv"
 "syscall"
 "time"
 "log/slog"

 "github.com/martaxi-boss/Vivoapk/internal/bridge"
)

func main(){
 // The signing key is supplied via a private service configuration, not Git.
 key,e:=hex.DecodeString(os.Getenv("VIVOAPK_ID_KEY_HEX"));if e!=nil{log.Fatal("invalid signing key")}
 p,e:=bridge.NewMegaProvider(os.Getenv("MEGA_OTT_API_BASE"),os.Getenv("MEGA_OTT_API_TOKEN"),os.Getenv("VIVOAPK_ALLOW_HTTP_ORIGIN")=="1",os.Getenv("VIVOAPK_XTREAM_DOMAINS"),os.Getenv("VIVOAPK_SMART_TV_DOMAINS"),os.Getenv("VIVOAPK_XTREAM_USER_AGENT"));if e!=nil{log.Fatal("invalid provider configuration")}
 if e=p.ConfigureArtworkOrigins(os.Getenv("VIVOAPK_ARTWORK_ORIGINS"));e!=nil{log.Fatal("invalid artwork origins")}
 if e=p.ConfigureMediaOrigins(os.Getenv("VIVOAPK_MEDIA_ORIGINS"));e!=nil{log.Fatal("invalid media origins")}
 b,e:=bridge.New(p,key,os.Getenv("VIVOAPK_PUBLIC_URL"));if e!=nil{log.Fatal("invalid bridge configuration")}
 if e=b.ConfigureProbe(os.Getenv("VIVOAPK_FFPROBE"));e!=nil{log.Fatal("invalid probe configuration")}
 if e=b.ConfigureRemux(os.Getenv("VIVOAPK_FFMPEG"));e!=nil{log.Fatal("invalid optional FFmpeg configuration")}
 if e=b.ConfigureWeb(os.Getenv("VIVOAPK_WEB_DIR"));e!=nil{log.Fatal("invalid official web directory")}
 if e=b.ConfigureFallbackFonts(os.Getenv("VIVOAPK_FONTS_DIR"));e!=nil{log.Fatal("invalid fallback font directory")}
 capacity:=func(name string,def int)int{raw:=os.Getenv(name);if raw==""{return def};n,e:=strconv.Atoi(raw);if e!=nil||n<=0{log.Fatal("invalid capacity setting: ",name)};return n}
 if e=b.ConfigureCapacity(capacity("VIVOAPK_MAX_SESSIONS",64),capacity("VIVOAPK_MAX_STATE_ACCOUNTS",128),capacity("VIVOAPK_MAX_ORIGIN_CONNECTIONS",32));e!=nil{log.Fatal("invalid capacity configuration")}
 b.ConfigureLoopbackProxy(os.Getenv("VIVOAPK_TRUST_LOOPBACK_PROXY")=="1")
 if e=b.ConfigureState(os.Getenv("VIVOAPK_STATE_DIR"));e!=nil{log.Fatal("invalid private user state directory")}
 // Same cgroup/GOMEMLIMIT planning as Polyfin; its cache share governs the shared retained-data budget.
 if e=b.ConfigureMemoryShare(limitMemory(slog.Default()));e!=nil{log.Fatal("invalid memory plan")}
 // Original Polyfin Off source cache, in its dedicated private directory.
 cacheDir:=os.Getenv("VIVOAPK_SOURCE_CACHE_DIR")
 if cacheDir==""{cacheDir="/srv/projects/Vivoapk/sources"}
 if e=b.ConfigureSourceCache(cacheDir);e!=nil{log.Fatal("dedicated VivoAPK source cache unavailable")}
 defer b.CloseSourceCache()
 // The production executable requires the dedicated local PostgreSQL
 // schema. A failed database configuration never falls back to RAM.
 dbCtx,dbCancel:=context.WithTimeout(context.Background(),30*time.Second)
 e=b.ConfigurePostgres(dbCtx);dbCancel()
 if e!=nil{log.Fatal("dedicated VivoAPK PostgreSQL catalogue unavailable")}
 defer b.ClosePostgres()
 // No public listener. Existing Nginx will own HTTPS after acceptance.
 l,e:=net.Listen("tcp","127.0.0.1:18096");if e!=nil{log.Fatal("cannot bind local listener")}
 srv:=&http.Server{Handler:b,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:120*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16<<10,ErrorLog:log.New(os.Stderr,"http: ",0)}
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer cancel()
 go func(){t:=time.NewTicker(30*time.Second);defer t.Stop();for{select{case <-ctx.Done():return;case <-t.C:b.Sweep()}}}()
 go func(){<-ctx.Done();c,stop:=context.WithTimeout(context.Background(),10*time.Second);defer stop();_ = srv.Shutdown(c)}()
 if e=srv.Serve(l);e!=nil&&!errors.Is(e,http.ErrServerClosed){log.Fatal("local server failed")}
}
