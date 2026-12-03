// English, the reference: every key here must exist in fr.ts, which `Messages` enforces. Values
// take {placeholders}, which `format` fills.

const en = {
  badgeLabel: 'Polyfin',
  badgeOpen: 'Polyfin: open the menu',
  pageWorld: 'Polyfin is off here: use Violentmonkey',
  pageWorldHelp:
    'Your userscript manager runs the Polyfin script inside this page, where the page could read your sign-in, so the script stays off. Install it with Violentmonkey, or on Safari with the Userscripts app.',
  menuLooking: 'Looking for this title in Polyfin…',
  menuSignedOut: 'Sign in to Polyfin to use it on this page.',
  menuExpired: 'Your sign-in ended. Sign in again.',
  menuMissing: 'None of your sources describes this title.',
  menuSearch: 'Search in Polyfin',
  menuUnidentified: 'Polyfin cannot tell which title this page shows.',
  menuTraktOff:
    'This server cannot identify Trakt pages: an administrator adds a Trakt app under Settings › Tracking.',
  menuUnreachable: 'Polyfin did not answer at {host}.',
  menuTryAgain: 'Try again',
  menuOpen: 'Open in Polyfin',
  menuPlay: 'Play',
  menuPlayWeb: 'In the web player',
  menuPlayHint: 'Open Polyfin in an app on your TV to play it there.',
  menuPrepare: 'Prepare playback',
  menuFavoriteAdd: 'Add to favorites',
  menuFavoriteRemove: 'Remove from favorites',
  menuWatchlistAdd: 'Add to Watchlist',
  menuWatchlistRemove: 'Remove from Watchlist',
  menuPlaylist: 'Add to playlist',
  menuPlaylistNew: 'New playlist…',
  menuPlaylistName: 'Playlist name',
  menuPlaylistCreate: 'Create',
  menuPlaylistNone: 'You have no playlist yet.',
  menuPlaylistSeries: 'A series adds its aired episodes.',
  menuBack: 'Back',
  menuLoading: 'Loading…',
  menuEpisode: 'S{season}:E{episode} · {series}',
  menuSignOut: 'Sign out of Polyfin ({name})',
  doneFavoriteAdded: 'Added to favorites',
  doneFavoriteRemoved: 'Removed from favorites',
  doneWatchlistAdded: 'Added to Watchlist',
  doneWatchlistRemoved: 'Removed from Watchlist',
  donePlaylist: 'Added to {name}',
  donePlaying: 'Playing on {device}',
  donePreparing: 'Preparing: playback will start at once',
  donePrepared: 'Ready: prepared lately, or preparation is off on this server',

  signIn: 'Sign in with Quick Connect',
  signInCode: 'Your code',
  signInCovered: 'Something covers this menu: uncover it to see your code.',
  signInHelp: 'Open Polyfin, type this code there and approve it. This page signs in by itself.',
  signInApprove: 'Open Polyfin to approve',
  signInWaiting: 'Waiting for approval. The code ends in {time}.',
  signInExpired: 'This code ended.',
  signInNewCode: 'New code',
  signInOff:
    'Quick Connect is off on this server. An administrator turns on Allow Quick Connect under Settings › General.',
  signInRefused:
    'Polyfin refused to sign in this account. It may be disabled, or outside its allowed hours or network: ask an administrator.',
  signInTooMany: 'Too many attempts. Wait a few minutes, then try again.',

  errorReadOnly: 'This playlist is read-only for you.',
  errorDevice: 'This device stopped accepting commands.',
  errorForbidden: 'Polyfin refused this.',
  errorNotFound: 'Polyfin no longer finds this title.',
  errorCannotPrepare: 'Polyfin cannot prepare this title.',
  errorUnreachable: 'Polyfin did not answer.',
  errorServer: 'Polyfin had a problem. Try again later.',
  errorUnknown: 'Something went wrong. Try again.',
}

export type Messages = typeof en

export default en
