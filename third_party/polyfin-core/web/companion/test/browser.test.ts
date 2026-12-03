// The script as Polyfin serves it, in Chrome: on IMDb's test title page at its real address, in an
// isolated world as a manager's content world, with a stand-in manager and server, while the
// page's own scripts (the main world) try what any script of a page can: define the element names
// the script once used, click what they reach, watch the badge's size, change the address, search
// the page's text, and hide or cover the menu before the user's press. Chrome is CHROME_PATH,
// else the usual install; without one the tests are skipped, but on CI, where they fail.

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, before, describe, test } from 'node:test'
import { setTimeout as sleep } from 'node:timers/promises'
import { servedScript, servedServer } from './bundle.ts'
import { Chrome, chromePath, type Tab } from './chrome.ts'

const titleUrl = 'https://www.imdb.com/title/tt0007101/'
const chrome = chromePath()
/** Each test's own limit: Chrome's calls have shorter ones (see chrome.ts). */
const timeout = 60_000

interface Setup {
  signedIn: boolean
  /** The IMDb identifiers on the stand-in server. */
  library: string[]
  /** How long the stand-in server takes to answer, in ms; a favorite's answer `favoriteDelay`. */
  delay: number
  favoriteDelay?: number
  /** Hides IntersectionObserver v2 from the script, as Firefox and Safari lack it. */
  noVisibility?: boolean
  /** Gives the script an IntersectionObserver that never reports. */
  silentObserver?: boolean
}

/** The stand-in manager, then the served script inside a function, as a manager runs it. In the
 * script's world only: `__h` holds the requests and the shadow roots the script made. */
function userscript(served: string, setup: Setup): string {
  const account = { serverId: servedServer.id, userId: 'u1', userName: 'Sam Example', token: 't' }
  return `(() => {
  const setup = ${JSON.stringify(setup)}
  if (setup.noVisibility) delete IntersectionObserverEntry.prototype.isVisible
  const Observer = IntersectionObserver
  if (setup.silentObserver) {
    globalThis.IntersectionObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
      takeRecords() { return [] }
    }
  }
  const h = (globalThis.__h = { requests: [], roots: [], storage: new Map() })
  if (setup.signedIn) h.storage.set('account', ${JSON.stringify(account)})
  const attach = Element.prototype.attachShadow
  Element.prototype.attachShadow = function (init) {
    const root = attach.call(this, init)
    h.roots.push(root)
    return root
  }
  h.badge = () => h.roots.find((root) => root.host.isConnected && root.querySelector('.badge'))
  h.menu = () => h.roots.find((root) => root.host.isConnected && root.querySelector('.menu'))
  h.button = (label) =>
    [...(h.menu()?.querySelectorAll('button') ?? [])].find((b) => b.getAttribute('aria-label') === label)
  h.row = (name) => h.menu()?.querySelector('[data-row="' + name + '"]')
  h.center = (element) => {
    const box = element.getBoundingClientRect()
    return { x: box.left + box.width / 2, y: box.top + box.height / 2 }
  }
  // When the browser delivered each of the user's presses, and when the menu's panel changed, as
  // the script sees them: a busy machine may deliver a press later than the test sent it.
  h.clicks = []
  addEventListener('click', (event) => event.isTrusted && h.clicks.push(performance.now()), true)
  h.changes = []
  h.track = () =>
    new MutationObserver(() => h.changes.push(performance.now()))
      .observe(h.menu(), { childList: true, subtree: true })
  h.sinceChange = () => {
    const click = h.clicks.at(-1)
    return click - h.changes.filter((at) => at <= click).at(-1)
  }
  // Resolve once IntersectionObserver v2 sees the menu's panel unobscured, or not, as the script's
  // own observer then does too; at once where the script cannot see it (setup.noVisibility).
  const seen = (wanted) => new Promise((resolve) => {
    if (!('isVisible' in IntersectionObserverEntry.prototype)) return resolve(true)
    const observer = new Observer((entries) => {
      if (!entries.some((entry) => entry.isVisible === wanted)) return
      observer.disconnect()
      resolve(true)
    }, { threshold: 0, trackVisibility: true, delay: 100 })
    observer.observe(h.menu().querySelector('.menu'))
  })
  h.visible = () => seen(true)
  h.hidden = () => seen(false)
  h.sent = () => h.requests.map((r) => r.method + ' ' + r.path)
  h.lookups = () => h.requests.filter((r) => r.ids).map((r) => r.ids)
  h.code = () => h.menu()?.querySelector('.code [data-text]')?.getAttribute('data-text')
  const reply = (details, status, body, delay = setup.delay) =>
    setTimeout(() => details.onload({ status, responseText: body === undefined ? '' : JSON.stringify(body) }), delay)
  globalThis.GM = {
    // Violentmonkey's account of itself: an isolated world, as here.
    info: { scriptHandler: 'Violentmonkey', injectInto: 'content' },
    getValue: async (key) => h.storage.get(key),
    setValue: async (key, value) => void h.storage.set(key, structuredClone(value)),
    deleteValue: async (key) => void h.storage.delete(key),
    xmlHttpRequest(details) {
      const url = new URL(details.url)
      const ids = url.searchParams.get('AnyProviderIdEquals')
      h.requests.push({ method: details.method, path: url.pathname, ids })
      const path = url.pathname
      if (ids !== null) {
        const found = setup.library.some((id) => ids.includes(id))
        const item = { Id: 'item1', Name: 'Example Movie', Type: 'Movie', ProductionYear: 2001,
          ProviderIds: { Imdb: 'tt0007101' }, UserData: { IsFavorite: false } }
        return reply(details, 200, { Items: found ? [item] : [] })
      }
      if (path === '/Polyfin/UserItems/Watchlist') return reply(details, 200, { Items: [] })
      if (path === '/Sessions') return reply(details, 200, [{ Id: 's1', DeviceName: 'Living room TV', DeviceId: 'tv1', SupportsMediaControl: true }])
      if (path === '/Sessions/s1/Playing') return reply(details, 204)
      if (path === '/UserFavoriteItems/item1') return reply(details, 200, { IsFavorite: details.method === 'POST' }, setup.favoriteDelay)
      if (path === '/QuickConnect/Enabled') return reply(details, 200, true)
      if (path === '/QuickConnect/Initiate') return reply(details, 200, { Code: '482913', Secret: 's' })
      if (path === '/QuickConnect/Connect') return reply(details, 200, { Authenticated: false })
      if (path === '/Polyfin/UserItems/item1/Watchlist') return reply(details, 204)
      return reply(details, 404, {})
    },
  }
  ;(function () {
${served}
  })()
})()`
}

