// Turns the server's answers into what the badge shows. Pure functions, tested alone.

import type { ItemDto, SessionDto, WatchlistDto } from './api.ts'

/** A title the lookup found, as the menu shows it and acts on it. */
export interface FoundItem {
  id: string
  type: 'Movie' | 'Series' | 'Episode'
  name: string
  year?: number
  seriesName?: string
  season?: number
  episode?: number
  isFavorite: boolean
  onWatchlist: boolean
  /** Where the user stopped, to resume there on a device. */
  resumeTicks: number
}

/** A device a title can play on. */
export interface DeviceInfo {
  sessionId: string
  name: string
}

const providerKeys: Record<string, string> = { imdb: 'imdb', tmdb: 'tmdb', tvdb: 'tvdb' }

/**
 * The item the lookup names: the first whose own provider identifiers hold one of the values,
 * in the values' order, else the server's first.
 */
export function pickItem(
  items: readonly ItemDto[],
  values: readonly string[],
): ItemDto | undefined {
  for (const value of values) {
    const [provider, id] = value.split('.', 2)
    const key = providerKeys[provider ?? '']
    if (!key || !id || id.includes(':')) continue
    const found = items.find((item) =>
      Object.entries(item.ProviderIds ?? {}).some(
        ([name, held]) => name.toLowerCase() === key && held === id,
      ),
    )
    if (found) return found
  }
  return items[0]
}

/** Whether the item is on the watchlist: a movie or an episode itself, a series by its episodes. */
export function isOnWatchlist(item: ItemDto, watchlist: WatchlistDto): boolean {
  return watchlist.Items.some((entry) =>
    item.Type === 'Series'
      ? entry.SeriesId === item.Id || entry.Id === item.Id
      : entry.Id === item.Id,
  )
}

export function foundItem(item: ItemDto, onWatchlist: boolean): FoundItem {
  const type = item.Type === 'Series' || item.Type === 'Episode' ? item.Type : 'Movie'
  return {
    id: item.Id,
    type,
    name: item.Name,
    year: item.ProductionYear,
    seriesName: item.SeriesName,
    season: item.ParentIndexNumber,
    episode: item.IndexNumber,
    isFavorite: item.UserData?.IsFavorite === true,
    onWatchlist,
    resumeTicks: item.UserData?.PlaybackPositionTicks ?? 0,
  }
}

/** The devices a title can play on: the sessions that take commands, but the script's own. */
export function devices(controllable: readonly SessionDto[], deviceId: string): DeviceInfo[] {
  return controllable
    .filter((session) => session.DeviceId !== deviceId && session.SupportsMediaControl !== false)
    .map((session) => ({
      sessionId: session.Id,
      name: session.DeviceName ?? session.Client ?? '',
    }))
}
