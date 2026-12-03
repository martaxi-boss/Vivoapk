import type en from '../en/sources'

const sources: typeof en = {
  sources: {
    title: 'Sources',
    add: 'Ajouter une source',
    listLabel: 'Sources',
    listNote: 'Les sources personnelles des membres ne servent qu’à leur propriétaire.',
    loading: 'Chargement des sources',
    kindFilter: 'Filtrer par type',
    all: 'Toutes',
    kinds: { stremio: 'Stremio', eclipse: 'Eclipse', iptv: 'IPTV', local: 'Dossiers' },
    owner: 'Propriétaire',
    everyOwner: 'Tous les propriétaires',
    server: 'Le serveur',
    search: 'Rechercher dans les sources',
    searchPlaceholder: 'Rechercher par nom',
    clearFilters: 'Effacer les filtres',
    emptyTitle: 'Aucune source pour l’instant',
    emptyShared:
      'Ajoutez un addon Stremio, un addon Eclipse, une source IPTV ou un dossier local\u202f: il servira à tous les utilisateurs de ce serveur.',
    emptyMine:
      'Ajoutez un addon Stremio, un addon Eclipse ou une source IPTV\u202f: il ne servira qu’à vous, après ceux du serveur.',
    noMatchTitle: 'Aucune source ne correspond',
    noMatch: 'Changez le type, le propriétaire ou la recherche.',
    tag: {
      stremio: 'Stremio',
      eclipse: 'Eclipse',
      m3u: 'M3U',
      xtream: 'Xtream',
      hdhomerun: 'HDHomeRun',
      local: 'Dossier',
    },
    kindName: {
      stremio: 'Addon Stremio',
      eclipse: 'Addon Eclipse',
      m3u: 'Playlist M3U',
      xtream: 'Compte Xtream Codes',
      hdhomerun: 'Tuner HDHomeRun',
      local: 'Dossier local',
    },
    ownedBy: (name: string) => `Source de ${name}`,
    yours: 'Votre propre source',
    active: 'Active',
    off: 'Désactivée',
    failed: 'Échec du téléchargement',
    channelsShown: (count: string) => `${count} chaînes affichées`,
    notDownloaded: 'Pas encore téléchargée',
    moreActions: (name: string) => `Plus d’actions pour ${name}`,
    enabled: 'Activée',
    enabledLabel: (name: string) => `Activée\u202f: ${name}`,
    forWhom: 'Pour qui',
    descriptions: 'Descriptions',
    enabledHelp:
      'Désactiver une source masque ses bibliothèques dans les applications Jellyfin sans les perdre.',
    order: 'Ordre',
    position: (position: number, count: number) => `${position} sur ${count}`,
    orderHelpShared:
      'Les descriptions, les sous-titres et les résultats de recherche suivent cet ordre, parmi les sources du serveur\u202f; les sources personnelles des membres viennent après.',
    orderHelpMine:
      'Les descriptions, les sous-titres et les résultats de recherche suivent cet ordre parmi vos sources, après celles du serveur.',
    versionOrderLink: 'L’ordre des versions se règle dans Paramètres › Choix des versions.',
    problemsTitle: 'À régler',
    inOrderTitle: 'Dans leur ordre',
    moved: (name: string, position: number, count: number) =>
      `${name} est maintenant en position ${position} sur ${count}.`,
    description: 'Description',
    details: 'Détails',
    manifestUrl: 'Adresse du manifeste',
    address: 'Adresse',
    network: 'Réseau',
    networks: {
      local: 'Local. Ce que la source désigne peut aussi se trouver sur le réseau local.',
      public:
        'Internet. Ce que la source désigne sur le réseau local est refusé\u202f: pour l’autoriser, ajoutez-la par son adresse sur le réseau local.',
    },
    version: 'Version',
    provides: 'Fournit',
    types: 'Types',
    catalogs: 'Catalogues',
    catalogCount: (count: number) => (count <= 1 ? `${count} catalogue` : `${count} catalogues`),
    lastRefresh: 'Dernière actualisation',
    channels: 'Chaînes',
    notImported: 'Non importées',
    shownOf: (shown: string, total: string) => `${shown} affichées sur ${total}`,
    vod: 'Films et séries',
    vodShort: (movies: string, series: string) => `${movies} films et ${series} séries importés`,
    lastFetch: 'Dernier téléchargement',
    nextFetch: 'Prochain téléchargement',
    never: 'Jamais',
    openSource: 'Ouvrir la source',
    iptvHint:
      'Ce qu’il faut importer, les catégories, chaînes, numéros et guides se règlent sur la page de la source.',
    refresh: 'Actualiser',
    refreshLabel: (name: string) => `Actualiser ${name}`,
    refreshed: (name: string) => `${name}\u202f: le manifeste a été téléchargé à nouveau.`,
    refreshedList: (name: string) => `${name}\u202f: la liste a été téléchargée à nouveau.`,
    refreshAll: 'Tout actualiser',
    refreshAllTitle: (name: string) => `Tout actualiser pour ${name}\u202f?`,
    refreshAllBody:
      'Son manifeste est téléchargé à nouveau. Ses pages de catalogue, ses descriptions et ses listes de versions sont redemandées au fur et à mesure des besoins, pas toutes d’un coup, et ses bibliothèques gardent leurs réglages.',
    refreshedAll: (name: string) =>
      `${name}\u202f: le manifeste a été téléchargé à nouveau, et le reste sera redemandé au fur et à mesure des besoins.`,
    replace: 'Remplacer l’adresse',
    newManifestUrl: 'Nouvelle adresse du manifeste',
    savedManifest: (shown: string) =>
      `L’adresse actuelle, ${shown}, est gardée tant que vous ne la remplacez pas.`,
    replaceHint:
      'À utiliser après avoir reconfiguré l’addon sur sa page de configuration. Ses bibliothèques sont conservées, et ses listes de versions sont oubliées, pour que chaque titre lui redemande.',
    replaceSubmit: 'Remplacer',
    replaced: 'L’adresse du manifeste a été remplacée.',
    configure: 'Configurer',
    configureLabel: (name: string) => `Configurer ${name}`,
    configureHelp: 'Ouvre sa page de configuration dans un nouvel onglet.',
    configured: 'Une fois configuré',
    configuredHelp:
      'Si la page de configuration a donné un nouveau lien d’installation, collez-le ici et remplacez l’adresse\u202f; si elle a gardé vos réglages de son côté et que son lien n’a pas changé, choisissez «\u202fL’adresse n’a pas changé\u202f» pour relire son manifeste.',
    installLink: 'Nouveau lien d’installation',
    installLinkHint:
      'Ses bibliothèques sont conservées, et ses listes de versions sont oubliées, pour que chaque titre lui redemande.',
    addressUnchanged: 'L’adresse n’a pas changé',
    librariesFollowed: (names: string) =>
      `Bibliothèques qui ont suivi le nouvel identifiant de leur catalogue\u202f: ${names}.`,
    librariesRemoved: (names: string) =>
      `Bibliothèques supprimées avec leur catalogue\u202f: ${names}.`,
    language: 'Langue de ses descriptions',
    languageHelp:
      'Laissez Aucune sur le seul addon de métadonnées du serveur, quelle que soit la langue réglée sur sa page de configuration\u202f: un addon avec une langue ne décrit les titres que pour les utilisateurs qui ont choisi cette langue, sauf si aucun addon laissé sur Aucune ne les décrit. Pour que les utilisateurs lisent les titres dans d’autres langues, ajoutez le même addon de métadonnées une fois de plus par langue, configuré dans cette langue sur sa page de configuration, et indiquez ici la langue sur ces copies supplémentaires seulement\u202f: les utilisateurs qui choisissent cette langue des métadonnées voient ses noms, ses résumés et ses images. Un addon avec une langue et sans bibliothèque à lui ne fait que décrire les titres.',
    languageNone: 'Aucune',
    languageSaved: (name: string) =>
      `${name}\u202f: la langue de ses descriptions a été enregistrée.`,
    name: 'Nom',
    nameHelp:
      'Le nom affiché partout où Polyfin nomme cet addon. Laissez-le vide pour lui rendre le nom de son manifeste.',
    manifestCalls: (name: string) => `Son manifeste le nomme «\u202f${name}\u202f».`,
    nameSaved: (name: string) => `${name}\u202f: son nom a été enregistré.`,
    edit: 'Modifier le compte',
    editAddress: 'Modifier l’adresse',
    saved: 'Source enregistrée.',
    remove: 'Supprimer',
    removeTitle: (name: string) => `Supprimer ${name}\u202f?`,
    removeShared:
      'Ses bibliothèques disparaîtront des applications Jellyfin de tous les utilisateurs. Cette action est irréversible.',
    removeMine:
      'Ses bibliothèques disparaîtront de vos applications Jellyfin. Cette action est irréversible.',
    removal: {
      lead: 'Avec elle disparaissent\u202f:',
      homeRows: (count: number, figure: string) =>
        count === 1 ? '1 rangée d’accueil' : `${figure} rangées d’accueil`,
      libraries: (count: number, figure: string) =>
        count === 1
          ? '1 bibliothèque, avec son nom, son image et ses réglages'
          : `${figure} bibliothèques, avec leurs noms, images et réglages`,
      hiddenLibraries: (count: number, figure: string) =>
        count === 1
          ? 'Le masquage de ses bibliothèques pour 1 utilisateur (si vous la rajoutez, il les verra)'
          : `Le masquage de ses bibliothèques pour ${figure} utilisateurs (si vous la rajoutez, ils les verront)`,
      recordings: (count: number, figure: string) =>
        count === 1 ? '1 enregistrement programmé' : `${figure} enregistrements programmés`,
    },
    removed: (name: string) => `${name} a été supprimée.`,
    readOnly: (name: string) =>
      `C’est une source personnelle de ${name}. Seul son propriétaire peut la modifier, depuis sa page Mes sources.`,
    back: 'Sources',
    backMine: 'Mes sources',
    notFoundTitle: 'Source introuvable',
    notFound: 'Cette source n’existe pas, ou vous ne pouvez pas la gérer.',
  },
  sourceAdd: {
    title: 'Ajouter une source',
    kind: 'Type de source',
    kinds: {
      stremio: 'Addon Stremio',
      music: 'Addon Eclipse',
      iptv: 'Source IPTV',
      tuner: 'Tuner HDHomeRun',
      local: 'Dossier',
    },
    stremioHelp:
      'Un addon Stremio apporte des catalogues, des métadonnées et des flux. Collez son lien d’installation.',
    musicHelp:
      'Un addon de musique Eclipse apporte de la musique, des livres audio ou des podcasts. Collez l’adresse de son manifeste.',
    manifestUrl: 'Adresse du manifeste',
    manifestUrlPlaceholder: 'https://…/manifest.json',
    manifestUrlHint:
      'Copiez le lien d’installation depuis la page de configuration de l’addon. Il contient souvent vos réglages ou vos clés\u202f: Polyfin le garde privé et n’en affiche jamais qu’une version abrégée.',
    install: 'Installer',
    installed: (name: string) => `${name} a été installé.`,
    installedNoLibraries: (name: string) =>
      `${name} a été installé. Aucun de ses catalogues n’est encore une bibliothèque\u202f: activez-les dans Contenu › Bibliothèques.`,
    installedNoLibrariesMine: (name: string) =>
      `${name} a été installé. Aucun de ses catalogues n’est encore une bibliothèque\u202f: activez-les dans Mes sources.`,
    installedLibraryLimit: (name: string, limit: number) =>
      `${name} a été installé. Le serveur a déjà ${limit} bibliothèques, le plus que Polyfin en crée automatiquement\u202f: aucun de ses catalogues n’en est devenu une. Activez-les dans Contenu › Bibliothèques.`,
    installedLibraryLimitSome: (name: string, limit: number) =>
      `${name} a été installé. Le serveur a atteint ${limit} bibliothèques, le plus que Polyfin en crée automatiquement\u202f: certains de ses catalogues n’en sont pas devenus une. Activez-les dans Contenu › Bibliothèques. Les catalogues TV ne comptent pas.`,
    installedLibraryLimitSomeMine: (name: string, limit: number) =>
      `${name} a été installé. Vous avez atteint ${limit} bibliothèques, le plus que Polyfin en crée automatiquement\u202f: certains de ses catalogues n’en sont pas devenus une. Activez-les dans Mes sources. Les catalogues TV ne comptent pas.`,
    installedLibraryLimitMine: (name: string, limit: number) =>
      `${name} a été installé. Vous avez déjà ${limit} bibliothèques, le plus que Polyfin en crée automatiquement\u202f: aucun de ses catalogues n’en est devenu une. Activez-les dans Mes sources.`,
    installedMyMusic: (name: string) =>
      `${name} a été installé. Il n’a pas de catalogue à lui\u202f: sa bibliothèque est «\u202fMa musique\u202f», vide au départ, qui liste ce que chaque utilisateur écoute ou met en favori. Trouvez sa musique avec la recherche des applications.`,
    iptvHelp:
      'Importez directement les chaînes d’une playlist M3U ou d’un compte Xtream Codes. Elles apparaissent dans la TV en direct comme un catalogue TV, que vous pouvez ranger dans Bibliothèques. La liste est téléchargée à nouveau selon l’intervalle choisi dans Paramètres › TV en direct.',
    steps: 'Étapes',
    stepAccount: 'Compte',
    stepImport: 'À importer',
    name: 'Nom',
    account: 'Compte',
    m3u: 'Playlist M3U',
    xtream: 'Compte Xtream Codes',
    playlistUrl: 'Adresse de la playlist',
    playlistUrlHint:
      'L’adresse M3U donnée par votre fournisseur. Elle peut contenir vos identifiants\u202f: elle n’est jamais affichée en entier.',
    playlistUrlOrFile: 'Adresse ou fichier de la playlist',
    playlistUrlOrFileHint:
      'L’adresse M3U donnée par votre fournisseur, ou le chemin d’un fichier du serveur, comme /iptv/custom.m3u, ou C:\\IPTV\\custom.m3u sous Windows. Avec Docker, le fichier doit être dans un volume monté, avec son chemin dans le conteneur. Une adresse peut contenir vos identifiants\u202f: elle n’est jamais affichée en entier.',
    server: 'Adresse du serveur',
    serverHint: 'Par exemple https://serveur:8080, telle que votre fournisseur la donne.',
    username: 'Identifiant',
    password: 'Mot de passe',
    savedAddress: (shown: string) =>
      `L’adresse actuelle, ${shown}, peut contenir vos identifiants, elle n’est donc jamais affichée en entier. Laissez le champ vide pour la garder, ou saisissez-en une autre pour la remplacer.`,
    savedServer: (shown: string) =>
      `Le serveur actuel, ${shown}, n’est jamais affiché en entier, car l’adresse du compte contient ses identifiants. Laissez le champ vide pour le garder, ou saisissez-en un autre pour le remplacer.`,
    usernameKeepHint: 'Laissez vide pour garder l’identifiant actuel, qui n’est jamais affiché.',
    passwordKeepHint: 'Laissez vide pour garder le mot de passe actuel.',
    userAgent: 'Agent utilisateur (facultatif)',
    userAgentHint:
      'Laissé vide, les chaînes sont demandées comme un navigateur web les demande. Saisissez celui que votre fournisseur exige quand il ne sert que certains lecteurs\u202f: la liste et les chaînes sont alors demandées avec lui. Un agent utilisateur que la liste donne à une chaîne passe en premier.',
    providerGuide: 'Utiliser le guide des programmes du fournisseur',
    providerGuideHelp:
      'Les serveurs Xtream Codes publient un guide pour le compte\u202f: il remplit les programmes des chaînes.',
    guideUrl: 'Adresse du guide des programmes (XMLTV, facultatif)',
    guideUrlHint:
      'Fichier XMLTV, compressé ou non. Vous pouvez aussi l’ajouter ou le changer plus tard dans Bibliothèques.',
    guideUrlOrFile: 'Adresse ou fichier du guide des programmes (XMLTV, facultatif)',
    guideUrlOrFileHint:
      'Fichier XMLTV, compressé ou non, par son adresse ou son chemin sur le serveur. Vous pouvez aussi l’ajouter ou le changer plus tard dans Bibliothèques.',
    next: 'Suivant\u202f: choisir quoi importer',
    back: 'Retour au compte',
    import: 'Importer',
    added: (name: string, parts: string[]) => `${name} a été ajoutée\u202f: ${parts.join(', ')}.`,
    channels: (count: string) => `${count} chaînes`,
    movies: (count: string) => `${count} films`,
    series: (count: string) => `${count} séries`,
    tunerHelp:
      'Un tuner HDHomeRun de votre réseau apporte les chaînes qu’il reçoit par antenne ou par câble. Elles apparaissent dans la TV en direct comme celles d’une source IPTV, et le tuner lit autant de chaînes à la fois qu’il a de tuners.',
    findTuners: 'Chercher les tuners',
    findTunersHelp:
      'Demande au réseau local quels tuners s’y trouvent\u202f; cela prend quelques secondes.',
    finding: 'Recherche sur le réseau local…',
    foundTitle: 'Tuners du réseau',
    tunerCount: (count: number, formatted: string) =>
      count === 1 ? '1 tuner' : `${formatted} tuners`,
    addTuner: 'Ajouter',
    addTunerLabel: (name: string) => `Ajouter ${name}`,
    tunerAdded: 'Ajouté',
    openTuner: (name: string) => `Ouvrir ${name}`,
    noTuners: 'Aucun tuner n’a répondu.',
    noTunersHelp:
      'Sous Docker, Polyfin n’entend les tuners qu’en réseau hôte (network_mode: host). Vous pouvez aussi ajouter un tuner par son adresse.',
    byAddress: 'Ajouter par adresse',
    tunerAddress: 'Adresse du tuner',
    tunerAddressHint: 'Son adresse IP, comme 192.168.1.20, ou son adresse http://.',
    tunerAddressInvalid:
      'Saisissez l’adresse IP du tuner, comme 192.168.1.20, ou son adresse http://.',
    tunerName: 'Nom (facultatif)',
    tunerNameHint: 'Laissé vide, le nom que le tuner se donne.',
    favoritesOnly: 'Seulement les chaînes favorites du tuner',
    favoritesOnlyHelp:
      'Garde les chaînes marquées favorites sur le tuner, dans son application ou sa page web, et laisse de côté les autres.',
  },
  localFolders: {
    help: {
      container:
        'Un dossier monté dans le conteneur de Polyfin, en lecture seule suffit. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons\u202f; un dossier de musique devient une bibliothèque musicale. Polyfin tourne sous l’utilisateur 65532, qui doit pouvoir le lire.',
      computer:
        'Un dossier de l’ordinateur où tourne Polyfin, ou d’un disque ou d’un partage qu’il atteint, en lecture seule suffit. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons\u202f; un dossier de musique devient une bibliothèque musicale. Le compte sous lequel tourne Polyfin doit pouvoir le lire.',
    },
    location: 'Emplacement',
    locations: {
      local: 'Dossier local',
      smb: 'Partage SMB',
      webdav: 'Dossier WebDAV',
      s3: 'Bucket S3',
      sftp: 'Dossier SFTP',
      rclone: 'Remote rclone',
    },
    shareHelp: {
      smb: 'Un dossier partagé en SMB (partage de fichiers Windows) par un NAS ou un autre ordinateur, que Polyfin lit lui-même, sans le monter. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons\u202f; un dossier de musique devient une bibliothèque musicale.',
      webdav:
        'Un dossier qu’un serveur partage en WebDAV, que Polyfin lit lui-même, sans le monter. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons\u202f; un dossier de musique devient une bibliothèque musicale.',
      s3: 'Un préfixe d’un bucket de stockage compatible S3, que Polyfin lit lui-même, sans le monter. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons, lues à travers le cache des fichiers en cours de lecture\u202f; un dossier de musique devient une bibliothèque musicale.',
      sftp: 'Un dossier d’un serveur joint en SSH, que Polyfin lit lui-même, sans le monter. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons, lues à travers le cache des fichiers en cours de lecture\u202f; un dossier de musique devient une bibliothèque musicale.',
      rclone:
        'Un dossier de l’un des stockages que rclone sait joindre, lu à travers une instance de rclone qui exécute rclone rcd --rc-serve, comme un conteneur à côté de Polyfin. Ses vidéos sont associées à des titres d’après leur nom et se lisent comme des versions de ces titres, à côté des flux des addons, lues à travers le cache des fichiers en cours de lecture\u202f; un dossier de musique devient une bibliothèque musicale.',
    },
    address: 'Adresse',
    addressHint: {
      smb: 'smb:// puis le serveur, le partage, et le dossier qu’il contient s’il y a lieu. Ajoutez :port après le serveur pour un autre port que 445.',
      webdav:
        'L’adresse WebDAV du dossier. Préférez https://, car http:// envoie le mot de passe sans chiffrement.',
      s3: 's3:// puis le bucket, et le préfixe qu’il contient s’il y a lieu. Ses objets sont listés comme des dossiers par /.',
      sftp: 'sftp:// puis le serveur, et le chemin complet du dossier sur celui-ci. Ajoutez :port après le serveur pour un autre port que 22.',
      rclone: '',
    },
    addressPlaceholder: {
      smb: 'smb://nas.local/media/films',
      webdav: 'https://nas.local/dav/films',
      s3: 's3://media/films',
      sftp: 'sftp://nas.local/srv/media/films',
      rclone: '',
    },
    user: 'Utilisateur',
    userHint: {
      smb: 'Vide pour un partage ouvert aux invités. DOMAINE\\utilisateur pour un compte de domaine.',
      webdav: 'Vide pour un dossier ouvert à tous.',
      s3: 'Les deux vides pour un bucket que tout le monde peut lire.',
      sftp: 'Le compte sous lequel Polyfin se connecte.',
      rclone: 'L’utilisateur du contrôle à distance de rclone (--rc-user), vide s’il n’y en a pas.',
    },
    password: 'Mot de passe',
    passwordHint: 'Polyfin ne l’affiche plus jamais.',
    sftpPasswordHint: 'Vide quand la clé privée suffit. Polyfin ne l’affiche plus jamais.',
    accessKey: 'Clé d’accès',
    secretKey: 'Clé secrète',
    endpoint: 'Point de terminaison',
    endpointHint:
      'L’adresse du service S3 du stockage. Polyfin nomme le bucket dans le chemin, comme tout stockage compatible S3 l’accepte, sauf aux points de terminaison d’Amazon.',
    region: 'Région',
    regionHint: 'Vide pour us-east-1, que la plupart des stockages compatibles S3 acceptent.',
    privateKey: 'Clé privée',
    privateKeyHint:
      'Une clé privée OpenSSH ou PEM, à la place du mot de passe ou avec lui. Polyfin ne l’affiche plus jamais.',
    privateKeySaved: 'Une clé est enregistrée. Collez-en une autre pour la remplacer.',
    privateKeyNotSent:
      'La clé enregistrée n’est pas envoyée à un autre serveur\u202f: collez-la à nouveau, sinon elle est supprimée à l’enregistrement.',
    secretNotSent:
      'La valeur enregistrée n’est pas envoyée à un autre serveur\u202f: saisissez-la à nouveau, sinon elle est supprimée à l’enregistrement.',
    privateKeyRemove: 'Supprimer la clé enregistrée',
    passphrase: 'Phrase de passe',
    passphraseHint: 'Seulement pour une clé privée qui en a une.',
    hostKey: 'Clé d’hôte',
    hostKeyHint:
      'Enregistrée à la première connexion. Polyfin refuse le serveur quand il en présente une autre.',
    hostKeyNone: 'Enregistrée à la première connexion',
    hostKeyForgotten: 'Affichée à la prochaine connexion, à accepter',
    hostKeyOffered: (fingerprint: string) =>
      `Le serveur présente désormais une autre clé d’hôte, ${fingerprint}, et Polyfin la refuse. Acceptez-la seulement si le serveur a été réinstallé ou si sa clé a été changée volontairement.`,
    acceptHostKey: 'Accepter la nouvelle clé',
    hostKeyAccepted: 'La nouvelle clé d’hôte est acceptée. Polyfin analyse à nouveau le dossier.',
    rcloneInstance: 'Adresse de rclone',
    rcloneInstanceHint:
      'Là où répond rclone rcd --rc-serve, jointe en http://, comme http://rclone:5572 pour un conteneur à côté de Polyfin.',
    rcloneRemote: 'Remote',
    rcloneRemoteHint: 'L’un des remotes de la configuration de rclone.',
    listRemotes: 'Lister les remotes',
    remotesListed: (count: number, figure: string) =>
      count === 1 ? 'rclone a un remote.' : `rclone a ${figure} remotes.`,
    noRemotes: 'rclone n’a aucun remote dans sa configuration.',
    remotesFailed: {
      unreachable: 'rclone ne répond pas à cette adresse.',
      refused: 'rclone refuse cet utilisateur ou ce mot de passe.',
    } as Record<string, string>,
    rcloneFolder: 'Chemin dans le remote',
    rcloneFolderHint: 'Le dossier du remote à lire, vide pour sa racine.',
    pollMinutes: 'Chercher les changements toutes les (minutes, 0 = seulement aux analyses)',
    pollMinutesHint: {
      s3: 'Les dossiers du bucket sont listés à nouveau à cet intervalle pour trouver les fichiers ajoutés et supprimés. Les fournisseurs peuvent facturer chaque listage. 30 par défaut.',
      sftp: 'Le dossier et ses sous-dossiers sont listés à nouveau à cet intervalle pour trouver les fichiers ajoutés et supprimés. 2 par défaut.',
      rclone:
        'Les dossiers du remote sont listés à nouveau à cet intervalle pour trouver les fichiers ajoutés et supprimés. 2 par défaut.',
    },
    name: 'Nom',
    nameHint: 'Le nom de sa bibliothèque dans les applications Jellyfin.',
    path: { container: 'Chemin dans le conteneur', computer: 'Chemin' },
    pathHint: {
      container:
        'L’endroit où le dossier est monté dans le conteneur de Polyfin, pas son chemin sur l’hôte.',
      linux: 'Le chemin complet du dossier sur l’ordinateur où tourne Polyfin.',
      macos:
        'Le chemin complet du dossier sur le Mac où tourne Polyfin\u202f; les dossiers d’un disque externe sont sous /Volumes.',
      windows:
        'Le chemin complet du dossier sur le PC où tourne Polyfin\u202f: sur un lecteur, comme D:\\Films, ou sur un partage, comme \\\\nas\\media\\Films.',
    },
    pathPlaceholder: {
      container: '/media/films',
      linux: '/srv/media/films',
      macos: '/Users/moi/Films',
      windows: 'D:\\Films',
    },
    kind: 'Il contient',
    kinds: {
      movies: 'Films',
      shows: 'Séries',
      music: 'Musique',
      homevideos: 'Vidéos personnelles',
    },
    kindHelp: {
      movies:
        'Un fichier par film, seul ou dans un dossier à lui, nommé d’après le film et son année.',
      shows:
        'Un dossier par série, avec la saison et l’épisode dans le nom de chaque fichier, comme S01E02.',
      music:
        'Des fichiers audio lus d’après leurs tags, sinon leurs noms, comme Artiste/Album/01 Titre.flac, regroupés en albums et en artistes.',
      homevideos:
        'Chaque vidéo est un titre à part, nommé d’après son fichier, ou son dossier quand elle y est seule, et daté par son fichier NFO, son enregistrement ou le fichier. Aucun addon de métadonnées n’est interrogé.',
    },
    kindNouns: {
      movies: 'des films',
      shows: 'des séries',
      music: 'de la musique',
      homevideos: 'des vidéos personnelles',
    },
    changeKind: 'Changer',
    changeKindTitle: (name: string) => `Changer le contenu de ${name}\u202f?`,
    changeKindScan: (from: string, to: string) =>
      `Il contient ${from}\u202f; il contiendra ${to}. Le dossier et sa bibliothèque gardent leurs identifiants, son adresse et ses réglages, et Polyfin l’analyse à nouveau comme contenant ${to}, en arrière-plan.`,
    changeKindFollows:
      'Ce que les utilisateurs ont fait de chaque vidéo, son état de lecture, son point de reprise et son favori, la suit vers son nouveau titre\u202f: ce qui a été vu et les favoris lui sont donnés, et l’ancien titre les garde\u202f; le point de reprise suit le fichier, et l’ancien titre le perd.',
    changeKindNothing:
      'Rien ne suit\u202f: les morceaux et les vidéos sont d’autres fichiers. Ce que les utilisateurs ont fait de ses titres leur reste attaché et ne s’affiche plus.',
    changeKindBack:
      'Ses vidéos personnelles sont gardées en mémoire 30 jours\u202f: s’il contient à nouveau des vidéos personnelles d’ici là, il les présente comme les mêmes titres, avec ce que les utilisateurs en ont fait.',
    linksDropped: (count: number, figure: string) =>
      count <= 1 ? 'l’association manuelle' : `les ${figure} associations manuelles`,
    episodesDropped: (count: number, figure: string) =>
      count <= 1
        ? 'les épisodes indiqués pour le titre d’un disque'
        : `les épisodes indiqués pour ${figure} titres de disques`,
    changeKindDrops: (parts: string[]) =>
      `Ce qui était fait pour son contenu actuel est supprimé\u202f: ${parts.join(' et ')}.`,
    useArtwork: 'Utiliser ses illustrations',
    useArtworkHelp:
      'Les affiches, fonds et logos à côté des fichiers, comme poster.jpg ou Film (2001)-fanart.jpg, s’affichent à la place de ceux des addons de métadonnées pour leurs titres, et les images des épisodes à la place de leurs vignettes. Désactivé, ceux des addons s’affichent.',
    readExtras: 'Lire les bonus et les thèmes',
    readExtrasHelp:
      'Les bonus, bandes-annonces locales et musiques de thème à côté des titres, nommés comme pour Jellyfin, comme Extras/Making of.mkv, Film (2001)-trailer.mkv ou theme.mp3, s’affichent dans les bonus de leurs titres, se lisent avec le bouton Bande-annonce ou en fond de leurs pages. Désactivé, la prochaine analyse les ignore.',
    followLinks: 'Suivre les liens qui sortent du dossier',
    followLinksHelp:
      'Les liens symboliques vers des fichiers et des dossiers situés ailleurs sur le serveur, comme ceux que les gestionnaires de téléchargement créent vers un disque monté, sont lus comme des fichiers de ce dossier, et ses utilisateurs peuvent les lire. Un lien vers un autre dossier du serveur n’est suivi que si chaque utilisateur de ce dossier utilise aussi celui-là. Désactivé, seuls les liens vers les fichiers de ce dossier sont suivis.',
    add: 'Ajouter le dossier',
    added: (name: string) => `${name} a été ajouté. Sa première analyse a commencé.`,
    edit: 'Modifier le dossier',
    save: 'Enregistrer',
    cancel: 'Annuler',
    saved: 'Dossier enregistré.',
    movedHint:
      'Un nouveau chemin oublie les fichiers trouvés dans l’ancien, associations manuelles comprises.',
    movedShareHint:
      'Une nouvelle adresse oublie les fichiers trouvés dans l’ancienne, associations manuelles comprises.',
    scan: 'Analyser maintenant',
    scanLabel: (name: string) => `Analyser ${name} maintenant`,
    scanStarted: (name: string) => `${name}\u202f: l’analyse a commencé.`,
    scanning: 'Analyse en cours',
    unreadable: 'Illisible',
    figuresTitle: 'Fichiers',
    files: 'Fichiers vidéo',
    matched: 'Associés à un titre',
    unmatched: 'Non associés',
    extras: 'Bonus',
    tracks: 'Morceaux',
    albums: 'Albums',
    artists: 'Artistes',
    gained: 'Avec un gain',
    measured: 'Mesurés',
    leftOut: 'Laissés de côté',
    videos: 'Vidéos',
    datedBy: {
      nfo: 'Datées par un fichier NFO',
      created: 'Datées par l’enregistrement',
      file: 'Datées par le fichier',
    },
    matchedBy: (parts: string[]) => `Associés\u202f: ${parts.join(', ')}.`,
    matchMethods: {
      name: (count: string) => `${count} par un identifiant dans le nom`,
      nfo: (count: string) => `${count} par un fichier NFO`,
      search: (count: string) => `${count} par une recherche`,
      year: (count: string) => `${count} par une recherche, d’une année d’écart`,
      numerals: (count: string) => `${count} par une recherche, numéros lus à l’identique`,
      yearNumerals: (count: string) =>
        `${count} par une recherche, d’une année d’écart et numéros lus à l’identique`,
      link: (count: string) => `${count} à la main`,
      tmdb: (count: string) =>
        `${count} par une recherche TMDB, les recherches des addons de métadonnées ayant échoué`,
    },
    holds: 'Contenu',
    lastScan: 'Dernière analyse',
    lastAttempt: 'Dernière tentative',
    never: 'Pas encore',
    errorTitle: 'Polyfin ne peut pas lire ce dossier',
    errorTitleShare: 'Polyfin ne peut pas lire ce partage',
    errors: {
      missing:
        'Ce chemin n’existe pas là où tourne Polyfin\u202f: vérifiez que le dossier, ou le disque ou le partage où il se trouve, est bien là, et sous Docker qu’il est monté dans le conteneur.',
      unreadable:
        'Le dossier existe mais Polyfin ne peut pas le lister\u202f: donnez au compte sous lequel il tourne, l’utilisateur 65532 sous Docker, le droit de le lire et d’ouvrir ses dossiers.',
      not_folder: 'Ce chemin est un fichier, pas un dossier.',
      too_deep:
        'Les dossiers atteints par les liens du dossier s’emboîtent sur plus de 32 niveaux, et Polyfin s’est arrêté là. Faites pointer les liens vers les dossiers qui contiennent les fichiers, ou désactivez Suivre les liens qui sortent du dossier.',
      too_many_folders:
        'Par ses liens, le dossier contient plus de 1 000 000 de dossiers, plus que Polyfin n’en lit en une analyse. Faites pointer les liens vers les dossiers qui contiennent les fichiers, ou ajoutez-en des parties comme dossiers séparés.',
      too_many_files:
        'Par ses liens, le dossier contient plus de 4 000 000 de fichiers, plus que Polyfin n’en lit en une analyse. Faites pointer les liens vers les dossiers qui contiennent les fichiers, ou ajoutez-en des parties comme dossiers séparés.',
    } as Record<string, string>,
    shareErrors: {
      missing: 'Le partage, ou le dossier qu’il contient, n’existe pas\u202f: vérifiez l’adresse.',
      unreadable:
        'L’utilisateur du partage ne peut pas lister ce dossier\u202f: vérifiez ses droits sur le serveur.',
      not_folder: 'Cette adresse est un fichier, pas un dossier.',
      unreachable:
        'Polyfin ne peut pas joindre le partage\u202f: vérifiez que le serveur est allumé, ainsi que le serveur et le port de l’adresse.',
      refused:
        'Le partage refuse l’utilisateur ou le mot de passe\u202f: vérifiez-les, et saisissez-les à nouveau.',
      host_key_changed:
        'Le serveur SFTP présente une autre clé d’hôte que celle enregistrée à la première connexion, et Polyfin la refuse. Si ce changement est attendu, acceptez la nouvelle clé sous Modifier le dossier.',
      too_deep:
        'Les dossiers du partage s’emboîtent sur plus de 32 niveaux, et Polyfin s’est arrêté là. Un lien sur le serveur qui ramène à un dossier situé au-dessus de lui crée de tels dossiers\u202f: supprimez-le, ou ajoutez un dossier du partage qui ne le contient pas.',
      too_many_folders:
        'Le partage contient plus de 1 000 000 de dossiers, plus que Polyfin n’en lit en une analyse. Ajoutez-en des parties comme dossiers séparés.',
      too_many_files:
        'Le partage contient plus de 4 000 000 de fichiers, plus que Polyfin n’en lit en une analyse. Ajoutez-en des parties comme dossiers séparés.',
      listing_too_large:
        'Un dossier du partage liste plus que ce que Polyfin lit d’un dossier\u202f: plus de 500 000 entrées, un nom de plus de 1 024 octets, ou une réponse du serveur trop grande. Le journal du serveur indique laquelle de ces limites, et dans quel dossier.',
      too_slow:
        'Une analyse du partage a duré plus de 12 heures, et Polyfin l’a arrêtée. Ce qu’elle a lu reste, et la prochaine analyse reprend à partir de là. Si le partage est aussi lent à chaque analyse, vérifiez le serveur et le réseau, ou ajoutez-en des parties comme dossiers séparés.',
    } as Record<string, string>,
    keptNote:
      'Les fichiers trouvés auparavant restent dans la bibliothèque jusqu’à ce que le dossier soit à nouveau lisible.',
    unmatchedTitle: 'Fichiers non associés',
    unmatchedHelp:
      'Aucun titre n’a été trouvé pour ces fichiers. Renommez-les avec le titre et l’année, ou ajoutez un fichier NFO donnant l’identifiant du titre, puis lancez une analyse\u202f; ou associez-les à l’identifiant IMDb présent dans l’adresse IMDb du titre (tt suivi de chiffres). Une association survit aux analyses\u202f; dans un dossier de séries, elle couvre toute la série, et pour un disque Blu-ray ou un DVD, tout le disque, ou l’un des films d’un disque qui en contient plusieurs. Les titres du disque d’une série prennent leur épisode comme le nom d’un fichier le donne, par exemple S01E05, ou S01E05-E06 pour deux\u202f; les épisodes proposés pour un disque suivent ceux des disques précédents de la saison.',
    noUnmatched: 'Chaque fichier est associé à un titre.',
    leftOutTitle: 'Morceaux laissés de côté',
    leftOutHelp:
      'Ni les tags ni les noms de ces fichiers ne donnent un titre ou un album. Ajoutez-leur des tags, ou placez-les dans un dossier Artiste/Album, puis lancez une analyse.',
    noLeftOut: 'Chaque morceau est dans un album.',
    shownOf: (shown: string, total: string) => `${shown} affichés sur ${total}.`,
    reasons: {
      unreadable_name: 'Son nom ne donne aucun titre, ou aucun numéro d’épisode',
      disc_title: 'Un autre film du disque\u202f: associez-le à son titre',
      disc_episode: 'Un titre du disque d’une série\u202f: indiquez son épisode',
      lone_extra: 'Un bonus sans son titre à côté\u202f: associez-le pour en faire un titre',
      no_season:
        'Son nom donne un numéro d’épisode mais aucune saison\u202f: placez-le dans le dossier de sa saison, comme Season 02, ou nommez-le avec sa saison, comme S02E05',
      air_date:
        'Son nom donne une date de diffusion, que Polyfin ne lit pas\u202f: nommez-le avec la saison et le numéro du catalogue, comme S02E05',
      no_episode_number:
        'Son nom ne donne aucun numéro d’épisode\u202f: nommez-le avec la saison et le numéro du catalogue, comme S02E05',
      not_found: 'Les addons de métadonnées ne connaissent aucun titre de ce nom',
      no_search: 'Aucun addon du serveur ne décrit ni ne recherche les titres de ce genre',
      ambiguous: 'Plusieurs titres portent ce nom\u202f: ajoutez-y l’année, ou associez-le',
      other_year: 'Les titres de ce nom sont d’autres années',
      search_failed: 'La recherche auprès des addons de métadonnées a échoué',
      no_title: 'Ses tags et son nom ne donnent aucun titre',
      no_album: 'Ses tags et ses dossiers ne donnent aucun album',
    } as Record<string, string>,
    searchFailedBy: (addon: string, failure: string) =>
      failure === ''
        ? `La recherche de ${addon} a échoué`
        : `La recherche a échoué\u202f: ${addon} ${failure}`,
    searchFailures: {
      unreachable: 'est injoignable',
      timeout: 'n’a pas répondu à temps',
      private_network: 'est sur un réseau local',
      rate_limited: 'a demandé de ralentir (trop de requêtes)',
      server_error: 'a répondu par une erreur serveur',
      http_error: 'a refusé la requête',
      invalid_response: 'a envoyé une réponse que Polyfin ne sait pas lire',
    } as Record<string, string>,
    noSearchTitle: (count: number, figure: string) =>
      count === 1
        ? 'Aucun addon ne peut rechercher le titre de 1 fichier'
        : `Aucun addon ne peut rechercher les titres de ${figure} fichiers`,
    noSearchHelp:
      'L’association demande un addon du serveur, dans Contenu › Sources, qui décrit ces titres et a un catalogue de recherche. Les addons propres aux utilisateurs, dans Mes sources, ne comptent pas. Une fois l’addon ajouté, analysez le dossier.',
    absoluteTitle: (count: number, figure: string) =>
      count === 1
        ? '1 fichier est associé par son numéro absolu'
        : `${figure} fichiers sont associés par leur numéro absolu`,
    absoluteHelp:
      'Nommés comme «\u202fShow - 41\u202f», ce sont des versions du 41e épisode que liste l’addon de métadonnées de leur série, hors épisodes spéciaux, à la saison et au numéro de cet épisode.',
    searchFailedTitle: (count: number, figure: string) =>
      count === 1
        ? 'Le titre d’un fichier n’a pas pu être recherché'
        : `Les titres de ${figure} fichiers n’ont pas pu être recherchés`,
    searchRetry: (at: string) =>
      `Polyfin recherche de nouveau de lui-même, la prochaine fois le ${at}, puis moins souvent tant que la recherche échoue, et à chaque analyse.`,
    searchIdentifier: (shows: boolean) =>
      shows
        ? 'Pour associer une série sans recherche, ajoutez son identifiant IMDb au nom de son dossier, comme dans «\u202fSérie (2010) [imdbid-tt0123456]\u202f», puis analysez le dossier.'
        : 'Pour associer un film sans recherche, ajoutez son identifiant IMDb au nom de son fichier, ou de son propre dossier, comme dans «\u202fFilm (2010) [imdbid-tt0123456]\u202f», puis analysez le dossier.',
    searchHelp:
      'L’association demande un addon du serveur qui décrit ces titres et a un catalogue de recherche. Si ses recherches échouent toujours, vérifiez-le dans Système › Santé, ou associez les fichiers à la main ci-dessous.',
    read: (title: string) => `Lu comme «\u202f${title}\u202f»`,
    showFolder: (unit: string) => `Dossier de la série\u202f: ${unit}`,
    discTitle: (disc: string, title: number) => `${disc} · titre ${title}`,
    disc: {
      bluray: (unit: string) => `Disque Blu-ray\u202f: ${unit}`,
      dvd: (unit: string) => `DVD\u202f: ${unit}`,
      bluray_image: (unit: string) => `Image Blu-ray\u202f: ${unit}`,
      dvd_image: (unit: string) => `Image DVD\u202f: ${unit}`,
    },
    minutes: (minutes: number) => `${minutes} min`,
    episodeLabel: (title: string) => `Épisode de ${title}`,
    episodePlaceholder: 'S01E01',
    giveEpisode: 'Enregistrer',
    episodesGiven: (count: number) =>
      count === 1 ? 'Le titre est numéroté.' : `${count} titres sont numérotés.`,
    suggestion: (disc: string, first: string, last: string) =>
      first === last
        ? `Proposé pour ${disc}\u202f: ${first}`
        : `Proposés pour ${disc}\u202f: ${first} à ${last}`,
    confirmSuggestion: 'Utiliser ces épisodes',
    imdbId: 'Identifiant IMDb',
    imdbPlaceholder: 'tt0000000',
    link: 'Associer',
    linkLabel: (path: string) => `Identifiant IMDb pour ${path}`,
    linked: (unit: string, id: string) => `${unit} est associé à ${id}.`,
    findTitle: 'Trouver le titre',
    searchLabel: (path: string) => `Recherche du titre de ${path}`,
    searchQuery: 'Titre',
    searchYear: 'Année',
    search: 'Rechercher',
    searching: 'Recherche dans les addons de métadonnées…',
    noTitles:
      'Les addons de métadonnées n’ont trouvé aucun titre de ce nom avec un identifiant IMDb. Modifiez la recherche, ou saisissez l’identifiant.',
    titlesFound: (query: string) => `Titres trouvés pour «\u202f${query}\u202f»`,
    titleKinds: { movie: 'Film', show: 'Série' },
    pickTitle: (name: string, details: string) => `Associer à ${name}, ${details}`,
    unlistedTitle: (count: number, figure: string) =>
      count === 1
        ? '1 épisode n’est que dans les fichiers'
        : `${figure} épisodes ne sont que dans les fichiers`,
    unlistedHelp:
      'L’addon de métadonnées qui décrit leurs séries ne les liste pas, comme lorsqu’il numérote autrement les saisons ou les épisodes spéciaux. Ils sont listés quand même, sous le nom de leur fichier, et se lisent. Leurs séries et leurs numéros sont sous Épisodes seulement dans les fichiers.',
    skippedLinksTitle: (count: number, figure: string, parts: string[]) =>
      `${count === 1 ? 'La dernière analyse a ignoré 1 lien symbolique' : `La dernière analyse a ignoré ${figure} liens symboliques`}\u202f: ${parts.join('\u202f; ')}`,
    skippedLinks: {
      out: (figure: string) => `${figure} sortant du dossier`,
      fenced: (figure: string) =>
        `${figure} menant à un dossier que certains de ses utilisateurs n’utilisent pas`,
      broken: (figure: string) =>
        `${figure} ne menant nulle part, tournant en boucle ou revenant à un dossier déjà lu`,
      unreadable: (figure: string) => `${figure} menant à ce que Polyfin ne peut pas lire`,
    },
    skippedLinksOutHelp:
      'Pour lire les fichiers vers lesquels ils mènent, activez Suivre les liens qui sortent du dossier dans Modifier le dossier.',
    skippedLinksUnreadableHelp:
      'Donnez au compte sous lequel tourne Polyfin, l’utilisateur 65532 sous Docker, le droit de lire ce vers quoi ils mènent. Ce qui a été trouvé par eux reste en attendant.',
    unlistedListTitle: 'Épisodes seulement dans les fichiers',
    unlistedListHelp:
      'Un fichier ne devient une version d’un épisode du catalogue que si sa saison et son numéro d’épisode sont ceux du catalogue. Ces fichiers sont numérotés autrement\u202f: chacun est donc un épisode à part, à côté de ceux du catalogue. Renommez-les avec les numéros du catalogue, puis analysez le dossier. Ou choisissez comment les fichiers de la série sont numérotés\u202f: ils deviennent alors des versions des épisodes du catalogue sans être renommés.',
    unlistedSeason: (season: number) => (season === 0 ? 'Épisodes spéciaux' : `Saison ${season}`),
    unlistedFiles: (episodes: string) => `Dans les fichiers\u202f: ${episodes}`,
    unlistedCatalog: (episodes: string) => `Dans le catalogue\u202f: ${episodes}`,
    unlistedCatalogNoSeason: (season: number, range: string) =>
      `Le catalogue n’a ${season === 0 ? 'aucun épisode spécial' : `pas de saison ${season}`}\u202f: ${range}`,
    unlistedCatalogRange: (first: string, last: string) => `il liste de ${first} à ${last}`,
    unlistedCatalogEmpty: 'il ne liste aucun épisode',
    unlistedNotDescribed:
      'Les numéros du catalogue s’affichent dès qu’une application ouvre à nouveau la série',
    numberingTitle: 'Numérotation des fichiers des séries',
    numberingHelp:
      'Un fichier est une version de l’épisode du catalogue de même saison et de même numéro. Si les fichiers d’une série sont numérotés autrement, choisissez comment\u202f: Polyfin les fait correspondre aux épisodes du catalogue sans les renommer, et les marques de lecture, les points de reprise et les favoris les suivent. Un fichier que la numérotation ne place pas reste un épisode à part, avec la raison.',
    numberingLabel: (name: string) => `Numérotation des fichiers de ${name}`,
    numberings: {
      catalog: 'Comme le catalogue',
      per_season: 'Par saison',
      continuing: 'À la suite depuis la saison 1',
      absolute: 'Absolue',
      order: 'Un ordre d’épisodes',
    },
    numberingHints: {
      catalog: 'S02E05 est le S02E05 du catalogue.',
      per_season:
        'Chaque saison commence à 1\u202f: S02E01 est le premier épisode que le catalogue liste en saison 2.',
      continuing:
        'Les numéros se suivent d’une saison à l’autre\u202f: après 12 épisodes en saison 1, S02E13 est le S02E01 du catalogue.',
      absolute:
        'Chaque numéro est la place de l’épisode parmi tous ceux de la série, hors épisodes spéciaux\u202f: E41 est le 41e.',
      order:
        'Les fichiers suivent un des groupes d’épisodes TMDB de la série, comme son ordre DVD.',
    },
    numberingGroupLabel: (name: string) => `Ordre d’épisodes que suivent les fichiers de ${name}`,
    numberingGroupPlaceholder: 'Choisir un ordre d’épisodes',
    numberingLookup: {
      no_key:
        'Ajoutez d’abord une clé TMDB dans Paramètres › Contenu\u202f: les ordres d’épisodes viennent de TMDB.',
      unknown:
        'TMDB ne connaît pas cette série, ou aucun addon de métadonnées du serveur ne la décrit.',
      failed:
        'TMDB n’a pas pu être joint pour lister les ordres d’épisodes de la série. Réessayez dans un instant.',
      none: 'TMDB ne donne aucun ordre d’épisodes pour cette série.',
    },
    numberingSaved: (name: string) => `Les fichiers de ${name} sont renumérotés`,
    numberingFileCount: (files: number) => (files === 1 ? '1 fichier' : `${files} fichiers`),
    numberingMapped: (mapped: number, files: number) =>
      `${mapped} fichiers sur ${files} associés aux épisodes du catalogue`,
    unmappedReasons: {
      no_catalog: 'Aucun addon de métadonnées du serveur ne décrit la série',
      outside_season: 'La saison du catalogue n’a pas d’épisode à cette place',
      beyond_catalog: 'Le catalogue liste moins d’épisodes que ce numéro',
      not_in_order: 'L’ordre d’épisodes n’a pas d’épisode à cette place',
      not_listed: 'Le catalogue ne liste pas l’épisode de l’ordre à cette place',
      no_order: 'TMDB ne peut pas donner l’ordre d’épisodes pour l’instant',
    } as Record<string, string>,
    unmappedListed: (listed: string) => `Listé comme un épisode à part, ${listed}`,
    linkNotDescribedShow:
      'Aucun addon de métadonnées du serveur ne décrit cet identifiant comme une série. Vérifiez que c’est celui de la série, pas d’un épisode.',
    linkNotDescribedMovie:
      'Aucun addon de métadonnées du serveur ne décrit cet identifiant comme un film. Vérifiez que c’est celui du film.',
    linksTitle: 'Associés à la main',
    unlink: 'Retirer l’association',
    unlinkLabel: (unit: string) => `Retirer l’association de ${unit}`,
    unlinked: (unit: string) =>
      `L’association de ${unit} a été retirée\u202f: il est à nouveau associé d’après son nom ou son fichier NFO.`,
    removeEpisodeLabel: (title: string) => `Retirer l’épisode de ${title}`,
    episodeRemoved: (title: string) =>
      `L’épisode de ${title} a été retiré\u202f: le nom de son disque le numérote, ou il est à nouveau proposé.`,
    looserTitle: 'Associés par une règle plus souple',
    looserHelp:
      'Aucun titre n’a exactement le nom et l’année de ces fichiers\u202f: Polyfin les a donc associés au seul titre qu’une règle plus souple laisse, d’une année avant ou après, ou de même nom une fois les numéros lus à l’identique, comme 2 pour II ou Part 1 pour Part One. Vérifiez-les. Dissociez celui qui est faux\u202f: il n’est alors plus associé que d’après son nom et son année exacts, et reste non associé tant que vous ne l’associez pas à son titre.',
    looserRules: {
      year: 'Un titre d’une année d’écart',
      numerals: 'Numéros lus à l’identique',
      year_numerals: 'Un titre d’une année d’écart, numéros lus à l’identique',
    } as Record<string, string>,
    matchedTo: (title: string) => `Associé à «\u202f${title}\u202f»`,
    fileCount: (count: number, figure: string) =>
      count === 1 ? '1 fichier' : `${figure} fichiers`,
    looserUnlinkLabel: (unit: string) => `Dissocier ${unit} de son titre`,
    looserUnlinked: (unit: string) =>
      `${unit} a été dissocié\u202f: il n’est plus associé que d’après son nom et son année exacts.`,
  },
  mySources: {
    lede: 'Ajoutez vos propres sources Stremio, Eclipse et IPTV et choisissez quels catalogues apparaissent comme bibliothèques dans vos applications Jellyfin.',
    useShared: 'Utiliser les sources du serveur',
    useSharedHelp:
      'Activé\u202f: vous profitez des sources et bibliothèques du serveur, suivies des vôtres. Désactivé\u202f: vous ne voyez que vos propres sources et bibliothèques.',
    preferenceSaved: 'Préférence enregistrée.',
    parentalControl:
      'Le contrôle parental s’applique à votre compte\u202f: vos applications Jellyfin n’affichent que les sources et bibliothèques du serveur, qui donnent les classifications sur lesquelles il s’appuie. Vos propres sources et listes intelligentes sont conservées mais pas utilisées.',
    personalAddonsOff:
      'Un administrateur a désactivé vos propres sources\u202f: vos applications Jellyfin n’affichent que les sources et bibliothèques du serveur. Vos propres sources et listes intelligentes sont conservées mais pas utilisées.',
    listTitle: 'Vos sources',
  },
  usedBy: {
    title: 'Utilisée par',
    help: 'Qui reçoit cette source dans ses applications Jellyfin\u202f: ses bibliothèques, ses titres, versions, sous-titres et chaînes. Tout le monde inclut les utilisateurs créés plus tard\u202f; avec Seulement ces groupes et ces utilisateurs, un nouvel utilisateur n’en reçoit rien tant que son groupe ou lui-même n’est pas coché.',
    everyone: 'Tout le monde',
    listed: 'Seulement ces groupes et ces utilisateurs',
    groups: 'Groupes',
    users: 'Utilisateurs',
    members: (count: number) => (count <= 1 ? `${count} membre` : `${count} membres`),
    noGroups: 'Aucun groupe pour l’instant.',
    nobody:
      'Personne n’utilise cette source tant que vous ne cochez pas un groupe ou un utilisateur.',
    selfLeftOut:
      'Vous gérez toujours cette source ici, mais vos propres applications ne l’utiliseront pas.',
    ownAddons:
      'Un utilisateur autorisé à ajouter ses propres sources peut encore ajouter le même addon pour lui-même\u202f: désactivez «\u202fPeut ajouter ses propres addons\u202f» sur sa page ou celle de son groupe pour l’en empêcher.',
    save: 'Enregistrer',
    cancel: 'Annuler',
    saved: (name: string) => `${name}\u202f: la liste de qui l’utilise a été enregistrée.`,
    chip: (names: string) => `Utilisée par ${names}`,
    chipNone: 'Utilisée par personne',
  },
  music: {
    content: { music: 'Musique', audiobook: 'Livres audio', podcast: 'Podcasts' },
    settingsTitle: 'Réglages de l’addon',
    settingsHelp:
      'Proposés par l’addon et envoyés avec chaque requête que Polyfin lui fait. Ils peuvent contenir les infos de votre compte\u202f: seuls vous, ou les administrateurs pour les addons du serveur, pouvez les voir.',
    noSettings: 'Cet addon n’a aucun réglage.',
    defaultValue: (value: string) => `Par défaut\u202f: ${value}`,
    defaultEmpty: 'Par défaut\u202f: vide',
    on: 'Activé',
    off: 'Désactivé',
    range: (min: string, max: string) => `De ${min} à ${max}.`,
    atLeast: (min: string) => `Au moins ${min}.`,
    atMost: (max: string) => `Au plus ${max}.`,
    stepOf: (step: string) => `Par pas de ${step}.`,
    maxLength: (count: number) => `${count} caractères au plus.`,
    tooLong: (count: number) => `Utilisez ${count} caractères au plus.`,
    belowMin: (min: string) => `Saisissez ${min} ou plus.`,
    aboveMax: (max: string) => `Saisissez ${max} ou moins.`,
    offStep: (step: string) => `Utilisez un multiple de ${step}.`,
    resetDefaults: 'Remettre les valeurs par défaut',
    saved: 'Réglages enregistrés. L’addon les reçoit dès sa prochaine requête.',
  },
}

export default sources
