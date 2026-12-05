import { useId, useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import {
  addIptvSource,
  defaultIptvOptions,
  previewNewSource,
  queryClient,
  queryKeys,
  updateIptvSource,
  type Addon,
  type UsedBy,
  type IptvAccount,
  type IptvOptions,
  type IptvSource,
  type IptvSourcePatch,
  type Scope,
} from '@/api'
import { optionsValid, SourceOptions } from '@/features/iptv/ImportOptions'
import { useSessionUser } from '@/app/session'
import { errorMessage } from '@/format'
import { useI18n } from '@/i18n'
import type { Messages } from '@/i18n'
import { Button, Checkbox, cx, Field, FieldError, Segmented, TextInput } from '@/ui'
import { invalidateScope } from './model'
import { AddActions } from './addActions'

type Kind = 'm3u' | 'xtream'
type Account = {
  url: string
  server: string
  username: string
  password: string
  userAgent: string
}

const emptyAccount: Account = { url: '', server: '', username: '', password: '', userAgent: '' }

/** A source's address as the server sends it, and whether it is whole (see IptvSource). */
type Saved = { address: string; whole: boolean }

/**
 * The account fields of a source: a playlist address, or an Xtream server and its login; then
 * the user agent its list and channels are requested with. Editing a source, `saved` is its
 * address: one the server shortens, as it may hold a login, stays out of its field, which names
 * it as the one kept while the field is empty; a whole one is in the field (see IptvEditForm).
 */
function AccountFields({
  kind,
  values,
  onChange,
  saved,
}: {
  kind: Kind
  values: Account
  onChange: (patch: Partial<Account>) => void
  /** The source's address while editing it; none while adding one. */
  saved?: Saved
}) {
  const { t } = useI18n()
  const text = t.sourceAdd
  // An administrator may give a file of the server instead of an address.
  const files = useSessionUser().isAdministrator
  const editing = saved !== undefined
  const shortened = saved !== undefined && !saved.whole ? saved.address : undefined
  return (
    <>
      {kind === 'm3u' ? (
        <Field
          label={files ? text.playlistUrlOrFile : text.playlistUrl}
          help={
            shortened !== undefined
              ? text.savedAddress(shortened)
              : files
                ? text.playlistUrlOrFileHint
                : text.playlistUrlHint
          }
        >
          <TextInput
            type={files ? 'text' : 'url'}
            inputMode="url"
            value={values.url}
            onValue={(url) => onChange({ url })}
            placeholder={shortened ?? 'https://…/playlist.m3u'}
            autoComplete="off"
            spellCheck={false}
            required={!editing}
            mono
          />
        </Field>
      ) : (
        <>
          <Field
            label={text.server}
            help={shortened !== undefined ? text.savedServer(shortened) : text.serverHint}
          >
            <TextInput
              type="url"
              inputMode="url"
              value={values.server}
              onValue={(server) => onChange({ server })}
              placeholder={shortened ?? 'https://…:8080'}
              autoComplete="off"
              spellCheck={false}
              required={!editing}
              mono
            />
          </Field>
          <Field label={text.username} help={editing ? text.usernameKeepHint : undefined}>
            <TextInput
              value={values.username}
              onValue={(username) => onChange({ username })}
              autoComplete="off"
              spellCheck={false}
              required={!editing}
            />
          </Field>
          <Field label={text.password} help={editing ? text.passwordKeepHint : undefined}>
            <TextInput
              type="password"
              revealable
              value={values.password}
              onValue={(password) => onChange({ password })}
              autoComplete="new-password"
              required={!editing}
            />
          </Field>
        </>
      )}
      <Field label={text.userAgent} help={text.userAgentHint}>
        <TextInput
          value={values.userAgent}
          onValue={(userAgent) => onChange({ userAgent })}
          maxLength={512}
          autoComplete="off"
          spellCheck={false}
          mono
        />
      </Field>
    </>
  )
}

/** What a source just added brings: its channels, movies and series, as imported. */
export function addedParts(t: Messages, language: string, source: IptvSource): string[] {
  const text = t.sourceAdd
  const number = (n: number) => n.toLocaleString(language)
  return [
    source.options.liveTv ? text.channels(number(source.lineup.channels)) : '',
    source.options.movies ? text.movies(number(source.vod.shownMovies)) : '',
    source.options.series ? text.series(number(source.vod.shownSeries)) : '',
  ].filter(Boolean)
}

/**
 * Adds an IPTV source to a scope in two steps: the account (an M3U playlist or an Xtream Codes
 * account, with its guide), then which categories to import and how, from a preview of its list.
 */
export function IptvAddFlow({
  scope,
  usedBy,
  onAdded,
}: {
  scope: Scope
  /** Who uses a server source; left out for a member's own. */
  usedBy?: UsedBy
  onAdded: (added: Addon) => void
}) {
  const { t } = useI18n()
  const text = t.sourceAdd
  const files = useSessionUser().isAdministrator
  const [step, setStep] = useState<'account' | 'categories'>('account')
  const formId = useId()
  const [name, setName] = useState('')
  const [kind, setKind] = useState<Kind>('m3u')
  const [account, setAccount] = useState(emptyAccount)
  const [guideUrl, setGuideUrl] = useState('')
  const [providerGuide, setProviderGuide] = useState(true)
  const [options, setOptions] = useState<IptvOptions>(defaultIptvOptions)
  // Each preview is tied to the account it was read from: a change reads it again.
  const [previewOf, setPreviewOf] = useState(0)
  const accountJSON: IptvAccount =
    kind === 'm3u'
      ? { kind, url: account.url.trim(), userAgent: account.userAgent.trim() }
      : {
          kind,
          server: account.server.trim(),
          username: account.username,
          password: account.password,
          userAgent: account.userAgent.trim(),
        }
  const mutation = useMutation({
    mutationFn: () =>
      addIptvSource(scope, {
        usedBy,
        name: name.trim(),
        ...accountJSON,
        providerGuide: kind === 'xtream' && providerGuide,
        guideUrl: kind === 'xtream' && providerGuide ? '' : guideUrl.trim(),
        // Turned on for an Xtream account, then the kind changed: only Xtream accounts group their
        // copies, and give the ids titles are described by after each download.
        options: {
          ...options,
          titleVersions: kind === 'xtream' && options.titleVersions,
          describeAfterDownload: kind === 'xtream' && options.describeAfterDownload,
        },
      }),
    onSuccess: (added) => {
      queryClient.setQueryData<Addon[]>(queryKeys.addons(scope), (old) =>
        old === undefined ? old : [...old, added],
      )
      onAdded(added)
    },
    onSettled: () => invalidateScope(scope),
  })

  function next(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    mutation.reset()
    setStep('categories')
  }

  function changeAccount(change: () => void) {
    mutation.reset()
    change()
    setPreviewOf((n) => n + 1)
    setOptions((current) => ({ ...current, excluded: [], vodExcluded: [] }))
  }

  return (
    <div className="flex flex-col gap-4">
      <p className="text-small text-ink-3">{text.iptvHelp}</p>
      <ol aria-label={text.steps} className="flex flex-wrap gap-2">
        {(['account', 'categories'] as const).map((id, index) => (
          <li
            key={id}
            aria-current={step === id ? 'step' : undefined}
            className={cx(
              'inline-flex min-h-9 items-center gap-2 rounded-control px-3 text-control font-semibold',
              step === id ? 'bg-s2 text-ink' : 'text-ink-3',
            )}
          >
            <span className="figures">{index + 1}</span>
            {id === 'account' ? text.stepAccount : text.stepImport}
          </li>
        ))}
      </ol>
      {step === 'account' ? (
        <form id={formId} onSubmit={next} noValidate className="flex flex-col gap-4">
          <Field label={text.name}>
            <TextInput
              value={name}
              onValue={(value) => {
                mutation.reset()
                setName(value)
              }}
              maxLength={64}
              autoComplete="off"
              required
            />
          </Field>
          <div className="flex flex-col gap-2">
            <span className="text-control font-medium text-ink">{text.account}</span>
            <Segmented<Kind>
              label={text.account}
              value={kind}
              onChange={(value) => changeAccount(() => setKind(value))}
              options={[
                { value: 'm3u', label: text.m3u },
                { value: 'xtream', label: text.xtream },
              ]}
              className="self-start"
            />
          </div>
          <AccountFields
            kind={kind}
            values={account}
            onChange={(patch) =>
              changeAccount(() => setAccount((current) => ({ ...current, ...patch })))
            }
          />
          {kind === 'xtream' && (
            <Checkbox
              label={text.providerGuide}
              help={text.providerGuideHelp}
              checked={providerGuide}
              onChange={setProviderGuide}
            />
          )}
          {(kind === 'm3u' || !providerGuide) && (
            <Field
              label={files ? text.guideUrlOrFile : text.guideUrl}
              help={files ? text.guideUrlOrFileHint : text.guideUrlHint}
            >
              <TextInput
                type={files ? 'text' : 'url'}
                inputMode="url"
                value={guideUrl}
                onValue={(value) => {
                  mutation.reset()
                  setGuideUrl(value)
                }}
                placeholder="https://…/guide.xml.gz"
                autoComplete="off"
                spellCheck={false}
                mono
              />
            </Field>
          )}
          <AddActions>
            <Button
              type="submit"
              form={formId}
              variant="primary"
              disabled={
                name.trim() === '' ||
                (kind === 'm3u' ? account.url.trim() === '' : account.server.trim() === '')
              }
            >
              {text.next}
            </Button>
          </AddActions>
        </form>
      ) : (
        <div className="flex flex-col gap-4">
          <SourceOptions
            value={options}
            xtream={kind === 'xtream'}
            onChange={(patch) => {
              mutation.reset()
              setOptions((current) => ({ ...current, ...patch }))
            }}
            queryKey={['iptv-preview', scope, previewOf]}
            load={(by, signal) => previewNewSource(scope, accountJSON, by, signal)}
          />
          {mutation.isError && <FieldError>{errorMessage(t, mutation.error)}</FieldError>}
          <AddActions>
            <Button
              variant="secondary"
              disabled={mutation.isPending}
              onClick={() => setStep('account')}
            >
              {text.back}
            </Button>
            <Button
              variant="primary"
              loading={mutation.isPending}
              disabled={!optionsValid(options)}
              onClick={() => mutation.mutate()}
            >
              {text.import}
            </Button>
          </AddActions>
        </div>
      )}
    </div>
  )
}

/**
 * Changes a source's name and account, or a tuner's name and address; its categories and channels
 * are on its own page.
 */
export function IptvEditForm({
  scope,
  addon,
  onSaved,
  onCancel,
}: {
  scope: Scope
  addon: Addon
  onSaved: (updated: Addon) => void
  onCancel: () => void
}) {
  const { t } = useI18n()
  const kind = addon.kind as Kind | 'hdhomerun'
  const [name, setName] = useState(addon.name)
  const currentAgent = addon.source?.userAgent ?? ''
  const saved: Saved = {
    address: addon.source?.address ?? addon.manifestUrl,
    whole: addon.source?.addressWhole ?? false,
  }
  // A tuner's address and a list that is a file of the server hold no login: the server sends
  // them whole, and their field starts with them. Another address stays out of the browser.
  const currentUrl = saved.whole ? saved.address : ''
  const [account, setAccount] = useState({
    ...emptyAccount,
    url: currentUrl,
    userAgent: currentAgent,
  })
  const mutation = useMutation({
    mutationFn: (patch: IptvSourcePatch) => updateIptvSource(scope, addon.id, patch),
    onSuccess: onSaved,
    onSettled: () => invalidateScope(scope),
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const patch: IptvSourcePatch = { name: name.trim() }
    const url = account.url.trim()
    if ((kind === 'm3u' || kind === 'hdhomerun') && url !== '' && url !== currentUrl) {
      patch.url = url
    }
    // Only what is typed: the server keeps an Xtream account's server, username or password left
    // empty, each.
    if (kind === 'xtream') {
      if (account.server.trim() !== '') patch.server = account.server.trim()
      if (account.username !== '') patch.username = account.username
      if (account.password !== '') patch.password = account.password
    }
    if (kind !== 'hdhomerun' && account.userAgent.trim() !== currentAgent) {
      patch.userAgent = account.userAgent.trim()
    }
    mutation.mutate(patch)
  }

  return (
    <form onSubmit={submit} noValidate className="flex flex-col gap-4">
      <Field label={t.sourceAdd.name}>
        <TextInput
          value={name}
          onValue={setName}
          maxLength={64}
          autoComplete="off"
          required
          autoFocus
        />
      </Field>
      {kind === 'hdhomerun' ? (
        <Field label={t.sourceAdd.tunerAddress} help={t.sourceAdd.tunerAddressHint}>
          <TextInput
            inputMode="url"
            value={account.url}
            onValue={(url) => setAccount((current) => ({ ...current, url }))}
            placeholder="192.168.1.20"
            autoComplete="off"
            spellCheck={false}
            mono
          />
        </Field>
      ) : (
        <AccountFields
          kind={kind}
          values={account}
          onChange={(patch) => setAccount((current) => ({ ...current, ...patch }))}
          saved={saved}
        />
      )}
      <p className="text-small text-ink-3">{t.sources.iptvHint}</p>
      {mutation.isError && <FieldError>{errorMessage(t, mutation.error)}</FieldError>}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" variant="primary" loading={mutation.isPending}>
          {t.common.save}
        </Button>
        <Button variant="ghost" onClick={onCancel}>
          {t.common.cancel}
        </Button>
      </div>
    </form>
  )
}
