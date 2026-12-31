'use strict'
// Use independent logins against the same disposable HTTPS server.
// These are Web layout checks, separate from the native player tests.
const assert=require('node:assert/strict')
module.exports=async function checkWeb({browser,base,login,password,step,report}){
  for(const [name,ua,width,height] of [
    ['desktop','',1440,900],
    ['portrait-display','',900,1440],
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
      const wide=async(w,h)=>{
        await page.setViewportSize({width:Math.max(w,h),height:Math.min(w,h)})
        await page.waitForFunction(()=>getComputedStyle(document.body).visibility==='visible' &&
          document.querySelector('#vivoapkRotate')?.getClientRects().length===0)
      }
      const guarded=async(w,h)=>{
        await page.setViewportSize({width:w,height:h})
        await page.waitForFunction(()=>{
          const notice=document.querySelector('#vivoapkRotate')
          return innerWidth<=innerHeight && getComputedStyle(document.body).visibility==='hidden' &&
            notice?.getClientRects().length>0 && getComputedStyle(notice).visibility==='visible' &&
            document.elementFromPoint(innerWidth/2,innerHeight/2)?.closest('#vivoapkRotate')===notice
        })
      }
      await page.goto(base+'/web/')
      if(height>=width){
        await guarded(width,height)
        await wide(width,height)
      }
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
      // Measure the native links before clicking. A test that scrolls them
      // into view first would miss the original clipped row on the phone.
      if(ua||name==='portrait-display'){
        for(const [w,h] of [[390,844],[926,428],[820,1180],[1024,768],[width,height]]){
          if(h>=w){
            await guarded(w,h)
            assert.equal(await tiles.count(),0)
            report('PORTRAIT_GUARD',name,w+'x'+h,'hidden=3')
          }
          await wide(w,h)
          await page.waitForFunction(()=> {
            const row=document.querySelector('#indexPage:not(.hide) #homeTab [data-vivoapk-libraries="1"]')
            if(!row)return false
            const cards=[...row.querySelectorAll('.card .cardContent')].map(n=>n.getBoundingClientRect())
            if(cards.length!==3||!cards.every(b=>b.width>40&&b.height>30&&b.left>=-1&&b.right<=innerWidth+1&&Math.abs(b.width*9/16-b.height)<3))return false
            const [live,movie,series]=cards
            return innerWidth>innerHeight&&movie.right<=series.left+1&&Math.abs(movie.top-series.top)<2&&
              live.right<=movie.left+1&&Math.abs(live.top-movie.top)<2
          })
          report(ua?'MOBILE_LIBRARY_FIT':'PORTRAIT_DISPLAY_FIT',name,Math.max(w,h)+'x'+Math.min(w,h),'visible=3')
        }
      }else assert.equal(await page.locator('[data-vivoapk-libraries]').count(),0)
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
        if(ua||name==='portrait-display'){
          await guarded(412,892)
          assert.equal(await tiles.count(),0)
          await wide(width,height)
          await tiles.nth(2).waitFor()
          report('LANDSCAPE_RETURN',name,type,'visible=3')
        }
      }
    }finally{await ctx.close()}
  }
}
