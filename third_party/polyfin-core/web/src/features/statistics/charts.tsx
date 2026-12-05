import { useId, useRef, useState } from 'react'
import { CaretDownIcon } from '@phosphor-icons/react'
import type { MethodGroup } from '@/api'
import { formatHour, formatSpan } from '@/format'
import { useI18n } from '@/i18n'
import { useScrollFade } from '@/ui'

/**
 * The colors of a chart's series (users, play methods), in order: the `series` tokens, hues apart
 * from the state colors (green, amber, red), so that a user never reads as a state, each with 3:1 or
 * more against a tile; a legend always names them. Past them, the others share the quiet ink.
 */
const seriesColors = [
  'var(--color-series-1)',
  'var(--color-series-2)',
  'var(--color-series-3)',
  'var(--color-series-4)',
  'var(--color-series-5)',
]
const otherColor = 'var(--color-ink-3)'

/** The color of the series at `index`, as a CSS color. */
export const seriesColor = (index: number) => seriesColors[index] ?? otherColor

const methodIndex: Record<MethodGroup, number> = {
  direct_play: 0,
  direct_stream: 1,
  video_conversion: 2,
  audio_conversion: 3,
  conversion: 4,
  '': -1,
}

/** A chart's ground: a tile with no border. */
const tile = 'rounded-panel bg-s1 px-5 py-4.5 max-md:px-4 max-md:py-4'

/** A line of a bar's panel: a name, and what it did. */
export type BarLine = { key: string; label: string; detail: string }

/**
 * A thing compared: a label, a detail, its value; `lines`, when given, are listed in a panel under
 * its bar, which its label opens and closes.
 */
export type BarItem = {
  key: string
  label: string
  detail: string
  value: number
  lines?: readonly BarLine[]
}

/** Things compared by a value: a label and a detail above a bar as long as its share of the largest. */
export function BarList({ items, label }: { items: readonly BarItem[]; label: string }) {
  const largest = Math.max(1, ...items.map((item) => item.value))
  return (
    <ol aria-label={label} className="space-y-4">
      {items.map((item) => (
        <BarRow key={item.key} item={item} share={item.value / largest} />
      ))}
    </ol>
  )
}

/** A row of BarList; its label opens and closes the panel of its lines, when it has some. */
function BarRow({ item, share }: { item: BarItem; share: number }) {
  const [open, setOpen] = useState(false)
  const panelId = useId()
  const lines = item.lines ?? []
  return (
    <li>
      <div className="flex flex-wrap items-baseline justify-between gap-x-4">
        {lines.length > 0 ? (
          <button
            type="button"
            aria-expanded={open}
            aria-controls={panelId}
            onClick={() => setOpen(!open)}
            className="focus-lit -mx-1 flex min-w-0 cursor-pointer items-center gap-1.5 rounded-control px-1 text-left text-control font-medium text-ink hover:text-link aria-expanded:[&>svg]:rotate-180"
          >
            <span className="min-w-0 truncate">{item.label}</span>
            <CaretDownIcon
              size="0.875rem"
              aria-hidden="true"
              className="shrink-0 text-ink-3 transition-transform duration-200 ease-nuit"
            />
          </button>
        ) : (
          <span className="min-w-0 truncate text-control font-medium text-ink">{item.label}</span>
        )}
        <span className="figures shrink-0 text-small text-ink-2">{item.detail}</span>
      </div>
      <div className="mt-2 h-2 overflow-hidden rounded-full bg-s3" aria-hidden="true">
        <div
          className="h-full rounded-full"
          style={{ width: `${share * 100}%`, backgroundColor: seriesColor(0) }}
        />
      </div>
      {open && (
        <ul
          id={panelId}
          aria-label={item.label}
          className="mt-2 grid gap-x-6 gap-y-1 rounded-row bg-s1 px-3 py-2 text-small sm:grid-cols-2"
        >
          {lines.map((line) => (
            <li key={line.key} className="flex min-w-0 items-baseline justify-between gap-x-3">
              <span className="min-w-0 truncate text-ink">{line.label}</span>
              <span className="figures shrink-0 text-ink-2">{line.detail}</span>
            </li>
          ))}
        </ul>
      )}
    </li>
  )
}

export type TimeColumn = {
  key: string
  /** The day or month, as the language writes it. */
  label: string
  /** Seconds played by each user, in the order of the users' colors. */
  parts: { index: number; played: number }[]
  played: number
}

