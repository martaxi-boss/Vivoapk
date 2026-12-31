'use strict'
// Use the visible library tile rather than a deep link to an item. Never
// log the page, URLs, library ids, transport credentials or user details.
const assert=require('node:assert/strict')
const path=require('node:path')
const fs=require('node:fs')
module.exports=async function checkLibraries({page,frame,step,report,platform}){
  const out=path.join(process.env.RUNNER_TEMP,'tv-panels')
  fs.mkdirSync(out,{recursive:true})
  const stock=process.env.VIVOAPK_TEST_STOCK==='1'
  const delay=ms=>page.waitForTimeout(ms)
  const home='#indexPage #homeTab'
  const tile=type=>home+' .card[data-collectiontype="'+type+'"]'
  const visible=async sel=>{
    try{await frame.locator(sel+':visible').first().waitFor({state:'visible',timeout:11000})}
    catch(err){
      const summary=await frame.evaluate(()=>({
        route:location.hash.split('?')[0].replace(/[^a-zA-Z/]/g,'').slice(0,20),
        pages:[...document.querySelectorAll('.page')].filter(n=>n.getClientRects().length).map(n=>n.id).filter(k=>/^[A-Za-z]+Page$/.test(k)),
        active:[...document.querySelectorAll('.pageTabContent.is-active')].map(n=>n.id).filter(k=>/^[A-Za-z]+Tab$/.test(k)),
        panels:document.querySelectorAll('.vivoapkGroupPanel').length,
        focus:document.activeElement?.dataset?.collectiontype||document.activeElement?.tagName,
        overlay:!!document.querySelector('dialog[open]')
      }))
      report('PANEL_WAIT_FAILED',sel,JSON.stringify(summary))
      throw err
    }
  }
  const proof=async name=>{
    await delay(800)
    const result=await frame.evaluate(()=>{
      const all=s=>[...document.querySelectorAll(s)].filter(n=>n.getClientRects().length&&getComputedStyle(n).visibility!=='hidden')
      const pages=all('.page.libraryPage').map(n=>n.id).filter(k=>/^[A-Za-z]+Page$/.test(k))
      return {pages,tabs:all('.headerTabs .emby-tab-button').map(x=>x.dataset.index),
        tab:all('.pageTabContent.is-active').map(x=>x.id).filter(x=>/^[a-zA-Z]+Tab$/.test(x)),
        panels:all('.vivoapkGroupPanel').length,items:all('.vivoapkGroupCard').length,
        grids:all('.pageTabContent .itemsContainer').length,old:all('.pageTabContent .paging,.pageTabContent .alphaPicker').length,
        refresh:all('.vivoapkMenuRefresh').length,footers:all('#homeTab [data-collectiontype] .cardText').length,
        totalBars:all('.vivoapkGroupHeading').length, categories:all('.vivoapkGroupNav button').length,
        favorite:all('.vivoapkGroupNav button').some(n=>n.textContent==='Favoritos'),
        resume:all('.vivoapkGroupNav button').some(n=>n.textContent==='Continuar a ver'),
        native:all('.pageTabContent.is-active .itemsContainer > .card').length,
        sync:all('.skinHeader .headerSyncButton').length,
        search:all('.skinHeader .headerSearchButton').length,
        emblems:all('#homeTab [data-vivoapk-brand-loaded]').length,tiles:all('#homeTab .card[data-collectiontype]').map(x=>x.dataset.collectiontype),
        mode:document.documentElement.classList.contains('layout-tv'),quick:!!document.getElementById('vivoapkChannelsOnly'),
        focus:document.activeElement?.tagName,focusClass:String(document.activeElement?.className||'').replace(/[^a-zA-Z -]/g,'').slice(0,55)}
    })
    report('PANEL',name,JSON.stringify(result))
    if(result.pages.length && await frame.locator('#txtManualName:visible,input[type=password]:visible').count()===0)
      await page.screenshot({path:path.join(out,name+'.png'),animations:'disabled'})
    return result
  }
  step('menu-home')
  await visible(tile('movies'))
  const first=await proof('home')
  assert(first.mode)
  assert.deepEqual(first.tiles,['livetv','movies','tvshows'])
  assert.deepEqual(first.tabs,['0','1'])
  assert.equal(first.sync,0)
  assert.equal(first.search,1)
  assert.equal(first.footers,0)
  assert.equal(first.quick,platform==='webos')
  if(!stock){
    assert.equal(first.emblems,3)
    assert.equal(first.refresh,1)
  }
  for(const [type,sel] of [['movies','#moviesPage'],['tvshows','#tvRecommendedPage'],['livetv','#liveTvSuggestedPage']]){
    step('menu-'+type)
    await visible(tile(type))
    const button=frame.locator(tile(type)+':visible').first()
    await button.focus()
    await visible(tile(type)+':focus')
    await page.keyboard.press('Enter')
    step('library-'+type)
    await visible(sel)
    if(!stock) await visible(sel+' .vivoapkGroupPanel')
    const result=await proof(type)
    assert.deepEqual(result.tabs,[])
    assert.deepEqual(result.tab,[{movies:'moviesTab',tvshows:'seriesTab',livetv:'channelsTab'}[type]])
    assert.equal(result.grids,1)
    assert.equal(result.refresh,0)
    assert.equal(result.search,1)
    const expected=type==='movies'?3:1
    if(stock) {
      assert.equal(result.panels,0)
      assert.equal(result.old,1)
      assert.equal(result.native,expected)
    } else {
      assert.equal(result.old,0)
      assert.equal(result.panels,1)
      assert.equal(result.totalBars,1)
      assert.equal(result.items,expected)
      assert.equal(result.native,0)
      assert(result.categories>=(type==='livetv'?3:4) && result.favorite)
      assert.equal(result.resume,type!=='livetv')
      const nav=frame.locator(sel+' .vivoapkGroupNav button[aria-pressed=true]:visible')
      assert.equal(await nav.count(),1)
      assert(await nav.evaluate(n=>document.activeElement===n))
      await page.keyboard.press('ArrowRight')
      await visible(sel+' .vivoapkGroupCard.itemAction:focus')
      const action=await frame.locator(sel+' .vivoapkGroupCard:focus').getAttribute('data-action')
      assert.equal(action,type==='livetv'?'play':'link')
      await page.keyboard.press('ArrowLeft')
      await visible(sel+' .vivoapkGroupNav button[aria-pressed=true]:focus')
      await frame.locator(sel+' .vivoapkGroupNav button').nth(1).focus()
      await page.keyboard.press('Enter')
      await visible(sel+' .vivoapkGroupNav button:nth-child(2)[aria-pressed=true]')
      await page.keyboard.press('ArrowUp')
      await page.keyboard.press('Enter')
      await visible(sel+' .vivoapkGroupNav button:first-child[aria-pressed=true]')
      assert.equal(await frame.locator(sel+' .vivoapkGroupCard:visible').count(),expected)
      report('PANEL_KEYS',type,'category-grid-favorites-all=ok')
      if(type!=='livetv'){
        step('menu-details-'+type)
        await page.keyboard.press('ArrowRight')
        await visible(sel+' .vivoapkGroupCard.itemAction:focus')
        const id=await frame.locator(sel+' .vivoapkGroupCard:focus').getAttribute('data-id')
        await page.keyboard.press('Enter')
        await frame.waitForFunction(id=>location.hash.includes('/details?')&&location.hash.toLowerCase().includes(id.toLowerCase()),id,{timeout:9000})
        await visible('.btnPlay')
        assert.equal(await frame.locator('.vivoapkGroupPanel:visible').count(),0)
        await delay(550)
        report('PANEL_DETAILS_OK',type)
        step('menu-back-'+type)
        // The native Back action restores the cached library view. Ensure
        // the panel is reattached and receives focus before leaving it.
        await frame.locator('.headerBackButton:visible').first().press('Enter')
        await visible(sel+' .vivoapkGroupPanel')
        await delay(650)
        const restored=await proof(type)
        assert.equal(restored.panels,1)
        assert.equal(restored.items,expected)
        assert.equal(restored.tabs.length+restored.old,0)
        assert(await frame.locator(sel+' .vivoapkGroupPanel :focus').count()===1)
        report('PANEL_RESTORE_OK',type)
      }
    }
    step('menu-home-from-'+type)
    const back=frame.locator('.headerHomeButton:visible').first()
    if(await back.count()){await back.focus();await page.keyboard.press('Enter')}
    else await page.keyboard.press('Escape')
    await visible(tile('movies'))
    await delay(680)
    assert.equal(await frame.locator('.headerTabs .emby-tab-button:visible').count(),2)
    if(!stock)await visible('.vivoapkMenuRefresh')
  }
  report('PANEL_ROUTES_OK','home=1 libraries=3')
}
