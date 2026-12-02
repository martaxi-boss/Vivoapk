// Adaptive retained-data accounting. Polyfin v0.100.1 cmd/polyfin/memlimit.go
// uses about 1.2 GiB of full cache budgets and scales them with the Go limit.
// Unlike Polyfin's SQL-backed catalog, VivoAPK must also charge its packed
// catalog snapshots to this pool. This is a soft retained-data budget, not RSS.
package bridge

import (
 "math"
 "sync"
)

const fullCacheBudget int64 = (4<<30)*3/10

type resourceBudget struct {
 mu sync.Mutex
 limit, used int64
}
func newResourceBudget()*resourceBudget{return &resourceBudget{limit:fullCacheBudget}}
func (b *resourceBudget) reserve(n int64)bool{
 b.mu.Lock();defer b.mu.Unlock()
 if n<0||n>b.limit-b.used{return false}
 b.used+=n;return true
}
func (b *resourceBudget) release(n int64){
 b.mu.Lock();defer b.mu.Unlock()
 b.used-=n
 if b.used<0{panic("retained resource accounting underflow")}
}
// Startup only, before serving requests. Polyfin's share is 1/32 to 1.
func (b *Bridge) ConfigureMemoryShare(share float64)error{
 if math.IsNaN(share)||share<1.0/32||share>1{return ErrLimit}
 p:=b.budget;p.mu.Lock();defer p.mu.Unlock()
 if p.used!=0{return ErrLimit}
 p.limit=int64(float64(fullCacheBudget)*share)
 return nil
}
