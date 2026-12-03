import { ArrowSquareOutIcon, DownloadSimpleIcon } from '@phosphor-icons/react'
import { docsUrl } from '@/app/Brand'
import { useI18n } from '@/i18n'
import { ExternalButtonLink } from '@/ui'

/** The browser script's address: Polyfin serves it with its header (internal/server/companion.go). */
const scriptPath = '/companion/polyfin-companion.user.js'

/**
 * My account › Browser script: the userscript manager to install once in each browser, then the
 * script itself, which the manager installs from its address and keeps up to date with the server,
 * and the page of the documentation.
 */
export function OwnBrowserScript() {
  const { t } = useI18n()
  const text = t.account.browserScript
  const browsers = [text.browsers.chromium, text.browsers.firefox, text.browsers.safari]
  return (
    <div className="flex max-w-measure flex-col gap-4">
      <div>
        <p className="text-control text-ink">{text.managers}</p>
        <dl className="mt-2 grid gap-x-4 gap-y-2 sm:grid-cols-[minmax(0,13rem)_minmax(0,1fr)]">
          {browsers.map((browser) => (
            <div key={browser.name} className="contents">
              <dt className="text-control font-semibold text-ink">{browser.name}</dt>
              <dd className="text-control text-ink-2">{browser.how}</dd>
            </div>
          ))}
        </dl>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <ExternalButtonLink
          href={scriptPath}
          target="_blank"
          rel="noopener noreferrer"
          icon={DownloadSimpleIcon}
        >
          {text.install}
        </ExternalButtonLink>
        <ExternalButtonLink
          variant="ghost"
          href={`${docsUrl}/browser-script`}
          target="_blank"
          rel="noopener noreferrer"
          iconEnd={ArrowSquareOutIcon}
        >
          {text.docs}
        </ExternalButtonLink>
      </div>
      <p className="text-small text-ink-2">
        {text.installHelp} {text.signIn}
      </p>
    </div>
  )
}
