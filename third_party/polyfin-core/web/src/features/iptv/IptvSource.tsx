import { BroadcastIcon, MagnifyingGlassIcon, SparkleIcon, StopIcon } from '@phosphor-icons/react'
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router'
import { useMutation, useQuery } from '@tanstack/react-query'
import {
  describeIptvTitles,
  fetchAddons,
  fetchIptvDescriptions,
  fetchLineupChannels,
  previewSource,
  queryClient,
  queryKeys,
  scanTuner,
  stopDescribingIptvTitles,
  updateIptvSource,
  type Addon,
  type DescriptionRun,
  type IptvOptions,
  type IptvSource as Source,
  type IptvTuner,
  type Scope,
} from '@/api'
import { useSessionUser } from '@/app/session'
import { invalidateLineup, iptvCatalog, lineupPath } from '@/features/iptv/lineup'
import { Fact, Facts, Group } from '@/features/sources/parts'
import { errorMessage, formatSpan } from '@/format'
import { useI18n, type Messages } from '@/i18n'
import {
  AlertTile,
  Button,
  ButtonLink,
  ConfirmDialog,
  cx,
  EmptyState,
  FieldError,
  FigureTile,
  InlineError,
  Notice,
  ProgressBar,
  RelativeTime,
  Row,
  RowList,
  SaveBar,
  SettingRow,
  SkeletonRows,
  StatusPill,
  Tabs,
  TextLink,
  useToast,
} from '@/ui'
import CatalogGuides from './CatalogGuides'
import Categories from './Categories'
import Channels from './Channels'
import { optionsChanges, optionsValid, SourceOptions } from './ImportOptions'
import Mappings from './Mappings'
import { useNumber } from './shared'

const lineupSections = [
  'summary',
  'options',
  'categories',
  'channels',
  'guides',
  'mapping',
] as const
type LineupSection = (typeof lineupSections)[number]

/** The sections about live channels, hidden while the source does not import them. */
const liveSections: ReadonlySet<LineupSection> = new Set([
  'categories',
  'channels',
  'guides',
  'mapping',
])

/** Whether an address names one of the six parts (none names the Summary). */
export const isLineupSection = (section: string | undefined) =>
  section === undefined || (lineupSections as readonly string[]).includes(section)

/** How many channels the Summary lists before leading to Channels. */
const summaryChannels = 6

/**
 * One IPTV source's page under its head (and its alert, when its download failed), part by part:
 * its six words (Summary, Import options, Categories, Channels, Guides, Guide mapping), then the
 * part the address names. The Summary holds its figures, its first channels, `forWhom` (Enabled,
 * Used by, Order) and its lists.
 */
export function IptvSource({
  scope,
  addon: given,
  section: named,
  forWhom,
}: {
  scope: Scope
  addon: Addon
  section?: string
  forWhom: ReactNode
}) {
  const { t } = useI18n()
  const id = given.id
  // A tuner's scan under way is followed until it ends.
  const addons = useQuery({
    queryKey: queryKeys.addons(scope),
    queryFn: ({ signal }) => fetchAddons(scope, signal),
    refetchInterval: (query) =>
      query.state.data?.some((item) => item.id === id && item.source?.tuner?.scan) ? 2000 : false,
  })
  const addon = addons.data?.find((item) => item.id === id && item.source !== null) ?? given
  const source = addon.source
  if (source === null) return null
  const section = (named ?? 'summary') as LineupSection
  const liveTv = source.options.liveTv

  return (
    <>
      <p className="mt-3 max-w-measure text-lead text-ink-2">{t.lineup.description}</p>
      <Tabs
        variant="underline"
        label={t.lineup.sectionsLabel}
        className="mt-3"
        items={lineupSections
          .filter((name) => liveTv || !liveSections.has(name))
          .map((name) => ({
            id: name,
            label: t.lineup.sections[name],
            to: lineupPath(scope, id, name === 'summary' ? undefined : name),
            end: true,
          }))}
      />
      <div className="mt-5">
        {section === 'summary' ? (
          <Summary scope={scope} addon={addon} source={source} forWhom={forWhom} />
        ) : section === 'options' ? (
          <Options
            key={id}
            scope={scope}
            id={id}
            source={source}
            xtream={addon.kind === 'xtream'}
          />
        ) : !liveTv ? (
          <LiveOff scope={scope} id={id} />
        ) : section === 'categories' ? (
          <Categories scope={scope} id={id} />
        ) : section === 'channels' ? (
          <Channels scope={scope} id={id} />
        ) : section === 'guides' ? (
          <CatalogGuides
            scope={scope}
            target={iptvCatalog(id)}
            mappingPath={lineupPath(scope, id, 'mapping')}
            onChanged={() => invalidateLineup(scope, id)}
          />
        ) : (
          <Mappings
            scope={scope}
            target={iptvCatalog(id)}
            onChanged={() => {
              // The line-up's counts follow; the mapping list keeps its rows until it is read again.
              void queryClient.invalidateQueries({ queryKey: queryKeys.lineup(scope, id) })
              void queryClient.invalidateQueries({ queryKey: queryKeys.scope(scope) })
            }}
          />
        )}
      </div>
    </>
  )
}

