package server

import (
	"os/exec"
	"strings"
	"testing"
)

// Run against the exact embedded script. This does not claim TV hardware.
func TestVivoHostedWebText(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "node", "-e", `
const assert = require("node:assert/strict")
const vm = require("node:vm")
const script = require("node:fs").readFileSync(0, "utf8")
const wait = () => new Promise(resolve => setTimeout(resolve, 25))
async function verify(custom) {
  const calls = []
  const sub = { isConnected:true }
  const track = { label:"manualTrack", mode:"hidden", cues:[],
    addCue(c) { this.cues.push(c) },
    removeCue(c) { this.cues.splice(this.cues.indexOf(c), 1) } }
  const video = Object.assign(new EventTarget(), {
    currentTime:1, isConnected:true, textTracks:new EventTarget(),
    parentNode:{ querySelector() { return custom ? sub : null } }
  })
  video.textTracks.length = custom ? 0 : 1
  if (!custom) video.textTracks[0] = track
  const props=new Map()
  const title={setAttribute(k,v){props.set(k,v)},removeAttribute(k){props.delete(k)}}
  let tv=true, now=0
  const replies=[]
  const document = {documentElement:{classList:{contains: val => tv && val==='layout-tv'}},
    querySelector(selector) { return selector.includes("osdTitle") ? title : video } }
  const location = new URL("https://example.test/web/index.html")
  class Cue {constructor(start,end,text){Object.assign(this,{startTime:start,endTime:end,text})}}
  const window = { URL, HTMLVideoElement:class {}, VTTCue:Cue,
    fetch: async input => {
      const url = new URL(input, location)
      calls.push(url)
      const ms = Number(url.searchParams.get("vivoAt"))
      if (replies.length) {
        return new Response(JSON.stringify({TrackEvents:[]}), {headers:{"X-Vivo-Ready":replies.shift()}})
      }
      return new Response(JSON.stringify({TrackEvents:[{
        StartPositionTicks:ms*10000,EndPositionTicks:(ms+2500)*10000,Text:"line"+ms
      }]}), {headers:{"X-Vivo-Ready":"true"}})
    }
  }
  vm.runInNewContext(script, {window,document,location,URL,setTimeout,Date:{now:()=>now}})
  assert.ok(document.cookie.includes("__Host-VivoText=1"))
  const path = "/Videos/aa/bb/Subtitles/22/0/Stream.js?test=1"
  await window.fetch(path)
  await window.fetch("https://other.test"+path+"&vivoWindow=1")
  assert.equal(calls[0].searchParams.has("vivoAt"),false)
  assert.equal(calls[1].searchParams.has("vivoAt"),false)
  const res = await window.fetch(path+"&vivoWindow=1&vivoLang=pt")
  const data = await res.json()
  assert.equal(calls[2].searchParams.get("vivoAt"),"1000")
  assert.equal(data.TrackEvents[0].Text,"line1000")
  if (!custom) {track.addCue(new Cue(1,3.5,"line1000"));track.mode="showing"}
  await wait()
  assert.equal(props.get("data-vivo-caption"),"PT")
  async function seek(t) {video.currentTime=t;video.dispatchEvent(new Event("seeked"));await wait()}
  await seek(606); await seek(606)
  if (custom) assert.equal(data.TrackEvents[0].Text,"line606000")
  else {
    assert.equal(track.cues.length,1)
    assert.equal(track.cues[0].startTime,606)
    assert.ok(track.cues[0].text.includes("line606000"))
  }
  await seek(1)
  if (!custom) assert.equal(track.cues[0].startTime,1)
  // Tizen FHD: after a seek the window was pending then marked ready
  // without the selected cue. The following read contained that cue.
  async function advance(ms) {
    now+=ms
    video.currentTime+=ms/1000
    video.dispatchEvent(new Event("timeupdate"))
    await wait()
  }
  const before=calls.length
  replies.push("false","true")
  await seek(29)
  await advance(900)
  assert.equal(calls.length,before+2)
  await advance(500)
  assert.equal(calls.length,before+2)
  await advance(500)
  assert.equal(calls.length,before+3,"missing confirmation of the empty TV window")
  const at=calls.at(-1).searchParams.get("vivoAt")
  if(custom) assert.equal(data.TrackEvents[0].Text,"line"+at)
  else assert.ok(track.cues.some(c=>c.text.includes("line"+at)))
  // A genuinely silent interval must not start a fast polling loop.
  replies.push("true","true")
  await seek(50)
  await advance(900)
  await advance(1100)
  assert.equal(calls.length,before+5)
  tv=false
  replies.push("true")
  await seek(74)
  await advance(900)
  assert.equal(calls.length,before+6,"non-TV cadence changed")
  sub.isConnected=false
  track.mode="disabled"
  video.textTracks.dispatchEvent(new Event("change"))
  assert.equal(props.has("data-vivo-caption"),false)
  const n=calls.length
  await seek(610)
  assert.equal(calls.length,n)
}
function verifyTV(packaged) {
  const calls = []
  const document = {currentScript:{id:packaged?'vivoapkLocalText':'vivoapkWebText'},
    documentElement:{classList:{contains: name => name === 'layout-tv'}},querySelector(){return null}}
  const location = new URL(packaged ? 'file:///www/index.html' : 'https://serveriptv.duckdns.org/web/')
  const root = 'https://serveriptv.duckdns.org'
  const path = '/Items/'+'a'.repeat(32)+'/PlaybackInfo?keep=2'
  class Xhr {open(method,url,async){ calls.push([method,url,async]) }}
  const window = {URL, HTMLVideoElement:class {}, XMLHttpRequest:Xhr, ApiClient:{getUrl:()=>root+'/System/Info/Public'},
    fetch(input,init){calls.push([init?.method,input,init])}}
  vm.runInNewContext(script,{window,document,location,URL,setTimeout})
  const xhr = new window.XMLHttpRequest()
  xhr.open('POST',root+path,true)
  const init = {method:'POST',body:'untouched'}
  window.fetch(root+path,init)
  assert.deepEqual(calls.shift(),['POST',root+path+'&vivoText=tv1',true])
  assert.deepEqual(calls.shift(),['POST',root+path+'&vivoText=tv1',init])
  if(packaged) assert.equal(document.cookie,undefined)
  for(const url of ['https://other.test'+path,'http://serveriptv.duckdns.org'+path,
      root+'/Users/AuthenticateByName',root+path+'&vivoText=unsupported']) {
    xhr.open('POST',url,true)
    assert.deepEqual(calls.shift(),['POST',url,true])
  }
  xhr.open('GET',root+path,false)
  assert.deepEqual(calls.shift(),['GET',root+path,false])
  if(packaged)window.ApiClient.getUrl=()=> 'https://other.test/'
  else document.documentElement.classList.contains=()=>false
  xhr.open('POST',root+path,true)
  assert.deepEqual(calls.shift(),['POST',root+path,true])
}
verifyTV(false)
verifyTV(true)
verify(false).then(()=>verify(true)).catch(e=>{console.error(e);process.exitCode=1})
`)
	cmd.Stdin = strings.NewReader(string(vivoapkTextScript))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Web subtitle refresh: %v %s", err, out)
	}
}
