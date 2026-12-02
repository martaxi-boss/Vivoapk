// Persistent device sessions, following Polyfin's durable app sign-in
// and idle expiry semantics without its PostgreSQL account database.
// The provider credentials are needed to revalidate Xtream authorization;
// encrypt the complete record with a domain-separated AES-GCM key.
package bridge

import(
 "bytes"
 "context"
 "crypto/aes"
 "crypto/cipher"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "io"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "time"
)
const sessionStoreName="sessions.enc"
const sessionQuarantineName="sessions.invalid"
const maxSessionStoreBytes int64=16<<20
const activityCheckpoint=10*time.Minute
type sessionRecord struct{
 Hash,ID,Name,Password string
 Device credentials
 Binding *megaBinding `json:",omitempty"`
 Profile *deviceProfile `json:",omitempty"`
 Capabilities *storedDeviceCapabilities `json:",omitempty"`
 Created,LastActivity time.Time
}
type storedDeviceCapabilities struct{MediaTypes []string;Persistent bool}
func(b *Bridge) sessionCipher()(cipher.AEAD,error){
 mac:=hmac.New(sha256.New,b.key)
 mac.Write([]byte("vivoapk-device-sessions-v1\x00"+b.provider.base.String()+"\x00"+b.publicURL))
 block,e:=aes.NewCipher(mac.Sum(nil));if e!=nil{return nil,ErrOrigin}
 return cipher.NewGCM(block)
}
// Called only before serving. No unbounded capacity or arbitrary limits
// removed; the default remains unchanged until actual VPS sizing.
func(b *Bridge) ConfigureCapacity(sessions,accounts,origins int)error{
 if sessions<1||sessions>4096||accounts<1||accounts>8192||origins<1||origins>256{return ErrLimit}
 if len(b.sessions)!=0||b.state.dir!=""||len(b.state.entries)!=0{return ErrOrigin}
 b.sessionLimit=sessions;b.state.accountLimit=accounts
 b.socketGate=make(chan struct{},sessions*clientSocketsPerSession)
 b.media.grantLimit=2*sessions;b.media.originLimit=origins
 tr,ok:=b.provider.mediaClient.Transport.(*http.Transport);if !ok{return ErrOrigin};tr.MaxConnsPerHost=origins
 return nil
}
func(b *Bridge) configureSessions(dir string)error{
 path:=filepath.Join(dir,sessionStoreName)
 records:=map[[32]byte]sessionRecord{}
 sessions:=map[[32]byte]*session{}
 st,e:=os.Lstat(path)
 if e==nil{
  if !st.Mode().IsRegular()||st.Mode().Perm()!=0600||st.Size()>maxSessionStoreBytes{return ErrOrigin}
  file,e:=os.Open(path);if e!=nil{return ErrOrigin}
  raw,e:=io.ReadAll(io.LimitReader(file,maxSessionStoreBytes+1));file.Close()
  if e!=nil||int64(len(raw))>maxSessionStoreBytes{return ErrOrigin}
  gcm,e:=b.sessionCipher();if e!=nil||len(raw)<gcm.NonceSize()+gcm.Overhead(){return ErrOrigin}
  plaintext,e:=gcm.Open(nil,raw[:gcm.NonceSize()],raw[gcm.NonceSize():],[]byte(sessionStoreName))
  if e!=nil{return ErrOrigin}
  var stored []sessionRecord
  if json.Unmarshal(plaintext,&stored)!=nil||len(stored)>b.sessionLimit{return ErrOrigin}
  now:=b.now()
  for _,r:=range stored{
   rawHash,e:=hex.DecodeString(r.Hash)
   if e!=nil||len(rawHash)!=32||!validID(r.ID)||!r.Device.complete()||r.Device.Token!=""||r.Name==""||len(r.Name)>256||r.Password==""||len(r.Password)>512||r.Created.IsZero()||r.LastActivity.Before(r.Created)||r.LastActivity.After(now.Add(time.Minute)){return ErrOrigin}
   if r.Profile!=nil&&!profileBounded(r.Profile)||r.Capabilities!=nil&&!boundedCapabilities(r.Capabilities.MediaTypes){return ErrOrigin}
   if now.Sub(r.LastActivity)>=sessionTTL{continue}
   var hash [32]byte;copy(hash[:],rawHash)
   if sessions[hash]!=nil{return ErrOrigin}
   source,e:=b.provider.boundProvider(r.Binding);if e!=nil{return ErrOrigin}
   ctx,cancel:=context.WithCancel(context.Background())
   // Never trust a saved entitlement. A restored device has checked=0
   // and must contact the original provider on its first request.
   s:=&session{account:account{r.Name,r.Password},device:r.Device,id:r.ID,provider:source,binding:r.Binding,
    tokenHash:hash,created:r.Created,lastActivity:r.LastActivity,ctx:ctx,cancel:cancel,profile:r.Profile}
   b.sessionIdentity(s)
   if r.Capabilities!=nil{s.caps=&sessionCapabilities{mediaTypes:r.Capabilities.MediaTypes,persistent:r.Capabilities.Persistent}}
   records[hash]=r;sessions[hash]=s
  }
 }else if !os.IsNotExist(e){return ErrOrigin}
 // A quarantined pre-revocation snapshot is never restored, even if a
 // failed replacement left no active snapshot.
 quarantine:=filepath.Join(dir,sessionQuarantineName)
 if e=os.Remove(quarantine);e!=nil&&!os.IsNotExist(e){return ErrOrigin}
 b.sessionFile=path;b.sessionRecords=records;b.sessions=sessions
 return nil
}
func(b *Bridge) cloneSessionRecords()map[[32]byte]sessionRecord{
 records:=make(map[[32]byte]sessionRecord,len(b.sessionRecords)+1)
 for hash,r:=range b.sessionRecords{records[hash]=r};return records
}
// Caller holds b.mu. Atomic replacement, owner-only permissions, fsync;
// errors never produce a successful durable login or logout response.
func(b *Bridge) persistSessionRecordsLocked(records map[[32]byte]sessionRecord)error{
 if b.sessionFile==""{return nil}
 if len(records)>b.sessionLimit{return ErrLimit}
 stored:=make([]sessionRecord,0,len(records));for _,r:=range records{stored=append(stored,r)}
 plain,e:=json.Marshal(stored);if e!=nil{return ErrOrigin}
 gcm,e:=b.sessionCipher();if e!=nil{return ErrOrigin}
 nonce:=make([]byte,gcm.NonceSize());if _,e=rand.Read(nonce);e!=nil{return ErrOrigin}
 data:=gcm.Seal(nonce,nonce,plain,[]byte(sessionStoreName))
 if int64(len(data))>maxSessionStoreBytes{return ErrLimit}
 dir:=filepath.Dir(b.sessionFile)
 f,e:=os.CreateTemp(dir,".pending-session-");if e!=nil{return ErrOrigin}
 name:=f.Name();defer os.Remove(name)
 if _,e=f.Write(data);e!=nil{f.Close();return ErrOrigin}
 if e=f.Sync();e!=nil{f.Close();return ErrOrigin}
 if e=f.Close();e!=nil{return ErrOrigin}
 if e=os.Rename(name,b.sessionFile);e!=nil{return ErrOrigin}
 // Once rename succeeds, the new snapshot is the visible disk state.
 b.sessionRecords=records
 d,e:=os.Open(dir);if e!=nil{return ErrOrigin};defer d.Close()
 if e=d.Sync();e!=nil{return ErrOrigin}
 return nil
}
func(b *Bridge) recordLoginLocked(s *session,retired []*session)error{
 if b.sessionFile==""{return nil}
 next:=b.cloneSessionRecords();for _,old:=range retired{delete(next,old.tokenHash)}
 next[s.tokenHash]=sessionRecord{Hash:hex.EncodeToString(s.tokenHash[:]),ID:s.id,Name:s.account.name,Password:s.account.password,Device:s.device,Binding:s.binding,Created:s.created,LastActivity:s.lastActivity}
 return b.persistSessionRecordsLocked(next)
}
func(b *Bridge) removeSessionRecordsLocked(removed []*session)error{
 if b.sessionFile==""||len(removed)==0{return nil}
 next:=b.cloneSessionRecords();for _,s:=range removed{delete(next,s.tokenHash)}
 // Retire the old snapshot before attempting a destructive change.
 // If a write then fails or the process crashes, old tokens cannot be
 // recovered from the retired file. Other devices may need to re-login.
 e:=b.quarantineSessionSnapshotLocked()
 if e==nil{e=b.persistSessionRecordsLocked(next)}
 if e==nil{if err:=os.Remove(filepath.Join(filepath.Dir(b.sessionFile),sessionQuarantineName));err!=nil&&!os.IsNotExist(err){log.Print("VivoAPK: retired session snapshot cleanup failed")}}
 if e!=nil{
  // Fail closed in this process. If storage cannot even rename the old
  // snapshot, durable revocation cannot be guaranteed: report failure.
  for _,s:=range removed{delete(b.sessionRecords,s.tokenHash)}
  log.Print("VivoAPK: device session revocation persistence failed")
 }
 return e
}
func(b *Bridge) recordActivity(s *session){
 if b.sessionFile==""{return}
 b.mu.Lock();defer b.mu.Unlock()
 r,ok:=b.sessionRecords[s.tokenHash];if !ok||b.sessions[s.tokenHash]!=s||s.lastActivity.Sub(r.LastActivity)<activityCheckpoint{return}
 r.LastActivity=s.lastActivity;next:=b.cloneSessionRecords();next[s.tokenHash]=r
 if b.persistSessionRecordsLocked(next)!=nil{log.Print("VivoAPK: device session activity checkpoint failed")}
}