/** Where the Live TV sections would be, while the source does not import live channels. */
function LiveOff({ scope, id }: { scope: Scope; id: string }) {
  const { t } = useI18n()
  return (
    <EmptyState
      icon={BroadcastIcon}
      title={t.lineup.content.liveOff}
      action={
        <ButtonLink to={lineupPath(scope, id, 'options')}>
          {t.lineup.content.liveOffAction}
        </ButtonLink>
      }
    />
  )
}

/** A figure that opens the part it counts, lit on focus. */
function FigureLink({ to, children }: { to?: string; children: ReactNode }) {
  if (to === undefined) return children
  return (
    <Link
      to={to}
      className="focus-lit-row block rounded-row hover:[&>div]:bg-s2 focus-visible:[&>div]:bg-transparent [&>div]:h-full"
    >
      {children}
    </Link>
  )
}

function Summary({
  scope,
  addon,
  source,
  forWhom,
}: {
  scope: Scope
  addon: Addon
  source: Source
  forWhom: ReactNode
}) {
  const { t } = useI18n()
  const number = useNumber()
  const text = t.lineup.summary
  const lineup = source.lineup
  const vod = source.vod
  const { liveTv, movies, series } = source.options
  const vodPath = scope === 'shared' ? '/libraries' : '/me/sources'
  // Told of the server's sources and of an administrator's own (see SourceDetail).
  const administrator = useSessionUser().isAdministrator
  const network = scope === 'shared' || administrator ? addon.network : ''
  const figures = 'grid grid-cols-4 gap-2.5 max-lg:grid-cols-2'
  return (
    <div>
      {source.tuner !== null && (
        <TunerPart scope={scope} id={addon.id} source={source} tuner={source.tuner} />
      )}
      {liveTv ? (
        <Group title={t.lineup.content.liveTitle} className="first:mt-0">
          <div className={figures}>
            <FigureLink to={lineupPath(scope, addon.id, 'categories')}>
              <FigureTile
                value={number(lineup.enabledCategories)}
                total={number(lineup.categories)}
                label={text.categories}
              />
            </FigureLink>
            <FigureLink to={lineupPath(scope, addon.id, 'channels')}>
              <FigureTile
                value={number(lineup.shownChannels)}
                total={number(lineup.channels)}
                label={text.shown}
              />
            </FigureLink>
            <FigureLink to={lineupPath(scope, addon.id, 'mapping')}>
              <FigureTile
                value={number(lineup.mapped)}
                label={text.mapped}
                tone={lineup.unmapped > 0 ? 'warn' : undefined}
              />
            </FigureLink>
            <FigureTile value={number(source.channels)} label={text.entries} />
          </div>
          {lineup.unmapped > 0 && (
            <Notice
              tone="warn"
              className="mt-3"
              action={
                <TextLink to={lineupPath(scope, addon.id, 'mapping')}>
                  {t.lineup.openMapping}
                </TextLink>
              }
            >
              {t.lineup.unmappedNotice(number(lineup.unmapped))}
            </Notice>
          )}
          {lineup.archived > 0 && (
            <Notice
              className="mt-3"
              action={
                <TextLink to={`${lineupPath(scope, addon.id, 'channels')}?archive=yes`}>
                  {t.lineup.openArchived}
                </TextLink>
              }
            >
              {t.lineup.archivedNotice(lineup.archived, number(lineup.archived))}
            </Notice>
          )}
        </Group>
      ) : (
        <LiveOff scope={scope} id={addon.id} />
      )}
      {liveTv && <SummaryChannels scope={scope} id={addon.id} total={lineup.channels} />}
      {(movies || series) && (
        <Group title={text.vodTitle}>
          <div className={figures}>
            {movies && (
              <FigureLink to={vodPath}>
                <FigureTile
                  value={number(vod.shownMovies)}
                  total={number(vod.movies)}
                  label={text.movies}
                />
              </FigureLink>
            )}
            {series && (
              <>
                <FigureLink to={vodPath}>
                  <FigureTile
                    value={number(vod.shownSeries)}
                    total={number(vod.series)}
                    label={text.series}
                  />
                </FigureLink>
                <FigureTile value={number(vod.episodes)} label={text.episodes} />
              </>
            )}
          </div>
          {addon.kind === 'xtream' && (
            <DescriptionsPart
              scope={scope}
              id={addon.id}
              options={source.options}
              administrator={administrator}
            />
          )}
        </Group>
      )}
      {forWhom}
      <Group title={text.listTitle}>
        <Facts>
          {[
            { label: t.iptv.lastFetch, iso: source.fetchedAt, none: t.iptv.never },
            { label: text.lastAttempt, iso: source.checkedAt, none: t.iptv.never },
            { label: t.iptv.nextFetch, iso: source.nextAt, none: '–' },
          ].map((item) => (
            <Fact key={item.label} label={item.label}>
              {item.iso ? <RelativeTime iso={item.iso} /> : item.none}
            </Fact>
          ))}
          <Fact label={t.iptv.address}>
            <span className="font-mono text-small break-all">{source.address}</span>
          </Fact>
          {network !== '' && <Fact label={t.sources.network}>{t.sources.networks[network]}</Fact>}
        </Facts>
        <p className="mt-4 max-w-measure px-2 text-small text-ink-3">{text.refreshHelp}</p>
      </Group>
    </div>
  )
}

