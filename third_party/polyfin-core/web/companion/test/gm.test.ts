// The manager's functions as the script calls them: GM.xmlHttpRequest, else GM_xmlhttpRequest,
// without the browser's cookies, and GM.getValue, GM.setValue and GM.deleteValue; and its account
// of where it runs the script, GM_info, else GM.info.

import assert from 'node:assert/strict'
import { afterEach, test } from 'node:test'
import { apartFromPage, managerInfo, managerStorage, managerTransport } from '../src/gm.ts'

const globals = globalThis as Record<string, unknown>

afterEach(() => {
  delete globals.GM
  delete globals.GM_info
  delete globals.GM_xmlhttpRequest
})

const request = {
  method: 'POST',
  url: 'http://192.168.1.10:8096/QuickConnect/Initiate',
  headers: { Authorization: 'MediaBrowser Client="Polyfin%20Companion"' },
  body: '{}',
  timeout: 1000,
}

test('requests go through GM.xmlHttpRequest, anonymous', async () => {
  let asked: Record<string, unknown> = {}
  globals.GM = {
    xmlHttpRequest(details: Record<string, unknown> & { onload: (r: unknown) => void }) {
      asked = details
      details.onload({ status: 200, responseText: '{"Code":"1"}' })
    },
  }
  assert.deepEqual(await managerTransport(request), { status: 200, text: '{"Code":"1"}' })
  assert.equal(asked.method, 'POST')
  assert.equal(asked.url, request.url)
  assert.equal(asked.data, '{}')
  assert.equal(asked.anonymous, true)
  assert.deepEqual(asked.headers, request.headers)
})

test('else through GM_xmlhttpRequest; a failure answers status 0', async () => {
  for (const fail of ['onerror', 'ontimeout', 'onabort']) {
    globals.GM_xmlhttpRequest = (details: Record<string, () => void>) => details[fail]?.()
    assert.deepEqual(await managerTransport(request), { status: 0, text: '' }, fail)
  }
  delete globals.GM_xmlhttpRequest
  assert.deepEqual(await managerTransport(request), { status: 0, text: '' })
})

test("values go in the manager's storage", async () => {
  const kept = new Map<string, unknown>()
  globals.GM = {
    getValue: async (key: string) => kept.get(key),
    setValue: async (key: string, value: unknown) => void kept.set(key, value),
    deleteValue: async (key: string) => void kept.delete(key),
  }
  await managerStorage.set('account', { token: 't' })
  assert.deepEqual(await managerStorage.get('account'), { token: 't' })
  await managerStorage.remove('account')
  assert.equal(await managerStorage.get('account'), undefined)
})

test("the script runs only in a world apart from the page's, as the manager tells", () => {
  const cases: [string, unknown, boolean][] = [
    ['Tampermonkey in the page', { scriptHandler: 'Tampermonkey', sandboxMode: 'raw' }, false],
    [
      'Tampermonkey in its DOM sandbox',
      { scriptHandler: 'Tampermonkey', sandboxMode: 'dom' },
      true,
    ],
    // Its own world in Firefox only, the page's elsewhere; which browser, the page would tell.
    ["Tampermonkey's js", { scriptHandler: 'Tampermonkey', sandboxMode: 'js' }, false],
    ['Tampermonkey saying nothing', { scriptHandler: 'Tampermonkey' }, false],
    [
      'Violentmonkey in the content world',
      { scriptHandler: 'Violentmonkey', injectInto: 'content' },
      true,
    ],
    ['Violentmonkey in the page', { scriptHandler: 'Violentmonkey', injectInto: 'page' }, false],
    [
      'the Userscripts app in content',
      { scriptHandler: 'Userscripts', script: { 'inject-into': 'content' } },
      true,
    ],
    [
      'the Userscripts app in the page',
      { scriptHandler: 'Userscripts', script: { 'inject-into': 'page' } },
      false,
    ],
    ['Greasemonkey', { scriptHandler: 'Greasemonkey' }, true],
    [
      'a manager this does not know',
      { scriptHandler: 'Other', sandboxMode: 'dom', injectInto: 'content' },
      false,
    ],
    ['no account', undefined, false],
  ]
  for (const [name, info, apart] of cases) assert.equal(apartFromPage(info), apart, name)
})

test('the account is GM_info, else GM.info', () => {
  assert.equal(managerInfo(), undefined)
  const own = { scriptHandler: 'Violentmonkey', injectInto: 'content' }
  globals.GM = { info: own }
  assert.equal(managerInfo(), own)
  const global = { scriptHandler: 'Tampermonkey', sandboxMode: 'raw' }
  globals.GM_info = global
  assert.equal(managerInfo(), global)
})
