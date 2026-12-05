// What the badge asks of Polyfin: the account the script keeps in the manager's storage, the
// lookup of the page's title, the menu's actions, and the sign-in with Quick Connect. The token
// stays here and in the manager's storage: never in the page's storage, globals or attributes.

import { ApiError, PolyfinApi, type ErrorCode } from './api.ts'
import {
  devices,
  foundItem,
  isOnWatchlist,
  pickItem,
  type DeviceInfo,
  type FoundItem,
} from './convert.ts'
import type { Storage, Transport } from './gm.ts'
import type { PageTitle } from './sites/types.ts'

/** The server the script was installed from, as it wrote itself into the script it served. */
export interface ServerConfig {
  /** Its address, without a trailing slash. */
  address: string
  id: string
  /** The script's version. */
  version: string
}

interface Account {
  serverId: string
  userId: string
  userName: string
  token: string
}

export type Failure = ErrorCode | 'signedOut' | 'quickConnectOff'

export type Result<T> = { ok: true; value: T } | { ok: false; error: Failure }

export type LookupAnswer =
  | { state: 'found'; item: FoundItem }
  | { state: 'missing' }
  /** A Trakt page, on a server without a Trakt app to tell which title its slug names. */
  | { state: 'traktOff' }

export interface PlaylistInfo {
  id: string
  name: string
}

export interface QuickConnectCode {
  code: string
  expiresAt: number
}

export type QuickConnectState = 'waiting' | 'signedIn' | 'expired'

/** Polyfin keeps a Quick Connect code for 10 minutes. */
const quickConnectLife = 10 * 60_000

function isAccount(value: unknown): value is Account {
  if (typeof value !== 'object' || value === null) return false
  const account = value as Record<string, unknown>
  return ['serverId', 'userId', 'userName', 'token'].every(
    (key) => typeof account[key] === 'string' && account[key] !== '',
  )
}

function failure(error: unknown): { ok: false; error: Failure } {
  if (error instanceof ApiError) return { ok: false, error: error.code }
  console.error('Polyfin Companion:', error)
  return { ok: false, error: 'server' }
}

export class Polyfin {
  readonly server: ServerConfig
  readonly #transport: Transport
  readonly #storage: Storage
  readonly #device: string
  #pending: { secret: string; code: string; expiresAt: number } | undefined

  /** `device` names the browser, as the server's Devices list shows the script. */
  constructor(server: ServerConfig, transport: Transport, storage: Storage, device: string) {
    this.server = server
    this.#transport = transport
    this.#storage = storage
    this.#device = device
  }

