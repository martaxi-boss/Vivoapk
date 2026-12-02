package bridge

import(
 "bytes"
 "encoding/binary"
 "encoding/json"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strconv"
 "testing"
)

// Structural SFNT fixture, not a renderable typeface. Actual fonts
// are verified separately using the runner's installed TTF.
func fallbackTestSFNT(signature string,size int)[]byte{
 data:=make([]byte,size)
 copy(data,signature)
 binary.BigEndian.PutUint16(data[4:],1)
 binary.BigEndian.PutUint32(data[20:],28)
 binary.BigEndian.PutUint32(data[24:],4)
 return data
}
func fallbackTestWOFF(signature string,size int)[]byte{
 data:=make([]byte,size)
 copy(data,signature)
 binary.BigEndian.PutUint32(data[8:],uint32(size))
 binary.BigEndian.PutUint16(data[12:],1)
 return data
}
func TestFallbackFontRoutes(t *testing.T){
 f:=setup(t)
 a:=signIn(t,f,"alice","d1")
 const route="/FallbackFont/Fonts"
 if w:=call(f.b,"GET",route,"","","");w.Code!=401{t.Fatal("unauthenticated font list",w.Code)}
 if w:=call(f.b,"GET",route,"","",a.AccessToken);w.Code!=200||w.Body.String()!="[]\n"{t.Fatal("empty fallback list",w.Code,w.Body.String())}
 dir:=t.TempDir()
 write:=func(name string,data []byte){
  t.Helper()
  path:=filepath.Join(dir,name)
  if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(path,data,0600);e!=nil{t.Fatal(e)}
 }
 ttf:=fallbackTestSFNT("\x00\x01\x00\x00",32)
 duplicate:=fallbackTestSFNT("\x00\x01\x00\x00",36)
 otf:=fallbackTestSFNT("OTTO",40)
 woff:=fallbackTestWOFF("wOFF",64)
 woff2:=fallbackTestWOFF("wOF2",56)
 write("a/Small.ttf",ttf)
 write("b/small.TTF",duplicate)
 write("Other.otf",otf)
 write("web.woff",woff)
 write("web.woff2",woff2)
 write("invalid.ttf",[]byte("<script>not a font</script>"))
 write("readme.txt",[]byte("not for serving"))
 write("collection.ttc",ttf)
 outside:=filepath.Join(t.TempDir(),"outside.ttf")
 if e:=os.WriteFile(outside,ttf,0600);e!=nil{t.Fatal(e)}
 if e:=os.Symlink(outside,filepath.Join(dir,"escape.ttf"));e!=nil{t.Fatal(e)}
 if e:=os.Symlink(filepath.Dir(outside),filepath.Join(dir,"outside"));e!=nil{t.Fatal(e)}
 // With the smaller fonts, this would exactly reach the original
 // 20 MiB limit, which is intentionally exclusive.
 big:=filepath.Join(dir,"big.ttf")
 write("big.ttf",ttf)
 if e:=os.Truncate(big,maxFallbackFonts-int64(len(ttf)+len(otf)+len(woff)+len(woff2)));e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureFallbackFonts(dir);e!=nil{t.Fatal(e)}
 w:=call(f.b,"GET",route,"","",a.AccessToken)
 var list []fallbackFontDTO
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&list)!=nil||len(list)!=4{t.Fatal("font list",w.Code,w.Body.String())}
 for i,name:=range []string{"Small.ttf","Other.otf","web.woff2","web.woff"}{
  if list[i].Name!=name||list[i].Size<=0||list[i].DateModified.IsZero()||list[i].DateCreated.IsZero(){t.Fatal("font list order/metadata",list)}
 }
 for _,tc:=range []struct{name,mime string;data []byte}{
  {"small.TTF","font/ttf",ttf},{"other.OTF","font/otf",otf},{"web.woff","font/woff",woff},{"web.woff2","font/woff2",woff2},
 }{
  url:="/jellyfin/fallbackfont/FONTS/"+tc.name
  if w=call(f.b,"GET",url,"","","");w.Code!=401{t.Fatal("unauthenticated font file",w.Code)}
  w=call(f.b,"GET",url,"","",a.AccessToken)
  if w.Code!=200||w.Header().Get("Content-Type")!=tc.mime||!bytes.Equal(w.Body.Bytes(),tc.data){t.Fatal("font bytes/type",tc.name,w.Code,w.Header())}
  w=call(f.b,"HEAD",url,"","",a.AccessToken)
  if w.Code!=200||w.Body.Len()!=0||w.Header().Get("Content-Length")!=strconv.Itoa(len(tc.data)){t.Fatal("font HEAD",tc.name,w.Code)}
  req:=httptest.NewRequest("GET",url,nil)
  req.Header.Set("X-Emby-Token",a.AccessToken);req.Header.Set("Range","bytes=4-7")
  w=httptest.NewRecorder();f.b.ServeHTTP(w,req)
  if w.Code!=206||!bytes.Equal(w.Body.Bytes(),tc.data[4:8]){t.Fatal("font Range",tc.name,w.Code)}
 }
 for _,name:=range []string{"unknown.ttf","escape.ttf","outside.ttf","readme.txt","invalid.ttf","collection.ttc","big.ttf","%2e%2e","%5csecret.ttf"}{
  w=call(f.b,"GET",route+"/"+name,"","",a.AccessToken)
  if w.Code!=200||w.Body.Len()!=0{t.Fatal("non-allowlisted font served",name,w.Code)}
 }
 // A substituted inode or symlink is not the validated startup file.
 old:=filepath.Join(dir,"a","Small.ttf")
 if e:=os.Rename(old,old+".old");e!=nil{t.Fatal(e)}
 if e:=os.Symlink(outside,old);e!=nil{t.Fatal(e)}
 if w=call(f.b,"GET",route+"/small.ttf","","",a.AccessToken);w.Code!=200||w.Body.Len()!=0{t.Fatal("substituted symlink served")}
 if e:=os.Remove(old);e!=nil{t.Fatal(e)}
 write("a/Small.ttf",ttf)
 if w=call(f.b,"GET",route+"/small.ttf","","",a.AccessToken);w.Code!=200||w.Body.Len()!=0{t.Fatal("replaced inode served")}
 if w=call(f.b,"POST",route,"","",a.AccessToken);w.Code!=405{t.Fatal("font method allowed",w.Code)}
 if w=call(f.b,"POST","/Sessions/Logout","","",a.AccessToken);w.Code!=204{t.Fatal("logout",w.Code)}
 if w=call(f.b,"GET",route+"/Other.otf","","",a.AccessToken);w.Code!=401{t.Fatal("logged-out font request",w.Code)}
}
func TestFallbackFontConfiguration(t *testing.T){
 f:=setup(t)
 if e:=f.b.ConfigureFallbackFonts("relative");e==nil{t.Fatal("relative directory allowed")}
 if e:=f.b.ConfigureFallbackFonts(filepath.Join(t.TempDir(),"missing"));e!=nil||f.b.fallbackFonts!=nil{t.Fatal("missing directory",e)}
 file:=filepath.Join(t.TempDir(),"not-directory")
 if e:=os.WriteFile(file,[]byte("no"),0600);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureFallbackFonts(file);e==nil{t.Fatal("file used as font directory")}
}
func TestRealMediaFallbackFontDelivery(t *testing.T){
 _,_=realTools(t)
 f:=setup(t);a:=signIn(t,f,"alice","d1")
 original,e:=os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf")
 if e!=nil{t.Fatal("runner font",e)}
 dir:=t.TempDir()
 if e=os.WriteFile(filepath.Join(dir,"DejaVuSansMono.ttf"),original,0600);e!=nil{t.Fatal(e)}
 if e=f.b.ConfigureFallbackFonts(dir);e!=nil{t.Fatal(e)}
 w:=call(f.b,"GET","/FallbackFont/Fonts","","",a.AccessToken)
 var list []fallbackFontDTO
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&list)!=nil||len(list)!=1||list[0].Size!=int64(len(original)){t.Fatal("real fallback list",w.Code,w.Body.String())}
 w=call(f.b,"GET","/FallbackFont/Fonts/"+list[0].Name,"","",a.AccessToken)
 if w.Code!=200||w.Header().Get("Content-Type")!="font/ttf"||!bytes.Equal(w.Body.Bytes(),original){t.Fatal("real fallback font bytes",w.Code)}
 t.Log("FALLBACK_FONT_CHECK exact_bytes=true authenticated=true no_origin_read=true")
}
