// Run the actual Jellyfin Tizen build. Replace only the Samsung platform
// interfaces used by tizen.js. No server-hosted Web extension in this client.
'use strict'
const fs = require('node:fs')
const path = require('node:path')
const assert = require('node:assert/strict')
const panel=process.env.VIVOAPK_TEST_PANEL
assert(['FHD','UHD'].includes(panel))
const uhd=panel==='UHD'
const dir = path.join(process.env.RUNNER_TEMP,'tizen')
const version = fs.readFileSync(path.join(dir,'config.xml'),'utf8')
  .match(/<widget\b[^>]*\bversion="([0-9.]+)"/)[1]
const files = new Map([
  ['/index.html','index.html'],
  ['/www/index.html','www/index.html'],
  ['/tizen.js','tizen.js']
])

function serve(u,res) {
  // The SDK resolves $WEBAPIS locally on the TV.
  if(u.pathname==='/www/$WEBAPIS/webapis/webapis.js') {
    res.writeHead(200,{'Content-Type':'application/javascript'})
    res.end('window.webapis={productinfo:{is8KPanelSupported:()=>false,isUdPanelSupported:()=>'+uhd+'}}')
    return true
  }
  const file=files.get(u.pathname)
  if(file) {
    res.writeHead(200,{'Content-Type':file.endsWith('.html')?'text/html':'application/javascript'})
    res.end(fs.readFileSync(path.join(dir,file)))
    return true
  }
  // The stock test server serves the built www directory at /web/.
  if(u.pathname.startsWith('/www/'))u.pathname='/web/'+u.pathname.slice(5)
  return false
}

async function prepare(ctx) {
  await ctx.addInitScript(version=>{
    const registered=new Set()
    const app={appInfo:{version},exit(){window.platformExit=true}}
    window.tizen={
      application:{getCurrentApplication:()=>app},
      systeminfo:{getPropertyValue(property,callback){
        if(property!=='DISPLAY')throw Error('Unexpected TV property')
        queueMicrotask(()=>callback({resolutionWidth:1920,resolutionHeight:1080}))
      }},
      tvinputdevice:{
        registerKey:key=>{registered.add(key)},
        unregisterKey:key=>{registered.delete(key)}
      }
    }
    window.testRemoteRegistered=key=>registered.has(key)
  },version)
}

async function connect(page,base,step) {
  step('tizen-launch')
  await page.goto(base+'/index.html')
  await page.waitForURL(u=>u.pathname.startsWith('/www/'))
  await page.waitForFunction(width=>window.NativeShell?.AppHost?.screen?.()?.width===width,uhd?3840:1920)
  const ready=await page.evaluate(height=>{
    const host=window.NativeShell.AppHost
    return window.appMode==='cordova' && host.appName()==='Jellyfin for Tizen' &&
      host.deviceName()==='Samsung Smart TV' && host.screen().height===height &&
      ['MediaPlay','MediaPause','MediaStop','MediaRewind','MediaFastForward',
       'MediaTrackPrevious','MediaTrackNext'].every(window.testRemoteRegistered) &&
      !document.cookie.includes('__Host-VivoText=')
  },uhd?2160:1080)
  assert(ready)
  console.log('SAMSUNG_SHELL Tizen panel='+panel,'ui=1920x1080 registered=7 hostedExtension=false')
  return page.mainFrame()
}

// Select Jellyfin's playback preference only in the disposable Full HD
// session. Never rewrite a device profile or a returned stream.
async function preferFmp4(frame,page,step) {
  step('tizen-fhd-playback-preferences')
  await frame.evaluate(()=>{ location.hash='#/mypreferencesplayback' })
  const form=frame.locator('form:visible').filter({has:frame.locator('.chkPreferFmp4HlsContainer')})
  await form.waitFor()
  await form.locator('.chkPlayDefaultAudioTrack:checked').waitFor({state:'attached'})
  const control=form.locator('.chkPreferFmp4HlsContainer')
  assert.equal(await control.isChecked(),false)
  await form.locator('label:has(.chkPreferFmp4HlsContainer)').click()
  assert(await control.isChecked())
  const saved=page.waitForResponse(r=>r.request().method()==='POST' &&
    /\/users\/(?:[^/]+\/)?configuration$/i.test(new URL(r.url()).pathname))
  await form.locator('.btnSave').click()
  assert((await saved).ok())
  console.log('SAMSUNG_PREFERENCE preferFmp4HlsContainer=true')
}

module.exports={
  configure:uhd?null:preferFmp4,
  name:'Tizen', tag:'SAMSUNG',
  client:/Jellyfin( |%20)for( |%20)tizen/i,
  userAgent:'Mozilla/5.0 (SMART-TV; Linux; Tizen 8.0) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/7.0 Chrome/108.0.5359.1 TV Safari/537.36',
  prepare,serve,connect
}
