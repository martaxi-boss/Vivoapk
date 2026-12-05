/** My account: password, devices and tracking services. */
const account = {
  account: {
    title: 'My account',
    signedInAs: 'Signed in as ',
    roles: { administrator: 'Administrator', member: 'Member' },
    sectionsLabel: 'Account sections',
    /** The link to Content › Sources, for an administrator told to change something there. */
    openSources: 'Open Sources',
    /** The words above each group of sections, in the list of sections. */
    groups: {
      account: 'Account',
      watching: 'What I watch',
      languageSound: 'Languages and sound',
      services: 'Services',
      import: 'Import',
    },
    sections: {
      statistics: 'Statistics',
      tracking: 'Tracking',
      resume: 'Continue Watching',
      nextUp: 'Next Up',
      hidden: 'Hidden titles',
      homeRows: 'Home rows',
      trackChoices: 'Track choices',
      taste: 'Taste profile',
      metadataLanguage: 'Metadata language',
      webTheme: 'Web player theme',
      appearance: 'Appearance',
      languages: 'Languages',
      moonfin: 'Moonfin',
      browserScript: 'Browser script',
      sound: 'Sound',
      sharedLinks: 'Shared links',
      reminders: 'Reminders',
      liveTv: 'Live TV',
      import: 'Import from another server',
      appImport: 'Import from an app',
      notifications: 'Notifications',
      devices: 'Devices',
      password: 'Password',
      twoStep: 'Two-step sign-in',
      provider: 'Identity provider',
    },
    /** My account › Metadata language. */
    metadataLanguage: {
      help: 'The language of titles’ names, overviews and images in your apps, when one of the server’s addons describes them in it; titles no addon describes in it keep the server’s description. Genres, ratings and people stay the same for everyone. The names Polyfin makes itself, such as seasons, follow it when Polyfin speaks it: English, French, German, Spanish, Italian or Portuguese.',
      label: 'Metadata language',
      server: 'The server’s',
      noLanguage:
        'No addon of the server has a language yet, so titles are described in the server’s. An administrator gives addons a language under Content › Sources.',
      /** The same, to an administrator, who gives addons a language themselves. */
      noLanguageAdministrator:
        'No addon of the server has a language yet, so titles are described in the server’s. Give one a language on its page under Content › Sources.',
      saved: 'Metadata language saved.',
    },
    /** My account › Web player theme, and the choice of a user's on their page under Users. */
    webTheme: {
      help: 'The web player’s look on every browser you sign in with. jellyfin-web’s own look is lighter, for TVs and older phones; browsers too old for LumaaGlaass get it by themselves. A browser shows a change once the web player is opened again, or right after you sign in there.',
      label: 'Web player theme',
      server: (theme: string) => `The server’s (${theme})`,
      choices: { lumaaglaass: 'LumaaGlaass', none: 'jellyfin-web’s own look', custom: 'Custom' },
      saved: 'Web player theme saved.',
    },
    /** My account › Moonfin, and the synced settings shown on a user's page under Users. */
    moonfin: {
      sectionHelp:
        'Moonfin’s apps find Polyfin’s companion: your settings synced across your devices, MDBList ratings and TMDB extras. Other apps see no change.',
      label: 'Moonfin’s companion',
      help: 'Off, Moonfin’s apps work as with any server: your settings stay on each device.',
      server: (state: string) => `Server default (${state})`,
      saved: 'Moonfin’s companion saved.',
      sync: 'Synced settings',
      notSynced: 'Not synced yet',
      settings: (count: number) => (count === 1 ? '1 setting' : `${count} settings`),
      settingsIn: (count: string, profiles: string) => `${count} in ${profiles}`,
      lastSaved: (when: string) => `Last saved ${when}`,
      lastSavedBy: (when: string, app: string) => `Last saved ${when} by ${app}`,
      profiles: { global: 'Global', tv: 'TV', desktop: 'Desktop', mobile: 'Mobile' },
      reset: 'Reset my synced settings',
      resetTitle: 'Reset your synced settings?',
      resetConfirm:
        'Polyfin forgets the settings Moonfin’s apps synced for you. Your devices then start again from the server’s defaults.',
      resetUser: 'Reset',
      resetDone: 'Synced settings reset.',
      /** The sign-in PIN of Moonfin's user picker, on My account and on a user's page. */
      pin: {
        title: 'Sign-in PIN',
        none: 'None. A PIN set in one of Moonfin’s apps comes here the next time it is typed.',
        ownSet: 'Moonfin’s apps ask for it before they open your profile, on every device.',
        userSet: 'Moonfin’s apps ask for it before they open this profile, on every device.',
        waiting: (time: string) => `Too many wrong guesses: no guess is checked before ${time}.`,
        wrong: (count: number) =>
          count === 1
            ? '1 wrong guess since the last right PIN.'
            : `${count} wrong guesses since the last right PIN.`,
        add: 'Set a PIN',
        change: 'Change PIN',
        remove: 'Remove PIN',
        addTitle: 'Set a sign-in PIN',
        changeTitle: 'Change the sign-in PIN',
        ownText:
          'Moonfin’s apps ask for it on their user picker before they open your profile, on every device. Other apps and Polyfin’s sign-in never ask for it.',
        userText: (name: string) =>
          `Moonfin’s apps ask for it on their user picker before they open ${name}’s profile. A new PIN replaces the old one without it, which is how a forgotten PIN is reset, and ends any wait after wrong guesses.`,
        current: 'Current PIN',
        forgot: 'Forgot it? An administrator can set a new one.',
        new: 'New PIN',
        digits: 'Four digits.',
        save: 'Save PIN',
        removeTitle: 'Remove your sign-in PIN?',
        removeText: 'Moonfin’s apps then open your profile without asking for a PIN.',
        userRemoveTitle: (name: string) => `Remove ${name}’s sign-in PIN?`,
        userRemoveText: 'Moonfin’s apps then open their profile without asking for a PIN.',
        saved: 'PIN saved.',
        removed: 'PIN removed.',
      },
    },
    /** My account › Browser script: the script Polyfin serves for the five sites, and its install. */
    browserScript: {
      sectionHelp:
        'A Polyfin button on the title pages of IMDb, TMDB, Trakt, Letterboxd and TheTVDB. It finds the title on this server, plays it on one of your devices, prepares it, or adds it to your favorites, Watchlist or playlists. It talks to this server only.',
      managers: 'It runs in a userscript manager, which you install once in each browser:',
      browsers: {
        chromium: {
          name: 'Chrome, Edge and Brave',
          how: 'Violentmonkey. Then, on the browser’s Extensions page, open the manager’s Details and turn on Allow User Scripts. Tampermonkey runs the script inside the page, where it stays off.',
        },
        firefox: {
          name: 'Firefox',
          how: 'Violentmonkey. Tampermonkey runs the script inside the page, where it stays off.',
        },
        safari: {
          name: 'Safari on Mac, iPhone and iPad',
          how: 'The Userscripts app, from the App Store. Turn it on in Safari’s extensions, and allow it on the five sites and, to install the script, on this server’s address. With a server on http://, it does not update the script: install it again after updating Polyfin, or use HTTPS with a certificate your devices trust.',
        },
      },
      install: 'Install the browser script',
      installHelp:
        'Your manager shows the script and asks you to confirm. It then keeps the script up to date with this server; in Safari, only over HTTPS.',
      signIn:
        'Then open a title page on one of the five sites, and sign in from the Polyfin button with Quick Connect: your password is never typed there.',
      docs: 'How it works',
    },
    /** My account › Audio region, and the names of the regions offered there and on a user's page. */
    audioRegion: {
      help: 'The dub you prefer where a language is dubbed apart for a region: French for France or for Quebec, Spanish for Spain or for Latin America, Portuguese for Brazil or for Portugal. It applies to the audio language you chose in your apps, else the server’s, when that is the region’s language, and sets it when neither is set. In that language, the audio tracks of the region play first, and its versions come first where the server orders versions by language.',
      label: 'Audio region',
      none: 'None',
      saved: 'Audio region saved.',
      regions: {
        'fr-FR': 'French (France)',
        'fr-CA': 'French (Quebec)',
        'es-ES': 'Spanish (Spain)',
        'es-419': 'Spanish (Latin America)',
        'pt-BR': 'Portuguese (Brazil)',
        'pt-PT': 'Portuguese (Portugal)',
      } as Record<string, string>,
    },
    /** My account › Interface size: the size the admin app shows in. */
    interfaceSize: {
      help: 'The size of this admin app’s text and controls, on every browser you sign in with. Compact shows more of a page on a computer; Large is easier to read on a TV, a tablet or from across a room. A phone shows both alike. Signed out, a browser keeps the last size it showed.',
      label: 'Interface size',
      compact: 'Compact',
      large: 'Large',
      saved: 'Interface size saved.',
    },
    /** My account › Sound. */
    sound: {
      help: 'Two ways to make your videos louder and more even than your apps play them, each with its cost. They apply from your next play.',
      boostVolume: 'Boost the volume in the web player',
      boostVolumeHelp:
        'Makes videos louder in the web player, in a browser and in the Jellyfin apps for Android and iOS: about 8 dB on quiet passages and 5 dB on loud ones, a compressor holding the peaks, and the player’s volume still works. Your browser does the work, but for it to reach the streams of addons, the server sends your web player those streams itself rather than sending it to their source, which takes the server’s bandwidth. It does not reach the apps’ own players, nor streams an iPhone or iPad plays as HLS. The player’s settings menu turns it on and off too.',
      convertSound: 'Convert the sound to even it',
      convertSoundHelp:
        'The server converts the audio of your videos and channels and evens it at -16 LUFS, the picture copied, so that every app plays it louder and evenly. The cost: nothing plays directly, each play takes a little of the server’s processor, and surround sound reaches a receiver converted rather than as the original track.',
      saved: 'Sound saved.',
      group: 'Your group sets these: an administrator changes them on the group’s page.',
    },
    /** My account › Live TV: what On Now lists. */
    onNow: {
      help: 'What the On Now row lists, on the home screen and the Live TV page of the web player and the Jellyfin apps. Your favorite channels come first.',
      favoritesOnly: 'Favorite channels only',
      favoritesOnlyHelp:
        'On Now lists only your favorite channels. When none of them airs anything, it lists every channel.',
      on: 'On Now lists only your favorite channels.',
      off: 'On Now lists every channel, your favorites first.',
    },
    /** My account › Taste profile. */
    taste: {
      help: 'What Polyfin learned of your taste from the movies and series you finished, watched again, stopped early, liked, disliked, marked as favorites and hid, the latest counting most. Once it knows you well enough, it ranks Top picks for you and orders similar titles and suggestions. It stays on the server: only you see it.',
      notBuilt: 'Not built yet',
      notBuiltHelp: 'Polyfin builds your profile in the background, every hour.',
      certainty: 'How well it knows you',
      builtFrom: (titles: number) => `Built from ${titles === 1 ? '1 title' : `${titles} titles`},`,
      belowGate:
        'Polyfin does not know you well enough yet: finish or like a few more movies and series. Until then, Top picks for you shows the most popular titles, and other lists keep their usual order.',
      facets: {
        genre: 'Genres',
        director: 'Directors',
        cast: 'Cast',
        decade: 'Decades',
        language: 'Languages',
      },
      liked: 'You like',
      disliked: 'You like less',
      vetoed: 'left out of Top picks',
      taglines: 'Tell me why a title is for me',
      taglinesHelp:
        'A title’s page starts with “87% for you · because you like …”, once your profile knows you well enough.',
      taglinesOn: 'Titles now tell why they are for you.',
      taglinesOff: 'Titles no longer tell why they are for you.',
    },
    /** My account › Home rows. */
    homeRows: {
      help: 'The rows the administrator adds to the web player’s home page for you. Turn one off to leave it out of your home page, and out of your libraries in other apps when it is one there too. The web player’s own sections stay in its Settings › Home.',
      empty: 'No home row',
      emptyHelp: 'The administrator added no row to the web player’s home page for you.',
      watchlistKind: 'Your Watchlist playlist',
      playlistsKind: 'A row for each playlist you marked ♥',
      on: (name: string) => `${name} is back on your home page.`,
      off: (name: string) => `${name} is off your home page.`,
    },
    /** My account › Track choices. */
    trackChoices: {
      help: 'When you pick another audio track or other subtitles than those a series or a movie plays by default, its next plays keep that language, on every episode and in whichever version, in every app. This follows “Set audio track based on previous item” and “Set subtitle track based on previous item” in the web player’s playback settings, which are on unless you turned them off.',
      none: 'No track choice is kept.',
      kept: (count: number) =>
        count === 1
          ? 'Track choices are kept for 1 series or movie.'
          : `Track choices are kept for ${count} series and movies.`,
      forget: 'Forget my track choices',
      title: 'Forget your track choices?',
      confirmHelp:
        'Every series and movie plays the tracks your language preferences choose again.',
      confirm: 'Forget',
      forgetting: 'Forgetting…',
      done: 'Your track choices have been forgotten.',
    },
    /** My account › Continue Watching and Hidden titles. */
    watching: {
      resumeHelp:
        'The titles under way in your Continue Watching, for the apps that cannot take one off. Remove takes a title off without changing whether it is played. An import from a tracking service or an app brings it back only with a more recent resume point.',
      hiddenHelp:
        'The titles you hid from your libraries, home rows, searches and similar titles. They still open from a link. In the web player, a title’s ⋮ menu hides it.',
      remove: 'Remove',
      removeLabel: (name: string) => `Remove ${name} from Continue Watching`,
      removed: (name: string) => `${name} is off Continue Watching.`,
      resumeEmpty: 'Nothing under way',
      resumeEmptyHelp: 'The movies and episodes you start show here until you finish them.',
      progress: (position: string, runtime: string) => `${position} of ${runtime}`,
      showAgain: 'Show again',
      showLabel: (name: string) => `Show ${name} again`,
      shown: (name: string) => `${name} is back in your lists.`,
      hiddenEmpty: 'No hidden title',
      hiddenEmptyHelp: 'Hide a title from its ⋮ menu in the web player.',
      hiddenOn: 'Hidden',
      nextUpHelp:
        'The next episode of each series you are watching, as your apps list Next Up. Remove takes a series off Next Up without changing what you watched, until you play one of its episodes or a new one comes out; its page still opens on its next episode. In the web player, a Next Up card’s ⋮ menu does the same.',
      nextUpRemoveLabel: (name: string) => `Remove ${name} from Next Up`,
      nextUpRemoved: (name: string) => `${name} is off Next Up.`,
      nextUpEmpty: 'Nothing up next',
      nextUpEmptyHelp: 'The series you are watching show here with their next episode.',
      nextUpRemovedList: 'Series taken off Next Up',
      nextUpRemovedOn: 'Removed',
      nextUpDroppedList: 'Dropped on a tracking service',
      nextUpDroppedHelp:
        'They come back to Next Up, Upcoming and Continue Watching once you take them off the service’s Dropped list, or play one of their episodes.',
      nextUpDroppedOn: (service: string) => `Dropped on ${service}`,
      nextUpShowLabel: (name: string) => `Show ${name} in Next Up again`,
      nextUpShown: (name: string) => `${name} is back in Next Up.`,
      withResume: 'Remove from Continue Watching also takes the series off Next Up',
      withResumeHelp:
        'Taking an episode off Continue Watching then takes its series off Next Up too, the same way, until you play one of its episodes or a new one comes out.',
      withResumeOn: 'Remove from Continue Watching now takes the series off Next Up too.',
      withResumeOff: 'Remove from Continue Watching no longer takes the series off Next Up.',
      kinds: {
        movie: 'Movie',
        series: 'Series',
        episode: 'Episode',
        video: 'Home video',
        replay: 'Replay',
      } as Record<string, string>,
    },
    /** My account › Reminders, and the reminder settings under Notifications. */
    reminders: {
      help: 'The Live TV programmes you asked to be reminded of from their page in the web player. Each reminder comes on your targets that chose Programme starting, as long before as you set under Notifications.',
      empty: 'No reminder',
      emptyHelp: 'On the page of a programme to come in the web player, Remind me sets one.',
      everyAiring: (time: string) => `Every airing at about ${time}`,
      next: 'Next ',
      noAiring: 'No airing in the guide',
      delete: 'Delete',
      deleteLabel: (name: string) => `Delete the reminder of ${name}`,
      deleted: (name: string) => `The reminder of ${name} is deleted.`,
      settingsTitle: 'Reminders',
      before: 'Remind me before',
      beforeHelp: 'How long before a programme starts its reminder comes.',
      minutes: (minutes: number) =>
        minutes === 1 ? '1 minute' : minutes === 60 ? '1 hour' : `${minutes} minutes`,
      onApps: 'Also show reminders on my apps',
      onAppsHelp:
        'Each reminder also shows on your Jellyfin apps that accept messages, such as the web player while it is open, as Send a message shows one.',
      noTarget:
        'None of your targets chose Programme starting, and your apps are off: your reminders would reach you nowhere.',
      saved: 'Reminder settings saved.',
    },
    /** How often connected accounts are imported, from the server's setting, in minutes. */
    importEvery: (minutes: number) =>
      minutes < 60
        ? `every ${minutes} minutes`
        : minutes === 60
          ? 'every hour'
          : `every ${minutes / 60} hours`,
    serverImport: {
      description:
        'Bring your played movies and episodes, resume points and favorites over from a Jellyfin, Emby or Plex server you used before, or your movies from your Letterboxd export. They go into your account only, and only add to what Polyfin already has. Nothing is written to the other server.',
      serverKind: 'Server',
      address: 'Server address',
      addressHelp:
        'The address the server opens at in a browser, such as https://jellyfin.example.com: a public address, or one on the local network when an administrator imports.',
      privateNetwork:
        'This server is on a local network address. Only administrators can import from such a server: ask one of them to run the import.',
      name: 'Your user name there',
      password: 'Your password there',
      passwordHelp:
        'Used for this import only, and never kept. Polyfin signs in as you, as the server’s apps do, then signs out. Leave it empty if your account has none.',
      start: 'Import my watch history',
      starting: 'Starting…',
      started: 'The import has started. You can leave this page: it goes on.',
      lastTitle: 'Your last import',
      from: (server: string) => `From ${server}`,
    },
    /** My account › Import from another server, from Plex, signing in to Plex. */
    plexImport: {
      help: 'Sign in to Plex on Plex’s own page, then choose the server. Polyfin reads there, as you, the movies and episodes you played, marked as watched or synced, your resume points and your ratings, and your Plex Watchlist. Polyfin never sees your Plex password: what Plex gives it is used for this import only, then signed out.',
      signIn: 'Sign in with Plex',
      signingIn: 'Asking Plex…',
      approve: 'Sign in to Plex on its page, which opens in a new tab, then come back here.',
      open: 'Open Plex’s sign-in page',
      waiting: 'Waiting for you to sign in to Plex…',
      signedInAs: (name: string) => `Signed in to Plex as ${name}.`,
      profile: 'Plex Home profile',
      profileHelp:
        'The profile whose watch data comes over. A managed profile has no sign-in of its own: choose it here.',
      managed: (name: string) => `${name} (managed)`,
      pin: 'Profile PIN',
      pinHelp: 'The PIN this profile asks for on Plex.',
      useProfile: 'Use this profile',
      switching: 'Switching…',
      server: 'Server',
      serverHelp:
        'The Plex servers this profile reaches. Polyfin reaches the one chosen at the addresses Plex gives for it: the public ones, and those on the local network when an administrator imports.',
      privateNetwork:
        'This server did not answer at a public address, and its other addresses are on a local network. Only administrators can import from such a server: ask one of them to run the import.',
      owned: (name: string) => `${name} (yours)`,
      noServers: 'This profile reaches no Plex server.',
      watchlist: 'Watchlist to my Watchlist',
      watchlistHelp:
        'The movies and shows of your Plex Watchlist go to your Watchlist playlist in Polyfin, a series as its aired episodes. Only what you have not watched yet is added.',
      cancel: 'Cancel',
    },
    /** My account › Import from another server, with Letterboxd's export file. */
    letterboxd: {
      option: 'Letterboxd (export file)',
      help: 'In Letterboxd, open Settings › Import & Export and choose Export your data: Letterboxd gives a ZIP file. Choose it here as it is. Polyfin reads it in memory, and never keeps it.',
      watchedHelp:
        'The movies you watched are marked played, on the latest date your diary gives, as many times as it logs them. Each movie is searched by its name and year in the server’s metadata addons, and kept when they know exactly one movie of that name and year.',
      noSearch:
        'No metadata addon of this server searches movies: no movie of the export can be found. Ask an administrator to add one.',
      /** The same, to an administrator, who adds addons themselves. */
      noSearchAdministrator:
        'No metadata addon of this server searches movies: no movie of the export can be found. Add one under Content › Sources.',
      file: 'Export file',
      fileHelp: 'The ZIP file Letterboxd gives, of 20 MB at most.',
      choose: 'Choose the file',
      chooseAnother: 'Choose another file',
      tooLarge: 'This file is larger than 20 MB: choose the ZIP file Letterboxd gives.',
      watchlist: 'Watchlist to my Watchlist',
      watchlistHelp:
        'The movies of your Letterboxd watchlist go to your Watchlist playlist in Jellyfin apps. Only those you have not started are added.',
      ratings: 'Ratings',
      ratingsHelp:
        'Your stars become your rating out of 10: 3.5 stars is 7. A rating you already have in Polyfin stays.',
      likes: 'Liked movies as favorites',
      likesHelp: 'The movies you liked on Letterboxd become your favorites.',
      /** The same, on an administrator's page importing into a user's account. */
      forUser: {
        watchedHelp:
          'The movies they watched are marked played, on the latest date their diary gives, as many times as it logs them. Each movie is searched by its name and year in the server’s metadata addons, and kept when they know exactly one movie of that name and year.',
        watchlist: 'Watchlist to their Watchlist',
        watchlistHelp:
          'The movies of their Letterboxd watchlist go to their Watchlist playlist in Jellyfin apps. Only those they have not started are added.',
        ratingsHelp:
          'Their stars become their rating out of 10: 3.5 stars is 7. A rating they already have in Polyfin stays.',
        likesHelp: 'The movies they liked on Letterboxd become their favorites.',
      },
      start: 'Import from Letterboxd',
      starting: 'Sending…',
      started: 'The import has started. You can leave this page: it goes on.',
      currentTitle: 'Import in progress',
      lastTitle: 'Last import',
      ownLastTitle: 'Your last import',
      from: 'From a Letterboxd export',
      startedLabel: 'Started',
      endedLabel: 'Ended',
      startedBy: (name: string) => `Started by ${name}`,
      states: { running: 'Running', done: 'Done', failed: 'Failed' },
      problem:
        'Polyfin ran into an error during the import: the server log tells more. What was imported is kept.',
      searching: (searched: number, movies: number) =>
        `Searching the movies: ${searched} of ${movies}.`,
      searchingLabel: 'Movies searched',
      summary: (movies: number, added: string) =>
        `${movies === 1 ? '1 movie' : `${movies} movies`}: ${added}.`,
      played: (count: number) => `${count} marked played`,
      addedToWatchlist: (count: number) => `${count} added to the Watchlist playlist`,
      rated: (count: number) => `${count} rated`,
      favorites: (count: number) => `${count} made favorites`,
      unmatchedHelp:
        'These movies were not imported. Each one is searched by its name and year, and kept only when the server’s metadata addons know exactly one movie of that name and year.',
      reasons: {
        not_found: 'Not found',
        ambiguous: 'Several movies of that name and year',
        search_failed: 'Search failed',
      },
    },
    appImport: {
      description:
        'Bring over what you watched in an app built on addons: the movies and episodes you played with their dates, your resume points, and the app’s library, which goes to your Watchlist playlist in Jellyfin apps, matched by IMDb, TMDB or Kitsu. They only add to what Polyfin already has, and nothing is written to the app.',
      app: 'App',
      apps: { nuvio: 'Nuvio', stremio: 'Stremio' },
      backend: 'Nuvio backend',
      backendHelp:
        'Leave it empty for Nuvio’s own. A self-hosted backend works too, at a public address, or on the local network when an administrator signs in.',
      backendPrivateNetwork:
        'This backend is on a local network address. Only administrators can sign in to such a backend.',
      email: 'Email',
      password: 'Password',
      passwordHelp:
        'Used to read the account only, and never kept. Polyfin signs in as Nuvio’s apps do, reads the account, then signs out, unless you stay connected.',
      signIn: 'Sign in to Nuvio',
      signingIn: 'Signing in…',
      chooseTitle: 'Choose what to import',
      chooseHelp: {
        nuvio:
          'Nuvio keeps a history for each profile: choose the one to import. Polyfin keeps what it read for a few minutes only.',
        stremio:
          'Stremio keeps a history for each profile, or one for the whole account without profiles: choose the one to import. Polyfin keeps what it read for a few minutes only.',
      },
      stayConnected: 'Stay connected',
      stayConnectedHelp: {
        nuvio: (every: string) =>
          `Polyfin keeps the session, never your password, and imports the profile you choose again ${every}. The session is encrypted when the server has a POLYFIN_SECRET_KEY, and stored as is otherwise. It only reads the account. You can disconnect at any time.`,
        stremio: (every: string) =>
          `Polyfin keeps the auth key, and for a profile with a PIN that profile’s session, never the PIN, and imports the profile you choose again ${every}. They are encrypted when the server has a POLYFIN_SECRET_KEY, and stored as is otherwise. It only reads the account. You can disconnect at any time. Stremio’s terms forbid extracting its data by automated means: reading your account ${every} makes that grey area more pronounced than a one-off import.`,
      },
      unencrypted:
        'This server has no secret key: a sign-in kept to stay connected would be stored unencrypted.',
      unencryptedAdministrator:
        'This server has no POLYFIN_SECRET_KEY: a sign-in kept to stay connected would be stored unencrypted. Set the key, then restart Polyfin, to encrypt it.',
      unencryptedDocs: 'Stored keys and tokens',
      staysConnected: (every: string) =>
        `You stay connected: this profile is imported again ${every}, the same way. Addons are installed now only.`,
      wholeAccount: 'The whole account',
      profile: 'Profile',
      profileNumber: (id: string) => `Profile ${id}`,
      profileCounts: (played: number, resumes: number, library: number) =>
        `${played} watched, ${resumes === 1 ? '1 resume point' : `${resumes} resume points`}, ${library} in the library.`,
      lockedProfile: (name: string) => `${name} (PIN)`,
      pin: 'PIN',
      pinHelp:
        'This profile asks for its PIN. Polyfin sends it to Stremio only, to open the profile, and never keeps it.',
      unlock: 'Open this profile',
      unlocking: 'Opening…',
      addons: 'Addons',
      addonsHelp:
        'Each addon ticked becomes one of the account’s own addons, under My sources. Its address may hold settings and keys: Polyfin never shows it whole.',
      addonsOff: 'Own addons are turned off for this account: the app’s addons are not offered.',
      addonsParental:
        'Parental control applies to this account: its own addons are kept but not used, so the app’s addons are not offered.',
      noAddons: 'This profile has no addon.',
      back: 'Sign in again',
      start: 'Import this profile',
      starting: 'Starting…',
      started: 'The import has started. You can leave this page: it goes on.',
      currentTitle: 'Import in progress',
      lastTitle: 'Last import',
      ownLastTitle: 'Your last import',
      from: (app: string, profile: string) =>
        profile === '' ? `From ${app}` : `From ${app}, profile ${profile}`,
      startedLabel: 'Started',
      endedLabel: 'Ended',
      startedBy: (name: string) => `Started by ${name}`,
      states: { running: 'Running', done: 'Done', failed: 'Failed' },
      problem:
        'Polyfin ran into an error during the import: the server log tells more. What was imported is kept.',
      read: (count: number) => (count === 1 ? '1 title read.' : `${count} titles read.`),
      counts: (read: number, played: number, resumed: number, watchlist: number) =>
        `${read === 1 ? '1 title read' : `${read} titles read`}: ${played} marked played, ${resumed === 1 ? '1 resume point' : `${resumed} resume points`}, ${watchlist} added to the Watchlist playlist.`,
      unmatchedHelp:
        'These titles were not imported: the app names them by an identifier Polyfin does not match, or no Polyfin title has it. For a series, the app may also tell the episodes watched by their place in a list of episodes that Polyfin’s addons list otherwise.',
      reasons: {
        other_identifier: 'Not an IMDb, TMDB, Kitsu or MyAnimeList identifier',
        not_found: 'Not in Polyfin',
        episode_list: 'Its episodes do not match Polyfin’s list: none was marked played',
      },
      addonInstalled: 'added',
      addonWaiting: 'waiting',
      addonProblems: {
        not_allowed: 'not added: own addons were turned off',
        exists: 'installed already',
        invalid_address: 'not added: not an addon’s address',
        private_network:
          'not added: on a local network, which only an administrator’s import reaches',
        unreachable: 'not added: the addon did not answer',
        invalid_manifest: 'not added: not an addon',
        internal: 'not added: Polyfin ran into an error',
      },
      stremio: {
        way: 'Sign in with',
        ways: { link: 'A link code', password: 'Email and password', key: 'An auth key' },
        linkHelp:
          'Polyfin asks Stremio for a code, as Stremio’s TV apps do. You approve it in a browser where you are signed in to Stremio: this works however your account signs in, Facebook and Apple included, and Polyfin never sees your password.',
        getCode: 'Get a link code',
        gettingCode: 'Asking Stremio…',
        codeLabel: 'Link code',
        approve:
          'Open the link in a browser where you are signed in to Stremio, check that it shows this code, and approve it.',
        openLink: 'Open the link',
        waiting:
          'Waiting for your approval. The code lasts 5 minutes; once you approve it, Polyfin reads the account, then signs out, unless you stay connected.',
        cancel: 'Cancel',
        email: 'Email',
        password: 'Password',
        passwordHelp:
          'Used to read the account only, and never kept. Polyfin signs in as Stremio’s apps do, reads the account, then signs out, unless you stay connected. An account made with Facebook or Apple has no password: use a link code.',
        signIn: 'Sign in to Stremio',
        signingIn: 'Signing in…',
        key: 'Auth key',
        keyHelp:
          'The key Stremio’s web app keeps once you sign in: in your browser’s console there, JSON.parse(localStorage.getItem("profile")).auth.key gives it. Used to read the account, and kept only if you stay connected. Polyfin never signs it out, which would sign your browser out.',
        readKey: 'Read the account',
        reading: 'Reading…',
      },
      connections: {
        title: 'Connected apps',
        help: (every: string) =>
          `Imported ${every}, the way they were first imported: the same profile, without their addons. Polyfin only reads them.`,
        connectedAs: 'Connected as ',
        connected: 'Connected',
        connectedOn: (date: string) => ` since ${date}`,
        connectedBy: (name: string) => ` by ${name}`,
        status: {
          connected: 'Connected',
          importing: 'Importing',
          paused: 'Paused',
          stopped: 'Sign in again',
        },
        never: 'Not imported yet.',
        lastImport: 'Last import ',
        colon: ': ',
        nextImport: 'Next import ',
        paused:
          'The server no longer lets users import their watch history: this connection is paused until it does.',
        stopped: (app: string) =>
          `${app} refused the sign-in Polyfin kept: nothing is imported until you sign in again below, with Stay connected ticked. Disconnecting forgets it.`,
        problems: {
          unreachable: (app: string) =>
            `${app} did not answer at the last import. The next one tries again.`,
          rate_limited: (app: string) =>
            `${app} asked Polyfin to wait at the last import. The next one tries again.`,
          unexpected: (app: string) =>
            `${app} answered the last import in a way this version of Polyfin does not read. The next one tries again.`,
          profile_missing: (app: string) =>
            `The profile imported is no longer in the ${app} account. Sign in again to choose another.`,
          profile_locked: (app: string) =>
            `The profile imported now asks for a PIN, or another one, in ${app}. Sign in again to choose it with its PIN.`,
          sign_in_refused: (app: string) => `${app} refused the sign-in Polyfin kept.`,
          internal: () =>
            'Polyfin ran into an error during the last import: the server log tells more. The next one tries again.',
        },
        importNow: 'Import now',
        importing: 'Importing…',
        disconnect: 'Disconnect',
        disconnectTitle: (app: string) => `Disconnect ${app}?`,
        disconnectBody: (app: string) =>
          `Polyfin stops importing this ${app} account and forgets what it kept to read it, after signing out the session it opened. An auth key you pasted is only forgotten. What was imported stays.`,
        disconnected: (app: string) => `${app} disconnected.`,
      },
    },
    sharedLinksHelp:
      'Share a movie or an episode with someone who has no account: they watch it in their browser through a link that expires, and count among your playbacks at once.',
    statisticsHelp:
      'What you watched on this server: hours, titles, apps and devices, and your recent playbacks.',
    notificationsHelp:
      'Where Polyfin tells you of new episodes of the series you follow, your recordings and playbacks, your connections that stop, your account’s blocks and its sign-ins on new devices, reminds you of the programmes you chose, and sends you your weekly summary and your month and year in review.',
    devicesHelp:
      'The apps signed in with your account. A device you sign out asks for your password the next time it opens.',
    passwordHelp: 'Changing your password signs out all your Jellyfin devices.',
    currentPassword: 'Current password',
    newPassword: 'New password',
    confirmPassword: 'Confirm new password',
    changePassword: 'Change password',
    changingPassword: 'Changing…',
    passwordChanged: 'Your password has been changed.',
    /** My account › Identity provider: the account's link to its owner's account there. */
    provider: {
      help: (name: string) =>
        `Once your account is linked to your account at ${name}, “Sign in with ${name}” opens it, in this admin app and in the web player.`,
      linked: 'Linked',
      notLinked: 'Not linked',
      link: (name: string) => `Link with ${name}`,
      otherAddress: 'A link starts at the server’s public address. Open this page there:',
      taken:
        'The link was not made: your account at the provider is linked to another account here, or this account is linked to someone else.',
    },
    /** My account › Two-step sign-in, and its steps at sign-in. */
    twoStep: {
      help: 'After your password, this admin app asks for a code from an authenticator app on your phone. Jellyfin apps cannot ask for one: once it is on, they sign in with Quick Connect, which you approve here, and your password alone no longer signs in to them. The apps and browsers signed in already stay signed in.',
      off: 'Off',
      on: 'On',
      offText: 'Your password alone signs you in.',
      onText: 'You sign in with your password, then a code from your authenticator app.',
      required:
        'Administrators must use two-step sign-in on this server. Turn it on now, or you will be asked to at your next sign-in.',
      requiredOn: 'Administrators must use two-step sign-in on this server: it stays on.',
      unreadable:
        'POLYFIN_SECRET_KEY can no longer read the key of your authenticator app, as after a restore under another key: only your recovery codes sign you in. Turn two-step sign-in off with your password, then on again.',
      turnOn: 'Turn on',
      starting: 'Preparing…',
      scan: 'Scan this QR code with your authenticator app, or enter the key by hand. Polyfin made the code itself: the key goes nowhere else.',
      qrLabel: 'QR code of the key, for your authenticator app',
      key: 'Key',
      openInApp: 'Open in an authenticator app on this device',
      code: 'Code from the app',
      codeHelp: 'The 6-digit code the app shows for Polyfin. It changes every 30 seconds.',
      confirm: 'Turn on',
      confirming: 'Checking…',
      turnedOn: 'Two-step sign-in is on.',
      recoveryTitle: 'Your recovery codes',
      recoveryHelp:
        'Each code signs you in once, in place of a code from your app, should you lose your phone. Keep them somewhere safe, such as a password manager: they are shown only now.',
      copy: 'Copy the codes',
      copied: 'The codes are copied.',
      copyFailed: 'The codes could not be copied: select them and copy them by hand.',
      saved: 'I saved them',
      codesLeft: (n: number) => (n === 1 ? '1 recovery code left' : `${n} recovery codes left`),
      newCodes: 'New recovery codes',
      newCodesTitle: 'Make new recovery codes?',
      newCodesText: 'The new codes void the former ones.',
      making: 'Making…',
      turnOff: 'Turn off',
      turnOffTitle: 'Turn two-step sign-in off?',
      turnOffText: 'Your password alone then signs you in, here and in Jellyfin apps.',
      turningOff: 'Turning off…',
      turnedOff: 'Two-step sign-in is off.',
      confirmWith: 'Confirm with',
      withCode: 'A code',
      withPassword: 'My password',
      codeOrRecovery: 'Code from the app, or a recovery code',
      password: 'Password',
    },
    tracking: {
      title: 'Tracking',
      description:
        'Connect the services that keep track of what you watch and listen to. Polyfin tells each connected service the movies and episodes you watch, or the songs you play, in your Jellyfin apps.',
      loading: 'Loading tracking services…',
      status: {
        connected: 'Connected',
        notConnected: 'Not connected',
        waiting: 'Waiting for the code',
        waitingSignIn: 'Waiting for you',
        reconnect: 'Needs connecting again',
        unreachable: 'Retrying',
        appRefused: 'App refused',
      },
      /** To an administrator: the services the server has no app for, which members do not see. */
      notSetUp: (names: string, count: number) =>
        count === 1
          ? `${names} is not set up on this server yet: add its app in the settings to connect it here.`
          : `${names} are not set up on this server yet: add their apps in the settings to connect them here.`,
      openSettings: 'Open Settings › Tracking',
      setUpApp: (name: string) => `Set up the ${name} app`,
      codeIntro: (name: string) =>
        `Connect your ${name} account: Polyfin gives you a code to enter on the ${name} site.`,
      keyIntro: (name: string) => `Connect your ${name} account with your ${name} API key.`,
      signInIntro: (name: string) =>
        `Connect your ${name} account: sign in on the ${name} site and allow Polyfin to scrobble the songs you play.`,
      tokenIntro: (name: string) =>
        `Connect your ${name} account with your ${name} user token, to have the songs you play scrobbled.`,
      keyLabel: (name: string) => `${name} API key`,
      tokenLabel: (name: string) => `${name} user token`,
      savedKeyHelp: 'Only you can show it. To use another key, disconnect, then connect again.',
      keyHelp: {
        mdblist: 'Find it on mdblist.com, in Preferences, under API key.',
        publicmetadb: 'Find it in your PublicMetaDB account.',
        listenbrainz: 'Find it on listenbrainz.org, in your settings, under User token.',
      },
      connect: 'Connect',
      connecting: 'Connecting…',
      checking: 'Checking the key…',
      reconnect: 'Connect again',
      newCode: 'Get a new code',
      signInAgain: 'Start again',
      enterCode: (site: string) => `Go to ${site}, sign in, and enter this code:`,
      codeLabel: 'Code to enter',
      openSite: (site: string) => `Open ${site}`,
      waiting: 'This page updates by itself once you have entered it.',
      expires: (when: string) => `The code expires ${when}.`,
      codeEnded:
        'The code expired or was refused before it was entered. Get a new code to try again.',
      signInStep: (site: string) =>
        `Go to ${site}, sign in if asked, and allow Polyfin to use your account.`,
      signInWaiting: 'This page updates by itself once you have allowed it.',
      signInExpires: (when: string) => `This request expires ${when}.`,
      signInEnded: 'Polyfin was not allowed in time, or was refused. Start again to try once more.',
      pinIntro: (name: string) =>
        `Connect your ${name} lists: allow Polyfin on the ${name} site, then paste here the code it shows you.`,
      redirectIntro: (name: string) =>
        `Connect your ${name} list: allow Polyfin on the ${name} site, which brings you back here.`,
      pinStep: (site: string) =>
        `Go to ${site}, sign in if asked, allow Polyfin, then copy the code it shows you here.`,
      redirectStep: (site: string) =>
        `Go to ${site}, sign in if asked, and allow Polyfin: it brings you back here once done.`,
      codeField: (name: string) => `${name} code`,
      codeFieldHelp: (name: string) => `The code ${name} shows once you allow Polyfin.`,
      addressField: 'Address or code',
      addressFieldHelp: (name: string) =>
        `If your browser could not open the page ${name} sent it to, copy that page’s address from the address bar here.`,
      pasteEnded: 'This request expired before Polyfin was allowed. Start again to try once more.',
      invalidCode: (name: string) =>
        `${name} did not accept this code, or it is for an earlier request. Start again to get a new one.`,
      tokenExpires: (date: string) => `, until ${date}`,
      returning: (name: string) => `Connecting your ${name} account…`,
      connectedAs: 'Connected as ',
      connectedWithKey: 'Connected with your API key',
      connected: 'Connected',
      connectedOn: (date: string) => ` on ${date}`,
      lastSent: ', last sent ',
      nothingSent: ', nothing sent yet',
      connectedToast: (name: string) => `${name} connected.`,
      disconnectedToast: (name: string) => `${name} disconnected.`,
      problemReconnect: (name: string) =>
        `${name} no longer accepts this connection, so nothing is sent to it. Connect again to start sending what you watch.`,
      problemUnreachable: (name: string) =>
        `${name} could not be reached lately. Polyfin keeps trying, and sends what you watched once it answers.`,
      disconnect: 'Disconnect',
      disconnectTitle: (name: string) => `Disconnect ${name}?`,
      disconnectBody: (name: string) =>
        `Polyfin stops telling it what you watch. What it already has stays on ${name}.`,
      invalidKey: (name: string) =>
        `${name} did not accept this key. Copy it again from your ${name} account.`,
      invalidToken: (name: string) =>
        `${name} did not accept this token. Copy it again from your ${name} settings.`,
      serviceUnreachable: (name: string) =>
        `${name} could not be reached. Try again in a few minutes.`,
      notAvailable: (name: string) =>
        `${name} is not set up on this server: an administrator has to add the ${name} app first.`,
      appRefused: (name: string) =>
        `${name} refused this server’s app. An administrator has to check its credentials under Settings › Tracking.`,
      traktCodeEnded:
        'The code expired, or Trakt refused it. If Trakt refused your sign-in, check two things: an administrator has added your Trakt username to this server’s Trakt app, under Members; and, on a free Trakt account, no other app is connected, as Trakt allows only one (disconnect it on Trakt under Settings › Connected apps, or use Trakt VIP). Then get a new code.',
      traktAppRefused:
        'Trakt refused this sign-in. Check that an administrator added your Trakt username to this server’s Trakt app, under Members, and that your free Trakt account has no other app connected, as Trakt allows only one. If neither applies, an administrator has to check the app’s credentials under Settings › Tracking.',
      history: {
        toggle: (name: string) => `Import my ${name} history`,
        toggleHelp: (name: string, every: string) =>
          `Marks played in Polyfin what you watched on ${name}, and picks up where you stopped, so Continue Watching and Next Up match. Imported ${every}; nothing is sent back to ${name}.`,
        listsToggle: (name: string) => `Import my ${name} lists`,
        listsToggleHelp: (name: string, every: string) =>
          `Marks played in Polyfin the episodes your ${name} lists count watched: up to each entry’s progress for Watching, On hold and Dropped, all of them for Completed. Imported ${every}; it only adds.`,
        listCounts: (played: number, unmapped: number) =>
          `${played === 1 ? '1 title' : `${played} titles`} marked played, ${unmapped === 1 ? '1 title' : `${unmapped} titles`} not found in Polyfin.`,
        importNow: 'Import now',
        importing: 'Importing…',
        importingStatus: 'Importing your history…',
        never: 'Not imported yet.',
        lastImport: 'Last import',
        colon: ': ',
        nextImport: 'Next import',
        counts: (played: number, resumed: number, unmapped: number) =>
          `${played === 1 ? '1 title' : `${played} titles`} marked played, ${resumed === 1 ? '1 resume point' : `${resumed} resume points`}, ${unmapped === 1 ? '1 title' : `${unmapped} titles`} not found in Polyfin.`,
        problem: {
          reconnect: (name: string) =>
            `${name} refused the connection during the last import. Connect again to import your history.`,
          unreachable: (name: string) =>
            `${name} could not be read whole during the last import. What was read was imported; the next import tries again.`,
          rate_limited: (name: string) =>
            `${name} asked Polyfin to wait during the last import. What was read was imported; the next import tries again.`,
        },
        watchlist: {
          lists: {
            trakt: 'watchlist',
            mdblist: 'watchlist',
            simkl: 'Plan to Watch list',
            anilist: 'Plan to Watch list',
            myanimelist: 'Plan to Watch list',
            publicmetadb: 'Watchlist',
          },
          toggle: (name: string, list: string) => `Import my ${name} ${list}`,
          toggleHelp: (name: string, list: string) =>
            `Puts the movies and series of your ${name} ${list} in your Watchlist playlist in Jellyfin apps, with each import, a series as its aired episodes. Only what you have not watched yet is added. What you started stays. A title ${name} no longer lists leaves it, unless you started it or added it yourself. Nothing is sent back to ${name}.`,
          syncToggle: (name: string, list: string) => `Sync my ${name} ${list}`,
          syncHelp: (name: string, list: string) =>
            `Puts the movies and series of your ${name} ${list} in your Watchlist playlist in Jellyfin apps, with each import, a series as its aired episodes. From when you turn this on, the movies and series you add to or take off your Watchlist playlist yourself are sent to it. A series leaves it only once none of its episodes is left. Moving entries, watching a title or deleting the playlist changes nothing there.`,
          simklNote:
            'A title Simkl lists as watching, completed, on hold or dropped is left as it is.',
          full: (name: string) =>
            `${name} refused the last title sent: your ${name} watchlist is full. Make room there; this clears once a change goes through.`,
          counts: (added: number, unmapped: number) =>
            `${added} added to the Watchlist playlist, ${unmapped === 1 ? '1 title' : `${unmapped} titles`} not found in Polyfin.`,
          added: (added: number) => `${added} added to the Watchlist playlist.`,
        },
        ratings: {
          toggle: 'Sync my ratings',
          toggleHelp: (name: string) =>
            `Sends the ratings you give movies and series to ${name} as your scores, and gives your unrated titles your ${name} scores with each import. A series ${name} splits into several entries is skipped.`,
          counts: (rated: number, skipped: number) =>
            `${rated === 1 ? '1 title' : `${rated} titles`} rated, ${skipped === 1 ? '1 rating' : `${skipped} ratings`} skipped.`,
        },
      },
    },
  },
  /** My account › Shared links, and the Shared links of a user's page. */
  shareLinks: {
    share: 'Share a title',
    off: 'You cannot make share links now: an administrator turned them off for this server or for your account. Links still active do not play meanwhile.',
    empty: 'No shared link',
    emptyHelp:
      'Share a title gives a movie or an episode through a link. In the web player, a movie’s or an episode’s page has Share too.',
    userEmpty: 'This user has no shared link.',
    expiresLabel: 'Expires',
    expiredLabel: 'Expired',
    revokedLabel: 'Revoked',
    plays: (count: number) => (count === 1 ? '1 play' : `${count} plays`),
    viewers: (count: number) => (count === 1 ? '1 viewer at once' : `${count} viewers at once`),
    states: { active: 'Active', expired: 'Expired', revoked: 'Revoked' },
    revoke: 'Revoke',
    revokeLabel: (title: string) => `Revoke the link to ${title}`,
    revokeTitle: 'Revoke this shared link?',
    revokeConfirm:
      'The link stops working at once, and whoever watches through it stops within seconds.',
    revoking: 'Revoking…',
    revoked: 'The shared link is revoked.',
    search: 'Search your libraries',
    searchHelp: 'A movie, or a series to pick one of its episodes.',
    searchButton: 'Search',
    searching: 'Searching…',
    noTitles: 'No movie or series found.',
    titlesFound: (term: string) => `Titles found for ${term}`,
    pickTitle: (name: string, details: string) => `Share ${name}, ${details}`,
    episodesOf: (series: string) => `Episodes of ${series}`,
    noEpisodes: 'This series has no episode you can share.',
    back: 'Back to the results',
    chosen: 'Title',
    change: 'Change',
    expires: 'Expires after',
    expiresHelp: 'Nobody can open the link after that. You can revoke it sooner.',
    after: (hours: number) =>
      hours === 1 ? '1 hour' : hours === 24 ? '1 day' : `${hours / 24} days`,
    viewersLabel: 'Viewers at once',
    viewersHelp:
      'How many people may watch through the link at the same time. Each counts as one of your playbacks at once.',
    submit: 'Create link',
    creating: 'Creating…',
    createdTitle: 'Link created',
    createdNotice: (title: string) =>
      `Anyone with this link can watch ${title} in a browser, without an account, until it expires. Copy it now: it is shown this once.`,
    copy: 'Copy the link',
    copied: 'Link copied.',
    copyFailed: 'The link could not be copied. Select it and copy it by hand.',
    done: 'Done',
  },
  resetPreferences: {
    button: 'Reset my preferences',
    title: 'Reset your preferences?',
    help: 'What you chose yourself goes back to the server’s defaults:',
    metadataLanguage: 'Metadata language: The server’s',
    webTheme: 'Web player theme: The server’s, unless your administrator chose yours',
    audioRegion: 'Audio region: None',
    homeRows: 'Home rows: every row is shown again',
    nextUpWithResume: 'Remove from Continue Watching: leaves Next Up as it is',
    onNowFavoritesOnly:
      'Favorite channels only: off, On Now lists every channel, your favorites first',
    trackChoices: 'Track choices: forgotten for every series and movie',
    appPreferences:
      'The preferences Jellyfin apps saved in your account: audio and subtitle languages and mode, home screen and display preferences',
    browserSettings:
      'The web player’s settings kept in each browser, such as its display theme, custom CSS, screensaver and backdrops: forgotten the next time the web player loads there',
    kept: 'What you watched, your favorites, your resume points, your connections and imports stay.',
    confirm: 'Reset',
    resetting: 'Resetting…',
    done: 'Your preferences have been reset.',
  },
  /** The titles an import did not find, kept for each source, and their links to IMDb or TMDB. */
  importTitles: {
    notFound: (count: number) => (count === 1 ? '1 title not found' : `${count} titles not found`),
    linkedCount: (count: number) => (count === 1 ? '1 title linked' : `${count} titles linked`),
    title: (source: string) => `Titles not found: ${source}`,
    help: 'Link one to its title on IMDb or TMDB: what it would import is added at once, and again at each later import.',
    none: 'No title is left in this list.',
    /** Why a tracking service's title was not found. */
    trackerReasons: {
      not_found: 'Not in Polyfin',
      not_mapped: 'Not identified by Polyfin',
    },
    morePlaces: (count: number) => `and ${count} more`,
    fieldLabel: (title: string) => `Link ${title} to`,
    fieldHint: 'An IMDb or TMDB id, or the title’s address on IMDb or TMDB',
    placeholder: 'tt1234567, tmdb:123…',
    link: 'Link',
    linkedTo: (title: string, by: string | null) =>
      by === null ? `Linked to ${title}.` : `Linked to ${title} by ${by}.`,
    marksStay: 'Removing the link stops it at later imports. Marks already set stay.',
    unlink: 'Remove the link',
    linked: (title: string, target: string) => `${title} is linked to ${target}.`,
    unlinked: (title: string) => `The link of ${title} is removed. Marks already set stay.`,
    errors: {
      invalid_target:
        'Enter an IMDb id (tt…), a TMDB id, or the address of a title on IMDb or TMDB.',
      kind_mismatch:
        'This title is of another kind: link a movie to a movie, and a series or an episode to a series.',
      target_not_found: 'No title has this TMDB id.',
    },
    /** The section of a user's page, for an administrator. */
    sectionTitle: 'Titles not found',
    sectionHelp:
      'The titles this user’s imports did not find, by import. Link one to its title on IMDb or TMDB: it applies at once, and again at later imports.',
    sectionNone: 'Their imports found every title.',
  },
}

export default account
