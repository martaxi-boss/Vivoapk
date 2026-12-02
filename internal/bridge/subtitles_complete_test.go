package bridge

import(
 "context"
 "strings"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/subtitles"
)

func TestWholeTextCoverage(t *testing.T){
 budget:=newResourceBudget()
 x:=newVODExtraction([]int{2,3},[]int{2},nil,3)
 from,to:=time.Second,2*time.Second
 cross:=subtitleCue{500*time.Millisecond,2500*time.Millisecond,"cross"}
 later:=subtitleCue{2*time.Second,3*time.Second,"later"}
 // The last and middle cuts are not proof of whole coverage.
 x.whole.add(2,2*time.Second,3*time.Second,map[int][]subtitleCue{2:{cross,later}},nil,remuxBudget,budget)
 x.whole.add(1,from,to,map[int][]subtitleCue{2:{cross}},nil,remuxBudget,budget)
 if _,e:=x.wholeTrack(2);e==nil{t.Fatal("partial coverage promoted")}
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:{cross}},nil,remuxBudget,budget)
 data,e:=x.wholeTrack(2)
 if e!=nil||len(data.cues)!=2||data.cues[0]!=cross||data.cues[1]!=later{t.Fatal("coverage/order/dedup",data,e)}
 bytes:=x.whole.bytes
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:{cross}},nil,remuxBudget,budget)
 if x.whole.bytes!=bytes||budget.used!=bytes{t.Fatal("repeated segment accounted twice")}
 if _,e:=x.wholeTrack(3);e==nil{t.Fatal("untracked styled subtitle promoted")}
 x.close(budget)
 if budget.used!=0||x.whole.bytes!=0{t.Fatal("whole-track reservation leak")}
 if _,e:=x.wholeTrack(2);e==nil{t.Fatal("closed track served")}
}
func TestWholeTextCoveragePressure(t *testing.T){
 budget:=newResourceBudget()
 x:=newVODExtraction([]int{2},[]int{2},nil,2)
 cue:=subtitleCue{0,time.Second,"text"}
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:{cue}},nil,remuxBudget,budget)
 if x.whole.bytes==0{t.Fatal("missing whole-track charge")}
 // The ring takes precedence under pressure.
 if e:=x.keep(context.Background(),0,&vodExtractedBundle{video:make([]byte,int(remuxBudget)-128),renditions:map[int][]byte{}},budget);e!=nil{t.Fatal("whole text blocked HLS",e)}
 if !x.whole.disabled||x.whole.bytes!=0||x.bytes!=remuxBudget||budget.used!=remuxBudget{t.Fatal("optional coverage not released")}
 x.close(budget)
 if budget.used!=0{t.Fatal("ring reservation leak")}
 x=newVODExtraction([]int{2},[]int{2},nil,1)
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{},nil,remuxBudget,budget)
 if _,e:=x.wholeTrack(2);e==nil||!x.whole.disabled{t.Fatal("missing pipe treated as empty")}
 // An explicit successful empty interval, unlike a missing pipe,
 // may form a valid empty text file.
 x=newVODExtraction([]int{2},[]int{2},nil,1)
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:nil},nil,remuxBudget,budget)
 if data,e:=x.wholeTrack(2);e!=nil||len(data.cues)!=0{t.Fatal("empty covered track",e)}
 x.close(budget)
 if budget.used!=0{t.Fatal("empty track reservation leak")}
}

func TestWholeStyledCoverage(t *testing.T){
 budget:=newResourceBudget()
 script,e:=parseExtractedASS([]byte(styledASSFixture))
 if e!=nil||len(script.Events)!=2{t.Fatal("native ASS parser",e)}
 x:=newVODExtraction([]int{2,3},[]int{3},[]int{2},2)
 cue:=subtitleCue{0,time.Second,"plain"}
 late:=&subtitles.Script{Header:script.Header,Events:script.Events[1:],Footer:script.Footer}
 early:=&subtitles.Script{Header:script.Header,Events:script.Events[:1],Footer:script.Footer}
 x.whole.add(1,2*time.Second,6*time.Second,map[int][]subtitleCue{3:nil},map[int]*subtitles.Script{2:late},remuxBudget,budget)
 if _,e=x.wholeTrack(2);e==nil{t.Fatal("partial styled track promoted")}
 x.whole.add(0,0,2*time.Second,map[int][]subtitleCue{3:{cue}},map[int]*subtitles.Script{2:early},remuxBudget,budget)
 data,e:=x.wholeTrack(2)
 if e!=nil||data.script==nil||string(data.script.Bytes())!=string(script.Bytes())||len(data.cues)!=0{t.Fatal("styled header/events changed",e)}
 if x.whole.bytes!=budget.used{t.Fatal("styled budget accounting")}
 x.close(budget)
 if budget.used!=0{t.Fatal("styled budget leak")}

 // A changed/missing style header disables just that native track.
 x=newVODExtraction([]int{2,3},[]int{3},[]int{2},2)
 x.whole.add(0,0,2*time.Second,map[int][]subtitleCue{3:{cue}},map[int]*subtitles.Script{2:early},remuxBudget,budget)
 bad:=&subtitles.Script{Header:[]byte(strings.ReplaceAll(string(late.Header),"Arial","Other")),Events:late.Events,Footer:late.Footer}
 x.whole.add(1,2*time.Second,6*time.Second,map[int][]subtitleCue{3:nil},map[int]*subtitles.Script{2:bad},remuxBudget,budget)
 if _,e=x.wholeTrack(2);e==nil{t.Fatal("mismatched script headers promoted")}
 if plain,e:=x.wholeTrack(3);e!=nil||len(plain.cues)!=1{t.Fatal("native failure lost plain text",e)}
 x.close(budget)
 if budget.used!=0{t.Fatal("failed script reservation leak")}
}
func TestNativeScriptValidation(t *testing.T){
 for _,raw:=range []string{"","[Script Info]\n",strings.TrimSuffix(styledASSFixture,"\n"),strings.Replace(styledASSFixture,"0:00:00.50","bad",1),strings.Replace(styledASSFixture,"Format: Layer, Start, End","Format: Layer, Broken, End",1)}{
  if _,e:=parseExtractedASS([]byte(raw));e==nil{t.Fatal("partial native script accepted")}
 }
 empty:=strings.Split(styledASSFixture,"Dialogue:")[0]
 script,e:=parseExtractedASS([]byte(empty));if e!=nil||len(script.Events)!=0{t.Fatal("valid native header-only cut",e)}
 if sourceStyleFormat(script)!="ass"{t.Fatal("ASS dialect")}
 ssa,e:=parseExtractedASS([]byte(styledSSAFixture));if e!=nil||sourceStyleFormat(ssa)!="ssa"{t.Fatal("SSA dialect",e)}
 st:=probeStream{Type:"subtitle",Codec:"ass",Index:2}
 p:=&deviceProfile{SubtitleProfiles:[]subtitleProfile{{Format:"ssa",Method:"External"}}}
 if m,f:=completedStyledDelivery(p,st,ssa);m!="External"||f!="ssa"{t.Fatal("SSA profile not matched",m,f)}
 if m,_:=completedStyledDelivery(p,st,script);m!=""{t.Fatal("ASS offered to SSA-only profile")}
}
