// Polyfin v0.100.1 sign-in-and-security: failed login window by IP,
// IPv6 /64, and trusted proxy boundary. Preserve the existing global
// 30/min and two-in-flight guard on requests sent to Xtream.
package bridge
import(
 "net"
 "net/http"
 "net/netip"
 "strings"
 "time"
)
const loginClientLimit=10
const loginFailureWindow=15*time.Minute
const maxLoginClients=4096
type loginClient struct{attempts,failures []time.Time}
func(b *Bridge) ConfigureLoopbackProxy(trust bool){b.trustLoopbackProxy=trust}
func(b *Bridge) loginAddress(r *http.Request)string{
 host,_,err:=net.SplitHostPort(r.RemoteAddr);if err!=nil{host=r.RemoteAddr}
 ip,e:=netip.ParseAddr(host);if e!=nil{return "unknown"}
 ip=ip.Unmap()
 if b.trustLoopbackProxy&&ip.IsLoopback(){
  // Nginx MUST overwrite X-Real-IP, not append an incoming header.
  if values:=r.Header.Values("X-Real-IP");len(values)==1{
   if next,e:=netip.ParseAddr(strings.TrimSpace(values[0]));e==nil&&next.Zone()==""{ip=next.Unmap()}
  }
 }
 if ip.Is6(){return netip.PrefixFrom(ip.WithZone(""),64).Masked().String()}
 return ip.String()
}
func recentLogins(times []time.Time,now time.Time,window time.Duration)[]time.Time{
 kept:=times[:0];for _,at:=range times{if now.Sub(at)<window{kept=append(kept,at)}};return kept
}
func(b *Bridge) pruneLoginClientsLocked(now time.Time){
 for addr,c:=range b.loginClients{
  c.attempts=recentLogins(c.attempts,now,time.Minute)
  c.failures=recentLogins(c.failures,now,loginFailureWindow)
  if len(c.attempts)==0&&len(c.failures)==0{delete(b.loginClients,addr)}
 }
}
func(b *Bridge) pruneLoginClients(now time.Time){b.mu.Lock();defer b.mu.Unlock();b.pruneLoginClientsLocked(now)}
func(b *Bridge) admitLogin(addr string,now time.Time)bool{
 b.mu.Lock();defer b.mu.Unlock()
 if now.Sub(b.loginWindow)>=time.Minute{b.loginWindow=now;b.loginCount=0}
 if b.loginCount>=30{return false}
 c:=b.loginClients[addr]
 if c==nil{
  if len(b.loginClients)>=maxLoginClients{b.pruneLoginClientsLocked(now)}
  if len(b.loginClients)>=maxLoginClients{return false}
  c=&loginClient{};b.loginClients[addr]=c
 }
 c.attempts=recentLogins(c.attempts,now,time.Minute)
 c.failures=recentLogins(c.failures,now,loginFailureWindow)
 if len(c.attempts)>=loginClientLimit||len(c.failures)>=loginClientLimit{return false}
 c.attempts=append(c.attempts,now);b.loginCount++
 return true
}
func(b *Bridge) failedLogin(addr string,now time.Time){
 b.mu.Lock();defer b.mu.Unlock()
 c:=b.loginClients[addr];if c==nil{return}
 c.failures=recentLogins(c.failures,now,loginFailureWindow)
 if len(c.failures)<loginClientLimit{c.failures=append(c.failures,now)}
}
