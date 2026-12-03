// The site adapters against pages in the shape of the five sites' (see test/fixtures/README.md).

import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { describe, test } from 'node:test'
import { parseHTML } from 'linkedom'
import { adapterFor, adapters } from '../src/sites/index.ts'
import type { PageTitle, SiteAdapter, SiteId } from '../src/sites/types.ts'

function load(site: SiteId, file: string): Document {
  const html = readFileSync(new URL(`fixtures/${site}/${file}`, import.meta.url), 'utf8')
  return parseHTML(html).document as unknown as Document
}

function adapter(id: SiteId): SiteAdapter {
  const found = adapters.find((item) => item.id === id)
  assert.ok(found, id)
  return found
}

interface PageCase {
  site: SiteId
  file: string
  url: string
  /** The expected title, or null when the page must give none. */
  title: PageTitle | null
  /** Whether the page has a place for the badge. */
  anchored: boolean
}

const pages: PageCase[] = [
  {
    site: 'imdb',
    file: 'movie.html',
    url: 'https://www.imdb.com/title/tt0007101/',
    title: {
      kind: 'movie',
      ids: ['imdb.tt0007101'],
      name: 'Example Movie',
      year: 2001,
    },
    anchored: true,
  },
  {
    site: 'imdb',
    file: 'series.html',
    url: 'https://www.imdb.com/title/tt0007102/',
    title: { kind: 'series', ids: ['imdb.tt0007102'], name: 'Example Series', year: 2005 },
    anchored: true,
  },
  {
    site: 'imdb',
    file: 'mini-series.html',
    url: 'https://www.imdb.com/title/tt0007103/',
    title: { kind: 'series', ids: ['imdb.tt0007103'], name: 'Example Mini Series', year: 2010 },
    anchored: true,
  },
  {
    site: 'imdb',
    file: 'episode.html',
    url: 'https://www.imdb.com/title/tt0007104/',
    title: {
      kind: 'episode',
      ids: ['imdb.tt0007104', 'imdb.tt0007102:1:1'],
      name: 'Example Episode',
      year: 2005,
    },
    anchored: true,
  },
  {
    site: 'imdb',
    file: 'video-game.html',
    url: 'https://www.imdb.com/title/tt0007105/',
    title: null,
    anchored: true,
  },
  {
    site: 'imdb',
    file: 'challenge.html',
    url: 'https://www.imdb.com/title/tt0007101/',
    title: null,
    anchored: false,
  },
  {
    site: 'tmdb',
    file: 'movie.html',
    url: 'https://www.themoviedb.org/movie/9101-example-movie',
    title: {
      kind: 'movie',
      ids: ['tmdb.9101', 'imdb.tt0007101'],
      name: 'Example Movie',
      year: 2001,
    },
    anchored: true,
  },
  {
    site: 'tmdb',
    file: 'series.html',
    url: 'https://www.themoviedb.org/tv/9102-example-series',
    title: {
      kind: 'series',
      ids: ['tmdb.9102', 'imdb.tt0007102'],
      name: 'Example Series',
      year: 2005,
    },
    anchored: true,
  },
  {
    site: 'tmdb',
    file: 'mini-series.html',
    url: 'https://www.themoviedb.org/tv/9103-example-mini-series',
    title: {
      kind: 'series',
      ids: ['tmdb.9103', 'imdb.tt0007103'],
      name: 'Example Mini Series',
      year: 2010,
    },
    anchored: true,
  },
  {
    site: 'tmdb',
    file: 'episode.html',
    url: 'https://www.themoviedb.org/tv/9102-example-series/season/1/episode/1',
    title: { kind: 'episode', ids: ['tmdb.9102:1:1'], name: 'Example Episode', year: 2005 },
    anchored: true,
  },
  {
    site: 'tmdb',
    file: 'challenge.html',
    url: 'https://www.themoviedb.org/tv/9102-example-series/season/1/episode/1',
    title: null,
    anchored: false,
  },
  {
    site: 'trakt',
    file: 'movie.html',
    url: 'https://app.trakt.tv/movies/example-movie-2001',
    title: {
      kind: 'movie',
      ids: ['trakt.example-movie-2001'],
      name: 'Example Movie',
      year: 2001,
    },
    anchored: true,
  },
  {
    site: 'trakt',
    file: 'series.html',
    url: 'https://app.trakt.tv/shows/example-series?season=1',
    title: { kind: 'series', ids: ['trakt.example-series'], name: 'Example Series', year: 2005 },
    anchored: true,
  },
  {
    site: 'trakt',
    file: 'mini-series.html',
    url: 'https://app.trakt.tv/shows/example-mini-series?season=1',
    title: {
      kind: 'series',
      ids: ['trakt.example-mini-series'],
      name: 'Example Mini Series',
      year: 2010,
    },
    anchored: true,
  },
  {
    site: 'trakt',
    file: 'episode.html',
    url: 'https://app.trakt.tv/shows/example-series?view=episode&season=1&episode=1',
    title: { kind: 'episode', ids: ['trakt.example-series:1:1'] },
    anchored: true,
  },
  {
    site: 'trakt',
    file: 'episode.html',
    url: 'https://app.trakt.tv/shows/example-series/seasons/1/episodes/1',
    title: { kind: 'episode', ids: ['trakt.example-series:1:1'] },
    anchored: true,
  },
  {
    site: 'letterboxd',
    file: 'movie.html',
    url: 'https://letterboxd.com/film/example-movie/',
    title: {
      kind: 'movie',
      ids: ['tmdb.9101', 'imdb.tt0007101'],
      name: 'Example Movie',
      year: 2001,
    },
    anchored: true,
  },
  {
    site: 'letterboxd',
    file: 'mini-series.html',
    url: 'https://letterboxd.com/film/example-mini-series/',
    title: {
      kind: 'series',
      ids: ['tmdb.9103', 'imdb.tt0007103'],
      name: 'Example Mini Series',
      year: 2010,
    },
    anchored: true,
  },
  {
    site: 'tvdb',
    file: 'movie.html',
    url: 'https://thetvdb.com/movies/example-movie',
    title: {
      kind: 'movie',
      ids: ['imdb.tt0007101', 'tvdb.9201', 'tmdb.9101'],
      name: 'Example Movie',
      year: 2001,
    },
    anchored: true,
  },
  {
    site: 'tvdb',
    file: 'series.html',
    url: 'https://thetvdb.com/series/example-series',
    title: {
      kind: 'series',
      ids: ['imdb.tt0007102', 'tvdb.9202', 'tmdb.9102'],
      name: 'Example Series',
      year: 2005,
    },
    anchored: true,
  },
  {
    site: 'tvdb',
    file: 'mini-series.html',
    url: 'https://thetvdb.com/series/example-mini-series',
    title: {
      kind: 'series',
      ids: ['imdb.tt0007103', 'tvdb.9203', 'tmdb.9103'],
      name: 'Example Mini Series',
      year: 2010,
    },
    anchored: true,
  },
  {
    site: 'tvdb',
    file: 'episode.html',
    url: 'https://thetvdb.com/series/example-series/episodes/9204',
    title: {
      kind: 'episode',
      ids: ['imdb.tt0007104', 'tvdb.9204'],
      name: 'Example Episode',
      year: 2005,
    },
    anchored: true,
  },
]

