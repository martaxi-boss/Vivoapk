// A headless Chrome driven over the DevTools protocol, for the tests that need a real browser: a
// test page served at its real address, the page's own scripts in the main world, and the script
// in an isolated world, as a manager's content world runs it.

import { spawn, type ChildProcess } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdtemp, readFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as sleep } from 'node:timers/promises'

/** The protocol's messages, untyped JSON as the tests read them. */
type Message = any

type Listener = (method: string, params: Message, sessionId: string | undefined) => void

/** How long a command or an awaited event may take: a browser that stops answering, or a
 * navigation it never hands over, fails the test at once instead of hanging the run. */
const deadline = 15_000

function within<T>(promise: Promise<T>, what: string): Promise<T> {
  const late = Promise.withResolvers<never>()
  const failure = new Error(`${what}: nothing in ${deadline} ms`)
  const timer = setTimeout(() => late.reject(failure), deadline)
  return Promise.race([promise, late.promise]).finally(() => clearTimeout(timer))
}

/** How long Chrome may take to exit once asked, then once killed. */
const exitWait = 5_000

/** Ends Chrome and waits, bounded, until it exits: asked to quit, then killed if it lingers. */
async function stop(child: ChildProcess): Promise<void> {
  if (child.exitCode !== null || child.signalCode !== null) return
  const exited = Promise.withResolvers<void>()
  child.once('exit', () => exited.resolve())
  child.kill()
  const killer = setTimeout(() => child.kill('SIGKILL'), exitWait)
  const limit = setTimeout(() => exited.resolve(), 2 * exitWait)
  await exited.promise
  clearTimeout(killer)
  clearTimeout(limit)
}

/**
 * Removes Chrome's temporary profile. Chrome's helper processes may still write into it for a
 * moment after the browser exits, so the removal retries; a folder that stays anyway is only a
 * temporary one, and does not fail the tests.
 */
async function removeProfile(profile: string): Promise<void> {
  try {
    await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 })
  } catch (error) {
    console.warn(`Chrome's temporary profile stays at ${profile}:`, error)
  }
}

/** Chrome: CHROME_PATH, else the usual install; undefined when there is none. */
export function chromePath(): string | undefined {
  if (process.env.CHROME_PATH) return process.env.CHROME_PATH
  const candidates: Record<string, string[]> = {
    darwin: [
      '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
      '/Applications/Chromium.app/Contents/MacOS/Chromium',
    ],
    linux: ['/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser'],
    win32: ['C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'],
  }
  return candidates[process.platform]?.find((path) => existsSync(path))
}

export class Chrome {
  readonly #child: ChildProcess
  readonly #profile: string
  readonly #socket: WebSocket
  /** The calls waiting for their answer, by id. */
  readonly #pending = new Map<number, PromiseWithResolvers<Message>>()
  readonly #listeners = new Set<Listener>()
  #id = 0

