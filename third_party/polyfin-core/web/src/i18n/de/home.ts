import type en from '../en/home'

/** The GPU methods, as the server names them. */
const gpuMethodNames: Record<string, string> = {
  cuda: 'NVIDIA',
  vaapi: 'VAAPI',
  videotoolbox: 'VideoToolbox',
  qsv: 'QSV',
  amf: 'AMF',
}

const home: typeof en = {
  quickConnect: {
    title: 'Quick Connect',
    description:
      'Melde eine TV- oder Smartphone-App an, ohne dein Passwort einzugeben: Wähle in einer Jellyfin-App Quick Connect oder öffne die Silo-App auf einem Fernseher und gib dann den Code ein, den sie anzeigt.',
    code: 'Quick-Connect-Code',
    codeHint: 'Codes laufen nach 10 Minuten ab.',
    lookingUp: 'Gerät wird gesucht…',
    requestTitle: 'Gerät wartet auf Freigabe',
    device: 'Gerät',
    app: 'App',
    requested: 'Angefragt',
    address: 'Adresse',
    network: {
      own: 'Deine Adresse',
      local: 'Dein lokales Netzwerk',
      other: 'Ein anderes Netzwerk',
    },
    claims:
      'Seinen Namen und seine App gibt das Gerät selbst an. Die Adresse ist die, von der Polyfin die Anfrage erhalten hat.',
    otherNetwork:
      'Dieses Gerät fragt aus einem anderen Netzwerk an als deinem. Gib es nur frei, wenn du diese Anmeldung selbst gestartet hast, auf einem Gerät, das du vor dir hast.',
    site: 'Webseite',
    hiddenSite: 'Eine Seite, die ihre Adresse verbirgt',
    fromWebPage:
      'Eine Webseite hat diese Anmeldung angefragt, keine App auf einem Gerät. Das Browser-Skript von Polyfin fragt nie von einer Webseite aus: Wenn du dich über sein Menü anmeldest, ist das nicht sein Code. Gib sie nicht frei, außer du weißt sicher, wer gefragt hat.',
    linked:
      'Du bist über einen Link oder einen QR-Code hierhergekommen. Um dieses Gerät freizugeben, gib den Code ein, den sein Bildschirm anzeigt.',
    linkedHint: 'Gib den Code ein, den das Gerät anzeigt. Codes laufen nach 10 Minuten ab.',
    identity:
      'Dein Konto nutzt die zweistufige Anmeldung, und dieses Gerät meldet sich ohne sie an. Bestätige, dass du es bist.',
    approve: 'Freigeben und dieses Gerät anmelden',
    approving: 'Wird freigegeben…',
    approved: (device: string, user: string) => `${device} ist jetzt als ${user} angemeldet.`,
    another: 'Weiteres Gerät freigeben',
    steps: [
      'Wähle auf dem Gerät Quick Connect in einer Jellyfin-App oder öffne die Silo-App auf einem Fernseher.',
      'Gib hier den Code ein, den sie anzeigt: 6 Ziffern bei Jellyfin, 8 bei Silo.',
      'Prüfe das Gerät und gib es dann frei.',
    ],
    stepsLabel: 'So funktioniert’s',
  },
  notFound: {
    title: 'Seite nicht gefunden',
    description: 'Diese Seite existiert nicht.',
    home: 'Zurück zur Startseite',
  },
  dashboard: {
    overview: {
      greeting: (hour: number, name: string) =>
        `${hour >= 18 || hour < 5 ? 'Guten Abend' : hour >= 12 ? 'Guten Tag' : 'Guten Morgen'}, ${name}`,
      summary: (playing: number, problems: number) =>
        `${playing === 0 ? 'Es läuft nichts' : playing === 1 ? 'Eine Wiedergabe läuft' : `${playing} Wiedergaben laufen`}${
          problems === 0
            ? ' und es gibt nichts zu prüfen. Alles läuft normal.'
            : problems === 1
              ? ', und eine Sache solltest du dir ansehen.'
              : `, und ${problems} Dinge solltest du dir ansehen.`
        }`,
      description: 'Was gerade auf dem Server läuft und was zuletzt passiert ist.',
      conversions: 'Videokonvertierungen',
      conversionsOf: (count: number, limit: number) =>
        limit > 0 ? `${count} von ${limit}` : `${count} laufend · ohne Limit`,
      bandwidth: 'Bandbreite',
      sentToApps: 'an Apps gesendet',
      receivedFromSources: 'von Quellen empfangen',
      notCounted: (plays: number) =>
        plays === 1
          ? 'Eine App liest ihre Quelle selbst: Deren Daten werden nicht gezählt.'
          : `${plays} Apps lesen ihre Quelle selbst: Deren Daten werden nicht gezählt.`,
      /** The Bandwidth chart: what every play moved over the period chosen. */
      history: {
        period: 'Zeitraum',
        /** The choices of the period, short, as buttons; `periods` names them in full. */
        ranges: {
          '15m': '15 Min.',
          '1h': '1 Std.',
          '6h': '6 Std.',
          '24h': '24 Std.',
        } as Record<string, string>,
        periods: {
          '15m': 'Letzte 15 Minuten',
          '1h': 'Letzte Stunde',
          '6h': 'Letzte 6 Stunden',
          '24h': 'Letzte 24 Stunden',
        } as Record<string, string>,
        chart: 'Bandbreite im Zeitraum',
        /** Read by screen readers with the chart. */
        chartHelp: 'Die Pfeiltasten links und rechts lesen jeden Moment vor.',
        sentTotal: 'An Apps gesendet im Zeitraum:',
        receivedTotal: 'Von Quellen empfangen im Zeitraum:',
        /** Shown before the period's totals. */
        periodTotal: 'Summe im Zeitraum',
        /** A moment the server was not running, or was asleep. */
        notRecorded: 'Nicht aufgezeichnet',
      },
      uptime: 'Läuft seit',
      problems: 'Zu prüfen',
      problemsEmpty: 'Nichts zu prüfen',
      problemsEmptyHelp:
        'Polyfin überwacht seine Datenträger, Quellen, Fernsehprogramme, Backups und Aufgaben. Alles, was deine Aufmerksamkeit braucht, erscheint hier.',
      /** The kind word of the tile of a new version, in To look at. */
      updateKind: 'Neue Version',
      update: (version: string, running: string) =>
        `Polyfin ${version} ist verfügbar. Auf diesem Server läuft Version ${running}.`,
      releaseNotes: 'Versionshinweise',
      open: 'Öffnen',
      openHealth: 'Systemzustand öffnen',
      serverTitle: 'Serverstatus',
      version: 'Version',
      database: 'Datenbank',
      databaseSize: (size: string) => `${size} auf dem Datenträger`,
      cache: 'Cache',
      cacheOf: (limit: string) => `von ${limit}`,
      cacheNoLimit: 'ohne Limit',
      cacheOff: 'Aus',
      cacheUnit: 'Belegter Cache',
      graphics: 'Grafikkarte',
      graphicsNone: 'Keine',
      graphicsCpu: 'Konvertierungen laufen über den Prozessor',
      hdrSupported: 'HDR unterstützt',
    },
    getStarted: {
      title: 'Erste Schritte',
      progress: (done: number, total: number) => `${done} von ${total} Schritten erledigt`,
      next: 'Als Nächstes',
      showSteps: (count: number) => `Alle ${count} Schritte`,
      hideSteps: 'Schritte ausblenden',
      dismiss: 'Ausblenden',
      done: 'Erledigt',
      todo: 'Offen',
      steps: {
        metadata: {
          title: 'Ein Metadaten-Addon hinzufügen',
          help: 'Es liefert Titeln ihre Poster, Zusammenfassungen und Episoden.',
        },
        library: {
          title: 'Deine Bibliotheken wählen',
          help: 'Die Kataloge deiner Quellen, die Apps als Bibliotheken zeigen.',
        },
        users: {
          title: 'Benutzer oder einen Einladungslink anlegen',
          help: 'Ein Konto für jede Person, mit der du Polyfin teilst.',
        },
        backups: {
          title: 'Datenbank täglich sichern',
          help: 'Eine Kopie der Konten, der Einstellungen und dessen, was alle angesehen haben.',
        },
        secretKey: {
          title: 'POLYFIN_SECRET_KEY setzen',
          help: 'Er verschlüsselt die Schlüssel und Passwörter, die Polyfin speichert. Setze ihn und starte neu.',
        },
        address: {
          title: 'HTTPS bereitstellen oder eine öffentliche Adresse angeben',
          help: 'Apps unterwegs verbinden sich sicher, und Benachrichtigungen verlinken auf Polyfin.',
        },
        discovery: {
          title: 'Apps in deinem Netzwerk Polyfin finden lassen',
          help: 'Auf Suche im lokalen Netzwerk mit der Adresse antworten, die Apps erreichen.',
        },
      },
    },
    server: {
      restart: 'Neu starten',
      updateNow: 'Jetzt aktualisieren',
      install: (version: string) => `Polyfin ${version} installieren`,
      downloading: (percent: number) => `Download: ${percent} %`,
      confirmWith: 'Bestätigen mit',
      withPassword: 'Passwort',
      withCode: 'Zwei-Schritt-Code',
      password: 'Dein Passwort',
      code: 'Code deiner App oder ein Wiederherstellungscode',
      identityHelp: 'Jede dieser Aktionen fragt erneut danach.',
      restartTitle: 'Polyfin neu starten',
      restartText:
        'Polyfin beendet, was es gerade tut, Wiedergaben und Aufnahmen eingeschlossen, und beendet sich. Apps verbinden sich wieder, sobald es antwortet.',
      restartBy: {
        desktop: 'Polyfin Desktop startet es von selbst wieder.',
        confirmed:
          'Die Neustart-Richtlinie seines Containers oder sein Dienstverwalter startet es wieder, wie in den allgemeinen Einstellungen bestätigt.',
      },
      unknownTitle: 'Polyfin kommt vielleicht nicht zurück',
      unknown: {
        container:
          'Polyfin sieht die Neustart-Richtlinie seines Containers nicht. Ohne eine Richtlinie, die es wieder startet, etwa unless-stopped oder always, bleibt Polyfin gestoppt, bis es auf dem Host gestartet wird.',
        other:
          'Polyfin weiß nicht, ob ein Dienstverwalter es wieder startet. Ohne einen bleibt Polyfin gestoppt, bis es auf dem Host gestartet wird.',
      },
      unknownHelp:
        'Sobald das eingerichtet ist, schalte in den allgemeinen Einstellungen „Polyfin wird nach dem Beenden neu gestartet“ ein, und diese Warnung verschwindet.',
      restartConfirm: 'Neu starten',
      restartAnyway: 'Trotzdem neu starten',
      stopsPlaybacks: (count: number) =>
        count === 1 ? 'Diese Wiedergabe endet:' : `Diese ${count} Wiedergaben enden:`,
      restarting: 'Wird neu gestartet…',
      waitingTitle: 'Polyfin startet neu',
      waiting: 'Warte, bis Polyfin wieder antwortet…',
      waitingLong: (seconds: number) =>
        `Polyfin antwortet seit ${seconds} Sekunden nicht. Wenn nichts es wieder startet, starte es auf dem Host.`,
      secretTitle: 'Neues Signaturgeheimnis erstellen',
      secretText:
        'Polyfin erstellt ein neues Signaturgeheimnis und startet dann neu: Es beendet, was es gerade tut, Wiedergaben und Aufnahmen eingeschlossen, und beendet sich. Alle Wiedergabeadressen, Live-Stream-Links, Bildadressen und Konfigurieren-Links, die es zuvor vergeben hat, funktionieren nicht mehr. Apps bleiben angemeldet und fragen erneut an, was sie abspielen, sobald es antwortet.',
      secretConfirm: 'Erstellen und neu starten',
      secretAnyway: 'Trotzdem erstellen und neu starten',
      installTitle: (version: string) => `Polyfin ${version} installieren`,
      installText:
        'Polyfin Desktop lädt die neue Version herunter und prüft sie, stoppt dann Polyfin, installiert sie und startet sie, wie Polyfin installieren in seinem Menü. Wiedergaben und Aufnahmen enden in der Zeit.',
      installConfirm: 'Installieren',
      installing: 'Wird angefragt…',
      installWaitingTitle: (version: string) => `Polyfin ${version} wird installiert`,
      installStopping:
        'Polyfin stoppt, um die neue Version zu installieren. Warte, bis es wieder antwortet…',
      installFailed:
        'Polyfin Desktop konnte das Update nicht installieren: Der Protokollordner sagt warum. Polyfin läuft weiter wie zuvor.',
      updateTitle: 'Jetzt aktualisieren',
      updateText:
        'Polyfin bittet das in den allgemeinen Einstellungen eingetragene Update-Werkzeug, jetzt zu aktualisieren. Was es dann tut, liegt bei ihm: Ersetzt es den Container von Polyfin, stoppt Polyfin kurz.',
      updateConfirm: 'Anfrage senden',
      sending: 'Wird gesendet…',
      answer: (status: number) => `Das Update-Werkzeug hat HTTP ${status} geantwortet.`,
      answerEmpty: 'Seine Antwort enthält keinen Text.',
      watching:
        'Ersetzt das Werkzeug den Container von Polyfin, lädt diese Seite neu, sobald Polyfin wieder antwortet.',
      gone: 'Polyfin hat gestoppt, bevor das Werkzeug geantwortet hat: Das Werkzeug ersetzt es wohl gerade. Warte, bis Polyfin wieder antwortet…',
      tooSoon: 'Das wurde vor weniger als einer Minute angefragt. Versuche es gleich noch einmal.',
      close: 'Schließen',
    },
    live: {
      title: 'Aktuelle Wiedergabe',
      empty: 'Derzeit wird nichts abgespielt.',
      emptyHelp: 'Wiedergaben aus Jellyfin-Apps erscheinen hier innerhalb weniger Sekunden.',
      autoRefresh: 'Wird alle 3 Sekunden aktualisiert.',
      paused: 'Pausiert',
      unknownTitle: 'Titel nicht gefunden',
      movie: (year: number) => (year > 0 ? `Film, ${year}` : 'Film'),
      liveChannel: 'Live',
      progress: (title: string) => `Wiedergabeposition von ${title}`,
      remaining: (time: string) => `noch ${time}`,
      /** After the position: "of 1:44:00". */
      ofRuntime: (time: string) => `von ${time}`,
      startedAt: (time: string) => `Gestartet ${time}`,
      appOn: (app: string, device: string) => (app ? `${app} auf ${device}` : device),
      sharedLink: 'Freigabelink',
      downloadOn: (app: string, device: string) =>
        app ? `Download, ${app} auf ${device}` : 'Download',
      downloading: 'Wird heruntergeladen',
      downloadProgress: (title: string) => `Download-Fortschritt von ${title}`,
      downloadNotControllable:
        'Ein für die Offline-Wiedergabe konvertierter Download. Er endet, wenn die App ihn abbricht.',
      howItPlays: 'Art der Wiedergabe',
      details: 'Details',
      delivery: {
        directPlay: 'Direktes Abspielen',
        remux: 'Remux',
        conversion: 'Konvertierung',
        videoConversion: 'Videokonvertierung',
        audioConversion: 'Audiokonvertierung',
        stream: 'Streaming',
      } as Record<string, string>,
      deliveryHelp: {
        directPlay: 'Die App liest die Datei unverändert.',
        remux: 'Polyfin verpackt die Datei für die App neu, ohne sie neu zu kodieren.',
        conversion: 'Polyfin kodiert neu, was die App nicht abspielen kann.',
        videoConversion:
          'Polyfin konvertiert das Video und, wenn die App es braucht, auch den Ton.',
        audioConversion: 'Polyfin konvertiert nur den Ton. Das Video wird unverändert gesendet.',
        stream:
          'Polyfin streamt die Datei an die App. Details werden wieder angezeigt, sobald die App mehr anfordert.',
      } as Record<string, string>,
      why: 'Grund',
      source: 'Quelle',
      sent: 'Gesendet',
      encoder: 'Encoder',
      gpu: (method: string) => `GPU (${gpuMethodNames[method] ?? method})`,
      gpuMethod: (method: string) => gpuMethodNames[method] ?? method,
      cpu: 'CPU',
      copied: 'Kopiert',
      toneMapped: 'HDR zu SDR',
      burned: 'Untertitel eingebrannt',
      qualityGroup: 'Qualitätsgruppe',
      original: 'Original',
      sizeLimit: 'Kleiner als die Quelle',
      qualityPlayed: 'Abgespielte Qualität',
      switchedVersion: 'Gewechselte Version',
      bandwidth: {
        sent: (rate: string) => `${rate} an die App`,
        received: (rate: string) => `${rate} von der Quelle`,
        redirected: 'Die App liest die Quelle selbst',
        /** In Details: where the play goes, as the source sees it. */
        appAddress: 'Adresse der App',
        addressOn: (address: string, local: boolean) =>
          `${address}, ${local ? 'lokales Netzwerk' : 'Internet'}`,
        path: 'Weg',
        throughPolyfin: 'Über Polyfin',
        sourceHost: 'Host der Quelle',
        sourceSees: 'Die Quelle sieht',
        polyfinNetwork: 'Das Netzwerk von Polyfin',
        appNetwork: 'Das Netzwerk der App',
        routes: {
          interface: (name: string) => `Netzwerkschnittstelle ${name}`,
          proxy: (address: string) => `SOCKS5-Proxy ${address}`,
          wireguard: (server: string) => `WireGuard-Server ${server}`,
        } as Record<string, (name: string) => string>,
      },
      origins: {
        addon: 'Add-on',
        torrent: 'Torrent',
        localFolder: 'Lokaler Ordner',
        networkShare: 'Netzwerkfreigabe',
        iptv: 'IPTV',
      } as Record<string, string>,
      peers: (count: number) => (count === 1 ? '1 Peer' : `${count} Peers`),
      qualityAmong: (played: string, offered: string) => `${played}, von ${offered}`,
      sizeLimits: {
        steppedDown: (height: string) => `Die App ist unter ${height} gewechselt`,
        gpu: (height: string) => `Höchstens ${height}: von der Grafikkarte konvertiert`,
        processor: (height: string) => `Höchstens ${height}: vom Prozessor konvertiert`,
        toneMapping: (height: string) => `Höchstens ${height}: HDR vom Prozessor konvertiert`,
        gpuToneMapping: (height: string) =>
          `Höchstens ${height}: Nur bis dahin konvertiert die Grafikkarte HDR rechtzeitig`,
        qualityGroup: (height: string) => `Qualitätsgruppe: ${height}`,
        serverMax: (height: string) => `Maximale Qualität konvertierter Videos: ${height}`,
        app: (height: string) => `Von der App erlaubte Qualität: ${height}`,
        appBitrate: (rate: string) => `Von der App erlaubte Bitrate: ${rate}`,
        userBitrate: (rate: string) => `Maximale Qualität des Benutzers: ${rate}`,
      },
      unknown: 'Unbekannt',
      stop: 'Stoppen',
      stopFor: (user: string) => `Wiedergabe von ${user} stoppen`,
      stopTitle: 'Diese Wiedergabe stoppen?',
      stopConfirm: (user: string, title: string) =>
        `„${title}“ auf dem Gerät von ${user} stoppen? Die App beendet die Wiedergabe sofort.`,
      stopped: 'Die App wurde zum Stoppen aufgefordert.',
      message: 'Nachricht senden',
      messageTo: (user: string) => `Nachricht an ${user} senden`,
      messageLabel: (device: string) => `Auf ${device} anzuzeigende Nachricht`,
      messageHint: 'Wird 10 Sekunden lang auf dem Gerät angezeigt. Höchstens 500 Zeichen.',
      send: 'Senden',
      messageSent: 'Nachricht gesendet.',
      notControllable: 'Diese App unterstützt keine Fernsteuerung.',
      sharedNotControllable:
        'Ein Gast, der über einen Freigabelink schaut. Wird der Link auf der Seite des Benutzers widerrufen, endet die Wiedergabe.',
    },
    reasons: {
      ContainerNotSupported: 'Dateiformat nicht unterstützt',
      VideoCodecNotSupported: 'Videocodec nicht unterstützt',
      AudioCodecNotSupported: 'Audiocodec nicht unterstützt',
      SubtitleCodecNotSupported: 'Untertitelformat nicht unterstützt',
      AudioIsExternal: 'Audio in separater Datei',
      SecondaryAudioNotSupported: 'Zweite Audiospur nicht unterstützt',
      VideoProfileNotSupported: 'Videoprofil nicht unterstützt',
      VideoLevelNotSupported: 'Video-Level nicht unterstützt',
      VideoResolutionNotSupported: 'Auflösung zu hoch',
      VideoBitDepthNotSupported: 'Video-Bittiefe nicht unterstützt',
      VideoFramerateNotSupported: 'Bildrate nicht unterstützt',
      RefFramesNotSupported: 'Zu viele Referenzbilder',
      AnamorphicVideoNotSupported: 'Anamorphes Video nicht unterstützt',
      InterlacedVideoNotSupported: 'Interlaced-Video nicht unterstützt',
      VideoCodecTagNotSupported: 'Videocodec-Tag nicht unterstützt',
      VideoBitrateNotSupported: 'Video-Bitrate zu hoch',
      AudioChannelsNotSupported: 'Zu viele Audiokanäle',
      AudioProfileNotSupported: 'Audioprofil nicht unterstützt',
      AudioSampleRateNotSupported: 'Audio-Abtastrate nicht unterstützt',
      AudioBitDepthNotSupported: 'Audio-Bittiefe nicht unterstützt',
      AudioBitrateNotSupported: 'Audio-Bitrate zu hoch',
      ContainerBitrateExceedsLimit: 'Über dem Bitratenlimit',
      UnknownVideoStreamInfo: 'Video nicht beschrieben',
      UnknownAudioStreamInfo: 'Audio nicht beschrieben',
      DirectPlayError: 'Direktes Abspielen fehlgeschlagen',
      VideoRangeTypeNotSupported: 'HDR nicht unterstützt',
      StreamCountExceedsLimit: 'Zu viele Spuren',
    } as Record<string, string>,
    /** A member's Home. */
    member: {
      /** The member in their own playback's tile. */
      you: 'Du',
      /** The lede while the member plays one title. */
      watching: (title: string, device: string) => `Du schaust ${title} auf ${device}.`,
      lede: 'Melde ein Gerät mit Quick Connect an, wähle deine Quellen und richte dein Konto ein.',
      sourceCount: (count: number) =>
        count === 0 ? 'Noch keine' : count === 1 ? '1 Quelle' : `${count} Quellen`,
    },
    activity: {
      title: 'Letzte Aktivitäten',
      openLog: 'Protokoll öffnen',
      empty: 'Noch keine Aktivitäten.',
      emptyHelp:
        'Anmeldungen, Wiedergaben und Änderungen am Server erscheinen hier, sobald sie stattfinden.',
      warning: 'Warnung',
      error: 'Fehler',
      filter: 'Anzeigen',
      filters: {
        all: 'Alle',
        problems: 'Probleme',
        signIns: 'Anmeldungen',
        backOnline: 'Wieder online',
        playback: 'Wiedergabe',
        users: 'Benutzer',
        server: 'Server und Add-ons',
        recordings: 'Aufnahmen',
      },
      search: 'Angezeigte Ereignisse durchsuchen',
      more: 'Mehr',
      moreFilters: 'Weitere Filter',
      listLabel: 'Neueste Ereignisse',
      noMatch: 'Kein Ereignis gefunden.',
      noMatchHelp: 'Wähle einen anderen Filter oder leere die Suche.',
      count: (shown: number, total: number) => `${shown} von ${total} Ereignissen.`,
      autoRefresh: 'Wird alle 15 Sekunden aktualisiert.',
    },
  },
}

export default home
