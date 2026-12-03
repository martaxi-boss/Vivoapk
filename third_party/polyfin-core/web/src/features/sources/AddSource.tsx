import {
  BroadcastIcon,
  CellTowerIcon,
  FolderIcon,
  MusicNotesIcon,
  PuzzlePieceIcon,
} from '@phosphor-icons/react'
import { useId, useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { installAddon, queryClient, queryKeys, type Addon, type Scope, type UsedBy } from '@/api'
import { errorMessage } from '@/format'
import { useI18n, type Messages } from '@/i18n'
import { Button, Modal, Field, Segmented, TextInput, useToast, type ToastOptions } from '@/ui'
import { AddActions, AddFooter } from './addActions'
import { addedParts, IptvAddFlow } from './IptvForms'
import { LocalFolderAddForm } from './LocalFolders'
import { invalidateScope } from './model'
import { TunerAddFlow } from './TunerForms'
import { everyone, UsedByPicker } from './UsedBy'

export type AddKind = 'stremio' | 'music' | 'iptv' | 'tuner' | 'local'

/**
 * The "Add a source" panel: a Stremio or music addon from its manifest address (the server tells
 * which it is), an IPTV source in two steps, or, for the server, an HDHomeRun tuner or a local
 * folder. It opens on `initialKind`. `onAdded` receives the new source, to select it.
 */
export function AddSourceModal({
  scope,
  open,
  initialKind = 'stremio',
  onClose,
  onAdded,
}: {
  scope: Scope
  open: boolean
  initialKind?: AddKind
  onClose: () => void
  onAdded: (added: Addon) => void
}) {
  const { language, t } = useI18n()
  const toast = useToast()
  const text = t.sourceAdd
  const [kind, setKind] = useState<AddKind>(initialKind)
  // A new key per opening starts the forms empty.
  const [round, setRound] = useState(0)
  // Who uses a server source, Everyone unless chosen otherwise; it applies to every kind.
  const [usedBy, setUsedBy] = useState<UsedBy>(everyone)
  const shared = scope === 'shared' ? usedBy : undefined
  // The end of the footer, where the form shown puts its buttons.
  const [footer, setFooter] = useState<HTMLElement | null>(null)

  /** An IPTV source or a tuner added: its toast tells what it brings. */
  function sourceAdded(source: Addon) {
    done(
      source,
      source.source === null
        ? text.installed(source.name)
        : text.added(source.name, addedParts(t, language, source.source)),
    )
  }

  function done(added: Addon, message: string, options?: ToastOptions) {
    toast(message, options)
    onAdded(added)
    setRound((n) => n + 1)
    onClose()
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={text.title}
      width={720}
      // Cancel, then the buttons of the kind shown (see AddActions).
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t.common.cancel}
          </Button>
          <span ref={setFooter} className="contents" />
        </>
      }
    >
      <AddFooter value={footer}>
        <div key={round} className="flex flex-col gap-5 p-5">
          <div className="flex flex-col gap-2">
            <p aria-hidden="true" className="text-h3 text-ink">
              {text.kind}
            </p>
            <Segmented<AddKind>
              label={text.kind}
              value={kind}
              onChange={setKind}
              options={[
                { value: 'stremio', label: text.kinds.stremio, icon: PuzzlePieceIcon },
                { value: 'music', label: text.kinds.music, icon: MusicNotesIcon },
                { value: 'iptv', label: text.kinds.iptv, icon: BroadcastIcon },
                // Tuners and local folders are the server's: a member's own sources have none.
                ...(scope === 'shared'
                  ? [
                      { value: 'tuner' as const, label: text.kinds.tuner, icon: CellTowerIcon },
                      { value: 'local' as const, label: text.kinds.local, icon: FolderIcon },
                    ]
                  : []),
              ]}
              className="self-start max-sm:self-stretch"
            />
          </div>
          {scope === 'shared' && <UsedByPicker value={usedBy} onChange={setUsedBy} />}
          {kind === 'local' ? (
            <LocalFolderAddForm
              usedBy={usedBy}
              onAdded={(added) => done(added, t.localFolders.added(added.name))}
            />
          ) : kind === 'tuner' ? (
            <TunerAddFlow usedBy={usedBy} onAdded={sourceAdded} />
          ) : kind === 'iptv' ? (
            <IptvAddFlow scope={scope} usedBy={shared} onAdded={sourceAdded} />
          ) : (
            <InstallForm
              key={kind}
              scope={scope}
              usedBy={shared}
              help={kind === 'music' ? text.musicHelp : text.stremioHelp}
              onInstalled={(added) => {
                const note = installedNote(text, scope, added)
                // A note tells why the apps show nothing yet: it stays long enough to be read.
                done(added, note ?? text.installed(added.name), note ? noteToast : undefined)
              }}
            />
          )}
        </div>
      </AddFooter>
    </Modal>
  )
}

