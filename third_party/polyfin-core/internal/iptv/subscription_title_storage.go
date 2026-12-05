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
)

// Keep the original COPY encoder and the logical origin. Only the storage
// destination for complete, independently imported commercial VOD lists
// differs. Ordinary native IPTV keeps its original table.
type titleDestination struct {
	table string
	id, owner accounts.ID
	shared, write bool
}

func titleDestinationFor(ctx context.Context, tx pgx.Tx, source accounts.ID, typ string, titles []Title, episodes []episodeEntry) (titleDestination,error) {
	plain:=titleDestination{table:"iptv_titles",id:source,write:true}
	if !addons.SubscriptionSourceID(source)||len(titles)==0||len(episodes)>0{return plain,nil}
	for _,t:=range titles{
		// Never share explicit media addresses or their request headers.
		if t.URL!=""||len(t.Headers)>0{return plain,nil}
	}
	var owner accounts.ID
	if err:=tx.QueryRow(ctx,`SELECT a.owner_id FROM addons a JOIN users u ON u.id=a.owner_id
		WHERE a.id=$1 AND a.kind='xtream' AND u.provider_only AND u.provider_issuer=$2 AND NOT u.is_administrator`,
		source,accounts.MegaOTTIssuer).Scan(&owner);err!=nil{return titleDestination{},err}
	// Include every list field and list order. Even a changed provider
	// ID or poster prevents sharing. The prefix fixes the digest format.
	h:=sha256.New()
	_,_=h.Write([]byte("vivoapk.native-vod-list.v2\x00"))
	encoder:=json.NewEncoder(h)
	for i:=range titles{
		if err:=ctx.Err();err!=nil{return titleDestination{},err}
		if err:=encoder.Encode(&titles[i]);err!=nil{return titleDestination{},err}
	}
	digest:=hex.EncodeToString(h.Sum(nil))
	d:=titleDestination{table:"vivoapk_title_rows",owner:owner,shared:true}
	// Selection and collection acquire the physical set row lock.
	// Retrying a concurrent insert conflict uses a new read-committed
	// statement. The snapshot and reference commit together.
	for {
		err:=tx.QueryRow(ctx,"SELECT id FROM vivoapk_title_sets WHERE owner_id=$1 AND type=$2 AND fingerprint=$3 FOR UPDATE",owner,typ,digest).Scan(&d.id)
		if err==nil{return d,nil}
		if !errors.Is(err,pgx.ErrNoRows){return titleDestination{},err}
		err=tx.QueryRow(ctx,`INSERT INTO vivoapk_title_sets(owner_id,type,fingerprint) VALUES($1,$2,$3)
			ON CONFLICT(owner_id,type,fingerprint) DO NOTHING RETURNING id`,owner,typ,digest).Scan(&d.id)
		if err==nil{d.write=true;return d,nil}
		if !errors.Is(err,pgx.ErrNoRows){return titleDestination{},err}
		if err:=ctx.Err();err!=nil{return titleDestination{},err}
	}
}
