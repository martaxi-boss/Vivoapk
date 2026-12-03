import { useEffect, useId, useState, type FormEvent, type Ref } from 'react'
import {
  ArrowDownIcon,
  ArrowUpIcon,
  ChatTextIcon,
  CpuIcon,
  DeviceMobileIcon,
  DownloadSimpleIcon,
  FilmStripIcon,
  InfoIcon,
  PackageIcon,
  PauseIcon,
  PlayIcon,
  StopIcon,
  TelevisionSimpleIcon,
  WavesIcon,
  type Icon,
} from '@phosphor-icons/react'
import { useMutation, useQuery } from '@tanstack/react-query'
import {
  fetchBandwidth,
  fetchStatus,
  messageLiveSession,
  queryClient,
  queryKeys,
  stopLiveSession,
  userImageUrl,
  type LiveSession,
  type StreamInfo,
} from '@/api'
import {
  errorMessage,
  formatBitrate,
  formatClock,
  formatEpisode,
  formatSpan,
  relativeTime,
} from '@/format'
import { useI18n, type Messages } from '@/i18n'
import { webPlayerInPlace, webPlayerLink, webPlayerPath } from '@/jellyfinApps'
import {
  ArtShelf,
  ArtTile,
  Avatar,
  Badge,
  Block,
  Button,
  ConfirmDialog,
  cx,
  EmptyState,
  Field,
  FigureTile,
  IconButton,
  InlineError,
  Panel,
  ProgressBar,
  Row,
  RowList,
  Skeleton,
  StatusPill,
  Textarea,
  useToast,
} from '@/ui'
import { BandwidthChart } from './BandwidthChart'
import { idlePoll, playingPoll, titleOf, useLiveSessions } from './liveSessions'

/** How long a message shows on the device, in seconds. */
const messageSeconds = 10

const codecNames: Record<string, string> = {
  h264: 'H.264',
  hevc: 'HEVC',
  av1: 'AV1',
  vp9: 'VP9',
  mpeg2video: 'MPEG-2',
  aac: 'AAC',
  ac3: 'AC-3',
  eac3: 'E-AC-3',
  opus: 'Opus',
  flac: 'FLAC',
  truehd: 'TrueHD',
  dts: 'DTS',
  mp3: 'MP3',
}

const deliveryIcons: Record<string, Icon> = {
  directPlay: PlayIcon,
  remux: PackageIcon,
  conversion: CpuIcon,
  stream: WavesIcon,
}

/** A rate in bytes per second as a bitrate, as the dashboard shows bitrates: "8.2 Mbps". */
function rateText(bytesPerSecond: number, language: string): string {
  return formatBitrate(bytesPerSecond * 8, language)
}

/** A rate split into its figure and its unit ("8.2", "Mbps"), for a big figure. */
function rateParts(bytesPerSecond: number, language: string): { value: string; unit: string } {
  const text = rateText(bytesPerSecond, language)
  const space = text.lastIndexOf(' ')
  return { value: text.slice(0, space), unit: text.slice(space + 1) }
}

/**
 * Home's Bandwidth panel: what every play moves now, sent to apps and received from sources, as
 * two big figures refreshed with Playing now, whose arrows in the series colors name the lines of
 * the history under them; then the video conversions under way. Plays whose app reads the source
 * itself move nothing through Polyfin: a line under the figures says how many they leave out.
 */
