package polyfiniptv

import (
 "context"
 _ "embed"
 "errors"
 "fmt"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
 "github.com/jackc/pgx/v5/pgxpool"
)

// This migration component is not wired into the live bridge yet. Only the
// authenticated adapter may derive a scope and submit complete Xtream lists.
// It must never accept a source identifier directly from an HTTP client.
const RefreshInterval = 12 * time.Hour

//go:embed schema.sql
var schema string

//go:embed schema_live.sql
var schemaLive string

//go:embed schema_jellyfin.sql
var schemaJellyfin string

//go:embed schema_guide.sql
var schemaGuide string

type Store struct { db *pgxpool.Pool }
func NewStore(db *pgxpool.Pool) *Store { return &Store{db:db} }

type queryer interface {
 Query(context.Context,string,...any)(pgx.Rows,error)
 QueryRow(context.Context,string,...any) pgx.Row
}
type queryService struct { db queryer }

// Init creates only the original IPTV VOD/live schema in an explicitly
// provisioned dedicated schema. It refuses to modify a different schema.
func (s *Store) Init(ctx context.Context) error {
 return pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  var current string
  if e:=tx.QueryRow(ctx,"SELECT current_schema()").Scan(&current);e!=nil{return e}
  if current!="vivoapk_catalog"{return errors.New("dedicated catalog schema required")}
  if _,e:=tx.Exec(ctx,"SELECT pg_advisory_xact_lock(76824303120301)");e!=nil{return e}
  if _,e:=tx.Exec(ctx,"CREATE TABLE IF NOT EXISTS catalog_schema_version (version integer PRIMARY KEY CHECK (version=1))");e!=nil{return e}
  var count,version int
  if e:=tx.QueryRow(ctx,"SELECT count(*),coalesce(max(version),0) FROM catalog_schema_version").Scan(&count,&version);e!=nil{return e}
  if count!=version||version>4{return errors.New("unknown catalog schema version")}
  if version==0{
   if _,e:=tx.Exec(ctx,schema);e!=nil{return e}
   if _,e:=tx.Exec(ctx,"INSERT INTO catalog_schema_version(version) VALUES(1)");e!=nil{return e}
   version=1
  }
  if version==1{
   if _,e:=tx.Exec(ctx,schemaLive);e!=nil{return e}
   if _,e:=tx.Exec(ctx,"ALTER TABLE catalog_schema_version DROP CONSTRAINT catalog_schema_version_version_check, ADD CONSTRAINT catalog_schema_version_version_check CHECK (version BETWEEN 1 AND 2)");e!=nil{return e}
   if _,e:=tx.Exec(ctx,"INSERT INTO catalog_schema_version(version) VALUES(2)");e!=nil{return e}
   version=2
  }
  if version==2{
   if _,e:=tx.Exec(ctx,schemaJellyfin);e!=nil{return e}
   if _,e:=tx.Exec(ctx,"ALTER TABLE catalog_schema_version DROP CONSTRAINT catalog_schema_version_version_check, ADD CONSTRAINT catalog_schema_version_version_check CHECK (version BETWEEN 1 AND 3)");e!=nil{return e}
   if _,e:=tx.Exec(ctx,"INSERT INTO catalog_schema_version(version) VALUES(3)");e!=nil{return e}
   version=3
  }
  if version==3{
   if _,e:=tx.Exec(ctx,schemaGuide);e!=nil{return e}
   if _,e:=tx.Exec(ctx,"ALTER TABLE catalog_schema_version DROP CONSTRAINT catalog_schema_version_version_check, ADD CONSTRAINT catalog_schema_version_version_check CHECK (version BETWEEN 1 AND 4)");e!=nil{return e}
   if _,e:=tx.Exec(ctx,"INSERT INTO catalog_schema_version(version) VALUES(4)");e!=nil{return e}
  }
  return nil
 })
}

func validScope(source pgtype.UUID)bool{return source.Valid && source.Bytes!=[16]byte{}}
func validTitles(titles []Title)bool{
 if titles==nil||len(titles)>400000{return false}
 for _,t:=range titles{
  // Xtream listing entries carry keys, not provider media URLs or headers.
  // Never persist credentials from M3U addresses or HTTP headers here.
  if t.Key==""||t.Name==""||t.URL!=""||len(t.Headers)!=0{return false}
 }
 return true
}
func lockSource(ctx context.Context,tx pgx.Tx,source pgtype.UUID)(*time.Time,int,error){
 if _,e:=tx.Exec(ctx,"INSERT INTO iptv_sources(addon_id) VALUES($1) ON CONFLICT DO NOTHING",source);e!=nil{return nil,0,e}
 var checked *time.Time
 var failures int
 e:=tx.QueryRow(ctx,"SELECT checked_at,failures FROM iptv_sources WHERE addon_id=$1 FOR UPDATE",source).Scan(&checked,&failures)
 return checked,failures,e
}
var ErrStaleRefresh=errors.New("stale catalogue refresh")

