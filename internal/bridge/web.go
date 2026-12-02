// Serve the original, separately packaged Jellyfin Web files.
// No HTML rewriting, injected scripts, custom UI, or server installation.
package bridge

import (
 "errors"
 "io"
 "io/fs"
 "mime"
 "net/http"
 "os"
 "path"
 "path/filepath"
 "strings"
)
const maxWebBytes int64=300<<20
const maxWebFiles=30000

// ConfigureWeb is called once at startup with the operator-controlled,
// immutable extraction directory, never a request-supplied path.
func(b *Bridge) ConfigureWeb(dir string)error{
 if dir==""{return nil}
 if !filepath.IsAbs(dir){return errors.New("web directory must be absolute")}
 real,e:=filepath.EvalSymlinks(dir);if e!=nil{return errors.New("invalid web directory")}
 root:=os.DirFS(real)
 i,e:=fs.Stat(root,"index.html");if e!=nil||!i.Mode().IsRegular(){return errors.New("missing official web index")}
 var size int64;count:=0
 e=fs.WalkDir(root,".",func(name string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if name=="."{return nil}
  if d.Type()&fs.ModeSymlink!=0{return errors.New("web symlink refused")}
  if d.IsDir(){return nil}
  i,e:=d.Info();if e!=nil||!i.Mode().IsRegular(){return errors.New("invalid web asset")}
  size+=i.Size();count++
  if size>maxWebBytes||count>maxWebFiles{return ErrLimit}
  return nil
 })
 if e!=nil{return errors.New("invalid web asset tree")}
 b.webFiles=root
 return nil
}
func(b *Bridge) serveWeb(w http.ResponseWriter,r *http.Request,base,name string){
 if b.webFiles==nil{w.WriteHeader(404);return}
 if r.Method!="GET"&&r.Method!="HEAD"{w.Header().Set("Allow","GET, HEAD");w.WriteHeader(405);return}
 if name==""||name=="/"{http.Redirect(w,r,base+"web/index.html",302);return}
 if !fs.ValidPath(name)||name=="."||strings.ContainsAny(name,"\\\x00"){w.WriteHeader(404);return}
 for _,part:=range strings.Split(name,"/"){if strings.HasPrefix(part,"."){w.WriteHeader(404);return}}
 f,e:=b.webFiles.Open(name);if e!=nil{w.WriteHeader(404);return};defer f.Close()
 i,e:=f.Stat();if e!=nil||!i.Mode().IsRegular(){w.WriteHeader(404);return}
 // The operator must mount this checked directory read-only.
 // No listings or fallbacks to other files.
 seekable,ok:=f.(io.ReadSeeker);if !ok{w.WriteHeader(500);return}
 switch strings.ToLower(path.Ext(name)){
 case ".js",".mjs":w.Header().Set("Content-Type","text/javascript; charset=utf-8")
 case ".wasm":w.Header().Set("Content-Type","application/wasm")
 case ".woff2":w.Header().Set("Content-Type","font/woff2")
 case ".woff":w.Header().Set("Content-Type","font/woff")
 case ".data",".mem":w.Header().Set("Content-Type","application/octet-stream")
 default:if typ:=mime.TypeByExtension(path.Ext(name));typ!=""{w.Header().Set("Content-Type",typ)}
 }
 if strings.HasSuffix(strings.ToLower(name),".html")||name=="config.json"{w.Header().Set("Cache-Control","no-cache")}else{w.Header().Set("Cache-Control","public, max-age=3600")}
 http.ServeContent(w,r,path.Base(name),i.ModTime(),seekable)
}
func(b *Bridge) webRoute(w http.ResponseWriter,r *http.Request)bool{
 p:=r.URL.Path;base:="/"
 if strings.HasPrefix(p,"/jellyfin/"){base="/jellyfin/";p=strings.TrimPrefix(p,"/jellyfin")}
 if p=="/"||p=="/web"||p=="/web/"{
  if b.webFiles==nil&&p=="/"{return false}
  b.serveWeb(w,r,base,"");return true
 }
 if strings.HasPrefix(p,"/web/"){b.serveWeb(w,r,base,strings.TrimPrefix(p,"/web/"));return true}
 return false
}
