package bridge

import(
 "os"
 "path/filepath"
 "testing"
)
func TestOfficialWebServedUnmodified(t *testing.T){
 f:=setup(t)
 dir:=t.TempDir()
 const html="<!doctype html><html><script src=\"main.js\"></script></html>"
 if e:=os.WriteFile(filepath.Join(dir,"index.html"),[]byte(html),0644);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"main.js"),[]byte("/* original fixture */"),0644);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureWeb(dir);e!=nil{t.Fatal(e)}
 for _,p:=range []string{"/","/web","/web/","/jellyfin/web/"}{if w:=call(f.b,"GET",p,"","","");w.Code!=302{t.Fatalf("redirect %s: %d",p,w.Code)}}
 for _,p:=range []string{"/web/index.html","/jellyfin/web/index.html"}{
  w:=call(f.b,"GET",p,"","","");if w.Code!=200||w.Body.String()!=html{t.Fatal("web bytes altered")}
 }
 if w:=call(f.b,"GET","/web/main.js","","","");w.Code!=200||w.Header().Get("Content-Type")!="text/javascript; charset=utf-8"{t.Fatal("asset MIME")}
 for _,p:=range []string{"/web/../BOOTSTRAP.md","/web/.hidden","/web/missing","/web//main.js"}{if w:=call(f.b,"GET",p,"","","");w.Code!=404{t.Fatalf("unsafe asset %s: %d",p,w.Code)}}
 if e:=os.Symlink("/etc/passwd",filepath.Join(dir,"unsafe"));e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureWeb(dir);e==nil{t.Fatal("symlink accepted")}
}