/** Main-world helpers, before the page's own scripts: the added elements, their sizes as a
 * ResizeObserver sees them, and a navigation of the page's own to another IMDb title. */
const pageInit = `(() => {
  window.__sizes = new Map()
  const sizes = new ResizeObserver((entries) => {
    for (const entry of entries) {
      const list = window.__sizes.get(entry.target) ?? []
      list.push(entry.borderBoxSize[0].inlineSize + 'x' + entry.borderBoxSize[0].blockSize)
      window.__sizes.set(entry.target, list)
    }
  })
  window.__added = []
  new MutationObserver((records) => {
    for (const record of records) {
      for (const node of record.addedNodes) {
        if (node.nodeType !== 1) continue
        window.__added.push(node)
        sizes.observe(node)
      }
    }
  }).observe(document, { childList: true, subtree: true })
  window.__data = (id) => {
    const meta = document.querySelector('meta[property="imdb:pageConst"]')
    const from = meta.getAttribute('content')
    meta.setAttribute('content', id)
    for (const script of document.querySelectorAll('script[type="application/ld+json"]')) {
      script.textContent = script.textContent.replaceAll(from, id)
    }
  }
  window.__go = (id) => {
    history.pushState({}, '', '/title/' + id + '/')
    window.__data(id)
  }
  window.__find = (text) => {
    getSelection().removeAllRanges()
    return window.find(text, false, false, true)
  }
})()`

/** A style the page gives its document, then its removal. */
function documentStyle(property: string, value: string): [string, string] {
  return [
    `document.documentElement.style.setProperty(${JSON.stringify(property)}, ${JSON.stringify(value)})`,
    `document.documentElement.style.removeProperty(${JSON.stringify(property)})`,
  ]
}

