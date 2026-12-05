// The Polyfin badge on a title page and its menu, each in a closed shadow root. The badge asks
// Polyfin about the title through the script's service (see polyfin.ts); the menu's rows act
// through it too, and it signs in with Quick Connect.
//
// The page sees the two hosts and nothing else: they are plain span and div elements, made in the
// script's world, so that no custom element of the page's reaches their roots; their size does
// not change with the badge's state; their texts are generated content (see `text` in dom.ts);
// and only the user's own presses and keys act, on the menu as drawn (see Menu's #drawn).

import { h, icon, logo, text, type IconName } from './dom.ts'
import { applyStyle, badgeCss, menuCss, noticeFloatingStyle, noticeStyle } from './style.ts'
import type { DeviceInfo, FoundItem } from './convert.ts'
import type { MessageKey, Translate } from './i18n/index.ts'
import type { Failure, LookupAnswer, PlaylistInfo, Polyfin } from './polyfin.ts'
import type { Anchor, PageTitle } from './sites/types.ts'

type BadgeState =
  | { kind: 'idle' }
  | { kind: 'looking' }
  | { kind: 'signedOut'; expired: boolean }
  | { kind: 'unreachable' }
  | { kind: 'error' }
  | { kind: 'answer'; answer: LookupAnswer }

/** The sign-in with Quick Connect, as the menu shows it while signed out. */
type SignIn =
  | { kind: 'idle' }
  | { kind: 'starting' }
  | { kind: 'code'; code: string; expiresAt: number }
  | { kind: 'expired' }
  | { kind: 'failed'; error: Failure }

type View = 'main' | 'play' | 'playlists' | 'newPlaylist'

/** What a row shows for 3 s after its action: done, or why it failed. */
interface RowNote {
  key: string
  text: string
  failed: boolean
}

const doneDelay = 3000
/** How often the code's countdown is drawn, and every how many of those the server is asked. */
const tick = 1000
const pollEvery = 3

/** Opens one of Polyfin's pages in a new tab, which learns nothing of the page it came from. */
function openPage(url: string): void {
  window.open(url, '_blank', 'noopener,noreferrer')
}

/** Minutes and seconds left until `until`. */
function timeLeft(until: number): string {
  const seconds = Math.max(0, Math.round((until - Date.now()) / 1000))
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}

/** Puts a host at the anchor, or floating at the bottom right when there is none. */
function placeHost(host: HTMLElement, anchor: Anchor | null): void {
  if (!anchor) {
    host.setAttribute('data-floating', '')
    document.body.append(host)
    return
  }
  host.removeAttribute('data-floating')
  const { element, place } = anchor
  if (place === 'before') element.before(host)
  else if (place === 'after') element.after(host)
  else if (place === 'prepend') element.prepend(host)
  else element.append(host)
}

/**
 * What shows instead of the badge when the manager runs the script in the page's own world (see
 * apartFromPage in gm.ts): one short line that says so, its title how to install it apart, and
 * nothing else. It has no menu, and the script neither reads its sign-in nor asks Polyfin anything
 * there. A plain element with its text and inline styles: in the page's world, attachShadow is the
 * page's to hook, and the line holds nothing a root would hide.
 */
export class PageWorldNotice {
  readonly host: HTMLElement

  constructor(t: Translate) {
    this.host = document.createElement('span')
    this.host.setAttribute('role', 'note')
    this.host.title = t('pageWorldHelp')
    this.host.textContent = t('pageWorld')
  }

  place(anchor: Anchor | null): void {
    placeHost(this.host, anchor)
    const style = this.host.style
    style.cssText = ''
    for (const [name, value] of Object.entries(anchor ? noticeStyle : noticeFloatingStyle)) {
      style.setProperty(name, value, 'important')
    }
  }
}

export class Badge {
  readonly host: HTMLElement
  readonly #root: ShadowRoot
  readonly #button: HTMLButtonElement
  readonly #dot: HTMLElement
  readonly #title: PageTitle
  readonly #polyfin: Polyfin
  readonly #t: Translate
  #state: BadgeState = { kind: 'idle' }
  #signIn: SignIn = { kind: 'idle' }
  #userName: string | undefined
  #menu: Menu | undefined
  #anchor: Anchor | null = null
  #timer: number | undefined
  /** The countdown of the code shown, which the timer redraws alone. */
  #countdown: HTMLElement | undefined
  /** The code's place, which shows the code only while nothing hides the menu (see #drawCode). */
  #code: HTMLElement | undefined

