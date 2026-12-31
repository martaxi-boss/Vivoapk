// Real Jellyfin webOS frontend and hosted Web UI. The webOS hardware APIs
// and remote input are simulated; Chrome does the actual decoding.
'use strict'
const { chromium } = require('playwright-core')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const http = require('node:http')
const https = require('node:https')
const crypto = require('node:crypto')
const { execFileSync } = require('node:child_process')
const assert = require('node:assert/strict')
const temp = process.env.RUNNER_TEMP
const lg = path.join(temp, 'lg/frontend')
const root = new URL(process.argv[2])
assert(root.protocol === 'http:' && root.hostname === '127.0.0.1' && root.port)
const login = process.argv[3]
const password = fs.readFileSync(0,'utf8').trim()
assert(login === 'fixture-vod' && password.length >= 20)
const work = fs.mkdtempSync(path.join(os.tmpdir(),'lg-ui-'))
const key = path.join(work,'key.pem'), cert=path.join(work,'cert.pem')
execFileSync('openssl',['req','-x509','-newkey','rsa:2048','-nodes','-days','1',
  '-subj','/CN=localhost','-addext','subjectAltName=IP:127.0.0.1',
  '-keyout',key,'-out',cert],{stdio:'ignore'})
const leaf = new crypto.X509Certificate(fs.readFileSync(cert))
const pin = crypto.createHash('sha256').update(leaf.publicKey.export({format:'der',type:'spki'})).digest('base64')
const info = JSON.parse(fs.readFileSync(path.join(lg,'appinfo.json')))
const bridge = 'window.webOS={deviceInfo:cb=>cb({screenWidth:1920,screenHeight:1080}),' +
  'fetchAppInfo:cb=>cb({version:'+JSON.stringify(info.version)+'}),'+
  'service:{request:()=>({cancel(){}})},platformBack(){window.platformExit=true}}'
const assets = ['index.html','js/ajax.js','js/storage.js','js/index.js','js/webOS.js',
  'assets/banner-dark.png','css/main.css','css/webOS.css']
