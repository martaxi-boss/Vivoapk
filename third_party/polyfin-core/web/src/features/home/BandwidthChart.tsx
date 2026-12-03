import { useId, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { ArrowDownIcon, ArrowUpIcon } from '@phosphor-icons/react'
import { useQuery } from '@tanstack/react-query'
import { bandwidthRanges, fetchBandwidthHistory, queryKeys, type BandwidthRange } from '@/api'
import { errorMessage, formatBitrate, formatBytes } from '@/format'
import { useI18n } from '@/i18n'
import { InlineError, Segmented, Skeleton } from '@/ui'

/**
 * The top of the chart's scale, in bits per second: the next 1, 2 or 5 times a power of ten at or
 * above the fastest rate, 1 Mbps at least, so that the scale reads as a round figure.
 */
function scaleTop(bitsPerSecond: number): number {
  const fastest = Math.max(bitsPerSecond, 1_000_000)
  const power = 10 ** Math.floor(Math.log10(fastest))
  return power * ([1, 2, 5].find((step) => power * step >= fastest) ?? 10)
}

/**
 * The line and the area under it of a series, in the chart's units: a step per unit across, the
 * height 0 to 100 down. A step not recorded breaks the line; a step recorded alone is drawn across
 * its width.
 */
function seriesPaths(heights: readonly (number | null)[]): { line: string; area: string } {
  let line = ''
  let area = ''
  let run: [number, number][] = []
  const flush = () => {
    if (run.length === 0) return
    const points: [number, number][] =
      run.length === 1
        ? [
            [run[0][0] - 0.5, run[0][1]],
            [run[0][0] + 0.5, run[0][1]],
          ]
        : run
    const through = points.map(([x, y]) => `${x.toFixed(2)} ${y.toFixed(2)}`).join('L')
    line += `M${through}`
    area += `M${points[0][0].toFixed(2)} 100L${through}L${points[points.length - 1][0].toFixed(2)} 100Z`
    run = []
  }
  heights.forEach((height, index) => {
    if (height === null) flush()
    else run.push([index + 0.5, height])
  })
  flush()
  return { line, area }
}

/**
 * The Bandwidth panel's history: what every play moved over the period chosen, sent to apps and
 * received from sources, as two lines in the series colors the figures above name, with the
 * period's totals. Pointing at the chart, a touch, or the arrow keys once it has the focus (it is
 * a slider for screen readers) read a moment: its time and both rates. It is read again each step
 * while `onScreen`.
 */
export function BandwidthChart({ onScreen }: { onScreen: boolean }) {
  const { language, t } = useI18n()
  const text = t.dashboard.overview
  const words = text.history
  const [range, setRange] = useState<BandwidthRange>('1h')
  // The moment read, by when its step started, in milliseconds: a refetch moves the steps along,
  // never the moment.
  const [activeAt, setActiveAt] = useState<number | null>(null)
  const plot = useRef<HTMLDivElement>(null)
  const helpId = useId()
  const history = useQuery({
    queryKey: queryKeys.bandwidthHistory(range),
    queryFn: ({ signal }) => fetchBandwidthHistory(range, signal),
    enabled: onScreen,
    refetchInterval: (query) => Math.max(10, query.state.data?.step ?? 10) * 1000,
  })
  const data = history.data
  const count = data?.sent.length ?? 0
  const step = data?.step ?? 1
  const rate = (bytes: number) => formatBitrate((bytes * 8) / step, language)
  const [sentTotal, receivedTotal] = [data?.sent ?? [], data?.received ?? []].map((values) =>
    values.reduce<number>((sum, bytes) => sum + (bytes ?? 0), 0),
  )
  const fastest = data
    ? Math.max(0, ...data.sent.map((bytes) => bytes ?? 0), ...data.received.map((b) => b ?? 0))
    : 0
  const top = scaleTop((fastest * 8) / step)
  const height = (bytes: number | null) =>
    bytes === null ? null : 100 - Math.min(100, ((bytes * 8) / step / top) * 100)
  const sent = data ? data.sent.map(height) : []
  const received = data ? data.received.map(height) : []
  const sentPaths = seriesPaths(sent)
  const receivedPaths = seriesPaths(received)
  // Over a day, the first and last moments share their time: the day tells them apart.
  const time = new Intl.DateTimeFormat(language, {
    weekday: count * step >= 86_400 ? 'short' : undefined,
    hour: 'numeric',
    minute: '2-digit',
    second: step < 60 ? '2-digit' : undefined,
  })
  const end = data ? new Date(data.end).getTime() : 0
  /** When the step at `index` started. */
  const startOf = (index: number) => new Date(end - (count - index) * step * 1000)
  const activeIndex =
    activeAt === null ? -1 : Math.round((activeAt - startOf(0).getTime()) / (step * 1000))
  const shown = activeIndex >= 0 && activeIndex < count ? activeIndex : null
  const read = (index: number) =>
    setActiveAt(startOf(Math.min(count - 1, Math.max(0, index))).getTime())
  const momentAt = (index: number) =>
    data && {
      time: time.format(startOf(index)),
      sent: data.sent[index],
      received: data.received[index],
    }
  const moment = (shown === null ? null : momentAt(shown)) ?? null
  // The slider's value: the moment read, else the last one, which the arrow keys start from.
  const valued = momentAt(shown ?? count - 1)
  const valueText = !valued
    ? undefined
    : valued.sent === null && valued.received === null
      ? `${valued.time}, ${words.notRecorded}`
      : `${valued.time}, ${rate(valued.sent ?? 0)} ${text.sentToApps}, ${rate(valued.received ?? 0)} ${text.receivedFromSources}`

  function point(event: PointerEvent<HTMLDivElement>) {
    const box = plot.current?.getBoundingClientRect()
    if (!box || box.width === 0 || count === 0) return
    read(Math.floor(((event.clientX - box.left) / box.width) * count))
  }

  function move(event: KeyboardEvent<HTMLDivElement>) {
    if (count === 0) return
    const last = count - 1
    const next =
      event.key === 'ArrowLeft' || event.key === 'ArrowDown'
        ? (shown ?? last) - 1
        : event.key === 'ArrowRight' || event.key === 'ArrowUp'
          ? shown === null
            ? last
            : shown + 1
          : event.key === 'Home'
            ? 0
            : event.key === 'End'
              ? last
              : undefined
    if (next !== undefined) {
      event.preventDefault()
      read(next)
    } else if (event.key === 'Escape' && shown !== null) {
      event.preventDefault()
      setActiveAt(null)
    }
  }

  return (
    <div className="mt-4">
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
        <Segmented
          size="compact"
          label={words.period}
          value={range}
          options={bandwidthRanges.map((value) => ({
            value,
            label: words.ranges[value],
            title: words.periods[value],
          }))}
          onChange={(value) => {
            setRange(value)
            setActiveAt(null)
          }}
        />
        {data && (
          <p className="figures ml-auto flex flex-wrap items-center gap-x-3 gap-y-1 text-small font-semibold text-ink">
            {/* Screen readers read each total's own label. */}
            <span aria-hidden="true" className="font-normal text-ink-2">
              {words.periodTotal}
            </span>
            <span className="flex items-center gap-1">
              <ArrowUpIcon size="0.9375rem" aria-hidden="true" className="shrink-0 text-series-1" />
              <span className="sr-only">{words.sentTotal} </span>
              {formatBytes(sentTotal, language)}
            </span>
            <span className="flex items-center gap-1">
              <ArrowDownIcon
                size="0.9375rem"
                aria-hidden="true"
                className="shrink-0 text-series-2"
              />
              <span className="sr-only">{words.receivedTotal} </span>
              {formatBytes(receivedTotal, language)}
            </span>
          </p>
        )}
      </div>
      {history.isError && data === undefined ? (
        <div className="mt-3">
          <InlineError onRetry={() => void history.refetch()} retrying={history.isFetching}>
            {errorMessage(t, history.error)}
          </InlineError>
        </div>
      ) : data === undefined ? (
        <div role="status" aria-label={t.common.loading} className="mt-2">
          <Skeleton className="h-[7.375rem] w-full" />
        </div>
      ) : (
        <>
          {/* The chart answers the pointer, a touch and the arrow keys; its focus, never on arrival,
              lights it as a row. A touch keeps its reading: the pointer leaves the chart as the
              finger lifts. */}
          <div
            role="slider"
            tabIndex={0}
            aria-label={words.chart}
            aria-describedby={helpId}
            aria-orientation="horizontal"
            aria-valuemin={0}
            aria-valuemax={count - 1}
            aria-valuenow={shown ?? count - 1}
            aria-valuetext={valueText}
            onKeyDown={move}
            onPointerMove={point}
            onPointerDown={point}
            onPointerLeave={(event) => {
              if (event.pointerType !== 'touch') setActiveAt(null)
            }}
            onBlur={() => setActiveAt(null)}
            className="relative -mx-3 mt-2 h-[5.875rem] touch-pan-y rounded-row px-3 pt-2 pb-1.5 outline-none focus-lit-row"
          >
            <span className="figures absolute top-2 left-3 text-micro leading-none text-ink-3">
              {formatBitrate(top, language)}
            </span>
            <div ref={plot} className="absolute inset-x-3 top-6.5 bottom-1.5">
              <div className="absolute inset-x-0 top-0 h-px bg-line-2" />
              <div className="absolute inset-x-0 bottom-0 h-px bg-line-3" />
              <svg
                viewBox={`0 0 ${Math.max(1, count)} 100`}
                preserveAspectRatio="none"
                aria-hidden="true"
                className="absolute inset-0 size-full overflow-visible"
              >
                <path d={receivedPaths.area} className="fill-series-2/10" />
                <path d={sentPaths.area} className="fill-series-1/10" />
                <path
                  d={receivedPaths.line}
                  fill="none"
                  strokeWidth={1.5}
                  strokeLinejoin="round"
                  vectorEffect="non-scaling-stroke"
                  className="stroke-series-2"
                />
                <path
                  d={sentPaths.line}
                  fill="none"
                  strokeWidth={1.5}
                  strokeLinejoin="round"
                  vectorEffect="non-scaling-stroke"
                  className="stroke-series-1"
                />
              </svg>
              {shown !== null && (
                <div
                  aria-hidden="true"
                  className="pointer-events-none absolute inset-y-0 w-px -translate-x-1/2 bg-ink-3"
                  style={{ left: `${((shown + 0.5) / count) * 100}%` }}
                >
                  {[
                    { at: sent[shown], color: 'bg-series-1' },
                    { at: received[shown], color: 'bg-series-2' },
                  ].map(
                    ({ at, color }) =>
                      at !== null && (
                        <span
                          key={color}
                          className={`absolute left-1/2 size-2 -translate-x-1/2 -translate-y-1/2 rounded-full ${color}`}
                          style={{ top: `${at}%` }}
                        />
                      ),
                  )}
                </div>
              )}
            </div>
          </div>
          {/* Under the chart, its start and end, or the moment read. */}
          <div
            aria-hidden="true"
            className="figures mt-1 flex min-h-5 flex-wrap items-center justify-between gap-x-3 text-micro text-ink-3"
          >
            {moment === null ? (
              <>
                <span>{time.format(startOf(0))}</span>
                <span>{time.format(startOf(count))}</span>
              </>
            ) : (
              <span className="flex flex-wrap items-center gap-x-3 text-ink-2">
                <b className="font-semibold text-ink">{moment.time}</b>
                {moment.sent === null && moment.received === null ? (
                  <span>{words.notRecorded}</span>
                ) : (
                  <>
                    <span className="flex items-center gap-1">
                      <ArrowUpIcon size="0.875rem" className="shrink-0 text-series-1" />
                      {rate(moment.sent ?? 0)}
                    </span>
                    <span className="flex items-center gap-1">
                      <ArrowDownIcon size="0.875rem" className="shrink-0 text-series-2" />
                      {rate(moment.received ?? 0)}
                    </span>
                  </>
                )}
              </span>
            )}
          </div>
          <p id={helpId} className="sr-only">
            {words.chartHelp}
          </p>
        </>
      )}
    </div>
  )
}
