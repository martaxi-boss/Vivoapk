package polyfiniptv

import (
 "context"
 "errors"
 "fmt"
 "slices"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
)

// Polyfin v0.100.1 internal/library/guide.go writes programme rows as
// they are read (maxGuideProgrammes 3M). VivoAPK uses a connection-private
// staging generation so a failed provider response never publishes partial
// schedules or retains an entire guide in the media RAM budget.
const maxGuideProgrammes=3_000_000
const guideBatchRows=1024
const guideBatchBytes=4<<20
type GuideStream func(add func(Programme)error)(bool,error)

func(s *Store) ReplaceGuideStream(ctx context.Context,source pgtype.UUID,at,from,to time.Time,keys []string,fetch GuideStream,authorize func(context.Context)error)(int,error){
 if !validScope(source)||at.IsZero()||!to.After(from)||fetch==nil||authorize==nil{return 0,errors.New("invalid guide")}
 keys=append([]string{},keys...);slices.Sort(keys)
 count:=0
 e:=pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  id:=guideID(source)
  if _,e:=tx.Exec(ctx,"CREATE TEMP TABLE vivoapk_import_guide (LIKE live_guide_programmes INCLUDING DEFAULTS) ON COMMIT DROP");e!=nil{return fmt.Errorf("guide staging: %w",e)}
  allowed:=make(map[string]bool,len(keys));for _,key:=range keys{allowed[key]=true}
  rows:=make([][]any,0,guideBatchRows)
  bytes:=0
  columns:=[]string{"guide_id","generation","xmltv_id","starts_at","ends_at","title","subtitle","description","categories","search"}
  flush:=func()error{
   if len(rows)==0{return nil}
   _,e:=tx.CopyFrom(ctx,pgx.Identifier{"pg_temp","vivoapk_import_guide"},columns,pgx.CopyFromRows(rows))
   clear(rows);rows=rows[:0];bytes=0
   return e
  }
  noData,e:=fetch(func(p Programme)error{
   if ctx.Err()!=nil{return ctx.Err()}
   if !allowed[p.XMLTVID]||p.Title==""||!p.Ends.After(p.Starts)||!p.Ends.After(from)||!p.Starts.Before(to){return errors.New("invalid programme")}
   if count>=maxGuideProgrammes{return errors.New("guide programme capacity")}
   if p.Genres==nil{p.Genres=[]string{}}
   rows=append(rows,[]any{id,0,p.XMLTVID,p.Starts,p.Ends,p.Title,p.Subtitle,p.Description,p.Genres,Fold(p.Title)})
   count++
   bytes+=256+len(p.XMLTVID)+len(p.Title)+len(p.Subtitle)+len(p.Description)
   for _,g:=range p.Genres{bytes+=len(g)+32}
   if len(rows)>=guideBatchRows||bytes>=guideBatchBytes{return flush()}
   return nil
  })
  if e!=nil{return e}
  if e=flush();e!=nil{return e}
  if e=authorize(ctx);e!=nil{return e}
  if ctx.Err()!=nil{return ctx.Err()}
  locked,generation,checked,failures,prior,e:=lockGuide(ctx,tx,source);if e!=nil{return e}
  if checked!=nil&&!at.After(*checked){return ErrStaleRefresh}
  current,e:=guideKeysSQL(ctx,tx,source);if e!=nil{return e}
  if !slices.Equal(keys,current){return ErrStaleRefresh}
  if count==0&&prior>0{return guideFailure(ctx,tx,locked,at,failures,0,"empty")}
  generation++
  if _,e=tx.CopyFrom(ctx,pgx.Identifier{"live_guide_channels"},[]string{"guide_id","generation","xmltv_id","names","icon","search"},
   pgx.CopyFromSlice(len(keys),func(i int)([]any,error){return []any{locked,generation,keys[i],[]string{},"",Fold(keys[i])},nil}));e!=nil{return e}
  // Preserve the original event identity. DISTINCT ON removes repeated
  // XMLTV events without requiring the entire programme set in RAM.
  tag,e:=tx.Exec(ctx,`INSERT INTO live_guide_programmes(guide_id,generation,xmltv_id,starts_at,ends_at,title,subtitle,description,categories,search)
  SELECT $1,$2,xmltv_id,starts_at,ends_at,title,subtitle,description,categories,search FROM (
   SELECT DISTINCT ON(xmltv_id,starts_at,ends_at,title) xmltv_id,starts_at,ends_at,title,subtitle,description,categories,search
   FROM pg_temp.vivoapk_import_guide ORDER BY xmltv_id,starts_at,ends_at,title,length(description) DESC
  ) p`,locked,generation)
  if e!=nil{return e}
  count=int(tag.RowsAffected())
  var retry *time.Time
  if noData||count==0{next:=at.Add(5*time.Minute);retry=&next}
  if _,e=tx.Exec(ctx,`UPDATE live_guides SET generation=$2,checked_at=$3,fetched_at=$3,error='',channels=$4,programmes=$5,
 failures=0,next_try_at=$6,window_from=$7,window_to=$8 WHERE id=$1`,locked,generation,at,len(keys),count,retry,from,to);e!=nil{return e}
  return syncGuideMappings(ctx,tx,source,at)
 })
 if e!=nil{return 0,e}
 return count,nil
}