// Called with b.mu held. Never restore this filename. fsync the
// directory before writing the replacement snapshot.
func(b *Bridge) quarantineSessionSnapshotLocked()error{
 path:=b.sessionFile
 if st,e:=os.Lstat(path);os.IsNotExist(e){return nil}else if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()!=0600{return ErrOrigin}
 dir:=filepath.Dir(path)
 if e:=os.Rename(path,filepath.Join(dir,sessionQuarantineName));e!=nil{return ErrOrigin}
 d,e:=os.Open(dir);if e!=nil{return ErrOrigin};defer d.Close()
 if e=d.Sync();e!=nil{return ErrOrigin};return nil
}
// Callers hold s.mu via this function. Same s.mu -> b.mu order as
// validateSession. Profiles are immutable once published.
func(b *Bridge) saveDeviceProfile(s *session,profile *deviceProfile,caps *sessionCapabilities)error{
 s.mu.Lock();defer s.mu.Unlock()
 if s.ctx.Err()!=nil{return ErrDenied}
 if profile==nil{profile=s.profile}
 if caps==nil{caps=s.caps}
 if profile!=nil&&!profileBounded(profile){return ErrLimit}
 if b.sessionFile!=""{
  b.mu.Lock();defer b.mu.Unlock()
  r,ok:=b.sessionRecords[s.tokenHash];if !ok||b.sessions[s.tokenHash]!=s{return ErrDenied}
  before,e:=json.Marshal(r);if e!=nil{return ErrOrigin}
  r.Profile=profile
  if caps!=nil{r.Capabilities=&storedDeviceCapabilities{MediaTypes:caps.mediaTypes,Persistent:caps.persistent}}
  after,e:=json.Marshal(r);if e!=nil||len(after)>300<<10{return ErrLimit}
  if !bytes.Equal(before,after){next:=b.cloneSessionRecords();next[s.tokenHash]=r;if e=b.persistSessionRecordsLocked(next);e!=nil{return e}}
 }
 s.profile=profile;s.caps=caps
 return nil
}
