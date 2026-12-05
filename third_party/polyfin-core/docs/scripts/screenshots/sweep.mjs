// Sweeps the admin app on the demo server of stage.mjs: every route of web/src/app/router.tsx, as
// the administrator, as a member and signed out, 1440 and 390 pixels wide, in English and German;
// then, as the administrator in every language and at four widths, a few states a visit never
// reaches (see `steps`). It fails with a list of what it found: a page that scrolls sideways or an
// element past its edge, text running out of its box, a console error but those expected, a
// serious or critical axe-core violation but those of axeAllowed, and a step's own check. See
// README.md.
import { mkdir, readFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { client, defaultChrome, log, members, repoDir, run, seed, startStage } from './stage.mjs'

const { values: options } = parseArgs({
  options: {
    polyfin: { type: 'string', default: process.env.POLYFIN_BIN ?? join(repoDir, 'bin/polyfin') },
    'database-url': { type: 'string', default: process.env.SCREENSHOTS_DATABASE_URL },
    database: { type: 'string', default: 'polyfin_sweep' },
    chrome: { type: 'string', default: process.env.CHROME_PATH ?? defaultChrome() },
    jobs: { type: 'string', default: '4' },
    shots: { type: 'string' },
    help: { type: 'boolean', default: false },
  },
})

if (options.help || !options['database-url']) {
  console.log(`Usage: node sweep.mjs --database-url <postgresql://user:password@host:port/postgres> [options]

  --database-url  A PostgreSQL server the tool may create and drop a database on
                  (or SCREENSHOTS_DATABASE_URL).
  --database      Name of the scratch database, dropped at the end (polyfin_sweep).
  --polyfin       Polyfin executable built with the admin app (bin/polyfin, or POLYFIN_BIN).
  --chrome        Chrome or Chromium executable (CHROME_PATH, else the usual install).
  --jobs          Pages swept at once (4).
  --shots         A folder to save a screenshot of each page with a finding to, its
                  elements outlined.`)
  process.exit(options.help ? 0 : 2)
}

const widths = [1440, 390]
const languages = ['en', 'de']
/** The languages and widths of the steps: every language, from the desktop to the phone. */
const stepLanguages = ['en', 'de', 'fr', 'es', 'it', 'pt-BR']
const stepWidths = [1440, 1024, 768, 390]
/**
 * The states a visit never reaches, each a page and what to do on it once it has settled. `act`,
 * given the page and the stage, returns findings when it cannot reach the state; `check`, run in
 * the page once it has settled again, findings of its own. The page's usual checks follow, on the
 * state. `widths` and `languages`, when set, the only widths of `stepWidths` and languages of
 * `stepLanguages` the step is taken at; `expected`, when set, tells the console errors the step
 * causes on purpose.
 */
const steps = [
  {
    // Home loaded anew, so that only the messages every page has are there: the menu reads none
    // of Settings' own, which download with its pages.
    name: 'phone menu',
    url: '/',
    widths: [390],
    async act(page) {
      const menu = await page.$('header button[aria-haspopup="dialog"]')
      if (!menu) return [{ kind: 'step', detail: 'no menu button' }]
      await menu.click()
      await page.waitForSelector('dialog[open] nav', { timeout: 3000 })
    },
    check: settingsGroupsShown,
  },
  {
    name: 'unsaved',
    url: '/settings/conversion',
    async act(page) {
      const input = await page.$(
        'main input[inputmode="numeric"]:not(:disabled), main input[type="number"]:not(:disabled)',
      )
      if (!input) return [{ kind: 'step', detail: 'no number field to change' }]
      const value = await input.evaluate((element) => element.value)
      await input.click({ count: 3 })
      await input.type(value === '2' ? '3' : '2')
    },
    check: saveReach,
  },
  {
    name: 'row menu',
    url: '/users',
    async act(page) {
      const more = await page.$('main button[aria-haspopup="menu"]')
      if (!more) return [{ kind: 'step', detail: 'no row menu to open' }]
      await more.click()
      await page.waitForSelector('[role="menu"]', { timeout: 3000 })
    },
  },
  {
    name: 'Add source',
    url: '/sources',
    async act(page) {
      // The one action of the page's head.
      const add = await page.$('main header button:not([aria-haspopup])')
      if (!add) return [{ kind: 'step', detail: 'no Add source button' }]
      await add.click()
      await page.waitForSelector('dialog[open]', { timeout: 3000 })
    },
  },
  {
    name: 'focus on another section',
    url: '/settings/conversion',
    async act(page) {
      // A key first, so that the focus shows as it does from the keyboard.
      await page.keyboard.press('Shift')
      const other = await page.$('main nav a[href]:not([aria-current])')
      if (!other) return [{ kind: 'step', detail: 'no section link besides the current one' }]
      await other.focus()
    },
  },
  {
    // A tab left open over an update: Statistics' file is gone when Health's tab leads there.
    // The error page shows in its place, under System's tabs, the shell around it, and its
    // details unfold.
    name: 'page file gone',
    url: '/system/health',
    async act(page) {
      // The tab reloaded for the update a moment ago, so main.tsx does not reload it again.
      await page.evaluate(() =>
        sessionStorage.setItem('polyfin.reloadedForUpdate', String(Date.now())),
      )
      const gone = (request) => {
        if (request.isInterceptResolutionHandled()) return
        if (goneFile.test(request.url())) void request.respond({ status: 404, body: '' })
        else void request.continue()
      }
      page.on('request', gone)
      // Without it, the browser's cache could serve the file, had an earlier step loaded it.
      await page.setCacheEnabled(false)
      await page.setRequestInterception(true)
      try {
        const tab = await page.$('main a[href="/admin/system/statistics"]')
        if (!tab) return [{ kind: 'step', detail: 'no Statistics tab on Health' }]
        await tab.click()
        const details = await page.waitForSelector('main [data-error-page] [aria-expanded]', {
          timeout: 5000,
        })
        await details.click()
      } finally {
        page.off('request', gone)
        await page.setRequestInterception(false)
        await page.setCacheEnabled(true)
      }
    },
    check: updatedPageShown,
    expected: (error) => goneFile.test(error.source) && /\b404\b/.test(error.text),
  },
  {
    // Edit the account on an Xtream account with its password alone, as its hint invites: it
    // saves, the server and the username kept. The demo account's own password, so that its lists
    // stay readable for the other pages; once is enough.
    name: 'Xtream password alone',
    url: '/sources',
    widths: [1440],
    languages: ['en'],
    async act(page, stage) {
      const opened = await page.evaluate(() => {
        const row = [...document.querySelectorAll('main a[href*="/sources/shared/"]')].find(
          (link) => link.textContent.includes('Coastline Plus'),
        )
        row?.click()
        return row !== undefined
      })
      if (!opened) return [{ kind: 'step', detail: 'no row for the Xtream account Coastline Plus' }]
      const more = await page.waitForSelector(
        'main button[aria-haspopup="menu"][aria-label*="Coastline Plus"]',
        { timeout: 5000 },
      )
      await more.click()
      // Its menu, the one the button controls (every menu of the page is there, hidden while
      // closed), starts with Edit. The menu and the dialog still move as they open: their buttons
      // are clicked in the page, which does not wait for them to settle.
      const menu = await more.evaluate((button) => button.getAttribute('aria-controls'))
      const edit = await page.waitForSelector(`[id="${menu}"]:not([hidden]) [role^="menuitem"]`, {
        timeout: 3000,
      })
      await edit.evaluate((item) => item.click())
      const password = await page.waitForSelector('dialog[open] input[type="password"]', {
        timeout: 3000,
      })
      await password.type(stage.demo.xtream.password)
      // The edit sends the name and the password alone: the server keeps the server and the
      // username.
      const saving = page.waitForRequest(
        (request) =>
          request.method() === 'PATCH' &&
          /\/admin\/api\/scopes\/shared\/iptv\/[^/]+$/.test(request.url()),
        { timeout: 5000 },
      )
      await page.$eval('dialog[open] button[type="submit"]', (save) => save.click())
      const body = JSON.parse((await saving).postData() ?? '{}')
      if (
        Object.keys(body).sort().join() !== 'name,password' ||
        body.password !== stage.demo.xtream.password
      ) {
        return [
          {
            kind: 'step',
            detail: `the edit sent ${Object.keys(body).sort().join(', ')}, not the name and the password alone`,
          },
        ]
      }
      // Saved, the dialog closes once the account is read again; refused, it stays with the error.
      await page.waitForFunction(
        () =>
          !document.querySelector('dialog[open]') ||
          document.querySelector('dialog[open] [role="alert"]'),
        { timeout: 20000 },
      )
      const refused = await page.evaluate(
        () => document.querySelector('dialog[open] [role="alert"]')?.textContent ?? null,
      )
      if (refused !== null) {
        return [{ kind: 'step', detail: `the password alone was not saved: ${refused}` }]
      }
    },
  },
]
/** Statistics' own file, which the step `page file gone` answers with a 404. */
const goneFile = /\/admin\/assets\/StatisticsRoute-[^/]+\.js$/
/**
 * The GETs of the admin API a page may send more than once while it loads, each with its reason:
 * `path` matches the address, without the server, query included. Keep it short: a page asks
 * each address once, its components sharing the answer.
 */
const repeatsAllowed = []
/** The member the sweep signs in as: Alex, whose tracking services are connected. */
const member = members[2]
/** The most addresses of one route the sweep visits, of those the pages link to. */
const perRoute = 40
/** axe-core, from this folder's package.json, run in each page once it has settled. */
const axeSource = await readFile(
  createRequire(import.meta.url).resolve('axe-core/axe.min.js'),
  'utf8',
)
/** The axe impacts that fail the sweep; the others are only counted. */
const axeFailing = ['serious', 'critical']
/**
 * The axe violations the sweep accepts, each with its reason: those of `rule` on an element
 * inside `within`, unless the element is a control or inside one, which must pass.
 */
const axeAllowed = [
  {
    rule: 'color-contrast',
    within: '[data-inactive]',
    reason:
      'the name, value or explanation of a disabled setting, dimmed as an inactive control, ' +
      'which WCAG 1.4.3 exempts; the links and buttons of its row keep their contrast',
  },
]

async function main() {
  const started = Date.now()
  const routes = await readRoutes()
  const stage = await startStage({
    polyfin: options.polyfin,
    chrome: options.chrome,
    databaseUrl: options['database-url'],
    database: options.database,
    logName: 'polyfin-sweep.log',
    rich: true,
  })
  log('Seeding the demo')
  const seeded = await seed(stage)
  const memberApi = client(stage.server.url)
  await memberApi.signIn(member)
  const roles = [
    { name: 'administrator', session: stage.api.session },
    { name: 'member', session: memberApi.session },
    { name: 'signed out', session: null },
  ]
  // The addresses of the routes without a parameter, or with optional ones left out, and those
  // the pages cannot link to: an open invite, titles' versions, which a search opens (a played
  // movie's, and a movie's and an episode's of two provider entries each), and an unknown page.
  // Signed out, also an invite that does not exist, whose 404 is expected: only then, as each
  // lookup counts against the address's sign-in attempts, which a dozen exhaust.
  const badInvite = '/invite/no-such-invite'
  const start = [
    ...routes
      .filter((route) => route.params.every((param) => param.endsWith('?')))
      .map((route) => route.example.replace(/\/:[^/]+\?/g, '')),
    `/invite/${seeded.invite}`,
    `/versions/${seeded.title}`,
    ...seeded.groupedTitles.map((id) => `/versions/${id}`),
    '/no-such-page',
  ]

  const sweep = new Sweep(stage, routes, badInvite)
  if (options.shots) await mkdir(options.shots, { recursive: true })

  // First each signed-in role at 1440 in English, following the links of each page to the routes
  // with a parameter; then every other case, on the addresses each found.
  log(`Sweeping ${routes.length} routes`)
  const [found, foundMember] = await Promise.all(
    roles.slice(0, 2).map((role) => sweep.visitAll(role, widths[0], languages[0], start, true)),
  )
  const reached = new Set([...found, ...foundMember].map((url) => sweep.route(url)?.path))
  const missed = routes.filter((route) => route.params.length > 0 && !reached.has(route.path))
  for (const route of missed) {
    sweep.add({
      role: 'administrator',
      width: widths[0],
      language: languages[0],
      url: `/${route.path}`,
      kind: 'route',
      detail: 'no page of the demo links to this route: give the demo something it shows',
    })
  }
  // Signed out, every address leads to the sign-in, but the invites: one of each route.
  const firstOf = new Map()
  for (const url of found)
    firstOf.set(sweep.route(url)?.path, firstOf.get(sweep.route(url)?.path) ?? url)
  const lists = {
    administrator: found,
    member: foundMember,
    'signed out': [...new Set([...start, badInvite, ...firstOf.values()])],
  }
  const cases = []
  for (const role of roles) {
    for (const width of widths) {
      for (const language of languages) {
        const first = width === widths[0] && language === languages[0]
        if (first && role.session) continue
        cases.push(() => sweep.visitAll(role, width, language, lists[role.name], false))
      }
    }
  }
  // Then the states, as the administrator, each step on its page anew.
  const stepCases = []
  for (const width of stepWidths) {
    for (const language of stepLanguages) {
      stepCases.push(() => sweep.visitSteps(roles[0], width, language))
    }
  }
  await pool([...cases, ...stepCases], Number(options.jobs))

  const minutes = ((Date.now() - started) / 60000).toFixed(1)
  log(`${sweep.visits} pages in ${minutes} minutes`)
  log(`axe: ${sweep.axeSummary()}`)
  if (sweep.findings.length === 0) {
    log('No finding')
    return
  }
  console.log(`\n${sweep.findings.length} findings:\n${sweep.report()}`)
  process.exitCode = 1
}

/** Runs the tasks, `jobs` at once. */
async function pool(tasks, jobs) {
  const queue = [...tasks]
  await Promise.all(
    Array.from({ length: jobs }, async () => {
      while (queue.length > 0) await queue.shift()()
    }),
  )
}

/**
 * The routes of the admin app, read from its router: each route's full path, from the paths of
 * the routes it is nested in, its parameters, and an address for one without any. The redirects
 * of addresses from before « Nuit » (`moved`) and the development gallery are left out.
 */
async function readRoutes() {
  const source = await readFile(join(repoDir, 'web/src/app/router.tsx'), 'utf8')
  const start = source.indexOf('createBrowserRouter(')
  const end = source.indexOf('{ basename:', start)
  if (start < 0 || end < 0) throw new Error('router.tsx: createBrowserRouter( not found')
  // The route objects, nested by their braces; comments and JSX hold none. An index route has
  // the path of the one it is in.
  const code = source.slice(start, end).replace(/\/\/.*$/gm, '')
  const stack = []
  const paths = new Set()
  const token = /[{}]|path:\s*'([^']*)'|index:\s*true/g
  for (const match of code.matchAll(token)) {
    if (match[0] === '{') stack.push(null)
    else if (match[0] === '}') stack.pop()
    else {
      if (match[1] !== undefined) stack[stack.length - 1] = match[1]
      paths.add(stack.filter((path) => path).join('/'))
    }
  }
  const routes = [...paths].map((path) => {
    const segments = path.split('/')
    const params = segments.filter((segment) => segment.startsWith(':') || segment === '*')
    const pattern = segments
      .map((segment) =>
        segment === '*'
          ? '(?:/.*)?'
          : segment.startsWith(':')
            ? segment.endsWith('?')
              ? '(?:/[^/]+)?'
              : '/[^/]+'
            : `/${segment.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`,
      )
      .join('')
    return {
      path,
      params,
      example: `/${path}`,
      regex: new RegExp(`^${pattern || '/'}$`),
      // The most specific route wins, as in the router: static segments first.
      rank: segments.filter((segment) => !segment.startsWith(':') && segment !== '*').length,
    }
  })
  if (routes.length < 20 || !routes.some((route) => route.path === 'settings/:section')) {
    throw new Error(`router.tsx: only ${routes.length} routes read; has its shape changed?`)
  }
  return routes.sort((a, b) => b.rank - a.rank || a.params.length - b.params.length)
}

