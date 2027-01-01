// Runs only in the Web player's separate emulator profile. Use the
// stock details-page selection and listen to the decoded fixture audio.
// Do not insert text tracks or cues, modify URLs or change orientation.
(function () {
  if (location.hostname !== '127.0.0.1' || location.port !== '28096') return
  function report(label) {
    console.info('LAYOUT_PROBE ' + label + ' ' + Date.now())
  }
  var pt = 'FIXTURE_PT_INDEX'
  var language = pt === '21' ? /portugu[eê]s/i : /portugu[eê]s.*subrip/i
  var choose = setInterval(function () {
    var selectors = document.querySelectorAll('.selectSubtitles')
    for (var i = 0; i < selectors.length; i++) {
      var select = selectors[i]
      if (!select.getClientRects().length || !select.options) continue
      var option = select.querySelector('option[value="' + pt + '"]')
      if (!option || !language.test(option.textContent)) continue
      // The Web client uses the source index. Only the native Android
      // profile moves the trailing MPNG ahead of the subtitle groups.
      select.value = option.value
      select.dispatchEvent(new Event('change', { bubbles: true }))
      clearInterval(choose)
      setTimeout(function () {
        if (select.isConnected && select.value === pt) report('web-pt')
      }, 450)
      break
    }
  }, 200)
  if (location.protocol === 'https:') {
    // Report only a transition in this disposable emulator. This observes
    // the sensor independently and must never request fullscreen.
    var across = false, previous = ''
    // Record calls made by the unmodified hosted page. Forward the same
    // arguments synchronously and never request an orientation in this probe.
    document.addEventListener('timeupdate', function watch(e) {
      var shell = window.NativeShell
      if (e.target.tagName !== 'VIDEO' || !shell || typeof shell.enableFullscreen !== 'function') return
      document.removeEventListener('timeupdate', watch, true)
      var original = shell.enableFullscreen
      shell.enableFullscreen = function () {
        var result = original.apply(this, arguments)
        report('web-request')
        return result
      }
    }, true)
    window.addEventListener('devicemotion', function (e) {
      var g = e.accelerationIncludingGravity
      if (!g) return
      var sector = Math.abs(g.y) < Math.abs(g.x) * .4 ? 'side' :
        Math.abs(g.y) > Math.abs(g.x) * 2 ? 'up' : 'inclined'
      if (sector === 'inclined' && previous !== sector) report('web-inclined')
      previous = sector
      if (!across && Math.abs(g.x) > 8 && Math.abs(g.y) < 2) {
        across = true
        report('web-side')
      } else if (across && Math.abs(g.y) > 8 && Math.abs(g.x) < 2) {
        across = false
        report('web-upright')
      }
    })
    var lastSecond = -1
    document.addEventListener('timeupdate', function (e) {
      var v = e.target
      if (v.tagName !== 'VIDEO' || v.paused || !v.videoWidth) return
      var second = Math.floor(v.currentTime)
      if (second === lastSecond) return
      lastSecond = second
      var visible = Array.from(document.querySelectorAll('.videoSubtitlesInner')).some(function (n) {
        return n.getClientRects().length && /PORTUGUES/.test(n.textContent)
      })
      var active = Array.from(v.textTracks || []).some(function (track) {
        return track.mode === 'showing' && Array.from(track.activeCues || []).some(function (cue) {
          return /PORTUGUES/.test(cue.text)
        })
      })
      if (visible) report('web-dom-pt')
      if (active) report('web-cue-pt')
    }, true)
  }
  function listen(event) {
    var video = event.target
    if (video.tagName !== 'VIDEO' || video.paused || video.currentTime < 0.6 ||
        video.muted || video.volume <= 0 || !video.videoWidth) return
    document.removeEventListener('timeupdate', listen, true)
    var context = new AudioContext()
    var input = context.createMediaElementSource(video)
    var analyser = context.createAnalyser()
    analyser.fftSize = 4096
    input.connect(analyser)
    analyser.connect(context.destination)
    var data = new Float32Array(analyser.frequencyBinCount)
    var hits = 0, last = 0, tries = 0
    context.resume()
    var timer = setInterval(function () {
      analyser.getFloatFrequencyData(data)
      var peak = Math.max.apply(null, data)
      var hz = data.indexOf(peak) * context.sampleRate / analyser.fftSize
      hits = !video.paused && !video.muted && video.volume > 0 &&
        video.currentTime > last && peak > -65 && Math.abs(hz - 440) < 20 ? hits + 1 : 0
      last = video.currentTime
      if (hits >= 3) report('web-tone')
      if (hits >= 3 || ++tries >= 100 || !video.isConnected) clearInterval(timer)
    }, 175)
  }
  document.addEventListener('timeupdate', listen, true)
})()
