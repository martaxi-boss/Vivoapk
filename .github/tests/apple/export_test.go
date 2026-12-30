package jellyfin

import (
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "testing"
)

// Keep the actual local synthetic HLS, including the original timestamps,
// names, languages and selection flags. Discard every query, token and host.
// This helper runs only in the isolated integration test.
func archiveAppleTest(t *testing.T, master *url.URL, playlist, name string) {
 t.Helper()
 root:=filepath.Join(os.Getenv("AV_SAMPLE_DIR"),name)
 if master.Scheme!="http" || master.Hostname()!="127.0.0.1" {t.Fatal("expected local synthetic source")}
 uri:=regexp.MustCompile("URI=\"([^\"]+)\"")
 safe:=regexp.MustCompile("^[A-Za-z0-9_/-]+[.][a-z0-9]+$")
 seen:=map[string]bool{}
 var write func(*url.URL,string,string)
 write=func(base *url.URL,path,content string) {
  if len(seen)>1400 || !safe.MatchString(path) || strings.HasPrefix(path,"/") {t.Fatal("unexpected HLS path")}
  if seen[path] {return}
  seen[path]=true
  if strings.HasSuffix(path,".m3u8") {
   if !strings.HasPrefix(content,"#EXTM3U") {t.Fatal("invalid playlist")}
   lines:=strings.Split(content,"\n")
   for i,line:=range lines {
    ref:=line
    if line=="" {continue}
    if strings.HasPrefix(line,"#") {
     match:=uri.FindStringSubmatch(line)
     if match==nil {continue}
     ref=match[1]
    }
    target,err:=base.Parse(ref)
    relative,_,_:=strings.Cut(ref,"?")
    if err!=nil || target.Host!=master.Host || target.Scheme!="http" || !safe.MatchString(relative) || strings.HasPrefix(relative,"/") {t.Fatal("expected relative synthetic URI")}
    lines[i]=strings.Replace(line,ref,relative,1)
    code,_,data:=fetchText(t,target.String())
    if code!=200 || len(data)==0 {t.Fatalf("HLS fixture %s returned HTTP %d (%d bytes)",relative,code,len(data))}
    write(target,filepath.Join(filepath.Dir(path),relative),data)
   }
   content=strings.Join(lines,"\n")
   if strings.ContainsAny(content,"?&") || strings.Contains(content,"://") {t.Fatal("unexpected URL component")}
  }
  file:=filepath.Join(root,path)
  if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil {t.Fatal(err)}
  if err:=os.WriteFile(file,[]byte(content),0600);err!=nil {t.Fatal(err)}
 }
 write(master,"master.m3u8",playlist)
 t.Logf("AVPLAYER_SYNTHETIC sample=%s files=%d",name,len(seen))
}