class Sweep {
  constructor(stage, routes, badInvite) {
    this.stage = stage
    this.routes = routes
    this.badInvite = badInvite
    this.findings = []
    this.visits = 0
    /** The axe violations seen, by rule and impact: nodes, and those axeAllowed accepts. */
    this.axeCounts = new Map()
  }

  route(url) {
    return this.routes.find((route) => route.regex.test(url))
  }

  add(finding) {
    this.findings.push(finding)
  }

  /**
   * Visits the addresses as the role, at the width and in the language. Following links, it adds
   * those of the routes with a parameter the pages link to, perRoute of each at most, and
   * returns every address visited.
   */
  async visitAll(role, width, language, urls, follow) {
    const context = await this.stage.browser.createBrowserContext()
    try {
      const page = await this.newPage(context, role, width, language)
      const queue = [...urls]
      const seen = new Set(queue)
      const count = new Map()
      for (let index = 0; index < queue.length; index++) {
        const links = await this.visit(page, { role: role.name, width, language }, queue[index])
        if (!follow) continue
        for (const link of links) {
          const route = this.route(link)
          if (!route || route.params.length === 0 || seen.has(link)) continue
          if ((count.get(route.path) ?? 0) >= perRoute) continue
          count.set(route.path, (count.get(route.path) ?? 0) + 1)
          seen.add(link)
          queue.push(link)
        }
      }
      return queue
    } finally {
      await context.close()
    }
  }

