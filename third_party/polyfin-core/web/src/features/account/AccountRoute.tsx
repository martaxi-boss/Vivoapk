import { useQuery } from '@tanstack/react-query'
import { useEffect, useId, useState, type ReactNode } from 'react'
import { useLocation, useSearchParams } from 'react-router'
import {
  fetchMyDevices,
  fetchOwnAppImport,
  fetchOwnReminders,
  fetchOwnImport,
  fetchStatus,
  fetchOwnShareLinks,
  fetchTracking,
  ownAppConnections,
  ownAppReaders,
  queryClient,
  queryKeys,
  signOutMyDevice,
  startOwnAppImport,
  userImageUrl,
  type OwnAppImport,
  type SessionUser,
} from '@/api'
import { PageLayout } from '@/app/PageLayout'
import { useSessionUser } from '@/app/session'
import DeviceList from '@/features/users/DeviceList'
import { useWatching, WatchingLink } from '@/features/users/rows'
import NotificationTargets from '@/features/notifications/NotificationTargets'
import StatisticsView from '@/features/statistics/StatisticsView'
import { useI18n } from '@/i18n'
import { Avatar, SectionNav, type SectionNavItem } from '@/ui'
import AppImport, { AppConnections } from './AppImport'
import PasswordForm from './PasswordForm'
import ServerImport from './ServerImport'
import SharedLinks from './SharedLinks'
import TrackingServices from './TrackingServices'
import { ReminderList, ReminderSettingsForm } from './Reminders'
import { OwnMetadataLanguage } from './MetadataLanguage'
import { OwnWebTheme } from './WebTheme'
import { OwnAudioRegion } from './AudioRegion'
import { OwnInterfaceSize } from './InterfaceSize'
import { OwnMoonfin } from './Moonfin'
import { OwnBrowserScript } from './BrowserScript'
import { OwnSoundOptions } from './Sound'
import ResetPreferences from './ResetPreferences'
import TasteProfile from './TasteProfile'
import { HiddenList, HomeRowList, NextUpList, ResumeList } from './WatchingLists'
import { OwnOnNow, useOwnOnNow } from './OnNow'
import OwnTrackChoices from './TrackChoices'
import TwoStep from './TwoStep'
import ProviderLink from './ProviderLink'

type GroupId = 'account' | 'watching' | 'language-sound' | 'services' | 'import'
type SectionId =
  | 'password'
  | 'two-step'
  | 'provider'
  | 'devices'
  | 'appearance'
  | 'statistics'
  | 'resume'
  | 'next-up'
  | 'hidden'
  | 'home-rows'
  | 'live-tv'
  | 'taste'
  | 'shared-links'
  | 'reminders'
  | 'languages'
  | 'track-choices'
  | 'sound'
  | 'tracking'
  | 'notifications'
  | 'moonfin'
  | 'browser-script'
  | 'import'
  | 'app-import'

/**
 * The page's sections in their groups, in the order of the page: the account itself first, what a
 * member comes for most, then what they watch, its languages and sound, the services connected and
 * the imports.
 */
const sectionGroups: readonly { id: GroupId; sections: readonly SectionId[] }[] = [
  { id: 'account', sections: ['password', 'two-step', 'provider', 'devices', 'appearance'] },
  {
    id: 'watching',
    sections: [
      'statistics',
      'resume',
      'next-up',
      'hidden',
      'home-rows',
      'live-tv',
      'taste',
      'shared-links',
      'reminders',
    ],
  },
  { id: 'language-sound', sections: ['languages', 'track-choices', 'sound'] },
  { id: 'services', sections: ['tracking', 'notifications', 'moonfin', 'browser-script'] },
  { id: 'import', sections: ['import', 'app-import'] },
]

/** How often the user's own import is read while it runs. */
const ownImportPollMs = 2000

/** A section's anchor stays clear of the top row, and on a phone of the strip of sections too. */
const anchorMargin =
  'scroll-mt-[calc(var(--spacing-topbar)+2rem)] max-md:scroll-mt-[calc(var(--spacing-topbar)+4.5rem)]'

/**
 * `/me/account`, in the frame of a user's page: a band with the person (avatar, name, role) and
 * Reset my preferences, then the sections as words on the left, in groups, and their content
 * beside them. Account: password, two-step sign-in, the identity provider (while the server offers
 * one), devices, and the interface size with the web player theme. What I watch: statistics,
 * Continue Watching, Next Up, hidden titles, home rows, what On Now lists (with the Live TV
 * permission), the taste profile, shared links (while the user may share or has links) and
 * programme reminders (with the Live TV permission). Languages
 * and sound: the metadata language with the audio region, track choices and sound. Services:
 * tracking (for a member, while the server is set up with one), notifications, Moonfin's companion
 * and the browser script. Import: from another server and from an app (unless the server turns it
 * off). Every setting saves as it changes, so the page has no unsaved dock.
 */