  private constructor(child: ChildProcess, profile: string, socket: WebSocket) {
    this.#child = child
    this.#profile = profile
    this.#socket = socket
    socket.addEventListener('message', (event) => {
      const message = JSON.parse(String(event.data)) as Message
      if (message.id === undefined) {
        const { method, params, sessionId } = message
        for (const listener of this.#listeners) listener(method, params, sessionId)
        return
      }
      const call = this.#pending.get(message.id)
      this.#pending.delete(message.id)
      const { error } = message
      if (error) call?.reject(new Error(`${error.message} (${error.code})`))
      else call?.resolve(message.result)
    })
  }

  static async launch(path: string): Promise<Chrome> {
    const profile = await mkdtemp(join(tmpdir(), 'polyfin-companion-'))
    const args = [
      '--headless=new',
      '--remote-debugging-port=0',
      `--user-data-dir=${profile}`,
      '--no-first-run',
      '--no-default-browser-check',
      '--disable-background-networking',
      // No name resolves: the pages are the tests' own, so a request they miss fails at once
      // instead of reaching the real site.
      '--host-resolver-rules=MAP * ~NOTFOUND',
      // The profile's keys from a stand-in store, not the system's: on macOS, Chrome for Testing
      // otherwise waits on the keychain before its first request, which never comes.
      '--use-mock-keychain',
      // A tab draws and answers input at once, as one in front: headless Chrome may otherwise
      // hold its frames back, and the tests time presses against the menu's changes.
      '--disable-background-timer-throttling',
      '--disable-backgrounding-occluded-windows',
      '--disable-renderer-backgrounding',
      'about:blank',
    ]
    // On Linux, Chrome's sandbox needs user namespaces, which Ubuntu 24.04 (CI's runners) and
    // containers restrict; the pages it opens here are the tests' own.
    if (process.platform === 'linux') args.unshift('--no-sandbox')
    const child = spawn(path, args, { stdio: 'ignore' })
    const portFile = join(profile, 'DevToolsActivePort')
    let lines: string[] = []
    for (let waited = 0; lines.length < 2 || !lines[1]; waited += 50) {
      if (waited > 20_000 || child.exitCode !== null) {
        await stop(child)
        await removeProfile(profile)
        throw new Error(`Chrome did not start: ${path}`)
      }
      await sleep(50)
      if (existsSync(portFile)) lines = (await readFile(portFile, 'utf8')).split('\n')
    }
    const socket = new WebSocket(`ws://127.0.0.1:${lines[0]}${lines[1]}`)
    const opened = Promise.withResolvers<unknown>()
    socket.addEventListener('open', opened.resolve, { once: true })
    socket.addEventListener('error', opened.reject, { once: true })
    await opened.promise
    return new Chrome(child, profile, socket)
  }

  send(method: string, params: object = {}, sessionId?: string): Promise<Message> {
    const id = ++this.#id
    const call = Promise.withResolvers<Message>()
    this.#pending.set(id, call)
    this.#socket.send(JSON.stringify({ id, method, params, sessionId }))
    return within(call.promise, method)
  }

  on(listener: Listener): () => void {
    this.#listeners.add(listener)
    return () => this.#listeners.delete(listener)
  }

  /** A new tab on `url`, whose answers are `pages`' (every other request fails), with `init`
   * run in the main world before the page's own scripts. */
  async open(url: string, pages: Record<string, string>, init?: string): Promise<Tab> {
    const { targetId } = await this.send('Target.createTarget', { url: 'about:blank' })
    const { sessionId } = await this.send('Target.attachToTarget', { targetId, flatten: true })
    const tab = new Tab(this, sessionId, targetId)
    this.on((method, params, from) => {
      if (from !== sessionId || method !== 'Fetch.requestPaused') return
      const body = pages[params.request.url]
      const answer =
        body === undefined
          ? tab.send('Fetch.failRequest', { requestId: params.requestId, errorReason: 'Failed' })
          : tab.send('Fetch.fulfillRequest', {
              requestId: params.requestId,
              responseCode: 200,
              responseHeaders: [{ name: 'Content-Type', value: 'text/html; charset=utf-8' }],
              body: Buffer.from(body).toString('base64'),
            })
      answer.catch(() => {})
    })
    await tab.send('Fetch.enable', { patterns: [{ urlPattern: '*' }] })
    await tab.send('Page.enable')
    await tab.send('Page.bringToFront')
    await tab.send('Emulation.setFocusEmulationEnabled', { enabled: true })
    await tab.send('Emulation.setDeviceMetricsOverride', {
      width: 1440,
      height: 900,
      deviceScaleFactor: 1,
      mobile: false,
    })
    if (init) await tab.send('Page.addScriptToEvaluateOnNewDocument', { source: init })
    const loaded = tab.event('Page.loadEventFired')
    await tab.send('Page.navigate', { url })
    await loaded
    return tab
  }

  async close(): Promise<void> {
    this.#socket.close()
    await stop(this.#child)
    await removeProfile(this.#profile)
  }
}

export class Tab {
  readonly #chrome: Chrome
  readonly #sessionId: string
  readonly #targetId: string

  constructor(chrome: Chrome, sessionId: string, targetId: string) {
    this.#chrome = chrome
    this.#sessionId = sessionId
    this.#targetId = targetId
  }

  send(method: string, params: object = {}): Promise<Message> {
    return this.#chrome.send(method, params, this.#sessionId)
  }

  /** The next `method` event of this tab. */
  event(method: string): Promise<Message> {
    const { promise, resolve } = Promise.withResolvers<Message>()
    const off = this.#chrome.on((name, params, from) => {
      if (from !== this.#sessionId || name !== method) return
      off()
      resolve(params)
    })
    return within(promise, method)
  }

  /** A new isolated world on the page, as a manager's content world. */
  async world(): Promise<number> {
    const { frameTree } = await this.send('Page.getFrameTree')
    const { executionContextId } = await this.send('Page.createIsolatedWorld', {
      frameId: frameTree.frame.id,
      worldName: 'userscript',
    })
    return executionContextId
  }

  /** The value of `expression`, in the page's world or in the world `contextId`. */
  async evaluate<T = Message>(expression: string, contextId?: number): Promise<T> {
    const { result, exceptionDetails } = await this.send('Runtime.evaluate', {
      expression,
      contextId,
      awaitPromise: true,
      returnByValue: true,
    })
    if (exceptionDetails) {
      throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text)
    }
    return result.value as T
  }

  /** A press and release of the mouse's main button at (x, y), as the user's own. */
  async click(x: number, y: number): Promise<void> {
    await this.send('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y })
    for (const type of ['mousePressed', 'mouseReleased']) {
      await this.send('Input.dispatchMouseEvent', { type, x, y, button: 'left', clickCount: 1 })
    }
  }

  /** A press of Shift, as the user's own: input that does nothing on the page. */
  async key(): Promise<void> {
    for (const type of ['rawKeyDown', 'keyUp']) {
      await this.send('Input.dispatchKeyEvent', { type, key: 'Shift', code: 'ShiftLeft' })
    }
  }

  async close(): Promise<void> {
    await this.#chrome.send('Target.closeTarget', { targetId: this.#targetId })
  }
}
