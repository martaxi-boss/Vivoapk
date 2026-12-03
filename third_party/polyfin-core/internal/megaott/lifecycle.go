package megaott

import (
 "context"
 "errors"
 "strconv"
 "time"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/addons"
)

// RevalidateSubscriptions uses the original scheduler and persistent
// provider identities. No enumeration of Mega OTT customers is needed.
// Failures are reported without private IDs, origins or credentials.
func(p *Provisioner)RevalidateSubscriptions(ctx context.Context)error{
 if p==nil||p.resolver==nil||p.users==nil{return ErrOrigin}
 subs,e:=p.users.ProviderSubjects(ctx,subscriptionIssuer)
 if e!=nil{return ErrOrigin}
 failed:=false
 for _,sub:=range subs{
  if ctx.Err()!=nil{return ctx.Err()}
  if e:=p.revalidateOne(ctx,sub);e!=nil{failed=true}
 }
 if failed{return ErrOrigin}
 return nil
}

func(p *Provisioner)revalidateOne(ctx context.Context,sub accounts.ProviderSubject)error{
 id,e:=strconv.ParseInt(sub.Subject,10,64)
 if e!=nil||id<=0{return ErrOrigin}
 nameLock:=p.nameLock(sub.Name);nameLock.Lock();defer nameLock.Unlock()
 lock:=p.subscriptionLock(id);lock.Lock();defer lock.Unlock()
 if ctx.Err()!=nil{return ctx.Err()}
 u,_,e:=p.users.ProviderUser(ctx,accounts.ProviderIdentity{Issuer:subscriptionIssuer,Subject:sub.Subject,ExactSubjectOnly:true},false)
 if e!=nil||u.ID!=sub.ID||u.IsAdministrator||!u.ProviderOnly{return ErrOrigin}
 now:=p.now()
 scope:=addons.Personal(u.ID)
 owned,e:=p.addons.Addons(ctx,scope)
 if e!=nil{return ErrOrigin}
 if u.Refused(now){return p.retire(ctx,sub,scope,owned,now)}
 if len(owned)==0||len(owned)>2{return p.end(ctx,sub,scope,owned,now)}
 limit:=accounts.MaxMaxPlaybacks
 var expiry time.Time
 active:=0
 for _,entry:=range owned{
  if entry.Kind!=addons.KindXtream{return p.end(ctx,sub,scope,owned,now)}
  if !entry.Enabled{continue}
  active++
  stored,e:=p.sources.NativeAccount(ctx,scope,entry.ID)
  if e!=nil{return ErrOrigin}
  g,e:=p.resolver.CheckStored(ctx,id,stored,now)
  if errors.Is(e,ErrDenied){return p.retire(ctx,sub,scope,owned,now)}
  if errors.Is(e,ErrSourceChange){return p.end(ctx,sub,scope,owned,now)}
  if e!=nil{return ErrOrigin} // Keep the last confirmed, unexpired state.
  if g.Connections()<=0{return p.end(ctx,sub,scope,owned,now)}
  limit=min(limit,g.Connections())
  expiry=earlierExpiry(expiry,g.Expiry())
 }
 if active==0{return p.end(ctx,sub,scope,owned,now)}
 sameEnd:=u.EndsAt==nil&&expiry.IsZero()||u.EndsAt!=nil&&u.EndsAt.Equal(expiry)
 if sameEnd&&u.MaxPlaybacks==limit{return nil}
 if limit<u.MaxPlaybacks{
  // Existing sessions could exceed the reduced quota. End their grants
  // atomically before accepting another login, rather than overselling.
  return p.end(ctx,sub,scope,owned,now)
 }
 _,e=p.users.UpdateUser(ctx,u.ID,accounts.UserChanges{MaxPlaybacks:&limit,EndsAt:&expiry},nil)
 if e!=nil{return ErrOrigin}
 return nil
}

func(p *Provisioner)end(ctx context.Context,sub accounts.ProviderSubject,scope addons.Scope,owned []addons.Addon,now time.Time)error{
 if e:=p.users.EndProviderSubscription(ctx,sub.ID,subscriptionIssuer,sub.Subject,now);e!=nil{return ErrOrigin}
 failed:=false
 for _,a:=range owned{
  if !a.Enabled{continue}
  if _,e:=p.addons.SetEnabled(ctx,scope,a.ID,false);e!=nil{failed=true}
 }
 if failed{return ErrOrigin}
 return nil
}

// Retire only the expired/denied customer's own native sources after
// invalidating all its devices. The account and personal state are retained.
func (p *Provisioner) retire(ctx context.Context, sub accounts.ProviderSubject, scope addons.Scope, owned []addons.Addon, now time.Time) error {
	if err := p.end(ctx, sub, scope, owned, now); err != nil {
		return err
	}
	failed := false
	for _, a := range owned {
		if _, err := p.addons.Remove(ctx, scope, a.ID); err != nil {
			failed = true
		}
	}
	if failed { return ErrOrigin }
	return nil
}
