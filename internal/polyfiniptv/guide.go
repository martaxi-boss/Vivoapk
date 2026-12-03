// Polyfin v0.100.1 internal/library/guide.go, MIT.
// Original guide/channel/programme generations, CopyFrom, mapping rows,
// retry and generation cleanup are retained. The source has only one
// authorized Xtream guide and uses exact provider EPG identifiers.
package polyfiniptv

import (
 "context"
 "encoding/hex"
 "errors"
 "fmt"
 "slices"
 "strconv"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
)

type GuideState struct{Fetched,Due bool;From,To time.Time}
func(s *Store) GuideState(ctx context.Context,source pgtype.UUID,now time.Time)(GuideState,error){
 if !validScope(source){return GuideState{},errors.New("invalid source")}
 var checked,retry,fetched,from,to *time.Time
 e:=s.db.QueryRow(ctx,`SELECT checked_at,next_try_at,fetched_at,window_from,window_to FROM live_guides
 WHERE addon_id=$1 AND catalog_type='tv' AND catalog_id='live'`,source).Scan(&checked,&retry,&fetched,&from,&to)
 if errors.Is(e,pgx.ErrNoRows){return GuideState{Due:true},nil}
 if e!=nil{return GuideState{},e}
 st:=GuideState{Due:Due(checked,retry,RefreshInterval,now)}
 if fetched!=nil&&from!=nil&&to!=nil&&now.Before(*to){st.Fetched=true;st.From=*from;st.To=*to}
 return st,nil
}

const guideKeyQuery=`SELECT DISTINCT btrim(l.guide_id) `+channelJoins+`
 JOIN iptv_entries e ON e.addon_id=l.addon_id AND e.key=l.id
 WHERE l.addon_id=$1 AND i.live_tv AND i.channel_mode='original' AND btrim(l.guide_id)<>'' AND `+shownSQL+` ORDER BY 1`
func guideKeysSQL(ctx context.Context,db queryer,source pgtype.UUID)([]string,error){
 rows,e:=db.Query(ctx,guideKeyQuery,source);if e!=nil{return nil,e}
 list,e:=pgx.CollectRows(rows,pgx.RowTo[string])
 if e!=nil{return nil,e}
 var cost int
 for _,k:=range list{cost+=len(k)+96}
 if len(list)>100000||cost>8<<20{return nil,ErrWholeLiveLimit}
 if list==nil{list=[]string{}}
 return list,nil
}
func(s *Store) GuideKeys(ctx context.Context,source pgtype.UUID)([]string,error){
 if !validScope(source){return nil,errors.New("invalid source")}
 return guideKeysSQL(ctx,s.db,source)
}
func guideID(source pgtype.UUID)pgtype.UUID{return libraryItemID("vivoapk-guide:"+hex.EncodeToString(source.Bytes[:]))}

func lockGuide(ctx context.Context,tx pgx.Tx,source pgtype.UUID)(pgtype.UUID,int,*time.Time,int,int,error){
 var present int
 e:=tx.QueryRow(ctx,"SELECT 1 FROM iptv_sources WHERE addon_id=$1 AND fetched_at IS NOT NULL FOR UPDATE",source).Scan(&present)
 if e!=nil{return pgtype.UUID{},0,nil,0,0,e}
 id:=guideID(source)
 if _,e=tx.Exec(ctx,`INSERT INTO live_guides(id,addon_id,catalog_type,catalog_id,position,url)
 VALUES($1,$2,'tv','live',1,'') ON CONFLICT(addon_id,catalog_type,catalog_id) DO NOTHING`,id,source);e!=nil{return id,0,nil,0,0,e}
 var generation,failures,programmes int
 var checked *time.Time
 e=tx.QueryRow(ctx,`SELECT id,generation,checked_at,failures,programmes FROM live_guides WHERE addon_id=$1
 AND catalog_type='tv' AND catalog_id='live' FOR UPDATE`,source).Scan(&id,&generation,&checked,&failures,&programmes)
 return id,generation,checked,failures,programmes,e
}
func guideFailure(ctx context.Context,tx pgx.Tx,id pgtype.UUID,at time.Time,failures int,after time.Duration,code string)error{
 next:=at.Add(Backoff(failures+1,RefreshInterval,after))
 _,e:=tx.Exec(ctx,"UPDATE live_guides SET checked_at=$2,error=$3,failures=failures+1,next_try_at=$4 WHERE id=$1",id,at,code,next)
 return e
}
func(s *Store) RecordGuideFailure(ctx context.Context,source pgtype.UUID,at time.Time,after time.Duration)error{
 if !validScope(source)||at.IsZero(){return errors.New("invalid guide source")}
 return pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  id,_,checked,failures,_,e:=lockGuide(ctx,tx,source);if e!=nil{return e}
  if checked!=nil&&!at.After(*checked){return ErrStaleRefresh}
  return guideFailure(ctx,tx,id,at,failures,after,"unreachable")
 })
}

