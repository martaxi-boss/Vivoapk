package bridge

import(
 "context"
 "testing"
 "time"
)

func TestWholeTextCoverage(t *testing.T){
 budget:=newResourceBudget()
 x:=newVODExtraction([]int{2,3},[]int{2},3)
 from,to:=time.Second,2*time.Second
 cross:=subtitleCue{500*time.Millisecond,2500*time.Millisecond,"cross"}
 later:=subtitleCue{2*time.Second,3*time.Second,"later"}
 // The last and middle cuts are not proof of whole coverage.
 x.whole.add(2,2*time.Second,3*time.Second,map[int][]subtitleCue{2:{cross,later}},remuxBudget,budget)
 x.whole.add(1,from,to,map[int][]subtitleCue{2:{cross}},remuxBudget,budget)
 if _,e:=x.wholeTrack(2);e==nil{t.Fatal("partial coverage promoted")}
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:{cross}},remuxBudget,budget)
 data,e:=x.wholeTrack(2)
 if e!=nil||len(data.cues)!=2||data.cues[0]!=cross||data.cues[1]!=later{t.Fatal("coverage/order/dedup",data,e)}
 bytes:=x.whole.bytes
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:{cross}},remuxBudget,budget)
 if x.whole.bytes!=bytes||budget.used!=bytes{t.Fatal("repeated segment accounted twice")}
 if _,e:=x.wholeTrack(3);e==nil{t.Fatal("untracked styled subtitle promoted")}
 x.close(budget)
 if budget.used!=0||x.whole.bytes!=0{t.Fatal("whole-track reservation leak")}
 if _,e:=x.wholeTrack(2);e==nil{t.Fatal("closed track served")}
}
func TestWholeTextCoveragePressure(t *testing.T){
 budget:=newResourceBudget()
 x:=newVODExtraction([]int{2},[]int{2},2)
 cue:=subtitleCue{0,time.Second,"text"}
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:{cue}},remuxBudget,budget)
 if x.whole.bytes==0{t.Fatal("missing whole-track charge")}
 // The ring takes precedence under pressure.
 if e:=x.keep(context.Background(),0,&vodExtractedBundle{video:make([]byte,int(remuxBudget)-128),renditions:map[int][]byte{}},budget);e!=nil{t.Fatal("whole text blocked HLS",e)}
 if !x.whole.disabled||x.whole.bytes!=0||x.bytes!=remuxBudget||budget.used!=remuxBudget{t.Fatal("optional coverage not released")}
 x.close(budget)
 if budget.used!=0{t.Fatal("ring reservation leak")}
 x=newVODExtraction([]int{2},[]int{2},1)
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{},remuxBudget,budget)
 if _,e:=x.wholeTrack(2);e==nil||!x.whole.disabled{t.Fatal("missing pipe treated as empty")}
 // An explicit successful empty interval, unlike a missing pipe,
 // may form a valid empty text file.
 x=newVODExtraction([]int{2},[]int{2},1)
 x.whole.add(0,0,time.Second,map[int][]subtitleCue{2:nil},remuxBudget,budget)
 if data,e:=x.wholeTrack(2);e!=nil||len(data.cues)!=0{t.Fatal("empty covered track",e)}
 x.close(budget)
 if budget.used!=0{t.Fatal("empty track reservation leak")}
}
