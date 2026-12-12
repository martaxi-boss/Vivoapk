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

	// Exercise the actual embedded group panel with the legacy API surface
	// and native ItemsContainer anchors. A physical client is still needed
	// for acceptance of its native playback and layout.
	const groupHarness = `
const assert=require('node:assert/strict')
const vm=require('node:vm')
const script=require('node:fs').readFileSync(0,'utf8')
function element(tag,attrs={}) {
  const values={...attrs}
  const children=[],events={}
  return {tagName:tag.toUpperCase(),children,events,parentNode:null,textContent:'',
    get firstChild(){return children[0]||null},
    getAttribute(k){return k in values?values[k]:null},
    setAttribute(k,v){values[k]=String(v)},
    removeAttribute(k){delete values[k]},
    appendChild(n){n.parentNode=this;children.push(n);return n},
    removeChild(n){const i=children.indexOf(n);assert.ok(i>=0);children.splice(i,1);n.parentNode=null;return n},
    addEventListener(type,fn){(events[type]||=[]).push(fn)},
    click(){for(const fn of events.click||[])fn({target:this})}}
}
const channelId='1'.repeat(32), otherId='2'.repeat(32)
const groupA={Id:'g:country A',Name:'EU | PORTUGAL GERAL',Count:101}
const groupB={Id:'g:country B',Name:'EU | FRANCE SPORTS <fixture>',Count:1}
function fixture() {
  const host=element('div'), original=element('div'), toolbar=element('div')
  const menu=element('button',{'aria-controls':'library-view-menu'})
  menu.closest=()=>toolbar
  host.appendChild(original)
  const head=element('head'), html=element('html'), docEvents={},events={},requests=[]
  const doc={head,documentElement:html,createElement:element,
    getElementById:id=>head.children.find(n=>n.id===id)||null,
    querySelector:s=>s==='#liveTvPage .itemsContainer'?host:s==='button[aria-controls="library-view-menu"]'?menu:null,
    addEventListener:(type,fn)=>{(docEvents[type]||=[]).push(fn)}}
  const loc={hash:'#/livetv?tab=2',replace(next){this.hash=next}}
  let viewer='first', rejectNext=false,reduced=false,refreshCalls=0,refreshRejected=false
  const api={getCurrentUserId:()=>viewer,serverId:()=> 'server',
    ajax:({type,url,dataType})=>{
      assert.equal(type,'POST');assert.equal(url.path,'Polyfin/LiveTv/Refresh');assert.equal(dataType,'json')
      refreshCalls++
      if(refreshRejected)return Promise.reject({headers:{get:()=> '60'}})
      reduced=true
      return Promise.resolve({Updated:true})
    },
    getUrl:(path,args)=>({path,args}),
    getJSON:({path,args})=>{
      assert.equal(path,'LiveTv/Channels')
      requests.push({...args})
      if(rejectNext){rejectNext=false;return Promise.reject(new Error('fixture failure'))}
      if(args.VivoAPKGroups)return Promise.resolve({Groups:reduced?[groupB]:[groupA,groupB],TotalRecordCount:reduced?1:102})
      const b=reduced||args.VivoAPKGroup===groupB.Id
      return Promise.resolve({TotalRecordCount:args.IsFavorite?0:b?1:101,Items:args.IsFavorite?[]:[{
        Id:b?otherId:channelId,Type:'TvChannel',Name:b?'Fixture B':'Fixture A',ImageTags:{Primary:'signed-fixture-tag'}
      }]})
    }}
  const window={ApiClient:api}
  const emit=()=>{for(const fn of docEvents.polyfinpagechange||[])fn()}
  const change=hash=>{loc.hash=hash;emit()}
  vm.runInNewContext(script,{window,document:doc,location:loc,addEventListener:(type,fn)=>{(events[type]||=[]).push(fn)}})
  return {host,original,toolbar,requests,emit,change,loc,setViewer(v){viewer=v},fail(){rejectNext=true},refreshCalls:()=>refreshCalls,rejectRefresh(){refreshRejected=true}}
}
const settle=()=>new Promise(resolve=>setImmediate(resolve))
;(async()=>{
  const s=fixture()
  await settle()
  assert.equal(s.host.getAttribute('data-vivoapk-grouped'),'1')
  assert.equal(s.host.children.length,2)
  assert.equal(s.toolbar.getAttribute('data-vivoapk-group-toolbar'),'1')
  assert.equal(s.requests[0].VivoAPKGroups,true)
  assert.equal(s.requests[1].VivoAPKGroup,groupA.Id)
  const panel=s.host.children[1],nav=panel.children[0],main=panel.children[1],grid=main.children[1]
  assert.equal(nav.children[2].textContent,groupA.Name+' (101)')
  assert.equal(nav.children[3].textContent,groupB.Name+' (1)')
  assert.equal(grid.children[0].getAttribute('data-action'),'play')
  assert.equal(grid.children[0].getAttribute('data-id'),channelId)
  assert.equal(grid.children[0].getAttribute('data-serverid'),'server')
  assert.equal(grid.children[0].getAttribute('data-type'),'TvChannel')
  assert.equal(grid.children[0].children[0].src.args.tag,'signed-fixture-tag')
  nav.children[3].click()
  await settle()
  assert.equal(s.requests.at(-1).VivoAPKGroup,groupB.Id)
  assert.equal(s.requests.at(-1).StartIndex,0)
  assert.equal(grid.children[0].getAttribute('data-id'),otherId)
  nav.children[1].click()
  await settle()
  assert.equal(s.requests.at(-1).IsFavorite,true)
  assert.equal(grid.children[0].textContent,'Nenhum canal nesta categoria.')
  s.emit()
  assert.equal(s.host.children.length,2)
  s.change('#/movies')
  assert.equal(s.host.children.length,1)
  assert.equal(s.host.children[0],s.original)
  assert.equal(s.host.getAttribute('data-vivoapk-grouped'),null)
  assert.equal(s.toolbar.getAttribute('data-vivoapk-group-toolbar'),null)
  s.change('#/livetv?tab=2')
  await settle()
  assert.equal(s.host.children.length,2)
  s.setViewer('second')
  s.emit()
  await settle()
  assert.equal(s.host.children.length,2)
  const second=s.host.children[1]
  s.fail()
  second.children[0].children[3].click()
  await settle()
  assert.equal(s.host.children.length,1)
  assert.equal(s.host.getAttribute('data-vivoapk-grouped'),null)
  assert.equal(s.toolbar.getAttribute('data-vivoapk-group-toolbar'),null)
  const fresh=fixture()
  await settle()
  const button=fresh.host.children[1].children[1].children[0].children[1].children[2]
  assert.equal(button.textContent,'Atualizar')
  button.click();button.click()
  await settle()
  assert.equal(fresh.refreshCalls(),1)
  const refreshed=fresh.host.children[1]
  assert.equal(refreshed.children[0].children.length,3)
  assert.equal(refreshed.children[0].children[0].textContent,'Todos (1)')
  assert.equal(refreshed.children[0].children[2].textContent,groupB.Name+' (1)')
  assert.equal(refreshed.children[1].children[0].children[2].textContent,'Catálogo atualizado.')
  fresh.rejectRefresh()
  refreshed.children[1].children[0].children[1].children[2].click()
  await settle()
  assert.equal(refreshed.children[1].children[0].children[2].textContent,'Tenta novamente em 1 min.')
  assert.equal(fresh.host.children[1],refreshed)
  console.log('VIVOAPK_WEB_PROVIDER_GROUP_PANEL=PASS')
  console.log('VIVOAPK_WEB_NATIVE_REFRESH_BUTTON=PASS')
})().catch(err=>{console.error(err);process.exitCode=1})
`
	grouped := exec.CommandContext(t.Context(), node, "-e", groupHarness)
	grouped.Stdin = strings.NewReader(string(vivoapkChannelsOnlyScript))
	out, err = grouped.CombinedOutput()
	if err != nil || !strings.Contains(string(out),"VIVOAPK_WEB_PROVIDER_GROUP_PANEL=PASS") {
		t.Fatalf("customer group panel: %v: %s",err,out)
	}
	t.Log(strings.TrimSpace(string(out)))
}

func webScriptTagString() string { return string(webScriptTag) }
