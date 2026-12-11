package server

import (
	"io"
	"log/slog"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
)

// Exercise the served extension, not a different copy of its logic.
func TestVivoAPKChannelsWeb(t *testing.T) {
	t.Parallel()
	handler := New(Options{
		Database: database{}, Admin: fstest.MapFS{"index.html": {Data: []byte("admin")}},
		AdminAPI: owner("admin api"), Jellyfin: owner("jellyfin"),
		Web: webFiles, SetupRequired: setupState{}.SetupRequired, ChannelsOnlyWeb: true,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	page := get(handler, "/web/index.html")
	tag := `<script id="vivoapkChannelsOnly">`
	if page.Code != http.StatusOK || strings.Count(page.Body.String(), tag) != 1 ||
		!strings.Contains(page.Body.String(), tag+string(vivoapkChannelsOnlyScript)+"</script>") ||
		!strings.Contains(page.Body.String(), "<title>Jellyfin</title>") ||
		!strings.Contains(page.Body.String(), webScriptTagString()) {
		t.Fatal("original Web page did not serve exactly one customer extension")
	}
	if strings.Contains(get(webHandler(setupState{}), "/web/").Body.String(), tag) {
		t.Fatal("customer presentation leaked into noncommercial Web")
	}
	if get(handler, "/web/main.jellyfin.bundle.js").Body.String() != "console.log('jellyfin')" {
		t.Fatal("original client bundle was modified")
	}
	node, err := exec.LookPath("node")
	if err != nil { t.Fatal("Node is required for customer navigation validation") }
	const harness = `
const assert = require('node:assert/strict')
const vm = require('node:vm')
const script = require('node:fs').readFileSync(0,'utf8')
require('internal/deps/acorn/acorn/dist/acorn').parse(script,{ecmaVersion:5})
function scenario(initial) {
  const events = {}, docEvents = {}, styles = {}, redirects = []
  function element(tag, values) {
    const attrs = Object.assign({},values)
    return {tagName:tag,parentNode:null,getAttribute(k){return k in attrs?attrs[k]:null},
      setAttribute(k,v){attrs[k]=String(v)},removeAttribute(k){delete attrs[k]}}
  }
  const button = element('BUTTON',{'aria-controls':'library-view-menu','tabindex':'0'})
  const doc = {documentElement:element('HTML',{}),head:{appendChild(n){styles[n.id]=n}},
    getElementById:id=>styles[id]||null,createElement:()=>({}),querySelector:()=>button,
    addEventListener:(type,fn)=>{(docEvents[type]||=[]).push(fn)}}
  const loc={hash:initial,replace(next){redirects.push(next);this.hash=next}}
  const listen=(type,fn)=>{(events[type]||=[]).push(fn)}
  const emit=(type,event={})=>{for(const fn of events[type]||[])fn(Object.assign({type},event))}
  const change=hash=>{loc.hash=hash;for(const fn of docEvents.polyfinpagechange||[])fn()}
  vm.runInNewContext(script,{document:doc,location:loc,addEventListener:listen})
  return {button,doc,loc,styles,redirects,emit,change,element}
}
for(const [before,after] of [
  ['#/livetv','#/livetv?tab=2'],
  ['#/livetv?collectionType=livetv','#/livetv?collectionType=livetv&tab=2'],
  ['#/livetv?tab=0&serverId=abc%20def','#/livetv?serverId=abc%20def&tab=2'],
  ['#/livetv?tab=1&tab=5&x=3','#/livetv?x=3&tab=2'],
  ['#/livetv?%74ab=0','#/livetv?tab=2'],
  ['#/livetv?tab=2&serverId=abc','#/livetv?tab=2&serverId=abc'],
  ['#!/livetv?tab=3','#!/livetv?tab=2']
]){
  const s=scenario(before)
  assert.equal(s.loc.hash,after)
  s.emit('hashchange')
  assert.equal(s.redirects.length,before===after?0:1)
  assert.equal(s.doc.documentElement.getAttribute('data-vivoapk-live'),'channels')
  assert.equal(s.button.getAttribute('aria-disabled'),'true')
  assert.equal(s.button.getAttribute('tabindex'),'-1')
  const event={target:s.button,preventDefault(){this.hit=true},stopPropagation(){this.stopped=true}}
  // emit builds a copy, so count through closures.
  let blocked=0
  s.emit('click',{target:s.button,preventDefault(){blocked++},stopPropagation(){blocked++}})
  s.emit('keydown',{target:s.button,key:'Enter',preventDefault(){blocked++},stopPropagation(){blocked++}})
  assert.equal(blocked,4)
  assert.equal(Object.keys(s.styles).length,1)
  s.change('#/movies?tab=0&topParentId=movie')
  assert.equal(s.doc.documentElement.getAttribute('data-vivoapk-live'),null)
  assert.equal(s.button.getAttribute('aria-disabled'),null)
  assert.equal(s.button.getAttribute('tabindex'),'0')
}
for(const path of ['#/home','#/movies?tab=1','#/tv?tab=0','#/details?id=abc','#/videoosd','#/livetv-other?tab=0','#/list?type=Programs']){
  const s=scenario(path)
  assert.equal(s.loc.hash,path)
  assert.equal(s.redirects.length,0)
  assert.equal(Object.keys(s.styles).length,0)
}
const s=scenario('#/home')
for(const [from,to] of [
  ['#/livetv?collectionType=livetv','#/livetv?collectionType=livetv&tab=2'],
  ['#/movies?tab=1','#/movies?tab=1'],
  ['#/tv?tab=1','#/tv?tab=1'],
  ['https://other.invalid/#/livetv','https://other.invalid/#/livetv']
]){
  const a=s.element('A',{href:from})
  s.emit('mousedown',{target:a})
  s.emit('click',{target:a})
  assert.equal(a.getAttribute('href'),to)
}
s.change('#/livetv?tab=0')
assert.equal(s.loc.hash,'#/livetv?tab=2')
s.change('#/livetv?tab=4')
assert.equal(s.loc.hash,'#/livetv?tab=2')
s.change('#/home')
assert.equal(s.doc.documentElement.getAttribute('data-vivoapk-live'),null)
console.log('VIVOAPK_WEB_CHANNELS_ONLY_NAVIGATION=PASS')
`
	command := exec.CommandContext(t.Context(), node, "--expose-internals", "-e", harness)
	command.Stdin = strings.NewReader(string(vivoapkChannelsOnlyScript))
	out, err := command.CombinedOutput()
	if err != nil || !strings.Contains(string(out),"VIVOAPK_WEB_CHANNELS_ONLY_NAVIGATION=PASS") {
		t.Fatalf("customer Web navigation: %v: %s",err,out)
	}
	t.Log(strings.TrimSpace(string(out)))
}

func webScriptTagString() string { return string(webScriptTag) }