  /** Takes each of `steps` as the role, at the width and in the language. */
  async visitSteps(role, width, language) {
    const context = await this.stage.browser.createBrowserContext()
    try {
      const page = await this.newPage(context, role, width, language)
      // Leaving a page with unsaved changes asks first.
      page.on('dialog', (dialog) => dialog.accept())
      for (const step of steps) {
        if (step.widths && !step.widths.includes(width)) continue
        if (step.languages && !step.languages.includes(language)) continue
        await this.visit(page, { role: role.name, width, language }, step.url, step)
      }
    } finally {
      await context.close()
    }
  }

  /** A page of the context as the role, at the width and in the language. */
  async newPage(context, role, width, language) {
    const page = await context.newPage()
    await page.setViewport({ width, height: width > 600 ? 900 : 844, deviceScaleFactor: 1 })
    await page.evaluateOnNewDocument((language) => {
      localStorage.setItem('polyfin.language', language)
      localStorage.setItem('polyfin.getStarted.dismissed', '1')
    }, language)
    if (role.session) {
      await page.setCookie({
        name: 'polyfin_session',
        value: role.session,
        domain: '127.0.0.1',
        path: '/admin',
        httpOnly: true,
        sameSite: 'Strict',
      })
    }
    return page
  }

  /**
   * Visits one address, adds what it finds, and returns the addresses of the app it links to.
   * With a step of `steps`, takes it once the page has settled, then measures the state.
   */
  async visit(page, where, url, step) {
    this.visits++
    const errors = []
    const onConsole = (message) => {
      if (message.type() !== 'error') return
      errors.push({ text: message.text(), source: message.location()?.url ?? '' })
    }
    const onError = (error) => errors.push({ text: `Uncaught ${error.message}`, source: '' })
    page.on('console', onConsole)
    page.on('pageerror', onError)
    const pending = new Set()
    // The admin API's GETs of the page loaded, not of the one before, until it settles.
    const sent = new Map()
    let counting = false
    // Only the page's own load counts: a step's navigations within the app, and what its changes
    // fetch again, come after the page settled.
    let settled = false
    const onNavigated = (frame) => {
      if (frame === page.mainFrame() && !settled) counting = true
    }
    const onRequest = (request) => {
      if (!['eventsource', 'websocket'].includes(request.resourceType())) pending.add(request)
      const address = request.url().replace(this.stage.server.url, '')
      if (
        counting &&
        request.method() === 'GET' &&
        ['fetch', 'xhr'].includes(request.resourceType()) &&
        address.startsWith('/admin/api/')
      ) {
        sent.set(address, (sent.get(address) ?? 0) + 1)
      }
    }
    const onDone = (request) => pending.delete(request)
    page.on('framenavigated', onNavigated)
    page.on('request', onRequest)
    page.on('requestfinished', onDone)
    page.on('requestfailed', onDone)
    let found = []
    let links = []
    try {
      await page.goto(`${this.stage.server.url}/admin${url}`, { waitUntil: 'load', timeout: 30000 })
      // Settled: no request under way for half a second, 10 seconds at most.
      const deadline = Date.now() + 10000
      let quietSince = Date.now()
      while (Date.now() < deadline) {
        if (pending.size > 0) quietSince = Date.now()
        else if (Date.now() - quietSince >= 500) break
        await new Promise((resolve) => setTimeout(resolve, 50))
      }
      counting = false
      settled = true
      await rest(page)
      if (step) {
        const failed = await step.act(page, this.stage)
        if (failed) found.push(...failed)
        // A moment for the change to start its transitions, which rest then waits for.
        await new Promise((resolve) => setTimeout(resolve, 100))
        await rest(page)
        if (step.check && !failed) found.push(...(await page.evaluate(step.check)))
      }
      const inspected = await page.evaluate(inspect, where.language)
      found.push(...inspected.found)
      links = inspected.links
      found.push(...(await this.axe(page)))
    } catch (error) {
      found = [
        { kind: 'page', detail: `${step ? 'step failed' : 'did not load'}: ${error.message}` },
      ]
    } finally {
      page.off('framenavigated', onNavigated)
      page.off('console', onConsole)
      page.off('pageerror', onError)
      page.off('request', onRequest)
      page.off('requestfinished', onDone)
      page.off('requestfailed', onDone)
    }
    for (const error of errors) {
      if (this.expected(where, url, error) || step?.expected?.(error)) continue
      found.push({
        kind: 'console',
        detail: `${error.text}${error.source ? ` (${error.source.replace(this.stage.server.url, '')})` : ''}`,
      })
    }
    for (const [address, times] of sent) {
      if (times < 2 || repeatsAllowed.some((allowed) => allowed.path.test(address))) continue
      found.push({ kind: 'requests', detail: `GET ${address} sent ${times} times while loading` })
    }
    // A step's findings are those of its state, named after it.
    const at = step ? `${url} (${step.name})` : url
    for (const finding of found) this.add({ ...where, url: at, ...finding })
    if (found.length > 0 && options.shots) await this.shoot(page, where, at, found)
    return links
  }

