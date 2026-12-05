// Trakt title pages on `app.trakt.tv`: `/movies/<slug>`, `/shows/<slug>` and episodes, either
// `/shows/<slug>/seasons/<s>/episodes/<e>` or the address the site redirects that to,
// `/shows/<slug>?view=episode&season=<s>&episode=<e>` (an episode drawer over the show page).
//
// Signed-out visitors get no IMDb or TMDB ids, so the lookup sends the Trakt slug and the server
// resolves it. The JSON-LD must describe the slug of the address: SvelteKit replaces it on
// client-side navigation, while `og:*` tags stay stale.

import { decodeText, jsonLd, pathOf, yearOf } from './page.ts'
import type { Anchor, PageTitle, SiteAdapter, TitleKind } from './types.ts'

const TITLE_PATH = /^\/(movies|shows)\/([^/]+)\/?$/
const EPISODE_PATH = /^\/shows\/([^/]+)\/seasons\/(\d+)\/episodes\/(\d+)\/?$/
const NUMBER = /^\d+$/

interface Address {
  kind: TitleKind
  /** The path of the movie or show the page's JSON-LD describes. */
  path: string
  slug: string
  /** `:<season>:<episode>` on an episode page, else empty. */
  number: string
}

function parse(url: URL): Address | undefined {
  const episode = EPISODE_PATH.exec(url.pathname)
  if (episode) {
    const [, slug, season, number] = episode
    return { kind: 'episode', path: `/shows/${slug}`, slug, number: `:${+season}:${+number}` }
  }
  const title = TITLE_PATH.exec(url.pathname)
  if (!title) return undefined
  const [, section, slug] = title
  const path = `/${section}/${slug}`
  if (section === 'movies') return { kind: 'movie', path, slug, number: '' }
  const query = url.searchParams
  const season = query.get('season') ?? ''
  const number = query.get('episode') ?? ''
  if (query.get('view') === 'episode' && NUMBER.test(season) && NUMBER.test(number)) {
    return { kind: 'episode', path, slug, number: `:${+season}:${+number}` }
  }
  return { kind: 'series', path, slug, number: '' }
}

export const trakt: SiteAdapter = {
  id: 'trakt',
  hosts: ['app.trakt.tv'],

  match(url) {
    return parse(url) !== undefined
  },

  extract(doc, url) {
    const address = parse(url)
    if (!address) return null
    const type = address.kind === 'movie' ? 'Movie' : 'TVSeries'
    const data = jsonLd(doc).find(
      (item) => item['@type'] === type && pathOf(item.url)?.replace(/\/$/, '') === address.path,
    )
    if (!data) return null

    const title: PageTitle = { kind: address.kind, ids: [`trakt.${address.slug}${address.number}`] }
    // The JSON-LD names the show on an episode page; the episode's name is only in the drawer.
    if (address.kind !== 'episode') {
      const name = decodeText(data.name)
      if (name) title.name = name
      const year = yearOf(data.datePublished)
      if (year) title.year = year
    }
    return title
  },

  anchor(doc): Anchor | null {
    const heading = doc.querySelector('h1[data-testid="summary-media-title"]')
    return heading ? { element: heading, place: 'after' } : null
  },
}
