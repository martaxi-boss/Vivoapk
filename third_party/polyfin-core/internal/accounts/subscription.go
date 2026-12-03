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
 rows,e:=s.db.Query(ctx,"SELECT id,name,provider_subject FROM users WHERE provider_issuer=$1 AND provider_only AND NOT is_administrator ORDER BY id",issuer)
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
  if _,e=tx.Exec(ctx,"UPDATE users SET ends_on=NULL,ends_at=$2,end_recorded=CASE WHEN ends_at IS NOT DISTINCT FROM $2 THEN end_recorded ELSE false END WHERE id=$1",id,end);e!=nil{return e}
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