export function Bandwidth({
  playing,
  onScreen,
  conversions,
  ref,
}: {
  /** Whether some playback is under way: the figures move only then. */
  playing: boolean
  /** Whether the panel is on screen: the history is read again only then. */
  onScreen: boolean
  /** The conversions under way and their limit, once Health tells them. */
  conversions?: { count: number; limit: number }
  ref?: Ref<HTMLElement>
}) {
  const { language, t } = useI18n()
  const text = t.dashboard.overview
  const total = useQuery({
    queryKey: queryKeys.bandwidth,
    queryFn: ({ signal }) => fetchBandwidth(signal),
    refetchInterval: playing ? playingPoll : idlePoll,
  })
  const sent = total.data && rateParts(total.data.sent, language)
  const received = total.data && rateParts(total.data.received, language)
  const redirected = total.data?.redirected ?? 0
  return (
    <Block ref={ref} title={text.bandwidth}>
      <Panel as="div">
        {total.isError && total.data === undefined ? (
          <InlineError onRetry={() => void total.refetch()} retrying={total.isFetching}>
            {errorMessage(t, total.error)}
          </InlineError>
        ) : sent && received ? (
          <>
            <div className="grid grid-cols-2 gap-4 max-md:gap-3">
              <FigureTile
                value={sent.value}
                unit={sent.unit}
                label={
                  <span className="flex items-center gap-1.5">
                    <ArrowUpIcon
                      size="1rem"
                      aria-hidden="true"
                      className="shrink-0 text-series-1"
                    />
                    {text.sentToApps}
                  </span>
                }
              />
              <FigureTile
                value={received.value}
                unit={received.unit}
                label={
                  <span className="flex items-center gap-1.5">
                    <ArrowDownIcon
                      size="1rem"
                      aria-hidden="true"
                      className="shrink-0 text-series-2"
                    />
                    {text.receivedFromSources}
                  </span>
                }
              />
            </div>
            {redirected > 0 && (
              <p className="mt-3 flex items-start gap-1.5 text-small text-ink-2">
                <InfoIcon size="1rem" aria-hidden="true" className="mt-0.5 shrink-0" />
                {text.notCounted(redirected)}
              </p>
            )}
          </>
        ) : (
          <div role="status" aria-label={t.common.loading} className="grid grid-cols-2 gap-4">
            {[0, 1].map((figure) => (
              <span key={figure} className="flex flex-col gap-3">
                <Skeleton className="h-8 w-20" />
                <Skeleton className="h-4 w-32" />
              </span>
            ))}
          </div>
        )}
        <BandwidthChart onScreen={onScreen} />
        {conversions && (
          <div className="mt-4 pt-1.5 shadow-[inset_0_1px_0] shadow-line-2">
            <RowList aria-label={text.conversions}>
              <Row
                to="/system/health#transcoder"
                title={<span className="text-body font-medium">{text.conversions}</span>}
                trailing={
                  <span className="figures font-semibold text-ink">
                    {text.conversionsOf(conversions.count, conversions.limit)}
                  </span>
                }
                className="min-h-12"
              />
            </RowList>
          </div>
        )}
      </Panel>
    </Block>
  )
}

/**
 * Playing now: each playback as a large art tile on its blurred poster, for administrators. The
 * lit tile opens wide and tells `onLight` whose poster tints the top of the page.
 */
export function PlayingNow({ onLight }: { onLight: (sessionId: string) => void }) {
  const { t } = useI18n()
  const live = t.dashboard.live
  const sessions = useLiveSessions()
  const playing = (sessions.data?.length ?? 0) > 0
  // Positions move on between refreshes, once a second, as players do, while some play.
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!playing) return
    const timer = window.setInterval(() => setNow(Date.now()), 1_000)
    return () => window.clearInterval(timer)
  }, [playing])
  const elapsed = Math.max(0, (now - sessions.dataUpdatedAt) / 1000)

  return (
    <Block title={live.title} count={sessions.data?.length} className="scroll-mt-24">
      <div id="now-playing" className="scroll-mt-24">
        {sessions.isPending ? (
          <div role="status" aria-label={t.common.loading} className="flex gap-4 max-md:flex-col">
            {[7, 5].map((grow) => (
              <div
                key={grow}
                style={{ flexGrow: grow }}
                className="flex basis-0 gap-5 rounded-tile bg-s1 px-5 pt-4.5 pb-4 max-md:rounded-panel max-md:p-3.5"
              >
                <Skeleton className="aspect-[400/560] w-[clamp(5rem,11.5vh,6.5rem)] rounded-art max-md:w-20" />
                <span className="flex flex-1 flex-col gap-2 pt-1">
                  <Skeleton className="h-3.5 w-36" />
                  <Skeleton className="h-7 w-48 max-w-full" />
                  <Skeleton className="h-4 w-24" />
                </span>
              </div>
            ))}
          </div>
        ) : sessions.isError ? (
          <InlineError onRetry={() => void sessions.refetch()} retrying={sessions.isFetching}>
            {errorMessage(t, sessions.error)}
          </InlineError>
        ) : sessions.data.length === 0 ? (
          <EmptyState icon={TelevisionSimpleIcon} title={live.empty}>
            {live.emptyHelp}
          </EmptyState>
        ) : (
          <ArtShelf label={live.title}>
            {sessions.data.map((session) => (
              <SessionTile
                key={session.id}
                session={session}
                elapsed={elapsed}
                onLight={() => onLight(session.id)}
              />
            ))}
          </ArtShelf>
        )}
      </div>
      <p className="sr-only">{live.autoRefresh}</p>
    </Block>
  )
}

