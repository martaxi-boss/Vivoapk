// Opaque hierarchical IDs. The prefix identifies a candidate parent via
// its existing keyed catalog ID; the suffix is a domain-separated MAC.
// Neither prefix nor MAC authorizes anything: resolution requires the
// current subscription's parent and an exact match in its live details.
// No provider identifiers or episode/guide index are persisted.
package bridge

import (
 "encoding/hex"
 "net/http"
 "sort"
 "strings"
)

const childPrefix="e1"
const programmePrefix="e2"
func linkedID(prefix,parent,digest string)string{return prefix+parent[:14]+digest[:16]}
func validID(id string)bool{if len(id)!=32{return false};_,e:=hex.DecodeString(id);return e==nil}
func(p *part) linkedParent(id string)(catalogItem,bool,error){
 if !validID(id){return catalogItem{},false,nil}
 prefix:=id[2:16]
 // The byID index is ordered by binary ID, equivalently by hex prefix.
 at:=sort.Search(len(p.byID),func(i int)bool{return hex.EncodeToString(p.records[p.byID[i]].id[:7])>=prefix})
 if at==len(p.byID)||hex.EncodeToString(p.records[p.byID[at]].id[:7])!=prefix{return catalogItem{},false,nil}
 if at+1<len(p.byID)&&hex.EncodeToString(p.records[p.byID[at+1]].id[:7])==prefix{return catalogItem{},false,ErrOrigin}
 return p.item(p.byID[at]),true,nil
}
func(b *Bridge) linkedChildID(s *session,parent string,parts ...string)string{
 return linkedID(childPrefix,parent,stableID(b.key,append([]string{"child-v1",s.uid,parent},parts...)...))
}
func(b *Bridge) resolveChild(r *http.Request,s *session,id string)(*detailEntry,childRef,error){
 if d,c,ok:=b.child(s,id);ok{return d,c,nil}
 if !validID(id)||!strings.HasPrefix(id,childPrefix){return nil,childRef{},errNotFound}
 var parent catalogItem;var ok bool;var e error
 if b.sqlCatalog!=nil{
  if e=b.ensureSQL(r.Context(),s,true);e!=nil{return nil,childRef{},e}
  parent,ok,e=b.sqlLinked(r.Context(),s,"Series",id[2:16])
 }else{
  var p *part;var release func()
  p,release,e=b.catalogPart(r,s,"Series");if e!=nil{return nil,childRef{},e};defer release()
  parent,ok,e=p.linkedParent(id)
 }
 if e!=nil{return nil,childRef{},e};if !ok{return nil,childRef{},errNotFound}
 d,e:=b.getDetails(r,s,parent);if e!=nil{return nil,childRef{},e}
 c,ok:=d.childIndex[id];if !ok{return nil,childRef{},errNotFound}
 if s.ctx.Err()!=nil{return nil,childRef{},ErrDenied}
 return d,c,nil
}
