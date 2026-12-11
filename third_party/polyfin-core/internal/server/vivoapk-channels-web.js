// VivoAPK commercial presentation, loaded by Polyfin's existing Web extension
// point. Jellyfin Web 12.4: appRouter.getRouteUrl, useCurrentTab,
// constants/libraryRoutes (native Channels tab 2), LibraryViewMenu.
// No credentials, storage, network calls, player or media changes.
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
  function follow() {
    var current = location.hash
    if (!live.test(current)) {
      pending = null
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
