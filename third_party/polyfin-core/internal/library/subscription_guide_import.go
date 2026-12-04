package library

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
)

// The original generation tables still serve native non-commercial
// guides and the legacy fallback. A verified commercial import uses a
// transaction-local pair with the identical row format.
type guideStage struct {
	channels,programmes pgx.Identifier
}

var nativeGuideStage=guideStage{pgx.Identifier{"live_guide_channels"},pgx.Identifier{"live_guide_programmes"}}
var temporaryGuideStage=guideStage{pgx.Identifier{"pg_temp","vivoapk_epg_stage_channels"},pgx.Identifier{"pg_temp","vivoapk_epg_stage_programmes"}}

var errGuideDownloadUnpublished=errors.New("commercial guide download not published")

func (s *Service) acquireGuideImport(ctx context.Context)(func(),error){
	s.guides.mu.Lock()
	if s.guides.importSlot==nil{s.guides.importSlot=make(chan struct{},1)}
	slot:=s.guides.importSlot
	s.guides.mu.Unlock()
	select{
	case slot<-struct{}{}:
		if err:=ctx.Err();err!=nil{<-slot;return nil,err}
		return func(){<-slot},nil
	case <-ctx.Done():return nil,ctx.Err()
	}
}

func createGuideStage(ctx context.Context,tx pgx.Tx)error{
	// LIKE copies native column types/defaults/check constraints, not
	// foreign keys or indexes. The only durable indexed rows are in the
	// final accepted snapshot (or native legacy fallback).
	if _,err:=tx.Exec(ctx,`CREATE TEMP TABLE vivoapk_epg_stage_channels
		(LIKE live_guide_channels INCLUDING DEFAULTS INCLUDING CONSTRAINTS) ON COMMIT DROP`);err!=nil{return err}
	_,err:=tx.Exec(ctx,`CREATE TEMP TABLE vivoapk_epg_stage_programmes
		(LIKE live_guide_programmes INCLUDING DEFAULTS INCLUDING CONSTRAINTS) ON COMMIT DROP`)
	return err
}

// fetchCommercialGuide keeps the old generation visible throughout the
// download and never publishes partial COPY rows. The temporary relation
// is scoped to this transaction/connection: no permanent staging heap,
// staging indexes, per-row staging WAL or cleanup after a crash.
func(s *Service) fetchCommercialGuide(ctx context.Context,c addons.LiveCatalog,g addons.Guide,grant guideGrant)error{
	release,err:=s.acquireGuideImport(ctx)
	if err!=nil{return err}
	defer release()
	current,allowed,err:=s.guideGrant(ctx,c,g)
	if err!=nil{return err}
	if !allowed||current.owner!=grant.owner||current.epoch!=grant.epoch{return nil}
	at:=s.now()
	generation:=g.Generation+1
	archives,err:=s.guideArchives(ctx,g.ID)
	if err!=nil{return err}
	var code string
	var retryAfter time.Duration
	err=pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
		if err:=createGuideStage(ctx,tx);err!=nil{return err}
		channels,programmes,downloadErr:=s.downloadGuideInto(ctx,c,g,generation,at,archives,tx,temporaryGuideStage)
		if err:=ctx.Err();err!=nil{return err}
		var classifyErr error
		code,classifyErr=guideFailureCode(downloadErr,programmes,g.Programmes)
		if classifyErr!=nil{return classifyErr}
		if code!=""{
			if limited,ok:=errors.AsType[*iptv.RateLimitError](downloadErr);ok{retryAfter=limited.RetryAfter}
			return errGuideDownloadUnpublished
		}
		if len(archives)>0&&g.Generation>0{
			// Replay checks overlap against the new programme rows.
			// Index only this temporary input, and only if needed.
			if _,err:=tx.Exec(ctx,`CREATE INDEX ON pg_temp.vivoapk_epg_stage_programmes(xmltv_id,starts_at,ends_at)`);err!=nil{return err}
			if _,err:=tx.Exec(ctx,`ANALYZE pg_temp.vivoapk_epg_stage_programmes`);err!=nil{return err}
		}
		// No addon/user row lock is held during the provider download.
		if err:=grant.lockGuide(ctx,tx,c,g);err!=nil{return err}
		kept,err:=keepArchivedInto(ctx,tx,g,generation,at,archives,temporaryGuideStage)
		if err!=nil{return err}
		if kept > 0 {
			if err := s.sealRetainedGuideArtwork(ctx, tx, grant.owner, g.ID, generation, temporaryGuideStage.programmes); err != nil {
				return err
			}
		}
		if err:=shareGuideGeneration(ctx,tx,grant.owner,g.ID,generation,temporaryGuideStage);err!=nil{return err}
		if err:=grant.authorizePublication(ctx,tx);err!=nil{return err}
		tag,err:=tx.Exec(ctx,`UPDATE live_guides SET generation=$2,checked_at=$3,fetched_at=$3,error='',channels=$4,
			programmes=$5,failures=0,next_try_at=NULL WHERE id=$1`,g.ID,generation,at,channels,programmes+kept)
		if err!=nil{return err}
		if tag.RowsAffected()!=1{return errGuidePublicationRevoked}
		// Retire any prior native generation, including old pre-upgrade
		// staging. Never touch another guide's rows.
		for _,table:=range []pgx.Identifier{nativeGuideStage.programmes,nativeGuideStage.channels}{
			if _,err:=tx.Exec(ctx,"DELETE FROM "+table.Sanitize()+" WHERE guide_id=$1 AND generation<>$2",g.ID,generation);err!=nil{return err}
		}
		return nil
	})
	if errors.Is(err,errGuidePublicationRevoked){return nil}
	if errors.Is(err,errGuideDownloadUnpublished){
		// Record a transient failure only after rolling back the temp
		// input, and only while this same epoch/generation is authorized.
		var next time.Time
		err=pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
			if err:=grant.lockGuide(ctx,tx,c,g);err!=nil{return err}
			if err:=grant.authorizePublication(ctx,tx);err!=nil{return err}
			var failures int
			if err:=tx.QueryRow(ctx,"SELECT failures FROM live_guides WHERE id=$1",g.ID).Scan(&failures);err!=nil{return err}
			next=at.Add(iptv.Backoff(failures+1,time.Duration(s.settings().LiveTvRefreshHours)*time.Hour,retryAfter))
			_,err:=tx.Exec(ctx,`UPDATE live_guides SET checked_at=$2,error=$3,failures=failures+1,next_try_at=$4 WHERE id=$1`,g.ID,at,code,next)
			return err
		})
		if errors.Is(err,errGuidePublicationRevoked){return nil}
		if err==nil{
			s.rememberRetry(g.ID,next)
			s.logger.Warn("A Live TV guide could not be fetched","catalog",c.Catalog.ID,"reason",code)
		}
		return err
	}
	if err!=nil{return err}
	s.rememberRetry(g.ID,time.Time{})
	s.analyzeGuides(ctx)
	return s.foldGuideTitles(ctx)
}

