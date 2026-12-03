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
