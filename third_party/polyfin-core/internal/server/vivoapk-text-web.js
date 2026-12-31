// Jellyfin Web 12.4 fetchSubtitles reads Stream.js once. For a sparse
// remux, keep that player's native track (or its custom TrackEvents array)
// up to date from the same authorized URL, in the original media clock.
;(function () {
  'use strict'
  if (typeof window.fetch !== 'function' || location.protocol !== 'https:' ||
      typeof WeakMap !== 'function' || !window.URL || !window.HTMLVideoElement) return

  const original = window.fetch.bind(window)
  const owners = new WeakMap()

  function address(input) {
    if (typeof input !== 'string' || input.indexOf('/Subtitles/') < 0) return
    try {
      const url = new URL(input, location.href)
      if (url.origin === location.origin && !url.username && !url.password &&
          /\/Videos\/[a-f0-9-]+\/[a-f0-9-]+\/Subtitles\/\d+\/0\/Stream\.js$/i.test(url.pathname)) return url
    } catch (_) {}
  }

  function clock(video) {
    return Math.max(0, Math.floor(video.currentTime * 1000) || 0)
  }

  function eventKey(e) {
    return e.StartPositionTicks + '/' + e.EndPositionTicks + '/' + e.Text
  }

  // Jellyfin clears and disables a reused track just before fetching it.
  function pendingTrack(video) {
    return Array.from(video.textTracks || []).find(t => t.label === 'manualTrack' && t.mode !== 'showing')
  }

  function follow(video, track, events, read, owner, initial, ready) {
    const custom = track ? null : video.parentNode && video.parentNode.querySelector('.videoSubtitlesInner')
    const key = track || video
    const Cue = window.VTTCue || window.TextTrackCue
    const current = () => owners.get(key) === owner && video.isConnected &&
      (track ? track.mode === 'showing' && Cue : custom && custom.isConnected)
    if (!current()) return
    let last = initial
    let next = Date.now() + (ready ? 8000 : 650)
    let busy = false
    const known = new Map()
    const first = track && track.cues ? Array.from(track.cues) : []
    events.forEach((e, i) => known.set(eventKey(e), first[i] || null))

    function stop() {
      if (owners.get(key) === owner) owners.delete(key)
      video.removeEventListener('timeupdate', tick)
      video.removeEventListener('seeked', tick)
      video.removeEventListener('emptied', stop)
      video.removeEventListener('ended', stop)
      if (video.textTracks) video.textTracks.removeEventListener('change', check)
      known.clear()
    }

    function check() { if (!current()) stop() }

    function merge(list, at) {
      if (!track) {
        events.splice(0, events.length, ...list)
        return
      }
      for (const [id, cue] of known) {
        if (cue && (cue.endTime < at / 1000 - 20 || cue.startTime > at / 1000 + 90)) {
          try { track.removeCue(cue) } catch (_) {}
          known.delete(id)
        }
      }
      for (const e of list) {
        const id = eventKey(e)
        if (known.has(id) || !(e.EndPositionTicks > e.StartPositionTicks)) continue
        const text = e.Text.replace(/\\N/gi, '\n').replace(/\r/g, '').replace(/{\\.*?}/g, '')
          .split('\n').map(line => '\u200e' + line).join('\n')
        const cue = new Cue(e.StartPositionTicks / 1e7, e.EndPositionTicks / 1e7, text)
        if (first[0] && typeof first[0].line === 'number') cue.line = first[0].line
        track.addCue(cue)
        known.set(id, cue)
      }
    }

    async function tick(e) {
      if (!current()) return stop()
      const at = clock(video)
      const seek = e.type === 'seeked' || at < last - 1000 || at > last + 13000
      if (busy || (!seek && Date.now() < next)) return
      busy = true
      last = at
      try {
        const res = await read(at)
        if (res.status === 401 || res.status === 403 || res.status === 404) return stop()
        if (!res.ok) throw new Error('caption window unavailable')
        const data = await res.json()
        if (!current()) return stop()
        if (Math.abs(clock(video) - at) > 12000) { next = 0; return }
        merge(data.TrackEvents, at)
        next = Date.now() + (res.headers.get('X-Vivo-Ready') === 'true' ? 8000 : 850)
      } catch (_) { next = Date.now() + 2500 } finally { busy = false }
    }

    video.addEventListener('timeupdate', tick)
    video.addEventListener('seeked', tick)
    video.addEventListener('emptied', stop)
    video.addEventListener('ended', stop)
    if (video.textTracks) video.textTracks.addEventListener('change', check)
    check()
  }

  window.fetch = function (input, init) {
    const url = address(input)
    if (!url || init) return original(input, init)
    const video = document.querySelector('video.htmlvideoplayer')
    if (!video) return original(input)
    const track = pendingTrack(video)
    const key = track || video
    const owner = {}
    owners.set(key, owner)
    if (url.searchParams.get('vivoWindow') !== '1') return original(input)
    const read = at => {
      url.searchParams.set('vivoAt', String(at))
      return original(url.href, { cache: 'no-store', mode: 'same-origin', redirect: 'error' })
    }
    const at = clock(video)
    return read(at).then(res => {
      if (!res.ok) return res
      const parse = res.json.bind(res)
      res.json = async () => {
        const data = await parse()
        if (owners.get(key) !== owner) throw new Error('subtitle selection changed')
        // Let the official player insert its first batch, with its styles.
        setTimeout(() => follow(video, track, data.TrackEvents, read, owner, at,
          res.headers.get('X-Vivo-Ready') === 'true'), 0)
        return data
      }
      return res
    })
  }
  // No identity, playback grant, language or media URL is persisted.
  document.cookie = '__Host-VivoText=1; Path=/; SameSite=Strict; Secure'
})()