/** Whether the description of a source's titles is waiting or running. */
function describing(run: DescriptionRun | null): boolean {
  return run !== null && (run.state === 'queued' || run.state === 'running')
}

/**
 * Metadata descriptions: how describing an Xtream account's titles with the metadata addons
 * stands, followed until a run under way ends, its last run since the server started while it
 * waits or runs, or once stopped or failed, and for an administrator one button, Describe titles
 * now, after a confirmation telling how many titles and about how long, or Stop describing, which
 * keeps the focus as its label changes. A member sees the counts of their own source only. The
 * start and the end of a run are announced, its progress is not.
 */
function DescriptionsPart({
  scope,
  id,
  options,
  administrator,
}: {
  scope: Scope
  id: string
  options: IptvOptions
  administrator: boolean
}) {
  const { t, language } = useI18n()
  const toast = useToast()
  const number = useNumber()
  const text = t.lineup.descriptions
  const [confirming, setConfirming] = useState(false)
  const query = useQuery({
    queryKey: queryKeys.iptvDescriptions(scope, id),
    queryFn: ({ signal }) => fetchIptvDescriptions(scope, id, signal),
    refetchInterval: (query) => (describing(query.state.data?.run ?? null) ? 2000 : false),
  })
  const run = query.data?.run ?? null
  // Announced as the run's state changes once read, not at each count.
  const state = query.data === undefined ? undefined : (run?.state ?? null)
  const [seen, setSeen] = useState(state)
  const [announced, setAnnounced] = useState('')
  if (seen !== state) {
    setSeen(state)
    if (seen !== undefined) setAnnounced(announcement(text, run, number))
  }
  const invalidate = () =>
    void queryClient.invalidateQueries({ queryKey: queryKeys.iptvDescriptions(scope, id) })
  const start = useMutation({
    mutationFn: () => describeIptvTitles(scope, id),
    onSuccess: () => setConfirming(false),
    onSettled: invalidate,
  })
  const stop = useMutation({
    mutationFn: () => stopDescribingIptvTitles(scope, id),
    onError: (error) => toast(errorMessage(t, error), { tone: 'danger' }),
    onSettled: invalidate,
  })
  if (query.isError) {
    return (
      <div className="mt-3">
        <FieldError>{errorMessage(t, query.error)}</FieldError>
      </div>
    )
  }
  const descriptions = query.data
  if (descriptions === undefined) return null
  const running = describing(run)
  // Rounded up to the minute, at the pace: only the titles that ask an addon take a turn, those described
  // from the database, or that no addon serves, take none; a refresh sharing the pace, or an addon's pause, lengthens it.
  const span = formatSpan(Math.ceil((descriptions.waiting * descriptions.pace) / 60) * 60, language)
  return (
    <div className="mt-3 rounded-row bg-s1 px-4 py-3.5 max-md:px-3.5">
      <p role="status" className="sr-only">
        {announced}
      </p>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h4 className="text-control font-semibold text-ink">{text.title}</h4>
          <p className="figures mt-0.5 text-small text-ink-2">
            {text.counts(
              number(descriptions.described),
              number(descriptions.titles),
              number(descriptions.notFound),
              number(descriptions.noId),
            )}
          </p>
          {descriptions.failed > 0 && (
            <p className="figures mt-0.5 text-small text-ink-2">
              {text.failing(descriptions.failed, number(descriptions.failed))}
            </p>
          )}
          <RunStatus run={run} />
        </div>
        {administrator && (
          <Button
            icon={running ? StopIcon : SparkleIcon}
            loading={stop.isPending}
            disabled={!running && (!options.enrichment || descriptions.waiting === 0)}
            onClick={() => {
              if (running) {
                stop.mutate()
                return
              }
              start.reset()
              setConfirming(true)
            }}
          >
            {running ? text.stop : text.start}
          </Button>
        )}
      </div>
      <p className="mt-2 max-w-measure text-small text-ink-3">
        {!options.enrichment
          ? text.enrichmentOff
          : !administrator
            ? text.memberHelp
            : descriptions.waiting === 0
              ? text.nothingWaiting
              : text.help}
      </p>
      {administrator && (
        <ConfirmDialog
          open={confirming}
          onClose={() => setConfirming(false)}
          onConfirm={() => start.mutate()}
          title={text.confirmTitle(descriptions.waiting, number(descriptions.waiting))}
          confirmLabel={text.start}
          tone="primary"
          busy={start.isPending}
          error={start.isError ? errorMessage(t, start.error) : undefined}
        >
          {text.confirmBody(number(descriptions.pace), span, options.metadataNames)}
        </ConfirmDialog>
      )}
    </div>
  )
}

