// Original Polyfin v0.100.1, internal/iptv/vodserve.go, MIT.
// The original JSON detail shape, SELECT and upsert on iptv_details are
// reused. Native fields preserve the connector's exact hierarchy and ticks.
package polyfiniptv

import (
 "context"
 "encoding/json"
 "errors"
 "strconv"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
)

const DetailTTL = 7*24*time.Hour
const MaxDetailBytes = 16<<20

type Details struct {
 // Native Jellyfin uses 100ns ticks and names/IDs for seasons.
 RuntimeTicks int64 `json:"runtime_ticks,omitempty"`
 SeasonNames map[string]string `json:"season_names,omitempty"`
 SeasonIDs map[string]string `json:"season_ids,omitempty"`
	Plot       string            `json:"plot,omitempty"`
	Cast       []string          `json:"cast,omitempty"`
	Director   []string          `json:"director,omitempty"`
	Genres     []string          `json:"genres,omitempty"`
	Released   string            `json:"released,omitempty"`
	Runtime    int               `json:"runtime,omitempty"`
	Poster     string            `json:"poster,omitempty"`
	Background string            `json:"background,omitempty"`
	Trailer    string            `json:"trailer,omitempty"`
	TMDB       string            `json:"tmdb,omitempty"`
	IMDb       string            `json:"imdb,omitempty"`
	Rating     string            `json:"rating,omitempty"`
	Extension  string            `json:"extension,omitempty"`
	Seasons    map[string]string `json:"seasons,omitempty"`
	Episodes   []EpisodeDetails  `json:"episodes,omitempty"`
}

