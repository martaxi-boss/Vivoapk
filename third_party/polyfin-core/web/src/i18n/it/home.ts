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
      'Accedi a un’applicazione per TV o telefono senza digitare la password: scegli Quick Connect in un’applicazione Jellyfin, o apri l’app di Silo su una TV, poi inserisci il codice che mostra.',
    code: 'Codice Quick Connect',
    codeHint: 'I codici scadono dopo 10 minuti.',
    lookingUp: 'Ricerca del dispositivo…',
    requestTitle: 'Dispositivo in attesa di approvazione',
    device: 'Dispositivo',
    app: 'Applicazione',
    requested: 'Richiesta',
    address: 'Indirizzo',
    network: {
      own: 'Il tuo indirizzo',
      local: 'La tua rete locale',
      other: 'Un’altra rete',
    },
    claims:
      'Il nome e l’applicazione li indica il dispositivo stesso. L’indirizzo è quello da cui Polyfin ha ricevuto la richiesta.',
    otherNetwork:
      'Questo dispositivo fa la richiesta da una rete diversa dalla tua. Approvalo solo se hai avviato tu questo accesso, su un dispositivo che hai davanti.',
    site: 'Pagina web',
    hiddenSite: 'Una pagina che nasconde il suo indirizzo',
    fromWebPage:
      'Una pagina web ha chiesto questo accesso, non un’app su un dispositivo. Lo script del browser di Polyfin non lo chiede mai da una pagina web: se stai accedendo dal suo menu, questo non è il suo codice. Non approvarlo, a meno che tu non sappia con certezza chi l’ha chiesto.',
    linked:
      'Sei arrivato qui da un link o da un codice QR. Per approvare questo dispositivo, digita il codice mostrato sul suo schermo.',
    linkedHint: 'Digita il codice che il dispositivo mostra. I codici scadono dopo 10 minuti.',
    identity:
      'Il tuo account usa l’accesso in due passaggi, e questo dispositivo accederà senza. Conferma che sei tu.',
    approve: 'Approva e accedi su questo dispositivo',
    approving: 'Approvazione…',
    approved: (device: string, user: string) => `${device} ha ora eseguito l’accesso come ${user}.`,
    another: 'Approva un altro dispositivo',
    steps: [
      'Sul dispositivo, scegli Quick Connect in un’applicazione Jellyfin, o apri l’app di Silo su una TV.',
      'Digita qui il codice che mostra: 6 cifre per Jellyfin, 8 per Silo.',
      'Controlla il dispositivo, poi approvalo.',
    ],
    stepsLabel: 'Come funziona',
  },
  notFound: {
    title: 'Pagina non trovata',
    description: 'Questa pagina non esiste.',
    home: 'Torna alla Home',
  },
  dashboard: {
    overview: {
      greeting: (hour: number, name: string) =>
        `${hour >= 18 || hour < 5 ? 'Buonasera' : hour >= 12 ? 'Buon pomeriggio' : 'Buongiorno'}, ${name}`,
      summary: (playing: number, problems: number) =>
        `${playing === 0 ? 'Nessuna riproduzione in corso' : playing === 1 ? 'Una riproduzione in corso' : `${playing} riproduzioni in corso`}${
          problems === 0
            ? ' e niente da controllare. Tutto funziona normalmente.'
            : problems === 1
              ? ', e una cosa da controllare.'
              : `, e ${problems} cose da controllare.`
        }`,
      description: 'Cosa è in riproduzione sul server e cosa è successo di recente.',
      conversions: 'Conversioni video',
      conversionsOf: (count: number, limit: number) =>
        limit > 0 ? `${count} di ${limit}` : `${count} in corso · nessun limite`,
      bandwidth: 'Banda',
      sentToApps: 'inviati alle app',
      receivedFromSources: 'ricevuti dalle fonti',
      notCounted: (plays: number) =>
        plays === 1
          ? 'Un’app legge la fonte da sé: i suoi dati non sono contati.'
          : `${plays} app leggono la fonte da sé: i loro dati non sono contati.`,
      /** The Bandwidth chart: what every play moved over the period chosen. */
      history: {
        period: 'Periodo',
        /** The choices of the period, short, as buttons; `periods` names them in full. */
        ranges: {
          '15m': '15 min',
          '1h': '1 h',
          '6h': '6 h',
          '24h': '24 h',
        } as Record<string, string>,
        periods: {
          '15m': 'Ultimi 15 minuti',
          '1h': 'Ultima ora',
          '6h': 'Ultime 6 ore',
          '24h': 'Ultime 24 ore',
        } as Record<string, string>,
        chart: 'Banda nel periodo',
        /** Read by screen readers with the chart. */
        chartHelp: 'Le frecce sinistra e destra leggono ogni momento.',
        sentTotal: 'Inviati alle app nel periodo:',
        receivedTotal: 'Ricevuti dalle fonti nel periodo:',
        /** Shown before the period's totals. */
        periodTotal: 'Totale del periodo',
        /** A moment the server was not running, or was asleep. */
        notRecorded: 'Non registrato',
      },
      uptime: 'In esecuzione da',
      problems: 'Da controllare',
      problemsEmpty: 'Niente da controllare',
      problemsEmptyHelp:
        'Polyfin controlla dischi, origini, guide, backup e operazioni. Tutto ciò che richiede la tua attenzione compare qui.',
      /** The kind word of the tile of a new version, in To look at. */
      updateKind: 'Nuova versione',
      update: (version: string, running: string) =>
        `Polyfin ${version} è disponibile. Questo server esegue la versione ${running}.`,
      releaseNotes: 'Note di rilascio',
      open: 'Apri',
      openHealth: 'Apri Stato del sistema',
      serverTitle: 'Stato del server',
      version: 'Versione',
      database: 'Database',
      databaseSize: (size: string) => `${size} su disco`,
      cache: 'Cache',
      cacheOf: (limit: string) => `di ${limit}`,
      cacheNoLimit: 'nessun limite',
      cacheOff: 'Disattivata',
      cacheUnit: 'Cache in uso',
      graphics: 'Scheda grafica',
      graphicsNone: 'Nessuna',
      graphicsCpu: 'Le conversioni usano il processore',
      hdrSupported: 'HDR supportato',
    },
    getStarted: {
      title: 'Per iniziare',
      progress: (done: number, total: number) => `${done} su ${total} passaggi completati`,
      next: 'Prossimo',
      showSteps: (count: number) => `Tutti i ${count} passaggi`,
      hideSteps: 'Nascondi i passaggi',
      dismiss: 'Nascondi',
      done: 'Fatto',
      todo: 'Da fare',
      steps: {
        metadata: {
          title: 'Aggiungi un addon di metadati',
          help: 'Dà ai titoli locandine, trame ed episodi.',
        },
        library: {
          title: 'Scegli le tue librerie',
          help: 'I cataloghi delle tue fonti che le app mostrano come librerie.',
        },
        users: {
          title: 'Crea utenti o un link di invito',
          help: 'Un account per ogni persona con cui condividi Polyfin.',
        },
        backups: {
          title: 'Esegui il backup del database ogni giorno',
          help: 'Una copia degli account, delle impostazioni e di ciò che tutti hanno guardato.',
        },
        secretKey: {
          title: 'Imposta POLYFIN_SECRET_KEY',
          help: 'Cifra le chiavi e le password che Polyfin memorizza. Impostala, poi riavvia.',
        },
        address: {
          title: 'Servi HTTPS o imposta un indirizzo pubblico',
          help: 'Le app fuori casa si connettono in sicurezza, e le notifiche rimandano a Polyfin.',
        },
        discovery: {
          title: 'Fai trovare Polyfin alle app della tua rete',
          help: 'Rispondi al rilevamento sulla rete locale con l’indirizzo che le app raggiungono.',
        },
      },
    },
    server: {
      restart: 'Riavvia',
      updateNow: 'Aggiorna ora',
      install: (version: string) => `Installa Polyfin ${version}`,
      downloading: (percent: number) => `Download: ${percent}%`,
      confirmWith: 'Conferma con',
      withPassword: 'Password',
      withCode: 'Codice in due passaggi',
      password: 'La tua password',
      code: 'Codice della tua app, o un codice di recupero',
      identityHelp: 'Ognuna di queste azioni lo chiede di nuovo.',
      restartTitle: 'Riavvia Polyfin',
      restartText:
        'Polyfin interrompe ciò che sta facendo, riproduzioni e registrazioni comprese, e termina. Le app si riconnettono appena risponde.',
      restartBy: {
        desktop: 'Polyfin Desktop lo riavvia da solo.',
        confirmed:
          'La politica di riavvio del suo container, o il suo gestore di servizi, lo riavvia, come confermato nelle impostazioni generali.',
      },
      unknownTitle: 'Polyfin potrebbe non tornare',
      unknown: {
        container:
          'Polyfin non vede la politica di riavvio del suo container. Senza una politica che lo riavvii, come unless-stopped o always, Polyfin resta fermo finché non viene avviato sull’host.',
        other:
          'Polyfin non sa se un gestore di servizi lo riavvia. Senza, Polyfin resta fermo finché non viene avviato sull’host.',
      },
      unknownHelp:
        'Una volta configurato, attiva «Polyfin viene riavviato quando si ferma» nelle impostazioni generali, e questo avviso scompare.',
      restartConfirm: 'Riavvia',
      restartAnyway: 'Riavvia comunque',
      stopsPlaybacks: (count: number) =>
        count === 1
          ? 'Questa riproduzione si interrompe:'
          : `Queste ${count} riproduzioni si interrompono:`,
      restarting: 'Riavvio…',
      waitingTitle: 'Polyfin si sta riavviando',
      waiting: 'In attesa che Polyfin risponda di nuovo…',
      waitingLong: (seconds: number) =>
        `Polyfin non risponde da ${seconds} secondi. Se niente lo riavvia, avvialo sull’host.`,
      secretTitle: 'Crea un nuovo segreto di firma',
      secretText:
        'Polyfin crea un nuovo segreto di firma, poi si riavvia: interrompe ciò che sta facendo, riproduzioni e registrazioni comprese, e termina. Tutti gli indirizzi di riproduzione, i link delle dirette, gli indirizzi delle immagini e i link di Configura che ha dato prima smettono di funzionare. Le app restano connesse, e richiedono ciò che riproducono appena risponde.',
      secretConfirm: 'Crea e riavvia',
      secretAnyway: 'Crea e riavvia comunque',
      installTitle: (version: string) => `Installa Polyfin ${version}`,
      installText:
        'Polyfin Desktop scarica la nuova versione e la verifica, poi ferma Polyfin, la installa e la avvia, come Installa Polyfin nel suo menu. Riproduzioni e registrazioni si fermano nel frattempo.',
      installConfirm: 'Installa',
      installing: 'Richiesta…',
      installWaitingTitle: (version: string) => `Installazione di Polyfin ${version}`,
      installStopping:
        'Polyfin si ferma per installare la nuova versione. In attesa che risponda di nuovo…',
      installFailed:
        'Polyfin Desktop non è riuscito a installare l’aggiornamento: la cartella dei log spiega perché. Polyfin continua come prima.',
      updateTitle: 'Aggiorna ora',
      updateText:
        'Polyfin chiede allo strumento di aggiornamento impostato nelle impostazioni generali di aggiornare ora. Cosa fa dopo dipende dallo strumento: se sostituisce il container di Polyfin, Polyfin si ferma per un momento.',
      updateConfirm: 'Invia la richiesta',
      sending: 'Invio…',
      answer: (status: number) => `Lo strumento di aggiornamento ha risposto HTTP ${status}.`,
      answerEmpty: 'La sua risposta non contiene testo.',
      watching:
        'Se lo strumento sostituisce il container di Polyfin, questa pagina si ricarica appena Polyfin risponde di nuovo.',
      gone: 'Polyfin si è fermato prima della risposta dello strumento: probabilmente lo sta sostituendo. In attesa che Polyfin risponda di nuovo…',
      tooSoon: 'È stato chiesto meno di un minuto fa. Riprova tra un momento.',
      close: 'Chiudi',
    },
    live: {
      title: 'In riproduzione',
      empty: 'Nessuna riproduzione in corso.',
      emptyHelp: 'Le riproduzioni dalle applicazioni Jellyfin compaiono qui entro pochi secondi.',
      autoRefresh: 'Aggiornamento ogni 3 secondi.',
      paused: 'In pausa',
      unknownTitle: 'Titolo non trovato',
      movie: (year: number) => (year > 0 ? `Film, ${year}` : 'Film'),
      liveChannel: 'Diretta',
      progress: (title: string) => `Posizione di riproduzione di ${title}`,
      remaining: (time: string) => `${time} rimanenti`,
      /** After the position: "of 1:44:00". */
      ofRuntime: (time: string) => `di ${time}`,
      startedAt: (time: string) => `Iniziata ${time}`,
      appOn: (app: string, device: string) => (app ? `${app} su ${device}` : device),
      sharedLink: 'Link condiviso',
      downloadOn: (app: string, device: string) =>
        app ? `Download, ${app} su ${device}` : 'Download',
      downloading: 'Download in corso',
      downloadProgress: (title: string) => `Avanzamento del download di ${title}`,
      downloadNotControllable:
        'Un download convertito per la visione offline. Si interrompe quando l’applicazione lo annulla.',
      howItPlays: 'Modalità di riproduzione',
      details: 'Dettagli',
      delivery: {
        directPlay: 'Riproduzione diretta',
        remux: 'Remux',
        conversion: 'Conversione',
        videoConversion: 'Conversione video',
        audioConversion: 'Conversione audio',
        stream: 'Streaming',
      } as Record<string, string>,
      deliveryHelp: {
        directPlay: 'L’applicazione legge il file così com’è.',
        remux: 'Polyfin riconfeziona il file per l’applicazione, senza ricodificarlo.',
        conversion: 'Polyfin ricodifica ciò che l’applicazione non riesce a riprodurre.',
        videoConversion:
          'Polyfin converte il video, e anche l’audio se l’applicazione ne ha bisogno.',
        audioConversion: 'Polyfin converte solo l’audio. Il video viene inviato così com’è.',
        stream:
          'Polyfin trasmette il file all’applicazione. I dettagli ricompaiono quando l’applicazione richiede altri dati.',
      } as Record<string, string>,
      why: 'Perché',
      source: 'Origine',
      sent: 'Inviato',
      encoder: 'Codificatore',
      gpu: (method: string) => `GPU (${gpuMethodNames[method] ?? method})`,
      gpuMethod: (method: string) => gpuMethodNames[method] ?? method,
      cpu: 'CPU',
      copied: 'Copiato',
      toneMapped: 'Da HDR a SDR',
      burned: 'Sottotitoli impressi',
      qualityGroup: 'Gruppo di qualità',
      original: 'Originale',
      sizeLimit: 'Più piccolo dell’originale',
      qualityPlayed: 'Qualità riprodotta',
      switchedVersion: 'Versione di ripiego',
      bandwidth: {
        sent: (rate: string) => `${rate} verso l’app`,
        received: (rate: string) => `${rate} dalla fonte`,
        redirected: 'L’app legge la fonte da sé',
        /** In Details: where the play goes, as the source sees it. */
        appAddress: 'Indirizzo dell’app',
        addressOn: (address: string, local: boolean) =>
          `${address}, ${local ? 'rete locale' : 'internet'}`,
        path: 'Percorso',
        throughPolyfin: 'Tramite Polyfin',
        sourceHost: 'Host della fonte',
        sourceSees: 'La fonte vede',
        polyfinNetwork: 'La rete di Polyfin',
        appNetwork: 'La rete dell’app',
        routes: {
          interface: (name: string) => `Interfaccia di rete ${name}`,
          proxy: (address: string) => `Proxy SOCKS5 ${address}`,
          wireguard: (server: string) => `Server WireGuard ${server}`,
        } as Record<string, (name: string) => string>,
      },
      origins: {
        addon: 'Add-on',
        torrent: 'Torrent',
        localFolder: 'Cartella locale',
        networkShare: 'Condivisione di rete',
        iptv: 'IPTV',
      } as Record<string, string>,
      peers: (count: number) => (count === 1 ? '1 peer' : `${count} peer`),
      qualityAmong: (played: string, offered: string) => `${played}, tra ${offered}`,
      sizeLimits: {
        steppedDown: (height: string) => `L’applicazione è scesa sotto ${height}`,
        gpu: (height: string) => `${height} al massimo: convertito dalla scheda grafica`,
        processor: (height: string) => `${height} al massimo: convertito dal processore`,
        toneMapping: (height: string) => `${height} al massimo: HDR convertito dal processore`,
        gpuToneMapping: (height: string) =>
          `${height} al massimo: la scheda grafica converte l’HDR in tempo solo fin lì`,
        qualityGroup: (height: string) => `Gruppo di qualità: ${height}`,
        serverMax: (height: string) => `Qualità massima dei video convertiti: ${height}`,
        app: (height: string) => `Qualità consentita dall’applicazione: ${height}`,
        appBitrate: (rate: string) => `Bitrate consentito dall’applicazione: ${rate}`,
        userBitrate: (rate: string) => `Qualità massima dell’utente: ${rate}`,
      },
      unknown: 'Sconosciuto',
      stop: 'Interrompi',
      stopFor: (user: string) => `Interrompi la riproduzione di ${user}`,
      stopTitle: 'Interrompere questa riproduzione?',
      stopConfirm: (user: string, title: string) =>
        `Interrompere «${title}» sul dispositivo di ${user}? L’applicazione smette subito di riprodurre.`,
      stopped: 'È stato chiesto all’applicazione di interrompere.',
      message: 'Invia un messaggio',
      messageTo: (user: string) => `Invia un messaggio a ${user}`,
      messageLabel: (device: string) => `Messaggio da mostrare su ${device}`,
      messageHint: 'Mostrato sul dispositivo per 10 secondi. Massimo 500 caratteri.',
      send: 'Invia',
      messageSent: 'Messaggio inviato.',
      notControllable: 'Questa applicazione non accetta il controllo remoto.',
      sharedNotControllable:
        'Un ospite che guarda tramite un link di condivisione. Per interromperlo, revoca il link nella pagina dell’utente.',
    },
    reasons: {
      ContainerNotSupported: 'Formato del file non supportato',
      VideoCodecNotSupported: 'Codec video non supportato',
      AudioCodecNotSupported: 'Codec audio non supportato',
      SubtitleCodecNotSupported: 'Formato dei sottotitoli non supportato',
      AudioIsExternal: 'Audio in un file separato',
      SecondaryAudioNotSupported: 'Seconda traccia audio non supportata',
      VideoProfileNotSupported: 'Profilo video non supportato',
      VideoLevelNotSupported: 'Livello video non supportato',
      VideoResolutionNotSupported: 'Risoluzione troppo alta',
      VideoBitDepthNotSupported: 'Profondità di bit video non supportata',
      VideoFramerateNotSupported: 'Frequenza dei fotogrammi non supportata',
      RefFramesNotSupported: 'Troppi fotogrammi di riferimento',
      AnamorphicVideoNotSupported: 'Video anamorfico non supportato',
      InterlacedVideoNotSupported: 'Video interlacciato non supportato',
      VideoCodecTagNotSupported: 'Tag del codec video non supportato',
      VideoBitrateNotSupported: 'Bitrate video troppo alto',
      AudioChannelsNotSupported: 'Troppi canali audio',
      AudioProfileNotSupported: 'Profilo audio non supportato',
      AudioSampleRateNotSupported: 'Frequenza di campionamento audio non supportata',
      AudioBitDepthNotSupported: 'Profondità di bit audio non supportata',
      AudioBitrateNotSupported: 'Bitrate audio troppo alto',
      ContainerBitrateExceedsLimit: 'Oltre il limite di bitrate',
      UnknownVideoStreamInfo: 'Video non descritto',
      UnknownAudioStreamInfo: 'Audio non descritto',
      DirectPlayError: 'Riproduzione diretta non riuscita',
      VideoRangeTypeNotSupported: 'HDR non supportato',
      StreamCountExceedsLimit: 'Troppe tracce',
    } as Record<string, string>,
    /** A member's Home. */
    member: {
      /** The member in their own playback's tile. */
      you: 'Tu',
      /** The lede while the member plays one title. */
      watching: (title: string, device: string) => `Stai guardando ${title} su ${device}.`,
      lede: 'Approva un dispositivo con Quick Connect, scegli le tue fonti e imposta il tuo account.',
      sourceCount: (count: number) =>
        count === 0 ? 'Ancora nessuna' : count === 1 ? '1 fonte' : `${count} fonti`,
    },
    activity: {
      title: 'Attività recente',
      openLog: 'Apri il registro',
      empty: 'Ancora nessuna attività.',
      emptyHelp:
        'Accessi, riproduzioni e modifiche al server compaiono qui man mano che avvengono.',
      warning: 'Avviso',
      error: 'Errore',
      filter: 'Mostra',
      filters: {
        all: 'Tutto',
        problems: 'Problemi',
        signIns: 'Accessi',
        backOnline: 'Di nuovo online',
        playback: 'Riproduzione',
        users: 'Utenti',
        server: 'Server e add-on',
        recordings: 'Registrazioni',
      },
      search: 'Cerca negli eventi mostrati',
      more: 'Altro',
      moreFilters: 'Altri filtri',
      listLabel: 'Ultimi eventi',
      noMatch: 'Nessun evento corrispondente.',
      noMatchHelp: 'Scegli un altro filtro o cancella la ricerca.',
      count: (shown: number, total: number) => `${shown} eventi su ${total}.`,
      autoRefresh: 'Si aggiorna ogni 15 secondi.',
    },
  },
}

export default home
