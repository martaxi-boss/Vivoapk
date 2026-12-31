'use strict'
// A local Web test client for the exact shipped extension, with actual A/V.
async function test() {
  const wait = ms => new Promise(resolve => setTimeout(resolve, ms))
  const check = (v, name) => { if (!v) throw new Error(name) }
  const until = async (test, label, timeout=10000) => {
    const end = performance.now() + timeout
    while (!test()) {
      if (performance.now() > end) throw new Error('timeout '+label)
      await wait(50)
    }
  }
  const ac = new AudioContext()
  await ac.resume()
  let video, meter, track, node
  function newPlayer() {
    video = document.createElement('video')
    video.className = 'htmlvideoplayer'
    document.body.append(video)
    meter = ac.createAnalyser()
    meter.fftSize = 4096
    meter.smoothingTimeConstant = 0
    node = ac.createMediaElementSource(video)
    node.connect(meter)
    meter.connect(ac.destination)
  }
  const close = () => {
    video.pause()
    video.removeAttribute('src')
    video.load()
    node.disconnect()
    meter.disconnect()
    video.remove()
    check(!document.querySelector('video') && video.paused,'stop')
  }
  const resume = async () => {
    await video.play()
    await until(()=>!video.paused && video.readyState>=2 && video.videoWidth===320,'320x180 video')
  }
  const seek = async t => {
    video.currentTime = t
    await until(()=>!video.seeking && Math.abs(video.currentTime-t)<1,'seek to '+t)
  }
  const freq = () => {
    const bins = new Float32Array(meter.frequencyBinCount)
    meter.getFloatFrequencyData(bins)
    let top = 0
    for (let i=1;i<bins.length;i++) if (bins[i]>bins[top]) top=i
    return bins[top]>-48 ? Math.round(top*ac.sampleRate/meter.fftSize) : 0
  }
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 16
  const pixels=canvas.getContext('2d',{willReadFrequently:true})
  const samples = []
  async function signal(label,hz,duration) {
    await until(()=> Math.abs(freq()-hz)<22,label+' audible signal '+hz+' measured '+freq())
    const t0 = video.currentTime
    const frames = video.getVideoPlaybackQuality().totalVideoFrames
    let matches=0, measured=0, light=0, dark=0, aligned=0, edges=0
    const start=performance.now()
    while (video.currentTime < t0+duration) {
      check(performance.now()-start < duration*1000+6500, label+' stalled at '+video.currentTime)
      check(!video.error && !video.paused && !video.ended,label+' stopped')
      await wait(90)
      if (Math.abs(freq()-hz)<22) matches++
      measured++
      pixels.drawImage(video,0,0,16,16,0,0,16,16)
      const white=pixels.getImageData(4,4,1,1).data[0]>128
      if (white) light++
      else dark++
      const part=video.currentTime%1
      if (part>0.2 && part<0.8) {
        edges++
        if (white===(video.currentTime%2<1)) aligned++
      }
    }
    const decoded = video.getVideoPlaybackQuality().totalVideoFrames - frames
    check(decoded>duration*10 && light && dark, label+' frame count='+decoded+' light/dark='+light+'/'+dark)
    check(edges>0 && aligned/edges>0.9,label+' video clock mismatch '+aligned+'/'+edges)
    check(matches/measured>=0.95,label+' signal '+matches+'/'+measured)
    samples.push([label,decoded,hz,matches,measured])
  }
  function disable() {
    track.mode='disabled'
    while (track.cues && track.cues.length) track.removeCue(track.cues[0])
  }
  async function select(kind,index) {
    track.mode='hidden'
    while (track.cues.length) track.removeCue(track.cues[0])
    const url='/Videos/'+(kind==='movie'?'aa':'cc')+'/bb/Subtitles/'+index+'/0/Stream.js?vivoWindow=1'
    const result = await (await fetch(url)).json()
    for (const e of result.TrackEvents) track.addCue(new VTTCue(e.StartPositionTicks/1e7,e.EndPositionTicks/1e7,e.Text))
    track.mode='showing'
    await wait(80)
  }
  async function cue(prefix) {
    await until(()=>track.mode==='showing' && track.activeCues?.length===1 &&
       track.activeCues[0].text.includes(prefix) &&
       track.activeCues[0].startTime<=video.currentTime && video.currentTime<track.activeCues[0].endTime,
       'expected active cue '+prefix,2600)
  }
  for (const kind of ['movie','episode']) {
    newPlayer()
    track = video.addTextTrack('subtitles','manualTrack','und')
    video.src='/'+kind+'0.mp4'
    await resume()
    await select(kind,0)
    await cue(kind+'-A-')
    await signal(kind+'-first',440,3)
    video.pause()
    const pausedAt=video.currentTime
    await wait(500)
    check(video.paused && Math.abs(video.currentTime-pausedAt)<0.08,'pause drift')
    await resume()
    await seek(18.25)
    await cue(kind+'-A-18')
    disable()
    await wait(250)
    check(track.mode==='disabled' && !track.activeCues?.length,'captions off')
    video.pause()
    // Switch the audio by selecting a second, losslessly remuxed rendition.
    video.src='/'+kind+'1.mp4'
    await resume()
    await seek(18.2)
    await select(kind,1)
    await cue(kind+'-B-18')
    await signal(kind+'-second',880,3)
    await seek(4.35)
    await cue(kind+'-B-04')
    disable()
    await wait(250)
    await select(kind,0)
    await cue(kind+'-A-')
    await signal(kind+'-continued',880,12)
    await cue(kind+'-A-')
    disable()
    close()
  }
  newPlayer()
  const mse = new MediaSource()
  const url=URL.createObjectURL(mse)
  video.src=url
  await until(()=>mse.readyState==='open','MSE open')
  const sb=mse.addSourceBuffer('video/mp4; codecs="avc1.64000c,mp4a.40.2"')
  async function append(file) {
    const data=await (await fetch('/'+file)).arrayBuffer()
    sb.appendBuffer(data)
    await until(()=>!sb.updating,'MSE append')
  }
  await append('init.mp4')
  await append('segment0.m4s')
  await append('segment1.m4s')
  await resume()
  const feed = async () => {
    for(let i=2;i<=6;i++) {
      await wait(1550)
      await append('segment'+i+'.m4s')
    }
  }
  await Promise.all([feed(),signal('paced-fragments',440,9)])
  check(video.buffered.end(0)>12 && !video.ended,'fragment feed')
  close()
  URL.revokeObjectURL(url)
  await ac.close()
  return samples
}
test().then(samples=>fetch('/success',{method:'POST',body:JSON.stringify(samples)}))
      .catch(e=>fetch('/failure',{method:'POST',body:String(e.message).slice(0,200)}))
