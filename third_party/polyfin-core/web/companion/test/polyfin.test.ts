// The script's service against a stub server and an in-memory manager storage: the Quick Connect
// sign-in, the lookup's answers, the end of a sign-in, and the pages it opens.

import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { Answer, Request, Storage } from '../src/gm.ts'
import { Polyfin } from '../src/polyfin.ts'
import type { FoundItem } from '../src/convert.ts'

type Routes = Record<string, (request: Request) => Answer>

const json = (body: unknown, status = 200): Answer => ({ status, text: JSON.stringify(body) })
const server = { address: 'http://192.168.1.10:8096', id: 'server1', version: '0.95.0' }
const title = { kind: 'movie' as const, ids: ['imdb.tt0007101'], name: 'Example Movie' }

function memory(
  values: Record<string, unknown> = {},
): Storage & { values: Record<string, unknown> } {
  return {
    values,
    async get(key) {
      return values[key]
    },
    async set(key, value) {
      values[key] = value
    },
    async remove(key) {
      delete values[key]
    },
  }
}

function setup(routes: Routes, values: Record<string, unknown> = {}) {
  const seen: Request[] = []
  const storage = memory(values)
  const transport = async (request: Request): Promise<Answer> => {
    seen.push(request)
    const path = decodeURIComponent(new URL(request.url).pathname)
    const route = routes[`${request.method} ${path}`]
    return route ? route(request) : { status: 404, text: '{}' }
  }
  return { seen, storage, polyfin: new Polyfin(server, transport, storage, 'Chrome') }
}

const signedIn = { account: { serverId: 'server1', userId: 'u1', userName: 'Sam', token: 'tok' } }

test('signed out, the lookup asks nothing and says so', async () => {
  const { seen, polyfin } = setup({})
  assert.deepEqual(await polyfin.lookup(title), { ok: false, error: 'signedOut' })
  assert.equal(seen.length, 0)
  assert.equal(await polyfin.userName(), undefined)
})

test('an account kept for another server is no sign-in here', async () => {
  const { polyfin } = setup({}, { account: { ...signedIn.account, serverId: 'other' } })
  assert.equal(await polyfin.userName(), undefined)
})

test('Quick Connect: a code, a wait, then the sign-in kept in the manager', async () => {
  let approved = false
  const { seen, storage, polyfin } = setup({
    'GET /QuickConnect/Enabled': () => json(true),
    'POST /QuickConnect/Initiate': () =>
      json({ Code: '123456', Secret: 'secret1', Authenticated: false }),
    'GET /QuickConnect/Connect': () =>
      json({ Code: '123456', Secret: 'secret1', Authenticated: approved }),
    'POST /Users/AuthenticateWithQuickConnect': () =>
      json({ AccessToken: 'token1', ServerId: 'server1', User: { Id: 'u1', Name: 'Sam' } }),
  })
  const started = await polyfin.quickConnectStart()
  assert.ok(started.ok)
  assert.equal(started.value.code, '123456')
  assert.ok(started.value.expiresAt > Date.now() + 9 * 60_000)
  assert.deepEqual(await polyfin.quickConnectPoll(), { ok: true, value: 'waiting' })
  approved = true
  assert.deepEqual(await polyfin.quickConnectPoll(), { ok: true, value: 'signedIn' })
  assert.deepEqual(storage.values.account, {
    serverId: 'server1',
    userId: 'u1',
    userName: 'Sam',
    token: 'token1',
  })
  assert.equal(await polyfin.userName(), 'Sam')
  // The device is the same throughout: one identifier, made once and kept.
  const devices = new Set(seen.map((r) => /DeviceId="([^"]+)"/.exec(r.headers.Authorization)?.[1]))
  assert.equal(devices.size, 1)
  assert.match(String(storage.values.deviceId), /^[0-9a-f]{32}$/)
  // No code is left to poll.
  assert.deepEqual(await polyfin.quickConnectPoll(), { ok: true, value: 'expired' })
})

test('Quick Connect turned off on the server: no code is asked', async () => {
  const { seen, polyfin } = setup({ 'GET /QuickConnect/Enabled': () => json(false) })
  assert.deepEqual(await polyfin.quickConnectStart(), { ok: false, error: 'quickConnectOff' })
  assert.equal(seen.length, 1)
})