/** A title's poster, `height` pixels high at most. */
export function posterUrl(posterId: string, height: number): string {
  return `/Items/${encodeURIComponent(posterId)}/Images/Primary?maxHeight=${height}&quality=85`
}

/**
 * One playback as an art tile. `mine` draws a member's own: "You" and the app on the device on
 * top, its facts when wide, and no Details, message or stop.
 */
function SessionTile({
  session,
  elapsed,
  onLight,
  mine = false,
}: {
  session: LiveSession
  elapsed: number
  onLight: () => void
  mine?: boolean
}) {
  const { language, t } = useI18n()
  const live = t.dashboard.live
  const toast = useToast()
  const item = session.item
  const title = titleOf(session, t)
  const runtime = item?.runtime ?? 0
  // A download's position is how far its file is made, told by the server alone.
  const position =
    session.paused || session.download
      ? session.position
      : Math.min(session.position + elapsed, runtime || Number.POSITIVE_INFINITY)
  const isChannel = item?.kind === 'channel'
  const art = item?.posterId || null
  const [confirming, setConfirming] = useState(false)
  const [messaging, setMessaging] = useState(false)
  const [details, setDetails] = useState(false)
  const detailsId = useId()
  const formId = useId()
  const status = useQuery({
    queryKey: queryKeys.status,
    queryFn: ({ signal }) => fetchStatus(signal),
  })
  // The title's page in the web player, as Recent activity links titles: the server tells whether
  // the signed-in user reaches it while the web player is served.
  const serverId = status.data?.serverId
  const link =
    item?.linked && serverId
      ? {
          ...webPlayerLink(webPlayerInPlace()),
          href: `${webPlayerPath}#/details?${new URLSearchParams({ id: item.id, serverId })}`,
        }
      : undefined

  const stop = useMutation({
    mutationFn: () => stopLiveSession(session.id),
    onSuccess: () => {
      setConfirming(false)
      toast(live.stopped, { tone: 'ok' })
      void queryClient.invalidateQueries({ queryKey: queryKeys.liveSessions })
    },
  })

  const subtitle =
    item?.kind === 'episode'
      ? `${formatEpisode(item.season, item.episode)}${item.seriesName ? ` · ${item.name}` : ''}`
      : item?.kind === 'movie'
        ? live.movie(item.year)
        : item && !isChannel && item.year > 0
          ? String(item.year)
          : ''
  const app = [session.device.app, session.device.appVersion].filter(Boolean).join(' ')
  const DeliveryIcon = deliveryIcons[session.delivery] ?? PlayIcon
  /** Where the version is read from: "Torrent · Its addon · 12 peers". */
  const origin =
    session.origin &&
    [
      live.origins[session.origin.kind] ?? session.origin.kind,
      session.origin.name,
      session.origin.kind === 'torrent' ? live.peers(session.origin.peers) : '',
    ]
      .filter(Boolean)
      .join(' · ')
  const where = session.shared
    ? live.sharedLink
    : session.download
      ? live.downloadOn(app, session.device.name)
      : session.device.name
  const timed = !isChannel && runtime > 0

  return (
    <ArtTile
      title={title}
      // A channel's logo is shown whole on a dark fill; a missing or broken poster gives the
      // frame the icon of its kind.
      poster={art !== null ? posterUrl(art, 600) : undefined}
      fit={isChannel ? 'contain' : 'cover'}
      fallback={isChannel ? <TelevisionSimpleIcon size="1em" /> : <FilmStripIcon size="1em" />}
      backdrop={art !== null ? posterUrl(art, 64) : undefined}
      onLight={onLight}
      link={link}
      top={
        <>
          <Avatar name={session.user.name} image={userImageUrl(session.user)} size="sm" />
          <span className="min-w-0 truncate">
            <b className="font-semibold text-ink">
              {mine ? t.dashboard.member.you : session.user.name}
            </b>
            {mine
              ? ` · ${session.download ? live.downloadOn(app, session.device.name) : live.appOn(app, session.device.name)}`
              : where && ` · ${where}`}
          </span>
        </>
      }
      meta={subtitle || undefined}
      tools={
        mine ? undefined : (
          <>
            <IconButton
              icon={InfoIcon}
              label={live.details}
              aria-expanded={details}
              aria-controls={detailsId}
              onClick={() => setDetails(!details)}
              className="bg-s2"
            />
            {session.controllable && (
              <>
                <IconButton
                  icon={ChatTextIcon}
                  label={live.messageTo(session.user.name)}
                  aria-expanded={messaging}
                  aria-controls={formId}
                  onClick={() => setMessaging(!messaging)}
                  className="bg-s2"
                />
                <IconButton
                  icon={StopIcon}
                  label={live.stopFor(session.user.name)}
                  danger
                  onClick={() => {
                    stop.reset()
                    setConfirming(true)
                  }}
                  className="bg-s2"
                />
              </>
            )}
          </>
        )
      }
      detail={
        mine ? (
          <dl className="figures mt-1 grid max-w-[28rem] gap-x-4 gap-y-1 sm:grid-cols-[auto_minmax(0,1fr)]">
            {origin && (
              <>
                <dt className="text-ink-3">{live.source}</dt>
                <dd className="min-w-0 break-words text-ink max-sm:mb-1">{origin}</dd>
              </>
            )}
            <dt className="text-ink-3">{live.qualityGroup}</dt>
            <dd className="text-ink">
              {session.user.qualityGroup > 0 ? `${session.user.qualityGroup}p` : live.original}
            </dd>
          </dl>
        ) : (
          <div className="flex flex-col gap-1">
            {origin && (
              <p className="flex min-w-0 items-center gap-2" title={origin}>
                <span className="min-w-0 truncate">{origin}</span>
              </p>
            )}
            {!session.controllable && (
              <p className="text-ink-3">
                {session.shared
                  ? live.sharedNotControllable
                  : session.download
                    ? live.downloadNotControllable
                    : live.notControllable}
              </p>
            )}
          </div>
        )
      }
      footer={
        <div className="flex flex-col">
          {timed && (
            <ProgressBar
              variant="playback"
              live={!session.paused}
              value={position / runtime}
              label={session.download ? live.downloadProgress(title) : live.progress(title)}
              valueText={`${formatClock(position)} / ${formatClock(runtime)}`}
            />
          )}
          <div
            className={cx(
              'flex flex-wrap items-center justify-between gap-x-4 gap-y-1 text-[1.0625rem] text-ink-2 max-md:text-micro',
              timed && 'mt-3',
            )}
          >
            <span className="figures">
              <b className="font-semibold text-ink">{formatClock(position)}</b>
              {timed && ` ${live.ofRuntime(formatClock(runtime))}`}
            </span>
            {session.download ? (
              <StatusPill tone="muted" icon={DownloadSimpleIcon}>
                {live.downloading}
              </StatusPill>
            ) : session.paused ? (
              <StatusPill tone="warn" icon={PauseIcon}>
                {live.paused}
              </StatusPill>
            ) : isChannel ? (
              <StatusPill tone="live">{live.liveChannel}</StatusPill>
            ) : runtime > 0 ? (
              <span>{live.remaining(formatSpan(runtime - position, language))}</span>
            ) : null}
          </div>
          <p className="figures mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-small text-ink-2 max-md:text-micro">
            {session.bandwidth.redirected ? (
              <span>{live.bandwidth.redirected}</span>
            ) : (
              <span className="flex items-center gap-1.5">
                <ArrowUpIcon size="0.9375rem" aria-hidden="true" className="shrink-0" />
                {live.bandwidth.sent(rateText(session.bandwidth.sent, language))}
              </span>
            )}
            {(session.origin !== null || session.bandwidth.received > 0) && (
              <span className="flex items-center gap-1.5">
                <ArrowDownIcon size="0.9375rem" aria-hidden="true" className="shrink-0" />
                {live.bandwidth.received(rateText(session.bandwidth.received, language))}
              </span>
            )}
            <span className="text-ink-3">
              {live.startedAt(relativeTime(session.startedAt, language, t.time.justNow))}
            </span>
          </p>
          {details && (
            <div id={detailsId} className="mt-3.5">
              <HowItPlays session={session} />
            </div>
          )}
          {messaging && (
            <div id={formId} className="mt-3.5">
              <MessageForm
                session={session}
                onClose={() => setMessaging(false)}
                onSent={() => {
                  setMessaging(false)
                  toast(live.messageSent, { tone: 'ok' })
                }}
              />
            </div>
          )}
          <ConfirmDialog
            open={confirming}
            onClose={() => setConfirming(false)}
            onConfirm={() => stop.mutate()}
            title={live.stopTitle}
            confirmLabel={live.stop}
            cancelLabel={t.common.cancel}
            tone="danger"
            busy={stop.isPending}
            error={stop.isError ? errorMessage(t, stop.error) : undefined}
          >
            {live.stopConfirm(session.user.name, title)}
          </ConfirmDialog>
        </div>
      }
    >
      <p className="flex flex-col gap-0.5">
        <strong className="flex items-center gap-1.5 text-body font-semibold text-ink">
          <DeliveryIcon size="1rem" aria-hidden="true" className="shrink-0" />
          {live.delivery[deliveryName(session)] ?? session.delivery}
        </strong>
        <span className="max-w-[46ch]">
          {session.delivery === 'directPlay' || session.sent === null
            ? live.deliveryHelp[deliveryName(session)]
            : `${streamText(session.source, language, live.unknown)} → ${streamText(session.sent, language, live.unknown)}`}
        </span>
      </p>
      {app && !mine && !session.shared && !session.download && (
        <p className="mt-2 flex min-w-0 items-center gap-2">
          <DeviceMobileIcon size="1rem" aria-hidden="true" className="shrink-0" />
          <span className="min-w-0 truncate">{app}</span>
        </p>
      )}
    </ArtTile>
  )
}

