package subtitles

import(
 "strings"
 "testing"
 "time"
)
func TestMatroskaSSAReadOrderAndMarked(t *testing.T){
 private:=[]byte("[Script Info]\nScriptType: v4.00\n[V4 Styles]\nFormat: Name, Fontname, Fontsize\nStyle: Default,Arial,16\n[Events]\nFormat: Marked, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
 script,e:=MatroskaScript(private,[]MatroskaEvent{
  {Start:time.Second,Duration:time.Second,Data:[]byte("8,0,Default,,0,0,0,,later in read order")},
  {Start:2*time.Second,Duration:time.Second,Data:[]byte("1,Marked=0,Default,,0,0,0,,earlier in read order")},
 })
 if e!=nil||len(script.Events)!=2||script.Events[0].Start!=2*time.Second||script.Events[1].Start!=time.Second||script.Events[0].Layer!="Marked=0"||script.Events[1].Layer!="Marked=0"{t.Fatal("SSA source read order/marked",script,e)}
 if strings.Count(string(script.Bytes()),"Dialogue: Marked=0,")!=2{t.Fatal("non-native SSA Dialogue",string(script.Bytes()))}
}
