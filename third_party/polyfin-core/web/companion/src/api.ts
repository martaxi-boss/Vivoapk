// A client of the Polyfin server's Jellyfin API, for the badge: typed calls, each building its own
// address from checked values, through the userscript manager (see gm.ts). It holds no state but
// the address, the token and how the script names itself, so tests run it against a stub.

import type { Answer, Transport } from './gm.ts'

/** Why a call failed, as the badge tells it. */
export type ErrorCode =
  'unreachable' | 'expired' | 'refused' | 'notFound' | 'badRequest' | 'tooMany' | 'server'

export class ApiError extends Error {
  readonly code: ErrorCode
  readonly status: number

  constructor(code: ErrorCode, status: number) {
    super(`${code} (${status})`)
    this.code = code
    this.status = status
  }
}

export interface Identity {
  /** The browser, as the server's Devices list shows it. */
  device: string
  /** A random identifier, made once. */
  deviceId: string
  version: string
}

// What the server answers, the fields used only.

export interface UserDto {
  Id: string
  Name: string
}

export interface AuthenticationResult {
  AccessToken: string
  ServerId?: string
  User: UserDto
}

export interface UserData {
  IsFavorite?: boolean
  PlaybackPositionTicks?: number
}

export interface ItemDto {
  Id: string
  ServerId?: string
  Name: string
  Type: string
  ProductionYear?: number
  SeriesId?: string
  SeriesName?: string
  ParentIndexNumber?: number
  IndexNumber?: number
  ProviderIds?: Record<string, string>
  UserData?: UserData
}

/**
 * A listing. `TraktLookup` is false on a lookup by a `trakt.` value when the server has no Trakt
 * app to tell which title the slug names.
 */
export interface QueryResult<T> {
  Items: T[]
  TraktLookup?: boolean
}

export interface SessionDto {
  Id: string
  Client?: string
  DeviceId?: string
  DeviceName?: string
  SupportsMediaControl?: boolean
}

export interface WatchlistDto {
  Items: { Id: string; SeriesId?: string }[]
}

export interface QuickConnectResult {
  Code: string
  Secret: string
  Authenticated: boolean
}

type Query = Record<string, string | number | boolean | undefined>

const titleTypes = { movie: 'Movie', series: 'Series', episode: 'Episode' } as const

/** How long a call waits; a lookup may wait for Trakt, the addons and TMDB. */
const callTimeout = 20_000
const lookupTimeout = 45_000

export class PolyfinApi {
  readonly base: string
  readonly #identity: Identity
  readonly #token: string | undefined
  readonly #transport: Transport

  /** `base` is the server's address, without a trailing slash. */
  constructor(base: string, identity: Identity, transport: Transport, token?: string) {
    this.base = base
    this.#identity = identity
    this.#transport = transport
    this.#token = token
  }