type Programme struct{
 XMLTVID string
 Starts,Ends time.Time
 Title,Subtitle,Description string
 Genres []string
}

// Update guide mapping for current line-up. The same source-row lock is
// used by the catalogue and guide writers. No orphaned programme survives
// removal of its exact authorized guide key.
func syncGuideMappings(ctx context.Context,tx pgx.Tx,source pgtype.UUID,at time.Time)error{
 var id pgtype.UUID;var generation int
 e:=tx.QueryRow(ctx,"SELECT id,generation FROM live_guides WHERE addon_id=$1 AND catalog_type='tv' AND catalog_id='live'",source).Scan(&id,&generation)
 if errors.Is(e,pgx.ErrNoRows){return nil};if e!=nil{return e}
 keys,e:=guideKeysSQL(ctx,tx,source);if e!=nil{return e}
 for _,table:=range []string{"live_guide_programmes","live_guide_channels"}{
  if _,e=tx.Exec(ctx,"DELETE FROM "+table+" WHERE guide_id=$1 AND (generation<>$2 OR NOT(xmltv_id=ANY($3::text[])))",id,generation,keys);e!=nil{return e}
 }
 if _,e=tx.Exec(ctx,"DELETE FROM live_guide_maps WHERE addon_id=$1 AND catalog_type='tv' AND catalog_id='live'",source);e!=nil{return e}
 if _,e=tx.Exec(ctx,`INSERT INTO live_guide_maps(addon_id,catalog_type,catalog_id,channel_id,guide_id,xmltv_id,manual)
 SELECT l.addon_id,'tv','live',l.item_id,$2,ch.xmltv_id,false `+channelJoins+`
 JOIN live_guide_channels ch ON ch.guide_id=$2 AND ch.generation=$3 AND ch.xmltv_id=btrim(l.guide_id)
 WHERE l.addon_id=$1 AND i.live_tv AND `+shownSQL,source,id,generation);e!=nil{return e}
 // A newly authorized key needs a guide refresh even when the last
 // generation is less than twelve hours old.
 _,e=tx.Exec(ctx,`UPDATE live_guides SET
 channels=(SELECT count(*) FROM live_guide_channels WHERE guide_id=$1 AND generation=$2),
 programmes=(SELECT count(*) FROM live_guide_programmes WHERE guide_id=$1 AND generation=$2),
 next_try_at=CASE WHEN EXISTS(SELECT 1 FROM unnest($3::text[]) k WHERE NOT EXISTS(
 SELECT 1 FROM live_guide_channels ch WHERE ch.guide_id=$1 AND ch.generation=$2 AND ch.xmltv_id=k)) THEN $4 ELSE next_try_at END
 WHERE id=$1`,id,generation,keys,at)
 return e
}