export default function AccountRoute() {
  const { t } = useI18n()
  const text = t.account
  const user = useSessionUser()
  const ownImport = useQuery({
    queryKey: queryKeys.ownImport,
    queryFn: ({ signal }) => fetchOwnImport(signal),
    // React Query pauses this while the page is hidden, and stops it when the page is left.
    refetchInterval: (query) =>
      query.state.data?.import?.state === 'running' ? ownImportPollMs : false,
  })
  const ownAppImport = useQuery({
    queryKey: queryKeys.ownAppImport,
    queryFn: ({ signal }) => fetchOwnAppImport(signal),
    refetchInterval: (query) =>
      query.state.data?.import?.state === 'running' ||
      query.state.data?.connections.some((c) => c.importing)
        ? ownImportPollMs
        : false,
  })
  // Shown once the server says the setting allows it; the apps connected, while any is, to
  // disconnect them.
  const importing = ownImport.data?.enabled === true
  const importingFromApps = ownAppImport.data?.enabled === true
  const appConnections = ownAppImport.data?.connections ?? []
  const shareLinks = useQuery({
    queryKey: queryKeys.ownShareLinks,
    queryFn: ({ signal }) => fetchOwnShareLinks(signal),
  })
  // Shown while the user may share or has links, and when the web player's Share opened the page,
  // which then says why no link can be made.
  const [params] = useSearchParams()
  const sharing =
    shareLinks.data !== undefined &&
    (shareLinks.data.allowed || shareLinks.data.links.length > 0 || params.has('share'))
  // Reminders are listed for a user with the Live TV permission.
  const reminders = useQuery({
    queryKey: queryKeys.ownReminders,
    queryFn: ({ signal }) => fetchOwnReminders(signal),
  })
  const reminding = reminders.data?.available === true
  // On Now's choice is shown to a user with the Live TV permission.
  const onNowShown = useOwnOnNow().data?.available === true
  const appImportShown = importingFromApps || appConnections.length > 0
  // A member sees the tracking services the server is set up with, and no section without one.
  const tracking = useQuery({
    queryKey: queryKeys.tracking,
    queryFn: ({ signal }) => fetchTracking(signal),
  }).data
  const trackingShown =
    user.isAdministrator || tracking === undefined || tracking.services.some((s) => s.available)
  // The identity provider the server offers, whose link the last section makes.
  const provider = useQuery({
    queryKey: queryKeys.status,
    queryFn: ({ signal }) => fetchStatus(signal),
  }).data?.provider
  const { hash } = useLocation()

  // Sections drawn once their answer comes: a #section address scrolls once it is there.
  useEffect(() => {
    if (hash) document.getElementById(hash.slice(1))?.scrollIntoView({ block: 'start' })
  }, [hash, sharing, reminding, onNowShown, provider, trackingShown, importing, appImportShown])

  const shown: Record<SectionId, boolean> = {
    password: true,
    'two-step': true,
    provider: provider != null,
    devices: true,
    appearance: true,
    statistics: true,
    resume: true,
    'next-up': true,
    hidden: true,
    'home-rows': true,
    'live-tv': onNowShown,
    taste: true,
    'shared-links': sharing,
    reminders: reminding,
    languages: true,
    'track-choices': true,
    sound: true,
    tracking: trackingShown,
    notifications: true,
    moonfin: true,
    'browser-script': true,
    import: ownImport.data !== undefined && importing,
    'app-import': ownAppImport.data !== undefined && appImportShown,
  }
  const labels: Record<SectionId, string> = {
    password: text.sections.password,
    'two-step': text.sections.twoStep,
    provider: text.sections.provider,
    devices: text.sections.devices,
    appearance: text.sections.appearance,
    statistics: text.sections.statistics,
    resume: text.sections.resume,
    'next-up': text.sections.nextUp,
    hidden: text.sections.hidden,
    'home-rows': text.sections.homeRows,
    'live-tv': text.sections.liveTv,
    taste: text.sections.taste,
    'shared-links': text.sections.sharedLinks,
    reminders: text.sections.reminders,
    languages: text.sections.languages,
    'track-choices': text.sections.trackChoices,
    sound: text.sections.sound,
    tracking: text.sections.tracking,
    notifications: text.sections.notifications,
    moonfin: text.sections.moonfin,
    'browser-script': text.sections.browserScript,
    import: text.sections.import,
    'app-import': text.sections.appImport,
  }
  const groupLabels: Record<GroupId, string> = {
    account: text.groups.account,
    watching: text.groups.watching,
    'language-sound': text.groups.languageSound,
    services: text.groups.services,
    import: text.groups.import,
  }
  // Words only, as on a user's page, under their group's word; a group with nothing shown is left
  // out.
  const groups = sectionGroups
    .map((group) => ({
      id: group.id,
      label: groupLabels[group.id],
      items: group.sections
        .filter((id) => shown[id])
        .map((id): SectionNavItem => ({ id, label: labels[id], to: `#${id}` })),
    }))
    .filter((group) => group.items.length > 0)
  const current = useCurrentSection(
    sectionGroups.flatMap((group) => group.sections.filter((id) => shown[id])),
  )

  return (
    <PageLayout
      head={<PersonBand user={user} />}
      nav={<SectionNav label={text.sectionsLabel} current={current} items={groups} />}
    >
      <AccountSection id="password" title={labels.password} help={text.passwordHelp}>
        <PasswordForm />
      </AccountSection>
      <AccountSection id="two-step" title={labels['two-step']} help={text.twoStep.help}>
        <TwoStep />
      </AccountSection>
      {provider != null && (
        <AccountSection
          id="provider"
          title={labels.provider}
          help={text.provider.help(provider.name)}
        >
          <ProviderLink provider={provider} />
        </AccountSection>
      )}
      <AccountSection id="devices" title={labels.devices} help={text.devicesHelp}>
        <DeviceList
          queryKey={queryKeys.myDevices}
          load={fetchMyDevices}
          signOut={signOutMyDevice}
        />
      </AccountSection>
      {/* Settings of one row each, two to a section: each row names itself and says what it is
          for. Their own anchors stay, for the links to them. */}
      <AccountSection id="appearance" title={labels.appearance}>
        <div className="grid grid-cols-[minmax(0,1fr)] gap-1.5">
          <div id="interface-size" className={anchorMargin}>
            <OwnInterfaceSize />
          </div>
          <div id="web-theme" className={anchorMargin}>
            <OwnWebTheme />
          </div>
        </div>
      </AccountSection>
      <AccountSection id="statistics" title={labels.statistics} help={text.statisticsHelp}>
        <div className="space-y-6">
          <StatisticsView scope="own" />
        </div>
      </AccountSection>
      <AccountSection id="resume" title={labels.resume} help={text.watching.resumeHelp}>
        <ResumeList />
      </AccountSection>
      <AccountSection id="next-up" title={labels['next-up']} help={text.watching.nextUpHelp}>
        <NextUpList />
      </AccountSection>
      <AccountSection id="hidden" title={labels.hidden} help={text.watching.hiddenHelp}>
        <HiddenList />
      </AccountSection>
      <AccountSection id="home-rows" title={labels['home-rows']} help={text.homeRows.help}>
        <HomeRowList />
      </AccountSection>
      {onNowShown && (
        <AccountSection id="live-tv" title={labels['live-tv']} help={text.onNow.help}>
          <OwnOnNow />
        </AccountSection>
      )}
      <AccountSection id="taste" title={labels.taste} help={text.taste.help}>
        <TasteProfile />
      </AccountSection>
      {sharing && (
        <AccountSection
          id="shared-links"
          title={labels['shared-links']}
          help={text.sharedLinksHelp}
        >
          <SharedLinks allowed={shareLinks.data.allowed} links={shareLinks.data.links} />
        </AccountSection>
      )}
      {reminding && (
        <AccountSection id="reminders" title={labels.reminders} help={text.reminders.help}>
          <ReminderList />
        </AccountSection>
      )}
      <AccountSection id="languages" title={labels.languages}>
        <div className="grid grid-cols-[minmax(0,1fr)] gap-1.5">
          <div id="metadata-language" className={anchorMargin}>
            <OwnMetadataLanguage />
          </div>
          <div id="audio-region" className={anchorMargin}>
            <OwnAudioRegion />
          </div>
        </div>
      </AccountSection>
      <AccountSection
        id="track-choices"
        title={labels['track-choices']}
        help={text.trackChoices.help}
      >
        <OwnTrackChoices />
      </AccountSection>
      <AccountSection id="sound" title={labels.sound} help={text.sound.help}>
        <OwnSoundOptions />
      </AccountSection>
      {trackingShown && (
        <AccountSection id="tracking" title={labels.tracking} help={text.tracking.description}>
          <TrackingServices />
        </AccountSection>
      )}
      <AccountSection id="notifications" title={labels.notifications} help={text.notificationsHelp}>
        <div className="flex flex-col gap-6">
          <NotificationTargets scope="own" />
          <ReminderSettingsForm />
        </div>
      </AccountSection>
      <AccountSection id="moonfin" title={labels.moonfin} help={text.moonfin.sectionHelp}>
        <OwnMoonfin />
      </AccountSection>
      <AccountSection
        id="browser-script"
        title={labels['browser-script']}
        help={text.browserScript.sectionHelp}
      >
        <OwnBrowserScript />
      </AccountSection>
      {ownImport.data !== undefined && importing && (
        <AccountSection id="import" title={labels.import} help={text.serverImport.description}>
          <ServerImport own={ownImport.data} />
        </AccountSection>
      )}
      {ownAppImport.data !== undefined && appImportShown && (
        <AccountSection
          id="app-import"
          title={labels['app-import']}
          help={text.appImport.description}
        >
          <div className="flex flex-col gap-6">
            <AppConnections
              connections={appConnections}
              actions={ownAppConnections}
              onChanged={() =>
                void queryClient.invalidateQueries({ queryKey: queryKeys.ownAppImport })
              }
              scope="own"
              importEveryMinutes={ownAppImport.data.importEveryMinutes}
            />
            {importingFromApps && (
              <AppImport
                current={ownAppImport.data.import}
                addonsAllowed={ownAppImport.data.addonsAllowed}
                parentalControl={ownAppImport.data.parentalControl}
                readers={ownAppReaders}
                start={startOwnAppImport}
                onStarted={(started) =>
                  queryClient.setQueryData<OwnAppImport>(
                    queryKeys.ownAppImport,
                    (data) => data && { ...data, import: started },
                  )
                }
                own
                importEveryMinutes={ownAppImport.data.importEveryMinutes}
                secretKey={ownAppImport.data.secretKey}
              />
            )}
          </div>
        </AccountSection>
      )}
    </PageLayout>
  )
}

