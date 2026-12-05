// TMDB title pages: `/movie/<id>-slug`, `/tv/<id>-slug` and
// `/tv/<id>-slug/season/<s>/episode/<e>` (the language is a query, not a path).
//
// The id and kind come from the address; the page's JSON-LD must describe that same title, so the
// proof-of-work challenge page (served at the real address with no JSON-LD) gives nothing. The
// IMDb id is in JSON-LD `sameAs`; the DOM has no IMDb link.

import { decodeText, jsonLd, pathOf, yearOf } from './page.ts'
import type { Anchor, PageTitle, SiteAdapter, TitleKind } from './types.ts'

const TITLE_PATH = /^\/(movie|tv)\/(\d+)(?:-[^/]*)?\/?$/
const EPISODE_PATH = /^\/tv\/(\d+)(?:-[^/]*)?\/season\/(\d+)\/episode\/(\d+)\/?$/
const IMDB_URL = /^https?:\/\/(?:www\.)?imdb\.com\/title\/(tt\d{7,})/

const LD_TYPES: Record<TitleKind, string> = {
  movie: 'Movie',
  series: 'TVSeries',
  episode: 'TVEpisode',
}

interface Address {
  kind: TitleKind
  /** The movie or series id. */
  id: string
  /** `:<season>:<episode>` on an episode page, else empty. */
  number: string
}

function parse(path: string): Address | undefined {
  const episode = EPISODE_PATH.exec(path)
  if (episode) {
    return { kind: 'episode', id: episode[1], number: `:${+episode[2]}:${+episode[3]}` }
  }
  const title = TITLE_PATH.exec(path)
  if (title) return { kind: title[1] === 'movie' ? 'movie' : 'series', id: title[2], number: '' }
  return undefined
}

export const tmdb: SiteAdapter = {
  id: 'tmdb',
  hosts: ['www.themoviedb.org'],

  match(url) {
    return parse(url.pathname) !== undefined
  },

  extract(doc, url) {
    const address = parse(url.pathname)
    if (!address) return null
    const data = jsonLd(doc).find((item) => {
      if (item['@type'] !== LD_TYPES[address.kind]) return false
      const path = pathOf(item.url)
      const described = path ? parse(path) : undefined
      return described?.id === address.id && described.number === address.number
    })
    if (!data) return null

    const ids = [`tmdb.${address.id}${address.number}`]
    // On an episode page `sameAs` would name the episode itself, which still is a valid lookup.
    const imdb = sameAs(data)
      .map((link) => IMDB_URL.exec(link)?.[1])
      .find(Boolean)
    if (imdb) ids.push(`imdb.${imdb}`)

    const title: PageTitle = { kind: address.kind, ids }
    const name = decodeText(data.name)
    if (name) title.name = name
    const year = yearOf(data.datePublished) ?? yearOf(data.startDate)
    if (year) title.year = year
    return title
  },

  anchor(doc): Anchor | null {
    const actions = doc.querySelector('section.header.poster ul.auto.actions')
    if (actions) return { element: actions, place: 'append' }
    // Episode pages are the season's episode list with the current episode opened.
    const episode = doc.querySelector('.episode.opened .episode_title')
    if (episode) return { element: episode, place: 'append' }
    const date = doc.querySelector('.title h2 span.release_date')
    return date ? { element: date, place: 'after' } : null
  },
}

function sameAs(data: Record<string, unknown>): string[] {
  const value = data.sameAs
  const list = Array.isArray(value) ? value : [value]
  return list.filter((item): item is string => typeof item === 'string')
}