// Like Polyfin, copy an unpublished generation, atomically publish it,
// then remove older generations. Exact keys are rechecked after import.
// If a previously populated provider guide unexpectedly comes back empty,
// keep its valid generation and retry, as in migration 0267.
func(s *Store) ReplaceGuide(ctx context.Context,source pgtype.UUID,at,from,to time.Time,keys []string,count int,programme func(int)Programme,noData bool)error{
 if !validScope(source)||at.IsZero()||!to.After(from)||count<0||count>500000||programme==nil{return errors.New("invalid guide")}
 keys=append([]string{},keys...);slices.Sort(keys)
 return pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  id,generation,checked,failures,prior,e:=lockGuide(ctx,tx,source);if e!=nil{return e}
  if checked!=nil&&!at.After(*checked){return ErrStaleRefresh}
  current,e:=guideKeysSQL(ctx,tx,source);if e!=nil{return e}
  if !slices.Equal(keys,current){return ErrStaleRefresh}
  if count==0&&prior>0{return guideFailure(ctx,tx,id,at,failures,0,"empty")}
  generation++
  if _,e=tx.CopyFrom(ctx,pgx.Identifier{"live_guide_channels"},[]string{"guide_id","generation","xmltv_id","names","icon","search"},
   pgx.CopyFromSlice(len(keys),func(i int)([]any,error){return []any{id,generation,keys[i],[]string{},"",Fold(keys[i])},nil}));e!=nil{return e}
  allowed:=make(map[string]bool,len(keys));for _,key:=range keys{allowed[key]=true}
  if _,e=tx.CopyFrom(ctx,pgx.Identifier{"live_guide_programmes"},[]string{"guide_id","generation","xmltv_id","starts_at","ends_at","title","subtitle","description","categories","search"},
   pgx.CopyFromSlice(count,func(i int)([]any,error){
    p:=programme(i);if !allowed[p.XMLTVID]||p.Title==""||!p.Ends.After(p.Starts)||!p.Ends.After(from)||!p.Starts.Before(to){return nil,errors.New("invalid programme")}
    if p.Genres==nil{p.Genres=[]string{}}
    return []any{id,generation,p.XMLTVID,p.Starts,p.Ends,p.Title,p.Subtitle,p.Description,p.Genres,Fold(p.Title)},nil
   }));e!=nil{return e}
  var retry *time.Time
  if noData||count==0{next:=at.Add(5*time.Minute);retry=&next}
  if _,e=tx.Exec(ctx,`UPDATE live_guides SET generation=$2,checked_at=$3,fetched_at=$3,error='',channels=$4,programmes=$5,
 failures=0,next_try_at=$6,window_from=$7,window_to=$8 WHERE id=$1`,id,generation,at,len(keys),count,retry,from,to);e!=nil{return e}
  return syncGuideMappings(ctx,tx,source,at)
 })
}

type GuideFlag struct{Genres []string;Value bool}
type GuideQuery struct{
 ChannelIDs []pgtype.UUID
 Genres []string
 Flags []GuideFlag
 Search string
 MinStart,MaxStart,MinEnd,MaxEnd time.Time
 Now time.Time
 Airing,Aired *bool
 Recommended,Desc bool
 Start,Limit int
}
type GuideProgramme struct{
 ChannelID pgtype.UUID
 ChannelName,ChannelNumber,ChannelImage string
 Programme
}