  /**
   * The console errors expected: signed out, the 401 of the session check; and the 404 of an
   * invite that does not exist. A step's own are its `expected`.
   */
  expected(where, url, error) {
    const source = error.source.replace(this.stage.server.url, '')
    if (
      where.role === 'signed out' &&
      source === '/admin/api/session' &&
      /\b401\b/.test(error.text)
    ) {
      return true
    }
    return (
      url === this.badInvite &&
      source.startsWith('/admin/api/invite/') &&
      /\b404\b/.test(error.text)
    )
  }

  /**
   * Runs axe-core in the page and counts what it finds; returns, as findings, the serious and
   * critical violations no entry of axeAllowed accepts.
   */
  async axe(page) {
    await page.evaluate(axeSource)
    const nodes = await page.evaluate(axeInPage, axeAllowed)
    const found = []
    for (const node of nodes) {
      const key = `${node.rule} (${node.impact})`
      const count = this.axeCounts.get(key) ?? { nodes: 0, allowed: 0 }
      count.nodes++
      if (node.allowed) count.allowed++
      this.axeCounts.set(key, count)
      if (node.allowed || !axeFailing.includes(node.impact)) continue
      found.push({
        kind: 'axe',
        detail: `${node.rule}, ${node.name}: ${node.message}`,
        path: node.path,
      })
    }
    return found
  }