/** A note on an added addon is information, and stays long enough to be read. */
const noteToast: ToastOptions = { tone: 'info', duration: 12000 }

/**
 * Why adding an addon leaves the apps without anything new, null when it does not. When none of its
 * catalogs became a library: where to enable them, and why when the libraries made automatically
 * reached their limit. When only some did, its TV catalogs not counting toward that limit: that some
 * stayed off, and where to enable them. A music addon without catalogs of its own has My music
 * as its library, which starts empty: say so, and how it fills.
 */
function installedNote(text: Messages['sourceAdd'], scope: Scope, added: Addon): string | null {
  const shared = scope === 'shared'
  if (added.libraryLimit) {
    if (added.enabledLibraries === 0) {
      return shared
        ? text.installedLibraryLimit(added.name, added.libraryLimit)
        : text.installedLibraryLimitMine(added.name, added.libraryLimit)
    }
    return shared
      ? text.installedLibraryLimitSome(added.name, added.libraryLimit)
      : text.installedLibraryLimitSomeMine(added.name, added.libraryLimit)
  }
  if (added.enabledLibraries === 0 && added.catalogCount > 0) {
    return shared
      ? text.installedNoLibraries(added.name)
      : text.installedNoLibrariesMine(added.name)
  }
  if (added.music?.rows === 0 && (added.enabledLibraries ?? 0) > 0) {
    return text.installedMyMusic(added.name)
  }
  return null
}

function InstallForm({
  scope,
  usedBy,
  help,
  onInstalled,
}: {
  scope: Scope
  usedBy?: UsedBy
  help: string
  onInstalled: (added: Addon) => void
}) {
  const { t } = useI18n()
  const text = t.sourceAdd
  const [manifestUrl, setManifestUrl] = useState('')
  const formId = useId()
  const mutation = useMutation({
    mutationFn: (url: string) => installAddon(scope, url, usedBy),
    onSuccess: (installed) => {
      queryClient.setQueryData<Addon[]>(queryKeys.addons(scope), (old) =>
        old === undefined ? old : [...old, installed],
      )
      onInstalled(installed)
    },
    onSettled: () => invalidateScope(scope),
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    mutation.mutate(manifestUrl.trim())
  }

  return (
    <form id={formId} onSubmit={submit} noValidate className="flex flex-col gap-4">
      <p className="text-small text-ink-3">{help}</p>
      <Field
        label={text.manifestUrl}
        help={text.manifestUrlHint}
        error={mutation.isError ? errorMessage(t, mutation.error) : undefined}
      >
        <TextInput
          type="url"
          inputMode="url"
          value={manifestUrl}
          onValue={(value) => {
            mutation.reset()
            setManifestUrl(value)
          }}
          placeholder={text.manifestUrlPlaceholder}
          autoComplete="off"
          spellCheck={false}
          required
          mono
          autoFocus
        />
      </Field>
      <AddActions>
        <Button type="submit" form={formId} variant="primary" loading={mutation.isPending}>
          {text.install}
        </Button>
      </AddActions>
    </form>
  )
}
