package bridge

import (
 "context"
 "encoding/hex"
 "errors"
 "net/http"
 "strings"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfiniptv"
 "github.com/jackc/pgx/v5/pgtype"
)

// SQL production path: the existing bounded XML parser is transient.
// Its original Polyfin tables hold the only published guide generation.
func(b *Bridge) queueSQLGuide(s *session)<-chan struct{}{
 c:=b.sqlCatalog
 c.mu.Lock();defer c.mu.Unlock()
 if c.closed||s.ctx.Err()!=nil{return nil}
 if done:=c.guideJobs[s.scope];done!=nil{return done}
 done:=make(chan struct{});c.guideJobs[s.scope]=done;c.wg.Add(1)
 go func(){
  defer c.wg.Done()
  defer func(){c.mu.Lock();delete(c.guideJobs,s.scope);close(done);c.mu.Unlock()}()
  ctx,cancel:=context.WithTimeout(c.ctx,6*time.Minute);defer cancel()
  stop:=context.AfterFunc(s.ctx,cancel);defer stop()
  if e:=b.ensureSQL(ctx,s,true);e!=nil{return}
  select{case c.guideGate<-struct{}{}:defer func(){<-c.guideGate}();case <-ctx.Done():return}
  source:=sqlUUID(s.scope)
  st,e:=c.store.GuideState(ctx,source,b.now());if e!=nil||!st.Due{return}
  at:=b.now().UTC().Truncate(time.Microsecond)
  _,e=b.refreshAuthorization(ctx,s)
  if e==nil{
   var ids []string
   ids,e=c.store.GuideKeys(ctx,source)
   if e==nil{
    keys:=map[string]uint32{};byIndex:=map[uint32]string{}
    for i,k:=range ids{idx:=uint32(i+1);keys[k]=idx;byIndex[idx]=k}
    var v *guideSnapshot
    if len(keys)==0{e=errNoGuide}else{v,e=b.sourceFor(s).xmltv(ctx,s.account,keys,at,b.budget.limit)}
    noData:=errors.Is(e,errNoGuide)
    if noData{v=&guideSnapshot{keys:keys,from:at.Add(-guidePast),to:at.Add(guideAhead)};e=nil}
    if e==nil{
     _,e=b.refreshAuthorization(ctx,s)
     if e==nil&&ctx.Err()==nil{
      e=c.store.ReplaceGuide(ctx,source,at,v.from,v.to,ids,len(v.rows),func(i int)polyfiniptv.Programme{
       row:=v.rows[i];genres:=[]string{};if raw:=v.str(row.genres);raw!=""{genres=strings.Split(raw,"\x1f")}
       return polyfiniptv.Programme{XMLTVID:byIndex[row.channel],Starts:time.Unix(row.start,0).UTC(),Ends:time.Unix(row.end,0).UTC(),
        Title:v.str(row.title),Subtitle:v.str(row.subtitle),Description:v.str(row.description),Genres:genres}
      },noData)
     }
    }
   }
  }
  if errors.Is(e,ErrDenied){if ctx.Err()==nil{b.revokeScope(s)};return}
  if e!=nil&&!errors.Is(e,polyfiniptv.ErrStaleRefresh)&&ctx.Err()==nil{
   var retry retryOriginError;after:=time.Duration(0);if errors.As(e,&retry){after=retry.after}
   _=c.store.RecordGuideFailure(ctx,source,at,after)
  }
 }()
 return done
}
func(b *Bridge) ensureSQLGuide(ctx context.Context,s *session,wait bool)(polyfiniptv.GuideState,error){
 c:=b.sqlCatalog
 source:=sqlUUID(s.scope)
 if wait{if e:=b.ensureSQL(ctx,s,true);e!=nil{return polyfiniptv.GuideState{},e}}
 st,e:=c.store.GuideState(ctx,source,b.now());if e!=nil{return st,ErrOrigin}
 if st.Fetched{if st.Due{b.queueSQLGuide(s)};return st,nil}
 var done <-chan struct{}
 if st.Due{done=b.queueSQLGuide(s)}else{c.mu.Lock();done=c.guideJobs[s.scope];c.mu.Unlock()}
 if !wait{return st,nil}
 if done==nil{return st,ErrOrigin}
 select{case <-done:case <-ctx.Done():return st,ErrOrigin}
 if s.ctx.Err()!=nil{return st,ErrDenied}
 st,e=c.store.GuideState(ctx,source,b.now())
 if e!=nil||!st.Fetched{return st,ErrOrigin}
 return st,nil
}