  /** The axe counts, by rule and impact. */
  axeSummary() {
    if (this.axeCounts.size === 0) return 'no violation'
    return [...this.axeCounts.entries()]
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([key, count]) => `${key} ${count.nodes} nodes, ${count.allowed} allowed`)
      .join('; ')
  }

  async shoot(page, where, url, found) {
    const name =
      `${where.role}-${where.width}-${where.language}${url.replaceAll('/', '_')}`.replace(
        /[^a-zA-Z0-9_.-]/g,
        '-',
      )
    await page
      .evaluate(
        (paths) => {
          for (const path of paths) {
            const element = path && document.querySelector(path)
            if (element) element.style.outline = '2px solid #ff2d55'
          }
        },
        found.map((finding) => finding.path),
      )
      .catch(() => {})
    await page
      .screenshot({ path: join(options.shots, `${name}.png`), fullPage: true })
      .catch(() => {})
  }

  /** The findings, by page, then case. */
  report() {
    const byPage = new Map()
    for (const finding of this.findings) {
      const key = `${finding.url}  [${finding.role}, ${finding.width} px, ${finding.language}]`
      byPage.set(key, [...(byPage.get(key) ?? []), finding])
    }
    return [...byPage.entries()]
      .sort(([a], [b]) => a.localeCompare(b))
      .map(
        ([key, findings]) =>
          `${key}\n${findings.map((finding) => `  - ${finding.kind}: ${finding.detail}`).join('\n')}`,
      )
      .join('\n')
  }
}

