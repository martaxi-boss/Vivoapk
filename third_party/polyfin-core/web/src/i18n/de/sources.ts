import type en from '../en/sources'

const sources: typeof en = {
  sources: {
    title: 'Quellen',
    add: 'Quelle hinzufügen',
    listLabel: 'Quellen',
    listNote: 'Eigene Quellen von Mitgliedern stehen nur ihrem Besitzer zur Verfügung.',
    loading: 'Quellen werden geladen',
    kindFilter: 'Nach Art filtern',
    all: 'Alle',
    kinds: { stremio: 'Stremio', eclipse: 'Eclipse', iptv: 'IPTV', local: 'Ordner' },
    owner: 'Besitzer',
    everyOwner: 'Alle Besitzer',
    server: 'Der Server',
    search: 'Quellen durchsuchen',
    searchPlaceholder: 'Nach Name suchen',
    clearFilters: 'Filter zurücksetzen',
    emptyTitle: 'Noch keine Quelle',
    emptyShared:
      'Füge ein Stremio-Add-on, ein Eclipse-Add-on, eine IPTV-Quelle oder einen lokalen Ordner hinzu: Sie steht allen Benutzern dieses Servers zur Verfügung.',
    emptyMine:
      'Füge ein Stremio-Add-on, ein Eclipse-Add-on oder eine IPTV-Quelle hinzu: Sie steht nur dir zur Verfügung, nach denen des Servers.',
    noMatchTitle: 'Keine passende Quelle',
    noMatch: 'Ändere die Art, den Besitzer oder die Suche.',
    tag: {
      stremio: 'Stremio',
      eclipse: 'Eclipse',
      m3u: 'M3U',
      xtream: 'Xtream',
      hdhomerun: 'HDHomeRun',
      local: 'Ordner',
    },
    kindName: {
      stremio: 'Stremio-Add-on',
      eclipse: 'Eclipse-Add-on',
      m3u: 'M3U-Wiedergabeliste',
      xtream: 'Xtream-Codes-Konto',
      hdhomerun: 'HDHomeRun-Tuner',
      local: 'Lokaler Ordner',
    },
    ownedBy: (name: string) => `Quelle von ${name}`,
    yours: 'Deine eigene Quelle',
    active: 'Aktiv',
    off: 'Aus',
    failed: 'Download fehlgeschlagen',
    channelsShown: (count: string) => `${count} Kanäle angezeigt`,
    notDownloaded: 'Noch nicht heruntergeladen',
    moreActions: (name: string) => `Weitere Aktionen für ${name}`,
    enabled: 'Aktiviert',
    enabledLabel: (name: string) => `Aktiviert: ${name}`,
    forWhom: 'Für wen',
    descriptions: 'Beschreibungen',
    enabledHelp:
      'Wenn du eine Quelle deaktivierst, werden ihre Bibliotheken in Jellyfin-Apps ausgeblendet, ohne verloren zu gehen.',
    order: 'Reihenfolge',
    position: (position: number, count: number) => `${position} von ${count}`,
    orderHelpShared:
      'Beschreibungen, Untertitel und Suchergebnisse folgen dieser Reihenfolge unter den Quellen des Servers; eigene Quellen von Mitgliedern kommen danach.',
    orderHelpMine:
      'Beschreibungen, Untertitel und Suchergebnisse folgen dieser Reihenfolge unter deinen Quellen, nach denen des Servers.',
    versionOrderLink:
      'Die Reihenfolge der Versionen legst du unter Einstellungen › Versionsauswahl fest.',
    problemsTitle: 'Braucht Aufmerksamkeit',
    inOrderTitle: 'In ihrer Reihenfolge',
    moved: (name: string, position: number, count: number) =>
      `${name} wurde auf Position ${position} von ${count} verschoben.`,
    description: 'Beschreibung',
    details: 'Details',
    manifestUrl: 'Manifest-Adresse',
    address: 'Adresse',
    network: 'Netzwerk',
    networks: {
      local: 'Lokal. Was die Quelle angibt, darf auch im lokalen Netzwerk liegen.',
      public:
        'Internet. Was die Quelle im lokalen Netzwerk angibt, wird abgelehnt: Um es zu erlauben, füge sie über ihre Adresse im lokalen Netzwerk hinzu.',
    },
    version: 'Version',
    provides: 'Bietet',
    types: 'Typen',
    catalogs: 'Kataloge',
    catalogCount: (count: number) => (count === 1 ? '1 Katalog' : `${count} Kataloge`),
    lastRefresh: 'Letzte Aktualisierung',
    channels: 'Kanäle',
    notImported: 'Nicht importiert',
    shownOf: (shown: string, total: string) => `${shown} von ${total} angezeigt`,
    vod: 'Filme und Serien',
    vodShort: (movies: string, series: string) => `${movies} Filme und ${series} Serien importiert`,
    lastFetch: 'Letzter Download',
    nextFetch: 'Nächster Download',
    never: 'Nie',
    openSource: 'Quelle öffnen',
    iptvHint:
      'Was importiert wird, Kategorien, Kanäle, Nummern und Fernsehprogramme legst du auf der Seite der Quelle fest.',
    refresh: 'Aktualisieren',
    refreshLabel: (name: string) => `${name} aktualisieren`,
    refreshed: (name: string) => `${name}: Das Manifest wurde erneut heruntergeladen.`,
    refreshedList: (name: string) => `${name}: Die Liste wurde erneut heruntergeladen.`,
    refreshAll: 'Alles aktualisieren',
    refreshAllTitle: (name: string) => `Alles von ${name} aktualisieren?`,
    refreshAllBody:
      'Sein Manifest wird erneut heruntergeladen. Seine Katalogseiten, Beschreibungen und Versionslisten werden erneut abgefragt, sobald sie gebraucht werden, nicht alle auf einmal, und seine Bibliotheken behalten ihre Einstellungen.',
    refreshedAll: (name: string) =>
      `${name}: Das Manifest wurde erneut heruntergeladen, der Rest wird erneut abgefragt, sobald er gebraucht wird.`,
    replace: 'Adresse ersetzen',
    newManifestUrl: 'Neue Manifest-Adresse',
    savedManifest: (shown: string) => `Die aktuelle Adresse, ${shown}, bleibt, bis du sie ersetzt.`,
    replaceHint:
      'Verwende dies, nachdem du das Add-on auf seiner Konfigurationsseite neu eingerichtet hast. Seine Bibliotheken bleiben erhalten, und seine Versionslisten werden vergessen, damit jeder Titel es erneut fragt.',
    replaceSubmit: 'Ersetzen',
    replaced: 'Die Manifest-Adresse wurde ersetzt.',
    configure: 'Konfigurieren',
    configureLabel: (name: string) => `${name} konfigurieren`,
    configureHelp: 'Öffnet seine Konfigurationsseite in einem neuen Tab.',
    configured: 'Nach der Konfiguration',
    configuredHelp:
      'Hat die Konfigurationsseite einen neuen Installationslink gegeben, füge ihn hier ein und ersetze die Adresse; hat sie deine Einstellungen bei sich gespeichert und ist der Link gleich geblieben, wähle „Die Adresse hat sich nicht geändert“, um sein Manifest erneut zu lesen.',
    installLink: 'Neuer Installationslink',
    installLinkHint:
      'Seine Bibliotheken bleiben erhalten, und seine Versionslisten werden vergessen, damit jeder Titel es erneut fragt.',
    addressUnchanged: 'Die Adresse hat sich nicht geändert',
    librariesFollowed: (names: string) =>
      `Bibliotheken, die der neuen Kennung ihres Katalogs gefolgt sind: ${names}.`,
    librariesRemoved: (names: string) => `Mit ihrem Katalog entfernte Bibliotheken: ${names}.`,
    language: 'Sprache der Beschreibungen',
    languageHelp:
      'Lass beim einzigen Metadaten-Add-on des Servers „Keine“ eingestellt, egal welche Sprache seine Konfigurationsseite festlegt: Ein Add-on mit einer Sprache beschreibt Titel nur für die Benutzer, die diese Sprache gewählt haben, es sei denn, kein Add-on mit „Keine“ beschreibt sie. Damit Benutzer Titel in anderen Sprachen lesen können, füge dasselbe Metadaten-Add-on für jede Sprache ein weiteres Mal hinzu, jeweils auf seiner Konfigurationsseite in dieser Sprache eingerichtet, und gib die Sprache nur bei diesen zusätzlichen Kopien hier an: Benutzer, die diese Metadatensprache wählen, sehen dessen Namen, Beschreibungen und Bilder. Ein Add-on mit einer Sprache und ohne eigene Bibliothek beschreibt nur Titel.',
    languageNone: 'Keine',
    languageSaved: (name: string) => `${name}: Die Sprache der Beschreibungen wurde gespeichert.`,
    name: 'Name',
    nameHelp:
      'Der Name, den Polyfin überall für dieses Addon zeigt. Leer lassen, um ihm den Namen aus seinem Manifest zurückzugeben.',
    manifestCalls: (name: string) => `Sein Manifest nennt es „${name}“.`,
    nameSaved: (name: string) => `${name}: Der Name wurde gespeichert.`,
    edit: 'Konto bearbeiten',
    editAddress: 'Adresse bearbeiten',
    saved: 'Quelle gespeichert.',
    remove: 'Entfernen',
    removeTitle: (name: string) => `${name} entfernen?`,
    removeShared:
      'Ihre Bibliotheken verschwinden für alle Benutzer aus den Jellyfin-Apps. Dies kann nicht rückgängig gemacht werden.',
    removeMine:
      'Ihre Bibliotheken verschwinden aus deinen Jellyfin-Apps. Dies kann nicht rückgängig gemacht werden.',
    removal: {
      lead: 'Damit geht auch verloren:',
      homeRows: (count: number, figure: string) =>
        count === 1 ? '1 Startseitenzeile' : `${figure} Startseitenzeilen`,
      libraries: (count: number, figure: string) =>
        count === 1
          ? '1 Bibliothek mit ihrem Namen, Bild und ihren Einstellungen'
          : `${figure} Bibliotheken mit ihren Namen, Bildern und Einstellungen`,
      hiddenLibraries: (count: number, figure: string) =>
        count === 1
          ? 'Das Ausblenden ihrer Bibliotheken für 1 Benutzer (fügst du sie wieder hinzu, sieht er sie)'
          : `Das Ausblenden ihrer Bibliotheken für ${figure} Benutzer (fügst du sie wieder hinzu, sehen sie sie)`,
      recordings: (count: number, figure: string) =>
        count === 1 ? '1 geplante Aufnahme' : `${figure} geplante Aufnahmen`,
    },
    removed: (name: string) => `${name} wurde entfernt.`,
    readOnly: (name: string) =>
      `Dies ist eine eigene Quelle von ${name}. Nur diese Person kann sie ändern, über ihre Seite „Meine Quellen“.`,
    back: 'Quellen',
    backMine: 'Meine Quellen',
    notFoundTitle: 'Quelle nicht gefunden',
    notFound: 'Diese Quelle existiert nicht oder du kannst sie nicht verwalten.',
  },
  sourceAdd: {
    title: 'Quelle hinzufügen',
    kind: 'Art der Quelle',
    kinds: {
      stremio: 'Stremio-Add-on',
      music: 'Eclipse-Add-on',
      iptv: 'IPTV-Quelle',
      tuner: 'HDHomeRun-Tuner',
      local: 'Ordner',
    },
    stremioHelp:
      'Ein Stremio-Add-on liefert Kataloge, Metadaten und Streams. Füge seinen Installationslink ein.',
    musicHelp:
      'Ein Eclipse-Musik-Add-on liefert Musik, Hörbücher oder Podcasts. Füge seine Manifest-Adresse ein.',
    manifestUrl: 'Manifest-Adresse',
    manifestUrlPlaceholder: 'https://…/manifest.json',
    manifestUrlHint:
      'Kopiere den Installationslink von der Konfigurationsseite des Add-ons. Er enthält oft deine Einstellungen oder Schlüssel: Polyfin hält ihn privat und zeigt immer nur eine gekürzte Form an.',
    install: 'Installieren',
    installed: (name: string) => `${name} wurde installiert.`,
    installedNoLibraries: (name: string) =>
      `${name} wurde installiert. Noch keiner seiner Kataloge ist eine Bibliothek: Aktiviere sie unter Inhalte › Bibliotheken.`,
    installedNoLibrariesMine: (name: string) =>
      `${name} wurde installiert. Noch keiner seiner Kataloge ist eine Bibliothek: Aktiviere sie unter Meine Quellen.`,
    installedLibraryLimit: (name: string, limit: number) =>
      `${name} wurde installiert. Der Server hat bereits ${limit} Bibliotheken, so viele, wie Polyfin automatisch anlegt, daher wurde keiner seiner Kataloge zu einer: Aktiviere sie unter Inhalte › Bibliotheken.`,
    installedLibraryLimitSome: (name: string, limit: number) =>
      `${name} wurde installiert. Der Server hat ${limit} Bibliotheken erreicht, so viele, wie Polyfin automatisch anlegt, daher wurden einige seiner Kataloge nicht zu einer: Aktiviere sie unter Inhalte › Bibliotheken. TV-Kataloge zählen nicht mit.`,
    installedLibraryLimitSomeMine: (name: string, limit: number) =>
      `${name} wurde installiert. Du hast ${limit} Bibliotheken erreicht, so viele, wie Polyfin automatisch anlegt, daher wurden einige seiner Kataloge nicht zu einer: Aktiviere sie unter Meine Quellen. TV-Kataloge zählen nicht mit.`,
    installedLibraryLimitMine: (name: string, limit: number) =>
      `${name} wurde installiert. Du hast bereits ${limit} Bibliotheken, so viele, wie Polyfin automatisch anlegt, daher wurde keiner seiner Kataloge zu einer: Aktiviere sie unter Meine Quellen.`,
    installedMyMusic: (name: string) =>
      `${name} wurde installiert. Es hat keine eigenen Kataloge, daher ist seine Bibliothek Meine Musik, die anfangs leer ist: Sie zeigt, was jeder Benutzer hört oder als Favorit markiert. Finde seine Musik über die Suche in den Apps.`,
    iptvHelp:
      'Importiere die Kanäle einer M3U-Wiedergabeliste oder eines Xtream-Codes-Kontos direkt. Sie erscheinen im Live-TV wie ein TV-Katalog, den du unter Bibliotheken anordnen kannst. Die Liste wird in dem Intervall neu heruntergeladen, das unter Einstellungen › Live-TV festgelegt ist.',
    steps: 'Schritte',
    stepAccount: 'Konto',
    stepImport: 'Was importiert wird',
    name: 'Name',
    account: 'Konto',
    m3u: 'M3U-Wiedergabeliste',
    xtream: 'Xtream-Codes-Konto',
    playlistUrl: 'Adresse der Wiedergabeliste',
    playlistUrlHint:
      'Die M3U-Adresse, die dein Anbieter dir gibt. Sie kann deine Zugangsdaten enthalten: Sie wird nie vollständig angezeigt.',
    playlistUrlOrFile: 'Adresse oder Datei der Wiedergabeliste',
    playlistUrlOrFileHint:
      'Die M3U-Adresse, die dein Anbieter dir gibt, oder der Pfad einer Datei auf dem Server, etwa /iptv/custom.m3u oder unter Windows C:\\IPTV\\custom.m3u. Mit Docker muss die Datei in einem eingebundenen Volume liegen, mit ihrem Pfad im Container. Eine Adresse kann deine Zugangsdaten enthalten: Sie wird nie vollständig angezeigt.',
    server: 'Serveradresse',
    serverHint: 'Zum Beispiel https://server:8080, so wie dein Anbieter sie angibt.',
    username: 'Benutzername',
    password: 'Passwort',
    savedAddress: (shown: string) =>
      `Die aktuelle Adresse, ${shown}, kann deine Zugangsdaten enthalten und wird daher nie vollständig angezeigt. Lass das Feld leer, um sie beizubehalten, oder gib eine neue ein, um sie zu ersetzen.`,
    savedServer: (shown: string) =>
      `Der aktuelle Server, ${shown}, wird nie vollständig angezeigt, da die Adresse des Kontos seine Zugangsdaten enthält. Lass das Feld leer, um ihn beizubehalten, oder gib einen neuen ein, um ihn zu ersetzen.`,
    usernameKeepHint:
      'Leer lassen, um den aktuellen Benutzernamen beizubehalten. Er wird nie angezeigt.',
    passwordKeepHint: 'Leer lassen, um das aktuelle Passwort beizubehalten.',
    userAgent: 'User-Agent (optional)',
    userAgentHint:
      'Leer gelassen, werden die Sender angefragt, wie ein Webbrowser sie anfragt. Gib den User-Agent ein, den dein Anbieter verlangt, wenn er nur bestimmte Player bedient: Liste und Sender werden dann damit angefragt. Ein User-Agent, den die Liste einem Sender gibt, hat Vorrang.',
    providerGuide: 'Fernsehprogramm des Anbieters verwenden',
    providerGuideHelp:
      'Xtream-Codes-Server veröffentlichen ein Fernsehprogramm für das Konto: Es füllt das Programm der Kanäle.',
    guideUrl: 'Adresse des Fernsehprogramms (XMLTV, optional)',
    guideUrlHint:
      'Unkomprimierte oder komprimierte XMLTV-Datei. Du kannst sie auch später unter Bibliotheken hinzufügen oder ändern.',
    guideUrlOrFile: 'Adresse oder Datei des Fernsehprogramms (XMLTV, optional)',
    guideUrlOrFileHint:
      'Unkomprimierte oder komprimierte XMLTV-Datei, über ihre Adresse oder ihren Pfad auf dem Server. Du kannst sie auch später unter Bibliotheken hinzufügen oder ändern.',
    next: 'Weiter: Auswählen, was importiert wird',
    back: 'Zurück zum Konto',
    import: 'Importieren',
    added: (name: string, parts: string[]) => `${name} wurde hinzugefügt: ${parts.join(', ')}.`,
    channels: (count: string) => `${count} Kanäle`,
    movies: (count: string) => `${count} Filme`,
    series: (count: string) => `${count} Serien`,
    tunerHelp:
      'Ein HDHomeRun-Tuner in deinem Netzwerk liefert die Kanäle, die er über Antenne oder Kabel empfängt. Sie erscheinen im Live-TV wie die einer IPTV-Quelle, und der Tuner spielt so viele Kanäle gleichzeitig ab, wie er Tuner hat.',
    findTuners: 'Tuner suchen',
    findTunersHelp:
      'Fragt das lokale Netzwerk, welche Tuner vorhanden sind. Das dauert einige Sekunden.',
    finding: 'Lokales Netzwerk wird abgefragt…',
    foundTitle: 'Tuner im Netzwerk',
    tunerCount: (count: number, formatted: string) =>
      count === 1 ? '1 Tuner' : `${formatted} Tuner`,
    addTuner: 'Hinzufügen',
    addTunerLabel: (name: string) => `${name} hinzufügen`,
    tunerAdded: 'Hinzugefügt',
    openTuner: (name: string) => `${name} öffnen`,
    noTuners: 'Kein Tuner hat geantwortet.',
    noTunersHelp:
      'Unter Docker erkennt Polyfin Tuner nur mit Host-Netzwerk (network_mode: host). Du kannst einen Tuner auch über seine Adresse hinzufügen.',
    byAddress: 'Über Adresse hinzufügen',
    tunerAddress: 'Tuner-Adresse',
    tunerAddressHint: 'Seine IP-Adresse, etwa 192.168.1.20, oder seine http://-Adresse.',
    tunerAddressInvalid:
      'Gib die IP-Adresse des Tuners ein, etwa 192.168.1.20, oder seine http://-Adresse.',
    tunerName: 'Name (optional)',
    tunerNameHint: 'Leer gelassen, wird der eigene Name des Tuners verwendet.',
    favoritesOnly: 'Nur die Lieblingskanäle des Tuners',
    favoritesOnlyHelp:
      'Behält die Kanäle, die auf dem Tuner, in seiner App oder auf seiner Webseite als Favoriten markiert sind, und lässt die anderen weg.',
  },
  localFolders: {
    help: {
      container:
        'Ein im Container von Polyfin eingebundener Ordner, Lesezugriff genügt. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons; ein Ordner mit Musik wird zu einer Musikbibliothek. Polyfin läuft als Benutzer 65532, der ihn lesen können muss.',
      computer:
        'Ein Ordner auf dem Computer, auf dem Polyfin läuft, oder auf einem Laufwerk oder einer Freigabe, die er erreicht, Lesezugriff genügt. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons; ein Ordner mit Musik wird zu einer Musikbibliothek. Das Konto, unter dem Polyfin läuft, muss ihn lesen können.',
    },
    location: 'Ort',
    locations: {
      local: 'Lokaler Ordner',
      smb: 'SMB-Freigabe',
      webdav: 'WebDAV-Ordner',
      s3: 'S3-Bucket',
      sftp: 'SFTP-Ordner',
      rclone: 'rclone-Remote',
    },
    shareHelp: {
      smb: 'Ein Ordner, den ein NAS oder ein anderer Computer über SMB (Windows-Dateifreigabe) freigibt und den Polyfin selbst liest, ohne ihn einzubinden. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons; ein Ordner mit Musik wird zu einer Musikbibliothek.',
      webdav:
        'Ein Ordner, den ein Server über WebDAV freigibt und den Polyfin selbst liest, ohne ihn einzubinden. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons; ein Ordner mit Musik wird zu einer Musikbibliothek.',
      s3: 'Ein Präfix eines Buckets in S3-kompatiblem Speicher, den Polyfin selbst liest, ohne ihn einzubinden. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons, gelesen über den Cache der gerade gelesenen Dateien; ein Ordner mit Musik wird zu einer Musikbibliothek.',
      sftp: 'Ein Ordner auf einem über SSH erreichbaren Server, den Polyfin selbst liest, ohne ihn einzubinden. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons, gelesen über den Cache der gerade gelesenen Dateien; ein Ordner mit Musik wird zu einer Musikbibliothek.',
      rclone:
        'Ein Ordner auf einem der Speicher, die rclone erreicht, gelesen über eine rclone-Instanz, die rclone rcd --rc-serve ausführt, etwa ein Container neben Polyfin. Seine Videos werden anhand ihrer Namen Titeln zugeordnet und als Versionen dieser Titel abgespielt, neben den Streams der Add-ons, gelesen über den Cache der gerade gelesenen Dateien; ein Ordner mit Musik wird zu einer Musikbibliothek.',
    },
    address: 'Adresse',
    addressHint: {
      smb: 'smb://, dann der Server, die Freigabe und gegebenenfalls der Ordner darin. Füge :port nach dem Server hinzu, wenn ein anderer Port als 445 verwendet wird.',
      webdav:
        'Die WebDAV-Adresse des Ordners. Nimm lieber https://, da http:// das Passwort unverschlüsselt sendet.',
      s3: 's3://, dann der Bucket und gegebenenfalls das Präfix darin. Seine Objekte werden nach / als Ordner aufgelistet.',
      sftp: 'sftp://, dann der Server und der vollständige Pfad des Ordners darauf. Füge :port nach dem Server hinzu, wenn ein anderer Port als 22 verwendet wird.',
      rclone: '',
    },
    addressPlaceholder: {
      smb: 'smb://nas.local/media/filme',
      webdav: 'https://nas.local/dav/filme',
      s3: 's3://media/filme',
      sftp: 'sftp://nas.local/srv/media/filme',
      rclone: '',
    },
    user: 'Benutzer',
    userHint: {
      smb: 'Leer für eine Freigabe, die für Gäste offen ist. DOMÄNE\\benutzer für ein Domänenkonto.',
      webdav: 'Leer für einen Ordner, der für alle offen ist.',
      s3: 'Beide leer für einen Bucket, den alle lesen dürfen.',
      sftp: 'Das Konto, mit dem sich Polyfin anmeldet.',
      rclone:
        'Der Benutzer der Fernsteuerung von rclone (--rc-user), leer, wenn keiner festgelegt ist.',
    },
    password: 'Passwort',
    passwordHint: 'Polyfin zeigt es nie wieder an.',
    sftpPasswordHint:
      'Leer, wenn die Anmeldung mit dem privaten Schlüssel erfolgt. Polyfin zeigt es nie wieder an.',
    accessKey: 'Zugriffsschlüssel',
    secretKey: 'Geheimer Schlüssel',
    endpoint: 'Endpunkt',
    endpointHint:
      'Die Adresse des S3-Dienstes des Speichers. Polyfin nennt den Bucket im Pfad, wie es jeder S3-kompatible Speicher akzeptiert, außer bei den Endpunkten von Amazon selbst.',
    region: 'Region',
    regionHint: 'Leer für us-east-1, was die meisten S3-kompatiblen Speicher akzeptieren.',
    privateKey: 'Privater Schlüssel',
    privateKeyHint:
      'Ein privater OpenSSH- oder PEM-Schlüssel, anstelle des Passworts oder zusätzlich dazu. Polyfin zeigt ihn nie wieder an.',
    privateKeySaved: 'Ein Schlüssel ist gespeichert. Füge einen anderen ein, um ihn zu ersetzen.',
    privateKeyNotSent:
      'Der gespeicherte Schlüssel wird nicht an einen anderen Server gesendet: Füge ihn erneut ein, sonst wird er beim Speichern entfernt.',
    secretNotSent:
      'Der gespeicherte Wert wird nicht an einen anderen Server gesendet: Gib ihn erneut ein, sonst wird er beim Speichern entfernt.',
    privateKeyRemove: 'Gespeicherten Schlüssel entfernen',
    passphrase: 'Passphrase',
    passphraseHint: 'Nur für einen privaten Schlüssel, der eine hat.',
    hostKey: 'Hostschlüssel',
    hostKeyHint:
      'Wird bei der ersten Verbindung gespeichert. Polyfin lehnt den Server ab, wenn er einen anderen anbietet.',
    hostKeyNone: 'Wird bei der ersten Verbindung gespeichert',
    hostKeyForgotten: 'Wird bei der nächsten Verbindung zum Akzeptieren angezeigt',
    hostKeyOffered: (fingerprint: string) =>
      `Der Server bietet jetzt einen anderen Hostschlüssel an, ${fingerprint}, und Polyfin lehnt ihn ab. Akzeptiere ihn nur, wenn der Server neu installiert oder sein Schlüssel absichtlich geändert wurde.`,
    acceptHostKey: 'Neuen Schlüssel akzeptieren',
    hostKeyAccepted: 'Der neue Hostschlüssel wurde akzeptiert. Polyfin scannt den Ordner erneut.',
    rcloneInstance: 'rclone-Adresse',
    rcloneInstanceHint:
      'Wo rclone rcd --rc-serve antwortet, erreichbar über http://, etwa http://rclone:5572 für einen Container neben Polyfin.',
    rcloneRemote: 'Remote',
    rcloneRemoteHint: 'Eines der Remotes aus der Konfiguration von rclone.',
    listRemotes: 'Remotes auflisten',
    remotesListed: (count: number, figure: string) =>
      count === 1 ? 'rclone hat ein Remote.' : `rclone hat ${figure} Remotes.`,
    noRemotes: 'rclone hat kein Remote in seiner Konfiguration.',
    remotesFailed: {
      unreachable: 'rclone antwortet unter dieser Adresse nicht.',
      refused: 'rclone lehnt diesen Benutzer oder dieses Passwort ab.',
    } as Record<string, string>,
    rcloneFolder: 'Pfad im Remote',
    rcloneFolderHint:
      'Der Ordner des Remotes, der gelesen wird. Leer lassen für das Stammverzeichnis.',
    pollMinutes: 'Intervall der Änderungssuche (Minuten, 0 = nur bei Scans)',
    pollMinutesHint: {
      s3: 'Die Ordner des Buckets werden in diesem Abstand erneut aufgelistet, um hinzugefügte und entfernte Dateien zu finden. Anbieter können jede Auflistung berechnen. Standardmäßig 30.',
      sftp: 'Der Ordner und seine Unterordner werden in diesem Abstand erneut aufgelistet, um hinzugefügte und entfernte Dateien zu finden. Standardmäßig 2.',
      rclone:
        'Die Ordner des Remotes werden in diesem Abstand erneut aufgelistet, um hinzugefügte und entfernte Dateien zu finden. Standardmäßig 2.',
    },
    name: 'Name',
    nameHint: 'Der Name seiner Bibliothek in Jellyfin-Apps.',
    path: { container: 'Pfad im Container', computer: 'Pfad' },
    pathHint: {
      container:
        'Wo der Ordner im Container von Polyfin eingebunden ist, nicht sein Pfad auf dem Host.',
      linux: 'Der vollständige Pfad des Ordners auf dem Computer, auf dem Polyfin läuft.',
      macos:
        'Der vollständige Pfad des Ordners auf dem Mac, auf dem Polyfin läuft. Ordner auf externen Laufwerken liegen unter /Volumes.',
      windows:
        'Der vollständige Pfad des Ordners auf dem PC, auf dem Polyfin läuft: auf einem Laufwerk, etwa D:\\Movies, oder auf einer Freigabe, etwa \\\\nas\\media\\Movies.',
    },
    pathPlaceholder: {
      container: '/media/movies',
      linux: '/srv/media/movies',
      macos: '/Users/me/Movies',
      windows: 'D:\\Movies',
    },
    kind: 'Inhalt',
    kinds: { movies: 'Filme', shows: 'Serien', music: 'Musik', homevideos: 'Heimvideos' },
    kindHelp: {
      movies:
        'Eine Datei pro Film, einzeln oder in einem eigenen Ordner, benannt nach dem Film und seinem Erscheinungsjahr.',
      shows: 'Ein Ordner pro Serie, mit Staffel und Folge im Namen jeder Datei, etwa S01E02.',
      music:
        'Audiodateien werden anhand ihrer Tags gelesen, sonst anhand ihrer Namen, etwa Artist/Album/01 Title.flac, und zu Alben und Interpreten gruppiert.',
      homevideos:
        'Jedes Video ist ein eigener Titel, benannt nach seiner Datei oder nach seinem Ordner, wenn es allein darin liegt, und datiert nach seiner NFO-Datei, seiner Aufnahme oder der Datei. Es wird kein Metadaten-Add-on abgefragt.',
    },
    kindNouns: { movies: 'Filme', shows: 'Serien', music: 'Musik', homevideos: 'Heimvideos' },
    changeKind: 'Ändern',
    changeKindTitle: (name: string) => `Inhalt von ${name} ändern?`,
    changeKindScan: (from: string, to: string) =>
      `Er enthält ${from}, künftig wird er ${to} enthalten. Der Ordner und seine Bibliothek behalten ihre Kennungen, ihre Adresse und ihre Einstellungen, und Polyfin scannt ihn im Hintergrund erneut als ${to}.`,
    changeKindFollows:
      'Was Benutzer mit jedem Video gemacht haben (Gesehen-Status, Fortsetzungspunkt und Favorit), geht auf seinen neuen Titel über: Gesehen-Markierungen und Favoriten werden übernommen und bleiben auch beim bisherigen Titel erhalten. Der Fortsetzungspunkt wandert mit der Datei, der bisherige Titel verliert ihn.',
    changeKindNothing:
      'Nichts wird übernommen: Songs und Videos sind andere Dateien. Was Benutzer mit seinen Titeln gemacht haben, bleibt bei diesen und wird nicht mehr angezeigt.',
    changeKindBack:
      'Seine Heimvideos werden 30 Tage lang gemerkt: Enthält er innerhalb dieser Zeit wieder Heimvideos, führt er sie als dieselben Titel auf, samt dem, was Benutzer mit ihnen gemacht haben.',
    linksDropped: (count: number, figure: string) =>
      count === 1
        ? 'die manuell erstellte Zuordnung'
        : `die ${figure} manuell erstellten Zuordnungen`,
    episodesDropped: (count: number, figure: string) =>
      count === 1
        ? 'die dem Titel einer Disc zugewiesenen Folgen'
        : `die ${figure} Disc-Titeln zugewiesenen Folgen`,
    changeKindDrops: (parts: string[]) =>
      `Entfernt, da für den bisherigen Inhalt erstellt: ${parts.join(' und ')}.`,
    useArtwork: 'Eigenes Bildmaterial verwenden',
    useArtworkHelp:
      'Poster, Hintergründe und Logos neben den Dateien, etwa poster.jpg oder Movie (2001)-fanart.jpg, werden für ihre Titel anstelle derer der Metadaten-Add-ons angezeigt, und Bilder von Folgen anstelle ihrer Standbilder. Aus: Die der Add-ons werden angezeigt.',
    readExtras: 'Extras und Theme-Medien einlesen',
    readExtrasHelp:
      'Extras, lokale Trailer und Titelmusik neben den Titeln, benannt wie bei Jellyfin, etwa Extras/Making of.mkv, Movie (2001)-trailer.mkv oder theme.mp3, erscheinen im Bonusmaterial ihrer Titel, werden über die Schaltfläche „Trailer“ abgespielt oder laufen im Hintergrund ihrer Seiten. Aus: Der nächste Scan lässt sie aus.',
    followLinks: 'Links aus dem Ordner heraus folgen',
    followLinksHelp:
      'Symbolische Links auf Dateien und Ordner an anderer Stelle des Servers, wie sie Download-Manager zu einem eingebundenen Laufwerk anlegen, werden als Dateien dieses Ordners gelesen und für seine Nutzer abgespielt. Einem Link in einen anderen Ordner des Servers wird nur gefolgt, wenn jeder Nutzer dieses Ordners auch jenen nutzt. Aus: Nur Links auf Dateien dieses Ordners wird gefolgt.',
    add: 'Ordner hinzufügen',
    added: (name: string) => `${name} wurde hinzugefügt. Der erste Scan hat begonnen.`,
    edit: 'Ordner bearbeiten',
    save: 'Speichern',
    cancel: 'Abbrechen',
    saved: 'Ordner gespeichert.',
    movedHint:
      'Bei einem neuen Pfad werden die im bisherigen gefundenen Dateien vergessen, einschließlich Zuordnungen.',
    movedShareHint:
      'Bei einer neuen Adresse werden die in der bisherigen gefundenen Dateien vergessen, einschließlich Zuordnungen.',
    scan: 'Jetzt scannen',
    scanLabel: (name: string) => `${name} jetzt scannen`,
    scanStarted: (name: string) => `${name}: Der Scan hat begonnen.`,
    scanning: 'Wird gescannt',
    unreadable: 'Nicht lesbar',
    figuresTitle: 'Dateien',
    files: 'Videodateien',
    matched: 'Einem Titel zugeordnet',
    unmatched: 'Nicht zugeordnet',
    extras: 'Extras',
    tracks: 'Titel',
    albums: 'Alben',
    artists: 'Interpreten',
    gained: 'Mit Lautstärkeausgleich',
    measured: 'Gemessen',
    leftOut: 'Ausgelassen',
    videos: 'Videos',
    datedBy: {
      nfo: 'Datiert durch eine NFO-Datei',
      created: 'Datiert durch die Aufnahme',
      file: 'Datiert durch die Datei',
    },
    matchedBy: (parts: string[]) => `Zugeordnet: ${parts.join(', ')}.`,
    matchMethods: {
      name: (count: string) => `${count} über eine Kennung im Namen`,
      nfo: (count: string) => `${count} über eine NFO-Datei`,
      search: (count: string) => `${count} über eine Suche`,
      year: (count: string) => `${count} über eine Suche, ein Jahr abweichend`,
      numerals: (count: string) => `${count} über eine Suche, Zahlen gleich gelesen`,
      yearNumerals: (count: string) =>
        `${count} über eine Suche, ein Jahr abweichend und Zahlen gleich gelesen`,
      link: (count: string) => `${count} manuell`,
      tmdb: (count: string) =>
        `${count} über eine TMDB-Suche, da die Suchen der Metadaten-Add-ons fehlgeschlagen sind`,
    },
    holds: 'Inhalt',
    lastScan: 'Letzter Scan',
    lastAttempt: 'Letzter Versuch',
    never: 'Noch nicht',
    errorTitle: 'Polyfin kann diesen Ordner nicht lesen',
    errorTitleShare: 'Polyfin kann diese Freigabe nicht lesen',
    errors: {
      missing:
        'Der Pfad existiert dort nicht, wo Polyfin läuft: Prüfe, ob der Ordner (oder das Laufwerk bzw. die Freigabe, auf der er liegt) vorhanden ist und unter Docker im Container eingebunden ist.',
      unreadable:
        'Der Ordner existiert, aber Polyfin kann seinen Inhalt nicht auflisten: Gib dem Konto, unter dem Polyfin läuft (unter Docker Benutzer 65532), das Recht, ihn zu lesen und seine Ordner zu öffnen.',
      not_folder: 'Dieser Pfad ist eine Datei, kein Ordner.',
      too_deep:
        'Die Ordner, zu denen die Links des Ordners führen, sind mehr als 32 Ebenen tief verschachtelt, und Polyfin hat dort aufgehört. Lass die Links auf die Ordner zeigen, die die Dateien enthalten, oder schalte Links aus dem Ordner heraus folgen aus.',
      too_many_folders:
        'Über seine Links enthält der Ordner mehr als 1.000.000 Ordner, mehr als Polyfin in einem Scan liest. Lass die Links auf die Ordner zeigen, die die Dateien enthalten, oder füge Teile davon als getrennte Ordner hinzu.',
      too_many_files:
        'Über seine Links enthält der Ordner mehr als 4.000.000 Dateien, mehr als Polyfin in einem Scan liest. Lass die Links auf die Ordner zeigen, die die Dateien enthalten, oder füge Teile davon als getrennte Ordner hinzu.',
    } as Record<string, string>,
    shareErrors: {
      missing: 'Die Freigabe oder der Ordner darin existiert nicht: Prüfe die Adresse.',
      unreadable:
        'Der Benutzer der Freigabe darf diesen Ordner nicht auflisten: Prüfe seine Berechtigungen auf dem Server.',
      not_folder: 'Diese Adresse ist eine Datei, kein Ordner.',
      unreachable:
        'Polyfin kann die Freigabe nicht erreichen: Prüfe, ob der Server eingeschaltet ist, sowie Server und Port in der Adresse.',
      refused:
        'Die Freigabe lehnt den Benutzer oder das Passwort ab: Prüfe beides und gib es erneut ein.',
      host_key_changed:
        'Der SFTP-Server bietet einen anderen Hostschlüssel an als den, der bei der ersten Verbindung gespeichert wurde, und Polyfin lehnt ihn ab. Wenn die Änderung erwartet ist, akzeptiere den neuen Schlüssel unter „Ordner bearbeiten“.',
      too_deep:
        'Die Ordner der Freigabe sind mehr als 32 Ebenen tief verschachtelt, und Polyfin hat dort aufgehört. Ein Link auf dem Server, der zu einem Ordner über ihm zurückführt, erzeugt solche Ordner: Entferne ihn oder füge einen Ordner der Freigabe hinzu, der ihn nicht enthält.',
      too_many_folders:
        'Die Freigabe enthält mehr als 1.000.000 Ordner, mehr als Polyfin in einem Scan liest. Füge Teile davon als getrennte Ordner hinzu.',
      too_many_files:
        'Die Freigabe enthält mehr als 4.000.000 Dateien, mehr als Polyfin in einem Scan liest. Füge Teile davon als getrennte Ordner hinzu.',
      listing_too_large:
        'Ein Ordner der Freigabe listet mehr auf, als Polyfin von einem Ordner liest: mehr als 500.000 Einträge, einen Namen von mehr als 1.024 Bytes oder eine zu große Antwort des Servers. Das Serverprotokoll nennt, welches dieser Limits erreicht wurde und in welchem Ordner.',
      too_slow:
        'Ein Scan der Freigabe dauerte länger als 12 Stunden, und Polyfin hat ihn angehalten. Was er gelesen hat, bleibt, und der nächste Scan macht dort weiter. Ist die Freigabe bei jedem Scan so langsam, prüfe den Server und das Netzwerk, oder füge Teile davon als getrennte Ordner hinzu.',
    } as Record<string, string>,
    keptNote:
      'Die bisher gefundenen Dateien bleiben in der Bibliothek, bis der Ordner wieder gelesen werden kann.',
    unmatchedTitle: 'Nicht zugeordnete Dateien',
    unmatchedHelp:
      'Für diese Dateien wurde kein Titel gefunden. Benenne sie mit Titel und Jahr um oder füge eine NFO-Datei mit der Kennung des Titels hinzu und scanne dann; oder verknüpfe sie mit der IMDb-Kennung aus der IMDb-Adresse des Titels (tt gefolgt von Ziffern). Eine Verknüpfung bleibt bei erneuten Scans erhalten; in einem Serienordner gilt sie für die ganze Serie, bei einer Blu-ray-Disc oder DVD für die ganze Disc oder für einen Film einer Disc, die mehrere enthält. Die Titel einer Serien-Disc erhalten ihre Folge so, wie ein Dateiname sie angibt, etwa S01E05 oder S01E05-E06 für zwei; die für eine Disc vorgeschlagenen Folgen schließen an die der vorherigen Discs der Staffel an.',
    noUnmatched: 'Jede Datei ist einem Titel zugeordnet.',
    leftOutTitle: 'Ausgelassene Titel',
    leftOutHelp:
      'Weder die Tags noch die Namen dieser Dateien ergeben einen Titel oder ein Album. Versieh sie mit Tags oder verschiebe sie in einen Ordner Künstler/Album und scanne dann.',
    noLeftOut: 'Jeder Titel gehört zu einem Album.',
    shownOf: (shown: string, total: string) => `${shown} von ${total} angezeigt.`,
    reasons: {
      unreadable_name: 'Der Name ergibt keinen Titel oder keine Folgennummer',
      disc_title: 'Ein weiterer Film der Disc: Verknüpfe ihn mit seinem Titel',
      disc_episode: 'Ein Titel einer Serien-Disc: Gib seine Folge an',
      lone_extra:
        'Ein Extra ohne zugehörigen Titel daneben: Verknüpfe es, um es zu einem Titel zu machen',
      no_season:
        'Der Name nennt eine Folgennummer, aber keine Staffel: Lege die Datei in den Ordner ihrer Staffel, etwa Season 02, oder benenne sie mit ihrer Staffel, etwa S02E05',
      air_date:
        'Der Name nennt ein Ausstrahlungsdatum, das Polyfin nicht liest: Benenne die Datei mit Staffel und Nummer des Katalogs, etwa S02E05',
      no_episode_number:
        'Der Name nennt keine Folgennummer: Benenne die Datei mit Staffel und Nummer des Katalogs, etwa S02E05',
      not_found: 'Die Metadaten-Add-ons kennen keinen Titel mit diesem Namen',
      no_search: 'Kein Add-on des Servers beschreibt und sucht Titel dieser Art',
      ambiguous: 'Mehrere Titel haben diesen Namen: Ergänze das Jahr oder verknüpfe ihn',
      other_year: 'Titel mit diesem Namen stammen aus anderen Jahren',
      search_failed: 'Die Metadaten-Add-ons konnten nicht durchsucht werden',
      no_title: 'Tags und Name ergeben keinen Titel',
      no_album: 'Tags und Ordner ergeben kein Album',
    } as Record<string, string>,
    searchFailedBy: (addon: string, failure: string) =>
      failure === ''
        ? `Die Suche von ${addon} ist fehlgeschlagen`
        : `Die Suche ist fehlgeschlagen: ${addon} ${failure}`,
    searchFailures: {
      unreachable: 'war nicht erreichbar',
      timeout: 'hat nicht rechtzeitig geantwortet',
      private_network: 'befindet sich in einem lokalen Netzwerk',
      rate_limited: 'hat um Verlangsamung gebeten (zu viele Anfragen)',
      server_error: 'hat mit einem Serverfehler geantwortet',
      http_error: 'hat die Anfrage abgelehnt',
      invalid_response: 'hat eine Antwort gesendet, die Polyfin nicht lesen kann',
    } as Record<string, string>,
    noSearchTitle: (count: number, figure: string) =>
      count === 1
        ? 'Kein Add-on kann den Titel von 1 Datei suchen'
        : `Kein Add-on kann die Titel von ${figure} Dateien suchen`,
    noSearchHelp:
      'Die Zuordnung braucht ein Add-on des Servers unter Inhalte › Quellen, das diese Titel beschreibt und einen Suchkatalog hat. Die eigenen Add-ons der Benutzer unter „Meine Quellen“ zählen nicht. Scanne den Ordner, sobald eines hinzugefügt ist.',
    absoluteTitle: (count: number, figure: string) =>
      count === 1
        ? '1 Datei ist über ihre absolute Folgennummer zugeordnet'
        : `${figure} Dateien sind über ihre absolute Folgennummer zugeordnet`,
    absoluteHelp:
      'Benannt wie „Show - 41“, sind sie Versionen der 41. Folge, die das Metadaten-Addon ihrer Serie aufführt, ohne Specials, mit deren Staffel und Nummer.',
    searchFailedTitle: (count: number, figure: string) =>
      count === 1
        ? 'Der Titel von 1 Datei konnte nicht gesucht werden'
        : `Die Titel von ${figure} Dateien konnten nicht gesucht werden`,
    searchRetry: (at: string) =>
      `Polyfin sucht von selbst erneut, als Nächstes am ${at}, dann seltener, solange die Suche fehlschlägt, und bei jedem Scan.`,
    searchIdentifier: (shows: boolean) =>
      shows
        ? 'Um eine Serie ohne Suche zuzuordnen, ergänze ihre IMDb-Kennung im Namen ihres Ordners, etwa „Serie (2010) [imdbid-tt0123456]“, und scanne dann.'
        : 'Um einen Film ohne Suche zuzuordnen, ergänze seine IMDb-Kennung im Namen seiner Datei oder seines eigenen Ordners, etwa „Film (2010) [imdbid-tt0123456]“, und scanne dann.',
    searchHelp:
      'Die Zuordnung braucht ein Server-Add-on, das diese Titel beschreibt und einen Suchkatalog hat. Schlagen seine Suchen weiter fehl, prüfe es unter System › Systemzustand oder ordne die Dateien unten von Hand zu.',
    read: (title: string) => `Gelesen als „${title}“`,
    showFolder: (unit: string) => `Serienordner: ${unit}`,
    discTitle: (disc: string, title: number) => `${disc} · Titel ${title}`,
    disc: {
      bluray: (unit: string) => `Blu-ray-Disc: ${unit}`,
      dvd: (unit: string) => `DVD: ${unit}`,
      bluray_image: (unit: string) => `Blu-ray-Image: ${unit}`,
      dvd_image: (unit: string) => `DVD-Image: ${unit}`,
    },
    minutes: (minutes: number) => `${minutes} min`,
    episodeLabel: (title: string) => `Folge von ${title}`,
    episodePlaceholder: 'S01E01',
    giveEpisode: 'Speichern',
    episodesGiven: (count: number) =>
      count === 1 ? 'Der Titel ist nummeriert.' : `${count} Titel sind nummeriert.`,
    suggestion: (disc: string, first: string, last: string) =>
      first === last
        ? `Vorschlag für ${disc}: ${first}`
        : `Vorschlag für ${disc}: ${first} bis ${last}`,
    confirmSuggestion: 'Diese Folgen verwenden',
    imdbId: 'IMDb-Kennung',
    imdbPlaceholder: 'tt0000000',
    link: 'Verknüpfen',
    linkLabel: (path: string) => `IMDb-Kennung für ${path}`,
    linked: (unit: string, id: string) => `${unit} ist mit ${id} verknüpft.`,
    findTitle: 'Titel suchen',
    searchLabel: (path: string) => `Titelsuche für ${path}`,
    searchQuery: 'Titel',
    searchYear: 'Jahr',
    search: 'Suchen',
    searching: 'Metadaten-Add-ons werden durchsucht…',
    noTitles:
      'Die Metadaten-Add-ons haben keinen Titel mit diesem Namen und einer IMDb-Kennung gefunden. Ändere die Suche oder gib die Kennung ein.',
    titlesFound: (query: string) => `Gefundene Titel für „${query}“`,
    titleKinds: { movie: 'Film', show: 'Serie' },
    pickTitle: (name: string, details: string) => `Mit ${name} verknüpfen, ${details}`,
    unlistedTitle: (count: number, figure: string) =>
      count === 1
        ? '1 Folge gibt es nur in den Dateien'
        : `${figure} Folgen gibt es nur in den Dateien`,
    unlistedHelp:
      'Das Metadaten-Addon, das ihre Serien beschreibt, führt sie nicht auf, etwa weil es Staffeln oder Specials anders nummeriert. Sie werden trotzdem aufgeführt, nach ihren Dateien benannt, und lassen sich abspielen. Ihre Serien und Nummern stehen unter Folgen nur in den Dateien.',
    skippedLinksTitle: (count: number, figure: string, parts: string[]) =>
      `${count === 1 ? 'Der letzte Scan hat 1 symbolischen Link übersprungen' : `Der letzte Scan hat ${figure} symbolische Links übersprungen`}: ${parts.join('; ')}`,
    skippedLinks: {
      out: (figure: string) => `${figure} aus dem Ordner heraus`,
      fenced: (figure: string) =>
        `${figure} in einen Ordner, den manche seiner Nutzer nicht nutzen`,
      broken: (figure: string) =>
        `${figure} ins Leere, im Kreis oder zurück zu einem schon gelesenen Ordner`,
      unreadable: (figure: string) => `${figure} zu etwas, das Polyfin nicht lesen kann`,
    },
    skippedLinksOutHelp:
      'Um die Dateien zu lesen, zu denen sie führen, schalte Links aus dem Ordner heraus folgen unter Ordner bearbeiten ein.',
    skippedLinksUnreadableHelp:
      'Gib dem Konto, unter dem Polyfin läuft (unter Docker Benutzer 65532), das Recht, zu lesen, wohin sie führen. Was über sie gefunden wurde, bleibt so lange erhalten.',
    unlistedListTitle: 'Folgen nur in den Dateien',
    unlistedListHelp:
      'Eine Datei wird nur dann eine Version einer Folge des Katalogs, wenn ihre Staffel und Folgennummer die des Katalogs sind. Diese Dateien sind anders nummeriert, daher ist jede eine eigene Folge neben denen des Katalogs. Benenne sie mit den Nummern des Katalogs um und scanne dann. Oder wähle, wie die Dateien der Serie nummeriert sind: Sie werden dann ohne Umbenennen Versionen der Folgen des Katalogs.',
    unlistedSeason: (season: number) => (season === 0 ? 'Specials' : `Staffel ${season}`),
    unlistedFiles: (episodes: string) => `In den Dateien: ${episodes}`,
    unlistedCatalog: (episodes: string) => `Im Katalog: ${episodes}`,
    unlistedCatalogNoSeason: (season: number, range: string) =>
      `Der Katalog hat ${season === 0 ? 'keine Specials' : `keine Staffel ${season}`}: ${range}`,
    unlistedCatalogRange: (first: string, last: string) => `er führt ${first} bis ${last}`,
    unlistedCatalogEmpty: 'er führt keine Folgen',
    unlistedNotDescribed:
      'Die Nummern des Katalogs erscheinen, sobald eine App die Serie wieder öffnet',
    numberingTitle: 'Nummerierung der Dateien von Serien',
    numberingHelp:
      'Eine Datei ist eine Version der Folge des Katalogs mit ihrer Staffel und Nummer. Sind die Dateien einer Serie anders nummeriert, wähle wie: Polyfin ordnet sie den Folgen des Katalogs zu, ohne sie umzubenennen, und Gesehen-Markierungen, Fortsetzungspunkte und Favoriten folgen ihnen. Eine Datei, die die Nummerierung nicht zuordnen kann, bleibt eine eigene Folge, mit dem Grund.',
    numberingLabel: (name: string) => `Wie die Dateien von ${name} nummeriert sind`,
    numberings: {
      catalog: 'Wie der Katalog',
      per_season: 'Pro Staffel',
      continuing: 'Fortlaufend ab Staffel 1',
      absolute: 'Absolut',
      order: 'Eine Folgenreihenfolge',
    },
    numberingHints: {
      catalog: 'S02E05 ist S02E05 des Katalogs.',
      per_season:
        'Jede Staffel beginnt bei 1: S02E01 ist die erste Folge, die der Katalog in Staffel 2 aufführt.',
      continuing:
        'Die Nummern laufen über die Staffeln weiter: Nach 12 Folgen in Staffel 1 ist S02E13 S02E01 des Katalogs.',
      absolute:
        'Jede Nummer ist die Stelle der Folge unter allen Folgen der Serie, ohne Specials: E41 ist die 41.',
      order:
        'Die Dateien folgen einer der TMDB-Folgengruppen der Serie, etwa ihrer DVD-Reihenfolge.',
    },
    numberingGroupLabel: (name: string) =>
      `Die Folgenreihenfolge, der die Dateien von ${name} folgen`,
    numberingGroupPlaceholder: 'Folgenreihenfolge wählen',
    numberingLookup: {
      no_key:
        'Füge zuerst unter Einstellungen › Inhalte einen TMDB-Schlüssel hinzu: Die Folgenreihenfolgen kommen von TMDB.',
      unknown:
        'TMDB kennt diese Serie nicht, oder kein Metadaten-Addon des Servers beschreibt sie.',
      failed:
        'TMDB war nicht erreichbar, um die Folgenreihenfolgen der Serie aufzulisten. Versuche es gleich noch einmal.',
      none: 'TMDB gibt für diese Serie keine Folgenreihenfolge an.',
    },
    numberingSaved: (name: string) => `Die Dateien von ${name} sind neu nummeriert`,
    numberingFileCount: (files: number) => (files === 1 ? '1 Datei' : `${files} Dateien`),
    numberingMapped: (mapped: number, files: number) =>
      `${mapped} von ${files} Dateien den Folgen des Katalogs zugeordnet`,
    unmappedReasons: {
      no_catalog: 'Kein Metadaten-Addon des Servers beschreibt die Serie',
      outside_season: 'Die Staffel des Katalogs hat an dieser Stelle keine Folge',
      beyond_catalog: 'Der Katalog führt weniger Folgen auf als diese Nummer',
      not_in_order: 'Die Folgenreihenfolge hat an dieser Stelle keine Folge',
      not_listed: 'Der Katalog führt die Folge der Reihenfolge an dieser Stelle nicht auf',
      no_order: 'TMDB kann die Folgenreihenfolge gerade nicht angeben',
    } as Record<string, string>,
    unmappedListed: (listed: string) => `Als eigene Folge aufgeführt, ${listed}`,
    linkNotDescribedShow:
      'Kein Metadaten-Addon des Servers beschreibt diese Kennung als Serie. Prüfen Sie, dass es die der Serie ist, nicht die einer Folge.',
    linkNotDescribedMovie:
      'Kein Metadaten-Addon des Servers beschreibt diese Kennung als Film. Prüfen Sie, dass es die des Films ist.',
    linksTitle: 'Manuell verknüpft',
    unlink: 'Verknüpfung entfernen',
    unlinkLabel: (unit: string) => `Verknüpfung von ${unit} entfernen`,
    unlinked: (unit: string) =>
      `Die Verknüpfung von ${unit} wurde entfernt: Die Zuordnung erfolgt wieder anhand des Namens oder der NFO-Datei.`,
    removeEpisodeLabel: (title: string) => `Folge von ${title} entfernen`,
    episodeRemoved: (title: string) =>
      `Die Folge von ${title} wurde entfernt: Sie wird über den Namen der Disc nummeriert oder erneut vorgeschlagen.`,
    looserTitle: 'Über eine lockerere Regel zugeordnet',
    looserHelp:
      'Kein Titel hat genau den Namen und das Jahr dieser Dateien. Polyfin hat sie daher dem einzigen Titel zugeordnet, den eine lockerere Regel übrig lässt: einem aus dem Jahr davor oder danach, oder einem mit gleichem Namen, wenn Zahlen gleich gelesen werden, etwa 2 für II oder Part 1 für Part One. Prüfe sie. Hebe eine falsche Zuordnung auf: Die Datei wird dann nur noch nach genauem Namen und Jahr zugeordnet und bleibt nicht zugeordnet, bis du sie mit ihrem Titel verknüpfst.',
    looserRules: {
      year: 'Ein Titel mit einem Jahr Abweichung',
      numerals: 'Zahlen gleich gelesen',
      year_numerals: 'Ein Titel mit einem Jahr Abweichung, Zahlen gleich gelesen',
    } as Record<string, string>,
    matchedTo: (title: string) => `Zugeordnet zu „${title}“`,
    fileCount: (count: number, figure: string) => (count === 1 ? '1 Datei' : `${figure} Dateien`),
    looserUnlinkLabel: (unit: string) => `Zuordnung von ${unit} aufheben`,
    looserUnlinked: (unit: string) =>
      `Die Zuordnung von ${unit} wurde aufgehoben: Sie erfolgt nur noch nach genauem Namen und Jahr.`,
  },
  mySources: {
    lede: 'Füge deine eigenen Stremio-, Eclipse- und IPTV-Quellen hinzu und wähle aus, welche ihrer Kataloge als Bibliotheken in deinen Jellyfin-Apps erscheinen.',
    useShared: 'Quellen des Servers verwenden',
    useSharedHelp:
      'Ein: Du erhältst die Quellen und Bibliotheken des Servers, gefolgt von deinen eigenen. Aus: Du erhältst nur deine eigenen Quellen und Bibliotheken.',
    preferenceSaved: 'Einstellung gespeichert.',
    parentalControl:
      'Für dein Konto gilt die Kindersicherung: Deine Jellyfin-Apps zeigen nur die Quellen und Bibliotheken des Servers, da diese die Altersfreigaben liefern, auf die sie sich stützt. Deine eigenen Quellen und intelligenten Listen bleiben erhalten, werden aber nicht verwendet.',
    personalAddonsOff:
      'Ein Administrator hat deine eigenen Quellen deaktiviert: Deine Jellyfin-Apps zeigen nur die Quellen und Bibliotheken des Servers. Deine eigenen Quellen und intelligenten Listen bleiben erhalten, werden aber nicht verwendet.',
    listTitle: 'Deine Quellen',
  },
  usedBy: {
    title: 'Verwendet von',
    help: 'Wer diese Quelle in seinen Jellyfin-Apps erhält: ihre Bibliotheken, ihre Titel, Versionen, Untertitel und Sender. Alle schließt später erstellte Benutzer ein; mit Nur diese Gruppen und Benutzer erhält ein neuer Benutzer nichts davon, bis seine Gruppe oder er selbst angehakt ist.',
    everyone: 'Alle',
    listed: 'Nur diese Gruppen und Benutzer',
    groups: 'Gruppen',
    users: 'Benutzer',
    members: (count: number) => (count === 1 ? '1 Mitglied' : `${count} Mitglieder`),
    noGroups: 'Noch keine Gruppe.',
    nobody: 'Niemand verwendet diese Quelle, bis du eine Gruppe oder einen Benutzer anhakst.',
    selfLeftOut:
      'Du verwaltest diese Quelle weiterhin hier, aber deine eigenen Apps verwenden sie nicht.',
    ownAddons:
      'Ein Benutzer, der eigene Quellen hinzufügen darf, kann dasselbe Add-on weiterhin für sich hinzufügen: Deaktiviere „Darf eigene Add-ons hinzufügen“ auf seiner Seite oder der seiner Gruppe, um das zu verhindern.',
    save: 'Speichern',
    cancel: 'Abbrechen',
    saved: (name: string) => `${name}: Wer es verwendet, wurde gespeichert.`,
    chip: (names: string) => `Verwendet von ${names}`,
    chipNone: 'Von niemandem verwendet',
  },
  music: {
    content: { music: 'Musik', audiobook: 'Hörbücher', podcast: 'Podcasts' } as Record<
      string,
      string
    >,
    settingsTitle: 'Add-on-Einstellungen',
    settingsHelp:
      'Vom Add-on festgelegt und mit jeder Anfrage gesendet, die Polyfin an es stellt. Sie können deine Kontodaten enthalten: Nur du (oder bei Server-Add-ons die Administratoren) kannst sie sehen.',
    noSettings: 'Dieses Add-on hat keine Einstellungen.',
    defaultValue: (value: string) => `Standard: ${value}`,
    defaultEmpty: 'Standard: leer',
    on: 'Ein',
    off: 'Aus',
    range: (min: string, max: string) => `Von ${min} bis ${max}.`,
    atLeast: (min: string) => `Mindestens ${min}.`,
    atMost: (max: string) => `Höchstens ${max}.`,
    stepOf: (step: string) => `In Schritten von ${step}.`,
    maxLength: (count: number) => `Höchstens ${count} ${count === 1 ? 'Zeichen' : 'Zeichen'}.`,
    tooLong: (count: number) => `Verwende höchstens ${count} Zeichen.`,
    belowMin: (min: string) => `Gib ${min} oder mehr ein.`,
    aboveMax: (max: string) => `Gib ${max} oder weniger ein.`,
    offStep: (step: string) => `Verwende ein Vielfaches von ${step}.`,
    resetDefaults: 'Standardwerte verwenden',
    saved: 'Einstellungen gespeichert. Das Add-on erhält sie ab seiner nächsten Anfrage.',
  },
}

export default sources
