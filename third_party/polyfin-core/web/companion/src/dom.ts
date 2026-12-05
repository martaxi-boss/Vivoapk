// Small DOM builders for the badge and its menu. No innerHTML: some sites enforce Trusted Types.

const svgNs = 'http://www.w3.org/2000/svg'

type Children = (Node | string | null | undefined | false)[]

/**
 * A text, drawn as generated content by the style sheets' `[data-text]::before` rule: the page's
 * window.find does not search it, while screen readers read it. `data-text` changes it.
 */
export function text(value: string): HTMLSpanElement {
  const span = document.createElement('span')
  span.setAttribute('data-text', value)
  return span
}

/** An element with its attributes and children, its texts drawn as generated content. */
export function h<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attributes: Record<string, string> = {},
  ...children: Children
): HTMLElementTagNameMap[K] {
  const element = document.createElement(tag)
  for (const [name, value] of Object.entries(attributes)) element.setAttribute(name, value)
  for (const child of children) {
    if (child) element.append(typeof child === 'string' ? text(child) : child)
  }
  return element
}

function svg(
  viewBox: string,
  shapes: [string, Record<string, string>][],
  className: string,
): SVGSVGElement {
  const root = document.createElementNS(svgNs, 'svg')
  root.setAttribute('viewBox', viewBox)
  root.setAttribute('class', className)
  root.setAttribute('aria-hidden', 'true')
  for (const [tag, attributes] of shapes) {
    const shape = document.createElementNS(svgNs, tag)
    for (const [name, value] of Object.entries(attributes)) shape.setAttribute(name, value)
    root.append(shape)
  }
  return root
}

/** The Polyfin logo, as assets/polyfin.svg draws it. */
export function logo(): SVGSVGElement {
  const parts: [string, string][] = [
    ['15.50,86.20 31.92,63.21 46.70,86.20', '#6D4AFF'],
    ['52.91,86.20 68.08,55.86 84.94,86.20', '#4C3FD9'],
    ['34.91,61.20 64.70,54.58 49.80,84.37', '#5B63F6'],
    ['36.10,57.25 50.25,36.80 64.41,50.95', '#3E8EF7'],
    ['52.66,34.11 73.22,16.71 66.89,48.35', '#22D3EE'],
  ]
  return svg(
    '0 0 100 100',
    parts.map(([points, color]) => [
      'polygon',
      { points, fill: color, stroke: color, 'stroke-width': '2.4', 'stroke-linejoin': 'round' },
    ]),
    'logo',
  )
}

const stroke = {
  fill: 'none',
  stroke: 'currentColor',
  'stroke-width': '2',
  'stroke-linecap': 'round',
  'stroke-linejoin': 'round',
}

const icons = {
  check: [['path', { d: 'M5 12.5l4.5 4.5L19 7.5', ...stroke }]],
  chevron: [['path', { d: 'M9 5l7 7-7 7', ...stroke }]],
  back: [['path', { d: 'M15 5l-7 7 7 7', ...stroke }]],
  open: [
    [
      'path',
      {
        d: 'M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5',
        ...stroke,
      },
    ],
  ],
  play: [['path', { d: 'M7 4.5v15l12.5-7.5z', ...stroke }]],
  bolt: [['path', { d: 'M13 3L5 13.5h6L10 21l8-10.5h-6z', ...stroke }]],
  heart: [
    [
      'path',
      {
        d: 'M12 20s-7.5-4.6-7.5-10A4.2 4.2 0 0 1 12 7.6 4.2 4.2 0 0 1 19.5 10c0 5.4-7.5 10-7.5 10z',
        ...stroke,
      },
    ],
  ],
  bookmark: [['path', { d: 'M6.5 4h11v16l-5.5-4-5.5 4z', ...stroke }]],
  list: [['path', { d: 'M4 6h16M4 12h10M4 18h7M17 15v6M14 18h6', ...stroke }]],
  tv: [['path', { d: 'M3.5 6h17v11h-17zM8 21h8', ...stroke }]],
  globe: [
    [
      'path',
      {
        d: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM3 12h18M12 3c2.5 2.6 3.5 5.6 3.5 9s-1 6.4-3.5 9c-2.5-2.6-3.5-5.6-3.5-9s1-6.4 3.5-9z',
        ...stroke,
      },
    ],
  ],
  search: [
    ['path', { d: 'M10.5 4a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13zM15.5 15.5L20 20', ...stroke }],
  ],
  plus: [['path', { d: 'M12 5v14M5 12h14', ...stroke }]],
  signOut: [['path', { d: 'M10 4H5v16h5M15 8l4 4-4 4M19 12H9', ...stroke }]],
} satisfies Record<string, [string, Record<string, string>][]>

export type IconName = keyof typeof icons

export function icon(name: IconName): SVGSVGElement {
  return svg('0 0 24 24', icons[name], 'icon')
}