/**
 * Waits for the page to be still: the fonts loaded, the entrances and transitions under way ended
 * (5 seconds at most), so boxes are measured where they rest. Mid-rise, a 1 px box reads 1.00003
 * px tall, and its text, left to screen readers, would count as seen. Endless ones (a spinner) are
 * not waited for.
 */
async function rest(page) {
  await page.evaluate(() => document.fonts.ready.then(() => undefined))
  await page.evaluate(() =>
    Promise.race([
      Promise.all(
        document
          .getAnimations()
          .filter((animation) => animation.effect?.getComputedTiming().endTime !== Infinity)
          .map((animation) => animation.finished.catch(() => undefined)),
      ),
      new Promise((resolve) => setTimeout(resolve, 5000)),
    ]).then(() => undefined),
  )
  await page.evaluate(
    () => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))),
  )
}

/**
 * Runs in the page with the phone menu open: Settings' sections show under their four group
 * headings, each with words and with links to its sections.
 */
function settingsGroupsShown() {
  const groups = [...document.querySelectorAll('dialog[open] nav [role="group"]')].filter(
    (group) =>
      document.getElementById(group.getAttribute('aria-labelledby'))?.textContent.trim() &&
      group.querySelector('a[href^="/admin/settings/"]'),
  )
  if (groups.length === 4) return []
  return [{ kind: 'step', detail: `${groups.length} of Settings' 4 group headings show` }]
}

/**
 * Runs in the page once a page's file failed to load: the error page says Polyfin was updated, in
 * the page's place with the top bar around it and System's tabs under its title, its details
 * unfolded.
 */
function updatedPageShown() {
  const found = []
  const error = document.querySelector('main [data-error-page]')
  if (!document.querySelector('[data-top-bar]')) {
    found.push({ kind: 'step', detail: 'the top bar is gone: the error took the whole window' })
  }
  if (error?.getAttribute('data-error-page') !== 'updated') {
    found.push({ kind: 'step', detail: 'no error page saying Polyfin was updated' })
  }
  if (!error?.querySelector('header a[href="/admin/system/health"]')) {
    found.push({ kind: 'step', detail: "System's tabs do not show under the error page's title" })
  }
  if (!error?.querySelector('pre')?.checkVisibility()) {
    found.push({ kind: 'step', detail: "the error page's details do not unfold" })
  }
  return found
}

