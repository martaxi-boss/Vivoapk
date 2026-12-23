// VivoAPK commercial presentation, loaded by Polyfin's existing Web extension
// point. Jellyfin Web 12.4: appRouter.getRouteUrl, useCurrentTab,
// constants/libraryRoutes (native Channels tab 2), LibraryViewMenu.
// No credentials or storage. Shared presentation for the three library
// panels, using the native Channels, Genres, Items and user-state APIs.
// Jellyfin's original item shortcuts own details, playback and resume.
;(function () {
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
  function groupClear() {
    var ui=groupUI
    groupUI=null
    if (!ui) return
    ui.serial++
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
      document.querySelector(ui.route.host)===ui.host
  }
  function groupRequest(ui,args,path) {
    return ui.api.getJSON(ui.api.getUrl(path || 'LiveTv/Channels',args))
  }
  function groupFail(ui) {
    if (!currentGroup(ui)) return
    groupFailure={host:ui.host,user:ui.user,server:ui.server,hash:ui.hash}
    groupClear()
  }
  // One authenticated refresh action for the whole catalogue, placed
  // after the native library entries in Jellyfin's modern or legacy drawer.
  // Its state follows the signed-in device, not the current library page.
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
    // MainDrawerContent's native library List; legacy layouts use their
    // existing libraryMenuOptions. Never insert into the content toolbar.
    var host=document.querySelector('ul[aria-labelledby="libraries-subheader"]') ||
      document.querySelector('.mainDrawer .libraryMenuOptions')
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
      ui.group=group
      ui.start=start
      ui.total=page.TotalRecordCount
      if (!ui.panel) {
        groupStyle()
        ui.panel=node('div','vivoapkGroupPanel')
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
        } else if (!isLive) button.appendChild(node('div','vivoapkPosterPlaceholder'))
        button.appendChild(node('span','',label))
        ui.grid.appendChild(button)
      })
      if (!ui.grid.firstChild) ui.grid.appendChild(node('p','',isLive?'Nenhum canal nesta categoria.':'Nenhum título nesta categoria.'))
    },function(){if(serial===ui.serial)groupFail(ui)})
  }
  function groupsFollow(afterRefresh) {
    if (typeof window==='undefined' || !window.ApiClient) {groupClear();return}
    var api=window.ApiClient,r=route(location.hash)
    if (!r || r.valid===false || typeof api.getJSON!=='function' || typeof api.getUrl!=='function' ||
        typeof api.getCurrentUserId!=='function' || typeof api.serverId!=='function') {groupClear();return}
    var user=api.getCurrentUserId(),server=api.serverId()
    var host=document.querySelector(r.host)
    if (!host || !user || !server) {groupClear();return}
    if (groupUI && groupUI.host===host && currentGroup(groupUI) && (!groupUI.panel || groupUI.panel.parentNode===host)) {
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
    if(typeof window==='undefined' || typeof window.MutationObserver!=='function' || !document.head) return
    if(!document.getElementById('vivoapkHomeTilesStyle')) {
      var css=node('style')
      css.id='vivoapkHomeTilesStyle'
      css.textContent='#indexPage #homeTab .homeSectionsContainer .card[data-vivoapk-brand-loaded="1"] > .cardBox > .cardFooter{display:none!important}'
      document.head.appendChild(css)
    }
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
    if(root) markHomeTiles(root)
  }


  // Jellyfin Web 12.4 renders the OSD subtitles as an actionSheet with
  // the source's native Stream.Index in data-id. Only decorate duplicate
  // button text here: PlaybackManager still uses the original DisplayTitle
  // to choose equivalent tracks across episodes, and the same index to play.
  var subtitleSheetWatch=null
  function stopSubtitleSheetWatch(watch) {
    if (!watch || subtitleSheetWatch!==watch) return
    subtitleSheetWatch=null
    watch.observer.disconnect()
    clearTimeout(watch.timer)
  }
  function subtitleLabelKey(text) { return text.trim().toLowerCase() }
  function labelSubtitleSheet(sheet) {
    if (!sheet) return false
    var rows=sheet.querySelectorAll('button.actionSheetMenuItem[data-id]')
    var off=false, ids=Object.create(null), names=Object.create(null), tracks=[]
    for (var i=0;i<rows.length;i++) {
      var id=rows[i].getAttribute('data-id')
      if (id==='-1') {off=true;continue}
      if (id==='secondarysubtitle') continue
      if (!/^(0|[1-9][0-9]*)$/.test(id || '') || ids[id]) return false
      var label=rows[i].querySelector('.actionSheetItemText')
      if (!label || !subtitleLabelKey(label.textContent)) return false
      ids[id]=true
      var key=subtitleLabelKey(label.textContent)
      names[key]=(names[key] || 0)+1
      tracks.push({label:label,key:key,id:id})
    }
    if (!off || !tracks.length) return false
    tracks.forEach(function(track) {
      if (names[track.key]<=1) return
      var text=track.label.textContent
      do {text+=' (#'+track.id+')'} while (names[subtitleLabelKey(text)])
      names[subtitleLabelKey(text)]=1
      track.label.textContent=text
    })
    return true
  }
  function watchSubtitleSheet(event) {
    if (typeof window==='undefined' || typeof window.MutationObserver!=='function' || !document.body) return
    var button=event.target
    while (button && button!==document && (!button.classList || !button.classList.contains('btnSubtitles'))) button=button.parentNode
    if (!button || button.tagName!=='BUTTON' || !button.closest) return
    var view=button.closest('#videoOsdPage')
    if (!view) return
    stopSubtitleSheetWatch(subtitleSheetWatch)
    var watch={}
    watch.observer=new window.MutationObserver(function(records) {
      if (view.isConnected===false || view.classList && view.classList.contains('hide')) return stopSubtitleSheetWatch(watch)
      for (var r=0;r<records.length;r++) {
        var added=records[r].addedNodes
        for (var i=0;i<added.length;i++) {
          var el=added[i]
          if (!el.classList) continue
          var sheet=el.classList.contains('actionSheet') ? el : el.classList.contains('dialogContainer') && el.querySelector('.actionSheet')
          if (labelSubtitleSheet(sheet)) return stopSubtitleSheetWatch(watch)
        }
      }
    })
    subtitleSheetWatch=watch
    watch.observer.observe(document.body,{childList:true,subtree:true})
    watch.timer=setTimeout(function(){stopSubtitleSheetWatch(watch)},5000)
  }

  function follow() {
    observeHome()
    refreshFollow()
    var current=location.hash,r=route(current)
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
    if (!live.test(location.hash) && !(groupUI && groupUI.panel && currentGroup(groupUI) && groupUI.route.kind!=='live')) return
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
  document.addEventListener('click', watchSubtitleSheet, true)
  addEventListener('keydown', preventMenu, true)
  addEventListener('hashchange', follow)
  addEventListener('popstate', follow)
  document.addEventListener('polyfinpagechange', follow)
  document.addEventListener('DOMContentLoaded', follow)
  follow()
})()