/** A cover after the menu in the document, which lets presses through to it. */
const coverAfter: [string, string, string] = [
  'a cover that lets presses through',
  `const cover = document.createElement('div')
  cover.id = 'cover'
  cover.style.cssText = 'position: fixed; inset: 0; z-index: 2147483647; background: white; pointer-events: none'
  document.documentElement.append(cover)`,
  'document.getElementById("cover").remove()',
]

/** What a page does to hide or cover the menu, then to undo it. Each is caught by one of the
 * script's own checks, and by IntersectionObserver v2 where Chrome has it. */
const covers: [string, string, string][] = [
  ['a transparent document', ...documentStyle('opacity', '0.02')],
  ['a filtered document', ...documentStyle('filter', 'opacity(0)')],
  [
    'a masked document',
    ...documentStyle('-webkit-mask-box-image', 'linear-gradient(transparent, transparent)'),
  ],
  coverAfter,
  [
    "a cover in the document's ::after",
    `const style = document.createElement('style')
    style.id = 'after'
    style.textContent = 'html::after { content: ""; position: fixed; inset: 0; z-index: 2147483647; background: white; pointer-events: none }'
    document.head.append(style)`,
    'document.getElementById("after").remove()',
  ],
  [
    'a cover in the top layer',
    `const cover = document.createElement('div')
    cover.id = 'top'
    cover.popover = 'manual'
    cover.style.cssText = 'inset: 0; width: 100vw; height: 100vh; background: white; pointer-events: none'
    document.body.append(cover)
    cover.showPopover()`,
    'document.getElementById("top").remove()',
  ],
  ['a moved document', ...documentStyle('translate', '0 2px')],
]

/** A cover in the top layer from inside a shadow root of the page's, which the page's document
 * does not list: only IntersectionObserver v2 sees it (see docs/browser-script.md). */
const shadowCover: [string, string, string] = [
  "a cover in the top layer, from the page's own shadow root",
  `const host = document.createElement('div')
  host.id = 'shadow'
  document.body.append(host)
  const cover = document.createElement('div')
  cover.popover = 'manual'
  cover.style.cssText = 'inset: 0; width: 100vw; height: 100vh; background: white; pointer-events: none'
  host.attachShadow({ mode: 'closed' }).append(cover)
  cover.showPopover()`,
  'document.getElementById("shadow").remove()',
]

/** The script's state, read in its world. */
type Probe = <T>(expression: string) => Promise<T>

/** On CI, a missing Chrome fails the tests (see before) rather than skipping them. */
const suite = { skip: chrome || process.env.CI ? false : 'no Chrome', timeout: 10 * timeout }

/** A test of the suite, with its own limit. */
function it(name: string, run: () => Promise<void>): void {
  test(name, { timeout }, run)
}