/**
 * A member's own playbacks, as wide art tiles under "Now playing", refreshed every 3 seconds as
 * an administrator's are. The server answers a member their own only. Nothing shows while they
 * play nothing, nor while the list loads or fails: it is not what their Home is for.
 */
export function MyPlayback({ onLight }: { onLight: (sessionId: string) => void }) {
  const { t } = useI18n()
  const live = t.dashboard.live
  const sessions = useLiveSessions()
  const playing = (sessions.data?.length ?? 0) > 0
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!playing) return
    const timer = window.setInterval(() => setNow(Date.now()), 1_000)
    return () => window.clearInterval(timer)
  }, [playing])
  const elapsed = Math.max(0, (now - sessions.dataUpdatedAt) / 1000)
  if (sessions.data === undefined || sessions.data.length === 0) return null
  return (
    <Block title={live.title}>
      <ArtShelf label={live.title}>
        {sessions.data.map((session) => (
          <SessionTile
            key={session.id}
            session={session}
            elapsed={elapsed}
            onLight={() => onLight(session.id)}
            mine
          />
        ))}
      </ArtShelf>
      <p className="sr-only">{live.autoRefresh}</p>
    </Block>
  )
}

function streamText(stream: StreamInfo | null, language: string, unknown: string): string {
  if (stream === null) return unknown
  const parts = [
    stream.height > 0 ? `${stream.height}p` : '',
    [stream.videoCodec, stream.audioCodec]
      .filter(Boolean)
      .map((codec) => codecNames[codec] ?? codec.toUpperCase())
      .join(' · '),
    stream.bitrate > 0 ? formatBitrate(stream.bitrate, language) : '',
  ].filter(Boolean)
  return parts.length > 0 ? parts.join(' · ') : unknown
}

