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

const media = path.resolve(process.argv[3])
const page='<!doctype html><meta charset="UTF-8"><body><script src="/web-text.js"></script><script src="/play.js"></script>'
let child, timer, finished = false
function finish(error) {
  if (finished) return
  finished=true
  clearTimeout(timer)
  server.close()
  if (child) child.kill()
  if (error) { console.error(String(error),timeline.slice(-10)); process.exitCode=1 }
  else console.log('WEB_DECODED_AV_PASS', process.platform)
  server.closeAllConnections()
}
const server = https.createServer({key:fs.readFileSync(key),cert:leaf.toString()},(req,res)=>{
  const u = new URL(req.url,'https://127.0.0.1')
  const send = (type,body) => { res.writeHead(200,{'Content-Type':type,'Cache-Control':'no-store','X-Vivo-Ready':'true'});res.end(body) }
  const route=u.pathname
  if (route==='/') return send('text/html',page)
  if (route==='/play.js') return send('text/javascript',fs.readFileSync(path.join(__dirname,'play.js')))
  if (route==='/web-text.js') return send('text/javascript',script)
  if (/^\/((movie|episode)[01]\.mp4|init\.mp4|segment[0-7]\.m4s)$/.test(route)) {
    const file=path.join(media,route.substring(1))
    const size=fs.statSync(file).size
    const range=/^bytes=(\d+)-(\d*)$/.exec(req.headers.range||'')
    const start=range?Number(range[1]):0
    const end=range?.[2]?Math.min(size-1,Number(range[2])):size-1
    if (start>end) { res.writeHead(416); res.end(); return }
    const hdr={'Content-Type':'video/mp4','Content-Length':end-start+1,'Accept-Ranges':'bytes'}
    if (range) hdr['Content-Range']='bytes '+start+'-'+end+'/'+size
    res.writeHead(range?206:200,hdr)
    return fs.createReadStream(file,{start,end}).pipe(res)
  }
  const match=route.match(/^\/Videos\/(aa|cc)\/bb\/Subtitles\/([01])\/0\/Stream\.js$/)
  if (match && req.headers.cookie==='__Host-VivoText=1' && u.searchParams.has('vivoAt')) {
    const kind = match[1]==='aa'?'movie':'episode'
    const ms = Number(u.searchParams.get('vivoAt'))
    timeline.push([kind,match[2],ms])
    const events=JSON.parse(fs.readFileSync(path.join(media,kind+match[2]+'.json'),'utf8'))
    return send('application/json',JSON.stringify({TrackEvents:events.filter(e=>
      e.StartPositionTicks<(ms+10000)*10000 && e.EndPositionTicks>ms*10000)}))
  }
  if (route==='/success'||route==='/failure') {
    let output=''
    req.on('data',data=>{if(output.length<2500)output+=data})
    req.on('end',()=>{
      send('text/plain','done')
      try {
        if (route==='/failure') throw Error(output)
        const samples=JSON.parse(output)
        assert.equal(samples.length,7)
        for(const [name,count,hz,ok,total] of samples) console.log('DECODED',name,'frames='+count,'Hz='+hz,'sound='+ok+'/'+total)
        for (const kind of ['movie','episode']) {
          assert(timeline.some(([k,id,t])=>k===kind && id==='0' && t>=18000 && t<20000))
          assert(timeline.some(([k,id,t])=>k===kind && id==='1' && t>=4000 && t<6000))
        }
        finish()
      } catch (e) { finish(e) }
    })
    return
  }
  res.writeHead(404);res.end()
})
server.listen(0,'127.0.0.1',()=>{
  timer = setTimeout(()=>finish(new Error('Browser test timeout')),115000)
  child = spawn(browser,['--headless=new','--disable-gpu','--no-first-run','--disable-background-networking',
    '--autoplay-policy=no-user-gesture-required','--disable-extensions','--no-default-browser-check','--user-data-dir='+path.join(fixture,'profile'),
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
