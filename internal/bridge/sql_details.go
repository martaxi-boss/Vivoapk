package bridge

import (
 "errors"
 "net/http"
 "sort"
 "strconv"
 "strings"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfiniptv"
)

// Persist the original Polyfin details representation, not a raw provider
// response or a parallel table. Preserve exact Jellyfin runtime and seasons.
func(b *Bridge) storedDetails(s *session,v *detailEntry)*polyfiniptv.Details{
 p:=b.sourceFor(s)
 image:=func(a string)string{return sqlArtwork(p,s.account,a)}
 i:=v.info
 out:=&polyfiniptv.Details{Plot:i.plot,Cast:strings.Split(i.cast,","),Director:strings.Split(i.director,","),Genres:strings.Split(i.genre,","),Released:i.date,
 Runtime:int(i.ticks/600000000),RuntimeTicks:i.ticks,Poster:image(i.poster),Background:image(i.backdrop),TMDB:i.tmdb,IMDb:i.imdb,Extension:i.extension,
 Seasons:map[string]string{},SeasonNames:map[string]string{},SeasonIDs:map[string]string{},Episodes:[]polyfiniptv.EpisodeDetails{}}
 if i.hasRating{out.Rating=strconv.FormatFloat(i.rating,'f',-1,64)}
 for _,se:=range v.seasons{
  k:=polyfiniptv.SeasonKey(se.number)
  out.Seasons[k]=image(se.image);out.SeasonNames[k]=se.name;out.SeasonIDs[k]=se.id
 }
 for _,ep:=range v.episodes{
  out.Episodes=append(out.Episodes,polyfiniptv.EpisodeDetails{Key:ep.key,Season:ep.season,Episode:ep.number,Title:ep.name,Plot:ep.plot,Thumbnail:image(ep.image),Released:ep.date,
   Runtime:int(ep.ticks/600000000),RuntimeTicks:ep.ticks,Extension:ep.extension,JellyfinID:ep.id,SeasonID:out.SeasonIDs[polyfiniptv.SeasonKey(ep.season)],Search:polyfiniptv.Fold(ep.name)})
 }
 return out
}

func(b *Bridge) nativeDetails(s *session,x catalogItem,d *polyfiniptv.Details,at time.Time)(*detailEntry,error){
 if d==nil{return nil,ErrOrigin}
 rating,e:=strconv.ParseFloat(d.Rating,64)
 out:=&detailEntry{root:cloneCatalogItem(x),info:itemInfo{plot:d.Plot,poster:d.Poster,backdrop:d.Background,date:d.Released,extension:d.Extension,genre:strings.Join(d.Genres,","),cast:strings.Join(d.Cast,","),director:strings.Join(d.Director,","),tmdb:d.TMDB,imdb:d.IMDb,ticks:d.RuntimeTicks,rating:rating,hasRating:e==nil&&rating>=0&&rating<=10},
  seasons:[]seasonItem{},episodes:[]episodeItem{},childIndex:map[string]childRef{},until:at.Add(detailTTL),last:b.now()}
 if !validInfo(out.info)||len(d.SeasonIDs)>10000||len(d.Episodes)>maxTitles{return nil,ErrLimit}
 out.cost=1024+infoCost(out.info)
 bySeason:=map[int]seasonItem{}
 for k,name:=range d.SeasonNames{
  n,ok:=indexNumber(k);if !ok{return nil,ErrOrigin}
  id:=b.linkedChildID(s,x.id,"season",x.key,k)
  if d.SeasonIDs[k]!=id{return nil,ErrOrigin}
  bySeason[n]=seasonItem{id:id,name:name,image:d.Seasons[k],number:n}
  out.cost+=256+int64(len(name)+len(d.Seasons[k]))
 }
 for _,ep:=range d.Episodes{
  se,ok:=bySeason[ep.Season];if !ok||ep.Key==""||len(ep.Key)>128||ep.Episode<0||ep.Episode>100000{return nil,ErrOrigin}
  id:=b.linkedChildID(s,x.id,"episode",x.key,ep.Key)
  if ep.JellyfinID!=id||ep.SeasonID!=se.id{return nil,ErrOrigin}
  if _,ok:=out.childIndex[id];ok{return nil,ErrOrigin}
  out.childIndex[id]=childRef{index:len(out.episodes)}
  out.episodes=append(out.episodes,episodeItem{id:id,key:ep.Key,name:ep.Title,extension:ep.Extension,image:ep.Thumbnail,plot:ep.Plot,date:ep.Released,season:ep.Season,number:ep.Episode,ticks:ep.RuntimeTicks})
  se.count++;bySeason[ep.Season]=se
  out.cost+=512+int64(len(ep.Key)+len(ep.Title)+len(ep.Extension)+len(ep.Thumbnail)+len(ep.Plot)+len(ep.Released))
  if out.cost>b.budget.limit{return nil,ErrLimit}
 }
 for _,se:=range bySeason{out.seasons=append(out.seasons,se)}
 sort.Slice(out.seasons,func(i,j int)bool{return out.seasons[i].number<out.seasons[j].number})
 sort.Slice(out.episodes,func(i,j int)bool{a,c:=out.episodes[i],out.episodes[j];if a.season!=c.season{return a.season<c.season};if a.number!=c.number{return a.number<c.number};return a.id<c.id})
 for i,se:=range out.seasons{out.childIndex[se.id]=childRef{season:true,index:i}}
 for i,ep:=range out.episodes{out.childIndex[ep.id]=childRef{index:i}}
 return out,nil
}