  /** The identifier the server knows this browser's script by, made once. */
  async #deviceId(): Promise<string> {
    const kept = await this.#storage.get('deviceId')
    if (typeof kept === 'string' && /^[0-9a-f]{32}$/.test(kept)) return kept
    const made = Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
      byte.toString(16).padStart(2, '0'),
    ).join('')
    await this.#storage.set('deviceId', made)
    return made
  }

  async #api(token?: string): Promise<PolyfinApi> {
    const identity = {
      device: this.#device,
      deviceId: await this.#deviceId(),
      version: this.server.version,
    }
    return new PolyfinApi(this.server.address, identity, this.#transport, token)
  }

  /** The account signed in to this server, if any: another tab may have signed in or out. */
  async #account(): Promise<Account | undefined> {
    const kept = await this.#storage.get('account')
    return isAccount(kept) && kept.serverId === this.server.id ? kept : undefined
  }

  /** The name of the user signed in, or undefined when signed out. */
  async userName(): Promise<string | undefined> {
    return (await this.#account())?.userName
  }

  /** Runs `call` as the user signed in. A 401 ends the sign-in: the server signed the device out. */
  async #signedIn<T>(call: (api: PolyfinApi, account: Account) => Promise<T>): Promise<Result<T>> {
    const account = await this.#account()
    if (!account) return { ok: false, error: 'signedOut' }
    try {
      return { ok: true, value: await call(await this.#api(account.token), account) }
    } catch (error) {
      if (error instanceof ApiError && error.code === 'expired') {
        await this.#storage.remove('account')
      }
      return failure(error)
    }
  }

  // The page's title.

  lookup(title: PageTitle): Promise<Result<LookupAnswer>> {
    return this.#signedIn(async (api, account): Promise<LookupAnswer> => {
      const result = await api.findTitles(account.userId, title.kind, title.ids)
      const item = pickItem(result.Items ?? [], title.ids)
      if (item) {
        let onWatchlist = false
        try {
          onWatchlist = isOnWatchlist(item, await api.watchlist())
        } catch (error) {
          // A server without the Watchlist route still shows the title.
          if (error instanceof ApiError && error.code === 'expired') throw error
        }
        return { state: 'found', item: foundItem(item, onWatchlist) }
      }
      return result.TraktLookup === false ? { state: 'traktOff' } : { state: 'missing' }
    })
  }

  // The menu's actions.

  favorite(itemId: string, on: boolean): Promise<Result<boolean>> {
    return this.#signedIn((api, account) => api.setFavorite(account.userId, itemId, on))
  }

  watchlist(itemId: string, on: boolean): Promise<Result<boolean>> {
    return this.#signedIn(async (api) => {
      await api.setWatchlist(itemId, on)
      return on
    })
  }

  playlists(): Promise<Result<PlaylistInfo[]>> {
    return this.#signedIn(async (api, account) =>
      (await api.playlists(account.userId)).map((item) => ({ id: item.Id, name: item.Name })),
    )
  }

  addToPlaylist(playlistId: string, itemId: string): Promise<Result<null>> {
    return this.#signedIn(async (api, account) => {
      await api.addToPlaylist(account.userId, playlistId, itemId)
      return null
    })
  }

  newPlaylist(name: string, itemId: string): Promise<Result<PlaylistInfo>> {
    return this.#signedIn(async (api, account) => {
      const trimmed = name.trim()
      return { id: await api.createPlaylist(account.userId, trimmed, itemId), name: trimmed }
    })
  }

  devices(): Promise<Result<DeviceInfo[]>> {
    return this.#signedIn(async (api, account) =>
      devices(await api.sessions(account.userId), await this.#deviceId()),
    )
  }

  /** Plays the title on a device: where the user stopped, a series at its Next Up episode. */
  play(item: FoundItem, sessionId: string): Promise<Result<null>> {
    return this.#signedIn(async (api, account) => {
      let target = item.id
      let ticks = item.resumeTicks
      if (item.type === 'Series') {
        // Sessions only expand playlists: a series plays its Next Up episode, else its first.
        const episode = await api.episodeToPlay(account.userId, item.id)
        if (!episode) throw new ApiError('notFound', 404)
        target = episode.Id
        ticks = episode.UserData?.PlaybackPositionTicks ?? 0
      }
      await api.play(sessionId, target, ticks)
      return null
    })
  }

  prepare(itemId: string): Promise<Result<'queued' | 'ready'>> {
    return this.#signedIn((api) => api.prepare(itemId))
  }

  // Polyfin's own pages, which the menu opens in a tab.

  itemPage(itemId: string): string {
    const query = new URLSearchParams({ id: itemId, serverId: this.server.id })
    return `${this.server.address}/web/#/details?${query}`
  }

  searchPage(text: string): string {
    return `${this.server.address}/web/#/search?${new URLSearchParams({ query: text })}`
  }

  /** The admin app's page that approves a code: it shows the request, then asks for the code. */
  approvalPage(code: string): string {
    return `${this.server.address}/admin/me/quick-connect?${new URLSearchParams({ code })}`
  }

  // Signing in, with Quick Connect only: a password is never typed on a site's page.

  /** Asks the server for a code to approve in Polyfin. */
  async quickConnectStart(): Promise<Result<QuickConnectCode>> {
    this.#pending = undefined
    try {
      const api = await this.#api()
      if (!(await api.quickConnectEnabled())) return { ok: false, error: 'quickConnectOff' }
      const started = await api.quickConnectInitiate()
      const pending = {
        secret: started.Secret,
        code: started.Code,
        expiresAt: Date.now() + quickConnectLife,
      }
      this.#pending = pending
      return { ok: true, value: { code: pending.code, expiresAt: pending.expiresAt } }
    } catch (error) {
      return failure(error)
    }
  }

  /** Whether the code was approved yet: once it is, signs in with it and keeps the account. */
  async quickConnectPoll(): Promise<Result<QuickConnectState>> {
    const pending = this.#pending
    if (!pending || Date.now() > pending.expiresAt) {
      this.#pending = undefined
      return { ok: true, value: 'expired' }
    }
    try {
      const api = await this.#api()
      const state = await api.quickConnectState(pending.secret)
      if (!state.Authenticated) return { ok: true, value: 'waiting' }
      const result = await api.authenticateWithQuickConnect(pending.secret)
      this.#pending = undefined
      const account: Account = {
        serverId: this.server.id,
        userId: result.User.Id,
        userName: result.User.Name,
        token: result.AccessToken,
      }
      await this.#storage.set('account', account)
      return { ok: true, value: 'signedIn' }
    } catch (error) {
      if (error instanceof ApiError && (error.code === 'notFound' || error.code === 'expired')) {
        // The code ended, was withdrawn, or Quick Connect was turned off meanwhile.
        this.#pending = undefined
        if (error.code === 'expired') return { ok: false, error: 'quickConnectOff' }
        return { ok: true, value: 'expired' }
      }
      return failure(error)
    }
  }

  quickConnectCancel(): void {
    this.#pending = undefined
  }

  /** Signs out: on the server when it answers, here in any case. */
  async signOut(): Promise<void> {
    const account = await this.#account()
    if (account) {
      try {
        await (await this.#api(account.token)).logout()
      } catch {
        // Signed out here even when the server does not answer.
      }
    }
    await this.#storage.remove('account')
  }
}