/**
 * The band at the top, as on a user's page: the avatar, the page's title, who is signed in and
 * their role, what they watch now, and Reset my preferences.
 */
function PersonBand({ user }: { user: SessionUser }) {
  const { t } = useI18n()
  const text = t.account
  const watching = useWatching(user.id)
  const [artFailed, setArtFailed] = useState<string | null>(null)
  const posterId = watching?.item?.posterId
  const art = posterId && artFailed !== posterId ? posterId : null
  return (
    <header className="mb-7 flex flex-wrap items-center gap-x-5 gap-y-3 rounded-panel bg-s1 px-5 py-4 max-md:mb-6 max-md:gap-x-3.5 max-md:px-4">
      <Avatar name={user.name} image={userImageUrl(user)} size="xl" />
      <div className="min-w-0 flex-1 basis-60 max-md:basis-40">
        <h1 className="text-h1 break-words text-ink">{text.title}</h1>
        <p className="mt-1 flex flex-wrap gap-x-3.5 gap-y-1 text-control text-ink-2">
          <span className="min-w-0 break-words">
            {text.signedInAs}
            <span className="font-semibold text-ink">{user.name}</span>
          </span>
          <span>{user.isAdministrator ? text.roles.administrator : text.roles.member}</span>
        </p>
        {watching !== null && (
          <WatchingLink session={watching} art={art} onArtError={() => setArtFailed(art)} />
        )}
      </div>
      <div className="flex max-w-full flex-wrap gap-2">
        <ResetPreferences />
      </div>
    </header>
  )
}

