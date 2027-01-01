// Jellyfin Web 12.4 fetchSubtitles reads Stream.js once. For a sparse
// remux, keep that player's native track (or its custom TrackEvents array)
// up to date from the same authorized URL, in the original media clock.
;(function () {
  'use strict'
  const packaged = !!document.currentScript && document.currentScript.id === 'vivoapkLocalText'
  if (typeof window.fetch !== 'function' || (!packaged && location.protocol !== 'https:') ||
      typeof WeakMap !== 'function' || !window.URL || !window.HTMLVideoElement) return

  const original = window.fetch.bind(window)
  const owners = new WeakMap()
  const labels = new WeakMap()

  // webOS embeds /web/ in a TV frame. A packaged Tizen client loads
  // its own page, so its origin and the API origin are different. Scope
  // the latter to the connected commercial service only.
  function trusted(url) {
    if (url.protocol !== 'https:' || url.username || url.password) return false
    if (!packaged) return url.origin === location.origin
    if (url.origin !== 'https://serveriptv.duckdns.org' &&
        !(url.hostname === '127.0.0.1' && url.origin === location.origin)) return false
    const api = window.ApiClient
    return !!api && typeof api.getUrl === 'function' &&
      new URL(api.getUrl('System/Info/Public')).origin === url.origin
  }

  // Jellyfin 12.4 posts PlaybackInfo through its SDK (XHR or fetch).
  // Advertise the window consumer on that request, never relying on a
  // cross-site cookie. Do not copy or change the profile, token or body.
  function playbackAddress(method, input) {
    if (typeof method !== 'string' || method.toUpperCase() !== 'POST' || typeof input !== 'string' || !/\/PlaybackInfo(?:\?|$)/i.test(input)) return
    try {
      if (!document.documentElement.classList.contains('layout-tv')) return
      const url = new URL(input, location.href)
      if (!/^\/Items\/[a-f0-9-]{32,36}\/PlaybackInfo$/i.test(url.pathname) ||
          !trusted(url) || url.searchParams.has('vivoText')) return
      url.searchParams.set('vivoText', 'tv1')
      return url.href
    } catch (_) {}
  }

  if (window.XMLHttpRequest) {
    const open = window.XMLHttpRequest.prototype.open
    window.XMLHttpRequest.prototype.open = function (method, input) {
      const marked = playbackAddress(method, input)
      if (marked) arguments[1] = marked
      return open.apply(this, arguments)
    }
  }

  function address(input) {
    if (typeof input !== 'string' || input.indexOf('/Subtitles/') < 0) return
    try {
      const url = new URL(input, location.href)
      if (trusted(url) &&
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

  function follow(video, track, events, read, owner, initial, ready, lang) {
    const custom = track ? null : video.parentNode && video.parentNode.querySelector('.videoSubtitlesInner')
    const key = track || video
    const Cue = window.VTTCue || window.TextTrackCue
    const current = () => owners.get(key) === owner && video.isConnected &&
      (track ? track.mode === 'showing' && Cue : custom && custom.isConnected)
    if (!current()) return
    let last = initial
    let next = Date.now() + (ready ? 8000 : 650)
    let busy = false
    let confirmTVSeek = false
    const known = new Map()
    const first = track && track.cues ? Array.from(track.cues) : []
    events.forEach((e, i) => known.set(eventKey(e), first[i] || null))

    // Label only the current, loaded track. Audio badges are independent.
    // The title can be rebuilt whenever the user opens the controls.
    let title
    let received = events.length > 0
    function label() {
      if (!received || !lang || !/^[a-z]{2,3}(-[a-z]{2})?$/i.test(lang) ||
          !document.documentElement.classList.contains('layout-tv')) return
      const node = document.querySelector('#videoOsdPage .osdTitle')
      if (!node || node === title) return
      title = node
      labels.set(node, owner)
      node.setAttribute('data-vivo-caption', lang.toUpperCase())
    }
    label()

    function stop() {
      if (title && labels.get(title) === owner) {
        title.removeAttribute('data-vivo-caption')
        labels.delete(title)
      }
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
      label()
      if (!read) return
      const at = clock(video)
      const seek = e.type === 'seeked' || at < last - 1000 || at > last + 13000
      if (busy || (!seek && Date.now() < next)) return
      if (seek) confirmTVSeek = document.documentElement.classList.contains('layout-tv')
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
        if (data.TrackEvents.length) { received = true; label() }
        // Coverage can arrive before the selected track's first cue after
        // seeking. Confirm an empty, ready TV window once, via the same
        // text-only URL. Keep the normal interval for genuine silence.
        const covered = res.headers.get('X-Vivo-Ready') === 'true'
        const confirm = confirmTVSeek && covered && !data.TrackEvents.length
        if (covered || data.TrackEvents.length) confirmTVSeek = false
        next = Date.now() + (covered && !confirm ? 8000 : 850)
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
    const marked = playbackAddress(init && init.method, input)
    if (marked) return original(marked, init)
    const url = address(input)
    if (!url || init) return original(input, init)
    const video = document.querySelector('video.htmlvideoplayer')
    if (!video) return original(input)
    const track = pendingTrack(video)
    const key = track || video
    const owner = {}
    owners.set(key, owner)
    const windowed = url.searchParams.get('vivoWindow') === '1'
    const lang = url.searchParams.get('vivoLang')
    if (!windowed && !lang) return original(input)
    const read = at => {
      url.searchParams.set('vivoAt', String(at))
      return original(url.href, { cache: 'no-store', mode: packaged ? 'cors' : 'same-origin',
        credentials: packaged ? 'omit' : 'same-origin', redirect: 'error' })
    }
    const at = clock(video)
    return (windowed ? read(at) : original(input)).then(res => {
      if (!res.ok) return res
      const parse = res.json.bind(res)
      res.json = async () => {
        const data = await parse()
        if (owners.get(key) !== owner) throw new Error('subtitle selection changed')
        // Let the official player insert its first batch, with its styles.
        setTimeout(() => follow(video, track, data.TrackEvents, windowed ? read : null, owner, at,
          res.headers.get('X-Vivo-Ready') === 'true', lang), 0)
        return data
      }
      return res
    })
  }
  // No identity, playback grant, language or media URL is persisted.
  if (!packaged) document.cookie = '__Host-VivoText=1; Path=/; SameSite=Strict; Secure'
})()
