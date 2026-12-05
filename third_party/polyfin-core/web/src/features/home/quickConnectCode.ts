/** Jellyfin apps show 6 digits, Silo’s TV apps 8. */
export const shortLength = 6
export const longLength = 8
/** How long 6 digits wait for more before they are looked up: they may begin 8. */
export const typingPause = 700

/** The digits of a code as typed or pasted, such as `123 456`, at most 8 of them. */
export function codeDigits(value: string): string {
  return value.replace(/\D/g, '').slice(0, longLength)
}

/**
 * The history state Home's Quick Connect box opens the Quick Connect page with: the code the person
 * typed there, which the page takes as typed and approves. A link's `?code=` only shows the device:
 * a link can carry a code, while only Polyfin's own pages set the history state.
 */
export type TypedCode = { typedCode: string }

/** The whole code a history state hands over as typed (see TypedCode), else ''. */
export function typedCodeOf(state: unknown): string {
  if (typeof state !== 'object' || state === null || !('typedCode' in state)) return ''
  const code = typeof state.typedCode === 'string' ? codeDigits(state.typedCode) : ''
  return code.length === shortLength || code.length === longLength ? code : ''
}
