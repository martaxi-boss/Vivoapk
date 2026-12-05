// What a site adapter tells of the page it reads.

export type SiteId = 'imdb' | 'tmdb' | 'trakt' | 'letterboxd' | 'tvdb'

export type TitleKind = 'movie' | 'series' | 'episode'

/**
 * A provider identifier as the server's `AnyProviderIdEquals` takes it: `imdb.tt0007101`,
 * `tmdb.9101`, `tvdb.9202`, `trakt.example-movie-2001`. An episode is named by its own
 * identifier (`imdb.tt0007104`, `tvdb.9204`) or by its series' with its season and number
 * (`tmdb.9102:1:1`, `imdb.tt0007102:1:1`, `trakt.example-series:1:1`).
 */
export type ProviderValue = string

export interface PageTitle {
  kind: TitleKind
  /** Every identifier the page gives, the most reliable first. Never empty. */
  ids: ProviderValue[]
  /** The title's name as the page shows it, for "Search in Polyfin". */
  name?: string
  year?: number
}

export type AnchorPlace = 'before' | 'after' | 'append' | 'prepend'

export interface Anchor {
  element: Element
  place: AnchorPlace
}

export interface SiteAdapter {
  id: SiteId
  /** The host names the adapter serves, as `location.hostname` gives them. */
  hosts: readonly string[]
  /** Whether the address is one of the site's title pages (movie, series or episode). */
  match(url: URL): boolean
  /**
   * The title the page shows, read from `doc`, or null while the page holds no data that matches
   * `url` (still loading, a bot challenge, a kind without a badge such as a game).
   */
  extract(doc: Document, url: URL): PageTitle | null
  /** Where the badge goes, or null when the page has no place for it (the floating button). */
  anchor(doc: Document): Anchor | null
}
