package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

var errGuidePublicationRevoked=errors.New("commercial guide authorization changed")

// A commercial guide must be downloaded from its own verified source.
// The subscription epoch binds publication to the grant observed before
// the download, just as for the native catalogue COPY.
type guideGrant struct {
	commercial bool
	owner accounts.ID
	epoch int64
}

func (s *Service) guideGrant(ctx context.Context,c addons.LiveCatalog,g addons.Guide)(guideGrant,bool,error){
	if !addons.SubscriptionSourceID(c.Addon.ID){return guideGrant{},true,nil}
	grant:=guideGrant{commercial:true}
	if c.Scope.Owner==nil||c.Addon.Kind!=addons.KindXtream{return grant,false,nil}
	grant.owner=*c.Scope.Owner
	err:=s.db.QueryRow(ctx,`SELECT u.subscription_epoch FROM users u JOIN addons a ON a.owner_id=u.id
		JOIN live_guides g ON g.addon_id=a.id WHERE a.id=$1 AND g.id=$2 AND g.generation=$3
		AND u.id=$4 AND a.kind='xtream' AND a.enabled AND u.provider_only AND u.provider_issuer=$5
		AND NOT u.is_administrator AND NOT u.is_disabled AND u.max_playbacks>0
		AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp())`,c.Addon.ID,g.ID,g.Generation,grant.owner,accounts.MegaOTTIssuer).Scan(&grant.epoch)
	if errors.Is(err,pgx.ErrNoRows){return grant,false,nil}
	return grant,err==nil,err
}

func (grant guideGrant)lockGuide(ctx context.Context,tx pgx.Tx,c addons.LiveCatalog,g addons.Guide)error{
	if !grant.commercial{return nil}
	var id accounts.ID
	// Source deletion takes the addon before the guide. Follow the
	// same order and serialize publication for this owner's guides.
	err:=tx.QueryRow(ctx,`SELECT id FROM addons WHERE id=$1 AND owner_id=$2 AND enabled AND kind='xtream' FOR SHARE`,
		c.Addon.ID,grant.owner).Scan(&id)
	if errors.Is(err,pgx.ErrNoRows){return errGuidePublicationRevoked}
	if err!=nil{return err}
	var current int
	err=tx.QueryRow(ctx,"SELECT generation FROM live_guides WHERE id=$1 AND addon_id=$2 FOR UPDATE",g.ID,c.Addon.ID).Scan(&current)
	if errors.Is(err,pgx.ErrNoRows)||(err==nil&&current!=g.Generation){return errGuidePublicationRevoked}
	if err!=nil{return err}
	_,err=tx.Exec(ctx,"SELECT pg_advisory_xact_lock(hashtextextended($1::text, 85119201))",grant.owner.String())
	return err
}

func (grant guideGrant)authorizePublication(ctx context.Context,tx pgx.Tx)error{
	var active bool
	err:=tx.QueryRow(ctx,`SELECT NOT is_disabled AND max_playbacks>0 AND (ends_at IS NULL OR ends_at>clock_timestamp())
		FROM users WHERE id=$1 AND subscription_epoch=$2 AND provider_only AND provider_issuer=$3
		AND NOT is_administrator FOR SHARE`,grant.owner,grant.epoch,accounts.MegaOTTIssuer).Scan(&active)
	if errors.Is(err,pgx.ErrNoRows)||(err==nil&&!active){return errGuidePublicationRevoked}
	return err
}

// Fingerprint the actual, complete parsed rows (including retained archive
// programmes), not the raw XML, channel count or the provider's domain.
// Sort fixed 32-byte row hashes, including duplicate rows, and stream them
// instead of building a second EPG in memory. PostgreSQL's SHA256 is native.
func guideFingerprint(ctx context.Context,tx pgx.Tx,guide accounts.ID,generation int,stage guideStage)(string,error){
	h:=sha256.New()
	_,_=h.Write([]byte("vivoapk.native-epg.v2\x00"))
	for i,table:=range []pgx.Identifier{stage.channels,stage.programmes}{
		label:=[]string{"live_guide_channels","live_guide_programmes"}[i]
		_,_=h.Write([]byte(label+"\x00"))
		// Replace randomized ciphertext with its owner-scoped equality
		// digest only for the comparison. Never hash the ciphertext itself.
		rows,err:=tx.Query(ctx,"SELECT sha256(convert_to(jsonb_set(to_jsonb(r)-'guide_id'-'generation', '{icon}', to_jsonb(CASE WHEN starts_with(r.icon,$3) THEN split_part(r.icon,':',3) ELSE r.icon END))::text,'UTF8')) AS row_hash FROM "+table.Sanitize()+
			" r WHERE guide_id=$1 AND generation=$2 ORDER BY row_hash",guide,generation,addons.GuideArtworkPrefix)
		if err!=nil{return "",err}
		for rows.Next(){
			var digest []byte
			if err:=rows.Scan(&digest);err!=nil{rows.Close();return "",err}
			if len(digest)!=sha256.Size{rows.Close();return "",errors.New("invalid EPG row digest")}
			_,_=h.Write(digest)
		}
		rows.Close()
		if err:=rows.Err();err!=nil{return "",err}
	}
	return hex.EncodeToString(h.Sum(nil)),nil
}

