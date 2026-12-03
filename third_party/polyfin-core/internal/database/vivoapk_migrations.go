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