test('Quick Connect: an account the server refuses, and a code that ended', async () => {
  const routes: Routes = {
    'GET /QuickConnect/Enabled': () => json(true),
    'POST /QuickConnect/Initiate': () => json({ Code: '1', Secret: 's', Authenticated: false }),
    'GET /QuickConnect/Connect': () => json({ Code: '1', Secret: 's', Authenticated: true }),
    'POST /Users/AuthenticateWithQuickConnect': () => json({}, 403),
  }
  const refused = setup(routes)
  await refused.polyfin.quickConnectStart()
  assert.deepEqual(await refused.polyfin.quickConnectPoll(), { ok: false, error: 'refused' })
  assert.equal(refused.storage.values.account, undefined)

  routes['GET /QuickConnect/Connect'] = () => json({}, 404)
  const ended = setup(routes)
  await ended.polyfin.quickConnectStart()
  assert.deepEqual(await ended.polyfin.quickConnectPoll(), { ok: true, value: 'expired' })

  routes['GET /QuickConnect/Connect'] = () => json({}, 401)
  const off = setup(routes)
  await off.polyfin.quickConnectStart()
  assert.deepEqual(await off.polyfin.quickConnectPoll(), { ok: false, error: 'quickConnectOff' })
})

test('the lookup: found with its Watchlist mark, missing, and Trakt without a Trakt app', async () => {
  let answer: unknown = {
    Items: [
      {
        Id: 'i1',
        Name: 'Example Movie',
        Type: 'Movie',
        ProductionYear: 2001,
        ProviderIds: { Imdb: 'tt0007101' },
      },
    ],
  }
  const { seen, polyfin } = setup(
    {
      'GET /Users/u1/Items': () => json(answer),
      'GET /Polyfin/UserItems/Watchlist': () => json({ Items: [{ Id: 'i1' }] }),
    },
    { ...signedIn },
  )
  const found = await polyfin.lookup(title)
  assert.ok(found.ok && found.value.state === 'found')
  assert.equal(found.value.item.onWatchlist, true)
  assert.equal(found.value.item.year, 2001)
  assert.match(seen[0]?.headers.Authorization ?? '', /Token="tok"/)

  answer = { Items: [] }
  assert.deepEqual(await polyfin.lookup(title), { ok: true, value: { state: 'missing' } })
  answer = { Items: [], TraktLookup: false }
  const trakt = { kind: 'movie' as const, ids: ['trakt.example-movie-2001'] }
  assert.deepEqual(await polyfin.lookup(trakt), { ok: true, value: { state: 'traktOff' } })
})

test('a 401 ends the sign-in: the server signed the script out', async () => {
  const { storage, polyfin } = setup(
    { 'GET /Users/u1/Items': () => json({}, 401) },
    { ...signedIn },
  )
  assert.deepEqual(await polyfin.lookup(title), { ok: false, error: 'expired' })
  assert.equal(storage.values.account, undefined)
  assert.deepEqual(await polyfin.lookup(title), { ok: false, error: 'signedOut' })
})

test('a series plays its Next Up episode, a movie where the user stopped', async () => {
  const { seen, polyfin } = setup(
    {
      'GET /Shows/NextUp': () =>
        json({
          Items: [
            { Id: 'e5', Name: 'E5', Type: 'Episode', UserData: { PlaybackPositionTicks: 7 } },
          ],
        }),
      'POST /Sessions/tv/Playing': () => ({ status: 204, text: '' }),
    },
    { ...signedIn },
  )
  const series: FoundItem = {
    id: 's1',
    type: 'Series',
    name: 'Example Series',
    isFavorite: false,
    onWatchlist: false,
    resumeTicks: 0,
  }
  assert.deepEqual(await polyfin.play(series, 'tv'), { ok: true, value: null })
  let query = new URL(seen.at(-1)?.url ?? '').searchParams
  assert.equal(query.get('itemIds'), 'e5')
  assert.equal(query.get('startPositionTicks'), '7')
  await polyfin.play({ ...series, id: 'm1', type: 'Movie', resumeTicks: 99 }, 'tv')
  query = new URL(seen.at(-1)?.url ?? '').searchParams
  assert.equal(query.get('itemIds'), 'm1')
  assert.equal(query.get('startPositionTicks'), '99')
})

test('sign out: on the server when it answers, here in any case', async () => {
  const { seen, storage, polyfin } = setup({}, { ...signedIn })
  await polyfin.signOut()
  assert.equal(seen[0]?.method, 'POST')
  assert.equal(new URL(seen[0]?.url ?? '').pathname, '/Sessions/Logout')
  assert.equal(storage.values.account, undefined)
})

test("Polyfin's pages, with their values encoded", () => {
  const { polyfin } = setup({})
  assert.equal(
    polyfin.itemPage('a&b'),
    'http://192.168.1.10:8096/web/#/details?id=a%26b&serverId=server1',
  )
  assert.equal(
    polyfin.searchPage('Léon: The Professional'),
    'http://192.168.1.10:8096/web/#/search?query=L%C3%A9on%3A+The+Professional',
  )
  assert.equal(
    polyfin.approvalPage('123456'),
    'http://192.168.1.10:8096/admin/me/quick-connect?code=123456',
  )
})