  constructor(title: PageTitle, polyfin: Polyfin, t: Translate) {
    this.#title = title
    this.#polyfin = polyfin
    this.#t = t
    // A plain span: a page may define a custom element's name before the script runs, then reach
    // the closed root of the element it defined, never a span's.
    this.host = document.createElement('span')
    this.#root = this.host.attachShadow({ mode: 'closed' })
    applyStyle(this.#root, badgeCss)
    this.#dot = h('span', { class: 'dot' })
    this.#button = h(
      'button',
      {
        class: 'badge',
        type: 'button',
        'aria-haspopup': 'menu',
        'aria-expanded': 'false',
        'aria-label': t('badgeOpen'),
      },
      logo(),
      h('span', {}, t('badgeLabel')),
      this.#dot,
    )
    // The menu opens on the press itself: some sites redraw the title block when it is pressed,
    // which moves the badge before a click could complete. Keyboard activation still clicks.
    let pressed = false
    this.#button.addEventListener('pointerdown', (event) => {
      if (!event.isTrusted || event.button !== 0) return
      pressed = true
      this.toggle()
    })
    this.#button.addEventListener('click', (event) => {
      if (!event.isTrusted) return
      if (pressed) pressed = false
      else this.toggle()
    })
    this.#root.append(this.#button)
    this.#setState({ kind: 'idle' })
  }

  /** Puts the badge at the anchor, or floating at the bottom right when there is none. */
  place(anchor: Anchor | null): void {
    this.#anchor = anchor
    placeHost(this.host, anchor)
  }

  /** Puts the badge back where it was when the site redrew its anchor. */
  restore(anchor: Anchor | null): void {
    if (this.host.isConnected) return
    this.place(anchor ?? (this.#anchor?.element.isConnected ? this.#anchor : null))
  }

  destroy(): void {
    this.#stopSignIn()
    this.#menu?.close(false)
    this.host.remove()
  }

  /** Looks the page's title up as the user signed in; signed out, the badge says so. */
  async lookup(): Promise<void> {
    this.#setState({ kind: 'looking' })
    this.#userName = await this.#polyfin.userName()
    const answer = await this.#polyfin.lookup(this.#title)
    if (answer.ok) this.#setState({ kind: 'answer', answer: answer.value })
    else this.#failed(answer.error)
  }

  toggle(): void {
    if (this.#menu) {
      this.#menu.close(true)
      return
    }
    void this.#open()
  }

  async #open(): Promise<void> {
    this.#menu = new Menu(this.#button, this.host, () => {
      this.#menu = undefined
      this.#button.setAttribute('aria-expanded', 'false')
    })
    this.#button.setAttribute('aria-expanded', 'true')
    this.#render()
    // Another tab may have signed in or out since the page loaded.
    this.#userName = await this.#polyfin.userName()
    const signedOut = this.#state.kind === 'signedOut'
    if (this.#userName === undefined && !signedOut) {
      this.#setState({ kind: 'signedOut', expired: false })
    } else if (this.#userName !== undefined && (signedOut || this.#state.kind === 'idle')) {
      void this.lookup()
    } else {
      this.#render()
    }
  }

  #failed(error: Failure): void {
    if (error === 'signedOut' || error === 'expired') {
      this.#userName = undefined
      this.#setState({ kind: 'signedOut', expired: error === 'expired' })
    } else if (error === 'unreachable') this.#setState({ kind: 'unreachable' })
    else this.#setState({ kind: 'error' })
  }

  #setState(state: BadgeState): void {
    this.#state = state
    let dot: string = state.kind
    if (state.kind === 'answer') dot = state.answer.state
    this.#dot.setAttribute('data-state', dot)
    this.#render()
  }

  #render(view: View = this.#menu?.view ?? 'main', note?: RowNote): void {
    if (!this.#menu) return
    const t = this.#t
    const state = this.#state
    const menu = this.#menu
    menu.view = view
    switch (state.kind) {
      case 'idle':
      case 'looking':
        menu.show([h('div', { class: 'note' }, h('span', { class: 'spinner' }), t('menuLooking'))])
        return
      case 'signedOut':
        this.#renderSignIn(state.expired)
        return
      case 'unreachable':
        menu.show([
          h('div', { class: 'note' }, t('menuUnreachable', { host: this.#serverHost() })),
          menu.button(t('menuTryAgain'), () => void this.lookup(), { primary: true }),
          this.#signOutRow(),
        ])
        return
      case 'error':
        menu.show([
          h('div', { class: 'note' }, t('errorServer')),
          menu.button(t('menuTryAgain'), () => void this.lookup(), { primary: true }),
          this.#signOutRow(),
        ])
        return
    }
    const answer = state.answer
    if (answer.state === 'traktOff') {
      menu.show([
        h('div', { class: 'note' }, t('menuUnidentified')),
        h('div', { class: 'hint' }, t('menuTraktOff')),
        this.#signOutRow(),
      ])
      return
    }
    if (answer.state === 'missing') {
      const name = this.#title.name
      menu.show([
        h('div', { class: 'note' }, t('menuMissing')),
        name &&
          menu.row('search', t('menuSearch'), () => {
            openPage(this.#polyfin.searchPage(name))
            menu.close(false)
          }),
        this.#signOutRow(),
      ])
      return
    }
    const item = answer.item
    if (view === 'play') void this.#renderPlay(item)
    else if (view === 'playlists') void this.#renderPlaylists(item)
    else if (view === 'newPlaylist') this.#renderNewPlaylist(item)
    else this.#renderMain(item, note)
  }

  #serverHost(): string {
    return new URL(this.#polyfin.server.address).host
  }

  /** The end of a signed-in menu: Sign out, naming the account, under a line. */
  #signOutRow(): DocumentFragment | null {
    const menu = this.#menu
    const name = this.#userName
    if (!menu || name === undefined) return null
    const end = document.createDocumentFragment()
    end.append(
      h('div', { class: 'sep' }),
      menu.row('signOut', this.#t('menuSignOut', { name }), () => void this.#signOut()),
    )
    return end
  }

  async #signOut(): Promise<void> {
    this.#stopSignIn()
    await this.#polyfin.signOut()
    this.#userName = undefined
    this.#setState({ kind: 'signedOut', expired: false })
  }

  // Signing in with Quick Connect: the code, a button that opens Polyfin's approval page, and the
  // wait for the approval, which goes on while the menu is closed.

  #renderSignIn(expired: boolean): void {
    const menu = this.#menu
    if (!menu) return
    const t = this.#t
    const signIn = this.#signIn
    if (signIn.kind === 'code') {
      this.#countdown = text(t('signInWaiting', { time: timeLeft(signIn.expiresAt) }))
      this.#code = h('div', { class: 'code' })
      menu.show([
        h('div', { class: 'note' }, t('signInCode')),
        this.#code,
        h('div', { class: 'hint' }, t('signInHelp')),
        menu.button(t('signInApprove'), () => openPage(this.#polyfin.approvalPage(signIn.code)), {
          primary: true,
        }),
        h('div', { class: 'hint', role: 'status' }, this.#countdown),
      ])
      menu.onChange = () => this.#drawCode()
      this.#drawCode()
      return
    }
    menu.show([
      h('div', { class: 'note' }, t(expired ? 'menuExpired' : 'menuSignedOut')),
      signIn.kind === 'expired' && h('div', { class: 'hint' }, t('signInExpired')),
      signIn.kind === 'failed' &&
        h('div', { class: 'hint', role: 'alert' }, this.#signInError(signIn.error)),
      signIn.kind === 'starting'
        ? this.#loading()
        : menu.button(
            t(signIn.kind === 'expired' ? 'signInNewCode' : 'signIn'),
            () => void this.#startSignIn(),
            { primary: true },
          ),
    ])
  }

  #signInError(error: Failure): string {
    const t = this.#t
    if (error === 'quickConnectOff') return t('signInOff')
    if (error === 'refused') return t('signInRefused')
    if (error === 'tooMany') return t('signInTooMany')
    if (error === 'unreachable') return t('menuUnreachable', { host: this.#serverHost() })
    return t('errorServer')
  }

  async #startSignIn(): Promise<void> {
    this.#stopSignIn()
    this.#signIn = { kind: 'starting' }
    this.#render()
    const started = await this.#polyfin.quickConnectStart()
    this.#signIn = started.ok
      ? { kind: 'code', ...started.value }
      : { kind: 'failed', error: started.error }
    this.#render()
    if (!started.ok) return
    let ticks = 0
    let asking = false
    this.#timer = window.setInterval(() => {
      ticks += 1
      const signIn = this.#signIn
      if (signIn.kind !== 'code') return
      // The countdown and the code alone: the rest of the menu stays as drawn, as a press needs.
      this.#countdown?.setAttribute(
        'data-text',
        this.#t('signInWaiting', { time: timeLeft(signIn.expiresAt) }),
      )
      this.#drawCode()
      if (ticks % pollEvery !== 0 || asking) return
      asking = true
      void this.#polyfin.quickConnectPoll().then((polled) => {
        asking = false
        if (this.#signIn.kind !== 'code' || (polled.ok && polled.value === 'waiting')) return
        window.clearInterval(this.#timer)
        this.#timer = undefined
        if (polled.ok && polled.value === 'signedIn') {
          this.#signIn = { kind: 'idle' }
          void this.lookup()
          return
        }
        this.#signIn = polled.ok ? { kind: 'expired' } : { kind: 'failed', error: polled.error }
        this.#render()
      })
    }, tick)
  }

  /** Stops waiting for an approval, and forgets the code. */
  #stopSignIn(): void {
    window.clearInterval(this.#timer)
    this.#timer = undefined
    if (this.#signIn.kind !== 'idle') this.#polyfin.quickConnectCancel()
    this.#signIn = { kind: 'idle' }
  }

  /**
   * The code while nothing hides or covers the menu, as a press needs (see Menu.clear); else
   * words to uncover it. A page could otherwise draw its own code over the menu's, and have the
   * user approve the page's own sign-in, though Polyfin refuses a web page that asks as the
   * script (internal/jellyfin, webPage).
   */
  #drawCode(): void {
    const signIn = this.#signIn
    const box = this.#code
    if (signIn.kind !== 'code' || !box || !this.#menu) return
    const clear = this.#menu.clear()
    // The words take another height than the code: the rows under them move, and settle again.
    if (box.hasAttribute('data-covered') === clear) this.#menu.settle()
    box.toggleAttribute('data-covered', !clear)
    box.replaceChildren(text(clear ? signIn.code : this.#t('signInCovered')))
  }

  #header(item: FoundItem): HTMLElement {
    const t = this.#t
    let sub = item.year ? String(item.year) : ''
    if (item.type === 'Episode' && item.seriesName) {
      sub = t('menuEpisode', {
        season: item.season ?? '?',
        episode: item.episode ?? '?',
        series: item.seriesName,
      })
    }
    return h(
      'div',
      { class: 'head' },
      h('div', { class: 'title' }, item.name),
      sub && h('div', { class: 'sub' }, sub),
    )
  }

  #renderMain(item: FoundItem, note?: RowNote): void {
    const menu = this.#menu
    if (!menu) return
    const t = this.#t
    const noted = (key: string) => (note?.key === key ? note : undefined)
    menu.show([
      this.#header(item),
      menu.row('open', t('menuOpen'), () => {
        openPage(this.#polyfin.itemPage(item.id))
        menu.close(false)
      }),
      menu.row('play', t('menuPlay'), () => this.#render('play'), {
        submenu: true,
        note: noted('play'),
      }),
      menu.row('bolt', t('menuPrepare'), () => void this.#prepare(item), {
        note: noted('prepare'),
      }),
      menu.row(
        'heart',
        t(item.isFavorite ? 'menuFavoriteRemove' : 'menuFavoriteAdd'),
        () => void this.#favorite(item),
        { note: noted('favorite'), checked: item.isFavorite },
      ),
      menu.row(
        'bookmark',
        t(item.onWatchlist ? 'menuWatchlistRemove' : 'menuWatchlistAdd'),
        () => void this.#watchlist(item),
        { note: noted('watchlist'), checked: item.onWatchlist },
      ),
      menu.row('list', t('menuPlaylist'), () => this.#render('playlists'), {
        submenu: true,
        note: noted('playlist'),
      }),
      this.#signOutRow(),
    ])
  }

  async #renderPlay(item: FoundItem): Promise<void> {
    const menu = this.#menu
    if (!menu) return
    const t = this.#t
    menu.show([menu.back(t('menuBack'), () => this.#render('main')), this.#loading()])
    const answer = await this.#polyfin.devices()
    if (this.#menu !== menu || menu.view !== 'play') return
    const found: DeviceInfo[] = answer.ok ? answer.value : []
    const web = menu.row('globe', t('menuPlayWeb'), () => {
      openPage(this.#polyfin.itemPage(item.id))
      menu.close(false)
    })
    menu.show([
      menu.back(t('menuBack'), () => this.#render('main')),
      ...found.map((device) => menu.row('tv', device.name, () => void this.#play(item, device))),
      found.length > 0 && h('div', { class: 'sep' }),
      web,
      found.length === 0 && h('div', { class: 'hint' }, t('menuPlayHint')),
      !answer.ok && h('div', { class: 'hint' }, this.#errorText(answer.error)),
    ])
  }

  async #renderPlaylists(item: FoundItem): Promise<void> {
    const menu = this.#menu
    if (!menu) return
    const t = this.#t
    menu.show([menu.back(t('menuBack'), () => this.#render('main')), this.#loading()])
    const answer = await this.#polyfin.playlists()
    if (this.#menu !== menu || menu.view !== 'playlists') return
    const lists: PlaylistInfo[] = answer.ok ? answer.value : []
    menu.show([
      menu.back(t('menuBack'), () => this.#render('main')),
      ...lists.map((list) => menu.row('list', list.name, () => void this.#addTo(item, list))),
      lists.length === 0 && answer.ok && h('div', { class: 'hint' }, t('menuPlaylistNone')),
      !answer.ok && h('div', { class: 'hint' }, this.#errorText(answer.error)),
      h('div', { class: 'sep' }),
      menu.row('plus', t('menuPlaylistNew'), () => this.#render('newPlaylist')),
      item.type === 'Series' && h('div', { class: 'hint' }, t('menuPlaylistSeries')),
    ])
  }

  #renderNewPlaylist(item: FoundItem): void {
    const menu = this.#menu
    if (!menu) return
    const t = this.#t
    const input = h('input', {
      type: 'text',
      maxlength: '200',
      'aria-label': t('menuPlaylistName'),
      placeholder: t('menuPlaylistName'),
    })
    const form = menu.form([input], t('menuPlaylistCreate'), () => {
      const name = input.value.trim()
      if (name) void this.#create(item, name)
    })
    menu.show([menu.back(t('menuBack'), () => this.#render('playlists')), form])
    input.focus()
  }

  #loading(): HTMLElement {
    return h('div', { class: 'note' }, h('span', { class: 'spinner' }), this.#t('menuLoading'))
  }

  #errorText(error: Failure, context?: 'playlist' | 'device' | 'prepare'): string {
    const keys: Partial<Record<Failure, MessageKey>> = {
      unreachable: 'errorUnreachable',
      notFound: context === 'prepare' ? 'errorCannotPrepare' : 'errorNotFound',
      badRequest: context === 'prepare' ? 'errorCannotPrepare' : 'errorUnknown',
      refused:
        context === 'playlist'
          ? 'errorReadOnly'
          : context === 'device'
            ? 'errorDevice'
            : 'errorForbidden',
      server: 'errorServer',
    }
    return this.#t(keys[error] ?? 'errorUnknown')
  }

  /** Shows a row's outcome on the main view, for 3 s. */
  #note(key: string, text: string, failed: boolean): void {
    const menu = this.#menu
    if (!menu) return
    this.#render('main', { key, text, failed })
    // The outcome of the user's press is a change: a second press of a double one waits for it.
    menu.settle()
    setTimeout(() => {
      if (this.#menu === menu && menu.view === 'main') this.#render('main')
    }, doneDelay)
  }

  #updateItem(change: Partial<FoundItem>): void {
    if (this.#state.kind !== 'answer' || this.#state.answer.state !== 'found') return
    this.#state = {
      kind: 'answer',
      answer: { state: 'found', item: { ...this.#state.answer.item, ...change } },
    }
  }

  async #favorite(item: FoundItem): Promise<void> {
    const answer = await this.#polyfin.favorite(item.id, !item.isFavorite)
    if (!answer.ok) return this.#actionFailed('favorite', answer.error)
    this.#updateItem({ isFavorite: answer.value })
    this.#note(
      'favorite',
      this.#t(answer.value ? 'doneFavoriteAdded' : 'doneFavoriteRemoved'),
      false,
    )
  }

  async #watchlist(item: FoundItem): Promise<void> {
    const answer = await this.#polyfin.watchlist(item.id, !item.onWatchlist)
    if (!answer.ok) return this.#actionFailed('watchlist', answer.error)
    this.#updateItem({ onWatchlist: answer.value })
    this.#note(
      'watchlist',
      this.#t(answer.value ? 'doneWatchlistAdded' : 'doneWatchlistRemoved'),
      false,
    )
  }

  async #prepare(item: FoundItem): Promise<void> {
    const answer = await this.#polyfin.prepare(item.id)
    if (!answer.ok) return this.#actionFailed('prepare', answer.error, 'prepare')
    this.#note(
      'prepare',
      this.#t(answer.value === 'queued' ? 'donePreparing' : 'donePrepared'),
      false,
    )
  }

  async #play(item: FoundItem, device: DeviceInfo): Promise<void> {
    const answer = await this.#polyfin.play(item, device.sessionId)
    if (!answer.ok) return this.#actionFailed('play', answer.error, 'device')
    this.#note('play', this.#t('donePlaying', { device: device.name }), false)
  }

  async #addTo(item: FoundItem, list: PlaylistInfo): Promise<void> {
    const answer = await this.#polyfin.addToPlaylist(list.id, item.id)
    if (!answer.ok) return this.#actionFailed('playlist', answer.error, 'playlist')
    this.#note('playlist', this.#t('donePlaylist', { name: list.name }), false)
  }

  async #create(item: FoundItem, name: string): Promise<void> {
    const answer = await this.#polyfin.newPlaylist(name, item.id)
    if (!answer.ok) return this.#actionFailed('playlist', answer.error)
    this.#note('playlist', this.#t('donePlaylist', { name: answer.value.name }), false)
  }

  #actionFailed(key: string, error: Failure, context?: 'playlist' | 'device' | 'prepare'): void {
    if (error === 'expired' || error === 'signedOut') {
      this.#failed(error)
      return
    }
    this.#note(key, this.#errorText(error, context), true)
  }
}

interface RowOptions {
  submenu?: boolean
  primary?: boolean
  checked?: boolean
  note?: RowNote
}

/**
 * How long the menu must stay as drawn, in place, before a press in it counts: a page could
 * otherwise change or move it under a press meant for what was there before.
 */
const settleTime = 500

/** IntersectionObserver v2's entry, where the browser has it. */
type VisibilityEntry = IntersectionObserverEntry & { isVisible?: boolean }

/**
 * The menu: a panel under the badge, in its own shadow root at the document's end. Its actions
 * run only for the user's own press or key, on the menu as drawn (see #drawn).
 */
class Menu {
  view: View = 'main'
  readonly #host: HTMLElement
  readonly #panel: HTMLElement
  readonly #badge: HTMLElement
  /** The badge's host: from outside its closed shadow root, events show only the host. */
  readonly #badgeHost: HTMLElement
  readonly #onClose: () => void
  readonly #cleanup: (() => void)[] = []
  /** When the panel's rows last changed or moved, or the panel came back into view. */
  #drawnAt = 0
  /** The rows as last drawn (see #layout). */
  #shown = ''
  #left = Number.NaN
  #top = Number.NaN
  /** Whether the browser sees the panel unobscured: 'unknown' where it cannot tell, 'waiting'
   * until its first report. */
  #visibility: 'unknown' | 'waiting' | 'visible' | 'hidden' = 'unknown'
  /** Called when the browser sees the panel hidden, or seen again (see clear). */
  onChange: (() => void) | undefined

  constructor(badge: HTMLElement, badgeHost: HTMLElement, onClose: () => void) {
    this.#badge = badge
    this.#badgeHost = badgeHost
    this.#onClose = onClose
    // A plain div, as the badge's host is a plain span.
    this.#host = document.createElement('div')
    const root = this.#host.attachShadow({ mode: 'closed' })
    applyStyle(root, menuCss)
    this.#panel = h('div', { class: 'menu', role: 'menu' })
    root.append(this.#panel)
    document.documentElement.append(this.#host)
    this.#position()

    const outside = (event: Event) => {
      if (!event.isTrusted) return
      const path = event.composedPath()
      if (!path.includes(this.#host) && !path.includes(this.#badgeHost)) this.close(false)
    }
    const keys = (event: KeyboardEvent) => {
      if (event.isTrusted) this.#keys(event)
    }
    const reposition = () => this.#position()
    document.addEventListener('pointerdown', outside, true)
    this.#panel.addEventListener('keydown', keys)
    window.addEventListener('resize', reposition)
    window.addEventListener('scroll', reposition, true)
    this.#cleanup.push(
      () => document.removeEventListener('pointerdown', outside, true),
      () => window.removeEventListener('resize', reposition),
      () => window.removeEventListener('scroll', reposition, true),
    )

    // IntersectionObserver v2 (Chromium) tells whether anything hides the panel: transparency,
    // a filter, a transform, or anything drawn over it, even what lets presses through.
    if ('isVisible' in IntersectionObserverEntry.prototype) {
      this.#visibility = 'waiting'
      const options: IntersectionObserverInit & { trackVisibility: boolean; delay: number } = {
        threshold: 0,
        trackVisibility: true,
        delay: 100,
      }
      const observer = new IntersectionObserver((entries) => {
        for (const entry of entries as VisibilityEntry[]) {
          const next = entry.isVisible ? 'visible' : 'hidden'
          // Back into view: the user sees it again from now. Its first report is no change.
          if (next === 'visible' && this.#visibility === 'hidden') {
            this.#drawnAt = performance.now()
          }
          const changed = next !== this.#visibility
          this.#visibility = next
          if (changed) this.onChange?.()
        }
      }, options)
      observer.observe(this.#panel)
      this.#cleanup.push(() => observer.disconnect())
    }
  }

  show(children: (Node | null | undefined | false | '')[]): void {
    const focused =
      this.#panel.contains(document.activeElement) || this.#panel.matches(':focus-within')
    this.#panel.replaceChildren(...children.filter((child): child is Node => Boolean(child)))
    // A redraw that keeps every row where it was, such as a row's note and its end, changes
    // no press's meaning: only one that moves, adds or swaps rows starts the settle time again.
    const shown = this.#layout()
    if (shown !== this.#shown) this.#drawnAt = performance.now()
    this.#shown = shown
    this.#position()
    if (focused || this.view !== 'main') this.#focusFirst()
    else queueMicrotask(() => this.#focusFirst())
  }

  row(
    name: IconName,
    label: string,
    action: () => void,
    options: RowOptions = {},
  ): HTMLButtonElement {
    const shown = options.note?.text ?? label
    const lead = options.note && !options.note.failed ? icon('check') : icon(name)
    const button = h(
      'button',
      {
        class: options.primary ? 'row primary' : 'row',
        type: 'button',
        role: 'menuitem',
        'aria-label': shown,
        // What the row does, whatever its label or note says (see #layout).
        'data-row': name,
      },
      lead,
      h('span', { class: 'label' }, shown),
      options.submenu ? h('span', { class: 'end' }, icon('chevron')) : null,
    )
    if (options.checked !== undefined) {
      button.setAttribute('role', 'menuitemcheckbox')
      button.setAttribute('aria-checked', String(options.checked))
    }
    if (options.submenu) button.setAttribute('aria-haspopup', 'menu')
    if (options.note) button.setAttribute(options.note.failed ? 'data-failed' : 'data-done', '')
    button.addEventListener('click', (event) => this.#act(event, action))
    return button
  }

  button(label: string, action: () => void, options: RowOptions = {}): HTMLButtonElement {
    const button = h(
      'button',
      {
        class: options.primary ? 'row primary' : 'row',
        type: 'button',
        role: 'menuitem',
        'aria-label': label,
        'data-row': label,
      },
      label,
    )
    button.addEventListener('click', (event) => this.#act(event, action))
    return button
  }

  back(label: string, action: () => void): HTMLButtonElement {
    return this.row('back', label, action)
  }

  /** A form of `fields` and a button labelled `label`, whose submission runs `submit` as a
   * row's press runs its action. */
  form(fields: Node[], label: string, submit: () => void): HTMLFormElement {
    const button = h('button', { class: 'row primary', type: 'submit', 'aria-label': label }, label)
    const form = h('form', {}, ...fields, button)
    // A press on the button submits the form: one that does not count submits nothing.
    button.addEventListener('click', (event) => {
      if (!this.#drawn(event)) event.preventDefault()
    })
    form.addEventListener('submit', (event) => {
      event.preventDefault()
      this.#act(event, submit)
    })
    return form
  }

  close(refocus: boolean): void {
    for (const undo of this.#cleanup) undo()
    this.#host.remove()
    this.#onClose()
    if (refocus) this.#badge.focus()
  }

  /** Restarts the settle time: the menu now shows the outcome of the user's press. */
  settle(): void {
    this.#drawnAt = performance.now()
  }

  /** Runs `action` for a press that counts (see #drawn). The press itself restarts the settle
   * time, so that the second press of a double one does nothing. */
  #act(event: Event, action: () => void): void {
    if (!this.#drawn(event)) return
    this.settle()
    action()
  }

  /**
   * Whether `event` is the user's own, on the menu as drawn: made by the browser, not a script;
   * at least `settleTime` after the menu's rows last changed or moved; and with nothing hiding
   * the menu (see clear), so that the user saw what they pressed. A host the page moved goes
   * back to the document's end, and the press after it waits for the settle time.
   */
  #drawn(event: Event): boolean {
    if (!event.isTrusted || performance.now() - this.#drawnAt < settleTime) return false
    const html = document.documentElement
    if (this.#host.parentNode !== html || this.#host.nextElementSibling) {
      html.append(this.#host)
      this.#drawnAt = performance.now()
      return false
    }
    return this.clear()
  }

  /**
   * Whether nothing hides or covers the menu. A page may make the document transparent, filter,
   * clip or mask it, move or scale it, draw something over the menu (after it in the document, in
   * the document's ::after, or in the top layer), or move the menu's host. IntersectionObserver
   * v2, where the browser has it, also tells of anything else drawn over the panel; until its
   * first report, the menu counts as hidden.
   */
  clear(): boolean {
    if (this.#visibility === 'waiting' || this.#visibility === 'hidden') return false
    const html = document.documentElement
    if (this.#host.parentNode !== html || this.#host.nextElementSibling) return false
    if (!this.#host.checkVisibility({ opacityProperty: true, visibilityProperty: true })) {
      return false
    }
    const style = getComputedStyle(html)
    if (style.opacity !== '1' || style.mixBlendMode !== 'normal') return false
    // Each of these hides what it applies to; a property the browser lacks reads as ''.
    for (const property of [
      'filter',
      'clip-path',
      'mask-image',
      '-webkit-mask-image',
      '-webkit-mask-box-image',
      'mask-border-source',
    ]) {
      const value = style.getPropertyValue(property)
      if (value !== '' && value !== 'none') return false
    }
    const after = getComputedStyle(html, '::after').content
    if (after !== 'none' && after !== 'normal') return false
    for (const selector of [':modal', ':popover-open', ':fullscreen']) {
      try {
        if (document.querySelector(selector)) return false
      } catch {
        // A browser without this selector has nothing it matches either.
      }
    }
    // Where it was put, at its size: no transform or zoom of the document moved or scaled it.
    const box = this.#panel.getBoundingClientRect()
    return (
      Math.abs(box.left - this.#left) <= 1 &&
      Math.abs(box.top - this.#top) <= 1 &&
      Math.abs(box.width - this.#panel.offsetWidth) <= 1 &&
      Math.abs(box.height - this.#panel.offsetHeight) <= 1
    )
  }

  /**
   * The view, and each row's purpose and box: what a press on the panel would do. A row's label
   * or note changes neither (see `data-row`).
   */
  #layout(): string {
    const rows = this.#rows().map((row) => {
      const box = row.getBoundingClientRect()
      return `${row.getAttribute('data-row')}@${Math.round(box.top)}+${Math.round(box.height)}`
    })
    return `${this.view}|${rows.join('|')}`
  }

  #rows(): HTMLElement[] {
    return [...this.#panel.querySelectorAll<HTMLElement>('button, input')]
  }

  #focusFirst(): void {
    const rows = this.#rows()
    const first =
      rows.find((row) => row.tagName === 'INPUT') ?? rows[this.view === 'main' ? 0 : 1] ?? rows[0]
    first?.focus({ preventScroll: true })
  }

  #keys(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      this.close(true)
      return
    }
    if (
      event.key !== 'ArrowDown' &&
      event.key !== 'ArrowUp' &&
      event.key !== 'Home' &&
      event.key !== 'End'
    ) {
      return
    }
    const rows = this.#rows()
    if (rows.length === 0) return
    event.preventDefault()
    const root = this.#panel.getRootNode() as ShadowRoot
    const at = rows.indexOf(root.activeElement as HTMLElement)
    let next = 0
    if (event.key === 'ArrowDown') next = (at + 1) % rows.length
    else if (event.key === 'ArrowUp') next = (at - 1 + rows.length) % rows.length
    else if (event.key === 'End') next = rows.length - 1
    rows[next]?.focus()
  }

  /** Puts the panel under the badge, else above it; a move counts as a change (see #drawn). */
  #position(): void {
    const box = this.#badge.getBoundingClientRect()
    const width = 280
    const left = Math.round(Math.max(8, Math.min(box.left, window.innerWidth - width - 8)))
    const below = box.bottom + 6
    const height = this.#panel.offsetHeight || 200
    const top = Math.round(
      below + height > window.innerHeight - 8 ? Math.max(8, box.top - height - 6) : below,
    )
    if (left === this.#left && top === this.#top) return
    this.#left = left
    this.#top = top
    this.#drawnAt = performance.now()
    this.#panel.style.setProperty('transform', `translate(${left}px, ${top}px)`)
  }
}