const ext = fs.readFileSync(path.join(process.env.VIVOAPK_REPO,'third_party/polyfin-core/internal/server/vivoapk-text-web.js'),'utf8')
let stopped=0, loginCount=0, profileHits=0, subtitleReads=0, lgAuth=false
let liveSegments=0, outsideMedia=0
const server = https.createServer({key:fs.readFileSync(key),cert:leaf.toString()},(req,res)=>{
  const u=new URL(req.url,'https://127.0.0.1')
  if (u.pathname.startsWith('/lg/')) {
    const name=u.pathname.slice(4)
    if (name.startsWith('webOSTVjs-')) {
      res.writeHead(200,{'Content-Type':'application/javascript'})
      return res.end(name.endsWith('/webOSTV.js')?bridge:'')
    }
    if (!assets.includes(name)) { res.writeHead(404); return res.end() }
    const mime={'.html':'text/html','.css':'text/css','.js':'application/javascript','.png':'image/png'}
    res.writeHead(200,{'Content-Type':mime[path.extname(name)]})
    return res.end(fs.readFileSync(path.join(lg,name)))
  }
  const route=u.pathname.toLowerCase()
  if(route.endsWith('/playbackinfo') && req.method==='POST') profileHits++
  // Polyfin uses the reverse proxy's authority and protocol to build
  // absolute stream and live segment URLs. Only this local TLS listener
  // may receive them. Do not copy forwarding headers from the client.
  const authority='127.0.0.1:'+server.address().port
  const headers={...req.headers,host:authority,'x-forwarded-host':authority,'x-forwarded-proto':'https'}
  const forward=http.request({hostname:'127.0.0.1',port:root.port,path:u.pathname+u.search,
    method:req.method,headers},up=>{
    if(route.includes('/live/') && /\.(ts|m4s)$/.test(route) && [200,206].includes(up.statusCode))liveSegments++
    if(up.statusCode>=400 && !route.includes('image')){
      console.log('LG_REPLY',route.split('/')[1].replace(/[^a-z]/g,'').slice(0,14),up.statusCode)
    }
    if(route==='/users/authenticatebyname' && up.statusCode===200) {
      loginCount++
      lgAuth=/Jellyfin( |%20)for( |%20)webos/i.test(req.headers.authorization||req.headers['x-emby-authorization']||'')
    }
    if(route==='/sessions/playing/stopped' && up.statusCode===204) stopped++
    if(route.includes('/subtitles/') && up.statusCode===200) subtitleReads++
    res.writeHead(up.statusCode,up.headers)
    up.pipe(res)
  })
  forward.on('error',()=>{if(!res.headersSent)res.writeHead(502);res.end()})
  res.on('close',()=>forward.destroy())
  req.pipe(forward)
})
const delay=ms=>new Promise(r=>setTimeout(r,ms))
let phase='boot', browser,page,frame
const step=s=>{phase=s; console.log('LG_STEP',s)}
async function snapshot(){
  if(!frame)return
  const states=await frame.evaluate(()=>{
    const v=document.querySelector('video')
    const visible=x=>!!x.getClientRects().length
    return {client:!!window.ApiClient,login:!!document.querySelector('#txtManualName'),ui:!!window.NativeShell,
      layout:document.documentElement.classList.contains('layout-tv'),play:!!document.querySelector('.btnPlay'),
      menu:[...document.querySelectorAll('.actionSheetMenuItem')].map(n=>n.dataset.id).filter(k=>/^-?\d+$/.test(k)),
      playerr:v?.error?.code,seconds:v?.currentTime,paused:v?.paused,ready:v?.readyState,
      audio:v?.audioTracks?.length,hls:v?.canPlayType('application/vnd.apple.mpegurl'),
      tracks:v?[...v.textTracks].map(t=>[t.mode,t.cues?.length,t.activeCues?.length]):[],
      buttons:[...document.querySelectorAll('button')].filter(visible).flatMap(n=>[...n.classList].filter(x=>/^btn[A-Z][a-zA-Z]{1,22}$/.test(x))).slice(0,20)}
  }).catch(()=>({}))
  console.log('LG_STATE',JSON.stringify(states))
}
async function remoteKey(keyCode,code) {
  await frame.evaluate(({keyCode,code})=>{
    const target=document.activeElement||document.body
    for(const type of ['keydown','keyup'])target.dispatchEvent(new KeyboardEvent(type,
      {bubbles:true,cancelable:true,keyCode,which:keyCode,code,key:code}))
  },{keyCode,code})
}
async function enter(selector) {
  const button=frame.locator(selector+':visible').first()
  await button.waitFor({state:'visible'})
  await button.focus()
  await page.keyboard.press('Enter')
}
async function menu(button,id,expectedCount) {
  await page.keyboard.press('ArrowDown')
  await delay(280)
  await enter(button)
  const sel='.actionSheetMenuItem[data-id="'+id+'"]'
  await frame.locator(sel+':visible').first().waitFor({state:'visible'})
  await delay(240)
  if(expectedCount) {
    const choices=await frame.locator('.actionSheetMenuItem:visible').evaluateAll(nodes=>
      nodes.map(n=>n.dataset.id).filter(k=>/^\d+$/.test(k)))
    assert.equal(new Set(choices).size,expectedCount)
  }
  if(button==='.btnSubtitles' && id===22) {
    // The TV sheet sorts tracks. Move from the selected Portuguese entry
    // using the displayed order, without focusing the destination by ID.
    const options=frame.locator('.actionSheetMenuItem:visible')
    const ids=await options.evaluateAll(nodes=>nodes.map(n=>n.dataset.id))
    const offset=ids.indexOf('22')-ids.indexOf('21')
    assert(ids.includes('21') && Math.abs(offset)===1)
    const previous=frame.locator('.actionSheetMenuItem[autofocus][data-id="21"]:visible')
    await previous.focus()
    await page.keyboard.press(offset>0?'ArrowDown':'ArrowUp')
    await frame.locator(sel+':focus').waitFor({state:'visible',timeout:3500})
    await page.keyboard.press('Enter')
    console.log('LG_REMOTE_PT_SWITCH',offset)
  } else await enter(sel)
  await frame.locator(sel).first().waitFor({state:'hidden'})
  await delay(350)
}
async function cue(marker) {
  await frame.waitForFunction(marker=>{
    const v=document.querySelector('video')
    if(!v || v.paused || v.readyState<2)return false
    const text=[...document.querySelectorAll('.videoSubtitlesInner')].filter(e=>e.getClientRects().length).map(e=>e.textContent)
    for(const track of v.textTracks)if(track.mode==='showing'){
      for(const c of track.activeCues||[])text.push(c.text)
    }
    const active=text.filter(t=>t && t.trim())
    if(!marker)return !active.length
    const t=Math.floor(v.currentTime/2)*2
    const expected=marker.endsWith('-')?marker+String(t).padStart(2,'0'):marker
    return active.length>0 && active.every(s=>s.replace(/[\u200e\u200f]/g,'').trim()===expected)
  },marker,{timeout:8500})
}
async function sample(label,hz) {
  await frame.waitForFunction(()=>{
    const v=document.querySelector('video')
    return v && !v.paused && !v.seeking && v.readyState>=3 && !v.muted && v.volume>0
  },null,{timeout:15000})
  const out=await frame.evaluate(async hz=>{
    const v=document.querySelector('video')
    if(!v.measure){
      const ctx=new AudioContext(), node=ctx.createMediaElementSource(v), meter=ctx.createAnalyser()
      meter.fftSize=4096
      node.connect(meter)
      meter.connect(ctx.destination)
      v.measure={ctx,node,meter}
    }
    const {ctx,meter}=v.measure
    await ctx.resume()
    const samples=new Float32Array(meter.frequencyBinCount)
    const canvas=document.createElement('canvas')
    canvas.width=80;canvas.height=45
    const gc=canvas.getContext('2d',{willReadFrequently:true})
    let match=0,changed=0,prev=-1,peak=0
    const start=v.currentTime, frames=v.getVideoPlaybackQuality().totalVideoFrames
    for(let i=0;i<20;i++) {
      await new Promise(resolve=>setTimeout(resolve,110))
      meter.getFloatFrequencyData(samples)
      const top=Math.max(...samples)
      if(top>-65){
        peak=Math.round(samples.indexOf(top)*ctx.sampleRate/meter.fftSize)
        if(Math.abs(peak-hz)<20)match++
      }
      gc.drawImage(v,0,0,80,45)
      const px=gc.getImageData(3,3,1,1).data[0]
      if(prev>=0 && Math.abs(px-prev)>150)changed++
      prev=px
    }
    return {match,changed,peak,red:prev,elapsed:Math.round((v.currentTime-start)*1000),frames:v.getVideoPlaybackQuality().totalVideoFrames-frames}
  },hz)
  console.log('LG_DECODED',label,JSON.stringify(out))
  assert(out.match>=15 && out.frames>=20 && out.elapsed>=1500)
  // The multitrack control is a fixed test card with a pink swatch.
  assert(label==='multitrack'?out.red>180:out.changed>=1)
}
async function start(kind,id) {
  step(kind+'-details')
  assert(/^[a-zA-Z0-9_-]+$/.test(id))
  const before=stopped
  await frame.evaluate(id=>{location.hash='#/details?id='+id},id)
  const play=frame.locator('.btnPlay:visible').first()
  await play.waitFor()
  const selection=await play.evaluate(n=>{
    const el=n.closest('.page')?.querySelector('.selectSubtitles')
    if(!el)return {options:0}
    return {options:el.options.length, track:/^-?\d+$/.test(el.value)?Number(el.value):null}
  })
  console.log('LG_DETAILS',kind,JSON.stringify(selection))
  await enter('.btnPlay')
  step(kind+'-video')
  await frame.waitForFunction(()=>{const v=document.querySelector('video');return v && !v.paused && v.currentTime>0.6},null,{timeout:25000})
  return before
}
async function stop(kind,before) {
  step(kind+'-stop')
  await remoteKey(413,'MediaStop')
  await frame.waitForFunction(()=>![...document.querySelectorAll('video')].some(v=>!v.paused && v.currentSrc))
  for(let i=0;i<40 && stopped===before;++i)await delay(200)
  assert(stopped>before)
  console.log('LG_STOP',kind,'http=204')
  await delay(800)
}
async function play(kind,id) {
  const before=await start(kind,id)
  const sub=kind+'-A-'
  step(kind+'-subtitles-a')
  await menu('.btnSubtitles',3)
  await cue(sub)
  await sample(kind,440)
  step(kind+'-pause-resume')
  await remoteKey(19,'Pause')
  await frame.waitForFunction(()=>document.querySelector('video').paused)
  const clock=()=>frame.evaluate(()=>document.querySelector('video').currentTime)
  const paused=await clock()
  await delay(650)
  assert(Math.abs(await clock()-paused)<0.14)
  await remoteKey(415,'MediaPlay')
  await frame.waitForFunction(t=>document.querySelector('video').currentTime>t+.45,paused)
  step(kind+'-switch')
  await menu('.btnSubtitles',4)
  await cue(kind+'-B-')
  step(kind+'-off')
  await menu('.btnSubtitles',-1)
  await cue(null)
  await delay(1250)
  await cue(null)
  step(kind+'-reopen')
  await menu('.btnSubtitles',3)
  await cue(sub)
  step(kind+'-seek')
  await frame.evaluate(()=>{document.querySelector('video').currentTime=21})
  await frame.waitForFunction(()=>document.querySelector('video').currentTime>=21.25)
  await cue(sub)
  await frame.evaluate(()=>{document.querySelector('video').currentTime=4})
  await frame.waitForFunction(()=>{const t=document.querySelector('video').currentTime;return t>4.25 && t<8})
  await cue(sub)
  for(const [index,hz] of [[2,880],[1,440]]) {
    step(kind+'-audio-'+index)
    await menu('.btnAudio',index,2)
    await cue(sub)
    await sample(kind+'-audio-'+index,hz)
    await cue(sub)
  }
  await stop(kind,before)
}
// The control clip has a uniform blue background below the title bar.
// Check the composited frame as well as the active text cues. Pass the
// image through memory only, after Jellyfin's on-screen controls fade.
async function readCaption(index,marker) {
  await frame.waitForFunction(()=>{
    const bar=document.querySelector('#videoOsdPage .videoOsdBottom-maincontrols')
    return bar && (bar.classList.contains('videoOsdBottom-hidden') || !bar.getClientRects().length)
  },null,{timeout:8500})
  await delay(550)
  await cue(marker)
  const png=await page.screenshot({clip:{x:120,y:460,width:1680,height:620}})
  const mask=execFileSync(process.env.POLYFIN_TEST_FFMPEG,
    ['-v','error','-i','pipe:0','-frames:v','1','-vf',"format=gray,lut=y='if(gt(val,165),0,255)'",
     '-c:v','png','-f','image2pipe','pipe:1'],{input:png})
  const raw=execFileSync('tesseract',['stdin','stdout','--psm','6','-l','eng'],
    {input:mask,encoding:'utf8',stdio:['pipe','pipe','ignore']})
  const words=raw.toUpperCase().replace(/[^A-Z]/g,'')
  const labels=['ENGLISH','PORTUGUES','BRASIL'].filter(x=>words.includes(x))
  const expected=marker?marker.split(' ').find(w=>['ENGLISH','PORTUGUES','BRASIL'].includes(w)):null
  console.log('LG_SCREEN',index,'matches='+labels.join(','),'letters='+words.length)
  if(marker){
    assert(expected)
    assert.deepEqual(labels,[expected])
  } else assert.equal(words,'')
}
async function multi(id) {
  const before=await start('multitrack',id)
  await sample('multitrack',440)
  for(const [index,marker] of [[20,'TEST ENGLISH EN-02'],[21,'TESTE PORTUGUES PT-01'],
      [22,'SEGUNDA LEGENDA BRASIL PT02'],[23,'TEST ENGLISH EN-02'],[-1,null],[21,'TESTE PORTUGUES PT-01']]) {
    step('tx3g-'+index)
    await menu('.btnSubtitles',index,30)
    await cue(marker)
    await readCaption(index,marker)
    console.log('LG_TX3G_OK',index)
  }
  await stop('multitrack',before)
}
async function live(id) {
  const before=await start('live',id)
  const clock=()=>frame.evaluate(()=>document.querySelector('video').currentTime)
  const initial=await clock()
  await sample('live-start',440)
  await frame.waitForFunction(t=>document.querySelector('video').currentTime>t+5,initial,{timeout:15000})
  await sample('live-end',440)
  const ms=Math.round(((await clock())-initial)*1000)
  assert(ms>=6500)
  await stop('live',before)
  console.log('LG_LIVE_OK elapsedMs='+ms,'relayedSegments='+liveSegments)
  assert.equal(outsideMedia,0)
}
async function run(){
  await new Promise(r=>server.listen(0,'127.0.0.1',r))
  const base='https://127.0.0.1:'+server.address().port
  browser=await chromium.launch({channel:'chrome',headless:true,
    args:['--ignore-certificate-errors-spki-list='+pin,'--autoplay-policy=no-user-gesture-required']})
  const ctx=await browser.newContext({locale:'en-US',serviceWorkers:'block',viewport:{width:1920,height:1080},
    userAgent:'Mozilla/5.0 (Web0S; Linux/SmartTV) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.5359.215 Safari/537.36 WebAppManager'})
  await ctx.route('**/*',r=>{
    const u=new URL(r.request().url())
    if(u.origin===base)return r.continue()
    if(r.request().resourceType()==='media' || /\.(ts|m3u8|m4s)$/i.test(u.pathname)){
      outsideMedia++
      console.log('LG_MEDIA_BLOCKED',u.protocol,'stage='+(u.origin===root.origin))
    }
    return r.abort()
  })
  await ctx.addInitScript({content:ext})
  page=await ctx.newPage()
  page.setDefaultTimeout(10500)
  await page.addInitScript(()=>{
    window.addEventListener('error',e=>{
      if(e.target instanceof HTMLVideoElement)console.log('LG_VIDEO_ERROR '+e.target.error?.code)
    },true)
  })
  page.on('console',m=>{if(/^LG_VIDEO_ERROR [1-4]$/.test(m.text()))console.log(m.text(),phase)})
  page.on('pageerror',err=>console.log('LG_PAGE_ERROR',err.name,err.message.match(/reading '([a-zA-Z]{2,30})'/)?.[1]||'other'))
  page.on('request',req=>{
    if(req.method()!=='POST' || !new URL(req.url()).pathname.toLowerCase().endsWith('/playbackinfo'))return
    const choice=req.postDataJSON()?.SubtitleStreamIndex
    console.log('LG_REQUEST_TEXT',phase,/^-?\d+$/.test(String(choice))?Number(choice):'unspecified')
  })
  step('webos-connect')
  await page.goto(base+'/lg/index.html')
  await page.locator('#baseurl').fill(base)
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('ArrowDown')
  assert(await page.locator('#connect').evaluate(n=>n===document.activeElement))
  await page.keyboard.press('Enter')
  await page.locator('#contentFrame').waitFor({state:'visible'})
  frame=page.frame({name:'contentFrame'})||page.frames().find(f=>f.parentFrame())
  assert(frame)
  step('webos-tvmode')
  await frame.waitForFunction(()=>window.NativeShell?.AppHost?.getDefaultLayout()==='tv')
  await frame.waitForFunction(()=>document.documentElement.classList.contains('layout-tv'))
  step('login')
  if(await frame.locator('.btnManual:visible').count())await enter('.btnManual')
  await frame.locator('#txtManualName').fill(login)
  await frame.locator('#txtManualPassword').fill(password)
  const response=page.waitForResponse(r=>new URL(r.url()).pathname.toLowerCase()==='/users/authenticatebyname' && r.request().method()==='POST')
  await enter('.manualLoginForm button[type=submit]')
  assert((await response).status()===200 && loginCount===1 && lgAuth)
  await frame.waitForFunction(()=>window.ApiClient?.getCurrentUserId?.() && !document.querySelector('#txtManualName')?.getClientRects().length)
  console.log('LG_AUTH tv=true app=webOS status=200')
  // Use the signed-in TV client's own requests. The driver never copies
  // a session token to a second client or manipulates the user store.
  async function get(endpoint,query={}) {
    return await frame.evaluate(async args=>{
      const api=window.ApiClient
      const result=await api.getJSON(api.getUrl(args.endpoint,args.query))
      return result.Items.map(i=>({id:i.Id,kind:i.CollectionType,control:i.Name.startsWith('03')}))
    },{endpoint,query})
  }
  step('catalogue-views')
  const views=await get('UserViews')
  const list=type=>get('Items',{ParentId:views.find(v=>v.kind===type).id,Limit:10})
  step('catalogue-movies')
  const movies=await list('movies')
  const film=movies.find(x=>x.control)
  const longMenu=movies.find(x=>!x.control)
  step('catalogue-shows')
  const show=(await list('tvshows'))[0]
  step('catalogue-episodes')
  const ep=(await get('Shows/'+show.id+'/Episodes'))[0]
  await delay(850)
  await play('movie',film.id)
  await play('episode',ep.id)
  step('live-channel')
  const channels=await get('LiveTv/Channels',{AddCurrentProgram:false})
  assert.equal(channels.length,1)
  await live(channels[0].id)
  await multi(longMenu.id)
  assert(profileHits>=4 && subtitleReads>=9 && stopped>=4 && outsideMedia===0)
  console.log('LG_UI_PLAYBACK_PASS','sessions='+stopped,'textResponses='+subtitleReads,'profiles='+profileHits)
}
run().catch(async err=>{
  console.log('LG_FAILED',phase,err.name,err.stack?.match(/player\.cjs:(\d+)/)?.[1]||'unknown')
  await snapshot()
  process.exitCode=1
}).finally(async()=>{
  if(browser)await browser.close()
  server.closeAllConnections()
  server.close()
  fs.rmSync(work,{force:true,recursive:true})
})
