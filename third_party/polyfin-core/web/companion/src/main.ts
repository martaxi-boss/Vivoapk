// Polyfin Companion, the browser script Polyfin serves: on a title page of the five sites, it finds
// the title through the site's adapter, puts the badge next to it, and follows the site's
// client-side navigation. The server writes `polyfinServer` right above this code as it serves
// the script (see /companion/polyfin-companion.user.js in internal/server).
//
// A page's scripts can change the address and the page's data as its own navigation does: after
// the first page, the badge looks a new title up only when the user's own press or key came just
// before, or the browser says the user navigated (its back and forward buttons). Otherwise it
// waits, gray, for the menu to open. A page thus gets one lookup per page load and per press of
// the user's, as browsing does.
//
// It runs only where its manager keeps it apart from the page's own scripts, as the manager says
// (see apartFromPage in gm.ts). In the page's world, the page would reach its closed roots and
// every function it calls, the token passed to some: there it reads no sign-in, sends nothing,
// and shows instead of the badge a line that says why.

import { Badge, PageWorldNotice } from './badge.ts'
import { apartFromPage, managerInfo, managerStorage, managerTransport } from './gm.ts'
import { languageOf, translator, type Translate } from './i18n/index.ts'
import { Polyfin, type ServerConfig } from './polyfin.ts'
import { adapterFor } from './sites/index.ts'
import type { PageTitle, SiteAdapter } from './sites/types.ts'

declare const polyfinServer: unknown

/** How long a page may take to show data matching its address. */
const dataWait = 5000
/** How long the badge waits for its anchor before floating at the bottom right. */
const anchorWait = 3000
const step = 250
/** How long after the user's press or key a change of address counts as the user's. */
const inputWait = 10_000

function sleep(ms: number): Promise<void> {
  const { promise, resolve } = Promise.withResolvers<void>()
  setTimeout(resolve, ms)
  return promise
}

/** The server's own values, as it wrote them: the script does nothing without them. */
function serverConfig(): ServerConfig | undefined {
  if (typeof polyfinServer !== 'object' || polyfinServer === null) return undefined
  const { address, id, version } = polyfinServer as Record<string, unknown>
  if (typeof address !== 'string' || !/^https?:\/\/[^\s/]+(\/\S*)?$/.test(address)) return undefined
  if (typeof id !== 'string' || typeof version !== 'string') return undefined
  return { address: address.replace(/\/+$/, ''), id, version }
}

/** The browser's name, as the server's Devices list shows the script. */
function browserName(): string {
  const brands =
    (
      navigator as Navigator & { userAgentData?: { brands: { brand: string }[] } }
    ).userAgentData?.brands.map((b) => b.brand) ?? []
  if (brands.includes('Microsoft Edge')) return 'Edge'
  if (brands.includes('Brave')) return 'Brave'
  if (brands.includes('Opera')) return 'Opera'
  const agent = navigator.userAgent
  if (/Firefox\//.test(agent)) return 'Firefox'
  if (/Edg\//.test(agent)) return 'Edge'
  if (/Chrome\//.test(agent)) return 'Chrome'
  if (/Safari\//.test(agent)) return 'Safari'
  return 'Browser'
}

/** In the page's world: the line on the site's title pages, put back when the site redraws. */
function warnPageWorld(site: SiteAdapter, t: Translate): void {
  const notice = new PageWorldNotice(t)
  const show = () => {
    if (!site.match(new URL(location.href))) {
      notice.host.remove()
      return
    }
    const anchor = site.anchor(document)
    if (!notice.host.isConnected || (anchor && notice.host.hasAttribute('data-floating'))) {
      notice.place(anchor)
    }
  }
  show()
  setInterval(show, 500)
}

// The manager's account comes first: in the page's world, the script reads none of the server's
// values, which would pass through functions the page can replace.
const apart = apartFromPage(managerInfo())
const adapter = adapterFor(location.hostname)
const t = translator(languageOf(navigator.languages))

if (adapter && !apart && typeof polyfinServer === 'object') warnPageWorld(adapter, t)

const server = apart ? serverConfig() : undefined

if (server && adapter) {
  const polyfin = new Polyfin(server, managerTransport, managerStorage, browserName())
  let currentHref = ''
  let badge: Badge | undefined
  let run = 0
  /** When the user last pressed or typed, as the browser tells, not a script. */
  let inputAt = Number.NEGATIVE_INFINITY
  /** The path the latest input's lookup was for: one input, one title. */
  let inputPath: string | undefined

  /** The page's title once its data matches the address, polling for up to `dataWait`. */
  const waitForTitle = async (site: SiteAdapter, url: URL, mine: number) => {
    for (let waited = 0; waited <= dataWait; waited += step) {
      if (mine !== run) return null
      const title: PageTitle | null = site.extract(document, url)
      if (title) return title
      await sleep(step)
    }
    return null
  }

  const show = async (site: SiteAdapter, url: URL, mine: number, look: boolean) => {
    if (!site.match(url)) return
    const title = await waitForTitle(site, url, mine)
    if (!title || mine !== run) return
    let anchor = site.anchor(document)
    for (let waited = 0; !anchor && waited < anchorWait; waited += step) {
      await sleep(step)
      if (mine !== run) return
      anchor = site.anchor(document)
    }
    const shown = new Badge(title, polyfin, t)
    badge = shown
    shown.place(anchor)
    if (look) void shown.lookup()
  }

  /** Starts over when the address changed: drops the old badge and any lookup under way. */
  const check = () => {
    if (location.href === currentHref) return
    const first = currentHref === ''
    currentHref = location.href
    run += 1
    badge?.destroy()
    badge = undefined
    const url = new URL(currentHref)
    let look = first
    // A site may change the address twice for one press: the same path is the same title.
    if (
      !first &&
      performance.now() - inputAt < inputWait &&
      (inputPath === undefined || inputPath === url.pathname)
    ) {
      look = true
      inputPath = url.pathname
    }
    void show(adapter, url, run, look)
  }

  const input = (event: Event) => {
    if (!event.isTrusted) return
    inputAt = performance.now()
    inputPath = undefined
  }
  window.addEventListener('pointerdown', input, true)
  window.addEventListener('keydown', input, true)

  let restoring = false
  /** Puts the badge back when the site's framework redraws the part that held it. */
  const restore = () => {
    if (!badge || badge.host.isConnected || restoring) return
    restoring = true
    requestAnimationFrame(() => {
      restoring = false
      badge?.restore(adapter.anchor(document))
    })
  }

  check()
  const navigation = (window as Window & { navigation?: EventTarget }).navigation
  // The browser's back and forward buttons, of which the page sees no press.
  navigation?.addEventListener('navigate', (event) => {
    if ((event as Event & { userInitiated?: boolean }).userInitiated) input(event)
  })
  navigation?.addEventListener('navigatesuccess', check)
  window.addEventListener('popstate', check)
  // Where the Navigation API is missing, an address changed by pushState shows only here.
  setInterval(check, 500)
  new MutationObserver(check).observe(document.head, {
    childList: true,
    subtree: true,
    characterData: true,
  })
  new MutationObserver(restore).observe(document.body, { childList: true, subtree: true })
}
