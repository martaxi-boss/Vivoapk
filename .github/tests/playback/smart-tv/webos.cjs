// The webOS shell hosts the server's Web UI in a frame.
'use strict'
const fs = require('node:fs')
const path = require('node:path')
const assert = require('node:assert/strict')
const lg = path.join(process.env.RUNNER_TEMP,'lg/frontend')
const info = JSON.parse(fs.readFileSync(path.join(lg,'appinfo.json')))
const bridge = 'window.webOS={deviceInfo:cb=>cb({screenWidth:1920,screenHeight:1080}),' +
  'fetchAppInfo:cb=>cb({version:'+JSON.stringify(info.version)+'}),'+
  'service:{request:()=>({cancel(){}})},platformBack(){window.platformExit=true}}'
const assets = ['index.html','js/ajax.js','js/storage.js','js/index.js','js/webOS.js',
  'assets/banner-dark.png','css/main.css','css/webOS.css']
// Reproduce the commercial /web/ index in this isolated LG fixture.
// The deployment embeds these exact sources before </head>. Tizen uses
// the local Web bundle and reads the server's own branding configuration.
const serverDir=path.join(process.env.VIVOAPK_REPO,'third_party/polyfin-core/internal/server')
const web=path.join(process.env.VIVOAPK_STAGE_WEB,'index.html')
const index=fs.readFileSync(web,'utf8')
assert(!index.includes('vivoapkChannelsOnly') && /<\/head>/i.test(index))
const inline=(id,name)=>'<script id="'+id+'">'+fs.readFileSync(path.join(serverDir,name),'utf8')+'</script>'
fs.writeFileSync(web,index.replace(/<\/head>/i,()=>'<script src="polyfin.js"></script>'+
  inline('vivoapkChannelsOnly','vivoapk-channels-web.js')+
  inline('vivoapkWebText','vivoapk-text-web.js')+'</head>'))
fs.copyFileSync(path.join(serverDir,'webclient.min.js'),path.join(process.env.VIVOAPK_STAGE_WEB,'polyfin.js'))

function serve(u,res) {
  if (!u.pathname.startsWith('/lg/')) return false
  const name=u.pathname.slice(4)
  if (name.startsWith('webOSTVjs-')) {
    res.writeHead(200,{'Content-Type':'application/javascript'})
    res.end(name.endsWith('/webOSTV.js')?bridge:'')
    return true
  }
  if (!assets.includes(name)) { res.writeHead(404); res.end(); return true }
  const mime={'.html':'text/html','.css':'text/css','.js':'application/javascript','.png':'image/png'}
  res.writeHead(200,{'Content-Type':mime[path.extname(name)]})
  res.end(fs.readFileSync(path.join(lg,name)))
  return true
}

async function connect(page,base,step) {
  step('webos-connect')
  await page.goto(base+'/lg/index.html')
  await page.locator('#baseurl').fill(base)
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('ArrowDown')
  assert(await page.locator('#connect').evaluate(n=>n===document.activeElement))
  await page.keyboard.press('Enter')
  await page.locator('#contentFrame').waitFor({state:'visible'})
  const frame=page.frame({name:'contentFrame'})||page.frames().find(f=>f.parentFrame())
  assert(frame)
  return frame
}

module.exports={
  name:'webOS', tag:'LG',
  client:/Jellyfin( |%20)for( |%20)webos/i,
  userAgent:'Mozilla/5.0 (Web0S; Linux/SmartTV) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.5359.215 Safari/537.36 WebAppManager',
  prepare:async()=>{},
  serve,connect
}