/** Hours watched per day or month: one column each, stacked by user. */
export function TimeChart({ columns, label }: { columns: readonly TimeColumn[]; label: string }) {
  const { language, t } = useI18n()
  const largest = Math.max(1, ...columns.map((column) => column.played))
  const ticks =
    columns.length > 1 ? [0, Math.floor((columns.length - 1) / 2), columns.length - 1] : [0]
  return (
    <figure aria-label={label} className={tile}>
      <div className="flex h-48 items-end gap-[0.1875rem] max-md:h-40 max-md:gap-px" role="list">
        {columns.map((column) => {
          const text = t.statistics.bar(column.label, formatSpan(column.played, language))
          return (
            <div
              key={column.key}
              role="listitem"
              title={text}
              aria-label={text}
              className="flex h-full min-w-0 flex-1 flex-col-reverse overflow-hidden rounded-t-[0.25rem] hover:bg-s2"
            >
              {column.parts.map((part) => (
                <div
                  key={part.index}
                  className="w-full"
                  style={{
                    height: `${(part.played / largest) * 100}%`,
                    backgroundColor: seriesColor(part.index),
                  }}
                />
              ))}
            </div>
          )
        })}
      </div>
      <div className="mt-3 flex justify-between text-micro text-ink-2 figures" aria-hidden="true">
        {ticks.map((index) => (
          <span key={index}>{columns[index]?.label}</span>
        ))}
      </div>
    </figure>
  )
}

/** The share of each play method in the playbacks, as one bar and a legend. */
export function MethodShare({
  methods,
}: {
  methods: readonly { method: MethodGroup; plays: number; played: number }[]
}) {
  const { language, t } = useI18n()
  const text = t.statistics
  const total = Math.max(
    1,
    methods.reduce((sum, m) => sum + m.plays, 0),
  )
  const percent = new Intl.NumberFormat(language, { style: 'percent', maximumFractionDigits: 0 })
  return (
    <div className={tile}>
      <div className="flex h-3 gap-[0.1875rem] overflow-hidden rounded-full" aria-hidden="true">
        {methods.map((m) => (
          <div
            key={m.method}
            style={{
              width: `${(m.plays / total) * 100}%`,
              backgroundColor: seriesColor(methodIndex[m.method]),
            }}
          />
        ))}
      </div>
      <ul className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {methods.map((m) => (
          <li key={m.method} className="flex items-start gap-3">
            <span
              aria-hidden="true"
              className="mt-1.5 size-3 shrink-0 rounded-full"
              style={{ backgroundColor: seriesColor(methodIndex[m.method]) }}
            />
            <span>
              <span className="text-control font-medium text-ink">
                {text.methodNames[m.method]}
              </span>
              <span className="block text-small text-ink-2 figures">
                {text.share(percent.format(m.plays / total))} · {formatSpan(m.played, language)}
              </span>
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
}

/** The hours of the week, Monday first, each as strong as how long was watched in it. */
export function HourGrid({ hours, label }: { hours: readonly number[]; label: string }) {
  const { language, t } = useI18n()
  const largest = Math.max(1, ...hours)
  const weekday = new Intl.DateTimeFormat(language, { weekday: 'short' })
  // 1 January 2024 was a Monday.
  const days = Array.from({ length: 7 }, (_, day) => weekday.format(new Date(2024, 0, 1 + day)))
  // On a phone the week scrolls sideways inside its tile, its edges fading.
  const scroller = useRef<HTMLDivElement>(null)
  useScrollFade(scroller)
  return (
    <figure aria-label={label} className={tile}>
      <div ref={scroller} className="scroll-fade overflow-x-auto">
        <div
          className="grid min-w-[38.75rem] gap-1"
          style={{ gridTemplateColumns: '4.15625rem repeat(24, minmax(0, 1fr))' }}
        >
          {days.map((day, row) => (
            <div key={day} className="contents">
              <span className="pr-2 text-micro leading-5 text-ink-2">{day}</span>
              {Array.from({ length: 24 }, (_, hour) => {
                const played = hours[row * 24 + hour] ?? 0
                const text = t.statistics.hoursCell(
                  day,
                  formatHour(hour, language),
                  formatSpan(played, language),
                )
                return (
                  <span
                    key={hour}
                    title={text}
                    aria-label={text}
                    role="img"
                    className="h-5 rounded-check bg-s3"
                    style={
                      played > 0
                        ? {
                            backgroundColor: seriesColor(0),
                            opacity: 0.2 + 0.8 * (played / largest),
                          }
                        : undefined
                    }
                  />
                )
              })}
            </div>
          ))}
          <span />
          {Array.from({ length: 24 }, (_, hour) => (
            <span
              key={hour}
              className="pt-1 text-micro whitespace-nowrap text-ink-2 figures"
              aria-hidden="true"
            >
              {hour % 6 === 0 ? formatHour(hour, language) : ''}
            </span>
          ))}
        </div>
      </div>
    </figure>
  )
}
