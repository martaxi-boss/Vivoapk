package bridge

import (
 "context"
 "errors"
 "log"
 "net/http"
 "net/url"
 "os"
 "strings"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfiniptv"
 "github.com/martaxi-boss/Vivoapk/internal/polyfinxmltv"
)

// The original Polyfin XMLTV reader handles XML encodings, HTML entities,
// gzip/ZIP and bounded elements. Production never builds an entire
// guideSnapshot in memory; its authorized rows go straight into SQL batches.
func(p *Provider) streamXMLTV(ctx context.Context,a account,ids []string,from,to time.Time,add func(polyfiniptv.Programme)error)(bool,error){
 if p.mega!=nil{return false,ErrOrigin}
 keys:=map[string]bool{};for _,id:=range ids{keys[id]=true}
 u:=*p.base;u.Path=strings.TrimRight(u.Path,"/")+"/xmltv.php";u.RawPath=""
 u.RawQuery=url.Values{"username":{a.name},"password":{a.password}}.Encode()
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil);if e!=nil{return false,ErrOrigin}
 req.Header.Set("Accept","application/xml, text/xml, application/gzip, application/zip, */*")
 if p.userAgent!=""{req.Header.Set("User-Agent",p.userAgent)}
 res,e:=p.lists.Do(req);if e!=nil{log.Print("guide origin: transport_unavailable");return false,ErrOrigin}
 defer res.Body.Close()
 if res.StatusCode!=200{log.Printf("guide origin: http_%d",res.StatusCode)}
 switch res.StatusCode{
 case 200:
 case 404,410,204:return true,nil
 case 401,403:return false,ErrDenied
 case 429,503:if after:=providerRetryAfter(res.Header.Get("Retry-After"),time.Now());after>0{return false,retryOriginError{after}};return false,ErrOrigin
 default:return false,ErrOrigin
 }
 if res.ContentLength>xmltv.MaxSize{log.Print("guide origin: response_too_large");return false,ErrLimit}
 // Original ZIP reader needs a temporary seekable file. It removes it
 // itself. The private temporary directory is also removed at exit.
 spool,e:=os.MkdirTemp("","vivoapk-guide-");if e!=nil{return false,ErrOrigin}
 defer os.RemoveAll(spool)
 var channels,programmes,matched int
 clean:=func(v string)string{return strings.ReplaceAll(v,"\x00","")}
 e=xmltv.Read(res.Body,xmltv.Options{Language:"pt",SpoolDir:spool},func(c xmltv.Channel)error{
  if ctx.Err()!=nil{return ctx.Err()};channels++;return nil
 },func(v xmltv.Programme)error{
  if ctx.Err()!=nil{return ctx.Err()}
  programmes++
  if !keys[v.Channel]||!v.Stop.After(from)||!v.Start.Before(to){return nil}
  title:=catalogLabel(v.Title);if title==""{return nil}
  genres:=[]string{};for _,s:=range v.Categories{if s=catalogLabel(s);s!=""{genres=append(genres,s)}}
  matched++
  return add(polyfiniptv.Programme{XMLTVID:v.Channel,Starts:v.Start,Ends:v.Stop,Title:title,Subtitle:clean(v.SubTitle),Description:clean(v.Description),Genres:genres})
 })
 if e!=nil{
  switch{
  case errors.Is(e,xmltv.ErrTooLarge):log.Print("guide origin: too_large");return false,ErrLimit
  case errors.Is(e,xmltv.ErrMalformed):log.Print("guide origin: malformed");return false,ErrOrigin
  default:log.Print("guide origin: parse_or_copy_failed");return false,e
  }
 }
 log.Printf("guide origin: channels=%d programmes=%d matched=%d",channels,programmes,matched)
 return false,nil
}
