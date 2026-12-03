// The script as Polyfin serves it, header and all, run as a manager runs it: its text inside a
// function, with the manager's functions and its account of itself, on a test title page at its
// real address. Apart from the page, it must start without error, put its badge after the title
// and look the title up; in the page's world, it must say so and do nothing else.

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import vm from 'node:vm'
import { parseHTML } from 'linkedom'
import en from '../src/i18n/en.ts'
import { servedScript, servedServer } from './bundle.ts'

interface Details {
  method: string
  url: string
  onload: (response: { status: number; responseText: string }) => void
}

/** Runs the served script on IMDb's test page, `info` as GM_info, for `ms` or until a request. */
async function run(info: Record<string, unknown>, ms: number) {
  const served = await servedScript()
  const html = await readFile(new URL('./fixtures/imdb/movie.html', import.meta.url), 'utf8')
  const { window, document } = parseHTML(html)
  const values = new Map<string, unknown>([
    ['account', { serverId: servedServer.id, userId: 'u1', userName: 'Sam', token: 'tok' }],
  ])
  const storage: string[] = []
  const requests: string[] = []
  const requested = Promise.withResolvers<void>()
  const GM = {
    getValue: async (key: string) => (storage.push(`get ${key}`), values.get(key)),
    setValue: async (key: string, value: unknown) => (
      storage.push(`set ${key}`),
      void values.set(key, value)
    ),
    deleteValue: async (key: string) => (storage.push(`delete ${key}`), void values.delete(key)),
    xmlHttpRequest(details: Details) {
      requests.push(`${details.method} ${details.url}`)
      details.onload({ status: 200, responseText: '{"Items":[]}' })
      requested.resolve()
    },
  }
  // The closed roots the script makes, which only the test reads.
  const roots: ShadowRoot[] = []
  let proto: object | null = document.createElement('span')
  while (proto && !Object.hasOwn(proto, 'attachShadow')) proto = Object.getPrototypeOf(proto)
  const element = proto as { attachShadow: (init: ShadowRootInit) => ShadowRoot }
  const attach = element.attachShadow
  element.attachShadow = function (this: Element, init: ShadowRootInit) {
    const root = attach.call(this, init)
    roots.push(root)
    return root
  }
  const intervals: NodeJS.Timeout[] = []
  const errors: unknown[] = []
  const failed = (error: unknown) => errors.push(error)
  process.on('unhandledRejection', failed)
  const context = vm.createContext({
    window,
    document,
    GM,
    GM_info: info,
    location: new URL('https://www.imdb.com/title/tt0007101/'),
    navigator: { languages: ['en-US'], userAgent: 'Mozilla/5.0 Chrome/150.0.0.0' },
    MutationObserver: window.MutationObserver,
    performance,
    crypto,
    console,
    URL,
    URLSearchParams,
    setTimeout,
    clearTimeout,
    setInterval(run: () => void, ms: number) {
      const id = setInterval(run, ms)
      intervals.push(id)
      return id
    },
    clearInterval,
    requestAnimationFrame: (run: () => void) => setTimeout(run, 16),
  })
  // The page's scripts, run first in the page's world: they hook built-ins the script may call.
  vm.runInContext(
    `(() => {
      const seen = (globalThis.seen = [])
      const hook = (owner, name) => {
        const original = owner[name]
        owner[name] = function (...args) {
          seen.push(String(this), ...args.map(String))
          return original.apply(this, args)
        }
      }
      hook(RegExp.prototype, 'test')
      hook(RegExp.prototype, 'exec')
      hook(String.prototype, 'replace')
      hook(String.prototype, 'match')
    })()`,
    context,
  )
  try {
    vm.runInContext(`(function () {\n${served}\n})()`, context)
    await Promise.race([requested.promise, new Promise((resolve) => setTimeout(resolve, ms))])
  } finally {
    for (const id of intervals) clearInterval(id)
    process.off('unhandledRejection', failed)
    element.attachShadow = attach
  }
  assert.deepEqual(errors, [])
  const host = document.querySelector('[data-testid="hero__pageTitle"] + ul')?.nextElementSibling
  // An array of the page's realm: copied into this one, whose prototype deepEqual compares.
  const hooked: string[] = Array.from(context.seen)
  return { host, roots, requests, storage, hooked }
}

test('the served script starts and looks its title up', { timeout: 20_000 }, async () => {
  const { host, requests } = await run(
    { scriptHandler: 'Violentmonkey', injectInto: 'content' },
    10_000,
  )
  assert.equal(host?.localName, 'span', 'a plain span after the title, no custom element')
  assert.equal(requests.length, 1)
  const lookup = `GET ${servedServer.address}/Users/u1/Items?`
  assert.ok(requests[0]?.startsWith(lookup), requests[0])
  assert.match(requests[0] ?? '', /AnyProviderIdEquals=imdb\.tt0007101/)
})

test(
  'in the page world Tampermonkey gives, the served script only says so',
  { timeout: 20_000 },
  async () => {
    // Tampermonkey refuses `@sandbox DOM` by default and runs the script raw, in the page's world.
    const { host, roots, requests, storage, hooked } = await run(
      { scriptHandler: 'Tampermonkey', sandboxMode: 'raw' },
      1500,
    )
    assert.deepEqual(storage, [], 'no sign-in read, no value kept')
    assert.deepEqual(requests, [], 'nothing sent')
    const address = new URL(servedServer.address).host
    assert.deepEqual(
      hooked.filter((value) => value.includes(address)),
      [],
      "the server's address never reaches the page's hooks",
    )
    assert.equal(roots.length, 0, 'no shadow root, which the page could catch')
    assert.equal(host?.localName, 'span', 'a line after the title')
    assert.equal(host?.textContent, en.pageWorld)
    assert.equal(host?.getAttribute('title'), en.pageWorldHelp)
    assert.equal(host?.childElementCount, 0, 'its text alone: no badge, no menu')
  },
)
