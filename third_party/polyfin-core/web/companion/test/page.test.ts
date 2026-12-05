// The page readers the site adapters share.

import assert from 'node:assert/strict'
import { describe, test } from 'node:test'
import { parseHTML } from 'linkedom'
import { decodeText, jsonLd, meta, pathOf, textOf, yearOf } from '../src/sites/page.ts'

function page(head: string, body = ''): Document {
  return parseHTML(`<html><head>${head}</head><body>${body}</body></html>`)
    .document as unknown as Document
}

const ld = (json: string) => `<script type="application/ld+json">${json}</script>`

describe('jsonLd', () => {
  test('reads every block, flattening arrays and @graph', () => {
    const doc = page(
      ld('{"@type":"Movie","name":"A"}') +
        ld('[{"@type":"Person"},{"@type":"TVSeries"}]') +
        ld('{"@graph":[{"@type":"TVEpisode"}]}'),
    )
    assert.deepEqual(
      jsonLd(doc).map((item) => item['@type']),
      ['Movie', 'Person', 'TVSeries', 'TVEpisode'],
    )
  })

  test('reads a block wrapped in CDATA comments', () => {
    const doc = page(ld('\n/* <![CDATA[ */\n{"@type":"Movie"}\n/* ]]> */\n'))
    assert.deepEqual(jsonLd(doc), [{ '@type': 'Movie' }])
  })

  test('skips blocks that do not parse and other scripts', () => {
    const doc = page(ld('{oops') + '<script>{"@type":"Movie"}</script>' + ld('"text"'))
    assert.deepEqual(jsonLd(doc), [])
  })
})

describe('meta', () => {
  test('reads property and name tags', () => {
    const doc = page('<meta property="og:type" content=" video.movie "><meta name="x" content="y">')
    assert.equal(meta(doc, 'og:type'), 'video.movie')
    assert.equal(meta(doc, 'x'), 'y')
    assert.equal(meta(doc, 'og:url'), undefined)
  })
})

describe('pathOf', () => {
  test('gives the path of absolute addresses only', () => {
    assert.equal(pathOf('https://example.com/a/b?c=1'), '/a/b')
    assert.equal(pathOf('/a/b'), undefined)
    assert.equal(pathOf(42), undefined)
  })
})

describe('textOf', () => {
  test('collapses whitespace and treats empty text as missing', () => {
    const doc = page('', '<h1>\n  Example   Series \n</h1><p> </p>')
    assert.equal(textOf(doc.querySelector('h1')), 'Example Series')
    assert.equal(textOf(doc.querySelector('p')), undefined)
    assert.equal(textOf(null), undefined)
  })
})

describe('decodeText', () => {
  test('decodes named and numeric entities', () => {
    assert.equal(decodeText('Keeper&apos;s List'), "Keeper's List")
    assert.equal(decodeText('Pip &amp; Tock &#38; &#x26; &quot;x&quot;'), 'Pip & Tock & & "x"')
    assert.equal(decodeText('&unknown; &#0;'), '&unknown; &#0;')
  })

  test('gives undefined for empty or non-string values', () => {
    assert.equal(decodeText('  '), undefined)
    assert.equal(decodeText(undefined), undefined)
  })
})

describe('yearOf', () => {
  test('reads the first four-digit year', () => {
    assert.equal(yearOf('2001-06-15'), 2001)
    assert.equal(yearOf('(2005)'), 2005)
    assert.equal(yearOf('First Aired March 7, 2005'), 2005)
    assert.equal(yearOf('12345'), undefined)
    assert.equal(yearOf(2001), undefined)
  })
})