/** A height as the dashboard names it: 4K, or 1080p. */
function heightName(height: number): string {
  return height === 2160 ? '4K' : `${height}p`
}

/**
 * Why the sent video is smaller than the source, null when it is not or when that is not known:
 * what set the size of the first quality, and that the app stepped down from it.
 */
function sizeLimitText(
  session: LiveSession,
  language: string,
  limits: Messages['dashboard']['live']['sizeLimits'],
): string | null {
  const { video, source, sent } = session
  if (video === null || source === null || sent === null) return null
  const stepped =
    video.steppedDownFrom > 0 ? limits.steppedDown(heightName(video.steppedDownFrom)) : null
  let reason: string | null = null
  switch (video.limitedBy) {
    case '':
    case 'source':
      break
    case 'bitrate': {
      const rate = formatBitrate(video.bitrateLimit, language)
      reason = video.bitrateLimitOf === 'user' ? limits.userBitrate(rate) : limits.appBitrate(rate)
      break
    }
    default:
      reason = limits[video.limitedBy](heightName(video.maxHeight))
  }
  if (stepped !== null) return reason === null ? stepped : `${reason} · ${stepped}`
  if (sent.width >= source.width && sent.height >= source.height) return null
  return reason
}

/**
 * Everything about how the file reaches the app: source, what is sent, encoder, reasons; then the
 * way the play goes, as the source sees it: the app's address, the path, the source's host, and
 * who the source sees reading it.
 */
