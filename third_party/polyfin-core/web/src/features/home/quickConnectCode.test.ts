import assert from 'node:assert/strict'
import { test } from 'node:test'
import { codeDigits, typedCodeOf, type TypedCode } from './quickConnectCode.ts'

test('codeDigits keeps the digits of a code typed or pasted as a device shows it', () => {
  assert.equal(codeDigits('104 609'), '104609')
  assert.equal(codeDigits(' 104-609 '), '104609')
  // Silo’s TV apps show 8 digits in two groups, 9 characters a field must not cut.
  assert.equal(codeDigits('3199-5199'), '31995199')
  assert.equal(codeDigits('1234 5678 9'), '12345678')
  assert.equal(codeDigits('code'), '')
})

test('typedCodeOf takes the whole code Home handed over as typed', () => {
  const handed = (typedCode: string): TypedCode => ({ typedCode })
  assert.equal(typedCodeOf(handed('104609')), '104609')
  assert.equal(typedCodeOf(handed('104 609')), '104609')
  assert.equal(typedCodeOf(handed('31995199')), '31995199')
  // A code that is not whole, or no code, is not typed: the page waits for one.
  assert.equal(typedCodeOf(handed('10460')), '')
  assert.equal(typedCodeOf(handed('1046091')), '')
  assert.equal(typedCodeOf({ typedCode: 104609 }), '')
  assert.equal(typedCodeOf({ code: '104609' }), '')
  assert.equal(typedCodeOf(null), '')
  assert.equal(typedCodeOf('104609'), '')
})
