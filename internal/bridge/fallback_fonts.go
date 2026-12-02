// Adapted from Polyfin v0.100.1 internal/jellyfin/fonts.go.
// Copyright (c) 2026 moodiness and contributors; MIT, third_party/polyfin/LICENSE.
// Jellyfin's fallback font API lists the smallest fonts first, strictly
// below 20 MiB in total. Keep a startup allowlist of operator-approved
// regular files, never a request-controlled path or a RAM font cache.
package bridge

import(
 "cmp"
 "errors"
 "io"
 "io/fs"
 "net/http"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "time"
)

const maxFallbackFonts int64=20<<20

type fallbackFontDTO struct{
 Name string
 Size int64
 DateCreated,DateModified time.Time
}
type fallbackFont struct{
 dto fallbackFontDTO
 file,mime string
 info fs.FileInfo
}
type fallbackFontSet struct{
 list []fallbackFontDTO
 byName map[string]fallbackFont
}

func fallbackFontMIME(name string)string{
 // The four extensions in Jellyfin SubtitleController and Polyfin
 // fonts.go. TTC/OTC remain supported as media attachments, not listed
 // as separate server fallback font types.
 switch strings.ToLower(filepath.Ext(name)){
 case ".ttf",".otf",".woff",".woff2":
  return fontMIME(name,"","")
 }
 return ""
}

// Startup only. Empty or absent folder offers none. The deployment
// operator must use an existing, dedicated, read-only font directory;
// do not automatically expose every file beneath a system font tree.
func(b *Bridge) ConfigureFallbackFonts(dir string)error{
 if dir==""{b.fallbackFonts=nil;return nil}
 if !filepath.IsAbs(dir){return errors.New("font directory must be absolute")}
 real,e:=filepath.EvalSymlinks(dir)
 if errors.Is(e,fs.ErrNotExist){b.fallbackFonts=nil;return nil}
 if e!=nil{return errors.New("invalid font directory")}
 info,e:=os.Stat(real)
 if e!=nil||!info.IsDir(){return errors.New("invalid font directory")}
 real=filepath.Clean(real)
 candidates:=map[string]fallbackFont{}
 e=filepath.WalkDir(real,func(file string,entry fs.DirEntry,err error)error{
  if err!=nil{return err}
  if entry.IsDir(){return nil}
  if entry.Type()&fs.ModeSymlink!=0{return nil}
  name:=entry.Name()
  mime:=fallbackFontMIME(name)
  if mime==""||!validAttachmentName(name)||strings.HasPrefix(name,"."){return nil}
  key:=strings.ToLower(name)
  if _,ok:=candidates[key];ok{return nil}
  info,e:=entry.Info()
  if e!=nil{return e}
  if !info.Mode().IsRegular()||info.Size()<=0||info.Size()>=maxFallbackFonts{return nil}
  modified:=info.ModTime().UTC()
  candidates[key]=fallbackFont{
   dto:fallbackFontDTO{Name:name,Size:info.Size(),DateCreated:modified,DateModified:modified},
   file:file,mime:mime,info:info,
  }
  return nil
 })
 if e!=nil{return errors.New("invalid font directory contents")}
 ordered:=make([]fallbackFont,0,len(candidates))
 for _,font:=range candidates{ordered=append(ordered,font)}
 slices.SortFunc(ordered,func(a,b fallbackFont)int{
  return cmp.Or(cmp.Compare(a.dto.Size,b.dto.Size),strings.Compare(a.dto.Name,b.dto.Name))
 })
 set:=&fallbackFontSet{list:[]fallbackFontDTO{},byName:map[string]fallbackFont{}}
 var total int64
 for _,font:=range ordered{
  if font.dto.Size>=maxFallbackFonts-total{break}
  // Only approved, structurally plausible font files can be served.
  // This is a startup check, not a full font sanitizer. Do not retain
  // the bytes after validation; requests stream from the same file.
  f,e:=font.open()
  if e!=nil{continue}
  raw,e:=io.ReadAll(io.LimitReader(f,font.dto.Size+1))
  _=f.Close()
  if e!=nil||int64(len(raw))!=font.dto.Size||!fontBytesMatch(font.mime,raw){continue}
  total+=font.dto.Size
  set.list=append(set.list,font.dto)
  set.byName[strings.ToLower(font.dto.Name)]=font
 }
 b.fallbackFonts=set
 return nil
}
func(font fallbackFont) open()(*os.File,error){
 // Recheck the startup allowlist even if an operator changes the
 // tree: never follow a substituted symlink or serve a replaced inode.
 // The configured tree is required to remain read-only while serving.
 real,e:=filepath.EvalSymlinks(font.file)
 if e!=nil||real!=font.file{return nil,fs.ErrNotExist}
 f,e:=os.Open(font.file)
 if e!=nil{return nil,e}
 info,e:=f.Stat()
 if e!=nil||!info.Mode().IsRegular()||!os.SameFile(info,font.info)||
  info.Size()!=font.dto.Size||!info.ModTime().Equal(font.info.ModTime()){
  _=f.Close();return nil,fs.ErrNotExist
 }
 return f,nil
}

// Called only after the normal authenticated device/session lookup.
// No provider or media grant is needed for common fallback fonts.
// Unknown names return an empty 200 as in the original implementation.
func(b *Bridge) fallbackFontRoute(w http.ResponseWriter,r *http.Request,parts []string)bool{
 if len(parts)<2||len(parts)>3||!strings.EqualFold(parts[0],"FallbackFont")||!strings.EqualFold(parts[1],"Fonts"){return false}
 if r.Method!="GET"&&r.Method!="HEAD"{w.Header().Set("Allow","GET, HEAD");w.WriteHeader(405);return true}
 if len(parts)==2{
  list:=[]fallbackFontDTO{}
  if b.fallbackFonts!=nil{list=b.fallbackFonts.list}
  if r.Method=="HEAD"{w.Header().Set("Content-Type","application/json");w.WriteHeader(200)}else{writeJSON(w,200,list)}
  return true
 }
 name:=parts[2]
 if b.fallbackFonts==nil||!validAttachmentName(name){w.WriteHeader(200);return true}
 font,ok:=b.fallbackFonts.byName[strings.ToLower(name)]
 if !ok{w.WriteHeader(200);return true}
 if rg:=r.Header.Get("Range");rg!=""&&(len(rg)>256||!byteRange.MatchString(rg)){w.WriteHeader(416);return true}
 f,e:=font.open()
 if e!=nil{w.WriteHeader(200);return true}
 defer f.Close()
 sandbox(w)
 w.Header().Set("Content-Type",font.mime)
 http.ServeContent(w,r,"",font.dto.DateModified,f)
 return true
}
