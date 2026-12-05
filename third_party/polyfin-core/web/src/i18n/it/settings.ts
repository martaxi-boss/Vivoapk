import type en from '../en/settings'
import type { RangeText } from '../en/settings'

const settings: typeof en = {
  settings: {
    tracking: {
      description:
        'Ogni utente può collegare i propri account Trakt, Simkl, MDBList, PublicMetaDB, AniList e MyAnimeList dalla pagina Il mio account, e Polyfin comunica a questi servizi cosa guarda; Last.fm e ListenBrainz ricevono i brani che ascolta. Trakt, Simkl, AniList, MyAnimeList e Last.fm richiedono prima un’applicazione di questo server, da configurare qui. MDBList, PublicMetaDB e ListenBrainz non richiedono nulla.',
      traktSetup:
        'Crea un’applicazione su developer.trakt.tv, in My Apps: collega il tuo account GitHub, che Trakt chiede a ogni sviluppatore, poi crea un’applicazione di tipo Development, con un nome qualsiasi e il redirect URI qui sotto. Nei suoi Members, aggiungi il nome utente Trakt di ogni utente che si collegherà, fino a 16 (tu puoi sempre accedere). Poi copia qui il suo client ID, e il suo client secret se Trakt ne mostra uno.',
      traktOlderApps:
        'Le applicazioni create prima di ottobre 2026 continuano a funzionare con il loro client secret e il loro redirect URI, urn:ietf:wg:oauth:2.0:oob; collegale al tuo account GitHub entro il 1° gennaio 2027, altrimenti Trakt non farà più accedere gli utenti. Un account Trakt gratuito collega una sola app della community alla volta: un utente che ne ha già collegata un’altra deve scollegarla su Trakt, in Settings › Connected apps, oppure usare Trakt VIP.',
      redirectUri: 'Redirect URI da inserire nell’applicazione',
      traktClientId: 'Client ID Trakt',
      traktClientIdHelp:
        'Lascia vuoto per disattivare Trakt. Gli utenti possono collegarsi una volta salvato il client ID.',
      traktClientSecret: 'Client secret Trakt',
      traktClientSecretHelp:
        'Facoltativo: solo le applicazioni create prima di ottobre 2026 ne hanno uno.',
      simklSetup:
        'Crea un’applicazione su simkl.com, in Settings, Developer, Create new app, di tipo «TV, devices & command line» (AUTH V2 di Simkl; non richiede un redirect URI, e i client ID delle vecchie applicazioni AUTH V1 vengono rifiutati). Dalle un nome qualsiasi, poi copia qui il suo client ID.',
      simklClientId: 'Client ID Simkl',
      simklClientIdHelp: 'Lascia vuoto per disattivare Simkl. Non serve alcun client secret.',
      lastFmSetup:
        'Crea un account API su last.fm, all’indirizzo last.fm/api/account/create. Dagli un nome qualsiasi e lascia vuoto il callback URL: gli utenti autorizzano Polyfin su Last.fm, e Polyfin chiede direttamente a Last.fm la loro sessione. Poi copia qui la sua chiave API e il suo shared secret.',
      lastFmApiKey: 'Chiave API Last.fm',
      lastFmApiKeyHelp:
        'Lascia vuoto per disattivare Last.fm. Gli utenti possono collegarsi una volta salvati sia la chiave API sia lo shared secret.',
      lastFmSecret: 'Shared secret Last.fm',
      lastFmSecretHelp:
        'Mostrato nella pagina del tuo account API su last.fm, sotto la chiave API.',
      aniListSetup:
        'Crea un’applicazione su anilist.co, in Settings, Developer, Create New Client. Dalle un nome qualsiasi e, come redirect URL, l’indirizzo qui sotto, dove AniList mostra agli utenti il codice da incollare in Polyfin. Poi copia qui il suo client ID e il suo client secret.',
      aniListClientId: 'Client ID AniList',
      aniListClientIdHelp:
        'Lascia vuoto per disattivare AniList. Gli utenti possono collegarsi una volta salvati sia il client ID sia il client secret.',
      aniListClientSecret: 'Client secret AniList',
      aniListClientSecretHelp:
        'Mostrato nella pagina dell’applicazione su anilist.co, sotto il client ID.',
      myAnimeListSetup:
        'Crea un’applicazione su myanimelist.net, in Account Settings, API, Create ID, di tipo «web». Dalle un nome qualsiasi e, come redirect URL, l’indirizzo qui sotto: MyAnimeList vi rimanda i browser degli utenti dopo che hanno autorizzato Polyfin. Basta che lo raggiungano i loro browser. Poi copia qui il suo client ID e il suo client secret.',
      myAnimeListRedirectHelp:
        'L’indirizzo pubblico di questo server in Impostazioni › Notifiche, altrimenti l’indirizzo che stai usando ora.',
      myAnimeListClientId: 'Client ID MyAnimeList',
      myAnimeListClientIdHelp:
        'Lascia vuoto per disattivare MyAnimeList. Gli utenti possono collegarsi una volta salvati sia il client ID sia il client secret.',
      myAnimeListClientSecret: 'Client secret MyAnimeList',
      myAnimeListClientSecretHelp:
        'Mostrato nella pagina dell’applicazione su myanimelist.net, sotto il client ID.',
    },
    title: 'Impostazioni',
    description: 'Opzioni che si applicano all’intero server.',
    serverName: 'Nome del server',
    serverNameHelp: (r: RangeText) =>
      `Da ${r.min} a ${r.max} caratteri, mostrato nelle applicazioni Jellyfin.`,
    quickConnect: 'Consenti Quick Connect',
    quickConnectHelp:
      'Permette alle applicazioni per TV e telefono di accedere con un codice approvato qui: 6 cifre per le applicazioni Jellyfin, 8 per le app di Silo per TV finché le app di Silo sono consentite.',
    language: 'Lingua dei nomi generati',
    languageHelp:
      'Polyfin assegna da sé alcuni nomi nelle applicazioni Jellyfin: le stagioni («Stagione 1», «Speciali»), gli episodi senza titolo e il tipo aggiunto alle librerie con lo stesso nome («Popolari (Film)»).',
    ratingCountry: 'Paese delle classificazioni',
    ratingCountryHelp:
      'Polyfin mostra e valuta la classificazione di ogni titolo per questo paese: le applicazioni mostrano la sua classificazione lì, come VM14 in Italia, e i limiti di età degli utenti si scelgono tra le sue classificazioni. Cambiarlo può allentare o restringere i limiti, perché un titolo può esservi classificato per un pubblico più giovane o più adulto. I titoli vengono riletti nel tempo, quindi le loro classificazioni cambiano a poco a poco.',
    legacyAuthorization: 'Consenti l’autorizzazione legacy',
    legacyAuthorizationHelp:
      'Accetta le vecchie intestazioni X-Emby-*, il parametro api_key e lo schema Emby per le applicazioni che ne hanno ancora bisogno. Disattivato per impostazione predefinita, come in Jellyfin 12.4.',
    siloApps: 'Consenti le app di Silo',
    siloAppsHelp:
      'Permette alle app di Silo per iPhone, iPad, Apple TV, Mac e Android di accedere e riprodurre, tramite l’API di Silo in /api/v2, come le app Jellyfin, entro i limiti di ciascun utente. Disattivato, quell’API non risponde.',
    moonfin: 'Offri il compagno di Moonfin',
    moonfinHelp:
      'Le app di Moonfin trovano allora il compagno proprio di Polyfin: le impostazioni di ciascun utente sincronizzate tra i suoi dispositivi, le valutazioni di MDBList e gli extra di TMDB. Le altre app non notano alcun cambiamento. Ogni utente può essere impostato a parte nella sua pagina, in Utenti.',
    moonfinDefaults: {
      title: 'Valori predefiniti di Moonfin',
      help: 'Le impostazioni che le app di Moonfin prendono per ciò che un utente non ha mai impostato. Globale vale per ogni dispositivo; TV, Desktop e Mobile prevalgono su di esso per quel tipo di dispositivo.',
      profiles: 'Profili',
      count: (count: number) =>
        count === 0
          ? 'Nessuna impostazione definita'
          : count === 1
            ? '1 impostazione definita'
            : `${count} impostazioni definite`,
      take: 'Prendi da un account',
      takeTitle: (profile: string) => `Prendi il profilo ${profile} da un account`,
      takeHelp: (profile: string) =>
        `Le impostazioni sincronizzate di un account, nel profilo scelto, sostituiscono i valori predefiniti del profilo ${profile}, modifiche non salvate comprese. Le chiavi API e gli elementi nascosti propri dell’account restano fuori.`,
      account: 'Account',
      from: 'Il suo profilo',
      copy: 'Copia',
      copied: (profile: string) => `Valori predefiniti del profilo ${profile} presi dall’account.`,
      noAccounts:
        'Nessun account ha ancora impostazioni sincronizzate. Configura prima Moonfin su un account.',
      editor: (profile: string) => `Valori predefiniti del profilo ${profile} in JSON`,
      editorHelp:
        'Un oggetto JSON delle impostazioni di Moonfin, con i loro nomi nell’app. Un’impostazione assente resta a scelta dell’utente. Le chiavi API e gli elementi nascosti propri di un utente non vengono mai tenuti qui.',
      notObject: 'Scrivi un oggetto JSON, tra { e }.',
      apply: 'Applica agli utenti',
      applyHelp:
        'Scrive i valori predefiniti salvati nelle impostazioni di ogni utente che ha sincronizzato, ogni profilo nello stesso profilo.',
      saveFirst:
        'Salva o annulla prima le modifiche: gli utenti ricevono i valori predefiniti salvati.',
      applyTitle: 'Applicare i valori predefiniti agli utenti?',
      applyIntro:
        'I valori predefiniti salvati vanno nelle impostazioni di ogni utente che ha sincronizzato, ogni profilo nello stesso.',
      applyMode: 'Modo',
      merge: 'Unisci',
      reset: 'Sostituisci',
      mergeHelp:
        'Ogni impostazione definita dai valori predefiniti prende il loro valore; gli utenti tengono le altre impostazioni.',
      resetHelp:
        'Le impostazioni di ogni utente diventano i valori predefiniti; restano solo le sue chiavi API e i suoi elementi nascosti. Non si può annullare.',
      applyConfirm: 'Applica',
      applied: (count: number) =>
        count === 0
          ? 'Nessun utente aveva impostazioni sincronizzate.'
          : count === 1
            ? '1 utente aggiornato.'
            : `${count} utenti aggiornati.`,
    },
    moonfinMessages: {
      title: 'Messaggi alle app di Moonfin',
      help: 'Avvisi per gli utenti delle app di Moonfin, mostrati nella loro finestra dei messaggi in questo ordine. Ogni utente riceve solo i messaggi destinati a lui, tra le loro date, anche se la sua app era chiusa quando li hai scritti.',
      loading: 'Caricamento dei messaggi…',
      empty: 'Nessun messaggio',
      emptyHint:
        'Scrivi un messaggio per avvisare gli utenti di un cambiamento, una manutenzione o una novità.',
      add: 'Scrivi un messaggio',
      addTitle: 'Scrivi un messaggio',
      editTitle: (name: string) => `Modifica ${name}`,
      untitled: 'Messaggio senza titolo',
      edit: 'Modifica',
      delete: 'Elimina',
      deleteTitle: (name: string) => `Eliminare ${name}?`,
      deleteBody: 'Il messaggio sparisce subito dalle app degli utenti a cui era destinato.',
      deleted: (name: string) => `${name} eliminato.`,
      saved: (name: string) => `${name} salvato. Le app aperte lo mostrano subito.`,
      create: 'Invia',
      creating: 'Invio…',
      titleLabel: 'Titolo',
      body: 'Messaggio',
      bodyHelp: (length: number, max: number) =>
        `Markdown: **grassetto**, *corsivo*, elenchi, [link](https://…). ${length} di ${max} caratteri.`,
      noText: 'Scrivi un titolo o un messaggio.',
      preview: 'Anteprima',
      previewEmpty: 'Il messaggio compare qui mentre lo scrivi.',
      color: 'Colore',
      colors: { white: 'Bianco', blue: 'Blu', green: 'Verde', yellow: 'Giallo', red: 'Rosso' },
      delivery: 'Come arriva',
      deliveries: { inbox: 'Indicatore sul menu', popup: 'Si apre da solo' },
      deliveryHelp: {
        inbox: 'Il pulsante dei messaggi lo mostra non letto finché l’utente non lo apre.',
        popup: 'La finestra dei messaggi si apre da sola, una volta, appena l’app lo riceve.',
      },
      audience: 'Per',
      audiences: { all: 'Tutti', users: 'Utenti scelti', admins: 'Amministratori' },
      noUser: 'Scegli almeno un utente.',
      users: 'Utenti',
      findUser: 'Trova un utente',
      chosenCount: (count: number) =>
        count === 0
          ? 'Nessun utente scelto'
          : count === 1
            ? '1 utente scelto'
            : `${count} utenti scelti`,
      noUserFound: 'Nessun utente ha questo nome.',
      administrator: 'Amministratore',
      dates: 'Quando',
      start: 'Dal',
      end: 'Fino al',
      datesHelp: 'Nel tuo fuso orario. Vuoto: da subito e senza fine.',
      dateOrder: 'La fine deve venire dopo l’inizio.',
      link: 'Pulsante del link',
      linkHelp: 'Facoltativo: un pulsante sotto il messaggio che apre un indirizzo web.',
      linkLabel: 'Testo del pulsante',
      linkUrl: 'Indirizzo',
      linkInvalid: 'Scrivi un indirizzo che inizi con http:// o https://.',
      linkHalf: 'Dai al pulsante un testo e un indirizzo, o nessuno dei due.',
      shownToAll: 'Per tutti',
      shownToAdmins: 'Per gli amministratori',
      shownToUsers: (names: string[]) =>
        names.length <= 3
          ? `Per ${names.join(', ')}`
          : `Per ${names.slice(0, 2).join(', ')} e altri ${names.length - 2}`,
      someone: 'un utente sconosciuto',
      from: (date: string) => `dal ${date}`,
      until: (date: string) => `fino al ${date}`,
      popupBadge: 'Si apre da solo',
      states: { scheduled: 'Programmato', ended: 'Terminato' },
    },
    updateCheck: 'Controlla nuove versioni',
    updateCheckHelp:
      'Una volta al giorno, e poco dopo l’avvio, Polyfin chiede a GitHub la sua ultima release, inviando solo la propria versione. Una versione più recente compare nella Home e in Sistema › Stato di salute, e viene inviata alle notifiche Nuova versione. Se disattivato, Polyfin non contatta mai GitHub.',
    includePrereleases: 'Includi le versioni preliminari',
    includePrereleasesHelp:
      'La ricerca di nuove versioni e gli aggiornamenti di Polyfin Desktop considerano anche le versioni preliminari, come 1.4.0-rc.1: una più recente compare nella Home e in Sistema › Stato di salute, e Polyfin Desktop propone di installarla. Le versioni preliminari servono a provare ciò che arriva e possono avere bug. Se disattivato, contano solo le release.',
    restartConfirmed: 'Polyfin viene riavviato quando si ferma',
    restartConfirmedHelp:
      'Attivalo quando il container di Polyfin ha una politica di riavvio che lo riavvia, come unless-stopped, always o on-failure, o quando lo fa il suo gestore di servizi. Senza il socket Docker, che non riceve mai, Polyfin non vede la politica di riavvio del suo container: finché è disattivato, Riavvia nella Home avverte che Polyfin potrebbe non tornare.',
    updateToolUrl: 'Indirizzo dello strumento di aggiornamento',
    updateToolUrlHelp:
      'L’API di aggiornamento di uno strumento che esegui accanto a Polyfin per aggiornarne il container, come http://updater:8080/v1/update. Aggiorna ora, nella Home, gli invia una richiesta POST senza corpo. Vuoto, il pulsante non compare.',
    updateToolToken: 'Token dello strumento di aggiornamento',
    updateToolTokenHelp:
      'Inviato come intestazione Authorization: Bearer con ogni richiesta, se lo strumento ne chiede uno. Cifrato se il server ha una POLYFIN_SECRET_KEY, come gli altri segreti, e salvato così com’è altrimenti.',
    localDiscovery: 'Rispondi al rilevamento sulla rete locale',
    localDiscoveryHelp:
      'Le applicazioni Jellyfin ed Emby che cercano server sulla rete locale trovano Polyfin e lo elencano, così non serve digitarne l’indirizzo. Chiedono sulla porta UDP 7359, e Polyfin risponde solo agli indirizzi della rete locale. Si applica subito, senza riavvio. In Docker serve la rete host o la porta pubblicata 7359/udp: consulta la documentazione di installazione.',
    localAddress: 'Indirizzo sulla rete locale',
    localAddressHelp:
      'L’indirizzo con cui le applicazioni della rete locale raggiungono Polyfin, ad esempio http://192.168.1.10:8096. Le risposte al rilevamento lo forniscono, e le applicazioni Jellyfin lo leggono come indirizzo locale del server. Se vuoto, le risposte forniscono l’indirizzo dell’interfaccia di rete che raggiunge l’applicazione, che è corretto a meno che Polyfin non giri in una rete bridge di Docker: in tal caso, inserisci l’indirizzo dell’host e la porta di Polyfin.',
    torrents: {
      description:
        'Alcuni add-on elencano torrent anziché link. Polyfin può riprodurli: entra nello swarm di un torrent solo mentre una riproduzione lo legge, e instrada tutto il suo traffico su un unico percorso, un’interfaccia di rete come quella di una VPN, un proxy SOCKS5 o un tunnel WireGuard che Polyfin gestisce da sé. Nulla viene mai inviato per un’altra via. I pezzi vengono conservati entro lo Spazio su disco per i file in lettura, in Impostazioni › Riproduzione.',
      play: 'Riproduci stream torrent',
      playHelp:
        'Disattivato per impostazione predefinita. Riprodurre un torrent lo scarica da altri peer e condivide quanto scaricato finché il limite di upload lo consente: sei tu a rispondere di ciò che questo server scarica e condivide. Gli utenti devono anche avere Può riprodurre stream torrent, nella loro pagina in Utenti. Richiede un percorso.',
      route: 'Percorso',
      routeHelp:
        'Ogni socket dei torrent, per peer, tracker e DHT, passa solo da qui. Quando non è disponibile, le versioni torrent restano elencate ma non partono: una riproduzione le salta, e un torrent già in riproduzione continua durante una breve interruzione. Sistema › Stato di salute ne indica il motivo.',
      routeHelpNoInterface:
        'Ogni socket dei torrent, per peer, tracker e DHT, passa solo da qui. Questo sistema non vincola socket a un’interfaccia di rete, cosa che fa solo Linux, come in Polyfin Desktop per Windows e macOS: un proxy SOCKS5 o un tunnel WireGuard trasporta i torrent. Quando non è disponibile, le versioni torrent restano elencate ma non partono: una riproduzione le salta, e un torrent già in riproduzione continua durante una breve interruzione. Sistema › Stato di salute ne indica il motivo.',
      routes: {
        interface: 'Interfaccia di rete',
        proxy: 'Proxy SOCKS5',
        wireguard: 'Tunnel WireGuard',
      },
      interface: 'Interfaccia di rete per i torrent',
      interfaceHelp:
        'Il suo nome, ad esempio wg0. Ogni socket dei torrent viene vincolato a essa, e i nomi dei tracker vengono risolti attraverso di essa. Solo Linux. In Docker, il container deve vedere l’interfaccia: consulta la documentazione sui torrent.',
      proxy: 'Proxy SOCKS5 per i torrent',
      proxyHelp:
        'Il suo indirizzo e la sua porta, ad esempio 10.0.0.2:1080. Peer e tracker HTTP passano tramite il suo CONNECT. I tracker UDP, il DHT e uTP richiedono il suo UDP ASSOCIATE, e senza di esso restano disattivati. Attraverso un proxy, nessun peer può connettersi in ingresso.',
      proxyUser: 'Utente del proxy',
      proxyUserHelp: 'Vuoto se il proxy non lo richiede.',
      proxyPassword: 'Password del proxy',
      proxyPasswordHelp: 'Memorizzata cifrata quando POLYFIN_SECRET_KEY è impostata.',
      wireGuard: 'Configurazione WireGuard',
      wireGuardHelp:
        'Incolla il file .conf che il tuo provider VPN fornisce per WireGuard. Polyfin gestisce il tunnel da sé, solo per i torrent, senza nulla da configurare su questo sistema. I nomi dei tracker vengono risolti attraverso il tunnel dai suoi server DNS, mai in altro modo. Nessun peer può connettersi dall’esterno. Salvata cifrata quando POLYFIN_SECRET_KEY è impostata, e mai più mostrata.',
      wireGuardSaved: (endpoint: string, addresses: string) =>
        `Una configurazione è salvata: server ${endpoint}, indirizzi ${addresses}.`,
      wireGuardDns: (servers: string) =>
        `I nomi dei tracker vengono risolti da ${servers}, attraverso il tunnel.`,
      wireGuardNoDns:
        'Non indica alcun server DNS: i tracker indicati da un nome host non vengono raggiunti, quelli indicati da un indirizzo sì.',
      wireGuardReplace: 'Incolla un’altra configurazione per sostituire quella salvata.',
      downloadLimit: 'Limite di download (Mbps)',
      downloadLimitHelp: (r: RangeText) =>
        `0 significa nessun limite. Da 0 a ${r.max}; ${r.default} per impostazione predefinita.`,
      uploadLimit: 'Limite di upload (Mbps)',
      uploadLimitHelp: (r: RangeText) =>
        `Con 0 non si condivide nulla, e i peer favoriscono chi condivide, quindi l’avvio può essere più lento. La condivisione si interrompe al termine della riproduzione. Da 0 a ${r.max}; ${r.default} per impostazione predefinita.`,
      atOnce: 'Torrent contemporanei',
      atOnceHelp: (r: RangeText) =>
        `Quanti torrent possono essere attivi contemporaneamente, per tutti gli utenti insieme. Al limite, un titolo riproduce un’altra delle sue versioni che non sia un torrent, oppure risulta non riproducibile per ora; un posto si libera quando un torrent si ferma, 30 secondi dopo la sua riproduzione, o subito quando lo stesso dispositivo o utente riproduce un altro titolo. 0 significa nessun limite. Da 0 a ${r.max}; ${r.default} per impostazione predefinita.`,
      trackers: 'Tracker aggiunti a ogni torrent',
      trackersHelp: (r: RangeText) =>
        `URL di annuncio, uno per riga, come udp://tracker.example:1337/announce. Polyfin chiede loro i peer di ogni torrent, oltre ai tracker indicati dal suo add-on: così un torrent che l’add-on elenca senza alcun tracker non dipende solo dalla DHT. HTTP, HTTPS e UDP; al massimo ${r.max}. Un torrent privato interroga solo i propri tracker. Vuoto per impostazione predefinita: Polyfin non include alcun elenco.`,
    },
    dlna: {
      title: 'DLNA',
      description:
        'TV, ricevitori, console e lettori della rete locale che non hanno un’applicazione Jellyfin possono sfogliare e riprodurre le librerie tramite DLNA. Un dispositivo non può accedere: ognuno mostra le librerie dell’utente scelto per esso, con i limiti di quell’utente.',
      share: 'Condividi le librerie tramite DLNA',
      shareHelp:
        'Annuncia Polyfin ai dispositivi della rete locale sulla porta UDP 1900 e risponde solo a loro. Si applica subito, senza riavvio. In Docker serve la rete dell’host o una rete che dia al container un proprio indirizzo: vedi la documentazione DLNA.',
      name: 'Nome sulla rete',
      nameHelp: 'Il nome con cui i dispositivi elencano Polyfin. Se vuoto, il nome del server.',
      newDevicesUser: 'Mostra ai nuovi dispositivi le librerie di',
      newDevicesUserHelp:
        'L’utente di cui un dispositivo visto per la prima volta mostra le librerie. Con «Nessuno», un nuovo dispositivo vede un server vuoto finché non scegli un utente per esso qui sotto.',
      noOne: 'Nessuno',
      markPlayed: 'Segna come visto ciò che riproducono i dispositivi DLNA',
      markPlayedHelp:
        'I dispositivi non comunicano la posizione: un titolo conta come visto quando il dispositivo ne ha letto più di «Segna come visto dopo (%)». I dispositivi leggono in anticipo, quindi un titolo può essere segnato troppo presto.',
      devices: 'Dispositivi',
      devicesEmpty: 'Nessun dispositivo ha ancora richiesto nulla.',
      device: 'Dispositivo',
      address: 'Indirizzo',
      model: 'Modello',
      lastSeen: 'Ultimo accesso',
      showsLibrariesOf: 'Mostra le librerie di',
      blocked: 'Bloccato',
      profile: 'Profilo',
      automaticProfile: (name: string) => `Automatico (${name})`,
      forget: 'Dimentica',
      profiles: 'Profili',
      profilesHelp:
        'I profili usano il formato XML del plugin DLNA di Jellyfin. Un dispositivo riceve il primo che corrisponde a ciò che invia, prima i profili aggiunti, altrimenti quello generico.',
      builtin: 'Integrato',
      addProfile: 'Aggiungi un profilo',
      replaceProfile: 'Sostituisci',
      removeProfile: 'Rimuovi',
      profileXml: 'XML del profilo',
      devicesHelp:
        'I dispositivi della rete locale che hanno richiesto qualcosa a Polyfin, dall’ultimo visto, ciascuno riconosciuto dal suo indirizzo. Le modifiche si applicano subito.',
      devicesLabel: 'Dispositivi DLNA',
      automatic: 'Automatico',
      deviceSaved: (name: string) => `${name} salvato.`,
      forgetTitle: (name: string) => `Dimenticare ${name}?`,
      forgetBody:
        'Polyfin dimentica l’utente, il blocco e il profilo scelti per esso. Se richiede di nuovo qualcosa, è un nuovo dispositivo e mostra le librerie dell’utente scelto per i nuovi dispositivi.',
      forgotten: (name: string) => `${name} dimenticato.`,
      profilesLabel: 'Profili DLNA',
      added: 'Aggiunto',
      viewXml: 'Visualizza XML',
      profileXmlHelp:
        'Incolla l’XML di un profilo creato per il plugin DLNA di Jellyfin, oppure apri il suo file.',
      openFile: 'Apri un file',
      add: 'Aggiungi',
      adding: 'Aggiunta…',
      replacing: 'Sostituzione…',
      profileAdded: (name: string) => `Profilo ${name} aggiunto.`,
      profileReplaced: (name: string) => `Profilo ${name} sostituito.`,
      removeTitle: (name: string) => `Rimuovere il profilo ${name}?`,
      removeBody:
        'I dispositivi a cui è imposto ricevono di nuovo un profilo scelto in base a ciò che inviano.',
      profileRemoved: (name: string) => `Profilo ${name} rimosso.`,
    },
    metrics: 'Esponi le metriche',
    metricsHelp:
      'Fornisce le metriche di Polyfin a Prometheus su /metrics: riproduzioni, conversioni, richieste agli add-on, importazioni, notifiche, richieste HTTP, scansioni, database, spazio su disco e processo. Non indicano alcun utente, titolo, indirizzo o dispositivo. Prometheus invia il token delle metriche con ogni richiesta; senza di esso, /metrics risponde 401, e finché questa opzione è disattivata, 404.',
    metricsToken: 'Token delle metriche',
    metricsTokenHelp:
      'Creato da Polyfin la prima volta che le metriche vengono attivate. Prometheus lo invia come token bearer: consulta la documentazione di amministrazione per una configurazione di raccolta.',
    metricsTokenPending: 'Polyfin crea il token delle metriche al salvataggio.',
    newMetricsToken: 'Crea un nuovo token',
    newMetricsTokenTitle: 'Creare un nuovo token delle metriche?',
    newMetricsTokenConfirm:
      'Il token attuale smette subito di funzionare: Prometheus ha bisogno di quello nuovo per leggere le metriche.',
    newMetricsTokenMade: 'Nuovo token delle metriche creato',
    signingSecret: 'Segreto di firma',
    signingSecretHelp:
      'Polyfin firma gli indirizzi che dà alle app per riprodurre e per mostrare le immagini, con un segreto conservato nel suo database. Con POLYFIN_SECRET_KEY, una copia del database da sola non firma nulla; senza, il segreto è leggibile quanto il resto del database. Creane uno nuovo se una copia del database o un backup può essere finito in altre mani: Polyfin si riavvia, e ogni indirizzo firmato prima smette di funzionare.',
    newSigningSecret: 'Crea un nuovo segreto di firma',
    legacyWarningTitle: 'Avviso di sicurezza',
    legacyWarning:
      'I metodi legacy possono inviare le credenziali negli URL, che finiscono nei log, nella cronologia del browser e nei proxy. Attiva questa opzione solo se un’applicazione che usi non riesce ad accedere in altro modo.',
    prepareAhead: 'Prepara la riproduzione in anticipo',
    prepareAheadHelp:
      'Polyfin legge il file appena si apre la pagina di un titolo e prepara l’episodio successivo verso la fine di quello in corso, così la riproduzione parte subito. Elenca inoltre in anticipo le versioni dei titoli in «Continua a guardare» e «Prossimo», e dei primi titoli delle altre righe della Home, così le loro pagine le mostrano subito. Questo invia qualche richiesta in più alle tue origini, anche per titoli aperti ma non riprodotti, e qualche decina all’ora al massimo a ogni add-on per le altre righe.',
    transcoding: 'Conversione (transcodifica)',
    transcodingHelp:
      'Ricodifica video e audio per le applicazioni che non riescono a riprodurre un file così com’è. Se disattivata, le applicazioni riproducono i file così come sono o semplicemente reimpacchettati senza ricodifica, e un titolo che un’applicazione non può riprodurre in questo modo non partirà su quell’applicazione. Questo vale anche per le registrazioni convertite in HEVC, sulle applicazioni che non riproducono HEVC.',
    analysisTimeout: 'Tempo massimo per analizzare una versione',
    analysisTimeoutHelp: (r: RangeText) =>
      `Prima di una prima riproduzione, Polyfin analizza il file o il canale per sapere come riprodurlo. Se l’origine non risponde entro questo numero di secondi, Polyfin rinuncia a quella versione e passa alla successiva. Un numero più basso passa oltre prima, ma può rinunciare a origini lente che avrebbero funzionato. Un canale viene analizzato per 8 secondi al massimo. Da ${r.min} a ${r.max} secondi; ${r.default} per impostazione predefinita.`,
    versionAttempts: 'Versioni provate quando una non funziona',
    versionAttemptsHelp: (r: RangeText) =>
      `Quando un’applicazione riproduce un titolo senza scegliere una versione, Polyfin prova le versioni in ordine finché una funziona, ma ne analizza al massimo questo numero. Vengono provate anche le versioni già analizzate, perché non costano nulla. Un numero più alto trova più spesso una versione funzionante, ma un titolo che non si riproduce impiega più tempo a segnalarlo. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    preferDirectPlay: 'Preferisci le versioni che l’applicazione riproduce senza conversione',
    preferDirectPlayHelp:
      'Quando un’applicazione riproduce un titolo senza scegliere una versione, Polyfin sceglie la versione che costa meno all’applicazione riprodurre: così com’è, poi semplicemente reimpacchettata, poi con il solo audio convertito, poi con il video convertito, un file entro il limite di bitrate dell’applicazione prima di uno oltre. Le versioni dello stesso costo mantengono il loro ordine, e una versione meno costosa viene scelta solo se riproduce altrettanto bene le lingue dell’utente. Una volta che un’applicazione ha riprodotto qualcosa dall’avvio del server, anche i suoi menu delle versioni elencano le versioni in quell’ordine, così la riproduzione parte dalla versione che il menu mostra. Gli utenti con «Riproduci prima i file locali» mantengono prima i loro file locali. Le versioni non ancora analizzate contano come versioni che richiedono una conversione finché una riproduzione, o «Prepara la riproduzione in anticipo», non le analizza.',
    sendAppsToSource: 'Invia le applicazioni all’origine',
    sendAppsToSourceHelp:
      'Quando un’applicazione riproduce una versione così com’è e può raggiungere la sua origine, Polyfin può inviare l’applicazione all’indirizzo dell’origine invece di far passare lo stream dal server. Solo i proprietari: gli amministratori vengono inviati agli add-on del server, e gli utenti ai propri add-on; le origini IPTV passano sempre dal server, come gli add-on del server per gli utenti che non sono amministratori. Tutti: ogni utente viene inviato a ogni origine, IPTV compresa, il che fa risparmiare la banda del server, ma gli utenti che riproducono da un’origine ne vedono allora l’indirizzo, con la chiave, il nome dell’account o la password che contiene. Nessuno: ogni riproduzione passa dal server, comprese quelle degli amministratori, così un account di un provider utilizzabile da un solo indirizzo vede solo quello del server. Ogni riproduzione che passa dal server usa la sua banda, in entrata e in uscita. Solo i proprietari per impostazione predefinita.',
    sendToSourceChoices: { owners: 'Solo i proprietari', everyone: 'Tutti', none: 'Nessuno' },
    versionNames: 'Nomi delle versioni',
    versionNamesHelp:
      'I nomi brevi sono scritti da Polyfin in base a ciò che sa di ogni versione, uguali in ogni app, come «4K · DV · HEVC · Atmos 7.1 · IMAX · FR EN · 58 GB · Add-on»: risoluzione, HDR, codec video, audio, edizione, lingue audio, dimensione, «In cache» quando l’add-on dice che il suo provider ha il file pronto, e add-on. Due versioni non hanno mai lo stesso nome.',
    versionNameChoices: { addon: 'Come li scrive l’add-on', short: 'Brevi' },
    nameHowVersionsPlay: 'Indica nei nomi delle versioni come vengono riprodotte',
    nameHowVersionsPlayHelp:
      'I nomi delle versioni terminano con il modo in cui l’applicazione riproduce ciascuna: «(riproduzione diretta)», «(stream diretto)» quando viene copiata senza conversione, «(convertita: motivo)» con la richiesta dell’applicazione, HDR, il limite di qualità, i sottotitoli, il video o l’audio come motivo, oppure «(non riproducibile qui)». Polyfin lo stabilisce in base al profilo del dispositivo inviato dall’applicazione alla sua ultima riproduzione su quel dispositivo o, prima, nelle capacità della sua sessione, e lo conserva anche dopo un riavvio finché il dispositivo non si disconnette, quindi i nomi non indicano nulla finché l’applicazione non ha riprodotto qualcosa una volta su quel dispositivo, a meno che le sue capacità portassero un profilo. Le versioni analizzate o descritte lo indicano con esattezza: quella che una riproduzione legge per prima all’apertura di un titolo, con «Prepara la riproduzione in anticipo» attivo, le successive solo se non riesce, e fino a tre durante una riproduzione. Le altre ricevono una stima dalle loro etichette, come «(probabilmente convertita: audio)», quando queste nominano i codec video e audio; può essere sbagliata. Per indicazioni esatte prima di una riproduzione, attiva «Descrivi le versioni con RemuxDB», che invia gli identificativi IMDb dei titoli a terzi. I nomi sono nella lingua dei nomi generati. Per questo non viene letto nulla.',
    hiddenVersionsGroup: 'Versioni nascoste',
    versionOrder: {
      label: 'Ordina le versioni per',
      help: 'Ogni criterio raggruppa le versioni di un film o di un episodio, e quello successivo le ordina all’interno di ciascun gruppo; le versioni a pari merito mantengono l’ordine degli add-on. La prima versione è quella avviata da Riproduci, e le versioni provate quando non funziona vengono subito dopo. Polyfin si basa su ciò che sa di una versione senza leggere il file: la sua analisi dopo la riproduzione, altrimenti la descrizione di RemuxDB, altrimenti le parole delle sue etichette. Una versione di cui un criterio non sa nulla viene dopo le altre. La lingua audio preferita è quella di ciascun utente, impostata nella sua applicazione, altrimenti la Lingua audio predefinita: prima le versioni note in quella lingua, poi quelle etichettate MULTI o DUAL, poi quelle di lingua sconosciuta. In Il mio account, un utente può anche preferire una regione audio, come il francese del Québec: tra le versioni nella sua lingua, prima quelle di quella regione, poi quelle di regione sconosciuta. «Prima quelle in cache presso il provider» e «Prima quelle con più seeder» si basano su ciò che l’add-on dice di ogni versione: se il suo provider ha il file pronto, e i seeder che indica o scrive nelle etichette. Senza criteri, le versioni che un add-on dice non in cache vengono dopo le altre. Finché la pagina di un titolo è aperta, le versioni mostrate mantengono la loro posizione.',
      none: 'Nessuno: le versioni mantengono l’ordine degli add-on, quelle che un add-on dice non in cache per ultime.',
      add: 'Aggiungi un criterio',
      remove: (name: string) => `Rimuovi «${name}»`,
      criterion: (position: number) => `Criterio ${position}`,
      sourceTiesOnly: (position: number) =>
        `«Origine, nell’ordine sottostante» è il criterio ${position}: ordina solo le versioni a pari merito per i criteri sopra, quindi le versioni di una cartella in cima all’ordine delle origini possono comunque venire dopo altre. Spostalo al criterio 1 per mettere per prime le versioni di un’origine.`,
      criteria: {
        language: 'Lingua audio preferita',
        'resolution-high': 'Risoluzione, prima la più alta',
        'resolution-low': 'Risoluzione, prima la più bassa',
        'size-large': 'Dimensione del file, prima la più grande',
        'size-small': 'Dimensione del file, prima la più piccola',
        codec: 'Codec video, nell’ordine sottostante',
        'hdr-first': 'Prima HDR e Dolby Vision',
        'hdr-last': 'HDR e Dolby Vision per ultimi',
        source: 'Origine, nell’ordine sottostante',
        'size-per-minute': 'Dimensione al minuto di durata, come impostato sotto',
        tier: 'Origine della copia: disco, Blu-ray, web, DVD, poi TV',
        audio: 'Audio: lossless e Atmos per primi, poi più canali',
        edition: 'Edizione, nell’ordine sottostante',
        labels: 'Punteggio delle regole sulle etichette, il più alto per primo',
        cached: 'Prima quelle in cache presso il provider',
        seeders: 'Prima quelle con più seeder',
      },
    },
    versionCodecOrder: {
      label: 'Ordine dei codec video',
      help: 'L’ordine in cui il criterio «Codec video» dispone le versioni.',
    },
    versionSourceOrder: {
      label: 'Ordine delle origini',
      help: 'L’ordine in cui il criterio «Origine» dispone le versioni: gli add-on e le cartelle del server che forniscono versioni di film ed episodi. Un’origine aggiunta in seguito va in fondo finché non la sposti, e gli add-on personali degli utenti vengono dopo le origini del server. Cambia solo l’ordine delle versioni: descrizioni, sottotitoli e risultati di ricerca seguono l’ordine di Contenuti › Origini.',
      none: 'Nessuna origine del server fornisce ancora versioni di film o episodi.',
      dragHandle: (name: string) => `Trascina ${name}`,
    },
    versionEditionOrder: {
      label: 'Ordine delle edizioni',
      help: 'L’ordine in cui il criterio Edizione mette le versioni, secondo l’edizione che le loro etichette nominano. Una versione le cui etichette non ne nominano nessuna conta come versione cinematografica.',
    },
    versionEditions: {
      theatrical: 'Versione cinematografica',
      extended: 'Versione estesa',
      directors: 'Director’s cut',
      imax: 'IMAX',
    },
    versionMbPerMinute: 'Dimensione al minuto cercata (MB)',
    versionMbPerMinuteHelp: (r: RangeText) =>
      `Il criterio Dimensione al minuto mette per prime le versioni più vicine a questi megabyte al minuto di durata, per esempio 50 per una buona codifica 1080p; 0 mette per prima la più grande. La durata è quella della versione una volta analizzata, altrimenti quella del titolo. Fino a ${r.max}; ${r.default} di default.`,
    versionCodecs: {
      av1: 'AV1',
      hevc: 'HEVC (H.265)',
      vp9: 'VP9',
      h264: 'H.264 (AVC)',
      vc1: 'VC-1',
      mpeg4: 'MPEG-4 Parte 2 (Xvid, DivX)',
      mpeg2video: 'MPEG-2',
    },
    hideVersionsLarger: 'Nascondi le versioni più grandi di (GB)',
    hideVersionsLargerHelp: (r: RangeText) =>
      `Le versioni che risultano più grandi non vengono elencate da nessuna parte: né nelle pagine dei titoli, né durante la riproduzione, né nei download. Se questa regola e quelle sottostanti nascondessero tutte le versioni di un titolo, nessuna viene nascosta. 0 non ne nasconde nessuna per dimensione. Fino a ${r.max} GB; ${r.default} per impostazione predefinita.`,
    hiddenVersionCodecs: 'Nascondi questi codec video',
    hiddenVersionCodecsHelp:
      'Le versioni che risultano in questi codec non vengono elencate da nessuna parte.',
    hiddenVersionWords: 'Nascondi le versioni le cui etichette contengono',
    hiddenVersionWordsHelp: (r: RangeText) =>
      `Una parola o frase per riga, cercata senza distinzione tra maiuscole e minuscole nel nome, nella descrizione e nel nome del file di una versione: per gli add-on che indicano nelle etichette che un file non è ancora pronto per la riproduzione. Fino a ${r.max} righe; nessuna per impostazione predefinita.`,
    hiddenReleases: 'Nascondi le release di bassa qualità',
    hiddenReleasesHelp:
      'Le versioni il cui nome o nome del file le indica come uno di questi tipi non vengono elencate da nessuna parte. Un’etichetta conta come parola intera dopo le parole del titolo stesso, senza distinzione tra maiuscole e minuscole: un film intitolato Cam non è una copia da videocamera, né un file .ts un telesync. Nessuno per impostazione predefinita.',
    releaseKinds: {
      cam: 'Copie da videocamera (CAM, HDCAM)',
      telesync: 'Telesync (TS, HDTS, TELESYNC)',
      telecine: 'Telecine (TC, TELECINE)',
      screener: 'Screener (SCR, DVDSCR)',
      early: 'Copie anticipate (R5, WORKPRINT)',
    },
    versionLabelRules: {
      label: 'Regole sulle etichette',
      help: (max: string) =>
        `Ogni regola legge il nome, la descrizione e il nome del file di una versione, senza distinzione tra maiuscole e minuscole: una parola trovata in qualsiasi punto, o un’espressione regolare. Una regola nasconde le versioni che riconosce, dopo le regole per nascondere qui sopra e mai tutte le versioni di un titolo, oppure aggiunge il suo punteggio, da −100 a 100, al loro. Il criterio Punteggio delle regole sulle etichette mette per primo il più alto; senza di esso, il punteggio ordina le versioni dopo gli altri criteri. Fino a ${max} regole; nessuna di default.`,
      none: 'Nessuna regola: le etichette non danno punti.',
      add: 'Aggiungi una regola',
      remove: (position: number) => `Rimuovi la regola ${position}`,
      text: (position: number) => `Parola o espressione della regola ${position}`,
      action: (position: number) => `Cosa fa la regola ${position}`,
      points: (position: number) => `Punteggio della regola ${position}`,
      regex: 'Espressione regolare',
      score: 'Aggiungi un punteggio',
      hide: 'Nascondi',
      wordPlaceholder: 'Parola',
      regexPlaceholder: 'Espressione regolare',
    },
    syncAddonSubtitles: 'Sincronizza i sottotitoli degli add-on',
    syncAddonSubtitlesHelp:
      'Allinea i sottotitoli degli add-on alla versione riprodotta, quando sono in anticipo, in ritardo, o più veloci o più lenti. Alla prima riproduzione di una versione, Polyfin individua in background i momenti con parlato: da un sottotitolo testuale nel file, altrimenti da tre tratti del suo audio, leggendo al massimo 300 MB del file di un add-on. Le versioni torrent sono escluse, perché andrebbero scaricate dal loro swarm. Da quel momento, un sottotitolo che si adatta chiaramente meglio se spostato o accelerato viene fornito sincronizzato, con il nome che termina con «(sincronizzato)».',
    remuxDb: 'Descrivi le versioni con RemuxDB',
    remuxDbHelp:
      'Mostra le tracce audio, dei sottotitoli e video di una versione prima della sua prima riproduzione, come RemuxDB le ha trovate nello stesso file. Quando si aprono i dettagli di un titolo, Polyfin interroga RemuxDB, un database della community, tramite l’identificativo IMDb del titolo, e individua le versioni dai nomi dei file. La riproduzione analizza comunque ogni versione.',
    remuxDbUrl: 'Indirizzo di RemuxDB',
    remuxDbUrlHelp: 'Il server RemuxDB interrogato da Polyfin.',
    playbackHistoryGroup: 'Cronologia di riproduzione',
    playbackHistory: 'Mantieni una cronologia di riproduzione',
    playbackHistoryHelp:
      'Conserva ogni video riprodotto, con chi l’ha riprodotto, su quale applicazione e come, per Sistema › Statistiche e per le statistiche di ciascun utente in Il mio account. Se disattivato, non viene conservato più nulla; ciò che è già conservato resta finché non è troppo vecchio.',
    playbackHistoryDays: 'Giorni di conservazione della cronologia di riproduzione',
    playbackHistoryDaysHelp: (r: RangeText) =>
      `Le riproduzioni più vecchie vengono eliminate. Il controllo avviene ogni giorno. Da ${r.min} a ${r.max}, ${r.default} per impostazione predefinita.`,
    defaultLanguagesGroup: 'Lingue predefinite',
    defaultAudioLanguage: 'Lingua audio predefinita',
    defaultAudioLanguageHelp:
      'Per gli utenti che non hanno scelto una lingua audio nella loro applicazione, Polyfin riproduce la traccia audio in questa lingua quando una versione ne ha una, e mette prima le versioni note in questa lingua quando le versioni sono ordinate per lingua. La scelta di un utente prevale sempre, e la sua applicazione continua a mostrarla come l’ha lasciata. Questa lingua viene prima della traccia che il file indica come predefinita, anche per gli utenti la cui applicazione riproduce la traccia predefinita qualunque sia la sua lingua, un’impostazione attiva finché non la disattivano; un file senza di essa riproduce la traccia indicata. Nessuna per impostazione predefinita.',
    defaultSubtitleLanguage: 'Lingua dei sottotitoli predefinita',
    defaultSubtitleLanguageHelp:
      'Per gli utenti che non hanno scelto una lingua dei sottotitoli nella loro applicazione, Polyfin mostra i sottotitoli in questa lingua secondo la modalità sottotitoli di ciascuno. La scelta di un utente prevale sempre, e la sua applicazione continua a mostrarla come l’ha lasciata. Nessuna per impostazione predefinita.',
    noDefaultLanguage: 'Nessuna',
    publicAddress: 'Indirizzo pubblico',
    publicAddressHelp:
      'L’indirizzo da cui si apre Polyfin, ad esempio https://media.example.org. I link nelle notifiche iniziano con questo indirizzo; se vuoto, i messaggi non contengono link. Quando inizia con https://, «Reindirizza HTTP a HTTPS», in Impostazioni › Sicurezza, punta alla sua porta, 443 se non ne indica una.',
    email: 'Email',
    emailHelp:
      'Le destinazioni email passano da questo server SMTP. Si possono aggiungere dopo aver salvato un server e un indirizzo del mittente.',
    smtpHost: 'Server SMTP',
    smtpHostHelp:
      'Il suo nome host, ad esempio smtp.example.org. Se vuoto, non è possibile aggiungere destinazioni email.',
    smtpPort: 'Porta SMTP',
    smtpPortHelp: 'Di solito 587 con STARTTLS e 465 con TLS dall’inizio.',
    smtpSecurity: 'Crittografia SMTP',
    smtpSecurityHelp:
      'Come viene crittografata la connessione. Con STARTTLS, non viene inviato nulla se il server non lo supporta. Senza crittografia, la password viene inviata solo a questa macchina.',
    smtpSecurities: { starttls: 'STARTTLS', tls: 'TLS dall’inizio', none: 'Nessuna' },
    smtpUser: 'Utente SMTP',
    smtpUserHelp: 'Lascia vuoto per inviare senza accedere.',
    smtpPassword: 'Password SMTP',
    smtpPasswordHelp:
      'Non viene più mostrata. Viene crittografata se il server ha una POLYFIN_SECRET_KEY, e conservata così com’è altrimenti.',
    smtpFrom: 'Indirizzo del mittente',
    smtpFromHelp: 'L’indirizzo da cui provengono i messaggi, ad esempio polyfin@example.org.',
    smtpFromName: 'Nome del mittente',
    smtpFromNameHelp: 'Mostrato con l’indirizzo. Se vuoto, viene mostrato il nome del server.',
    weeklySummary: 'Riepilogo settimanale',
    weeklySummaryHelp:
      'Le destinazioni che hanno scelto «Riepilogo settimanale» nei loro Eventi lo ricevono una volta a settimana: le destinazioni del server e degli amministratori secondo la settimana del server, le altre secondo la propria. Non viene inviato nulla per una settimana senza novità. Sistema › Pianificazione lo invia subito.',
    weeklySummaryDay: 'Invia il riepilogo settimanale il',
    weeklySummaryDayHelp: (day: string) => `${day} per impostazione predefinita.`,
    weeklySummaryHour: 'Invia il riepilogo settimanale alle',
    weeklySummaryHourHelp: (hour: string) =>
      `Nel fuso orario del server. Anche il mese in sintesi e l’anno in sintesi vengono inviati a quest’ora, il giorno 1. ${hour} per impostazione predefinita.`,
    maxConversions: 'Conversioni video contemporanee',
    maxConversionsHelp: (r: RangeText) =>
      `Convertire il video è il lavoro più pesante che svolge il server. Quando questo numero di riproduzioni ha il video convertito (inclusi i sottotitoli impressi nell’immagine), una nuova riproduzione riceve una versione che non richiede conversione, oppure non parte. Le riproduzioni già in corso non vengono mai interrotte. Anche la Diretta TV mantiene i propri limiti: 4 canali per utente e 16 per il server. 0 significa nessun limite. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    maxConversionHeight: 'Qualità massima del video convertito',
    maxConversionHeightHelp:
      'Il video convertito viene ridotto al massimo a questa altezza, mantenendone le proporzioni, così da essere riprodotto bene anche su una connessione più lenta. I file riprodotti così come sono o semplicemente reimpacchettati mantengono la loro qualità. Una scheda grafica converte fino al 4K; il processore si ferma a 1080p e, quando converte da HDR a SDR, a «Qualità massima dell’HDR convertito dal processore», in Conversione (transcodifica) › HDR.',
    conversionHeightOriginal: 'Originale',
    conversionHeight: (height: number) => `${height}p`,
    convertedDownloads: 'Download convertiti',
    convertedDownloadsHelp:
      'Le applicazioni che lo richiedono, come Streamyfin, salvano un titolo nella qualità scelta dall’utente: Polyfin invia una copia più leggera, creata mentre l’applicazione la scarica e mai conservata sul server. Altrimenti, salvano il file così com’è. Ogni download conta in «Conversioni video contemporanee» mentre viene convertito, e come una delle «Riproduzioni contemporanee» dell’utente. L’utente deve avere «Può scaricare» e, quando il video o l’audio vengono convertiti, «Può convertire il video (transcodifica)» o «Può convertire l’audio (transcodifica)». Un download interrotto ricomincia da capo. Disattivato per impostazione predefinita.',
    conversion: {
      description:
        'Quando un’applicazione non riesce a riprodurre un file così com’è, Polyfin lo converte con FFmpeg. Queste impostazioni stabiliscono come, per film, serie TV e Diretta TV. I valori predefiniti vanno bene per la maggior parte dei server.',
      groups: {
        general: 'Generale',
        subtitles: 'Sottotitoli in immagini',
        gpu: 'Scheda grafica',
        video: 'Video',
        hdr: 'HDR',
        interlaced: 'Video interlacciato',
        audio: 'Audio',
        performance: 'Prestazioni',
      },
      subtitleOcr: 'Converti in testo i sottotitoli in immagini',
      subtitleOcrHelp:
        'I sottotitoli PGS e DVD (VobSub) sono immagini, e molte applicazioni accettano solo testo: per queste, Polyfin imprime la traccia nel video, il che richiede una conversione. Con questa opzione attiva, Tesseract legge una volta ogni traccia in immagini, in background, creandone una copia in testo, elencata come traccia aggiuntiva contrassegnata «(OCR)», che si riproduce senza conversione. Finché la copia non è pronta, la traccia viene impressa come prima. La traccia in immagini resta: corsivi, colori e posizioni vanno persi, e i caratteri stilizzati possono essere letti male. «Durante la riproduzione» legge le tracce di una versione la prima volta che un’applicazione che non sa visualizzarle la riproduce; «Anche dopo le scansioni delle librerie» legge anche le tracce dei nuovi file locali. Disattivato per impostazione predefinita.',
      subtitleOcrChoices: {
        off: 'Disattivato',
        played: 'Durante la riproduzione',
        scans: 'Anche dopo le scansioni delle librerie',
      },
      subtitleOcrTracks: 'Tracce di sottotitoli in immagini lette contemporaneamente',
      subtitleOcrTracksHelp: (r: RangeText) =>
        `Ogni traccia viene letta da un processo Tesseract che usa un core del processore. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
      subtitleOcrDownload: 'Scarica automaticamente i dati delle lingue mancanti',
      subtitleOcrDownloadHelp:
        'La prima volta che una traccia è in una lingua per cui Tesseract non ha dati, Polyfin scarica il file della lingua dai dati ufficiali di Tesseract nella cartella indicata da POLYFIN_TESSDATA_DIR, lo verifica e poi legge la traccia. Un download non riuscito viene ritentato non prima di un’ora, e Sistema › Stato di salute indica il motivo. Disattivata, Stato di salute offre un pulsante Scarica per ogni lingua mancante.',
      hardwareAcceleration: 'Scheda grafica usata per la conversione',
      hardwareAccelerationHelp:
        'Una scheda grafica (GPU) converte i video molto più velocemente del processore. Ogni sistema offre le proprie: NVIDIA e VAAPI su Linux, VideoToolbox su macOS, NVIDIA, Intel e AMD su Windows. Senza una scheda funzionante, converte il processore. Una modifica si applica appena salvata, senza riavvio.',
      vaapiDevice: 'Scheda grafica per VAAPI',
      vaapiDeviceHelp:
        'Il nodo di rendering su cui VAAPI converte i video, quando più schede grafiche potrebbero farlo. Per impostazione predefinita, ognuna a turno: la prima che funziona.',
      vaapiDeviceEach: 'Ognuna a turno',
      vaapiDeviceMissing: (path: string) => `${path} (non trovato)`,
      hardware: {
        auto: 'Automatico: la prima che funziona, nell’ordine seguente',
        nvenc: 'NVIDIA (NVENC)',
        vaapi: 'AMD o Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
        none: 'Nessuna: solo il processore',
      },
      detected: 'Rilevato su questo server',
      noGpu: 'Non viene usata alcuna scheda grafica: i video vengono convertiti dal processore.',
      gpu: 'Scheda grafica',
      gpuNames: {
        cuda: 'NVIDIA',
        vaapi: 'AMD o Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
      } as Record<string, string>,
      encoders: 'Codificatori sulla scheda',
      gpuToneMapping: 'Da HDR a SDR sulla scheda',
      processorToneMappingHint:
        'L’HDR viene quindi convertito dal processore, fino a «Qualità massima dell’HDR convertito dal processore».',
      qualityFactor: 'Accetta un valore di qualità',
      processor: 'Codificatori sul processore',
      processorToneMapping: 'Da HDR a SDR sul processore',
      hdrPath: {
        term: 'Titoli HDR',
        gpu: 'Convertiti in SDR sulla scheda',
        gpuUpTo: (height: number) => `Convertiti in SDR sulla scheda, fino a ${height}p`,
        processor: 'Convertiti in SDR sul processore, codificati sulla scheda',
        notTimed:
          'La velocità della scheda non è ancora stata misurata, o non è stato possibile misurarla.',
        keepsUp: (gpu: string) => `La scheda converte l’HDR a ${gpu} la velocità di riproduzione.`,
        processorFaster: (gpu: string, processor: string) =>
          `La scheda converte l’HDR a ${gpu} la velocità di riproduzione, troppo lentamente; il processore tiene il passo, a ${processor}.`,
        lowerHeight: (gpu: string, low: string, processor: string | null) =>
          `La scheda converte l’HDR in 1080p a ${gpu} la velocità di riproduzione, troppo lentamente, e in 720p a ${low}${processor ? `; il processore a ${processor}, anch’esso troppo lentamente` : ''}.`,
        noneKeepsUp: (gpu: string, low: string, processor: string | null) =>
          `Nessuno dei due tiene il passo con la riproduzione: la scheda converte l’HDR in 1080p a ${gpu} la velocità di riproduzione e in 720p a ${low}${processor ? `, il processore a ${processor}` : ''}. I titoli HDR possono fermarsi durante la conversione.`,
        turnedOff: 'Da HDR a SDR sulla scheda è disattivato nelle impostazioni.',
      },
      ffmpeg: 'FFmpeg',
      ffmpegShipped: 'Quello fornito con Polyfin',
      ffmpegOlderDrivers: 'Per i driver NVIDIA precedenti alla 610',
      ffmpegOlderDownloading:
        'Download dell’FFmpeg per i driver NVIDIA precedenti alla 610, necessario qui a NVENC: nel frattempo il processore converte i video.',
      ffmpegOlderFailed: (error: string) =>
        `Non è stato possibile scaricare l’FFmpeg per i driver NVIDIA precedenti alla 610, necessario qui a NVENC: ${error}`,
      ffmpegOlderUnusable: (error: string) =>
        `NVENC non codifica nemmeno con l’FFmpeg per i driver NVIDIA precedenti alla 610: ${error}`,
      yes: 'Sì',
      no: 'No',
      none: 'Nessuno',
      hardwareDecoding: 'Leggi questi formati sulla scheda grafica',
      hardwareDecodingHelp:
        'La scheda legge (decodifica) da sé questi formati, lasciando libero il processore. Deselezionane uno se i suoi video non si convertono o appaiono errati: lo leggerà il processore. Gli altri formati vengono tentati sulla scheda. HEVC 10 bit richiede HEVC.',
      hardwareDecodingNoGpu:
        'Non viene usata alcuna scheda grafica, quindi il processore legge tutti i formati.',
      codecs: {
        h264: 'H.264',
        hevc: 'HEVC',
        hevc_10bit: 'HEVC 10 bit',
        vp9: 'VP9',
        av1: 'AV1',
        mpeg2video: 'MPEG-2',
        vc1: 'VC-1',
      },
      encoderPreset: 'Velocità di codifica',
      encoderPresetHelp:
        'Più lenta dà un’immagine migliore a parità di dimensioni, ma richiede più potenza. Se i video convertiti scattano, scegline una più veloce. Automatico mantiene la scelta di Polyfin: molto veloce sul processore, media sulle schede NVIDIA, quella della scheda sulle altre.',
      presets: {
        auto: 'Automatico',
        veryslow: 'Molto lenta (immagine migliore)',
        slower: 'Più lenta',
        slow: 'Lenta',
        medium: 'Media',
        fast: 'Veloce',
        faster: 'Più veloce',
        veryfast: 'Molto veloce',
        superfast: 'Super veloce',
        ultrafast: 'Ultra veloce (carico minimo)',
      },
      h264Quality: 'Qualità H.264',
      hevcQuality: 'Qualità HEVC',
      qualityHelp: (r: RangeText) =>
        `Un numero più basso offre un’immagine migliore e più dati; il bitrate resta comunque il massimo. 0 punta solo al bitrate. Jellyfin usa 23 per H.264 e 28 per HEVC. 0, oppure da ${r.min} a ${r.max}; ${r.default} come predefinito.`,
      qualityIgnored:
        'Questa scheda grafica non accetta un numero di qualità: continua a puntare al bitrate.',
      allowHevcEncoding: 'Consenti la conversione in HEVC',
      allowHevcEncodingHelp:
        'HEVC richiede meno dati di H.264 a parità di immagine, ma più potenza per crearlo. Se attivo, le applicazioni che indicano HEVC per primo lo ricevono. Se disattivato, ricevono HEVC solo le applicazioni che non riescono a riprodurre H.264.',
      noHevcEncoder: 'FFmpeg non può creare HEVC su questo server.',
      adaptiveQuality: 'Più qualità durante la conversione',
      adaptiveQualityHelp:
        'I video convertiti offrono anche fino a due qualità inferiori, ad esempio 720p e 480p sotto 1080p. Le applicazioni in grado di cambiare qualità passano a queste quando la connessione rallenta, invece di fermarsi a caricare. Una qualità abbandonata dall’applicazione continua a essere convertita per 10 secondi, così che tornarci non riparta da zero, e tutte contano come una sola conversione. I video copiati, la Diretta TV e la musica mantengono una sola qualità. «Rete locale» ha lo stesso significato che per i PIN di reimpostazione della password, attraverso i proxy noti. Disattivato come predefinito.',
      adaptiveQualities: {
        off: 'Disattivato',
        remote: 'Fuori dalla rete locale',
        always: 'Sempre',
      },
      toneMapping: 'Converti HDR in SDR (tone mapping)',
      toneMappingHelp:
        'Mantiene corretti i colori e la luminosità dei video HDR sugli schermi che mostrano solo SDR. Se disattivato, i video HDR convertiti appaiono sbiaditi e i video Dolby Vision senza livello HDR10 non vengono convertiti.',
      toneMappingUnavailable:
        'Né la scheda grafica né FFmpeg possono farlo su questo server: i video HDR vengono convertiti solo se questa opzione è disattivata.',
      toneMappingAlgorithm: 'Metodo di tone mapping',
      toneMappingAlgorithmHelp:
        'Come le parti luminose vengono ricondotte a SDR. Automatico usa BT.2390 sulle schede NVIDIA e Hable sul processore. Le schede Intel e VideoToolbox usano un proprio metodo e ignorano questa scelta.',
      algorithms: {
        auto: 'Automatico',
        bt2390: 'BT.2390 (solo schede NVIDIA)',
        hable: 'Hable',
        reinhard: 'Reinhard',
        mobius: 'Möbius',
        clip: 'Taglio',
        linear: 'Lineare',
      },
      gpuToneMappingSetting: 'Esegui il tone mapping HDR sulla scheda grafica',
      gpuToneMappingSettingHelp:
        'Le schede NVIDIA, le schede Intel (tramite VAAPI su Linux, QSV su Windows) e VideoToolbox su macOS convertono da sole HDR in SDR, fino a 4K. Disattiva questa opzione se i loro colori sembrano sbagliati: se ne occuperà il processore, con una qualità inferiore. Le schede Intel accettano solo video HDR10 che includono le informazioni del display di mastering, e VideoToolbox HDR10 e HLG; il processore converte gli altri, e il Dolby Vision senza livello HDR10 viene convertito solo sulle schede NVIDIA. Le schede AMD non lo fanno mai: il loro driver Linux ha fallito o si è bloccato in ogni modo tentato da Polyfin, e il filtro AMF di FFmpeg su Windows non esegue il tone mapping.',
      gpuToneMappingUnavailable:
        'La scheda grafica di questo server non può farlo: è il processore a convertire HDR in SDR.',
      processorToneMappingHeight: 'Qualità massima dell’HDR convertito dal processore',
      processorToneMappingHeightHelp:
        'Convertire HDR in SDR è un lavoro pesante per il processore: circa quattro volte la codifica stessa a 1080p. Automatico misura questo server all’avvio e di nuovo quando è tranquillo, e conserva la misurazione migliore degli ultimi 7 giorni: 1080p se converte almeno una volta e mezza più velocemente della riproduzione del video, altrimenti 720p, usato anche finché la prima misurazione non termina. Valori sopra 1080p contano solo quando è una scheda grafica a codificare il video: da solo, il processore si ferma a 1080p.',
      toneMappingHeightAuto: 'Automatico (misurato)',
      height4k: '4K',
      measuredHeight: (height: number) => `Misurato: ${height}p`,
      upToHeight: (height: number) => `fino a ${height}p`,
      toneMappingPeak: 'Luminosità di picco in nit',
      toneMappingDesat: 'Desaturazione delle alte luci',
      toneMappingPeakHelp: (peak: RangeText, desat: RangeText) =>
        `Solo quando è il processore a convertire HDR in SDR: una scheda grafica che lo fa li ignora. Il picco sostituisce il livello più luminoso che il video dichiara di raggiungere, che 0 mantiene: 0, oppure da ${peak.min} a ${peak.max}; ${peak.default} come predefinito. La desaturazione attenua il colore delle parti molto luminose, 0 per niente: da ${desat.min} a ${desat.max}; ${desat.default} come predefinito.`,
      processorCannotToneMap:
        'FFmpeg non può eseguire il tone mapping sul processore di questo server.',
      deinterlaceMethod: 'Metodo di deinterlacciamento',
      deinterlaceMethodHelp:
        'Le trasmissioni TV e i DVD sono spesso interlacciati, il che mostra righe a pettine una volta convertiti. Yadif è veloce; Bwdif è un po’ più nitido.',
      noBwdif: 'FFmpeg su questo server non dispone di Bwdif.',
      deinterlacers: { yadif: 'Yadif', bwdif: 'Bwdif' },
      deinterlaceDoubleRate: 'Raddoppia la frequenza dei fotogrammi',
      deinterlaceDoubleRateHelp:
        'Crea un’immagine da ogni semiquadro, per movimenti più fluidi negli sport e nei programmi TV. Solo per video fino a 30 fotogrammi al secondo.',
      downmixAlgorithm: 'Missaggio in stereo',
      downmixAlgorithmHelp:
        'Come l’audio surround viene ridotto a due altoparlanti. Dave750 e Modalità notte mantengono chiare le voci; RFC 7845 e AC-4 seguono degli standard.',
      downmixes: {
        None: 'Missaggio di FFmpeg',
        Dave750: 'Dave750',
        NightmodeDialogue: 'Modalità notte (voci più chiare)',
        Rfc7845: 'RFC 7845',
        Ac4: 'AC-4',
      },
      downmixBoost: 'Volume nel missaggio in stereo',
      downmixBoostHelp: (r: RangeText) =>
        `I missaggi stereo spesso suonano più bassi: il volume viene moltiplicato per questo numero, e 1 non cambia nulla. Da ${r.min} a ${r.max}; ${r.default} come predefinito, come in Jellyfin. Sopra 1, un limitatore evita che le scene forti distorcano.`,
      normalizeConvertedAudio: 'Uniforma il volume dei video convertiti',
      normalizeConvertedAudioHelp:
        'Porta l’audio dei film, degli episodi e dei canali che il server converte allo stesso volume percepito, -16 LUFS, così i titoli bassi suonano più forte e quelli forti più piano, con un limitatore dopo. Se attivato, il volume nel missaggio in stereo non cambia più il livello. La riproduzione diretta, l’audio inviato così com’è e la musica non cambiano mai. Disattivato per impostazione predefinita.',
      dynamicRangeCompression: 'Gamma dinamica dell’audio Dolby convertito',
      dynamicRangeCompressionHelp:
        'Come le tracce AC-3 ed E-AC-3 (Dolby Digital e Dolby Digital Plus) che il server converte applicano la compressione che contengono, che alza i passaggi tenui e abbassa quelli forti. «Come codificata» è il modo in cui FFmpeg e Jellyfin le decodificano. La riproduzione diretta e l’audio inviato così com’è restano all’applicazione.',
      dynamicRangeCompressions: {
        encoded: 'Come codificata',
        none: 'Nessuna (gamma completa)',
        night: 'Notte (passaggi tenui più forti)',
      },
      maxAudioChannels: 'Numero massimo di canali audio',
      maxAudioChannelsHelp:
        'L’audio convertito mantiene al massimo questo numero di canali, anche se l’applicazione ne accetta di più.',
      audioChannels: (channels: number): string =>
        channels === 0
          ? 'Quanti ne accetta l’applicazione'
          : channels === 1
            ? 'Mono'
            : channels === 2
              ? 'Stereo'
              : '5.1',
      audioBitratePerChannel: 'Bitrate audio per canale in kb/s',
      audioBitratePerChannelHelp: (r: RangeText) =>
        `0, automatico, assegna i bitrate di Jellyfin: 128 kb/s in mono, 384 kb/s in stereo e 640 kb/s in 5.1, meno con un limite di bitrate basso. 0, oppure da ${r.min} a ${r.max}; ${r.default} come predefinito.`,
      encodingThreads: 'Thread del processore per conversione',
      encodingThreadsHelp: (r: RangeText) =>
        `Limita quanta parte del processore usa una conversione, per lasciare spazio ad altre attività. Da ${r.min} a ${r.max}; 0 lascia scegliere a FFmpeg.`,
      aheadSeconds: 'Secondi preparati in anticipo',
      aheadSecondsHelp: (r: RangeText) =>
        `Polyfin prepara un video al massimo per questo numero di secondi oltre la parte richiesta dall’applicazione, poi attende. Un valore più alto aiuta con le origini lente e mantiene attiva la loro connessione, ma usa più potenza e spazio su disco quando si smette di guardare presto. Da ${r.min} a ${r.max}; ${r.default} come predefinito.`,
      keepConvertedVideo: 'Mantieni il video convertito quando cambia la traccia audio',
      keepConvertedVideoHelp:
        'Converte immagine e audio separatamente, così scegliere un’altra traccia audio nel lettore prepara solo il nuovo audio: l’immagine già convertita continua e la nuova traccia parte prima. L’immagine viene mantenuta per 30 secondi dopo che un lettore la interrompe e nel frattempo conta come una conversione.',
      fastStart: 'Avvia prima le riproduzioni da sorgenti remote',
      fastStartHelp:
        'Quando una riproduzione reimpacchettata o convertita del link di un add-on o di un torrent inizia con un segmento lungo, come con un fotogramma chiave ogni 10 secondi, quel segmento viene diviso in segmenti da 2 secondi convertiti rapidamente a 720p al massimo: l’immagine appare prima, un po’ meno nitida in quei secondi, poi la riproduzione continua come al solito. Vale per le riproduzioni successive.',
    },
    catalogsTitle: 'Cataloghi',
    catalogLimit: 'Titoli letti per catalogo di film e serie TV',
    catalogLimitHelp: (r: RangeText) =>
      `Alcuni cataloghi sono quasi infiniti, quindi Polyfin smette di leggere un catalogo dopo questo numero di titoli. Un numero più alto mostra più titoli, ma le liste si caricano più lentamente e l’add-on riceve più richieste. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    channelLimit: 'Canali letti per catalogo di Diretta TV',
    channelLimitHelp: (r: RangeText) =>
      `Polyfin smette di leggere un catalogo di Diretta TV dopo questo numero di canali, e legge al massimo questo numero di programmi al giorno per la guida. Un numero più alto mostra più contenuti, ma il caricamento è più lento e l’add-on riceve più richieste. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    skipButtons: 'Pulsanti «Salta intro» e «Salta titoli di coda»',
    skipButtonsHelp:
      'Le applicazioni propongono di saltare intro, riassunti e titoli di coda, individuati in database della community. Se disattivato, le applicazioni non mostrano pulsanti per saltare e i database non vengono interpellati.',
    publicMetaDbKey: 'Chiave PublicMetaDB',
    publicMetaDbKeyHelp:
      'Facoltativa. Una chiave API PublicMetaDB aggiunge PublicMetaDB come origine di marcatori per saltare.',
    theIntroDbKey: 'Chiave TheIntroDB (facoltativa)',
    theIntroDbKeyHelp:
      'Aumenta il limite giornaliero di TheIntroDB e include i tuoi contributi. La lettura funziona anche senza.',
    segmentSources: {
      label: 'Origini dei marcatori per saltare',
      help: 'Per ogni tipo di passaggio (intro, riassunto, titoli di coda, anteprima), vince la prima origine attiva in questo elenco che lo conosce; le successive colmano le lacune. Le origini disattivate non vengono mai interpellate.',
      turnOn: (name: string) => `Interpella ${name}`,
      needsKey: 'Richiede una chiave',
    },
    audioIntros: 'Trova intro e titoli di coda nell’audio degli episodi locali',
    audioIntrosHelp:
      'Quando un episodio di una cartella locale viene riprodotto senza intro o titoli di coda forniti dai suoi capitoli o dalle origini qui sopra, Polyfin confronta in background l’audio degli episodi della sua stagione, e assegna a ciascuno il tratto che hanno in comune vicino all’inizio come intro, e quello che hanno in comune vicino alla fine come titoli di coda. Gli altri episodi della stagione li hanno subito, e quello riprodotto li avrà dalla riproduzione successiva. Richiede i pulsanti per saltare attivi.',
    similarTitles: 'Titoli simili',
    similarTitlesHelp:
      'La pagina di un titolo elenca titoli affini, trovati nei cataloghi degli add-on. Se disattivato, l’elenco è vuoto e gli add-on ricevono meno richieste.',
    generateImages: 'Genera immagini per le collezioni che non ne hanno',
    generateImagesHelp:
      'Una collezione di un add-on senza locandina, e una lista intelligente mostrata come collezione, mostrano le locandine dei loro primi titoli con il loro nome, disegnate da Polyfin dopo averne letto i titoli. Gli utenti con controllo parentale o generi bloccati non le vedono. Se disattivato, non mostrano alcuna immagine. Le librerie impostate su un’immagine generata la mantengono.',
    tmdbKey: 'Chiave API TMDB',
    tmdbKeyHelp:
      'Facoltativa: Polyfin non include alcuna chiave. Una chiave API o un token di accesso in lettura di un account TMDB porta foto e biografie delle persone, cast e troupe di ogni titolo da TMDB nell’ordine dei titoli di coda con foto, pagine delle persone con ogni titolo delle librerie in cui compaiono e i titoli per cui TMDB le conosce meglio, oltre le librerie, locandine di film e serie il cui add-on non ne fornisce, cofanetti nelle app di Silo e immagini di TMDB in «Modifica immagini» di jellyfin-web, che Polyfin inoltra. Cerca anche su TMDB i file di una cartella locale la cui ricerca non riesce presso tutti gli add-on dei metadati. Senza chiave, TMDB non viene mai interpellato.',
    waitDigitalRelease: 'Attendi l’uscita digitale',
    waitDigitalReleaseHelp:
      'Un film dei cataloghi degli addon compare solo quando è disponibile a casa: la sua prima uscita digitale o fisica, secondo TMDB, altrimenti 90 giorni dopo l’uscita al cinema. Fino ad allora non compare nelle librerie, nelle righe della home, nelle ricerche, nei titoli simili e nelle pagine delle persone, non ha versioni e non si riproduce; le liste intelligenti con una regola di titoli in arrivo lo mostrano, con quel giorno. Un film che TMDB non conosce, o uscito da più di un anno, resta visibile. Richiede la chiave API TMDB.',
    mdblistRatingsKey: 'Chiave API MDBList per i voti',
    mdblistRatingsKeyHelp:
      'Facoltativa. Con una chiave di un account MDBList, film e serie TV mostrano il voto IMDb, il voto della critica e il voto del pubblico da MDBList, recuperati in background e conservati per tutti gli utenti. Le chiavi MDBList personali degli utenti per il tracciamento non vengono mai usate a questo scopo. Senza chiave, MDBList non viene mai interpellato.',
    criticRatingShows: 'Il voto della critica mostra',
    criticRatingShowsHelp:
      'Le applicazioni Jellyfin hanno un solo campo per il voto della critica, da 0 a 100: mostra il voto della critica o quello del pubblico. Nella pagina di un titolo, il lettore web li mostra entrambi, con il voto IMDb.',
    criticRatingChoices: { critics: 'Voto della critica', audience: 'Voto del pubblico' },
    posterBadges: 'Badge sulle locandine',
    posterBadgesHelp:
      'Disegna sulla locandina di un film o di una serie il suo voto a stelle, indicando IMDb quando è il voto IMDb di MDBList, i punteggi della critica e del pubblico finché è impostata una chiave API MDBList per i voti, e per una serie un nuovo episodio o una nuova stagione degli ultimi 30 giorni. Ogni app li mostra, perché fanno parte della locandina, solo con icone e numeri, per ogni lingua. Se attivato, il lettore web non mostra i voti al passaggio del puntatore. Se disattivato, le app ricevono le locandine così come sono.',
    posterBadgeSize: 'Dimensione dei badge',
    posterBadgeSizeHelp:
      'Quanto sono grandi i badge rispetto alla larghezza della locandina. Sulle schede piccole mantengono una dimensione minima, e ne entrano meno.',
    posterBadgeSizeChoices: { medium: 'Media', small: 'Piccola', large: 'Grande' },
    posterPreview: {
      title: 'Anteprima',
      help: 'Titoli delle tue librerie come le app li mostrano, con la dimensione scelta, prima di salvarla, che i badge siano attivati o no.',
      original: 'Così com’è',
      badged: 'Con i badge',
      card: 'Su una scheda piccola',
      another: 'Un altro titolo',
      none: 'Non è ancora noto nessun film né serie delle tue librerie: apri prima una libreria nel lettore web.',
      nothing: 'Questo titolo non ha voti né nuovi episodi: la sua locandina non mostra badge.',
    },
    posterTemplate: 'Modello di indirizzo delle locandine',
    posterTemplateHelp:
      'Facoltativo. L’indirizzo da cui si scaricano le locandine di film e serie al posto di quelle degli add-on, con {imdb_id}, {tmdb_id}, {type}, movie o series, e {tmdb_type}, movie o tv, compilati. Un titolo privo di un identificatore indicato dall’indirizzo, o la cui locandina non si può scaricare lì, mantiene quella del suo add-on. Le locandine delle cartelle locali e quelle caricate hanno sempre la precedenza.',
    lyrics: 'Testi dei brani da LRCLIB',
    lyricsHelp:
      'Le applicazioni mostrano i testi dei brani, sincronizzati riga per riga quando LRCLIB, un database gratuito di testi, li ha. Polyfin cerca un brano una sola volta, per artista, titolo, album e durata, quando inizia la riproduzione o se ne aprono i dettagli o il testo. Se disattivato, i brani non hanno testi e LRCLIB non viene mai interpellato.',
    evenVolume: 'Uniforma il volume tra i brani',
    evenVolumeHelp:
      'Le applicazioni alzano o abbassano ogni brano, o ogni album, allo stesso volume percepito, in base ai tag ReplayGain dei brani locali o al loro volume misurato. I brani stessi non vengono modificati. Se disattivato, le applicazioni non ricevono alcun guadagno e non viene misurato nulla.',
    measureLoudness: 'Misura il volume dei brani senza guadagno',
    measureLoudnessHelp:
      'FFmpeg misura il volume dei brani privi di tag ReplayGain, due alla volta con la priorità più bassa, una sola volta ciascuno: i brani locali dopo una scansione, quelli degli add-on dopo la prima riproduzione. I brani più lunghi di 15 minuti e gli audiolibri non vengono mai misurati.',
    measureLoudnessChoices: {
      off: 'Disattivato',
      local: 'Brani locali',
      all: 'Brani locali e degli add-on',
    },
    playedPercent: 'Segnato come visto dopo (%)',
    playedPercentHelp: (r: RangeText) =>
      `Un titolo viene segnato come visto quando la riproduzione supera questa percentuale della sua durata. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita, come in Jellyfin.`,
    resumePercent: 'Punto di ripresa conservato dopo (%)',
    resumePercentHelp: (r: RangeText) =>
      `Il punto in cui si è interrotta la riproduzione viene conservato, per riprendere da lì, una volta superata questa percentuale della durata del titolo. Deve essere inferiore alla soglia di visto. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita, come in Jellyfin. Un titolo più breve di 5 minuti viene segnato come visto appena supera questo punto.`,
    versionListMinutes: 'Conserva gli elenchi delle versioni per (minuti)',
    versionListMinutesHelp: (r: RangeText) =>
      `Per quanto tempo Polyfin usa le versioni e i sottotitoli che gli add-on elencano per un titolo prima di interpellarli di nuovo. Un elenco più vecchio viene comunque mostrato subito quando il titolo viene riaperto, mentre Polyfin aggiorna. Conservare gli elenchi più a lungo invia meno richieste all’add-on degli stream, il che aiuta con i provider che rifiutano troppe richieste, ma le nuove versioni compaiono più tardi. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    catalogRefreshMinutes: 'Aggiorna i cataloghi dopo (minuti)',
    catalogRefreshMinutesHelp: (r: RangeText) =>
      `Quanto può invecchiare una pagina di catalogo letta da un add-on, guida della Diretta TV inclusa, prima che Polyfin la rilegga. Le applicazioni non aspettano mai: una pagina più vecchia viene comunque mostrata subito mentre Polyfin la rilegge in background, e viene conservata un giorno in più. Un tempo più lungo invia meno richieste agli add-on, ma i nuovi titoli compaiono più tardi. Da ${r.min} a ${r.max} (un giorno); ${r.default} per impostazione predefinita.`,
    collectionLibraryApps: 'Applicazioni che mostrano le librerie di collezioni per collezione',
    collectionLibraryAppsHelp:
      'Le librerie di collezioni vengono presentate alle applicazioni come librerie di contenuti misti, così che jellyfin-web e Streamyfin diano loro una riga nella schermata iniziale. Alle applicazioni selezionate viene comunicato che contengono collezioni, come fa la vista Collezioni di Jellyfin: le applicazioni che elencano una libreria in base al tipo mostrano allora le sue collezioni, e i titoli di una collezione una volta aperta, anziché i titoli di tutte le sue collezioni insieme. jellyfin-web e Streamyfin escludono tali librerie dalle righe della schermata iniziale, quindi non selezionarle. L’elenco mostra le applicazioni che hanno effettuato l’accesso a questo server.',
    collectionLibraryAppsNone:
      'Nessuna applicazione ha ancora effettuato l’accesso a questo server.',
    localScanHours: 'Scansiona le cartelle locali ogni (ore)',
    localScanHoursHelp: (r: RangeText) =>
      `Ogni quanto ciascuna cartella locale viene scansionata di nuovo per individuare file aggiunti, modificati o rimossi. Le cartelle vengono scansionate anche all’avvio, su richiesta e quando quelle monitorate cambiano. 0 disattiva la pianificazione. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    watchlistCheckHours: 'Cerca versioni dei titoli da guardare ogni (ore)',
    watchlistCheckHoursHelp: (r: RangeText) =>
      `Ogni quanto ciascun titolo non iniziato della playlist «Da guardare» di un utente viene controllato di nuovo per trovarne versioni, per le righe iniziali «Ora disponibili» e «Ancora in attesa» e per il messaggio che avvisa l’utente di un titolo disponibile. Ogni ora vengono controllati fino a 20 titoli di ogni utente, chiedendo ai suoi add-on di flussi. 0 disattiva i controlli. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    watchLocalFolders: 'Monitora le modifiche di cartelle e condivisioni',
    watchLocalFoldersHelp: {
      container:
        'Scansiona di nuovo una cartella del container pochi secondi dopo che i suoi file smettono di cambiare, così che i file aggiunti, rinominati o rimossi compaiano entro un minuto.',
      computer:
        'Scansiona di nuovo una cartella del computer su cui gira Polyfin pochi secondi dopo che i suoi file smettono di cambiare, così che i file aggiunti, rinominati o rimossi compaiano entro un minuto.',
    },
    watchSharesHelp:
      'Una condivisione SMB viene scansionata di nuovo pochi secondi dopo che il suo server segnala una modifica. Le cartelle WebDAV vengono rielencate ogni 2 minuti, i bucket S3, le cartelle SFTP e i remote rclone con la frequenza richiesta da ciascuna cartella, una condivisione di molte cartelle in più passaggi, e vengono scansionate di nuovo quando un elenco è cambiato. Sistema › Stato di salute indica come viene monitorata ogni condivisione, quali cartelle o condivisioni non possono esserlo e perché.',
    personalAddons: 'Consenti gli add-on personali degli utenti',
    personalAddonsHelp:
      'Permette agli utenti di aggiungere add-on Stremio propri, oltre a quelli del server, e di creare liste intelligenti proprie. Se disattivato, i loro add-on e le loro liste intelligenti vengono conservati ma non usati, e le loro applicazioni Jellyfin mostrano solo gli add-on del server.',
    serverImports:
      'Gli utenti possono importare la cronologia di visione da un altro server o applicazione',
    serverImportsHelp:
      'In Il mio account, ogni utente può importare i film e gli episodi visti, i punti di ripresa e i preferiti da un server Jellyfin, Emby o Plex, o dal proprio account Stremio o Nuvio, accedendovi con le proprie credenziali, e i film visti da un’esportazione di Letterboxd. Se disattivato, queste sezioni sono nascoste. Un amministratore può comunque importare per conto di un utente, in Utenti.',
    importEveryMinutes: 'Importa gli account collegati ogni',
    importEveryMinutesHelp:
      'Ogni quanto Polyfin importa di nuovo gli account Stremio e Nuvio a cui gli utenti restano collegati e le cronologie di visione che importano dai servizi di tracciamento. Una modifica si applica subito: ogni importazione successiva avviene a questa distanza dall’ultima. Ogni importazione rilegge l’intero account, quindi un intervallo breve invia più richieste a quei servizi e, per Stremio, i cui termini vietano l’estrazione automatizzata, rende più marcata quella zona grigia. 6 ore per impostazione predefinita.',
    shareLinks: 'Consenti i link di condivisione',
    shareLinksHelp:
      'Gli utenti con «Può condividere titoli», nella loro pagina in Utenti, possono dare un film o un episodio a chi non ha un account, tramite un link che scade dopo un periodo da 1 ora a 30 giorni. L’ospite guarda in un browser, al massimo in 1080p ed entro il gruppo di qualità dell’utente, e conta subito tra le riproduzioni dell’utente. Se disattivato, non è possibile creare link e ogni link viene rifiutato, senza essere eliminato. Disattivato per impostazione predefinita.',
    importEveryChoice: (minutes: number) => (minutes < 60 ? `${minutes} min` : `${minutes / 60} h`),
    loginAttempts: 'Blocca un account dopo questo numero di password errate',
    loginAttemptsHelp: (r: RangeText) =>
      `Dopo questo numero di password errate consecutive da uno stesso indirizzo, quell’indirizzo non può accedere all’account per 15 minuti, nemmeno con la password corretta. Gli altri indirizzi e i dispositivi già usati dall’account continuano ad accedere. Un amministratore può sbloccare l’account prima dalla pagina Utenti. 0 non lo blocca mai. 0, oppure da ${r.min} a ${r.max}.`,
    twoStepAdministrators: 'Richiedi l’accesso in due passaggi per gli amministratori',
    twoStepAdministratorsHelp:
      'Gli amministratori accedono a questa applicazione di amministrazione con un codice di un’applicazione di autenticazione dopo la password. Chi non l’ha ancora configurato lo fa subito dopo la password, prima di ottenere una sessione. Da quel momento la sola password non consente l’accesso a nessuna applicazione Jellyfin: si usa Quick Connect, approvato qui. Le sessioni e i dispositivi già connessi restano connessi. Disattivato per impostazione predefinita.',
    inactiveDeviceDays: 'Disconnetti i dispositivi inutilizzati da (giorni)',
    inactiveDeviceDaysHelp: (r: RangeText) =>
      `Le applicazioni Jellyfin non usate per questo numero di giorni vengono disconnesse e devono accedere di nuovo. Il controllo avviene ogni ora. L’accesso a questa pagina di amministrazione non è interessato. 0 non le disconnette mai. Da ${r.min} a ${r.max}.`,
    knownProxies: 'Proxy conosciuti',
    knownProxiesHelp: (r: RangeText) =>
      `I reverse proxy davanti a Polyfin, uno per riga: un indirizzo IP, una rete come 172.18.0.0/16 o un nome host come il nome di un container su una rete Docker (traefik), fino a ${r.max}. Un nome viene risolto ogni minuto e ogni indirizzo a cui corrisponde è considerato attendibile, quindi elenca solo nomi risolti dalla tua rete. Una richiesta da uno di essi proviene dal client indicato dalla sua intestazione X-Forwarded-For o X-Real-IP: è quell’indirizzo che limita gli accessi non riusciti, compare nei dispositivi e determina la rete locale. Da qualsiasi altro indirizzo, le intestazioni X-Forwarded-For e X-Real-IP non indicano alcun client, e una richiesta che le contiene viene considerata esterna alla rete locale. Lascia vuoto se davanti a Polyfin non c’è nulla.`,
    provider: {
      title: 'Provider di identità',
      intro:
        'Le persone possono accedere a questa applicazione di amministrazione e al lettore web con un provider OpenID Connect, che chiede allora il proprio accesso in due passaggi: Polyfin non chiede di nuovo il codice. Le applicazioni Jellyfin che non possono aprire il provider accedono con Quick Connect, approvato da una sessione aperta con esso. Registra Polyfin presso il provider come client confidenziale, o pubblico senza segreto, con l’URI di reindirizzamento qui sotto.',
      redirectUri: 'URI di reindirizzamento',
      redirectUriHelp:
        'L’indirizzo a cui il provider rimanda i browser, costruito dall’indirizzo pubblico. Registralo presso il provider esattamente così.',
      noPublicAddress:
        'Imposta prima l’indirizzo pubblico in Impostazioni › Notifiche: l’accesso inizia e finisce lì, e il provider vi rimanda i browser.',
      issuer: 'Emittente',
      issuerHelp:
        'L’emittente (issuer) del provider, esattamente come lo dà il suo documento di discovery, come https://id.example.org o https://id.example.org/realms/home. Polyfin legge il suo /.well-known/openid-configuration. È un indirizzo https://, o un indirizzo http:// su questa macchina (localhost), a meno che http:// sia consentito qui sotto. Vuoto disattiva l’accesso.',
      allowHttp: 'Consenti un emittente http://',
      allowHttpHelp:
        'Accetta un emittente, e i suoi endpoint, a indirizzi http:// fuori da questa macchina. Con http://, le risposte del provider, tra cui le sue chiavi e i token, attraversano la rete senza protezione: attivalo solo per un provider su una rete di cui ti fidi del tutto. Disattivato per impostazione predefinita; attivato dall’aggiornamento per un server il cui emittente era un indirizzo simile.',
      name: 'Nome del pulsante',
      nameHelp:
        'Ciò che i pulsanti di accesso mostrano dopo «Accedi con». Vuoto mostra il nome host dell’emittente.',
      clientId: 'ID client',
      clientIdHelp: 'L’ID che il provider ha dato al client di Polyfin. Vuoto disattiva l’accesso.',
      clientSecret: 'Segreto client',
      clientSecretHelp:
        'Il segreto di un client confidenziale; lascialo vuoto per un client pubblico. Non viene più mostrato. Viene cifrato se il server ha una POLYFIN_SECRET_KEY, e conservato così com’è altrimenti.',
      userClaim: 'Claim che nomina l’utente',
      userClaimHelp:
        'Il claim del token ID da cui prende il nome un account creato da Crea gli account: preferred_username per impostazione predefinita, l’email verificata quando il claim non è un nome valido. Un nome non collega mai un account esistente: questo si collega in Il mio account, o con l’email che indichi nella pagina dell’utente. Gli accessi successivi trovano l’account collegato qualunque cosa dica il claim.',
      createAccounts: 'Crea gli account',
      createAccountsHelp:
        'Chi non ha nessun account collegato ne riceve uno nuovo, con il nome del claim, altrimenti dell’email, con i permessi di un nuovo account, che accede solo tramite il provider. Se un account ha già quel nome, non ne viene creato nessuno. Disattivato, viene rifiutato. Disattivato per impostazione predefinita.',
      adminClaim: 'Claim degli amministratori',
      adminClaimHelp:
        'Il claim che elenca i gruppi o i ruoli di una persona, come groups. Con un valore qui sotto, chi lo ha nel claim diventa amministratore all’accesso. Polyfin chiede lo scope groups quando il claim è groups e il provider lo offre.',
      adminValue: 'Valore degli amministratori',
      adminValueHelp:
        'Il gruppo o ruolo che rende amministratori, come polyfin-admins. Lasciarlo in seguito non rende di nuovo membro un amministratore: cambialo nella pagina Utenti.',
    },
    https: {
      title: 'HTTPS',
      intro:
        'Polyfin può servire HTTPS da solo, su una porta dedicata, senza un reverse proxy davanti. HTTP continua a funzionare sulla sua porta qualunque cosa accada a HTTPS: una porta che non si può aprire, o un certificato che non si può leggere o rinnovare, compare in Sistema › Stato di salute. Le modifiche si applicano subito, senza riavvio.',
      mode: 'Servi HTTPS',
      modeHelp:
        'File del certificato: un certificato ottenuto da un altro strumento, riletto quando cambia. Let’s Encrypt: un certificato che Polyfin ottiene e rinnova da solo, per nomi host pubblici che puntano a questo server. Disattivato per impostazione predefinita.',
      modes: { off: 'Disattivato', files: 'File del certificato', letsencrypt: 'Let’s Encrypt' },
      port: 'Porta HTTPS',
      portHelp: (r: RangeText) =>
        `La porta TCP su cui HTTPS è in ascolto nel container: pubblicala, come la 8096 per HTTP. L’utente del container non può restare in ascolto sotto la 1024: per raggiungere Polyfin sulla 443, inoltra la 443 a questa porta sul router o nelle porte del container e imposta l’Indirizzo pubblico, in Impostazioni › Notifiche, su https:// e il nome host, senza porta. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita, come Jellyfin.`,
      redirect: 'Reindirizza HTTP a HTTPS',
      redirectHelp:
        'Le richieste da internet che arrivano in HTTP ricevono un reindirizzamento permanente (308) allo stesso indirizzo in HTTPS, sulla porta da cui internet raggiunge HTTPS: la porta dell’Indirizzo pubblico, in Impostazioni › Notifiche, quando inizia con https://, la 443 quando non ne indica nessuna, altrimenti la porta HTTPS. La rete locale, i controlli di Let’s Encrypt e le richieste ricevute in HTTPS da un proxy conosciuto restano in HTTP. Si applica solo mentre HTTPS è servito. Disattivato per impostazione predefinita.',
      certificate: 'Certificato',
      certificateHelp:
        'Il percorso nel container del file PEM del certificato con la sua catena, come /certs/fullchain.pem. Al salvataggio viene verificato che sia leggibile. Polyfin lo rilegge entro un minuto da una modifica e conserva l’ultimo certificato valido finché una modifica non è leggibile.',
      privateKey: 'Chiave privata',
      privateKeyHelp:
        'Il percorso nel container della chiave privata RSA o ECDSA del certificato, come file PEM, ad esempio /certs/privkey.pem. Al salvataggio viene verificato che corrisponda al certificato.',
      hosts: 'Nomi host',
      hostsHelp: (r: RangeText) =>
        `I nomi pubblici che puntano a questo server, uno per riga, come media.example.org, fino a ${r.max}. Un unico certificato li contiene tutti. I nomi risolti solo sulla rete locale, e i caratteri jolly, richiedono la verifica DNS-01, a cui Polyfin non risponde: per questi usa file del certificato ottenuti da un altro strumento.`,
      email: 'Email',
      emailHelp:
        'Facoltativo. Let’s Encrypt potrebbe scrivere a questo indirizzo riguardo all’account.',
      terms: 'Accetto i termini di servizio di Let’s Encrypt',
      termsHelp:
        'Let’s Encrypt rilascia certificati solo dopo che i suoi termini di servizio, su letsencrypt.org/repository, sono stati accettati.',
      challenge: 'Verifica',
      challengeHelp:
        'Il modo in cui Let’s Encrypt verifica che i nomi puntino a questo server. HTTP-01: Polyfin risponde sulla sua porta HTTP, che la porta 80 da internet deve raggiungere. TLS-ALPN-01: Polyfin risponde sulla sua porta HTTPS, che la porta 443 da internet deve raggiungere. Il certificato, la sua chiave e la chiave dell’account sono conservati nel database, le chiavi cifrate se il server ha una POLYFIN_SECRET_KEY, e il certificato viene rinnovato quando gli resta un terzo della sua validità.',
      challenges: {
        'http-01': 'HTTP-01 (porta 80 verso la porta HTTP)',
        'tls-alpn-01': 'TLS-ALPN-01 (porta 443 verso la porta HTTPS)',
      },
      useAddress: (address: string) => `Usa ${address}`,
      offeredAddress:
        'Gli indirizzi su cui Let’s Encrypt serve HTTPS, in Impostazioni › Sicurezza: senza porta una volta che il router inoltra la 443 alla porta HTTPS. «Reindirizza HTTP a HTTPS» porta alla porta dell’indirizzo scelto.',
    },
    detailedLog: 'Registro dettagliato (per diagnosticare un problema)',
    detailedLogHelp:
      'Polyfin scrive molto di più nel suo registro, subito e senza riavvio. Disattivalo una volta trovato il problema.',
    saved: 'Impostazioni salvate.',
    thumbnailsHelp:
      'Immagini ricavate dai titoli stessi, dopo che sono stati guardati. Per crearle, Polyfin legge piccole parti del file dall’origine, con calma, quando nessuno sta riproducendo da quell’origine: al massimo 60 richieste per titolo, una ogni 3 secondi, e 120 all’ora per origine, mai l’intero file. Un’origine che chiede a Polyfin di rallentare non riceve richieste di immagini per 2 ore. Disattivato per impostazione predefinita.',
    trickplay: 'Miniature durante lo scorrimento di un titolo',
    trickplayHelp:
      'Le applicazioni mostrano una piccola immagine del punto raggiunto nella barra di riproduzione. Polyfin le crea dopo che un titolo è stato guardato, e per l’episodio successivo quando la riproduzione viene preparata in anticipo. I file delle cartelle locali ricevono le loro dall’attività «Crea le miniature», ogni notte per impostazione predefinita, e i torrent da ciò che leggono le loro riproduzioni. I film lunghi hanno miniature più distanziate: a qualche minuto anziché a qualche secondo l’una dall’altra.',
    trickplayInterval: 'Una miniatura ogni (secondi, almeno)',
    trickplayIntervalHelp: (r: RangeText) =>
      `Ogni quanto la barra di riproduzione cambia immagine. Polyfin legge al massimo 60 immagini per titolo, quindi un titolo più lungo di circa 10 minuti ha un’immagine per intervallo, con gli intervalli distribuiti uniformemente sulla durata: circa 1 minuto per un episodio di 1 ora, 2 minuti per un film di 2 ore. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita, come Jellyfin.`,
    trickplayWidth: 'Larghezza delle miniature',
    trickplayWidthHelp:
      'Le miniature più larghe sono più nitide sugli schermi grandi, ma occupano più spazio. Modificandola, nuove miniature vengono create alla successiva riproduzione di un titolo.',
    pixels: (width: number) => `${width} pixel`,
    chapterImages: 'Immagini dei capitoli',
    chapterImagesHelp:
      'Le applicazioni mostrano un’immagine per ogni capitolo di un titolo, nell’elenco delle scene. Polyfin usa l’immagine letta più vicina all’inizio di ogni capitolo, dalle stesse letture delle miniature, dopo che il titolo è stato guardato.',
    thumbnailStorage: 'Spazio per le immagini (GB)',
    thumbnailStorageHelp: (r: RangeText) =>
      `Le miniature e le immagini dei capitoli sono conservate nel database. Oltre questa dimensione, vengono rimosse le immagini dei titoli guardati meno di recente; vengono ricreate se il titolo viene riprodotto di nuovo. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    cacheSize: 'Spazio su disco per i file in lettura (GB)',
    cacheSizeHelp: (r: RangeText) =>
      `Spazio che Polyfin può usare per conservare le parti dei file in riproduzione, così che spostamenti e riprese non le scarichino di nuovo. Le parti lette negli ultimi 30 secondi vengono conservate anche oltre questo limite. Da ${r.min} a ${r.max} GB; ${r.default} per impostazione predefinita.`,
    sourceCacheGroup: 'File in lettura',
    sourceCachePreset: 'Spazio su disco e conservazione',
    sourceCachePresetHelp: (free: string) =>
      `Quanta parte dei file riprodotti Polyfin conserva su disco, e per quanto tempo, da un avvio all’altro: un titolo riprodotto di nuovo, o ripreso dopo un riavvio, viene allora letto dal disco invece che dalla sua fonte. Una preimpostazione imposta i campi qui sotto; cambiarne uno la rende Personalizzata. ${free}`,
    sourceCacheFree: (free: string) =>
      `${free} liberi sul disco della cartella dei file in lettura.`,
    sourceCachePresetNames: {
      off: 'Disattivata',
      small: 'Piccola',
      everyday: 'Quotidiana',
      large: 'Grande',
      custom: 'Personalizzata',
    },
    sourceCachePresetChoice: (name: string, size: string, days: number) =>
      days > 0
        ? `${name}: ${size} GB, conservati ${days} giorni`
        : `${name}: ${size} GB, svuotata a ogni avvio`,
    sourceCacheDays: 'Conserva le parti lette (giorni)',
    sourceCacheDaysHelp: (r: RangeText) =>
      `Per quanto tempo una parte di un file viene conservata dopo l’ultima lettura, riavvii compresi. 0 non conserva nulla dopo un riavvio: ogni avvio svuota la cache. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    sourceCacheCreditDays: 'Giorni in più per ogni nuova riproduzione',
    sourceCacheCreditDaysHelp: (r: RangeText) =>
      `Un titolo riprodotto di nuovo, 6 ore o più dopo l’ultima riproduzione, conserva le sue parti questi giorni in più per ogni riproduzione dopo la prima, 8 al massimo, e lasciano spazio dopo quelle dei titoli riprodotti una sola volta. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    preloadGroup: 'Precaricamento degli episodi successivi',
    preloadNextEpisodes: 'Precarica gli episodi successivi',
    preloadNextEpisodesHelp:
      'Mentre non è in riproduzione nulla, legge in anticipo gli episodi successivi delle serie che ogni utente ha riprodotto o iniziato negli ultimi 14 giorni, 5 serie per utente al massimo: la prima versione che Riproduci sceglierebbe, i suoi primi 128 MiB e la sua fine, o il file intero. Si ferma appena qualcosa va in riproduzione e legge al massimo un quarto dello spazio su disco qui sopra ogni 15 minuti. I torrent non vengono mai precaricati.',
    preloadEpisodes: 'Episodi per serie',
    preloadEpisodesHelp: (r: RangeText) =>
      `Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    preloadMbps: 'Limite di velocità (Mbit/s)',
    preloadMbpsHelp: (r: RangeText) =>
      `La velocità media del precaricamento, che lascia il resto della connessione alla famiglia. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    preloadReserveGb: 'Spazio libero da mantenere (GB)',
    preloadReserveGbHelp: (r: RangeText) =>
      `Il precaricamento si ferma prima che il disco della cartella dei file in lettura abbia meno di questo spazio libero. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    preloadWholeFiles: 'Precarica i file interi',
    preloadWholeFilesHelp:
      'Legge gli episodi interi invece del loro inizio e della loro fine, per un disco capiente. La preimpostazione Grande lo attiva; cambiarlo rende la preimpostazione Personalizzata.',
    workFolders: {
      conversionFolder: 'Cartella di conversione',
      conversionFolderHelp:
        'Dove vengono scritti i segmenti dei file convertiti o riconfezionati durante la riproduzione: le scritture più intense, adatte a un disco veloce o a una cartella in memoria. Richiede spazio per i segmenti di tutte le conversioni in corso.',
      readingFolder: 'Cartella dei file in lettura',
      readingFolderHelp:
        'Dove vengono conservate le parti dei file degli add-on e i pezzi dei torrent in riproduzione, entro lo spazio su disco qui sopra: spesso diversi GB, adatti a un disco capiente.',
      cacheFolder: 'Cartella della cache',
      cacheFolderHelp:
        'Dove vengono conservate le immagini inoltrate, fino a 1 GB, da un avvio al successivo, insieme alle guide e ai sottotitoli in immagine in lettura.',
      where: {
        container:
          'Una cartella del container di Polyfin, dove è montato un disco o una cartella in memoria; vuota, la cache nel suo volume dei dati, mostrata. Polyfin deve poterci scrivere. Una nuova cartella vale dal prossimo avvio di Polyfin; quella precedente resta com’è.',
        computer:
          'Una cartella del computer su cui gira Polyfin; vuota, la cache nella sua cartella dei dati, mostrata. Polyfin deve poterci scrivere. Una nuova cartella vale dal prossimo avvio di Polyfin; quella precedente resta com’è.',
      },
    },
    recordingsTitle: 'Registrazioni',
    recordingsFolder: (folder: string) => `Le registrazioni vengono salvate in ${folder}.`,
    recording: 'Registra la Diretta TV',
    recordingHelp:
      'Consente agli utenti di pianificare registrazioni di programmi e serie TV della Diretta TV, salvate nella cartella qui sotto.',
    recordingsFolderLabel: 'Cartella delle registrazioni',
    recordingsFolderHelp: {
      container:
        'Una cartella del container di Polyfin, quella mostrata se il campo è vuoto, nel suo volume dati. Per conservare le registrazioni su un altro disco, montalo lì, oppure altrove e inserisci qui il suo percorso. Polyfin deve poterci scrivere. Modificarla non sposta le registrazioni già effettuate.',
      computer:
        'Una cartella del computer su cui gira Polyfin, quella mostrata se il campo è vuoto, nella sua cartella dati. Per conservare le registrazioni su un altro disco, inserisci qui una cartella di quel disco. Polyfin deve poterci scrivere. Modificarla non sposta le registrazioni già effettuate.',
    },
    recordingPrePadding: 'Inizia le registrazioni in anticipo (minuti)',
    recordingPrePaddingHelp: (r: RangeText) =>
      `Quanti minuti prima del programma inizia una registrazione. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    recordingPostPadding: 'Continua a registrare dopo la fine (minuti)',
    recordingPostPaddingHelp: (r: RangeText) =>
      `Per quanti minuti dopo il programma prosegue una registrazione. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    recordingRetentionDays: 'Conserva le registrazioni per (giorni)',
    recordingRetentionDaysHelp: (r: RangeText) =>
      `Le registrazioni più vecchie vengono eliminate. Il controllo avviene ogni giorno. 0 le conserva per sempre. Da ${r.min} a ${r.max}.`,
    recordingCommercials: 'Trova la pubblicità nelle registrazioni',
    recordingCommercialsHelp:
      'Al termine di una registrazione, Polyfin la analizza in background, una registrazione alla volta, cercando i momenti al tempo stesso neri e silenziosi, e considera i brevi tratti tra di essi come interruzioni pubblicitarie. Le applicazioni propongono quindi di saltarle, secondo quanto scelto da ogni utente nelle impostazioni di riproduzione della propria applicazione, quando i pulsanti per saltare intro e titoli di coda sono attivi. Le registrazioni più lunghe di 4 ore non vengono analizzate.',
    convertRecordings: 'Converti in HEVC le registrazioni completate',
    convertRecordingsHelp:
      'Le registrazioni completate vengono convertite in HEVC, una alla volta, negli orari indicati sotto, così da occupare meno spazio. L’immagine mantiene le sue dimensioni; audio e sottotitoli vengono copiati così come sono. La conversione usa la «Scheda grafica usata per convertire», con la «Qualità HEVC» e il «Metodo di deinterlacciamento» di Conversione (transcodifica), e conta come una delle «Conversioni video simultanee»: attende finché le riproduzioni le occupano tutte. Inizia solo se c’è spazio libero per una copia grande quanto la registrazione. La copia sostituisce la registrazione solo se ha la stessa durata, contiene le stesse tracce, si decodifica fino alla fine ed è più piccola; altrimenti viene eliminata, e la registrazione resta com’è e non viene ritentata. Una registrazione in riproduzione viene sostituita quando la riproduzione si interrompe; lo stato di visione, i punti di ripresa e la pubblicità restano. Le applicazioni che non riproducono HEVC ricevono la registrazione convertita durante la riproduzione: con «Conversione (transcodifica)» disattivata, non possono riprodurla. Disattivato per impostazione predefinita.',
    convertRecordingsBetween: 'Converti tra le',
    convertRecordingsAnd: 'e le',
    convertRecordingsBetweenHelp: (from: string, until: string) =>
      `Nel fuso orario del server. Una conversione ancora in corso alla fine si interrompe e riparte da capo la notte successiva. Dalle ${from} alle ${until} per impostazione predefinita.`,
    convertRecordingsFrom: 'Inizio delle conversioni',
    convertRecordingsUntil: 'Fine delle conversioni',
    convertRecordingsOnProcessor: 'Usa il processore se non c’è una scheda grafica',
    convertRecordingsOnProcessorHelp:
      'Senza una scheda grafica in grado di codificare HEVC, le registrazioni vengono convertite dal processore con x265, alla priorità più bassa. È lento e tiene occupato il processore per tutti gli orari indicati sopra. Senza scheda grafica e con questa opzione disattivata, non viene convertito nulla. Disattivato per impostazione predefinita.',
    liveTvRefreshHours: 'Aggiorna elenchi e guide della Diretta TV ogni (ore)',
    liveTvRefreshHoursHelp: (r: RangeText) =>
      `Ogni quanto vengono scaricati di nuovo gli elenchi canali IPTV e le guide dei programmi XMLTV. Un download non riuscito viene ritentato prima: dopo 5 minuti, 15 minuti, poi ogni ora. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    liveTvBufferMinutes: 'Buffer di pausa e riavvolgimento per canale (minuti)',
    liveTvBufferMinutesHelp: (r: RangeText) =>
      `Gli utenti possono mettere in pausa un canale e tornare indietro fino al momento in cui hanno iniziato a guardarlo, al massimo questo numero di minuti, in jellyfin-web e nelle app il cui lettore lo consente. Il buffer resta su disco mentre qualcuno guarda il canale e viene eliminato pochi minuti dopo l’uscita dell’ultimo spettatore. 0 lo disattiva. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    liveTvBufferGigabytes: 'Spazio su disco per i buffer di pausa (GB)',
    liveTvBufferGigabytesHelp: (r: RangeText) =>
      `I buffer di tutti i canali insieme restano entro questo spazio ed entro metà dello spazio libero della cartella dei segmenti; i minuti più vecchi vengono eliminati per primi. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    backupsFolder: (folder: string) => `I backup del database vengono salvati in ${folder}.`,
    backups: 'Esegui il backup del database',
    backupsHelp:
      'Scrive una copia del database nella cartella indicata sotto nei momenti che Sistema › Pianificazione stabilisce per la sua operazione, ed elimina le più vecchie oltre il numero da conservare.',
    backupFolderLabel: 'Cartella dei backup',
    backupFolderHelp: {
      container:
        'Una cartella del container di Polyfin, quella mostrata se il campo è vuoto, nel suo volume dati. I backup sono più sicuri su un disco diverso da quello del database: montane uno lì, oppure altrove e inserisci qui il suo percorso. Polyfin deve poterci scrivere.',
      computer:
        'Una cartella del computer su cui gira Polyfin, quella mostrata se il campo è vuoto, nella sua cartella dati. I backup sono più sicuri su un disco diverso da quello del database: inserisci qui una cartella di un disco simile. Polyfin deve poterci scrivere.',
    },
    backupsKept: 'Backup da conservare',
    backupsKeptHelp: (r: RangeText) =>
      `Dopo ogni backup, Polyfin elimina i suoi backup più vecchi oltre questo numero. Gli altri file nella cartella non vengono mai toccati. Da ${r.min} a ${r.max}; ${r.default} per impostazione predefinita.`,
    backupPassphrase: 'Passphrase dei backup',
    backupPassphraseHelp: (min: number) =>
      `Cifra ogni backup mentre viene scritto, nella cartella e in ogni destinazione, che quindi non può leggerlo. Almeno ${min} caratteri. Non viene più mostrata. Viene cifrata se il server ha una POLYFIN_SECRET_KEY, e conservata così com’è altrimenti.`,
    backupPassphraseNew:
      'Conserva questa passphrase altrove rispetto a questo server, ad esempio in un gestore di password: una passphrase persa significa backup persi. Nessuno può ripristinarli senza di essa, nemmeno Polyfin. Controllala con l’occhio prima di salvare. I backup già creati restano come sono.',
    backupPassphraseRemoved:
      'I backup creati da ora in poi non sono cifrati. Quelli già creati richiedono ancora questa passphrase per essere ripristinati.',
    lastBackup: 'Ultimo backup',
    backupDestinations: 'Destinazioni',
    backupDestinationsHelp:
      'Ogni backup viene inviato anche a queste destinazioni, con lo stesso nome file, dopo essere stato scritto nella cartella: archivi compatibili S3, server SFTP o WebDAV. Un caricamento non riuscito viene ritentato al backup successivo.',
    webPlayerHelp:
      'Ciò che il lettore web (jellyfin-web, su /web/) mostra oltre alle proprie pagine. Il tema e lo script si applicano al successivo caricamento di una pagina del lettore web; il lettore web conserva il messaggio di accesso per un massimo di un minuto.',
    openWebPlayer: 'Apri il lettore web',
    webPlayerDefaults: {
      button: 'Ripristina i valori predefiniti',
      help: 'Riporta il tema, il CSS e il JavaScript personalizzati, il messaggio di accesso e le opzioni di questa sezione ai valori predefiniti di Polyfin, dopo aver elencato cosa cambia.',
      none: 'Ogni impostazione di questa sezione ha il suo valore predefinito.',
      title: 'Ripristinare i valori predefiniti del lettore web?',
      changes: 'Queste impostazioni tornano al loro valore predefinito:',
      value: (setting: string, value: string) => `${setting}: ${value}`,
      emptied: (setting: string) => `${setting}: svuotato`,
      kept: 'Le righe della Home, i temi scelti nelle pagine degli utenti e la copia conservata in Polyfin restano. Anche le impostazioni che ogni utente ha scelto nel lettore web: le ripristina con «Ripristina le mie preferenze», in Il mio account.',
      save: 'I valori predefiniti vanno nel modulo: «Salva» li applica, «Annulla modifiche» lascia le impostazioni com’erano.',
      confirm: 'Ripristina i valori predefiniti',
    },
    webTheme: 'Tema del server',
    webThemeHelp:
      'L’aspetto del lettore web per gli utenti che mantengono quello del server; ogni utente può avere il proprio, nella sua pagina in Utenti. LumaaGlaass è il tema incluso in Polyfin. L’aspetto di jellyfin-web non ha CSS né script personalizzati, e ogni utente ne sceglie i temi di visualizzazione in Impostazioni › Visualizzazione. Personalizzato usa il tuo CSS e il tuo JavaScript qui sotto, conservati mentre è scelto un altro tema.',
    webThemeChoices: {
      lumaaglaass: 'LumaaGlaass',
      none: 'Aspetto di jellyfin-web',
      custom: 'Personalizzato',
    },
    webThemeReload: 'Dopo una modifica, ricarica le pagine aperte del lettore web.',
    webThemeTexts: {
      lumaaglaass:
        'Ciò che Polyfin serve per LumaaGlaass, mostrato qui e non modificabile. Scegli Personalizzato, o «Modifica come personalizzato», per scrivere il tuo.',
      none: 'L’aspetto di jellyfin-web non serve CSS né JavaScript personalizzati. Scegli Personalizzato per scrivere il tuo.',
    },
    editAsCustom: 'Modifica come personalizzato',
    editAsCustomTitle: 'Sostituire i tuoi testi personalizzati?',
    editAsCustomConfirm:
      'Il tuo CSS e il tuo JavaScript personalizzati vengono sostituiti da quelli di LumaaGlaass, e il tema diventa Personalizzato. Salvare la pagina conserva la modifica.',
    themeCopy: 'Conserva una copia in Polyfin',
    themeCopyHelp: (depth: number, file: string, total: string, files: number) =>
      `Salva i fogli di stile, gli script, i caratteri e le immagini che i testi personalizzati caricano da altrove, come un tema su un CDN, nella cartella dei dati di Polyfin, e fa caricare i file da Polyfin: il tema funziona allora senza raggiungere il suo CDN. Segue @import, url() e gli indirizzi che gli script nominano, per ${depth} livelli, solo da indirizzi su internet, fino a ${file} per file, e ${total} e ${files} file in tutto.`,
    themeCopySaved: (files: number, size: string, date: string) =>
      `Una copia di ${files === 1 ? 'un file' : `${files} file`}, ${size}, salvata il ${date}.`,
    themeCopyFiles: 'File salvati',
    themeCopyUnsaved: (count: number) =>
      count === 1
        ? 'Non è stato possibile salvare un indirizzo; viene ancora caricato da altrove:'
        : `Non è stato possibile salvare ${count} indirizzi; vengono ancora caricati da altrove:`,
    themeCopyMissing: (count: number) =>
      count === 1
        ? 'Un file della copia manca nella cartella dei dati di Polyfin, come dopo il ripristino di un backup su un altro sistema. Nel frattempo i browser lo caricano dal suo indirizzo originale, il che richiede internet. Aggiorna la copia per scaricarlo di nuovo.'
        : `${count} file della copia mancano nella cartella dei dati di Polyfin, come dopo il ripristino di un backup su un altro sistema. Nel frattempo i browser li caricano dai loro indirizzi originali, il che richiede internet. Aggiorna la copia per scaricarli di nuovo.`,
    themeCopyOutside: (count: number) =>
      count === 1
        ? 'I testi personalizzati caricano un indirizzo da altrove:'
        : `I testi personalizzati caricano ${count} indirizzi da altrove:`,
    themeCopyStillOutside: (count: number) =>
      count === 1
        ? 'Un indirizzo aggiunto dopo la copia è caricato da altrove; aggiorna la copia per salvare anche quello:'
        : `${count} indirizzi aggiunti dopo la copia sono caricati da altrove; aggiorna la copia per salvare anche quelli:`,
    themeCopyNothing: 'I testi personalizzati non caricano nulla da altrove.',
    themeCopyKeep: 'Conserva una copia in Polyfin',
    themeCopyUpdate: 'Aggiorna la copia',
    themeCopyRemove: 'Rimuovi la copia',
    themeCopyRemoveTitle: 'Rimuovere la copia?',
    themeCopyRemoveConfirm:
      'I suoi file vengono eliminati, e i testi personalizzati li caricano di nuovo dai loro indirizzi originali.',
    themeCopyKept: 'Copia salvata. Ricarica le pagine aperte del lettore web tra un minuto.',
    themeCopyRemoved: 'Copia rimossa. Ricarica le pagine aperte del lettore web tra un minuto.',
    themeCopyFailed:
      'Non è stato possibile salvare alcun file, quindi nessuna copia è stata fatta:',
    themeCopySaveFirst: 'Salva prima le modifiche: la copia viene fatta dai testi salvati.',
    themeCopyKinds: {
      stylesheet: 'foglio di stile',
      script: 'script',
      font: 'carattere',
      image: 'immagine',
    },
    themeCopyReasons: {
      private_address: 'su una rete locale, o reindirizzato lì',
      not_http: 'reindirizzato a un indirizzo né http né https',
      unavailable: 'non disponibile',
      timeout: 'ha impiegato troppo tempo',
      wrong_type: 'non è un file del tipo con cui è caricato',
      too_large: 'più grande del limite per un file',
      total_too_large: 'oltre il limite dell’intera copia',
      too_many_files: 'oltre il numero di file consentito',
      too_deep: 'nominato troppi livelli più in basso',
      built_at_run_time:
        'completato da uno script quando viene eseguito, cosa che nessuna copia può seguire',
    },
    customCss: 'CSS personalizzato',
    customCssHelp:
      'Applicato a ogni pagina del lettore web, per ogni utente, come CSS personalizzato di Jellyfin. Gli utenti possono disattivarlo in Impostazioni › Visualizzazione.',
    customJs: 'JavaScript personalizzato',
    customJsHelp:
      'Caricato da ogni pagina del lettore web, dopo i suoi script. Se vuoto, non viene caricato nulla.',
    customJsWarningTitle: 'Incolla solo codice di cui ti fidi',
    customJsWarning:
      'Questo script viene eseguito nel browser di ogni utente che apre il lettore web su questo server, con il suo account. Può leggere ciò che vede e agire al suo posto.',
    loginDisclaimer: 'Messaggio di accesso',
    loginDisclaimerHelp:
      'Mostrato sotto il modulo di accesso del lettore web. Testo semplice, Markdown o HTML; il lettore web rimuove l’HTML non sicuro.',
    addVersionsToOpenPage: 'Aggiungi le versioni alla pagina aperta di un titolo',
    addVersionsToOpenPageHelp:
      'Aggiunge le versioni trovate dagli add-on al menu delle versioni della pagina di un film o di un episodio mentre è aperta, mantenendo la versione scelta. Se disattivato, una pagina aperta prima che venisse trovata una versione elenca comunque le prime man mano che arrivano, e i suoi pulsanti di riproduzione attendono comunque una versione; le altre compaiono alla successiva apertura della pagina.',
    versionBadges: 'Badge delle versioni',
    versionBadgesHelp:
      'Mostra una fila di badge per la versione scelta, sotto il menu Versione di un titolo e nei controlli di riproduzione: risoluzione, HDR, codec video, audio, edizione e lingue audio. Provengono dall’analisi della versione non appena Polyfin ne ha una, altrimenti dalle etichette dell’add-on.',
    posterRatings: 'Mostra i voti sulle locandine',
    posterRatingsHelp:
      'Mostra il voto a stelle di un film o di una serie sulla sua locandina nel lettore web quando vi arriva il puntatore o il focus, con i punteggi della critica e del pubblico finché è impostata una chiave API MDBList per i voti in Impostazioni › Contenuti. Per tutti gli utenti. Finché Badge sulle locandine è attivato in Impostazioni › Contenuti, al loro posto si vedono i badge.',
    homeRows: 'Righe della Home',
    homeRowsHelp:
      'Righe che il lettore web aggiunge alla sua pagina Home, nella loro posizione, per tutti gli utenti o per utenti scelti. Ogni utente può disattivare una riga in Il mio account › Righe della Home; le sezioni proprie del lettore web restano nelle sue Impostazioni › Home. Ogni riga esclude ciò che l’utente non può vedere: i titoli oltre il suo controllo parentale, i generi bloccati, i titoli nascosti e le librerie a lui nascoste.',
    homeRow: {
      loading: 'Caricamento delle righe della Home…',
      empty: 'Nessuna riga della Home',
      emptyHint: 'La pagina Home del lettore web mostra solo le proprie sezioni.',
      add: 'Aggiungi una riga',
      addTitle: 'Aggiungi una riga della Home',
      editTitle: (name: string) => `Modifica ${name}`,
      edit: 'Modifica',
      delete: 'Elimina',
      deleteTitle: (name: string) => `Eliminare ${name}?`,
      deleteBody:
        'La riga scompare dalla pagina Home di ogni utente e la sua libreria scompare dalle altre applicazioni.',
      deleted: (name: string) => `${name} eliminata.`,
      saved: (name: string) => `${name} salvata.`,
      create: 'Aggiungi',
      creating: 'Aggiunta…',
      save: 'Salva',
      saving: 'Salvataggio…',
      name: 'Nome',
      nameHelp: 'Il titolo della riga nella pagina Home.',
      becauseNameHelp:
        'Ogni riga prende questo nome, seguito dal titolo a cui si riferisce: «Perché hai guardato Film di esempio».',
      watchlistNameHelp:
        'Il suo nome in questo elenco. Ogni utente vede la riga con il nome della propria playlist Da guardare: quello predefinito nella sua lingua, o quello che le ha dato.',
      playlistsNameHelp:
        'Il suo nome in questo elenco e in Il mio account. Nella pagina Home, ogni riga ha il nome della sua playlist.',
      kind: 'Tipo',
      kinds: {
        catalog: 'Un catalogo',
        collection: 'Una collezione',
        because: 'Perché hai guardato',
        new: 'Novità nelle tue librerie',
        available: 'Ora disponibili',
        waiting: 'Ancora in attesa',
        trakt: 'Consigliati su Trakt',
        picks: 'Scelti per te',
        watchlist: 'Da guardare',
        playlists: 'Le mie playlist',
        playlist: 'Playlist',
      },
      kindDetails: {
        catalog: 'La prima pagina di un catalogo di addon',
        collection: 'I titoli di una collezione',
        because: 'Titoli simili agli ultimi visti da ogni utente',
        new: 'Titoli arrivati negli ultimi 7 giorni',
        available: 'Titoli da guardare con una versione trovata',
        waiting: 'Titoli da guardare ancora senza versione',
        trakt: 'Per gli utenti che hanno collegato Trakt',
        picks: 'Secondo il profilo dei gusti di ogni utente',
        watchlist: 'La lista da guardare di ogni utente',
        playlists: 'Una riga per playlist segnata con ♥ da ogni utente',
        playlist: 'Una playlist scelta da te',
      },
      kindHelp: {
        catalog:
          'La prima pagina di un catalogo degli add-on del server, che sia una libreria o no, ad esempio un catalogo di tendenze. Gli utenti che non usano gli add-on del server, o a cui la sua libreria è nascosta, non la vedono.',
        collection:
          'I titoli di una collezione: una creata dagli utenti, una lista intelligente mostrata come collezione o una collezione di un add-on.',
        because:
          'Una riga per ciascuno degli ultimi film e serie TV riprodotti dall’utente, con i titoli simili, come li propongono i consigli sui film. Nessuna finché «Titoli simili» è disattivato.',
        new: 'I titoli arrivati nei cataloghi delle librerie dell’utente negli ultimi 7 giorni, dal più recente. Polyfin li conta dal momento in cui ha visto per la prima volta ogni titolo in ogni catalogo.',
        available:
          'I titoli non iniziati della playlist «Da guardare» dell’utente per cui l’ultimo controllo ha trovato versioni, dagli ultimi trovati. Una versione trovata non è ancora stata provata: la sua riproduzione può ancora non riuscire.',
        waiting:
          'I titoli non iniziati della playlist «Da guardare» dell’utente per cui l’ultimo controllo non ha trovato alcuna versione, o non ancora usciti, nell’ordine della playlist. Un titolo non ancora controllato non è in nessuna delle due righe.',
        trakt:
          'I film e le serie che Trakt consiglia all’utente, letti con la sua connessione a Trakt ogni 12 ore, senza quelli della sua collezione o Watchlist di Trakt né quelli che ha già visto. La vedono solo gli utenti che hanno collegato Trakt in Il mio account › Monitoraggio; la prima volta appare appena Trakt ha risposto.',
        picks:
          'I film e le serie delle librerie dell’utente, liste intelligenti comprese, che il suo profilo dei gusti mette per primi, senza quelli già riprodotti né quelli di un genere che non gli piace. Finché il profilo non lo conosce abbastanza, i primi titoli delle librerie, i più popolari per primi. Ogni utente vede il proprio profilo in Il mio account.',
        watchlist:
          'La playlist Da guardare di ciascun utente, nel suo ordine, con il nome che ha per lui.',
        playlists:
          'Una riga per ogni playlist che l’utente ha segnato con ♥ e può vedere, in ordine di nome, ognuna con il nome della sua playlist. La sua playlist Da guardare è esclusa finché gli è mostrata una riga Da guardare.',
        playlist:
          'Una playlist scelta da te, nel suo ordine. Ricevono la riga solo gli utenti che possono vederla: il proprietario, chi la condivide, o tutti quando è pubblica.',
      },
      defaultNames: {
        because: 'Perché hai guardato',
        new: 'Novità nelle tue librerie',
        available: 'Ora disponibili',
        waiting: 'Ancora in attesa',
        trakt: 'Consigliati su Trakt',
        picks: 'Scelti per te',
        watchlist: 'Da guardare',
        playlists: 'Le mie playlist',
      },
      catalog: 'Catalogo',
      noCatalog: 'Gli add-on del server non hanno cataloghi da mostrare.',
      collection: 'Collezione',
      noCollection: 'Non ci sono ancora collezioni.',
      collectionSources: {
        users: 'Create dagli utenti',
        smart: 'Lista intelligente',
        addon: 'Add-on',
      },
      playlist: 'Playlist',
      playlistHelp:
        'Una playlist privata è visibile solo al proprietario e a chi la condivide, anche quando la riga è mostrata a tutti.',
      noPlaylist: 'Non c’è ancora nessuna playlist. Gli utenti le creano nelle app Jellyfin.',
      playlistAccess: {
        public: 'Pubblica',
        shared: 'Condivisa',
        private: 'Privata',
      },
      choose: 'Scegli…',
      unknownCatalog: 'Un catalogo non più disponibile',
      unknownCollection: 'Una collezione non più disponibile',
      unknownPlaylist: 'Una playlist non più disponibile',
      count: 'Righe',
      countHelp: 'Quanti degli ultimi film e serie TV riprodotti ottengono una riga, da 1 a 10.',
      playlistsCountHelp:
        'Quante playlist segnate con ♥ ottengono al massimo una riga, da 1 a 10, le prime per nome.',
      place: 'Posizione',
      places: {
        top: 'In alto',
        resume: 'Dopo «Continua a guardare»',
        nextup: 'Dopo «Prossimo»',
        bottom: 'In basso',
      },
      placeHelp:
        'Dove la mostra il lettore web. Se la pagina Home di un utente non mostra quella sezione, la riga prende la posizione precedente.',
      shownTo: 'Mostrata a',
      everyone: 'Tutti gli utenti',
      chosenUsers: 'Utenti scelti',
      users: 'Utenti',
      noUser: 'Scegli almeno un utente.',
      shownToUsers: (count: number) => (count === 1 ? '1 utente' : `${count} utenti`),
      rowsCount: (count: number) => (count === 1 ? '1 riga' : `${count} righe`),
      library: 'Anche una libreria nelle altre applicazioni',
      libraryHelp:
        'Alle altre applicazioni non si può dare un nuovo tipo di sezione della Home: così la riga diventa anche una libreria, senza tipo, che elencano tra le librerie dell’utente, con una riga dei suoi ultimi titoli nella loro Home.',
      libraryBadge: 'Libreria',
      note: 'Nota per gli utenti',
      noteHelp: (length: number, max: number) =>
        `Mostrata sotto il nome della riga nel lettore web e nella notifica, firmata con il tuo nome. ${length}/${max}`,
      notify: 'Avvisa gli utenti',
      notifyHelp:
        'Una volta, quando la riga inizia a essere mostrata a ciascuno: sulle sue destinazioni di notifica e sulle sue app che accettano messaggi, subito o alla prossima connessione.',
      leavePlayed: 'Togli i titoli che hanno guardato',
      leavePlayedHelp:
        'Un titolo iniziato o guardato da un utente esce dalla sua riga e dalla sua libreria.',
      toldCount: (told: number, users: number) => `Avvisati: ${told} su ${users}`,
      seenCount: (seen: number, users: number) => `Vista da ${seen} su ${users}`,
      moveLabel: 'Sposta',
      schedule: 'Programmazione',
      scheduleHelp:
        'Quando la riga è mostrata, nel fuso orario del server. Lasciata così, è mostrata sempre.',
      startDate: 'Dal',
      endDate: 'Al',
      datesHelp: 'Entrambe le date sono incluse; ciascuna può restare vuota.',
      dateOrder: 'La data di fine non può precedere la data di inizio.',
      days: 'Giorni',
      daysHelp: 'Nessuno scelto: tutti i giorni.',
      hours: 'Orari',
      allDay: 'Tutto il giorno',
      someHours: 'Certi orari',
      startHour: 'Dalle',
      endHour: 'Alle',
      hoursHelp:
        'Una fine prima dell’inizio supera la mezzanotte, e quella notte appartiene al giorno in cui inizia: dalle 22:00 alle 02:00 il venerdì finisce il sabato alle 02:00.',
      libraryDatesOnly:
        'Una riga che è anche una libreria segue solo le sue date, così non compare e scompare di ora in ora nelle altre applicazioni.',
      scheduled: 'Programmata',
      notShownNow: 'Non mostrata ora',
      preview: 'Anteprima come…',
      previewTitle: 'Anteprima come un utente',
      previewUser: 'Utente',
      previewHelp:
        'Le righe che il lettore web di questo utente mostra ora nella sua pagina Home, nella loro posizione, con il suo controllo parentale, i suoi generi bloccati, i suoi titoli nascosti, le librerie nascoste a lui e le righe che ha disattivato. Le sezioni proprie del lettore web non sono mostrate.',
      previewChoose: 'Scegli un utente per vedere le sue righe della Home.',
      previewLoading: 'Caricamento dell’anteprima…',
      previewEmpty: 'Questo utente non vede nessuna riga della Home ora.',
    },
    codeSize: (used: number, max: number) =>
      `${used} KB di ${max >= 1024 ? `${max / 1024} MB` : `${max} KB`}`,
    codeKeys: 'Tab inserisce spazi; premi Escape, poi Tab, per uscire dal campo.',
  },
  settingsPage: {
    searchHint: 'Per nome o descrizione.',
    noMatch: 'Nessuna impostazione corrisponde a questa ricerca.',
    sections: {
      variables: 'Variabili d’ambiente',
    },
    variablesHelp:
      'Sola lettura. Sono impostate sul container (ambiente Docker, file compose o modello Unraid) e si applicano all’avvio di Polyfin: modificale lì, poi riavvia il container. Le variabili che prima impostavano altre opzioni vengono copiate una sola volta nelle impostazioni, al primo avvio di questa versione, e poi non vengono più lette: modificale nelle impostazioni. I segreti sono nascosti e l’indirizzo del database mostra solo l’host e il nome del database.',
    value: 'Valore in uso',
    defaultValue: 'Predefinito',
    setValue: 'Impostata',
    hidden: 'Nascosta',
    empty: 'Vuota',
    notRead: 'Non letta da Polyfin',
    searchPlaceholder: 'Cerca un’impostazione',
    results: (count: number) =>
      count === 1 ? '1 impostazione trovata' : `${count} impostazioni trovate`,
    noMatchHelp: 'Prova con un’altra parola, ad esempio il nome di una variabile o di un servizio.',
    variableHint: 'Variabile d’ambiente',
    ledes: {
      general:
        'Il nome del server, la sua lingua, come le applicazioni accedono e lo trovano, e il controllo di nuove versioni.',
      moonfin:
        'Il compagno che cercano le app di Moonfin, le impostazioni da cui partono e i messaggi ai loro utenti.',
      playback:
        'Come Polyfin prepara e legge ciò che riproduce, cosa conserva dei file letti, la cronologia di riproduzione e le lingue predefinite.',
      versions:
        'Quale versione di un film o di un episodio viene riprodotta per prima e quali versioni sono nascoste.',
      content:
        'Pulsanti per saltare l’intro, titoli simili, immagini generate, voti, testi delle canzoni, volume uniforme tra i brani e soglie di riproduzione.',
      catalogs: 'Quanto Polyfin legge dai cataloghi degli add-on, e con quale frequenza.',
      security:
        'Add-on e importazioni degli utenti, account bloccati, dispositivi inutilizzati e reverse proxy.',
      liveTv:
        'Ogni quanto vengono riscaricati gli elenchi canali e le guide IPTV, e quanto di ogni canale viene conservato per la pausa e il riavvolgimento.',
      diagnostics: 'Il registro dettagliato e le variabili d’ambiente in uso.',
      notifications:
        'Dove Polyfin segnala, per ogni utente, nuovi episodi, registrazioni, riproduzioni e connessioni che si interrompono, oltre ai problemi dello stato di salute, ai nuovi utenti, alle nuove versioni e agli account bloccati, e invia il riepilogo settimanale, il mese in sintesi e l’anno in sintesi.',
    },
    groups: {
      skip: 'Salta intro e titoli di coda',
      titlePages: 'Pagine dei titoli',
      images: 'Immagini',
      releases: 'Uscite dei film',
      ratings: 'Voti',
      posters: 'Locandine',
      music: 'Musica',
      thresholds: 'Soglie di riproduzione',
    },
    leaveTitle: 'Uscire senza salvare?',
    leaveBody:
      'Le modifiche apportate in questa sezione non sono ancora salvate. Andranno perse se esci.',
    leave: 'Esci senza salvare',
    stay: 'Resta',
    variablesEmpty: 'Nessuna variabile da mostrare',
    variablesEmptyHelp: 'Imposta le variabili POLYFIN_ sul container, poi riavvialo.',
  },
}

export default settings
