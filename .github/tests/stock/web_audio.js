// Runs only in the Web player's separate emulator profile. Use the
// stock details-page selection and listen to the decoded fixture audio.
// Do not insert text tracks or cues, modify URLs or change orientation.
(function () {
  if (location.hostname !== '127.0.0.1' || location.port !== '28096') return
  function report(label) {
    console.info('LAYOUT_PROBE ' + label + ' ' + Date.now())
  }
  // The pending 32-track test uses a separate HTTPS listener.
  var pt = location.protocol === 'https:' ? '25' : '22'
  var choose = setInterval(function () {
    var selectors = document.querySelectorAll('.selectSubtitles')
    for (var i = 0; i < selectors.length; i++) {
      var select = selectors[i]
      if (!select.getClientRects().length || !select.options) continue
      var option = select.querySelector('option[value="' + pt + '"]')
      if (!option || !/portugu[eê]s.*subrip/i.test(option.textContent)) continue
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
