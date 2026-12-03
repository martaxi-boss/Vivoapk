// IMDb title pages: `/title/tt…/`, optionally behind a language such as `/fr/`.
//
// The id comes from the address and must equal `imdb:pageConst`, so a page left over from a
// client-side navigation or a bot challenge (no meta at all) gives nothing. The kind comes from the
// title's JSON-LD (or `og:type` without it); other kinds, such as video games, get no badge.

import { decodeText, jsonLd, meta, textOf, yearOf } from './page.ts'
import type { Anchor, PageTitle, SiteAdapter, TitleKind } from './types.ts'

const TITLE_PATH = /^\/(?:[a-z]{2}(?:-[a-z]{2})?\/)?title\/(tt\d{7,})\/?$/
const TITLE_ID = /\/title\/(tt\d{7,})(?:\/|$)/

const LD_KINDS: Record<string, TitleKind> = {
  Movie: 'movie',
  TVSeries: 'series',
  TVEpisode: 'episode',
}

const OG_KINDS: Record<string, TitleKind> = {
  'video.movie': 'movie',
  'video.tv_show': 'series',
  'video.episode': 'episode',
}

export const imdb: SiteAdapter = {
  id: 'imdb',
  hosts: ['www.imdb.com'],

  match(url) {
    return TITLE_PATH.test(url.pathname)
  },

  extract(doc, url) {
    const id = TITLE_PATH.exec(url.pathname)?.[1]
    if (!id || meta(doc, 'imdb:pageConst') !== id) return null

    // The title's own JSON-LD block is the one with an IMDb title address.
    const data = jsonLd(doc).find((item) => typeof item.url === 'string' && TITLE_ID.test(item.url))
    if (data && TITLE_ID.exec(data.url as string)?.[1] !== id) return null
    const kind = data ? LD_KINDS[String(data['@type'])] : OG_KINDS[meta(doc, 'og:type') ?? '']
    if (!kind) return null

    const ids = [`imdb.${id}`]
    if (kind === 'episode') {
      const series = seriesNumber(doc)
      if (series) ids.push(`imdb.${series}`)
    }
    const title: PageTitle = { kind, ids }
    const name =
      decodeText(data?.name) ?? textOf(doc.querySelector('[data-testid="hero__primary-text"]'))
    if (name) title.name = name
    const year = yearOf(data?.datePublished)
    if (year) title.year = year
    return title
  },

  anchor(doc): Anchor | null {
    const facts = doc.querySelector('[data-testid="hero__pageTitle"] + ul')
    if (facts) return { element: facts, place: 'after' }
    const share = doc.querySelector('[data-testid="hero-subnav-bar-share-button"]')
    return share ? { element: share, place: 'before' } : null
  },
}

/** An episode's place in its series, as `tt…:<season>:<episode>`, from the hero block. */
function seriesNumber(doc: Document): string | undefined {
  const link = doc.querySelector('a[data-testid="hero-title-block__series-link"]')
  const series = TITLE_ID.exec(link?.getAttribute('href') ?? '')?.[1]
  const numbers = textOf(
    doc.querySelector('[data-testid="hero-subnav-bar-season-episode-numbers-section"]'),
  )
  // "S1.E1" in English; other languages change the letters, not the shape.
  const match = /(\d+)\D+(\d+)/.exec(numbers ?? '')
  if (!series || !match) return undefined
  return `${series}:${Number(match[1])}:${Number(match[2])}`
}
