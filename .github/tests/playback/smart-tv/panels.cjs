'use strict'
// Use the visible library tile rather than a deep link to an item. Never
// log the page, URLs, library ids, transport credentials or user details.
const assert=require('node:assert/strict')
const path=require('node:path')
const fs=require('node:fs')
module.exports=async function checkLibraries({page,frame,step,report,platform}){
  const out=path.join(process.env.RUNNER_TEMP,'tv-panels')
  fs.mkdirSync(out,{recursive:true})
  const delay=ms=>page.waitForTimeout(ms)
  const home='#indexPage #homeTab'
  const tile=type=>home+' .card[data-collectiontype="'+type+'"]'
  const visible=async sel=>frame.locator(sel+':visible').first().waitFor({state:'visible',timeout:8500})
  const proof=async name=>{
    await delay(800)
    const result=await frame.evaluate(()=>{
      const all=s=>[...document.querySelectorAll(s)].filter(n=>n.getClientRects().length&&getComputedStyle(n).visibility!=='hidden')
      const pages=all('.page.libraryPage').map(n=>n.id).filter(k=>/^[A-Za-z]+Page$/.test(k))
      return {pages,tabs:all('.headerTabs .emby-tab-button').map(x=>x.dataset.index),
        tab:all('.pageTabContent.is-active').map(x=>x.id).filter(x=>/^[a-zA-Z]+Tab$/.test(x)),
        panels:all('.vivoapkGroupPanel').length,items:all('.vivoapkGroupCard').length,
        grids:all('.pageTabContent .itemsContainer').length,old:all('.pageTabContent .paging,.pageTabContent .alphaPicker').length,
        refresh:all('.vivoapkMenuRefresh').length,footers:all('#homeTab .card[data-collectiontype] .cardFooter').length,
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
  for(const [type,sel] of [['movies','#moviesPage'],['tvshows','#tvRecommendedPage'],['livetv','#liveTvSuggestedPage']]){
    step('menu-'+type)
    await visible(tile(type))
    const button=frame.locator(tile(type)+':visible').first()
    await button.focus()
    await page.keyboard.press('Enter')
    await visible(sel)
    await proof(type)
    const back=frame.locator('.headerHomeButton:visible').first()
    if(await back.count()){await back.focus();await page.keyboard.press('Enter')}
    else await page.keyboard.press('Escape')
    await visible(tile('movies'))
    await delay(400)
  }
  report('PANEL_ROUTES_OK','home=1 libraries=3')
}