describe('site pages', () => {
  for (const page of pages) {
    test(`${page.site} ${page.file} at ${page.url}`, () => {
      const site = adapter(page.site)
      const url = new URL(page.url)
      assert.equal(site.match(url), true)
      const doc = load(page.site, page.file)
      assert.deepEqual(site.extract(doc, url), page.title)
      const anchor = site.anchor(doc)
      if (page.anchored) assert.ok(anchor?.element, 'anchor')
      else assert.equal(anchor, null)
    })
  }
})

describe('pages that do not match the address', () => {
  test('IMDb page of another title gives nothing', () => {
    const doc = load('imdb', 'movie.html')
    const url = new URL('https://www.imdb.com/title/tt0007102/')
    assert.equal(adapter('imdb').extract(doc, url), null)
  })

  test('TMDB page of another title gives nothing', () => {
    const doc = load('tmdb', 'movie.html')
    const url = new URL('https://www.themoviedb.org/movie/9199-another-movie')
    assert.equal(adapter('tmdb').extract(doc, url), null)
  })

  test('Trakt JSON-LD of the previous title gives nothing', () => {
    const doc = load('trakt', 'series.html')
    const url = new URL('https://app.trakt.tv/shows/example-mini-series')
    assert.equal(adapter('trakt').extract(doc, url), null)
  })

  test('Letterboxd page of another title gives nothing', () => {
    const doc = load('letterboxd', 'movie.html')
    const url = new URL('https://letterboxd.com/film/example-mini-series/')
    assert.equal(adapter('letterboxd').extract(doc, url), null)
  })

  test('TheTVDB series page at a movie address gives nothing', () => {
    const doc = load('tvdb', 'series.html')
    const url = new URL('https://thetvdb.com/movies/example-series')
    assert.equal(adapter('tvdb').extract(doc, url), null)
  })

  test('TheTVDB episode page at another episode address gives nothing', () => {
    const doc = load('tvdb', 'episode.html')
    const url = new URL('https://thetvdb.com/series/example-series/episodes/9205')
    assert.equal(adapter('tvdb').extract(doc, url), null)
  })
})