/**
 * A section of the page: an anchor for the list of sections, its title and what it is for. A
 * section of setting rows has no help of its own: each row says what it is for.
 */
function AccountSection({
  id,
  title,
  help,
  children,
}: {
  id: SectionId
  title: string
  help?: string
  children: ReactNode
}) {
  const headingId = useId()
  return (
    <section id={id} aria-labelledby={headingId} className={anchorMargin}>
      <h2 id={headingId} className="text-h2 text-ink">
        {title}
      </h2>
      {help !== undefined && <p className="mt-1 max-w-measure text-small text-ink-2">{help}</p>}
      <div className="mt-3">{children}</div>
    </section>
  )
}

/**
 * The section in view, for the list of sections: of the sections shown (`shown`, in the page's
 * order), the last one whose top has passed the upper third of the window, or the last one once
 * the page is scrolled to its end.
 */
function useCurrentSection(shown: readonly SectionId[]): SectionId | undefined {
  const [current, setCurrent] = useState<SectionId | undefined>(shown[0])
  // The sections come and go as their answers come: the effect follows the list, not the array.
  const order = shown.join(' ')
  useEffect(() => {
    const ids = order.split(' ') as SectionId[]
    function update() {
      const atEnd = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4
      let found = ids[0]
      for (const id of ids) {
        const element = document.getElementById(id)
        if (element && element.getBoundingClientRect().top <= window.innerHeight / 3) found = id
      }
      setCurrent(atEnd && window.scrollY > 0 ? ids[ids.length - 1] : found)
    }
    update()
    window.addEventListener('scroll', update, { passive: true })
    window.addEventListener('resize', update)
    return () => {
      window.removeEventListener('scroll', update)
      window.removeEventListener('resize', update)
    }
  }, [order])
  return current
}