/**
 * Runs in the page with unsaved changes: the Save button shows, lies inside its card, and takes a
 * click at its centre, rather than what paints over it. Save is scrolled to the middle of the
 * window first and measured there, in the window's coordinates; the phone's bar, fixed, stays in
 * view, unless an ancestor's transform holds it at its own foot.
 */
function saveReach() {
  const saves = [...document.querySelectorAll('button[type="submit"]')].filter(
    (button) => button.checkVisibility({ opacityProperty: true }) && !button.closest('[inert]'),
  )
  if (saves.length === 0) return [{ kind: 'step', detail: 'no Save button shows after a change' }]
  const found = []
  for (const button of saves) {
    button.scrollIntoView({ block: 'center' })
    const name = `"${button.innerText.trim()}"`
    const box = button.getBoundingClientRect()
    const card = button.parentElement.getBoundingClientRect()
    if (box.left < card.left - 1 || box.right > card.right + 1) {
      found.push({
        kind: 'step',
        detail: `${name} goes past its card: ${Math.round(box.left)} to ${Math.round(box.right)} px in ${Math.round(card.left)} to ${Math.round(card.right)}`,
      })
    }
    const x = box.left + box.width / 2
    const y = box.top + box.height / 2
    const hit = document.elementFromPoint(x, y)
    if (!button.contains(hit)) {
      const text = (hit?.innerText ?? '').trim().replace(/\s+/g, ' ').slice(0, 40)
      found.push({
        kind: 'step',
        detail: `${name} cannot be clicked: its centre (${Math.round(x)}, ${Math.round(y)}) in a ${innerWidth} × ${innerHeight} px window lands on <${hit?.tagName.toLowerCase() ?? 'nothing'}>${text ? ` "${text}"` : ''}`,
      })
    }
  }
  return found
}

/**
 * Runs in the page: what overflows, and the app's addresses the page links to. An element is
 * named by its tag, its text and the heading of its section; `path` is a selector for the shot.
 */
