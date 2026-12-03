import {
  ArrowsClockwiseIcon,
  DotsThreeIcon,
  GearIcon,
  LinkSimpleIcon,
  PencilSimpleIcon,
  TrashIcon,
} from '@phosphor-icons/react'
import { useId, useState, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router'
import { useMutation, useQuery } from '@tanstack/react-query'
import {
  deleteAddon,
  fetchAddonRemoval,
  queryClient,
  queryKeys,
  refreshAddon,
  refreshAddonAll,
  updateAddon,
  type Addon,
  type ChangedLibrary,
  type LibraryChanges,
  type Scope,
} from '@/api'
import { useSessionUser } from '@/app/session'
import { settingsPath } from '@/app/navigation'
import { IptvSource } from '@/features/iptv/IptvSource'
import { catalogTypeLabel, errorMessage, languageOptions, stremioLabel } from '@/format'
import { useI18n, type Messages } from '@/i18n'
import {
  AlertTile,
  Avatar,
  Badge,
  Button,
  ConfirmDialog,
  ExternalButtonLink,
  Field,
  FieldError,
  IconButton,
  Menu,
  MenuItem,
  MenuSeparator,
  Modal,
  MoveButtons,
  Notice,
  RelativeTime,
  SettingHelp,
  SettingRow,
  TextInput,
  useToast,
  type ToastOptions,
} from '@/ui'
import { AddonNameForm, AddonNameRow, isRenamable, useAddonName } from './AddonName'
import { AddonSettings, MusicBadge } from './AddonSettings'
import { IptvEditForm } from './IptvForms'
import {
  computer,
  FolderAlert,
  LocalFolderEditForm,
  LocalFolderFigures,
  UnmatchedFiles,
  useFolderScanFollowed,
  useServerSystem,
} from './LocalFolders'
import {
  invalidateScope,
  isIptv,
  lastTime,
  replaceCachedAddon,
  useSourceToggle,
  type Entry,
} from './model'
import { Fact, Facts, Group, SourceMark, SourceStatus } from './parts'
import { SourceUsedBy } from './UsedBy'

/** Who owns a source of the list: nothing for the server's, else the owner's initial and name. */
export function OwnerLabel({ entry, selfId }: { entry: Entry; selfId: string }) {
  const { t } = useI18n()
  if (entry.owner === null) return null
  return (
    <span className="inline-flex shrink-0 items-center gap-1.5">
      <Avatar name={entry.owner.name} size="sm" />
      <span>
        {entry.owner.id === selfId ? t.sources.yours : t.sources.ownedBy(entry.owner.name)}
      </span>
    </span>
  )
}

/**
 * One source's page, beside the list of sources: its head (mark, name, kind, state, Refresh and
 * the other actions), then, for an IPTV source, its six parts; for an addon or a folder, an addon's
 * Name, who uses it and where it stands in the order, the language of its descriptions, its
 * settings, its files and its details. Another user's source (`entry.scope === null`) is shown
 * without actions.
 */
export function SourceDetail({
  entry,
  selfId,
  index,
  count,
  section,
  onMove,
  moveError,
  onRemoved,
}: {
  entry: Entry
  selfId: string
  /** Its place among the sources of its scope, which `onMove` changes. */
  index: number
  count: number
  /** The part of an IPTV source's page the address names; its Summary without one. */
  section?: string
  onMove?: (to: number) => void
  /** The failure of the last move, shown under Order. */
  moveError?: string
  onRemoved?: () => void
}) {
  const { language, t } = useI18n()
  const text = t.sources
  const toast = useToast()
  const { addon, scope } = entry
  const iptv = isIptv(addon)
  const folder = addon.folder
  useFolderScanFollowed(addon)
  const system = useServerSystem()
  // Where a source is tells what it may name: said of the server's sources and of an
  // administrator's own. A member's own reach public addresses only, wherever they are.
  const administrator = useSessionUser().isAdministrator
  const network =
    folder === null && (scope === 'me' ? administrator : entry.owner === null) ? addon.network : ''
  const [editing, setEditing] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [confirmingAll, setConfirmingAll] = useState(false)
  // Once configured: the panel Configure opens beside the addon's configure page.
  const [configuring, setConfiguring] = useState(false)

  const fallbackScope: Scope = scope ?? 'shared'
  const toggle = useSourceToggle(fallbackScope, addon.id)
  // A Stremio or Eclipse addon's Name row, for whoever may change the addon. An Eclipse addon's
  // settings save it with them, through one unsaved dock.
  const name = useAddonName(fallbackScope, addon)
  const renamable = scope !== null && isRenamable(addon)
  const nameWithSettings = renamable && addon.music !== null && addon.music.settings.length > 0
  // A manifest downloaded again tells which libraries followed a new catalog identifier and which
  // were removed with their catalog.
  function toastChanged(message: string, updated: Addon) {
    const note = libraryChangesNote(text, language, updated.libraries)
    if (note === '') toast(message)
    else toast(`${message} ${note}`, changedToast)
  }
  const refresh = useMutation({
    mutationFn: () => refreshAddon(fallbackScope, addon.id),
    onSuccess: (updated) => {
      replaceCachedAddon(fallbackScope, updated)
      // An IPTV source answers with its state: a failed download is told by its error code.
      const failed = updated.source?.error ?? ''
      if (failed !== '') {
        toast(t.iptv.errors[failed] ?? t.errors.generic, { tone: 'danger' })
      } else if (folder !== null || iptv) {
        toast(
          folder !== null ? t.localFolders.scanStarted(updated.name) : t.lineup.summary.refreshed,
        )
      } else {
        toastChanged(text.refreshed(updated.name), updated)
      }
    },
    onSettled: () => invalidateScope(fallbackScope),
  })
  // Refresh everything: the manifest again, and the rest asked for again as it is next needed.
  const refreshAll = useMutation({
    mutationFn: () => refreshAddonAll(fallbackScope, addon.id),
    onSuccess: (updated) => {
      replaceCachedAddon(fallbackScope, updated)
      setConfirmingAll(false)
      setConfiguring(false)
      toastChanged(text.refreshedAll(updated.name), updated)
    },
    onSettled: () => invalidateScope(fallbackScope),
  })
  const remove = useMutation({
    mutationFn: () => deleteAddon(fallbackScope, addon.id),
    onSuccess: () => {
      queryClient.setQueryData<Addon[]>(queryKeys.addons(fallbackScope), (old) =>
        old?.filter((item) => item.id !== addon.id),
      )
      setConfirming(false)
      toast(text.removed(addon.name))
      onRemoved?.()
    },
    onSettled: () => invalidateScope(fallbackScope),
  })

  // What removing it loses, asked only while the removal is being confirmed.
  const removal = useQuery({
    queryKey: queryKeys.addonRemoval(fallbackScope, addon.id),
    queryFn: ({ signal }) => fetchAddonRemoval(fallbackScope, addon.id, signal),
    enabled: confirming && scope !== null,
  })
  const counts = removal.data
  const lost =
    counts === undefined
      ? []
      : (
          [
            [counts.homeRows, text.removal.homeRows],
            [counts.libraries, text.removal.libraries],
            [counts.hiddenLibraries, text.removal.hiddenLibraries],
            [counts.recordings, text.removal.recordings],
          ] as const
        ).flatMap(([count, line]) =>
          count > 0 ? [line(count, count.toLocaleString(language))] : [],
        )

  const kindLine = [
    folder !== null && folder.share !== ''
      ? t.localFolders.locations[folder.share]
      : text.kindName[addon.kind],
    !iptv && folder === null && addon.version !== '' ? `v${addon.version}` : '',
    folder !== null ? t.localFolders.kinds[folder.kind] : '',
  ]
    .filter(Boolean)
    .join(' · ')
  const when = lastTime(addon)
  const editLabel =
    folder !== null
      ? t.localFolders.edit
      : addon.kind === 'xtream'
        ? text.edit
        : iptv
          ? text.editAddress
          : text.replace
  const refreshLabel =
    folder !== null ? t.localFolders.scan : iptv ? t.lineup.summary.refresh : text.refresh

  const actions = scope !== null && (
    <div className="flex shrink-0 items-center gap-2 max-md:w-full">
      <Button
        icon={ArrowsClockwiseIcon}
        loading={refresh.isPending || (folder?.scanning ?? false)}
        title={iptv ? t.lineup.summary.refreshHelp : undefined}
        aria-label={
          folder !== null
            ? t.localFolders.scanLabel(addon.name)
            : iptv
              ? undefined
              : text.refreshLabel(addon.name)
        }
        onClick={() => {
          toggle.reset()
          refresh.reset()
          refresh.mutate()
        }}
      >
        {iptv && refresh.isPending ? t.lineup.summary.refreshing : refreshLabel}
      </Button>
      {addon.configureLink !== undefined && (
        // A link signed for the user, which needs no session, so that it opens from any browser or
        // app: the server answers a page of its own naming the addon and its host, whose Continue
        // leads to the configure page, once. Opened by the click itself, so that no popup blocker
        // stops it, without a referrer or an opener. The page renews it before its 10 minutes run
        // out (see SourcesPage), and at once after each click, as Continue uses it up.
        <ExternalButtonLink
          href={addon.configureLink}
          target="_blank"
          rel="noopener noreferrer"
          icon={GearIcon}
          title={text.configureHelp}
          aria-label={text.configureLabel(addon.name)}
          onClick={() => {
            refreshAll.reset()
            setConfiguring(true)
            void queryClient.invalidateQueries({ queryKey: queryKeys.addons(scope) })
          }}
        >
          {text.configure}
        </ExternalButtonLink>
      )}
      <Menu
        label={text.moreActions(addon.name)}
        align="end"
        // On a phone the actions start the row: the menu, aligned on its end, opens from its right edge.
        className="max-md:ml-auto"
        trigger={(props) => (
          <IconButton {...props} label={text.moreActions(addon.name)} icon={DotsThreeIcon} />
        )}
      >
        {!iptv && folder === null && (
          <MenuItem icon={ArrowsClockwiseIcon} onSelect={() => setConfirmingAll(true)}>
            {text.refreshAll}
          </MenuItem>
        )}
        <MenuItem
          icon={iptv || folder !== null ? PencilSimpleIcon : LinkSimpleIcon}
          onSelect={() => setEditing(true)}
        >
          {editLabel}
        </MenuItem>
        <MenuSeparator />
        <MenuItem icon={TrashIcon} danger onSelect={() => setConfirming(true)}>
          {text.remove}
        </MenuItem>
      </Menu>
    </div>
  )

  // Who uses it and where it stands: the rows an IPTV source's Summary shows too.
  const forWhom = scope !== null && (
    <Group title={text.forWhom}>
      <div className="grid grid-cols-[minmax(0,1fr)] gap-2">
        <SettingRow
          kind="switch"
          label={text.enabled}
          help={text.enabledHelp}
          checked={toggle.isPending ? (toggle.variables ?? addon.enabled) : addon.enabled}
          disabled={toggle.isPending}
          error={toggle.isError ? errorMessage(t, toggle.error) : undefined}
          onChange={(enabled) => {
            toggle.reset()
            refresh.reset()
            toggle.mutate(enabled)
          }}
        />
        {scope === 'shared' && <SourceUsedBy key={addon.id} addon={addon} />}
        {onMove && count > 1 && (
          <OrderRow
            scope={scope}
            name={addon.name}
            index={index}
            count={count}
            onMove={onMove}
            error={moveError}
          />
        )}
      </div>
    </Group>
  )

  const failure = refresh.isError && (
    <div className="mt-4">
      <FieldError>{errorMessage(t, refresh.error)}</FieldError>
    </div>
  )

  // What fixes a source that does not work, under its alert: read it again, or change it.
  const fixes = scope !== null && (
    <>
      <Button
        icon={ArrowsClockwiseIcon}
        loading={refresh.isPending || (folder?.scanning ?? false)}
        onClick={() => {
          toggle.reset()
          refresh.reset()
          refresh.mutate()
        }}
      >
        {iptv && refresh.isPending ? t.lineup.summary.refreshing : refreshLabel}
      </Button>
      <Button icon={PencilSimpleIcon} variant="ghost" onClick={() => setEditing(true)}>
        {editLabel}
      </Button>
    </>
  )
  // A source that does not work says so first, before any of its settings, with its fix.
  const alert =
    addon.source !== null && addon.source.error !== '' ? (
      <AlertTile
        tone="danger"
        title={t.iptv.errors[addon.source.error] ?? t.errors.generic}
        actions={fixes}
        className="mt-6"
      >
        {addon.source.checkedAt !== null && (
          <>
            {t.lineup.summary.lastAttempt}: <RelativeTime iso={addon.source.checkedAt} />
          </>
        )}
      </AlertTile>
    ) : (
      folder !== null && <FolderAlert folder={folder} actions={fixes} className="mt-6" />
    )

  return (
    <article aria-labelledby={`source-${addon.id}`} className="min-w-0">
      <header className="flex items-start gap-3.5 max-md:flex-wrap">
        <SourceMark addon={addon} />
        <div className="min-w-0 flex-1">
          <h2 id={`source-${addon.id}`} className="text-h2 hyphenate text-ink">
            {addon.name}
          </h2>
          <p className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-control text-ink-2">
            <span>{kindLine}</span>
            {addon.music !== null && <MusicBadge music={addon.music} />}
            <SourceStatus addon={addon} />
            {when !== null && (
              <span className="text-ink-3">
                <RelativeTime iso={when} />
              </span>
            )}
          </p>
        </div>
        {actions}
      </header>
      {failure}
      {alert}

      {iptv && scope !== null ? (
        <IptvSource scope={scope} addon={addon} section={section} forWhom={forWhom} />
      ) : (
        <>
          {scope === null && (
            <Notice className="mt-8">{text.readOnly(entry.owner?.name ?? '')}</Notice>
          )}
          {renamable &&
            (nameWithSettings ? (
              <div className="mt-7 grid grid-cols-[minmax(0,1fr)] gap-1.5 max-md:mt-6">
                <AddonNameRow addon={addon} draft={name} />
              </div>
            ) : (
              <AddonNameForm addon={addon} draft={name} className="mt-7 max-md:mt-6" />
            ))}
          {forWhom}
          {scope === 'shared' && (addon.kind === 'stremio' || addon.language !== '') && (
            <Group title={text.descriptions}>
              <AddonLanguage addon={addon} />
            </Group>
          )}
          {scope !== null && addon.music !== null && (
            <AddonSettings
              key={addon.id}
              scope={scope}
              addon={addon}
              music={addon.music}
              name={nameWithSettings ? name : undefined}
            />
          )}
          {folder !== null && <LocalFolderFigures folder={folder} />}
          {scope !== null && folder !== null && folder.kind !== 'homevideos' && (
            <UnmatchedFiles addon={addon} folder={folder} />
          )}
          <Group title={text.details}>
            <Facts>
              {entry.owner !== null && (
                <Fact label={text.owner}>
                  <OwnerLabel entry={entry} selfId={selfId} />
                </Fact>
              )}
              {!iptv && folder === null && addon.description !== '' && (
                <Fact label={text.description}>{addon.description}</Fact>
              )}
              <Fact
                label={
                  folder !== null
                    ? folder.share === ''
                      ? t.localFolders.path[computer(system)]
                      : t.localFolders.address
                    : iptv
                      ? text.address
                      : text.manifestUrl
                }
              >
                <span className="font-mono text-small break-all">{addon.manifestUrl}</span>
              </Fact>
              {network !== '' && <Fact label={text.network}>{text.networks[network]}</Fact>}
              {folder !== null && folder.share === 's3' && (
                <Fact label={t.localFolders.endpoint}>
                  <span className="font-mono text-small break-all">{folder.endpoint}</span>
                </Fact>
              )}
              {folder !== null && folder.share === 'rclone' && (
                <Fact label={t.localFolders.rcloneRemote}>
                  <span className="font-mono text-small break-all">{folder.rcloneRemote}</span>
                </Fact>
              )}
              {folder !== null && folder.share !== '' && folder.user !== '' && (
                <Fact
                  label={folder.share === 's3' ? t.localFolders.accessKey : t.localFolders.user}
                >
                  <span className="break-all">{folder.user}</span>
                </Fact>
              )}
              {!iptv && folder === null && addon.version !== '' && (
                <Fact label={text.version}>{addon.version}</Fact>
              )}
              {!iptv && folder === null && addon.resources.length > 0 && (
                <Fact label={text.provides}>
                  <span className="flex flex-wrap gap-1.5">
                    {addon.resources.map((resource) => (
                      <Badge key={resource}>{stremioLabel(t.stremioResources, resource)}</Badge>
                    ))}
                  </span>
                </Fact>
              )}
              {!iptv && folder === null && addon.types.length > 0 && (
                <Fact label={text.types}>
                  <span className="flex flex-wrap gap-1.5">
                    {addon.types.map((type) => (
                      <Badge key={type} tone="accent">
                        {catalogTypeLabel(t, type)}
                      </Badge>
                    ))}
                  </span>
                </Fact>
              )}
              {!iptv && folder === null && (
                <>
                  <Fact label={text.catalogs}>{text.catalogCount(addon.catalogCount)}</Fact>
                  <Fact label={text.lastRefresh}>
                    <RelativeTime iso={addon.refreshedAt} />
                  </Fact>
                </>
              )}
              {folder !== null && (
                <>
                  <Fact label={t.localFolders.holds}>{t.localFolders.kinds[folder.kind]}</Fact>
                  <Fact label={t.localFolders.lastScan}>
                    {folder.scannedAt === null ? (
                      t.localFolders.never
                    ) : (
                      <RelativeTime iso={folder.scannedAt} />
                    )}
                  </Fact>
                  {folder.error !== '' && folder.checkedAt !== null && (
                    <Fact label={t.localFolders.lastAttempt}>
                      <RelativeTime iso={folder.checkedAt} />
                    </Fact>
                  )}
                </>
              )}
              {addon.source !== null && (
                <>
                  <Fact label={text.channels}>
                    {addon.source.options.liveTv
                      ? text.shownOf(
                          addon.source.lineup.shownChannels.toLocaleString(language),
                          addon.source.lineup.channels.toLocaleString(language),
                        )
                      : text.notImported}
                  </Fact>
                  {(addon.source.options.movies || addon.source.options.series) && (
                    <Fact label={text.vod}>
                      {text.vodShort(
                        addon.source.vod.shownMovies.toLocaleString(language),
                        addon.source.vod.shownSeries.toLocaleString(language),
                      )}
                    </Fact>
                  )}
                  <Fact label={text.lastFetch}>
                    {addon.source.fetchedAt === null ? (
                      text.never
                    ) : (
                      <RelativeTime iso={addon.source.fetchedAt} />
                    )}
                  </Fact>
                  {addon.source.nextAt !== null && (
                    <Fact label={text.nextFetch}>
                      <RelativeTime iso={addon.source.nextAt} />
                    </Fact>
                  )}
                </>
              )}
            </Facts>
          </Group>
        </>
      )}

      {scope !== null && (
        <Modal open={editing} onClose={() => setEditing(false)} title={editLabel} width={640}>
          <div className="p-5">
            {folder !== null ? (
              <LocalFolderEditForm
                addon={addon}
                folder={folder}
                onSaved={(updated) => {
                  replaceCachedAddon(scope, updated)
                  setEditing(false)
                  toast(t.localFolders.saved)
                }}
                onCancel={() => setEditing(false)}
              />
            ) : iptv ? (
              <IptvEditForm
                scope={scope}
                addon={addon}
                onSaved={(updated) => {
                  replaceCachedAddon(scope, updated)
                  setEditing(false)
                  toast(text.saved)
                }}
                onCancel={() => setEditing(false)}
              />
            ) : (
              <ReplaceForm
                scope={scope}
                addon={addon}
                onDone={(replaced) => {
                  setEditing(false)
                  if (replaced !== null) toastChanged(text.replaced, replaced)
                }}
              />
            )}
          </div>
        </Modal>
      )}

      {scope !== null && addon.configurable && (
        <Modal
          open={configuring}
          onClose={() => {
            setConfiguring(false)
            refreshAll.reset()
          }}
          title={text.configured}
          width={640}
        >
          <div className="flex flex-col gap-5 p-5">
            <p className="text-body text-ink-2">{text.configuredHelp}</p>
            <ReplaceForm
              scope={scope}
              addon={addon}
              label={text.installLink}
              help={`${text.installLinkHint} ${t.sourceAdd.manifestUrlHint}`}
              doneLabel={t.ui.close}
              actions={
                <Button
                  loading={refreshAll.isPending}
                  onClick={() => {
                    refreshAll.reset()
                    refreshAll.mutate()
                  }}
                >
                  {text.addressUnchanged}
                </Button>
              }
              error={refreshAll.isError ? errorMessage(t, refreshAll.error) : undefined}
              onDone={(replaced) => {
                setConfiguring(false)
                refreshAll.reset()
                if (replaced !== null) toastChanged(text.replaced, replaced)
              }}
            />
          </div>
        </Modal>
      )}

      {scope !== null && (
        <ConfirmDialog
          open={confirming}
          onClose={() => {
            setConfirming(false)
            remove.reset()
          }}
          onConfirm={() => remove.mutate()}
          title={text.removeTitle(addon.name)}
          confirmLabel={text.remove}
          busy={remove.isPending}
          error={remove.isError ? errorMessage(t, remove.error) : undefined}
        >
          <div className="space-y-3">
            <p>{scope === 'shared' ? text.removeShared : text.removeMine}</p>
            {lost.length > 0 && (
              <div>
                <p>{text.removal.lead}</p>
                <ul className="mt-1 list-disc space-y-0.5 ps-5">
                  {lost.map((line) => (
                    <li key={line}>{line}</li>
                  ))}
                </ul>
              </div>
            )}
          </div>
        </ConfirmDialog>
      )}

      {scope !== null && (
        <ConfirmDialog
          open={confirmingAll}
          onClose={() => {
            setConfirmingAll(false)
            refreshAll.reset()
          }}
          onConfirm={() => refreshAll.mutate()}
          title={text.refreshAllTitle(addon.name)}
          confirmLabel={text.refreshAll}
          tone="primary"
          busy={refreshAll.isPending}
          error={refreshAll.isError ? errorMessage(t, refreshAll.error) : undefined}
        >
          <p>{text.refreshAllBody}</p>
        </ConfirmDialog>
      )}
    </article>
  )
}

/**
 * Where a source stands among its scope's sources, "2 of 3", with the buttons that move it, and
 * what this order decides: the server's leads to the order of versions, which is another.
 */
function OrderRow({
  scope,
  name,
  index,
  count,
  onMove,
  error,
}: {
  scope: Scope
  name: string
  index: number
  count: number
  onMove: (to: number) => void
  error?: ReactNode
}) {
  const { t } = useI18n()
  const helpId = useId()
  return (
    <div className="rounded-row bg-s1">
      <div className="flex min-h-[3.375rem] items-center gap-4 py-2 pr-3 pl-4">
        <div className="min-w-0 flex-1">
          <span className="text-h3 text-ink">{t.sources.order}</span>
          <SettingHelp id={helpId}>
            {scope === 'shared' ? t.sources.orderHelpShared : t.sources.orderHelpMine}
          </SettingHelp>
          {/* On its own line, never hidden behind More. */}
          {scope === 'shared' && (
            <p className="mt-1 text-small">
              <Link
                to={settingsPath('versions', 'version-source-order')}
                className="focus-lit rounded-inline font-medium text-link transition-colors duration-160 hover:text-link-hover"
              >
                {t.sources.versionOrderLink}
              </Link>
            </p>
          )}
        </div>
        <span className="figures shrink-0 text-control text-ink-2">
          {t.sources.position(index + 1, count)}
        </span>
        <MoveButtons name={name} index={index} count={count} onMove={onMove} />
      </div>
      {error !== undefined && (
        <div className="px-4 pb-3">
          <FieldError>{error}</FieldError>
        </div>
      )}
    </div>
  )
}

/** The languages offered for a server addon's descriptions, as language codes. */
const descriptionLanguages = (
  'ar bg ca cs da de el en es fa fi fr he hi hr hu id it ja ko ms nb nl pl pt pt-BR ro ru sk sr sv ' +
  'th tr uk vi zh zh-TW'
).split(' ')

/**
 * Language of its descriptions, for a server's Stremio addon: the language it was configured in,
 * saved as it changes. None leaves it out of the users' metadata languages.
 */
function AddonLanguage({ addon }: { addon: Addon }) {
  const { language, t } = useI18n()
  const text = t.sources
  const toast = useToast()
  const save = useMutation({
    mutationFn: (chosen: string) => updateAddon('shared', addon.id, { language: chosen }),
    onSuccess: (updated) => {
      replaceCachedAddon('shared', updated)
      toast(text.languageSaved(updated.name))
    },
    onSettled: () => invalidateScope('shared'),
  })
  const codes =
    addon.language === '' || descriptionLanguages.includes(addon.language)
      ? descriptionLanguages
      : [...descriptionLanguages, addon.language]
  return (
    <SettingRow
      kind="choice"
      label={text.language}
      help={text.languageHelp}
      value={save.isPending ? (save.variables ?? addon.language) : addon.language}
      options={[{ value: '', label: text.languageNone }, ...languageOptions(codes, language)]}
      onChange={(chosen) => save.mutate(chosen)}
      disabled={save.isPending}
      error={save.isError ? errorMessage(t, save.error) : undefined}
    />
  )
}

/** A toast that names libraries stays long enough to be read. */
const changedToast: ToastOptions = { tone: 'info', duration: 12000 }

/**
 * What a manifest downloaded again did to the addon's libraries, to follow the toast that tells it:
 * those that followed their catalog's new identifier, and those removed with their catalog; '' for
 * neither.
 */
function libraryChangesNote(
  text: Messages['sources'],
  language: string,
  changes: LibraryChanges | undefined,
): string {
  if (changes === undefined) return ''
  const names = (list: ChangedLibrary[]) =>
    new Intl.ListFormat(language, { type: 'conjunction' }).format(list.map((l) => l.name))
  return [
    changes.followed.length > 0 ? text.librariesFollowed(names(changes.followed)) : '',
    changes.removed.length > 0 ? text.librariesRemoved(names(changes.removed)) : '',
  ]
    .filter((part) => part !== '')
    .join(' ')
}

/**
 * A new manifest address for a Stremio or music addon, keeping its libraries: Replace the address,
 * and the new install link of Once configured, which gives its own label and help, the actions
 * beside Replace, their failure, and the label of the button that closes it. The field names the
 * current address as the server shows it, shortened, kept until a new one is typed.
 */
function ReplaceForm({
  scope,
  addon,
  label,
  help,
  actions,
  error,
  doneLabel,
  onDone,
}: {
  scope: Scope
  addon: Addon
  label?: string
  help?: string
  actions?: ReactNode
  error?: string
  doneLabel?: string
  onDone: (replaced: Addon | null) => void
}) {
  const { t } = useI18n()
  const text = t.sources
  const [manifestUrl, setManifestUrl] = useState('')
  const replace = useMutation({
    mutationFn: (url: string) => updateAddon(scope, addon.id, { manifestUrl: url }),
    onSuccess: (updated) => {
      replaceCachedAddon(scope, updated)
      onDone(updated)
    },
    onSettled: () => invalidateScope(scope),
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    replace.mutate(manifestUrl.trim())
  }

  return (
    <form onSubmit={submit} noValidate className="flex flex-col gap-5">
      <Field
        label={label ?? text.newManifestUrl}
        help={`${text.savedManifest(addon.manifestUrl)} ${help ?? `${text.replaceHint} ${t.sourceAdd.manifestUrlHint}`}`}
        error={replace.isError ? errorMessage(t, replace.error) : undefined}
      >
        <TextInput
          type="url"
          inputMode="url"
          value={manifestUrl}
          onValue={(value) => {
            replace.reset()
            setManifestUrl(value)
          }}
          placeholder={addon.manifestUrl}
          autoComplete="off"
          spellCheck={false}
          autoFocus
          required
          mono
        />
      </Field>
      <div className="flex flex-wrap gap-2">
        <Button
          type="submit"
          variant="primary"
          loading={replace.isPending}
          disabled={manifestUrl.trim() === ''}
        >
          {text.replaceSubmit}
        </Button>
        {actions}
        <Button variant="ghost" onClick={() => onDone(null)}>
          {doneLabel ?? t.common.cancel}
        </Button>
      </div>
      {error !== undefined && <FieldError>{error}</FieldError>}
    </form>
  )
}