// Original read-through semantics: current version and seven-day freshness;
// one paced fetch on demand, old same-version detail retained on temporary
// provider failure. No retained RAM detail catalogue in SQL mode.
func(b *Bridge) getSQLDetails(r *http.Request,s *session,x catalogItem)(*detailEntry,error){
 ctx,stop:=sqlContext(r.Context(),s);defer stop()
 store:=b.sqlCatalog.store
 source,id:=sqlUUID(s.scope),sqlUUID(x.id)
 read:=func()(*polyfiniptv.Details,time.Time,error){
  return store.ReadDetails(ctx,source,id,x.kind,x.key,x.modified)
 }
 fresh:=func(d *polyfiniptv.Details,at time.Time)bool{return d!=nil&&b.now().Sub(at)<polyfiniptv.DetailTTL}
 kept,at,e:=read();if e!=nil{return nil,sqlError(e)}
 if fresh(kept,at){return b.nativeDetails(s,x,kept,at)}
 gate:=b.details
 select{case gate.gate<-struct{}{}:defer func(){<-gate.gate}();case <-ctx.Done():return nil,ErrOrigin}
 kept,at,e=read();if e!=nil{return nil,sqlError(e)}
 if fresh(kept,at){return b.nativeDetails(s,x,kept,at)}
 if wait:=time.Until(gate.next);wait>0{
  timer:=time.NewTimer(wait);defer timer.Stop()
  select{case <-timer.C:case <-ctx.Done():return nil,ErrOrigin}
 }
 gate.next=time.Now().Add(time.Second)
 v,e:=b.sourceFor(s).details(ctx,s.account,x,func(parts ...string)string{return b.linkedChildID(s,x.id,parts...)},b.budget.limit)
 if errors.Is(e,ErrDenied){b.revokeScope(s);return nil,ErrDenied}
 if ctx.Err()!=nil||s.ctx.Err()!=nil{return nil,ErrDenied}
 if e!=nil{
  if kept!=nil{return b.nativeDetails(s,x,kept,at)}
  return nil,e
 }
 // Ensure the same current title/version still exists when committing.
 stored:=b.storedDetails(s,v);at=b.now().UTC()
 if e=store.SaveDetails(ctx,source,id,x.kind,x.key,x.modified,at,stored);e!=nil{return nil,sqlError(e)}
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 return b.nativeDetails(s,x,stored,at)
}