/** What a run's state is announced as: its start, or how it ended. */
function announcement(
  text: Messages['lineup']['descriptions'],
  run: DescriptionRun | null,
  number: (value: number) => string,
): string {
  switch (run?.state) {
    case 'queued':
    case 'running':
      return text.started
    case 'done':
      return text.ended
    case 'stopped':
      return text.stopped(number(run.done + run.notFound + run.failed), number(run.titles))
    case 'failed':
      return text.failed
    default:
      return ''
  }
}

/**
 * How the last description of a source's titles stands: waiting, running, stopped or failed. A run
 * that ended shows nothing: the counts above tell its result.
 */
function RunStatus({ run }: { run: DescriptionRun | null }) {
  const { t } = useI18n()
  const number = useNumber()
  const text = t.lineup.descriptions
  if (run === null) return null
  const handled = run.done + run.notFound + run.failed
  switch (run.state) {
    case 'queued':
      return <p className="mt-1 text-small text-ink-3">{text.queued}</p>
    case 'running':
      return (
        <div className="mt-1.5 max-w-[20rem]">
          <p className="figures text-small text-ink-3">
            {text.running(number(handled), number(run.titles))}
          </p>
          <ProgressBar
            className="mt-1"
            size="sm"
            label={text.progress}
            value={run.titles === 0 ? 0 : handled / run.titles}
          />
        </div>
      )
    case 'done':
      return null
    case 'stopped':
      return (
        <p className="figures mt-1 text-small text-ink-3">
          {text.stopped(number(handled), number(run.titles))}
        </p>
      )
    case 'failed':
      return <p className="mt-1 text-small text-danger">{text.failed}</p>
  }
}

/**
 * The source's first channels, in their order, as compact rows that open Channels: number, name,
 * category, and whether apps show it and it has a guide. The line-up holds no programmes, so what
 * is on now is not shown.
 */
