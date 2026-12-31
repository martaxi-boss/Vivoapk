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
      // In a portrait viewport the entire Web page must be usable in
      // landscape without a native orientation API, including sign-in.
      async function frame(w,h){
        await page.setViewportSize({width:w,height:h})
        await page.waitForFunction(([w,h])=>{
          const el=document.body
          const box=el.getBoundingClientRect()
          return Math.abs(el.clientWidth-Math.max(w,h))<2 &&
            Math.abs(el.clientHeight-Math.min(w,h))<2 &&
            Math.abs(box.left)<2&&Math.abs(box.top)<2&&
            Math.abs(box.right-innerWidth)<2&&Math.abs(box.bottom-innerHeight)<2 &&
            (getComputedStyle(el).transform!=='none')===(h>w)
        },[w,h])
      }
      await page.goto(base+'/web/')
      await frame(width,height)
      // Jellyfin 12.4 renders the manual opener before getPublicUsers
      // resolves. An empty public list opens the form and hides the opener.
      // Only click it if Jellyfin actually rendered a visible user list.
      const userField=page.locator('.manualLoginForm #txtManualName')
      await page.locator('.manualLoginForm #txtManualName:visible,#divUsers .card:visible').first().waitFor()
      if(!await userField.isVisible())await page.locator('.btnManual:visible').first().click()
      await userField.waitFor({state:'visible'})
      await page.locator('.manualLoginForm #txtManualPassword').waitFor({state:'visible'})
      report('LOGIN_FORM_READY',name)
      await userField.fill(login)
      await page.locator('#txtManualPassword').fill(password)
      const [auth]=await Promise.all([
        page.waitForResponse(r=>new URL(r.url()).pathname.toLowerCase()==='/users/authenticatebyname'&&r.request().method()==='POST'),
        page.locator('.manualLoginForm button[type=submit]').click()
      ])
      assert.equal(auth.status(),200)
      const tiles=page.locator('#homeTab .card[data-collectiontype]:visible')
      await tiles.nth(2).waitFor()
      const mode=await page.evaluate(()=>document.documentElement.classList.contains('layout-mobile')?'mobile':document.documentElement.classList.contains('layout-desktop')?'desktop':'other')
      report('WEB_LAYOUT',name,mode)
      assert.equal(mode,ua?'mobile':'desktop')
      assert.deepEqual(await tiles.evaluateAll(nodes=>nodes.map(n=>n.dataset.collectiontype)),['livetv','movies','tvshows'])
      // Measure the native links before clicking. A test that scrolls them
      // into view first would miss the original clipped row on the phone.
      if(ua||name==='portrait-display'){
        // Include the wide phone aspect ratio in both directions, at
        // physical resolution and at its equivalent 360px CSS width.
        for(const [w,h] of [[390,844],[844,390],[820,1180],[1180,820],
          [864,1920],[1920,864],[360,800],[800,360],[width,height]]){
          step('web-'+name+'-fit-'+w+'x'+h)
          await frame(w,h)
          // OffsetAppBar's resize callback must not reserve the transformed
          // width as a vertical margin, even when no ResizeObserver fires.
          await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>{
            dispatchEvent(new Event('resize'))
            requestAnimationFrame(()=>requestAnimationFrame(()=>resolve()))
          })))
          await page.waitForFunction(()=> {
            const row=document.querySelector('#indexPage:not(.hide) #homeTab [data-vivoapk-libraries="1"]')
            if(!row)return false
            const turned=innerHeight>innerWidth
            const bar=document.querySelector('#reactRoot > .MuiBox-root > .MuiAppBar-root.MuiAppBar-positionFixed')
            const main=row.closest('main.MuiBox-root')
            if(bar && main && (main.clientHeight<1 ||
               Math.abs(main.offsetTop-bar.offsetHeight)>2))return false
            const cards=[...row.querySelectorAll('.card .cardContent')].map(n=>{
              const b=n.getBoundingClientRect()
              const hit=document.elementFromPoint((b.left+b.right)/2,(b.top+b.bottom)/2)
              if(!hit||hit.closest('.card')!==n.closest('.card')||
                  b.left< -1||b.top< -1||b.right>innerWidth+1||b.bottom>innerHeight+1)return null
              return turned?{width:b.height,height:b.width,x:b.top,y:innerWidth-b.right}:
                {width:b.width,height:b.height,x:b.left,y:b.top}
            })
            if(cards.length!==3||!cards.every(b=>b&&b.width>40&&b.height>30&&Math.abs(b.width*9/16-b.height)<3))return false
            const [live,movie,series]=cards
            return movie.x+movie.width<=series.x+1&&Math.abs(movie.y-series.y)<2&&
              live.x+live.width<=movie.x+1&&Math.abs(live.y-movie.y)<2
          })
          if(h>w){
            const geometry=await page.evaluate(()=>{
              const bar=document.querySelector('#reactRoot > .MuiBox-root > .MuiAppBar-root.MuiAppBar-positionFixed')
              const body=document.querySelector('#indexPage:not(.hide) #homeTab')?.closest('main.MuiBox-root')
              return bar && body ? [bar.offsetHeight,body.offsetTop,body.clientHeight] : null
            })
            if(geometry)report('ROTATED_TOOLBAR',name,w+'x'+h,geometry.join('/'))
          }
          if(h>w)report('LANDSCAPE_LAYOUT',name,w+'x'+h,'hit=3')
          report(ua?'MOBILE_LIBRARY_FIT':'PORTRAIT_DISPLAY_FIT',name,w+'x'+h,'visible=3')
        }
      }else assert.equal(await page.locator('[data-vivoapk-libraries]').count(),0)
      for(const type of ['movies','tvshows','livetv']){
        step('web-'+name+'-'+type)
        if(ua||name==='portrait-display')await frame(Math.min(width,height),Math.max(width,height))
        const tile=page.locator('#homeTab .card[data-collectiontype="'+type+'"]:visible').first()
        const cover=tile.locator('.cardContent').first()
        if(ua)await cover.tap()
        else await cover.click()
        const panel=page.locator('.vivoapkGroupPanel:visible')
        await panel.first().waitFor()
        assert.equal(await panel.count(),1)
        assert.equal(await panel.locator('.vivoapkGroupHeading:visible').count(),1)
        const kinds=await panel.locator('.vivoapkGroupCard:visible').evaluateAll(nodes=>nodes.map(n=>n.dataset.type))
        assert.deepEqual(kinds,{movies:['Movie','Movie','Movie'],tvshows:['Series'],livetv:['TvChannel']}[type])
        assert.equal(await panel.getByRole('button',{name:'Favoritos',exact:true}).count(),1)
        assert.equal(await panel.getByRole('button',{name:'Continuar a ver',exact:true}).count(),type==='livetv'?0:1)
        report('WEB_PANEL',name,type,'items='+kinds.length,'panels=1')
        if(ua||name==='portrait-display'){
          await frame(844,390)
          await frame(390,844)
          await panel.first().waitFor()
        }
        await page.goBack()
        await tiles.nth(2).waitFor()
        if(ua||name==='portrait-display'){
          step('web-'+name+'-'+type+'-return')
          await frame(390,844)
          await page.waitForFunction(()=>{
            const cards=[...document.querySelectorAll('#indexPage:not(.hide) #homeTab [data-vivoapk-libraries="1"] .card .cardContent')]
            return cards.length===3&&cards.every(n=>{
              const b=n.getBoundingClientRect()
              return b.top>=-1&&b.bottom<=innerHeight+1&&b.left>=-1&&b.right<=innerWidth+1&&
                document.elementFromPoint((b.left+b.right)/2,(b.top+b.bottom)/2)?.closest('.card')===n.closest('.card')
            })
          })
          report('LANDSCAPE_RETURN',name,type,'visible=3')
        }
      }
    }catch(error){
      // Geometry only. Never log the sign-in form, URLs or media.
      const geometry=await pageState(ctx.pages()[0]).catch(()=>null)
      report('LAYOUT_GEOMETRY',name,JSON.stringify(geometry))
      throw error
    }finally{await ctx.close()}
  }
}

async function pageState(p){
  return p.evaluate(()=>({
    viewport:[innerWidth,innerHeight],body:[document.body.clientWidth,document.body.clientHeight],
    transform:getComputedStyle(document.body).transform,
    ancestors:(()=>{
      const out=[]
      let n=document.querySelector('#indexPage:not(.hide) #homeTab [data-vivoapk-libraries="1"] .card .cardContent')||document.querySelector('.manualLoginForm button[type=submit]')
      while(n&&out.length<24){
        const b=n.getBoundingClientRect(),s=getComputedStyle(n)
        out.push([n.tagName,n.classList[0]||'-',Math.round(b.left),Math.round(b.right),n.scrollTop,n.scrollHeight,n.clientHeight,s.transform,s.position])
        n=n.parentElement
      }
      return out
    })(),
    cards:[...document.querySelectorAll('#indexPage:not(.hide) #homeTab [data-vivoapk-libraries="1"] .card .cardContent')].map(n=>{
      const b=n.getBoundingClientRect()
      return [b.x,b.y,b.width,b.height,document.elementFromPoint(b.x+b.width/2,b.y+b.height/2)?.closest('.card')===n.closest('.card')]
    })
  }))
}
