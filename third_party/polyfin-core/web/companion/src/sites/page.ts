// Small readers the site adapters share: JSON-LD blocks, meta tags, text and years.

/** A JSON-LD object as the page gives it. */
export type JsonLd = Record<string, unknown>

/**
 * Every JSON-LD object of the page, top level only: arrays and `@graph` lists are flattened.
 * Comments are removed first (Letterboxd wraps its block in CDATA comments); blocks that still do
 * not parse are skipped.
 */
export function jsonLd(doc: Document): JsonLd[] {
  const found: JsonLd[] = []
  for (const script of doc.querySelectorAll('script[type="application/ld+json"]')) {
    let value: unknown
    try {
      value = JSON.parse((script.textContent ?? '').replace(/\/\*[\s\S]*?\*\//g, ''))
    } catch {
      continue
    }
    const list = Array.isArray(value) ? value : [value]
    for (const item of list) {
      if (!isObject(item)) continue
      const graph = item['@graph']
      if (Array.isArray(graph)) found.push(...graph.filter(isObject))
      else found.push(item)
    }
  }
  return found
}

function isObject(value: unknown): value is JsonLd {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** The path of an absolute address, or undefined when `value` is not one. */
export function pathOf(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  try {
    return new URL(value).pathname
  } catch {
    return undefined
  }
}

/** The `content` of `<meta property="…">` (or `name="…"`), or undefined. */
export function meta(doc: Document, key: string): string | undefined {
  const tag =
    doc.querySelector(`meta[property="${key}"]`) ?? doc.querySelector(`meta[name="${key}"]`)
  return tag?.getAttribute('content')?.trim() || undefined
}

/** The element's text with whitespace collapsed, or undefined when it is empty or missing. */
export function textOf(element: Element | null | undefined): string | undefined {
  return element?.textContent?.replace(/\s+/g, ' ').trim() || undefined
}

const ENTITIES: Record<string, string> = { amp: '&', apos: "'", quot: '"', lt: '<', gt: '>' }

/**
 * A JSON-LD string with HTML entities decoded: IMDb writes `&apos;` and `&amp;` inside its JSON-LD.
 * Undefined when `value` is not a non-empty string.
 */
export function decodeText(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  const text = value
    .replace(/&(#x[0-9a-f]+|#\d+|[a-z]+);/gi, (entity: string, code: string) => {
      if (code[0] !== '#') return ENTITIES[code.toLowerCase()] ?? entity
      const point =
        code[1] === 'x' || code[1] === 'X' ? parseInt(code.slice(2), 16) : Number(code.slice(1))
      return point > 0 && point <= 0x10ffff ? String.fromCodePoint(point) : entity
    })
    .trim()
  return text || undefined
}

/** The first four-digit year in `value` (`2001-06-15`, `(2005)`, `March 7, 2005`). */
export function yearOf(value: unknown): number | undefined {
  if (typeof value !== 'string') return undefined
  const match = /(?:^|\D)(\d{4})(?!\d)/.exec(value)
  return match ? Number(match[1]) : undefined
}
