// Test-only instrumentation in the disposable WebView. The report
// contains just a geometry class. No identifiers, DOM text or URLs.
(function () {
  if (location.hostname !== '127.0.0.1') return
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
    last = now
    previous = state
    fetch('/__test_layout/' + state, {
      method: 'POST', credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error'
    }).catch(function () {})
  }
  requestAnimationFrame(measure)
})()