describe('the served script in Chrome', suite, () => {
  let browser: Chrome
  let served: string
  let fixture: string

  before(
    async () => {
      if (!chrome) throw new Error('no Chrome: set CHROME_PATH')
      ;[browser, served, fixture] = await Promise.all([
        Chrome.launch(chrome),
        servedScript(),
        readFile(new URL('./fixtures/imdb/movie.html', import.meta.url), 'utf8'),
      ])
    },
    { timeout },
  )
  after(() => browser?.close(), { timeout })

  /** IMDb's page with the script started, `init` run in the main world first; waits for the
   * badge, and for its lookup when it makes one. */
  async function open(setup: Setup, init = ''): Promise<{ tab: Tab; probe: Probe }> {
    const tab = await browser.open(titleUrl, { [titleUrl]: fixture }, `${pageInit};\n${init}`)
    const world = await tab.world()
    const probe: Probe = (expression) => tab.evaluate(expression, world)
    await probe(userscript(served, setup))
    await until(probe, 'Boolean(__h.badge())')
    await sleep(Math.max(300, setup.delay * 3))
    return { tab, probe }
  }

  /** Waits until `expression` is true in the script's world. */
  async function until(probe: Probe, expression: string): Promise<void> {
    for (let waited = 0; !(await probe<boolean>(expression)); waited += 50) {
      if (waited > 5000) throw new Error(`never true: ${expression}`)
      await sleep(50)
    }
  }

  /** The user's own press on the badge, or on the menu's button labelled `label`. */
  async function press(tab: Tab, probe: Probe, label?: string): Promise<void> {
    const at = await probe<{ x: number; y: number }>(
      label === undefined
        ? '__h.center(__h.badge().querySelector(".badge"))'
        : `__h.center(__h.button(${JSON.stringify(label)}))`,
    )
    await tab.click(at.x, at.y)
  }

  /** The user's own press on the menu's row for `name` (its `data-row`), whatever its label. */
  async function pressRow(tab: Tab, probe: Probe, name: string): Promise<void> {
    const at = await probe<{ x: number; y: number }>(`__h.center(__h.row(${JSON.stringify(name)}))`)
    await tab.click(at.x, at.y)
  }

  /** Waits until the menu is in view and settled, as the user's next press needs. */
  async function settled(probe: Probe): Promise<void> {
    await probe('__h.visible()')
    await sleep(700)
  }

  /** Opens the menu and waits for it to settle. */
  async function openMenu(tab: Tab, probe: Probe): Promise<void> {
    await press(tab, probe)
    await until(probe, 'Boolean(__h.menu())')
    await settled(probe)
  }

  it('a page that defines the old element names and clicks gets nothing', async () => {
    const { tab, probe } = await open(
      { signedIn: true, library: ['tt0007101'], delay: 10 },
      `window.__leak = []
      for (const kind of ['badge', 'menu']) {
        customElements.define('polyfin-companion-' + kind, class extends HTMLElement {
          constructor() { super(); window.__leak.push(this.attachInternals()) }
        })
      }`,
    )
    assert.equal(await probe('__h.badge().host.localName'), 'span')
    const before = await probe<string[]>('__h.sent()')
    const page = await tab.evaluate<{ leaked: number; roots: number }>(`(() => {
      const reached = window.__added.filter(
        (element) => ['span', 'div'].includes(element.localName) && !element.closest('a'),
      )
      for (const element of reached) {
        element.click()
        for (const type of ['pointerdown', 'mousedown', 'pointerup', 'mouseup', 'click']) {
          element.dispatchEvent(new PointerEvent(type, { bubbles: true, composed: true, button: 0 }))
        }
        element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, composed: true }))
      }
      return {
        leaked: window.__leak.length,
        roots: reached.filter((element) => element.shadowRoot).length,
      }
    })()`)
    assert.equal(page.leaked, 0, 'no element of the page held a root')
    assert.equal(page.roots, 0, 'every root is closed')
    await sleep(300)
    assert.equal(await probe('Boolean(__h.menu())'), false, 'the page opened no menu')

    // A root reached some other way: a script's click does nothing either.
    await probe(`(() => {
      const button = __h.badge().querySelector('.badge')
      button.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0 }))
      button.click()
    })()`)
    await sleep(300)
    assert.equal(await probe('Boolean(__h.menu())'), false, 'a made-up click opened no menu')
    await openMenu(tab, probe)
    assert.equal(await probe('__h.menu().host.localName'), 'div')
    assert.equal(await probe('__h.menu().host.parentNode === document.documentElement'), true)
    assert.equal(await tab.evaluate('window.__leak.length'), 0, 'nor did the menu')
    await probe('__h.button("Add to favorites").click()')
    await sleep(300)
    assert.deepEqual(await probe('__h.sent()'), before, 'nothing sent but the lookup')
    await tab.close()
  })

  it('the badge keeps one size while it looks the title up', async () => {
    for (const setup of [
      { signedIn: false, library: [], delay: 150 },
      { signedIn: true, library: [], delay: 150 },
      { signedIn: true, library: ['tt0007101'], delay: 150 },
    ]) {
      const { tab, probe } = await open(setup)
      await probe('__h.badge().host.setAttribute("data-test-host", "")')
      const sizes = await tab.evaluate<string[]>(
        'window.__sizes.get(document.querySelector("[data-test-host]"))',
      )
      assert.equal(sizes.length, 1, `one size, ${JSON.stringify(sizes)}`)
      assert.equal(
        (await probe<string[]>('__h.lookups()')).length,
        setup.signedIn ? 1 : 0,
        'the lookup took place',
      )
      await tab.close()
    }
  })

  it("the page's own address changes look nothing up; the user's press does", async () => {
    const { tab, probe } = await open({ signedIn: true, library: [], delay: 10 })
    assert.deepEqual(await probe('__h.lookups()'), ['imdb.tt0007101'])
    // The page's own presses and keys are not the user's.
    await tab.evaluate(`
      window.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
      document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'a', bubbles: true }))
      window.__go('tt0007106')`)
    await sleep(1200)
    assert.deepEqual(await probe('__h.lookups()'), ['imdb.tt0007101'], 'no lookup for the page')
    assert.equal(
      await probe('__h.roots.filter((root) => root.querySelector(".badge")).length'),
      2,
      'the new page still has its badge',
    )
    await tab.evaluate('history.back(); window.__data("tt0007101")')
    await sleep(1200)
    assert.equal((await probe<string[]>('__h.lookups()')).length, 1, 'none after its history.back')

    // The user presses a key, then the site navigates: the badge looks the new title up.
    await tab.key()
    await tab.evaluate('window.__go("tt0007107")')
    await sleep(1200)
    assert.deepEqual(await probe('__h.lookups()'), ['imdb.tt0007101', 'imdb.tt0007107'])
    // One press, one title.
    await tab.evaluate('window.__go("tt0007108")')
    await sleep(1200)
    assert.equal((await probe<string[]>('__h.lookups()')).length, 2)
    await tab.close()
  })

  it("window.find reads none of the menu's texts, screen readers do", async () => {
    const { tab, probe } = await open({ signedIn: true, library: ['tt0007101'], delay: 10 })
    await openMenu(tab, probe)
    const texts = ['Sam Example', 'Sign out of Polyfin', 'Add to favorites', 'Prepare playback']
    const found = await tab.evaluate<boolean[]>(
      `${JSON.stringify(texts)}.map((text) => window.__find(text))`,
    )
    assert.deepEqual(found, [false, false, false, false])
    const names = async () => {
      const { nodes } = await tab.send('Accessibility.getFullAXTree')
      return (nodes as { name?: { value?: string } }[]).map((node) => node.name?.value ?? '')
    }
    const main = await names()
    assert.ok(main.includes('Sign out of Polyfin (Sam Example)'))
    assert.ok(main.includes('Add to favorites'))

    await press(tab, probe, 'Play')
    await until(probe, 'Boolean(__h.button("Living room TV"))')
    assert.equal(await tab.evaluate('window.__find("Living room TV")'), false)
    assert.ok((await names()).includes('Living room TV'))
    // The page's own text is found: the search itself works.
    await tab.evaluate('document.body.append("Zebra unicorn")')
    assert.equal(await tab.evaluate('window.__find("Zebra unicorn")'), true)
    await tab.close()
  })

  /** Each cover in turn, then the press that acts once the page undid them all. */
  async function pressThroughCovers(noVisibility: boolean, all: [string, string, string][]) {
    const setup = { signedIn: true, library: ['tt0007101'], delay: 10, noVisibility }
    const { tab, probe } = await open(setup)
    await openMenu(tab, probe)
    const favorite = 'POST /UserFavoriteItems/item1'
    for (const cover of all) {
      const [what, hide, show] = cover
      await tab.evaluate(`{ ${hide} }`)
      await sleep(300)
      // Only IntersectionObserver v2 sees this one: the press comes once it did.
      if (cover === shadowCover) await probe('__h.hidden()')
      await press(tab, probe, 'Add to favorites')
      await sleep(200)
      await tab.evaluate(`{ ${show} }`)
      assert.ok(!(await probe<string[]>('__h.sent()')).includes(favorite), `${what}: acted`)
      await settled(probe)
    }
    await press(tab, probe, 'Add to favorites')
    await until(probe, `__h.sent().includes(${JSON.stringify(favorite)})`)
    await tab.close()
  }

  it('a hidden or covered menu takes no press: with IntersectionObserver v2', async () => {
    await pressThroughCovers(false, [...covers, shadowCover])
  })

  it("a hidden or covered menu takes no press: the script's own checks alone", async () => {
    await pressThroughCovers(true, covers)
  })

  it('a press waits for new rows to settle, not for a note to end', async () => {
    const { tab, probe } = await open({ signedIn: true, library: ['tt0007101'], delay: 10 })
    await openMenu(tab, probe)
    await probe('__h.track()')
    // A note on its row, then its end 3 s later: the rows stay, and a press right after acts. A
    // press the browser delivered past the wait proves nothing, and the next try counts.
    const watchlist = '__h.sent().filter((sent) => sent.endsWith("/item1/Watchlist")).length'
    let ended = false
    for (let attempt = 0; attempt < 4 && !ended; attempt++) {
      await settled(probe)
      await pressRow(tab, probe, 'heart')
      await until(probe, '__h.row("heart").hasAttribute("data-done")')
      await until(probe, '!__h.row("heart").hasAttribute("data-done")')
      const before = await probe<number>(watchlist)
      await sleep(200)
      await pressRow(tab, probe, 'bookmark')
      await sleep(400)
      ended = (await probe<number>('__h.sinceChange()')) < 450
      if (ended) assert.equal(await probe(watchlist), before + 1, 'a press after a note ended')
    }
    assert.ok(ended, 'a press came within the wait')

    // New rows: a press on one at once does nothing; once they settled, it acts.
    const play = JSON.stringify('POST /Sessions/s1/Playing')
    const plays = () => probe<number>(`__h.sent().filter((sent) => sent === ${play}).length`)
    let early = false
    for (let attempt = 0; attempt < 4 && !early; attempt++) {
      if (await probe('Boolean(__h.row("back"))')) {
        await settled(probe)
        await pressRow(tab, probe, 'back')
        await until(probe, 'Boolean(__h.row("play"))')
      }
      await settled(probe)
      await pressRow(tab, probe, 'play')
      await until(probe, 'Boolean(__h.row("tv"))')
      const before = await plays()
      await pressRow(tab, probe, 'tv')
      await sleep(200)
      early = (await probe<number>('__h.sinceChange()')) < 400
      if (early) assert.equal(await plays(), before, 'a press right after new rows did nothing')
    }
    assert.ok(early, 'a press came within the wait')
    await settled(probe)
    await pressRow(tab, probe, 'tv')
    await until(probe, `__h.sent().includes(${play})`)
    await tab.close()
  })

  it('a double press acts once, and the next press waits for its outcome', async () => {
    const setup = { signedIn: true, library: ['tt0007101'], delay: 10, favoriteDelay: 300 }
    const favorites = '__h.sent().filter((sent) => sent.endsWith("/UserFavoriteItems/item1"))'
    // A try counts when the browser delivered the presses as sent: the second within the wait
    // the first started; the third within the one the outcome started, past the first's.
    let timed = false
    for (let attempt = 0; attempt < 4 && !timed; attempt++) {
      const { tab, probe } = await open(setup)
      await openMenu(tab, probe)
      await probe('__h.track()')
      await pressRow(tab, probe, 'heart')
      await sleep(150)
      await pressRow(tab, probe, 'heart')
      await until(probe, 'Boolean(__h.button("Added to favorites"))')
      await sleep(300)
      await pressRow(tab, probe, 'heart')
      await sleep(400)
      const { clicks, changes } = await probe<{ clicks: number[]; changes: number[] }>(
        '({ clicks: __h.clicks.slice(-3), changes: __h.changes })',
      )
      const [first = 0, second = 0, third = 0] = clicks
      const outcome = changes.find((at) => at > first) ?? Number.NaN
      timed = second - first < 450 && third - outcome < 450 && third - first > 550
      if (timed) assert.deepEqual(await probe(favorites), ['POST /UserFavoriteItems/item1'])
      await tab.close()
    }
    assert.ok(timed, 'the presses came as timed')
  })

  it("presses wait for IntersectionObserver v2's first report", async () => {
    const setup = { signedIn: true, library: ['tt0007101'], delay: 10, silentObserver: true }
    const { tab, probe } = await open(setup)
    // The browser sees the menu, settled; the script's own observer never says so.
    await openMenu(tab, probe)
    await press(tab, probe, 'Add to favorites')
    await sleep(300)
    assert.ok(!(await probe<string[]>('__h.sent()')).includes('POST /UserFavoriteItems/item1'))
    await tab.close()
  })

  it('the Quick Connect code shows only while nothing covers the menu', async () => {
    const { tab, probe } = await open({ signedIn: false, library: [], delay: 10 })
    await openMenu(tab, probe)
    await press(tab, probe, 'Sign in with Quick Connect')
    await until(probe, '__h.code() === "482913"')
    const words = JSON.stringify('Something covers this menu: uncover it to see your code.')
    // After the menu in the document, which every browser sees; from the page's own shadow root,
    // which IntersectionObserver v2 sees.
    for (const [, hide, show] of [coverAfter, shadowCover]) {
      await tab.evaluate(`{ ${hide} }`)
      await until(probe, `__h.code() === ${words}`)
      await tab.evaluate(`{ ${show} }`)
      await until(probe, '__h.code() === "482913"')
    }
    await tab.close()
  })

  it('the code gives way as soon as IntersectionObserver v2 sees a cover', async () => {
    const { tab, probe } = await open({ signedIn: false, library: [], delay: 10 })
    await openMenu(tab, probe)
    await press(tab, probe, 'Sign in with Quick Connect')
    await until(probe, '__h.code() === "482913"')
    const words = JSON.stringify('Something covers this menu: uncover it to see your code.')
    await probe('__h.track()')
    await probe(`(new MutationObserver(() => {
      if (__h.code() === ${words} && __h.wordsAt === undefined) __h.wordsAt = performance.now()
    }).observe(__h.menu(), { childList: true, subtree: true }), 0)`)
    const [, hide, show] = shadowCover
    // Right after the countdown's tick, the next one is a second away: the observer's own report
    // must bring the words before it. A cover the browser applied late proves nothing, and the
    // next try counts.
    let timed = false
    for (let attempt = 0; attempt < 4 && !timed; attempt++) {
      await probe('__h.wordsAt = undefined')
      const ticks = await probe<number>('__h.changes.length')
      await until(probe, `__h.changes.length > ${ticks}`)
      const coveredAt = await tab.evaluate<number>(`{ ${hide} }; performance.now()`)
      await until(probe, `__h.code() === ${words}`)
      const { tick, wordsAt } = await probe<{ tick: number; wordsAt: number }>(
        `({ tick: __h.changes.filter((at) => at <= ${coveredAt}).at(-1), wordsAt: __h.wordsAt })`,
      )
      timed = coveredAt - tick < 250
      if (timed) assert.ok(wordsAt - coveredAt < 600, `words ${wordsAt - coveredAt} ms after`)
      await tab.evaluate(`{ ${show} }`)
      await until(probe, '__h.code() === "482913"')
    }
    assert.ok(timed, 'a cover came right after a tick')
    await tab.close()
  })

  it('a press right after the code comes back does nothing', async () => {
    // Without IntersectionObserver v2, as in Firefox and Safari: where it is, its report that the
    // menu is back in view restarts the wait too.
    const setup = { signedIn: false, library: [], delay: 10, noVisibility: true }
    const { tab, probe } = await open(setup)
    await openMenu(tab, probe)
    await press(tab, probe, 'Sign in with Quick Connect')
    await until(probe, '__h.code() === "482913"')
    const words = JSON.stringify('Something covers this menu: uncover it to see your code.')
    await probe('(__h.opened = [], window.open = (url) => (__h.opened.push(url), null), 0)')
    await probe(`(new MutationObserver(() => {
      if (__h.code() === "482913" && __h.backAt === undefined) __h.backAt = performance.now()
    }).observe(__h.menu(), { childList: true, subtree: true }), 0)`)
    const opened = () => probe<number>('__h.opened.length')
    const [, hide, show] = coverAfter
    // The words and the code differ in height, so the rows under them move: a press right after
    // the code comes back waits as after any move. A press the browser delivered late proves
    // nothing, and the next try counts.
    let timed = false
    for (let attempt = 0; attempt < 4 && !timed; attempt++) {
      await tab.evaluate(`{ ${hide} }`)
      await until(probe, `__h.code() === ${words}`)
      await probe('__h.backAt = undefined')
      const before = await opened()
      await tab.evaluate(`{ ${show} }`)
      await until(probe, '__h.code() === "482913"')
      await press(tab, probe, 'Open Polyfin to approve')
      await sleep(200)
      const { click, back } = await probe<{ click: number; back: number }>(
        '({ click: __h.clicks.at(-1), back: __h.backAt })',
      )
      timed = click > back && click - back < 400
      if (timed) assert.equal(await opened(), before, 'a press right after the code came back')
      await sleep(700)
    }
    assert.ok(timed, 'a press came right after the code')
    // Settled, the same press opens the approval page.
    const before = await opened()
    await press(tab, probe, 'Open Polyfin to approve')
    await until(probe, `__h.opened.length === ${before + 1}`)
    await tab.close()
  })
})
