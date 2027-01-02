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
console.log('MKV_HANDOFF_GUARDS=PASS')
