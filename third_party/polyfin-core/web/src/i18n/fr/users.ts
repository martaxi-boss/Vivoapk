import type en from '../en/users'

const users: typeof en = {
  users: {
    title: 'Utilisateurs',
    description: 'Créez et gérez les comptes autorisés à utiliser ce serveur.',
    listTitle: 'Comptes',
    empty: 'Aucun utilisateur pour le moment.',
    administrator: 'Administrateur',
    hidden: 'Masqué sur l’écran de connexion',
    disabled: 'Désactivé',
    you: 'Vous',
    createTitle: 'Créer un utilisateur',
    name: 'Nom',
    password: 'Mot de passe',
    isAdministrator: 'Administrateur',
    isAdministratorHelp:
      'Les administrateurs peuvent gérer les utilisateurs et les paramètres du serveur.',
    showOnSignIn: 'Afficher sur l’écran de connexion',
    showOnSignInHelp:
      'Les utilisateurs visibles apparaissent sur l’écran de connexion des applications Jellyfin. Les autres saisissent leur nom, comme par défaut dans Jellyfin. Les applications des autres membres ne connaissent que les utilisateurs visibles.',
    create: 'Créer l’utilisateur',
    creating: 'Création…',
    created: (name: string) => `${name} a été créé.`,
    edit: 'Modifier',
    close: 'Fermer',
    resetPassword: 'Réinitialiser le mot de passe',
    newPassword: 'Nouveau mot de passe',
    resetPasswordHelp:
      'Changer le mot de passe déconnecte tous les appareils Jellyfin de cet utilisateur.',
    passwordReset: 'Le mot de passe a été réinitialisé.',
    accessTitle: 'Accès',
    canSignIn: 'Peut se connecter',
    canSignInHelp:
      'Désactivé, le compte ne peut plus se connecter et tous ses appareils sont déconnectés. Tout ce qu’il possède est gardé.',
    providerOnly: 'Fournisseur d’identité uniquement',
    providerOnlyHelp:
      'L’utilisateur se connecte avec le fournisseur d’identité configuré dans Paramètres › Sécurité, jamais avec un mot de passe\u202f: le mot de passe est refusé, et un compte créé ainsi n’en a pas besoin. Les applications Jellyfin qui ne peuvent pas ouvrir le fournisseur se connectent avec Quick Connect.',
    providerLink: 'Lien avec le fournisseur d’identité',
    providerLinked: 'Lié',
    providerLinkedHelp:
      'Une personne du fournisseur d’identité se connecte avec ce compte, quel que soit le nom qu’elle y porte ensuite.',
    providerLinkEmail: 'Lier à la prochaine connexion par le fournisseur',
    providerLinkEmailHelp:
      'Pas encore lié. L’e-mail de la personne à qui ce compte appartient, tel que le donne le fournisseur d’identité\u202f: la prochaine personne qui se connecte par le fournisseur avec cet e-mail, que le fournisseur dit vérifié, reçoit ce compte, et le champ se vide. Un nom ne lie jamais un compte. Vide pour aucun. Sinon, le compte se lie lui-même dans Mon compte, comme le font toujours les administrateurs et les comptes avec la connexion en deux étapes.',
    ended: 'Terminé',
    endsOn: (date: string) => `Prend fin le ${date}`,
    endedOn: (date: string) => `A pris fin le ${date}`,
    endMoment: (date: string, time: string) => `${date} à ${time}`,
    endTitle: 'Prend fin le',
    endHelp:
      'À partir de cette date, dans le fuseau horaire du serveur, le compte est refusé comme un compte désactivé\u202f: il ne peut plus se connecter, et ses appareils sont refusés. Tout ce qu’il possède est gardé, et une date plus tardive, ou «\u202fJamais\u202f», le rétablit.',
    endAdministratorHelp:
      'Le compte d’un administrateur ne prend jamais fin\u202f: faire d’un utilisateur un administrateur efface sa date de fin.',
    endDate: 'Date de fin',
    saveEnd: 'Enregistrer la date',
    endNever: 'Jamais',
    videoTranscoding: 'Peut convertir la vidéo (transcodage)',
    videoTranscodingHelp:
      'Le serveur peut convertir l’image quand l’application de cet utilisateur ne sait pas la lire telle quelle. Sinon, l’image est lue telle quelle ou simplement présentée autrement, jamais convertie.',
    audioTranscoding: 'Peut convertir le son (transcodage)',
    audioTranscodingHelp:
      'Le serveur peut convertir le son quand l’application de cet utilisateur ne sait pas le lire tel quel, l’image copiée quand c’est possible. Sinon, le son est lu tel quel, jamais converti.',
    canDownload: 'Peut télécharger',
    canDownloadHelp:
      'Permet à cet utilisateur d’enregistrer des titres dans les applications Jellyfin pour les regarder hors connexion.',
    canPlayTorrents: 'Peut lire les flux torrent',
    canPlayTorrentsHelp:
      'Propose à cet utilisateur les torrents que listent les addons, quand Paramètres › Torrents les lit. Désactivé pour tous, administrateurs compris, jusqu’à ce qu’on le donne.',
    noTranscoding: 'Sans conversion',
    noVideoTranscoding: 'Sans conversion de l’image',
    noAudioTranscoding: 'Sans conversion du son',
    noDownloads: 'Sans téléchargement',
    turnOffDownloads: 'Désactiver les téléchargements pour tous',
    turnOffDownloadsButton: 'Désactiver',
    turnOffDownloadsConfirm:
      'Tous les utilisateurs et tous les groupes perdent l’autorisation de télécharger, y compris dans les applications Jellyfin déjà connectées. Vous pouvez la rendre à un utilisateur ou à un groupe depuis sa page, dans Accès.',
    turningOffDownloads: 'Désactivation…',
    downloadsTurnedOff: (count: number) =>
      count === 0
        ? 'Personne ne pouvait télécharger.'
        : count === 1
          ? '1 utilisateur ne peut plus télécharger.'
          : `${count} utilisateurs ne peuvent plus télécharger.`,
    lastAdminHelp:
      'Le dernier administrateur actif ne peut être ni supprimé, ni rétrogradé, ni désactivé.',
    updated: 'Modifications enregistrées.',
    moreActions: (name: string) => `Autres actions pour ${name}`,
    disable: 'Désactiver',
    enable: 'Réactiver',
    disableTitle: (name: string) => `Désactiver ${name}\u202f?`,
    disabling: 'Désactivation…',
    disabledNow: (name: string) => `${name} a été désactivé.`,
    enabledNow: (name: string) => `${name} peut de nouveau se connecter.`,
    disableConfirm: (name: string, devices: number | null) =>
      `${name} ne peut plus se connecter jusqu’à ce que vous réactiviez la connexion. ${
        devices === null
          ? 'Tous ses appareils sont déconnectés'
          : devices === 0
            ? 'Aucun de ses appareils n’est connecté'
            : devices === 1
              ? 'Son appareil est déconnecté'
              : `Ses ${devices} appareils sont déconnectés`
      }, et les liens qu’il a partagés cessent de fonctionner.`,
    makeAdministrator: 'Rendre administrateur',
    makeAdministratorTitle: (name: string) => `Rendre ${name} administrateur\u202f?`,
    makeAdministratorConfirm: (name: string, group: string | null) =>
      `${name} peut alors gérer les utilisateurs et les paramètres du serveur, et le compte ne prend jamais fin.${
        group === null
          ? ''
          : ` ${name} quitte aussi le groupe ${group}\u202f: ses valeurs restent comme ses propres réglages.`
      }`,
    removeAdministrator: 'Retirer les droits d’administrateur',
    removeAdministratorTitle: (name: string) =>
      `Retirer les droits d’administrateur de ${name}\u202f?`,
    removeAdministratorConfirm: (name: string) =>
      `${name} ne peut plus gérer les utilisateurs ni les paramètres du serveur, et devient un membre avec les autorisations de la section Accès.`,
    signOutAll: 'Déconnecter tous les appareils',
    signOutAllConfirm: (name: string) =>
      `Déconnecter tous les appareils Jellyfin de ${name}\u202f? Chaque application devra se reconnecter.`,
    signingOutAll: 'Déconnexion…',
    signedOutAll: (count: number) =>
      count === 0
        ? 'Aucun appareil n’était connecté.'
        : count === 1
          ? '1 appareil a été déconnecté.'
          : `${count} appareils ont été déconnectés.`,
    metadataLanguageTitle: 'Langue des métadonnées',
    metadataLanguageHelp:
      'La langue des noms, des résumés et des images des titres dans les applis de cet utilisateur, quand l’un des addons du serveur les décrit dans cette langue\u202f; les titres qu’aucun addon n’y décrit gardent la description du serveur. Les genres, les classifications et les personnes restent les mêmes pour tous\u202f: le contrôle parental et les genres bloqués jugent chaque utilisateur de la même façon. Les noms que Polyfin crée lui-même la suivent quand Polyfin la parle\u202f: anglais, français, allemand, espagnol, italien ou portugais.',
    metadataLanguageNone:
      'Aucun addon du serveur n’a encore de langue. Donnez-en une à un addon sur sa page, dans Contenu › Sources.',
    webThemeTitle: 'Thème du lecteur web',
    webThemeHelp:
      'L’apparence du lecteur web pour cet utilisateur, sur chaque navigateur où il se connecte\u202f: le thème du serveur, LumaaGlaass, l’apparence de jellyfin-web, plus légère, pour les téléviseurs et les téléphones anciens, ou le thème personnalisé tant qu’il a un texte. Les navigateurs trop anciens pour LumaaGlaass prennent d’eux-mêmes l’apparence de jellyfin-web.',
    webThemeChange: 'Lui permettre de le changer',
    webThemeChangeHelp:
      'Dans Mon compte › Thème du lecteur web. Désactivé, le thème choisi ici reste le sien.',
    moonfinTitle: 'Moonfin',
    moonfinSectionHelp:
      'Les applications Moonfin trouvent le compagnon de Polyfin pour cet utilisateur\u202f: ses réglages synchronisés entre ses appareils, les notes MDBList et les compléments TMDB.',
    moonfinRow: 'Compagnon',
    moonfinHelp:
      'Le réglage du serveur suit Servir le compagnon de Moonfin, dans Paramètres › Moonfin.',
    moonfinChange: 'Lui permettre de le changer',
    moonfinChangeHelp: 'Dans Mon compte › Moonfin. Désactivé, le choix fait ici reste le sien.',
    moonfinResetTitle: (name: string) =>
      `Réinitialiser les réglages synchronisés de ${name}\u202f?`,
    moonfinResetConfirm:
      'Polyfin oublie les réglages que les applications Moonfin ont synchronisés pour cet utilisateur. Ses appareils repartent ensuite des valeurs par défaut du serveur.',
    audioRegionTitle: 'Région audio',
    audioRegionHelp:
      'Le doublage que cet utilisateur préfère quand une langue est doublée à part pour une région, comme le français du Québec. Elle s’applique à la langue audio choisie dans ses applis, sinon celle du serveur, quand c’est la langue de la région, et la choisit quand aucune ne l’est\u202f: dans cette langue, les pistes audio de la région sont lues en premier, et ses versions passent en premier quand le serveur trie les versions par langue.',
    parentalTitle: 'Contrôle parental',
    maxRating: 'Classification maximale',
    maxRatingHelp:
      'Les classifications du Pays des classifications du serveur, choisi dans Paramètres › Général. Les titres classés au-delà de cette limite dans ce pays sont masqués pour cet utilisateur.',
    noLimit: 'Aucune limite',
    blockUnratedMovies: 'Bloquer les films non classés',
    blockUnratedShows: 'Bloquer les séries non classées',
    ratingLimit: (rating: string) => `Jusqu’à ${rating}`,
    ratingAge: (age: number) => `${age} ans`,
    devicesTitle: 'Appareils',
    delete: 'Supprimer l’utilisateur',
    deleteConfirm: (name: string) =>
      `Supprimer ${name}\u202f? Ses appareils seront déconnectés et cette action est irréversible.`,
    deleting: 'Suppression…',
    deleted: (name: string) => `${name} a été supprimé.`,
    canAddAddons: 'Peut ajouter ses propres addons',
    canAddAddonsHelp:
      'Cet utilisateur peut ajouter ses propres addons Stremio, et faire des listes intelligentes, depuis sa page Mes sources. Sinon, ses addons et listes intelligentes sont conservés mais pas utilisés.',
    noPersonalAddons: 'Sans addons personnels',
    blockedUntil: (time: string) => `Bloqué jusqu’à ${time}`,
    blockedHelp:
      'Trop de mots de passe faux ont été saisis pour ce compte depuis une même adresse\u202f: les connexions depuis cette adresse sont refusées jusqu’à cette heure, même avec le bon mot de passe. Les autres adresses, et les appareils que le compte a déjà utilisés, se connectent toujours.',
    unblock: 'Débloquer',
    unblocking: 'Déblocage…',
    unblocked: 'Le compte est débloqué.',
    twoStepOn: 'La connexion en deux étapes est activée.',
    twoStepHelp:
      'Si cet utilisateur a perdu le téléphone de son application d’authentification et n’a plus de code de secours, désactivez-la\u202f: il se connecte avec son mot de passe seul, puis la configure de nouveau depuis Mon compte.',
    turnOffTwoStep: 'Désactiver la connexion en deux étapes',
    turningOffTwoStep: 'Désactivation…',
    turnOffTwoStepTitle: (name: string) =>
      `Désactiver la connexion en deux étapes de ${name}\u202f?`,
    turnOffTwoStepConfirm: (name: string) =>
      `${name} se connecte alors avec son mot de passe seul. Le journal d’activité indique que vous l’avez désactivée.`,
    twoStepTurnedOff: 'La connexion en deux étapes est désactivée pour cet utilisateur.',
    playbackAccessTitle: 'Lecture et accès',
    maxPlaybacks: 'Lectures en même temps (0 = pas de limite)',
    maxPlaybacksHelp:
      'Le nombre d’appareils de cet utilisateur qui peuvent lire en même temps. Il peut toujours se connecter sur d’autres appareils.',
    maxBitrate: 'Qualité maximale',
    maxBitrateHelp:
      'Au-delà, la vidéo est convertie si cet utilisateur peut utiliser la conversion\u202f; sinon, une version plus légère est lue.',
    bitrateNoLimit: 'Pas de limite',
    bitrate4k: '40 Mbit/s (4K)',
    bitrate1080High: '20 Mbit/s (1080p, haute qualité)',
    bitrate1080: '10 Mbit/s (1080p)',
    bitrate720: '4 Mbit/s (720p)',
    bitrate480: '2 Mbit/s (480p)',
    bitrateOther: (mbits: string) => `${mbits} Mbit/s`,
    liveTv: 'TV en direct',
    liveTvHelp: 'Montre les chaînes de TV en direct à cet utilisateur.',
    syncPlay: 'Regarder ensemble',
    syncPlayHelp:
      'Lire le même titre en même temps que d’autres, dans les applications Jellyfin qui le proposent.',
    syncPlayCreateAndJoin: 'Créer et rejoindre des groupes',
    syncPlayJoin: 'Rejoindre seulement',
    syncPlayNone: 'Non',
    remoteControl: 'Peut contrôler les applis des autres utilisateurs',
    remoteControlHelp:
      'Permet à cet utilisateur de lancer, mettre en pause ou envoyer des messages aux applications Jellyfin des autres utilisateurs. Chacun peut contrôler ses propres applications.',
    liveTvManagement: 'Peut enregistrer la TV en direct',
    liveTvManagementHelp: 'Programmer et supprimer des enregistrements.',
    localFirst: 'Lire d’abord les fichiers locaux',
    localFirstHelp:
      'Place les versions des dossiers locaux et des partages réseau avant les autres dans les menus de versions de cet utilisateur, quoi que dise «\u202fTrier les versions par\u202f», pour que la lecture commence par elles. Les autres utilisateurs gardent l’ordre du serveur.',
    boostVolume: 'Augmenter le volume dans le lecteur web',
    boostVolumeHelp:
      'Rend les vidéos plus fortes dans le lecteur web de cet utilisateur, dans un navigateur et dans les applications Jellyfin pour Android et iOS\u202f: environ 8 dB sur les passages calmes et 5 dB sur les passages forts, les crêtes tenues près de la pleine échelle. Le navigateur fait le travail, mais pour qu’il atteigne les flux des addons, le serveur envoie lui-même ces flux au lecteur web de cet utilisateur au lieu de l’envoyer à leur source, ce qui prend de la bande passante au serveur. Les lecteurs propres aux applications ne sont pas concernés, ni les flux qu’un iPhone ou un iPad lit en HLS.',
    convertSound: 'Convertir le son pour l’égaliser',
    convertSoundHelp:
      'Le serveur convertit le son des vidéos et des chaînes de cet utilisateur et l’égalise à -16 LUFS, l’image copiée, pour que chaque application le lise plus fort et de façon égale. Le prix\u202f: rien n’est lu directement, chaque lecture prend un peu du processeur du serveur, et le son multicanal arrive à un ampli converti plutôt que dans sa piste d’origine.',
    visibleLibrariesTitle: 'Bibliothèques visibles',
    visibleLibrariesHelp:
      'Les bibliothèques du serveur que les applications de cet utilisateur affichent. Les bibliothèques ajoutées plus tard sont affichées. Ce choix ne bloque aucun titre\u202f: on peut toujours les trouver dans d’autres bibliothèques, par la recherche ou par un lien. Pour bloquer des titres, utilisez le contrôle parental ou les genres bloqués.',
    noServerLibraries: 'Le serveur n’a pas encore de bibliothèque.',
    blockedGenresTitle: 'Genres bloqués',
    blockedGenresHelp:
      'Les titres de l’un de ces genres sont masqués partout pour cet utilisateur, comme ceux qui dépassent la limite du contrôle parental.',
    genre: 'Genre',
    genreHint: 'Choisissez un genre des bibliothèques du serveur, ou tapez-en un.',
    addGenre: 'Ajouter',
    removeGenre: (genre: string) => `Retirer ${genre}`,
    noBlockedGenres: 'Aucun genre n’est bloqué.',
    liveTvChannelsTitle: 'Chaînes de TV en direct',
    liveTvChannelsHelp:
      'Les chaînes des sources de TV en direct du serveur que cet utilisateur voit, choisies par groupe et par chaîne. Les chaînes masquées n’apparaissent ni dans la liste des chaînes, ni dans le guide, les recherches, le Replay, les enregistrements, les programmations ou les rappels, et ne se lisent pas. Les sources propres de l’utilisateur ne sont pas limitées.',
    channelsMode: 'Chaînes',
    channelsAll: 'Toutes',
    channelsOnly: 'Seulement celles-ci',
    channelsExcept: 'Toutes sauf celles-ci',
    channelsOnlyHelp: 'Seuls les groupes et les chaînes cochés sont affichés.',
    channelsExceptHelp: 'Les groupes et les chaînes cochés sont masqués.',
    channelGroups: 'Groupes',
    filterChannelGroups: 'Filtrer les groupes',
    moreChannelGroups: (count: number) => `${count} de plus\u202f: filtrez pour les trouver.`,
    newChannelGroup: 'Nouveau',
    noChannelGroups: 'Les sources de TV en direct du serveur n’ont encore aucune chaîne.',
    singleChannels: 'Chaînes',
    searchChannels: 'Rechercher une chaîne par nom ou par numéro',
    tickedChannels: 'Chaînes cochées',
    noTickedChannels: 'Aucune chaîne cochée.',
    goneChannel: 'Chaîne qui n’est plus listée',
    removeChannel: (name: string) => `Retirer ${name}`,
    moreChannels: (count: number) => `${count} de plus\u202f: recherchez pour les trouver.`,
    hideNewChannelGroups: 'Masquer les chaînes des groupes ajoutés plus tard',
    hideNewChannelGroupsHelp:
      'Les groupes qu’une source ajoute après l’enregistrement sont masqués. Ils apparaissent ici cochés, marqués «\u202fNouveau\u202f», jusqu’au prochain enregistrement.',
    allowedHoursTitle: 'Horaires autorisés',
    allowedHoursHelp:
      'Si des horaires sont définis, cet utilisateur ne peut se connecter et utiliser le serveur que pendant ces horaires, à l’heure du serveur. En dehors, ses applications sont refusées.',
    noAllowedHours: 'Aucun horaire\u202f: cet utilisateur peut utiliser le serveur à toute heure.',
    day: 'Jour',
    from: 'De',
    to: 'À',
    addHours: 'Ajouter un horaire',
    removeHours: 'Retirer',
    hoursOrder: 'Chaque heure de fin doit venir après son heure de début.',
    days: {
      Sunday: 'Dimanche',
      Monday: 'Lundi',
      Tuesday: 'Mardi',
      Wednesday: 'Mercredi',
      Thursday: 'Jeudi',
      Friday: 'Vendredi',
      Saturday: 'Samedi',
      Everyday: 'Tous les jours',
      Weekday: 'En semaine (du lundi au vendredi)',
      Weekend: 'Le week-end',
    },
    canManageCollections: 'Peut gérer les collections',
    canManageCollectionsHelp:
      'Permet à cet utilisateur de créer des collections de titres dans les applications Jellyfin, d’y ajouter ou d’en retirer des titres, et de les supprimer. Tous les utilisateurs voient les collections, chacun avec seulement les titres qu’il a le droit de voir.',
    resetPinRequested: 'Réinitialisation du mot de passe demandée\u202f: code',
    resetPinValidUntil: (time: string) => `, valable jusqu’à ${time}`,
    resetPinHelp:
      'Donnez ce code à l’utilisateur\u202f: il se connecte avec, et ce code devient son nouveau mot de passe.',
    canManageSubtitles: 'Peut gérer les sous-titres',
    canManageSubtitlesHelp:
      'Permet à cet utilisateur d’ajouter des fichiers de sous-titres aux titres depuis ses applications Jellyfin, et d’y chercher les sous-titres des addons.',
    canShare: 'Peut partager des titres',
    canShareHelp:
      'Permet à cet utilisateur de donner un film ou un épisode à quelqu’un qui n’a pas de compte, grâce à un lien qui expire, depuis Mon compte ou la page d’un titre dans le lecteur web, tant que Paramètres › Sécurité › «\u202fAutoriser les liens de partage\u202f» est activé. Le désactiver révoque ses liens.',
    remoteAccess: 'Peut se connecter depuis l’extérieur du réseau local',
    remoteAccessHelp:
      'Permet à cet utilisateur de se connecter, de parcourir et de lire depuis n’importe où. Désactivé, il ne le peut que depuis le réseau local, même administrateur, tel que les Proxys connus de Paramètres › Sécurité le définissent. Les liens qu’il partage restent lisibles partout.',
    remoteAccessUnknownProxy:
      'La page Santé voit un proxy inverse absent des Proxys connus\u202f: tous ceux qui passent par lui comptent comme extérieurs au réseau local, et cet utilisateur est donc refusé à travers lui, même depuis le réseau local.',
    openKnownProxies: 'Ouvrir les Proxys connus',
    shareLinksTitle: 'Liens partagés',
    shareLinksHelp:
      'Les liens que cet utilisateur a créés pour partager un film ou un épisode. «\u202fRévoquer\u202f» en arrête un tout de suite.',
    qualityGroup: 'Groupe de qualité',
    qualityGroupHelp:
      'La meilleure définition proposée à cet utilisateur. Les versions de définition supérieure sont écartées tant qu’une autre convient\u202f; si aucune ne convient, elles sont converties, ou refusées si cet utilisateur ne peut pas utiliser la conversion. La TV en direct est aussi convertie. Seules les versions qui conviennent sont téléchargées telles quelles\u202f; avec «\u202fTéléchargements convertis\u202f» dans Paramètres › Conversion (transcodage), les applis qui le demandent téléchargent les autres converties.',
    qualityGroupOriginal: 'D’origine (sans limite)',
    member: 'Membre',
    lastActivityLabel: 'Dernière activité\u202f:',
    adminApp: 'Appli d’administration',
    active: 'Actif',
    pinRequested: 'PIN demandé',
    emptyHelp:
      'Créez un compte pour chaque personne qui regarde ici, puis connectez-vous avec depuis une application Jellyfin.',
    devicesEmptyHelp:
      'Les applications apparaissent ici dès qu’elles se connectent avec ce compte.',
    notFound: 'Utilisateur introuvable',
    notFoundHelp:
      'Cet utilisateur n’existe plus, ou l’adresse est fausse. Choisissez un utilisateur dans la liste.',
    backToUsers: 'Retour aux utilisateurs',
    sectionsLabel: 'Sections de l’utilisateur',
    profileTitle: 'Nom et mot de passe',
    accessHelp: 'Chaque changement est enregistré tout de suite.',
    noServerLibrariesHelp:
      'Ajoutez une bibliothèque dans Contenu › Bibliothèques, puis choisissez ici celles que cet utilisateur voit.',
    moreTitle: 'Imports et téléchargements',
    turnOffDownloadsSummary:
      'Chaque utilisateur et chaque groupe perd le droit de télécharger, une fois confirmé.',
    libraryShown: 'Affichée',
    libraryHidden: 'Masquée',
    draftInvalid: 'Une section a une erreur à corriger avant d’enregistrer.',
    watching: (title: string) => `Regarde ${title}`,
    pausedOn: (title: string) => `En pause\u202f: ${title}`,
    positionOf: (position: string, total: string) => `${position} sur ${total}`,
    metadataLanguageRow: 'Langue des titres',
    webThemeRow: 'Thème',
    audioRegionRow: 'Région du doublage',
    advancedOptions: 'Options avancées',
    /** The heading words of a user's sections. */
    navAccount: 'Compte',
    navPreferences: 'Préférences',
    navLimits: 'Limites',
    navActivity: 'Activité',
    jellyfinImport: {
      summary: 'Les comptes et les données de visionnage d’un serveur Jellyfin, Emby ou Plex.',
      open: 'Importer depuis un autre serveur',
      title: 'Importer depuis un autre serveur',
      description:
        'Reprenez les comptes d’un serveur Jellyfin, Emby ou Plex et ce qu’ils ont regardé. Les données de Polyfin sont seulement complétées, et rien n’est écrit sur l’autre serveur. Les mots de passe ne sont pas repris\u202f: choisissez-en un pour chaque nouveau compte, ou gardez celui avec lequel l’utilisateur se connecte.',
      serverKind: 'Serveur',
      servers: {
        jellyfin: 'Jellyfin',
        emby: 'Emby',
        plex: 'Plex',
      },
      serverKindHelp: {
        jellyfin: 'Jellyfin, ou un serveur qui parle son API.',
        emby: 'Emby, avec ses propres clés d’API et utilisateurs.',
        plex: 'Plex Media Server, lu avec le jeton de son propriétaire.',
      },
      connectTitle: (server: string) => `Se connecter à ${server}`,
      connectHelp:
        'L’adresse, la clé et les mots de passe servent seulement à cette importation\u202f: Polyfin ne les enregistre pas.',
      address: 'Adresse du serveur',
      addressHelp: (server: string) =>
        `L’adresse à laquelle ${server} s’ouvre dans un navigateur. Une adresse du réseau local fonctionne.`,
      plexAddressHelp:
        'L’adresse de Plex Media Server lui-même, en général sur le port 32400. Une adresse du réseau local fonctionne.',
      connectWith: 'Se connecter avec',
      withApiKey: 'Une clé d’API',
      withAccount: 'Un compte utilisateur',
      apiKey: 'Clé d’API',
      apiKeyHelp:
        'Créez-en une dans le tableau de bord de Jellyfin, sous Clés API\u202f: elle lit les données de visionnage de tous les utilisateurs.',
      embyApiKeyHelp:
        'Créez-en une dans les paramètres d’Emby, sous Clés API\u202f: elle lit les données de visionnage de tous les utilisateurs. La clé d’un utilisateur n’est pas acceptée\u202f: Emby ne dit pas à qui elle appartient.',
      plexToken: 'Jeton Plex',
      plexTokenHelp:
        'Le jeton du propriétaire du serveur, avec lequel Polyfin ne fait que lire le serveur. Pour le trouver, ouvrez Plex dans un navigateur, connecté avec le compte du propriétaire. Ouvrez le menu d’un film, choisissez Obtenir des infos, puis Afficher le XML\u202f: l’adresse de la page qui s’ouvre se termine par X-Plex-Token= suivi du jeton. Copiez ce qui suit.',
      accountName: 'Nom d’utilisateur',
      accountNameHelp: (server: string) =>
        `Le compte d’un administrateur liste tous les utilisateurs. Polyfin se connecte comme les applis de ${server}, puis se déconnecte.`,
      accountPassword: 'Mot de passe',
      accountPasswordHelp: 'Laissez vide si le compte n’en a pas.',
      connect: 'Se connecter',
      connecting: 'Connexion…',
      chooseTitle: 'Choisir qui importer',
      chooseHelp: (server: string, product: string, version: string) =>
        `${server}, ${product} ${version}. Pour chaque utilisateur, choisissez le compte Polyfin dans lequel importer, ou créez-en un.`,
      changeServer: 'Changer de serveur',
      noUsers: (product: string) => `Ce serveur ${product} n’a aucun utilisateur.`,
      lastActivityLabel: 'Dernière activité\u202f:',
      importAs: 'Importer dans',
      skip: 'Ne pas importer',
      newUser: 'Nouvel utilisateur',
      watchData: 'Importer les données de visionnage',
      watchDataHelp: 'Titres vus avec leurs dates, points de reprise et favoris.',
      plexOwnerWatchDataHelp:
        'Titres vus avec leurs dates et leur nombre de lectures, points de reprise et notes.',
      plexWatchDataHelp:
        'Les titres que ce compte a lus jusqu’au bout sur ce serveur, d’après l’historique de lecture de Plex, avec leurs dates et leur nombre de lectures. Les titres qu’il a marqués comme vus ou synchronisés depuis son compte Plex, et ses points de reprise, restent sur Plex.',
      watchDataNeeded: 'Sans elles, rien n’est importé pour cet utilisateur.',
      extras: {
        title: 'Reprendre aussi',
        ratings: 'Notes',
        ratingsHelp:
          'Les notes de chaque utilisateur, de 0 à 10, telles quelles. Un pouce levé sans note devient un favori. Une note que Polyfin a déjà est gardée.',
        collections: 'Collections',
        collectionsHelp:
          'Les collections du serveur, en collections Polyfin que chaque utilisateur voit, avec les titres trouvés. Une collection dont aucun titre n’est trouvé n’est pas créée.',
        playlists: 'Playlists',
        playlistsHelp:
          'Les playlists vidéo de chaque utilisateur, en playlists à lui, dans leur ordre, avec les titres trouvés.',
        plexHelp:
          'Plex ne donne les notes et les playlists que des comptes lus avec leur propre jeton\u202f: celui du propriétaire, et ceux des autres une fois que vous vous connectez à Plex en tant que propriétaire.',
      },
      plexNotice:
        'Avec le jeton du propriétaire, Plex laisse Polyfin lire les titres vus, les points de reprise et les notes du propriétaire. Des autres comptes, il ne donne que leur historique de lecture sur ce serveur\u202f: les titres qu’ils y ont lus jusqu’au bout. Les titres qu’ils ont marqués comme vus sans les lire, ceux synchronisés depuis leur compte Plex, leurs points de reprise et leurs notes n’y figurent pas. Pour lire les données de visionnage de chaque compte, connectez-vous avec Plex en tant que propriétaire, ci-dessus. Plex n’a pas de favoris à importer.',
      plexOwner: {
        title: 'Lire chaque compte avec Plex',
        help: 'Connectez-vous avec Plex en tant que propriétaire de ce serveur. Plex donne alors à Polyfin le jeton de chaque compte avec lequel le serveur est partagé, et Polyfin y lit ce que le compte a vu, marqué comme vu ou synchronisé, ses points de reprise et ses notes, pas seulement ses lectures ici. Les profils de votre Plex Home sont lus avec leur code PIN, quand ils en ont un.',
        signIn: 'Se connecter avec Plex en tant que propriétaire',
        checking: 'Plex est interrogé sur les comptes dont il donne le jeton…',
        signedInAs: (name: string) =>
          `Connecté à Plex en tant que ${name}, propriétaire du serveur.`,
        signOut: 'Se déconnecter de Plex',
        notice:
          'Polyfin lit chaque compte ci-dessous avec le jeton que Plex donne au propriétaire pour lui, comme les applications Plex de ce compte lisent ce serveur. Les jetons ne servent qu’à cet import\u202f: ils ne sont jamais conservés, et votre connexion à Plex est fermée à la fin de l’import.',
        all: 'Tout\u202f: les titres vus, marqués comme vus ou synchronisés, les points de reprise et les notes.',
        pin: 'Un profil Plex Home avec un code PIN\u202f: tout avec son code PIN, seulement ses lectures sur ce serveur sans lui.',
        plays:
          'Seulement ses lectures sur ce serveur, d’après l’historique de lecture de Plex\u202f: Plex ne donne pas de jeton pour ce compte.',
        everything: 'Tout',
        playsOnly: 'Lectures seulement',
        pinLabel: 'Code PIN du profil',
        pinHelp: (name: string) =>
          `Le code PIN que ${name} demande sur Plex. Laissé vide, seules ses lectures sont lues.`,
      },
      ownerNotice: (owner: string | null, signedIn: boolean) =>
        `${signedIn ? `Connecté avec le compte ${owner ?? 'd’un utilisateur'}, Polyfin ne lit que ses données de visionnage.` : `Cette clé appartient à ${owner ?? 'un utilisateur'}\u202f: elle ne lit que ses données de visionnage.`} Pour importer celles d’un autre utilisateur, saisissez le mot de passe de son compte sur le serveur\u202f: Polyfin se connecte en tant que lui pour les lire. Sans lui, son compte peut quand même être créé.`,
      ownerOnlyNotice: (owner: string | null, signedIn: boolean) =>
        `${signedIn ? `Connecté avec le compte ${owner ?? 'de cet utilisateur'}` : `Cette clé appartient à ${owner ?? 'un utilisateur'}`}, qui n’est pas administrateur de ce serveur\u202f: Polyfin n’importe que ce compte. Pour lister les autres utilisateurs du serveur, connectez-vous avec le compte d’un administrateur ou une clé d’API.`,
      serverPassword: (server: string) => `Mot de passe sur ${server}`,
      serverPasswordHelp: (user: string) =>
        `Polyfin se connecte avec le compte ${user} pour lire ses données de visionnage, puis se déconnecte. Laissez vide si le compte n’en a pas.`,
      keepPassword: 'Garder ce mot de passe dans Polyfin',
      keepPasswordHelp:
        'Le nouveau compte se connecte à Polyfin avec le même mot de passe, s’il a au moins 8 caractères.',
      nothingToImport:
        'Choisissez un utilisateur à créer, ou des données de visionnage à importer.',
      start: 'Lancer l’importation',
      starting: 'Lancement…',
      started: (created: number, importing: boolean) =>
        created === 0
          ? 'L’importation a commencé.'
          : `${created === 1 ? '1 utilisateur créé.' : `${created} utilisateurs créés.`}${importing ? ' L’importation a commencé.' : ''}`,
      currentTitle: 'Importation en cours',
      lastTitle: 'Dernière importation',
      startedLabel: 'Commencée',
      endedLabel: 'Terminée',
      startedBy: (name: string, own: boolean) =>
        own ? `Historique de ${name}, depuis Mon compte` : `Lancée par ${name}`,
      stop: 'Arrêter l’importation',
      stopping: 'Arrêt…',
      states: {
        running: 'En cours',
        done: 'Terminée',
        stopped: 'Arrêtée',
        failed: 'Échouée',
      },
      problems: {
        jellyfin_unreachable: (server: string) =>
          `${server} est devenu injoignable pendant l’importation. Ce qui a été importé est gardé.`,
        jellyfin_key_refused: (server: string) =>
          `${server} a refusé la clé d’API pendant l’importation\u202f: elle a peut-être été révoquée. Ce qui a été importé est gardé.`,
        not_jellyfin: (server: string) =>
          `Le serveur a cessé de répondre comme ${server} pendant l’importation. Ce qui a été importé est gardé.`,
        internal: () =>
          'Polyfin a rencontré une erreur pendant l’importation\u202f: le journal du serveur donne le détail. Ce qui a été importé est gardé.',
        jellyfin_user_forbidden: () =>
          'Le serveur ne laisse pas cette clé lire les données de cet utilisateur. Importez-les avec une clé d’API du tableau de bord du serveur, ou avec sa propre clé.',
      },
      errors: {
        emby: {
          invalid_jellyfin_address:
            'Saisissez l’adresse du serveur Emby, par exemple http://192.168.1.10:8096.',
          jellyfin_key_refused:
            'Emby a refusé cette clé d’API. Créez-en une dans ses paramètres, sous Clés API, puis collez-la à nouveau.',
          jellyfin_sign_in_refused: 'Emby a refusé ce nom ou ce mot de passe.',
          jellyfin_sign_in_forbidden:
            'Emby ne laisse pas ce compte se connecter\u202f: il est peut-être désactivé, ou hors de ses horaires autorisés.',
          jellyfin_password_refused:
            'Emby a refusé ce mot de passe. Laissez vide si le compte n’en a pas.',
          jellyfin_unreachable:
            'Rien n’a répondu à cette adresse. Vérifiez-la, et qu’Emby est bien lancé.',
          not_jellyfin:
            'Un serveur a répondu à cette adresse, mais ce n’est pas Emby. Vérifiez l’adresse.',
        },
        plex: {
          invalid_jellyfin_address:
            'Saisissez l’adresse de Plex Media Server, par exemple http://192.168.1.10:32400.',
          jellyfin_key_refused:
            'Plex a refusé ce jeton. Copiez à nouveau le jeton du propriétaire.',
          jellyfin_key_limited:
            'Ce jeton ne peut pas lister les comptes du serveur\u202f: ce n’est pas celui du propriétaire. Utilisez le jeton du propriétaire.',
          jellyfin_unreachable:
            'Rien n’a répondu à cette adresse. Vérifiez-la, et que Plex Media Server est bien lancé.',
          not_jellyfin:
            'Un serveur a répondu à cette adresse, mais ce n’est pas Plex Media Server. Vérifiez l’adresse.',
        },
      },
      userStates: {
        waiting: 'En attente',
        reading: 'Lecture',
        saving: 'Enregistrement',
        done: 'Terminé',
        failed: 'Échoué',
      },
      notImported: 'Non importé',
      userMapping: (jellyfinName: string, userName: string) => `${jellyfinName} → ${userName}`,
      read: (count: number) => (count <= 1 ? `${count} élément lu` : `${count} éléments lus`),
      counts: (played: number, resumed: number, favorites: number) =>
        `${played <= 1 ? `${played} marqué vu` : `${played} marqués vus`}, ${resumed <= 1 ? `${resumed} point de reprise` : `${resumed} points de reprise`}, ${favorites <= 1 ? `${favorites} favori` : `${favorites} favoris`}`,
      upToDate: (count: number) => `${count} déjà dans Polyfin`,
      ratings: (count: number) => (count <= 1 ? `${count} noté` : `${count} notés`),
      collections: (count: number) =>
        count <= 1 ? `${count} collection créée` : `${count} collections créées`,
      playlists: (count: number) =>
        count <= 1 ? `${count} playlist créée` : `${count} playlists créées`,
      listTitles: (count: number) =>
        count <= 1
          ? `${count} titre ajouté aux listes déjà importées`
          : `${count} titres ajoutés aux listes déjà importées`,
      skipped: {
        collection: (name: string) =>
          `Collection «\u202f${name}\u202f»\u202f: aucun titre trouvé, elle n’a pas été créée.`,
        playlist: (name: string) =>
          `Playlist «\u202f${name}\u202f»\u202f: aucun titre trouvé, elle n’a pas été créée.`,
      },
      watchlist: (count: number) =>
        count <= 1
          ? `${count} ajouté à «\u202fÀ regarder\u202f»`
          : `${count} ajoutés à «\u202fÀ regarder\u202f»`,
      undated: (count: number) =>
        count <= 1
          ? `${count} point de reprise sans date, non ajouté`
          : `${count} points de reprise sans date, non ajoutés`,
      nothingAdded: {
        up_to_date: () =>
          'Tout ce qui a été lu était déjà dans Polyfin\u202f: il n’y avait rien à ajouter.',
        nothing_played: (server: string) =>
          `${server} ne liste rien de vu, en cours ni favori pour cet utilisateur.`,
        no_sections: () =>
          'Ce serveur Plex n’a aucune bibliothèque de films ou de séries\u202f: il n’y avait rien à lire.',
        plex_owner_nothing_watched: () =>
          'Le propriétaire n’a rien de vu ni en cours dans les bibliothèques de films et de séries de ce serveur.',
        plex_nothing_watched: () =>
          'Ce compte n’a rien de vu, en cours ni noté dans les bibliothèques de films et de séries de ce serveur.',
        plex_no_history: () =>
          'Plex ne liste aucune lecture de ce compte sur ce serveur. Son historique de lecture ne contient que les titres lus jusqu’au bout sur ce serveur\u202f: les titres marqués comme vus sans être lus, ou synchronisés depuis le compte Plex, n’y figurent pas. Pour tout reprendre, points de reprise compris, connectez-vous avec Plex en tant que propriétaire dans cet import, avec le code PIN d’un profil Plex Home qui en a un, ou la personne se connecte avec Plex dans Mon compte › Importer depuis un autre serveur.',
      },
      unmatchedHelp: 'Ces titres n’ont pas été importés\u202f: la raison dit pourquoi.',
      kinds: {
        movie: 'Film',
        episode: 'Épisode',
        series: 'Série',
      },
      reasons: {
        no_identifier: 'Aucun identifiant IMDb, TMDB ou TVDB',
        not_found: 'Absent de Polyfin',
        not_in_library: 'Plus dans les bibliothèques de Plex',
        other_episode_order: 'Numéroté selon un autre ordre des épisodes de TheTVDB',
        episode_not_placed: 'Numéroté autrement\u202f: aucun épisode ne correspond sûrement',
      },
    },
    appImport: {
      summary:
        'Les données de visionnage d’un utilisateur, depuis son compte sur une app bâtie sur des addons.',
      open: 'Importer depuis une appli',
      title: 'Importer depuis une appli',
      description:
        'Reprenez les données de visionnage et la bibliothèque d’un utilisateur depuis son compte sur une appli basée sur des addons, avec ses identifiants pour l’appli. Les données de Polyfin sont seulement complétées. Les utilisateurs peuvent aussi importer les leurs, sous Mon compte.',
      user: 'Dans le compte de',
      userHelp:
        'L’utilisateur de Polyfin dont l’importation complète les données de visionnage et les addons.',
    },
    letterboxdImport: {
      summary: 'Les films d’un utilisateur, depuis son fichier d’export Letterboxd.',
      open: 'Importer depuis Letterboxd',
      title: 'Importer depuis Letterboxd',
      description:
        'Reprenez les films d’un utilisateur depuis son fichier d’export Letterboxd\u202f: ce qu’il a vu, sa watchlist et ses notes. Les données de Polyfin sont seulement complétées. Les utilisateurs peuvent aussi importer le leur, sous Mon compte.',
      user: 'Dans le compte de',
      userHelp: 'L’utilisateur de Polyfin dont l’importation complète les données de visionnage.',
    },
  },
  invites: {
    title: 'Liens d’invitation',
    create: 'Créer un lien d’invitation',
    empty: 'Aucun lien d’invitation pour le moment.',
    emptyHelp:
      'Un lien d’invitation permet aux personnes à qui vous l’envoyez de créer leur propre compte, avec les paramètres que vous choisissez.',
    maxUses: 'Comptes qu’il peut créer',
    maxUsesHelp: 'De 1 à 100. 1 par défaut.',
    expires: 'Expiration',
    after: (days: number) => (days === 1 ? 'Après 1 jour' : `Après ${days} jours`),
    never: 'Jamais',
    accountsEnd: 'Fin des comptes',
    accountsEndHelp:
      'Chaque compte que le lien crée prend fin exactement ce nombre de jours après sa création, à la même heure, comme se compte l’expiration du lien.',
    accountsEndAfter: (days: number) =>
      days === 1
        ? 'Les comptes prennent fin après 1 jour'
        : `Les comptes prennent fin après ${days} jours`,
    model: 'Paramètres de',
    modelHelp:
      'Les nouveaux comptes reprennent les autorisations, les bibliothèques visibles, les genres bloqués, les heures autorisées, le contrôle parental, les limites de lecture et d’accès et le groupe de qualité de cet utilisateur. Ils ne sont jamais administrateurs.',
    newUser: 'Un nouvel utilisateur, comme avec Créer un utilisateur',
    submit: 'Créer le lien',
    creating: 'Création…',
    createdTitle: 'Lien d’invitation créé',
    createdNotice: 'Copiez ce lien maintenant\u202f: il n’est affiché que cette fois.',
    copy: 'Copier le lien',
    copied: 'Lien copié.',
    done: 'Terminé',
    uses: (uses: number, maxUses: number) =>
      maxUses === 1
        ? `${uses} compte créé sur 1`
        : `${uses} ${uses <= 1 ? 'compte créé' : 'comptes créés'} sur ${maxUses}`,
    settingsOf: (name: string) => `Paramètres de ${name}`,
    newUserSettings: 'Paramètres d’un nouvel utilisateur',
    expiresLabel: 'Expire',
    expiredLabel: 'Expiré',
    neverExpires: 'N’expire jamais',
    createdBy: (name: string) => `Créé par ${name}`,
    createdByDeleted: 'Créé par un utilisateur supprimé',
    states: {
      active: 'Actif',
      used_up: 'Épuisé',
      expired: 'Expiré',
      revoked: 'Révoqué',
    },
    revoke: 'Révoquer',
    revokeTitle: 'Révoquer ce lien d’invitation\u202f?',
    revokeConfirm:
      'Le lien cesse aussitôt de fonctionner. Les comptes déjà créés grâce à lui sont conservés.',
    revoking: 'Révocation…',
    revoked: 'Le lien d’invitation est révoqué.',
    openLinks: 'Liens d’invitation ouverts',
    noneOpen: 'Aucun lien d’invitation n’est ouvert.',
    closedLinks: (count: number) => (count <= 1 ? `${count} lien fermé` : `${count} liens fermés`),
  },
  groups: {
    tabsLabel: 'Utilisateurs et groupes',
    title: 'Groupes',
    description:
      'Un groupe réunit les limites de la page d’un utilisateur. Ses membres le suivent\u202f: une modification du groupe les atteint tous aussitôt.',
    listTitle: 'Groupes',
    empty: 'Aucun groupe pour le moment.',
    emptyHelp:
      'Créez un groupe pour régler en une fois les autorisations, les limites de lecture, le contrôle parental, les bibliothèques, les genres et les horaires de plusieurs comptes.',
    create: 'Créer un groupe',
    name: 'Nom',
    nameTaken: 'Ce nom est déjà utilisé par un autre groupe.',
    nameRule: 'De 1 à 64 caractères, différent du nom des autres groupes.',
    copyFrom: 'Paramètres de',
    copyFromHelp:
      'Le groupe commence avec les autorisations, les limites de lecture et d’accès, le groupe de qualité, le contrôle parental, les bibliothèques visibles, les genres bloqués et les horaires autorisés de cet utilisateur.',
    submit: 'Créer le groupe',
    creating: 'Création…',
    created: (name: string) => `Le groupe ${name} a été créé.`,
    memberCount: (count: number) =>
      count === 0 ? 'Aucun membre' : count === 1 ? '1 membre' : `${count} membres`,
    notFound: 'Groupe introuvable',
    notFoundHelp: 'Il a peut-être été supprimé.',
    backToGroups: 'Retour aux groupes',
    sectionsLabel: 'Sections du groupe',
    pageHelp: 'Les changements enregistrés atteignent aussitôt les membres qui suivent le groupe.',
    updated: 'Le groupe a été mis à jour.',
    accessHelp:
      'Les autorisations que les membres reçoivent du groupe. Leur rôle, l’écran de connexion, «\u202fPeut se connecter\u202f» et la date de fin restent sur leur propre page.',
    delete: 'Supprimer le groupe',
    deleteTitle: (name: string) => `Supprimer le groupe ${name}\u202f?`,
    deleteConfirm:
      'Ses membres gardent les valeurs du groupe comme leurs propres réglages, que leur page peut ensuite modifier.',
    deleting: 'Suppression…',
    deleted: (name: string) => `Le groupe ${name} a été supprimé.`,
    membersTitle: 'Membres',
    membersHelp:
      'Un membre garde ses propres valeurs dans les sections qu’il choisit, que sa page peut modifier\u202f; il suit le groupe dans les autres.',
    noMembers: 'Aucun membre pour le moment.',
    noMembersHelp:
      'Ajoutez des membres ici, ou choisissez le groupe dans la section Accès de la page d’un utilisateur.',
    ownSettings: 'Réglages propres',
    followsHelp: 'Suit le groupe',
    ownSections: (sections: string) => `Propres\u202f: ${sections}`,
    addMembers: 'Ajouter des membres',
    addMembersTitle: (name: string) => `Ajouter des membres à ${name}`,
    addMembersHelp:
      'Les utilisateurs choisis suivent le groupe\u202f: ils prennent ses valeurs à la place des leurs. Les administrateurs ne peuvent pas rejoindre un groupe.',
    noCandidates: 'Personne à ajouter.',
    noCandidatesHelp:
      'Tous les utilisateurs qui ne sont pas administrateurs sont déjà dans ce groupe.',
    movesFrom: (name: string) => `Quitte le groupe ${name}`,
    add: 'Ajouter',
    adding: 'Ajout…',
    membersAdded: (count: number) =>
      count === 1 ? '1 membre a été ajouté.' : `${count} membres ont été ajoutés.`,
    group: 'Groupe',
    noGroup: 'Aucun groupe',
    groupHelp:
      'Un membre suit le groupe\u202f: ses valeurs s’appliquent, et cette page les affiche en lecture seule, sauf dans les sections gardées comme propres. Le quitter les garde comme les réglages propres de l’utilisateur.',
    administratorNoGroup:
      'Les administrateurs ne peuvent pas rejoindre un groupe, car leurs autorisations diffèrent.',
    administratorLeaves: (name: string) =>
      `Rendre cet utilisateur administrateur le retire du groupe ${name}.`,
    newAccountGroupHelp: 'Les comptes créés rejoignent ce groupe et le suivent.',
    newUserGroupHelp: 'L’utilisateur rejoint ce groupe et le suit.',
    valuesHelp:
      'Reprises du groupe, les valeurs changent avec lui. Propres, elles se règlent sur cette page, et les changements ultérieurs du groupe ne les touchent pas.',
    valuesFromGroup: (name: string) => `Du groupe ${name}`,
    valuesOwn: 'Propres à cet utilisateur',
    valuesOf: (section: string) => `Valeurs de ${section}`,
    followEverywhere: 'Suivre le groupe partout',
    follows: (name: string, following: number, total: number) =>
      following === total
        ? `Suit le groupe ${name} dans toutes les sections.`
        : following === 0
          ? `Dans le groupe ${name}, avec ses propres valeurs dans toutes les sections.`
          : `Suit le groupe ${name} dans ${following} sections sur ${total}.`,
    moreActions: (name: string) => `Autres actions pour le groupe ${name}`,
    openGroup: 'Ouvrir le groupe',
    joinTitle: 'Rejoindre le groupe\u202f?',
    joinConfirm: (user: string, group: string) =>
      `${user} rejoint ${group} et le suit\u202f: les valeurs du groupe remplacent les siennes dans Accès, Lecture et accès, Contrôle parental, Bibliothèques visibles, Genres bloqués et Horaires autorisés.`,
    join: 'Rejoindre',
    followSectionTitle: (section: string) => `Suivre le groupe pour ${section}\u202f?`,
    followSectionConfirm: (user: string, group: string, section: string) =>
      `${user} reprend les valeurs de ${group} dans ${section}\u202f: ses propres réglages y sont remplacés.`,
    followEverywhereTitle: 'Suivre le groupe partout\u202f?',
    followEverywhereConfirm: (user: string, group: string) =>
      `${user} reprend les valeurs de ${group} dans toutes les sections\u202f: tous ses propres réglages sont remplacés.`,
    followAgain: 'Suivre le groupe',
    groupBadge: (name: string) => `Groupe ${name}`,
    groupOwnBadge: (name: string) => `Groupe ${name}, réglages propres`,
    filter: 'Afficher les utilisateurs de',
    allGroups: 'Tous les groupes',
    noneShown: 'Aucun utilisateur ici.',
    sourcesTitle: 'Sources',
    sourcesHelp:
      'Les sources du serveur que reçoit chaque membre, qu’il suive le groupe ou garde ses propres réglages. Chaque changement est enregistré tout de suite, dans «\u202fUtilisée par\u202f» sur la page de la source. Les sources propres des membres ne sont pas listées.',
    noSources: 'Aucune source du serveur pour l’instant.',
    noSourcesHelp:
      'Ajoutez un addon, une source IPTV ou un dossier\u202f: il pourra ensuite être donné au groupe ici.',
    sourceEveryone: 'Utilisée par tout le monde',
    changeWhoUses: 'Changer qui l’utilise sur sa page',
    sourceGiven: (name: string) => `Le groupe reçoit ${name}.`,
    sourceTaken: (name: string) => `Le groupe ne reçoit plus ${name}.`,
    /** The help of rows on a group's page, which names its members rather than one user. */
    help: {
      remoteAccessHelp:
        'Permet aux membres du groupe de se connecter, de parcourir et de lire depuis n’importe où. Désactivé, ils ne le peuvent que depuis le réseau local, tel que les Proxys connus de Paramètres › Sécurité le définissent. Les liens qu’ils partagent restent lisibles partout.',
      remoteAccessUnknownProxy:
        'La page Santé voit un proxy inverse absent des Proxys connus\u202f: tous ceux qui passent par lui comptent comme extérieurs au réseau local, et les membres du groupe sont donc refusés à travers lui, même depuis le réseau local.',
      videoTranscodingHelp:
        'Le serveur peut convertir l’image quand l’application d’un membre ne sait pas la lire telle quelle. Sinon, l’image est lue telle quelle ou simplement présentée autrement, jamais convertie.',
      audioTranscodingHelp:
        'Le serveur peut convertir le son quand l’application d’un membre ne sait pas le lire tel quel, l’image copiée quand c’est possible. Sinon, le son est lu tel quel, jamais converti.',
      canDownloadHelp:
        'Permet aux membres du groupe d’enregistrer des titres dans les applications Jellyfin pour les regarder hors connexion.',
      canPlayTorrentsHelp:
        'Propose aux membres du groupe les torrents que listent les addons, quand Paramètres › Torrents les lit. Désactivé jusqu’à ce qu’on le donne.',
      canAddAddonsHelp:
        'Les membres du groupe peuvent ajouter leurs propres addons Stremio, et faire des listes intelligentes, depuis leur page Mes sources. Sinon, leurs addons et listes intelligentes sont conservés mais pas utilisés.',
      canManageCollectionsHelp:
        'Permet aux membres du groupe de créer des collections de titres dans les applications Jellyfin, d’y ajouter ou d’en retirer des titres, et de les supprimer. Tous les utilisateurs voient les collections, chacun avec seulement les titres qu’il a le droit de voir.',
      canManageSubtitlesHelp:
        'Permet aux membres du groupe d’ajouter des fichiers de sous-titres aux titres depuis leurs applications Jellyfin, et d’y chercher les sous-titres des addons.',
      canShareHelp:
        'Permet aux membres du groupe de donner un film ou un épisode à quelqu’un qui n’a pas de compte, grâce à un lien qui expire, depuis Mon compte ou la page d’un titre dans le lecteur web, tant que Paramètres › Sécurité › «\u202fAutoriser les liens de partage\u202f» est activé. Le désactiver révoque leurs liens.',
      maxPlaybacksHelp:
        'Le nombre d’appareils de chaque membre qui peuvent lire en même temps. Ils peuvent toujours se connecter sur d’autres appareils.',
      maxBitrateHelp:
        'Au-delà, la vidéo est convertie si les membres peuvent utiliser la conversion\u202f; sinon, une version plus légère est lue.',
      liveTvHelp: 'Montre les chaînes de TV en direct aux membres du groupe.',
      remoteControlHelp:
        'Permet aux membres du groupe de lancer, mettre en pause ou envoyer des messages aux applications Jellyfin des autres utilisateurs. Chacun peut contrôler ses propres applications.',
      localFirstHelp:
        'Place les versions des dossiers locaux et des partages réseau avant les autres dans les menus de versions des membres, quoi que dise «\u202fTrier les versions par\u202f», pour que la lecture commence par elles. Les autres utilisateurs gardent l’ordre du serveur.',
      boostVolumeHelp:
        'Rend les vidéos plus fortes dans le lecteur web des membres, dans un navigateur et dans les applications Jellyfin pour Android et iOS\u202f: environ 8 dB sur les passages calmes et 5 dB sur les passages forts, les crêtes tenues près de la pleine échelle. Le navigateur fait le travail, mais pour qu’il atteigne les flux des addons, le serveur envoie lui-même ces flux au lecteur web des membres au lieu de l’envoyer à leur source, ce qui prend de la bande passante au serveur. Les lecteurs propres aux applications ne sont pas concernés, ni les flux qu’un iPhone ou un iPad lit en HLS.',
      convertSoundHelp:
        'Le serveur convertit le son des vidéos et des chaînes des membres et l’égalise à -16 LUFS, l’image copiée, pour que chaque application le lise plus fort et de façon égale. Le prix\u202f: rien n’est lu directement, chaque lecture prend un peu du processeur du serveur, et le son multicanal arrive à un ampli converti plutôt que dans sa piste d’origine.',
      qualityGroupHelp:
        'La meilleure définition proposée aux membres. Les versions de définition supérieure sont écartées tant qu’une autre convient\u202f; si aucune ne convient, elles sont converties, ou refusées si les membres ne peuvent pas utiliser la conversion. La TV en direct est aussi convertie. Seules les versions qui conviennent sont téléchargées telles quelles\u202f; avec «\u202fTéléchargements convertis\u202f» dans Paramètres › Conversion (transcodage), les applis qui le demandent téléchargent les autres converties.',
      maxRatingHelp:
        'Les classifications du Pays des classifications du serveur, choisi dans Paramètres › Général. Les titres classés au-delà de cette limite dans ce pays sont masqués pour les membres du groupe.',
      visibleLibrariesHelp:
        'Les bibliothèques du serveur que les applications des membres affichent. Les bibliothèques ajoutées plus tard sont affichées. Ce choix ne bloque aucun titre\u202f: on peut toujours les trouver dans d’autres bibliothèques, par la recherche ou par un lien. Pour bloquer des titres, utilisez le contrôle parental ou les genres bloqués.',
      noServerLibrariesHelp:
        'Ajoutez une bibliothèque dans Contenu › Bibliothèques, puis choisissez ici celles que les membres du groupe voient.',
      blockedGenresHelp:
        'Les titres de l’un de ces genres sont masqués partout pour les membres du groupe, comme ceux qui dépassent la limite de leur contrôle parental.',
      liveTvChannelsHelp:
        'Les chaînes des sources de TV en direct du serveur que les membres voient, choisies par groupe et par chaîne. Les chaînes masquées n’apparaissent ni dans la liste des chaînes, ni dans le guide, les recherches, le Replay, les enregistrements, les programmations ou les rappels, et ne se lisent pas. Les sources propres des membres ne sont pas limitées.',
      allowedHoursHelp:
        'Si des horaires sont définis, les membres du groupe ne peuvent se connecter et utiliser le serveur que pendant ces horaires, à l’heure du serveur. En dehors, leurs applications sont refusées.',
      noAllowedHours:
        'Aucun horaire\u202f: les membres du groupe peuvent utiliser le serveur à toute heure.',
    },
  },
  resetDefaults: {
    button: 'Rétablir les réglages par défaut',
    title: (name: string) => `Rétablir les réglages par défaut de ${name}\u202f?`,
    groupTitle: (name: string) => `Rétablir les réglages par défaut du groupe ${name}\u202f?`,
    userHelp: (name: string) =>
      `Les autorisations d’Accès, Lecture et accès avec le Groupe de qualité, Contrôle parental, Bibliothèques visibles, Genres bloqués et Horaires autorisés reprennent les réglages d’un nouvel utilisateur, ceux que donne «\u202fCréer un utilisateur\u202f»\u202f; les applications de ${name} déjà connectées les ont aussitôt. Son nom et son mot de passe, Administrateur, Afficher sur l’écran de connexion, Peut se connecter, Prend fin le, son groupe, ses propres addons, ses connexions, ses comptes de suivi et tout ce qu’il a regardé restent.`,
    ownSettingsHelp: (group: string, sections: string) =>
      `Seules les sections gardées comme propres reprennent les réglages d’un nouvel utilisateur\u202f: ${sections}. Cet utilisateur reste dans le groupe ${group} et le suit dans les autres.`,
    groupHelp:
      'Les autorisations d’Accès, Lecture et accès avec le Groupe de qualité, Contrôle parental, Bibliothèques visibles, Genres bloqués et Horaires autorisés reprennent les réglages d’un nouvel utilisateur. Le nom et les membres du groupe restent.',
    followers: (count: number) =>
      count === 0
        ? 'Aucun membre ne suit le groupe\u202f: le changement n’atteint personne.'
        : count === 1
          ? '1 membre suit le groupe et prend aussitôt ces réglages.'
          : `${count} membres suivent le groupe et prennent aussitôt ces réglages.`,
    changesTitle: 'Ce qui change',
    loading: 'Recherche de ce qui change…',
    noChange: 'Rien ne change\u202f: ce sont déjà les réglages d’un nouvel utilisateur.',
    confirm: 'Rétablir',
    resetting: 'Rétablissement…',
    done: (name: string) => `Les réglages par défaut de ${name} ont été rétablis.`,
    groupDone: (name: string) => `Les réglages par défaut du groupe ${name} ont été rétablis.`,
  },
}

export default users