const addresses: [SiteId, string, boolean][] = [
  ['imdb', 'https://www.imdb.com/title/tt0007101/', true],
  ['imdb', 'https://www.imdb.com/title/tt0007101', true],
  ['imdb', 'https://www.imdb.com/fr/title/tt0007101/', true],
  ['imdb', 'https://www.imdb.com/pt-br/title/tt0007101/?ref_=nv_sr_srsg_0', true],
  ['imdb', 'https://www.imdb.com/title/tt0007101/reviews/', false],
  ['imdb', 'https://www.imdb.com/name/nm0007001/', false],
  ['imdb', 'https://www.imdb.com/chart/top/', false],
  ['imdb', 'https://www.imdb.com/', false],
  ['tmdb', 'https://www.themoviedb.org/movie/9101-example-movie', true],
  ['tmdb', 'https://www.themoviedb.org/movie/9101?language=fr-FR', true],
  ['tmdb', 'https://www.themoviedb.org/tv/9102-example-series', true],
  ['tmdb', 'https://www.themoviedb.org/tv/9102-example-series/season/1/episode/1', true],
  ['tmdb', 'https://www.themoviedb.org/tv/9102-example-series/season/1', false],
  ['tmdb', 'https://www.themoviedb.org/movie/9101-example-movie/cast', false],
  ['tmdb', 'https://www.themoviedb.org/movie', false],
  ['tmdb', 'https://www.themoviedb.org/person/9301-example-actor', false],
  ['tmdb', 'https://www.themoviedb.org/', false],
  ['trakt', 'https://app.trakt.tv/movies/example-movie-2001', true],
  ['trakt', 'https://app.trakt.tv/shows/example-series', true],
  ['trakt', 'https://app.trakt.tv/shows/example-series/seasons/1/episodes/1', true],
  ['trakt', 'https://app.trakt.tv/shows/example-series/seasons/1', false],
  ['trakt', 'https://app.trakt.tv/discover/trending?mode=movie', false],
  ['trakt', 'https://app.trakt.tv/people/example-actor', false],
  ['trakt', 'https://app.trakt.tv/users/someone/lists/favorites', false],
  ['trakt', 'https://app.trakt.tv/', false],
  ['letterboxd', 'https://letterboxd.com/film/example-movie/', true],
  ['letterboxd', 'https://letterboxd.com/film/example-mini-series', true],
  ['letterboxd', 'https://letterboxd.com/film/example-mini-series/reviews/', false],
  ['letterboxd', 'https://letterboxd.com/someone/film/example-mini-series/', false],
  ['letterboxd', 'https://letterboxd.com/films/popular/', false],
  ['letterboxd', 'https://letterboxd.com/actor/example-actor/', false],
  ['letterboxd', 'https://letterboxd.com/', false],
  ['tvdb', 'https://thetvdb.com/series/example-series', true],
  ['tvdb', 'https://thetvdb.com/movies/example-movie', true],
  ['tvdb', 'https://thetvdb.com/series/example-series/episodes/9204', true],
  ['tvdb', 'https://thetvdb.com/series/example-series/seasons/official/1', false],
  ['tvdb', 'https://thetvdb.com/series/example-series/allseasons/official', false],
  ['tvdb', 'https://thetvdb.com/people/9302-example-actor', false],
  ['tvdb', 'https://thetvdb.com/lists/some-list', false],
  ['tvdb', 'https://thetvdb.com/', false],
]

describe('match', () => {
  for (const [site, address, expected] of addresses) {
    test(`${site} ${address} is ${expected ? '' : 'not '}a title page`, () => {
      assert.equal(adapter(site).match(new URL(address)), expected)
    })
  }

  test('a Trakt episode drawer address is an episode page', () => {
    const url = new URL('https://app.trakt.tv/shows/example-series?view=episode&season=2&episode=3')
    assert.equal(adapter('trakt').match(url), true)
  })
})

describe('adapterFor', () => {
  test('finds each site by its host', () => {
    assert.equal(adapterFor('www.imdb.com')?.id, 'imdb')
    assert.equal(adapterFor('www.themoviedb.org')?.id, 'tmdb')
    assert.equal(adapterFor('app.trakt.tv')?.id, 'trakt')
    assert.equal(adapterFor('letterboxd.com')?.id, 'letterboxd')
    assert.equal(adapterFor('thetvdb.com')?.id, 'tvdb')
  })

  test('finds nothing for other hosts', () => {
    assert.equal(adapterFor('m.imdb.com'), undefined)
    assert.equal(adapterFor('example.com'), undefined)
  })
})
