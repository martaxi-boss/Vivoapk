package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/mosaic"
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
	textTag := `<script id="vivoapkWebText">`
	if strings.Count(page.Body.String(), textTag+string(vivoapkTextScript)+"</script>") != 1 ||
		strings.Contains(get(webHandler(setupState{}), "/web/").Body.String(), textTag) {
		t.Fatal("Web caption client missing or served outside the commercial page")
	}
	t.Run("installedWebLandscape", func(t *testing.T) {
		const original = `{"start_url":"index.html#/home","display":"standalone","icons":[{"src":"favicons/icon.png"}],"orientation":"any"}`
		serve := func(commercial bool, data string) http.Handler {
			return New(Options{
				Database: database{}, Admin: fstest.MapFS{"index.html": {Data: []byte("admin")}},
				AdminAPI: owner("admin api"), Jellyfin: owner("jellyfin"),
				Web: fstest.MapFS{"manifest.json": {Data: []byte(data)}, "index.html": {Data: []byte(webIndex)}},
				SetupRequired: setupState{}.SetupRequired, ChannelsOnlyWeb: commercial,
				Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
			})
		}
		const url = "/web/manifest.json"
		for _, data := range []string{original, `{"start_url":"index.html#/home"}`} {
			h := serve(true, data)
			res := get(h, url)
			var want, got map[string]any
			if res.Code != http.StatusOK || json.Unmarshal([]byte(data), &want) != nil || json.Unmarshal(res.Body.Bytes(), &got) != nil {
				t.Fatal("missing web app manifest")
			}
			want["orientation"] = "landscape"
			if !reflect.DeepEqual(got, want) || res.Header().Get("Cache-Control") != "no-cache" || res.Header().Get("ETag") == "" {
				t.Fatal("manifest must only change orientation and must revalidate")
			}
			req := httptest.NewRequest(http.MethodGet, url, nil)
			req.Header.Set("If-None-Match", res.Header().Get("ETag"))
			cached := httptest.NewRecorder()
			h.ServeHTTP(cached, req)
			if cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
				t.Fatal("manifest validation failed")
			}
		}
		if get(serve(false, original), url).Body.String() != original || get(serve(true, "null"), url).Body.String() != "null" {
			t.Fatal("non-commercial or unsupported manifest changed")
		}
	})
	t.Run("WindowRefresh", TestVivoHostedWebText)
	if page.Code != http.StatusOK || strings.Count(page.Body.String(), tag) != 1 ||
		!strings.Contains(page.Body.String(), tag+string(vivoapkChannelsOnlyScript)+"</script>") ||
		!strings.Contains(page.Body.String(), "<title>Jellyfin</title>") ||
		!strings.Contains(page.Body.String(), webScriptTagString()) {
		t.Fatal("original Web page did not serve exactly one customer extension")
	}
	// The actual browser test below exercises asynchronous native home
	// markup and CSS. Check that the exact native emblem identities are
	// also used by the served extension, not translated display names.
	for kind, emblem := range map[string]string{"livetv": mosaic.EmblemVivoLive, "movies": mosaic.EmblemVivoMovies, "tvshows": mosaic.EmblemVivoSeries} {
		imageTag := library.ImageTag(library.EmblemImage(emblem).URL())
		if !strings.Contains(string(vivoapkChannelsOnlyScript), "tag:'"+imageTag+"'") {
			t.Fatalf("missing native home emblem identity for %s", kind)
		}
	}
	if strings.Contains(get(webHandler(setupState{}), "/web/").Body.String(), tag) {
		t.Fatal("customer presentation leaked into noncommercial Web")
	}
	if get(handler, "/web/main.jellyfin.bundle.js").Body.String() != "console.log('jellyfin')" {
		t.Fatal("original client bundle was modified")
	}
	node, err := exec.LookPath("node")
	if err != nil { t.Fatal("Node is required for customer navigation validation") }
	// Exercise the real commercial extension in isolation. The bridges record
	// requests only. The Android emulator separately checks the actual screen.
	t.Run("mobileLoginLandscape", func(t *testing.T) {
		const scenario = `
const assert = require('node:assert/strict')
const vm = require('node:vm')
const script = require('node:fs').readFileSync(0,'utf8')
function start({mode='mobile',ua='Android 13',portrait=true,app='android',blocked=false,pref=null,touch=5,display=0}={}) {
  const events={}, calls=[],styles={},store={'vivoapk.autoLandscape':pref}
  const listen=(name,fn)=>{(events[name]||=[]).push(fn)}
  const emit=(name,target=win)=>{for(const fn of events[name]||[])fn({target})}
  function make(tag) {
    const a={}
    return {tagName:tag.toUpperCase(),children:[],get lastChild(){return this.children.at(-1)},
      classList:{contains:x=>x==='layout-'+mode},setAttribute(k,v){a[k]=v},getAttribute(k){return a[k]??null},
      removeAttribute(k){delete a[k]},appendChild(n){this.children.push(n);n.parentNode=this;if(n.id)styles[n.id]=n},
      removeChild(n){this.children.splice(this.children.indexOf(n),1);n.parentNode=null},
      addEventListener(k,f){this[k]=()=>f({stopPropagation(){}})}}
  }
  let user='',ready=false
  const drawer=make('ul'),loc={hash:'#/login'},home={getClientRects:()=>ready?[{}]:[]}
  const doc={hidden:false,documentElement:make('html'),head:make('head'),createElement:make,getElementById:id=>styles[id],
    querySelector(s){return s.includes('homeSectionsContainer')?home:s.includes('libraries-subheader')?drawer:null},
    addEventListener:listen}
  const win={cancelAnimationFrame(){},requestAnimationFrame:()=>1,navigator:{userAgent:ua,maxTouchPoints:touch},innerWidth:portrait?390:844,innerHeight:portrait?844:390,
    ApiClient:{ajax(){},getUrl(){return 'https://fixture.invalid'},getCurrentUserId(){return user},serverId(){return 'test'}},
    localStorage:{getItem(k){if(blocked)throw Error('disabled');return store[k]},setItem(k,v){if(blocked)throw Error('disabled');store[k]=v}},
    NativeShell:{enableFullscreen(){calls.push('on');if(app==='fail')throw Error('declined')},disableFullscreen(){calls.push('off')}}
  }
  if(app==='ios'){win.ExpoAppInfo={};win.ReactNativeWebView={}}
  else if(app==='browser')win.screen={orientation:{lock(x){calls.push(x);return {then(_,reject){reject()}}},unlock(){calls.push('unlock')}}}
  else win.NativeInterface={enableFullscreen(){}}
  if(win.screen && display) Object.assign(win.screen,{width:display,height:1200})
  const deferred=win.NativeShell
  const release=win.NativeShell.disableFullscreen
  if(app==='early-android'){
    delete win.NativeShell
    win.NativeInterface={enableFullscreen(){calls.push('native-on')},disableFullscreen(){calls.push('native-off')}}
  }
  vm.runInNewContext(script,{window:win,document:doc,location:loc,addEventListener:listen})
  const follow=()=>emit('polyfinpagechange')
  function login(){user='signed-in';follow();loc.hash='#/home';follow()
    ready=true;follow();follow();emit('viewshow')}
  function logout(){user='';loc.hash='#/login';follow();follow()}
  const button=()=>drawer.children[0]?.children.find(n=>n.getAttribute('role')==='switch')
  return {login,logout,button,store,calls,emit,win,loc,follow,doc,release,deferred}
}
// A clean phone can send the physical subtitle number from item details
// before its first native PlaybackInfo. Only translate unprojected lists.
function initialSubtitle(index, change=()=>{}) {
  const s=start(), w=s.win
  w.NativeShell.AppHost={appVersion:()=>'2.7.3',appName:()=>'Jellyfin for Android'}
  w.NativePlayer={}
  w.ExoPlayer={id:'exoplayer',_nativePlayer:w.NativePlayer,appSettings:{
    enableAutomaticBitrateDetection:()=>false,maxStreamingBitrate:()=>175000
  },play(o){return o.subtitleStreamIndex}}
  s.login()
  const streams=[['Video','h264'],['Audio','eac3'],['Subtitle','subrip'],['Subtitle','subrip'],
    ['Subtitle','subrip'],['Video','png']].map(([Type,Codec],Index)=>({Type,Codec,Index,IsExternal:false}))
  streams.at(-1).CodecTag='MPNG'
  const source={Id:'v1',Container:'mkv',MediaStreams:streams}
  const item={Id:'m1',Type:'Movie',MediaSources:[source]}
  const o={items:[item],mediaSourceId:'v1',subtitleStreamIndex:index}
  change({w,o,item,source,streams})
  const original=JSON.stringify(o)
  const value=w.ExoPlayer.play(o)
  assert.equal(JSON.stringify(o),original)
  assert.equal(w.ExoPlayer.play(o),value)
  return value
}
for (const index of [2,3,4]) assert.equal(initialSubtitle(index),index+1)
assert.equal(initialSubtitle(2,({item,o})=>{item.Type='Episode'; o.startPositionTicks=50000}),3)
assert.equal(initialSubtitle('3'),4)
for(const index of [undefined,null,-1,'-1',0,1,5,6,3.1,'03','3.0','3x',' 3','']) assert.equal(initialSubtitle(index),index)
for(const change of [
  ({w})=>{w.NativeShell.AppHost.appVersion=()=>'2.7.4'},
  ({w})=>{w.NativeShell.AppHost.appName=()=>'Jellyfin Web'},
  ({o})=>{o.mediaSourceId='v2'},
  ({o})=>{o.playFromDownloads=true},
  ({item})=>{item.Type='Audio'},
  ({item})=>{delete item.MediaSources},
  ({item,source})=>{item.MediaSources.push(source)},
  ({source})=>{source.Container='mp4'},
  ({streams})=>{streams[2].IsExternal=true},
  ({streams})=>{streams[2].Codec='ass'},
  ({streams})=>{streams[2].Index=3},
  ({streams})=>{streams[5].Type='EmbeddedImage'},
  ({streams})=>{delete streams[5].CodecTag},
  ({streams})=>{streams.splice(2,0,streams.pop()); streams.forEach((s,i)=>s.Index=i)}
]) assert.equal(initialSubtitle(3,change),3)
// Match only the automatic rate from the same server and the stock
// Android bridge. Do not write to the real appSettings instance.
function nativeQuality(change={}) {
  const s=start(), w=s.win
  w.URL=URL
  s.loc.origin='https://fixture.invalid'
  const sample=Object.assign({
    name:'https://fixture.invalid/Playback/BitrateTest?Size=1000000',
    initiatorType:'xmlhttprequest',responseStatus:200,fetchStart:500,
    responseEnd:1000,encodedBodySize:1048576,transferSize:1048876
  },change.sample)
  if (change.full) w.PerformanceObserver=function (fn) { this.observe=()=>fn({getEntries:()=>[sample]}) }
  w.performance={now(){return change.now||1100},getEntriesByType(){return change.full?[]:[sample]}}
  w.navigator.connection={downlinkMax:change.hint===undefined?2:change.hint,saveData:change.saving}
  const settings={
    enableAutomaticBitrateDetection(local,kind){return change.auto!==false},
    maxStreamingBitrate(local,kind){
      assert.equal(arguments.length,2)
      return local?140000000:(change.rate||175000)
    }
  }
  w.NativePlayer={}
  w.ExoPlayer={id:'exoplayer',appSettings:settings,_nativePlayer:change.unrelated?{}:w.NativePlayer,
    play(options){
      const a=this.appSettings
      assert.equal(a.maxStreamingBitrate(true,'Video'),140000000)
      assert.equal(a.maxStreamingBitrate(false,'Audio'),change.rate||175000)
      if(change.failed)throw Error('player failure')
      return a.maxStreamingBitrate(false,'Video')
    }}
  s.login()
  const p=w.ExoPlayer, fn=p.play
  s.follow()
  assert.equal(p.play,fn)
  let result
  try { result=p.play({items:[{Type:change.type || 'Movie'}]}) }
  finally {assert.equal(p.appSettings,settings)}
  return result
}
assert.equal(nativeQuality(),2000000)
assert.equal(nativeQuality({full:true}),2000000)
assert.equal(nativeQuality({type:'Episode',sample:{responseEnd:4000},now:4100}),1677721)
assert.equal(nativeQuality({rate:4000000}),4000000)
assert.throws(()=>nativeQuality({failed:true}),/player failure/)
for(const change of [{auto:false},{hint:0},{hint:Infinity},{hint:1},{saving:true},{unrelated:true},{now:61001},
  {type:'TvChannel'},{sample:{responseStatus:403}},{sample:{name:'https://other.invalid/Playback/BitrateTest?Size=1000000'}},
  {sample:{encodedBodySize:1024}},{sample:{transferSize:0}},{sample:{responseEnd:500}},
  {sample:{responseEnd:42000},now:42002}]) assert.equal(nativeQuality(change),175000)
// Recreate one valid measurement, then the Web cache hit on resume.
function replayQuality(change={}) {
  const s=start(),w=s.win, observers=new Set()
  let now=1100,auto=true
  w.URL=URL;s.loc.origin='https://fixture.invalid'
  const sample={name:'https://fixture.invalid/Playback/BitrateTest?Size=1000000',
    initiatorType:'xmlhttprequest',responseStatus:200,fetchStart:500,
    responseEnd:1000,encodedBodySize:1048576,transferSize:1048876}
  w.performance={now:()=>now,getEntriesByType:()=>[sample]}
  const link=w.navigator.connection={downlinkMax:2,type:'wifi',effectiveType:'4g',
    addEventListener:(k,fn)=>observers.add(fn),removeEventListener:(k,fn)=>observers.delete(fn)}
  const settings={enableAutomaticBitrateDetection:()=>auto,maxStreamingBitrate:()=>175000}
  w.NativePlayer={}
  w.ExoPlayer={id:'exoplayer',appSettings:settings,_nativePlayer:w.NativePlayer,
    play(){return this.appSettings.maxStreamingBitrate(false,'Video')}}
  s.login()
  const item={Type:'Movie',Id:'movie'}
  const play=t=>w.ExoPlayer.play({items:[item],startPositionTicks:t})
  assert.equal(play(0),2000000)
  now=change.now||85000
  if(change.switch)for(const f of observers)f()
  if(change.offline)s.emit('offline')
  if(change.save)link.saveData=true
  if(change.network)link.effectiveType='3g'
  if(change.manual)auto=false
  if(change.item)item.Id='other'
  if(change.account)w.ApiClient.getCurrentUserId=()=> 'other'
  if(change.server)w.ApiClient.serverId=()=> 'other'
  if(change.logout){s.logout();s.login()}
  if(change.newProbe)sample.responseEnd=1400
  if(change.failed)sample.responseStatus=503
  const result=play(change.restart?0:100000000)
  assert.equal(w.ExoPlayer.appSettings,settings)
  assert.ok(observers.size<=1)
  if(change.expire){now=3601000;return play(120000000)}
  return result
}
assert.equal(replayQuality(),2000000)
for(const key of ['switch','offline','save','manual','network','item','account','server','logout',
  'newProbe','failed','restart','expire'])assert.equal(replayQuality({[key]:true}),175000,key)
console.log('VIVOAPK_ANDROID_RESUME_RATE=PASS')
// Register once on the Android shell, never on a desktop or Apple host.
for (const app of ['android','browser','ios']) {
  const s=start({app,portrait:false}),w=s.win,events=new Set()
  w.DeviceMotionEvent=class {}
  w.addEventListener=(name,fn)=>{if(name==='devicemotion')events.add(fn)}
  w.removeEventListener=(name,fn)=>{if(name==='devicemotion')events.delete(fn)}
  s.loc.protocol='https:'
  const settings=Object.freeze({enableAutomaticBitrateDetection:()=>false})
  const options=Object.freeze({items:[{Type:'Movie'}],fullscreen:true})
  const answer={}, playCalls=[]
  const xhr=w.XMLHttpRequest=class {open(){} send(){}}
  const {open,send}=xhr.prototype
  const canPlayItem=(item,opts)=>item.MediaType==='Video'&&opts.fullscreen
  w.NativePlayer={}
  w.MediaSource=class {}
  w.HTMLVideoElement=class {}
  const web={id:'htmlvideoplayer',isLocalPlayer:true,canPlayMediaType:()=>true}
  const player=w.ExoPlayer={id:'exoplayer',_nativePlayer:w.NativePlayer,appSettings:settings,
    playbackManager:{getPlayers:()=>[player,web]},canPlayItem,
    play(...args){assert.equal(this,player);playCalls.push(args);return answer}}
  s.emit('pagehide');s.emit('pageshow');s.login()
  assert.equal(events.size,app==='android'?1:0)
  if(app!=='android')continue
  const initial=s.calls.length
  const tilt=(x,y)=>{for(const fn of events)fn({accelerationIncludingGravity:{x,y}})}
  tilt(0,9.8);tilt(0,0);tilt(null,7)
  assert.equal(s.calls.length,initial)
  tilt(9.8,0);tilt(9.8,0);tilt(9,4)
  assert.deepEqual(s.calls.slice(initial),['on'])
  tilt(8,5);tilt(0,9.8);tilt(0,9.8)
  assert.deepEqual(s.calls.slice(initial),['on','on'])
  tilt(-9.8,0);tilt(0,9.8)
  assert.deepEqual(s.calls.slice(initial),['on','on','on','on'])
  assert.equal(player.canPlayItem,canPlayItem)
  assert.equal(player.canPlayItem({MediaType:'Video'},options),true)
  assert.equal(player.canPlayItem({MediaType:'Audio'},options),false)
  assert.equal(playCalls.length,0)
  assert.equal(player.play(options,42),answer)
  assert.equal(playCalls.length,1)
  assert.equal(playCalls[0][0],options)
  assert.equal(playCalls[0][1],42)
  assert.equal(player.appSettings,settings)
  assert.equal(xhr.prototype.open,open)
  assert.equal(xhr.prototype.send,send)
  // Reproduce a locked return to the opposite landscape side. The
  // document compensates for that mismatch until Android catches up.
  const half=()=>s.doc.documentElement.getAttribute('data-vivoapk-half-turn')
  const sensor={type:'landscape-primary',angle:90}
  w.screen={orientation:sensor}
  tilt(9.8,0)
  assert.equal(half(),null)
  const aligned=s.calls.length
  tilt(-9.8,0);tilt(-9.7,0);tilt(-9.8,0)
  assert.equal(half(),'1')
  assert.equal(s.calls.length,aligned+1)
  sensor.type='landscape-secondary';sensor.angle=270
  s.emit('orientationchange')
  assert.equal(half(),null)
  tilt(9.8,0)
  assert.equal(half(),'1')
  tilt(0,9.8)
  assert.equal(half(),null)
  tilt(9.8,0)
  assert.equal(half(),'1')
  s.emit('pagehide');assert.equal(events.size,0)
  assert.equal(half(),null)
  console.log('VIVOAPK_ANDROID_HALF_TURN=PASS')
}
console.log('VIVOAPK_ANDROID_TILT=PASS')
function size(s,portrait){
  s.win.innerWidth=portrait?390:844;s.win.innerHeight=portrait?844:390
  s.emit('resize')
}
for(const opt of [{},{portrait:false},{mode:'desktop',ua:'Tablet'},{app:'ios',ua:'iPhone'},
    {app:'ios',ua:'Macintosh'},{pref:'0'},{blocked:true}]){
  for(const path of ['#/details?id=movie','#!/details?id=episode','#/details?id=channel']){
    const s=start(opt)
    assert.deepEqual(s.calls,['on']) // Already requested on the sign-in form.
    size(s,false);s.login()
    assert.equal(s.button(),undefined)
    assert.notEqual(s.win.NativeShell.disableFullscreen,s.release)
    s.loc.hash=path;s.follow()
    s.loc.hash='#/videoosd?item=1';s.follow()
    s.win.NativeShell.enableFullscreen()
    s.win.NativeShell.disableFullscreen() // actual Jellyfin Web viewbeforehide
    s.loc.hash=path;s.emit('popstate');s.follow()
    const saved=s.win.ApiClient
    delete s.win.ApiClient;s.follow()
    s.win.ApiClient=saved
    s.loc.hash='#/movies?tab=0';s.emit('popstate')
    // Jellyfin bubbles pagehide/pageshow from a view. Only the outer
    // window's pagehide ends the document's orientation ownership.
    s.emit('pagehide',s.doc.documentElement)
    s.emit('pageshow',s.doc.documentElement)
    s.follow()
    assert.deepEqual(s.calls,['on','on'])
    assert.notEqual(s.win.NativeShell.disableFullscreen,s.release)
    s.loc.hash='#/home';s.emit('popstate');s.follow()
    assert.deepEqual(s.calls,['on','on']) // no release on either Back
    // A native reset independent of NativeShell can still change the viewport.
    s.loc.hash=path;s.follow()
    size(s,true);s.emit('orientationchange');size(s,true);s.emit('focus')
    assert.deepEqual(s.calls,['on','on','on'])
    size(s,false);s.doc.hidden=true;size(s,true)
    assert.equal(s.calls.length,3)
    s.doc.hidden=false;s.emit('visibilitychange');s.emit('webkitfullscreenchange')
    assert.equal(s.calls.length,4)
    size(s,false);s.logout()
    assert.equal(s.calls.length,4) // still on the same hosted form
    s.emit('pagehide');s.emit('pagehide');s.emit('resize')
    assert.equal(s.win.NativeShell.disableFullscreen,s.release)
    assert.deepEqual(s.calls,['on','on','on','on','off'])
    s.emit('pageshow');s.emit('viewshow')
    assert.deepEqual(s.calls,['on','on','on','on','off','on'])
  }
}
{
  const layout=start()
  layout.win.MutationObserver=class { observe(){} disconnect(){} }
  layout.follow()
  const css=layout.doc.getElementById('vivoapkHomeTilesStyle').textContent
  const bar='.MuiAppBar-root.MuiAppBar-positionFixed'
  assert(css.includes(bar+'{position:sticky!important'))
  assert(css.includes(bar+' + div[aria-hidden="true"]{display:none!important}'))
}
// Android registers NativeInterface before loading the hosted document.
// Its deferred NativeShell must inherit the same request without an unlock.
{
  const s=start({app:'early-android',portrait:true})
  assert.deepEqual(s.calls,['native-on'])
  assert(s.doc.getElementById('vivoapkHomeTilesStyle').textContent.includes('min-aspect-ratio:1/1'))
  size(s,false)
  s.win.NativeShell=s.deferred
  s.login()
  for (const hash of ['#/movies?tab=0','#/details?id=movie','#/videoosd?item=1','#/details?id=movie','#/movies?tab=0','#/home']){
    s.loc.hash=hash;s.emit('popstate');s.follow()
    s.win.NativeShell.disableFullscreen()
  }
  assert.deepEqual(s.calls,['native-on'])
  s.emit('pagehide')
  assert.deepEqual(s.calls,['native-on','off'])
}
for (const app of ['ios','android']){
  const s=start({app})
  const original=s.win.NativeShell
  const replacement={enableFullscreen(){s.calls.push('new-on')},disableFullscreen(){s.calls.push('new-off')}}
  s.win.NativeShell=replacement;s.emit('popstate')
  assert.equal(original.disableFullscreen,s.release)
  s.win.NativeShell.disableFullscreen()
  s.emit('viewshow')
  assert.deepEqual(s.calls,['on'])
  s.emit('pagehide')
  assert.deepEqual(s.calls,['on','new-off'])
}
const early=start({portrait:false})
early.win.screen={orientation:{type:'portrait-primary'}}
early.emit('orientationchange');size(early,true);early.emit('orientationchange')
assert.deepEqual(early.calls,['on','on'])
const flip=start({portrait:false})
flip.win.screen={orientation:{angle:270}}
flip.emit('resize');size(flip,true)
assert.equal(flip.doc.documentElement.getAttribute('data-vivoapk-reverse'),'1')
flip.win.screen.orientation.angle=90;size(flip,false)
assert.equal(flip.doc.documentElement.getAttribute('data-vivoapk-reverse'),null)
const tv=start({mode:'tv',portrait:false})
tv.login();tv.logout();tv.emit('pagehide');assert.deepEqual(tv.calls,[])
for(const opt of [{},{mode:'desktop',ua:'Unknown'},{ua:'Windows NT'}]){
  const denied=start({...opt,app:'browser'});denied.login()
  denied.emit('pagehide',denied.doc.documentElement)
  denied.emit('pageshow',denied.doc.documentElement)
  assert.deepEqual(denied.calls,['landscape'])
  for(let i=0;i<8;i++){denied.emit('resize');denied.emit('viewshow');denied.emit('focus')}
  denied.doc.fullscreenElement={};denied.emit('fullscreenchange')
  denied.logout();denied.emit('pagehide')
  assert.deepEqual(denied.calls,['landscape','landscape'])
}
const narrow=start({mode:'desktop',app:'browser',ua:'X11',touch:0,display:1920})
narrow.login();narrow.logout();assert.deepEqual(narrow.calls,[])
const permitted=start({mode:'desktop',app:'browser',ua:'X11',touch:0,display:900})
permitted.win.screen.orientation.lock=x=>permitted.calls.push(x)
permitted.login();size(permitted,false);size(permitted,true);permitted.emit('pagehide')
assert.deepEqual(permitted.calls,['landscape','landscape','unlock'])
const late=start({app:'browser'})
late.win.NativeInterface={enableFullscreen(){}}
late.login();late.win.NativeShell.disableFullscreen();late.emit('pagehide')
assert.deepEqual(late.calls,['landscape','on','off'])
console.log('VIVOAPK_LANDSCAPE_BACK=PASS')
const failed=start({app:'fail'});failed.login();failed.logout();failed.emit('pagehide')
assert.equal(failed.win.NativeShell.disableFullscreen,failed.release)
assert.deepEqual(failed.calls,['on'])
console.log('VIVOAPK_LANDSCAPE_DOCUMENT=PASS')
console.log('VIVOAPK_MOBILE_LOGIN_LANDSCAPE=PASS')
`
		cmd := exec.CommandContext(t.Context(), node, "-e", scenario)
		cmd.Stdin = strings.NewReader(string(vivoapkChannelsOnlyScript))
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "VIVOAPK_MOBILE_LOGIN_LANDSCAPE=PASS") {
			t.Fatalf("mobile login orientation: %v: %s", err, out)
		}
		t.Log(strings.TrimSpace(string(out)))
	})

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
for(const path of ['#/home','#/details?id=abc','#/videoosd','#/livetv-other?tab=0','#/list?type=Programs']){
  const s=scenario(path)
  assert.equal(s.loc.hash,path)
  assert.equal(s.redirects.length,0)
  assert.equal(Object.keys(s.styles).length,0)
}
for(const [before,after] of [
  ['#/movies?tab=1','#/movies?tab=0'],
  ['#/tv?tab=1&tab=2','#/tv?tab=0'],
  ['#!/tv?tab=0','#!/tv?tab=0']
]){
  const v=scenario(before)
  assert.equal(v.loc.hash,after)
  assert.equal(v.doc.documentElement.getAttribute('data-vivoapk-live'),null)
  assert.equal(v.button.getAttribute('aria-disabled'),null)
}
const s=scenario('#/home')
for(const [from,to] of [
  ['#/livetv?collectionType=livetv','#/livetv?collectionType=livetv&tab=2'],
  ['#/movies?tab=1','#/movies?tab=0'],
  ['#/tv?tab=1','#/tv?tab=0'],
  ['#/tv?tab=2&topParentId=0123456789abcdef0123456789abcdef','#/tv?topParentId=0123456789abcdef0123456789abcdef&tab=0'],
  ['#/movies?tab=1&topParentId=invalid','#/movies?tab=1&topParentId=invalid'],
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
    get lastChild(){return children.at(-1)||null},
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
const modernDrawer='ul[aria-labelledby="libraries-subheader"]',legacyDrawer='.mainDrawer .libraryMenuOptions'
function drawerFixture(legacy) {
  const drawer=element(legacy?'div':'ul')
  for(const name of ['TV ao vivo','Filmes','Séries']){
    const row=element(legacy?'div':'li');row.textContent=name;drawer.appendChild(row)
  }
  return drawer
}
function fixture(legacy=false) {
  const host=element('div'), original=element('div'), toolbar=element('div')
  const drawer=drawerFixture(legacy)
  const menu=element('button',{'aria-controls':'library-view-menu'})
  menu.closest=()=>toolbar
  host.appendChild(original)
  const head=element('head'), html=element('html'), docEvents={},events={},requests=[]
  const doc={head,documentElement:html,createElement:element,
    getElementById:id=>head.children.find(n=>n.id===id)||null,
    querySelector:s=>s===(legacy?legacyDrawer:modernDrawer)?drawer:s==='#liveTvPage .itemsContainer'?host:s==='button[aria-controls="library-view-menu"]'?menu:null,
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
  return {host,original,toolbar,drawer,requests,emit,change,loc,setViewer(v){viewer=v},fail(){rejectNext=true},refreshCalls:()=>refreshCalls,rejectRefresh(){refreshRejected=true}}
}
const settle=()=>new Promise(resolve=>setImmediate(resolve))

// The real drawer button has an accessible name and two child elements.
// Our minimal DOM fixture does not aggregate descendant textContent.
// Assert the shared native structure in all three libraries and legacy home.
function assertRefreshButton(button) {
  assert.equal(button.getAttribute('aria-label'),'Atualizar catálogo')
  assert.equal(button.children.length,2)
  assert.equal(button.children[0].className,'material-icons refresh vivoapkRefreshIcon')
  assert.equal(button.children[0].getAttribute('aria-hidden'),'true')
  assert.equal(button.children[1].className,'vivoapkMenuRefreshLabel')
  assert.equal(button.children[1].textContent,'Atualizar')
}

const movieLibrary='3'.repeat(32),seriesLibrary='4'.repeat(32),genreFirst='5'.repeat(32),genreSecond='6'.repeat(32),titleId='7'.repeat(32)
function vodFixture(kind,parent,range) {
  const host=element('div'),original=element('div'),toolbar=element('div'),body=element('div')
  const drawer=drawerFixture(false)
  body.classList={contains:n=>n==='padded-bottom-page'}
  body.appendChild(host);host.appendChild(original)
  const menu=element('button',{'aria-controls':'library-view-menu','tabindex':'0'})
  menu.closest=()=>toolbar
  const head=element('head'),html=element('html'),docEvents={},requests=[]
  const loc={hash:'#/'+kind+'?topParentId='+parent+'&tab=0',replace(next){this.hash=next}}
  const doc={head,documentElement:html,createElement:element,
    getElementById:id=>head.children.find(n=>n.id===id)||null,
    querySelector:s=>s===modernDrawer?drawer:s===(kind==='movies'?'#moviesPage .itemsContainer':'#tvshowsPage .itemsContainer')?host:s==='button[aria-controls="library-view-menu"]'?menu:null,
    addEventListener:(type,fn)=>{(docEvents[type]||=[]).push(fn)}}
  const itemType=kind==='movies'?'Movie':'Series'
  let removed=false
  const api={getCurrentUserId:()=> 'first',serverId:()=> 'server',
    getUrl:(path,args)=>({path,args}),
    ajax:({type,url})=>{assert.equal(type,'POST');assert.equal(url.path,'Polyfin/LiveTv/Refresh');removed=true;return Promise.resolve({Updated:true})},
    getJSON:({path,args})=>{
      requests.push({path,args:{...args}})
      if(path==='UserViews')return Promise.resolve({Items:[{Id:movieLibrary,CollectionType:'movies'},{Id:seriesLibrary,CollectionType:'tvshows'}]})
      assert.equal(args.ParentId,kind==='movies'?movieLibrary:seriesLibrary)
      if(path==='Genres'){
        assert.equal(args.IncludeItemTypes,itemType)
        return Promise.resolve({Items:removed?[{Id:genreSecond,Name:'A second'}]:[{Id:genreFirst,Name:'Z first'},{Id:genreSecond,Name:'A second'}]})
      }
      const resume=path==='UserItems/Resume'
      assert.equal(args.IncludeItemTypes,resume&&kind==='tv'?'Episode':itemType)
      const item={Id:titleId,Type:args.IncludeItemTypes,Name:'Title <literal>',ImageTags:{Primary:'fixture-tag'},UserData:{PlaybackPositionTicks:resume?123:0}}
      if(resume&&kind==='tv'){item.ImageTags={};item.SeriesId=seriesLibrary;item.SeriesPrimaryImageTag='series-tag';item.PrimaryImageItemId=seriesLibrary;item.PrimaryImageTag='series-tag';item.SeriesName='Series'}
      if(resume && range)return Promise.resolve({Items:args.StartIndex<range.n?[item]:[],TotalRecordCount:range.n})
      if(path==='Items/Latest')return Promise.resolve([item])
      assert.ok(path==='Items'||resume)
      return Promise.resolve({Items:[item],TotalRecordCount:args.GenreIds===genreFirst?101:1})
    }}
  const window={ApiClient:api}
  const emit=()=>{for(const fn of docEvents.polyfinpagechange||[])fn()}
  vm.runInNewContext(script,{window,document:doc,location:loc,addEventListener:()=>{}})
  return {host,body,toolbar,html,menu,drawer,requests,emit,loc,api,change(hash){loc.hash=hash;emit()}}
}
// The original Jellyfin Web player takes its own route. Only a direct
// return to the same user's library should recover its resume filter.
async function checkResumeReturn(kind,parent,action) {
  const s=vodFixture(kind,parent)
  await settle()
  const original=s.loc.hash
  const toResume=()=>s.host.children[1].children[0].children[3].click()
  if(action!=='fresh') {
    toResume()
    await settle()
    assert.equal(s.requests.at(-1).path,'UserItems/Resume')
    const card=s.host.children[1].children[1].children[1].children[0]
    assert.equal(card.getAttribute('data-action'),'resume')
    card.click()
  }
  s.change(action==='details'?'#/details?id='+titleId:'#/video')
  s.emit()
  assert.equal(s.host.children.length,1)
  if(action==='home')s.change('#/home')
  if(action==='account')s.api.getCurrentUserId=()=> 'other'
  if(action==='server')s.api.serverId=()=> 'second'
  s.change(original)
  s.emit()
  await settle()
  const resume=action==='resume'
  assert.equal(s.requests.at(-1).path,resume?'UserItems/Resume':'Items',kind+' '+action)
  assert.equal(s.host.children[1].children[0].children[3].getAttribute('aria-pressed'),String(resume))
  assert.equal(s.host.children.length,2)
  if(resume){
    assert.equal(s.requests.at(-1).args.IncludeItemTypes,kind==='tv'?'Episode':'Movie')
    assert.equal(s.requests.filter(q=>q.path==='UserItems/Resume').length,2)
    s.change('#/home')
    s.change(original)
    await settle()
    assert.equal(s.requests.at(-1).path,'Items')
  }
}
async function checkResumePage(count) {
  const total={n:101}
  const s=vodFixture('movies',movieLibrary,total)
  await settle()
  const original=s.loc.hash
  const panel=s.host.children[1]
  panel.children[0].children[3].click()
  await settle()
  panel.children[1].children[0].children[1].children[1].click()
  await settle()
  assert.equal(s.requests.at(-1).args.StartIndex,100)
  panel.children[1].children[1].children[0].click()
  s.change('#/video?mode=play')
  total.n=count
  s.change(original)
  await settle()
  assert.equal(s.requests.at(-1).path,'UserItems/Resume')
  assert.equal(s.requests.at(-1).args.StartIndex,count>100?100:0)
  assert.equal(s.host.children[1].children[0].children[3].getAttribute('aria-pressed'),'true')
}
async function checkVOD(kind,parent) {
  const s=vodFixture(kind,parent)
  await settle()
  const panel=s.host.children[1],nav=panel.children[0],main=panel.children[1],bar=main.children[0],grid=main.children[1]
  assert.equal(s.host.children.length,2)
  assert.equal(s.body.getAttribute('data-vivoapk-vod-body'),'1')
  assert.equal(s.toolbar.getAttribute('data-vivoapk-group-toolbar'),'1')
  assert.equal(s.menu.getAttribute('aria-label'),kind==='movies'?'Filmes':'Séries')
  assert.equal(nav.children[4].textContent,'Z first')
  assert.equal(nav.children[5].textContent,'A second')
  assert.equal(s.requests.at(-1).args.GenreIds,genreFirst)
  assert.equal(s.requests.at(-1).args.ParentId,parent)
  assert.equal(grid.children[0].getAttribute('data-action'),'link')
  assert.equal(grid.children[0].getAttribute('data-isfolder'),kind==='movies'?'false':'true')
  assert.equal(grid.children[0].children[1].textContent,'Title <literal>')
  bar.children[1].children[1].click()
  await settle()
  assert.equal(s.requests.at(-1).args.StartIndex,100)
  nav.children[5].click()
  await settle()
  assert.equal(s.requests.at(-1).args.GenreIds,genreSecond)
  assert.equal(s.requests.at(-1).args.StartIndex,0)
  assert.equal(bar.children[1].children.length,3)
  const sort=bar.children[1].children[2]
  sort.value='2';for(const fn of sort.events.change||[])fn()
  await settle()
  assert.equal(s.requests.at(-1).args.SortBy,'DateCreated')
  assert.equal(s.requests.at(-1).args.SortOrder,'Descending')
  nav.children[1].click()
  await settle()
  assert.equal(s.requests.at(-1).args.IsFavorite,true)
  nav.children[2].click()
  await settle()
  assert.equal(s.requests.at(-1).path,'Items/Latest')
  assert.equal(bar.children[1].children[1].disabled,true)
  nav.children[3].click()
  await settle()
  assert.equal(s.requests.at(-1).path,'UserItems/Resume')
  assert.equal(grid.children[0].getAttribute('data-action'),'resume')
  assert.equal(grid.children[0].getAttribute('data-positionticks'),'123')
  if(kind==='tv')assert.equal(grid.children[0].children[0].src.args.tag,'series-tag')
  s.emit()
  assert.equal(s.host.children.length,2)
  assert.equal(s.drawer.children.length,4)
  assertRefreshButton(s.drawer.children[3].children[0])
  s.drawer.children[3].children[0].click()
  await settle()
  assert.equal(s.drawer.children[3].children[1].textContent,'Catálogo atualizado.')
  assert.equal(s.host.children.length,2)
  assert.equal(s.host.children[1].children[0].children.length,5)
  assert.equal(s.host.children[1].children[0].children[4].textContent,'A second')
  s.change('#/details?id='+titleId)
  assert.equal(s.host.children.length,1)
  assert.equal(s.body.getAttribute('data-vivoapk-vod-body'),null)
  assert.equal(s.menu.getAttribute('aria-label'),null)
  assert.equal(s.html.getAttribute('data-vivoapk-vod'),null)
}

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
  assert.equal(fresh.host.children[1].children[1].children[0].children[1].children.length,2)
  assert.equal(fresh.drawer.children.length,4)
  assert.equal(fresh.drawer.children[2].textContent,'Séries')
  const button=fresh.drawer.children[3].children[0]
  assertRefreshButton(button)
  fresh.emit();fresh.emit()
  assert.equal(fresh.drawer.children.length,4)
  button.click();button.click()
  await settle()
  assert.equal(fresh.refreshCalls(),1)
  const refreshed=fresh.host.children[1]
  assert.equal(refreshed.children[0].children.length,3)
  assert.equal(refreshed.children[0].children[0].textContent,'Todos (1)')
  assert.equal(refreshed.children[0].children[2].textContent,groupB.Name+' (1)')
  assert.equal(fresh.drawer.children[3].children[1].textContent,'Catálogo atualizado.')
  fresh.rejectRefresh()
  fresh.drawer.children[3].children[0].click()
  await settle()
  assert.equal(fresh.drawer.children[3].children[1].textContent,'Tenta novamente em 1 min.')
  assert.equal(fresh.host.children[1],refreshed)
  const home=fixture(true)
  await settle()
  home.change('#/home')
  assert.equal(home.host.children.length,1)
  assert.equal(home.drawer.children.length,4)
  assertRefreshButton(home.drawer.children[3].children[0])
  home.drawer.children[3].children[0].click()
  await settle()
  assert.equal(home.refreshCalls(),1)
  assert.equal(home.drawer.children[3].children[1].textContent,'Catálogo atualizado.')
  home.setViewer('');home.emit()
  assert.equal(home.drawer.children.length,3)
  console.log('VIVOAPK_WEB_SINGLE_DRAWER_REFRESH=PASS')
  for(const action of ['resume','fresh','details','home','account','server']){
    await checkResumeReturn('movies',movieLibrary,action)
    await checkResumeReturn('tv',seriesLibrary,action)
  }
  for(const n of [101,100,0])await checkResumePage(n)
  console.log('VIVOAPK_WEB_RESUME_RETURN=PASS')
  await checkVOD('movies',movieLibrary)
  await checkVOD('tv',seriesLibrary)
  const wrong=vodFixture('movies',seriesLibrary)
  await settle()
  assert.equal(wrong.host.children.length,1)
  assert.equal(wrong.requests.length,1)
  console.log('VIVOAPK_WEB_SINGLE_VOD_PANELS=PASS')
  console.log('VIVOAPK_WEB_PROVIDER_GROUP_PANEL=PASS')
  console.log('VIVOAPK_WEB_NATIVE_REFRESH_BUTTON=PASS')
})().catch(err=>{console.error(err);process.exitCode=1})
`
	grouped := exec.CommandContext(t.Context(), node, "-e", groupHarness)
	grouped.Stdin = strings.NewReader(string(vivoapkChannelsOnlyScript))
	out, err = grouped.CombinedOutput()
	if err != nil || !strings.Contains(string(out),"VIVOAPK_WEB_PROVIDER_GROUP_PANEL=PASS") || !strings.Contains(string(out),"VIVOAPK_WEB_SINGLE_VOD_PANELS=PASS") || !strings.Contains(string(out),"VIVOAPK_WEB_SINGLE_DRAWER_REFRESH=PASS") {
		t.Fatalf("customer group panel: %v: %s",err,out)
	}
	t.Log(strings.TrimSpace(string(out)))

	// A real Chromium DOM using the official v12.4 libraryTiles/cardBuilder
	// structure; render the home only after the extension is already
	// running, and finish the lazy image after the page event. Computed
	// styles, not mere string presence, must prove the contract.
	t.Run("nativeHomeTilesBrowser",func(t *testing.T){
		var browser string
		for _,name:=range []string{"google-chrome","chromium","chromium-browser","google-chrome-stable"} {
			if found,err:=exec.LookPath(name);err==nil{browser=found;break}
		}
		if browser==""{t.Fatal("Chromium is required for native home presentation validation")}
		const scenario = `
<script>
function check(ok,label){if(!ok)throw new Error(label)}
function card(kind,type,tag,loaded){
 var c=document.createElement('div')
 c.className='card';c.setAttribute('data-type',type);c.setAttribute('data-collectiontype',kind)
 c.innerHTML='<div class="cardBox"><div class="cardScalable"><div class="cardPadder"></div><a class="cardContent cardImageContainer lazy" aria-label="Native tile"></a></div><div class="cardFooter">Native title</div></div>'
 var img=c.querySelector('.cardContent')
 img.setAttribute('data-src','https://fixture.invalid/Items/id/Images/Primary?tag='+tag)
 if(loaded){load(c,tag)}
 return c
}
function load(c,tag){
 var img=c.querySelector('.cardContent')
 img.style.backgroundImage='url("data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7#'+tag+'")'
 img.removeAttribute('data-src')
}
function hidden(c){return getComputedStyle(c.querySelector('.cardFooter')).display==='none'}
function tick(){return new Promise(function(resolve){setTimeout(resolve,30)})}
window.addEventListener('DOMContentLoaded',async function(){
 try {
  await tick()
  var home=document.createElement('div')
  home.id='indexPage';home.className='page homePage'
  home.innerHTML='<div id="homeTab"><div class="sections homeSectionsContainer"><div class="verticalSection section0"><div class="itemsContainer"></div></div></div></div>'
  document.body.appendChild(home)
  var row=home.querySelector('.itemsContainer')
  var tags=['5a1aae4eabbb2de82c7e488497782037','aad3bfa7d3a34b03830bccaec181b580','d9302225c89abe64b6ea9613205cc749']
  var live=card('livetv','UserView',tags[0],false),movie=card('movies','CollectionFolder',tags[1],false),series=card('tvshows','CollectionFolder',tags[2],false)
  var wrong=card('movies','CollectionFolder','different',true), other=card('movies','Movie',tags[1],true)
  ;[live,movie,series,wrong,other].forEach(function(c){row.appendChild(c)})
  await tick()
  check(!hidden(live)&&!hidden(movie)&&!hidden(series),'unloaded title lost')
  ;[live,movie,series].forEach(function(c,i){load(c,tags[i])})
  await tick()
  check(hidden(live)&&hidden(movie)&&hidden(series),'loaded native footer not hidden')
  check(!hidden(wrong)&&!hidden(other),'unrelated footer hidden')
  check(live.querySelector('.cardContent').getAttribute('aria-label')==='Native tile','accessible label lost')
  live.querySelector('.cardContent').style.backgroundImage='none'
  live.querySelector('.cardContent').setAttribute('data-src','pending')
  await tick()
  check(!hidden(live),'fallback caption not restored')
  load(live,tags[0])
  await tick()
  check(hidden(live),'reloaded footer visible')
  document.body.setAttribute('data-vivoapk-browser-result','PASS')
 } catch(e) { document.body.setAttribute('data-vivoapk-browser-result','FAIL '+e.message) }
})
</script>`
		html:="<!doctype html><html><head><meta charset=utf-8><script>location.hash='#/home'</script><script>"+string(vivoapkChannelsOnlyScript)+"</script>"+scenario+"</head><body></body></html>"
		path:=filepath.Join(t.TempDir(),"native-home.html")
		if err:=os.WriteFile(path,[]byte(html),0600);err!=nil{t.Fatal(err)}
		out,err:=exec.CommandContext(t.Context(),browser,"--headless","--disable-gpu","--no-sandbox","--no-first-run","--disable-background-networking","--disable-dev-shm-usage","--user-data-dir="+filepath.Join(t.TempDir(),"profile"),"--virtual-time-budget=5000","--dump-dom","file://"+path).CombinedOutput()
		if err!=nil||!strings.Contains(string(out),`data-vivoapk-browser-result="PASS"`){
			msg:=string(out);if len(msg)>4000{msg=msg[len(msg)-4000:]}
			t.Fatalf("native home browser: %v: %s",err,msg)
		}
		t.Log("VIVOAPK_NATIVE_HOME_ASYNC_BROWSER=PASS")
	})
}

func webScriptTagString() string { return string(webScriptTag) }
