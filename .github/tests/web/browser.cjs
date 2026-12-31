// Exercise actual HTMLVideoElement, TextTrack, VTTCue and fetch. Synthetic
// loopback origin only. No account, external media, cookie export or API key.
'use strict'
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const https = require('node:https')
const crypto = require('node:crypto')
const { execFileSync, spawn } = require('node:child_process')
const assert = require('node:assert/strict')
const fixture = fs.mkdtempSync(path.join(os.tmpdir(), 'caption-'))
const key = path.join(fixture, 'key.pem')
const cert = path.join(fixture, 'cert.pem')
const script = fs.readFileSync(process.argv[2])
const extension=fs.readFileSync(path.join(path.dirname(process.argv[2]),'vivoapk-channels-web.js'),'utf8')
const layout=fs.readFileSync(path.join(__dirname,'landscape.html'),'utf8').replace('/*SERVER_EXTENSION*/',()=>extension)
const browser = process.env.CAPTION_BROWSER || ({
  win32: 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
  darwin: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  linux: 'google-chrome'
})[process.platform]

// Pin just this disposable localhost key in a disposable browser profile.
// No changes to the runner trust store or the user's browser.
execFileSync('openssl', ['req','-x509','-newkey','rsa:2048','-nodes','-days','1',
  '-subj','/CN=localhost','-addext','subjectAltName=IP:127.0.0.1',
  '-keyout',key,'-out',cert], {stdio:'ignore'})
const leaf = new crypto.X509Certificate(fs.readFileSync(cert))
const pin = crypto.createHash('sha256').update(leaf.publicKey.export({format:'der',type:'spki'})).digest('base64')
const timeline = []

async function exercise() {
  const wait = ms => new Promise(resolve => setTimeout(resolve, ms))
  const check = (v, name) => { if (!v) throw new Error(name) }
  const vid = document.querySelector('video')
  const track = vid.addTextTrack('subtitles', 'manualTrack', 'und')
  vid.currentTime = 1
  const path = '/Videos/aa/bb/Subtitles/21/0/Stream.js?test=1&vivoWindow=1'
  const response = await fetch(path)
  const data = await response.json()
  check(data.TrackEvents.length === 1 && data.TrackEvents[0].Text === 'line1000','initial')
  const first = data.TrackEvents[0]
  track.addCue(new VTTCue(first.StartPositionTicks/1e7, first.EndPositionTicks/1e7, first.Text))
  track.mode = 'showing'
  await wait(80)
  for (const point of [606, 606, 1]) {
    vid.currentTime = point
    vid.dispatchEvent(new Event('seeked'))
    // Unlike a playing movie this empty video has no natural timeupdate
    // events. Model the playback clock while a prior read is in flight.
    for (let n=0; n<20 && (track.cues.length !== 1 || track.cues[0].startTime !== point); n++) {
      await wait(200)
      vid.dispatchEvent(new Event('timeupdate'))
    }
    check(track.cues.length === 1 && track.cues[0].startTime === point &&
      track.cues[0].text.includes('line'+point*1000), 'seek'+point)
    await wait(100)
  }
  track.mode = 'disabled'
  await wait(50)
  vid.currentTime = 610
  vid.dispatchEvent(new Event('seeked'))
  await wait(200)
  const surface=document.createElement('iframe')
  surface.src='/landscape'
  document.body.appendChild(surface)
  for(let i=0;i<100;i++){
    await wait(100)
    const result=surface.contentDocument?.title||''
    if(result.startsWith('failed-'))throw Error(result)
    if(result==='landscape-ok'){await fetch('/done/ok');return}
  }
  throw Error('layout-timeout')
}
const page = '<!doctype html><meta charset="UTF-8"><video class="htmlvideoplayer"></video>' +
  '<script src="/web-text.js"></script><script>(' + exercise.toString() +
  ')().catch(e=>fetch("/done/"+encodeURIComponent(e.message.slice(0,40))))</script>'

let child, timer, finished = false
function finish(error) {
  if (finished) return
  finished = true
  clearTimeout(timer)
  server.close()
  if (child) child.kill()
  if (error) {
    console.error(String(error),timeline)
    process.exitCode = 1
  } else console.log('WEB_TEXT_TRACK_PASS',process.platform,'start=1 seek=606 duplicate=0 back=1 off=no_request')
  server.closeAllConnections()
}
const server = https.createServer({key:fs.readFileSync(key),cert:leaf.toString()}, (req,res)=>{
  const u = new URL(req.url,'https://127.0.0.1')
  const send = (type,body) => {res.writeHead(200,{'Content-Type':type,'Cache-Control':'no-store','X-Vivo-Ready':'true'});res.end(body)}
  if (u.pathname === '/') return send('text/html',page)
  if (u.pathname === '/landscape') return send('text/html',layout)
  if (u.pathname === '/web-text.js') return send('text/javascript',script)
  if (u.pathname === '/Videos/aa/bb/Subtitles/21/0/Stream.js') {
    const ms = Number(u.searchParams.get('vivoAt'))
    timeline.push([ms,req.headers.cookie === '__Host-VivoText=1'])
    const reply = () => send('application/json',JSON.stringify({TrackEvents:[{
      Text:'line'+ms,StartPositionTicks:ms*10000,EndPositionTicks:(ms+2500)*10000
    }]}))
    // Deliberately finish the duplicate seek after the user goes back.
    // The existing cue must not reappear after a change of position.
    if (ms === 606000 && timeline.length === 3) return setTimeout(reply, 350)
    return reply()
  }
  if (u.pathname.startsWith('/done/')) {
    send('text/plain','done')
    try {
      assert.equal(u.pathname,'/done/ok')
      assert.deepEqual(timeline,[[1000,true],[606000,true],[606000,true],[1000,true]])
      console.log('WEB_LANDSCAPE_VIEWPORT=PASS',process.platform,'windows=5')
      finish()
    } catch (e) { finish(e) }
    return
  }
  res.writeHead(404);res.end()
})
server.listen(0,'127.0.0.1',()=>{
  timer = setTimeout(()=>finish(new Error('Browser test timeout')),35000)
  child = spawn(browser,['--headless=new','--disable-gpu','--no-first-run','--disable-background-networking',
    '--disable-extensions','--no-default-browser-check','--user-data-dir='+path.join(fixture,'profile'),
    '--ignore-certificate-errors-spki-list='+pin,'https://127.0.0.1:'+server.address().port+'/'],
    {stdio:['ignore','ignore','pipe']})
  let errors = ''
  child.stderr.on('data', chunk=>{errors=(errors+chunk).slice(-600)})
  child.on('error',finish)
  child.on('close',async code=>{
    // A renderer or network process may still be closing SQLite files
    // after the main browser process has exited. Wait for the whole
    // profile to disappear rather than reporting a false playback error.
    if (!finished) finish(new Error('Browser exit '+code+' '+errors))
    for (let attempt=0; ; ++attempt) {
      await new Promise(resolve=>setTimeout(resolve,300))
      try {
        await fs.promises.rm(fixture,{recursive:true,force:true})
        break
      } catch (e) {
        if (!['EBUSY','EPERM','ENOTEMPTY','EACCES'].includes(e.code) || attempt>=25) throw e
      }
    }
    assert.ok(!fs.existsSync(fixture))
    console.log('WEB_TEXT_PROFILE_REMOVED')
  })
})
