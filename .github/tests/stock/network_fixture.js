// Test-only device settings. This script is never served by the application.
(function () {
  if (location.hostname !== '127.0.0.1' || location.port !== '28096') return
  const mode = 'MODE_TAG'
  if (mode === 'auto' && navigator.connection) {
    Object.defineProperty(navigator.connection, 'downlinkMax', {configurable: true, value: 2})
  }
  for (const local of [false, true]) {
    localStorage.setItem('enableautobitratebitrate-Video-' + local, String(mode === 'auto'))
    if (mode !== 'auto') localStorage.setItem('maxbitrate-Video-' + local, mode === '4m' ? '4000000' : '175000')
  }
})()
