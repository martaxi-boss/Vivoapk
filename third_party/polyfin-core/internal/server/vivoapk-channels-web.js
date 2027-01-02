// VivoAPK commercial presentation, loaded by Polyfin's existing Web extension
// point. Jellyfin Web 12.4: appRouter.getRouteUrl, useCurrentTab,
// constants/libraryRoutes (native Channels tab 2), LibraryViewMenu.
// The three library panels use the native Channels, Genres, Items and user-state APIs.
// Jellyfin's original item shortcuts own details, playback and resume.
;(function () {
  // A local TV bundle may connect to other Jellyfin servers as well.
  var localTV=document.currentScript && document.currentScript.id==='vivoapkLocalTV'
  function enabled() {
    if (!localTV) return true
    if (!television() || !window.ApiClient || !window.ApiClient.getUrl) return false
    var url=window.ApiClient.getUrl('System/Info/Public')
    return /^https:\/\/(?:serveriptv\.duckdns\.org(?::443)?|127\.0\.0\.1:\d+)\//i.test(url)
  }
  var live = /^(#!?\/livetv)(?:\?([^#]*))?$/
  var vod = /^(#!?\/(movies|tv))(?:\?([^#]*))?$/
  var marker = 'data-vivoapk-live'
  var menu = 'library-view-menu'
  var locked = null
  var pending = null

  function route(hash) {
    var m=live.exec(hash)
    if (m) return {kind:'live',host:'#liveTvPage .itemsContainer',type:'TvChannel',tab:'2'}
    m=vod.exec(hash)
    if (!m) return null
    var movies=m[2]==='movies'
    var parent='',seen=false,valid=true
    ;(m[3] || '').split('&').forEach(function(part) {
      var split=part.indexOf('=')
      var key=split<0?part:part.slice(0,split)
      try { key=decodeURIComponent(key) } catch(error) { return }
      if (key!=='topParentId') return
      if (seen) valid=false
      seen=true
      try { parent=decodeURIComponent(split<0?'':part.slice(split+1)) } catch(error) { valid=false }
      if (!/^[a-f0-9]{32}$/i.test(parent)) valid=false
    })
    return {kind:movies?'movies':'series',host:movies?'#moviesPage .itemsContainer':'#tvshowsPage .itemsContainer',
      type:movies?'Movie':'Series',collection:movies?'movies':'tvshows',title:movies?'Filmes':'Séries',
      tab:'0',parent:parent,valid:valid}
  }
  function singleTab(hash) {
    var r=route(hash)
    if (!r || r.valid===false) return hash
    var match = r.kind==='live'?live.exec(hash):vod.exec(hash)
    var parts = ((r.kind==='live'?match[2]:match[3]) || '').split('&')
    var kept = []
    for (var i = 0; i < parts.length; i++) {
      if (!parts[i]) continue
      var key = parts[i].split('=')[0]
      try { key = decodeURIComponent(key) } catch (error) {}
      if (key !== 'tab') kept.push(parts[i])
    }
    kept.push('tab='+r.tab)
    // An already valid, single native tab needs no navigation or reordering.
    var tabs = parts.filter(function (part) {
      var key = part.split('=')[0]
      try { key = decodeURIComponent(key) } catch (error) {}
      return key === 'tab'
    })
    if (tabs.length === 1 && tabs[0] === 'tab='+r.tab) return hash
    return match[1] + '?' + kept.join('&')
  }
  function ancestor(node, tag, attr, value) {
    while (node && node !== document) {
      if (node.tagName === tag && node.getAttribute) {
        var found = node.getAttribute(attr)
        if (value === null ? found !== null : found === value) return node
      }
      node = node.parentNode
    }
    return null
  }
  function rewrite(event) {
    if (!enabled()) return
    var link = ancestor(event.target, 'A', 'href', null)
    if (!link) return
    var before = link.getAttribute('href')
    var after = singleTab(before)
    if (before !== after) link.setAttribute('href', after)
  }
  function restore(name, value, ours) {
    if (!locked || locked.node.getAttribute(name) !== ours) return
    if (value === null) locked.node.removeAttribute(name)
    else locked.node.setAttribute(name, value)
  }
  function unlock() {
    if (!locked) return
    restore('aria-disabled', locked.disabled, 'true')
    restore('tabindex', locked.tabindex, '-1')
    if (locked.ownLabel) restore('aria-label',locked.label,locked.ownLabel)
    locked = null
  }
  function lockMenu(title) {
    var node = document.querySelector('button[aria-controls="library-view-menu"]')
    if (locked && locked.node !== node) unlock()
    if (!node) return
    if (!locked) locked = {node: node, disabled: node.getAttribute('aria-disabled'), tabindex: node.getAttribute('tabindex'),label:node.getAttribute('aria-label')}
    if (node.getAttribute('aria-disabled') !== 'true') node.setAttribute('aria-disabled', 'true')
    if (node.getAttribute('tabindex') !== '-1') node.setAttribute('tabindex', '-1')
    if (title && node.getAttribute('aria-label')!==title) {
      locked.ownLabel=title
      node.setAttribute('aria-label',title)
    }
  }
  function style() {
    if (document.getElementById('vivoapkChannelsStyle')) return
    var sheet = document.createElement('style')
    sheet.id = 'vivoapkChannelsStyle'
    sheet.textContent =
      'html[' + marker + '] button[aria-controls="' + menu + '"]{cursor:default;pointer-events:none}' +
      'html[' + marker + '] button[aria-controls="' + menu + '"] .MuiButton-endIcon{display:none!important}' +
      'html[' + marker + '] #' + menu + '{display:none!important}'
    document.head.appendChild(sheet)
  }

  // Present the native channel list in one customer panel inside the
  // existing ItemsContainer. Jellyfin's delegated play action owns playback.
  var groupUI = null
  var groupFailure = null
  // Web temporarily removes the library panel when it opens #/video.
  // Keep only the selected filter and page for the immediate return.
  // No titles, progress, tokens or changes to the router or the player.
  var resumeReturn=null
  function rememberResume(current) {
    if (!/^#!?\/video(?:[?]|$)/.test(current)) {
      if (resumeReturn && resumeReturn.hash!==current) resumeReturn=null
      return
    }
    var ui=groupUI
    if (ui && !ui.route.tv && ui.group && ui.group.Special==='resume') {
      resumeReturn={hash:ui.hash,user:ui.user,server:ui.server,parent:ui.parent,start:ui.start}
    }
  }

  // Jellyfin 12.4 TV uses its legacy pages. Their tab order is stable, but
  // a generic .itemsContainer may be a suggestion row or a cached grid.
  function television() {
    var classes=document.documentElement.classList
    return !!(classes && classes.contains('layout-tv'))
  }
  var tvPages={
    movies:['#moviesPage','#moviesTab'],
    series:['#tvRecommendedPage','#seriesTab'],
    live:['#liveTvSuggestedPage','#channelsTab']
  }
  var tvMode='data-vivoapk-panel-tv',tvWatch=null,tvRoot=null,tvFrame=0
  function selectTV(r) {
    var selectors=tvPages[r.kind]
    r.tv=true
    r.page=selectors[0]
    r.host=r.page+' '+selectors[1]+' .itemsContainer'
  }
  // During a Back / Home transition the router can retain an older
  // library page with the same IDs. Attach only to the visible TV page.
  function tvPage(r) {
    var pages=document.querySelectorAll(r.page)
    for (var i=pages.length-1;i>=0;i--) {
      var page=pages[i]
      if (page.getClientRects().length && getComputedStyle(page).visibility!=='hidden') return page
    }
    return null
  }
  function groupHost(r) {
    if (!r.tv) return document.querySelector(r.host)
    var page=tvPage(r)
    return page && page.querySelector(tvPages[r.kind][1]+' .itemsContainer')
  }
  function stopWatchingTV() {
    if (tvWatch) tvWatch.disconnect()
    tvWatch=tvRoot=null
    if (tvFrame) window.cancelAnimationFrame(tvFrame)
    tvFrame=0
  }
  function scheduleTV() {
    if (!tvFrame) tvFrame=window.requestAnimationFrame(function(){
      tvFrame=0
      follow()
    })
  }
  function watchTV(r) {
    if (!r || r.valid===false || !television() || !window.MutationObserver) {
      stopWatchingTV()
      return
    }
    // Only observe discovery until this page is mounted. Jellyfin can
    // replace its native descendants after a slower request completes.
    var root=tvPage(r) || document.body || document.documentElement
    if (tvRoot===root) return
    stopWatchingTV()
    tvRoot=root
    tvWatch=new window.MutationObserver(function(){
      var ui=groupUI
      if (ui && ui.route.tv && ui.hash===location.hash && ui.panel &&
          ui.panel.parentNode===ui.host && root.contains(ui.host) && groupHost(ui.route)===ui.host) return
      scheduleTV()
    })
    tvWatch.observe(root,{childList:true,subtree:true,attributes:true,attributeFilter:['class']})
  }
  function tvFocus(ui) {
    if (!ui.route.tv || !ui.panel || !currentGroup(ui)) return
    var prev=document.activeElement
    if (prev && ui.panel.contains(prev)) {ui.tvFocused=true;return}
    // The persistent header may still own focus when returning from
    // details. Focus the restored panel once, then let users move back
    // to the header without the panel pulling focus away from it.
    if (prev && prev!==document.body && prev.getClientRects().length &&
        !prev.closest('.headerTabs,.pageTabContent,.hide,#indexPage') &&
        (ui.tvFocused || !prev.closest('.headerBackButton,.headerHomeButton'))) return
    var target=ui.nav.querySelector('[aria-pressed="true"]') || ui.nav.firstChild
    if (target && target.getClientRects().length) {
      target.focus()
      ui.tvFocused=document.activeElement===target
    }
  }
  // Keep the native click, OK, Back and player shortcuts intact. Route
  // only movement between this panel's category list and card grid.
  function tvKeys(ui,e) {
    if (!currentGroup(ui) || e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey) return
    var key=e.keyCode,from=e.target,dest
    if (key<37 || key>40) return
    if (ui.nav.contains(from)) {
      if (key===38) dest=from.previousElementSibling
      if (key===40) dest=from.nextElementSibling
      if (key===39) dest=ui.grid.querySelector('button') || ui.panel.querySelector('.vivoapkGroupHeading :enabled')
    } else if (ui.grid.contains(from)) {
      var cards=ui.grid.querySelectorAll('button')
      var i=Array.prototype.indexOf.call(cards,from),cols=1
      if (i<0) return
      while (cols<cards.length && cards[cols].offsetTop===cards[0].offsetTop) cols++
      if (key===37) dest=i%cols?cards[i-1]:ui.nav.querySelector('[aria-pressed="true"]')
      if (key===39 && (i+1)%cols) dest=cards[i+1]
      if (key===38) dest=i<cols?ui.panel.querySelector('.vivoapkGroupHeading button:enabled,.vivoapkGroupHeading select:enabled'):cards[i-cols]
      if (key===40 && Math.floor(i/cols)<Math.floor((cards.length-1)/cols)) dest=cards[Math.min(i+cols,cards.length-1)]
    }
    if (!dest) return
    e.preventDefault()
    e.stopPropagation()
    dest.focus()
  }
  function tvAttach(ui) {
    if (!ui.route.tv || !ui.panel) return
    if (ui.panel.parentNode!==ui.host) ui.host.appendChild(ui.panel)
    if (ui.host.getAttribute('data-vivoapk-grouped')!=='1') ui.host.setAttribute('data-vivoapk-grouped','1')
    if (document.documentElement.getAttribute(tvMode)!==ui.route.kind)
      document.documentElement.setAttribute(tvMode,ui.route.kind)
    tvFocus(ui)
  }
  function tvStyle() {
    if (document.getElementById('vivoapkTVStyle')) return
    var sheet=node('style'),prefix='html.layout-tv['+tvMode+'] '
    sheet.id='vivoapkTVStyle'
    var css='.layout-tv .skinHeader .headerSyncButton{display:none!important}'+prefix+'.skinHeader .headerTabs{display:none!important}'
    for (var kind in tvPages) {
      if (!Object.prototype.hasOwnProperty.call(tvPages,kind)) continue
      var sel=tvPages[kind],page='html.layout-tv['+tvMode+'="'+kind+'"] '+sel[0]
      var tab=page+' '+sel[1]
      css+=page+' .pageTabContent:not('+sel[1]+'),'+tab+'>:not(.itemsContainer){display:none!important}'+
        tab+'{display:block!important;visibility:visible!important;opacity:1!important;transform:none!important}'+
        tab+'>.itemsContainer[data-vivoapk-grouped]{display:block!important;padding:0!important;margin:0!important;width:100%!important}'
    }
    sheet.textContent=css+
      prefix+'.vivoapkGroupPanel{padding:1.2vh 3.2vw 2vh;gap:1.4vw;background:#111b2b;height:79vh;min-height:0;font-size:1.26vw;text-align:left}'+
      prefix+'.vivoapkGroupNav{width:24%;min-width:0;max-width:none;max-height:100%;height:100%;padding:.4em;box-sizing:border-box;overflow-y:auto;scrollbar-width:thin}'+
      prefix+'.vivoapkGroupNav button{padding:.76em .8em;border:0;border-radius:.32em;line-height:1.3;margin-bottom:.16em;white-space:normal;word-break:break-word}'+
      prefix+'.vivoapkGroupNav button[aria-pressed=true]{color:white;background:#25496f}'+
      prefix+'.vivoapkGroupMain{display:flex;flex-direction:column;min-height:0}'+
      prefix+'.vivoapkGroupHeading{padding:.38em .42em .68em;flex:none}'+
      prefix+'.vivoapkGroupHeading strong{font-size:1.05em;max-width:65%;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}'+
      prefix+'.vivoapkGroupHeading button,'+prefix+'.vivoapkGroupHeading select{font:inherit;background:#20354e;color:#fff;padding:.42em .68em;border:1px solid #495d73;border-radius:.3em;margin-left:.36em}'+
      prefix+'.vivoapkGroupHeading :disabled{opacity:.42}'+
      prefix+'.vivoapkGroupGrid{overflow-y:auto;overflow-x:hidden;min-height:0;flex:1;padding:.42em;align-items:stretch;gap:0;scrollbar-width:thin}'+
      prefix+'.vivoapkGroupCard.card{position:relative;display:block;flex:0 0 18.6%;width:18.6%!important;max-width:none;min-width:0;margin:0 .7% 1.1em!important;padding:0!important;transform:none!important;background:#1a2c41;box-sizing:border-box;border-radius:.4em;overflow:hidden;font:inherit;color:#fff}'+
      prefix+'.vivoapkGroupCard span{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;min-height:0;overflow:hidden;font-size:.95em;line-height:1.24;height:2.48em;padding:0 .4em;margin:.55em 0;white-space:normal;word-break:break-word}'+
      prefix+'.vivoapkGroupCard img{height:6.8vw;background:#162337}'+
      prefix+'.vivoapkGroupCard .material-icons{height:6.8vw;display:flex;align-items:center;justify-content:center;font-size:3.3vw;color:#98c4de;background:#162337}'+
      prefix+'.vivoapkGroupPanel[data-vivoapk-kind] .vivoapkGroupCard img,'+prefix+'.vivoapkGroupCard .vivoapkPosterPlaceholder{height:18.3vw;object-fit:contain;background:#162337}'+
      prefix+'.vivoapkGroupPanel button:focus,'+prefix+'.vivoapkGroupPanel select:focus{background:#087981!important;color:white!important;outline:.17vw solid #72f6f1!important;outline-offset:-.18vw!important;box-shadow:none!important}'+
      '.layout-tv .headerRight .vivoapkMenuRefreshEntry{padding:0 .5em;color:inherit;position:relative}'+
      '.layout-tv .headerRight .vivoapkMenuRefresh{width:auto;border:0;padding:.3em .56em;border-radius:.32em;align-items:center;font-size:.85em}'+
      '.layout-tv .headerRight .vivoapkMenuRefresh:focus{background:#087981;outline:2px solid #72f6f1}'+
      '.layout-tv .headerRight .vivoapkMenuRefreshNote:not(:empty){position:absolute;top:100%;right:0;width:17em;background:#142b45;color:white;padding:.7em;border-radius:.3em}'
    document.head.appendChild(sheet)
  }

  function groupClear() {
    var ui=groupUI
    groupUI=null
    if (!ui) return
    ui.serial++
    if (ui.route.tv) document.documentElement.removeAttribute(tvMode)
    if (ui.panel && ui.panel.parentNode) ui.panel.parentNode.removeChild(ui.panel)
    if (ui.host) ui.host.removeAttribute('data-vivoapk-grouped')
    if (ui.toolbar) ui.toolbar.removeAttribute('data-vivoapk-group-toolbar')
    if (ui.body) ui.body.removeAttribute('data-vivoapk-vod-body')
    if (ui.route.kind!=='live') {
      document.documentElement.removeAttribute('data-vivoapk-vod')
      unlock()
    }
  }
  function node(tag,name,text) {
    var n=document.createElement(tag)
    if (name) n.className=name
    if (typeof text==='string') n.textContent=text
    return n
  }
  function groupStyle() {
    if (document.getElementById('vivoapkGroupStyle')) return
    var style=node('style')
    style.id='vivoapkGroupStyle'
    style.textContent=
      '[data-vivoapk-grouped="1"]>.vivoapkGroupPanel{display:flex;width:100%;min-width:0;gap:12px;padding:8px;box-sizing:border-box;background:linear-gradient(140deg,#071d42,#174d8a);color:white}' +
      '[data-vivoapk-grouped="1"]>:not(.vivoapkGroupPanel){display:none!important}' +
      '[data-vivoapk-group-toolbar="1"]>:not(:first-child){display:none!important}' +
      '.vivoapkGroupNav{width:26%;min-width:132px;max-width:320px;flex-shrink:0;max-height:72vh;overflow:auto;align-self:flex-start}' +
      '.vivoapkGroupNav button{display:block;width:100%;border:0;border-bottom:1px solid #ffffff25;background:transparent;color:inherit;font:inherit;text-align:left;padding:13px 10px;overflow-wrap:break-word;cursor:pointer}' +
      '.vivoapkGroupNav button[aria-pressed="true"]{background:#193b70;color:#ffdf60}' +
      '.vivoapkGroupMain{flex:1;min-width:0}.vivoapkGroupHeading{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:6px;padding:8px 0}' +
      '.vivoapkGroupGrid{display:flex;flex-wrap:wrap;align-content:flex-start;gap:8px}.vivoapkGroupCard{border:0;border-radius:4px;background:#1a222b;color:white;min-width:90px;max-width:220px;width:calc(20% - 8px);padding:0;text-align:center;cursor:pointer;overflow:hidden}' +
      '.vivoapkGroupCard img{display:block;width:100%;height:100px;object-fit:contain;background:#202529}.vivoapkGroupCard span{display:block;min-height:44px;padding:7px;overflow-wrap:break-word}' +
      'html[data-vivoapk-vod] button[aria-controls="library-view-menu"]{cursor:default;pointer-events:none}' +
      'html[data-vivoapk-vod] button[aria-controls="library-view-menu"] .MuiTypography-root,html[data-vivoapk-vod] button[aria-controls="library-view-menu"] .MuiButton-endIcon,html[data-vivoapk-vod] #library-view-menu{display:none!important}' +
      'html[data-vivoapk-vod="movies"] button[aria-controls="library-view-menu"]::before{content:"Filmes";font-size:1.25em}' +
      'html[data-vivoapk-vod="series"] button[aria-controls="library-view-menu"]::before{content:"Séries";font-size:1.25em}' +
      '[data-vivoapk-vod-body="1"]>:not(.itemsContainer){display:none!important}' +
      '.vivoapkGroupPanel[data-vivoapk-kind] .vivoapkGroupCard img,.vivoapkGroupPanel[data-vivoapk-kind] .vivoapkPosterPlaceholder{display:block;width:100%;height:auto;aspect-ratio:2/3;object-fit:contain;background:#202529}' +
      '.vivoapkGroupPanel select{background:#174274;border:1px solid #ffffff38;color:white;padding:8px;max-width:100%;margin-left:5px}' +
      '.vivoapkMenuRefreshEntry{list-style:none;padding:8px 16px}.vivoapkMenuRefresh{width:100%;display:flex;align-items:center;text-align:left;background:transparent;color:inherit;border:0;border-top:1px solid #ffffff24;padding:12px 0;font:inherit;cursor:pointer}.vivoapkMenuRefresh .vivoapkRefreshIcon{font-size:24px;width:24px;height:24px;line-height:24px;margin-right:12px;flex-shrink:0}.vivoapkMenuRefresh:disabled{opacity:.55;cursor:default}.vivoapkMenuRefresh:focus{outline:2px solid #f8d85c}.vivoapkMenuRefreshNote{display:block;font-size:.85em;overflow-wrap:break-word}' +
      '.vivoapkGroupPanel button:focus{outline:2px solid #f8d85c;outline-offset:-2px}.vivoapkGroupPage{background:#174274;border:1px solid #ffffff38;color:white;padding:8px 12px;border-radius:4px;cursor:pointer}' +
      '@media(max-width:1000px){.vivoapkGroupCard{width:calc(25% - 8px)}}@media(max-width:680px){.vivoapkGroupCard{width:calc(50% - 4px);min-width:65px}.vivoapkGroupPanel{gap:7px!important;padding:4px!important}.vivoapkGroupNav{width:32%;min-width:108px}.vivoapkGroupCard img{height:80px}.vivoapkGroupNav button{padding:10px 5px;font-size:.85em}}'
    document.head.appendChild(style)
  }
  function currentGroup(ui) {
    return groupUI===ui && location.hash===ui.hash && window.ApiClient===ui.api &&
      ui.api.getCurrentUserId()===ui.user && ui.api.serverId()===ui.server &&
      groupHost(ui.route)===ui.host
  }
  function groupRequest(ui,args,path) {
    return ui.api.getJSON(ui.api.getUrl(path || 'LiveTv/Channels',args))
  }
  function groupFail(ui) {
    if (!currentGroup(ui)) return
    groupFailure={host:ui.host,user:ui.user,server:ui.server,hash:ui.hash}
    groupClear()
  }
  // The hosted document owns one landscape request from sign-in through
  // playback and Back. A missing ApiClient during navigation is not an exit.
  // Local TV bundles must never change another server's presentation.
  var mobile=null,suspended=false
  function mobileShell() {
    var shell=window.NativeShell,bridge=window.NativeInterface
    // Jellyfin Android registers its bridge before loadUrl(). The wrapper
    // is deferred. Do not acquire a second browser lock in the meantime.
    if (!shell || typeof shell.enableFullscreen!=='function' ||
        typeof shell.disableFullscreen!=='function') {
      return bridge && typeof bridge.enableFullscreen==='function' &&
        typeof bridge.disableFullscreen==='function' ? bridge : null
    }
    if (window.NativeInterface && typeof window.NativeInterface.enableFullscreen==='function') return shell
    if (window.ExpoAppInfo && window.ReactNativeWebView) return shell
    return null
  }
  function landscapeClient() {
    if (typeof window==='undefined' || localTV || television()) return false
    var classes=document.documentElement.classList,screen=window.screen
    return !!(mobile || mobileShell() || (classes && classes.contains('layout-mobile')) ||
      (window.navigator && window.navigator.maxTouchPoints>0) ||
      (screen && screen.height>screen.width))
  }
  function releaseLandscape(state) {
    var shell=state.shell
    if (state.motion) window.removeEventListener('devicemotion',state.motion)
    try {
      if (state.hold && shell && shell.disableFullscreen===state.hold) shell.disableFullscreen=state.release
      if (state.owned && shell) state.release.call(shell)
      else if (state.owned) state.orientation.unlock()
    } catch (ignore) {}
  }
  function leaveMobile() {
    var state=mobile
    mobile=null
    forgetRate()
    if (state) {
      document.documentElement.removeAttribute('data-vivoapk-reverse')
      if (state.correcting) document.documentElement.removeAttribute('data-vivoapk-half-turn')
      releaseLandscape(state)
    }
  }
  // PlayerFragment.onDestroy drops SENSOR_LANDSCAPE. Android may restore
  // the other landscape side without any resize. Keep the menu upright
  // during the handoff and request the sensor once per mismatch. The video
  // is a native surface outside the document. No timers or saved settings.
  function alignAndroidMenu(state) {
    var screen=window.screen && window.screen.orientation
    var opposite=!!(state.sideAngle && screen && /^landscape/.test(screen.type) &&
      Math.abs(state.sideAngle-screen.angle)===180)
    if (opposite===!!state.correcting) return false
    state.correcting=opposite
    if (opposite) document.documentElement.setAttribute('data-vivoapk-half-turn','1')
    else document.documentElement.removeAttribute('data-vivoapk-half-turn')
    return opposite
  }
  function holdLandscape(state) {
    // Jellyfin Web 12.4 calls NativeShell.disableFullscreen on viewbeforehide.
    // The player can relinquish its request without dropping the document's.
    // Only adapt this shell instance. Restore the exact method on pagehide.
    var shell=state.shell
    state.release=shell.disableFullscreen
    // MainActivity uses SmartOrientationListener. With auto-rotate on, it
    // clears SENSOR_LANDSCAPE as soon as the handset is within 20 degrees
    // of either side. An orientationchange callback is already too late.
    // On entry the platform can still have a portrait proposal. Ask once
    // on each crossing with hysteresis. No polling, samples stored or
    // permission requests. The rotated layout also covers skipped angles.
    if (!state.motion && location.protocol==='https:' && window.NativeInterface &&
        window.DeviceMotionEvent && typeof window.addEventListener==='function') {
      state.motion=function(event) {
        var g=event.accelerationIncludingGravity
        if (document.hidden || suspended || state!==mobile || !state.owned ||
            !g || typeof g.x!=='number' || typeof g.y!=='number') return
        var x=Math.abs(g.x),y=Math.abs(g.y)
        // Only a well defined side on a portrait-natural handset qualifies.
        // Use the existing entry/exit thresholds to reject diagonal jitter.
        if (x>=7 && y<=0.35*x) state.sideAngle=g.x>0?90:270
        else if (x<6 || y>0.48*x) state.sideAngle=0
        var correct=alignAndroidMenu(state)
        if (x*x+y*y<16) return
        var crossing=!state.sideways ? y<=0.35*x : y>0.48*x
        if (crossing) state.sideways=!state.sideways
        if (crossing || correct) requestLandscape(state,true)
      }
      window.addEventListener('devicemotion',state.motion,{passive:true})
    }
    // The Java interface is not a mutable JS wrapper.
    if (shell===window.NativeInterface) return
    state.hold=function(){
      if (mobile===state && state.owned) return
      return state.release.apply(shell,arguments)
    }
    try { shell.disableFullscreen=state.hold } catch (ignore) {}
  }
  function requestLandscape(state,force) {
    if (suspended || mobile!==state || document.hidden) return
    var shell=state.shell,orientation=state.orientation
    var portrait=window.innerHeight>window.innerWidth
    if (!portrait) {
      // Retain which side was up if Android drops its sensor lock on Back.
      var sensor=window.screen && window.screen.orientation
      var angle=sensor && typeof sensor.angle==='number'?sensor.angle:window.orientation
      if (angle===-90 || angle===270) document.documentElement.setAttribute('data-vivoapk-reverse','1')
      else if (angle===90 || angle===0) document.documentElement.removeAttribute('data-vivoapk-reverse')
    }
    if (!force && state.attempted && (!portrait || state.portrait)) {
      state.portrait=portrait
      return
    }
    state.portrait=portrait
    state.attempted=true
    // PlayerFragment.onDestroy can reset Android outside Web. Reassert on
    // the earliest orientation signal, even without a route or focus change.
    if (shell) {
      try {
        shell.enableFullscreen()
        if (!state.owned) holdLandscape(state)
        state.owned=true
      } catch (ignore) {}
      return
    }
    if (!orientation || typeof orientation.lock!=='function' || typeof orientation.unlock!=='function') return
    var attempt=++state.serial
    function denied() {
      if (state.serial===attempt) state.owned=false
    }
    try {
      var result=orientation.lock('landscape')
      state.owned=true
      if (result && result.then) result.then(null,denied)
    } catch (ignore) { denied() }
  }
  // Jellyfin Web supplies both quality preferences to ExoPlayerPlugin.play.
  // Its automatic downlinkMax cap divides a rate already in Mbit/s by eight.
  // Correct only that exact cap, with an independent sample from the same
  // server. Never request data, change a saved preference or raise a manual cap.
  var lastProbe=null,probeObserver=null
  function ownProbe(e) {
    if (e.initiatorType!=='xmlhttprequest' || e.name.indexOf('/Playback/BitrateTest?')<0) return
    var url=new window.URL(e.name)
    if (url.origin===location.origin && /\/Playback\/BitrateTest$/.test(url.pathname)) return url.search
  }
  // The pinned Web client's detectBitrate reuses its result for one hour.
  // A later resume can see that same cap, with no second BitrateTest.
  // Only extend a measurement already validated during playback of this
  // item. Never extend the clock by resuming or persist playback history.
  var priorRate=null
  function forgetRate() {
    var p=priorRate
    priorRate=null
    if (p) p.link.removeEventListener('change',forgetRate)
  }
  addEventListener('offline',forgetRate)
  function androidVideoRate(settings,item,resume) {
    var prior=priorRate
    forgetRate()
    var rate=settings.maxStreamingBitrate(false,'Video')
    if (!settings.enableAutomaticBitrateDetection(false,'Video')) return
    var link=window.navigator.connection,clock=window.performance
    var hint=link && link.downlinkMax
    if (typeof hint!=='number' || !isFinite(hint) || hint<=0 || link.saveData ||
        Math.abs(rate-hint*1000000*0.7/8)>1 || !clock || !clock.getEntriesByType) return
    // Reuse only a completed, uncached measurement by Jellyfin's XHR.
    // Polyfin returns the requested length rounded up to a power of two.
    var entries=clock.getEntriesByType('resource')
    var e=lastProbe
    for (var i=entries.length-1;i>=0;i--) {
      if (ownProbe(entries[i]) && (!e || entries[i].responseEnd>e.responseEnd)) e=entries[i]
    }
    if (e) {
      var bytes={'?Size=500000':524288,'?Size=1000000':1048576,'?Size=3000000':4194304}[ownProbe(e)]
      var elapsed=e.responseEnd-e.fetchStart,age=clock.now()-e.responseEnd
      if (!bytes || e.encodedBodySize!==bytes || !(e.transferSize>0) ||
          !(elapsed>0 && age>=0) || (e.responseStatus && e.responseStatus!==200)) return
      var api=window.ApiClient
      var user=api && typeof api.getCurrentUserId==='function' && api.getCurrentUserId()
      var server=api && typeof api.serverId==='function' && api.serverId()
      var watch=!!(user && server && item.Id && typeof link.addEventListener==='function' &&
        typeof link.removeEventListener==='function' && window.navigator.onLine!==false)
      if (age>=60000 && !(age<3600000 && watch && resume && prior &&
          prior.item===item.Id && prior.user===user && prior.server===server &&
          prior.end===e.responseEnd && prior.link===link && prior.hint===hint &&
          prior.type===link.type && prior.network===link.effectiveType)) return
      // Retain 30% headroom on observed throughput, count latency as well
      // and never exceed the link hint or Jellyfin's signed integer limit.
      var limit=Math.floor(Math.min(2147483647,hint*1000000,bytes*8000*0.7/elapsed))
      if (limit>rate) {
        if (watch) {
          priorRate={user:user,server:server,item:item.Id,link:link,hint:hint,end:e.responseEnd,
            type:link.type,network:link.effectiveType}
          link.addEventListener('change',forgetRate)
        }
        return limit
      }
      return
    }
  }
  // A fresh device may have received physical MKV indices in the item
  // details before its first PlaybackInfo. Android 2.7.3's PlayOptions
  // takes precedence over the new source default. Translate that one
  // index into the order used by projectAndroidMKV, once, at handoff.
  function androidMKVStart(options,item) {
    var host=window.NativeShell && window.NativeShell.AppHost
    // Jellyfin Web sends a decimal string from the picker. PlayOptions
    // also accepts the numeric form. Keep disabled or missing values.
    var index=options.subtitleStreamIndex
    if (typeof index==='string' && /^[1-9][0-9]*$/.test(index)) index=Number(index)
    if (!host || typeof host.appVersion!=='function' || host.appVersion()!=='2.7.3' ||
        typeof host.appName!=='function' || host.appName()!=='Jellyfin for Android' ||
        options.playFromDownloads || options.items.length!==1 ||
        !Number.isInteger(index) || index<2 || !options.mediaSourceId ||
        !Array.isArray(item.MediaSources)) return
    var sources=item.MediaSources.filter(function (s) { return s && s.Id===options.mediaSourceId })
    if (sources.length!==1 || sources[0].Container!=='mkv') return
    var list=sources[0].MediaStreams
    if (!Array.isArray(list) || list.length<4 || index>=list.length-1) return
    for (var i=0;i<list.length;i++) {
      var stream=list[i]
      if (!stream || stream.Index!==i || stream.IsExternal) return
      if (i===0) {
        if (stream.Type!=='Video' || stream.Codec!=='h264') return
      } else if (i===1) {
        if (stream.Type!=='Audio' || stream.Codec!=='eac3') return
      } else if (i===list.length-1) {
        if (stream.Type!=='Video' || stream.Codec!=='png' || stream.CodecTag!=='MPNG') return
      } else if (stream.Type!=='Subtitle' || stream.Codec!=='subrip') return
    }
    return Object.assign({},options,{subtitleStreamIndex:index+1})
  }
  var nativePlay=null
  function androidVideoPreferences() {
    var player=window.ExoPlayer
    if (!player || player.id!=='exoplayer' || !window.NativePlayer ||
        player._nativePlayer!==window.NativePlayer || typeof player.play!=='function' ||
        player.play===nativePlay || !player.appSettings) return
    // A catalogue with many posters can fill the browser's timing buffer.
    // Keep only the most recent local probe, without clearing that buffer.
    if (!probeObserver && window.PerformanceObserver && window.URL) {
      try {
        probeObserver=new window.PerformanceObserver(function (batch) {
          var list=batch.getEntries()
          for (var i=0;i<list.length;i++) if (ownProbe(list[i])) lastProbe=list[i]
        })
        probeObserver.observe({entryTypes:['resource']})
      } catch (ignore) {}
    }
    var play=player.play
    nativePlay=function (options) {
      var settings=this.appSettings,limit
      try {
        var item=options && options.items && options.items[0]
        if (item && (item.Type==='Movie' || item.Type==='Episode')) {
          limit=androidVideoRate(settings,item,Number(options.startPositionTicks)>0)
          var start=androidMKVStart(options,item)
          if (start) arguments[0]=start
        } else forgetRate()
      } catch (ignore) {}
      if (!limit) return play.apply(this,arguments)
      // The stock 2.7.3 plugin reads both preferences synchronously before
      // loadPlayer. Scope the override to its remote video getter alone.
      var scoped=Object.create(settings)
      scoped.maxStreamingBitrate=function (local,kind) {
        if (arguments.length===2 && local===false && kind==='Video') return limit
        return settings.maxStreamingBitrate.apply(settings,arguments)
      }
      this.appSettings=scoped
      try { return play.apply(this,arguments) }
      finally { this.appSettings=settings }
    }
    player.play=nativePlay
  }
  function mobileFollow(force) {
    if (suspended || typeof window==='undefined' || localTV) return
    if (priorRate && (!window.ApiClient || typeof window.ApiClient.getCurrentUserId!=='function' ||
        window.ApiClient.getCurrentUserId()!==priorRate.user)) forgetRate()
    androidVideoPreferences()
    if (!landscapeClient()) {
      leaveMobile()
      return
    }
    var shell=mobileShell(),orientation=window.screen && window.screen.orientation
    // NativeShell may be injected after the extension. Never discard an
    // active native lock just because the bridge is momentarily unavailable.
    if (mobile && !shell && mobile.shell) return
    if (mobile && mobile.shell && shell && mobile.shell!==shell && mobile.owned) {
      // Replaced wrappers still address the same host for this document.
      // Return the previous method without telling the host to turn back.
      if (shell===window.NativeInterface) return
      if (mobile.hold && mobile.shell.disableFullscreen===mobile.hold) {
        try { mobile.shell.disableFullscreen=mobile.release } catch (ignore) {}
      }
      mobile.shell=shell
      holdLandscape(mobile)
    }
    if (!mobile || mobile.shell!==shell || (!shell && mobile.orientation!==orientation)) {
      leaveMobile()
      mobile={shell:shell,orientation:orientation,serial:0,attempted:false,owned:false}
    }
    requestLandscape(mobile,force===true)
  }
  // Mark only the native library row. Leave resume, poster and episode
  // carousels scrollable. Retain the original links, images and focus.
  function mobileTiles(root) {
    if (television() || (!landscapeClient() && !(typeof window!=='undefined' && window.innerHeight>window.innerWidth))) return
    var rows=root.querySelectorAll('.homeSectionsContainer .itemsContainer')
    for (var i=0;i<rows.length;i++) {
      var row=rows[i],cards=row.children,mask=0
      if (cards.length===3) for (var j=0;j<3;j++) {
        var card=cards[j],kind=card.getAttribute('data-collectiontype')
        if (card.classList.contains('card') && homeEmblems[kind] &&
            card.getAttribute('data-type')===homeEmblems[kind].type) {
          mask|=kind==='livetv'?1:kind==='movies'?2:4
        }
      }
      if (mask===7) row.setAttribute('data-vivoapk-libraries','1')
      else row.removeAttribute('data-vivoapk-libraries')
    }
  }
  function landscapeStyles() {
    // When the OS keeps a portrait viewport, give the hosted page the
    // landscape dimensions before the next paint. Native rotation switches
    // this off automatically. No duplicated views, bitmap or pointer mapping.
    // The local TV bundle may also be used for unrelated Jellyfin servers.
    if (localTV) return ''
    var appBar='body #reactRoot > .MuiBox-root > .MuiAppBar-root.MuiAppBar-positionFixed'
    return '@media (min-aspect-ratio:1/1){html[data-vivoapk-half-turn] body{'+
      'transform-origin:50% 50%!important;transform:rotate(180deg)!important;transition:none!important}}'+
      '@media not all and (min-aspect-ratio:1/1){'+
      'html{overflow:hidden!important}'+
      'html body{position:fixed!important;top:0!important;left:100%!important;margin:0!important;'+
        'width:100vh!important;width:100dvh!important;height:100vw!important;height:100dvw!important;'+
        'max-width:none!important;max-height:none!important;box-sizing:border-box;overflow:hidden!important;overflow:clip!important;overflow-anchor:none;'+
        'transform-origin:0 0!important;transform:rotate(90deg)!important}'+
      'html[data-vivoapk-reverse] body{top:100%!important;left:0!important;transform:rotate(-90deg)!important}'+
      'body .backgroundContainer{width:100%!important}'+
      // OffsetAppBar reads the transformed height on resize. At 90 degrees
      // that is the whole landscape width. In the rotated flex column let
      // the actual toolbar reserve its own height, including library tabs.
      // Keep the original fixed bar and spacer in a native landscape window.
      appBar+'{position:sticky!important;top:0;flex-shrink:0}'+
      appBar+' + div[aria-hidden="true"]{display:none!important}'+
      'body #reactRoot > .MuiBox-root > main.MuiBox-root{min-height:0}'+
      // Keep login scrolling inside its own Jellyfin page. Otherwise a
      // focused submit button can move the entire next view off screen.
      'body #reactRoot{position:relative;overflow-x:hidden;overflow-y:auto;height:100%}'+
      'body #reactRoot .mainAnimatedPage{box-sizing:border-box;max-height:100%;overflow-x:hidden;overflow-y:auto;overflow-anchor:none}'+
      'body #indexPage,body #homeTab{overflow-anchor:none}'+
      'body .vivoapkGroupNav{max-height:72vw}'+
      'body .videoPlayerContainer{width:100%!important;height:100%!important}'+
      'body .htmlvideoplayer{object-fit:contain}'+
      'body .vivoapkGroupPanel .vivoapkGroupCard{width:calc(25% - 8px)}'+
      '}'
  }
  function mobileStyles() {
    var row='#indexPage #homeTab .itemsContainer[data-vivoapk-libraries="1"]'
    return landscapeStyles()+
      row+'{display:grid!important;grid-template-columns:repeat(3,minmax(0,1fr));gap:1.6vw;width:100%!important;max-width:100%;box-sizing:border-box;white-space:normal!important}'+
      row+'>.card{width:100%!important;max-width:none;min-width:0;margin:0!important;padding:0!important}'+
      row+'>.card>.cardBox{margin:0!important}'+
      row+' .cardPadder{padding-bottom:56.25%!important}'+
      row+' .cardContent{background-size:contain!important;background-position:center;background-repeat:no-repeat}'+
      row+' .card[data-vivoapk-brand-loaded="1"] .cardText{display:none!important}'
  }

  // The authenticated refresh action still belongs to the current account.
  var refreshUI=null
  function currentRefresh(ui) {
    return refreshUI===ui && typeof window!=='undefined' && window.ApiClient===ui.api &&
      ui.api.getCurrentUserId()===ui.user && ui.api.serverId()===ui.server
  }
  function detachRefresh(ui) {
    if (ui && ui.entry && ui.entry.parentNode) ui.entry.parentNode.removeChild(ui.entry)
    if (ui) {ui.entry=null;ui.button=null;ui.note=null}
  }
  function refreshFollow() {
    var api=typeof window!=='undefined' && window.ApiClient
    if (!api || typeof api.ajax!=='function' || typeof api.getUrl!=='function' ||
        typeof api.getCurrentUserId!=='function' || typeof api.serverId!=='function') {
      detachRefresh(refreshUI);refreshUI=null;return
    }
    var user=api.getCurrentUserId(),server=api.serverId()
    if (!user || !server) {detachRefresh(refreshUI);refreshUI=null;return}
    if (!refreshUI || !currentRefresh(refreshUI)) {
      detachRefresh(refreshUI)
      refreshUI={api:api,user:user,server:server,busy:false,message:''}
    }
    var ui=refreshUI
    // TV has a remote-accessible home header instead of a library drawer.
    var tv=television()
    var host=tv ? (/^#!?\/home(?:[?]|$)/.test(location.hash) ? document.querySelector('.skinHeader .headerRight') : null) :
      document.querySelector('ul[aria-labelledby="libraries-subheader"]') || document.querySelector('.mainDrawer .libraryMenuOptions')
    if (tv && host) tvStyle()
    if (!host) {detachRefresh(ui);return}
    if (!ui.entry || ui.entry.parentNode!==host) {
      detachRefresh(ui)
      groupStyle()
      ui.entry=node(host.tagName==='UL'?'li':'div','vivoapkMenuRefreshEntry')
      ui.button=node('button','vivoapkMenuRefresh')
      var refreshIcon=node('span','material-icons refresh vivoapkRefreshIcon')
      refreshIcon.setAttribute('aria-hidden','true')
      ui.button.appendChild(refreshIcon)
      ui.button.appendChild(node('span','vivoapkMenuRefreshLabel','Atualizar'))
      ui.button.type='button'
      ui.button.setAttribute('aria-label','Atualizar catálogo')
      ui.button.addEventListener('click',function(event){
        if (event && event.stopPropagation) event.stopPropagation()
        refreshCatalogue(ui)
      })
      // Keep the drawer open so completion and Retry-After are readable.
      ui.button.addEventListener('keydown',function(event){
        if (event && event.stopPropagation && (event.key==='Enter'||event.key===' '||event.keyCode===13||event.keyCode===32)) event.stopPropagation()
      })
      ui.note=node('span','vivoapkMenuRefreshNote','')
      ui.note.setAttribute('aria-live','polite')
      ui.entry.appendChild(ui.button)
      ui.entry.appendChild(ui.note)
      host.appendChild(ui.entry)
    }
    // A native drawer rerender may add a new library after our row.
    if (host.lastChild && host.lastChild!==ui.entry) {
      host.removeChild(ui.entry)
      host.appendChild(ui.entry)
    }
    if (ui.button.disabled!==ui.busy) ui.button.disabled=ui.busy
    if (ui.note.textContent!==ui.message) ui.note.textContent=ui.message
  }
  function refreshCatalogue(ui) {
    if (!currentRefresh(ui) || ui.busy) return
    ui.busy=true
    ui.message='A atualizar o catálogo…'
    refreshFollow()
    function failed(error) {
      if (!currentRefresh(ui)) return
      ui.busy=false
      var retry=Number(error && error.headers && error.headers.get('Retry-After'))
      ui.message=retry>0 ?
        'Tenta novamente em '+Math.ceil(retry/60)+' min.' :
        'Atualização não confirmada. Tenta novamente mais tarde.'
      refreshFollow()
    }
    ui.api.ajax({type:'POST',url:ui.api.getUrl('Polyfin/LiveTv/Refresh'),dataType:'json'}).then(function(data) {
      if (!currentRefresh(ui)) return
      if (!data || data.Updated!==true) return failed()
      ui.busy=false
      ui.message='Catálogo atualizado.'
      // Re-read an open native panel after the original importer publishes
      // the replacement catalogue. Native LibraryChanged updates home rows.
      groupClear()
      groupFailure=null
      groupsFollow(true)
      refreshFollow()
    },failed)
  }
  function groupPage(ui,group,start) {
    var serial=++ui.serial
    if (ui.status) ui.status.textContent='A carregar…'
    var isLive=ui.route.kind==='live'
    var args={StartIndex:start,Limit:100,Fields:'PrimaryImageAspectRatio',EnableImageTypes:'Primary'}
    var path='LiveTv/Channels'
    if (isLive) {
      args.AddCurrentProgram=false
      if (group.Id) args.VivoAPKGroup=group.Id
    } else {
      path='Items'
      args.ParentId=ui.parent
      args.IncludeItemTypes=ui.route.type
      args.Recursive=true
      args.EnableUserData=true
      args.SortBy=ui.sort.key
      args.SortOrder=ui.sort.order
      if (group.Id) args.GenreIds=group.Id
      if (group.Special==='recent') {
        // Latest is the original, bounded recent-items row, not a second catalogue.
        path='Items/Latest'
        delete args.StartIndex
        delete args.SortBy
        delete args.SortOrder
        delete args.Recursive
        start=0
      } else if (group.Special==='resume') {
        path='UserItems/Resume'
        args.IncludeItemTypes=ui.route.kind==='series'?'Episode':'Movie'
        delete args.SortBy
        delete args.SortOrder
        delete args.Recursive
        args.EnableTotalRecordCount=true
      }
    }
    if (group.Favorite) args.IsFavorite=true
    groupRequest(ui,args,path).then(function(page) {
      if (!currentGroup(ui) || serial!==ui.serial) return
      if (group.Special==='recent' && Array.isArray(page)) page={Items:page,TotalRecordCount:page.length}
      if (!page || !Array.isArray(page.Items) || typeof page.TotalRecordCount!=='number') return groupFail(ui)
      if (!ui.route.tv && group.Special==='resume' && start>0 && !page.Items.length && start>=page.TotalRecordCount) {
        groupPage(ui,group,Math.max(0,Math.floor((page.TotalRecordCount-1)/100)*100))
        return
      }
      ui.group=group
      ui.start=start
      ui.total=page.TotalRecordCount
      if (!ui.panel) {
        groupStyle()
        if (ui.route.tv) tvStyle()
        ui.panel=node('div','vivoapkGroupPanel')
        if (ui.route.tv) ui.panel.addEventListener('keydown',function(e){tvKeys(ui,e)},true)
        if (!isLive) ui.panel.setAttribute('data-vivoapk-kind',ui.route.kind)
        ui.nav=node('nav','vivoapkGroupNav')
        ui.nav.setAttribute('aria-label','Categorias')
        var main=node('section','vivoapkGroupMain')
        var bar=node('div','vivoapkGroupHeading')
        ui.status=node('strong','','')
        bar.appendChild(ui.status)
        var controls=node('div')
        ui.prev=node('button','vivoapkGroupPage','‹')
        ui.next=node('button','vivoapkGroupPage','›')
        ui.prev.setAttribute('aria-label','Página anterior')
        ui.next.setAttribute('aria-label','Página seguinte')
        ui.prev.type=ui.next.type='button'
        ui.prev.addEventListener('click',function(){groupPage(ui,ui.group,Math.max(0,ui.start-100))})
        ui.next.addEventListener('click',function(){groupPage(ui,ui.group,ui.start+100)})
        controls.appendChild(ui.prev)
        controls.appendChild(ui.next)
        if (!isLive) {
          var sorts=[{name:'Título A–Z',key:'SortName',order:'Ascending'},{name:'Título Z–A',key:'SortName',order:'Descending'},
            {name:'Mais recentes',key:'DateCreated',order:'Descending'},{name:'Ano',key:'ProductionYear',order:'Descending'}]
          ui.sortControl=node('select')
          ui.sortControl.setAttribute('aria-label','Ordenar')
          sorts.forEach(function(sort,i) {
            var option=node('option','',sort.name)
            option.value=String(i)
            ui.sortControl.appendChild(option)
          })
          ui.sortControl.value='0'
          ui.sortControl.addEventListener('change',function() {
            ui.sort=sorts[Number(ui.sortControl.value)] || sorts[0]
            groupPage(ui,ui.group,0)
          })
          controls.appendChild(ui.sortControl)
        }
        bar.appendChild(controls)
        main.appendChild(bar)
        ui.grid=node('div','vivoapkGroupGrid')
        main.appendChild(ui.grid)
        ui.panel.appendChild(ui.nav)
        ui.panel.appendChild(main)
        ui.buttons=[]
        ui.groups.forEach(function(g) {
          var button=node('button','',g.Name+(typeof g.Count==='number'?' ('+g.Count+')':''))
          button.type='button'
          button.setAttribute('aria-pressed','false')
          button.addEventListener('click',function(){groupPage(ui,g,0)})
          ui.buttons.push({group:g,button:button})
          ui.nav.appendChild(button)
        })
        ui.host.appendChild(ui.panel)
        ui.host.setAttribute('data-vivoapk-grouped','1')
        var menuButton=document.querySelector('button[aria-controls="library-view-menu"]')
        if (menuButton && menuButton.closest) {
          ui.toolbar=menuButton.closest('.MuiToolbar-root')
          if (ui.toolbar) ui.toolbar.setAttribute('data-vivoapk-group-toolbar','1')
        }
        if (!isLive) {
          // ItemsView's native alphabet picker is a sibling of ItemsContainer.
          // The panel has its own sorting and pagination, so do not leave
          // an orphaned control targeting the hidden original grid.
          if (ui.host.parentNode && ui.host.parentNode.classList &&
              ui.host.parentNode.classList.contains('padded-bottom-page')) {
            ui.body=ui.host.parentNode
            ui.body.setAttribute('data-vivoapk-vod-body','1')
          }
          document.documentElement.setAttribute('data-vivoapk-vod',ui.route.kind)
          lockMenu(ui.route.title)
        }
      }
      ui.buttons.forEach(function(b){b.button.setAttribute('aria-pressed',b.group===group?'true':'false')})
      ui.status.textContent=group.Name+' · '+(ui.total?(start+1)+'–'+Math.min(start+page.Items.length,ui.total)+' de '+ui.total:'0')
      ui.prev.disabled=start===0
      ui.next.disabled=group.Special==='recent' || start+page.Items.length>=ui.total || page.Items.length===0
      if (ui.sortControl) ui.sortControl.disabled=!!group.Special
      while (ui.grid.firstChild) ui.grid.removeChild(ui.grid.firstChild)
      page.Items.forEach(function(item) {
        var expected=group.Special==='resume' && ui.route.kind==='series'?'Episode':ui.route.type
        if (!item || item.Type!==expected || !/^[a-f0-9]{32}$/i.test(item.Id)) return
        var button=node('button','vivoapkGroupCard card itemAction')
        var label=item.Name || (isLive?'Canal':ui.route.type==='Movie'?'Filme':'Série')
        if (item.Type==='Episode' && item.SeriesName) label=item.SeriesName+' · '+label
        var ticks=Number(item.UserData && item.UserData.PlaybackPositionTicks)||0
        button.type='button'
        button.setAttribute('data-action',isLive?'play':group.Special==='resume' && ticks>0?'resume':'link')
        button.setAttribute('data-id',item.Id)
        button.setAttribute('data-serverid',ui.server)
        button.setAttribute('data-type',item.Type)
        button.setAttribute('data-mediatype',isLive?'Video':item.MediaType || 'Video')
        button.setAttribute('data-isfolder',item.Type==='Series'?'true':'false')
        if (!isLive) {
          button.setAttribute('data-context',ui.route.collection)
          button.setAttribute('data-parentid',ui.parent)
          if (ticks>0) button.setAttribute('data-positionticks',String(ticks))
        }
        button.setAttribute('aria-label',label)
        var imageId=item.Id,imageTag=item.ImageTags && item.ImageTags.Primary
        if (item.Type==='Episode' && !imageTag && /^[a-f0-9]{32}$/i.test(item.PrimaryImageItemId || '') && item.PrimaryImageTag) {
          imageId=item.PrimaryImageItemId
          imageTag=item.PrimaryImageTag
        } else if (item.Type==='Episode' && !imageTag && /^[a-f0-9]{32}$/i.test(item.SeriesId || '') && item.SeriesPrimaryImageTag) {
          imageId=item.SeriesId
          imageTag=item.SeriesPrimaryImageTag
        }
        if (imageTag) {
          var img=node('img')
          img.alt=''
          img.src=ui.api.getUrl('Items/'+imageId+'/Images/Primary',{tag:imageTag,maxWidth:300})
          img.setAttribute('loading','lazy')
          button.appendChild(img)
        } else if (ui.route.tv) {
          var icon=node('div','material-icons '+(isLive?'live_tv':item.Type==='Series'?'tv':'movie')+(isLive?'':' vivoapkPosterPlaceholder'))
          icon.setAttribute('aria-hidden','true')
          button.appendChild(icon)
        } else if (!isLive) button.appendChild(node('div','vivoapkPosterPlaceholder'))
        button.appendChild(node('span','',label))
        ui.grid.appendChild(button)
      })
      if (!ui.grid.firstChild) ui.grid.appendChild(node('p','',isLive?'Nenhum canal nesta categoria.':'Nenhum título nesta categoria.'))
      if (ui.route.tv) {
        ui.grid.scrollTop=0
        tvAttach(ui)
      }
    },function(){if(serial===ui.serial)groupFail(ui)})
  }
  function groupsFollow(afterRefresh) {
    if (typeof window==='undefined' || !window.ApiClient) {groupClear();return}
    var api=window.ApiClient,r=route(location.hash)
    if (!r || r.valid===false || typeof api.getJSON!=='function' || typeof api.getUrl!=='function' ||
        typeof api.getCurrentUserId!=='function' || typeof api.serverId!=='function') {groupClear();return}
    var user=api.getCurrentUserId(),server=api.serverId()
    if (television()) selectTV(r)
    var host=groupHost(r)
    if (!host || !user || !server) {groupClear();return}
    if (groupUI && groupUI.host===host && currentGroup(groupUI) && (r.tv || !groupUI.panel || groupUI.panel.parentNode===host)) {
      if (r.tv) tvAttach(groupUI)
      if (groupUI.panel && r.kind!=='live') lockMenu(r.title)
      return
    }
    groupClear()
    if (groupFailure && groupFailure.host===host && groupFailure.user===user && groupFailure.server===server && groupFailure.hash===location.hash) return
    var ui={host:host,api:api,user:user,server:server,serial:0,afterRefresh:afterRefresh===true,
      route:r,hash:location.hash,sort:{key:'SortName',order:'Ascending'}}
    groupUI=ui
    function open(groups,total) {
      if (!currentGroup(ui)) return
      ui.groups=[{Name:'Todos'},{Name:'Favoritos',Favorite:true}]
      if (r.kind==='live') ui.groups[0].Count=total
      else ui.groups=ui.groups.concat([{Name:'Recentemente adicionados',Special:'recent'},{Name:'Continuar a ver',Special:'resume'}])
      ui.groups=ui.groups.concat(groups)
      var back=resumeReturn
      resumeReturn=null
      if (back && !ui.afterRefresh && !r.tv && r.kind!=='live' && back.hash===ui.hash &&
          back.user===user && back.server===server && back.parent===ui.parent) {
        var resume=ui.groups.filter(function(g){return g.Special==='resume'})[0]
        if (resume) return groupPage(ui,resume,back.start)
      }
      groupPage(ui,ui.afterRefresh || !groups.length ? ui.groups[0] : groups[0],0)
    }
    if (r.kind==='live') {
      groupRequest(ui,{VivoAPKGroups:true,AddCurrentProgram:false}).then(function(data){
        if (!currentGroup(ui)) return
        if (!data || !Array.isArray(data.Groups) || typeof data.TotalRecordCount!=='number') return groupFail(ui)
        open(data.Groups.filter(function(g){return g && typeof g.Id==='string' && g.Id && typeof g.Name==='string' && typeof g.Count==='number' && g.Count>0}),data.TotalRecordCount)
      },function(){groupFail(ui)})
      return
    }
    // Resolve only the signed-in user's existing library, never mix the
    // movie and series catalogues or guess an unrecognised parent ID.
    groupRequest(ui,{UserId:ui.user},'UserViews').then(function(data) {
      if (!currentGroup(ui)) return
      if (!data || !Array.isArray(data.Items)) return groupFail(ui)
      var views=data.Items.filter(function(view) {
        return view && view.CollectionType===r.collection && /^[a-f0-9]{32}$/i.test(view.Id) &&
          (!r.parent || r.parent.toLowerCase()===view.Id.toLowerCase())
      })
      if (views.length!==1) return groupFail(ui)
      ui.parent=views[0].Id
      // /Genres preserves the catalogue's native option order.
      return groupRequest(ui,{ParentId:ui.parent,IncludeItemTypes:r.type},'Genres').then(function(data) {
        if (!currentGroup(ui)) return
        if (!data || !Array.isArray(data.Items)) return groupFail(ui)
        var seen={}
        var groups=data.Items.filter(function(g){
          if (!g || typeof g.Name!=='string' || !g.Name || !/^[a-f0-9]{32}$/i.test(g.Id) || seen[g.Id.toLowerCase()]) return false
          seen[g.Id.toLowerCase()]=true
          return true
        })
        open(groups)
      },function(){groupFail(ui)})
    },function(){groupFail(ui)})
  }


  // The official libraryTiles renders asynchronously, after a page event,
  // and imageLoader only sets backgroundImage after its preloader succeeds.
  // Install CSS independently of the drawer and observe the native home
  // container, not the player or its lifecycle. No CSS :has dependency.
  var homeObserver=null, homeObserved=null
  var homeEmblems={
    livetv:{type:'UserView',tag:'5a1aae4eabbb2de82c7e488497782037'},
    movies:{type:'CollectionFolder',tag:'aad3bfa7d3a34b03830bccaec181b580'},
    tvshows:{type:'CollectionFolder',tag:'d9302225c89abe64b6ea9613205cc749'}
  }
  function markHomeTiles(root) {
    var cards=root.querySelectorAll('.homeSectionsContainer .card[data-collectiontype]')
    for(var i=0;i<cards.length;i++) {
      var card=cards[i],brand=homeEmblems[card.getAttribute('data-collectiontype')]
      var image=card.querySelector('.cardBox > .cardScalable > .cardContent')
      if(brand && card.getAttribute('data-type')===brand.type && image &&
          image.style && image.style.backgroundImage &&
          image.style.backgroundImage.indexOf(brand.tag)!==-1 &&
          !image.hasAttribute('data-src')) {
        card.setAttribute('data-vivoapk-brand-loaded','1')
      } else {
        card.removeAttribute('data-vivoapk-brand-loaded')
      }
    }
  }
  function observeHome() {
    if(!enabled()) return
    if(typeof window==='undefined' || !document.head) return
    // The default layout is needed before sign-in, even on a client that
    // does not support a live observer for the artwork on Home.
    if(!document.getElementById('vivoapkHomeTilesStyle')) {
      var css=node('style')
      css.id='vivoapkHomeTilesStyle'
      css.textContent='#indexPage #homeTab .homeSectionsContainer .card[data-vivoapk-brand-loaded="1"] > .cardBox > .cardFooter{display:none!important}'
      css.textContent+='.layout-tv #indexPage #homeTab .card[data-vivoapk-brand-loaded="1"] .cardText{display:none!important}'
      css.textContent+=mobileStyles()
      document.head.appendChild(css)
    }
    if(typeof window.MutationObserver!=='function') return
    // A cached page may exist outside Home. Observe only the actual home
    // route; when React mounts it later, switch from discovery to its root.
    if(!/^#!?\/home(?:[?]|$)/.test(location.hash)) {
      if(homeObserver) homeObserver.disconnect()
      homeObserver=null
      homeObserved=null
      return
    }
    var root=document.querySelector('#indexPage #homeTab')
    var target=root||document.documentElement
    if(!target) return
    if(homeObserved!==target) {
      if(homeObserver) homeObserver.disconnect()
      homeObserver=new window.MutationObserver(observeHome)
      homeObserved=target
      var options={childList:true,subtree:true}
      if(root){options.attributes=true;options.attributeFilter=['style','data-src']}
      homeObserver.observe(target,options)
    }
    if(root) {
      markHomeTiles(root)
      mobileTiles(root)
      if (television()) refreshFollow()
    }
  }

  function follow() {
    if (!enabled()) {
      resumeReturn=null
      leaveMobile()
      if (homeObserver) homeObserver.disconnect()
      homeObserver=homeObserved=null
      stopWatchingTV()
      detachRefresh(refreshUI)
      refreshUI=null
      groupClear()
      unlock()
      document.documentElement.removeAttribute(marker)
      return
    }
    mobileFollow()
    observeHome()
    refreshFollow()
    var current=location.hash,r=route(current)
    rememberResume(current)
    if (r && television()) selectTV(r)
    watchTV(r)
    if (!r || r.valid===false) {
      pending=null
      groupFailure=null
      groupClear()
      document.documentElement.removeAttribute(marker)
      unlock()
      return
    }
    if (groupUI && groupUI.hash!==current) groupClear()
    if (r.kind==='live') {
      document.documentElement.setAttribute(marker,'channels')
      style()
      lockMenu()
    } else {
      document.documentElement.removeAttribute(marker)
      if (!groupUI || !groupUI.panel) unlock()
    }
    var next=singleTab(current)
    if (next!==current) {
      if (pending!==current) {
        pending=current
        // Replace the invalid entry without adding another browser-history entry.
        location.replace(next)
      }
      return
    }
    pending=null
    groupsFollow()
  }
  function preventMenu(event) {
    if (!enabled()) return
    if (!live.test(location.hash) && !(groupUI && groupUI.panel && currentGroup(groupUI) && groupUI.route.kind!=='live')) return
    if (!ancestor(event.target, 'BUTTON', 'aria-controls', menu)) return
    if (event.type === 'keydown' && event.keyCode !== 13 && event.keyCode !== 32 && event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    event.stopPropagation()
  }
  // Same link-opening convention as Polyfin's 05-chosen-screen. Use the
  // existing shared page-change event for React navigation, not a second
  // observer, a second router or global history wrappers.
  addEventListener('mousedown', rewrite, true)
  addEventListener('touchstart', rewrite, true)
  addEventListener('click', rewrite, true)
  addEventListener('click', preventMenu, true)
  addEventListener('keydown', preventMenu, true)
  addEventListener('hashchange', follow)
  addEventListener('popstate', follow)
  document.addEventListener('polyfinpagechange', follow)
  document.addEventListener('DOMContentLoaded', follow)
  document.addEventListener('viewshow',function(){
    if (television()) scheduleTV()
    else if (landscapeClient()) { mobileFollow();refreshFollow() }
  },true)
  // Jellyfin views bubble pagehide/pageshow on internal navigation. Only
  // a transition of the Window itself suspends/resumes this document.
  addEventListener('pagehide',function(event){
    if (event.target!==window) return
    suspended=true
    leaveMobile()
  })
  addEventListener('pageshow',function(event){
    if (event.target!==window) return
    suspended=false
    mobileFollow()
  })
  document.addEventListener('visibilitychange',function(){
    if (!document.hidden) mobileFollow(true)
  })
  function checkViewport() {
    if (typeof window==='undefined' || document.hidden || suspended || localTV) return
    var started=!!mobile
    mobileFollow()
    if ((!started && mobile) || (!mobile && window.innerHeight>window.innerWidth)) observeHome()
  }
  function orientationChanged() {
    var orientation=window.screen && window.screen.orientation
    if (!document.hidden && !suspended && mobile && mobile.owned && mobile.motion &&
        alignAndroidMenu(mobile)) requestLandscape(mobile,true)
    // Some WebViews report the screen type before innerHeight changes.
    if (!document.hidden && mobile && mobile.shell && !mobile.portrait && orientation &&
        /^portrait/.test(orientation.type) && window.innerWidth>window.innerHeight) {
      requestLandscape(mobile,true)
      if (mobile) mobile.portrait=true
    } else checkViewport()
  }
  addEventListener('resize',checkViewport)
  addEventListener('orientationchange',orientationChanged)
  if (typeof window!=='undefined' && window.screen && window.screen.orientation &&
      typeof window.screen.orientation.addEventListener==='function')
    window.screen.orientation.addEventListener('change',orientationChanged)
  addEventListener('focus',checkViewport)
  function fullscreenChanged() { mobileFollow(!!(document.fullscreenElement || document.webkitFullscreenElement)) }
  document.addEventListener('fullscreenchange',fullscreenChanged)
  document.addEventListener('webkitfullscreenchange',fullscreenChanged)
  follow()
})()
