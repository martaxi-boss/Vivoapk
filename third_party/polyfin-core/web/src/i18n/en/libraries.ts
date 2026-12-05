/** Libraries: which catalogs become libraries, and in which order. */
const libraries = {
  libraries: {
    title: 'Libraries',
    description:
      'Choose which catalogs of the server’s addons appear as libraries in Jellyfin apps, for every user.',
    shownTitle: 'Shown in Jellyfin apps',
    shownHelp:
      'Libraries appear in this order. Leave a name empty to use the catalog name. Libraries that share a name get their type added in apps, for example “Popular (Movies)”.',
    shownHelpMine:
      'Libraries appear in this order, after the server’s libraries if you use them. Leave a name empty to use the catalog name. Libraries that share a name get their type added in apps, for example “Popular (Movies)”.',
    defaultHelp:
      'When an addon is installed, its collection catalogs become libraries: each one shows its collections (for example genres or decades), which open on their movies and series. An addon without collections gets its movie, series and TV catalogs as libraries. Polyfin does this only until the server has 20 libraries in all, counting those of every addon but TV catalogs, which always become libraries. A catalog an addon adds later never becomes one on its own: a new TV catalog is marked new under Available catalogs. This is only a starting point: enable as many catalogs as you like. Each library adds a row to the home screen of Jellyfin apps, except TV catalogs, whose channels appear in Live TV.',
    manyWarning: 'More than 20 libraries can make the home screen of Jellyfin apps heavy.',
    noAddons: 'Add a source first: its catalogs will be listed here.',
    noCatalogsYet:
      'No source has a catalog yet: catalogs will be listed here as sources bring them.',
    shownEmpty: 'No library: Jellyfin apps show nothing from these addons.',
    name: 'Name in apps',
    nameHelp: 'Leave it empty to use the catalog name.',
    options: 'Options',
    optionsLabel: (name: string) => `Options of ${name}`,
    appName: (name: string) => `Shown in apps as “${name}”.`,
    liveTv: 'Its channels appear in Live TV in Jellyfin apps.',
    iptvVod: 'From an IPTV source.',
    iptvVodLink: 'Its import options',
    addonOff: 'Addon turned off',
    missing: 'No longer available',
    hideInMenus: 'Hide from the web player’s top bar',
    hideInMenusHelp:
      'It keeps its row on the home screen. The web player’s side menu leaves it out too; other Jellyfin apps still list it. Applies the next time the web player is loaded.',
    hiddenInMenus: 'Hidden from the top bar',
    skipLocal: 'Leave out the titles local folders hold',
    skipLocalHelp:
      'A movie or show that a local folder’s library lists, linked to the same identifier, shows only there. Its versions and watched state stay the same, and search finds it once. A user who does not see the folder’s library still finds it here.',
    skippedLocal: 'Without local folders’ titles',
    showAs: {
      label: 'Show as',
      choices: {
        home_videos: 'Home videos',
        listed: 'As listed',
        movies_and_shows: 'Movies and shows',
        shows: 'Shows',
        movies: 'Movies',
      },
      pill: {
        home_videos: 'Shown as home videos',
        listed: 'Shown as listed',
        movies_and_shows: 'Shown as movies and shows',
        shows: 'Shown as shows',
        movies: 'Shown as movies',
      },
      help: {
        home_videos:
          'Each title is a folder of its videos, or a single video, as in a home videos library. Apps that list only movies and shows leave the library out.',
        listed:
          'A movies or shows library, as the catalog’s type says: a title of the other kind counts in its total, but none of its tabs shows it.',
        titles:
          'For the Jellyfin apps that list only movies and shows: a title with several videos, or one numbered as an episode, becomes a show, its videos its episodes; a title without videos, or with one file, a movie. Titles the catalog types as movies or shows stay as they are. Played marks, resume points and favorites follow them when you save.',
        shows:
          'A shows library: apps fill its tabs with shows only, so the catalog’s movies count in its total but no tab shows them, and apps that copy libraries into their own take none of them. Search still finds them.',
        movies:
          'A movies library: apps fill its tabs with movies only, so the catalog’s shows count in its total but no tab shows them, and apps that copy libraries into their own take none of them. Search still finds them.',
        titlesMovies:
          'A movies library of the titles, so that most apps draw them as posters: a title without videos, or with one file, becomes a movie; a title with several videos, or one numbered as an episode, a show, which counts in the total but which no tab lists. Search still finds it. Suited to a catalog of movies: most apps then draw portrait cards, cropping square or wide images; the web player’s library grid keeps the posters’ shape. Played marks, resume points and favorites follow the titles when you save.',
        anime:
          'A library without a type: every app lists each title as the movie or show it is, with exact counts.',
        mixed:
          'A library without a type, as Jellyfin’s mixed movies and shows libraries: each title is listed as the movie or show it is, so its tabs also show a series a movie catalog lists, with exact counts. Played marks and favorites stay.',
      },
      undecided:
        'Polyfin shows it as movies and shows once it reads the catalog’s first page, if every title there is a movie or a show.',
    },
    removeLabel: (name: string) => `Remove ${name}`,
    moreActions: (name: string) => `More actions for ${name}`,
    userOrders: {
      help: 'A user who ordered the libraries in the web player’s Settings › Home keeps that order, until Apply this order to every user or their own Reset my preferences.',
      apply: 'Apply this order to every user',
      saveFirst: 'Save the list first: the order applied is the saved one.',
      title: 'Apply this order to every user?',
      counting: 'Counting the users with an order of their own…',
      none: 'Every user already follows this order: none ordered the libraries in the web player’s Settings › Home.',
      some: (count: number) =>
        `${count === 1 ? '1 user ordered' : `${count} users ordered`} the libraries in the web player’s Settings › Home. Their order is forgotten, and their apps list the libraries in this order, as saved; the web player within a minute. Their other settings stay.`,
      applied: (count: number) =>
        count === 0
          ? 'Every user follows this order.'
          : count === 1
            ? 'This order now applies to every user: 1 user’s own order was forgotten.'
            : `This order now applies to every user: ${count} users’ own orders were forgotten.`,
    },
    refresh: {
      start: 'Refresh descriptions',
      stop: 'Stop refreshing',
      queued: 'Waiting to refresh its descriptions',
      running: (done: string, titles: string) => `Refreshing descriptions: ${done} of ${titles}`,
      done: (done: string, failed: number, figure: string) =>
        failed === 0
          ? `Descriptions refreshed: ${done}`
          : `Descriptions refreshed: ${done}, ${figure} not described`,
      stopped: (done: string, titles: string) => `Refresh stopped at ${done} of ${titles}`,
      failed: 'Its descriptions could not be refreshed',
      started: (name: string) => `${name}: its descriptions are read again, 30 a minute.`,
      progress: (name: string) => `Refresh of ${name}`,
    },
    removedLive: (name: string) => `${name} removed from the libraries.`,
    dragHandle: (name: string) => `Drag ${name}`,
    availableTitle: 'Available catalogs',
    availableHelp: 'Adding a catalog shows it as a library, at the end of the list above.',
    filter: 'Filter',
    filterPlaceholder: 'Catalog or addon name',
    type: 'Type',
    allTypes: 'All types',
    add: 'Add',
    newBadge: 'New',
    newCatalogs: (count: number, names: string) =>
      count === 1
        ? `New TV catalog: ${names}. Its addon added it after it was installed, and Polyfin does not add it on its own: add it to show its channels in Live TV. It is marked new until the libraries are saved.`
        : `New TV catalogs: ${names}. Their addons added them after they were installed, and Polyfin does not add them on its own: add them to show their channels in Live TV. They are marked new until the libraries are saved.`,
    newCatalogsAdd: (count: number): string => (count === 1 ? 'Add' : 'Add all'),
    newAddedLive: (count: number) => `${count} new TV catalogs added to the libraries.`,
    addLabel: (name: string) => `Add ${name}`,
    addedLive: (name: string, position: number) => `${name} added as library ${position}.`,
    notBrowsable: 'Unavailable',
    notBrowsableHelp: 'Needs a search or another value, so it cannot be a library.',
    availableEmpty: 'Every catalog is already shown.',
    noMatch: 'No catalog matches this filter.',
    saved: 'Libraries saved.',
    guideAfterSave: 'Save the libraries to add a programme guide to this catalog.',
    guideFetched: 'Last fetched',
    guideNever: 'Not fetched yet.',
    loading: 'Loading libraries…',
    listLabel: 'Libraries, in the order apps show them',
    shownEmptyTitle: 'No library yet',
    shownEmptyHow: 'Add catalogs from the list below: each one becomes a library.',
    noAddonsTitle: 'No catalog yet',
    addSource: 'Add a source',
    defaultTitle: 'How the first libraries are chosen',
    availableLabel: (addon: string) => `Catalogs of ${addon}`,
    music: {
      library: {
        music: 'Music library',
        audiobook: 'Books library',
        podcast: 'Music library',
      } as Record<string, string>,
      help: {
        music: 'Its items appear in the music view of Jellyfin apps.',
        audiobook: 'Its audiobooks appear in a books library of Jellyfin apps.',
        podcast: 'Its episodes appear in the music view of Jellyfin apps.',
      } as Record<string, string>,
    },
    image: {
      label: 'Image in apps',
      edit: (name: string, state: string) => `Image of ${name}: ${state}`,
      choices: {
        none: 'None',
        automatic: 'Automatic',
        generated: 'Generated',
        custom: 'Custom',
      },
      help: {
        none: 'Apps show this library without an image, as before.',
        automatic:
          'Polyfin takes it from the catalog: the backdrop of one of its first titles, else a poster.',
        generated:
          'Polyfin draws it from the posters of the catalog’s first titles, or of a collection library’s first collections, with the library’s name, once it has read them.',
        custom:
          'An image you upload, or one Polyfin downloads once from an address. Wide 16:9 images fit library tiles best. JPEG, PNG or WebP, at most 10 MB.',
      },
      parental: 'Users under parental control or blocking genres do not see it.',
      notFound: {
        automatic: 'Nothing found in this catalog for now, so apps show no image.',
        generated:
          'No poster read from this catalog yet, so apps show no image. Polyfin draws it once the library is opened in an app.',
      },
      noImage: 'No image',
      upload: 'Upload an image',
      uploadAnother: 'Upload another image',
      address: 'Or an image address',
      addressHelp: 'Polyfin downloads it once and keeps a copy.',
      useAddress: 'Use this address',
      remove: 'Remove the image',
      removeTitle: (name: string) => `Remove the image of ${name}?`,
      removeToNone: 'The uploaded image is deleted. Apps show this library without an image.',
      removeToAutomatic:
        'The uploaded image is deleted. Apps show the image found in the catalog instead.',
      removeToGenerated:
        'The uploaded image is deleted. Apps show the image Polyfin draws instead.',
      removeConfirm: 'Remove',
      saved: 'Image saved.',
      removed: 'Image removed.',
      atOnce: 'Image changes are saved at once.',
      afterSave: 'Save the libraries first, then choose this library’s image.',
      close: (name: string) => `Close the image of ${name}`,
    },
    narrow: {
      genre: 'Genre',
      allGenres: 'All genres',
      genreHelp: 'Shows only the titles of this genre.',
      maxItems: 'Maximum titles',
      maxHelp: (max: string, where: string) =>
        `Shows at most this many titles in the library, and as many in each of its collections, in place of the catalog limit in ${where}. From 1 to ${max}. Empty: that limit applies.`,
      maxHelpMine: (max: string) =>
        `Shows at most this many titles in the library, and as many in each of its collections, in place of the server’s limit. From 1 to ${max}. Empty: the server’s limit applies.`,
      maxRange: (max: string) => `Enter a whole number from 1 to ${max}, or leave it empty.`,
      maxBadge: (count: string) => `${count} max`,
    },
  },
  /** Smart lists: lists of titles made from rules, shown as libraries or collections. */
  smartLists: {
    title: 'Smart lists',
    help: 'Lists made from rules over the titles of the server’s catalogs, such as “French movies of the 1990s not watched yet”. Every user sees them, within the libraries they may see.',
    helpMine:
      'Lists made from rules over the titles of your catalogs, and of the server’s while you use them. Only you see them.',
    helpKept:
      'Kept but not used: your Jellyfin apps don’t show them, and they can’t be changed until your own sources are used again. You can delete them.',
    add: 'Add a smart list',
    emptyTitle: 'No smart list yet',
    emptyHow:
      'A smart list keeps the titles of the catalogs you choose that match its rules, and follows those catalogs as they change.',
    loading: 'Loading smart lists…',
    shownAsLibrary: 'Library',
    shownAsCollection: 'Collection',
    catalogCount: (count: number) => (count === 1 ? '1 catalog' : `${count} catalogs`),
    ruleCount: (count: number) => (count === 1 ? '1 rule' : `${count} rules`),
    maxBadge: (count: string) => `${count} max`,
    newTitle: 'New smart list',
    back: 'Libraries',
    backMine: 'My sources',
    lede: 'Choose the catalogs it draws from and the rules its titles match. The preview shows its titles as they stand now, before you save.',
    notFound: 'This smart list does not exist.',
    name: 'Name',
    nameHelp: 'The name Jellyfin apps show.',
    shownAs: 'Shown as',
    shownAsChoices: { library: 'A library', collection: 'A collection' },
    shownAsHelp: {
      library:
        'A library of its own in Jellyfin apps, with its row on the home screen: a movie or series library when all its catalogs are of one type.',
      collection:
        'A collection in the Collections view, beside those made by users. Apps cannot add or remove its titles.',
    },
    catalogs: 'Catalogs',
    catalogsHelp:
      'Its titles come from the catalogs of addons, local folders and network shares, and IPTV sources’ movies and series. An addon’s catalog is read up to its maximum: the library’s own when the catalog is one of your libraries, else Titles read per movie and series catalog. A folder’s or an IPTV source’s titles are read whole. Music is not offered.',
    sourceKinds: {
      addon: 'Addons',
      folder: 'Local folders and network shares',
      iptv: 'IPTV sources',
    } as Record<string, string>,
    catalogFilter: 'Filter catalogs',
    catalogFilterPlaceholder: 'Catalog or addon name',
    serverBadge: 'Server',
    noCatalogs: 'No catalog to draw from yet: add a source first.',
    noCatalogMatch: 'No catalog matches this filter.',
    catalogsGone:
      'The catalogs this list drew from are gone, removed with their addons or dropped by them. Choose others: it lists nothing until then.',
    rules: 'Rules',
    rulesHelp: 'Without rules, the list keeps every title of its catalogs.',
    exclude: 'Exclusions',
    excludeHelp:
      'Titles that match these rules are left out, whatever the rules above say. Without exclusions, none is.',
    excludeMatch: 'Leave out titles that match',
    match: 'Titles match',
    matchChoices: { all: 'All of the rules', any: 'Any of the rules' },
    groupMatch: 'This group matches',
    addRule: 'Add a rule',
    addGroup: 'Add a group',
    removeRule: 'Remove this rule',
    removeGroup: 'Remove this group',
    field: 'Looks at',
    fields: {
      genre: 'Genre',
      year: 'Year',
      rating: 'IMDb rating',
      language: 'Language',
      type: 'Movie or series',
      rank: 'Place in its catalog',
      state: 'Watch state',
      released: 'Release date',
      homeRelease: 'Home release',
      votes: 'IMDb votes',
      runtime: 'Runtime',
      contentRating: 'Content rating',
      person: 'Actor or director',
      studio: 'Studio or network',
      service: 'Streaming service',
      tag: 'Tag',
      country: 'Country',
      critics: 'Critics’ score (Rotten Tomatoes)',
      metacritic: 'Metacritic score',
      localFile: 'Has a local file',
    } as Record<string, string>,
    negation: 'Matches or not',
    is: 'is',
    isNot: 'is not',
    genre: 'Genre',
    from: 'From',
    to: 'To',
    language: 'Language',
    rankMax: 'Among its first',
    minutes: 'minutes',
    outOf100: 'out of 100',
    atMost: 'At most',
    releasedWhen: 'When',
    releasedWithin: { last: 'In the last', next: 'In the next' } as Record<string, string>,
    homeReleaseWithin: {
      released: 'Out in the last',
      upcoming: 'Coming in the next',
      both: 'Within',
    } as Record<string, string>,
    days: 'days',
    namePlaceholder: {
      person: 'Their name',
      studio: 'Its name',
      service: 'Its name',
      tag: 'The tag',
    } as Record<string, string>,
    types: { movie: 'A movie', series: 'A series' } as Record<string, string>,
    states: {
      played: 'Played',
      unplayed: 'Not played',
      started: 'Started, not finished',
      favorite: 'Favorite',
      watchlist: 'On the Watchlist',
    } as Record<string, string>,
    stateHelp:
      'Played, started, favorite and Watchlist rules follow what each user did: everyone sees their own list. A series is on the Watchlist while one of its episodes is.',
    describedHelp:
      'A title’s language and countries, and its runtime, content rating, people and release date when its catalog does not give them, come with its description, which Polyfin reads in the background: a title not yet described is left out until it is. A local folder’s or an IPTV source’s title is described by the addons that describe it; an IPTV title without an IMDb identifier has its listing alone. A title that lacks what a rule looks at matches neither the rule nor its opposite.',
    votesHelp:
      'IMDb votes come from MDBList, with the MDBList API key for ratings under Settings › Content, looked up in the background. Without that key, no title has votes.',
    criticsHelp:
      'Critics’ (Rotten Tomatoes) and Metacritic scores, from 0 to 100, come from MDBList, with the MDBList API key for ratings under Settings › Content, looked up in the background. Without that key, no title has them.',
    studioHelp:
      'Studios and networks come from TMDB, with the TMDB API key under Settings › Content, looked up in the background and kept: the list grows as they come. Without that key, only the studios an administrator set in a title’s metadata count.',
    serviceHelp:
      'Streaming services come from TMDB, with the TMDB API key under Settings › Content, for the rating country under Settings › General, subscriptions and free offers only, looked up in the background and kept: the list grows as they come. Without that key, no title has one.',
    tagHelp: 'Tags are those an administrator set in a title’s metadata.',
    localFileHelp:
      'A title has a local file when a local folder or network share holds one of it, whichever catalog lists it.',
    homeReleaseHelp:
      'A movie’s home release is its first digital or physical release, else 90 days after it came out in cinemas, as TMDB tells with the TMDB API key under Settings › Content, looked up in the background and kept: the list grows as they come. A series’ is its premiere date. With Wait for the digital release on, a movie not out yet is listed only by lists with a rule of upcoming titles.',
    sort: 'Sort',
    sorts: {
      catalog: 'As its catalogs list them, one of each in turn',
      premiere: 'Premiere date, latest first',
      latestEpisode: 'Latest episode aired, latest first',
      seasonPremiere: 'Latest season premiere, latest first',
      rating: 'IMDb rating, highest first',
      name: 'Name',
      random: 'At random, drawn again each day',
      datePlayed: 'Date played, latest first',
    } as Record<string, string>,
    episodeSortHelp:
      'Series come by their latest regular episode aired, or their latest season premiere, as their description tells, specials and episodes to come left out; movies by their premiere date. A series whose description is not read yet comes last until it is.',
    datePlayedHelp:
      'Each user sees the titles they played the latest first, a series by its latest episode played through, then the others as the catalogs list them. With a Played rule, it is their watch history.',
    maxItems: 'Maximum titles',
    maxHelp: (max: string) => `From 1 to ${max}. Empty: no maximum.`,
    create: 'Create the list',
    notCreated: 'Not created yet.',
    created: 'Smart list created.',
    saved: 'Smart list saved.',
    delete: 'Delete',
    deleteTitle: (name: string) => `Delete ${name}?`,
    deleteBody: 'Jellyfin apps no longer show it. Its titles stay in their catalogs.',
    deleteLabel: (name: string) => `Delete ${name}`,
    deleteKeptBody: 'It won’t come back with your own sources. Its titles stay in their catalogs.',
    deleted: 'Smart list deleted.',
    preview: 'Preview',
    previewHelp:
      'The titles the list shows you now. Each user sees it with their own played titles.',
    refresh: 'Refresh',
    listed: (count: string) => (count === '1' ? '1 title' : `${count} titles`),
    firstOf: (shown: string, listed: string) => `The first ${shown} of ${listed}.`,
    unknown: (count: string) =>
      count === '1'
        ? '1 title still waits for what its rules look at: its description, its ratings, its studios or its streaming services. The list grows as they come.'
        : `${count} titles still wait for what their rules look at: their description, their ratings, their studios or their streaming services. The list grows as they come.`,
    incomplete:
      'Some catalogs had not answered in time: the list shows what was read so far, and reads the rest.',
    previewEmpty: 'No title matches these rules for now.',
    previewNeedsCatalog: 'Choose at least one catalog to see the list.',
    previewLabel: 'Titles of the list',
    columns: {
      title: 'Title',
      type: 'Type',
      year: 'Year',
      rating: 'IMDb',
      genres: 'Genres',
      languages: 'Language',
    },
  },
  /** Episode orders: the order a series shows its seasons and episodes in, for every user. */
  episodeOrders: {
    title: 'Episode orders',
    help: 'A series shows its seasons and episodes as its addon numbers them, as aired. Show one in another order from TMDB, such as DVD, absolute or story arc, for every user, as the Display order of jellyfin-web’s metadata editor does. Its episodes keep their own season and number for playback, watch history and tracking.',
    loading: 'Loading episode orders…',
    emptyTitle: 'Every series shows as aired',
    emptyHow: 'Find a series below to show it in another order.',
    search: 'Find a series',
    searchPlaceholder: 'Series name',
    searchButton: 'Search',
    searching: 'Searching…',
    results: 'Series found',
    noSeries: 'No series matches this name.',
    editTitle: (name: string) => `Episode order of ${name}`,
    order: 'Order',
    orderHelp:
      'The episode groups TMDB gives this series. The parts of a group become its seasons.',
    aired: 'As aired',
    types: {
      originalAirDate: 'Original air date',
      absolute: 'Absolute',
      dvd: 'DVD',
      digital: 'Digital',
      storyArc: 'Story arc',
      production: 'Production',
      tv: 'TV',
    },
    counts: (seasons: number, episodes: number) =>
      `${seasons === 1 ? '1 season' : `${seasons} seasons`}, ${episodes === 1 ? '1 episode' : `${episodes} episodes`}`,
    lookup: {
      no_key: 'Add a TMDB key in Settings › Content to list this series’ orders.',
      unknown: 'TMDB does not know this series: it shows as aired.',
      failed: 'TMDB could not be reached to list this series’ orders. Try again in a moment.',
    },
    specials: 'Specials',
    specialsHelp:
      'Where season 0 shows among the seasons. Hidden specials still play from Continue Watching or a link.',
    specialsFirst: 'First',
    specialsLast: 'Last',
    specialsHidden: 'Hidden',
    specialsSummary: { last: 'Specials last', hidden: 'Specials hidden' },
    saved: (name: string) => `${name}: episode order saved.`,
  },
  collections: {
    title: 'Collections',
    help: 'The server’s collections, which every user sees. Users who may manage collections also make and change them from their Jellyfin apps. A collection can hold titles and other collections.',
    loading: 'Loading collections…',
    emptyTitle: 'No collection',
    emptyHow: 'A collection gathers movies, series and other collections under one name.',
    add: 'Add a collection',
    newTitle: 'New collection',
    name: 'Name',
    nameHelp: 'The name Jellyfin apps show.',
    create: 'Create',
    created: (name: string) => `Collection “${name}” created.`,
    entryCount: (n: number) => (n === 1 ? '1 entry' : `${n} entries`),
    collectionCount: (n: number) => (n === 1 ? '1 collection' : `${n} collections`),
    back: 'Libraries',
    notFound: 'This collection no longer exists.',
    saved: 'Collection saved.',
    displayOrder: 'Display order',
    displayOrders: { premiere: 'Release date', chosen: 'Chosen order' },
    displayOrderHelp: {
      premiere: 'Jellyfin apps, home rows and channels list the entries by release date.',
      chosen: 'Jellyfin apps, home rows and channels list the entries in the order below.',
    },
    delete: 'Delete',
    deleteTitle: (name: string) => `Delete “${name}”?`,
    deleteBody: 'Its titles stay in the library. It also leaves every collection that holds it.',
    deleted: 'Collection deleted.',
    entries: 'Entries',
    entriesEmptyTitle: 'Nothing in this collection yet',
    entriesEmptyHow: 'Add movies, series or other collections below.',
    premiereNote:
      'Apps list this collection by release date. The order here applies once the display order is “Chosen order”.',
    dragHandle: (name: string) => `Drag to move ${name}`,
    removeLabel: (name: string) => `Remove ${name} from the collection`,
    removed: (name: string) => `${name} removed.`,
    kinds: {
      movie: 'Movie',
      series: 'Series',
      season: 'Season',
      episode: 'Episode',
      video: 'Video',
      folder: 'Folder',
      channel: 'Channel',
      smartList: 'Smart list',
      addonCollection: 'Addon collection',
    },
    collectionMeta: (n: number) => `Collection · ${n === 1 ? '1 entry' : `${n} entries`}`,
    missing: 'Title no longer available',
    heldBy: 'Held by',
    heldByHelp: 'The collections that hold this one.',
    addTitle: 'Add entries',
    search: 'Search',
    searchPlaceholder: 'A movie, a series or a collection',
    searchButton: 'Search',
    searching: 'Searching…',
    searchHint:
      'Search to find movies, series, videos and channels to add, as the web player’s search finds them.',
    titlesGroup: 'Titles',
    collectionsGroup: 'Collections',
    noTitles: 'Nothing matches this search.',
    noCollections: 'No other collection.',
    addLabel: (name: string) => `Add ${name}`,
    addedBadge: 'Added',
    added: (name: string) => `${name} added.`,
    refusals: {
      self: 'This collection itself',
      holds: 'Holds this collection',
      tooDeep: 'Would nest more than four levels',
    },
    errors: {
      invalid_name: 'Give a name of 1 to 500 characters.',
      collection_cycle: 'That collection holds this one: adding it would make a loop.',
      collection_too_deep: 'Collections can nest four levels deep at most.',
      entries_changed: 'The entries changed meanwhile: they are shown as they are now. Try again.',
      unknown_entry: 'This title or collection no longer exists.',
    },
  },
}

export default libraries
