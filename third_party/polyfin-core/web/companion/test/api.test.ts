// The API client against a stub transport that records what it is asked.

import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ApiError, PolyfinApi } from '../src/api.ts'
import type { Answer, Request } from '../src/gm.ts'

/** A transport answering from `routes`, by "METHOD /path", and keeping every request. */
function stub(routes: Record<string, (request: Request) => Answer>) {
  const seen: Request[] = []
  const transport = async (request: Request): Promise<Answer> => {
    seen.push(request)
    const path = decodeURIComponent(new URL(request.url).pathname).replace(/^\/polyfin/, '')
    const route = routes[`${request.method} ${path}`]
    return route ? route(request) : { status: 404, text: '{}' }
  }
  return { seen, transport }
}

const json = (body: unknown, status = 200): Answer => ({ status, text: JSON.stringify(body) })
const identity = { device: 'Chrome', deviceId: 'device1', version: '0.95.0' }

test('every call names the script, and the token once signed in', async () => {
  const { seen, transport } = stub({ 'GET /QuickConnect/Enabled': () => json(true) })
  assert.equal(
    await new PolyfinApi('http://polyfin.local/polyfin', identity, transport).quickConnectEnabled(),
    true,
  )
  assert.equal(seen[0]?.url, 'http://polyfin.local/polyfin/QuickConnect/Enabled')
  assert.equal(
    seen[0]?.headers.Authorization,
    'MediaBrowser Client="Polyfin%20Companion", Device="Chrome", DeviceId="device1", Version="0.95.0"',
  )
  await new PolyfinApi('http://polyfin.local', identity, transport, 'tok"en').quickConnectEnabled()
  assert.match(seen[1]?.headers.Authorization ?? '', /, Token="tok%22en"$/)
})

test('answers become error codes', async () => {
  const cases: [number, string][] = [
    [0, 'unreachable'],
    [400, 'badRequest'],
    [401, 'expired'],
    [403, 'refused'],
    [404, 'notFound'],
    [429, 'tooMany'],
    [500, 'server'],
  ]
  for (const [status, code] of cases) {
    const { transport } = stub({ 'GET /Polyfin/UserItems/Watchlist': () => json({}, status) })
    const api = new PolyfinApi('http://polyfin.local', identity, transport, 'token')
    await assert.rejects(api.watchlist(), (error: ApiError) => error.code === code, String(status))
  }
  const { transport } = stub({ 'GET /Polyfin/UserItems/Watchlist': () => json(undefined) })
  await assert.rejects(
    new PolyfinApi('http://polyfin.local', identity, transport).watchlist(),
    (error: ApiError) => error.code === 'server',
  )
})

test('a title lookup asks the user items by AnyProviderIdEquals, and waits longer', async () => {
  const { seen, transport } = stub({
    'GET /Users/u1/Items': () =>
      json({ Items: [{ Id: 'a', Name: 'Example Episode', Type: 'Episode' }], TraktLookup: false }),
  })
  const result = await new PolyfinApi('http://polyfin.local', identity, transport, 't').findTitles(
    'u1',
    'episode',
    ['imdb.tt0007104', 'imdb.tt0007102:1:1'],
  )
  assert.equal(result.Items[0]?.Id, 'a')
  assert.equal(result.TraktLookup, false)
  const query = new URL(seen[0]?.url ?? '').searchParams
  assert.equal(query.get('AnyProviderIdEquals'), 'imdb.tt0007104,imdb.tt0007102:1:1')
  assert.equal(query.get('IncludeItemTypes'), 'Episode')
  assert.equal(query.get('Recursive'), 'true')
  assert.ok((seen[0]?.timeout ?? 0) > 30_000)
})

test('the menu actions build their addresses and bodies', async () => {
  const { seen, transport } = stub({
    'POST /UserFavoriteItems/i 1': () => json({ IsFavorite: true }),
    'POST /Polyfin/UserItems/i 1/Watchlist': () => ({ status: 204, text: '' }),
    'POST /Playlists': () => json({ Id: 'p2' }),
    'POST /Playlists/p1/Items': () => ({ status: 204, text: '' }),
    'POST /Polyfin/Items/i 1/Prepare': () => ({ status: 202, text: '' }),
    'POST /Sessions/s 1/Playing': () => ({ status: 204, text: '' }),
  })
  const api = new PolyfinApi('http://polyfin.local', identity, transport, 't')
  assert.equal(await api.setFavorite('u1', 'i 1', true), true)
  assert.equal(seen.at(-1)?.url, 'http://polyfin.local/UserFavoriteItems/i%201?userId=u1')
  await api.setWatchlist('i 1', true)
  assert.equal(await api.createPlaylist('u1', 'Weekend', 'i 1'), 'p2')
  assert.deepEqual(JSON.parse(seen.at(-1)?.body ?? ''), {
    Name: 'Weekend',
    Ids: ['i 1'],
    UserId: 'u1',
    MediaType: 'Video',
  })
  assert.equal(seen.at(-1)?.headers['Content-Type'], 'application/json')
  await api.addToPlaylist('u1', 'p1', 'i 1')
  assert.equal(await api.prepare('i 1'), 'queued')
  await api.play('s 1', 'i 1', 0)
  const play = new URL(seen.at(-1)?.url ?? '').searchParams
  assert.equal(play.get('playCommand'), 'PlayNow')
  assert.equal(play.get('itemIds'), 'i 1')
  assert.equal(play.has('startPositionTicks'), false)
})

test('Quick Connect: initiate, state and sign-in with the secret', async () => {
  const { seen, transport } = stub({
    'POST /QuickConnect/Initiate': () =>
      json({ Code: '123456', Secret: 's3cret', Authenticated: false }),
    'GET /QuickConnect/Connect': () =>
      json({ Code: '123456', Secret: 's3cret', Authenticated: true }),
    'POST /Users/AuthenticateWithQuickConnect': () =>
      json({ AccessToken: 'token', User: { Id: 'u1', Name: 'Sam' } }),
  })
  const api = new PolyfinApi('http://polyfin.local', identity, transport)
  assert.equal((await api.quickConnectInitiate()).Code, '123456')
  assert.equal((await api.quickConnectState('s3cret')).Authenticated, true)
  assert.equal(new URL(seen.at(-1)?.url ?? '').searchParams.get('secret'), 's3cret')
  assert.equal((await api.authenticateWithQuickConnect('s3cret')).AccessToken, 'token')
  assert.deepEqual(JSON.parse(seen.at(-1)?.body ?? ''), { Secret: 's3cret' })
})
