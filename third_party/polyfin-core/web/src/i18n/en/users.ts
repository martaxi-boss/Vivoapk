/** Users: the user list and each user's permissions. */
const users = {
  users: {
    title: 'Users',
    description: 'Create and manage the accounts allowed to use this server.',
    listTitle: 'Accounts',
    empty: 'No user yet.',
    administrator: 'Administrator',
    hidden: 'Hidden from sign-in screen',
    disabled: 'Disabled',
    you: 'You',
    createTitle: 'Create a user',
    name: 'Name',
    password: 'Password',
    isAdministrator: 'Administrator',
    isAdministratorHelp: 'Administrators can manage users and server settings.',
    showOnSignIn: 'Show on the sign-in screen',
    showOnSignInHelp:
      'Visible users are listed on the sign-in screen of Jellyfin apps. Hidden users type their name, like the Jellyfin default. Other members’ apps are told of visible users only.',
    create: 'Create user',
    creating: 'Creating…',
    created: (name: string) => `${name} has been created.`,
    edit: 'Edit',
    close: 'Close',
    resetPassword: 'Reset password',
    newPassword: 'New password',
    resetPasswordHelp: 'Changing the password signs out all of this user’s Jellyfin devices.',
    passwordReset: 'The password has been reset.',
    accessTitle: 'Access',
    canSignIn: 'Can sign in',
    canSignInHelp:
      'Off, the account cannot sign in and all its devices are signed out. Everything it has stays.',
    providerOnly: 'Identity provider only',
    providerOnlyHelp:
      'The user signs in through the identity provider set up under Settings › Security, never with a password: the password is refused, and an account created so needs none. Jellyfin apps that cannot open the provider sign in with Quick Connect.',
    /** A user's page › Access: the account's link at the identity provider, while one is set up. */
    providerLink: 'Identity provider link',
    providerLinked: 'Linked',
    providerLinkedHelp:
      'Someone at the identity provider signs in as this account, whatever their name there becomes.',
    providerLinkEmail: 'Link at the next provider sign-in',
    providerLinkEmailHelp:
      'Not linked yet. The email of the person this account is for, as the identity provider gives it: the next person who signs in through the provider with this email, which the provider says is verified, gets this account, and the field empties. A name never links an account. Empty for none. Otherwise the account links itself under My account, as administrators and accounts with two-step sign-in always do.',
    ended: 'Ended',
    endsOn: (date: string) => `Ends on ${date}`,
    endedOn: (date: string) => `Ended on ${date}`,
    endMoment: (date: string, time: string) => `${date} at ${time}`,
    endTitle: 'Ends on',
    endHelp:
      'From this date, in the server’s time zone, the account is refused as a disabled one is: it cannot sign in, and its devices are refused. Everything it has stays, and a later date, or Never, brings it back.',
    endAdministratorHelp:
      'An administrator’s account never ends: making a user an administrator clears their end date.',
    endDate: 'End date',
    saveEnd: 'Save date',
    endNever: 'Never',
    videoTranscoding: 'Can convert video (transcoding)',
    videoTranscodingHelp:
      'Lets the server re-encode the video when this user’s app cannot play it as it is. Without it, the video plays as it is or simply repackaged, never re-encoded.',
    audioTranscoding: 'Can convert audio (transcoding)',
    audioTranscodingHelp:
      'Lets the server re-encode the audio when this user’s app cannot play it as it is, the video copied when it can be. Without it, the audio plays as it is, never re-encoded.',
    canDownload: 'Can download',
    canDownloadHelp: 'Lets this user save titles in Jellyfin apps to watch offline.',
    canPlayTorrents: 'Can play torrent streams',
    canPlayTorrentsHelp:
      'Offers this user the torrents addons list, while Settings › Torrents plays them. Off for everyone, administrators included, until given.',
    noTranscoding: 'No conversion',
    noVideoTranscoding: 'No video conversion',
    noAudioTranscoding: 'No audio conversion',
    noDownloads: 'No downloads',
    turnOffDownloads: 'Turn off downloads for everyone',
    turnOffDownloadsButton: 'Turn off',
    turnOffDownloadsConfirm:
      'Every user and every group lose the permission to download, also in the Jellyfin apps already signed in. You can give it back to a user or a group on their page, under Access.',
    turningOffDownloads: 'Turning off…',
    downloadsTurnedOff: (count: number) =>
      count === 0
        ? 'Nobody could download.'
        : count === 1
          ? '1 user can no longer download.'
          : `${count} users can no longer download.`,
    lastAdminHelp: 'The last enabled administrator cannot be deleted, demoted or disabled.',
    updated: 'Changes saved.',
    moreActions: (name: string) => `More actions for ${name}`,
    disable: 'Disable',
    enable: 'Enable',
    disableTitle: (name: string) => `Disable ${name}?`,
    disabling: 'Disabling…',
    disabledNow: (name: string) => `${name} has been disabled.`,
    enabledNow: (name: string) => `${name} can sign in again.`,
    disableConfirm: (name: string, devices: number | null) =>
      `${name} cannot sign in until you turn sign-in back on. ${
        devices === null
          ? 'All their devices are signed out'
          : devices === 0
            ? 'No device of theirs is signed in'
            : devices === 1
              ? 'Their device is signed out'
              : `Their ${devices} devices are signed out`
      }, and the links they shared stop working.`,
    makeAdministrator: 'Make administrator',
    makeAdministratorTitle: (name: string) => `Make ${name} an administrator?`,
    makeAdministratorConfirm: (name: string, group: string | null) =>
      `${name} can then manage users and server settings, and the account never ends.${
        group === null
          ? ''
          : ` ${name} also leaves the group ${group}: its values stay as their own settings.`
      }`,
    removeAdministrator: 'Remove administrator rights',
    removeAdministratorTitle: (name: string) => `Remove the administrator rights of ${name}?`,
    removeAdministratorConfirm: (name: string) =>
      `${name} can no longer manage users or server settings, and becomes a member with the permissions under Access.`,
    signOutAll: 'Sign out of all devices',
    signOutAllConfirm: (name: string) =>
      `Sign out every Jellyfin device of ${name}? Each app will need to sign in again.`,
    signingOutAll: 'Signing out…',
    signedOutAll: (count: number) =>
      count === 0
        ? 'No device was signed in.'
        : count === 1
          ? '1 device has been signed out.'
          : `${count} devices have been signed out.`,
    metadataLanguageTitle: 'Metadata language',
    metadataLanguageHelp:
      'The language of titles’ names, overviews and images in this user’s apps, when one of the server’s addons describes them in it; titles no addon describes in it keep the server’s description. Genres, ratings and people stay the same for everyone, so parental control and blocked genres judge every user alike. The names Polyfin makes itself follow it when Polyfin speaks it: English, French, German, Spanish, Italian or Portuguese.',
    metadataLanguageNone:
      'No addon of the server has a language yet. Give one a language on its page under Content › Sources.',
    webThemeTitle: 'Web player theme',
    webThemeHelp:
      'The web player’s look for this user, on every browser they sign in with: the server’s theme, LumaaGlaass, jellyfin-web’s own look, lighter, for TVs and older phones, or the Custom theme while it has a text. Browsers too old for LumaaGlaass get jellyfin-web’s own look by themselves.',
    webThemeChange: 'Let them change it',
    webThemeChangeHelp:
      'Under My account › Web player theme. Off, the theme chosen here stays theirs.',
    moonfinTitle: 'Moonfin',
    moonfinSectionHelp:
      'Moonfin’s apps find Polyfin’s companion for this user: their settings synced across their devices, MDBList ratings and TMDB extras.',
    moonfinRow: 'Companion',
    moonfinHelp: 'Server default follows Serve Moonfin’s companion, under Settings › Moonfin.',
    moonfinChange: 'Let them change it',
    moonfinChangeHelp: 'Under My account › Moonfin. Off, the choice made here stays theirs.',
    moonfinResetTitle: (name: string) => `Reset ${name}’s synced settings?`,
    moonfinResetConfirm:
      'Polyfin forgets the settings Moonfin’s apps synced for this user. Their devices then start again from the server’s defaults.',
    audioRegionTitle: 'Audio region',
    audioRegionHelp:
      'The dub this user prefers where a language is dubbed apart for a region, such as French for Quebec. It applies to the audio language they chose in their apps, else the server’s, when that is the region’s language, and sets it when neither is set: in that language, the audio tracks of the region play first, and its versions come first where the server orders versions by language.',
    parentalTitle: 'Parental control',
    maxRating: 'Maximum rating',
    maxRatingHelp:
      'The ratings of the server’s Rating country, set under Settings › General. Titles rated above this limit in that country are hidden from this user.',
    noLimit: 'No limit',
    blockUnratedMovies: 'Block unrated movies',
    blockUnratedShows: 'Block unrated shows',
    ratingLimit: (rating: string) => `Up to ${rating}`,
    ratingAge: (age: number) => `Age ${age}`,
    devicesTitle: 'Devices',
    delete: 'Delete user',
    deleteConfirm: (name: string) =>
      `Delete ${name}? Their devices are signed out and this cannot be undone.`,
    deleting: 'Deleting…',
    deleted: (name: string) => `${name} has been deleted.`,
    canAddAddons: 'Can add their own addons',
    canAddAddonsHelp:
      'Lets this user add Stremio addons of their own, and make smart lists, on their My sources page. Without it, their addons and smart lists are kept but not used.',
    noPersonalAddons: 'No own addons',
    blockedUntil: (time: string) => `Blocked until ${time}`,
    blockedHelp:
      'Too many wrong passwords were entered for this account from one address: sign-ins from that address are refused until then, even with the right password. Other addresses, and devices the account already used, still sign in.',
    unblock: 'Unblock',
    unblocking: 'Unblocking…',
    unblocked: 'The account is unblocked.',
    twoStepOn: 'Two-step sign-in is on.',
    twoStepHelp:
      'If this user lost the phone with their authenticator app and has no recovery code left, turn it off: they sign in with their password alone, then set it up again from My account.',
    turnOffTwoStep: 'Turn off two-step sign-in',
    turningOffTwoStep: 'Turning off…',
    turnOffTwoStepTitle: (name: string) => `Turn off the two-step sign-in of ${name}?`,
    turnOffTwoStepConfirm: (name: string) =>
      `${name} then signs in with their password alone. The activity log records that you turned it off.`,
    twoStepTurnedOff: 'Two-step sign-in is off for this user.',
    playbackAccessTitle: 'Playback and access',
    maxPlaybacks: 'Playbacks at once (0 = no limit)',
    maxPlaybacksHelp:
      'How many of this user’s devices can play at the same time. They can still sign in on more devices.',
    maxBitrate: 'Maximum quality',
    maxBitrateHelp:
      'Above it, the video is converted down when this user can use conversion; otherwise a lighter version plays.',
    bitrateNoLimit: 'No limit',
    bitrate4k: '40 Mbit/s (4K)',
    bitrate1080High: '20 Mbit/s (1080p, high quality)',
    bitrate1080: '10 Mbit/s (1080p)',
    bitrate720: '4 Mbit/s (720p)',
    bitrate480: '2 Mbit/s (480p)',
    bitrateOther: (mbits: string) => `${mbits} Mbit/s`,
    liveTv: 'Live TV',
    liveTvHelp: 'Shows the Live TV channels to this user.',
    syncPlay: 'Watch together',
    syncPlayHelp: 'Playing the same title in step with others, in the Jellyfin apps that offer it.',
    syncPlayCreateAndJoin: 'Create and join groups',
    syncPlayJoin: 'Join only',
    syncPlayNone: 'No',
    remoteControl: 'Can control other users’ apps',
    remoteControlHelp:
      'Lets this user play, pause or send messages to the Jellyfin apps of other users. Everyone can control their own apps.',
    liveTvManagement: 'Can record Live TV',
    liveTvManagementHelp: 'Schedule and delete recordings.',
    localFirst: 'Play local files first',
    localFirstHelp:
      'Puts the versions of local folders and network shares before the others in this user’s version menus, whatever "Order versions by" says, so that Play starts them. Other users keep the server’s order.',
    boostVolume: 'Boost the volume in the web player',
    boostVolumeHelp:
      'Makes videos louder in this user’s web player, in a browser and in the Jellyfin apps for Android and iOS: about 8 dB on quiet passages and 5 dB on loud ones, peaks held near full scale. The browser does the work, but for it to reach the streams of addons, the server sends this user’s web player those streams itself rather than sending the player to their source, which takes the server’s bandwidth. The apps’ own players are not reached, nor streams an iPhone or iPad plays as HLS.',
    convertSound: 'Convert the sound to even it',
    convertSoundHelp:
      'The server converts the audio of this user’s videos and channels and evens it at -16 LUFS, the picture copied, so that every app plays it louder and evenly. The cost: nothing plays directly, each play takes a little of the server’s processor, and surround sound reaches a receiver converted rather than as the original track.',
    visibleLibrariesTitle: 'Visible libraries',
    visibleLibrariesHelp:
      'The server’s libraries this user’s apps show. Libraries added later are shown. This only chooses the libraries shown: titles stay reachable through other libraries, search or links. To block titles, use parental control or blocked genres.',
    noServerLibraries: 'The server has no library yet.',
    blockedGenresTitle: 'Blocked genres',
    blockedGenresHelp:
      'Titles of any of these genres are hidden from this user everywhere, like titles above their parental control limit.',
    genre: 'Genre',
    genreHint: 'Pick a genre from the server’s libraries, or type one.',
    addGenre: 'Add',
    removeGenre: (genre: string) => `Remove ${genre}`,
    noBlockedGenres: 'No genre is blocked.',
    liveTvChannelsTitle: 'Live TV channels',
    liveTvChannelsHelp:
      'The channels of the server’s Live TV sources this user sees, chosen by group and by channel. Hidden channels are left out of the channel list, the guide, searches, Replay, recordings, timers and reminders, and do not play. The user’s own sources are not limited.',
    channelsMode: 'Channels',
    channelsAll: 'All',
    channelsOnly: 'Only these',
    channelsExcept: 'All except these',
    channelsOnlyHelp: 'Only the groups and channels ticked are shown.',
    channelsExceptHelp: 'The groups and channels ticked are hidden.',
    channelGroups: 'Groups',
    filterChannelGroups: 'Filter groups',
    moreChannelGroups: (count: number) => `${count} more: filter to find them.`,
    newChannelGroup: 'New',
    noChannelGroups: 'The server’s Live TV sources have no channel yet.',
    singleChannels: 'Channels',
    searchChannels: 'Search channels by name or number',
    tickedChannels: 'Ticked channels',
    noTickedChannels: 'No channel ticked.',
    goneChannel: 'Channel no longer listed',
    removeChannel: (name: string) => `Remove ${name}`,
    moreChannels: (count: number) => `${count} more: search to find them.`,
    hideNewChannelGroups: 'Hide channels from groups added later',
    hideNewChannelGroupsHelp:
      'Groups a source adds after this is saved are hidden. They show here ticked, marked New, until saved again.',
    allowedHoursTitle: 'Allowed hours',
    allowedHoursHelp:
      'When hours are set, this user can only sign in and use the server during them, in the server’s time zone. Outside them, their apps are refused.',
    noAllowedHours: 'No hours set: this user can use the server at any time.',
    day: 'Day',
    from: 'From',
    to: 'To',
    addHours: 'Add hours',
    removeHours: 'Remove',
    hoursOrder: 'Each end time must come after its start time.',
    days: {
      Sunday: 'Sunday',
      Monday: 'Monday',
      Tuesday: 'Tuesday',
      Wednesday: 'Wednesday',
      Thursday: 'Thursday',
      Friday: 'Friday',
      Saturday: 'Saturday',
      Everyday: 'Every day',
      Weekday: 'Weekdays (Monday to Friday)',
      Weekend: 'Weekends',
    },
    canManageCollections: 'Can manage collections',
    canManageCollectionsHelp:
      'Lets this user create collections of titles in Jellyfin apps, add titles to them or take titles out, and delete them. Every user sees the collections, each with only the titles they may see.',
    resetPinRequested: 'Password reset requested: PIN',
    resetPinValidUntil: (time: string) => `, valid until ${time}`,
    resetPinHelp:
      'Give this PIN to the user: they sign in with it, and it becomes their new password.',
    canManageSubtitles: 'Can manage subtitles',
    canManageSubtitlesHelp:
      'Lets this user add subtitle files to titles from their Jellyfin apps, and search the addons’ subtitles there.',
    canShare: 'Can share titles',
    canShareHelp:
      'Lets this user give a movie or an episode to someone without an account, through a link that expires, from My account or a title’s page in the web player, while Settings › Security › Allow share links is on. Turning it off revokes their links.',
    remoteAccess: 'Can connect from outside the local network',
    remoteAccessHelp:
      'Lets this user sign in, browse and play from anywhere. Turned off, they may only from the local network, administrators included, as Known proxies under Settings › Security tells it. The links they share still play anywhere.',
    remoteAccessUnknownProxy:
      'Health sees a reverse proxy missing from Known proxies: everyone who comes through it counts as outside the local network, so this user is refused through it, from the local network too.',
    openKnownProxies: 'Open Known proxies',
    shareLinksTitle: 'Shared links',
    shareLinksHelp:
      'The links this user made to share a movie or an episode. Revoke stops one at once.',
    qualityGroup: 'Quality group',
    qualityGroupHelp:
      'The highest resolution this user is offered. Higher versions are left out while one fits; if none fits, they are converted down, or refused when this user cannot use conversion. Live TV is converted down too. Only versions that fit are downloaded as they are; with "Converted downloads" on under Settings › Conversion (transcoding), the apps that ask for it download the others converted down.',
    qualityGroupOriginal: 'Original (no limit)',
    member: 'Member',
    lastActivityLabel: 'Last activity:',
    /** The app of a last activity in this admin app. */
    adminApp: 'Admin app',
    active: 'Active',
    pinRequested: 'PIN requested',
    emptyHelp:
      'Create an account for each person who watches here, then sign in with it from a Jellyfin app.',
    devicesEmptyHelp: 'Apps show here once they sign in with this account.',
    notFound: 'User not found',
    notFoundHelp: 'This user no longer exists, or the address is wrong. Pick a user from the list.',
    backToUsers: 'Back to users',
    sectionsLabel: 'Sections of the user',
    profileTitle: 'Name and password',
    accessHelp: 'Each change is saved at once.',
    noServerLibrariesHelp:
      'Add a library in Content › Libraries, then choose here which ones this user sees.',
    moreTitle: 'Imports and downloads',
    turnOffDownloadsSummary:
      'Every user and group loses the permission to download, once you confirm.',
    libraryShown: 'Shown',
    libraryHidden: 'Hidden',
    draftInvalid: 'A section has an error to fix before saving.',
    watching: (title: string) => `Watching ${title}`,
    pausedOn: (title: string) => `Paused on ${title}`,
    positionOf: (position: string, total: string) => `${position} of ${total}`,
    metadataLanguageRow: 'Language of titles',
    webThemeRow: 'Theme',
    audioRegionRow: 'Dub region',
    advancedOptions: 'Advanced options',
    /** The heading words of a user's sections. */
    navAccount: 'Account',
    navPreferences: 'Preferences',
    navLimits: 'Limits',
    navActivity: 'Activity',
    jellyfinImport: {
      summary: 'Accounts and watch data from a Jellyfin, Emby or Plex server.',
      open: 'Import from another server',
      title: 'Import from another server',
      description:
        'Bring accounts and what they watched over from a Jellyfin, Emby or Plex server. Polyfin’s data is only added to, and nothing is written to the other server. Passwords do not come over: set one for each new account, or keep the one a user signs in with.',
      serverKind: 'Server',
      servers: {
        jellyfin: 'Jellyfin',
        emby: 'Emby',
        plex: 'Plex',
      },
      serverKindHelp: {
        jellyfin: 'Jellyfin, or a server that speaks its API.',
        emby: 'Emby, with its own API keys and users.',
        plex: 'Plex Media Server, read with its owner’s token.',
      },
      connectTitle: (server: string) => `Connect to ${server}`,
      connectHelp:
        'The address, key and passwords are only used for this import: Polyfin does not save them.',
      address: 'Server address',
      addressHelp: (server: string) =>
        `The address ${server} opens at in a browser. A local network address works.`,
      plexAddressHelp:
        'The address of Plex Media Server itself, usually on port 32400. A local network address works.',
      connectWith: 'Connect with',
      withApiKey: 'An API key',
      withAccount: 'A user account',
      apiKey: 'API key',
      apiKeyHelp:
        'Create one in Jellyfin’s dashboard, under API Keys: it reads every user’s watch data.',
      embyApiKeyHelp:
        'Create one in Emby’s settings, under API Keys: it reads every user’s watch data. A user’s own key is not taken: Emby does not tell whose it is.',
      plexToken: 'Plex token',
      plexTokenHelp:
        'The server owner’s token, which Polyfin only reads the server with. To find it, open Plex in a browser, signed in as the owner. Open the menu of any movie, choose Get Info, then View XML: the address of the page that opens ends with X-Plex-Token= followed by the token. Copy what follows it.',
      accountName: 'User name',
      accountNameHelp: (server: string) =>
        `An administrator’s account lists every user. Polyfin signs in as ${server}’s apps do, then signs out.`,
      accountPassword: 'Password',
      accountPasswordHelp: 'Leave it empty if the account has none.',
      connect: 'Connect',
      connecting: 'Connecting…',
      chooseTitle: 'Choose who to import',
      chooseHelp: (server: string, product: string, version: string) =>
        `${server}, ${product} ${version}. For each user, choose the Polyfin account to import into, or create one.`,
      changeServer: 'Change server',
      noUsers: (product: string) => `This ${product} server has no user.`,
      lastActivityLabel: 'Last activity:',
      importAs: 'Import into',
      skip: 'Do not import',
      newUser: 'New user',
      watchData: 'Import watch data',
      watchDataHelp: 'Played titles with their dates, resume points and favorites.',
      plexOwnerWatchDataHelp:
        'Played titles with their dates and play counts, resume points and ratings.',
      plexWatchDataHelp:
        'The titles this account played to the end on this server, from Plex’s playback history, with their dates and play counts. Titles it marked as watched or synced from its Plex account, and its resume points, stay on Plex.',
      watchDataNeeded: 'Without it, nothing is imported for this user.',
      /** What an import brings besides watch data, each on by default. */
      extras: {
        title: 'Also bring',
        ratings: 'Ratings',
        ratingsHelp:
          'Each user’s ratings from 0 to 10, as they are. A thumb up without a rating becomes a favorite. A rating Polyfin already has stays.',
        collections: 'Collections',
        collectionsHelp:
          'The server’s collections, as Polyfin collections every user sees, with the titles found. A collection with no title found is not created.',
        playlists: 'Playlists',
        playlistsHelp:
          'Each user’s video playlists, as playlists of their own, in order, with the titles found.',
        plexHelp:
          'Plex gives ratings and playlists only for the accounts read with their own token: the owner’s, and the others’ once you sign in with Plex as the owner.',
      },
      plexNotice:
        'With the owner’s token, Plex lets Polyfin read the owner’s played titles, resume points and ratings. Of the other accounts, it gives only their playback history on this server: the titles they played to the end here. Titles they marked as watched without playing them, titles synced from their Plex account, their resume points and their ratings are not in it. To read each account’s own watch data, sign in with Plex as the owner above. Plex has no favorites to import.',
      /** The owner's sign-in to Plex, in the import of a Plex server. */
      plexOwner: {
        title: 'Read every account with Plex',
        help: 'Sign in with Plex as this server’s owner. Plex then gives Polyfin the token of each account the server is shared with, and Polyfin reads with it what the account played, marked or synced as watched, its resume points and its ratings, not only its plays here. The profiles of your Plex Home are read with their PIN, when they have one.',
        signIn: 'Sign in with Plex as the owner',
        checking: 'Asking Plex which accounts it gives a token for…',
        signedInAs: (name: string) => `Signed in to Plex as ${name}, the server’s owner.`,
        signOut: 'Sign out of Plex',
        notice:
          'Polyfin reads each account below with the token Plex gives the owner for it, as that account’s own Plex apps read this server. The tokens serve this import only: they are never kept, and your sign-in is signed out of Plex once the import ends.',
        all: 'Everything: the titles played, marked or synced as watched, the resume points and the ratings.',
        pin: 'A Plex Home profile with a PIN: everything with its PIN, only its plays on this server without it.',
        plays:
          'Only its plays on this server, from Plex’s playback history: Plex gives no token for this account.',
        everything: 'Everything',
        playsOnly: 'Plays only',
        pinLabel: 'Profile PIN',
        pinHelp: (name: string) =>
          `The PIN ${name} asks for on Plex. Left empty, only its plays are read.`,
      },
      ownerNotice: (owner: string | null, signedIn: boolean) =>
        `${signedIn ? `Signed in as ${owner ?? 'a user'}, Polyfin reads only that user’s watch data.` : `This key is ${owner === null ? 'a user’s' : `${owner}’s`}: it reads only that user’s watch data.`} To import another user’s, type the password of their account on the server: Polyfin signs in as them to read it. Without it, their account can still be created.`,
      ownerOnlyNotice: (owner: string | null, signedIn: boolean) =>
        `${signedIn ? `Signed in as ${owner ?? 'this user'}` : `This key belongs to ${owner ?? 'a user'}`}, who is not an administrator of this server: Polyfin imports only this account. To list the server’s other users, connect with an administrator’s account or an API key.`,
      serverPassword: (server: string) => `Password on ${server}`,
      serverPasswordHelp: (user: string) =>
        `Polyfin signs in as ${user} to read their watch data, then signs out. Leave it empty if the account has none.`,
      keepPassword: 'Keep this password in Polyfin',
      keepPasswordHelp:
        'The new account signs in to Polyfin with the same password, if it has at least 8 characters.',
      nothingToImport: 'Choose a user to create, or watch data to import.',
      start: 'Start import',
      starting: 'Starting…',
      started: (created: number, importing: boolean) =>
        created === 0
          ? 'The import has started.'
          : `${created === 1 ? '1 user created.' : `${created} users created.`}${importing ? ' The import has started.' : ''}`,
      currentTitle: 'Import in progress',
      lastTitle: 'Last import',
      startedLabel: 'Started',
      endedLabel: 'Ended',
      startedBy: (name: string, own: boolean) =>
        own ? `${name}’s own watch history, from My account` : `Started by ${name}`,
      stop: 'Stop import',
      stopping: 'Stopping…',
      states: {
        running: 'Running',
        done: 'Done',
        stopped: 'Stopped',
        failed: 'Failed',
      },
      problems: {
        jellyfin_unreachable: (server: string) =>
          `${server} could not be reached during the import. What was imported is kept.`,
        jellyfin_key_refused: (server: string) =>
          `${server} refused the API key during the import: it may have been revoked. What was imported is kept.`,
        not_jellyfin: (server: string) =>
          `The server stopped answering like ${server} during the import. What was imported is kept.`,
        internal: () =>
          'Polyfin ran into an error during the import: the server log tells more. What was imported is kept.',
        jellyfin_user_forbidden: () =>
          'The server does not let this key read this user’s data. Import it with an API key from the server’s dashboard, or with the user’s own key.',
      },
      /** The errors of connecting that name the server, in Emby's and Plex's words. */
      errors: {
        emby: {
          invalid_jellyfin_address:
            'Enter the address of the Emby server, such as http://192.168.1.10:8096.',
          jellyfin_key_refused:
            'Emby refused this API key. Create one in its settings, under API Keys, and paste it again.',
          jellyfin_sign_in_refused: 'Emby refused this name or password.',
          jellyfin_sign_in_forbidden:
            'Emby does not let this account sign in: it may be disabled, or outside its allowed hours.',
          jellyfin_password_refused:
            'Emby refused this password. Leave it empty if the account has none.',
          jellyfin_unreachable:
            'Nothing answered at this address. Check it, and that Emby is running.',
          not_jellyfin: 'A server answered at this address, but it is not Emby. Check the address.',
        },
        plex: {
          invalid_jellyfin_address:
            'Enter the address of Plex Media Server, such as http://192.168.1.10:32400.',
          jellyfin_key_refused: 'Plex refused this token. Copy the owner’s token again.',
          jellyfin_key_limited:
            'This token may not list the server’s accounts: it is not the server owner’s. Use the owner’s token.',
          jellyfin_unreachable:
            'Nothing answered at this address. Check it, and that Plex Media Server is running.',
          not_jellyfin:
            'A server answered at this address, but it is not Plex Media Server. Check the address.',
        },
      } as Record<'emby' | 'plex', Partial<Record<string, string>>>,
      userStates: {
        waiting: 'Waiting',
        reading: 'Reading',
        saving: 'Saving',
        done: 'Done',
        failed: 'Failed',
      },
      notImported: 'Not imported',
      userMapping: (jellyfinName: string, userName: string) => `${jellyfinName} → ${userName}`,
      read: (count: number) => (count === 1 ? '1 item read' : `${count} items read`),
      counts: (played: number, resumed: number, favorites: number) =>
        `${played} marked played, ${resumed === 1 ? '1 resume point' : `${resumed} resume points`}, ${favorites === 1 ? '1 favorite' : `${favorites} favorites`}`,
      upToDate: (count: number) => `${count} already in Polyfin`,
      ratings: (count: number) => (count === 1 ? '1 rated' : `${count} rated`),
      collections: (count: number) =>
        count === 1 ? '1 collection created' : `${count} collections created`,
      playlists: (count: number) =>
        count === 1 ? '1 playlist created' : `${count} playlists created`,
      /** Titles added to collections and playlists an earlier import brought. */
      listTitles: (count: number) =>
        count === 1
          ? '1 title added to lists brought before'
          : `${count} titles added to lists brought before`,
      /** A collection or playlist of the server with no title found, which was not created. */
      skipped: {
        collection: (name: string) => `Collection “${name}”: no title found, not created.`,
        playlist: (name: string) => `Playlist “${name}”: no title found, not created.`,
      },
      watchlist: (count: number) => `${count} added to the Watchlist playlist`,
      undated: (count: number) =>
        count === 1
          ? '1 resume point without a date, not added'
          : `${count} resume points without a date, not added`,
      /** Why a user's import added nothing; `server` is the kind of server's name. */
      nothingAdded: {
        up_to_date: () => 'Everything read was already in Polyfin: there was nothing to add.',
        nothing_played: (server: string) =>
          `${server} lists nothing played, in progress or favorite for this user.`,
        no_sections: () =>
          'This Plex server has no movie or show library: there was nothing to read.',
        plex_owner_nothing_watched: () =>
          'The owner has nothing played or in progress in this server’s movie and show libraries.',
        plex_nothing_watched: () =>
          'This account has nothing played, in progress or rated in this server’s movie and show libraries.',
        plex_no_history: () =>
          'Plex lists no play of this account on this server. Its playback history holds only the titles played to the end on this server: titles marked as watched without playing them, or synced from the Plex account, are not in it. To bring everything over, resume points included, sign in with Plex as the owner in this import, with the PIN of a Plex Home profile that has one, or the person signs in with Plex under My account › Import from another server.',
      },
      unmatchedHelp: 'These titles were not imported: the reason tells why.',
      kinds: {
        movie: 'Movie',
        episode: 'Episode',
        series: 'Series',
      },
      reasons: {
        no_identifier: 'No IMDb, TMDB or TVDB identifier',
        not_found: 'Not in Polyfin',
        not_in_library: 'No longer in Plex’s libraries',
        other_episode_order: 'Numbered in another of TheTVDB’s episode orders',
        episode_not_placed: 'Numbered otherwise: no episode surely matches',
      },
    },
    appImport: {
      summary: 'A user’s watch data from their account on an app built on addons.',
      open: 'Import from an app',
      title: 'Import from an app',
      description:
        'Bring a user’s watch data and library over from their account on an app built on addons, with their sign-in to it. Polyfin’s data is only added to. Users can also import their own, under My account.',
      user: 'Into the account of',
      userHelp: 'The Polyfin user whose watch data and addons the import adds to.',
    },
    letterboxdImport: {
      summary: 'A user’s movies from their Letterboxd export file.',
      open: 'Import from Letterboxd',
      title: 'Import from Letterboxd',
      description:
        'Bring a user’s movies over from their Letterboxd export file: what they watched, their watchlist and their ratings. Polyfin’s data is only added to. Users can also import their own, under My account.',
      user: 'Into the account of',
      userHelp: 'The Polyfin user whose watch data the import adds to.',
    },
  },
  invites: {
    title: 'Invite links',
    create: 'Create an invite link',
    empty: 'No invite link yet.',
    emptyHelp:
      'An invite link lets the people you send it to create their own account, with the settings you choose.',
    maxUses: 'Accounts it may create',
    maxUsesHelp: 'From 1 to 100. 1 by default.',
    expires: 'Expires',
    after: (days: number) => (days === 1 ? 'After 1 day' : `After ${days} days`),
    never: 'Never',
    accountsEnd: 'Accounts end',
    accountsEndHelp:
      'Each account the link creates ends exactly this many days after its creation, at the same time of day, as the link’s expiry counts.',
    accountsEndAfter: (days: number) =>
      days === 1 ? 'Accounts end after 1 day' : `Accounts end after ${days} days`,
    model: 'Settings of',
    modelHelp:
      'New accounts copy this user’s permissions, visible libraries, blocked genres, allowed hours, parental control, playback and access limits and quality group. They are never administrators.',
    newUser: 'A new user, as with Create a user',
    submit: 'Create link',
    creating: 'Creating…',
    createdTitle: 'Invite link created',
    createdNotice: 'Copy this link now: it is shown only this once.',
    copy: 'Copy link',
    copied: 'Link copied.',
    done: 'Done',
    uses: (uses: number, maxUses: number) =>
      maxUses === 1 ? `${uses} of 1 account created` : `${uses} of ${maxUses} accounts created`,
    settingsOf: (name: string) => `Settings of ${name}`,
    newUserSettings: 'New user settings',
    expiresLabel: 'Expires',
    expiredLabel: 'Expired',
    neverExpires: 'Never expires',
    createdBy: (name: string) => `Created by ${name}`,
    createdByDeleted: 'Created by a deleted user',
    states: {
      active: 'Active',
      used_up: 'Used up',
      expired: 'Expired',
      revoked: 'Revoked',
    },
    revoke: 'Revoke',
    revokeTitle: 'Revoke this invite link?',
    revokeConfirm: 'The link stops working at once. Accounts already created through it are kept.',
    revoking: 'Revoking…',
    revoked: 'The invite link is revoked.',
    openLinks: 'Open invite links',
    noneOpen: 'No invite link is open.',
    closedLinks: (count: number) => (count === 1 ? '1 closed link' : `${count} closed links`),
  },
  groups: {
    tabsLabel: 'Users and groups',
    title: 'Groups',
    description:
      'A group holds the limits of a user’s page. Its members follow it: a change to the group reaches every one of them at once.',
    listTitle: 'Groups',
    empty: 'No group yet.',
    emptyHelp:
      'Create a group to set the permissions, playback limits, parental control, libraries, genres and hours of several accounts at once.',
    create: 'Create a group',
    name: 'Name',
    nameTaken: 'This name is already used by another group.',
    nameRule: '1 to 64 characters, different from the other groups’ names.',
    copyFrom: 'Settings of',
    copyFromHelp:
      'The group starts with this user’s permissions, playback and access limits, quality group, parental control, visible libraries, blocked genres and allowed hours.',
    submit: 'Create group',
    creating: 'Creating…',
    created: (name: string) => `The group ${name} has been created.`,
    memberCount: (count: number) =>
      count === 0 ? 'No member' : count === 1 ? '1 member' : `${count} members`,
    notFound: 'Group not found',
    notFoundHelp: 'It may have been deleted.',
    backToGroups: 'Back to groups',
    sectionsLabel: 'Sections of the group',
    pageHelp: 'Saved changes reach the members who follow the group at once.',
    updated: 'The group has been updated.',
    accessHelp:
      'The permissions members take from the group. Their role, sign-in screen, Can sign in and end date stay on their own page.',
    delete: 'Delete group',
    deleteTitle: (name: string) => `Delete the group ${name}?`,
    deleteConfirm:
      'Its members keep the group’s values as their own settings, which their pages can then change.',
    deleting: 'Deleting…',
    deleted: (name: string) => `The group ${name} has been deleted.`,
    membersTitle: 'Members',
    membersHelp:
      'A member keeps their own values in the sections they choose, which their page can change; they follow the group in the others.',
    noMembers: 'No member yet.',
    noMembersHelp: 'Add members here, or choose the group in the Access section of a user’s page.',
    ownSettings: 'Own settings',
    followsHelp: 'Follows the group',
    ownSections: (sections: string) => `Own: ${sections}`,
    addMembers: 'Add members',
    addMembersTitle: (name: string) => `Add members to ${name}`,
    addMembersHelp:
      'The users chosen follow the group: they take its values in place of their own. Administrators cannot join a group.',
    noCandidates: 'No one to add.',
    noCandidatesHelp: 'Every user who is not an administrator is already in this group.',
    movesFrom: (name: string) => `Leaves the group ${name}`,
    add: 'Add',
    adding: 'Adding…',
    membersAdded: (count: number) =>
      count === 1 ? '1 member has been added.' : `${count} members have been added.`,
    group: 'Group',
    noGroup: 'No group',
    groupHelp:
      'A member follows the group: its values apply, and this page shows them read only, except in the sections kept as own. Leaving it keeps them as the user’s own.',
    administratorNoGroup: 'Administrators cannot join a group, as their permissions differ.',
    administratorLeaves: (name: string) =>
      `Making this user an administrator takes them out of the group ${name}.`,
    newAccountGroupHelp: 'The accounts created join this group and follow it.',
    newUserGroupHelp: 'The user joins this group and follows it.',
    valuesHelp:
      'Taken from the group, the values change with it. Own, they are set on this page, and later changes to the group pass them by.',
    valuesFromGroup: (name: string) => `From the group ${name}`,
    valuesOwn: 'Own for this user',
    valuesOf: (section: string) => `Values of ${section}`,
    followEverywhere: 'Follow the group everywhere',
    follows: (name: string, following: number, total: number) =>
      following === total
        ? `Follows the group ${name} in every section.`
        : following === 0
          ? `In the group ${name}, with their own values in every section.`
          : `Follows the group ${name} in ${following} of ${total} sections.`,
    moreActions: (name: string) => `More actions for the group ${name}`,
    openGroup: 'Open the group',
    joinTitle: 'Join the group?',
    joinConfirm: (user: string, group: string) =>
      `${user} joins ${group} and follows it: the group’s values replace theirs in Access, Playback and access, Parental control, Visible libraries, Blocked genres and Allowed hours.`,
    join: 'Join',
    followSectionTitle: (section: string) => `Follow the group for ${section}?`,
    followSectionConfirm: (user: string, group: string, section: string) =>
      `${user} takes the values of ${group} back in ${section}: their own settings there are replaced.`,
    followEverywhereTitle: 'Follow the group everywhere?',
    followEverywhereConfirm: (user: string, group: string) =>
      `${user} takes the values of ${group} back in every section: all their own settings are replaced.`,
    followAgain: 'Follow the group',
    groupBadge: (name: string) => `Group ${name}`,
    groupOwnBadge: (name: string) => `Group ${name}, own settings`,
    filter: 'Show the users of',
    allGroups: 'All groups',
    noneShown: 'No user here.',
    sourcesTitle: 'Sources',
    sourcesHelp:
      'The server’s sources every member gets, whether they follow the group or keep their own settings. Each change is saved at once in the source’s Used by. Members’ own sources are not listed.',
    noSources: 'No server source yet.',
    noSourcesHelp:
      'Add an addon, an IPTV source or a folder: it can then be given to the group here.',
    sourceEveryone: 'Used by everyone',
    changeWhoUses: 'Change who uses it on its page',
    sourceGiven: (name: string) => `The group gets ${name}.`,
    sourceTaken: (name: string) => `The group no longer gets ${name}.`,
    /** The help of rows on a group's page, which names its members rather than one user. */
    help: {
      remoteAccessHelp:
        'Lets the group’s members sign in, browse and play from anywhere. Turned off, they may only from the local network, as Known proxies under Settings › Security tells it. The links they share still play anywhere.',
      remoteAccessUnknownProxy:
        'Health sees a reverse proxy missing from Known proxies: everyone who comes through it counts as outside the local network, so the group’s members are refused through it, from the local network too.',
      videoTranscodingHelp:
        'Lets the server re-encode the video when a member’s app cannot play it as it is. Without it, the video plays as it is or simply repackaged, never re-encoded.',
      audioTranscodingHelp:
        'Lets the server re-encode the audio when a member’s app cannot play it as it is, the video copied when it can be. Without it, the audio plays as it is, never re-encoded.',
      canDownloadHelp: 'Lets the group’s members save titles in Jellyfin apps to watch offline.',
      canPlayTorrentsHelp:
        'Offers the group’s members the torrents addons list, while Settings › Torrents plays them. Off until given.',
      canAddAddonsHelp:
        'Lets the group’s members add Stremio addons of their own, and make smart lists, on their My sources page. Without it, their addons and smart lists are kept but not used.',
      canManageCollectionsHelp:
        'Lets the group’s members create collections of titles in Jellyfin apps, add titles to them or take titles out, and delete them. Every user sees the collections, each with only the titles they may see.',
      canManageSubtitlesHelp:
        'Lets the group’s members add subtitle files to titles from their Jellyfin apps, and search the addons’ subtitles there.',
      canShareHelp:
        'Lets the group’s members give a movie or an episode to someone without an account, through a link that expires, from My account or a title’s page in the web player, while Settings › Security › Allow share links is on. Turning it off revokes their links.',
      maxPlaybacksHelp:
        'How many devices of each member can play at the same time. They can still sign in on more devices.',
      maxBitrateHelp:
        'Above it, the video is converted down when the members can use conversion; otherwise a lighter version plays.',
      liveTvHelp: 'Shows the Live TV channels to the group’s members.',
      remoteControlHelp:
        'Lets the group’s members play, pause or send messages to the Jellyfin apps of other users. Everyone can control their own apps.',
      localFirstHelp:
        'Puts the versions of local folders and network shares before the others in the members’ version menus, whatever "Order versions by" says, so that Play starts them. Other users keep the server’s order.',
      boostVolumeHelp:
        'Makes videos louder in the members’ web player, in a browser and in the Jellyfin apps for Android and iOS: about 8 dB on quiet passages and 5 dB on loud ones, peaks held near full scale. The browser does the work, but for it to reach the streams of addons, the server sends the members’ web player those streams itself rather than sending the player to their source, which takes the server’s bandwidth. The apps’ own players are not reached, nor streams an iPhone or iPad plays as HLS.',
      convertSoundHelp:
        'The server converts the audio of the members’ videos and channels and evens it at -16 LUFS, the picture copied, so that every app plays it louder and evenly. The cost: nothing plays directly, each play takes a little of the server’s processor, and surround sound reaches a receiver converted rather than as the original track.',
      qualityGroupHelp:
        'The highest resolution the members are offered. Higher versions are left out while one fits; if none fits, they are converted down, or refused when the members cannot use conversion. Live TV is converted down too. Only versions that fit are downloaded as they are; with "Converted downloads" on under Settings › Conversion (transcoding), the apps that ask for it download the others converted down.',
      maxRatingHelp:
        'The ratings of the server’s Rating country, set under Settings › General. Titles rated above this limit in that country are hidden from the group’s members.',
      visibleLibrariesHelp:
        'The server’s libraries the members’ apps show. Libraries added later are shown. This only chooses the libraries shown: titles stay reachable through other libraries, search or links. To block titles, use parental control or blocked genres.',
      noServerLibrariesHelp:
        'Add a library in Content › Libraries, then choose here which ones the group’s members see.',
      blockedGenresHelp:
        'Titles of any of these genres are hidden from the group’s members everywhere, like titles above their parental control limit.',
      liveTvChannelsHelp:
        'The channels of the server’s Live TV sources the members see, chosen by group and by channel. Hidden channels are left out of the channel list, the guide, searches, Replay, recordings, timers and reminders, and do not play. The members’ own sources are not limited.',
      allowedHoursHelp:
        'When hours are set, the group’s members can only sign in and use the server during them, in the server’s time zone. Outside them, their apps are refused.',
      noAllowedHours: 'No hours set: the group’s members can use the server at any time.',
    },
  },
  resetDefaults: {
    button: 'Reset to defaults',
    title: (name: string) => `Reset the settings of ${name}?`,
    groupTitle: (name: string) => `Reset the settings of the group ${name}?`,
    userHelp: (name: string) =>
      `The permissions under Access, Playback and access with the Quality group, Parental control, Visible libraries, Blocked genres and Allowed hours go back to a new user’s settings, those Create a user gives; ${name}’s apps already signed in have them at once. Their name and password, Administrator, Show on the sign-in screen, Can sign in, Ends on, their group, their own addons, connections, tracking accounts and everything they watched stay.`,
    ownSettingsHelp: (group: string, sections: string) =>
      `Only the sections they keep as their own go back: ${sections}. They stay in the group ${group} and follow it in the others.`,
    groupHelp:
      'The permissions under Access, Playback and access with the Quality group, Parental control, Visible libraries, Blocked genres and Allowed hours go back to a new user’s settings. The group’s name and members stay.',
    followers: (count: number) =>
      count === 0
        ? 'No member follows the group: the change reaches no one.'
        : count === 1
          ? '1 member follows the group and takes these settings at once.'
          : `${count} members follow the group and take these settings at once.`,
    changesTitle: 'What changes',
    loading: 'Looking for what changes…',
    noChange: 'Nothing changes: these are already a new user’s settings.',
    confirm: 'Reset',
    resetting: 'Resetting…',
    done: (name: string) => `The settings of ${name} have been reset.`,
    groupDone: (name: string) => `The settings of the group ${name} have been reset.`,
  },
}

export default users