// Original generation join (guide.go guidePrograms) plus scope and
// native Jellyfin channel identity. No stale mapping or other source can
// enter the result. Select twins only after authorized channel filtering.
func programmeQuery(source pgtype.UUID,q GuideQuery)(string,string,[]any){
 args:=[]any{source}
 bind:=func(v any)string{args=append(args,v);return "$"+strconv.Itoa(len(args))}
 mapped:=`WITH mapped AS (
 SELECT e.jellyfin_id AS channel_id,coalesce(l.name,l.provider_name) AS channel_name,
 coalesce(nullif(CASE WHEN l.number IS NULL AND i.numbering='provider' THEN l.provider_guide_number ELSE '' END,''),
 l.number::text,CASE WHEN i.numbering='provider' THEN l.provider_number::text END,'') AS channel_number,
 coalesce(l.logo,l.provider_logo) AS channel_image,m.guide_id,m.xmltv_id,c.position,l.sort
 `+channelJoins+`
 JOIN iptv_entries e ON e.addon_id=l.addon_id AND e.key=l.id
 JOIN live_guide_maps m ON m.addon_id=l.addon_id AND m.channel_id=l.item_id AND m.catalog_type='tv' AND m.catalog_id='live'
 WHERE l.addon_id=$1 AND e.jellyfin_id IS NOT NULL AND i.live_tv AND i.channel_mode='original' AND `+shownSQL
 if q.ChannelIDs!=nil{mapped+=" AND e.jellyfin_id=ANY("+bind(q.ChannelIDs)+"::uuid[])"}
 mapped+="), chosen AS ("
 if q.Recommended{mapped+="SELECT DISTINCT ON(guide_id,xmltv_id) * FROM mapped ORDER BY guide_id,xmltv_id,position,sort,channel_id"}else{mapped+="SELECT * FROM mapped"}
 mapped+=")"
 from:=` FROM chosen c JOIN live_guides g ON g.id=c.guide_id AND g.addon_id=$1
 JOIN live_guide_programmes p ON p.guide_id=g.id AND p.generation=g.generation AND p.xmltv_id=c.xmltv_id WHERE true`
 for _,v:=range []struct{col string;at time.Time}{{"p.starts_at>=",q.MinStart},{"p.starts_at<=",q.MaxStart},{"p.ends_at>=",q.MinEnd},{"p.ends_at<=",q.MaxEnd}}{
  if !v.at.IsZero(){from+=" AND "+v.col+bind(v.at)}
 }
 if q.Airing!=nil{n:=bind(q.Now);cond:="(p.starts_at<="+n+" AND p.ends_at>"+n+")";if !*q.Airing{cond="NOT "+cond};from+=" AND "+cond}
 if q.Aired!=nil{op:="<=";if !*q.Aired{op=">"};from+=" AND p.ends_at"+op+bind(q.Now)}
 if q.Search!=""{from+=" AND p.search LIKE "+bind(likePattern(q.Search))}
 if len(q.Genres)>0{from+=" AND EXISTS(SELECT 1 FROM unnest(p.categories) tag WHERE lower(tag)=ANY("+bind(q.Genres)+"::text[]))"}
 for _,flag:=range q.Flags{
  cond:="EXISTS(SELECT 1 FROM unnest(p.categories) tag WHERE lower(btrim(tag))=ANY("+bind(flag.Genres)+"::text[]))"
  if !flag.Value{cond="NOT "+cond};from+=" AND "+cond
 }
 return mapped,from,args
}

func(s *Store) GuideProgrammes(ctx context.Context,source pgtype.UUID,q GuideQuery)([]GuideProgramme,int,error){
 if !validScope(source)||q.Start<0||q.Limit<0||q.Limit>20000{return nil,0,errors.New("invalid guide query")}
 tx,e:=s.db.BeginTx(ctx,pgx.TxOptions{IsoLevel:pgx.RepeatableRead,AccessMode:pgx.ReadOnly});if e!=nil{return nil,0,e};defer tx.Rollback(ctx)
 mapped,from,args:=programmeQuery(source,q)
 var total int
 if e=tx.QueryRow(ctx,mapped+" SELECT count(*)"+from,args...).Scan(&total);e!=nil{return nil,0,e}
 out:=[]GuideProgramme{}
 if q.Limit>0&&q.Start<total{
  direction:=" ASC";if q.Desc{direction=" DESC"}
  order:=" ORDER BY p.starts_at"+direction+",c.position"+direction+",c.sort"+direction+",p.ends_at"+direction+",p.title"+direction+",c.channel_id"+direction
  args=append(args,q.Limit,q.Start)
  rows,e:=tx.Query(ctx,mapped+` SELECT c.channel_id,c.channel_name,c.channel_number,c.channel_image,p.xmltv_id,
   p.starts_at,p.ends_at,p.title,p.subtitle,p.description,p.categories`+from+order+fmt.Sprintf(" LIMIT $%d OFFSET $%d",len(args)-1,len(args)),args...)
  if e!=nil{return nil,0,e}
  out,e=pgx.CollectRows(rows,func(row pgx.CollectableRow)(GuideProgramme,error){
   var p GuideProgramme
   e:=row.Scan(&p.ChannelID,&p.ChannelName,&p.ChannelNumber,&p.ChannelImage,&p.XMLTVID,&p.Starts,&p.Ends,&p.Title,&p.Subtitle,&p.Description,&p.Genres)
   return p,e
  })
  if e!=nil{return nil,0,e}
 }
 if e=tx.Commit(ctx);e!=nil{return nil,0,e}
 return out,total,nil
}
