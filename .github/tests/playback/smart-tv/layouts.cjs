'use strict'
// Use independent logins against the same disposable HTTPS server.
// These are Web layout checks, separate from the native player tests.
const assert=require('node:assert/strict')
module.exports=async function checkWeb({browser,base,login,password,step,report}){
  for(const [name,ua,width,height] of [
    ['desktop','',1440,900],
    ['android','Mozilla/5.0 (Linux; Android 13; Mobile) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Mobile Safari/537.36',412,892],
    ['iphone','Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1',844,390]
  ]){
    step('web-'+name+'-login')
    const ctx=await browser.newContext({locale:'pt-PT',serviceWorkers:'block',viewport:{width,height},
      ...(ua?{userAgent:ua,isMobile:true,hasTouch:true}:{})})
    try{
      await ctx.route('**/*',r=>new URL(r.request().url()).origin===base?r.continue():r.abort())
      const page=await ctx.newPage()
      page.setDefaultTimeout(11000)
      await page.goto(base+'/web/')
      await page.locator('.btnManual:visible,#txtManualName:visible').first().waitFor()
      if(await page.locator('.btnManual:visible').count())await page.locator('.btnManual:visible').first().click()
      await page.locator('#txtManualName').fill(login)
      await page.locator('#txtManualPassword').fill(password)
      const auth=page.waitForResponse(r=>new URL(r.url()).pathname.toLowerCase()==='/users/authenticatebyname'&&r.request().method()==='POST')
      await page.locator('.manualLoginForm button[type=submit]').click()
      assert.equal((await auth).status(),200)
      const tiles=page.locator('#homeTab .card[data-collectiontype]:visible')
      await tiles.nth(2).waitFor()
      const mode=await page.evaluate(()=>document.documentElement.classList.contains('layout-mobile')?'mobile':document.documentElement.classList.contains('layout-desktop')?'desktop':'other')
      report('WEB_LAYOUT',name,mode)
      assert.equal(mode,ua?'mobile':'desktop')
      assert.deepEqual(await tiles.evaluateAll(nodes=>nodes.map(n=>n.dataset.collectiontype)),['livetv','movies','tvshows'])
      for(const type of ['movies','tvshows','livetv']){
        step('web-'+name+'-'+type)
        const tile=page.locator('#homeTab .card[data-collectiontype="'+type+'"]:visible').first()
        await tile.locator('.cardContent').first().click()
        const panel=page.locator('.vivoapkGroupPanel:visible')
        await panel.first().waitFor()
        assert.equal(await panel.count(),1)
        assert.equal(await panel.locator('.vivoapkGroupHeading:visible').count(),1)
        const kinds=await panel.locator('.vivoapkGroupCard:visible').evaluateAll(nodes=>nodes.map(n=>n.dataset.type))
        assert.deepEqual(kinds,{movies:['Movie','Movie','Movie'],tvshows:['Series'],livetv:['TvChannel']}[type])
        assert.equal(await panel.getByRole('button',{name:'Favoritos',exact:true}).count(),1)
        assert.equal(await panel.getByRole('button',{name:'Continuar a ver',exact:true}).count(),type==='livetv'?0:1)
        report('WEB_PANEL',name,type,'items='+kinds.length,'panels=1')
        await page.goBack()
        await tiles.nth(2).waitFor()
      }
    }finally{await ctx.close()}
  }
}
