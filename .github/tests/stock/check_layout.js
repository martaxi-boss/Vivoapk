// Test-only instrumentation in the disposable WebView. The report
// posts a geometry class and logs fixed event names locally. No identifiers,
// DOM text or URLs.
(function () {
  if (location.hostname !== '127.0.0.1') return
  function signal(label) { console.info('LAYOUT_PROBE '+label+' '+Date.now()) }
  signal('boot')
  addEventListener('popstate',function(){ signal('pop') })
  addEventListener('hashchange',function(){ signal('hash') })
  addEventListener('pagehide',function(e){ signal(e.target===window?'page-out':'sub-out') })
  addEventListener('pageshow',function(){ signal('page-in') })
  document.addEventListener('visibilitychange',function(){ signal(document.hidden?'hide':'show') })
  document.addEventListener('fullscreenchange',function(){ signal(document.fullscreenElement?'full':'exit') })
  if(screen.orientation && screen.orientation.addEventListener)
    screen.orientation.addEventListener('change',function(){
      signal(/^portrait/.test(screen.orientation.type)?'portrait':'landscape')
    })
  // This event distinguishes decoded Web playback from a native view.
  function playing(e) {
    var v=e.target
    if (v.tagName!=='VIDEO' || v.paused || !(v.currentTime>0.6) ||
        v.readyState<2 || !(v.videoWidth>v.videoHeight && v.videoHeight>0)) return
    var b=v.getBoundingClientRect()
    if (b.width<=b.height || b.height<=0 || b.left< -2 || b.top< -2 ||
        b.right>innerWidth+2 || b.bottom>innerHeight+2) return
    signal('web-video')
    document.removeEventListener('timeupdate',playing,true)
  }
  document.addEventListener('timeupdate',playing,true)
  var previous = '', last = -Infinity
  function measure(now) {
    requestAnimationFrame(measure)
    if (document.hidden || !document.body || !innerWidth || !innerHeight) return
    var w = innerWidth, h = innerHeight
    var box = document.body.getBoundingClientRect()
    var fits = Math.abs(box.left) <= 2 && Math.abs(box.top) <= 2 &&
      Math.abs(box.right - w) <= 2 && Math.abs(box.bottom - h) <= 2
    var wide = document.body.clientWidth >= document.body.clientHeight &&
      Math.abs(document.body.clientWidth - Math.max(w, h)) <= 2 &&
      Math.abs(document.body.clientHeight - Math.min(w, h)) <= 2
    var state = !wide ? 'narrow' : !fits ? 'clipped' : h > w ? 'turned' : 'wide'
    if (state === previous && now - last < 240) return
    if(state !== previous) signal(state)
    last = now
    previous = state
    fetch('/__test_layout/' + state, {
      method: 'POST', credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error'
    }).catch(function () {})
  }
  requestAnimationFrame(measure)
})()
