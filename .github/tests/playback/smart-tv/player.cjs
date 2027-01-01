// Both official TV clients use these exact playback and screen checks.
// The TV APIs and remote are simulated. Chrome decodes the test media.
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
const platform=process.env.VIVOAPK_TEST_TV
assert(['webos','tizen'].includes(platform))
const shell=platform==='tizen'?require('./tizen.cjs'):require('./webos.cjs')
const report=(event,...values)=>console.log(shell.tag+'_'+event,...values)
const root = new URL(process.argv[2])
assert(root.protocol === 'http:' && root.hostname === '127.0.0.1' && root.port)
const login = process.argv[3]
const password = fs.readFileSync(0,'utf8').trim()
assert(login === 'fixture-vod' && password.length >= 20)
const work = fs.mkdtempSync(path.join(os.tmpdir(),platform+'-ui-'))
const key = path.join(work,'key.pem'), cert=path.join(work,'cert.pem')
execFileSync('openssl',['req','-x509','-newkey','rsa:2048','-nodes','-days','1',
  '-subj','/CN=localhost','-addext','subjectAltName=IP:127.0.0.1',
  '-keyout',key,'-out',cert],{stdio:'ignore'})
const leaf = new crypto.X509Certificate(fs.readFileSync(cert))
const pin = crypto.createHash('sha256').update(leaf.publicKey.export({format:'der',type:'spki'})).digest('base64')
let stopped=0, loginCount=0, profileHits=0, subtitleReads=0, tvAuth=false
let liveSegments=0, outsideMedia=0
const server = https.createServer({key:fs.readFileSync(key),cert:leaf.toString()},(req,res)=>{
  const u=new URL(req.url,'https://127.0.0.1')
  if(shell.serve(u,res))return
  const route=u.pathname.toLowerCase()
  if(route.endsWith('/playbackinfo') && req.method==='POST') profileHits++
  // Polyfin uses the reverse proxy's authority and protocol to build
  // absolute stream and live segment URLs. Only this local TLS listener
  // may receive them. Do not copy forwarding headers from the client.
  const authority='127.0.0.1:'+server.address().port
  const headers={...req.headers,host:authority,'x-forwarded-host':authority,'x-forwarded-proto':'https'}
  // Simulate an embedded Web client where the feature cookie is not
  // sent. Leave the authenticated request and every other cookie alone.
  if(phase==='subrip-play' && route.endsWith('/playbackinfo') && headers.cookie){
    headers.cookie=headers.cookie.split(';').filter(v=>!v.trim().startsWith('__Host-VivoText=')).join(';')
  }
  const forward=http.request({hostname:'127.0.0.1',port:root.port,path:u.pathname+u.search,
    method:req.method,headers},up=>{
    if(route.includes('/live/') && /\.(ts|m4s)$/.test(route) && [200,206].includes(up.statusCode))liveSegments++
    if(/\.m3u8$/.test(route) && phase.startsWith('live-')){
      // Record only the kind of response and status, never paths, tokens or headers.
      let first=''
      up.on('data',buf=>{if(first.length<16384)first+=buf.subarray(0,16384-first.length).toString()})
      up.on('end',()=>report('PLAYLIST',up.statusCode,
        first.includes('#EXT-X-STREAM-INF')?'master':first.includes('#EXTINF')?'segments':'other',
        'target='+(first.match(/#EXT-X-TARGETDURATION:(\d+)/)?.[1]||'-'),
        'parts='+[...first.matchAll(/#EXTINF:([\d.]+)/g)].map(x=>Number(x[1])).slice(0,16).join(','),
        'init='+first.includes('#EXT-X-MAP'),'end='+first.includes('#EXT-X-ENDLIST'),
        'codecs='+(first.match(/CODECS="([a-zA-Z0-9.,-]{1,55})"/)?.[1]||'-')))
    }
    if(up.statusCode>=400 && !route.includes('image')){
      report('REPLY',route.split('/')[1].replace(/[^a-z]/g,'').slice(0,14),up.statusCode)
    }
    if(route==='/users/authenticatebyname' && up.statusCode===200) {
      loginCount++
      tvAuth=shell.client.test(req.headers.authorization||req.headers['x-emby-authorization']||'')
    }
    if(route==='/sessions/playing/stopped' && up.statusCode===204) stopped++
    // During the synthetic seek report counts only. The first caption
    // ending at 18 s cannot prove the one at 26-49 s was served.
    if(phase==='subrip-play' && route.endsWith('/subtitles/6/0/stream.js') &&
       u.searchParams.get('vivoWindow')==='1' && up.statusCode===200) {
      const ms=Number(u.searchParams.get('vivoAt'))
      let payload=''
      up.on('data',part=>{if(payload.length<32768)payload+=part.toString('utf8')})
      up.on('end',()=>{
        let events
        try { events=JSON.parse(payload).TrackEvents } catch {}
        const parsed=Array.isArray(events)
        report('SUBRIP_WINDOW',Number.isFinite(ms)?Math.floor(ms/1000):-1,
          'ready='+(up.headers['x-vivo-ready']==='true'),
          'events='+(parsed?events.length:-1),
          'afterSeek='+(parsed && events.some(e=>e.StartPositionTicks<=290000000 && e.EndPositionTicks>290000000)))
      })
    }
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
const step=s=>{phase=s; report('STEP',s)}
async function snapshot(){
  if(!frame)return
  const states=await frame.evaluate(()=>{
    const v=document.querySelector('video')
    const visible=x=>!!x.getClientRects().length
    return {mode:window.appMode==='cordova',addServer:!!document.querySelector('#txtServerHost'),client:!!window.ApiClient,login:!!document.querySelector('#txtManualName'),ui:!!window.NativeShell,
      layout:document.documentElement.classList.contains('layout-tv'),play:!!document.querySelector('.btnPlay'),
      menu:[...document.querySelectorAll('.actionSheetMenuItem')].map(n=>n.dataset.id).filter(k=>/^-?\d+$/.test(k)),
      playerr:v?.error?.code,seconds:v?.currentTime,paused:v?.paused,ready:v?.readyState,
      audio:v?.audioTracks?.length,hls:v?.canPlayType('application/vnd.apple.mpegurl'),
      tracks:v?[...v.textTracks].map(t=>[t.mode,t.cues?.length,t.activeCues?.length]):[],
      buttons:[...document.querySelectorAll('button')].filter(visible).flatMap(n=>[...n.classList].filter(x=>/^btn[A-Z][a-zA-Z]{1,22}$/.test(x))).slice(0,20)}
  }).catch(()=>({}))
  report('STATE',JSON.stringify(states))
}
async function remoteKey(keyCode,code) {
  if(platform==='tizen'){
    const registered=code==='Pause'?'MediaPause':code
    assert(await frame.evaluate(k=>window.testRemoteRegistered(k),registered))
    report('KEY',registered,keyCode)
  }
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
    report('REMOTE_PT_SWITCH',offset)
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
  const out=await frame.evaluate(async ({hz,label})=>{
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
    const probe=async()=>{
      await new Promise(resolve=>setTimeout(resolve,110))
      meter.getFloatFrequencyData(samples)
      const top=Math.max(...samples)
      const peak=top>-65?Math.round(samples.indexOf(top)*ctx.sampleRate/meter.fftSize):0
      gc.drawImage(v,0,0,80,45)
      return {peak,px:gc.getImageData(3,3,1,1).data[0]}
    }
    // A live transcode can start its clock on a held frame. Measure the
    // startup separately, then require sustained moving video AND sound.
    let startup
    if(label==='live-start'){
      const from=performance.now()
      let toneMs=null,motionMs=null,last=-1,wrong=0
      while(performance.now()-from<10000){
        const {peak,px}=await probe()
        const ms=Math.round(performance.now()-from)
        if(peak && Math.abs(peak-hz)>=20)wrong++
        if(Math.abs(peak-hz)<20 && toneMs===null)toneMs=ms
        if(last>=0 && Math.abs(px-last)>150 && motionMs===null)motionMs=ms
        last=px
        if(toneMs!==null && motionMs!==null)break
      }
      startup={toneMs,motionMs,wrong}
    }
    let match=0,changed=0,prev=-1,peak=0
    const start=v.currentTime, frames=v.getVideoPlaybackQuality().totalVideoFrames
    const count=label==='live-middle'?28:20
    for(let i=0;i<count;i++) {
      const reading=await probe()
      const px=reading.px
      peak=reading.peak
      if(Math.abs(peak-hz)<20)match++
      if(prev>=0 && Math.abs(px-prev)>150)changed++
      prev=px
    }
    return {startup,start,count,match,changed,peak,red:prev,elapsed:Math.round((v.currentTime-start)*1000),frames:v.getVideoPlaybackQuality().totalVideoFrames-frames}
  },{hz,label})
  report('DECODED',label,JSON.stringify(out))
  if(label==='live-start'){
    assert(out.startup.toneMs>0 && out.startup.motionMs>0 && out.startup.wrong===0)
    assert(Math.max(out.startup.toneMs,out.startup.motionMs)<=10000)
  }
  assert(out.match>=out.count*.75 && out.frames>=out.count && out.elapsed>=out.count*75)
  // The multitrack control is a fixed test card with a pink swatch.
  assert(label==='multitrack'?out.red>180:out.changed>=1)
  return out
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
  report('DETAILS',kind,JSON.stringify(selection))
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
  report('STOP',kind,'http=204')
  await delay(800)
}
// Pick a real SubRip option on the already analysed detail page. Verify
// the request, response, decoded text and composited pixels before and
// after a seek. Do not select any subtitle from inside the video.
async function preselect(id) {
  const before=stopped
  step('subrip-details')
  await frame.evaluate(id=>{location.hash='#/details?id='+id},id)
  const sel=frame.locator('.selectSubtitles:visible').first()
  await sel.waitFor()
  await frame.waitForFunction(()=>[...document.querySelectorAll('.selectSubtitles')].some(s=>
    s.getClientRects().length && s.options.length===26))
  const options=await sel.evaluate(s=>Object.fromEntries([...s.options].map(o=>[o.value,o.textContent])))
  assert.match(options[6],/portugu[eê]s.*subrip/i)
  assert.match(options[2],/(english|ingl[eê]s).*subrip/i)
  for(const key of ['-1','6']) {
    await enter('.selectSubtitles')
    const entry='.actionSheetMenuItem[data-id="'+key+'"]'
    await frame.locator(entry+':visible').first().waitFor({timeout:3500})
    await delay(240)
    await enter(entry)
    await frame.locator(entry).first().waitFor({state:'hidden'})
    await delay(350)
    assert.equal(await sel.inputValue(),key)
  }
  step('subrip-play')
  const reply=page.waitForResponse(r=>r.request().method()==='POST' &&
    new URL(r.url()).pathname.toLowerCase().endsWith('/playbackinfo'))
  await enter('.btnPlay')
  const res=await reply
  const asked=Number(res.request().postDataJSON().SubtitleStreamIndex)
  const source=(await res.json()).MediaSources[0]
  const track=source.MediaStreams.find(s=>s.Type==='Subtitle' && s.Index===asked)
  const windowed=track?.DeliveryUrl?.includes('vivoWindow=1')===true
  report('PRESELECT',asked,source.DefaultSubtitleStreamIndex,track?.Codec,track?.DeliveryMethod,
    'window='+windowed,'direct='+source.SupportsDirectPlay,
    'tv='+(new URL(res.url()).searchParams.get('vivoText')==='tv1'),'language='+(track?.Language==='por'))
  assert.equal(asked,6)
  assert.equal(source.DefaultSubtitleStreamIndex,asked)
  assert.equal(track.Codec,'subrip')
  assert.equal(track.Language,'por')
  assert.equal(track.DeliveryMethod,'External')
  assert(track.DeliveryUrl)
  if(process.env.VIVOAPK_TEST_STOCK!=='1'){
    assert(windowed)
    assert.equal(source.TranscodingSubProtocol,'hls')
    assert(!source.SupportsDirectPlay)
  }
  await cue('TESTE PORTUGUES INICIO')
  if(process.env.VIVOAPK_TEST_STOCK!=='1') {
    await frame.locator('#videoOsdPage .osdTitle[data-vivo-caption="PT"]').first().waitFor({state:'attached',timeout:3000})
    report('CAPTION_LABEL_OK','PT')
  }
  await readCaption(6,'TESTE PORTUGUES INICIO','PRESELECT_SCREEN')
  await frame.evaluate(()=>{document.querySelector('video').currentTime=29})
  await frame.waitForFunction(()=>document.querySelector('video').currentTime>29.3)
  await readCaption(6,'TESTE PORTUGUES DEPOIS','PRESELECT_SCREEN')
  report('PRESELECT_SUBRIP_OK','details=off,pt play=pt seek=pt')
  await stop('subrip',before)
  step('cast-details')
  await frame.evaluate(id=>{location.hash='#/details?id='+id},id)
  const person='#castContent button.personCard[data-action="link"][data-id]'
  const first=frame.locator(person+':visible').first()
  await first.waitFor({state:'visible',timeout:8500})
  const card=await first.evaluate(node=>({
    id:node.dataset.id, name:node.getAttribute('aria-label'),
    footer:node.querySelector('.cardBox')?.innerText,
    link:getComputedStyle(node.querySelector('.cardBox')||node,'::after').content,
    compact:!node.querySelector('.cardScalable').getClientRects().length
  }))
  report('CAST_CHECK','name='+!!card.name,'footer='+!!card.footer,'action='+card.link.includes('Ver ficha'),'compact='+card.compact)
  assert.match(card.name,/^Teste (Um|Dois|Tres)$/)
  assert(card.footer.includes(card.name))
  assert(card.link.includes('Ver ficha'))
  assert(card.compact)
  await enter(person)
  await frame.waitForFunction(({id,name})=>location.hash.toLowerCase().includes(id.toLowerCase()) &&
    [...document.querySelectorAll('.itemName')].some(n=>n.getClientRects().length && n.textContent.includes(name)),
    {id:card.id,name:card.name},{timeout:9500})
  report('CAST_LINK_OK','photo=absent name=visible remote=enter person=loaded')
}
async function play(kind,id) {
  const before=await start(kind,id)
  const sub=kind+'-A-'
  step(kind+'-subtitles-a')
  await menu('.btnSubtitles',3)
  await cue(sub)
  await sample(kind,440)
  step(kind+'-pause-resume')
  // The Samsung Smart Remote has a combined Play/Pause key.
  const combined=platform==='tizen' && kind==='episode'
  if(combined)await remoteKey(10252,'MediaPlayPause')
  else await remoteKey(19,'Pause')
  await frame.waitForFunction(()=>document.querySelector('video').paused)
  const clock=()=>frame.evaluate(()=>document.querySelector('video').currentTime)
  const paused=await clock()
  await delay(650)
  assert(Math.abs(await clock()-paused)<0.14)
  if(combined)await remoteKey(10252,'MediaPlayPause')
  else await remoteKey(415,'MediaPlay')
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
async function readCaption(index,marker,event='SCREEN') {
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
  report(event,index,'matches='+labels.join(','),'letters='+words.length)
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
    report('TX3G_OK',index)
  }
  await stop('multitrack',before)
}
async function live(id) {
  const before=await start('live',id)
  const clock=()=>frame.evaluate(()=>document.querySelector('video').currentTime)
  const first=await sample('live-start',440)
  await sample('live-middle',440)
  await sample('live-end',440)
  const ms=Math.round(((await clock())-first.start)*1000)
  assert(ms>=6500 && liveSegments>=3)
  await stop('live',before)
  report('LIVE_OK elapsedMs='+ms,'relayedSegments='+liveSegments)
  assert.equal(outsideMedia,0)
}
async function run(){
  await new Promise(r=>server.listen(0,'127.0.0.1',r))
  const base='https://127.0.0.1:'+server.address().port
  const executablePath=path.join(process.env.RUNNER_TEMP,'chrome-linux64','chrome')
  browser=await chromium.launch({executablePath,headless:true,
    args:['--ignore-certificate-errors-spki-list='+pin,'--autoplay-policy=no-user-gesture-required']})
  assert.equal(browser.version(),process.env.TV_CHROME_VERSION)
  report('BROWSER',browser.version())
  const ctx=await browser.newContext({locale:'pt-PT',serviceWorkers:'block',viewport:{width:1920,height:1080},
    userAgent:shell.userAgent})
  await ctx.route('**/*',r=>{
    const u=new URL(r.request().url())
    if(u.origin===base)return r.continue()
    if(r.request().resourceType()==='media' || /\.(ts|m3u8|m4s)$/i.test(u.pathname)){
      outsideMedia++
      report('MEDIA_BLOCKED',u.protocol,'stage='+(u.origin===root.origin))
    }
    return r.abort()
  })
  await shell.prepare(ctx)
  page=await ctx.newPage()
  const media=await ctx.newCDPSession(page)
  // CDP media messages can include authenticated URLs. Keep only the
  // numeric error chain for failures and automatic fallback attempts.
  media.on('Media.playerErrorsRaised',({errors})=>{
    const codes=e=>[Number(e.code),...(e.cause||[]).map(codes)]
    report('DECODER',phase,JSON.stringify(errors.map(codes)))
  })
  await media.send('Media.enable')
  page.setDefaultTimeout(10500)
  await page.addInitScript(()=>{
    window.addEventListener('error',e=>{
      if(e.target instanceof HTMLVideoElement)console.log('TV_VIDEO_ERROR '+e.target.error?.code)
    },true)
  })
  page.on('console',m=>{if(/^TV_VIDEO_ERROR [1-4]$/.test(m.text()))report('VIDEO_ERROR',m.text().slice(-1),phase)})
  page.on('pageerror',err=>report('PAGE_ERROR',err.name,err.message.match(/reading '([a-zA-Z]{2,30})'/)?.[1]||'other'))
  page.on('request',req=>{
    if(req.method()!=='POST' || !new URL(req.url()).pathname.toLowerCase().endsWith('/playbackinfo'))return
    const choice=req.postDataJSON()?.SubtitleStreamIndex
    report('REQUEST_TEXT',phase,/^-?\d+$/.test(String(choice))?Number(choice):'unspecified')
  })
  page.on('requestfailed',req=>{
    const route=new URL(req.url()).pathname
    if(phase.startsWith('live-') && /\.(m3u8|ts|m4s|mp4)$/i.test(route)){
      report('MEDIA_FAIL',path.extname(route),req.failure()?.errorText?.match(/^net::ERR_[A-Z_]+$/)?.[0]||'other')
    }
  })
  page.on('response',async response=>{
    const req=response.request()
    if(req.method()!=='POST' || !new URL(req.url()).pathname.toLowerCase().endsWith('/playbackinfo'))return
    const stage=phase
    const data=req.postDataJSON()
    const profile=data?.DeviceProfile
    const safe=x=>/^[A-Za-z0-9_,.-]{1,80}$/.test(x||'')?x:'-'
    const result=await response.json().catch(()=>null)
    for(const src of result?.MediaSources||[]){
      const params=new URL(src.TranscodingUrl||'/',base).searchParams
      report('FORMAT',stage,JSON.stringify({
        direct:src.SupportsDirectPlay,container:safe(src.Container),
        hls:profile?.DirectPlayProfiles?.filter(p=>p.Type==='Video'&&p.Container==='hls').length,
        output:safe(src.TranscodingContainer),video:safe(params.get('VideoCodec')),
        audio:safe(params.get('AudioCodec')),reason:safe(params.get('TranscodeReasons'))
      }))
    }
  })
  frame=page.mainFrame()
  frame=await shell.connect(page,base,step)
  step(platform+'-tvmode')
  await frame.waitForFunction(()=>window.NativeShell?.AppHost?.getDefaultLayout()==='tv')
  await frame.waitForFunction(()=>document.documentElement.classList.contains('layout-tv'))
  if(platform==='tizen'){
    step('tizen-server')
    const entry=frame.locator('.btnAddServer:visible,#txtServerHost:visible,#txtManualName:visible,.btnManual:visible')
    await entry.first().waitFor({state:'visible'})
    if(await frame.locator('.btnAddServer:visible').count()){
      await enter('.btnAddServer')
      await frame.locator('#txtServerHost').waitFor({state:'visible'})
    }
    if(await frame.locator('#txtServerHost:visible').count()){
      await frame.locator('#txtServerHost').fill(base)
      await enter('.addServerForm button[type=submit]')
    }
  }
  step('login')
  await frame.locator('.btnManual:visible,#txtManualName:visible').first().waitFor({state:'visible'})
  if(await frame.locator('.btnManual:visible').count())await enter('.btnManual')
  await frame.locator('#txtManualName').fill(login)
  await frame.locator('#txtManualPassword').fill(password)
  const response=page.waitForResponse(r=>new URL(r.url()).pathname.toLowerCase()==='/users/authenticatebyname' && r.request().method()==='POST')
  await enter('.manualLoginForm button[type=submit]')
  assert((await response).status()===200 && loginCount===1 && tvAuth)
  await frame.waitForFunction(()=>window.ApiClient?.getCurrentUserId?.() && !document.querySelector('#txtManualName')?.getClientRects().length)
  report('AUTH','tv=true app='+shell.name,'status=200')
  // Use the signed-in TV client's own requests. The driver never copies
  // a session token to a second client or manipulates the user store.
  async function get(endpoint,query={}) {
    return await frame.evaluate(async args=>{
      const api=window.ApiClient
      const result=await api.getJSON(api.getUrl(args.endpoint,args.query))
      return result.Items.map(i=>({id:i.Id,kind:i.CollectionType,control:i.Name.startsWith('03'),waiting:i.Name.startsWith('04')}))
    },{endpoint,query})
  }
  await require('./panels.cjs')({page,frame,step,report,platform})
  step('catalogue-views')
  const views=await get('UserViews')
  const list=type=>get('Items',{ParentId:views.find(v=>v.kind===type).id,Limit:10})
  step('catalogue-movies')
  const movies=await list('movies')
  const film=movies.find(x=>x.control)
  const longMenu=movies.find(x=>!x.control&&!x.waiting)
  step('catalogue-shows')
  const show=(await list('tvshows'))[0]
  step('catalogue-episodes')
  const ep=(await get('Shows/'+show.id+'/Episodes'))[0]
  await delay(850)
  await play('movie',film.id)
  await play('episode',ep.id)
  await preselect(movies.find(x=>x.waiting).id)
  await multi(longMenu.id)
  step('live-channel')
  const channels=await get('LiveTv/Channels',{AddCurrentProgram:false})
  assert.equal(channels.length,1)
  await live(channels[0].id)
  assert(profileHits>=5 && subtitleReads>=10 && stopped>=5 && outsideMedia===0 && loginCount===1)
  if(platform==='webos'){
    await require('./layouts.cjs')({browser,base,login,password,step,report,filmId:film.id})
    // TV, two desktop displays, two phones and two tablets.
    assert.equal(loginCount,7)
  }
  report('UI_PLAYBACK_PASS','sessions='+stopped,'textResponses='+subtitleReads,'profiles='+profileHits)
}
run().catch(async err=>{
  report('FAILED',phase,err.name,err.stack?.match(/(player|panels|layouts)\.cjs:\d+/)?.[0]||'unknown')
  await snapshot()
  process.exitCode=1
}).finally(async()=>{
  if(browser)await browser.close()
  server.closeAllConnections()
  server.close()
  fs.rmSync(work,{force:true,recursive:true})
})
