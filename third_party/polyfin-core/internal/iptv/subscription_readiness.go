package iptv

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// SubscriptionCatalogueReady distinguishes an authenticated source from
// its first atomically published catalogue.
func (s *Service) SubscriptionCatalogueReady(ctx context.Context,user accounts.User,source accounts.ID)(ready,retry bool,err error){
	if !addons.SubscriptionSourceID(source)||user.ProviderIssuer!=accounts.MegaOTTIssuer{return false,false,ErrLoginRefused}
	err=s.db.QueryRow(ctx,`SELECT i.fetched_at IS NOT NULL, i.next_try_at IS NULL OR i.next_try_at<=clock_timestamp()
	FROM iptv_sources i JOIN addons a ON a.id=i.addon_id JOIN users u ON u.id=a.owner_id
	WHERE a.id=$1 AND a.owner_id=$2 AND a.kind='xtream' AND a.enabled
	AND u.provider_only AND u.provider_issuer=$3 AND u.subscription_epoch=$4
	AND NOT u.is_disabled AND NOT u.is_administrator AND u.max_playbacks>0
	AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp())`,
	source,user.ID,accounts.MegaOTTIssuer,user.SubscriptionEpoch).Scan(&ready,&retry)
	if errors.Is(err,pgx.ErrNoRows){return false,false,ErrLoginRefused}
	return
}

// WaitSubscriptionCatalogue gives the original scheduler a bounded chance
// to publish. It does not import twice or retain a database connection.
func(s *Service) WaitSubscriptionCatalogue(ctx context.Context,user accounts.User,source accounts.ID,limit time.Duration)error{
	wait,cancel:=context.WithTimeout(ctx,limit)
	defer cancel()
	for {
		ready,retry,err:=s.SubscriptionCatalogueReady(wait,user,source)
		if ctx.Err()!=nil{return ctx.Err()}
		if wait.Err()!=nil{return nil}
		if err!=nil||ready||!retry{return err}
		timer:=time.NewTimer(250*time.Millisecond)
		select{
		case <-wait.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
