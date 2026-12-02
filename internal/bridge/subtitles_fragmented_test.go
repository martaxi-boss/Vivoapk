package bridge

import(
 "context"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestRealMediaFragmentedMP4Burn(t *testing.T){testFragmentedOrMOVBurn(t,"mp4",true)}
func TestRealMediaMOVTextBurn(t *testing.T){testFragmentedOrMOVBurn(t,"mov",false)}
func testFragmentedOrMOVBurn(t *testing.T,ext string,fragmented bool){
 ff,fp:=realTools(t)
 dir:=t.TempDir()
 text:=filepath.Join(dir,"track.srt")
 path:=filepath.Join(dir,"movie."+ext)
 fixture:="1\n00:00:00,500 --> 00:00:01,500\nHello\n\n2\n00:00:03,000 --> 00:00:04,000\nWorld\n"
 if fragmented{fixture=strings.Replace(fixture,"00:00:01,500","00:00:03,000",1)}
 if e:=os.WriteFile(text,[]byte(fixture),0600);e!=nil{t.Fatal(e)}
 args:=[]string{"-v","error","-f","lavfi","-i","color=black:size=160x90:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-i",text,"-map","0:v:0","-map","1:a:0","-map","2:s:0","-c:v","libx264","-preset","ultrafast","-threads","1","-g","48","-c:a","aac","-c:s","mov_text","-metadata:s:s:0","language=por","-t","6"}
 if fragmented{args=append(args,"-af","asetpts=PTS+1024/SR/TB","-use_editlist","0","-movflags","+empty_moov+frag_keyframe+default_base_moof")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 cmd:=exec.CommandContext(ctx,ff,append(args,path)...)
 raw,e:=cmd.CombinedOutput();cancel();if e!=nil{t.Fatal("MP4/MOV text fixture",e,string(raw))}
 data,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 var checks []burnCheck
 if fragmented{
  // Contiguous native cues span the intermediate cut; verify that
  // both seek directions preserve their actual sample timing.
  checks=[]burnCheck{{250*time.Millisecond,false,false},{750*time.Millisecond,true,false},{1750*time.Millisecond,true,false},{2750*time.Millisecond,true,false},{3250*time.Millisecond,true,false},{4500*time.Millisecond,false,false}}
 }
 testRealMediaBurn(t,ff,fp,data,ext,"mov_text","srt",checks,false,nil)
 t.Logf("MP4_MOV_BURN_CHECK input=%s fragmented=%t",ext,fragmented)
}