// ReplaceSnapshot uses Polyfin's storeList, storeTitles, reconcileLineup and
// CopyFrom in one transaction for all three complete provider lists.
// The old snapshot remains on any error.
// Xtream episode details are on-demand in Polyfin; its M3U episode path is
// not used for these accounts. No alternative episode importer is added.
func(s *Store) ReplaceSnapshot(ctx context.Context,source pgtype.UUID,at time.Time,movies,series []Title,channels []Entry)error{
 return s.replaceSnapshot(ctx,source,at,nil,movies,series,channels)
}

// ReplaceAuthorizedSnapshot is the live adapter's only complete write path.
// A source is derived after successful authentication; never from an HTTP
// parameter. Preserve its existing Jellyfin IDs, not a second catalog.
func(s *Store) ReplaceAuthorizedSnapshot(ctx context.Context,source pgtype.UUID,at time.Time,expiry *time.Time,movies,series []Title,channels []Entry)error{
 if expiry!=nil&&!at.Before(*expiry){return errors.New("expired snapshot")}
 for _,t:=range movies{if !validScope(t.JellyfinID){return errors.New("missing client identity")}}
 for _,t:=range series{if !validScope(t.JellyfinID){return errors.New("missing client identity")}}
 for _,c:=range channels{if !validScope(c.JellyfinID){return errors.New("missing client identity")}}
 return s.replaceSnapshot(ctx,source,at,expiry,movies,series,channels)
}

func(s *Store) replaceSnapshot(ctx context.Context,source pgtype.UUID,at time.Time,expiry *time.Time,movies,series []Title,channels []Entry)error{
 if !validScope(source)||at.IsZero()||!validTitles(movies)||!validTitles(series)||!validLive(channels){return errors.New("invalid or incomplete Xtream snapshot")}
 return pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  last,_,e:=lockSource(ctx,tx,source);if e!=nil{return e}
  if last!=nil&&!at.After(*last){return ErrStaleRefresh}
  if e=storeTitles(ctx,tx,source,typeMovie,movies,nil);e!=nil{return e}
  if e=storeTitles(ctx,tx,source,typeSeries,series,nil);e!=nil{return e}
  if e=storeList(ctx,tx,source,channels,at);e!=nil{return e}
  options,e:=loadOptions(ctx,tx,source);if e!=nil{return e}
  if e=reconcileLineup(ctx,tx,source,at,options);e!=nil{return e}
  if e=syncGuideMappings(ctx,tx,source,at);e!=nil{return e}
  _,e=tx.Exec(ctx,"UPDATE iptv_sources SET authorized_until=$2 WHERE addon_id=$1",source,expiry)
  return e
 })
}

// RecordFailure preserves the last committed titles and uses the original
// Polyfin Backoff; the authorised adapter must handle revocation separately.
func(s *Store) RecordFailure(ctx context.Context,source pgtype.UUID,at time.Time,after time.Duration)error{
 if !validScope(source)||at.IsZero(){return errors.New("invalid source")}
 return pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  last,failures,e:=lockSource(ctx,tx,source);if e!=nil{return e}
  if last!=nil&&!at.After(*last){return ErrStaleRefresh}
  next:=at.Add(Backoff(failures+1,RefreshInterval,after))
  _,e=tx.Exec(ctx,"UPDATE iptv_sources SET checked_at=$2,error='unreachable',failures=failures+1,next_try_at=$3 WHERE addon_id=$1",source,at,next)
  return e
 })
}

func(s *Store) Due(ctx context.Context,source pgtype.UUID,now time.Time)(bool,error){
 if !validScope(source){return false,errors.New("invalid source")}
 var checked,retry *time.Time
 e:=s.db.QueryRow(ctx,"SELECT checked_at,next_try_at FROM iptv_sources WHERE addon_id=$1",source).Scan(&checked,&retry)
 if errors.Is(e,pgx.ErrNoRows){return true,nil}
 if e!=nil{return false,e}
 return Due(checked,retry,RefreshInterval,now),nil
}

// CatalogWindow preserves the original filter, count, grouping, ordering
// and SQL pagination. Count and page are read within one MVCC snapshot.
func(s *Store) CatalogWindow(ctx context.Context,source pgtype.UUID,typ,catalog,genre,search string,start,count int)([]Title,int,error){
 if !validScope(source)||start<0||count<0||count>1000{return nil,0,errors.New("invalid catalog window")}
 tx,e:=s.db.BeginTx(ctx,pgx.TxOptions{IsoLevel:pgx.RepeatableRead,AccessMode:pgx.ReadOnly})
 if e!=nil{return nil,0,e}
 defer tx.Rollback(ctx)
 items,total,e:=(queryService{tx}).catalogWindow(ctx,source,typ,catalog,genre,search,start,count,true)
 if e!=nil{return nil,0,fmt.Errorf("read catalog window: %w",e)}
 if e=tx.Commit(ctx);e!=nil{return nil,0,e}
 return items,total,nil
}
