// What the script asks of its userscript manager: requests to the Polyfin server, which the
// manager makes outside the page (no CORS, and plain HTTP from an HTTPS page), and the values the
// script keeps, in the manager's storage, never the page's. Each manager offers the GM.* functions
// of Greasemonkey 4; some older ones only GM_xmlhttpRequest. And where the manager runs the
// script: apart from the page's own scripts, or in the page's world (see apartFromPage).

interface ManagerResponse {
  status: number
  responseText: string
}

interface ManagerRequest {
  method: string
  url: string
  headers: Record<string, string>
  data?: string
  timeout: number
  /** Sends no cookie of the browser's: the token in the headers is the only credential. */
  anonymous: true
  onload: (response: ManagerResponse) => void
  onerror: () => void
  ontimeout: () => void
  onabort: () => void
}

interface Manager {
  xmlHttpRequest?: (details: ManagerRequest) => unknown
  getValue?: (key: string) => Promise<unknown>
  setValue?: (key: string, value: unknown) => Promise<void>
  deleteValue?: (key: string) => Promise<void>
  info?: ManagerInfo
}

/**
 * What a manager tells of itself and of the script, as Greasemonkey 4's GM.info, or GM_info. The
 * fields read here say where the script runs:
 * - Tampermonkey: `sandboxMode`, `raw` (the page's own world), `js` or `dom`;
 * - Violentmonkey: `injectInto`, `page` or `content`, as it runs the script;
 * - the Userscripts app: `script['inject-into']`, the header's value, which it follows;
 * - Greasemonkey 4 runs every script as a content script.
 */
interface ManagerInfo {
  scriptHandler?: unknown
  sandboxMode?: unknown
  injectInto?: unknown
  script?: Record<string, unknown>
}

declare const GM: Manager | undefined
declare const GM_info: ManagerInfo | undefined
declare const GM_xmlhttpRequest: ((details: ManagerRequest) => unknown) | undefined

/** A server's answer: its status and body. `status` 0 when nothing answered. */
export interface Answer {
  status: number
  text: string
}

export interface Request {
  method: string
  url: string
  headers: Record<string, string>
  body?: string
  timeout: number
}

/** Makes a request through the manager; resolves with status 0 when nothing answered. */
export type Transport = (request: Request) => Promise<Answer>

function manager(): Manager | undefined {
  return typeof GM === 'object' && GM !== null ? GM : undefined
}

function requester(): ((details: ManagerRequest) => unknown) | undefined {
  const own = manager()?.xmlHttpRequest
  if (own) return (details) => own.call(manager(), details)
  return typeof GM_xmlhttpRequest === 'function' ? GM_xmlhttpRequest : undefined
}

/** The manager's account of itself, undefined when it gives none. */
export function managerInfo(): unknown {
  if (typeof GM_info === 'object' && GM_info !== null) return GM_info
  return manager()?.info
}

/**
 * Whether the manager runs the script apart from the page's scripts, as its own account of itself
 * says: in the page's world, the page reaches everything the script holds and calls (its closed
 * roots, its listeners, the functions it passes the token to). A manager this does not know, or
 * no account at all, counts as the page's world.
 *
 * Tampermonkey's `dom` is the only mode taken: its `js` is a world of its own in Firefox only, and
 * which browser this is, the page tells in the page's world.
 */
export function apartFromPage(info: unknown): boolean {
  if (typeof info !== 'object' || info === null) return false
  const { scriptHandler, sandboxMode, injectInto, script } = info as ManagerInfo
  switch (scriptHandler) {
    case 'Tampermonkey':
      return sandboxMode === 'dom'
    case 'Violentmonkey':
      return injectInto === 'content'
    case 'Userscripts':
      return typeof script === 'object' && script !== null && script['inject-into'] === 'content'
    case 'Greasemonkey':
      return true
    default:
      return false
  }
}

export const managerTransport: Transport = (request) => {
  const { promise, resolve } = Promise.withResolvers<Answer>()
  const failed = () => resolve({ status: 0, text: '' })
  const send = requester()
  if (!send) {
    failed()
    return promise
  }
  send({
    method: request.method,
    url: request.url,
    headers: request.headers,
    data: request.body,
    timeout: request.timeout,
    anonymous: true,
    onload: (response) => resolve({ status: response.status, text: response.responseText ?? '' }),
    onerror: failed,
    ontimeout: failed,
    onabort: failed,
  })
  return promise
}

/** The values the script keeps, in the manager's storage. */
export interface Storage {
  get(key: string): Promise<unknown>
  set(key: string, value: unknown): Promise<void>
  remove(key: string): Promise<void>
}

export const managerStorage: Storage = {
  async get(key) {
    return manager()?.getValue?.(key)
  },
  async set(key, value) {
    await manager()?.setValue?.(key, value)
  },
  async remove(key) {
    await manager()?.deleteValue?.(key)
  },
}