function inspect(language) {
  const found = []
  const root = document.documentElement
  const width = root.clientWidth
  if (root.lang !== language) {
    found.push({ kind: 'page', detail: `shown in ${root.lang || 'no language'}, not ${language}` })
  }
  const pathOf = (element) => {
    const parts = []
    for (let node = element; node && node !== document.body; node = node.parentElement) {
      const index = [...node.parentElement.children].indexOf(node) + 1
      parts.unshift(`${node.tagName.toLowerCase()}:nth-child(${index})`)
    }
    return `body > ${parts.join(' > ')}`
  }
  const nameOf = (element) => {
    const text = (element.innerText || element.getAttribute('aria-label') || '')
      .trim()
      .replace(/\s+/g, ' ')
    const section = element.closest('section, dialog, header, nav, aside')
    const heading = section?.querySelector('h1, h2, h3')?.textContent.trim()
    const tag = element.tagName.toLowerCase()
    return `<${tag}>${text ? ` "${text.length > 60 ? `${text.slice(0, 57)}…` : text}"` : ''}${heading ? ` in « ${heading} »` : ''}`
  }
  // Seen: neither hidden nor left to screen readers (a box of a pixel, as `sr-only` makes).
  const unseen = new Map()
  const forReaders = (element) => {
    if (!element || element === document.body) return false
    if (!unseen.has(element)) {
      const box = element.getBoundingClientRect()
      const absolute = getComputedStyle(element).position === 'absolute'
      unseen.set(
        element,
        (absolute && box.width <= 1 && box.height <= 1) || forReaders(element.parentElement),
      )
    }
    return unseen.get(element)
  }
  const shown = (element) =>
    element.checkVisibility({ opacityProperty: true, visibilityProperty: true }) &&
    !element.closest('[inert]') &&
    !forReaders(element)
  const clips = (style) =>
    ['hidden', 'clip', 'auto', 'scroll'].includes(style.overflowX) ||
    ['hidden', 'clip', 'auto', 'scroll'].includes(style.overflowY)

  if (root.scrollWidth > width + 1) {
    found.push({
      kind: 'overflow',
      detail: `the page scrolls sideways: ${root.scrollWidth} px for ${width}`,
    })
  }

  // Elements past the page's edge, but those a scrolling or clipping box keeps in.
  const past = []
  for (const element of document.body.querySelectorAll('*')) {
    const box = element.getBoundingClientRect()
    if (box.width === 0 || box.height === 0) continue
    if (box.right <= width + 1 && box.left >= -1) continue
    if (past.some((outer) => outer.contains(element)) || !shown(element)) continue
    let kept = false
    for (
      let parent = element.parentElement;
      parent && parent !== document.body;
      parent = parent.parentElement
    ) {
      const frame = parent.getBoundingClientRect()
      if (clips(getComputedStyle(parent)) && frame.right <= width + 1 && frame.left >= -1) {
        kept = true
        break
      }
    }
    if (kept) continue
    past.push(element)
    found.push({
      kind: 'edge',
      detail: `${nameOf(element)} goes past the page's edge: ${Math.round(box.left)} to ${Math.round(box.right)} px of ${width}`,
      path: pathOf(element),
    })
  }

  // Text out of its box: the nearest box that frames it, with a border, a background or its own
  // overflow, but text cut on purpose (an ellipsis, a line clamp) or in a box that scrolls.
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  const reported = new Set()
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!node.textContent.trim()) continue
    const element = node.parentElement
    if (!element || element.closest('script, style, noscript, template, select, textarea, svg'))
      continue
    if (!shown(element)) continue
    const range = document.createRange()
    range.selectNodeContents(node)
    const rects = [...range.getClientRects()].filter((rect) => rect.width > 0 && rect.height > 0)
    if (rects.length === 0) continue
    const text = {
      left: Math.min(...rects.map((rect) => rect.left)),
      right: Math.max(...rects.map((rect) => rect.right)),
      top: Math.min(...rects.map((rect) => rect.top)),
      bottom: Math.max(...rects.map((rect) => rect.bottom)),
    }
    let cut = false
    let frame = null
    for (let parent = element; parent && parent !== document.body; parent = parent.parentElement) {
      const style = getComputedStyle(parent)
      if (style.textOverflow === 'ellipsis' || style.webkitLineClamp !== 'none') cut = true
      const framed =
        parseFloat(style.borderTopWidth) > 0 ||
        parseFloat(style.borderLeftWidth) > 0 ||
        style.backgroundColor !== 'rgba(0, 0, 0, 0)' ||
        clips(style)
      if (framed) {
        frame = { element: parent, style }
        break
      }
    }
    if (!frame) continue
    const box = frame.element.getBoundingClientRect()
    const out =
      text.left < box.left - 1 ||
      text.right > box.right + 1 ||
      text.top < box.top - 1 ||
      text.bottom > box.bottom + 1
    if (!out) continue
    if (
      ['auto', 'scroll'].includes(frame.style.overflowX) ||
      ['auto', 'scroll'].includes(frame.style.overflowY)
    ) {
      continue
    }
    if (cut && clips(frame.style)) continue
    if (reported.has(frame.element)) continue
    reported.add(frame.element)
    const how = clips(frame.style) ? 'is cut off by' : 'runs out of'
    const snippet = node.textContent.trim().replace(/\s+/g, ' ')
    found.push({
      kind: 'text',
      detail: `"${snippet.length > 60 ? `${snippet.slice(0, 57)}…` : snippet}" ${how} ${nameOf(frame.element)}`,
      path: pathOf(frame.element),
    })
  }

  // The pages it links to, not the API's files it offers to download, nor the configure links,
  // which send the browser to the addon's own page.
  const links = [...document.querySelectorAll('a[href]')]
    .map((link) => new URL(link.href, location.href))
    .filter((link) => link.origin === location.origin && link.pathname.startsWith('/admin/'))
    .filter((link) => !link.pathname.startsWith('/admin/api/'))
    .filter((link) => !link.pathname.startsWith('/admin/configure/'))
    .map((link) => link.pathname.replace(/^\/admin/, '').replace(/\/$/, '') || '/')
  return { found, links: [...new Set(links)] }
}

/**
 * Runs in the page, once axe-core is in it: a node of each violation, named by its tag and text,
 * with its message and whether an entry of `allowed` accepts it. A control, or what is inside
 * one, is never accepted: only the text around it.
 */
async function axeInPage(allowed) {
  const result = await window.axe.run(document, { resultTypes: ['violations'] })
  const control =
    'a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), ' +
    'textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'
  return result.violations.flatMap((violation) =>
    violation.nodes.map((node) => {
      const path = node.target.length === 1 ? String(node.target[0]) : null
      const element = path ? document.querySelector(path) : null
      const text = (element?.innerText || element?.getAttribute('aria-label') || '')
        .trim()
        .replace(/\s+/g, ' ')
      const tag = element ? element.tagName.toLowerCase() : node.target.join(' ')
      const checks = [...node.any, ...node.all, ...node.none]
      return {
        rule: violation.id,
        impact: node.impact ?? violation.impact,
        name: `<${tag}>${text ? ` "${text.length > 60 ? `${text.slice(0, 57)}…` : text}"` : ''}`,
        message: checks.find((check) => check.message)?.message ?? violation.help,
        path,
        allowed: allowed.some(
          (entry) =>
            entry.rule === violation.id &&
            element?.closest(entry.within) &&
            !element.closest(control),
        ),
      }
    }),
  )
}

// Last, once the class above is defined.
await run(main)
