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
  const document = { querySelector() { return video } }
  const location = new URL("https://example.test/web/index.html")
  class Cue {constructor(start,end,text){Object.assign(this,{startTime:start,endTime:end,text})}}
  const window = { URL, HTMLVideoElement:class {}, VTTCue:Cue,
    fetch: async input => {
      const url = new URL(input, location)
      calls.push(url)
      const ms = Number(url.searchParams.get("vivoAt"))
      return new Response(JSON.stringify({TrackEvents:[{
        StartPositionTicks:ms*10000,EndPositionTicks:(ms+2500)*10000,Text:"line"+ms
      }]}), {headers:{"X-Vivo-Ready":"true"}})
    }
  }
  vm.runInNewContext(script, {window,document,location,URL,setTimeout})
  assert.ok(document.cookie.includes("__Host-VivoText=1"))
  const path = "/Videos/aa/bb/Subtitles/22/0/Stream.js?test=1"
  await window.fetch(path)
  await window.fetch("https://other.test"+path+"&vivoWindow=1")
  assert.equal(calls[0].searchParams.has("vivoAt"),false)
  assert.equal(calls[1].searchParams.has("vivoAt"),false)
  const res = await window.fetch(path+"&vivoWindow=1")
  const data = await res.json()
  assert.equal(calls[2].searchParams.get("vivoAt"),"1000")
  assert.equal(data.TrackEvents[0].Text,"line1000")
  if (!custom) {track.addCue(new Cue(1,3.5,"line1000"));track.mode="showing"}
  await wait()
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
  sub.isConnected=false
  track.mode="disabled"
  video.textTracks.dispatchEvent(new Event("change"))
  const n=calls.length
  await seek(610)
  assert.equal(calls.length,n)
}
verify(false).then(()=>verify(true)).catch(e=>{console.error(e);process.exitCode=1})
`)
	cmd.Stdin = strings.NewReader(string(vivoapkTextScript))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Web subtitle refresh: %v %s", err, out)
	}
}
