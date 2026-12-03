import type en from '../en/account'

const account: typeof en = {
  account: {
    title: 'Mon compte',
    signedInAs: 'Connecté avec le compte ',
    roles: { administrator: 'Administrateur', member: 'Membre' },
    sectionsLabel: 'Sections du compte',
    /** The link to Content › Sources, for an administrator told to change something there. */
    openSources: 'Ouvrir Sources',
    /** The words above each group of sections, in the list of sections. */
    groups: {
      account: 'Compte',
      watching: 'Ce que je regarde',
      languageSound: 'Langues et son',
      services: 'Services',
      import: 'Importer',
    },
    sections: {
      statistics: 'Statistiques',
      tracking: 'Suivi',
      resume: 'Continuer de regarder',
      nextUp: 'À suivre',
      hidden: 'Titres masqués',
      homeRows: 'Rangées d’accueil',
      trackChoices: 'Choix des pistes',
      taste: 'Profil de goûts',
      metadataLanguage: 'Langue des métadonnées',
      webTheme: 'Thème du lecteur web',
      appearance: 'Apparence',
      languages: 'Langues',
      moonfin: 'Moonfin',
      browserScript: 'Script de navigateur',
      sound: 'Son',
      sharedLinks: 'Liens partagés',
      reminders: 'Rappels',
      liveTv: 'TV en direct',
      import: 'Importer depuis un autre serveur',
      appImport: 'Importer depuis une appli',
      notifications: 'Notifications',
      devices: 'Appareils',
      password: 'Mot de passe',
      twoStep: 'Connexion en deux étapes',
      provider: 'Fournisseur d’identité',
    },
    metadataLanguage: {
      help: 'La langue des noms, des résumés et des images des titres dans vos applis, quand l’un des addons du serveur les décrit dans cette langue\u202f; les titres qu’aucun addon n’y décrit gardent la description du serveur. Les genres, les classifications et les personnes restent les mêmes pour tous. Les noms que Polyfin crée lui-même, comme les saisons, la suivent quand Polyfin la parle\u202f: anglais, français, allemand, espagnol, italien ou portugais.',
      label: 'Langue des métadonnées',
      server: 'Celle du serveur',
      noLanguage:
        'Aucun addon du serveur n’a encore de langue\u202f: les titres sont décrits dans celle du serveur. Un administrateur donne une langue aux addons dans Contenu › Sources.',
      /** The same, to an administrator, who gives addons a language themselves. */
      noLanguageAdministrator:
        'Aucun addon du serveur n’a encore de langue\u202f: les titres sont décrits dans celle du serveur. Donnez une langue à l’un d’eux sur sa page, dans Contenu › Sources.',
      saved: 'Langue des métadonnées enregistrée.',
    },
    webTheme: {
      help: 'L’apparence du lecteur web sur chaque navigateur où vous vous connectez. L’apparence de jellyfin-web est plus légère, pour les téléviseurs et les téléphones anciens\u202f; les navigateurs trop anciens pour LumaaGlaass la prennent d’eux-mêmes. Un navigateur montre un changement quand le lecteur web y est rouvert, ou dès que vous vous y connectez.',
      label: 'Thème du lecteur web',
      server: (theme: string) => `Celui du serveur (${theme})`,
      choices: {
        lumaaglaass: 'LumaaGlaass',
        none: 'L’apparence de jellyfin-web',
        custom: 'Personnalisé',
      },
      saved: 'Thème du lecteur web enregistré.',
    },
    moonfin: {
      sectionHelp:
        'Les applications Moonfin trouvent le compagnon de Polyfin\u202f: vos réglages synchronisés entre vos appareils, les notes MDBList et les compléments TMDB. Les autres applications ne voient aucun changement.',
      label: 'Compagnon de Moonfin',
      help: 'Désactivé, les applications Moonfin fonctionnent comme avec n’importe quel serveur\u202f: vos réglages restent sur chaque appareil.',
      server: (state: string) => `Réglage du serveur (${state})`,
      saved: 'Compagnon de Moonfin enregistré.',
      sync: 'Réglages synchronisés',
      notSynced: 'Pas encore synchronisés',
      settings: (count: number) => (count <= 1 ? `${count} réglage` : `${count} réglages`),
      settingsIn: (count: string, profiles: string) => `${count} dans ${profiles}`,
      lastSaved: (when: string) => `Enregistrés ${when}`,
      lastSavedBy: (when: string, app: string) => `Enregistrés ${when} par ${app}`,
      profiles: { global: 'Global', tv: 'TV', desktop: 'Ordinateur', mobile: 'Mobile' },
      reset: 'Réinitialiser mes réglages synchronisés',
      resetTitle: 'Réinitialiser vos réglages synchronisés\u202f?',
      resetConfirm:
        'Polyfin oublie les réglages que les applications Moonfin ont synchronisés pour vous. Vos appareils repartent ensuite des valeurs par défaut du serveur.',
      resetUser: 'Réinitialiser',
      resetDone: 'Réglages synchronisés réinitialisés.',
      pin: {
        title: 'Code PIN de connexion',
        none: 'Aucun. Un code PIN défini dans une application Moonfin arrive ici la prochaine fois qu’il est saisi.',
        ownSet:
          'Les applications Moonfin le demandent avant d’ouvrir votre profil, sur chaque appareil.',
        userSet:
          'Les applications Moonfin le demandent avant d’ouvrir ce profil, sur chaque appareil.',
        waiting: (time: string) =>
          `Trop d’essais erronés\u202f: aucun n’est vérifié avant ${time}.`,
        wrong: (count: number) =>
          count <= 1
            ? `${count} essai erroné depuis le dernier code PIN correct.`
            : `${count} essais erronés depuis le dernier code PIN correct.`,
        add: 'Définir un code PIN',
        change: 'Changer le code PIN',
        remove: 'Retirer le code PIN',
        addTitle: 'Définir un code PIN de connexion',
        changeTitle: 'Changer le code PIN de connexion',
        ownText:
          'Les applications Moonfin le demandent sur leur écran de choix de l’utilisateur avant d’ouvrir votre profil, sur chaque appareil. Les autres applications et la connexion à Polyfin ne le demandent jamais.',
        userText: (name: string) =>
          `Les applications Moonfin le demandent sur leur écran de choix de l’utilisateur avant d’ouvrir le profil de ${name}. Un nouveau code PIN remplace l’ancien sans le demander, ce qui permet de réinitialiser un code PIN oublié, et met fin à toute attente après des essais erronés.`,
        current: 'Code PIN actuel',
        forgot: 'Oublié\u202f? Un administrateur peut en définir un nouveau.',
        new: 'Nouveau code PIN',
        digits: 'Quatre chiffres.',
        save: 'Enregistrer le code PIN',
        removeTitle: 'Retirer votre code PIN de connexion\u202f?',
        removeText:
          'Les applications Moonfin ouvrent alors votre profil sans demander de code PIN.',
        userRemoveTitle: (name: string) => `Retirer le code PIN de connexion de ${name}\u202f?`,
        userRemoveText:
          'Les applications Moonfin ouvrent alors son profil sans demander de code PIN.',
        saved: 'Code PIN enregistré.',
        removed: 'Code PIN retiré.',
      },
    },
    browserScript: {
      sectionHelp:
        'Un bouton Polyfin sur les pages de titres d’IMDb, TMDB, Trakt, Letterboxd et TheTVDB. Il retrouve le titre sur ce serveur, le lit sur l’un de vos appareils, le prépare, ou l’ajoute à vos favoris, à «\u202fÀ regarder\u202f» ou à vos listes de lecture. Il ne communique qu’avec ce serveur.',
      managers:
        'Il fonctionne dans un gestionnaire de scripts, à installer une fois dans chaque navigateur\u202f:',
      browsers: {
        chromium: {
          name: 'Chrome, Edge et Brave',
          how: 'Violentmonkey. Puis, sur la page Extensions du navigateur, ouvrez les détails du gestionnaire et activez «\u202fAutoriser les scripts utilisateur\u202f». Tampermonkey exécute le script dans la page, où il reste désactivé.',
        },
        firefox: {
          name: 'Firefox',
          how: 'Violentmonkey. Tampermonkey exécute le script dans la page, où il reste désactivé.',
        },
        safari: {
          name: 'Safari sur Mac, iPhone et iPad',
          how: 'L’app Userscripts, sur l’App Store. Activez-la dans les extensions de Safari et autorisez-la sur les cinq sites et, pour installer le script, sur l’adresse de ce serveur. Avec un serveur en http://, elle ne met pas le script à jour\u202f: réinstallez-le après chaque mise à jour de Polyfin, ou passez en HTTPS avec un certificat auquel vos appareils font confiance.',
        },
      },
      install: 'Installer le script de navigateur',
      installHelp:
        'Votre gestionnaire affiche le script et vous demande de confirmer. Il le tient ensuite à jour avec ce serveur\u202f; dans Safari, seulement en HTTPS.',
      signIn:
        'Ouvrez ensuite la page d’un titre sur l’un des cinq sites et connectez-vous depuis le bouton Polyfin avec Quick Connect\u202f: votre mot de passe n’y est jamais saisi.',
      docs: 'Comment ça marche',
    },
    audioRegion: {
      help: 'Le doublage que vous préférez quand une langue est doublée à part pour une région\u202f: le français de France ou du Québec, l’espagnol d’Espagne ou d’Amérique latine, le portugais du Brésil ou du Portugal. Elle s’applique à la langue audio choisie dans vos applis, sinon celle du serveur, quand c’est la langue de la région, et la choisit quand aucune ne l’est. Dans cette langue, les pistes audio de la région sont lues en premier, et ses versions passent en premier quand le serveur trie les versions par langue.',
      label: 'Région audio',
      none: 'Aucune',
      saved: 'Région audio enregistrée.',
      regions: {
        'fr-FR': 'Français (France)',
        'fr-CA': 'Français (Québec)',
        'es-ES': 'Espagnol (Espagne)',
        'es-419': 'Espagnol (Amérique latine)',
        'pt-BR': 'Portugais (Brésil)',
        'pt-PT': 'Portugais (Portugal)',
      },
    },
    interfaceSize: {
      help: 'La taille des textes et des commandes de cette appli d’administration, sur chaque navigateur où vous vous connectez. Compacte montre plus d’une page sur un ordinateur, Grande se lit mieux sur un téléviseur, une tablette ou de loin. Un téléphone montre les deux de la même façon. Déconnecté, un navigateur garde la dernière taille qu’il a montrée.',
      label: 'Taille de l’interface',
      compact: 'Compacte',
      large: 'Grande',
      saved: 'Taille de l’interface enregistrée.',
    },
    sound: {
      help: 'Deux façons de rendre vos vidéos plus fortes et plus égales que vos applications ne les lisent, chacune avec son prix. Elles s’appliquent à votre prochaine lecture.',
      boostVolume: 'Augmenter le volume dans le lecteur web',
      boostVolumeHelp:
        'Rend les vidéos plus fortes dans le lecteur web, dans un navigateur et dans les applications Jellyfin pour Android et iOS\u202f: environ 8 dB sur les passages calmes et 5 dB sur les passages forts, un compresseur tenant les crêtes, et le volume du lecteur fonctionne toujours. Votre navigateur fait le travail, mais pour qu’il atteigne les flux des addons, le serveur envoie lui-même ces flux à votre lecteur web au lieu de l’envoyer à leur source, ce qui prend de la bande passante au serveur. Les lecteurs propres aux applications ne sont pas concernés, ni les flux qu’un iPhone ou un iPad lit en HLS. Le menu des paramètres du lecteur l’active et le désactive aussi.',
      convertSound: 'Convertir le son pour l’égaliser',
      convertSoundHelp:
        'Le serveur convertit le son de vos vidéos et de vos chaînes et l’égalise à -16 LUFS, l’image copiée, pour que chaque application le lise plus fort et de façon égale. Le prix\u202f: rien n’est lu directement, chaque lecture prend un peu du processeur du serveur, et le son multicanal arrive à un ampli converti plutôt que dans sa piste d’origine.',
      saved: 'Son enregistré.',
      group: 'Votre groupe les définit\u202f: un administrateur les change sur la page du groupe.',
    },
    onNow: {
      help: 'Ce que la rangée «\u202fEn ce moment\u202f» affiche, sur l’écran d’accueil et la page TV en direct du lecteur web et des applications Jellyfin. Vos chaînes favorites viennent en premier.',
      favoritesOnly: 'Chaînes favorites seulement',
      favoritesOnlyHelp:
        '«\u202fEn ce moment\u202f» n’affiche que vos chaînes favorites. Quand aucune d’elles ne diffuse rien, toutes les chaînes s’affichent.',
      on: '«\u202fEn ce moment\u202f» n’affiche plus que vos chaînes favorites.',
      off: '«\u202fEn ce moment\u202f» affiche toutes les chaînes, vos favorites en premier.',
    },
    taste: {
      help: 'Ce que Polyfin a appris de vos goûts à partir des films et des séries que vous avez terminés, revus, arrêtés tôt, aimés, pas aimés, mis en favoris et masqués, les plus récents comptant le plus. Une fois qu’il vous connaît assez, il classe Sélection pour vous et ordonne les titres similaires et les suggestions. Il reste sur le serveur\u202f: vous seul le voyez.',
      notBuilt: 'Pas encore construit',
      notBuiltHelp: 'Polyfin construit votre profil en arrière-plan, toutes les heures.',
      certainty: 'À quel point il vous connaît',
      builtFrom: (titles: number) =>
        `Construit à partir de ${titles <= 1 ? `${titles} titre` : `${titles} titres`},`,
      belowGate:
        'Polyfin ne vous connaît pas encore assez\u202f: terminez ou aimez encore quelques films et séries. D’ici là, Sélection pour vous montre les titres les plus populaires, et les autres listes gardent leur ordre habituel.',
      facets: {
        genre: 'Genres',
        director: 'Réalisateurs',
        cast: 'Distribution',
        decade: 'Décennies',
        language: 'Langues',
      },
      liked: 'Vous aimez',
      disliked: 'Vous aimez moins',
      vetoed: 'exclu de Sélection pour vous',
      taglines: 'Me dire pourquoi un titre est pour moi',
      taglinesHelp:
        'La page d’un titre commence par «\u202f87 % pour vous · parce que vous aimez …\u202f», une fois que votre profil vous connaît assez.',
      taglinesOn: 'Les titres disent maintenant pourquoi ils sont pour vous.',
      taglinesOff: 'Les titres ne disent plus pourquoi ils sont pour vous.',
    },
    homeRows: {
      help: 'Les rangées que l’administrateur ajoute pour vous à la page d’accueil du lecteur web. Désactivez-en une pour la retirer de votre page d’accueil, et de vos bibliothèques dans les autres applis quand elle en est aussi une. Les sections propres au lecteur web restent dans ses Paramètres › Accueil.',
      empty: 'Aucune rangée d’accueil',
      emptyHelp:
        'L’administrateur n’a ajouté aucune rangée pour vous à la page d’accueil du lecteur web.',
      watchlistKind: 'Votre liste «\u202fÀ regarder\u202f»',
      playlistsKind: 'Une rangée par liste que vous avez marquée ♥',
      on: (name: string) => `${name} est de retour sur votre page d’accueil.`,
      off: (name: string) => `${name} est retirée de votre page d’accueil.`,
    },
    trackChoices: {
      help: 'Quand vous choisissez une autre piste audio ou d’autres sous-titres que ceux qu’une série ou un film lit par défaut, ses lectures suivantes gardent cette langue, sur chaque épisode et dans n’importe quelle version, dans toutes les applications. Cela suit «\u202fDéfinir la piste audio en fonction de l’élément précédent\u202f» et «\u202fDéfinir la piste de sous-titre en fonction de l’élément précédent\u202f» dans les réglages de lecture du lecteur web, activés sauf si vous les avez désactivés.',
      none: 'Aucun choix de piste n’est gardé.',
      kept: (count: number) =>
        count === 1
          ? 'Des choix de pistes sont gardés pour 1 série ou film.'
          : `Des choix de pistes sont gardés pour ${count} séries et films.`,
      forget: 'Oublier mes choix de pistes',
      title: 'Oublier vos choix de pistes\u202f?',
      confirmHelp:
        'Chaque série et chaque film lit de nouveau les pistes que choisissent vos préférences de langue.',
      confirm: 'Oublier',
      forgetting: 'Oubli…',
      done: 'Vos choix de pistes ont été oubliés.',
    },
    watching: {
      resumeHelp:
        'Les titres en cours de votre liste «\u202fContinuer de regarder\u202f», pour les applis qui ne savent pas en retirer un. Retirer enlève un titre sans changer s’il est vu ou non. Un import depuis un service de suivi ou une appli ne le ramène qu’avec un point de reprise plus récent.',
      hiddenHelp:
        'Les titres que vous avez masqués de vos bibliothèques, rangées d’accueil, recherches et titres similaires. Ils s’ouvrent toujours depuis un lien. Dans le lecteur web, le menu ⋮ d’un titre le masque.',
      remove: 'Retirer',
      removeLabel: (name: string) => `Retirer ${name} de «\u202fContinuer de regarder\u202f»`,
      removed: (name: string) => `${name} est retiré de «\u202fContinuer de regarder\u202f».`,
      resumeEmpty: 'Rien en cours',
      resumeEmptyHelp:
        'Les films et les épisodes que vous commencez s’affichent ici jusqu’à ce que vous les finissiez.',
      progress: (position: string, runtime: string) => `${position} sur ${runtime}`,
      showAgain: 'Afficher de nouveau',
      showLabel: (name: string) => `Afficher de nouveau ${name}`,
      shown: (name: string) => `${name} est de retour dans vos listes.`,
      hiddenEmpty: 'Aucun titre masqué',
      hiddenEmptyHelp: 'Masquez un titre depuis son menu ⋮ dans le lecteur web.',
      hiddenOn: 'Masqué',
      nextUpHelp:
        'Le prochain épisode de chaque série que vous regardez, comme vos applis listent «\u202fÀ suivre\u202f». Retirer enlève une série de «\u202fÀ suivre\u202f» sans changer ce que vous avez vu, jusqu’à ce que vous en lisiez un épisode ou qu’un nouvel épisode sorte\u202f; sa page s’ouvre toujours sur son prochain épisode. Dans le lecteur web, le menu ⋮ d’une carte «\u202fÀ suivre\u202f» fait de même.',
      nextUpRemoveLabel: (name: string) => `Retirer ${name} de «\u202fÀ suivre\u202f»`,
      nextUpRemoved: (name: string) => `${name} est retiré de «\u202fÀ suivre\u202f».`,
      nextUpEmpty: 'Rien à suivre',
      nextUpEmptyHelp: 'Les séries que vous regardez s’affichent ici avec leur prochain épisode.',
      nextUpRemovedList: 'Séries retirées de «\u202fÀ suivre\u202f»',
      nextUpRemovedOn: 'Retirée',
      nextUpDroppedList: 'Abandonnées sur un service de suivi',
      nextUpDroppedHelp:
        'Elles reviennent dans «\u202fÀ suivre\u202f», «\u202fÀ venir\u202f» et «\u202fContinuer de regarder\u202f» dès que le service ne les indique plus comme abandonnées, ou que vous lisez l’un de leurs épisodes.',
      nextUpDroppedOn: (service: string) => `Abandonnée sur ${service}`,
      nextUpShowLabel: (name: string) => `Afficher de nouveau ${name} dans «\u202fÀ suivre\u202f»`,
      nextUpShown: (name: string) => `${name} est de retour dans «\u202fÀ suivre\u202f».`,
      withResume:
        'Retirer de «\u202fContinuer de regarder\u202f» retire aussi la série de «\u202fÀ suivre\u202f»',
      withResumeHelp:
        'Retirer un épisode de «\u202fContinuer de regarder\u202f» retire alors aussi sa série de «\u202fÀ suivre\u202f», de la même façon, jusqu’à ce que vous en lisiez un épisode ou qu’un nouvel épisode sorte.',
      withResumeOn:
        'Retirer de «\u202fContinuer de regarder\u202f» retire désormais aussi la série de «\u202fÀ suivre\u202f».',
      withResumeOff:
        'Retirer de «\u202fContinuer de regarder\u202f» ne retire plus la série de «\u202fÀ suivre\u202f».',
      kinds: {
        movie: 'Film',
        series: 'Série',
        episode: 'Épisode',
        video: 'Vidéo personnelle',
        replay: 'Replay',
      },
    },
    reminders: {
      help: 'Les émissions de TV en direct dont vous avez demandé le rappel depuis leur page dans le lecteur web. Chaque rappel arrive sur vos cibles qui ont choisi «\u202fDébut d’une émission\u202f», avec l’avance réglée sous Notifications.',
      empty: 'Aucun rappel',
      emptyHelp:
        'Sur la page d’une émission à venir dans le lecteur web, «\u202fMe le rappeler\u202f» en ajoute un.',
      everyAiring: (time: string) => `Chaque diffusion vers ${time}`,
      next: 'Prochaine ',
      noAiring: 'Aucune diffusion dans le guide',
      delete: 'Supprimer',
      deleteLabel: (name: string) => `Supprimer le rappel de ${name}`,
      deleted: (name: string) => `Le rappel de ${name} est supprimé.`,
      settingsTitle: 'Rappels',
      before: 'Me prévenir avant',
      beforeHelp: 'Combien de temps avant le début d’une émission son rappel arrive.',
      minutes: (minutes: number) =>
        minutes === 1 ? '1 minute' : minutes === 60 ? '1 heure' : `${minutes} minutes`,
      onApps: 'Afficher aussi les rappels dans mes applis',
      onAppsHelp:
        'Chaque rappel s’affiche aussi dans vos applis Jellyfin qui acceptent les messages, comme le lecteur web tant qu’il est ouvert, à la manière d’«\u202fEnvoyer un message\u202f».',
      noTarget:
        'Aucune de vos cibles n’a choisi «\u202fDébut d’une émission\u202f», et vos applis sont désactivées\u202f: vos rappels ne vous arriveraient nulle part.',
      saved: 'Réglages des rappels enregistrés.',
    },
    importEvery: (minutes: number) =>
      minutes < 60
        ? `toutes les ${minutes} minutes`
        : minutes === 60
          ? 'toutes les heures'
          : `toutes les ${minutes / 60} heures`,
    serverImport: {
      description:
        'Reprenez vos films et épisodes vus, vos points de reprise et vos favoris depuis un serveur Jellyfin, Emby ou Plex que vous utilisiez, ou vos films depuis votre export Letterboxd. Ils vont dans votre compte seulement, et complètent seulement ce que Polyfin a déjà. Rien n’est écrit sur l’autre serveur.',
      serverKind: 'Serveur',
      address: 'Adresse du serveur',
      addressHelp:
        'L’adresse à laquelle le serveur s’ouvre dans un navigateur, par exemple https://jellyfin.example.com\u202f: une adresse publique, ou du réseau local si c’est un administrateur qui importe.',
      privateNetwork:
        'Ce serveur se trouve à une adresse du réseau local. Seuls les administrateurs peuvent importer depuis ce type de serveur\u202f: demandez à l’un d’eux de lancer l’importation.',
      name: 'Votre nom d’utilisateur sur ce serveur',
      password: 'Votre mot de passe sur ce serveur',
      passwordHelp:
        'Il sert seulement à cette importation, et n’est jamais gardé. Polyfin se connecte avec votre compte, comme les applis du serveur, puis se déconnecte. Laissez vide si votre compte n’en a pas.',
      start: 'Importer mon historique',
      starting: 'Lancement…',
      started: 'L’importation a commencé. Vous pouvez quitter cette page\u202f: elle continue.',
      lastTitle: 'Votre dernière importation',
      from: (server: string) => `Depuis ${server}`,
    },
    plexImport: {
      help: 'Connectez-vous à Plex sur la page de Plex, puis choisissez le serveur. Polyfin y lit, en votre nom, les films et épisodes que vous avez lus, marqués comme vus ou synchronisés, vos points de reprise et vos notes, et votre Watchlist de Plex. Polyfin ne voit jamais votre mot de passe Plex\u202f: ce que Plex lui donne sert seulement à cette importation, puis est déconnecté.',
      signIn: 'Se connecter avec Plex',
      signingIn: 'Demande à Plex…',
      approve:
        'Connectez-vous à Plex sur sa page, qui s’ouvre dans un nouvel onglet, puis revenez ici.',
      open: 'Ouvrir la page de connexion de Plex',
      waiting: 'En attente de votre connexion à Plex…',
      signedInAs: (name: string) => `Connecté à Plex en tant que ${name}.`,
      profile: 'Profil Plex Home',
      profileHelp:
        'Le profil dont les données de visionnage sont reprises. Un profil géré n’a pas de connexion à lui\u202f: choisissez-le ici.',
      managed: (name: string) => `${name} (géré)`,
      pin: 'Code PIN du profil',
      pinHelp: 'Le code PIN que ce profil demande sur Plex.',
      useProfile: 'Utiliser ce profil',
      switching: 'Changement…',
      server: 'Serveur',
      serverHelp:
        'Les serveurs Plex auxquels ce profil a accès. Polyfin joint celui choisi aux adresses que Plex donne pour lui\u202f: les adresses publiques, et celles du réseau local si c’est un administrateur qui importe.',
      privateNetwork:
        'Ce serveur n’a répondu à aucune adresse publique, et ses autres adresses sont sur un réseau local. Seuls les administrateurs peuvent importer depuis ce type de serveur\u202f: demandez à l’un d’eux de lancer l’importation.',
      owned: (name: string) => `${name} (le vôtre)`,
      noServers: 'Ce profil n’a accès à aucun serveur Plex.',
      watchlist: 'Watchlist vers ma liste de lecture «\u202fÀ regarder\u202f»',
      watchlistHelp:
        'Les films et séries de votre Watchlist de Plex vont dans votre liste de lecture «\u202fÀ regarder\u202f» de Polyfin, une série sous forme de ses épisodes diffusés. Seul ce que vous n’avez pas encore vu y est ajouté.',
      cancel: 'Annuler',
    },
    letterboxd: {
      option: 'Letterboxd (fichier d’export)',
      help: 'Dans Letterboxd, ouvrez Settings › Import & Export et choisissez Export your data\u202f: Letterboxd donne un fichier ZIP. Choisissez-le ici tel quel. Polyfin le lit en mémoire, et ne le garde jamais.',
      watchedHelp:
        'Les films que vous avez vus sont marqués vus, à la dernière date que donne votre journal, autant de fois qu’il les note. Chaque film est cherché par son nom et son année dans les addons de métadonnées du serveur, et retenu quand ils connaissent exactement un film de ce nom et de cette année.',
      noSearch:
        'Aucun addon de métadonnées de ce serveur ne cherche de films\u202f: aucun film de l’export ne peut être trouvé. Demandez à un administrateur d’en ajouter un.',
      /** The same, to an administrator, who adds addons themselves. */
      noSearchAdministrator:
        'Aucun addon de métadonnées de ce serveur ne cherche de films\u202f: aucun film de l’export ne peut être trouvé. Ajoutez-en un dans Contenu › Sources.',
      file: 'Fichier d’export',
      fileHelp: 'Le fichier ZIP que donne Letterboxd, de 20 Mo au plus.',
      choose: 'Choisir le fichier',
      chooseAnother: 'Choisir un autre fichier',
      tooLarge: 'Ce fichier dépasse 20 Mo\u202f: choisissez le fichier ZIP que donne Letterboxd.',
      watchlist: 'Watchlist vers ma liste de lecture «\u202fÀ regarder\u202f»',
      watchlistHelp:
        'Les films de votre watchlist Letterboxd vont dans la liste de lecture «\u202fÀ regarder\u202f» de vos applis Jellyfin. Seuls ceux que vous n’avez pas commencés y sont ajoutés.',
      ratings: 'Notes',
      ratingsHelp:
        'Vos étoiles deviennent votre note sur 10\u202f: 3,5 étoiles donnent 7. Une note que vous avez déjà dans Polyfin reste.',
      likes: 'Films aimés en favoris',
      likesHelp: 'Les films que vous avez aimés sur Letterboxd deviennent vos favoris.',
      forUser: {
        watchedHelp:
          'Les films vus sont marqués vus, à la dernière date que donne son journal, autant de fois qu’il les note. Chaque film est cherché par son nom et son année dans les addons de métadonnées du serveur, et retenu quand ils connaissent exactement un film de ce nom et de cette année.',
        watchlist: 'Watchlist vers sa liste de lecture «\u202fÀ regarder\u202f»',
        watchlistHelp:
          'Les films de sa watchlist Letterboxd vont dans la liste de lecture «\u202fÀ regarder\u202f» de ses applis Jellyfin. Seuls ceux qu’il n’a pas commencés y sont ajoutés.',
        ratingsHelp:
          'Ses étoiles deviennent sa note sur 10\u202f: 3,5 étoiles donnent 7. Une note déjà donnée dans Polyfin reste.',
        likesHelp: 'Les films aimés sur Letterboxd deviennent ses favoris.',
      },
      start: 'Importer depuis Letterboxd',
      starting: 'Envoi…',
      started: 'L’importation a commencé. Vous pouvez quitter cette page\u202f: elle continue.',
      currentTitle: 'Importation en cours',
      lastTitle: 'Dernière importation',
      ownLastTitle: 'Votre dernière importation',
      from: 'Depuis un export Letterboxd',
      startedLabel: 'Commencée',
      endedLabel: 'Terminée',
      startedBy: (name: string) => `Lancée par ${name}`,
      states: { running: 'En cours', done: 'Terminée', failed: 'Échouée' },
      problem:
        'Polyfin a rencontré une erreur pendant l’importation\u202f: le journal du serveur en dit plus. Ce qui a été importé est conservé.',
      searching: (searched: number, movies: number) =>
        `Recherche des films\u202f: ${searched} sur ${movies}.`,
      searchingLabel: 'Films cherchés',
      summary: (movies: number, added: string) =>
        `${movies <= 1 ? `${movies} film` : `${movies} films`}\u202f: ${added}.`,
      played: (count: number) => (count <= 1 ? `${count} marqué vu` : `${count} marqués vus`),
      addedToWatchlist: (count: number) =>
        count <= 1
          ? `${count} ajouté à «\u202fÀ regarder\u202f»`
          : `${count} ajoutés à «\u202fÀ regarder\u202f»`,
      rated: (count: number) => (count <= 1 ? `${count} noté` : `${count} notés`),
      favorites: (count: number) =>
        count <= 1 ? `${count} mis en favori` : `${count} mis en favoris`,
      unmatchedHelp:
        'Ces films n’ont pas été importés. Chacun est cherché par son nom et son année, et retenu seulement quand les addons de métadonnées du serveur connaissent exactement un film de ce nom et de cette année.',
      reasons: {
        not_found: 'Non trouvé',
        ambiguous: 'Plusieurs films de ce nom et de cette année',
        search_failed: 'Échec de la recherche',
      },
    },
    appImport: {
      description:
        'Reprenez ce que vous avez regardé dans une appli basée sur des addons\u202f: les films et épisodes vus avec leurs dates, vos points de reprise, et la bibliothèque de l’appli, qui va dans la liste de lecture «\u202fÀ regarder\u202f» de vos applis Jellyfin, reconnus par IMDb, TMDB ou Kitsu. Ils complètent seulement ce que Polyfin a déjà, et rien n’est écrit dans l’appli.',
      app: 'Appli',
      apps: { nuvio: 'Nuvio', stremio: 'Stremio' },
      backend: 'Serveur Nuvio',
      backendHelp:
        'Laissez vide pour celui de Nuvio. Un serveur auto-hébergé fonctionne aussi\u202f: à une adresse publique, ou sur le réseau local si c’est un administrateur qui se connecte.',
      backendPrivateNetwork:
        'Ce serveur se trouve à une adresse du réseau local. Seuls les administrateurs peuvent se connecter à ce type de serveur.',
      email: 'E-mail',
      password: 'Mot de passe',
      passwordHelp:
        'Il sert seulement à lire le compte, et n’est jamais gardé. Polyfin se connecte comme les applis Nuvio, lit le compte, puis se déconnecte, sauf si vous restez connecté.',
      signIn: 'Se connecter à Nuvio',
      signingIn: 'Connexion…',
      chooseTitle: 'Choisir quoi importer',
      chooseHelp: {
        nuvio:
          'Nuvio garde un historique par profil\u202f: choisissez celui à importer. Polyfin garde ce qu’il a lu quelques minutes seulement.',
        stremio:
          'Stremio garde un historique par profil, ou un seul pour tout le compte sans profils\u202f: choisissez celui à importer. Polyfin garde ce qu’il a lu quelques minutes seulement.',
      },
      stayConnected: 'Rester connecté',
      stayConnectedHelp: {
        nuvio: (every: string) =>
          `Polyfin garde la session, jamais votre mot de passe, et importe de nouveau le profil choisi ${every}. La session est chiffrée si le serveur a une POLYFIN_SECRET_KEY, et enregistrée telle quelle sinon. Il ne fait que lire le compte. Vous pouvez vous déconnecter à tout moment.`,
        stremio: (every: string) =>
          `Polyfin garde la clé d’authentification, et pour un profil à code PIN la session de ce profil, jamais le code, et importe de nouveau le profil choisi ${every}. Elles sont chiffrées si le serveur a une POLYFIN_SECRET_KEY, et enregistrées telles quelles sinon. Il ne fait que lire le compte. Vous pouvez vous déconnecter à tout moment. Les conditions de Stremio interdisent d’extraire ses données par des moyens automatisés\u202f: lire votre compte ${every} rend cette zone grise plus marquée qu’une importation ponctuelle.`,
      },
      unencrypted:
        'Ce serveur n’a pas de clé secrète\u202f: une connexion gardée pour rester connecté y serait enregistrée sans chiffrement.',
      unencryptedAdministrator:
        'Ce serveur n’a pas de POLYFIN_SECRET_KEY\u202f: une connexion gardée pour rester connecté y serait enregistrée sans chiffrement. Définissez la clé, puis redémarrez Polyfin, pour la chiffrer.',
      unencryptedDocs: 'Clés et jetons enregistrés',
      staysConnected: (every: string) =>
        `Vous restez connecté\u202f: ce profil est importé de nouveau ${every}, de la même façon. Les addons ne sont installés que maintenant.`,
      wholeAccount: 'Tout le compte',
      profile: 'Profil',
      profileNumber: (id: string) => `Profil ${id}`,
      profileCounts: (played: number, resumes: number, library: number) =>
        `${played} vus, ${resumes <= 1 ? `${resumes} point de reprise` : `${resumes} points de reprise`}, ${library} dans la bibliothèque.`,
      lockedProfile: (name: string) => `${name} (code PIN)`,
      pin: 'Code PIN',
      pinHelp:
        'Ce profil demande son code PIN. Polyfin ne l’envoie qu’à Stremio, pour ouvrir le profil, et ne le garde jamais.',
      unlock: 'Ouvrir ce profil',
      unlocking: 'Ouverture…',
      addons: 'Addons',
      addonsHelp:
        'Chaque addon coché devient un addon propre au compte, sous Mes sources. Son adresse peut contenir des réglages et des clés\u202f: Polyfin ne la montre jamais en entier.',
      addonsOff:
        'Les addons personnels sont désactivés pour ce compte\u202f: les addons de l’appli ne sont pas proposés.',
      addonsParental:
        'Le contrôle parental s’applique à ce compte\u202f: ses propres addons sont conservés mais pas utilisés, donc les addons de l’appli ne sont pas proposés.',
      noAddons: 'Ce profil n’a aucun addon.',
      back: 'Se reconnecter',
      start: 'Importer ce profil',
      starting: 'Lancement…',
      started: 'L’importation a commencé. Vous pouvez quitter cette page\u202f: elle continue.',
      currentTitle: 'Importation en cours',
      lastTitle: 'Dernière importation',
      ownLastTitle: 'Votre dernière importation',
      from: (app: string, profile: string) =>
        profile === '' ? `Depuis ${app}` : `Depuis ${app}, profil ${profile}`,
      startedLabel: 'Commencée',
      endedLabel: 'Terminée',
      startedBy: (name: string) => `Lancée par ${name}`,
      states: { running: 'En cours', done: 'Terminée', failed: 'Échouée' },
      problem:
        'Polyfin a rencontré une erreur pendant l’importation\u202f: le journal du serveur en dit plus. Ce qui a été importé est conservé.',
      read: (count: number) => (count <= 1 ? `${count} titre lu.` : `${count} titres lus.`),
      counts: (read: number, played: number, resumed: number, watchlist: number) =>
        `${read <= 1 ? `${read} titre lu` : `${read} titres lus`}\u202f: ${played <= 1 ? `${played} marqué vu` : `${played} marqués vus`}, ${resumed <= 1 ? `${resumed} point de reprise` : `${resumed} points de reprise`}, ${watchlist <= 1 ? `${watchlist} ajouté` : `${watchlist} ajoutés`} à «\u202fÀ regarder\u202f».`,
      unmatchedHelp:
        'Ces titres n’ont pas été importés\u202f: l’appli les nomme par un identifiant que Polyfin ne reconnaît pas, ou aucun titre de Polyfin ne l’a. Pour une série, l’appli peut aussi désigner les épisodes vus par leur place dans une liste d’épisodes que les addons de Polyfin donnent autrement.',
      reasons: {
        other_identifier: 'Pas un identifiant IMDb, TMDB, Kitsu ou MyAnimeList',
        not_found: 'Absent de Polyfin',
        episode_list:
          'Ses épisodes ne correspondent pas à la liste de Polyfin\u202f: aucun n’a été marqué vu',
      },
      addonInstalled: 'ajouté',
      addonWaiting: 'en attente',
      addonProblems: {
        not_allowed: 'non ajouté\u202f: les addons personnels ont été désactivés',
        exists: 'déjà installé',
        invalid_address: 'non ajouté\u202f: ce n’est pas l’adresse d’un addon',
        private_network:
          'non ajouté\u202f: sur un réseau local, que seule l’importation d’un administrateur atteint',
        unreachable: 'non ajouté\u202f: l’addon n’a pas répondu',
        invalid_manifest: 'non ajouté\u202f: ce n’est pas un addon',
        internal: 'non ajouté\u202f: Polyfin a rencontré une erreur',
      },
      stremio: {
        way: 'Se connecter avec',
        ways: {
          link: 'Un code de liaison',
          password: 'E-mail et mot de passe',
          key: 'Une clé d’authentification',
        },
        linkHelp:
          'Polyfin demande un code à Stremio, comme les applis TV de Stremio. Vous l’approuvez dans un navigateur connecté à Stremio\u202f: cela fonctionne quelle que soit la façon dont votre compte se connecte, Facebook et Apple compris, et Polyfin ne voit jamais votre mot de passe.',
        getCode: 'Obtenir un code de liaison',
        gettingCode: 'Demande à Stremio…',
        codeLabel: 'Code de liaison',
        approve:
          'Ouvrez le lien dans un navigateur connecté à Stremio, vérifiez qu’il affiche ce code, et approuvez-le.',
        openLink: 'Ouvrir le lien',
        waiting:
          'En attente de votre approbation. Le code dure 5 minutes\u202f; une fois approuvé, Polyfin lit le compte, puis se déconnecte, sauf si vous restez connecté.',
        cancel: 'Annuler',
        email: 'E-mail',
        password: 'Mot de passe',
        passwordHelp:
          'Il sert seulement à lire le compte, et n’est jamais gardé. Polyfin se connecte comme les applis Stremio, lit le compte, puis se déconnecte, sauf si vous restez connecté. Un compte créé avec Facebook ou Apple n’a pas de mot de passe\u202f: utilisez un code de liaison.',
        signIn: 'Se connecter à Stremio',
        signingIn: 'Connexion…',
        key: 'Clé d’authentification',
        keyHelp:
          'La clé que l’appli web de Stremio garde une fois connectée\u202f: dans la console de votre navigateur, sur cette appli, JSON.parse(localStorage.getItem("profile")).auth.key la donne. Elle sert à lire le compte, et n’est gardée que si vous restez connecté. Polyfin ne la déconnecte jamais, ce qui déconnecterait votre navigateur.',
        readKey: 'Lire le compte',
        reading: 'Lecture…',
      },
      connections: {
        title: 'Applis connectées',
        help: (every: string) =>
          `Importées ${every}, comme lors de la première importation\u202f: le même profil, sans leurs addons. Polyfin ne fait que les lire.`,
        connectedAs: 'Connecté avec le compte ',
        connected: 'Connecté',
        connectedOn: (date: string) => ` depuis le ${date}`,
        connectedBy: (name: string) => ` par ${name}`,
        status: {
          connected: 'Connecté',
          importing: 'Importation',
          paused: 'En pause',
          stopped: 'À reconnecter',
        },
        never: 'Pas encore importé.',
        lastImport: 'Dernière importation ',
        colon: '\u202f: ',
        nextImport: 'Prochaine importation ',
        paused:
          'Le serveur ne permet plus aux utilisateurs d’importer leur historique\u202f: cette connexion est en pause jusqu’à ce qu’il le permette.',
        stopped: (app: string) =>
          `${app} a refusé la connexion que Polyfin gardait\u202f: rien n’est importé tant que vous ne vous reconnectez pas ci-dessous, avec «\u202fRester connecté\u202f» coché. Se déconnecter l’oublie.`,
        problems: {
          unreachable: (app: string) =>
            `${app} n’a pas répondu lors de la dernière importation. La prochaine réessaie.`,
          rate_limited: (app: string) =>
            `${app} a demandé à Polyfin d’attendre lors de la dernière importation. La prochaine réessaie.`,
          unexpected: (app: string) =>
            `${app} a répondu à la dernière importation d’une manière que cette version de Polyfin ne lit pas. La prochaine réessaie.`,
          profile_missing: (app: string) =>
            `Le profil importé n’est plus dans le compte ${app}. Reconnectez-vous pour en choisir un autre.`,
          profile_locked: (app: string) =>
            `Le profil importé demande désormais un code PIN, ou un autre, dans ${app}. Reconnectez-vous pour le choisir avec son code.`,
          sign_in_refused: (app: string) => `${app} a refusé la connexion que Polyfin gardait.`,
          internal: () =>
            'Polyfin a rencontré une erreur pendant la dernière importation\u202f: le journal du serveur en dit plus. La prochaine réessaie.',
        },
        importNow: 'Importer maintenant',
        importing: 'Importation…',
        disconnect: 'Déconnecter',
        disconnectTitle: (app: string) => `Déconnecter ${app}\u202f?`,
        disconnectBody: (app: string) =>
          `Polyfin arrête d’importer ce compte ${app} et oublie ce qu’il gardait pour le lire, après avoir fermé la session qu’il avait ouverte. Une clé d’authentification que vous avez collée est seulement oubliée. Ce qui a été importé reste.`,
        disconnected: (app: string) => `${app} déconnecté.`,
      },
    },
    sharedLinksHelp:
      'Partagez un film ou un épisode avec quelqu’un qui n’a pas de compte\u202f: il le regarde dans son navigateur grâce à un lien qui expire, et compte parmi vos lectures simultanées.',
    statisticsHelp:
      'Ce que vous avez regardé sur ce serveur\u202f: heures, titres, applis et appareils, et vos lectures récentes.',
    notificationsHelp:
      'Où Polyfin vous signale les nouveaux épisodes des séries que vous suivez, vos enregistrements et vos lectures, vos connexions qui s’arrêtent, les blocages de votre compte et les nouveaux appareils où il se connecte, vous rappelle les émissions que vous avez choisies, et vous envoie le résumé de votre semaine et le bilan de votre mois et de votre année.',
    devicesHelp:
      'Les applications connectées à votre compte. Déconnecter un appareil lui demande votre mot de passe à la prochaine ouverture.',
    passwordHelp: 'Changer de mot de passe déconnecte tous vos appareils Jellyfin.',
    currentPassword: 'Mot de passe actuel',
    newPassword: 'Nouveau mot de passe',
    confirmPassword: 'Confirmer le nouveau mot de passe',
    changePassword: 'Changer le mot de passe',
    changingPassword: 'Modification…',
    passwordChanged: 'Votre mot de passe a été modifié.',
    provider: {
      help: (name: string) =>
        `Une fois votre compte lié à votre compte chez ${name}, «\u202fSe connecter avec ${name}\u202f» l’ouvre, dans cette appli d’administration et dans le lecteur web.`,
      linked: 'Lié',
      notLinked: 'Non lié',
      link: (name: string) => `Lier avec ${name}`,
      otherAddress:
        'Un lien se crée depuis l’adresse publique du serveur. Ouvrez cette page à cette adresse\u202f:',
      taken:
        'Le lien n’a pas été créé\u202f: votre compte chez le fournisseur est lié à un autre compte ici, ou ce compte est lié à quelqu’un d’autre.',
    },
    twoStep: {
      help: 'Après votre mot de passe, cette appli d’administration demande un code d’une application d’authentification sur votre téléphone. Les applis Jellyfin ne peuvent pas en demander\u202f: une fois activée, elles se connectent avec Quick Connect, que vous approuvez ici, et votre mot de passe seul ne les connecte plus. Les applis et navigateurs déjà connectés le restent.',
      off: 'Désactivée',
      on: 'Activée',
      offText: 'Votre mot de passe seul vous connecte.',
      onText:
        'Vous vous connectez avec votre mot de passe, puis un code de votre application d’authentification.',
      required:
        'Les administrateurs doivent utiliser la connexion en deux étapes sur ce serveur. Activez-la maintenant, ou elle vous sera demandée à votre prochaine connexion.',
      requiredOn:
        'Les administrateurs doivent utiliser la connexion en deux étapes sur ce serveur\u202f: elle reste activée.',
      unreadable:
        'POLYFIN_SECRET_KEY ne peut plus lire la clé de votre application d’authentification, comme après une restauration sous une autre clé\u202f: seuls vos codes de secours vous connectent. Désactivez la connexion en deux étapes avec votre mot de passe, puis réactivez-la.',
      turnOn: 'Activer',
      starting: 'Préparation…',
      scan: 'Scannez ce code QR avec votre application d’authentification, ou saisissez la clé à la main. Polyfin a créé le code lui-même\u202f: la clé ne part nulle part ailleurs.',
      qrLabel: 'Code QR de la clé, pour votre application d’authentification',
      key: 'Clé',
      openInApp: 'Ouvrir dans une application d’authentification de cet appareil',
      code: 'Code de l’application',
      codeHelp:
        'Le code à 6 chiffres que l’application affiche pour Polyfin. Il change toutes les 30 secondes.',
      confirm: 'Activer',
      confirming: 'Vérification…',
      turnedOn: 'La connexion en deux étapes est activée.',
      recoveryTitle: 'Vos codes de secours',
      recoveryHelp:
        'Chaque code vous connecte une fois, à la place d’un code de votre application, si vous perdez votre téléphone. Gardez-les en lieu sûr, par exemple dans un gestionnaire de mots de passe\u202f: ils ne sont affichés que maintenant.',
      copy: 'Copier les codes',
      copied: 'Les codes sont copiés.',
      copyFailed:
        'Les codes n’ont pas pu être copiés\u202f: sélectionnez-les et copiez-les à la main.',
      saved: 'Je les ai enregistrés',
      codesLeft: (n: number) =>
        n === 1 ? '1 code de secours restant' : `${n} codes de secours restants`,
      newCodes: 'Nouveaux codes de secours',
      newCodesTitle: 'Créer de nouveaux codes de secours\u202f?',
      newCodesText: 'Les nouveaux codes annulent les précédents.',
      making: 'Création…',
      turnOff: 'Désactiver',
      turnOffTitle: 'Désactiver la connexion en deux étapes\u202f?',
      turnOffText: 'Votre mot de passe seul vous connecte alors, ici et dans les applis Jellyfin.',
      turningOff: 'Désactivation…',
      turnedOff: 'La connexion en deux étapes est désactivée.',
      confirmWith: 'Confirmer avec',
      withCode: 'Un code',
      withPassword: 'Mon mot de passe',
      codeOrRecovery: 'Code de l’application, ou code de secours',
      password: 'Mot de passe',
    },
    tracking: {
      title: 'Suivi',
      description:
        'Connectez les services qui gardent la trace de ce que vous regardez et écoutez. Polyfin indique à chaque service connecté les films et les épisodes que vous regardez, ou les morceaux que vous écoutez, dans vos applications Jellyfin.',
      loading: 'Chargement des services de suivi…',
      status: {
        connected: 'Connecté',
        notConnected: 'Non connecté',
        waiting: 'En attente du code',
        waitingSignIn: 'En attente de vous',
        reconnect: 'À reconnecter',
        unreachable: 'Nouvelles tentatives',
        appRefused: 'Application refusée',
      },
      /** To an administrator: the services the server has no app for, which members do not see. */
      notSetUp: (names: string, count: number) =>
        count === 1
          ? `${names} n’est pas encore configuré sur ce serveur\u202f: ajoutez son application dans les paramètres pour le connecter ici.`
          : `${names} ne sont pas encore configurés sur ce serveur\u202f: ajoutez leurs applications dans les paramètres pour les connecter ici.`,
      openSettings: 'Ouvrir Paramètres › Suivi',
      setUpApp: (name: string) => `Configurer l’application ${name}`,
      codeIntro: (name: string) =>
        `Connectez votre compte ${name}\u202f: Polyfin vous donne un code à saisir sur le site de ${name}.`,
      keyIntro: (name: string) => `Connectez votre compte ${name} avec votre clé d’API ${name}.`,
      signInIntro: (name: string) =>
        `Connectez votre compte ${name}\u202f: connectez-vous sur le site de ${name} et autorisez Polyfin à y envoyer les morceaux que vous écoutez.`,
      tokenIntro: (name: string) =>
        `Connectez votre compte ${name} avec votre jeton d’utilisateur ${name}, pour y envoyer les morceaux que vous écoutez.`,
      keyLabel: (name: string) => `Clé d’API ${name}`,
      tokenLabel: (name: string) => `Jeton d’utilisateur ${name}`,
      savedKeyHelp:
        'Vous seul pouvez l’afficher. Pour utiliser une autre clé, déconnectez-vous, puis connectez-vous de nouveau.',
      keyHelp: {
        mdblist: 'Elle se trouve sur mdblist.com, dans Preferences, sous API key.',
        publicmetadb: 'Elle se trouve dans votre compte PublicMetaDB.',
        listenbrainz: 'Il se trouve sur listenbrainz.org, dans vos paramètres, sous User token.',
      },
      connect: 'Connecter',
      connecting: 'Connexion…',
      checking: 'Vérification de la clé…',
      reconnect: 'Reconnecter',
      newCode: 'Obtenir un nouveau code',
      signInAgain: 'Recommencer',
      enterCode: (site: string) => `Allez sur ${site}, connectez-vous et saisissez ce code\u202f:`,
      codeLabel: 'Code à saisir',
      openSite: (site: string) => `Ouvrir ${site}`,
      waiting: 'Cette page se met à jour toute seule une fois le code saisi.',
      expires: (when: string) => `Le code expire ${when}.`,
      codeEnded:
        'Le code a expiré ou a été refusé avant d’être saisi. Obtenez un nouveau code pour réessayer.',
      signInStep: (site: string) =>
        `Allez sur ${site}, connectez-vous si on vous le demande et autorisez Polyfin à utiliser votre compte.`,
      signInWaiting: 'Cette page se met à jour toute seule une fois l’autorisation donnée.',
      signInExpires: (when: string) => `Cette demande expire ${when}.`,
      signInEnded:
        'Polyfin n’a pas été autorisé à temps, ou a été refusé. Recommencez pour réessayer.',
      pinIntro: (name: string) =>
        `Connectez vos listes ${name}\u202f: autorisez Polyfin sur le site de ${name}, puis collez ici le code qu’il vous montre.`,
      redirectIntro: (name: string) =>
        `Connectez votre liste ${name}\u202f: autorisez Polyfin sur le site de ${name}, qui vous ramène ici.`,
      pinStep: (site: string) =>
        `Allez sur ${site}, connectez-vous si on vous le demande, autorisez Polyfin, puis copiez ici le code affiché.`,
      redirectStep: (site: string) =>
        `Allez sur ${site}, connectez-vous si on vous le demande et autorisez Polyfin\u202f: vous revenez ici une fois l’autorisation donnée.`,
      codeField: (name: string) => `Code ${name}`,
      codeFieldHelp: (name: string) => `Le code que ${name} affiche une fois Polyfin autorisé.`,
      addressField: 'Adresse ou code',
      addressFieldHelp: (name: string) =>
        `Si votre navigateur n’a pas pu ouvrir la page où ${name} l’a envoyé, copiez ici l’adresse de cette page depuis la barre d’adresse.`,
      pasteEnded:
        'Cette demande a expiré avant que Polyfin soit autorisé. Recommencez pour réessayer.',
      invalidCode: (name: string) =>
        `${name} n’a pas accepté ce code, ou il correspond à une demande précédente. Recommencez pour en obtenir un nouveau.`,
      tokenExpires: (date: string) => `, jusqu’au ${date}`,
      returning: (name: string) => `Connexion de votre compte ${name}…`,
      connectedAs: 'Connecté avec le compte ',
      connectedWithKey: 'Connecté avec votre clé d’API',
      connected: 'Connecté',
      connectedOn: (date: string) => ` le ${date}`,
      lastSent: ', dernier envoi ',
      nothingSent: ', rien d’envoyé pour l’instant',
      connectedToast: (name: string) => `${name} est connecté.`,
      disconnectedToast: (name: string) => `${name} est déconnecté.`,
      problemReconnect: (name: string) =>
        `${name} n’accepte plus cette connexion, donc plus rien ne lui est envoyé. Reconnectez-vous pour reprendre l’envoi de ce que vous regardez.`,
      problemUnreachable: (name: string) =>
        `${name} n’a pas pu être joint ces derniers temps. Polyfin réessaie, et envoie ce que vous avez regardé dès qu’il répond.`,
      disconnect: 'Déconnecter',
      disconnectTitle: (name: string) => `Déconnecter ${name}\u202f?`,
      disconnectBody: (name: string) =>
        `Polyfin cesse de lui indiquer ce que vous regardez. Ce qu’il a déjà reste sur ${name}.`,
      invalidKey: (name: string) =>
        `${name} n’a pas accepté cette clé. Copiez-la de nouveau depuis votre compte ${name}.`,
      invalidToken: (name: string) =>
        `${name} n’a pas accepté ce jeton. Copiez-le de nouveau depuis vos paramètres ${name}.`,
      serviceUnreachable: (name: string) =>
        `${name} n’a pas pu être joint. Réessayez dans quelques minutes.`,
      notAvailable: (name: string) =>
        `${name} n’est pas configuré sur ce serveur\u202f: un administrateur doit d’abord ajouter l’application ${name}.`,
      appRefused: (name: string) =>
        `${name} a refusé l’application de ce serveur. Un administrateur doit vérifier ses identifiants dans Paramètres › Suivi.`,
      traktCodeEnded:
        'Le code a expiré, ou Trakt l’a refusé. Si Trakt a refusé votre connexion, vérifiez deux points\u202f: un administrateur a ajouté votre nom d’utilisateur Trakt à l’application Trakt de ce serveur, dans ses Members\u202f; et, avec un compte Trakt gratuit, aucune autre application n’est connectée, car Trakt n’en permet qu’une (déconnectez-la sur Trakt dans Settings › Connected apps, ou passez à Trakt VIP). Obtenez ensuite un nouveau code.',
      traktAppRefused:
        'Trakt a refusé cette connexion. Vérifiez qu’un administrateur a ajouté votre nom d’utilisateur Trakt à l’application Trakt de ce serveur, dans ses Members, et qu’aucune autre application n’est connectée à votre compte Trakt gratuit, car Trakt n’en permet qu’une. Sinon, un administrateur doit vérifier les identifiants de l’application dans Paramètres › Suivi.',
      history: {
        toggle: (name: string) => `Importer mon historique ${name}`,
        toggleHelp: (name: string, every: string) =>
          `Marque comme vu dans Polyfin ce que vous avez regardé sur ${name}, et reprend là où vous vous êtes arrêté, pour que Reprendre et À suivre correspondent. Importé ${every}\u202f; rien n’est renvoyé à ${name}.`,
        listsToggle: (name: string) => `Importer mes listes ${name}`,
        listsToggleHelp: (name: string, every: string) =>
          `Marque comme vus dans Polyfin les épisodes que vos listes ${name} comptent comme vus\u202f: jusqu’à la progression de chaque entrée pour Watching, On hold et Dropped, tous pour Completed. Importé ${every}\u202f; l’importation ne fait qu’ajouter.`,
        listCounts: (played: number, unmapped: number) =>
          `${played <= 1 ? `${played} titre marqué vu` : `${played} titres marqués vus`}, ${unmapped <= 1 ? `${unmapped} titre introuvable` : `${unmapped} titres introuvables`} dans Polyfin.`,
        importNow: 'Importer maintenant',
        importing: 'Importation…',
        importingStatus: 'Importation de votre historique…',
        never: 'Pas encore importé.',
        lastImport: 'Dernière importation',
        colon: '\u202f: ',
        nextImport: 'Prochaine importation',
        counts: (played: number, resumed: number, unmapped: number) =>
          `${played <= 1 ? `${played} titre marqué vu` : `${played} titres marqués vus`}, ${resumed <= 1 ? `${resumed} point de reprise` : `${resumed} points de reprise`}, ${unmapped <= 1 ? `${unmapped} titre introuvable` : `${unmapped} titres introuvables`} dans Polyfin.`,
        problem: {
          reconnect: (name: string) =>
            `${name} a refusé la connexion lors de la dernière importation. Reconnectez-vous pour importer votre historique.`,
          unreachable: (name: string) =>
            `${name} n’a pas pu être lu entièrement lors de la dernière importation. Ce qui a été lu a été importé\u202f; la prochaine importation réessaie.`,
          rate_limited: (name: string) =>
            `${name} a demandé à Polyfin d’attendre lors de la dernière importation. Ce qui a été lu a été importé\u202f; la prochaine importation réessaie.`,
        },
        watchlist: {
          lists: {
            trakt: 'watchlist',
            mdblist: 'watchlist',
            simkl: 'liste Plan to Watch',
            anilist: 'liste Plan to Watch',
            myanimelist: 'liste Plan to Watch',
            publicmetadb: 'watchlist',
          },
          toggle: (name: string, list: string) => `Importer ma ${list} ${name}`,
          toggleHelp: (name: string, list: string) =>
            `Place les films et séries de votre ${list} ${name} dans la liste de lecture «\u202fÀ regarder\u202f» de vos applis Jellyfin, à chaque importation, une série sous forme de ses épisodes diffusés. Seul ce que vous n’avez pas encore vu y est ajouté. Ce que vous avez commencé y reste. Un titre que ${name} ne liste plus en sort, sauf si vous l’avez commencé ou ajouté vous-même. Rien n’est renvoyé à ${name}.`,
          syncToggle: (name: string, list: string) => `Synchroniser ma ${list} ${name}`,
          syncHelp: (name: string, list: string) =>
            `Place les films et séries de votre ${list} ${name} dans la liste de lecture «\u202fÀ regarder\u202f» de vos applis Jellyfin, à chaque importation, une série sous forme de ses épisodes diffusés. Une fois cette option activée, les films et séries que vous y ajoutez ou en retirez vous-même lui sont envoyés. Une série n’en sort qu’une fois qu’il n’en reste aucun épisode. Déplacer des entrées, regarder un titre ou supprimer la liste n’y change rien.`,
          simklNote:
            'Un titre que Simkl liste comme en cours, terminé, en pause ou abandonné reste tel quel.',
          full: (name: string) =>
            `${name} a refusé le dernier titre envoyé\u202f: votre watchlist ${name} est pleine. Faites-y de la place\u202f; cet avertissement disparaît dès qu’un changement passe.`,
          counts: (added: number, unmapped: number) =>
            `${added <= 1 ? `${added} ajouté` : `${added} ajoutés`} à «\u202fÀ regarder\u202f», ${unmapped <= 1 ? `${unmapped} titre introuvable` : `${unmapped} titres introuvables`} dans Polyfin.`,
          added: (added: number) =>
            `${added <= 1 ? `${added} ajouté` : `${added} ajoutés`} à «\u202fÀ regarder\u202f».`,
        },
        ratings: {
          toggle: 'Synchroniser mes notes',
          toggleHelp: (name: string) =>
            `Envoie à ${name} les notes que vous donnez aux films et aux séries, et donne à vos titres sans note vos notes ${name} à chaque importation. Une série que ${name} découpe en plusieurs entrées est ignorée.`,
          counts: (rated: number, skipped: number) =>
            `${rated <= 1 ? `${rated} titre noté` : `${rated} titres notés`}, ${skipped <= 1 ? `${skipped} note ignorée` : `${skipped} notes ignorées`}.`,
        },
      },
    },
  },
  shareLinks: {
    share: 'Partager un titre',
    off: 'Vous ne pouvez pas créer de lien de partage pour le moment\u202f: un administrateur les a désactivés pour ce serveur ou pour votre compte. Les liens encore actifs ne sont pas lus en attendant.',
    empty: 'Aucun lien partagé',
    emptyHelp:
      '«\u202fPartager un titre\u202f» donne un film ou un épisode grâce à un lien. Dans le lecteur web, la page d’un film ou d’un épisode propose aussi «\u202fPartager\u202f».',
    userEmpty: 'Cet utilisateur n’a aucun lien partagé.',
    expiresLabel: 'Expire',
    expiredLabel: 'Expiré',
    revokedLabel: 'Révoqué',
    plays: (count: number) => (count <= 1 ? `${count} lecture` : `${count} lectures`),
    viewers: (count: number) =>
      count === 1 ? '1 spectateur à la fois' : `${count} spectateurs à la fois`,
    states: { active: 'Actif', expired: 'Expiré', revoked: 'Révoqué' },
    revoke: 'Révoquer',
    revokeLabel: (title: string) => `Révoquer le lien vers ${title}`,
    revokeTitle: 'Révoquer ce lien partagé\u202f?',
    revokeConfirm:
      'Le lien cesse aussitôt de fonctionner, et la personne qui regarde grâce à lui est arrêtée en quelques secondes.',
    revoking: 'Révocation…',
    revoked: 'Le lien partagé est révoqué.',
    search: 'Chercher dans vos bibliothèques',
    searchHelp: 'Un film, ou une série pour choisir l’un de ses épisodes.',
    searchButton: 'Chercher',
    searching: 'Recherche…',
    noTitles: 'Aucun film ni aucune série trouvé.',
    titlesFound: (term: string) => `Titres trouvés pour ${term}`,
    pickTitle: (name: string, details: string) => `Partager ${name}, ${details}`,
    episodesOf: (series: string) => `Épisodes de ${series}`,
    noEpisodes: 'Cette série n’a aucun épisode que vous pouvez partager.',
    back: 'Retour aux résultats',
    chosen: 'Titre',
    change: 'Changer',
    expires: 'Expire après',
    expiresHelp: 'Personne ne peut plus ouvrir le lien ensuite. Vous pouvez le révoquer avant.',
    after: (hours: number) =>
      hours === 1 ? '1 heure' : hours === 24 ? '1 jour' : `${hours / 24} jours`,
    viewersLabel: 'Spectateurs à la fois',
    viewersHelp:
      'Combien de personnes peuvent regarder grâce au lien en même temps. Chacune compte comme l’une de vos lectures simultanées.',
    submit: 'Créer le lien',
    creating: 'Création…',
    createdTitle: 'Lien créé',
    createdNotice: (title: string) =>
      `Toute personne qui a ce lien peut regarder ${title} dans un navigateur, sans compte, jusqu’à son expiration. Copiez-le maintenant\u202f: il n’est affiché que cette fois.`,
    copy: 'Copier le lien',
    copied: 'Lien copié.',
    copyFailed: 'Le lien n’a pas pu être copié. Sélectionnez-le et copiez-le à la main.',
    done: 'Terminé',
  },
  resetPreferences: {
    button: 'Rétablir mes préférences',
    title: 'Rétablir vos préférences\u202f?',
    help: 'Ce que vous avez choisi vous-même reprend les valeurs par défaut du serveur\u202f:',
    metadataLanguage: 'Langue des métadonnées\u202f: Celle du serveur',
    webTheme:
      'Thème du lecteur web\u202f: Celui du serveur, sauf si votre administrateur a choisi le vôtre',
    audioRegion: 'Région audio\u202f: Aucune',
    homeRows: 'Rangées d’accueil\u202f: toutes les rangées s’affichent de nouveau',
    nextUpWithResume:
      'Retirer de «\u202fContinuer de regarder\u202f»\u202f: laisse «\u202fÀ suivre\u202f» tel quel',
    onNowFavoritesOnly:
      'Chaînes favorites seulement\u202f: désactivé, «\u202fEn ce moment\u202f» affiche toutes les chaînes, vos favorites en premier',
    trackChoices: 'Choix des pistes\u202f: oubliés pour chaque série et chaque film',
    appPreferences:
      'Les préférences que les applications Jellyfin ont enregistrées dans votre compte\u202f: langues et mode de l’audio et des sous-titres, préférences de l’écran d’accueil et d’affichage',
    browserSettings:
      'Les réglages du lecteur web gardés dans chaque navigateur, comme son thème d’affichage, son CSS personnalisé, son économiseur d’écran et ses arrière-plans\u202f: oubliés au prochain chargement du lecteur web dans ce navigateur',
    kept: 'Ce que vous avez regardé, vos favoris, vos points de reprise, vos connexions et vos imports restent.',
    confirm: 'Rétablir',
    resetting: 'Rétablissement…',
    done: 'Vos préférences ont été rétablies.',
  },
  importTitles: {
    notFound: (count: number) =>
      count <= 1 ? `${count} titre introuvable` : `${count} titres introuvables`,
    linkedCount: (count: number) =>
      count <= 1 ? `${count} titre associé` : `${count} titres associés`,
    title: (source: string) => `Titres introuvables\u202f: ${source}`,
    help: 'Associez-en un à son titre sur IMDb ou TMDB\u202f: ce qu’il importerait est ajouté aussitôt, puis à chaque import suivant.',
    none: 'Il ne reste aucun titre dans cette liste.',
    trackerReasons: {
      not_found: 'Absent de Polyfin',
      not_mapped: 'Non identifié par Polyfin',
    },
    morePlaces: (count: number) => `et ${count} de plus`,
    fieldLabel: (title: string) => `Associer ${title} à`,
    fieldHint: 'Un identifiant IMDb ou TMDB, ou l’adresse du titre sur IMDb ou TMDB',
    placeholder: 'tt1234567, tmdb:123…',
    link: 'Associer',
    linkedTo: (title: string, by: string | null) =>
      by === null ? `Associé à ${title}.` : `Associé à ${title} par ${by}.`,
    marksStay:
      'Retirer l’association l’arrête aux imports suivants. Les marques déjà posées restent.',
    unlink: 'Retirer l’association',
    linked: (title: string, target: string) => `${title} est associé à ${target}.`,
    unlinked: (title: string) =>
      `L’association de ${title} est retirée. Les marques déjà posées restent.`,
    errors: {
      invalid_target:
        'Saisissez un identifiant IMDb (tt…), un identifiant TMDB, ou l’adresse d’un titre sur IMDb ou TMDB.',
      kind_mismatch:
        'Ce titre est d’un autre type\u202f: associez un film à un film, et une série ou un épisode à une série.',
      target_not_found: 'Aucun titre n’a cet identifiant TMDB.',
    },
    sectionTitle: 'Titres introuvables',
    sectionHelp:
      'Les titres que les imports de ce membre n’ont pas trouvés, par import. Associez-en un à son titre sur IMDb ou TMDB\u202f: l’association s’applique aussitôt, puis à chaque import suivant.',
    sectionNone: 'Ses imports ont trouvé tous les titres.',
  },
}

export default account