// Reuse only independently downloaded identical snapshots of one owner.
// Ordinary native guides and legacy unfolded rows remain in native
// storage. All reference changes and old snapshot collection are atomic
// with the native generation publication.
func shareGuideGeneration(ctx context.Context,tx pgx.Tx,owner,guide accounts.ID,generation int,stage guideStage)error{
	var unfolded bool
	err:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM `+stage.programmes.Sanitize()+`
		WHERE guide_id=$1 AND generation=$2 AND search IS NULL)`,guide,generation).Scan(&unfolded)
	if err!=nil{return err}
	if unfolded {
		// Native legacy programme rows may not yet have folded search.
		// Keep the original fallback, now copying the completed temporary
		// generation into ordinary native storage only in this rare case.
		for i,table:=range []pgx.Identifier{stage.channels,stage.programmes}{
			dest:=[]pgx.Identifier{nativeGuideStage.channels,nativeGuideStage.programmes}[i]
			if _,err:=tx.Exec(ctx,"INSERT INTO "+dest.Sanitize()+" SELECT * FROM "+table.Sanitize()+" WHERE guide_id=$1 AND generation=$2",guide,generation);err!=nil{return err}
		}
		_,err=tx.Exec(ctx,"DELETE FROM vivoapk_guide_refs WHERE guide_id=$1",guide)
		return err
	}
	digest,err:=guideFingerprint(ctx,tx,guide,generation,stage)
	if err!=nil{return err}
	var set accounts.ID
	write:=false
	for {
		err=tx.QueryRow(ctx,"SELECT id FROM vivoapk_aux_sets WHERE owner_id=$1 AND kind='epg' AND fingerprint=$2 FOR UPDATE",owner,digest).Scan(&set)
		if err==nil{break}
		if !errors.Is(err,pgx.ErrNoRows){return err}
		err=tx.QueryRow(ctx,`INSERT INTO vivoapk_aux_sets(owner_id,kind,fingerprint) VALUES($1,'epg',$2)
			ON CONFLICT(owner_id,kind,fingerprint) DO NOTHING RETURNING id`,owner,digest).Scan(&set)
		if err==nil{write=true;break}
		if !errors.Is(err,pgx.ErrNoRows){return err}
		if err:=ctx.Err();err!=nil{return err}
	}
	if write{
		if _,err:=tx.Exec(ctx,`INSERT INTO vivoapk_guide_channel_rows(guide_id,generation,xmltv_id,names,icon,search)
			SELECT $1,1,xmltv_id,names,icon,search FROM `+stage.channels.Sanitize()+` WHERE guide_id=$2 AND generation=$3`,set,guide,generation);err!=nil{return err}
		if _,err:=tx.Exec(ctx,`INSERT INTO vivoapk_guide_programme_rows(guide_id,generation,xmltv_id,starts_at,ends_at,title,subtitle,description,categories,season,episode,icon,is_new,previously_shown,search)
			SELECT $1,1,xmltv_id,starts_at,ends_at,title,subtitle,description,categories,season,episode,icon,is_new,previously_shown,search
			FROM `+stage.programmes.Sanitize()+` WHERE guide_id=$2 AND generation=$3`,set,guide,generation);err!=nil{return err}
	}
	if _,err:=tx.Exec(ctx,`INSERT INTO vivoapk_guide_refs(guide_id,generation,owner_id,set_id) VALUES($1,$2,$3,$4)
		ON CONFLICT(guide_id) DO UPDATE SET generation=excluded.generation,owner_id=excluded.owner_id,set_id=excluded.set_id`,
		guide,generation,owner,set);err!=nil{return err}
	// The caller publishes the new generation in the same transaction.
	// PostgreSQL drops the temporary input relations at commit/rollback.
	return nil
}


// Only retained legacy Replay rows can still carry an old plain icon.
// Protect them in the transaction-local relation before fingerprinting
// or publishing. Keep batches bounded, and do not touch other guides.
func (s *Service) sealRetainedGuideArtwork(ctx context.Context, tx pgx.Tx, owner, guide accounts.ID, generation int, table pgx.Identifier) error {
	for {
		rows, err := tx.Query(ctx, "SELECT DISTINCT icon FROM "+table.Sanitize()+" WHERE guide_id=$1 AND generation=$2 AND icon<>'' AND NOT starts_with(icon,$3) LIMIT 256", guide, generation, addons.GuideArtworkPrefix)
		if err != nil {
			return err
		}
		plain, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if len(plain) == 0 {
			return nil
		}
		sealed := make([]string,len(plain))
		for i, value := range plain {
			if sealed[i], err = s.addons.SealGuideArtwork(owner,value); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "UPDATE "+table.Sanitize()+" p SET icon=v.sealed FROM unnest($3::text[],$4::text[]) v(plain,sealed) WHERE p.guide_id=$1 AND p.generation=$2 AND p.icon=v.plain", guide,generation,plain,sealed); err != nil {
			return err
		}
	}
}
