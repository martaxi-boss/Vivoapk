// Compact, immutable Xtream catalog. Inspired by Polyfin v0.100.1's
// whole-catalog paging, precomputed search keys and deferred metadata;
// this implementation replaces its SQL store with packed in-memory rows.
package bridge

import (
 "bytes"
 "encoding/hex"
 "sort"
 "strings"
 "time"
 "unsafe"
)

type catalogItem struct {
 id,key,kind,name,category,number,image,extension,epg,modified string
 added int64
 year int
}

type textRef struct { off, size uint32 }
type catalogRecord struct {
 id [16]byte
 key,name,folded,number,image,extension,epg,modified textRef
 category uint32 // zero means no named category
 added int64
 year uint16
}
type categoryRecord struct { key,name,folded textRef }
type part struct {
 kind,arena string
 records []catalogRecord
 categories []categoryRecord
 byID,byName,byAdded []uint32
 unknownCategories int
 cost int64
 until,lastUse time.Time
 refs int
 invalid bool
}
const maxPartCost int64=96<<20
const catalogRecordBytes=int64(unsafe.Sizeof(catalogRecord{}))
const categoryRecordBytes=int64(unsafe.Sizeof(categoryRecord{}))

type partBuilder struct {
 p *part
 arena strings.Builder
 categoryIndex map[string]uint32
 extensions map[string]textRef
}
func newPartBuilder(kind string)*partBuilder{
 return &partBuilder{p:&part{kind:kind,categories:[]categoryRecord{{}}},categoryIndex:map[string]uint32{},extensions:map[string]textRef{}}
}
// Bound the actual capacities of the retained backing arrays, not an
// arbitrary charge per item. Index bytes are reserved while building.
func (b *partBuilder) cost()int64{
 return int64(b.arena.Cap())+int64(cap(b.p.records))*catalogRecordBytes+int64(cap(b.p.categories))*categoryRecordBytes+int64(len(b.p.records))*12
}
func (b *partBuilder) put(s string)(textRef,error){
 if len(s)>4096{return textRef{},ErrLimit}
 if s==""{return textRef{},nil}
 if int64(b.arena.Len())+int64(len(s))>maxPartCost{return textRef{},ErrLimit}
 r:=textRef{uint32(b.arena.Len()),uint32(len(s))}
 b.arena.WriteString(s)
 return r,nil
}
func (b *partBuilder) fold(s string,original textRef)(textRef,error){
 folded:=strings.ToLower(s);if folded==s{return original,nil}
 return b.put(folded)
}
func (b *partBuilder) addCategory(key,name string)error{
 if key==""||len(key)>128||strings.ContainsRune(key,0){return ErrOrigin}
 if i,ok:=b.categoryIndex[key];ok{
  r:=b.p.categories[i].name
  if b.arena.String()[r.off:r.off+r.size]!=name{return ErrOrigin}
  return nil // same provider identifier and label
 }
 k,e:=b.put(key);if e!=nil{return e}
 n,e:=b.put(name);if e!=nil{return e}
 f,e:=b.fold(name,n);if e!=nil{return e}
 b.categoryIndex[key]=uint32(len(b.p.categories))
 b.p.categories=append(b.p.categories,categoryRecord{k,n,f})
 if b.cost()>maxPartCost{return ErrLimit}
 return nil
}
func (b *partBuilder) add(id,key,name,category,number,image,extension,epg,modified string,added int64,year int)error{
 var row catalogRecord
 if n,e:=hex.Decode(row.id[:],[]byte(id));e!=nil||n!=16{return ErrOrigin}
 var e error
 if row.key,e=b.put(key);e!=nil{return e}
 if row.name,e=b.put(name);e!=nil{return e}
 if row.folded,e=b.fold(name,row.name);e!=nil{return e}
 if row.number,e=b.put(number);e!=nil{return e}
 if row.image,e=b.put(image);e!=nil{return e}
 if len(extension)>128{return ErrLimit}
 if r,ok:=b.extensions[extension];ok{row.extension=r}else{
  if row.extension,e=b.put(extension);e!=nil{return e}
  if len(b.extensions)<128{b.extensions[extension]=row.extension}
 }
 if row.epg,e=b.put(epg);e!=nil{return e}
 if row.modified,e=b.put(modified);e!=nil{return e}
 row.category=b.categoryIndex[category]
 if category!=""&&category!="0"&&row.category==0{b.p.unknownCategories++}
 row.added,row.year=added,uint16(year)
 b.p.records=append(b.p.records,row)
 if b.cost()>maxPartCost{return ErrLimit}
 return nil
}
func (b *partBuilder) finish()(*part,error){
 p:=b.p
 p.arena=b.arena.String()
 n:=len(p.records)
 p.byID=make([]uint32,n);p.byName=make([]uint32,n);p.byAdded=make([]uint32,n)
 for i:=range p.records{p.byID[i]=uint32(i);p.byName[i]=uint32(i);p.byAdded[i]=uint32(i)}
 sort.Slice(p.byID,func(i,j int)bool{return bytes.Compare(p.records[p.byID[i]].id[:],p.records[p.byID[j]].id[:])<0})
 // A duplicate identifier would make a later item lookup ambiguous. Do not
 // publish a partial catalog or silently discard different provider records.
 for i:=1;i<n;i++{if p.records[p.byID[i-1]].id==p.records[p.byID[i]].id{return nil,ErrOrigin}}
 sort.Slice(p.byName,func(i,j int)bool{return compareRecords(p,p.byName[i],p,p.byName[j],"name")<0})
 sort.Slice(p.byAdded,func(i,j int)bool{return compareRecords(p,p.byAdded[i],p,p.byAdded[j],"added")<0})
 p.cost=b.cost()
 if p.cost>maxPartCost{return nil,ErrLimit}
 return p,nil
}
func(p *part) str(r textRef)string{return p.arena[r.off:r.off+r.size]}
func(p *part) item(i uint32)catalogItem{
 r:=p.records[i]
 return catalogItem{id:hex.EncodeToString(r.id[:]),key:p.str(r.key),kind:p.kind,name:p.str(r.name),category:p.str(p.categories[r.category].name),number:p.str(r.number),image:p.str(r.image),extension:p.str(r.extension),epg:p.str(r.epg),modified:p.str(r.modified),added:r.added,year:int(r.year)}
}
func(p *part) find(id string)(catalogItem,bool){
 var target [16]byte
 if n,e:=hex.Decode(target[:],[]byte(id));e!=nil||n!=16{return catalogItem{},false}
 i:=sort.Search(len(p.byID),func(i int)bool{return bytes.Compare(p.records[p.byID[i]].id[:],target[:])>=0})
 if i>=len(p.byID)||p.records[p.byID[i]].id!=target{return catalogItem{},false}
 return p.item(p.byID[i]),true
}
func compareRecords(a *part,i uint32,b *part,j uint32,order string)int{
 x,y:=a.records[i],b.records[j]
 if order=="added"{
  if x.added<y.added{return -1};if x.added>y.added{return 1}
 }else if order=="name"{
  if c:=strings.Compare(a.str(x.folded),b.str(y.folded));c!=0{return c}
 }
 return bytes.Compare(x.id[:],y.id[:])
}
type catalogFilter struct {
 term string
 genres map[string]bool // folded names from provider category list
 ids map[[16]byte]bool
 years map[int]bool
 user markFilter
 marks map[[16]byte]userMark
}
func(f catalogFilter) empty()bool{return f.term==""&&len(f.genres)==0&&len(f.ids)==0&&len(f.years)==0&&f.user.empty()}
func(f catalogFilter) matches(p *part,r catalogRecord)bool{
 if f.term!=""&&!strings.Contains(p.str(r.folded),f.term){return false}
 if len(f.genres)>0&&!f.genres[p.str(p.categories[r.category].folded)]{return false}
 if len(f.ids)>0&&!f.ids[r.id]{return false}
 return (len(f.years)==0||f.years[int(r.year)])&&f.user.matches(f.marks[r.id])
}
func(p *part) count(f catalogFilter)int{
 if f.empty(){return len(p.records)}
 n:=0
 for _,r:=range p.records{if f.matches(p,r){n++}}
 return n
}
func(p *part) ordinal(i int,order string,desc bool)uint32{
 if desc{i=len(p.records)-1-i}
 switch order{case "name":return p.byName[i];case "added":return p.byAdded[i]}
 return uint32(i)
}
type cursor struct{ p *part; pos int; row uint32; ok bool }
func(c *cursor) next(f catalogFilter,order string,desc bool){
 c.ok=false
 for c.pos<len(c.p.records){
  i:=c.p.ordinal(c.pos,order,desc);c.pos++
  if f.matches(c.p,c.p.records[i]){c.row=i;c.ok=true;return}
 }
}
// Count the entire eligible result; materialize at most one requested page.
// Unfiltered single-library pages jump to the offset in O(page size).
// Cross-library sort is a bounded k-way merge (k <= 3), not a catalog copy.
func catalogWindow(parts []*part,f catalogFilter,order string,desc bool,start,limit int)([]catalogItem,int){
 total:=0
 for _,p:=range parts{total+=p.count(f)}
 remaining:=max(0,total-start)
 out:=make([]catalogItem,0,min(limit,remaining))
 if limit==0||remaining==0{return out,total}
 if len(parts)==1&&f.empty(){
  p:=parts[0]
  for j:=0;j<min(limit,remaining);j++{out=append(out,p.item(p.ordinal(start+j,order,desc)))}
  return out,total
 }
 if order==""{
  skip:=start
  for _,p:=range parts{
   if f.empty()&&skip>=len(p.records){skip-=len(p.records);continue}
   for i:=0;i<len(p.records);i++{
    if len(out)==limit{return out,total}
    row:=p.ordinal(i,order,desc)
    if !f.matches(p,p.records[row]){continue}
    if skip>0{skip--;continue}
    out=append(out,p.item(row))
   }
  }
  return out,total
 }
 cursors:=make([]cursor,len(parts))
 for i,p:=range parts{cursors[i].p=p;cursors[i].next(f,order,desc)}
 skip:=start
 for len(out)<limit{
  best:=-1
  for i:=range cursors{
   c:=&cursors[i]
   if !c.ok{continue}
   if best<0{best=i;continue}
   b:=&cursors[best];cmp:=compareRecords(c.p,c.row,b.p,b.row,order)
   if (!desc&&cmp<0)||(desc&&cmp>0){best=i}
  }
  if best<0{break}
  c:=&cursors[best]
  if skip>0{skip--}else{out=append(out,c.p.item(c.row))}
  c.next(f,order,desc)
 }
 return out,total
}
