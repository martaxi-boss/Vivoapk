import assert from 'node:assert/strict'
import { test } from 'node:test'
import { badgeCss, menuCss } from '../src/style.ts'

test('the badge sits above the overlays sites lay on their title blocks', () => {
  const host = /:host \{[^}]*\}/.exec(badgeCss)?.[0] ?? ''
  assert.match(host, /position: relative/)
  assert.match(host, /z-index: 2147483000/)
})

test('the badge keeps the size of its button in a flex column or a grid', () => {
  const host = /:host \{[^}]*\}/.exec(badgeCss)?.[0] ?? ''
  assert.match(host, /width: fit-content/)
  assert.match(host, /height: fit-content/)
})

test('the floating badge and the menu sit above the page', () => {
  assert.match(
    badgeCss,
    /:host\(\[data-floating\]\) \{[^}]*position: fixed[^}]*z-index: 2147483646/,
  )
  assert.match(menuCss, /z-index: 2147483647/)
})
