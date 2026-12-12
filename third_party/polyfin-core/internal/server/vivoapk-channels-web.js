// VivoAPK commercial presentation, loaded by Polyfin's existing Web extension
// point. Jellyfin Web 12.4: appRouter.getRouteUrl, useCurrentTab,
// constants/libraryRoutes (native Channels tab 2), LibraryViewMenu.
// No credentials or storage. The group menu uses the native channel API
// and the original Jellyfin play shortcuts.
;(function () {
  var live = /^(#!?\/livetv)(?:\?([^#]*))?$/
  var marker = 'data-vivoapk-live'
  var menu = 'library-view-menu'
  var locked = null
  var pending = null

  function channels(hash) {
    var match = live.exec(hash)
    if (!match) return hash
    var parts = (match[2] || '').split('&')
    var kept = []
    for (var i = 0; i < parts.length; i++) {
      if (!parts[i]) continue
      var key = parts[i].split('=')[0]
      try { key = decodeURIComponent(key) } catch (error) {}
      if (key !== 'tab') kept.push(parts[i])
    }
    kept.push('tab=2')
    // An already valid, single tab=2 needs no navigation or reordering.
    var tabs = parts.filter(function (part) {
      var key = part.split('=')[0]
      try { key = decodeURIComponent(key) } catch (error) {}
      return key === 'tab'
    })
    if (tabs.length === 1 && tabs[0] === 'tab=2') return hash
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
    var link = ancestor(event.target, 'A', 'href', null)
    if (!link) return
    var before = link.getAttribute('href')
    var after = channels(before)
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
    locked = null
  }
  function lockMenu() {
    var node = document.querySelector('button[aria-controls="library-view-menu"]')
    if (locked && locked.node !== node) unlock()
    if (!node) return
    if (!locked) locked = {node: node, disabled: node.getAttribute('aria-disabled'), tabindex: node.getAttribute('tabindex')}
    if (node.getAttribute('aria-disabled') !== 'true') node.setAttribute('aria-disabled', 'true')
    if (node.getAttribute('tabindex') !== '-1') node.setAttribute('tabindex', '-1')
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
  function groupClear() {
    var ui=groupUI
    groupUI=null
    if (!ui) return
    ui.serial++
    if (ui.panel && ui.panel.parentNode) ui.panel.parentNode.removeChild(ui.panel)
    if (ui.host) ui.host.removeAttribute('data-vivoapk-grouped')
    if (ui.toolbar) ui.toolbar.removeAttribute('data-vivoapk-group-toolbar')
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
      '.vivoapkGroupPanel button:focus{outline:2px solid #f8d85c;outline-offset:-2px}.vivoapkGroupPage{background:#174274;border:1px solid #ffffff38;color:white;padding:8px 12px;border-radius:4px;cursor:pointer}' +
      '@media(max-width:1000px){.vivoapkGroupCard{width:calc(25% - 8px)}}@media(max-width:680px){.vivoapkGroupCard{width:calc(50% - 4px);min-width:65px}.vivoapkGroupPanel{gap:7px!important;padding:4px!important}.vivoapkGroupNav{width:32%;min-width:108px}.vivoapkGroupCard img{height:80px}.vivoapkGroupNav button{padding:10px 5px;font-size:.85em}}'
    document.head.appendChild(style)
  }
  function currentGroup(ui) {
    return groupUI===ui && live.test(location.hash) && window.ApiClient===ui.api &&
      ui.api.getCurrentUserId()===ui.user && ui.api.serverId()===ui.server
  }
  function groupRequest(ui,args) {
    return ui.api.getJSON(ui.api.getUrl('LiveTv/Channels',args))
  }
  function groupFail(ui) {
    if (!currentGroup(ui)) return
    groupFailure={host:ui.host,user:ui.user,server:ui.server}
    groupClear()
  }
  function refreshCatalogue(ui) {
    if (!currentGroup(ui) || ui.refreshing || typeof ui.api.ajax!=='function') return
    ui.refreshing=true
    ui.refresh.disabled=true
    ui.refreshNote.textContent='A atualizar o catálogo…'
    function failed(error) {
      if (!currentGroup(ui)) return
      ui.refreshing=false
      ui.refresh.disabled=false
      var retry=Number(error && error.headers && error.headers.get('Retry-After'))
      ui.refreshNote.textContent=retry>0 ?
        'Tenta novamente em '+Math.ceil(retry/60)+' min.' :
        'Atualização não confirmada. Tenta novamente mais tarde.'
    }
    ui.api.ajax({type:'POST',url:ui.api.getUrl('Polyfin/LiveTv/Refresh'),dataType:'json'}).then(function(data) {
      if (!currentGroup(ui)) return
      if (!data || data.Updated!==true) return failed()
      // Reload the native group/count data after the original importer
      // published the replacement catalogue. Removed groups disappear.
      groupClear()
      groupFailure=null
      groupsFollow(true)
    },failed)
  }
  function groupPage(ui,group,start) {
    var serial=++ui.serial
    if (ui.status) ui.status.textContent='A carregar…'
    var args={StartIndex:start,Limit:100,Fields:'PrimaryImageAspectRatio',EnableImageTypes:'Primary',AddCurrentProgram:false}
    if (group.Id) args.VivoAPKGroup=group.Id
    if (group.Favorite) args.IsFavorite=true
    groupRequest(ui,args).then(function(page) {
      if (!currentGroup(ui) || serial!==ui.serial) return
      if (!page || !Array.isArray(page.Items) || typeof page.TotalRecordCount!=='number') return groupFail(ui)
      ui.group=group
      ui.start=start
      ui.total=page.TotalRecordCount
      if (!ui.panel) {
        groupStyle()
        ui.panel=node('div','vivoapkGroupPanel')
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
        if (typeof ui.api.ajax==='function') {
          ui.refresh=node('button','vivoapkGroupPage','Atualizar')
          ui.refresh.type='button'
          ui.refresh.setAttribute('aria-label','Atualizar catálogo')
          ui.refresh.addEventListener('click',function(){refreshCatalogue(ui)})
          controls.appendChild(ui.refresh)
        }
        bar.appendChild(controls)
        ui.refreshNote=node('span','',ui.afterRefresh?'Catálogo atualizado.':'')
        ui.refreshNote.setAttribute('aria-live','polite')
        bar.appendChild(ui.refreshNote)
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
      }
      ui.buttons.forEach(function(b){b.button.setAttribute('aria-pressed',b.group===group?'true':'false')})
      ui.status.textContent=group.Name+' · '+(ui.total?(start+1)+'–'+Math.min(start+page.Items.length,ui.total)+' de '+ui.total:'0')
      ui.prev.disabled=start===0
      ui.next.disabled=start+page.Items.length>=ui.total || page.Items.length===0
      while (ui.grid.firstChild) ui.grid.removeChild(ui.grid.firstChild)
      page.Items.forEach(function(item) {
        if (!item || item.Type!=='TvChannel' || !/^[a-f0-9]{32}$/i.test(item.Id)) return
        var button=node('button','vivoapkGroupCard card itemAction')
        button.type='button'
        button.setAttribute('data-action','play')
        button.setAttribute('data-id',item.Id)
        button.setAttribute('data-serverid',ui.server)
        button.setAttribute('data-type','TvChannel')
        button.setAttribute('data-mediatype','Video')
        button.setAttribute('data-isfolder','false')
        button.setAttribute('aria-label',item.Name || 'Canal')
        if (item.ImageTags && item.ImageTags.Primary) {
          var img=node('img')
          img.alt=''
          img.src=ui.api.getUrl('Items/'+item.Id+'/Images/Primary',{tag:item.ImageTags.Primary,maxWidth:300})
          img.setAttribute('loading','lazy')
          button.appendChild(img)
        }
        button.appendChild(node('span','',item.Name || 'Canal'))
        ui.grid.appendChild(button)
      })
      if (!page.Items.length) ui.grid.appendChild(node('p','','Nenhum canal nesta categoria.'))
    },function(){if(serial===ui.serial)groupFail(ui)})
  }
  function groupsFollow(afterRefresh) {
    if (typeof window==='undefined' || !window.ApiClient) {groupClear();return}
    var api=window.ApiClient
    if (typeof api.getJSON!=='function' || typeof api.getUrl!=='function' || typeof api.getCurrentUserId!=='function' || typeof api.serverId!=='function') return
    var user=api.getCurrentUserId(),server=api.serverId()
    var host=document.querySelector('#liveTvPage .itemsContainer')
    if (!host || !user || !server) {groupClear();return}
    if (groupUI && groupUI.host===host && currentGroup(groupUI) && (!groupUI.panel || groupUI.panel.parentNode===host)) return
    groupClear()
    if (groupFailure && groupFailure.host===host && groupFailure.user===user && groupFailure.server===server) return
    var ui={host:host,api:api,user:user,server:server,serial:0,afterRefresh:afterRefresh===true}
    groupUI=ui
    groupRequest(ui,{VivoAPKGroups:true,AddCurrentProgram:false}).then(function(data){
      if (!currentGroup(ui)) return
      if (!data || !Array.isArray(data.Groups) || typeof data.TotalRecordCount!=='number') return groupFail(ui)
      var groups=data.Groups.filter(function(g){return g && typeof g.Id==='string' && g.Id && typeof g.Name==='string' && typeof g.Count==='number' && g.Count>0})
      ui.groups=[{Name:'Todos',Count:data.TotalRecordCount},{Name:'Favoritos',Favorite:true}].concat(groups)
      groupPage(ui,ui.afterRefresh || !groups.length ? ui.groups[0] : groups[0],0)
    },function(){groupFail(ui)})
  }

  function follow() {
    var current = location.hash
    if (!live.test(current)) {
      pending = null
      groupFailure = null
      groupClear()
      document.documentElement.removeAttribute(marker)
      unlock()
      return
    }
    document.documentElement.setAttribute(marker, 'channels')
    style()
    var next = channels(current)
    if (next !== current) {
      if (pending !== current) {
        pending = current
        // Replace the invalid entry, not the browser's preceding home page.
        // A real fragment navigation also informs Jellyfin's hash router.
        location.replace(next)
      }
    } else {
      pending = null
    }
    lockMenu()
    if (next === current) groupsFollow()
  }
  function preventMenu(event) {
    if (!live.test(location.hash)) return
    if (!ancestor(event.target, 'BUTTON', 'aria-controls', menu)) return
    if (event.type === 'keydown' && event.keyCode !== 13 && event.keyCode !== 32 && event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    event.stopPropagation()
  }
  // Same link-opening convention as Polyfin's 05-chosen-screen. Use the
  // existing shared page-change event for React navigation, not a second
  // observer, a second router, global history wrappers or local storage.
  addEventListener('mousedown', rewrite, true)
  addEventListener('touchstart', rewrite, true)
  addEventListener('click', rewrite, true)
  addEventListener('click', preventMenu, true)
  addEventListener('keydown', preventMenu, true)
  addEventListener('hashchange', follow)
  addEventListener('popstate', follow)
  document.addEventListener('polyfinpagechange', follow)
  document.addEventListener('DOMContentLoaded', follow)
  follow()
})()