function SummaryChannels({ scope, id, total }: { scope: Scope; id: string; total: number }) {
  const { t } = useI18n()
  const number = useNumber()
  const text = t.lineup.summary
  const channels = useQuery({
    queryKey: [...queryKeys.lineup(scope, id), 'channels', {}, 0, summaryChannels],
    queryFn: ({ signal }) => fetchLineupChannels(scope, id, {}, 0, summaryChannels, signal),
  })
  const to = lineupPath(scope, id, 'channels')
  return (
    <Group
      title={t.lineup.sections.channels}
      aside={total > 0 && <TextLink to={to}>{text.allChannels(number(total))}</TextLink>}
    >
      {channels.isPending ? (
        <SkeletonRows rows={3} />
      ) : channels.isError ? (
        <InlineError onRetry={() => void channels.refetch()} retrying={channels.isFetching}>
          {errorMessage(t, channels.error)}
        </InlineError>
      ) : channels.data.items.length === 0 ? (
        <p className="text-lead text-ink-2">{t.lineup.channelsEmpty}</p>
      ) : (
        <RowList compact aria-label={t.lineup.sections.channels}>
          {channels.data.items.map((channel, index) => {
            const state = !channel.shown ? (
              <StatusPill tone="muted">{text.hidden}</StatusPill>
            ) : channel.mapping === null ? (
              <StatusPill tone="warn">{text.noGuide}</StatusPill>
            ) : (
              <StatusPill tone="ok">{text.mapped}</StatusPill>
            )
            return (
              <Row
                key={channel.id}
                to={to}
                leading={
                  <span className="figures w-9 shrink-0 text-control font-semibold text-ink-3">
                    {channel.number ?? number(index + 1)}
                  </span>
                }
                title={channel.name}
                // On a phone the state goes under the name, which keeps the room it needs.
                meta={
                  <>
                    <span>{channel.category.name}</span>
                    <span className="basis-full md:hidden">{state}</span>
                  </>
                }
                muted={!channel.shown}
                trailing={<span className="max-md:hidden">{state}</span>}
              />
            )
          })}
        </RowList>
      )}
    </Group>
  )
}

/**
 * A tuner's own part of its summary: its last failure, its model, device and tuner count, the
 * choice of its favorite channels only, and its channel scan with its progress.
 */
