package iptv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/secrets"
)

// storeCommercialLive separates only provider metadata from the native
// per-origin routes. Non-Xtream, custom headers/protection and explicit
// archive templates keep their entire original row representation.
func storeCommercialLive(ctx context.Context, tx pgx.Tx, source accounts.ID, entries []Entry, rows [][]any) (bool,error) {
	if !addons.SubscriptionSourceID(source) {return false,nil}
	fallback:=func()(bool,error){
		_,err:=tx.Exec(ctx,"DELETE FROM vivoapk_live_refs WHERE addon_id=$1",source)
		return false,err
	}
	if len(entries)==0 {return fallback()}
	h:=sha256.New()
	_,_=h.Write([]byte("vivoapk.native-live-list.v1\x00"))
	encoder:=json.NewEncoder(h)
	for i:=range entries{
		if err:=ctx.Err();err!=nil{return false,err}
		entry:=entries[i]
		if entry.ID=="" || (entry.Kind!=""&&entry.Kind!=kindLive) ||
			!secrets.Sealed(entry.URL)||len(entry.Headers)!=0||entry.Protection!=nil||entry.Catchup.Source!=""{
			return fallback()
		}
		// Its sealed playback URL depends on the origin, not on the
		// provider's list identity. The URL is separately stored below.
		entry.URL=""
		entry.Headers=nil
		if err:=encoder.Encode(&entry);err!=nil{return false,err}
	}
	var owner accounts.ID
	if err:=tx.QueryRow(ctx,`SELECT a.owner_id FROM addons a JOIN users u ON u.id=a.owner_id
		WHERE a.id=$1 AND a.kind='xtream' AND u.provider_only AND u.provider_issuer=$2 AND NOT u.is_administrator`,
		source,accounts.MegaOTTIssuer).Scan(&owner);err!=nil{return false,err}
	digest:=hex.EncodeToString(h.Sum(nil))
	var set accounts.ID
	write:=false
	for {
		err:=tx.QueryRow(ctx,"SELECT id FROM vivoapk_aux_sets WHERE owner_id=$1 AND kind='live' AND fingerprint=$2 FOR UPDATE",owner,digest).Scan(&set)
		if err==nil{break}
		if !errors.Is(err,pgx.ErrNoRows){return false,err}
		err=tx.QueryRow(ctx,`INSERT INTO vivoapk_aux_sets(owner_id,kind,fingerprint) VALUES($1,'live',$2)
			ON CONFLICT(owner_id,kind,fingerprint) DO NOTHING RETURNING id`,owner,digest).Scan(&set)
		if err==nil{write=true;break}
		if !errors.Is(err,pgx.ErrNoRows){return false,err}
		if err:=ctx.Err();err!=nil{return false,err}
	}
	if write {
		// Same row encoder and keys as the original storeList. Drop only
		// the route URL, empty headers and nil protection from its row.
		next:=0
		_,err:=tx.CopyFrom(ctx,pgx.Identifier{"vivoapk_live_rows"},[]string{"addon_id","key","position","name","number","logo","group_title","guide_id",
			"kind","series_name","season","episode","catchup","catchup_days","catchup_source","guide_number","favorite"},
			pgx.CopyFromFunc(func()([]any,error){
				if next>=len(rows){return nil,nil}
				r:=rows[next];next++
				return []any{set,r[1],r[2],r[3],r[4],r[5],r[6],r[7],r[10],r[11],r[12],r[13],r[14],r[15],r[16],r[17],r[18]},nil
			}))
		if err!=nil{return false,err}
	}
	if _,err:=tx.Exec(ctx,`INSERT INTO vivoapk_live_refs(addon_id,owner_id,set_id) VALUES($1,$2,$3)
		ON CONFLICT(addon_id) DO UPDATE SET owner_id=excluded.owner_id,set_id=excluded.set_id
		WHERE vivoapk_live_refs.set_id IS DISTINCT FROM excluded.set_id`,source,owner,set);err!=nil{return false,err}
	if _,err:=tx.Exec(ctx,"DELETE FROM vivoapk_live_routes WHERE addon_id=$1",source);err!=nil{return false,err}
	next:=0
	if _,err:=tx.CopyFrom(ctx,pgx.Identifier{"vivoapk_live_routes"},[]string{"addon_id","key","url"},pgx.CopyFromFunc(func()([]any,error){
		if next>=len(rows){return nil,nil}
		r:=rows[next];next++
		return []any{source,r[1],r[8]},nil
	}));err!=nil{return false,err}
	return true,nil
}
