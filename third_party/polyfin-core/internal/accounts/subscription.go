package accounts

import (
 "context"
 "time"

 "github.com/jackc/pgx/v5"
)

// ProviderSubject is the original provider identity, not a credential.
type ProviderSubject struct {
 ID ID
 Name, Subject string
}

// ProviderSubjects lists only accounts of an explicitly selected issuer.
// No provider bearer, password, URL or native token is returned.
func(s *Store)ProviderSubjects(ctx context.Context,issuer string)([]ProviderSubject,error){
 if issuer==""{return nil,ErrNoProviderAccount}
 rows,e:=s.db.Query(ctx,"SELECT u.id,u.name,u.provider_subject FROM users u WHERE u.provider_issuer=$1 AND u.provider_only AND NOT u.is_administrator AND ($1<>$2 OR (NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at>now())) OR EXISTS (SELECT 1 FROM addons a WHERE a.owner_id=u.id) OR EXISTS (SELECT 1 FROM devices d WHERE d.user_id=u.id)) ORDER BY u.id",issuer,MegaOTTIssuer)
 if e!=nil{return nil,e}
 return pgx.CollectRows(rows,func(row pgx.CollectableRow)(ProviderSubject,error){
  var sub ProviderSubject
  e:=row.Scan(&sub.ID,&sub.Name,&sub.Subject)
  return sub,e
 })
}

// EndProviderSubscription ends an exact native provider account and signs
// every device out in the same transaction. The old tokens never come
// back on renewal. The native account and its personal data are retained.
func(s *Store)EndProviderSubscription(ctx context.Context,id ID,issuer,subject string,at time.Time)error{
 if issuer==""||subject==""||at.IsZero()||at.After(s.now()){return ErrNoProviderAccount}
 var removed []SignedOutDevice
 e:=pgx.BeginFunc(ctx,s.db,func(tx pgx.Tx)error{
  if _,e:=tx.Exec(ctx,"SELECT pg_advisory_xact_lock($1)",administratorsLock);e!=nil{return e}
  u,e:=scanUser(tx.QueryRow(ctx,"SELECT "+userColumns+" FROM users WHERE id=$1 AND provider_issuer=$2 AND provider_subject=$3 FOR UPDATE",id,issuer,subject))
  if e!=nil{return e}
  if u.IsAdministrator||!u.ProviderOnly{return ErrNoProviderAccount}
  end:=at.UTC()
  if u.EndsAt!=nil&&u.EndsAt.Before(end){end=*u.EndsAt}
  if _,e=tx.Exec(ctx,"UPDATE users SET subscription_epoch=subscription_epoch+1,ends_on=NULL,ends_at=$2,end_recorded=CASE WHEN ends_at IS NOT DISTINCT FROM $2 THEN end_recorded ELSE false END WHERE id=$1",id,end);e!=nil{return e}
  removed,e=signOutEverywhere(ctx,tx,id,signIn{})
  if e!=nil{return e}
  return revokeShareLinks(ctx,tx,id)
 })
 s.forgetSignIns()
 if e==nil{
  s.notifySignOut(SignOut{Reason:SignedOutDisabled,Devices:removed})
  s.notifySignOutEverywhere(id)
 }
 return e
}

// MegaOTTIssuer identifies the narrowly scoped commercial accounts. It
// does not identify a DNS or an individual client.
const MegaOTTIssuer = "urn:vivoapk:megaott"

type subscriptionScopeKey struct{}
type subscriptionScope struct{ user, source ID }

// WithSubscriptionSource is populated only from the authenticated native
// device (or the just-provisioned device during sign-in), never a request
// parameter or a client-supplied platform label.
func WithSubscriptionSource(ctx context.Context,user,source ID)context.Context{
 return context.WithValue(ctx,subscriptionScopeKey{},subscriptionScope{user,source})
}
func SubscriptionSource(ctx context.Context,user ID)(ID,bool){
 scope,ok:=ctx.Value(subscriptionScopeKey{}).(subscriptionScope)
 return scope.source,ok&&scope.user==user&&scope.source!=(ID{})
}
func SubscriptionSourceAllowed(ctx context.Context,u User,source ID)bool{
 if u.ProviderIssuer!=MegaOTTIssuer{return true}
 selected,ok:=SubscriptionSource(ctx,u.ID)
 return ok&&selected==source
}
// KeepSubscriptionSource keeps the same narrow authority in work native
// library requests share with background readers.
func KeepSubscriptionSource(dst,src context.Context)context.Context{
 if scope,ok:=src.Value(subscriptionScopeKey{}).(subscriptionScope);ok{
  return context.WithValue(dst,subscriptionScopeKey{},scope)
 }
 return dst
}
