import type en from '../en/settings'
import type { RangeText } from '../en/settings'

const settings: typeof en = {
  settings: {
    tracking: {
      description:
        'Chaque utilisateur peut connecter ses propres comptes Trakt, Simkl, MDBList, PublicMetaDB, AniList et MyAnimeList depuis sa page Mon compte, et Polyfin indique à ces services ce qu’il regarde\u202f; Last.fm et ListenBrainz reçoivent les morceaux qu’il écoute. Trakt, Simkl, AniList, MyAnimeList et Last.fm ont d’abord besoin d’une application de ce serveur, à configurer ici. MDBList, PublicMetaDB et ListenBrainz n’ont besoin de rien.',
      traktSetup:
        'Créez une application sur developer.trakt.tv, dans My Apps\u202f: liez votre compte GitHub, que Trakt demande à tout développeur, puis créez une application de type Development, du nom de votre choix, avec l’adresse de redirection ci-dessous. Dans ses Members, ajoutez le nom d’utilisateur Trakt de chaque utilisateur qui s’y connectera, 16 au plus (vous pouvez toujours vous connecter vous-même). Copiez ensuite ici son client ID, et son client secret si Trakt en affiche un.',
      traktOlderApps:
        'Les applications créées avant octobre 2026 fonctionnent toujours avec leur client secret et leur adresse de redirection, urn:ietf:wg:oauth:2.0:oob\u202f; liez-leur votre compte GitHub avant le 1er janvier 2027, sinon Trakt ne laissera plus les utilisateurs s’y connecter. Un compte Trakt gratuit ne connecte qu’une application tierce à la fois\u202f: un utilisateur qui en a déjà connecté une autre la déconnecte sur Trakt, dans Settings › Connected apps, ou passe à Trakt VIP.',
      redirectUri: 'Adresse de redirection (redirect URI) à saisir dans l’application',
      traktClientId: 'Client ID Trakt',
      traktClientIdHelp:
        'Laissez vide pour désactiver Trakt. Les utilisateurs peuvent se connecter une fois le client ID enregistré.',
      traktClientSecret: 'Client secret Trakt',
      traktClientSecretHelp:
        'Facultatif\u202f: seules les applications créées avant octobre 2026 en ont un.',
      simklSetup:
        'Créez une application sur simkl.com, dans Settings, Developer, Create new app, du type «\u202fTV, devices & command line\u202f» (l’AUTH V2 de Simkl\u202f; elle n’a pas besoin d’adresse de redirection, et les client ID des anciennes applications AUTH V1 sont refusés). Donnez-lui le nom de votre choix, puis copiez ici son client ID.',
      simklClientId: 'Client ID Simkl',
      simklClientIdHelp:
        'Laissez vide pour désactiver Simkl. Aucun client secret n’est nécessaire.',
      lastFmSetup:
        'Créez un compte d’API sur last.fm, à l’adresse last.fm/api/account/create. Donnez-lui le nom de votre choix et laissez son adresse de rappel (callback URL) vide\u202f: les utilisateurs autorisent Polyfin sur Last.fm, et Polyfin demande lui-même leur session à Last.fm. Copiez ensuite ici sa clé d’API et son secret partagé.',
      lastFmApiKey: 'Clé d’API Last.fm',
      lastFmApiKeyHelp:
        'Laissez vide pour désactiver Last.fm. Les utilisateurs peuvent se connecter une fois la clé d’API et le secret partagé enregistrés.',
      lastFmSecret: 'Secret partagé Last.fm',
      lastFmSecretHelp: 'Affiché sur la page de votre compte d’API sur last.fm, sous la clé d’API.',
      aniListSetup:
        'Créez une application sur anilist.co, dans Settings, Developer, Create New Client. Donnez-lui le nom de votre choix, et comme adresse de redirection l’adresse ci-dessous, où AniList montre aux utilisateurs le code qu’ils collent dans Polyfin. Copiez ensuite ici son client ID et son client secret.',
      aniListClientId: 'Client ID AniList',
      aniListClientIdHelp:
        'Laissez vide pour désactiver AniList. Les utilisateurs peuvent se connecter une fois le client ID et le client secret enregistrés.',
      aniListClientSecret: 'Client secret AniList',
      aniListClientSecretHelp:
        'Affiché sur la page de l’application sur anilist.co, sous le client ID.',
      myAnimeListSetup:
        'Créez une application sur myanimelist.net, dans Account Settings, API, Create ID, du type «\u202fweb\u202f». Donnez-lui le nom de votre choix, et comme adresse de redirection l’adresse ci-dessous\u202f: MyAnimeList y renvoie le navigateur des utilisateurs une fois Polyfin autorisé. Seul leur navigateur doit pouvoir l’atteindre. Copiez ensuite ici son client ID et son client secret.',
      myAnimeListRedirectHelp:
        'L’adresse publique de ce serveur, dans Paramètres › Notifications, sinon l’adresse que vous utilisez maintenant.',
      myAnimeListClientId: 'Client ID MyAnimeList',
      myAnimeListClientIdHelp:
        'Laissez vide pour désactiver MyAnimeList. Les utilisateurs peuvent se connecter une fois le client ID et le client secret enregistrés.',
      myAnimeListClientSecret: 'Client secret MyAnimeList',
      myAnimeListClientSecretHelp:
        'Affiché sur la page de l’application sur myanimelist.net, sous le client ID.',
    },
    title: 'Paramètres',
    description: 'Options qui s’appliquent à l’ensemble du serveur.',
    serverName: 'Nom du serveur',
    serverNameHelp: (r: RangeText) =>
      `De ${r.min} à ${r.max} caractères, affiché dans les applications Jellyfin.`,
    quickConnect: 'Autoriser Quick Connect',
    quickConnectHelp:
      'Permet aux applications TV et mobiles de se connecter avec un code autorisé ici\u202f: 6 chiffres pour les applications Jellyfin, 8 pour les applications TV de Silo tant que les applications de Silo sont autorisées.',
    language: 'Langue des noms générés',
    languageHelp:
      'Polyfin nomme lui-même certains éléments dans les applications Jellyfin\u202f: les saisons («\u202fSaison 1\u202f», «\u202fÉpisodes spéciaux\u202f»), les épisodes sans titre et le type ajouté aux bibliothèques de même nom («\u202fPopulaires (Films)\u202f»).',
    ratingCountry: 'Pays des classifications',
    ratingCountryHelp:
      'Polyfin affiche et juge la classification de chaque titre pour ce pays\u202f: les applications montrent sa classification là-bas, comme VM14 en Italie, et les limites d’âge des utilisateurs se choisissent parmi ses classifications. Le changer peut assouplir ou durcir des limites, car un titre peut y être classé pour un public plus jeune ou plus âgé. Les titres sont relus au fil du temps\u202f: leurs classifications changent peu à peu.',
    legacyAuthorization: 'Autoriser l’authentification héritée',
    legacyAuthorizationHelp:
      'Accepte les anciens en-têtes X-Emby-*, le paramètre api_key et le schéma Emby pour les applications qui en ont encore besoin. Désactivé par défaut, comme dans Jellyfin 12.4.',
    siloApps: 'Autoriser les applications de Silo',
    siloAppsHelp:
      'Permet aux applications de Silo pour iPhone, iPad, Apple TV, Mac et Android de se connecter et de lire, par l’API de Silo sous /api/v2, comme les applications Jellyfin, dans les limites de chaque utilisateur. Désactivé, cette API ne répond rien.',
    moonfin: 'Servir le compagnon de Moonfin',
    moonfinHelp:
      'Les applications Moonfin trouvent alors le compagnon propre à Polyfin\u202f: les réglages de chaque utilisateur synchronisés entre ses appareils, les notes MDBList et les compléments TMDB. Les autres applications ne voient aucun changement. Chaque utilisateur peut être réglé à part sur sa page, dans Utilisateurs.',
    moonfinDefaults: {
      title: 'Valeurs par défaut de Moonfin',
      help: 'Les réglages que prennent les applications Moonfin pour ce qu’un utilisateur n’a jamais réglé. Global vaut pour tous les appareils\u202f; TV, Ordinateur et Mobile l’emportent sur lui pour ce type d’appareil.',
      profiles: 'Profils',
      count: (count: number) =>
        count === 0
          ? 'Aucun réglage défini'
          : count === 1
            ? '1 réglage défini'
            : `${count} réglages définis`,
      take: 'Prendre d’un compte',
      takeTitle: (profile: string) => `Prendre le profil ${profile} d’un compte`,
      takeHelp: (profile: string) =>
        `Les réglages synchronisés d’un compte, dans le profil choisi, remplacent les valeurs par défaut du profil ${profile}, modifications non enregistrées comprises. Les clés d’API et les éléments masqués propres au compte sont laissés de côté.`,
      account: 'Compte',
      from: 'Son profil',
      copy: 'Copier',
      copied: (profile: string) => `Valeurs par défaut du profil ${profile} prises du compte.`,
      noAccounts:
        'Aucun compte n’a encore de réglages synchronisés. Configurez d’abord Moonfin sur un compte.',
      editor: (profile: string) => `Valeurs par défaut du profil ${profile} en JSON`,
      editorHelp:
        'Un objet JSON des réglages de Moonfin, sous leurs noms dans l’application. Un réglage absent reste au choix de l’utilisateur. Les clés d’API et les éléments masqués propres à un utilisateur n’y sont jamais gardés.',
      notObject: 'Écrivez un objet JSON, entre { et }.',
      apply: 'Appliquer aux utilisateurs',
      applyHelp:
        'Écrit les valeurs par défaut enregistrées dans les réglages de chaque utilisateur qui a synchronisé, chaque profil dans le même profil.',
      saveFirst:
        'Enregistrez ou annulez d’abord les modifications\u202f: les utilisateurs reçoivent les valeurs enregistrées.',
      applyTitle: 'Appliquer les valeurs par défaut aux utilisateurs\u202f?',
      applyIntro:
        'Les valeurs par défaut enregistrées vont dans les réglages de chaque utilisateur qui a synchronisé, chaque profil dans le même.',
      applyMode: 'Manière',
      merge: 'Fusionner',
      reset: 'Remplacer',
      mergeHelp:
        'Chaque réglage défini par les valeurs par défaut prend leur valeur\u202f; les utilisateurs gardent leurs autres réglages.',
      resetHelp:
        'Les réglages de chaque utilisateur deviennent les valeurs par défaut\u202f; seuls ses clés d’API et ses éléments masqués restent. C’est irréversible.',
      applyConfirm: 'Appliquer',
      applied: (count: number) =>
        count === 0
          ? 'Aucun utilisateur n’avait de réglages synchronisés.'
          : count === 1
            ? '1 utilisateur mis à jour.'
            : `${count} utilisateurs mis à jour.`,
    },
    moonfinMessages: {
      title: 'Messages aux applications Moonfin',
      help: 'Vos annonces aux utilisateurs des applications Moonfin, affichées dans leur fenêtre de messages, dans cet ordre. Chaque utilisateur ne reçoit que les messages qui lui sont destinés, entre leurs dates, même si son application était fermée quand vous les avez écrits.',
      loading: 'Chargement des messages…',
      empty: 'Aucun message',
      emptyHint:
        'Écrivez un message pour prévenir les utilisateurs d’un changement, d’une maintenance ou d’une nouveauté.',
      add: 'Écrire un message',
      addTitle: 'Écrire un message',
      editTitle: (name: string) => `Modifier ${name}`,
      untitled: 'Message sans titre',
      edit: 'Modifier',
      delete: 'Supprimer',
      deleteTitle: (name: string) => `Supprimer ${name}\u202f?`,
      deleteBody:
        'Le message quitte aussitôt les applications des utilisateurs à qui il était destiné.',
      deleted: (name: string) => `${name} est supprimé.`,
      saved: (name: string) =>
        `${name} est enregistré. Les applications ouvertes l’affichent aussitôt.`,
      create: 'Envoyer',
      creating: 'Envoi…',
      titleLabel: 'Titre',
      body: 'Message',
      bodyHelp: (length: number, max: number) =>
        `Markdown\u202f: **gras**, *italique*, listes, [liens](https://…). ${length} caractères sur ${max}.`,
      noText: 'Écrivez un titre ou un message.',
      preview: 'Aperçu',
      previewEmpty: 'Le message s’affiche ici à mesure que vous l’écrivez.',
      color: 'Couleur',
      colors: { white: 'Blanc', blue: 'Bleu', green: 'Vert', yellow: 'Jaune', red: 'Rouge' },
      delivery: 'Arrivée',
      deliveries: { inbox: 'Pastille sur le menu', popup: 'S’ouvre tout seul' },
      deliveryHelp: {
        inbox: 'Le bouton des messages le montre non lu jusqu’à ce que l’utilisateur l’ouvre.',
        popup:
          'La fenêtre des messages s’ouvre d’elle-même, une fois, dès que l’application le reçoit.',
      },
      audience: 'Destinataires',
      audiences: { all: 'Tout le monde', users: 'Utilisateurs choisis', admins: 'Administrateurs' },
      noUser: 'Choisissez au moins un utilisateur.',
      users: 'Utilisateurs',
      findUser: 'Trouver un utilisateur',
      chosenCount: (count: number) =>
        count === 0
          ? 'Aucun utilisateur choisi'
          : count === 1
            ? '1 utilisateur choisi'
            : `${count} utilisateurs choisis`,
      noUserFound: 'Aucun utilisateur ne porte ce nom.',
      administrator: 'Administrateur',
      dates: 'Quand',
      start: 'À partir du',
      end: 'Jusqu’au',
      datesHelp: 'Dans votre fuseau horaire. Vide\u202f: dès maintenant, et sans fin.',
      dateOrder: 'La fin doit venir après le début.',
      link: 'Bouton de lien',
      linkHelp: 'Facultatif\u202f: un bouton sous le message qui ouvre une adresse web.',
      linkLabel: 'Libellé du bouton',
      linkUrl: 'Adresse',
      linkInvalid: 'Écrivez une adresse qui commence par http:// ou https://.',
      linkHalf: 'Donnez au bouton un libellé et une adresse, ou ni l’un ni l’autre.',
      shownToAll: 'Pour tout le monde',
      shownToAdmins: 'Pour les administrateurs',
      shownToUsers: (names: string[]) =>
        names.length <= 3
          ? `Pour ${names.join(', ')}`
          : `Pour ${names.slice(0, 2).join(', ')} et ${names.length - 2} autres`,
      someone: 'un utilisateur inconnu',
      from: (date: string) => `à partir du ${date}`,
      until: (date: string) => `jusqu’au ${date}`,
      popupBadge: 'S’ouvre tout seul',
      states: { scheduled: 'Programmé', ended: 'Terminé' },
    },
    updateCheck: 'Rechercher les nouvelles versions',
    updateCheckHelp:
      'Une fois par jour, et peu après le démarrage, Polyfin demande à GitHub sa dernière version publiée, en n’envoyant que sa propre version. Une version plus récente s’affiche sur l’Accueil et dans Système › Santé, et est envoyée aux notifications «\u202fNouvelle version\u202f». Désactivé, Polyfin ne contacte jamais GitHub.',
    includePrereleases: 'Inclure les préversions',
    includePrereleasesHelp:
      'La recherche des nouvelles versions et les mises à jour de Polyfin Desktop tiennent aussi compte des préversions, comme 1.4.0-rc.1\u202f: une préversion plus récente s’affiche sur l’Accueil et dans Système › Santé, et Polyfin Desktop propose de l’installer. Les préversions servent à essayer ce qui arrive, et peuvent avoir des bogues. Désactivé, seules les versions publiées comptent.',
    restartConfirmed: 'Polyfin est redémarré quand il s’arrête',
    restartConfirmedHelp:
      'Activez-le une fois que le conteneur de Polyfin a une politique de redémarrage qui le relance, comme unless-stopped, always ou on-failure, ou que son gestionnaire de services le fait. Polyfin ne peut pas voir la politique de redémarrage de son conteneur sans le socket Docker, qui ne lui est jamais donné\u202f: tant que c’est désactivé, Redémarrer sur l’Accueil avertit que Polyfin pourrait ne pas revenir.',
    updateToolUrl: 'Adresse de l’outil de mise à jour',
    updateToolUrlHelp:
      'L’API de mise à jour d’un outil que vous faites tourner à côté de Polyfin pour mettre à jour son conteneur, comme http://updater:8080/v1/update. «\u202fMettre à jour maintenant\u202f», sur l’Accueil, lui envoie une requête POST sans corps. Vide, ce bouton est masqué.',
    updateToolToken: 'Jeton de l’outil de mise à jour',
    updateToolTokenHelp:
      'Envoyé dans un en-tête Authorization: Bearer avec chaque requête, si l’outil en demande un. Chiffré si le serveur a une POLYFIN_SECRET_KEY, comme les autres secrets, et enregistré tel quel sinon.',
    localDiscovery: 'Répondre à la découverte sur le réseau local',
    localDiscoveryHelp:
      'Les applications Jellyfin et Emby qui cherchent des serveurs sur le réseau local trouvent Polyfin et l’affichent, sans qu’il faille saisir son adresse. Elles le demandent sur le port UDP 7359, et Polyfin ne répond qu’aux adresses du réseau local. S’applique tout de suite, sans redémarrage. Avec Docker, il faut le réseau de l’hôte ou le port 7359/udp publié\u202f: voir la documentation d’installation.',
    localAddress: 'Adresse sur le réseau local',
    localAddressHelp:
      'L’adresse à laquelle les applications du réseau local joignent Polyfin, comme http://192.168.1.10:8096. Les réponses à la découverte la donnent, et les applications Jellyfin la lisent comme l’adresse locale du serveur. Vide, les réponses donnent l’adresse de l’interface réseau qui joint l’application\u202f: c’est la bonne, sauf si Polyfin tourne dans un réseau bridge de Docker. Saisissez alors l’adresse de l’hôte et le port de Polyfin.',
    torrents: {
      description:
        'Certains addons listent des torrents plutôt que des liens. Polyfin peut les lire\u202f: il ne rejoint l’essaim d’un torrent que pendant qu’une lecture le lit, et garde tout son trafic sur une seule route, une interface réseau comme celle d’un VPN, un proxy SOCKS5, ou un tunnel WireGuard que Polyfin fait tourner lui-même. Rien n’est jamais envoyé par un autre chemin. Les morceaux sont gardés dans l’Espace disque des fichiers en lecture, dans Paramètres › Lecture.',
      play: 'Lire les flux torrent',
      playHelp:
        'Désactivé par défaut. Lire un torrent le télécharge auprès d’autres pairs, et partage ce qui a été téléchargé tant que la limite d’envoi le permet\u202f: vous répondez de ce que ce serveur télécharge et partage. Les utilisateurs ont aussi besoin de Peut lire les flux torrent, sur leur page dans Utilisateurs. Demande une route.',
      route: 'Route',
      routeHelp:
        'Chaque socket des torrents, pour les pairs, les trackers et le DHT, ne passe que par là. Quand elle ne fonctionne pas, les versions torrent restent listées mais ne démarrent pas\u202f: une lecture les passe, et un torrent déjà en lecture continue pendant une courte coupure. Système › Santé dit pourquoi.',
      routeHelpNoInterface:
        'Chaque socket des torrents, pour les pairs, les trackers et le DHT, ne passe que par là. Ce système ne lie aucun socket à une interface réseau, ce que seul Linux fait, comme Polyfin Desktop sous Windows et macOS\u202f: un proxy SOCKS5 ou un tunnel WireGuard porte les torrents. Quand la route ne fonctionne pas, les versions torrent restent listées mais ne démarrent pas\u202f: une lecture les passe, et un torrent déjà en lecture continue pendant une courte coupure. Système › Santé dit pourquoi.',
      routes: {
        interface: 'Interface réseau',
        proxy: 'Proxy SOCKS5',
        wireguard: 'Tunnel WireGuard',
      },
      interface: 'Interface réseau des torrents',
      interfaceHelp:
        'Son nom, comme wg0. Chaque socket des torrents y est lié, et les noms des trackers sont résolus par elle. Linux seulement. Sous Docker, le conteneur doit voir l’interface\u202f: voir la documentation des torrents.',
      proxy: 'Proxy SOCKS5 des torrents',
      proxyHelp:
        'Son adresse et son port, comme 10.0.0.2:1080. Les pairs et les trackers HTTP passent par son CONNECT. Les trackers UDP, le DHT et uTP ont besoin de son UDP ASSOCIATE, et restent désactivés sans lui. À travers un proxy, aucun pair ne peut se connecter à Polyfin.',
      proxyUser: 'Utilisateur du proxy',
      proxyUserHelp: 'Vide quand le proxy n’en demande pas.',
      proxyPassword: 'Mot de passe du proxy',
      proxyPasswordHelp: 'Stocké chiffré quand POLYFIN_SECRET_KEY est définie.',
      wireGuard: 'Configuration WireGuard',
      wireGuardHelp:
        'Collez le .conf que votre fournisseur de VPN donne pour WireGuard. Polyfin fait tourner le tunnel lui-même, pour les seuls torrents, sans rien à configurer sur ce système. Les noms des trackers sont résolus à travers le tunnel par ses serveurs DNS, jamais autrement. Aucun pair ne peut se connecter à Polyfin. Stockée chiffrée quand POLYFIN_SECRET_KEY est définie, et jamais réaffichée.',
      wireGuardSaved: (endpoint: string, addresses: string) =>
        `Une configuration est enregistrée\u202f: serveur ${endpoint}, adresses ${addresses}.`,
      wireGuardDns: (servers: string) =>
        `Les noms des trackers sont résolus par ${servers}, à travers le tunnel.`,
      wireGuardNoDns:
        'Elle ne nomme aucun serveur DNS\u202f: les trackers désignés par un nom d’hôte ne sont pas joints, ceux désignés par une adresse le sont.',
      wireGuardReplace: 'Collez une autre configuration pour remplacer celle enregistrée.',
      downloadLimit: 'Limite de téléchargement (Mbit/s)',
      downloadLimitHelp: (r: RangeText) =>
        `0 signifie aucune limite. De 0 à ${r.max}\u202f; ${r.default} par défaut.`,
      uploadLimit: 'Limite d’envoi (Mbit/s)',
      uploadLimitHelp: (r: RangeText) =>
        `À 0, rien n’est partagé en retour, et les pairs favorisent ceux qui partagent\u202f: le démarrage peut être plus lent. Le partage s’arrête à la fin de la lecture. De 0 à ${r.max}\u202f; ${r.default} par défaut.`,
      atOnce: 'Torrents simultanés',
      atOnceHelp: (r: RangeText) =>
        `Combien de torrents peuvent tourner en même temps, pour tous les utilisateurs ensemble. À la limite, un titre lit une autre de ses versions qui n’est pas un torrent, ou est dit illisible pour le moment\u202f; une place se libère quand un torrent s’arrête, 30 secondes après sa lecture, ou aussitôt quand le même appareil ou utilisateur lit un autre titre. 0 signifie aucune limite. De 0 à ${r.max}\u202f; ${r.default} par défaut.`,
      trackers: 'Trackers ajoutés à chaque torrent',
      trackersHelp: (r: RangeText) =>
        `Des URL d’annonce, une par ligne, comme udp://tracker.example:1337/announce. Polyfin leur demande les pairs de chaque torrent, en plus des trackers que nomme son addon\u202f: un torrent que l’addon liste sans aucun n’est alors pas laissé au seul DHT. HTTP, HTTPS et UDP\u202f; ${r.max} au plus. Un torrent privé ne demande qu’à ses propres trackers. Vide par défaut\u202f: Polyfin n’est livré avec aucune liste.`,
    },
    dlna: {
      title: 'DLNA',
      description:
        'Les téléviseurs, amplificateurs, consoles et lecteurs du réseau local qui n’ont pas d’application Jellyfin peuvent parcourir et lire les bibliothèques en DLNA. Un appareil ne peut pas se connecter\u202f: chacun montre les bibliothèques de l’utilisateur choisi pour lui, avec les limites de cet utilisateur.',
      share: 'Partager les bibliothèques en DLNA',
      shareHelp:
        'Annonce Polyfin aux appareils du réseau local sur le port UDP 1900, et ne répond qu’à eux. S’applique tout de suite, sans redémarrage. Dans Docker, il faut le réseau de l’hôte ou un réseau qui donne au conteneur sa propre adresse\u202f: voir la documentation DLNA.',
      name: 'Nom sur le réseau',
      nameHelp: 'Le nom sous lequel les appareils listent Polyfin. Vide, le nom du serveur.',
      newDevicesUser: 'Montrer aux nouveaux appareils les bibliothèques de',
      newDevicesUserHelp:
        'L’utilisateur dont un appareil vu pour la première fois montre les bibliothèques. Avec «\u202fPersonne\u202f», un nouvel appareil voit un serveur vide jusqu’à ce que vous lui choisissiez un utilisateur ci-dessous.',
      noOne: 'Personne',
      markPlayed: 'Marquer comme vu ce que lisent les appareils DLNA',
      markPlayedHelp:
        'Les appareils ne donnent pas leur position\u202f: un titre compte comme vu une fois que l’appareil en a lu plus que «\u202fMarqué comme vu après (%)\u202f». Les appareils lisent en avance\u202f: un titre peut donc être marqué trop tôt.',
      devices: 'Appareils',
      devicesEmpty: 'Aucun appareil n’a encore rien demandé.',
      device: 'Appareil',
      address: 'Adresse',
      model: 'Modèle',
      lastSeen: 'Vu pour la dernière fois',
      showsLibrariesOf: 'Montre les bibliothèques de',
      blocked: 'Bloqué',
      profile: 'Profil',
      automaticProfile: (name: string) => `Automatique (${name})`,
      forget: 'Oublier',
      profiles: 'Profils',
      profilesHelp:
        'Les profils suivent le format XML du plugin DLNA de Jellyfin. Un appareil reçoit le premier qui correspond à ce qu’il envoie, les profils ajoutés d’abord, sinon le profil générique.',
      builtin: 'Intégré',
      addProfile: 'Ajouter un profil',
      replaceProfile: 'Remplacer',
      removeProfile: 'Supprimer',
      profileXml: 'XML du profil',
      devicesHelp:
        'Les appareils du réseau local qui ont demandé quelque chose à Polyfin, le dernier vu en premier, chacun reconnu à son adresse. Les changements s’appliquent tout de suite.',
      devicesLabel: 'Appareils DLNA',
      automatic: 'Automatique',
      deviceSaved: (name: string) => `${name} enregistré.`,
      forgetTitle: (name: string) => `Oublier ${name}\u202f?`,
      forgetBody:
        'Polyfin oublie l’utilisateur, le blocage et le profil choisis pour lui. S’il demande à nouveau quelque chose, c’est un nouvel appareil, qui montre les bibliothèques de l’utilisateur choisi pour les nouveaux appareils.',
      forgotten: (name: string) => `${name} oublié.`,
      profilesLabel: 'Profils DLNA',
      added: 'Ajouté',
      viewXml: 'Voir le XML',
      profileXmlHelp:
        'Collez le XML d’un profil fait pour le plugin DLNA de Jellyfin, ou ouvrez son fichier.',
      openFile: 'Ouvrir un fichier',
      add: 'Ajouter',
      adding: 'Ajout…',
      replacing: 'Remplacement…',
      profileAdded: (name: string) => `Profil ${name} ajouté.`,
      profileReplaced: (name: string) => `Profil ${name} remplacé.`,
      removeTitle: (name: string) => `Supprimer le profil ${name}\u202f?`,
      removeBody:
        'Les appareils auxquels il est imposé reçoivent de nouveau un profil choisi d’après ce qu’ils envoient.',
      profileRemoved: (name: string) => `Profil ${name} supprimé.`,
    },
    metrics: 'Exposer les métriques',
    metricsHelp:
      'Sert les métriques de Polyfin à Prometheus à l’adresse /metrics\u202f: lectures, conversions, requêtes aux addons, imports, notifications, requêtes HTTP, analyses de dossiers, base de données, espace disque et processus. Elles ne nomment aucun utilisateur, titre, adresse ni appareil. Prometheus envoie le jeton des métriques avec chaque requête\u202f; sans lui, /metrics répond 401, et tant que cette option est désactivée, 404.',
    metricsToken: 'Jeton des métriques',
    metricsTokenHelp:
      'Créé par Polyfin la première fois que les métriques sont activées. Prometheus l’envoie comme jeton Bearer\u202f: la documentation d’administration donne une configuration de collecte.',
    metricsTokenPending: 'Polyfin crée le jeton des métriques à l’enregistrement.',
    newMetricsToken: 'Créer un nouveau jeton',
    newMetricsTokenTitle: 'Créer un nouveau jeton des métriques\u202f?',
    newMetricsTokenConfirm:
      'Le jeton actuel cesse aussitôt de fonctionner\u202f: Prometheus a besoin du nouveau pour lire les métriques.',
    newMetricsTokenMade: 'Nouveau jeton des métriques créé',
    signingSecret: 'Secret de signature',
    signingSecretHelp:
      'Polyfin signe les adresses qu’il donne aux applis pour lire et pour afficher des images, avec un secret gardé dans sa base de données. Avec POLYFIN_SECRET_KEY, une copie de la base de données seule ne signe rien\u202f; sans elle, le secret est aussi lisible que le reste de la base de données. Créez-en un nouveau si une copie de la base de données ou une sauvegarde a pu tomber en d’autres mains\u202f: Polyfin redémarre, et toute adresse signée auparavant cesse de fonctionner.',
    newSigningSecret: 'Créer un nouveau secret de signature',
    legacyWarningTitle: 'Avertissement de sécurité',
    legacyWarning:
      'Les méthodes héritées peuvent transmettre les identifiants dans les URL, qui se retrouvent alors dans les journaux, l’historique du navigateur et les proxys. N’activez cette option que si une de vos applications ne parvient pas à se connecter autrement.',
    prepareAhead: 'Préparer la lecture à l’avance',
    prepareAheadHelp:
      'Polyfin lit le fichier dès que la page d’un titre s’ouvre, et prépare l’épisode suivant vers la fin de celui en cours, pour que la lecture démarre tout de suite. Il liste aussi à l’avance les versions des titres de «\u202fContinuer de regarder\u202f» et «\u202fÀ suivre\u202f», et des premiers titres des autres rangées d’accueil, pour que leur page les affiche aussitôt. En contrepartie, vos sources reçoivent un peu plus de demandes, y compris pour les titres ouverts mais pas regardés, et quelques dizaines par heure au plus à chaque addon pour les autres rangées.',
    transcoding: 'Conversion (transcodage)',
    transcodingHelp:
      'Convertit l’image et le son pour les applications qui ne savent pas lire un fichier tel quel. Si cette option est désactivée, les fichiers sont lus tels quels ou simplement présentés autrement, sans toucher à l’image ni au son. Un titre qu’une application ne peut pas lire ainsi ne démarrera pas sur cette application, comme un enregistrement converti en HEVC sur une application qui ne lit pas le HEVC.',
    analysisTimeout: 'Temps max pour analyser une version',
    analysisTimeoutHelp: (r: RangeText) =>
      `Avant une première lecture, Polyfin analyse le fichier ou la chaîne pour savoir comment le lire. Si la source ne répond pas dans ce délai, en secondes, Polyfin abandonne cette version et passe à la suivante. Un nombre plus petit passe plus vite à la suivante, mais peut abandonner des sources lentes qui auraient marché. Une chaîne est analysée 8 secondes au plus. De ${r.min} à ${r.max} secondes\u202f; ${r.default} par défaut.`,
    versionAttempts: 'Versions essayées quand une ne marche pas',
    versionAttemptsHelp: (r: RangeText) =>
      `Quand une application lit un titre sans choisir de version, Polyfin essaie les versions dans l’ordre jusqu’à en trouver une qui marche, sans en analyser plus que ce nombre. Les versions déjà analysées sont aussi essayées, car elles ne coûtent rien. Un nombre plus grand trouve plus souvent une version qui marche, mais un titre qui ne se lit pas met plus longtemps à le dire. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    preferDirectPlay: 'Préférer les versions lues sans conversion',
    preferDirectPlayHelp:
      'Quand une application lit un titre sans choisir de version, Polyfin prend la version la moins coûteuse à lire pour l’application\u202f: telle quelle, puis simplement présentée autrement, puis avec seulement son audio converti, puis avec sa vidéo convertie, un fichier sous la limite de débit de l’application avant un fichier au-dessus. Les versions de même coût gardent leur ordre, et une version moins coûteuse n’est prise que si elle lit aussi bien les langues de l’utilisateur. Dès qu’une application a lu quelque chose depuis le démarrage du serveur, ses menus de versions placent aussi les versions dans cet ordre, pour que la lecture commence par la version que montre le menu. Les utilisateurs qui ont «\u202fLire d’abord les fichiers locaux\u202f» gardent leurs fichiers locaux en premier. Les versions pas encore analysées comptent comme demandant une conversion jusqu’à ce qu’une lecture, ou «\u202fPréparer la lecture à l’avance\u202f», les analyse.',
    sendAppsToSource: 'Envoyer les applications vers la source',
    sendAppsToSourceHelp:
      'Quand une application lit une version telle quelle et peut joindre sa source, Polyfin peut envoyer l’application à l’adresse de la source au lieu de faire passer le flux par le serveur. Propriétaires seulement\u202f: les administrateurs sont envoyés vers les addons du serveur, et les utilisateurs vers leurs propres addons\u202f; les sources IPTV passent toujours par le serveur, comme les addons du serveur pour les utilisateurs qui ne sont pas administrateurs. Tout le monde\u202f: chaque utilisateur est envoyé vers chaque source, IPTV comprise, ce qui économise la bande passante du serveur, mais les utilisateurs qui lisent depuis une source voient alors son adresse, avec la clé, le nom de compte ou le mot de passe qu’elle contient. Personne\u202f: chaque lecture passe par le serveur, celles des administrateurs comprises, si bien qu’un compte de fournisseur utilisable depuis une seule adresse ne voit que celle du serveur. Chaque lecture qui passe par le serveur utilise sa bande passante, en entrée comme en sortie. Propriétaires seulement par défaut.',
    sendToSourceChoices: {
      owners: 'Propriétaires seulement',
      everyone: 'Tout le monde',
      none: 'Personne',
    },
    versionNames: 'Nom des versions',
    versionNamesHelp:
      'Les noms courts sont écrits par Polyfin d’après ce qu’il sait de chaque version, les mêmes dans toutes les applis, comme «\u202f4K · DV · HEVC · Atmos 7.1 · IMAX · FR EN · 58 Go · Addon\u202f»\u202f: résolution, HDR, codec vidéo, audio, édition, langues audio, taille, «\u202fEn cache\u202f» quand l’addon dit que son fournisseur a le fichier prêt, et addon. Deux versions n’ont jamais le même nom.',
    versionNameChoices: { addon: 'Tels que l’addon les écrit', short: 'Courts' },
    nameHowVersionsPlay: 'Dire dans le nom des versions comment elles se lisent',
    nameHowVersionsPlayHelp:
      'Le nom des versions finit par la façon dont l’appli lit chacune\u202f: «\u202f(lecture directe)\u202f», «\u202f(flux direct)\u202f» quand elle est copiée sans conversion, «\u202f(converti\u202f: raison)\u202f» avec la demande de l’appli, HDR, la limite de qualité, les sous-titres, la vidéo ou l’audio pour raison, ou «\u202f(illisible ici)\u202f». Polyfin le décide pour le profil d’appareil envoyé par l’appli à sa dernière lecture sur cet appareil, ou avant cela dans les capacités de sa session, et le garde après un redémarrage, jusqu’à ce que l’appareil se déconnecte\u202f: les noms ne disent rien tant que l’appli n’a pas lu une fois sur cet appareil, sauf si ses capacités portaient un profil. Les versions analysées ou décrites le disent exactement\u202f: celle qu’une lecture lit en premier à l’ouverture d’un titre, avec «\u202fPréparer la lecture à l’avance\u202f» activé, les suivantes seulement si elle échoue, et jusqu’à trois à une lecture. Les autres reçoivent une estimation tirée de leurs libellés, comme «\u202f(conversion probable\u202f: audio)\u202f», quand ils nomment les codecs vidéo et audio\u202f; elle peut se tromper. Pour une fin exacte avant toute lecture, activez «\u202fDécrire les versions grâce à RemuxDB\u202f», qui envoie les identifiants IMDb des titres à un tiers. Les noms sont dans la langue des noms générés. Rien n’est lu pour cela.',
    hiddenVersionsGroup: 'Versions masquées',
    versionOrder: {
      label: 'Trier les versions par',
      help: 'Chaque critère regroupe les versions d’un film ou d’un épisode, et le suivant les trie dans chaque groupe\u202f; les versions à égalité gardent l’ordre des addons. La première version est celle que lance «\u202fLire\u202f», et les versions essayées quand elle ne marche pas viennent ensuite. Polyfin se fie à ce qu’il sait d’une version sans lire le fichier\u202f: son analyse une fois lue, sinon la description de RemuxDB, sinon les mots de ses libellés. Une version dont un critère ne sait rien passe après les autres. La langue audio préférée est celle de chaque utilisateur, réglée dans son appli, sinon la Langue audio par défaut\u202f: les versions connues dans cette langue d’abord, puis celles marquées MULTI ou DUAL, puis celles de langue inconnue. Dans Mon compte, un utilisateur peut aussi préférer une région audio, comme le français du Québec\u202f: parmi les versions dans sa langue, celles de cette région d’abord, puis celles de région inconnue. «\u202fEn cache chez le fournisseur d’abord\u202f» et «\u202fLe plus de seeders d’abord\u202f» se fient à ce que l’addon dit de chaque version\u202f: si son fournisseur a le fichier prêt, et les seeders qu’il donne ou écrit dans les libellés. Sans critère, les versions qu’un addon dit absentes du cache passent après les autres. Tant que la page d’un titre est ouverte, les versions qu’elle affiche gardent leur place.',
      none: 'Aucun\u202f: les versions gardent l’ordre des addons, celles qu’un addon dit absentes du cache en dernier.',
      add: 'Ajouter un critère',
      remove: (name: string) => `Retirer «\u202f${name}\u202f»`,
      criterion: (position: number) => `Critère ${position}`,
      sourceTiesOnly: (position: number) =>
        `«\u202fSource, dans l’ordre ci-dessous\u202f» est le critère ${position}\u202f: il ne range que les versions à égalité selon les critères au-dessus, si bien que les versions d’un dossier placé en tête de l’ordre des sources peuvent passer après d’autres. Remontez-le au critère 1 pour mettre en premier les versions d’une source.`,
      criteria: {
        language: 'Langue audio préférée',
        'resolution-high': 'Résolution, la plus haute d’abord',
        'resolution-low': 'Résolution, la plus basse d’abord',
        'size-large': 'Taille du fichier, le plus gros d’abord',
        'size-small': 'Taille du fichier, le plus petit d’abord',
        codec: 'Codec vidéo, dans l’ordre ci-dessous',
        'hdr-first': 'HDR et Dolby Vision d’abord',
        'hdr-last': 'HDR et Dolby Vision en dernier',
        source: 'Source, dans l’ordre ci-dessous',
        'size-per-minute': 'Taille par minute de durée, selon le réglage ci-dessous',
        tier: 'Source\u202f: copie de disque, Blu-ray, web, DVD, puis TV',
        audio: 'Audio\u202f: sans perte et Atmos d’abord, puis le plus de canaux',
        edition: 'Édition, dans l’ordre ci-dessous',
        labels: 'Score des règles de libellés, le plus haut d’abord',
        cached: 'En cache chez le fournisseur d’abord',
        seeders: 'Le plus de seeders d’abord',
      },
    },
    versionCodecOrder: {
      label: 'Ordre des codecs vidéo',
      help: 'L’ordre dans lequel le critère «\u202fCodec vidéo\u202f» range les versions.',
    },
    versionSourceOrder: {
      label: 'Ordre des sources',
      help: 'L’ordre dans lequel le critère «\u202fSource\u202f» range les versions\u202f: les addons et dossiers du serveur qui donnent des versions de films et d’épisodes. Une source ajoutée plus tard passe en dernier tant que vous ne la déplacez pas, et les addons propres aux utilisateurs viennent après les sources du serveur. Cela ne change que l’ordre des versions\u202f: les descriptions, les sous-titres et les résultats de recherche suivent l’ordre de Contenu › Sources.',
      none: 'Aucune source du serveur ne donne encore de versions de films ou d’épisodes.',
      dragHandle: (name: string) => `Déplacer ${name}`,
    },
    versionEditionOrder: {
      label: 'Ordre des éditions',
      help: 'L’ordre dans lequel le critère Édition range les versions, selon l’édition que nomment leurs libellés. Une version dont les libellés n’en nomment aucune compte comme la version cinéma.',
    },
    versionEditions: {
      theatrical: 'Version cinéma',
      extended: 'Version longue',
      directors: 'Version du réalisateur',
      imax: 'IMAX',
    },
    versionMbPerMinute: 'Taille par minute visée (Mo)',
    versionMbPerMinuteHelp: (r: RangeText) =>
      `Le critère Taille par minute met en premier les versions les plus proches de ce nombre de mégaoctets par minute de durée, par exemple 50 pour un bon encodage 1080p\u202f; 0 met la plus grande en premier. La durée est celle de la version une fois analysée, sinon celle du titre. Jusqu’à ${r.max}\u202f; ${r.default} par défaut.`,
    versionCodecs: {
      av1: 'AV1',
      hevc: 'HEVC (H.265)',
      vp9: 'VP9',
      h264: 'H.264 (AVC)',
      vc1: 'VC-1',
      mpeg4: 'MPEG-4 partie 2 (Xvid, DivX)',
      mpeg2video: 'MPEG-2',
    },
    hideVersionsLarger: 'Masquer les versions de plus de (Go)',
    hideVersionsLargerHelp: (r: RangeText) =>
      `Les versions dont on sait qu’elles sont plus grosses ne sont listées nulle part\u202f: ni sur la page des titres, ni à la lecture, ni dans les téléchargements. Si cette règle et les suivantes masquaient toutes les versions d’un titre, aucune n’est masquée. 0 n’en masque aucune selon la taille. Jusqu’à ${r.max} Go\u202f; ${r.default} par défaut.`,
    hiddenVersionCodecs: 'Masquer ces codecs vidéo',
    hiddenVersionCodecsHelp:
      'Les versions dont on sait qu’elles sont dans ces codecs ne sont listées nulle part.',
    hiddenVersionWords: 'Masquer les versions dont les libellés contiennent',
    hiddenVersionWordsHelp: (r: RangeText) =>
      `Un mot ou une expression par ligne, cherché sans tenir compte des majuscules dans le nom, la description et le nom de fichier d’une version\u202f: pour les addons qui disent dans leurs libellés qu’un fichier n’est pas encore prêt à être lu. Jusqu’à ${r.max} lignes\u202f; aucun par défaut.`,
    hiddenReleases: 'Masquer les sorties de mauvaise qualité',
    hiddenReleasesHelp:
      'Les versions que leur nom ou leur nom de fichier désigne comme l’un de ces genres ne sont listées nulle part. Une étiquette compte comme un mot entier, après les mots du titre lui-même, sans tenir compte des majuscules\u202f: un film nommé «\u202fCam\u202f» n’est pas une copie caméra, ni un fichier .ts un telesync. Aucun par défaut.',
    releaseKinds: {
      cam: 'Copies caméra (CAM, HDCAM)',
      telesync: 'Telesyncs (TS, HDTS, TELESYNC)',
      telecine: 'Télécinés (TC, TELECINE)',
      screener: 'Screeners (SCR, DVDSCR)',
      early: 'Copies anticipées (R5, WORKPRINT)',
    },
    versionLabelRules: {
      label: 'Règles de libellés',
      help: (max: string) =>
        `Chaque règle lit le nom, la description et le nom de fichier d’une version, sans tenir compte de la casse\u202f: un mot trouvé n’importe où, ou une expression régulière. Une règle masque les versions qu’elle reconnaît, après les règles de masquage ci-dessus et jamais toutes les versions d’un titre, ou ajoute son score, de −100 à 100, au leur. Le critère Score des règles de libellés met le plus haut en premier\u202f; sans lui, le score range les versions après les autres critères. Jusqu’à ${max} règles\u202f; aucune par défaut.`,
      none: 'Aucune règle\u202f: les libellés ne comptent pas.',
      add: 'Ajouter une règle',
      remove: (position: number) => `Supprimer la règle ${position}`,
      text: (position: number) => `Mot ou expression de la règle ${position}`,
      action: (position: number) => `Effet de la règle ${position}`,
      points: (position: number) => `Score de la règle ${position}`,
      regex: 'Expression régulière',
      score: 'Ajouter un score',
      hide: 'Masquer',
      wordPlaceholder: 'Mot',
      regexPlaceholder: 'Expression régulière',
    },
    syncAddonSubtitles: 'Recaler les sous-titres des addons',
    syncAddonSubtitlesHelp:
      'Cale les sous-titres des addons sur la version lue, quand ils arrivent trop tôt, trop tard, ou défilent plus vite ou plus lentement qu’elle. À la première lecture d’une version, Polyfin repère en arrière-plan quand on y parle\u202f: grâce à un sous-titre texte du fichier, sinon dans trois passages de son audio, en lisant au plus 300 Mo du fichier d’un addon. Les versions torrent sont laissées de côté, car il faudrait les télécharger depuis leur essaim. Ensuite, un sous-titre qui colle nettement mieux décalé ou accéléré arrive recalé, son nom finissant par «\u202f(recalé)\u202f».',
    remuxDb: 'Décrire les versions grâce à RemuxDB',
    remuxDbHelp:
      'Affiche les pistes audio, de sous-titres et vidéo d’une version avant sa première lecture, telles que RemuxDB les a trouvées dans le même fichier. Quand les détails d’un titre s’ouvrent, Polyfin interroge RemuxDB, une base communautaire, avec l’identifiant IMDb du titre, et retrouve les versions par le nom de leur fichier. La lecture analyse toujours chaque version.',
    remuxDbUrl: 'Adresse de RemuxDB',
    remuxDbUrlHelp: 'Le serveur RemuxDB que Polyfin interroge.',
    playbackHistoryGroup: 'Historique de lecture',
    playbackHistory: 'Garder un historique de lecture',
    playbackHistoryHelp:
      'Garde chaque vidéo lue, avec qui l’a lue, sur quelle appli et comment, pour Système › Statistiques et les statistiques de chacun dans Mon compte. Désactivé, plus rien n’est gardé\u202f; ce qui l’est reste jusqu’à être trop ancien.',
    playbackHistoryDays: 'Jours de conservation de l’historique de lecture',
    playbackHistoryDaysHelp: (r: RangeText) =>
      `Les lectures plus anciennes sont supprimées. La vérification a lieu chaque jour. De ${r.min} à ${r.max}, ${r.default} par défaut.`,
    defaultLanguagesGroup: 'Langues par défaut',
    defaultAudioLanguage: 'Langue audio par défaut',
    defaultAudioLanguageHelp:
      'Pour les utilisateurs qui n’ont choisi aucune langue audio dans leur appli, Polyfin lit la piste audio dans cette langue quand une version en a une, et place d’abord les versions connues dans cette langue quand les versions sont triées par langue. Le choix d’un utilisateur l’emporte toujours, et son appli continue de l’afficher tel qu’il l’a laissé. Cette langue passe avant la piste que le fichier marque par défaut, même pour les utilisateurs dont l’appli lit la piste par défaut quelle que soit sa langue, un réglage activé tant qu’ils ne le désactivent pas\u202f; un fichier sans elle lit sa piste marquée. Aucune par défaut.',
    defaultSubtitleLanguage: 'Langue des sous-titres par défaut',
    defaultSubtitleLanguageHelp:
      'Pour les utilisateurs qui n’ont choisi aucune langue de sous-titres dans leur appli, Polyfin affiche des sous-titres dans cette langue selon le mode de sous-titres de chacun. Le choix d’un utilisateur l’emporte toujours, et son appli continue de l’afficher tel qu’il l’a laissé. Aucune par défaut.',
    noDefaultLanguage: 'Aucune',
    publicAddress: 'Adresse publique',
    publicAddressHelp:
      'L’adresse à laquelle on ouvre Polyfin, comme https://media.example.org. Les liens des notifications commencent par elle\u202f; vide, les messages n’ont pas de lien. Quand elle commence par https://, «\u202fRediriger HTTP vers HTTPS\u202f», dans Paramètres › Sécurité, mène à son port, 443 quand elle n’en indique pas.',
    email: 'E-mail',
    emailHelp:
      'Les cibles e-mail passent par ce serveur SMTP. On peut les ajouter une fois un serveur et une adresse d’expéditeur enregistrés.',
    smtpHost: 'Serveur SMTP',
    smtpHostHelp:
      'Son nom d’hôte, comme smtp.example.org. Vide, les cibles e-mail ne peuvent pas être ajoutées.',
    smtpPort: 'Port SMTP',
    smtpPortHelp: 'En général 587 avec STARTTLS, et 465 avec TLS dès la connexion.',
    smtpSecurity: 'Chiffrement SMTP',
    smtpSecurityHelp:
      'Comment la connexion est chiffrée. Avec STARTTLS, rien n’est envoyé si le serveur ne le propose pas. Sans chiffrement, le mot de passe n’est envoyé qu’à cette machine.',
    smtpSecurities: { starttls: 'STARTTLS', tls: 'TLS dès la connexion', none: 'Aucun' },
    smtpUser: 'Utilisateur SMTP',
    smtpUserHelp: 'Vide pour envoyer sans se connecter.',
    smtpPassword: 'Mot de passe SMTP',
    smtpPasswordHelp:
      'Il n’est plus jamais affiché. Il est chiffré si le serveur a une POLYFIN_SECRET_KEY, et enregistré tel quel sinon.',
    smtpFrom: 'Adresse de l’expéditeur',
    smtpFromHelp: 'L’adresse d’où viennent les messages, comme polyfin@example.org.',
    smtpFromName: 'Nom de l’expéditeur',
    smtpFromNameHelp: 'Affiché avec l’adresse. Vide, c’est le nom du serveur.',
    weeklySummary: 'Résumé de la semaine',
    weeklySummaryHelp:
      'Les cibles qui ont choisi «\u202fRésumé de la semaine\u202f» dans leurs Événements le reçoivent une fois par semaine\u202f: les cibles du serveur et des administrateurs la semaine du serveur, les autres leur propre semaine. Rien n’est envoyé pour une semaine sans rien à dire. Système › Planning l’envoie tout de suite.',
    weeklySummaryDay: 'Envoyer le résumé de la semaine le',
    weeklySummaryDayHelp: (day: string) => `${day} par défaut.`,
    weeklySummaryHour: 'Envoyer le résumé de la semaine à',
    weeklySummaryHourHelp: (hour: string) =>
      `Dans le fuseau horaire du serveur. Les bilans du mois et de l’année sont aussi envoyés à cette heure, le 1er. ${hour} par défaut.`,
    maxConversions: 'Conversions vidéo en même temps',
    maxConversionsHelp: (r: RangeText) =>
      `Convertir l’image est le travail le plus lourd du serveur. Quand ce nombre de lectures avec image convertie est atteint (sous-titres incrustés dans l’image compris), une nouvelle lecture prend une version qui n’a pas besoin de conversion, ou ne démarre pas. Les lectures en cours ne sont jamais coupées. La TV en direct garde aussi ses propres limites\u202f: 4 chaînes par utilisateur et 16 pour le serveur. 0 signifie aucune limite. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    maxConversionHeight: 'Qualité max des vidéos converties',
    maxConversionHeightHelp:
      'Les vidéos converties sont réduites à cette hauteur au plus, sans être déformées, pour passer mieux sur une connexion lente. Les fichiers lus tels quels ou simplement présentés autrement gardent leur qualité. La carte graphique convertit jusqu’en 4K\u202f; le processeur s’arrête à 1080p, et quand il convertit du HDR en SDR, à «\u202fQualité max du HDR converti par le processeur\u202f», sous Conversion (transcodage) › HDR.',
    conversionHeightOriginal: 'Originale',
    conversionHeight: (height: number) => `${height}p`,
    convertedDownloads: 'Téléchargements convertis',
    convertedDownloadsHelp:
      'Les applis qui le demandent, comme Streamyfin, enregistrent un titre dans la qualité choisie par l’utilisateur\u202f: Polyfin envoie une copie plus légère, faite pendant que l’appli la télécharge et jamais gardée sur le serveur. Sinon, elles enregistrent le fichier tel quel. Chaque téléchargement compte dans «\u202fConversions vidéo en même temps\u202f» quand il convertit, et comme une des «\u202fLectures en même temps\u202f» de l’utilisateur. L’utilisateur doit pouvoir télécharger, et avoir «\u202fPeut convertir la vidéo (transcodage)\u202f» ou «\u202fPeut convertir le son (transcodage)\u202f» quand l’image ou le son sont convertis. Un téléchargement interrompu recommence du début. Désactivé par défaut.',
    conversion: {
      description:
        'Quand une application ne sait pas lire un fichier tel quel, Polyfin le convertit avec FFmpeg. Ces réglages disent comment, pour les films, les séries et la TV en direct. Les valeurs par défaut conviennent à la plupart des serveurs.',
      groups: {
        general: 'Général',
        subtitles: 'Sous-titres en images',
        gpu: 'Carte graphique',
        video: 'Image',
        hdr: 'HDR',
        interlaced: 'Vidéo entrelacée',
        audio: 'Son',
        performance: 'Performances',
      },
      subtitleOcr: 'Lire en texte les sous-titres en images',
      subtitleOcrHelp:
        'Les sous-titres PGS et de DVD (VobSub) sont des images, et beaucoup d’applications ne prennent que du texte\u202f: pour elles, Polyfin incruste la piste dans l’image, ce qui demande une conversion. Activé, Tesseract lit une fois chaque piste en images, en arrière-plan, pour en faire une copie en texte, listée comme une piste de plus marquée «\u202f(OCR)\u202f», qui se lit sans conversion. Tant que la copie n’est pas prête, la piste est incrustée comme avant. La piste en images reste\u202f: l’italique, les couleurs et les positions sont perdus, et des polices travaillées peuvent être mal lues. «\u202fÀ la lecture\u202f» lit les pistes d’une version la première fois qu’une application qui ne sait pas les afficher la lit\u202f; «\u202fAussi après les analyses des bibliothèques\u202f» lit aussi les pistes des nouveaux fichiers locaux. Désactivé par défaut.',
      subtitleOcrChoices: {
        off: 'Désactivé',
        played: 'À la lecture',
        scans: 'Aussi après les analyses des bibliothèques',
      },
      subtitleOcrTracks: 'Pistes de sous-titres en images lues en même temps',
      subtitleOcrTracksHelp: (r: RangeText) =>
        `Chaque piste est lue par un processus Tesseract, sur un cœur du processeur. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
      subtitleOcrDownload: 'Télécharger automatiquement les données des langues manquantes',
      subtitleOcrDownloadHelp:
        'La première fois qu’une piste est dans une langue sans données Tesseract, Polyfin télécharge le fichier de la langue depuis les données officielles de Tesseract dans le dossier que nomme POLYFIN_TESSDATA_DIR, le vérifie, puis lit la piste. Un téléchargement qui échoue est retenté une heure plus tard au plus tôt, et Système › Santé dit pourquoi. Désactivé, Santé propose un bouton Télécharger pour chaque langue manquante.',
      hardwareAcceleration: 'Carte graphique pour convertir',
      hardwareAccelerationHelp:
        'Une carte graphique (GPU) convertit la vidéo bien plus vite que le processeur. Chaque système propose les siennes\u202f: NVIDIA et VAAPI sous Linux, VideoToolbox sous macOS, NVIDIA, Intel et AMD sous Windows. Sans carte qui fonctionne, le processeur convertit. Un changement s’applique dès l’enregistrement, sans redémarrer.',
      vaapiDevice: 'Carte graphique pour VAAPI',
      vaapiDeviceHelp:
        'Le nœud de rendu sur lequel VAAPI convertit la vidéo, quand plusieurs cartes graphiques le pourraient. Chacune à son tour par défaut, la première qui fonctionne.',
      vaapiDeviceEach: 'Chacune à son tour',
      vaapiDeviceMissing: (path: string) => `${path} (introuvable)`,
      hardware: {
        auto: 'Automatique\u202f: la première qui fonctionne, dans l’ordre ci-dessous',
        nvenc: 'NVIDIA (NVENC)',
        vaapi: 'AMD ou Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
        none: 'Aucune\u202f: le processeur seul',
      },
      detected: 'Trouvé sur ce serveur',
      noGpu: 'Aucune carte graphique n’est utilisée\u202f: le processeur convertit la vidéo.',
      gpu: 'Carte graphique',
      gpuNames: {
        cuda: 'NVIDIA',
        vaapi: 'AMD ou Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
      } as Record<string, string>,
      encoders: 'Encodeurs de la carte',
      gpuToneMapping: 'HDR vers SDR sur la carte',
      processorToneMappingHint:
        'Le HDR est alors converti par le processeur, jusqu’à «\u202fQualité max du HDR converti par le processeur\u202f».',
      qualityFactor: 'Accepte un niveau de qualité',
      processor: 'Encodeurs du processeur',
      processorToneMapping: 'HDR vers SDR sur le processeur',
      hdrPath: {
        term: 'Titres HDR',
        gpu: 'Convertis en SDR sur la carte',
        gpuUpTo: (height: number) => `Convertis en SDR sur la carte, jusqu’en ${height}p`,
        processor: 'Convertis en SDR sur le processeur, encodés sur la carte',
        notTimed: 'La vitesse de la carte n’est pas encore mesurée, ou n’a pas pu l’être.',
        keepsUp: (gpu: string) => `La carte convertit le HDR à ${gpu} la vitesse de lecture.`,
        processorFaster: (gpu: string, processor: string) =>
          `La carte convertit le HDR à ${gpu} la vitesse de lecture, trop lentement\u202f; le processeur suit, à ${processor}.`,
        lowerHeight: (gpu: string, low: string, processor: string | null) =>
          `La carte convertit le HDR en 1080p à ${gpu} la vitesse de lecture, trop lentement, et en 720p à ${low}${processor ? `\u202f; le processeur à ${processor}, trop lentement lui aussi` : ''}.`,
        noneKeepsUp: (gpu: string, low: string, processor: string | null) =>
          `Aucun ne suit la lecture\u202f: la carte convertit le HDR en 1080p à ${gpu} la vitesse de lecture et en 720p à ${low}${processor ? `, le processeur à ${processor}` : ''}. Les titres HDR peuvent s’interrompre pendant leur conversion.`,
        turnedOff: 'Le HDR vers SDR sur la carte est désactivé dans les paramètres.',
      },
      ffmpeg: 'FFmpeg',
      ffmpegShipped: 'Celui que Polyfin fournit',
      ffmpegOlderDrivers: 'Pour les pilotes NVIDIA antérieurs à 610',
      ffmpegOlderDownloading:
        'Téléchargement du FFmpeg pour les pilotes NVIDIA antérieurs à 610, dont NVENC a besoin ici\u202f: le processeur convertit la vidéo en attendant.',
      ffmpegOlderFailed: (error: string) =>
        `Le FFmpeg pour les pilotes NVIDIA antérieurs à 610, dont NVENC a besoin ici, n’a pas pu être téléchargé\u202f: ${error}`,
      ffmpegOlderUnusable: (error: string) =>
        `NVENC n’encode pas non plus avec le FFmpeg pour les pilotes NVIDIA antérieurs à 610\u202f: ${error}`,
      yes: 'Oui',
      no: 'Non',
      none: 'Aucun',
      hardwareDecoding: 'Lire ces formats avec la carte graphique',
      hardwareDecodingHelp:
        'La carte lit (décode) elle-même ces formats, ce qui laisse le processeur libre. Décochez-en un si ses vidéos se convertissent mal ou pas du tout\u202f: le processeur le lira alors. Les autres formats sont tentés sur la carte. HEVC 10 bits a besoin de HEVC.',
      hardwareDecodingNoGpu:
        'Aucune carte graphique n’est utilisée\u202f: le processeur lit tous les formats.',
      codecs: {
        h264: 'H.264',
        hevc: 'HEVC',
        hevc_10bit: 'HEVC 10 bits',
        vp9: 'VP9',
        av1: 'AV1',
        mpeg2video: 'MPEG-2',
        vc1: 'VC-1',
      },
      encoderPreset: 'Vitesse d’encodage',
      encoderPresetHelp:
        'Plus lent donne une meilleure image pour la même taille, mais demande plus de puissance. Si les vidéos converties saccadent, choisissez plus rapide. Automatique garde le choix de Polyfin\u202f: très rapide sur le processeur, moyen sur les cartes NVIDIA, celui de la carte sur les autres.',
      presets: {
        auto: 'Automatique',
        veryslow: 'Très lent (meilleure image)',
        slower: 'Plus lent',
        slow: 'Lent',
        medium: 'Moyen',
        fast: 'Rapide',
        faster: 'Plus rapide',
        veryfast: 'Très rapide',
        superfast: 'Super rapide',
        ultrafast: 'Ultra rapide (travail le plus léger)',
      },
      h264Quality: 'Qualité H.264',
      hevcQuality: 'Qualité HEVC',
      qualityHelp: (r: RangeText) =>
        `Un nombre plus petit donne une meilleure image, mais plus de données\u202f; le débit reste le maximum. 0 vise seulement le débit. Jellyfin utilise 23 pour H.264 et 28 pour HEVC. 0, ou de ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
      qualityIgnored:
        'Cette carte graphique n’accepte pas de niveau de qualité\u202f: elle continue de viser le débit.',
      allowHevcEncoding: 'Autoriser la conversion en HEVC',
      allowHevcEncodingHelp:
        'HEVC demande moins de données que H.264 pour la même image, mais plus de puissance pour le créer. Si cette option est activée, les applications qui citent HEVC en premier le reçoivent. Sinon, seules les applications qui ne lisent pas H.264 reçoivent du HEVC.',
      noHevcEncoder: 'FFmpeg ne sait pas créer de HEVC sur ce serveur.',
      adaptiveQuality: 'Plusieurs qualités lors de la conversion',
      adaptiveQualityHelp:
        'Les vidéos converties proposent aussi jusqu’à deux qualités inférieures, comme 720p et 480p sous 1080p. Les applications qui savent changer de qualité y passent quand leur connexion ralentit, au lieu de s’arrêter pour charger. Une qualité que l’application quitte reste convertie 10 secondes, pour qu’y revenir ne reparte pas de zéro, et toutes comptent pour une seule conversion. Les vidéos copiées, la TV en direct et la musique gardent une seule qualité. Le «\u202fréseau local\u202f» est celui des codes PIN de réinitialisation du mot de passe, à travers les proxys connus. Désactivé par défaut.',
      adaptiveQualities: {
        off: 'Désactivé',
        remote: 'En dehors du réseau local',
        always: 'Toujours',
      },
      toneMapping: 'Convertir le HDR en SDR (tone mapping)',
      toneMappingHelp:
        'Garde les bonnes couleurs et la bonne luminosité des vidéos HDR sur les écrans qui n’affichent que le SDR. Si cette option est désactivée, les vidéos HDR converties paraissent ternes, et les vidéos Dolby Vision sans couche HDR10 ne sont pas converties.',
      toneMappingUnavailable:
        'Ni la carte graphique ni FFmpeg ne savent le faire sur ce serveur\u202f: les vidéos HDR ne sont converties que si cette option est désactivée.',
      toneMappingAlgorithm: 'Méthode de conversion HDR',
      toneMappingAlgorithmHelp:
        'La façon de ramener les parties claires au SDR. Automatique utilise BT.2390 sur les cartes NVIDIA et Hable sur le processeur. Les cartes Intel et VideoToolbox ont leur propre méthode et ignorent ce choix.',
      algorithms: {
        auto: 'Automatique',
        bt2390: 'BT.2390 (cartes NVIDIA seulement)',
        hable: 'Hable',
        reinhard: 'Reinhard',
        mobius: 'Möbius',
        clip: 'Écrêtage',
        linear: 'Linéaire',
      },
      gpuToneMappingSetting: 'Convertir le HDR sur la carte graphique',
      gpuToneMappingSettingHelp:
        'Les cartes NVIDIA, les cartes Intel (par VAAPI sous Linux, QSV sous Windows) et VideoToolbox sous macOS convertissent elles-mêmes le HDR en SDR, jusqu’en 4K. Désactivez cette option si leurs couleurs semblent fausses\u202f: le processeur s’en charge alors, en qualité moindre. Les cartes Intel ne prennent que les vidéos HDR10 qui portent les informations de leur écran de mastering, et VideoToolbox le HDR10 et le HLG\u202f; le processeur convertit les autres, et le Dolby Vision sans couche HDR10 n’est converti que sur les cartes NVIDIA. Les cartes AMD ne le font jamais\u202f: leur pilote Linux a échoué ou s’est bloqué à chaque façon essayée par Polyfin, et le filtre AMF de FFmpeg sous Windows ne convertit pas le HDR.',
      gpuToneMappingUnavailable:
        'La carte graphique de ce serveur ne sait pas le faire\u202f: le processeur convertit le HDR en SDR.',
      processorToneMappingHeight: 'Qualité max du HDR converti par le processeur',
      processorToneMappingHeightHelp:
        'Convertir le HDR en SDR est un gros travail pour le processeur\u202f: environ quatre fois l’encodage lui-même en 1080p. Automatique mesure ce serveur au démarrage, puis à nouveau quand il est au calme, et garde la meilleure mesure des 7 derniers jours\u202f: 1080p s’il convertit au moins une fois et demie plus vite que la lecture, sinon 720p, utilisé aussi tant que la première mesure n’est pas finie. Au-delà de 1080p, le choix ne compte que si une carte graphique encode la vidéo\u202f: seul, le processeur s’arrête à 1080p.',
      toneMappingHeightAuto: 'Automatique (mesuré)',
      height4k: '4K',
      measuredHeight: (height: number) => `Mesuré\u202f: ${height}p`,
      upToHeight: (height: number) => `jusqu’en ${height}p`,
      toneMappingPeak: 'Luminosité max en nits',
      toneMappingDesat: 'Désaturation des zones claires',
      toneMappingPeakHelp: (peak: RangeText, desat: RangeText) =>
        `Seulement quand le processeur convertit le HDR en SDR\u202f: une carte graphique qui le fait les ignore. La luminosité max remplace le niveau le plus clair annoncé par la vidéo, que 0 garde\u202f: 0, ou de ${peak.min} à ${peak.max}\u202f; ${peak.default} par défaut. La désaturation atténue la couleur des parties très claires, 0 pas du tout\u202f: de ${desat.min} à ${desat.max}\u202f; ${desat.default} par défaut.`,
      processorCannotToneMap:
        'FFmpeg ne sait pas convertir le HDR sur le processeur de ce serveur.',
      deinterlaceMethod: 'Méthode de désentrelacement',
      deinterlaceMethodHelp:
        'Les émissions de télé et les DVD sont souvent entrelacés, ce qui fait apparaître des lignes en peigne une fois converti. Yadif est rapide\u202f; Bwdif est un peu plus net.',
      noBwdif: 'FFmpeg n’a pas Bwdif sur ce serveur.',
      deinterlacers: { yadif: 'Yadif', bwdif: 'Bwdif' },
      deinterlaceDoubleRate: 'Doubler le nombre d’images par seconde',
      deinterlaceDoubleRateHelp:
        'Crée une image à partir de chaque demi-image, pour des mouvements plus fluides dans le sport et les émissions de télé. Seulement pour les vidéos jusqu’à 30 images par seconde.',
      downmixAlgorithm: 'Mixage en stéréo',
      downmixAlgorithmHelp:
        'La façon de ramener le son multicanal sur deux enceintes. Dave750 et le mode nuit gardent les voix claires\u202f; RFC 7845 et AC-4 suivent des normes.',
      downmixes: {
        None: 'Le mixage de FFmpeg',
        Dave750: 'Dave750',
        NightmodeDialogue: 'Mode nuit (voix plus claires)',
        Rfc7845: 'RFC 7845',
        Ac4: 'AC-4',
      },
      downmixBoost: 'Volume du mixage stéréo',
      downmixBoostHelp: (r: RangeText) =>
        `Un mixage en stéréo sonne souvent moins fort\u202f: le volume est multiplié par ce nombre, et 1 ne change rien. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut, comme dans Jellyfin. Au-dessus de 1, un limiteur évite que les scènes fortes saturent.`,
      normalizeConvertedAudio: 'Égaliser le volume des vidéos converties',
      normalizeConvertedAudioHelp:
        'Ramène le son des films, épisodes et chaînes que le serveur convertit à un même volume, -16 LUFS\u202f: les titres discrets sont joués plus fort et les titres forts moins fort, avec un limiteur après. Activé, le volume du mixage stéréo ne change plus le niveau. La lecture directe, le son envoyé tel quel et la musique ne changent jamais. Désactivé par défaut.',
      dynamicRangeCompression: 'Dynamique du son Dolby converti',
      dynamicRangeCompressionHelp:
        'La façon dont les pistes AC-3 et E-AC-3 (Dolby Digital et Dolby Digital Plus) que le serveur convertit appliquent la compression qu’elles contiennent, qui remonte les passages calmes et baisse les passages forts. «\u202fTelle qu’encodée\u202f» est la façon dont FFmpeg et Jellyfin les décodent. La lecture directe et le son envoyé tel quel restent à l’application.',
      dynamicRangeCompressions: {
        encoded: 'Telle qu’encodée',
        none: 'Aucune (dynamique complète)',
        night: 'Nuit (passages calmes plus forts)',
      },
      maxAudioChannels: 'Nombre max de canaux audio',
      maxAudioChannelsHelp:
        'Le son converti garde au plus ce nombre de canaux, même si l’application en accepte plus.',
      audioChannels: (channels: number) =>
        channels === 0
          ? 'Autant que l’application en accepte'
          : channels === 1
            ? 'Mono'
            : channels === 2
              ? 'Stéréo'
              : '5.1',
      audioBitratePerChannel: 'Débit audio par canal en kb/s',
      audioBitratePerChannelHelp: (r: RangeText) =>
        `0, automatique, donne les débits de Jellyfin\u202f: 128 kb/s en mono, 384 kb/s en stéréo et 640 kb/s en 5.1, moins sous une limite de débit basse. 0, ou de ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
      encodingThreads: 'Threads du processeur par conversion',
      encodingThreadsHelp: (r: RangeText) =>
        `Limite la part du processeur qu’une conversion utilise, pour laisser de la place au reste. De ${r.min} à ${r.max}\u202f; 0 laisse FFmpeg choisir.`,
      aheadSeconds: 'Secondes préparées à l’avance',
      aheadSecondsHelp: (r: RangeText) =>
        `Polyfin prépare une vidéo au plus ce nombre de secondes au-delà de la partie demandée par l’application, puis attend. Plus aide avec les sources lentes et garde leur connexion occupée, mais utilise plus de puissance et de disque quand on arrête de regarder tôt. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
      keepConvertedVideo: 'Garder la vidéo convertie quand la piste audio change',
      keepConvertedVideoHelp:
        'Convertit l’image et le son à part\u202f: choisir une autre piste audio dans le lecteur ne prépare que le nouveau son, l’image déjà convertie continue, et la nouvelle piste démarre plus vite. L’image est gardée 30 secondes après l’arrêt du lecteur, et compte pendant ce temps pour une conversion.',
      fastStart: 'Démarrer plus vite les lectures de sources distantes',
      fastStartHelp:
        'Quand une lecture réemballée ou convertie du lien d’un addon ou d’un torrent commence par un long segment, comme avec une image clé toutes les 10 secondes, ce segment est découpé en segments de 2 secondes convertis rapidement en 720p au plus\u202f: l’image s’affiche plus tôt, un peu moins nette pendant ces secondes, puis la lecture continue comme d’habitude. S’applique aux lectures suivantes.',
    },
    catalogsTitle: 'Catalogues',
    catalogLimit: 'Titres lus par catalogue de films et séries',
    catalogLimitHelp: (r: RangeText) =>
      `Certains catalogues sont presque sans fin\u202f: Polyfin arrête donc de lire un catalogue après ce nombre de titres. Un nombre plus élevé affiche plus de titres, mais les listes se chargent plus lentement et l’addon reçoit plus de demandes. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    channelLimit: 'Chaînes lues par catalogue de TV en direct',
    channelLimitHelp: (r: RangeText) =>
      `Polyfin arrête de lire un catalogue de TV en direct après ce nombre de chaînes, et lit au plus ce nombre de programmes par jour pour le guide. Un nombre plus élevé affiche plus de contenu, mais se charge plus lentement et l’addon reçoit plus de demandes. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    skipButtons: 'Boutons «\u202fPasser l’intro\u202f» et «\u202fPasser le générique\u202f»',
    skipButtonsHelp:
      'Les applications proposent de passer les intros, les résumés et les génériques, repérés dans des bases de données communautaires. Si cette option est désactivée, les applications n’affichent pas ces boutons et ces bases ne sont pas consultées.',
    publicMetaDbKey: 'Clé PublicMetaDB',
    publicMetaDbKeyHelp:
      'Facultatif. Une clé d’API PublicMetaDB ajoute PublicMetaDB aux sources de repères pour passer l’intro et le générique.',
    theIntroDbKey: 'Clé TheIntroDB (facultative)',
    theIntroDbKeyHelp:
      'Relève la limite quotidienne de TheIntroDB et inclut vos propres contributions. La lecture fonctionne sans elle.',
    segmentSources: {
      label: 'Sources de repères',
      help: 'Pour chaque type de passage (intro, résumé, générique, aperçu), la première source activée de cette liste qui le connaît l’emporte\u202f; les suivantes complètent. Les sources désactivées ne sont jamais consultées.',
      turnOn: (name: string) => `Consulter ${name}`,
      needsKey: 'Clé requise',
    },
    audioIntros: 'Trouver les intros et les génériques dans l’audio des épisodes locaux',
    audioIntrosHelp:
      'Quand un épisode d’un dossier local est lu sans intro ou sans générique donnés par ses chapitres ou par les sources ci-dessus, Polyfin compare en arrière-plan l’audio des épisodes de sa saison, et donne à chacun le passage qu’ils partagent près de leur début comme intro, et celui qu’ils partagent près de leur fin comme générique. Les autres épisodes de la saison ont alors les leurs, et celui qui a été lu les a dès sa prochaine lecture. Nécessite les boutons ci-dessus.',
    similarTitles: 'Titres similaires',
    similarTitlesHelp:
      'La page d’un titre montre des titres proches, trouvés dans les catalogues des addons. Si cette option est désactivée, la liste est vide et les addons reçoivent moins de demandes.',
    generateImages: 'Créer une image pour les collections qui n’en ont pas',
    generateImagesHelp:
      'Une collection d’un addon sans affiche, et une liste intelligente affichée comme une collection, montrent les affiches de leurs premiers titres avec leur nom, dessinées par Polyfin une fois leurs titres lus. Les utilisateurs sous contrôle parental ou qui bloquent des genres ne les voient pas. Si cette option est désactivée, elles n’ont pas d’image. Les bibliothèques réglées sur une image générée la gardent.',
    tmdbKey: 'Clé d’API TMDB',
    tmdbKeyHelp:
      'Facultatif\u202f: Polyfin ne fournit aucune clé. Une clé d’API ou un jeton d’accès en lecture d’un compte TMDB apporte les photos et biographies des personnes, la distribution et l’équipe de chaque titre depuis TMDB dans l’ordre du générique avec photos, des pages de personnes listant chaque titre des bibliothèques où elles sont créditées et les titres pour lesquels TMDB les connaît le mieux, au-delà des bibliothèques, les affiches des films et séries dont l’addon n’en donne aucune, les coffrets dans les applications de Silo et les images de TMDB dans «\u202fModifier les images\u202f» de jellyfin-web, que Polyfin relaie. Elle sert aussi à trouver les fichiers d’un dossier local dont la recherche échoue auprès de tous les addons de métadonnées. Sans clé, TMDB n’est jamais consulté.',
    waitDigitalRelease: 'Attendre la sortie numérique',
    waitDigitalReleaseHelp:
      'Un film des catalogues des addons n’apparaît qu’une fois sorti en vidéo\u202f: sa première sortie numérique ou physique, selon TMDB, sinon 90 jours après sa sortie en salles. D’ici là, il est absent des bibliothèques, des rangées de l’accueil, des recherches, des titres similaires et des pages des personnes, n’a aucune version et ne se lit pas\u202f; les listes intelligentes avec une règle de titres à venir le montrent, avec ce jour. Un film que TMDB ne connaît pas, ou sorti depuis plus d’un an, reste affiché. Nécessite la clé d’API TMDB.',
    mdblistRatingsKey: 'Clé d’API MDBList des notes',
    mdblistRatingsKeyHelp:
      'Facultatif. Avec la clé d’un compte MDBList, les films et les séries affichent leur note IMDb, le score des critiques et celui du public donnés par MDBList, cherchés en arrière-plan et gardés pour tous les utilisateurs. Les clés MDBList des utilisateurs pour le suivi ne servent jamais à cela. Sans clé, MDBList n’est jamais consulté.',
    criticRatingShows: 'La note critique affiche',
    criticRatingShowsHelp:
      'Les applications Jellyfin n’ont qu’un champ pour une note critique, de 0 à 100\u202f: il affiche le score des critiques ou celui du public. Sur la fiche d’un titre, le lecteur web affiche les deux, avec la note IMDb.',
    criticRatingChoices: { critics: 'Score des critiques', audience: 'Score du public' },
    posterBadges: 'Badges sur les affiches',
    posterBadgesHelp:
      'Dessine sur l’affiche d’un film ou d’une série sa note en étoiles, en nommant IMDb quand c’est la note IMDb de MDBList, les scores des critiques et du public tant qu’une clé d’API MDBList des notes est définie, et pour une série un nouvel épisode ou une nouvelle saison des 30 derniers jours. Toutes les applications les affichent, puisqu’ils font partie de l’affiche, avec des icônes et des chiffres seulement, pour toutes les langues. Activé, le lecteur web n’affiche pas les notes au survol. Désactivé, les applications reçoivent les affiches telles quelles.',
    posterBadgeSize: 'Taille des badges',
    posterBadgeSizeHelp:
      'La taille des badges selon la largeur de l’affiche. Sur les petites cartes, ils gardent une taille minimale, et moins d’entre eux y tiennent.',
    posterBadgeSizeChoices: { medium: 'Moyenne', small: 'Petite', large: 'Grande' },
    posterPreview: {
      title: 'Aperçu',
      help: 'Des titres de vos bibliothèques tels que les applications les affichent, à la taille choisie, avant de l’enregistrer, que les badges soient activés ou non.',
      original: 'Telle quelle',
      badged: 'Avec les badges',
      card: 'Sur une petite carte',
      another: 'Un autre titre',
      none: 'Aucun film ni aucune série de vos bibliothèques n’est encore connu\u202f: ouvrez d’abord une bibliothèque dans le lecteur web.',
      nothing: 'Ce titre n’a ni note ni nouvel épisode\u202f: son affiche ne montre aucun badge.',
    },
    posterTemplate: 'Modèle d’adresse des affiches',
    posterTemplateHelp:
      'Facultatif. L’adresse d’où sont téléchargées les affiches des films et des séries à la place de celles des addons, avec {imdb_id}, {tmdb_id}, {type}, movie ou series, et {tmdb_type}, movie ou tv, remplis. Un titre sans un identifiant que nomme l’adresse, ou dont l’affiche ne peut pas y être téléchargée, garde celle de son addon. Les affiches des dossiers locaux et celles téléversées passent toujours en premier.',
    lyrics: 'Paroles des chansons depuis LRCLIB',
    lyricsHelp:
      'Les applications affichent les paroles des chansons, synchronisées ligne par ligne quand LRCLIB, une base de paroles libre, les connaît. Polyfin recherche une chanson une seule fois, par son artiste, son titre, son album et sa durée, quand sa lecture commence ou que sa fiche ou ses paroles s’ouvrent. Si cette option est désactivée, les chansons n’ont pas de paroles et LRCLIB n’est jamais consulté.',
    evenVolume: 'Égaliser le volume entre les chansons',
    evenVolumeHelp:
      'Les applications montent ou baissent chaque chanson, ou chaque album, au même volume, d’après les balises ReplayGain des chansons locales ou leur volume mesuré. Les chansons elles-mêmes ne changent pas. Si cette option est désactivée, les applications ne reçoivent aucun gain et rien n’est mesuré.',
    measureLoudness: 'Mesurer le volume des chansons sans gain',
    measureLoudnessHelp:
      'FFmpeg mesure le volume des chansons sans balise ReplayGain, deux à la fois à la priorité la plus basse, une seule fois chacune\u202f: les chansons locales après une analyse, celles des addons après leur première lecture. Les chansons de plus de 15 minutes et les livres audio ne sont jamais mesurés.',
    measureLoudnessChoices: {
      off: 'Non',
      local: 'Chansons locales',
      all: 'Chansons locales et des addons',
    },
    playedPercent: 'Marqué comme vu après (%)',
    playedPercentHelp: (r: RangeText) =>
      `Un titre est marqué comme vu dès que la lecture dépasse cette part de sa durée. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut, comme dans Jellyfin.`,
    resumePercent: 'Point de reprise gardé après (%)',
    resumePercentHelp: (r: RangeText) =>
      `L’endroit où la lecture s’est arrêtée est gardé, pour reprendre de là, dès qu’il dépasse cette part de la durée du titre. Ce nombre doit être plus petit que celui de «\u202fMarqué comme vu après\u202f». De ${r.min} à ${r.max}\u202f; ${r.default} par défaut, comme dans Jellyfin. Un titre de moins de 5 minutes est marqué comme vu dès qu’il dépasse ce point.`,
    versionListMinutes: 'Garder les listes de versions pendant (minutes)',
    versionListMinutesHelp: (r: RangeText) =>
      `Combien de temps Polyfin utilise les versions et les sous-titres que les addons donnent pour un titre avant de leur redemander. Une liste plus ancienne s’affiche quand même tout de suite quand on rouvre le titre, le temps que Polyfin redemande. Les garder plus longtemps envoie moins de demandes à l’addon qui donne les versions, ce qui aide avec les fournisseurs qui refusent trop de demandes, mais les nouvelles versions apparaissent plus tard. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    catalogRefreshMinutes: 'Rafraîchir les catalogues après (minutes)',
    catalogRefreshMinutesHelp: (r: RangeText) =>
      `L’âge qu’une page de catalogue lue auprès d’un addon, guide de la TV en direct compris, peut atteindre avant que Polyfin la relise. Les applis ne l’attendent jamais\u202f: une page plus ancienne s’affiche quand même tout de suite pendant que Polyfin la relit en arrière-plan, et elle est gardée un jour de plus. Une durée plus longue envoie moins de demandes aux addons, mais les nouveaux titres apparaissent plus tard. De ${r.min} à ${r.max} (un jour)\u202f; ${r.default} par défaut.`,
    collectionLibraryApps: 'Applis qui présentent les bibliothèques de collections par collection',
    collectionLibraryAppsHelp:
      'Les bibliothèques de collections sont présentées aux applis comme des bibliothèques de contenu mixte, pour que jellyfin-web et Streamyfin leur donnent une rangée sur l’accueil. Les applis cochées apprennent qu’elles contiennent des collections, comme la vue Collections de Jellyfin\u202f: les applis qui listent une bibliothèque selon son type affichent alors ses collections, puis les titres d’une collection une fois ouverte, plutôt que les titres de toutes ses collections mélangés. jellyfin-web et Streamyfin écartent ces bibliothèques des rangées de leur accueil\u202f: ne les cochez donc pas. La liste montre les applis qui se sont connectées à ce serveur.',
    collectionLibraryAppsNone: 'Aucune appli ne s’est encore connectée à ce serveur.',
    localScanHours: 'Analyser les dossiers locaux toutes les (heures)',
    localScanHoursHelp: (r: RangeText) =>
      `À quelle fréquence chaque dossier local est analysé à nouveau pour trouver les fichiers ajoutés, modifiés ou supprimés. Les dossiers sont aussi analysés au démarrage, à la demande, et quand ceux qui sont surveillés changent. 0 désactive cette planification. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    watchlistCheckHours: 'Chercher des versions des titres à regarder toutes les (heures)',
    watchlistCheckHoursHelp: (r: RangeText) =>
      `À quelle fréquence chaque titre non commencé de la liste de lecture «\u202fÀ regarder\u202f» d’un utilisateur est vérifié à nouveau pour trouver des versions, pour les rangées d’accueil Disponibles et Toujours en attente et le message qui prévient l’utilisateur d’un titre disponible. Chaque heure, jusqu’à 20 titres de chaque utilisateur sont vérifiés, en interrogeant ses addons de flux. 0 désactive ces vérifications. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    watchLocalFolders: 'Surveiller les changements des dossiers et des partages',
    watchLocalFoldersHelp: {
      container:
        'Analyse à nouveau un dossier du conteneur quelques secondes après que ses fichiers ont cessé de changer, pour que les fichiers ajoutés, renommés ou supprimés apparaissent en moins d’une minute.',
      computer:
        'Analyse à nouveau un dossier de l’ordinateur où tourne Polyfin quelques secondes après que ses fichiers ont cessé de changer, pour que les fichiers ajoutés, renommés ou supprimés apparaissent en moins d’une minute.',
    },
    watchSharesHelp:
      'Un partage SMB est analysé à nouveau quelques secondes après que son serveur a signalé un changement. Les dossiers WebDAV sont listés de nouveau toutes les 2 minutes, les buckets S3, dossiers SFTP et remotes rclone aussi souvent que chaque dossier le demande, en plusieurs fois pour un partage de nombreux dossiers, et analysés à nouveau quand une liste a changé. Système › Santé indique comment chaque partage est surveillé, et quels dossiers ou partages ne peuvent pas l’être, et pourquoi.',
    personalAddons: 'Autoriser les addons personnels des utilisateurs',
    personalAddonsHelp:
      'Les utilisateurs peuvent ajouter leurs propres addons Stremio, en plus de ceux du serveur, et faire leurs propres listes intelligentes. Sinon, leurs addons et listes intelligentes sont conservés mais pas utilisés, et leurs applications Jellyfin n’affichent que les addons du serveur.',
    serverImports:
      'Les utilisateurs peuvent importer leur historique depuis un autre serveur ou une appli',
    serverImportsHelp:
      'Sous Mon compte, chaque utilisateur peut importer ses films et épisodes vus, ses points de reprise et ses favoris depuis un serveur Jellyfin, Emby ou Plex, ou depuis son compte Stremio ou Nuvio, en s’y connectant avec ses propres identifiants, et ses films vus depuis un export Letterboxd. Sinon, ces sections sont masquées. Un administrateur peut toujours importer pour un utilisateur, sous Utilisateurs.',
    importEveryMinutes: 'Importer les comptes connectés toutes les',
    importEveryMinutesHelp:
      'Tous les combien Polyfin importe de nouveau les comptes Stremio et Nuvio auxquels les utilisateurs restent connectés, et les historiques qu’ils importent depuis les services de suivi. Un changement s’applique tout de suite\u202f: chaque prochaine importation a lieu ce délai après la dernière. Chaque importation relit tout le compte\u202f: un intervalle court envoie plus de requêtes à ces services et, pour Stremio, dont les conditions interdisent l’extraction automatisée, rend cette zone grise plus marquée. 6 heures par défaut.',
    shareLinks: 'Autoriser les liens de partage',
    shareLinksHelp:
      'Les utilisateurs qui ont «\u202fPeut partager des titres\u202f», sur leur page sous Utilisateurs, peuvent donner un film ou un épisode à quelqu’un qui n’a pas de compte, grâce à un lien qui expire après 1 heure à 30 jours. L’invité regarde dans un navigateur, en 1080p au plus et dans le groupe de qualité de l’utilisateur, et compte parmi les lectures simultanées de l’utilisateur. Sinon, aucun lien ne peut être créé et tous les liens sont refusés, sans être supprimés. Désactivé par défaut.',
    importEveryChoice: (minutes: number) => (minutes < 60 ? `${minutes} min` : `${minutes / 60} h`),
    loginAttempts: 'Bloquer un compte après ce nombre de mots de passe faux',
    loginAttemptsHelp: (r: RangeText) =>
      `Après ce nombre de mots de passe faux à la suite depuis une même adresse, cette adresse ne peut plus se connecter au compte pendant 15 minutes, même avec le bon mot de passe. Les autres adresses, et les appareils que le compte a déjà utilisés, se connectent toujours. Un administrateur peut débloquer le compte plus tôt depuis la page Utilisateurs. 0 ne le bloque jamais. 0, ou de ${r.min} à ${r.max}.`,
    twoStepAdministrators: 'Exiger la connexion en deux étapes des administrateurs',
    twoStepAdministratorsHelp:
      'Les administrateurs se connectent à cette appli d’administration avec un code d’une application d’authentification après leur mot de passe. Celui qui ne l’a pas configurée le fait juste après son mot de passe, avant d’obtenir une session. Son mot de passe seul ne le connecte alors plus à aucune appli Jellyfin\u202f: il utilise Quick Connect, approuvé ici. Les sessions et appareils déjà connectés le restent. Désactivé par défaut.',
    inactiveDeviceDays: 'Déconnecter les appareils inutilisés depuis (jours)',
    inactiveDeviceDaysHelp: (r: RangeText) =>
      `Les applications Jellyfin qui n’ont pas servi depuis ce nombre de jours sont déconnectées et doivent se reconnecter. La vérification a lieu toutes les heures. La connexion à cette page d’administration n’est pas concernée. 0 ne les déconnecte jamais. De ${r.min} à ${r.max}.`,
    knownProxies: 'Proxys connus',
    knownProxiesHelp: (r: RangeText) =>
      `Les proxys inverses placés devant Polyfin, un par ligne\u202f: une adresse IP, un réseau comme 172.18.0.0/16, ou un nom d’hôte comme le nom d’un conteneur sur un réseau Docker (traefik), jusqu’à ${r.max}. Un nom est résolu chaque minute et chaque adresse à laquelle il correspond est reconnue\u202f: ne listez que des noms que votre propre réseau résout. Une requête de l’un d’eux vient du client que nomme son en-tête X-Forwarded-For ou X-Real-IP\u202f: c’est cette adresse qui limite les connexions échouées, qui s’affiche pour les appareils et qui indique le réseau local. Venant de toute autre adresse, X-Forwarded-For et X-Real-IP ne nomment aucun client, et une requête qui les porte compte comme extérieure au réseau local. Laissez vide si rien ne se trouve devant Polyfin.`,
    provider: {
      title: 'Fournisseur d’identité',
      intro:
        'Les utilisateurs peuvent se connecter à cette application d’administration et au lecteur web avec un fournisseur OpenID Connect, qui demande alors sa propre connexion en deux étapes\u202f: Polyfin ne redemande pas de code. Les applications Jellyfin qui ne peuvent pas ouvrir le fournisseur se connectent avec Quick Connect, approuvé depuis une session ouverte par lui. Enregistrez Polyfin chez le fournisseur comme client confidentiel, ou comme client public sans secret, avec l’URI de redirection ci-dessous.',
      redirectUri: 'URI de redirection',
      redirectUriHelp:
        'L’adresse où le fournisseur renvoie les navigateurs, construite à partir de l’adresse publique. Enregistrez-la chez le fournisseur telle quelle.',
      noPublicAddress:
        'Indiquez d’abord l’adresse publique dans Paramètres › Notifications\u202f: la connexion y commence et y finit, et le fournisseur y renvoie les navigateurs.',
      issuer: 'Émetteur',
      issuerHelp:
        'L’émetteur (issuer) du fournisseur, exactement comme le donne son document de découverte, comme https://id.example.org ou https://id.example.org/realms/home. Polyfin lit son /.well-known/openid-configuration. C’est une adresse https://, ou une adresse http:// sur cette machine (localhost), sauf si http:// est autorisé ci-dessous. Vide désactive la connexion.',
      allowHttp: 'Autoriser un émetteur http://',
      allowHttpHelp:
        'Accepte un émetteur, et ses points de terminaison, à des adresses http:// hors de cette machine. En http://, les réponses du fournisseur, dont ses clés et ses jetons, traversent le réseau sans protection\u202f: ne l’activez que pour un fournisseur sur un réseau de toute confiance. Désactivé par défaut\u202f; activé par la mise à jour pour un serveur dont l’émetteur était une telle adresse.',
      name: 'Nom du bouton',
      nameHelp:
        'Ce que disent les boutons de connexion après «\u202fSe connecter avec\u202f». Vide affiche le nom d’hôte de l’émetteur.',
      clientId: 'ID client',
      clientIdHelp:
        'L’ID que le fournisseur a donné au client de Polyfin. Vide désactive la connexion.',
      clientSecret: 'Secret client',
      clientSecretHelp:
        'Le secret d’un client confidentiel\u202f; laissez vide pour un client public. Il n’est plus jamais affiché. Il est chiffré si le serveur a une POLYFIN_SECRET_KEY, et enregistré tel quel sinon.',
      userClaim: 'Claim qui nomme l’utilisateur',
      userClaimHelp:
        'Le claim du jeton d’identité d’après lequel est nommé un compte que crée Créer les comptes\u202f: preferred_username par défaut, l’e-mail vérifié quand le claim n’est pas un nom valide. Un nom ne lie jamais un compte existant\u202f: celui-ci se lie dans Mon compte, ou avec l’e-mail que vous indiquez sur la page de l’utilisateur. Les connexions suivantes retrouvent le compte lié, quoi que dise alors le claim.',
      createAccounts: 'Créer les comptes',
      createAccountsHelp:
        'Une personne à qui aucun compte n’est lié en reçoit un nouveau, nommé d’après le claim, sinon l’e-mail, avec les permissions d’un nouveau compte, qui se connecte par le fournisseur uniquement. Si un compte porte déjà ce nom, aucun n’est créé. Désactivé, elle est refusée. Désactivé par défaut.',
      adminClaim: 'Claim des administrateurs',
      adminClaimHelp:
        'Le claim qui liste les groupes ou rôles d’une personne, comme groups. Avec une valeur ci-dessous, celui dont le claim la contient devient administrateur en se connectant. Polyfin demande le scope groups quand le claim est groups et que le fournisseur le propose.',
      adminValue: 'Valeur des administrateurs',
      adminValueHelp:
        'Le groupe ou rôle qui fait les administrateurs, comme polyfin-admins. Le quitter ensuite ne refait pas d’un administrateur un membre\u202f: changez-le sur la page Utilisateurs.',
    },
    https: {
      title: 'HTTPS',
      intro:
        'Polyfin peut servir HTTPS lui-même, sur un port à part, sans proxy inverse devant lui. HTTP continue de fonctionner sur son port quoi qu’il arrive à HTTPS\u202f: un port impossible à ouvrir, ou un certificat impossible à lire ou à renouveler, s’affiche dans Système › Santé. Les changements s’appliquent tout de suite, sans redémarrage.',
      mode: 'Servir HTTPS',
      modeHelp:
        'Fichiers de certificat\u202f: un certificat qu’obtient un autre outil, relu quand il change. Let’s Encrypt\u202f: un certificat que Polyfin obtient et renouvelle lui-même, pour des noms d’hôte publics qui pointent vers ce serveur. Désactivé par défaut.',
      modes: { off: 'Désactivé', files: 'Fichiers de certificat', letsencrypt: 'Let’s Encrypt' },
      port: 'Port HTTPS',
      portHelp: (r: RangeText) =>
        `Le port TCP sur lequel HTTPS écoute dans le conteneur\u202f: publiez-le, comme 8096 l’est pour HTTP. L’utilisateur du conteneur ne peut pas écouter sous 1024\u202f: pour joindre Polyfin sur 443, redirigez 443 vers ce port sur le routeur ou dans les ports du conteneur, et réglez l’adresse publique, dans Paramètres › Notifications, sur https:// et le nom d’hôte, sans port. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut, comme Jellyfin.`,
      redirect: 'Rediriger HTTP vers HTTPS',
      redirectHelp:
        'Les requêtes venues d’internet en HTTP reçoivent une redirection permanente (308) vers la même adresse en HTTPS, sur le port par lequel internet joint HTTPS\u202f: le port de l’adresse publique, dans Paramètres › Notifications, quand elle commence par https://, 443 quand elle n’en indique pas, sinon le port HTTPS. Le réseau local, les vérifications de Let’s Encrypt, et les requêtes qu’un proxy connu a reçues en HTTPS restent en HTTP. Ne s’applique que tant que HTTPS est servi. Désactivé par défaut.',
      certificate: 'Certificat',
      certificateHelp:
        'Le chemin dans le conteneur du fichier PEM du certificat avec sa chaîne, comme /certs/fullchain.pem. L’enregistrement vérifie qu’il peut être lu. Polyfin le relit dans la minute qui suit un changement, et garde le dernier bon certificat tant qu’un changement ne peut pas être lu.',
      privateKey: 'Clé privée',
      privateKeyHelp:
        'Le chemin dans le conteneur de la clé privée RSA ou ECDSA du certificat, en fichier PEM, comme /certs/privkey.pem. L’enregistrement vérifie qu’elle correspond au certificat.',
      hosts: 'Noms d’hôte',
      hostsHelp: (r: RangeText) =>
        `Les noms publics qui pointent vers ce serveur, un par ligne, comme media.example.org, jusqu’à ${r.max}. Un seul certificat les contient tous. Les noms résolus seulement sur le réseau local, et les jokers, demandent le défi DNS-01, auquel Polyfin ne répond pas\u202f: utilisez pour eux des fichiers de certificat obtenus par un autre outil.`,
      email: 'E-mail',
      emailHelp: 'Facultatif. Let’s Encrypt peut écrire à cette adresse au sujet du compte.',
      terms: 'J’accepte les conditions d’utilisation de Let’s Encrypt',
      termsHelp:
        'Let’s Encrypt ne délivre de certificats qu’une fois ses conditions d’utilisation, sur letsencrypt.org/repository, acceptées.',
      challenge: 'Défi',
      challengeHelp:
        'La façon dont Let’s Encrypt vérifie que les noms pointent vers ce serveur. HTTP-01\u202f: Polyfin répond sur son port HTTP, que le port 80 d’internet doit joindre. TLS-ALPN-01\u202f: Polyfin répond sur son port HTTPS, que le port 443 d’internet doit joindre. Le certificat, sa clé et la clé du compte sont gardés dans la base de données, les clés chiffrées si le serveur a une POLYFIN_SECRET_KEY, et le certificat est renouvelé quand il lui reste un tiers de sa durée.',
      challenges: {
        'http-01': 'HTTP-01 (port 80 vers le port HTTP)',
        'tls-alpn-01': 'TLS-ALPN-01 (port 443 vers le port HTTPS)',
      },
      useAddress: (address: string) => `Utiliser ${address}`,
      offeredAddress:
        'Les adresses auxquelles Let’s Encrypt sert HTTPS, dans Paramètres › Sécurité\u202f: sans port une fois que le routeur redirige 443 vers le port HTTPS. «\u202fRediriger HTTP vers HTTPS\u202f» mène au port de l’adresse choisie.',
    },
    detailedLog: 'Journal détaillé (pour diagnostiquer un problème)',
    detailedLogHelp:
      'Polyfin écrit beaucoup plus de détails dans son journal, tout de suite et sans redémarrage. Désactivez cette option une fois le problème trouvé.',
    saved: 'Paramètres enregistrés.',
    thumbnailsHelp:
      'Des images tirées des titres eux-mêmes, après leur visionnage. Pour les faire, Polyfin lit de petits morceaux du fichier à la source, doucement, quand personne ne regarde depuis cette source\u202f: au plus 60 demandes par titre, une toutes les 3 secondes, et 120 par heure et par source, jamais le fichier entier. Une source qui demande de ralentir ne reçoit plus de demande d’images pendant 2 heures. Désactivé par défaut.',
    trickplay: 'Miniatures quand on avance dans un titre',
    trickplayHelp:
      'Les applications montrent une petite image du moment visé dans la barre de lecture. Polyfin les fait une fois le titre regardé, et pour l’épisode suivant quand la lecture est préparée à l’avance. Les fichiers des dossiers locaux ont les leurs par la tâche «\u202fCréer les vignettes\u202f», chaque nuit par défaut, et les torrents d’après ce que leurs lectures lisent. Les films longs ont des miniatures plus espacées\u202f: quelques minutes plutôt que quelques secondes.',
    trickplayInterval: 'Une miniature toutes les (secondes, au moins)',
    trickplayIntervalHelp: (r: RangeText) =>
      `Tous les combien la barre de lecture change d’image. Polyfin lit au plus 60 images par titre\u202f: un titre de plus de 10 minutes environ a une image par pas, ses pas répartis sur toute sa durée\u202f: environ 1 minute pour un épisode d’une heure, 2 minutes pour un film de 2 heures. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut, comme Jellyfin.`,
    trickplayWidth: 'Largeur des miniatures',
    trickplayWidthHelp:
      'Des miniatures plus larges sont plus nettes sur un grand écran, mais prennent plus de place. Un changement fait de nouvelles miniatures à la prochaine lecture d’un titre.',
    pixels: (width: number) => `${width} pixels`,
    chapterImages: 'Images des chapitres',
    chapterImagesHelp:
      'Les applications montrent une image pour chaque chapitre d’un titre, dans sa liste de scènes. Polyfin prend l’image lue la plus proche du début de chaque chapitre, avec les mêmes lectures que les miniatures, une fois le titre regardé.',
    thumbnailStorage: 'Place pour les images (Go)',
    thumbnailStorageHelp: (r: RangeText) =>
      `Les miniatures et les images des chapitres sont gardées dans la base de données. Au-delà de cette taille, les images des titres regardés il y a le plus longtemps sont effacées\u202f; elles sont refaites si le titre est relu. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    cacheSize: 'Espace disque des fichiers en cours de lecture (Go)',
    cacheSizeHelp: (r: RangeText) =>
      `L’espace que Polyfin peut utiliser pour garder les parties des fichiers lus, afin que les retours en arrière et les reprises ne les téléchargent pas à nouveau. Les parties lues dans les 30 dernières secondes sont gardées même au-delà. De ${r.min} à ${r.max} Go\u202f; ${r.default} par défaut.`,
    sourceCacheGroup: 'Fichiers en cours de lecture',
    sourceCachePreset: 'Espace disque et conservation',
    sourceCachePresetHelp: (free: string) =>
      `La part des fichiers lus que Polyfin garde sur le disque, et combien de temps, d’un démarrage à l’autre\u202f: un titre relu, ou repris après un redémarrage, est alors lu depuis le disque plutôt que depuis sa source. Un préréglage règle les champs ci-dessous\u202f; en changer un le fait passer à «\u202fPersonnalisé\u202f». ${free}`,
    sourceCacheFree: (free: string) =>
      `${free} libres sur le disque du dossier des fichiers en cours de lecture.`,
    sourceCachePresetNames: {
      off: 'Désactivé',
      small: 'Petit',
      everyday: 'Quotidien',
      large: 'Grand',
      custom: 'Personnalisé',
    },
    sourceCachePresetChoice: (name: string, size: string, days: number) =>
      days > 0
        ? `${name}\u202f: ${size} Go, gardés ${days} jours`
        : `${name}\u202f: ${size} Go, vidé à chaque démarrage`,
    sourceCacheDays: 'Garder les parties lues (jours)',
    sourceCacheDaysHelp: (r: RangeText) =>
      `Combien de temps une partie d’un fichier est gardée après sa dernière lecture, redémarrages compris. 0 ne garde rien après un redémarrage\u202f: chaque démarrage vide le cache. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    sourceCacheCreditDays: 'Jours de plus par nouvelle lecture',
    sourceCacheCreditDaysHelp: (r: RangeText) =>
      `Un titre relu, 6 heures ou plus après sa dernière lecture, garde ses parties ce nombre de jours de plus pour chaque lecture après la première, 8 au plus, et elles laissent la place après celles des titres lus une seule fois. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    preloadGroup: 'Préchargement des épisodes suivants',
    preloadNextEpisodes: 'Précharger les épisodes suivants',
    preloadNextEpisodesHelp:
      'Tant que rien n’est en lecture, lit à l’avance les épisodes suivants des séries que chaque utilisateur a lues ou commencées ces 14 derniers jours, 5 séries par utilisateur au plus\u202f: la première version que Lecture choisirait, ses 128 premiers Mio et sa fin, ou le fichier entier. Il s’arrête dès qu’une lecture commence, et lit au plus un quart de l’espace disque ci-dessus toutes les 15 minutes. Les torrents ne sont jamais préchargés.',
    preloadEpisodes: 'Épisodes par série',
    preloadEpisodesHelp: (r: RangeText) => `De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    preloadMbps: 'Limite de débit (Mbit/s)',
    preloadMbpsHelp: (r: RangeText) =>
      `Le débit moyen du préchargement, qui laisse le reste de la connexion au foyer. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    preloadReserveGb: 'Espace libre à garder (Go)',
    preloadReserveGbHelp: (r: RangeText) =>
      `Le préchargement s’arrête avant que le disque du dossier des fichiers en cours de lecture ait moins que cet espace libre. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    preloadWholeFiles: 'Précharger les fichiers entiers',
    preloadWholeFilesHelp:
      'Lit les épisodes entiers plutôt que leur début et leur fin, pour un grand disque. Le préréglage «\u202fGrand\u202f» l’active\u202f; le changer fait passer le préréglage à «\u202fPersonnalisé\u202f».',
    workFolders: {
      conversionFolder: 'Dossier de conversion',
      conversionFolderHelp:
        'Où sont écrits les segments des fichiers convertis ou présentés autrement pendant leur lecture\u202f: les écritures les plus intenses, auxquelles conviennent un disque rapide ou un dossier en mémoire. Il demande la place des segments de toutes les conversions en cours.',
      readingFolder: 'Dossier des fichiers en cours de lecture',
      readingFolderHelp:
        'Où sont gardées les parties des fichiers des addons et les morceaux des torrents en cours de lecture, dans l’espace disque ci-dessus\u202f: souvent plusieurs Go, auxquels convient un grand disque.',
      cacheFolder: 'Dossier du cache',
      cacheFolderHelp:
        'Où sont gardées les images relayées, jusqu’à 1 Go, d’un démarrage à l’autre, avec les guides et les sous-titres en images en cours de lecture.',
      where: {
        container:
          'Un dossier du conteneur de Polyfin, où est monté un disque ou un dossier en mémoire\u202f; vide, le cache de son volume de données, indiqué. Polyfin doit pouvoir y écrire. Un nouveau dossier s’applique au prochain démarrage de Polyfin\u202f; l’ancien est laissé tel quel.',
        computer:
          'Un dossier de l’ordinateur où tourne Polyfin\u202f; vide, le cache de son dossier de données, indiqué. Polyfin doit pouvoir y écrire. Un nouveau dossier s’applique au prochain démarrage de Polyfin\u202f; l’ancien est laissé tel quel.',
      },
    },
    recordingsTitle: 'Enregistrements',
    recordingsFolder: (folder: string) => `Les enregistrements sont gardés dans ${folder}.`,
    recording: 'Enregistrer la TV en direct',
    recordingHelp:
      'Permet aux utilisateurs de programmer des enregistrements de la TV en direct, écrits dans le dossier ci-dessous.',
    recordingsFolderLabel: 'Dossier des enregistrements',
    recordingsFolderHelp: {
      container:
        'Un dossier du conteneur de Polyfin, celui indiqué s’il est vide, dans son volume de données. Pour garder les enregistrements sur un autre disque, montez-le à cet endroit, ou ailleurs et indiquez ici son chemin. Polyfin doit pouvoir y écrire. Le changer ne déplace pas les enregistrements déjà faits.',
      computer:
        'Un dossier de l’ordinateur où tourne Polyfin, celui indiqué s’il est vide, dans son dossier de données. Pour garder les enregistrements sur un autre disque, indiquez ici un dossier de ce disque. Polyfin doit pouvoir y écrire. Le changer ne déplace pas les enregistrements déjà faits.',
    },
    recordingPrePadding: 'Commencer les enregistrements avant (minutes)',
    recordingPrePaddingHelp: (r: RangeText) =>
      `Combien de minutes avant l’émission un enregistrement commence. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    recordingPostPadding: 'Continuer les enregistrements après (minutes)',
    recordingPostPaddingHelp: (r: RangeText) =>
      `Combien de minutes après l’émission un enregistrement continue. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    recordingRetentionDays: 'Garder les enregistrements (jours)',
    recordingRetentionDaysHelp: (r: RangeText) =>
      `Les enregistrements plus anciens sont supprimés. La vérification a lieu chaque jour. 0 les garde toujours. De ${r.min} à ${r.max}.`,
    recordingCommercials: 'Trouver les publicités des enregistrements',
    recordingCommercialsHelp:
      'Quand un enregistrement se termine, Polyfin le lit en arrière-plan, un enregistrement à la fois, pour trouver les moments à la fois noirs et silencieux, et prend les courts passages entre eux pour des coupures publicitaires. Les applications proposent alors de les passer, selon ce que chaque utilisateur a choisi dans les réglages de lecture de son application, quand les boutons «\u202fPasser l’intro\u202f» et «\u202fPasser le générique\u202f» sont activés. Les enregistrements de plus de 4 heures ne sont pas lus.',
    convertRecordings: 'Convertir les enregistrements terminés en HEVC',
    convertRecordingsHelp:
      'Les enregistrements terminés sont convertis en HEVC, un à la fois, aux heures ci-dessous, pour prendre moins de place. L’image garde sa taille\u202f; l’audio et les sous-titres sont copiés tels quels. La conversion utilise la «\u202fCarte graphique pour convertir\u202f», avec la «\u202fQualité HEVC\u202f» et la «\u202fMéthode de désentrelacement\u202f» de Conversion (transcodage), et compte parmi les «\u202fConversions vidéo en même temps\u202f»\u202f: elle attend tant que des lectures les occupent toutes. Elle ne commence qu’avec la place libre pour une copie aussi grande que l’enregistrement. La copie ne remplace l’enregistrement que si elle dure aussi longtemps, contient les mêmes pistes, se décode jusqu’au bout et est plus petite\u202f; sinon elle est supprimée, et l’enregistrement gardé tel quel et pas réessayé. Un enregistrement en cours de lecture est remplacé une fois la lecture arrêtée\u202f; son état vu, ses points de reprise et ses publicités restent. Les applications qui ne lisent pas le HEVC reçoivent l’enregistrement converti à la lecture\u202f: avec «\u202fConversion (transcodage)\u202f» désactivée, elles ne peuvent pas le lire. Désactivé par défaut.',
    convertRecordingsBetween: 'Convertir entre',
    convertRecordingsAnd: 'et',
    convertRecordingsBetweenHelp: (from: string, until: string) =>
      `Dans le fuseau horaire du serveur. Une conversion encore en cours à la fin s’arrête, et reprend du début la nuit suivante. De ${from} à ${until} par défaut.`,
    convertRecordingsFrom: 'Début des conversions',
    convertRecordingsUntil: 'Fin des conversions',
    convertRecordingsOnProcessor: 'Utiliser le processeur sans carte graphique',
    convertRecordingsOnProcessorHelp:
      'Sans carte graphique qui encode le HEVC, les enregistrements sont convertis par le processeur avec x265, à sa priorité la plus basse. C’est lent, et le processeur reste occupé pendant les heures ci-dessus. Sans carte graphique et avec ce réglage désactivé, rien n’est converti. Désactivé par défaut.',
    liveTvRefreshHours: 'Actualiser les listes et les guides de TV toutes les (heures)',
    liveTvRefreshHoursHelp: (r: RangeText) =>
      `À quelle fréquence les listes de chaînes IPTV et les guides des programmes XMLTV sont téléchargés à nouveau. Un téléchargement qui a échoué est réessayé plus tôt\u202f: après 5 minutes, 15 minutes, puis toutes les heures. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    liveTvBufferMinutes: 'Mémoire de pause et de retour en arrière par chaîne (minutes)',
    liveTvBufferMinutesHelp: (r: RangeText) =>
      `Les utilisateurs peuvent mettre une chaîne en pause et revenir en arrière jusqu’au moment où ils ont commencé à la regarder, dans la limite de ce nombre de minutes, dans jellyfin-web et dans les applications dont le lecteur le permet. La mémoire est gardée sur le disque tant que quelqu’un regarde la chaîne et supprimée quelques minutes après le départ du dernier spectateur. 0 la désactive. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    liveTvBufferGigabytes: 'Espace disque des mémoires de pause (Go)',
    liveTvBufferGigabytesHelp: (r: RangeText) =>
      `Les mémoires de toutes les chaînes réunies restent dans cet espace et dans la moitié de l’espace libre du dossier des segments\u202f; les minutes les plus anciennes partent en premier. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    backupsFolder: (folder: string) =>
      `Les sauvegardes de la base de données sont enregistrées dans ${folder}.`,
    backups: 'Sauvegarder la base de données',
    backupsHelp:
      'Écrit une copie de la base de données dans le dossier ci-dessous aux moments que Système › Planning fixe pour sa tâche, et supprime les plus anciennes au-delà du nombre conservé.',
    backupFolderLabel: 'Dossier des sauvegardes',
    backupFolderHelp: {
      container:
        'Un dossier du conteneur de Polyfin, celui indiqué s’il est vide, dans son volume de données. Les sauvegardes sont plus sûres sur un autre disque que celui de la base\u202f: montez-en un à cet endroit, ou ailleurs et indiquez ici son chemin. Polyfin doit pouvoir y écrire.',
      computer:
        'Un dossier de l’ordinateur où tourne Polyfin, celui indiqué s’il est vide, dans son dossier de données. Les sauvegardes sont plus sûres sur un autre disque que celui de la base\u202f: indiquez ici un dossier d’un tel disque. Polyfin doit pouvoir y écrire.',
    },
    backupsKept: 'Sauvegardes à conserver',
    backupsKeptHelp: (r: RangeText) =>
      `Après chaque sauvegarde, Polyfin supprime ses plus anciennes sauvegardes au-delà de ce nombre. Les autres fichiers du dossier ne sont jamais touchés. De ${r.min} à ${r.max}\u202f; ${r.default} par défaut.`,
    backupPassphrase: 'Phrase de passe des sauvegardes',
    backupPassphraseHelp: (min: number) =>
      `Chiffre chaque sauvegarde à mesure qu’elle est écrite, dans le dossier et sur chaque destination, qui ne peut donc pas la lire. Au moins ${min} caractères. Elle n’est plus jamais affichée. Elle est chiffrée si le serveur a une POLYFIN_SECRET_KEY, et enregistrée telle quelle sinon.`,
    backupPassphraseNew:
      'Gardez cette phrase de passe ailleurs que sur ce serveur, par exemple dans un gestionnaire de mots de passe\u202f: une phrase de passe perdue, ce sont des sauvegardes perdues. Personne ne peut les restaurer sans elle, Polyfin compris. Vérifiez-la avec l’œil avant d’enregistrer. Les sauvegardes déjà faites restent telles quelles.',
    backupPassphraseRemoved:
      'Les sauvegardes faites à partir de maintenant ne sont pas chiffrées. Celles déjà faites demandent toujours cette phrase de passe pour être restaurées.',
    lastBackup: 'Dernière sauvegarde',
    backupDestinations: 'Destinations',
    backupDestinationsHelp:
      'Chaque sauvegarde est aussi envoyée à ces endroits, sous le même nom de fichier, une fois écrite dans le dossier\u202f: stockages compatibles S3, serveurs SFTP ou WebDAV. Un envoi qui échoue est retenté à la sauvegarde suivante.',
    webPlayerHelp:
      'Ce que le lecteur web (jellyfin-web, sur /web/) affiche en plus de ses propres pages. Le thème et le script s’appliquent au prochain chargement d’une page du lecteur web\u202f; le lecteur web garde le message de connexion jusqu’à une minute.',
    openWebPlayer: 'Ouvrir le lecteur web',
    webPlayerDefaults: {
      button: 'Rétablir les valeurs par défaut',
      help: 'Remet le thème, le CSS et le JavaScript personnalisés, le message de connexion et les options de cette section aux valeurs par défaut de Polyfin, après avoir listé ce qui change.',
      none: 'Chaque réglage de cette section a sa valeur par défaut.',
      title: 'Rétablir les valeurs par défaut du lecteur web\u202f?',
      changes: 'Ces réglages reprennent leur valeur par défaut\u202f:',
      value: (setting: string, value: string) => `${setting}\u202f: ${value}`,
      emptied: (setting: string) => `${setting}\u202f: vidé`,
      kept: 'Les rangées d’accueil, les thèmes choisis sur les pages des utilisateurs et la copie gardée dans Polyfin restent. Les réglages que chaque utilisateur a choisis dans le lecteur web aussi\u202f: il rétablit les siens avec «\u202fRétablir mes préférences\u202f», dans Mon compte.',
      save: 'Les valeurs par défaut vont dans le formulaire\u202f: «\u202fEnregistrer\u202f» les applique, «\u202fAnnuler les modifications\u202f» garde les réglages tels qu’ils étaient.',
      confirm: 'Rétablir les valeurs par défaut',
    },
    webTheme: 'Thème du serveur',
    webThemeHelp:
      'L’apparence du lecteur web pour les utilisateurs qui gardent celle du serveur\u202f; chacun peut avoir la sienne, sur sa page dans Utilisateurs. LumaaGlaass est le thème fourni avec Polyfin. L’apparence de jellyfin-web n’a ni CSS ni script personnalisé, et chacun en choisit le thème d’affichage dans Paramètres › Affichage. Personnalisé utilise votre CSS et votre JavaScript ci-dessous, conservés pendant qu’un autre thème est choisi.',
    webThemeChoices: {
      lumaaglaass: 'LumaaGlaass',
      none: 'L’apparence de jellyfin-web',
      custom: 'Personnalisé',
    },
    webThemeReload: 'Après un changement, rechargez les pages ouvertes du lecteur web.',
    webThemeTexts: {
      lumaaglaass:
        'Ce que Polyfin sert pour LumaaGlaass, affiché ici sans pouvoir être modifié. Choisissez Personnalisé, ou «\u202fModifier comme personnalisé\u202f», pour écrire le vôtre.',
      none: 'L’apparence de jellyfin-web ne sert ni CSS ni JavaScript personnalisé. Choisissez Personnalisé pour écrire le vôtre.',
    },
    editAsCustom: 'Modifier comme personnalisé',
    editAsCustomTitle: 'Remplacer vos textes personnalisés\u202f?',
    editAsCustomConfirm:
      'Votre CSS et votre JavaScript personnalisés sont remplacés par ceux de LumaaGlaass, et le thème devient Personnalisé. Enregistrer la page garde le changement.',
    themeCopy: 'Garder une copie dans Polyfin',
    themeCopyHelp: (depth: number, file: string, total: string, files: number) =>
      `Enregistre les feuilles de style, scripts, polices et images que les textes personnalisés chargent d’ailleurs, comme un thème sur un CDN, dans le dossier de données de Polyfin, et fait charger ces fichiers depuis Polyfin\u202f: le thème fonctionne alors sans joindre son CDN. Suit @import, url() et les adresses que nomment les scripts, sur ${depth} niveaux, depuis des adresses d’internet uniquement, jusqu’à ${file} par fichier, et ${total} et ${files} fichiers en tout.`,
    themeCopySaved: (files: number, size: string, date: string) =>
      `Une copie de ${files === 1 ? 'un fichier' : `${files} fichiers`}, ${size}, enregistrée le ${date}.`,
    themeCopyFiles: 'Fichiers enregistrés',
    themeCopyUnsaved: (count: number) =>
      count === 1
        ? 'Une adresse n’a pas pu être enregistrée\u202f; elle reste chargée d’ailleurs\u202f:'
        : `${count} adresses n’ont pas pu être enregistrées\u202f; elles restent chargées d’ailleurs\u202f:`,
    themeCopyMissing: (count: number) =>
      count === 1
        ? 'Un fichier de la copie manque dans le dossier de données de Polyfin, comme après la restauration d’une sauvegarde sur un autre système. Les navigateurs le chargent en attendant depuis son adresse d’origine, ce qui demande internet. Mettez la copie à jour pour le télécharger de nouveau.'
        : `${count} fichiers de la copie manquent dans le dossier de données de Polyfin, comme après la restauration d’une sauvegarde sur un autre système. Les navigateurs les chargent en attendant depuis leurs adresses d’origine, ce qui demande internet. Mettez la copie à jour pour les télécharger de nouveau.`,
    themeCopyOutside: (count: number) =>
      count === 1
        ? 'Les textes personnalisés chargent une adresse d’ailleurs\u202f:'
        : `Les textes personnalisés chargent ${count} adresses d’ailleurs\u202f:`,
    themeCopyStillOutside: (count: number) =>
      count === 1
        ? 'Une adresse ajoutée depuis la copie est chargée d’ailleurs\u202f; mettez la copie à jour pour l’enregistrer aussi\u202f:'
        : `${count} adresses ajoutées depuis la copie sont chargées d’ailleurs\u202f; mettez la copie à jour pour les enregistrer aussi\u202f:`,
    themeCopyNothing: 'Les textes personnalisés ne chargent rien d’ailleurs.',
    themeCopyKeep: 'Garder une copie dans Polyfin',
    themeCopyUpdate: 'Mettre la copie à jour',
    themeCopyRemove: 'Supprimer la copie',
    themeCopyRemoveTitle: 'Supprimer la copie\u202f?',
    themeCopyRemoveConfirm:
      'Ses fichiers sont effacés, et les textes personnalisés les chargent de nouveau depuis leurs adresses d’origine.',
    themeCopyKept:
      'Copie enregistrée. Rechargez les pages ouvertes du lecteur web dans une minute.',
    themeCopyRemoved:
      'Copie supprimée. Rechargez les pages ouvertes du lecteur web dans une minute.',
    themeCopyFailed: 'Aucun fichier n’a pu être enregistré, donc aucune copie n’a été faite\u202f:',
    themeCopySaveFirst:
      'Enregistrez d’abord vos changements\u202f: la copie est faite à partir des textes enregistrés.',
    themeCopyKinds: {
      stylesheet: 'feuille de style',
      script: 'script',
      font: 'police',
      image: 'image',
    },
    themeCopyReasons: {
      private_address: 'sur un réseau local, ou redirigée vers lui',
      not_http: 'redirigée vers une adresse ni http ni https',
      unavailable: 'indisponible',
      timeout: 'trop longue à répondre',
      wrong_type: 'pas un fichier du genre sous lequel elle est chargée',
      too_large: 'plus grande que la limite d’un fichier',
      total_too_large: 'au-delà de la limite de la copie entière',
      too_many_files: 'au-delà du nombre de fichiers permis',
      too_deep: 'nommée trop de niveaux plus bas',
      built_at_run_time:
        'complétée par un script quand il s’exécute, ce qu’aucune copie ne peut suivre',
    },
    customCss: 'CSS personnalisé',
    customCssHelp:
      'Appliqué à toutes les pages du lecteur web, pour tous les utilisateurs, comme le CSS personnalisé de Jellyfin. Chacun peut le désactiver dans Paramètres › Affichage.',
    customJs: 'JavaScript personnalisé',
    customJsHelp:
      'Chargé par toutes les pages du lecteur web, après ses propres scripts. Vide, rien n’est chargé.',
    customJsWarningTitle: 'Ne collez que du code de confiance',
    customJsWarning:
      'Ce script s’exécute dans le navigateur de chaque utilisateur qui ouvre le lecteur web de ce serveur, avec son compte. Il peut lire ce qu’il voit et agir à sa place.',
    loginDisclaimer: 'Message de connexion',
    loginDisclaimerHelp:
      'Affiché sous le formulaire de connexion du lecteur web. Texte, Markdown ou HTML\u202f; le lecteur web retire le HTML dangereux.',
    addVersionsToOpenPage: 'Ajouter les versions à la page ouverte d’un titre',
    addVersionsToOpenPageHelp:
      'Ajoute les versions trouvées par les addons au menu des versions de la page d’un film ou d’un épisode pendant qu’elle est ouverte, en gardant la version choisie. Désactivé, une page ouverte avant qu’une version soit trouvée affiche quand même les premières dès qu’elles arrivent, et ses boutons de lecture attendent toujours une version\u202f; les autres apparaissent à la prochaine ouverture de la page.',
    versionBadges: 'Badges des versions',
    versionBadgesHelp:
      'Affiche une rangée de badges pour la version choisie, sous le menu Version d’un titre et dans les commandes de lecture\u202f: sa résolution, le HDR, le codec vidéo, l’audio, l’édition et les langues audio. Ils viennent de l’analyse de la version dès que Polyfin en a une, sinon des libellés de l’addon.',
    posterRatings: 'Afficher les notes sur les affiches',
    posterRatingsHelp:
      'Affiche la note en étoiles d’un film ou d’une série sur son affiche dans le lecteur web quand le pointeur ou le focus y arrive, avec les scores des critiques et du public tant qu’une clé d’API MDBList des notes est définie dans Paramètres › Contenu. Pour tous les utilisateurs. Tant que Badges sur les affiches est activé dans Paramètres › Contenu, les badges s’affichent à la place.',
    homeRows: 'Rangées d’accueil',
    homeRowsHelp:
      'Les rangées que le lecteur web ajoute à sa page d’accueil, à leur place, pour tous les utilisateurs ou pour ceux choisis. Chaque utilisateur peut désactiver une rangée dans Mon compte › Rangées d’accueil\u202f; les sections propres au lecteur web restent dans ses Paramètres › Accueil. Chaque rangée laisse de côté ce que l’utilisateur ne peut pas voir\u202f: les titres au-dessus de son contrôle parental, les genres bloqués, les titres masqués et les bibliothèques qui lui sont masquées.',
    homeRow: {
      loading: 'Chargement des rangées d’accueil…',
      empty: 'Aucune rangée d’accueil',
      emptyHint: 'La page d’accueil du lecteur web n’affiche que ses propres sections.',
      add: 'Ajouter une rangée',
      addTitle: 'Ajouter une rangée d’accueil',
      editTitle: (name: string) => `Modifier ${name}`,
      edit: 'Modifier',
      delete: 'Supprimer',
      deleteTitle: (name: string) => `Supprimer ${name}\u202f?`,
      deleteBody:
        'La rangée quitte la page d’accueil de chaque utilisateur, et sa bibliothèque quitte les autres applis.',
      deleted: (name: string) => `${name} est supprimée.`,
      saved: (name: string) => `${name} est enregistrée.`,
      create: 'Ajouter',
      creating: 'Ajout…',
      save: 'Enregistrer',
      saving: 'Enregistrement…',
      name: 'Nom',
      nameHelp: 'Le titre de la rangée sur la page d’accueil.',
      becauseNameHelp:
        'Chaque rangée porte ce nom, suivi du titre qu’elle suit\u202f: «\u202fParce que vous avez regardé Film exemple\u202f».',
      watchlistNameHelp:
        'Son nom dans cette liste. Chaque utilisateur voit la rangée sous le nom de sa propre liste «\u202fÀ regarder\u202f»\u202f: le nom par défaut dans sa langue, ou celui qu’il lui a donné.',
      playlistsNameHelp:
        'Son nom dans cette liste et dans Mon compte. Sur la page d’accueil, chaque rangée porte le nom de sa liste de lecture.',
      kind: 'Type',
      kinds: {
        catalog: 'Un catalogue',
        collection: 'Une collection',
        because: 'Parce que vous avez regardé',
        new: 'Nouveautés dans vos bibliothèques',
        available: 'Disponibles',
        waiting: 'Toujours en attente',
        trakt: 'Recommandés sur Trakt',
        picks: 'Sélection pour vous',
        watchlist: 'À regarder',
        playlists: 'Mes listes de lecture',
        playlist: 'Liste de lecture',
      },
      kindDetails: {
        catalog: 'La première page d’un catalogue des addons',
        collection: 'Les titres d’une collection',
        because: 'Des titres proches des derniers vus par chaque utilisateur',
        new: 'Les titres arrivés ces 7 derniers jours',
        available: 'Les titres de «\u202fÀ regarder\u202f» avec une version trouvée',
        waiting: 'Les titres de «\u202fÀ regarder\u202f» encore sans version',
        trakt: 'Pour les utilisateurs qui ont connecté Trakt',
        picks: 'Classés selon le profil de goûts de chacun',
        watchlist: 'La liste «\u202fÀ regarder\u202f» de chaque utilisateur',
        playlists: 'Une rangée par liste marquée ♥ par chaque utilisateur',
        playlist: 'Une liste de lecture que vous choisissez',
      },
      kindHelp: {
        catalog:
          'La première page d’un catalogue des addons du serveur, bibliothèque ou non, comme un catalogue des tendances. Les utilisateurs qui n’utilisent pas les addons du serveur, ou à qui sa bibliothèque est masquée, ne la voient pas.',
        collection:
          'Les titres d’une collection\u202f: une collection faite par les utilisateurs, une liste intelligente affichée comme collection, ou une collection d’un addon.',
        because:
          'Une rangée pour chacun des derniers films et séries vus par l’utilisateur, avec les titres similaires, comme les recommandations de films les donnent. Aucune tant que Titres similaires est désactivé.',
        new: 'Les titres arrivés dans les catalogues des bibliothèques de l’utilisateur ces 7 derniers jours, les plus récents d’abord. Polyfin les compte depuis la première fois qu’il a vu chaque titre dans chaque catalogue.',
        available:
          'Les titres non commencés de la liste de lecture «\u202fÀ regarder\u202f» de l’utilisateur pour lesquels la dernière vérification a trouvé des versions, les derniers trouvés d’abord. Une version trouvée n’a pas encore été essayée\u202f: sa lecture peut encore échouer.',
        waiting:
          'Les titres non commencés de la liste de lecture «\u202fÀ regarder\u202f» de l’utilisateur pour lesquels la dernière vérification n’a trouvé aucune version, ou qui ne sont pas encore sortis, dans l’ordre de la liste de lecture. Un titre pas encore vérifié n’est dans aucune des deux rangées.',
        trakt:
          'Les films et séries que Trakt recommande à l’utilisateur, lus avec sa connexion Trakt toutes les 12 heures, sans ceux de sa collection ou de sa Watchlist Trakt ni ceux qu’il a vus. Seuls les utilisateurs qui ont connecté Trakt dans Mon compte › Suivi la voient\u202f; la première fois, elle s’affiche une fois que Trakt a répondu.',
        picks:
          'Les films et séries des bibliothèques de l’utilisateur, listes intelligentes comprises, que son profil de goûts classe en premier, sans ceux qu’il a vus ni ceux d’un genre qu’il n’aime pas. Tant que le profil ne le connaît pas assez, les premiers titres des bibliothèques, les plus populaires d’abord. Chaque utilisateur voit son profil dans Mon compte.',
        watchlist:
          'La liste de lecture «\u202fÀ regarder\u202f» de chaque utilisateur, dans son ordre, sous le nom qu’elle a pour lui.',
        playlists:
          'Une rangée pour chaque liste de lecture que l’utilisateur a marquée ♥ et peut voir, dans l’ordre des noms, chacune au nom de sa liste. Sa liste «\u202fÀ regarder\u202f» en est exclue quand une rangée «\u202fÀ regarder\u202f» lui est montrée.',
        playlist:
          'Une liste de lecture que vous choisissez, dans son ordre. Seuls les utilisateurs qui peuvent la voir ont la rangée\u202f: son propriétaire, ceux avec qui elle est partagée, ou tous quand elle est publique.',
      },
      defaultNames: {
        because: 'Parce que vous avez regardé',
        new: 'Nouveautés dans vos bibliothèques',
        available: 'Disponibles',
        waiting: 'Toujours en attente',
        trakt: 'Recommandés sur Trakt',
        picks: 'Sélection pour vous',
        watchlist: 'À regarder',
        playlists: 'Mes listes de lecture',
      },
      catalog: 'Catalogue',
      noCatalog: 'Les addons du serveur n’ont aucun catalogue à afficher.',
      collection: 'Collection',
      noCollection: 'Il n’y a encore aucune collection.',
      collectionSources: {
        users: 'Faite par les utilisateurs',
        smart: 'Liste intelligente',
        addon: 'Addon',
      },
      playlist: 'Liste de lecture',
      playlistHelp:
        'Une liste privée ne s’affiche qu’à son propriétaire et à ceux avec qui elle est partagée, même quand la rangée est montrée à tous.',
      noPlaylist:
        'Il n’y a encore aucune liste de lecture. Les utilisateurs en créent dans les applis Jellyfin.',
      playlistAccess: {
        public: 'Publique',
        shared: 'Partagée',
        private: 'Privée',
      },
      choose: 'Choisir…',
      unknownCatalog: 'Un catalogue qui n’est plus proposé',
      unknownCollection: 'Une collection qui n’est plus proposée',
      unknownPlaylist: 'Une liste de lecture qui n’est plus proposée',
      count: 'Rangées',
      countHelp: 'Combien des derniers films et séries vus ont une rangée, de 1 à 10.',
      playlistsCountHelp:
        'Combien de listes marquées ♥ ont une rangée au plus, de 1 à 10, les premières par nom.',
      place: 'Place',
      places: {
        top: 'En haut',
        resume: 'Après «\u202fContinuer de regarder\u202f»',
        nextup: 'Après «\u202fÀ suivre\u202f»',
        bottom: 'En bas',
      },
      placeHelp:
        'Là où le lecteur web l’affiche. Quand la page d’accueil d’un utilisateur n’affiche pas cette section, la rangée prend la place précédente.',
      shownTo: 'Affichée pour',
      everyone: 'Tous les utilisateurs',
      chosenUsers: 'Les utilisateurs choisis',
      users: 'Utilisateurs',
      noUser: 'Choisissez au moins un utilisateur.',
      shownToUsers: (count: number) => (count === 1 ? '1 utilisateur' : `${count} utilisateurs`),
      rowsCount: (count: number) => (count === 1 ? '1 rangée' : `${count} rangées`),
      library: 'Aussi une bibliothèque dans les autres applis',
      libraryHelp:
        'On ne peut pas donner aux autres applis un nouveau type de section d’accueil\u202f: la rangée devient aussi une bibliothèque, sans type, qu’elles affichent parmi les bibliothèques de l’utilisateur, avec une rangée de ses derniers titres sur leur accueil.',
      libraryBadge: 'Bibliothèque',
      note: 'Mot pour les utilisateurs',
      noteHelp: (length: number, max: number) =>
        `Affiché sous le nom de la rangée dans le lecteur web et dans la notification, signé de votre nom. ${length}/${max}`,
      notify: 'Prévenir les utilisateurs',
      notifyHelp:
        'Une fois, quand la rangée commence à être affichée à chacun\u202f: sur ses propres cibles de notification, et sur ses applis qui acceptent les messages, maintenant ou à sa prochaine connexion.',
      leavePlayed: 'Retirer les titres qu’ils ont regardés',
      leavePlayedHelp:
        'Un titre commencé ou vu quitte la rangée de cet utilisateur, et sa bibliothèque.',
      toldCount: (told: number, users: number) => `Prévenus\u202f: ${told} sur ${users}`,
      seenCount: (seen: number, users: number) => `Vue par ${seen} sur ${users}`,
      moveLabel: 'Déplacer',
      schedule: 'Calendrier',
      scheduleHelp:
        'Quand la rangée s’affiche, dans le fuseau horaire du serveur. Laissée telle quelle, elle s’affiche tout le temps.',
      startDate: 'Du',
      endDate: 'Au',
      datesHelp: 'Les deux dates sont incluses\u202f; chacune peut rester vide.',
      dateOrder: 'La date de fin ne peut pas précéder la date de début.',
      days: 'Jours',
      daysHelp: 'Aucun choisi\u202f: tous les jours.',
      hours: 'Heures',
      allDay: 'Toute la journée',
      someHours: 'Certaines heures',
      startHour: 'De',
      endHour: 'À',
      hoursHelp:
        'Une fin avant le début passe minuit, et cette nuit appartient au jour où elle commence\u202f: de 22:00 à 02:00 le vendredi se termine le samedi à 02:00.',
      libraryDatesOnly:
        'Une rangée qui est aussi une bibliothèque ne suit que ses dates, pour ne pas apparaître et disparaître d’heure en heure dans les autres applis.',
      scheduled: 'Programmée',
      notShownNow: 'Pas affichée maintenant',
      preview: 'Aperçu en tant que…',
      previewTitle: 'Aperçu en tant qu’utilisateur',
      previewUser: 'Utilisateur',
      previewHelp:
        'Les rangées que le lecteur web de cet utilisateur affiche maintenant sur sa page d’accueil, à leur place, avec son contrôle parental, ses genres bloqués, ses titres masqués, les bibliothèques qui lui sont masquées et les rangées qu’il a désactivées. Les sections propres au lecteur web ne sont pas affichées.',
      previewChoose: 'Choisissez un utilisateur pour voir ses rangées d’accueil.',
      previewLoading: 'Chargement de l’aperçu…',
      previewEmpty: 'Cet utilisateur ne voit aucune rangée d’accueil maintenant.',
    },
    codeSize: (used: number, max: number) =>
      `${used} Ko sur ${max >= 1024 ? `${max / 1024} Mo` : `${max} Ko`}`,
    codeKeys: 'Tab insère des espaces\u202f; appuyez sur Échap puis Tab pour quitter le champ.',
  },
  settingsPage: {
    searchHint: 'Par nom ou par description.',
    noMatch: 'Aucun paramètre ne correspond à cette recherche.',
    sections: {
      variables: 'Variables d’environnement',
    },
    variablesHelp:
      'En lecture seule. Elles sont définies sur le conteneur (environnement Docker, fichier compose ou modèle Unraid) et s’appliquent au démarrage de Polyfin\u202f: modifiez-les là, puis redémarrez le conteneur. Les variables qui réglaient d’autres options sont copiées une fois dans les paramètres, au premier démarrage de cette version, puis ne sont plus lues\u202f: modifiez celles-ci dans les paramètres. Les secrets sont masqués, et l’adresse de la base de données n’affiche que son hôte et son nom.',
    value: 'Valeur utilisée',
    defaultValue: 'Par défaut',
    setValue: 'Définie',
    hidden: 'Masquée',
    empty: 'Vide',
    notRead: 'Non lue par Polyfin',
    searchPlaceholder: 'Chercher un réglage',
    results: (count: number) => (count === 1 ? '1 réglage trouvé' : `${count} réglages trouvés`),
    noMatchHelp: 'Essayez un autre mot, comme le nom d’une variable ou d’un service.',
    variableHint: 'Variable d’environnement',
    ledes: {
      general:
        'Le nom du serveur, sa langue, la connexion des applications et leur découverte du serveur, et la recherche de nouvelles versions.',
      moonfin:
        'Le compagnon que cherchent les applications Moonfin, les réglages dont elles partent et les messages à leurs utilisateurs.',
      playback:
        'Comment Polyfin prépare et lit ce qu’il diffuse, ce qu’il garde des fichiers lus, l’historique de lecture et les langues par défaut.',
      versions:
        'Quelle version d’un film ou d’un épisode passe en premier, et quelles versions sont masquées.',
      content:
        'Passer l’intro, titres similaires, images générées, notes, paroles des chansons, volume égal entre les chansons et seuils de lecture.',
      catalogs: 'Ce que Polyfin lit des catalogues des addons, et à quelle fréquence.',
      security:
        'Addons et importations des utilisateurs, comptes bloqués, appareils inutilisés et proxys inverses.',
      liveTv:
        'La fréquence à laquelle les listes de chaînes IPTV et les guides sont retéléchargés, et la part de chaque chaîne gardée pour la pause et le retour en arrière.',
      diagnostics: 'Le journal détaillé et les variables d’environnement utilisées.',
      notifications:
        'Où Polyfin signale, pour tous les utilisateurs, les nouveaux épisodes, les enregistrements, les lectures et les connexions qui s’arrêtent, ainsi que les problèmes de santé, les nouveaux utilisateurs, les nouvelles versions et les comptes bloqués, et envoie le résumé de la semaine et le bilan du mois et de l’année.',
    },
    groups: {
      skip: 'Passer l’intro et le générique',
      titlePages: 'Fiche des titres',
      images: 'Images',
      releases: 'Sorties des films',
      ratings: 'Notes',
      posters: 'Affiches',
      music: 'Musique',
      thresholds: 'Seuils de lecture',
    },
    leaveTitle: 'Partir sans enregistrer\u202f?',
    leaveBody:
      'Les modifications de cette section ne sont pas encore enregistrées. Elles seront perdues si vous partez.',
    leave: 'Partir sans enregistrer',
    stay: 'Rester',
    variablesEmpty: 'Aucune variable à afficher',
    variablesEmptyHelp: 'Définissez des variables POLYFIN_ sur le conteneur, puis redémarrez-le.',
  },
}

export default settings
