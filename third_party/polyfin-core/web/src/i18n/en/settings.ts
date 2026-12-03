/** The bounds and default of a setting, as its help text shows them, numbers already written. */
export type RangeText = { min: string; max: string; default: string }

/** Settings: the server-wide settings and their sections. */
const settings = {
  settings: {
    tracking: {
      description:
        'Each user can connect their own Trakt, Simkl, MDBList, PublicMetaDB, AniList and MyAnimeList accounts on their My account page, and Polyfin tells those services what they watch; Last.fm and ListenBrainz hear of the songs they play. Trakt, Simkl, AniList, MyAnimeList and Last.fm first need an app of this server’s, set up here. MDBList, PublicMetaDB and ListenBrainz need nothing.',
      traktSetup:
        'Create an app on developer.trakt.tv, under My Apps: link your GitHub account, which Trakt asks of every developer, then create a Development app with any name and the redirect URI below. Under its Members, add the Trakt username of each user who will connect, up to 16 (you can always sign in yourself). Then copy its client ID here, and its client secret if Trakt shows one.',
      traktOlderApps:
        'Apps created before October 2026 keep working with their client secret and their redirect URI, urn:ietf:wg:oauth:2.0:oob; link your GitHub account to them by January 1, 2027, or Trakt stops letting users in. A free Trakt account connects one community app at a time: a user who already connected another one disconnects it on Trakt, under Settings › Connected apps, or uses Trakt VIP.',
      redirectUri: 'Redirect URI to enter in the app',
      traktClientId: 'Trakt client ID',
      traktClientIdHelp:
        'Leave empty to turn Trakt off. Users can connect once the client ID is saved.',
      traktClientSecret: 'Trakt client secret',
      traktClientSecretHelp: 'Optional: only apps made before October 2026 have one.',
      simklSetup:
        'Create an app on simkl.com, in Settings, Developer, Create new app, of the type “TV, devices & command line” (Simkl’s AUTH V2; it needs no redirect URI, and client IDs of older AUTH V1 apps are refused). Give it any name, then copy its client ID here.',
      simklClientId: 'Simkl client ID',
      simklClientIdHelp: 'Leave empty to turn Simkl off. No client secret is needed.',
      lastFmSetup:
        'Create an API account on last.fm, at last.fm/api/account/create. Give it any name and leave its callback URL empty: users allow Polyfin on Last.fm, and Polyfin asks Last.fm for their session itself. Then copy its API key and shared secret here.',
      lastFmApiKey: 'Last.fm API key',
      lastFmApiKeyHelp:
        'Leave empty to turn Last.fm off. Users can connect once both the API key and the shared secret are saved.',
      lastFmSecret: 'Last.fm shared secret',
      lastFmSecretHelp: 'Shown on your API account’s page on last.fm, under the API key.',
      aniListSetup:
        'Create an app on anilist.co, in Settings, Developer, Create New Client. Give it any name, and as its redirect URL the address below, where AniList shows users the code they paste in Polyfin. Then copy its client ID and client secret here.',
      aniListClientId: 'AniList client ID',
      aniListClientIdHelp:
        'Leave empty to turn AniList off. Users can connect once both the client ID and the client secret are saved.',
      aniListClientSecret: 'AniList client secret',
      aniListClientSecretHelp: 'Shown on the app’s page on anilist.co, under the client ID.',
      myAnimeListSetup:
        'Create an app on myanimelist.net, in Account Settings, API, Create ID, of the type “web”. Give it any name, and as its redirect URL the address below: MyAnimeList sends users’ browsers back there once they allow Polyfin. Only their browsers need to reach it. Then copy its client ID and client secret here.',
      myAnimeListRedirectHelp:
        'This server’s public address under Settings › Notifications, else the address you use now.',
      myAnimeListClientId: 'MyAnimeList client ID',
      myAnimeListClientIdHelp:
        'Leave empty to turn MyAnimeList off. Users can connect once both the client ID and the client secret are saved.',
      myAnimeListClientSecret: 'MyAnimeList client secret',
      myAnimeListClientSecretHelp:
        'Shown on the app’s page on myanimelist.net, under the client ID.',
    },
    title: 'Settings',
    description: 'Options that apply to the whole server.',
    serverName: 'Server name',
    serverNameHelp: (r: RangeText) => `${r.min} to ${r.max} characters, shown in Jellyfin apps.`,
    quickConnect: 'Allow Quick Connect',
    quickConnectHelp:
      'Lets TV and phone apps sign in with a code approved here: 6 digits from Jellyfin apps, 8 from Silo’s TV apps while Silo’s apps are allowed.',
    language: 'Language of generated names',
    languageHelp:
      'Polyfin names some things itself in Jellyfin apps: seasons (“Season 1”, “Specials”), episodes without a title, and the type added to libraries that share a name (“Popular (Movies)”).',
    ratingCountry: 'Rating country',
    ratingCountryHelp:
      'Polyfin shows and judges each title’s rating for this country: apps show its rating there, such as VM14 in Italy, and users’ age limits are picked among its ratings. Changing it can loosen or tighten limits, since a title may be rated for younger or older viewers there. Titles are read again over time, so their ratings change gradually.',
    legacyAuthorization: 'Allow legacy authorization',
    legacyAuthorizationHelp:
      'Accepts the old X-Emby-* headers, the api_key parameter and the Emby scheme for apps that still need them. Off by default, like Jellyfin 12.4.',
    siloApps: 'Allow Silo’s apps',
    siloAppsHelp:
      'Lets Silo’s apps for iPhone, iPad, Apple TV, Mac and Android sign in and play, under Silo’s API at /api/v2, as Jellyfin apps do, within each user’s limits. Off, that API answers nothing.',
    moonfin: 'Serve Moonfin’s companion',
    moonfinHelp:
      'Moonfin’s apps then find Polyfin’s own companion: each user’s settings synced across their devices, MDBList ratings and TMDB extras. Other apps see no change. Each user can be set apart on their page under Users.',
    /** Moonfin's defaults, under Serve Moonfin's companion in Settings › Moonfin. */
    moonfinDefaults: {
      title: 'Moonfin’s defaults',
      help: 'The settings Moonfin’s apps take for what a user never set. Global applies to every device; TV, Desktop and Mobile win over it on that kind of device.',
      profiles: 'Profiles',
      count: (count: number) =>
        count === 0 ? 'No setting set' : count === 1 ? '1 setting set' : `${count} settings set`,
      take: 'Take from an account',
      takeTitle: (profile: string) => `Take the ${profile} defaults from an account`,
      takeHelp: (profile: string) =>
        `The settings an account synced, in the profile you pick, replace the ${profile} defaults, unsaved changes included. The account’s own API keys and hidden items are left out.`,
      account: 'Account',
      from: 'Its profile',
      copy: 'Copy',
      copied: (profile: string) => `${profile} defaults taken from the account.`,
      noAccounts: 'No account has synced settings yet. Set Moonfin up on an account first.',
      editor: (profile: string) => `${profile} defaults in JSON`,
      editorHelp:
        'A JSON object of Moonfin’s settings, by their names in the app. A setting left out stays the user’s choice. A user’s own API keys and hidden items are never kept here.',
      notObject: 'Write a JSON object, between { and }.',
      apply: 'Apply to users',
      applyHelp:
        'Writes the saved defaults into the settings of every user who synced, each profile into the same profile.',
      saveFirst: 'Save or discard the changes first: users get the saved defaults.',
      applyTitle: 'Apply the defaults to users?',
      applyIntro:
        'The saved defaults go into the settings of every user who synced, each profile into the same one.',
      applyMode: 'How',
      merge: 'Merge',
      reset: 'Replace',
      mergeHelp:
        'Each setting the defaults set takes their value; users keep their other settings.',
      resetHelp:
        'Each user’s settings become the defaults; only their own API keys and hidden items stay. This cannot be undone.',
      applyConfirm: 'Apply',
      applied: (count: number) =>
        count === 0
          ? 'No user had synced settings.'
          : count === 1
            ? '1 user updated.'
            : `${count} users updated.`,
    },
    /** Messages to Moonfin's apps, under Serve Moonfin's companion in Settings › Moonfin. */
    moonfinMessages: {
      title: 'Messages to Moonfin’s apps',
      help: 'Notes for the users of Moonfin’s apps, shown in their messages window in this order. Each user gets only the messages meant for them, between their dates, even when their app was closed as you wrote them.',
      loading: 'Loading the messages…',
      empty: 'No message',
      emptyHint: 'Write a message to tell users of a change, a maintenance or news.',
      add: 'Write a message',
      addTitle: 'Write a message',
      editTitle: (name: string) => `Edit ${name}`,
      untitled: 'Message without a title',
      edit: 'Edit',
      delete: 'Delete',
      deleteTitle: (name: string) => `Delete ${name}?`,
      deleteBody: 'The message leaves the apps of the users it was meant for at once.',
      deleted: (name: string) => `${name} deleted.`,
      saved: (name: string) => `${name} saved. Open apps show it at once.`,
      create: 'Send',
      creating: 'Sending…',
      titleLabel: 'Title',
      body: 'Message',
      bodyHelp: (length: number, max: number) =>
        `Markdown: **bold**, *italic*, lists, [links](https://…). ${length} of ${max} characters.`,
      noText: 'Write a title or a message.',
      preview: 'Preview',
      previewEmpty: 'The message shows here as you write it.',
      color: 'Color',
      colors: { white: 'White', blue: 'Blue', green: 'Green', yellow: 'Yellow', red: 'Red' },
      delivery: 'How it arrives',
      deliveries: { inbox: 'Badge on the menu', popup: 'Opens on its own' },
      deliveryHelp: {
        inbox: 'The messages button shows it unread until the user opens it.',
        popup: 'The messages window opens by itself, once, as soon as the app gets it.',
      },
      audience: 'Shown to',
      audiences: { all: 'Everyone', users: 'Chosen users', admins: 'Administrators' },
      noUser: 'Choose at least one user.',
      users: 'Users',
      findUser: 'Find a user',
      chosenCount: (count: number) =>
        count === 0 ? 'No user chosen' : count === 1 ? '1 user chosen' : `${count} users chosen`,
      noUserFound: 'No user has this name.',
      administrator: 'Administrator',
      dates: 'When',
      start: 'From',
      end: 'Until',
      datesHelp: 'In your time zone. Empty: from now on, and with no end.',
      dateOrder: 'The end must come after the start.',
      link: 'Link button',
      linkHelp: 'Optional: a button under the message that opens a web address.',
      linkLabel: 'Button label',
      linkUrl: 'Address',
      linkInvalid: 'Write an address starting with http:// or https://.',
      linkHalf: 'Give the button both a label and an address, or neither.',
      shownToAll: 'Shown to everyone',
      shownToAdmins: 'Shown to administrators',
      shownToUsers: (names: string[]) =>
        names.length <= 3
          ? `Shown to ${names.join(', ')}`
          : `Shown to ${names.slice(0, 2).join(', ')} and ${names.length - 2} others`,
      someone: 'an unknown user',
      from: (date: string) => `from ${date}`,
      until: (date: string) => `until ${date}`,
      popupBadge: 'Opens on its own',
      states: { scheduled: 'Scheduled', ended: 'Ended' },
    },
    updateCheck: 'Check for new versions',
    updateCheckHelp:
      'Once a day, and shortly after startup, Polyfin asks GitHub for its latest release, sending only its version. A newer one shows on Home and under System › Health, and is sent to the New version notifications. Off, Polyfin never contacts GitHub.',
    includePrereleases: 'Include pre-releases',
    includePrereleasesHelp:
      'The check for new versions, and Polyfin Desktop’s updates, consider pre-releases too, such as 1.4.0-rc.1: a newer one shows on Home and under System › Health, and Polyfin Desktop offers to install it. Pre-releases are for trying what comes next, and may have bugs. Off, only releases count.',
    restartConfirmed: 'Polyfin is started again when it stops',
    restartConfirmedHelp:
      'Turn on once Polyfin’s container has a restart policy that starts it again, such as unless-stopped, always or on-failure, or once its service manager does. Polyfin cannot see its container’s restart policy without the Docker socket, which it is never given: while this is off, Restart on Home warns that Polyfin may not come back.',
    updateToolUrl: 'Update tool address',
    updateToolUrlHelp:
      'The update API of a tool you run beside Polyfin to update its container, such as http://updater:8080/v1/update. Update now, on Home, sends it a POST request without a body. Empty hides Update now.',
    updateToolToken: 'Update tool token',
    updateToolTokenHelp:
      'Sent as an Authorization: Bearer header with each request, when the tool asks for one. Encrypted when the server has a POLYFIN_SECRET_KEY, as the other secrets, and stored as is otherwise.',
    localDiscovery: 'Answer local network discovery',
    localDiscoveryHelp:
      'Jellyfin and Emby apps that look for servers on the local network find Polyfin and list it, so its address does not have to be typed. They ask on UDP port 7359, and Polyfin answers only addresses of the local network. Applies at once, without a restart. In Docker, this needs host networking or the published port 7359/udp: see the installation docs.',
    localAddress: 'Address on the local network',
    localAddressHelp:
      'The address apps on the local network reach Polyfin at, such as http://192.168.1.10:8096. Discovery answers give it, and Jellyfin apps read it as the server’s local address. Empty, the answers give the address of the network interface that reaches the app, which is right unless Polyfin runs in a Docker bridge network: there, enter the host’s address and Polyfin’s port.',
    torrents: {
      description:
        'Some addons list torrents rather than links. Polyfin can play them: it joins a torrent’s swarm only while a playback reads it, and keeps all of its traffic to one route, a network interface such as a VPN’s, a SOCKS5 proxy, or a WireGuard tunnel Polyfin runs itself. Nothing is ever sent another way. The pieces are kept within Disk space for files being read, under Settings › Playback.',
      play: 'Play torrent streams',
      playHelp:
        'Off by default. Playing a torrent downloads it from other peers, and shares what was downloaded while the upload limit allows: you answer for what this server downloads and shares. Users also need Can play torrent streams, on their page under Users. Needs a route.',
      route: 'Route',
      routeHelp:
        'Every torrent socket, for peers, trackers and the DHT, goes this way alone. When it is down, torrent versions stay listed but do not start: a play passes over them, and a torrent already playing goes on through a short outage. System › Health says why.',
      routeHelpNoInterface:
        'Every torrent socket, for peers, trackers and the DHT, goes this way alone. This system binds no socket to a network interface, which only Linux does, as on Polyfin Desktop for Windows and macOS: a SOCKS5 proxy or a WireGuard tunnel carries the torrents. When it is down, torrent versions stay listed but do not start: a play passes over them, and a torrent already playing goes on through a short outage. System › Health says why.',
      routes: {
        interface: 'Network interface',
        proxy: 'SOCKS5 proxy',
        wireguard: 'WireGuard tunnel',
      },
      interface: 'Network interface for torrents',
      interfaceHelp:
        'Its name, such as wg0. Every torrent socket is bound to it, and tracker names are looked up over it. Linux only. In Docker, the container must see the interface: see the torrents docs.',
      proxy: 'SOCKS5 proxy for torrents',
      proxyHelp:
        'Its address and port, such as 10.0.0.2:1080. Peers and HTTP trackers go through its CONNECT. UDP trackers, the DHT and uTP need its UDP ASSOCIATE, and stay off without it. Through a proxy, no peer can connect in.',
      proxyUser: 'Proxy user',
      proxyUserHelp: 'Empty when the proxy asks for none.',
      proxyPassword: 'Proxy password',
      proxyPasswordHelp: 'Stored encrypted when POLYFIN_SECRET_KEY is set.',
      wireGuard: 'WireGuard configuration',
      wireGuardHelp:
        'Paste the .conf your VPN provider gives for WireGuard. Polyfin runs the tunnel itself, for torrents alone, with nothing to set up on this system. Tracker names are looked up through the tunnel by its DNS servers, never another way. No peer can connect in. Stored encrypted when POLYFIN_SECRET_KEY is set, and never shown again.',
      wireGuardSaved: (endpoint: string, addresses: string) =>
        `A configuration is saved: server ${endpoint}, addresses ${addresses}.`,
      wireGuardDns: (servers: string) =>
        `Tracker names are looked up by ${servers}, through the tunnel.`,
      wireGuardNoDns:
        'It names no DNS server: trackers named by a host name are not reached, those named by an address are.',
      wireGuardReplace: 'Paste another configuration to replace the saved one.',
      downloadLimit: 'Download limit (Mbps)',
      downloadLimitHelp: (r: RangeText) =>
        `0 means no limit. From 0 to ${r.max}; ${r.default} by default.`,
      uploadLimit: 'Upload limit (Mbps)',
      uploadLimitHelp: (r: RangeText) =>
        `At 0, nothing is shared back, and peers favour those that share, so a start may be slower. Sharing stops when the playback ends. From 0 to ${r.max}; ${r.default} by default.`,
      atOnce: 'Torrents at once',
      atOnceHelp: (r: RangeText) =>
        `How many torrents may run at once, for every user together. At the limit, a title plays another of its versions that is not a torrent, or is said to be unplayable for now; a place frees as a torrent stops, 30 seconds after its playback, or at once when the same device or user plays another title. 0 means no limit. From 0 to ${r.max}; ${r.default} by default.`,
      trackers: 'Trackers added to every torrent',
      trackersHelp: (r: RangeText) =>
        `Announce URLs, one a line, such as udp://tracker.example:1337/announce. Polyfin asks them for the peers of every torrent, besides the trackers its addon names: a torrent the addon lists without any is then not left to the DHT alone. HTTP, HTTPS and UDP; ${r.max} at most. A private torrent asks its own trackers only. Empty by default: Polyfin comes with no list.`,
    },
    dlna: {
      title: 'DLNA',
      description:
        'TVs, receivers, consoles and players of the local network that have no Jellyfin app can browse and play the libraries over DLNA. A device cannot sign in: each shows the libraries of the user chosen for it, under that user’s limits.',
      share: 'Share libraries over DLNA',
      shareHelp:
        'Announces Polyfin to the devices of the local network on UDP port 1900, and answers them only. Applies at once, without a restart. In Docker, this needs host networking or a network that gives the container its own address: see the DLNA docs.',
      name: 'Name on the network',
      nameHelp: 'The name devices list Polyfin under. Empty, the server’s name.',
      newDevicesUser: 'Show new devices the libraries of',
      newDevicesUserHelp:
        'The user whose libraries a device seen for the first time shows. With No one, a new device sees an empty server until you choose a user for it below.',
      noOne: 'No one',
      markPlayed: 'Mark played what DLNA devices play',
      markPlayedHelp:
        'Devices report no position: a title counts as played once the device read past Marked played after (%) of it. Devices read ahead, so a title can be marked early.',
      devices: 'Devices',
      devicesEmpty: 'No device has asked for anything yet.',
      device: 'Device',
      address: 'Address',
      model: 'Model',
      lastSeen: 'Last seen',
      showsLibrariesOf: 'Shows the libraries of',
      blocked: 'Blocked',
      profile: 'Profile',
      automaticProfile: (name: string) => `Automatic (${name})`,
      forget: 'Forget',
      profiles: 'Profiles',
      profilesHelp:
        'Profiles use the XML format of Jellyfin’s DLNA plugin. A device gets the first that matches what it sends, added profiles first, else the generic one.',
      builtin: 'Built-in',
      addProfile: 'Add a profile',
      replaceProfile: 'Replace',
      removeProfile: 'Remove',
      profileXml: 'Profile XML',
      devicesHelp:
        'The devices of the local network that asked Polyfin for anything, the latest seen first, each known by its address. Changes apply at once.',
      devicesLabel: 'DLNA devices',
      automatic: 'Automatic',
      deviceSaved: (name: string) => `${name} saved.`,
      forgetTitle: (name: string) => `Forget ${name}?`,
      forgetBody:
        'Polyfin forgets the user, the block and the profile chosen for it. If it asks again, it is a new device, and shows the libraries of the user chosen for new devices.',
      forgotten: (name: string) => `${name} forgotten.`,
      profilesLabel: 'DLNA profiles',
      added: 'Added',
      viewXml: 'View XML',
      profileXmlHelp:
        'Paste the XML of a profile made for Jellyfin’s DLNA plugin, or open its file.',
      openFile: 'Open a file',
      add: 'Add',
      adding: 'Adding…',
      replacing: 'Replacing…',
      profileAdded: (name: string) => `Profile ${name} added.`,
      profileReplaced: (name: string) => `Profile ${name} replaced.`,
      removeTitle: (name: string) => `Remove the profile ${name}?`,
      removeBody: 'The devices it is forced on get their profile chosen again from what they send.',
      profileRemoved: (name: string) => `Profile ${name} removed.`,
    },
    metrics: 'Expose metrics',
    metricsHelp:
      'Serves Polyfin’s metrics to Prometheus at /metrics: playbacks, conversions, addon requests, imports, notifications, HTTP requests, scans, the database, disk space and the process. They name no user, title, address or device. Prometheus sends the metrics token with each request; without it, /metrics answers 401, and while this is off, 404.',
    metricsToken: 'Metrics token',
    metricsTokenHelp:
      'Made by Polyfin when metrics are first turned on. Prometheus sends it as a bearer token: see the administration docs for a scrape configuration.',
    metricsTokenPending: 'Polyfin makes the metrics token when you save.',
    newMetricsToken: 'Make a new token',
    newMetricsTokenTitle: 'Make a new metrics token?',
    newMetricsTokenConfirm:
      'The current token stops working at once: Prometheus needs the new one to read the metrics.',
    newMetricsTokenMade: 'New metrics token made',
    signingSecret: 'Signing secret',
    signingSecretHelp:
      'Polyfin signs the addresses it gives apps to play and to show images, with a secret kept in its database. With POLYFIN_SECRET_KEY set, a copy of the database alone signs nothing; without it, the secret is as readable as the rest of the database. Make a new one if a copy of the database or a backup may be in other hands: Polyfin restarts, and every address signed before stops working.',
    newSigningSecret: 'Make a new signing secret',
    legacyWarningTitle: 'Security warning',
    legacyWarning:
      'Legacy methods can send credentials in URLs, which end up in logs, browser history and proxies. Only turn this on if an app you use cannot sign in otherwise.',
    prepareAhead: 'Prepare playback in advance',
    prepareAheadHelp:
      'Polyfin reads the file as soon as a title’s page opens, and gets the next episode ready near the end of the current one, so playback starts right away. It also lists in advance the versions of the titles in Continue Watching and Next Up, and of the first titles of the other home rows, so their pages show them at once. This sends a few more requests to your sources, also for titles that are opened but not played, and a few dozen an hour at most to each addon for the other rows.',
    transcoding: 'Conversion (transcoding)',
    transcodingHelp:
      'Re-encodes video and audio for apps that cannot play a file as it is. When off, apps play files as they are or simply repackaged without re-encoding, and a title an app cannot play that way will not start on that app. This includes recordings converted to HEVC, on apps that do not play HEVC.',
    analysisTimeout: 'Maximum time to analyze a version',
    analysisTimeoutHelp: (r: RangeText) =>
      `Before a first play, Polyfin analyzes the file or the channel to know how to play it. If the source does not answer within this many seconds, Polyfin gives up on that version and moves on to the next one. A lower number moves on sooner, but may give up on slow sources that would have worked. A channel is analyzed for 8 seconds at most. From ${r.min} to ${r.max} seconds; ${r.default} by default.`,
    versionAttempts: 'Versions tried when one does not work',
    versionAttemptsHelp: (r: RangeText) =>
      `When an app plays a title without choosing a version, Polyfin tries the versions in order until one works, but analyzes no more than this many. Versions already analyzed are tried too, as they cost nothing. A higher number finds a working version more often, but a title that does not play takes longer to say so. From ${r.min} to ${r.max}; ${r.default} by default.`,
    preferDirectPlay: 'Prefer versions the app plays without conversion',
    preferDirectPlayHelp:
      'When an app plays a title without choosing a version, Polyfin picks the version cheapest for the app to play: as it is, then simply repackaged, then with only its audio converted, then with its video converted, a file within the app’s bitrate limit before one above it. Versions that cost the same keep their order, and a cheaper version is taken only when it plays the user’s languages as well. Once an app has played since the server started, its version menus also list the versions in that order, so that Play starts the version the menu shows. Users given “Play local files first” keep their local files first. Versions not analyzed yet count as needing a conversion until a play, or “Prepare playback in advance”, analyzes them.',
    sendAppsToSource: 'Send apps to the source',
    sendAppsToSourceHelp:
      'When an app plays a version as it is and can reach its source, Polyfin can send the app to the source’s address instead of passing the stream through the server. Owners only: administrators are sent to the server’s addons, and users to their own addons; IPTV sources always pass through the server, and so do the server’s addons for users who are not administrators. Everyone: every user is sent to every source, IPTV included, which saves the server’s bandwidth, but users who play from a source then see its address, with any key, account name or password in it. No one: every play passes through the server, administrators’ included, so that a provider account that may only be used from one address sees only the server’s. Each play that passes through the server uses its bandwidth, in and out. Owners only by default.',
    sendToSourceChoices: { owners: 'Owners only', everyone: 'Everyone', none: 'No one' },
    versionNames: 'Version names',
    versionNamesHelp:
      'Short names are written by Polyfin from what it knows of each version, the same in every app, such as “4K · DV · HEVC · Atmos 7.1 · IMAX · FR EN · 58 GB · Addon”: resolution, HDR, video codec, audio, edition, audio languages, size, “Cached” when the addon says its provider holds the file ready, and addon. Two versions never share a name.',
    versionNameChoices: { addon: 'As the addon writes them', short: 'Short' },
    nameHowVersionsPlay: 'Say in version names how they play',
    nameHowVersionsPlayHelp:
      'Version names end with how the app plays each: “(direct play)”, “(direct stream)” when copied without conversion, “(converted: reason)” with the app’s request, HDR, the quality limit, subtitles, video or audio as the reason, or “(cannot play here)”. Polyfin decides it for the device profile the app sent at its last playback on that device, or before that in its session’s capabilities, and keeps it across restarts until the device signs out: names say nothing until the app has played once on that device, unless its capabilities carried a profile. Versions analyzed or described get an exact ending: the one a play reads first when a title opens, with “Prepare playback in advance” on, the next ones only when it fails, and up to three at a playback. The others get an estimate from their labels, such as “(likely converted: audio)”, when the labels name the video and audio codecs; it may be wrong. For exact endings before a play, turn on “Describe versions from RemuxDB”, which sends titles’ IMDb identifiers to a third party. Names are in the language of generated names. Nothing is read for them.',
    hiddenVersionsGroup: 'Hidden versions',
    versionOrder: {
      label: 'Order versions by',
      help: 'Each criterion groups the versions of a movie or an episode, and the next one sorts them within each group; versions that tie keep the addons’ order. The first version is the one Play starts, and the versions tried when it does not work come next. Polyfin goes by what it knows of a version without reading the file: its analysis once played, else RemuxDB’s description, else the words of its labels. A version a criterion knows nothing of comes after the others. The preferred audio language is each user’s own, set in their app, else Default audio language: versions known in that language come first, then those labeled MULTI or DUAL, then those of unknown language. Under My account, a user may also prefer an audio region, such as French for Quebec: among the versions in its language, those of that region come first, then those of no known region. “Cached by the provider first” and “Most seeders first” go by what the addon tells of each version: whether its provider holds the file ready, and the seeders it gives or writes in the labels. With no criterion, the versions an addon says are not cached come after the others. While a title’s page is open, the versions it shows keep their places.',
      none: 'None: versions keep the addons’ order, those an addon says are not cached last.',
      add: 'Add a criterion',
      remove: (name: string) => `Remove ${name}`,
      criterion: (position: number) => `Criterion ${position}`,
      sourceTiesOnly: (position: number) =>
        `“Source, in the order below” is Criterion ${position}: it only orders the versions the criteria above it tie on, so the versions of a folder at the top of Order of sources can still come after others. Move it up to Criterion 1 to put a source’s versions first.`,
      criteria: {
        language: 'Preferred audio language',
        'resolution-high': 'Resolution, highest first',
        'resolution-low': 'Resolution, lowest first',
        'size-large': 'File size, largest first',
        'size-small': 'File size, smallest first',
        codec: 'Video codec, in the order below',
        'hdr-first': 'HDR and Dolby Vision first',
        'hdr-last': 'HDR and Dolby Vision last',
        source: 'Source, in the order below',
        'size-per-minute': 'Size per minute of runtime, as set below',
        tier: 'Source: disc copy, Blu-ray, web, DVD, then TV',
        audio: 'Audio: lossless and Atmos first, then most channels',
        edition: 'Edition, in the order below',
        labels: 'Score of the label rules, highest first',
        cached: 'Cached by the provider first',
        seeders: 'Most seeders first',
      },
    },
    versionCodecOrder: {
      label: 'Order of video codecs',
      help: 'The order the Video codec criterion puts versions in.',
    },
    versionSourceOrder: {
      label: 'Order of sources',
      help: 'The order the Source criterion puts versions in: the server’s addons and folders that give versions of movies and episodes. A source added later comes last until you move it, and users’ own addons come after the server’s sources. This changes nothing but the order of versions: descriptions, subtitles and search results follow the order of Content › Sources.',
      none: 'No source of the server gives versions of movies or episodes yet.',
      dragHandle: (name: string) => `Drag ${name}`,
    },
    versionEditionOrder: {
      label: 'Order of editions',
      help: 'The order the Edition criterion puts versions in, as their labels name the edition. A version whose labels name none counts as the theatrical cut.',
    },
    versionEditions: {
      theatrical: 'Theatrical cut',
      extended: 'Extended cut',
      directors: 'Director’s cut',
      imax: 'IMAX',
    },
    versionMbPerMinute: 'Size per minute to aim at (MB)',
    versionMbPerMinuteHelp: (r: RangeText) =>
      `The Size per minute criterion puts first the versions closest to this many megabytes a minute of runtime, such as 50 for a good 1080p encode; 0 puts the largest first. The runtime is a version’s own once it is analyzed, else the title’s. Up to ${r.max}; ${r.default} by default.`,
    versionCodecs: {
      av1: 'AV1',
      hevc: 'HEVC (H.265)',
      vp9: 'VP9',
      h264: 'H.264 (AVC)',
      vc1: 'VC-1',
      mpeg4: 'MPEG-4 Part 2 (Xvid, DivX)',
      mpeg2video: 'MPEG-2',
    },
    hideVersionsLarger: 'Hide versions larger than (GB)',
    hideVersionsLargerHelp: (r: RangeText) =>
      `Versions known to be larger are listed nowhere: not on title pages, in playback or in downloads. When the rules below and this one would hide every version of a title, none is hidden. 0 hides none by size. Up to ${r.max} GB; ${r.default} by default.`,
    hiddenVersionCodecs: 'Hide these video codecs',
    hiddenVersionCodecsHelp: 'Versions known to be in these codecs are listed nowhere.',
    hiddenVersionWords: 'Hide versions whose labels contain',
    hiddenVersionWordsHelp: (r: RangeText) =>
      `One word or phrase a line, matched in any letter case in a version’s name, description and file name: for addons that say in their labels that a file is not ready to play yet. Up to ${r.max} lines; none by default.`,
    hiddenReleases: 'Hide low-quality releases',
    hiddenReleasesHelp:
      'Versions whose name or file name tags them as one of these kinds are listed nowhere. A tag counts as a whole word after the title’s own words, in any letter case: a movie named Cam is no camera copy, and a .ts file no telesync. None by default.',
    releaseKinds: {
      cam: 'Camera copies (CAM, HDCAM)',
      telesync: 'Telesyncs (TS, HDTS, TELESYNC)',
      telecine: 'Telecines (TC, TELECINE)',
      screener: 'Screeners (SCR, DVDSCR)',
      early: 'Early copies (R5, WORKPRINT)',
    },
    versionLabelRules: {
      label: 'Label rules',
      help: (max: string) =>
        `Each rule reads a version’s name, description and file name in any letter case: a word found anywhere in them, or a regular expression. A rule either hides the versions it matches, after the hiding rules above and never every version of a title, or adds its score, from −100 to 100, to theirs. The criterion Score of the label rules puts the highest first; without it, the score sorts versions after the other criteria. Up to ${max} rules; none by default.`,
      none: 'No rules: labels score nothing.',
      add: 'Add a rule',
      remove: (position: number) => `Remove rule ${position}`,
      text: (position: number) => `Word or expression of rule ${position}`,
      action: (position: number) => `What rule ${position} does`,
      points: (position: number) => `Score of rule ${position}`,
      regex: 'Regular expression',
      score: 'Add a score',
      hide: 'Hide',
      wordPlaceholder: 'Word',
      regexPlaceholder: 'Regular expression',
    },
    syncAddonSubtitles: 'Sync addon subtitles',
    syncAddonSubtitlesHelp:
      'Times the addons’ subtitles to the version played, when they run early, late, or faster or slower than it. At a version’s first play, Polyfin finds in the background when it has speech: from a text subtitle inside the file, else from three stretches of its audio, reading at most 300 MB of an addon’s file. Torrent versions are left out, as that would download them from their swarm. From then on, a subtitle that fits clearly better shifted or sped up comes synced, its name ending with “(synced)”.',
    remuxDb: 'Describe versions from RemuxDB',
    remuxDbHelp:
      'Shows the audio, subtitle and video tracks of a version before it is first played, as RemuxDB found them in the same file. When a title’s details open, Polyfin asks RemuxDB, a community database, by the title’s IMDb identifier, and finds the versions by their file names. Playback still analyzes each version.',
    remuxDbUrl: 'RemuxDB address',
    remuxDbUrlHelp: 'The RemuxDB server Polyfin asks.',
    playbackHistoryGroup: 'Playback history',
    playbackHistory: 'Keep a playback history',
    playbackHistoryHelp:
      'Keeps each video played, with who played it, on which app and how, for System › Statistics and each user’s statistics under My account. Turned off, nothing more is kept; what is kept stays until it is too old.',
    playbackHistoryDays: 'Days to keep playback history',
    playbackHistoryDaysHelp: (r: RangeText) =>
      `Older playbacks are deleted. This is checked every day. From ${r.min} to ${r.max}, ${r.default} by default.`,
    defaultLanguagesGroup: 'Default languages',
    defaultAudioLanguage: 'Default audio language',
    defaultAudioLanguageHelp:
      'For the users who chose no audio language in their app, Polyfin plays the audio track in this language when a version has one, and puts the versions known in this language first when versions are ordered by language. A user’s own choice always wins, and their app keeps showing it as they left it. This language comes before the track the file flags as default, even for users whose app plays the default track whatever its language, a setting on until they turn it off; a file without it plays its flagged track. None by default.',
    defaultSubtitleLanguage: 'Default subtitle language',
    defaultSubtitleLanguageHelp:
      'For the users who chose no subtitle language in their app, Polyfin shows subtitles in this language as each user’s subtitle mode says. A user’s own choice always wins, and their app keeps showing it as they left it. None by default.',
    noDefaultLanguage: 'None',
    publicAddress: 'Public address',
    publicAddressHelp:
      'The address people open Polyfin at, such as https://media.example.org. Links in notifications start with it; empty, messages carry no link. When it starts with https://, Redirect HTTP to HTTPS, under Settings › Security, goes to its port, 443 when it names none.',
    email: 'Email',
    emailHelp:
      'Email targets go through this SMTP server. They can be added once a server and a sender address are saved.',
    smtpHost: 'SMTP server',
    smtpHostHelp: 'Its host name, such as smtp.example.org. Empty, email targets cannot be added.',
    smtpPort: 'SMTP port',
    smtpPortHelp: 'Usually 587 with STARTTLS, and 465 with TLS from the start.',
    smtpSecurity: 'SMTP encryption',
    smtpSecurityHelp:
      'How the connection is encrypted. With STARTTLS, nothing is sent if the server does not offer it. Without encryption, the password is only sent to this machine.',
    smtpSecurities: { starttls: 'STARTTLS', tls: 'TLS from the start', none: 'None' },
    smtpUser: 'SMTP user',
    smtpUserHelp: 'Empty to send without signing in.',
    smtpPassword: 'SMTP password',
    smtpPasswordHelp:
      'It is never shown again. It is encrypted when the server has a POLYFIN_SECRET_KEY, and stored as is otherwise.',
    smtpFrom: 'Sender address',
    smtpFromHelp: 'The address messages come from, such as polyfin@example.org.',
    smtpFromName: 'Sender name',
    smtpFromNameHelp: 'Shown with the address. Empty, the server name is.',
    weeklySummary: 'Weekly summary',
    weeklySummaryHelp:
      'Targets that chose "Weekly summary" in their Events receive it once a week: the server’s and administrators’ targets the server’s week, the others their own week. Nothing is sent for a week with nothing to tell. System › Schedule sends it now.',
    weeklySummaryDay: 'Send the weekly summary on',
    weeklySummaryDayHelp: (day: string) => `${day} by default.`,
    weeklySummaryHour: 'Send the weekly summary at',
    weeklySummaryHourHelp: (hour: string) =>
      `In the server’s time zone. The month and year in review are sent at this hour too, on the 1st. ${hour} by default.`,
    maxConversions: 'Video conversions at once',
    maxConversionsHelp: (r: RangeText) =>
      `Converting video is the heaviest work the server does. Once this many playbacks have their video converted (subtitles burned into the picture included), a new playback gets a version that needs no conversion, or does not start. Playbacks already running are never cut. Live TV keeps its own limits too: 4 channels per user and 16 for the server. 0 means no limit. From ${r.min} to ${r.max}; ${r.default} by default.`,
    maxConversionHeight: 'Maximum quality of converted video',
    maxConversionHeightHelp:
      'Converted video is scaled down to this height at most, keeping its shape, so that it plays well over a slower connection. Files played as they are or simply repackaged keep their quality. A graphics card converts up to 4K; the processor stops at 1080p, and when it converts HDR to SDR, at "Maximum quality of HDR converted by the processor", under Conversion (transcoding) › HDR.',
    conversionHeightOriginal: 'Original',
    conversionHeight: (height: number) => `${height}p`,
    convertedDownloads: 'Converted downloads',
    convertedDownloadsHelp:
      'Apps that ask for it, such as Streamyfin, save a title at the quality the user picks: Polyfin sends a smaller copy, made as the app downloads it and never kept on the server. Without it, they save the file as it is. Each download counts toward "Video conversions at once" while it converts, and as one of the user’s "Playbacks at once". The user needs "Can download", and "Can convert video (transcoding)" or "Can convert audio (transcoding)" when the video or the audio is converted. An interrupted download starts again. Off by default.',
    conversion: {
      description:
        'When an app cannot play a file as it is, Polyfin converts it with FFmpeg. These settings choose how, for movies, series and Live TV alike. The defaults suit most servers.',
      groups: {
        general: 'General',
        subtitles: 'Picture subtitles',
        gpu: 'Graphics card',
        video: 'Video',
        hdr: 'HDR',
        interlaced: 'Interlaced video',
        audio: 'Audio',
        performance: 'Performance',
      },
      subtitleOcr: 'Turn picture subtitles into text',
      subtitleOcrHelp:
        'PGS and DVD (VobSub) subtitles are pictures, and many apps take only text: for them, Polyfin burns the track into the video, which needs a conversion. With this on, Tesseract reads each picture track once, in the background, into a text copy listed as one more track marked "(OCR)", which plays without conversion. Until a copy is ready, the track is burned in as before. The picture track stays: italics, colors and positions are lost, and stylized fonts can be misread. "When played" reads a version’s tracks the first time an app that cannot draw them plays it; "Also after library scans" also reads the tracks of new local files. Off by default.',
      subtitleOcrChoices: {
        off: 'Off',
        played: 'When played',
        scans: 'Also after library scans',
      },
      subtitleOcrTracks: 'Picture subtitle tracks read at once',
      subtitleOcrTracksHelp: (r: RangeText) =>
        `Each track is read by one Tesseract process using one processor core. From ${r.min} to ${r.max}; ${r.default} by default.`,
      subtitleOcrDownload: 'Download the data of missing languages automatically',
      subtitleOcrDownloadHelp:
        'The first time a track is in a language Tesseract has no data for, Polyfin downloads the language’s file from Tesseract’s official data into the folder POLYFIN_TESSDATA_DIR names, checks it, then reads the track. A download that fails is tried again an hour later at the soonest, and System › Health tells why. Off, Health offers a Download button for each missing language.',
      hardwareAcceleration: 'Graphics card used to convert',
      hardwareAccelerationHelp:
        'A graphics card (GPU) converts video much faster than the processor. Each system offers its own: NVIDIA and VAAPI on Linux, VideoToolbox on macOS, NVIDIA, Intel and AMD on Windows. Without a card that works, the processor converts. A change applies once saved, without a restart.',
      vaapiDevice: 'Graphics card for VAAPI',
      vaapiDeviceHelp:
        'The render node VAAPI converts video on, when several graphics cards could. Each in turn by default, the first that works.',
      vaapiDeviceEach: 'Each in turn',
      vaapiDeviceMissing: (path: string) => `${path} (not found)`,
      hardware: {
        auto: 'Automatic: the first that works, in the order below',
        nvenc: 'NVIDIA (NVENC)',
        vaapi: 'AMD or Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
        none: 'None: the processor only',
      },
      detected: 'Detected on this server',
      noGpu: 'No graphics card is used: the processor converts video.',
      gpu: 'Graphics card',
      gpuNames: {
        cuda: 'NVIDIA',
        vaapi: 'AMD or Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
      } as Record<string, string>,
      encoders: 'Encoders on the card',
      gpuToneMapping: 'HDR to SDR on the card',
      processorToneMappingHint:
        'HDR is then converted by the processor, up to "Maximum quality of HDR converted by the processor".',
      qualityFactor: 'Takes a quality number',
      processor: 'Encoders on the processor',
      processorToneMapping: 'HDR to SDR on the processor',
      /** Where HDR titles are converted to SDR, and why, as the timings, at startup and again when quiet, chose it. */
      hdrPath: {
        term: 'HDR titles',
        gpu: 'Converted to SDR on the card',
        gpuUpTo: (height: number) => `Converted to SDR on the card, up to ${height}p`,
        processor: 'Converted to SDR on the processor, encoded on the card',
        notTimed: 'The card’s speed is not measured yet, or could not be.',
        keepsUp: (gpu: string) => `The card converts HDR at ${gpu} real time.`,
        processorFaster: (gpu: string, processor: string) =>
          `The card converts HDR at ${gpu} real time, too slow for playback; the processor keeps up, at ${processor}.`,
        /** `processor` is null when the processor was not measured. */
        lowerHeight: (gpu: string, low: string, processor: string | null) =>
          `The card converts HDR to 1080p at ${gpu} real time, too slow for playback, and to 720p at ${low}${processor ? `; the processor at ${processor}, too slow as well` : ''}.`,
        noneKeepsUp: (gpu: string, low: string, processor: string | null) =>
          `Neither keeps up with playback: the card converts HDR to 1080p at ${gpu} real time and to 720p at ${low}${processor ? `, the processor at ${processor}` : ''}. HDR titles may pause while they convert.`,
        turnedOff: 'HDR to SDR on the card is turned off in the settings.',
      },
      ffmpeg: 'FFmpeg',
      ffmpegShipped: 'The one Polyfin ships',
      ffmpegOlderDrivers: 'For NVIDIA drivers older than 610',
      ffmpegOlderDownloading:
        'Downloading the FFmpeg for NVIDIA drivers older than 610, which NVENC needs here: the processor converts video meanwhile.',
      ffmpegOlderFailed: (error: string) =>
        `The FFmpeg for NVIDIA drivers older than 610, which NVENC needs here, could not be downloaded: ${error}`,
      ffmpegOlderUnusable: (error: string) =>
        `NVENC does not encode with the FFmpeg for NVIDIA drivers older than 610 either: ${error}`,
      yes: 'Yes',
      no: 'No',
      none: 'None',
      hardwareDecoding: 'Read these formats on the graphics card',
      hardwareDecodingHelp:
        'The card reads (decodes) these formats itself, which leaves the processor free. Uncheck one if its videos fail to convert or look wrong: the processor then reads it. Other formats are tried on the card. HEVC 10-bit needs HEVC.',
      hardwareDecodingNoGpu: 'No graphics card is used, so the processor reads every format.',
      codecs: {
        h264: 'H.264',
        hevc: 'HEVC',
        hevc_10bit: 'HEVC 10-bit',
        vp9: 'VP9',
        av1: 'AV1',
        mpeg2video: 'MPEG-2',
        vc1: 'VC-1',
      },
      encoderPreset: 'Encoding speed',
      encoderPresetHelp:
        'Slower gives a better picture at the same size, but needs more power. If converted videos stutter, choose a faster one. Automatic keeps Polyfin’s choice: very fast on the processor, medium on NVIDIA cards, the card’s own on the others.',
      presets: {
        auto: 'Automatic',
        veryslow: 'Very slow (best picture)',
        slower: 'Slower',
        slow: 'Slow',
        medium: 'Medium',
        fast: 'Fast',
        faster: 'Faster',
        veryfast: 'Very fast',
        superfast: 'Super fast',
        ultrafast: 'Ultra fast (lightest work)',
      },
      h264Quality: 'H.264 quality',
      hevcQuality: 'HEVC quality',
      qualityHelp: (r: RangeText) =>
        `A lower number gives a better picture and more data; the bitrate still sets the maximum. 0 aims for the bitrate alone. Jellyfin uses 23 for H.264 and 28 for HEVC. 0, or from ${r.min} to ${r.max}; ${r.default} by default.`,
      qualityIgnored:
        'This graphics card cannot take a quality number: it keeps aiming for the bitrate.',
      allowHevcEncoding: 'Allow converting to HEVC',
      allowHevcEncodingHelp:
        'HEVC needs less data than H.264 for the same picture, but takes more power to make. When on, apps that list HEVC first get it. When off, only apps that cannot play H.264 get HEVC.',
      noHevcEncoder: 'FFmpeg cannot make HEVC on this server.',
      adaptiveQuality: 'Several qualities when converting',
      adaptiveQualityHelp:
        'Converted videos also offer up to two lower qualities, such as 720p and 480p below 1080p. Apps that can switch step down to them when their connection slows, instead of stopping to load. A quality the app leaves keeps converting for 10 seconds, so that switching back does not start over, and all of them count as one conversion. Copied videos, Live TV and music keep one quality. “Local network” means what it means for password reset PINs, through the known proxies. Off by default.',
      adaptiveQualities: { off: 'Off', remote: 'Outside the local network', always: 'Always' },
      toneMapping: 'Convert HDR to SDR (tone mapping)',
      toneMappingHelp:
        'Keeps the colors and brightness of HDR videos right on screens that only show SDR. When off, converted HDR videos look pale, and Dolby Vision videos without an HDR10 layer are not converted.',
      toneMappingUnavailable:
        'Neither the graphics card nor FFmpeg can do it on this server: HDR videos are only converted when this is off.',
      toneMappingAlgorithm: 'Tone mapping method',
      toneMappingAlgorithmHelp:
        'How bright parts are brought down to SDR. Automatic uses BT.2390 on NVIDIA cards and Hable on the processor. Intel cards and VideoToolbox use their own method and ignore this choice.',
      algorithms: {
        auto: 'Automatic',
        bt2390: 'BT.2390 (NVIDIA cards only)',
        hable: 'Hable',
        reinhard: 'Reinhard',
        mobius: 'Möbius',
        clip: 'Clip',
        linear: 'Linear',
      },
      gpuToneMappingSetting: 'Tone map HDR on the graphics card',
      gpuToneMappingSettingHelp:
        'NVIDIA cards, Intel cards (through VAAPI on Linux, QSV on Windows) and VideoToolbox on macOS convert HDR to SDR themselves, up to 4K. Turn this off if their colors look wrong: the processor then does it, at a lower quality. Intel cards only take HDR10 videos that carry their mastering display information, and VideoToolbox HDR10 and HLG; the processor converts the others, and Dolby Vision without an HDR10 layer is only converted on NVIDIA cards. AMD cards never do it: their Linux driver failed or froze each way Polyfin tried, and FFmpeg’s AMF filter on Windows does not tone map.',
      gpuToneMappingUnavailable:
        'The graphics card on this server cannot do it: the processor converts HDR to SDR.',
      processorToneMappingHeight: 'Maximum quality of HDR converted by the processor',
      processorToneMappingHeightHelp:
        'Converting HDR to SDR is heavy work for the processor: about four times the encoding itself at 1080p. Automatic times this server at startup and again when it is quiet, and keeps the best timing of the last 7 days: 1080p when it converts at least one and a half times as fast as the video plays, else 720p, which is also used until the first timing ends. Above 1080p only counts when a graphics card encodes the video: on its own, the processor stops at 1080p.',
      toneMappingHeightAuto: 'Automatic (measured)',
      height4k: '4K',
      measuredHeight: (height: number) => `Measured: ${height}p`,
      upToHeight: (height: number) => `up to ${height}p`,
      toneMappingPeak: 'Peak brightness in nits',
      toneMappingDesat: 'Highlight desaturation',
      toneMappingPeakHelp: (peak: RangeText, desat: RangeText) =>
        `Only when the processor converts HDR to SDR: a graphics card that does it ignores them. The peak replaces the brightest level the video says it reaches, which 0 keeps: 0, or from ${peak.min} to ${peak.max}; ${peak.default} by default. Desaturation fades the color of very bright parts, 0 not at all: from ${desat.min} to ${desat.max}; ${desat.default} by default.`,
      processorCannotToneMap: 'FFmpeg cannot do tone mapping on the processor on this server.',
      deinterlaceMethod: 'Deinterlacing method',
      deinterlaceMethodHelp:
        'TV broadcasts and DVDs are often interlaced, which shows comb-like lines once converted. Yadif is fast; Bwdif is a little sharper.',
      noBwdif: 'FFmpeg on this server has no Bwdif.',
      deinterlacers: { yadif: 'Yadif', bwdif: 'Bwdif' },
      deinterlaceDoubleRate: 'Double the frame rate',
      deinterlaceDoubleRateHelp:
        'Makes a picture from each half-frame, for smoother motion in sports and TV shows. Only for videos up to 30 frames per second.',
      downmixAlgorithm: 'Mix to stereo',
      downmixAlgorithmHelp:
        'How surround sound is mixed down to two speakers. Dave750 and Night mode keep voices clear; RFC 7845 and AC-4 follow standards.',
      downmixes: {
        None: 'FFmpeg’s own mix',
        Dave750: 'Dave750',
        NightmodeDialogue: 'Night mode (clearer voices)',
        Rfc7845: 'RFC 7845',
        Ac4: 'AC-4',
      },
      downmixBoost: 'Volume when mixing to stereo',
      downmixBoostHelp: (r: RangeText) =>
        `Stereo mixes often sound quieter: the volume is multiplied by this number, and 1 changes nothing. From ${r.min} to ${r.max}; ${r.default} by default, as in Jellyfin. Above 1, a limiter keeps loud scenes from distorting.`,
      normalizeConvertedAudio: 'Even the loudness of converted videos',
      normalizeConvertedAudioHelp:
        'Brings the sound of the movies, episodes and channels the server converts to the same loudness, -16 LUFS, so that quiet titles play louder and loud ones quieter, with a limiter after it. While on, the volume when mixing to stereo no longer changes the level. Direct play, sound sent as it is, and music never change. Off by default.',
      dynamicRangeCompression: 'Dynamic range of converted Dolby audio',
      dynamicRangeCompressionHelp:
        'How the AC-3 and E-AC-3 (Dolby Digital and Dolby Digital Plus) tracks the server converts apply the compression stored in them, which lifts quiet passages and lowers loud ones. As encoded is how FFmpeg and Jellyfin decode them. Direct play and sound sent as it is are left to the app.',
      dynamicRangeCompressions: {
        encoded: 'As encoded',
        none: 'None (full range)',
        night: 'Night (quiet passages louder)',
      },
      maxAudioChannels: 'Most audio channels',
      maxAudioChannelsHelp:
        'Converted sound keeps at most this many channels, even if the app takes more.',
      audioChannels: (channels: number): string =>
        channels === 0
          ? 'As many as the app takes'
          : channels === 1
            ? 'Mono'
            : channels === 2
              ? 'Stereo'
              : '5.1',
      audioBitratePerChannel: 'Audio bitrate per channel in kb/s',
      audioBitratePerChannelHelp: (r: RangeText) =>
        `0, automatic, gives Jellyfin’s bitrates: 128 kb/s in mono, 384 kb/s in stereo and 640 kb/s in 5.1, less under a low bitrate limit. 0, or from ${r.min} to ${r.max}; ${r.default} by default.`,
      encodingThreads: 'Processor threads per conversion',
      encodingThreadsHelp: (r: RangeText) =>
        `Limits how much of the processor one conversion uses, to leave room for other work. From ${r.min} to ${r.max}; 0 lets FFmpeg choose.`,
      aheadSeconds: 'Seconds prepared ahead',
      aheadSecondsHelp: (r: RangeText) =>
        `Polyfin prepares a video at most this many seconds past the part the app asked for, then waits. More helps with slow sources and keeps their connection busy, but uses more power and disk space when people stop watching early. From ${r.min} to ${r.max}; ${r.default} by default.`,
      keepConvertedVideo: 'Keep the converted video when the audio track changes',
      keepConvertedVideoHelp:
        'Converts the picture and the sound apart, so that choosing another audio track in the player only prepares the new sound: the picture already converted plays on, and the new track starts sooner. The picture is kept 30 seconds after a player stops it, and counts as one conversion meanwhile.',
      fastStart: 'Start remote plays faster',
      fastStartHelp:
        'When a repackaged or converted play of an addon’s link or a torrent starts on a long segment, as with a keyframe every 10 seconds, that segment is cut into 2-second ones converted quickly at 720p at most: the picture shows sooner, a little less sharp for those seconds, then the play goes on as usual. Applies to the next plays.',
    },
    catalogsTitle: 'Catalogs',
    catalogLimit: 'Titles read per movie and series catalog',
    catalogLimitHelp: (r: RangeText) =>
      `Some catalogs are nearly endless, so Polyfin stops reading a catalog after this many titles. A higher number shows more titles, but lists load more slowly and the addon gets more requests. From ${r.min} to ${r.max}; ${r.default} by default.`,
    channelLimit: 'Channels read per Live TV catalog',
    channelLimitHelp: (r: RangeText) =>
      `Polyfin stops reading a Live TV catalog after this many channels, and reads at most this many programmes per day for the guide. A higher number shows more, but loads more slowly and the addon gets more requests. From ${r.min} to ${r.max}; ${r.default} by default.`,
    skipButtons: 'Skip intro and credits buttons',
    skipButtonsHelp:
      'Apps offer to skip intros, recaps and credits, found in community databases. When off, apps show no skip buttons and the databases are not asked.',
    publicMetaDbKey: 'PublicMetaDB key',
    publicMetaDbKeyHelp:
      'Optional. A PublicMetaDB API key adds PublicMetaDB as a source of skip markers.',
    theIntroDbKey: 'TheIntroDB key (optional)',
    theIntroDbKeyHelp:
      'Raises TheIntroDB’s daily limit and includes your own submissions. Reading works without it.',
    segmentSources: {
      label: 'Skip marker sources',
      help: 'For each kind of passage (intro, recap, credits, preview), the first source turned on in this list that has it wins; the next ones fill the gaps. Sources turned off are never asked.',
      turnOn: (name: string) => `Ask ${name}`,
      needsKey: 'Needs a key',
    },
    audioIntros: 'Find intros and credits in local episodes’ audio',
    audioIntrosHelp:
      'When an episode of a local folder plays without an intro or credits from its chapters or the sources above, Polyfin compares the audio of its season’s episodes in the background, and gives each the stretch they share near their start as its intro, and the one they share near their end as its credits. The season’s other episodes then have theirs, and the one played has them from its next play. Needs the skip buttons on.',
    similarTitles: 'Similar titles',
    similarTitlesHelp:
      'A title’s page lists titles close to it, found in the addons’ catalogs. When off, the list is empty and the addons get fewer requests.',
    generateImages: 'Generate images for collections without one',
    generateImagesHelp:
      'An addon’s collection without a poster, and a smart list shown as a collection, show the posters of their first titles with their name, drawn by Polyfin once their titles have been read. Users under parental control or blocking genres do not see them. When off, they show no image. Libraries set to a generated image keep it.',
    tmdbKey: 'TMDB API key',
    tmdbKeyHelp:
      'Optional: Polyfin bundles no key. An API key or a read access token from a TMDB account brings people’s photos and biographies, each title’s cast and crew from TMDB in billing order with photos, person pages listing every library title they are credited in and the titles TMDB knows them best for, beyond the libraries, posters for movies and series whose addon gives none, box sets in Silo’s apps, and TMDB images in jellyfin-web’s Edit images, which Polyfin relays. It also matches a local folder’s files whose search every metadata addon fails. Without a key, TMDB is never asked.',
    waitDigitalRelease: 'Wait for the digital release',
    waitDigitalReleaseHelp:
      'A movie of the addons’ catalogs shows once it is out at home: its first digital or physical release, as TMDB tells, else 90 days after it came out in cinemas. Until then it is left out of libraries, home rows, searches, similar titles and person pages, has no version and does not play; smart lists with a rule of upcoming titles list it, with that day. A movie TMDB does not know, and one out for over a year, stays listed. Needs the TMDB API key.',
    mdblistRatingsKey: 'MDBList API key for ratings',
    mdblistRatingsKeyHelp:
      'Optional. With a key from an MDBList account, movies and series show their IMDb rating, critics’ score and audience score from MDBList, looked up in the background and kept for every user. Users’ own MDBList keys for tracking are never used for this. Without a key, MDBList is never asked.',
    criticRatingShows: 'Critic rating shows',
    criticRatingShowsHelp:
      'Jellyfin apps have a single field for a critic rating, from 0 to 100: it shows the critics’ score or the audience score. On a title’s page, the web player shows both, with the IMDb rating.',
    criticRatingChoices: { critics: 'Critics’ score', audience: 'Audience score' },
    posterBadges: 'Badges on posters',
    posterBadgesHelp:
      'Draws over a movie’s or a series’ poster its star rating, naming IMDb when the rating is IMDb’s from MDBList, its critics’ and audience scores while an MDBList API key for ratings is set, and a series’ new episode or new season of the last 30 days. Every app shows them, as they are part of the poster, with icons and numbers only, for any language. While on, the web player shows no ratings on hover. When off, apps get the posters as they are.',
    posterBadgeSize: 'Badge size',
    posterBadgeSizeHelp:
      'How large the badges are for the poster’s width. They keep a least size on small cards, where fewer of them fit.',
    posterBadgeSizeChoices: { medium: 'Medium', small: 'Small', large: 'Large' },
    posterPreview: {
      title: 'Preview',
      help: 'Titles of your libraries as apps show them, at the badge size chosen, before it is saved, whether the badges are on or not.',
      original: 'As it is',
      badged: 'With badges',
      card: 'On a small card',
      another: 'Another title',
      none: 'No movie or series of your libraries is known yet: open a library in the web player first.',
      nothing: 'This title has no rating and no new episode: its poster shows no badge.',
    },
    posterTemplate: 'Poster address template',
    posterTemplateHelp:
      'Optional. The address movies’ and series’ posters are downloaded from in place of the addons’ ones, with {imdb_id}, {tmdb_id}, {type}, movie or series, and {tmdb_type}, movie or tv, filled in. A title lacking an identifier the address names, or whose poster cannot be downloaded there, keeps its addon’s. Local folders’ posters and uploaded ones still come first.',
    lyrics: 'Song lyrics from LRCLIB',
    lyricsHelp:
      'Apps show the lyrics of songs, synced line by line when LRCLIB, a free lyrics database, has them. Polyfin looks a song up once, by its artist, title, album and length, when it starts playing or its details or lyrics open. When off, songs have no lyrics and LRCLIB is never asked.',
    evenVolume: 'Even the volume between songs',
    evenVolumeHelp:
      'Apps raise or lower each song, or each album, to the same loudness, from the ReplayGain tags of local songs or their measured loudness. The songs themselves are not changed. When off, apps get no gain and nothing is measured.',
    measureLoudness: 'Measure the loudness of songs without a gain',
    measureLoudnessHelp:
      'FFmpeg measures the loudness of the songs that have no ReplayGain tag, two at a time at the lowest priority, once each: local songs after a scan, addon songs after their first play. Songs longer than 15 minutes and audiobooks are never measured.',
    measureLoudnessChoices: { off: 'Off', local: 'Local songs', all: 'Local and addon songs' },
    playedPercent: 'Marked played after (%)',
    playedPercentHelp: (r: RangeText) =>
      `A title is marked played once playback goes past this share of its length. From ${r.min} to ${r.max}; ${r.default} by default, like Jellyfin.`,
    resumePercent: 'Resume point kept after (%)',
    resumePercentHelp: (r: RangeText) =>
      `Where playback stopped is kept, to resume from there, once past this share of a title’s length. It must be lower than the played threshold. From ${r.min} to ${r.max}; ${r.default} by default, like Jellyfin. A title shorter than 5 minutes is marked played as soon as it is past this point.`,
    versionListMinutes: 'Keep version lists for (minutes)',
    versionListMinutesHelp: (r: RangeText) =>
      `How long Polyfin uses the versions and subtitles the addons list for a title before asking them again. An older list still shows at once when the title is opened again, while Polyfin asks. Keeping lists longer sends fewer requests to the stream addon, which helps with providers that refuse too many requests, but new versions show up later. From ${r.min} to ${r.max}; ${r.default} by default.`,
    catalogRefreshMinutes: 'Refresh catalogs after (minutes)',
    catalogRefreshMinutesHelp: (r: RangeText) =>
      `How old a catalog page Polyfin read from an addon, the Live TV guide included, may get before Polyfin reads it again. Apps never wait for it: an older page still shows at once while Polyfin reads it again in the background, and it is kept a day more. A longer time sends fewer requests to the addons, but new titles show up later. From ${r.min} to ${r.max} (one day); ${r.default} by default.`,
    collectionLibraryApps: 'Apps that show collection libraries by collection',
    collectionLibraryAppsHelp:
      'Collection libraries are told to apps as libraries of mixed content, so that jellyfin-web and Streamyfin give them a row on the home screen. The apps ticked are told they hold collections, as Jellyfin’s Collections view does: apps that list a library by its type then show its collections, and a collection’s titles once it is opened, rather than the titles of all its collections together. jellyfin-web and Streamyfin leave such libraries out of their home screen rows, so do not tick them. The list shows the apps that have signed in to this server.',
    collectionLibraryAppsNone: 'No app has signed in to this server yet.',
    localScanHours: 'Scan local folders every (hours)',
    localScanHoursHelp: (r: RangeText) =>
      `How often each local folder is scanned again for files added, changed or removed. Folders are also scanned at startup, when you ask, and when watched ones change. 0 turns the schedule off. From ${r.min} to ${r.max}; ${r.default} by default.`,
    watchlistCheckHours: 'Look for versions of watchlist titles every (hours)',
    watchlistCheckHoursHelp: (r: RangeText) =>
      `How often each title of a user’s Watchlist playlist they have not started is checked again for versions, for the Now available and Still waiting home rows and the message telling a user of a title found available. Each hour, up to 20 titles of each user are checked, asking their stream addons. 0 turns the checks off. From ${r.min} to ${r.max}; ${r.default} by default.`,
    watchLocalFolders: 'Watch folders and shares for changes',
    watchLocalFoldersHelp: {
      container:
        'Scans a folder in the container again a few seconds after its files stop changing, so that files added, renamed or removed show within a minute.',
      computer:
        'Scans a folder of the computer Polyfin runs on again a few seconds after its files stop changing, so that files added, renamed or removed show within a minute.',
    },
    watchSharesHelp:
      'An SMB share is scanned again a few seconds after its server tells of a change. WebDAV folders are listed again every 2 minutes, S3 buckets, SFTP folders and rclone remotes as often as each folder asks, a share of many folders over several rounds, and scanned again when a listing changed. System › Health tells how each share is watched, and which folders or shares cannot be, and why.',
    personalAddons: 'Allow users’ own addons',
    personalAddonsHelp:
      'Lets users add Stremio addons of their own, besides the server’s, and make their own smart lists. When off, their addons and smart lists are kept but not used, and their Jellyfin apps show the server’s addons only.',
    serverImports: 'Users may import their watch history from another server or app',
    serverImportsHelp:
      'Under My account, each user can import their played movies and episodes, resume points and favorites from a Jellyfin, Emby or Plex server, or from their Stremio or Nuvio account, signing in there as themselves, and their watched movies from a Letterboxd export. When off, those sections are hidden. An administrator can still import for a user, under Users.',
    importEveryMinutes: 'Import connected accounts every',
    importEveryMinutesHelp:
      'How often Polyfin imports again the Stremio and Nuvio accounts users stay connected to, and the watch histories they import from tracking services. A change applies at once: each next import comes this long after the last one. Each import reads the whole account again, so a short interval sends more requests to those services, and, for Stremio, whose terms forbid automated extraction, makes that grey area more pronounced. 6 hours by default.',
    shareLinks: 'Allow share links',
    shareLinksHelp:
      'Users with Can share titles, on their page under Users, may give a movie or an episode to someone without an account, through a link that expires after 1 hour to 30 days. The guest watches in a browser, at 1080p at most and within the user’s quality group, and counts among the user’s playbacks at once. When off, no link can be made and every link is refused, without being deleted. Off by default.',
    importEveryChoice: (minutes: number) => (minutes < 60 ? `${minutes} min` : `${minutes / 60} h`),
    loginAttempts: 'Block an account after this many wrong passwords',
    loginAttemptsHelp: (r: RangeText) =>
      `After this many wrong passwords in a row from one address, that address cannot sign in to the account for 15 minutes, even with the right password. Other addresses, and devices the account already used, still sign in. An administrator can unblock the account sooner on the Users page. 0 never blocks it. 0, or from ${r.min} to ${r.max}.`,
    twoStepAdministrators: 'Require two-step sign-in for administrators',
    twoStepAdministratorsHelp:
      'Administrators sign in to this admin app with a code from an authenticator app after their password. One who has not set it up does so right after their password, before getting a session. Their password alone then signs in to no Jellyfin app: they use Quick Connect, approved here. The sessions and devices signed in already stay signed in. Off by default.',
    inactiveDeviceDays: 'Sign out devices unused for (days)',
    inactiveDeviceDaysHelp: (r: RangeText) =>
      `Jellyfin apps not used for this many days are signed out and must sign in again. This is checked every hour. Signing in to this admin page is not affected. 0 never signs them out. From ${r.min} to ${r.max}.`,
    knownProxies: 'Known proxies',
    knownProxiesHelp: (r: RangeText) =>
      `The reverse proxies in front of Polyfin, one a line: an IP address, a network such as 172.18.0.0/16, or a host name such as a container’s name on a Docker network (traefik), up to ${r.max}. A name is looked up every minute and each address it resolves to is trusted, so list only names your own network resolves. A request from one of them comes from the client its X-Forwarded-For or X-Real-IP header names: that address limits failed sign-ins, shows on devices and tells the local network. From any other address, X-Forwarded-For and X-Real-IP name no client, and a request that carries them counts as outside the local network. Leave it empty when nothing stands in front of Polyfin.`,
    /** Settings › Security › Identity provider: signing in through an OpenID Connect provider. */
    provider: {
      title: 'Identity provider',
      intro:
        'People can sign in to this admin app and to the web player with an OpenID Connect provider, which then asks for its own two-step sign-in: Polyfin does not ask for its code again. Jellyfin apps that cannot open the provider sign in with Quick Connect, approved from a session opened through it. Register Polyfin at the provider as a confidential client, or a public one without a secret, using the redirect URI below.',
      redirectUri: 'Redirect URI',
      redirectUriHelp:
        'The address the provider sends browsers back to, built from the public address. Register it at the provider exactly as shown.',
      noPublicAddress:
        'Set the public address under Settings › Notifications first: the sign-in starts and ends there, and the provider sends browsers back to it.',
      issuer: 'Issuer',
      issuerHelp:
        'The provider’s issuer, exactly as its discovery document gives it, such as https://id.example.org or https://id.example.org/realms/home. Polyfin reads its /.well-known/openid-configuration. It is an https:// address, or an http:// one on this machine (localhost), unless http:// is allowed below. Empty turns the sign-in off.',
      allowHttp: 'Allow an http:// issuer',
      allowHttpHelp:
        'Accepts an issuer, and its endpoints, at http:// addresses off this machine. Over http://, the provider’s answers, its keys and tokens among them, cross the network unprotected: turn it on only for a provider on a network you fully trust. Off by default; turned on by the update for a server whose issuer was such an address.',
      name: 'Button name',
      nameHelp:
        'What the sign-in buttons say after “Sign in with”. Empty shows the issuer’s host name.',
      clientId: 'Client ID',
      clientIdHelp: 'The ID the provider gave Polyfin’s client. Empty turns the sign-in off.',
      clientSecret: 'Client secret',
      clientSecretHelp:
        'The secret of a confidential client; leave it empty for a public client. It is never shown again. It is encrypted when the server has a POLYFIN_SECRET_KEY, and stored as is otherwise.',
      userClaim: 'Claim naming the user',
      userClaimHelp:
        'The claim of the ID token an account made by Create accounts is named after: preferred_username by default, the verified email when the claim is no valid name. A name never links an existing account: it is linked under My account, or with the email you give on the user’s page. Later sign-ins find the linked account whatever the claim says.',
      createAccounts: 'Create accounts',
      createAccountsHelp:
        'Someone no account is linked to gets a new one, named after the claim, else the email, with the permissions of a new account, signing in through the provider only. When an account has that name already, none is created. Off, they are refused. Off by default.',
      adminClaim: 'Administrators’ claim',
      adminClaimHelp:
        'The claim listing someone’s groups or roles, such as groups. With a value below, someone whose claim holds it becomes an administrator as they sign in. Polyfin asks for the groups scope when the claim is groups and the provider offers it.',
      adminValue: 'Administrators’ value',
      adminValueHelp:
        'The group or role that makes administrators, such as polyfin-admins. Leaving it later does not make an administrator a member again: change that on the Users page.',
    },
    https: {
      title: 'HTTPS',
      intro:
        'Polyfin can serve HTTPS itself, on a port of its own, without a reverse proxy in front of it. HTTP keeps working on its port whatever happens to HTTPS: a port that cannot be opened, or a certificate that cannot be read or renewed, shows on System › Health. Changes apply at once, without a restart.',
      mode: 'Serve HTTPS',
      modeHelp:
        'Certificate files: a certificate another tool obtains, read again when it changes. Let’s Encrypt: a certificate Polyfin obtains and renews itself, for public host names that point at this server. Off by default.',
      modes: { off: 'Off', files: 'Certificate files', letsencrypt: 'Let’s Encrypt' },
      port: 'HTTPS port',
      portHelp: (r: RangeText) =>
        `The TCP port HTTPS listens on in the container: publish it, as 8096 is for HTTP. The container’s user cannot listen below 1024: to reach Polyfin on 443, forward 443 to this port on the router or in the container’s ports, and set the Public address, under Settings › Notifications, to https:// and the host name, without a port. From ${r.min} to ${r.max}; ${r.default} by default, as Jellyfin.`,
      redirect: 'Redirect HTTP to HTTPS',
      redirectHelp:
        'Requests from the internet that come over HTTP get a permanent redirect (308) to the same address over HTTPS, on the port the internet reaches HTTPS at: the port of the Public address, under Settings › Notifications, when it starts with https://, 443 when it names none, else the HTTPS port. The local network, Let’s Encrypt’s checks, and requests a known proxy received over HTTPS stay on HTTP. It applies only while HTTPS is served. Off by default.',
      certificate: 'Certificate',
      certificateHelp:
        'The path in the container of the PEM file of the certificate with its chain, such as /certs/fullchain.pem. Saving checks that it can be read. Polyfin reads it again within a minute of a change, and keeps the last good certificate while a change cannot be read.',
      privateKey: 'Private key',
      privateKeyHelp:
        'The path in the container of the certificate’s RSA or ECDSA private key, as a PEM file, such as /certs/privkey.pem. Saving checks that it belongs to the certificate.',
      hosts: 'Host names',
      hostsHelp: (r: RangeText) =>
        `The public names that point at this server, one a line, such as media.example.org, up to ${r.max}. One certificate holds them all. Names that resolve only on the local network, and wildcards, need the DNS-01 challenge, which Polyfin does not answer: use certificate files from another tool for them.`,
      email: 'Email',
      emailHelp: 'Optional. Let’s Encrypt may write to this address about the account.',
      terms: 'I agree to Let’s Encrypt’s terms of service',
      termsHelp:
        'Let’s Encrypt issues certificates only once its terms of service, at letsencrypt.org/repository, are agreed to.',
      challenge: 'Challenge',
      challengeHelp:
        'How Let’s Encrypt checks that the names point at this server. HTTP-01: Polyfin answers on its HTTP port, which the internet’s port 80 must reach. TLS-ALPN-01: Polyfin answers on its HTTPS port, which the internet’s port 443 must reach. The certificate, its key and the account’s key are kept in the database, the keys encrypted when the server has a POLYFIN_SECRET_KEY, and the certificate is renewed once a third of its lifetime remains.',
      challenges: {
        'http-01': 'HTTP-01 (port 80 to the HTTP port)',
        'tls-alpn-01': 'TLS-ALPN-01 (port 443 to the HTTPS port)',
      },
      useAddress: (address: string) => `Use ${address}`,
      offeredAddress:
        'The addresses Let’s Encrypt serves HTTPS at, under Settings › Security: without a port once the router forwards 443 to the HTTPS port. Redirect HTTP to HTTPS goes to the port of the address chosen.',
    },
    detailedLog: 'Detailed log (to diagnose a problem)',
    detailedLogHelp:
      'Polyfin writes much more to its log, at once and without a restart. Turn it off once the problem is found.',
    saved: 'Settings saved.',
    thumbnailsHelp:
      'Images made from the titles themselves, after they are watched. To make them, Polyfin reads small parts of the file from the source, at a gentle pace, once nobody is playing from that source: at most 60 requests per title, one every 3 seconds, and 120 an hour per source, never the whole file. A source that asks Polyfin to slow down gets no request for images for 2 hours. Off by default.',
    trickplay: 'Thumbnails when moving through a title',
    trickplayHelp:
      'Apps show a small image of the moment the user moves to in the playback bar. Polyfin makes them once a title has been watched, and for the next episode when playback is prepared in advance. Local folders’ files get theirs from the Make thumbnails task, each night by default, and torrents from what their plays read. Long movies get coarser thumbnails: a few minutes apart rather than a few seconds.',
    trickplayInterval: 'One thumbnail every (seconds, at least)',
    trickplayIntervalHelp: (r: RangeText) =>
      `How often the playback bar changes image. Polyfin reads at most 60 images per title, so a title longer than about 10 minutes gets one image per step, its steps spread evenly over its runtime: about 1 minute apart for a 1-hour episode, 2 minutes for a 2-hour movie. From ${r.min} to ${r.max}; ${r.default} by default, like Jellyfin.`,
    trickplayWidth: 'Thumbnail width',
    trickplayWidthHelp:
      'Wider thumbnails look sharper on large screens, but take more space. Changing it makes new thumbnails the next time a title is played.',
    pixels: (width: number) => `${width} pixels`,
    chapterImages: 'Chapter images',
    chapterImagesHelp:
      'Apps show an image for each chapter of a title, in its list of scenes. Polyfin uses the image it read nearest each chapter’s start, from the same reads as the thumbnails, once the title has been watched.',
    thumbnailStorage: 'Space for images (GB)',
    thumbnailStorageHelp: (r: RangeText) =>
      `Thumbnails and chapter images are kept in the database. Past this size, the images of the titles watched longest ago are removed; they are made again if the title is played again. From ${r.min} to ${r.max}; ${r.default} by default.`,
    cacheSize: 'Disk space for files being read (GB)',
    cacheSizeHelp: (r: RangeText) =>
      `Space Polyfin may use to keep the parts of the files being played, so that seeks and restarts do not download them again. Parts read in the last 30 seconds are kept even above it. From ${r.min} to ${r.max} GB; ${r.default} by default.`,
    sourceCacheGroup: 'Files being read',
    sourceCachePreset: 'Disk space and retention',
    sourceCachePresetHelp: (free: string) =>
      `How much of the files played Polyfin keeps on disk, and for how long, from one start to the next: a title played again, or resumed after a restart, then reads from the disk instead of its source. A preset sets the fields below; changing one of them makes it Custom. ${free}`,
    sourceCacheFree: (free: string) =>
      `${free} free on the disk of the folder for files being read.`,
    sourceCachePresetNames: {
      off: 'Off',
      small: 'Small',
      everyday: 'Everyday',
      large: 'Large',
      custom: 'Custom',
    },
    sourceCachePresetChoice: (name: string, size: string, days: number) =>
      days > 0
        ? `${name}: ${size} GB, kept ${days} days`
        : `${name}: ${size} GB, emptied at each start`,
    sourceCacheDays: 'Keep parts read for (days)',
    sourceCacheDaysHelp: (r: RangeText) =>
      `How long a part of a file is kept once last read, restarts included. 0 keeps nothing past a restart: each start empties the cache. From ${r.min} to ${r.max}; ${r.default} by default.`,
    sourceCacheCreditDays: 'Extra days for each play again',
    sourceCacheCreditDaysHelp: (r: RangeText) =>
      `A title played again, 6 hours or more after its last play, keeps its parts this many days longer for each play after the first, 8 at most, and they make room after those of titles played once. From ${r.min} to ${r.max}; ${r.default} by default.`,
    preloadGroup: 'Next-episode preloading',
    preloadNextEpisodes: 'Preload the next episodes',
    preloadNextEpisodesHelp:
      'While nothing plays, reads ahead the next episodes of the series each user played or started in the last 14 days, 5 series per user at most: the first version Play would pick, its first 128 MiB and its end, or the whole file. It stops as soon as something plays, and reads at most a quarter of the disk space above every 15 minutes. Torrents are never preloaded.',
    preloadEpisodes: 'Episodes per series',
    preloadEpisodesHelp: (r: RangeText) => `From ${r.min} to ${r.max}; ${r.default} by default.`,
    preloadMbps: 'Speed limit (Mbit/s)',
    preloadMbpsHelp: (r: RangeText) =>
      `The average speed preloading reads at, which leaves the rest of the connection to the household. From ${r.min} to ${r.max}; ${r.default} by default.`,
    preloadReserveGb: 'Free space to keep (GB)',
    preloadReserveGbHelp: (r: RangeText) =>
      `Preloading stops before the disk of the folder for files being read has less than this free. From ${r.min} to ${r.max}; ${r.default} by default.`,
    preloadWholeFiles: 'Preload whole files',
    preloadWholeFilesHelp:
      'Reads whole episodes rather than their opening and end, for a large disk. The Large preset turns it on; changing it makes the preset Custom.',
    workFolders: {
      conversionFolder: 'Conversion folder',
      conversionFolderHelp:
        'Where the segments of the files converted or repackaged are written while they play: the busiest writes, which a fast disk or a memory folder suits. It needs room for the segments of every conversion running.',
      readingFolder: 'Folder for files being read',
      readingFolderHelp:
        'Where the parts of the addons’ files and the torrents’ pieces being played are kept, within the disk space above: often several GB, which a large disk suits.',
      cacheFolder: 'Cache folder',
      cacheFolderHelp:
        'Where the relayed images are kept, up to 1 GB, from one start to the next, with the guides and the picture subtitles being read.',
      where: {
        container:
          'A folder of Polyfin’s container, where a disk or a memory folder is mounted; empty, the cache in its data volume, shown. Polyfin must be able to write to it. A new folder applies when Polyfin starts again; a former one is left as it is.',
        computer:
          'A folder of the computer Polyfin runs on; empty, the cache in its data folder, shown. Polyfin must be able to write to it. A new folder applies when Polyfin starts again; a former one is left as it is.',
      },
    },
    recordingsTitle: 'Recordings',
    recordingsFolder: (folder: string) => `Recordings are saved in ${folder}.`,
    recording: 'Record Live TV',
    recordingHelp:
      'Lets users schedule recordings of Live TV programmes and series, written to the folder below.',
    recordingsFolderLabel: 'Recordings folder',
    recordingsFolderHelp: {
      container:
        'A folder of Polyfin’s container, the one shown when empty, in its data volume. To keep recordings on another disk, mount it there, or elsewhere and enter its path here. Polyfin must be able to write to it. Changing it does not move the recordings already made.',
      computer:
        'A folder of the computer Polyfin runs on, the one shown when empty, in its data folder. To keep recordings on another disk, enter a folder of that disk here. Polyfin must be able to write to it. Changing it does not move the recordings already made.',
    },
    recordingPrePadding: 'Start recordings early (minutes)',
    recordingPrePaddingHelp: (r: RangeText) =>
      `How many minutes before the programme a recording starts. From ${r.min} to ${r.max}; ${r.default} by default.`,
    recordingPostPadding: 'Keep recording after the end (minutes)',
    recordingPostPaddingHelp: (r: RangeText) =>
      `How many minutes after the programme a recording goes on. From ${r.min} to ${r.max}; ${r.default} by default.`,
    recordingRetentionDays: 'Keep recordings for (days)',
    recordingRetentionDaysHelp: (r: RangeText) =>
      `Recordings older than this are deleted. This is checked every day. 0 keeps them forever. From ${r.min} to ${r.max}.`,
    recordingCommercials: 'Find commercials in recordings',
    recordingCommercialsHelp:
      'Once a recording ends, Polyfin reads it in the background, one recording at a time, for the moments that are both black and silent, and takes the short pieces between them as commercial breaks. Apps then offer to skip them, as each user chose in their app’s playback settings, while the skip intro and credits buttons are on. Recordings longer than 4 hours are not read.',
    convertRecordings: 'Convert finished recordings to HEVC',
    convertRecordingsHelp:
      'Finished recordings are converted to HEVC, one at a time, in the hours below, so that they take less space. The picture keeps its size; the audio and subtitles are copied as they are. The conversion uses the "Graphics card used to convert", with the "HEVC quality" and the "Deinterlacing method" of Conversion (transcoding), and counts as one of the "Video conversions at once": it waits while playbacks fill them. It starts only with free space for a copy as large as the recording. The copy replaces the recording only if it lasts as long, holds the same tracks, decodes to its end and is smaller; otherwise it is deleted, and the recording is kept as it is and not tried again. A recording someone is playing is replaced once they stop; its played state, resume points and commercials stay. Apps that do not play HEVC get the recording converted when they play it: with "Conversion (transcoding)" off, they cannot play it. Off by default.',
    convertRecordingsBetween: 'Convert between',
    convertRecordingsAnd: 'and',
    convertRecordingsBetweenHelp: (from: string, until: string) =>
      `In the server’s time zone. A conversion still running at the end stops, and starts over the next night. ${from} to ${until} by default.`,
    convertRecordingsFrom: 'Start of the conversions',
    convertRecordingsUntil: 'End of the conversions',
    convertRecordingsOnProcessor: 'Use the processor when there is no graphics card',
    convertRecordingsOnProcessorHelp:
      'Without a graphics card that encodes HEVC, recordings are converted on the processor with x265, at its lowest priority. It is slow, and keeps the processor busy through the hours above. Without a graphics card and with this off, nothing is converted. Off by default.',
    liveTvRefreshHours: 'Refresh Live TV lists and guides every (hours)',
    liveTvRefreshHoursHelp: (r: RangeText) =>
      `How often the IPTV channel lists and the XMLTV programme guides are downloaded again. A download that failed is tried again sooner: after 5 minutes, 15 minutes, then every hour. From ${r.min} to ${r.max}; ${r.default} by default.`,
    liveTvBufferMinutes: 'Pause and rewind buffer per channel (minutes)',
    liveTvBufferMinutesHelp: (r: RangeText) =>
      `Users can pause a channel and go back as far as when they started watching it, this many minutes at most, in jellyfin-web and in the apps whose players allow it. The buffer is kept on disk while someone watches the channel and removed a few minutes after the last viewer leaves. 0 turns it off. From ${r.min} to ${r.max}; ${r.default} by default.`,
    liveTvBufferGigabytes: 'Disk space for pause buffers (GB)',
    liveTvBufferGigabytesHelp: (r: RangeText) =>
      `The buffers of all channels together stay within this space and within half the free space of the segments folder; the oldest minutes go first. From ${r.min} to ${r.max}; ${r.default} by default.`,
    backupsFolder: (folder: string) => `Backups of the database are saved in ${folder}.`,
    backups: 'Back up the database',
    backupsHelp:
      'Writes a copy of the database to the folder below at the times System › Schedule sets for its task, and deletes the oldest past the number kept.',
    backupFolderLabel: 'Backups folder',
    backupFolderHelp: {
      container:
        'A folder of Polyfin’s container, the one shown when empty, in its data volume. Backups are safer on another disk than the database’s: mount one there, or elsewhere and enter its path here. Polyfin must be able to write to it.',
      computer:
        'A folder of the computer Polyfin runs on, the one shown when empty, in its data folder. Backups are safer on another disk than the database’s: enter a folder of one here. Polyfin must be able to write to it.',
    },
    backupsKept: 'Backups to keep',
    backupsKeptHelp: (r: RangeText) =>
      `After each backup, Polyfin deletes its oldest backups past this number. Other files in the folder are never touched. From ${r.min} to ${r.max}; ${r.default} by default.`,
    backupPassphrase: 'Backup passphrase',
    backupPassphraseHelp: (min: number) =>
      `Encrypts each backup as it is written, in the folder and at every destination, which then cannot read it. At least ${min} characters. It is never shown again. It is encrypted when the server has a POLYFIN_SECRET_KEY, and stored as is otherwise.`,
    backupPassphraseNew:
      'Keep this passphrase somewhere other than this server, such as a password manager: a lost passphrase means lost backups. Nobody can restore them without it, Polyfin included. Check it with the eye before saving. Backups already made stay as they are.',
    backupPassphraseRemoved:
      'Backups made from now on are not encrypted. Those already made still need this passphrase to be restored.',
    lastBackup: 'Last backup',
    backupDestinations: 'Destinations',
    backupDestinationsHelp:
      'Each backup is also sent to these places, under the same file name, once written to the folder: S3-compatible storage, SFTP or WebDAV servers. A failed upload is tried again at the next backup.',
    webPlayerHelp:
      'What the web player (jellyfin-web, at /web/) shows besides its own pages. The theme and the script apply the next time a page of the web player is loaded; the web player keeps the sign-in message for up to a minute.',
    openWebPlayer: 'Open the web player',
    /** Restore the defaults, at the top of Settings › Web player. */
    webPlayerDefaults: {
      button: 'Restore the defaults',
      help: 'Puts the theme, the Custom CSS and JavaScript, the sign-in message and the options of this section back to Polyfin’s defaults, after listing what changes.',
      none: 'Every setting of this section is at its default.',
      title: 'Restore the web player’s defaults?',
      changes: 'These settings go back to their defaults:',
      value: (setting: string, value: string) => `${setting}: ${value}`,
      emptied: (setting: string) => `${setting}: emptied`,
      kept: 'The home rows, the themes chosen on users’ pages and the copy kept in Polyfin stay. So do the settings each user chose in the web player: they reset theirs with Reset my preferences, in My account.',
      save: 'The defaults go in the form: Save applies them, Discard changes keeps the settings as they were.',
      confirm: 'Restore the defaults',
    },
    webTheme: 'Server theme',
    webThemeHelp:
      'The web player’s look for the users who keep the server’s; each user can have their own, on their page under Users. LumaaGlaass is the theme Polyfin bundles. jellyfin-web’s own look has no custom CSS or script, and each user picks its display themes under Settings › Display. Custom uses your own CSS and JavaScript below, which are kept while another theme is chosen.',
    webThemeChoices: {
      lumaaglaass: 'LumaaGlaass',
      none: 'jellyfin-web’s own look',
      custom: 'Custom',
    },
    webThemeReload: 'After a change, reload the web player’s open pages.',
    webThemeTexts: {
      lumaaglaass:
        'What Polyfin serves for LumaaGlaass, shown here and not editable. Choose Custom, or Edit as Custom, to write your own.',
      none: 'jellyfin-web’s own look serves no custom CSS or JavaScript. Choose Custom to write your own.',
    },
    editAsCustom: 'Edit as Custom',
    editAsCustomTitle: 'Replace your Custom texts?',
    editAsCustomConfirm:
      'Your Custom CSS and JavaScript are replaced with LumaaGlaass’s, and the theme becomes Custom. Saving the page keeps the change.',
    themeCopy: 'Keep a copy in Polyfin',
    themeCopyHelp: (depth: number, file: string, total: string, files: number) =>
      `Saves the stylesheets, scripts, fonts and images the Custom texts load from elsewhere, such as a theme on a CDN, in Polyfin’s data folder, and has the texts load them from Polyfin: the theme then works without reaching its CDN. It follows @import, url() and the addresses scripts name, ${depth} levels down, from addresses on the internet only, up to ${file} a file, and ${total} and ${files} files in all.`,
    themeCopySaved: (files: number, size: string, date: string) =>
      `A copy of ${files === 1 ? 'one file' : `${files} files`}, ${size}, saved ${date}.`,
    themeCopyFiles: 'Files saved',
    themeCopyUnsaved: (count: number) =>
      count === 1
        ? 'One address could not be saved; it is still loaded from elsewhere:'
        : `${count} addresses could not be saved; they are still loaded from elsewhere:`,
    themeCopyMissing: (count: number) =>
      `${count === 1 ? 'One file' : `${count} files`} of the copy ${count === 1 ? 'is' : 'are'} missing from Polyfin’s data folder, as after restoring a backup on another system: browsers load ${count === 1 ? 'it' : 'them'} from ${count === 1 ? 'its' : 'their'} original address meanwhile, which needs the internet. Update the copy to download ${count === 1 ? 'it' : 'them'} again.`,
    themeCopyOutside: (count: number) =>
      count === 1
        ? 'The Custom texts load one address from elsewhere:'
        : `The Custom texts load ${count} addresses from elsewhere:`,
    themeCopyStillOutside: (count: number) =>
      count === 1
        ? 'One address added since the copy is loaded from elsewhere; update the copy to save it too:'
        : `${count} addresses added since the copy are loaded from elsewhere; update the copy to save them too:`,
    themeCopyNothing: 'The Custom texts load nothing from elsewhere.',
    themeCopyKeep: 'Keep a copy in Polyfin',
    themeCopyUpdate: 'Update the copy',
    themeCopyRemove: 'Remove the copy',
    themeCopyRemoveTitle: 'Remove the copy?',
    themeCopyRemoveConfirm:
      'Its files are deleted, and the Custom texts load them from their original addresses again.',
    themeCopyKept: 'Copy saved. Reload the web player’s open pages a minute from now.',
    themeCopyRemoved: 'Copy removed. Reload the web player’s open pages a minute from now.',
    themeCopyFailed: 'No file could be saved, so no copy was made:',
    themeCopySaveFirst: 'Save your changes first: the copy is made from the saved texts.',
    themeCopyKinds: { stylesheet: 'stylesheet', script: 'script', font: 'font', image: 'image' },
    themeCopyReasons: {
      private_address: 'on a local network, or redirected there',
      not_http: 'redirected to an address neither http nor https',
      unavailable: 'not available',
      timeout: 'took too long',
      wrong_type: 'not a file of the kind it is loaded as',
      too_large: 'larger than the limit for one file',
      total_too_large: 'past the limit for the whole copy',
      too_many_files: 'past the limit of files',
      too_deep: 'named too many levels down',
      built_at_run_time: 'completed by a script when it runs, which no copy can follow',
    },
    customCss: 'Custom CSS',
    customCssHelp:
      'Applied to every page of the web player, for every user, as Jellyfin’s custom CSS. Users can turn it off under Settings › Display.',
    customJs: 'Custom JavaScript',
    customJsHelp:
      'Loaded by every page of the web player, after its own scripts. Empty loads nothing.',
    customJsWarningTitle: 'Only paste code you trust',
    customJsWarning:
      'This script runs in the browser of every user who opens the web player on this server, with their account. It can read what they see and act for them.',
    loginDisclaimer: 'Sign-in message',
    loginDisclaimerHelp:
      'Shown under the sign-in form of the web player. Plain text, Markdown or HTML; the web player removes unsafe HTML.',
    addVersionsToOpenPage: 'Add versions to an open title’s page',
    addVersionsToOpenPageHelp:
      'Adds the versions the addons find to the version menu of a movie’s or an episode’s page while it is open, keeping the version picked. When off, a page opened before any version was found still lists the first ones as they come, and its play buttons still wait for a version; the others show when the page is opened again.',
    versionBadges: 'Version badges',
    versionBadgesHelp:
      'Shows a row of badges for the version picked, under a title’s Version menu and in the playback controls: its resolution, HDR, video codec, audio, edition and audio languages. They come from the version’s analysis once Polyfin has one, else from the addon’s labels.',
    posterRatings: 'Show ratings on posters',
    posterRatingsHelp:
      'Shows a movie’s or a series’ star rating over its poster in the web player as the pointer or the focus comes to it, with its critics’ and audience scores while an MDBList API key for ratings is set under Settings › Content. For every user. While Badges on posters is on under Settings › Content, the badges show instead.',
    homeRows: 'Home rows',
    homeRowsHelp:
      'Rows the web player adds to its home page, at their place, for every user or for chosen users. Each user can turn off a row under My account › Home rows; the web player’s own sections stay in its Settings › Home. Every row leaves out what the user may not see: titles above their parental control, blocked genres, hidden titles, and the libraries hidden from them.',
    homeRow: {
      loading: 'Loading the home rows…',
      empty: 'No home row',
      emptyHint: 'The web player’s home page shows its own sections only.',
      add: 'Add a row',
      addTitle: 'Add a home row',
      editTitle: (name: string) => `Edit ${name}`,
      edit: 'Edit',
      delete: 'Delete',
      deleteTitle: (name: string) => `Delete ${name}?`,
      deleteBody: 'The row leaves every user’s home page, and its library leaves other apps.',
      deleted: (name: string) => `${name} is deleted.`,
      saved: (name: string) => `${name} is saved.`,
      create: 'Add',
      creating: 'Adding…',
      save: 'Save',
      saving: 'Saving…',
      name: 'Name',
      nameHelp: 'The row’s title on the home page.',
      becauseNameHelp:
        'Each row is named after it, followed by the title it follows: “Because you watched Example Movie”.',
      watchlistNameHelp:
        'Its name in this list. Each user sees the row under the name of their own Watchlist playlist: the default in their language, or the name they gave it.',
      playlistsNameHelp:
        'Its name in this list and in My account. On the home page, each row is named after its playlist.',
      kind: 'Kind',
      kinds: {
        catalog: 'A catalog',
        collection: 'A collection',
        because: 'Because you watched',
        new: 'New in your libraries',
        available: 'Now available',
        waiting: 'Still waiting',
        trakt: 'Recommended on Trakt',
        picks: 'Top picks for you',
        watchlist: 'Watchlist',
        playlists: 'My playlists',
        playlist: 'Playlist',
      },
      kindDetails: {
        catalog: 'The first page of an addon catalog',
        collection: 'The titles of a collection',
        because: 'Titles like the last ones each user played',
        new: 'Titles added in the last 7 days',
        available: 'Watchlist titles with a version found',
        waiting: 'Watchlist titles with no version yet',
        trakt: 'For users who connected Trakt',
        picks: 'Ranked by each user’s taste profile',
        watchlist: 'Each user’s own Watchlist',
        playlists: 'One row per playlist each user marked ♥',
        playlist: 'A playlist you choose',
      },
      kindHelp: {
        catalog:
          'The first page of a catalog of the server’s addons, a library or not, such as a trending one. Users who do not use the server’s addons, or from whom its library is hidden, do not see it.',
        collection:
          'The titles of a collection: one made by users, a smart list shown as a collection, or an addon’s collection.',
        because:
          'One row for each of the last movies and series the user played, of the titles similar to it, as movie recommendations give them. None while Similar titles is off.',
        new: 'The titles that came into the catalogs of the user’s libraries in the last 7 days, newest first. Polyfin counts them from the time it first saw each title in each catalog.',
        available:
          'The titles of the user’s Watchlist playlist they have not started that the last check found versions for, the latest found first. A version found has not been tried yet: it may still fail to play.',
        waiting:
          'The titles of the user’s Watchlist playlist they have not started that the last check found no version for, or that are not out yet, in the playlist’s order. A title not checked yet is in neither row.',
        trakt:
          'The movies and series Trakt recommends to the user, read with their Trakt connection every 12 hours, without those in their Trakt collection or Watchlist and those they played. Only users who connected Trakt in My account › Tracking see it; the first time, it shows once Trakt has answered.',
        picks:
          'The movies and series of the user’s libraries, smart lists included, that their taste profile ranks first, without those they played or of a genre they dislike. Until the profile knows enough of them, the libraries’ first titles, the most popular first. Users see their profile in My account.',
        watchlist:
          'Each user’s own Watchlist playlist, in its order, under the name it has for them.',
        playlists:
          'One row for each playlist the user marked ♥ and may see, in name order, each named after its playlist. Their Watchlist is left out while a Watchlist row is shown to them.',
        playlist:
          'A playlist you choose, in its order. Only the users who may see it get the row: its owner, those it is shared with, or every user when it is public.',
      },
      defaultNames: {
        because: 'Because you watched',
        new: 'New in your libraries',
        available: 'Now available',
        waiting: 'Still waiting',
        trakt: 'Recommended on Trakt',
        picks: 'Top picks for you',
        watchlist: 'Watchlist',
        playlists: 'My playlists',
      },
      catalog: 'Catalog',
      noCatalog: 'The server’s addons have no catalog to show.',
      collection: 'Collection',
      noCollection: 'There is no collection yet.',
      collectionSources: {
        users: 'Made by users',
        smart: 'Smart list',
        addon: 'Addon',
      },
      playlist: 'Playlist',
      playlistHelp:
        'A private playlist shows only to its owner and those it is shared with, even when the row is shown to every user.',
      noPlaylist: 'There is no playlist yet. Users make them in Jellyfin apps.',
      playlistAccess: {
        public: 'Public',
        shared: 'Shared',
        private: 'Private',
      },
      choose: 'Choose…',
      unknownCatalog: 'A catalog no longer offered',
      unknownCollection: 'A collection no longer offered',
      unknownPlaylist: 'A playlist no longer offered',
      count: 'Rows',
      countHelp: 'How many of the last movies and series played get a row, from 1 to 10.',
      playlistsCountHelp:
        'How many playlists marked ♥ get a row at most, from 1 to 10, the first by name.',
      place: 'Place',
      places: {
        top: 'At the top',
        resume: 'After Continue Watching',
        nextup: 'After Next Up',
        bottom: 'At the bottom',
      },
      placeHelp:
        'Where the web player shows it. When a user’s home page does not show that section, the row takes the place before.',
      shownTo: 'Shown to',
      everyone: 'Every user',
      chosenUsers: 'Chosen users',
      users: 'Users',
      noUser: 'Choose at least one user.',
      shownToUsers: (count: number) => (count === 1 ? '1 user' : `${count} users`),
      rowsCount: (count: number) => (count === 1 ? '1 row' : `${count} rows`),
      library: 'Also a library in other apps',
      libraryHelp:
        'Other apps cannot be given a new kind of home section: this makes the row a library too, without type, which they list among the user’s libraries, with a row of its latest titles on their home.',
      libraryBadge: 'Library',
      note: 'Note to the users',
      noteHelp: (length: number, max: number) =>
        `Shown under the row’s name in the web player, and in the notification, signed with your name. ${length}/${max}`,
      notify: 'Tell the users',
      notifyHelp:
        'Once, as the row starts showing to each of them: on their own notification targets, and on their apps that accept messages, now or at their next connection.',
      leavePlayed: 'Leave out the titles they played',
      leavePlayedHelp: 'A title a user started or played leaves their row, and its library.',
      toldCount: (told: number, users: number) => `Told: ${told} of ${users}`,
      seenCount: (seen: number, users: number) => `Seen by ${seen} of ${users}`,
      moveLabel: 'Move',
      schedule: 'Schedule',
      scheduleHelp:
        'When the row shows, in the server’s time zone. Left as it is, the row shows all the time.',
      startDate: 'From',
      endDate: 'Until',
      datesHelp: 'Both dates are included; either may be left empty.',
      dateOrder: 'The end date must not come before the start date.',
      days: 'Days',
      daysHelp: 'None chosen: every day.',
      hours: 'Hours',
      allDay: 'All day',
      someHours: 'Certain hours',
      startHour: 'From',
      endHour: 'To',
      hoursHelp:
        'An end before the start passes midnight, and that night belongs to the day it starts on: from 22:00 to 02:00 on Fridays ends on Saturday at 02:00.',
      libraryDatesOnly:
        'A row that is also a library follows its dates only, so that it does not come and go by the hour in other apps.',
      scheduled: 'Scheduled',
      notShownNow: 'Not shown now',
      preview: 'Preview as…',
      previewTitle: 'Preview as a user',
      previewUser: 'User',
      previewHelp:
        'The rows this user’s web player shows on its home page now, at their places, with their parental control, blocked genres, hidden titles, the libraries hidden from them and the rows they turned off. The web player’s own sections are not shown.',
      previewChoose: 'Choose a user to see their home rows.',
      previewLoading: 'Loading the preview…',
      previewEmpty: 'This user sees no home row now.',
    },
    codeSize: (used: number, max: number) =>
      `${used} KB of ${max >= 1024 ? `${max / 1024} MB` : `${max} KB`}`,
    codeKeys: 'Tab inserts spaces; press Escape, then Tab, to leave the field.',
  },
  settingsPage: {
    searchHint: 'By name or description.',
    noMatch: 'No setting matches this search.',
    sections: {
      variables: 'Environment variables',
    },
    variablesHelp:
      'Read only. These are set on the container (Docker environment, compose file or Unraid template) and apply when Polyfin starts: change them there, then restart the container. The variables that used to set other options are copied into the settings once, at the first start of this version, and are no longer read: change those in the settings. Secrets are hidden, and the database address shows its host and database only.',
    value: 'Value in effect',
    defaultValue: 'Default',
    setValue: 'Set',
    hidden: 'Hidden',
    empty: 'Empty',
    notRead: 'Not read by Polyfin',
    searchPlaceholder: 'Search a setting',
    results: (count: number) => (count === 1 ? '1 setting found' : `${count} settings found`),
    noMatchHelp: 'Try another word, such as the name of a variable or a service.',
    variableHint: 'Environment variable',
    ledes: {
      general:
        'The server’s name, its language, how apps sign in and find it, and the check for new versions.',
      moonfin:
        'The companion Moonfin’s apps look for, the settings they start from, and messages to their users.',
      playback:
        'How Polyfin prepares and reads what it plays, what it keeps of the files read, the playback history and the default languages.',
      versions:
        'Which version of a movie or an episode plays first, and which versions are hidden.',
      content:
        'Skip intro buttons, similar titles, generated images, ratings, song lyrics, even volume between songs and playback thresholds.',
      catalogs: 'How much Polyfin reads from the addons’ catalogs, and how often.',
      security:
        'Users’ own addons and imports, blocked accounts, unused devices and reverse proxies.',
      liveTv:
        'How often the IPTV channel lists and guides are downloaded again, and how much of each channel is kept for pause and rewind.',
      diagnostics: 'The detailed log, and the environment variables in effect.',
      notifications:
        'Where Polyfin tells, for every user, of new episodes, recordings, playbacks and connections that stop, and of Health problems, new users, new versions and blocked accounts, and sends the weekly summary and the month and year in review.',
    },
    groups: {
      skip: 'Skip intro and credits',
      titlePages: 'Title pages',
      images: 'Images',
      releases: 'Movie releases',
      ratings: 'Ratings',
      posters: 'Posters',
      music: 'Music',
      thresholds: 'Playback thresholds',
    },
    leaveTitle: 'Leave without saving?',
    leaveBody: 'The changes made in this section are not saved yet. They are lost if you leave.',
    leave: 'Leave without saving',
    stay: 'Stay',
    variablesEmpty: 'No variable to show',
    variablesEmptyHelp: 'Set POLYFIN_ variables on the container, then restart it.',
  },
}

export default settings