type EpisodeDetails struct {
 JellyfinID string `json:"jellyfin_id,omitempty"`
 SeasonID string `json:"season_id,omitempty"`
 RuntimeTicks int64 `json:"runtime_ticks,omitempty"`
 Search string `json:"search,omitempty"`
	Key       string `json:"key"`
	Season    int    `json:"season"`
	Episode   int    `json:"episode"`
	Title     string `json:"title,omitempty"`
	Plot      string `json:"plot,omitempty"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Released  string `json:"released,omitempty"`
	Runtime   int    `json:"runtime,omitempty"`
	Extension string `json:"extension,omitempty"`
	Quality   string `json:"quality,omitempty"`
}


func titleType(kind string)string{
 switch kind{case "Movie":return "movie";case "Series":return "series"}
 return ""
}

// Require the current title and version in the authenticated source. Unlike
// generic Polyfin addons, removed subscriptions must never serve stale data.
func(s *Store) ReadDetails(ctx context.Context,source,id pgtype.UUID,kind,key,version string)(*Details,time.Time,error){
 if !validScope(source)||!validScope(id)||titleType(kind)==""{return nil,time.Time{},errors.New("invalid title identity")}
 var kept *Details
 var at time.Time
 e:=s.db.QueryRow(ctx,`SELECT d.details,d.fetched_at FROM iptv_details d
 JOIN iptv_titles t ON t.addon_id=d.addon_id AND t.type=d.type AND t.key=d.key
 WHERE d.addon_id=$1 AND d.type=$2 AND d.key=$3 AND d.version=$4 AND t.version=$4 AND t.jellyfin_id=$5`,
 source,titleType(kind),key,version,id).Scan(&kept,&at)
 if errors.Is(e,pgx.ErrNoRows){return nil,time.Time{},nil}
 return kept,at,e
}

// The original upsert, synchronously committed so a successful HTTP response
// also survives restart. Lock the same source row as catalogue replacement;
// a detail fetch completing after removal or a revision change cannot revive it.
func(s *Store) SaveDetails(ctx context.Context,source,id pgtype.UUID,kind,key,version string,at time.Time,d *Details)error{
 typ:=titleType(kind)
 if !validScope(source)||!validScope(id)||typ==""||key==""||at.IsZero()||d==nil{return errors.New("invalid details")}
 data,e:=json.Marshal(d);if e!=nil||len(data)>MaxDetailBytes{return errors.New("invalid detail size")}
 return pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  var exists int
  if e:=tx.QueryRow(ctx,"SELECT 1 FROM iptv_sources WHERE addon_id=$1 AND fetched_at IS NOT NULL FOR UPDATE",source).Scan(&exists);e!=nil{return e}
  if e:=tx.QueryRow(ctx,"SELECT 1 FROM iptv_titles WHERE addon_id=$1 AND type=$2 AND key=$3 AND version=$4 AND jellyfin_id=$5",source,typ,key,version,id).Scan(&exists);e!=nil{return e}
  _,e:=tx.Exec(ctx,`INSERT INTO iptv_details (addon_id,type,key,version,fetched_at,details) VALUES ($1,$2,$3,$4,$5,$6)
   ON CONFLICT (addon_id,type,key) DO UPDATE SET version=excluded.version,fetched_at=excluded.fetched_at,details=excluded.details
   WHERE iptv_details.fetched_at<=excluded.fetched_at`,source,typ,key,version,at,data)
  return e
 })
}

const knownSeries=`WITH known AS (
 SELECT t.jellyfin_id,t.name,d.details FROM iptv_details d
 JOIN iptv_titles t ON t.addon_id=d.addon_id AND t.type=d.type AND t.key=d.key AND t.version=d.version
 JOIN iptv_sources i ON i.addon_id=d.addon_id
 WHERE d.addon_id=$1 AND d.type='series' AND i.series AND t.jellyfin_id IS NOT NULL AND d.fetched_at>$2
)`

type EpisodeHint struct{ID,Name,Series,Image string;Season,Number int;Ticks int64}

func(s *Store) EpisodeHints(ctx context.Context,source pgtype.UUID,now time.Time,term,parent string,start,limit int)([]EpisodeHint,int,error){
 if !validScope(source)||term==""||start<0||limit<0||limit>5000{return nil,0,errors.New("invalid episode search")}
 tx,e:=s.db.BeginTx(ctx,pgx.TxOptions{IsoLevel:pgx.RepeatableRead,AccessMode:pgx.ReadOnly})
 if e!=nil{return nil,0,e};defer tx.Rollback(ctx)
 from:=` FROM known k CROSS JOIN LATERAL jsonb_array_elements(coalesce(k.details->'episodes','[]'::jsonb)) ep
 WHERE ep->>'jellyfin_id' IS NOT NULL AND ep->>'search' LIKE $3
 AND ($4='' OR replace(k.jellyfin_id::text,'-','')=$4 OR ep->>'season_id'=$4)`
 args:=[]any{source,now.Add(-DetailTTL),likePattern(term),parent}
 var total int
 if e=tx.QueryRow(ctx,knownSeries+" SELECT count(*)"+from,args...).Scan(&total);e!=nil{return nil,0,e}
 out:=[]EpisodeHint{}
 if limit>0&&start<total{
  args=append(args,Fold(term),limit,start)
  rows,e:=tx.Query(ctx,knownSeries+` SELECT ep->>'jellyfin_id',coalesce(ep->>'title',''),k.name,coalesce(ep->>'thumbnail',''),
   (ep->>'season')::int,(ep->>'episode')::int,coalesce((ep->>'runtime_ticks')::bigint,0)`+from+
   ` ORDER BY CASE WHEN ep->>'search'=$5 THEN 1 WHEN left(ep->>'search',length($5))=$5 THEN 2 ELSE 3 END,k.jellyfin_id,
   (ep->>'season')::int,(ep->>'episode')::int,ep->>'jellyfin_id' LIMIT $6 OFFSET $7`,args...)
  if e!=nil{return nil,0,e}
  out,e=pgx.CollectRows(rows,func(row pgx.CollectableRow)(EpisodeHint,error){
   var h EpisodeHint;e:=row.Scan(&h.ID,&h.Name,&h.Series,&h.Image,&h.Season,&h.Number,&h.Ticks);return h,e
  })
  if e!=nil{return nil,0,e}
 }
 if e=tx.Commit(ctx);e!=nil{return nil,0,e}
 return out,total,nil
}

func(s *Store) KnownChildCounts(ctx context.Context,source pgtype.UUID,now time.Time,excluded []string)(int,int,error){
 if !validScope(source){return 0,0,errors.New("invalid source")}
 if excluded==nil{excluded=[]string{}}
 var seasons,episodes int
 e:=s.db.QueryRow(ctx,knownSeries+` SELECT
  (SELECT count(*) FROM known k CROSS JOIN LATERAL jsonb_each_text(coalesce(k.details->'season_ids','{}'::jsonb)) se
   WHERE NOT(se.value=ANY($3::text[]))),
  (SELECT count(*) FROM known k CROSS JOIN LATERAL jsonb_array_elements(coalesce(k.details->'episodes','[]'::jsonb)) ep
   WHERE ep->>'jellyfin_id' IS NOT NULL AND NOT((ep->>'jellyfin_id')=ANY($3::text[])))`,source,now.Add(-DetailTTL),excluded).Scan(&seasons,&episodes)
 return seasons,episodes,e
}

// Season keys use the same decimal representation as Polyfin's JSON.
func SeasonKey(n int)string{return strconv.Itoa(n)}
