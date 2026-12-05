// Letterboxd title pages: `/film/<slug>/` (movies, and the TV mini-series it lists).
//
// The TMDB link of the page (`data-track-action="TMDB"`) gives the id and the kind; it is the only
// source that tells a mini-series (`/tv/…`) from a movie. Then `body[data-tmdb-id]` when not empty,
// then the IMDb link.

import { decodeText, jsonLd, meta, pathOf, textOf, yearOf } from './page.ts'
import type { Anchor, PageTitle, SiteAdapter, TitleKind } from './types.ts'

const TITLE_PATH = /^\/film\/([^/]+)\/?$/
const TMDB_URL = /\/(movie|tv)\/(\d+)/
const IMDB_URL = /\/title\/(tt\d{7,})/

export const letterboxd: SiteAdapter = {
  id: 'letterboxd',
  hosts: ['letterboxd.com'],

  match(url) {
    return TITLE_PATH.test(url.pathname)
  },

  extract(doc, url) {
    const slug = TITLE_PATH.exec(url.pathname)?.[1]
    if (!slug) return null
    const path = `/film/${slug}/`
    const data = jsonLd(doc).find((item) => pathOf(item.url) === path)
    if (!data && pathOf(meta(doc, 'og:url')) !== path) return null

    let kind: TitleKind = 'movie'
    const ids: string[] = []
    const link = doc.querySelector('a[data-track-action="TMDB"]')?.getAttribute('href') ?? ''
    const tmdb = TMDB_URL.exec(link)
    const body = doc.body
    if (tmdb) {
      kind = tmdb[1] === 'tv' ? 'series' : 'movie'
      ids.push(`tmdb.${tmdb[2]}`)
    } else if (body?.dataset.tmdbId) {
      kind = body.dataset.tmdbType === 'tv' ? 'series' : 'movie'
      ids.push(`tmdb.${body.dataset.tmdbId}`)
    }
    const imdbLink = doc.querySelector('a[data-track-action="IMDb"]')?.getAttribute('href') ?? ''
    const imdb = IMDB_URL.exec(imdbLink)?.[1]
    if (imdb) ids.push(`imdb.${imdb}`)
    if (ids.length === 0) return null

    const title: PageTitle = { kind, ids }
    const name =
      decodeText(data?.name) ?? textOf(doc.querySelector('.production-masthead h1.primaryname'))
    if (name) title.name = name
    const year = yearOf(textOf(doc.querySelector('.production-masthead a[href^="/films/year/"]')))
    if (year) title.year = year
    return title
  },

  anchor(doc): Anchor | null {
    const info = doc.querySelector('.production-masthead .details .productioninfo')
    if (info) return { element: info, place: 'append' }
    const heading = doc.querySelector('h1.primaryname')
    return heading ? { element: heading, place: 'after' } : null
  },
}