func sqlGuideQuery(f guideFilter,recommended bool,start,limit int)polyfiniptv.GuideQuery{
 q:=f.q
 out:=polyfiniptv.GuideQuery{Search:q.SearchTerm,MinStart:f.minStart,MaxStart:f.maxStart,MinEnd:f.minEnd,MaxEnd:f.maxEnd,Now:time.Unix(f.now,0).UTC(),
  Airing:q.IsAiring,Aired:q.HasAired,Recommended:recommended,Desc:len(q.SortOrder)==1&&strings.EqualFold(q.SortOrder[0],"Descending"),Start:start,Limit:limit}
 if len(q.ChannelIds)>0{out.ChannelIDs=[]pgtype.UUID{};for _,id:=range q.ChannelIds{out.ChannelIDs=append(out.ChannelIDs,sqlUUID(id))}}
 for _,g:=range q.Genres{out.Genres=append(out.Genres,strings.ToLower(g))}
 for _,flag:=range []struct{value *bool;genres []string}{
  {q.IsMovie,[]string{"movie","movies","film","filme","filmes","cinema"}},
  {q.IsSeries,[]string{"series","série","séries","serie","tv series","soap","soap opera"}},
  {q.IsNews,[]string{"news","notícias","noticias","informação","information","current affairs"}},
  {q.IsKids,[]string{"children","kids","childrens","infantil","crianças","children's"}},
  {q.IsSports,[]string{"sport","sports","desporto","desportos","esporte","football","futebol"}},
 }{if flag.value!=nil{out.Flags=append(out.Flags,polyfiniptv.GuideFlag{Genres:flag.genres,Value:*flag.value})}}
 return out
}

// Reuse the same native programme DTO and keyed identity without holding
// an entire schedule in RAM. The tiny projection lives for this row only.
func(b *Bridge) sqlProgrammeDTO(s *session,p polyfiniptv.GuideProgramme)map[string]any{
 v:=&guideSnapshot{}
 var arena strings.Builder
 put:=func(value string)textRef{r:=textRef{uint32(arena.Len()),uint32(len(value))};arena.WriteString(value);return r}
 row:=guideRecord{start:p.Starts.Unix(),end:p.Ends.Unix(),title:put(p.Title),subtitle:put(p.Subtitle),description:put(p.Description)}
 v.arena=arena.String()
 return b.programDTO(s,v,row,guideChannel{hex.EncodeToString(p.ChannelID.Bytes[:]),p.ChannelName,p.ChannelNumber,p.ChannelImage},p.Genres,genreFlags(p.Genres))
}

func(b *Bridge) sqlPrograms(w http.ResponseWriter,r *http.Request,s *session,f guideFilter,recommended bool){
 ctx,stop:=sqlContext(r.Context(),s);defer stop()
 q:=f.q
 start,limit:=0,20000;if recommended{limit=20}
 if q.StartIndex!=nil{start=*q.StartIndex};if q.Limit!=nil{limit=*q.Limit}
 kept:=recommended&&q.IsAiring!=nil&&*q.IsAiring
 if !kept{if !b.waitGuideRequest(w,r,s){return};defer func(){<-b.guide.requests}()}
 st,e:=b.ensureSQLGuide(ctx,s,!kept)
 if e!=nil{catalogFailure(w,e);return}
 if !st.Fetched{
  if s.ctx.Err()!=nil{w.WriteHeader(401);return}
  writeJSON(w,200,result([]map[string]any{},0,start));return
 }
 for _,at:=range []time.Time{f.minStart,f.maxStart,f.minEnd,f.maxEnd}{
  if !at.IsZero()&&(at.Before(st.From)||at.After(st.To.Add(time.Minute))){w.WriteHeader(400);return}
 }
 rows,n,e:=b.sqlCatalog.store.GuideProgrammes(ctx,sqlUUID(s.scope),sqlGuideQuery(f,recommended,start,limit))
 if e!=nil{catalogFailure(w,sqlError(e));return}
 if q.Limit==nil&&!recommended&&n-start>limit{w.WriteHeader(503);return}
 out:=make([]map[string]any,0,len(rows));for _,p:=range rows{out=append(out,b.sqlProgrammeDTO(s,p))}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,result(out,n,start))
}
func(b *Bridge) resolveSQLProgram(r *http.Request,s *session,id string)(map[string]any,catalogItem,bool,error){
 ctx,stop:=sqlContext(r.Context(),s);defer stop()
 if e:=b.ensureSQL(ctx,s,true);e!=nil{return nil,catalogItem{},false,e}
 channel,ok,e:=b.sqlLinked(ctx,s,"TvChannel",id[2:16])
 if e!=nil{return nil,catalogItem{},false,e};if !ok{return nil,catalogItem{},false,errNotFound}
 if _,e=b.ensureSQLGuide(ctx,s,true);e!=nil{return nil,catalogItem{},false,e}
 q:=polyfiniptv.GuideQuery{ChannelIDs:[]pgtype.UUID{sqlUUID(channel.id)},Limit:1000}
 for {
  rows,n,e:=b.sqlCatalog.store.GuideProgrammes(ctx,sqlUUID(s.scope),q);if e!=nil{return nil,catalogItem{},false,sqlError(e)}
  for _,p:=range rows{
   row:=guideRecord{start:p.Starts.Unix(),end:p.Ends.Unix()}
   if b.guideID(s,channel.id,row,p.Title)!=id{continue}
   if s.ctx.Err()!=nil{return nil,catalogItem{},false,ErrDenied}
   now:=b.now().Unix()
   return b.sqlProgrammeDTO(s,p),channel,row.start<=now&&row.end>now,nil
  }
  q.Start+=len(rows);if len(rows)==0||q.Start>=n{break}
 }
 return nil,catalogItem{},false,errNotFound
}