function TunerPart({
  scope,
  id,
  source,
  tuner,
}: {
  scope: Scope
  id: string
  source: Source
  tuner: IptvTuner
}) {
  const { t } = useI18n()
  const toast = useToast()
  const number = useNumber()
  const text = t.lineup.tuner
  const favorites = useMutation({
    mutationFn: (favoritesOnly: boolean) =>
      updateIptvSource(scope, id, { options: { favoritesOnly } }),
    onSuccess: (updated) => {
      queryClient.setQueryData<Addon[]>(queryKeys.addons(scope), (list) =>
        list?.map((item) => (item.id === updated.id ? updated : item)),
      )
      toast(text.favoritesSaved(updated.source?.options.favoritesOnly ?? false))
    },
    onSettled: () => invalidateLineup(scope, id),
  })
  const scan = useMutation({
    mutationFn: () => scanTuner(id),
    onSuccess: (updated) => {
      queryClient.setQueryData<Addon[]>(queryKeys.addons(scope), (list) =>
        list?.map((item) => (item.id === updated.id ? updated : item)),
      )
      toast(text.scanStarted)
    },
    onSettled: () => invalidateLineup(scope, id),
  })
  // The page follows the scan while it runs; its end is told once, and the line-up read again.
  const scanning = tuner.scan !== null
  const wasScanning = useRef(scanning)
  useEffect(() => {
    if (wasScanning.current && !scanning) {
      toast(text.scanDone)
      invalidateLineup(scope, id)
    }
    wasScanning.current = scanning
  }, [scanning, scope, id, toast, text])

  return (
    <Group
      title={text.title}
      className="first:mt-0"
      aside={
        <Button
          icon={MagnifyingGlassIcon}
          loading={scan.isPending || scanning}
          title={text.scanHelp}
          onClick={() => {
            favorites.reset()
            scan.mutate()
          }}
        >
          {scanning ? text.scanning : text.scan}
        </Button>
      }
    >
      <p className="mb-3 max-w-measure text-small text-ink-2">{text.help}</p>
      {tuner.failure !== '' && (
        <AlertTile
          tone="warn"
          title={tuner.failure === 'unreachable' ? text.unreachable : text.failed}
          className="mb-3"
        >
          {tuner.failedAt !== null && <RelativeTime iso={tuner.failedAt} />}
        </AlertTile>
      )}
      <Facts>
        <Fact label={text.model}>{tuner.model || '–'}</Fact>
        <Fact label={text.tuners}>
          {number(tuner.tuners)}
          <span className="block text-small text-ink-3">{text.tunersHelp}</span>
        </Fact>
        <Fact label={text.device}>
          <span className="break-all">{tuner.device}</span>
        </Fact>
      </Facts>
      {tuner.scan !== null && (
        <div className="mt-3 space-y-1.5 rounded-row bg-s1 px-4 py-3.5 max-md:px-3.5">
          <ProgressBar
            value={tuner.scan.progress / 100}
            label={text.scanProgress}
            valueText={text.scanFound(number(tuner.scan.progress), number(tuner.scan.found))}
            size="lg"
          />
          <p className="text-small text-ink-2" role="status">
            {text.scanFound(number(tuner.scan.progress), number(tuner.scan.found))}
          </p>
        </div>
      )}
      <p className="mt-3 max-w-measure px-2 text-small text-ink-3">{text.scanHelp}</p>
      <div className={cx('mt-3.5 grid grid-cols-[minmax(0,1fr)] gap-1.5')}>
        <SettingRow
          kind="switch"
          label={t.sourceAdd.favoritesOnly}
          help={t.sourceAdd.favoritesOnlyHelp}
          checked={
            favorites.isPending
              ? (favorites.variables ?? source.options.favoritesOnly)
              : source.options.favoritesOnly
          }
          disabled={favorites.isPending}
          error={favorites.isError ? errorMessage(t, favorites.error) : undefined}
          onChange={(on) => {
            scan.reset()
            favorites.mutate(on)
          }}
        />
      </div>
      {scan.isError && (
        <div className="mt-4">
          <FieldError>{errorMessage(t, scan.error)}</FieldError>
        </div>
      )}
    </Group>
  )
}

function Options({
  scope,
  id,
  source,
  xtream,
}: {
  scope: Scope
  id: string
  source: Source
  xtream: boolean
}) {
  const { t } = useI18n()
  const toast = useToast()
  const text = t.lineup.options
  const [draft, setDraft] = useState<IptvOptions>(source.options)
  const dirty = JSON.stringify(draft) !== JSON.stringify(source.options)
  const save = useMutation({
    mutationFn: () => updateIptvSource(scope, id, { options: draft }),
    onSuccess: (updated) => {
      queryClient.setQueryData<Addon[]>(queryKeys.addons(scope), (list) =>
        list?.map((item) => (item.id === updated.id ? updated : item)),
      )
      if (updated.source !== null) setDraft(updated.source.options)
      // The preview's ticks follow the options saved.
      void queryClient.invalidateQueries({ queryKey: ['lineup', scope, id, 'preview'] })
      toast(text.saved)
    },
    onSettled: () => invalidateLineup(scope, id),
  })
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (dirty && optionsValid(draft)) save.mutate()
  }
  return (
    <form onSubmit={submit} noValidate>
      <p className="mb-5 max-w-measure text-small text-ink-2">{text.help}</p>
      <SourceOptions
        value={draft}
        saved={source.options}
        tuner={source.tuner !== null}
        xtream={xtream}
        onChange={(patch) => {
          save.reset()
          setDraft((current) => ({ ...current, ...patch }))
        }}
        queryKey={['lineup', scope, id, 'preview']}
        load={(by, signal) => previewSource(scope, id, by, signal)}
      />
      <SaveBar
        dirty={dirty}
        changes={optionsChanges(draft, source.options)}
        saving={save.isPending}
        onDiscard={() => {
          save.reset()
          setDraft(source.options)
        }}
        error={save.isError ? errorMessage(t, save.error) : undefined}
        saveLabel={text.save}
        savingLabel={text.saving}
      />
    </form>
  )
}
