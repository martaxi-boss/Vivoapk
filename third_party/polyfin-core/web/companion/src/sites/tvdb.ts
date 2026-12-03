// TheTVDB title pages: `/series/<slug>`, `/movies/<slug>` and `/series/<slug>/episodes/<id>`.
//
// The TVDB id and kind come from the hidden favorite button of the page toolbox
// (`data-type` / `data-id`); the "On Other Sites" links give the IMDb and TMDB ids. The lookup
// sends IMDb first. Episode pages name no series id, so they give the episode's own ids only.

import { textOf, yearOf } from './page.ts'
import type { Anchor, PageTitle, SiteAdapter, TitleKind } from './types.ts'

const TITLE_PATH = /^\/(series|movies)\/([^/]+)\/?$/
const EPISODE_PATH = /^\/series\/[^/]+\/episodes\/(\d+)\/?$/
const IMDB_URL = /^https:\/\/www\.imdb\.com\/title\/(tt\d{7,})/
const TMDB_URL = /^https:\/\/www\.themoviedb\.org\/(movie|tv)\/(\d+)/

/** The labels of the release date in the page's facts list (series, movie, episode). */
const DATE_LABELS = ['First Aired', 'Released', 'Originally Aired']

function kindOf(path: string): { kind: TitleKind; episode?: string } | undefined {
  const episode = EPISODE_PATH.exec(path)
  if (episode) return { kind: 'episode', episode: episode[1] }
  const title = TITLE_PATH.exec(path)
  if (title) return { kind: title[1] === 'movies' ? 'movie' : 'series' }
  return undefined
}

export const tvdb: SiteAdapter = {
  id: 'tvdb',
  hosts: ['thetvdb.com'],

  match(url) {
    return kindOf(url.pathname) !== undefined
  },

  extract(doc, url) {
    const address = kindOf(url.pathname)
    if (!address) return null
    const button = doc.querySelector('.page-toolbox a.favorite_button[data-type][data-id]')
    const id = button?.getAttribute('data-id') ?? ''
    if (button?.getAttribute('data-type') !== address.kind || !/^\d+$/.test(id)) return null
    if (address.episode && address.episode !== id) return null

    const ids: string[] = []
    const imdb = firstMatch(doc, 'a[href^="https://www.imdb.com/title/"]', IMDB_URL)
    if (imdb) ids.push(`imdb.${imdb[1]}`)
    ids.push(`tvdb.${id}`)
    // A TMDB link on an episode page would be TMDB's own episode id, which the server ignores.
    if (address.kind !== 'episode') {
      const tmdb = firstMatch(doc, 'a[href^="https://www.themoviedb.org/"]', TMDB_URL)
      const tmdbKind = address.kind === 'movie' ? 'movie' : 'tv'
      if (tmdb && tmdb[1] === tmdbKind) ids.push(`tmdb.${tmdb[2]}`)
    }

    const title: PageTitle = { kind: address.kind, ids }
    const name = textOf(doc.querySelector('h1#series_title') ?? doc.querySelector('h1'))
    if (name) title.name = name
    const year = releaseYear(doc)
    if (year) title.year = year
    return title
  },

  anchor(doc): Anchor | null {
    const toolbox = doc.querySelector('.page-toolbox')
    return toolbox ? { element: toolbox, place: 'append' } : null
  },
}

function firstMatch(doc: Document, selector: string, pattern: RegExp): RegExpExecArray | null {
  for (const link of doc.querySelectorAll(selector)) {
    const match = pattern.exec(link.getAttribute('href') ?? '')
    if (match) return match
  }
  return null
}

/** The year of the first "First Aired" / "Released" / "Originally Aired" fact. */
function releaseYear(doc: Document): number | undefined {
  for (const label of doc.querySelectorAll('li > strong')) {
    if (DATE_LABELS.includes(textOf(label) ?? '')) return yearOf(textOf(label.parentElement))
  }
  return undefined
}
