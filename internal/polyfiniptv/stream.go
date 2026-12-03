package polyfiniptv

import (
 "context"
 "errors"
 "fmt"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
)

// Adapt the original Polyfin storeTitles/storeList COPY row encoders to
// bounded batches in connection-private PostgreSQL staging tables. Only
// a complete authorized generation is published. The old generation
// remains readable throughout the network import, even by other clients.
// No temporary files containing provider responses or second permanent catalog.
const importBatchRows = 2048
const importBatchBytes = 4 << 20

type SnapshotCounts struct{Movies,Series,Channels int}
type StreamCatalog func(kind string, add func(Title, Entry) error) error

func(s *Store) ReplaceAuthorizedStream(ctx context.Context, source pgtype.UUID, at time.Time, fetch StreamCatalog, authorize func(context.Context)(*time.Time,error))(SnapshotCounts,error){
 var counts SnapshotCounts
 if !validScope(source)||at.IsZero()||fetch==nil||authorize==nil{return counts,errors.New("invalid authorized stream")}
 e:=pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  // Temp tables are private to the pooled connection and dropped on
  // commit or rollback; no DDL on shared or legacy tables.
  if _,e:=tx.Exec(ctx,"CREATE TEMP TABLE vivoapk_import_titles (LIKE iptv_titles INCLUDING DEFAULTS) ON COMMIT DROP");e!=nil{return fmt.Errorf("stage titles: %w",e)}
  if _,e:=tx.Exec(ctx,"CREATE TEMP TABLE vivoapk_import_entries (LIKE iptv_entries INCLUDING DEFAULTS) ON COMMIT DROP");e!=nil{return fmt.Errorf("stage entries: %w",e)}
  for _,typ:=range []string{"movie","series","live"}{
   titles:=make([]Title,0,importBatchRows);entries:=make([]Entry,0,importBatchRows)
   offset,bytes:=0,0
   seen:=map[string]bool{}
   keys:=map[string]bool{}
   flush:=func()error{
    var e error
    if len(titles)>0{
     e=copyTitleRows(ctx,tx,pgx.Identifier{"pg_temp","vivoapk_import_titles"},source,typ,titles,offset)
     offset+=len(titles);clear(titles);titles=titles[:0]
    }else if len(entries)>0{
     e=copyEntryRows(ctx,tx,pgx.Identifier{"pg_temp","vivoapk_import_entries"},source,entries,offset,keys)
     offset+=len(entries);clear(entries);entries=entries[:0]
    }
    bytes=0
    return e
   }
   e:=fetch(typ,func(t Title,entry Entry)error{
    if ctx.Err()!=nil{return ctx.Err()}
    if typ=="live"{
     if !validScope(entry.JellyfinID)||entry.ID==""||entry.Name==""||len(entry.ID)>128||strings.ContainsRune(entry.ID,0)||entry.Number<0||entry.Catchup.Type!=""&&entry.Catchup.Type!="xc"||entry.Catchup.Days<0||entry.Catchup.Days>365{return errors.New("invalid staged live entry")}
     if seen[entry.ID]{return nil}
     if len(seen)>=maxChannels{return errors.New("original live count exceeded")}
     seen[entry.ID]=true
     entries=append(entries,entry)
     bytes+=384+len(entry.ID)+len(entry.Name)+len(entry.Group)+len(entry.Logo)+len(entry.GuideID)+len(entry.GuideNumber)
    }else{
     if !validScope(t.JellyfinID)||t.Key==""||t.Name==""||t.URL!=""||len(t.Headers)!=0||t.Type!=typ{return errors.New("invalid staged title")}
     if seen[t.Key]{return nil}
     if len(seen)>=400000{return errors.New("original title count exceeded")}
     seen[t.Key]=true
     titles=append(titles,t)
     bytes+=384+len(t.Key)+len(t.Name)+len(t.Category)+len(t.Poster)+len(t.Extension)+len(t.Version)
    }
    if len(titles)+len(entries)>=importBatchRows||bytes>=importBatchBytes{return flush()}
    return nil
   })
   if e!=nil{return fmt.Errorf("download %s: %w",typ,e)}
   if e=flush();e!=nil{return fmt.Errorf("copy %s: %w",typ,e)}
   switch typ{case "movie":counts.Movies=offset;case "series":counts.Series=offset;case "live":counts.Channels=offset}
  }
  expiry,e:=authorize(ctx)
  if e!=nil{return e}
  if ctx.Err()!=nil{return ctx.Err()}
  if expiry!=nil&&!at.Before(*expiry){return errors.New("expired snapshot")}
  last,_,e:=lockSource(ctx,tx,source);if e!=nil{return e}
  if last!=nil&&!at.After(*last){return ErrStaleRefresh}
  // Apply the original replacement/pruning semantics only after all
  // provider lists completed and authorization was rechecked.
  for _,q:=range []string{
   "DELETE FROM iptv_titles WHERE addon_id=$1",
   "INSERT INTO iptv_titles SELECT * FROM pg_temp.vivoapk_import_titles WHERE addon_id=$1",
   "DELETE FROM iptv_episodes WHERE addon_id=$1",
   "DELETE FROM iptv_details d WHERE addon_id=$1 AND NOT EXISTS (SELECT 1 FROM iptv_titles t WHERE t.addon_id=d.addon_id AND t.type=d.type AND t.key=d.key)",
   "DELETE FROM iptv_entries WHERE addon_id=$1",
   "INSERT INTO iptv_entries SELECT * FROM pg_temp.vivoapk_import_entries WHERE addon_id=$1",
  }{
   if _,e=tx.Exec(ctx,q,source);e!=nil{return fmt.Errorf("publish catalog: %w",e)}
  }
  options,e:=loadOptions(ctx,tx,source);if e!=nil{return e}
  if e=reconcileLineup(ctx,tx,source,at,options);e!=nil{return fmt.Errorf("reconcile lineup: %w",e)}
  if e=syncGuideMappings(ctx,tx,source,at);e!=nil{return fmt.Errorf("reconcile guide: %w",e)}
  if ctx.Err()!=nil{return ctx.Err()}
  _,e=tx.Exec(ctx,"UPDATE iptv_sources SET checked_at=$2,fetched_at=$2,error='',failures=0,next_try_at=NULL,authorized_until=$3 WHERE addon_id=$1",source,at,expiry)
  return e
 })
 if e!=nil{return SnapshotCounts{},e}
 return counts,nil
}