function HowItPlays({ session }: { session: LiveSession }) {
  const { language, t } = useI18n()
  const live = t.dashboard.live
  const video = session.video
  const encoder =
    video === null
      ? session.delivery === 'directPlay'
        ? null
        : live.copied
      : `${video.hardware ? live.gpu(video.hardware) : live.cpu} · ${video.encoder}${
          video.toneMap ? ` · ${live.toneMapped}` : ''
        }${video.burnSubtitles ? ` · ${live.burned}` : ''}`
  const sizeLimit = sizeLimitText(session, language, live.sizeLimits)
  /** The quality played now among those offered, when the app may switch between several. */
  const quality =
    video !== null && video.qualities.length > 1
      ? live.qualityAmong(heightName(video.height), video.qualities.map(heightName).join(' · '))
      : null
  const rows = [
    { label: live.source, value: streamText(session.source, language, live.unknown) },
    ...(session.switchedVersion === ''
      ? []
      : [{ label: live.switchedVersion, value: session.switchedVersion }]),
    ...(session.delivery === 'directPlay'
      ? []
      : [{ label: live.sent, value: streamText(session.sent, language, live.unknown) }]),
    ...(quality === null ? [] : [{ label: live.qualityPlayed, value: quality }]),
    ...(sizeLimit === null ? [] : [{ label: live.sizeLimit, value: sizeLimit }]),
    ...(encoder === null ? [] : [{ label: live.encoder, value: encoder }]),
    {
      label: live.qualityGroup,
      value: session.user.qualityGroup > 0 ? `${session.user.qualityGroup}p` : live.original,
    },
  ]
  const way = live.bandwidth
  const origin = session.origin
  const redirected = session.bandwidth.redirected
  /** Who the source sees: a torrent's route, else the network that reads it. A folder sees no one. */
  const seen =
    origin === null || origin.kind === 'localFolder'
      ? null
      : origin.kind === 'torrent' && origin.route !== ''
        ? (way.routes[origin.route]?.(origin.routeName) ?? null)
        : redirected
          ? way.appNetwork
          : way.polyfinNetwork
  const network = [
    ...(session.device.address === ''
      ? []
      : [
          {
            label: way.appAddress,
            value: way.addressOn(session.device.address, session.device.local),
          },
        ]),
    { label: way.path, value: redirected ? way.redirected : way.throughPolyfin },
    ...(origin === null || origin.host === ''
      ? []
      : [{ label: way.sourceHost, value: origin.host }]),
    ...(seen === null ? [] : [{ label: way.sourceSees, value: seen }]),
  ]

  return (
    // Under the tile's rates, past a soft line: no box inside the tile.
    <div className="pt-3.5 text-small shadow-[inset_0_1px_0] shadow-line-2 max-md:pt-3 max-md:text-micro">
      {/* The tile tells this help already when it shows no streams in its place. */}
      {session.delivery !== 'directPlay' && session.sent !== null && (
        <p className="mb-2 text-ink-2">{live.deliveryHelp[deliveryName(session)]}</p>
      )}
      <dl className="grid gap-x-4 gap-y-1 sm:grid-cols-[auto_minmax(0,1fr)]">
        {rows.map((row) => (
          <div key={row.label} className="contents">
            <dt className="text-ink-3">{row.label}</dt>
            <dd className="figures break-words text-ink max-sm:mb-1">{row.value}</dd>
          </div>
        ))}
        {session.reasons.length > 0 && (
          <div className="contents">
            <dt className="text-ink-3">{live.why}</dt>
            <dd>
              <ul className="flex flex-wrap gap-1">
                {session.reasons.map((reason) => (
                  <li key={reason}>
                    <Badge>{t.dashboard.reasons[reason] ?? reason}</Badge>
                  </li>
                ))}
              </ul>
            </dd>
          </div>
        )}
        {/* A step apart from how it plays: the way it goes. */}
        {network.map((row, index) => (
          <div key={row.label} className="contents">
            <dt className={cx('text-ink-3', index === 0 && 'mt-2')}>{row.label}</dt>
            <dd
              className={cx('figures break-words text-ink max-sm:mb-1', index === 0 && 'sm:mt-2')}
            >
              {row.value}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  )
}

/**
 * How a tile names a playback's delivery: a conversion by what it converts, as Statistics name it
 * and as the Bandwidth panel counts video conversions.
 */
function deliveryName(session: LiveSession): string {
  if (session.delivery !== 'conversion') return session.delivery
  if (session.video !== null) return 'videoConversion'
  return session.audio !== null ? 'audioConversion' : 'conversion'
}

function MessageForm({
  session,
  onSent,
  onClose,
}: {
  session: LiveSession
  onSent: () => void
  onClose: () => void
}) {
  const { t } = useI18n()
  const live = t.dashboard.live
  const [text, setText] = useState('')
  const send = useMutation({
    mutationFn: () =>
      messageLiveSession(session.id, { text: text.trim(), timeout: messageSeconds }),
    onSuccess: () => {
      setText('')
      onSent()
    },
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (text.trim() !== '') send.mutate()
  }

  return (
    <form
      onSubmit={submit}
      className="flex flex-col gap-3 pt-3.5 shadow-[inset_0_1px_0] shadow-line-2 max-md:pt-3"
    >
      <Field
        label={live.messageLabel(session.device.name)}
        help={live.messageHint}
        error={send.isError ? errorMessage(t, send.error) : undefined}
      >
        <Textarea value={text} autoFocus rows={2} maxLength={500} required onValue={setText} />
      </Field>
      <div className="flex flex-wrap gap-2">
        <Button
          type="submit"
          variant="primary"
          icon={ChatTextIcon}
          loading={send.isPending}
          disabled={text.trim() === ''}
        >
          {live.send}
        </Button>
        <Button variant="ghost" onClick={onClose}>
          {t.common.cancel}
        </Button>
      </div>
    </form>
  )
}
