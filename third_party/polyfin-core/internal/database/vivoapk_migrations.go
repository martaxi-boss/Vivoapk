package database

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "fmt"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
)

// Commercial changes have their own immutable, checksummed ledger. Never
// take a version from Polyfin's sequential upstream migration namespace.
var vivoapkMigrations=[]string{
 "ALTER TABLE devices ADD COLUMN subscription_source_id uuid REFERENCES addons(id) ON DELETE SET NULL;",
 "ALTER TABLE users ADD COLUMN subscription_epoch bigint NOT NULL DEFAULT 0 CHECK (subscription_epoch >= 0);",
 "CREATE TABLE vivoapk_provider_retry(singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton), retry_until timestamptz, failures integer NOT NULL CHECK (failures BETWEEN 0 AND 3)); INSERT INTO vivoapk_provider_retry(singleton,failures) VALUES(true,0);",
 `
-- Native title rows kept as immutable, owner-scoped VOD snapshots.
-- An authorized origin must independently download an identical list
-- before attaching. A fingerprint is never an authorization grant.
CREATE TABLE vivoapk_title_sets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
    type text NOT NULL CHECK (type IN ('movie','series')),
    fingerprint text NOT NULL CHECK (length(fingerprint)=64),
    UNIQUE (owner_id,type,fingerprint),
    UNIQUE (id,type),
    UNIQUE (id,owner_id,type)
);
CREATE TABLE vivoapk_title_rows (LIKE iptv_titles INCLUDING ALL);
ALTER TABLE vivoapk_title_rows ADD FOREIGN KEY (addon_id,type)
    REFERENCES vivoapk_title_sets(id,type) ON DELETE CASCADE;
CREATE TABLE vivoapk_title_refs (
    addon_id uuid NOT NULL REFERENCES iptv_sources(addon_id) ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('movie','series')),
    owner_id uuid NOT NULL,
    set_id uuid NOT NULL,
    PRIMARY KEY (addon_id,type),
    FOREIGN KEY (set_id,owner_id,type) REFERENCES vivoapk_title_sets(id,owner_id,type) ON DELETE CASCADE
);
CREATE INDEX vivoapk_title_refs_set ON vivoapk_title_refs(set_id);
-- Attachments hold the set row lock before writing a reference.
-- The last removed or replaced reference collects the unused set.
CREATE FUNCTION vivoapk_collect_title_set() RETURNS trigger LANGUAGE plpgsql AS $vivoapk_gc$
BEGIN
    IF TG_OP='UPDATE' THEN
        IF NEW.set_id=OLD.set_id THEN RETURN NULL; END IF;
    END IF;
    EXECUTE format('SELECT 1 FROM %I.vivoapk_title_sets WHERE id=$1 FOR UPDATE',TG_TABLE_SCHEMA)
        USING OLD.set_id;
    EXECUTE format('DELETE FROM %1$I.vivoapk_title_sets s WHERE s.id=$1 AND NOT EXISTS
        (SELECT 1 FROM %1$I.vivoapk_title_refs r WHERE r.set_id=s.id)',TG_TABLE_SCHEMA)
        USING OLD.set_id;
    RETURN NULL;
END;
$vivoapk_gc$;
CREATE TRIGGER vivoapk_title_ref_removed AFTER DELETE OR UPDATE OF set_id ON vivoapk_title_refs
    FOR EACH ROW EXECUTE FUNCTION vivoapk_collect_title_set();
-- Native reads address the actual addon, never the physical set ID.
-- Playback, details and item IDs resolve under the selected origin.
CREATE VIEW vivoapk_iptv_titles AS
SELECT addon_id,type,key,position,name,category,poster,year,rating,added,extension,quality,tmdb,imdb,url,headers,listing,version,search
FROM iptv_titles
UNION ALL
SELECT r.addon_id,t.type,t.key,t.position,t.name,t.category,t.poster,t.year,t.rating,t.added,t.extension,t.quality,t.tmdb,t.imdb,t.url,t.headers,t.listing,t.version,t.search
FROM vivoapk_title_refs r
JOIN addons a ON a.id=r.addon_id AND a.owner_id=r.owner_id AND a.kind='xtream'
JOIN users u ON u.id=r.owner_id AND u.provider_only AND u.provider_issuer='urn:vivoapk:megaott' AND NOT u.is_administrator
JOIN vivoapk_title_rows t ON t.addon_id=r.set_id AND t.type=r.type;
`,
 `
-- Private identical live-list metadata and XMLTV snapshots. Native
-- source/guide identities, media URLs and generation grants stay separate.
CREATE TABLE vivoapk_aux_sets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
    kind text NOT NULL CHECK (kind IN ('live','epg')),
    fingerprint text NOT NULL CHECK (length(fingerprint)=64),
    UNIQUE (owner_id,kind,fingerprint),
    UNIQUE (id,owner_id,kind)
);
CREATE TABLE vivoapk_live_rows (LIKE iptv_entries INCLUDING ALL);
ALTER TABLE vivoapk_live_rows DROP COLUMN url, DROP COLUMN headers, DROP COLUMN protection;
ALTER TABLE vivoapk_live_rows ADD FOREIGN KEY (addon_id) REFERENCES vivoapk_aux_sets(id) ON DELETE CASCADE;
CREATE TABLE vivoapk_live_refs (
    addon_id uuid PRIMARY KEY REFERENCES iptv_sources(addon_id) ON DELETE CASCADE,
    owner_id uuid NOT NULL,
    kind text NOT NULL DEFAULT 'live' CHECK (kind='live'),
    set_id uuid NOT NULL,
    FOREIGN KEY (set_id,owner_id,kind) REFERENCES vivoapk_aux_sets(id,owner_id,kind) ON DELETE CASCADE
);
CREATE INDEX vivoapk_live_refs_set ON vivoapk_live_refs(set_id);
-- Each origin's URL is independently sealed, never copied from a sibling.
CREATE TABLE vivoapk_live_routes (
    addon_id uuid NOT NULL REFERENCES vivoapk_live_refs(addon_id) ON DELETE CASCADE,
    key text NOT NULL,
    url text NOT NULL CHECK (url <> ''),
    PRIMARY KEY (addon_id,key)
);
CREATE TABLE vivoapk_guide_channel_rows (LIKE live_guide_channels INCLUDING ALL);
CREATE TABLE vivoapk_guide_programme_rows (LIKE live_guide_programmes INCLUDING ALL);
ALTER TABLE vivoapk_guide_channel_rows ADD FOREIGN KEY (guide_id) REFERENCES vivoapk_aux_sets(id) ON DELETE CASCADE;
ALTER TABLE vivoapk_guide_programme_rows ADD FOREIGN KEY (guide_id) REFERENCES vivoapk_aux_sets(id) ON DELETE CASCADE;
CREATE TABLE vivoapk_guide_refs (
    guide_id uuid PRIMARY KEY REFERENCES live_guides(id) ON DELETE CASCADE,
    generation integer NOT NULL CHECK (generation>0),
    owner_id uuid NOT NULL,
    kind text NOT NULL DEFAULT 'epg' CHECK (kind='epg'),
    set_id uuid NOT NULL,
    FOREIGN KEY (set_id,owner_id,kind) REFERENCES vivoapk_aux_sets(id,owner_id,kind) ON DELETE CASCADE
);
CREATE INDEX vivoapk_guide_refs_set ON vivoapk_guide_refs(set_id);
CREATE FUNCTION vivoapk_collect_aux_set() RETURNS trigger LANGUAGE plpgsql AS $vivoapk_aux_gc$
BEGIN
    IF TG_OP='UPDATE' THEN
        IF NEW.set_id=OLD.set_id THEN RETURN NULL; END IF;
    END IF;
    EXECUTE format('SELECT 1 FROM %I.vivoapk_aux_sets WHERE id=$1 FOR UPDATE',TG_TABLE_SCHEMA)
        USING OLD.set_id;
    EXECUTE format('DELETE FROM %1$I.vivoapk_aux_sets s WHERE s.id=$1
        AND NOT EXISTS (SELECT 1 FROM %1$I.vivoapk_live_refs r WHERE r.set_id=s.id)
        AND NOT EXISTS (SELECT 1 FROM %1$I.vivoapk_guide_refs r WHERE r.set_id=s.id)',TG_TABLE_SCHEMA)
        USING OLD.set_id;
    RETURN NULL;
END;
$vivoapk_aux_gc$;
CREATE TRIGGER vivoapk_live_ref_removed AFTER DELETE OR UPDATE OF set_id ON vivoapk_live_refs
    FOR EACH ROW EXECUTE FUNCTION vivoapk_collect_aux_set();
CREATE TRIGGER vivoapk_guide_ref_removed AFTER DELETE OR UPDATE OF set_id ON vivoapk_guide_refs
    FOR EACH ROW EXECUTE FUNCTION vivoapk_collect_aux_set();
-- The original tables still serve ordinary native imports. Only a
-- commercial source with an exact owner-scoped reference sees shared rows.
CREATE VIEW vivoapk_iptv_entries AS
SELECT addon_id,key,position,name,number,logo,group_title,guide_id,url,headers,kind,series_name,season,episode,catchup,catchup_days,catchup_source,guide_number,favorite,protection
FROM iptv_entries
UNION ALL
SELECT r.addon_id,e.key,e.position,e.name,e.number,e.logo,e.group_title,e.guide_id,rte.url,'{}'::jsonb,e.kind,e.series_name,e.season,e.episode,e.catchup,e.catchup_days,e.catchup_source,e.guide_number,e.favorite,NULL::jsonb
FROM vivoapk_live_refs r
JOIN addons a ON a.id=r.addon_id AND a.owner_id=r.owner_id AND a.kind='xtream'
JOIN users u ON u.id=r.owner_id AND u.provider_only AND u.provider_issuer='urn:vivoapk:megaott' AND NOT u.is_administrator
JOIN vivoapk_live_rows e ON e.addon_id=r.set_id
JOIN vivoapk_live_routes rte ON rte.addon_id=r.addon_id AND rte.key=e.key;
CREATE VIEW vivoapk_live_guide_channels AS
SELECT guide_id,generation,xmltv_id,names,icon,search FROM live_guide_channels
UNION ALL
SELECT r.guide_id,r.generation,c.xmltv_id,c.names,c.icon,c.search
FROM vivoapk_guide_refs r
JOIN live_guides g ON g.id=r.guide_id AND g.generation=r.generation
JOIN addons a ON a.id=g.addon_id AND a.owner_id=r.owner_id AND a.kind='xtream'
JOIN users u ON u.id=r.owner_id AND u.provider_only AND u.provider_issuer='urn:vivoapk:megaott' AND NOT u.is_administrator
JOIN vivoapk_guide_channel_rows c ON c.guide_id=r.set_id AND c.generation=1;
CREATE VIEW vivoapk_live_guide_programmes AS
SELECT guide_id,generation,xmltv_id,starts_at,ends_at,title,subtitle,description,categories,season,episode,icon,is_new,previously_shown,search
FROM live_guide_programmes
UNION ALL
SELECT r.guide_id,r.generation,p.xmltv_id,p.starts_at,p.ends_at,p.title,p.subtitle,p.description,p.categories,p.season,p.episode,p.icon,p.is_new,p.previously_shown,p.search
FROM vivoapk_guide_refs r
JOIN live_guides g ON g.id=r.guide_id AND g.generation=r.generation
JOIN addons a ON a.id=g.addon_id AND a.owner_id=r.owner_id AND a.kind='xtream'
JOIN users u ON u.id=r.owner_id AND u.provider_only AND u.provider_issuer='urn:vivoapk:megaott' AND NOT u.is_administrator
JOIN vivoapk_guide_programme_rows p ON p.guide_id=r.set_id AND p.generation=1;
`,
 `
-- Prompt reuse of pages belonging to retired immutable EPG snapshots.
-- This is local to these two commercial tables in the dedicated schema;
-- it does not change server-wide autovacuum, work_mem or WAL settings.
ALTER TABLE vivoapk_guide_programme_rows SET (
    autovacuum_vacuum_scale_factor=0.05,
    autovacuum_vacuum_threshold=1000,
    autovacuum_analyze_scale_factor=0.05,
    autovacuum_analyze_threshold=1000
);
ALTER TABLE vivoapk_guide_channel_rows SET (
    autovacuum_vacuum_scale_factor=0.05,
    autovacuum_vacuum_threshold=1000,
    autovacuum_analyze_scale_factor=0.05,
    autovacuum_analyze_threshold=1000
);
`,
 `-- Tune only commercial snapshot relations; do not alter PostgreSQL server settings.
ALTER TABLE vivoapk_title_rows SET (autovacuum_vacuum_scale_factor=0.05,autovacuum_analyze_scale_factor=0.05);
ALTER TABLE vivoapk_live_rows SET (autovacuum_vacuum_scale_factor=0.05,autovacuum_analyze_scale_factor=0.05);
ALTER TABLE vivoapk_live_routes SET (autovacuum_vacuum_scale_factor=0.05,autovacuum_analyze_scale_factor=0.05);
`,
 `
-- The native user_data table remains authoritative. Its current state is
-- projected only between independently imported, equal, authorized catalogues.
ALTER TABLE user_data ADD COLUMN vivoapk_changed_at timestamptz;
CREATE VIEW vivoapk_personal_aliases AS
SELECT d.user_id,d.item_id AS original_item_id,j.id AS item_id,
    CASE WHEN d.series_id IS NOT NULL AND series.key IS NOT NULL
         THEN substr(encode(sha256(convert_to('polyfin:item:'||
              replace(series.key,'polyfin-iptv:'||replace(a.id::text,'-','')||':',
                                 'polyfin-iptv:'||replace(b.id::text,'-','')||':'),'UTF8')),'hex'),1,32)::uuid END AS series_id,
    CASE WHEN d.season_id IS NOT NULL AND season.key IS NOT NULL
         THEN substr(encode(sha256(convert_to('polyfin:item:'||
              replace(season.key,'polyfin-iptv:'||replace(a.id::text,'-','')||':',
                                 'polyfin-iptv:'||replace(b.id::text,'-','')||':'),'UTF8')),'hex'),1,32)::uuid END AS season_id
FROM user_data d
JOIN users u ON u.id=d.user_id AND u.provider_only AND u.provider_issuer='urn:vivoapk:megaott'
    AND NOT u.is_disabled AND NOT u.is_administrator AND u.max_playbacks>0
    AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp())
JOIN items i ON i.id=d.item_id
JOIN addons a ON a.owner_id=u.id AND a.kind='xtream' AND a.enabled
    AND split_part(i.key,'|',2) LIKE 'polyfin-iptv:'||replace(a.id::text,'-','')||':%'
JOIN addons b ON b.owner_id=u.id AND b.id<>a.id AND b.kind='xtream' AND b.enabled
JOIN items j ON j.kind=i.kind AND j.key=replace(i.key,
    'polyfin-iptv:'||replace(a.id::text,'-','')||':',
    'polyfin-iptv:'||replace(b.id::text,'-','')||':')
LEFT JOIN items series ON series.id=d.series_id
LEFT JOIN items season ON season.id=d.season_id
WHERE
    (i.kind='channel' AND EXISTS(
        SELECT 1 FROM vivoapk_live_refs x JOIN vivoapk_live_refs y
          ON y.set_id=x.set_id AND y.owner_id=x.owner_id
        WHERE x.addon_id=a.id AND y.addon_id=b.id AND x.owner_id=u.id))
 OR (i.kind IN ('movie','series','season','episode') AND EXISTS(
        SELECT 1 FROM vivoapk_title_refs x JOIN vivoapk_title_refs y
          ON y.set_id=x.set_id AND y.owner_id=x.owner_id AND y.type=x.type
        JOIN vivoapk_title_rows t ON t.addon_id=x.set_id AND t.type=x.type
        WHERE x.addon_id=a.id AND y.addon_id=b.id AND x.owner_id=u.id
          AND x.type=CASE WHEN i.kind='movie' THEN 'movie' ELSE 'series' END
          AND t.key=split_part(split_part(i.key,'|',2),':',4)
          AND (
            i.kind IN ('movie','series') OR EXISTS(
                SELECT 1 FROM iptv_details da JOIN iptv_details db
                  ON db.key=da.key AND db.type=da.type
                WHERE da.addon_id=a.id AND db.addon_id=b.id AND da.type='series' AND da.key=t.key
                  AND da.version=t.version AND db.version=t.version
                  AND da.fetched_at>clock_timestamp()-interval '12 hours'
                  AND db.fetched_at>clock_timestamp()-interval '12 hours'
                  AND (da.details-ARRAY['poster','background','trailer','seasons','episodes'])
                    =(db.details-ARRAY['poster','background','trailer','seasons','episodes'])
                  AND (SELECT coalesce(jsonb_agg(e-'thumbnail' ORDER BY ord),'[]'::jsonb)
                       FROM jsonb_array_elements(coalesce(da.details->'episodes','[]'::jsonb)) WITH ORDINALITY ep(e,ord))
                    =(SELECT coalesce(jsonb_agg(e-'thumbnail' ORDER BY ord),'[]'::jsonb)
                       FROM jsonb_array_elements(coalesce(db.details->'episodes','[]'::jsonb)) WITH ORDINALITY ep(e,ord))
                  AND (i.kind='season' OR EXISTS(
                      SELECT 1 FROM jsonb_array_elements(coalesce(da.details->'episodes','[]'::jsonb)) e
                      WHERE e->>'key'=split_part(split_part(i.key,'|',2),':',5)))
            )
          )));
CREATE VIEW vivoapk_user_data AS
SELECT DISTINCT ON (user_id,item_id)
 user_id,item_id,series_id,season_id,played,play_count,position_ticks,runtime_ticks,
 favorite,rating,last_played_at,resume_removed_at,vivoapk_changed_at
FROM (
 SELECT user_id,item_id,series_id,season_id,played,play_count,position_ticks,runtime_ticks,
 favorite,rating,last_played_at,resume_removed_at,vivoapk_changed_at,false AS projected
 FROM user_data
 UNION ALL
 SELECT d.user_id,a.item_id,a.series_id,a.season_id,d.played,d.play_count,d.position_ticks,d.runtime_ticks,
 d.favorite,d.rating,d.last_played_at,d.resume_removed_at,d.vivoapk_changed_at,true
 FROM user_data d JOIN vivoapk_personal_aliases a
 ON a.user_id=d.user_id AND a.original_item_id=d.item_id
) states
ORDER BY user_id,item_id,vivoapk_changed_at DESC NULLS LAST,last_played_at DESC NULLS LAST,projected;
`,
}
func vivoapkChecksum(sql string)string{
 sum:=sha256.Sum256([]byte(sql));return hex.EncodeToString(sum[:])
}
func vivoapkSchemaFingerprint()string{
 h:=sha256.New()
 for i,sql:=range vivoapkMigrations{fmt.Fprintf(h,"%d %s\n",i+1,vivoapkChecksum(sql))}
 return hex.EncodeToString(h.Sum(nil))
}
func migrateVivoAPK(ctx context.Context,pool *pgxpool.Pool)error{
 return pgx.BeginFunc(ctx,pool,func(tx pgx.Tx)error{
  if _,e:=tx.Exec(ctx,"SELECT pg_advisory_xact_lock($1)",int64(0x7669766f61706b));e!=nil{return e}
  if _,e:=tx.Exec(ctx,"CREATE TABLE IF NOT EXISTS vivoapk_schema_migrations(version integer PRIMARY KEY, checksum text NOT NULL)");e!=nil{return e}
  rows,e:=tx.Query(ctx,"SELECT version,checksum FROM vivoapk_schema_migrations ORDER BY version");if e!=nil{return e}
  applied,e:=pgx.CollectRows(rows,func(row pgx.CollectableRow)(struct{Version int;Checksum string},error){
   var m struct{Version int;Checksum string};e:=row.Scan(&m.Version,&m.Checksum);return m,e
  })
  if e!=nil{return e}
  for i,m:=range applied{
   if m.Version!=i+1||m.Version>len(vivoapkMigrations)||m.Checksum!=vivoapkChecksum(vivoapkMigrations[i]){return fmt.Errorf("vivoapk migration history mismatch at version %d",m.Version)}
  }
  for i:=len(applied);i<len(vivoapkMigrations);i++{
   if _,e=tx.Exec(ctx,vivoapkMigrations[i]);e!=nil{return e}
   if _,e=tx.Exec(ctx,"INSERT INTO vivoapk_schema_migrations(version,checksum) VALUES($1,$2)",i+1,vivoapkChecksum(vivoapkMigrations[i]));e!=nil{return e}
  }
  return nil
 })
}