  /** The `Authorization` header Jellyfin apps send (MediaBrowser scheme). */
  authorization(): string {
    const quote = (value: string) => `"${encodeURIComponent(value)}"`
    const parts = [
      `Client=${quote('Polyfin Companion')}`,
      `Device=${quote(this.#identity.device)}`,
      `DeviceId=${quote(this.#identity.deviceId)}`,
      `Version=${quote(this.#identity.version)}`,
    ]
    if (this.#token) parts.push(`Token=${quote(this.#token)}`)
    return `MediaBrowser ${parts.join(', ')}`
  }

  url(path: string, query: Query = {}): string {
    const params = new URLSearchParams()
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined) params.set(key, String(value))
    }
    const search = params.toString()
    return `${this.base}${path}${search ? `?${search}` : ''}`
  }

  async #send(
    method: string,
    path: string,
    query?: Query,
    body?: unknown,
    timeout = callTimeout,
  ): Promise<Answer> {
    const headers: Record<string, string> = {
      Accept: 'application/json',
      Authorization: this.authorization(),
    }
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    const answer = await this.#transport({
      method,
      url: this.url(path, query),
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      timeout,
    })
    if (answer.status >= 200 && answer.status < 300) return answer
    throw errorFor(answer.status)
  }

  async #json<T>(
    method: string,
    path: string,
    query?: Query,
    body?: unknown,
    timeout?: number,
  ): Promise<T> {
    const answer = await this.#send(method, path, query, body, timeout)
    try {
      return JSON.parse(answer.text) as T
    } catch {
      throw new ApiError('server', answer.status)
    }
  }

  async #status(method: string, path: string, query?: Query, body?: unknown): Promise<number> {
    return (await this.#send(method, path, query, body)).status
  }

  // Signing in and out, with Quick Connect only: no password is ever typed on a site's page.

  quickConnectEnabled(): Promise<boolean> {
    return this.#json('GET', '/QuickConnect/Enabled')
  }

  quickConnectInitiate(): Promise<QuickConnectResult> {
    return this.#json('POST', '/QuickConnect/Initiate')
  }

  quickConnectState(secret: string): Promise<QuickConnectResult> {
    return this.#json('GET', '/QuickConnect/Connect', { secret })
  }

  authenticateWithQuickConnect(secret: string): Promise<AuthenticationResult> {
    return this.#json('POST', '/Users/AuthenticateWithQuickConnect', undefined, { Secret: secret })
  }

  async logout(): Promise<void> {
    await this.#status('POST', '/Sessions/Logout')
  }

  // Titles.

  /** The titles the provider values name, of one kind, within the user's reach. */
  findTitles(
    userId: string,
    kind: keyof typeof titleTypes,
    values: readonly string[],
  ): Promise<QueryResult<ItemDto>> {
    return this.#json(
      'GET',
      `/Users/${encodeURIComponent(userId)}/Items`,
      {
        Recursive: true,
        IncludeItemTypes: titleTypes[kind],
        AnyProviderIdEquals: values.join(','),
        Fields: 'ProviderIds,ProductionYear',
        EnableUserData: true,
        Limit: 10,
      },
      undefined,
      lookupTimeout,
    )
  }

  async setFavorite(userId: string, itemId: string, on: boolean): Promise<boolean> {
    const data = await this.#json<UserData>(
      on ? 'POST' : 'DELETE',
      `/UserFavoriteItems/${encodeURIComponent(itemId)}`,
      { userId },
    )
    return data.IsFavorite === true
  }

  watchlist(): Promise<WatchlistDto> {
    return this.#json('GET', '/Polyfin/UserItems/Watchlist')
  }

  async setWatchlist(itemId: string, on: boolean): Promise<void> {
    await this.#status(
      on ? 'POST' : 'DELETE',
      `/Polyfin/UserItems/${encodeURIComponent(itemId)}/Watchlist`,
    )
  }

  async playlists(userId: string): Promise<ItemDto[]> {
    const result = await this.#json<QueryResult<ItemDto>>(
      'GET',
      `/Users/${encodeURIComponent(userId)}/Items`,
      { Recursive: true, IncludeItemTypes: 'Playlist', SortBy: 'SortName' },
    )
    return result.Items ?? []
  }

  async addToPlaylist(userId: string, playlistId: string, itemId: string): Promise<void> {
    await this.#status('POST', `/Playlists/${encodeURIComponent(playlistId)}/Items`, {
      ids: itemId,
      userId,
    })
  }

  async createPlaylist(userId: string, name: string, itemId: string): Promise<string> {
    const created = await this.#json<{ Id: string }>('POST', '/Playlists', undefined, {
      Name: name,
      Ids: [itemId],
      UserId: userId,
      MediaType: 'Video',
    })
    return created.Id
  }

  /** The series' Next Up episode, else its first. */
  async episodeToPlay(userId: string, seriesId: string): Promise<ItemDto | undefined> {
    const next = await this.#json<QueryResult<ItemDto>>('GET', '/Shows/NextUp', {
      SeriesId: seriesId,
      UserId: userId,
      Limit: 1,
      EnableUserData: true,
    })
    if (next.Items?.[0]) return next.Items[0]
    const first = await this.#json<QueryResult<ItemDto>>(
      'GET',
      `/Shows/${encodeURIComponent(seriesId)}/Episodes`,
      { UserId: userId, Limit: 1, EnableUserData: true },
    )
    return first.Items?.[0]
  }

  /** Asks the server to prepare a title's playback: 'queued', or 'ready' when there is nothing to do. */
  async prepare(itemId: string): Promise<'queued' | 'ready'> {
    const status = await this.#status(
      'POST',
      `/Polyfin/Items/${encodeURIComponent(itemId)}/Prepare`,
    )
    return status === 202 ? 'queued' : 'ready'
  }

  // Devices.

  sessions(controllableByUserId: string): Promise<SessionDto[]> {
    return this.#json('GET', '/Sessions', { ControllableByUserId: controllableByUserId })
  }

  async play(sessionId: string, itemId: string, startTicks: number): Promise<void> {
    await this.#status('POST', `/Sessions/${encodeURIComponent(sessionId)}/Playing`, {
      playCommand: 'PlayNow',
      itemIds: itemId,
      startPositionTicks: startTicks > 0 ? startTicks : undefined,
    })
  }
}

function errorFor(status: number): ApiError {
  switch (status) {
    case 0:
      return new ApiError('unreachable', status)
    case 400:
      return new ApiError('badRequest', status)
    case 401:
      return new ApiError('expired', status)
    case 403:
      return new ApiError('refused', status)
    case 404:
    case 405:
      return new ApiError('notFound', status)
    case 429:
      return new ApiError('tooMany', status)
  }
  return new ApiError('server', status)
}
