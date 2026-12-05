import type en from '../en/account'

const account: typeof en = {
  account: {
    title: 'Il mio account',
    signedInAs: 'Accesso effettuato come ',
    roles: { administrator: 'Amministratore', member: 'Membro' },
    sectionsLabel: 'Sezioni dell’account',
    /** The link to Content › Sources, for an administrator told to change something there. */
    openSources: 'Apri Origini',
    /** The words above each group of sections, in the list of sections. */
    groups: {
      account: 'Account',
      watching: 'Cosa guardo',
      languageSound: 'Lingue e audio',
      services: 'Servizi',
      import: 'Importa',
    },
    sections: {
      statistics: 'Statistiche',
      tracking: 'Monitoraggio',
      resume: 'Continua a guardare',
      nextUp: 'Prossimo',
      hidden: 'Titoli nascosti',
      homeRows: 'Righe della Home',
      trackChoices: 'Scelta delle tracce',
      taste: 'Profilo dei gusti',
      metadataLanguage: 'Lingua dei metadati',
      webTheme: 'Tema del lettore web',
      appearance: 'Aspetto',
      languages: 'Lingue',
      moonfin: 'Moonfin',
      browserScript: 'Script del browser',
      sound: 'Audio',
      sharedLinks: 'Link condivisi',
      reminders: 'Promemoria',
      liveTv: 'Diretta TV',
      import: 'Importa da un altro server',
      appImport: 'Importa da un’applicazione',
      notifications: 'Notifiche',
      devices: 'Dispositivi',
      password: 'Password',
      twoStep: 'Accesso in due passaggi',
      provider: 'Provider di identità',
    },
    metadataLanguage: {
      help: 'La lingua di nomi, trame e immagini dei titoli nelle tue applicazioni, quando uno degli add-on del server li descrive in quella lingua; i titoli che nessun add-on descrive in quella lingua mantengono la descrizione del server. Generi, classificazioni e persone restano uguali per tutti. I nomi che Polyfin crea da sé, come le stagioni, la seguono quando Polyfin la parla: inglese, francese, tedesco, spagnolo, italiano o portoghese.',
      label: 'Lingua dei metadati',
      server: 'Quella del server',
      noLanguage:
        'Nessun add-on del server ha ancora una lingua, quindi i titoli sono descritti in quella del server. Un amministratore assegna una lingua agli add-on in Contenuti › Origini.',
      /** The same, to an administrator, who gives addons a language themselves. */
      noLanguageAdministrator:
        'Nessun add-on del server ha ancora una lingua, quindi i titoli sono descritti in quella del server. Assegna una lingua a uno di essi nella sua pagina, in Contenuti › Origini.',
      saved: 'Lingua dei metadati salvata.',
    },
    webTheme: {
      help: 'L’aspetto del lettore web in ogni browser in cui accedi. L’aspetto di jellyfin-web è più leggero, per televisori e telefoni meno recenti; i browser troppo vecchi per LumaaGlaass lo ricevono da soli. Un browser mostra una modifica quando il lettore web viene riaperto lì, o appena accedi lì.',
      label: 'Tema del lettore web',
      server: (theme: string) => `Quello del server (${theme})`,
      choices: {
        lumaaglaass: 'LumaaGlaass',
        none: 'Aspetto di jellyfin-web',
        custom: 'Personalizzato',
      },
      saved: 'Tema del lettore web salvato.',
    },
    moonfin: {
      sectionHelp:
        'Le app di Moonfin trovano il compagno di Polyfin: le tue impostazioni sincronizzate tra i tuoi dispositivi, le valutazioni di MDBList e gli extra di TMDB. Le altre app non notano alcun cambiamento.',
      label: 'Compagno di Moonfin',
      help: 'Disattivato, le app di Moonfin funzionano come con qualsiasi server: le tue impostazioni restano su ogni dispositivo.',
      server: (state: string) => `Valore del server (${state})`,
      saved: 'Compagno di Moonfin salvato.',
      sync: 'Impostazioni sincronizzate',
      notSynced: 'Non ancora sincronizzate',
      settings: (count: number) => (count === 1 ? '1 impostazione' : `${count} impostazioni`),
      settingsIn: (count: string, profiles: string) => `${count} in ${profiles}`,
      lastSaved: (when: string) => `Salvate ${when}`,
      lastSavedBy: (when: string, app: string) => `Salvate ${when} da ${app}`,
      profiles: { global: 'Globale', tv: 'TV', desktop: 'Desktop', mobile: 'Mobile' },
      reset: 'Reimposta le mie impostazioni sincronizzate',
      resetTitle: 'Reimpostare le tue impostazioni sincronizzate?',
      resetConfirm:
        'Polyfin dimentica le impostazioni che le app di Moonfin hanno sincronizzato per te. I tuoi dispositivi ripartono poi dai valori predefiniti del server.',
      resetUser: 'Reimposta',
      resetDone: 'Impostazioni sincronizzate reimpostate.',
      pin: {
        title: 'PIN di accesso',
        none: 'Nessuno. Un PIN impostato in un’app di Moonfin arriva qui la prossima volta che viene digitato.',
        ownSet:
          'Le app di Moonfin lo chiedono prima di aprire il tuo profilo, su ogni dispositivo.',
        userSet:
          'Le app di Moonfin lo chiedono prima di aprire questo profilo, su ogni dispositivo.',
        waiting: (time: string) =>
          `Troppi tentativi errati: nessuno viene verificato prima delle ${time}.`,
        wrong: (count: number) =>
          count === 1
            ? '1 tentativo errato dall’ultimo PIN corretto.'
            : `${count} tentativi errati dall’ultimo PIN corretto.`,
        add: 'Imposta un PIN',
        change: 'Cambia PIN',
        remove: 'Rimuovi PIN',
        addTitle: 'Imposta un PIN di accesso',
        changeTitle: 'Cambia il PIN di accesso',
        ownText:
          'Le app di Moonfin lo chiedono nella scelta dell’utente prima di aprire il tuo profilo, su ogni dispositivo. Le altre app e l’accesso a Polyfin non lo chiedono mai.',
        userText: (name: string) =>
          `Le app di Moonfin lo chiedono nella scelta dell’utente prima di aprire il profilo di ${name}. Un nuovo PIN sostituisce il vecchio senza chiederlo, ed è così che si reimposta un PIN dimenticato, e mette fine a ogni attesa dopo tentativi errati.`,
        current: 'PIN attuale',
        forgot: 'Dimenticato? Un amministratore può impostarne uno nuovo.',
        new: 'Nuovo PIN',
        digits: 'Quattro cifre.',
        save: 'Salva PIN',
        removeTitle: 'Rimuovere il tuo PIN di accesso?',
        removeText: 'Le app di Moonfin aprono poi il tuo profilo senza chiedere un PIN.',
        userRemoveTitle: (name: string) => `Rimuovere il PIN di accesso di ${name}?`,
        userRemoveText: 'Le app di Moonfin aprono poi il suo profilo senza chiedere un PIN.',
        saved: 'PIN salvato.',
        removed: 'PIN rimosso.',
      },
    },
    browserScript: {
      sectionHelp:
        'Un pulsante Polyfin nelle pagine dei titoli di IMDb, TMDB, Trakt, Letterboxd e TheTVDB. Trova il titolo su questo server, lo riproduce su uno dei tuoi dispositivi, lo prepara o lo aggiunge ai tuoi preferiti, a «Da guardare» o alle tue playlist. Comunica solo con questo server.',
      managers: 'Funziona in un gestore di userscript, da installare una volta in ogni browser:',
      browsers: {
        chromium: {
          name: 'Chrome, Edge e Brave',
          how: 'Violentmonkey. Poi, nella pagina delle estensioni del browser, apri i dettagli del gestore e attiva l’opzione che consente gli script utente. Tampermonkey esegue lo script dentro la pagina, dove resta disattivato.',
        },
        firefox: {
          name: 'Firefox',
          how: 'Violentmonkey. Tampermonkey esegue lo script dentro la pagina, dove resta disattivato.',
        },
        safari: {
          name: 'Safari su Mac, iPhone e iPad',
          how: 'L’app Userscripts, dall’App Store. Attivala nelle estensioni di Safari e consentila sui cinque siti e, per installare lo script, sull’indirizzo di questo server. Con un server su http://, non aggiorna lo script: reinstallalo dopo aver aggiornato Polyfin, oppure usa HTTPS con un certificato di cui i tuoi dispositivi si fidano.',
        },
      },
      install: 'Installa lo script del browser',
      installHelp:
        'Il tuo gestore mostra lo script e ti chiede di confermare. Poi lo mantiene aggiornato con questo server; in Safari, solo in HTTPS.',
      signIn:
        'Poi apri la pagina di un titolo su uno dei cinque siti e accedi dal pulsante Polyfin con Quick Connect: la tua password non viene mai digitata lì.',
      docs: 'Come funziona',
    },
    audioRegion: {
      help: 'Il doppiaggio che preferisci quando una lingua viene doppiata a parte per una regione: il francese di Francia o del Québec, lo spagnolo di Spagna o dell’America Latina, il portoghese del Brasile o del Portogallo. Si applica alla lingua audio scelta nelle tue applicazioni, altrimenti a quella del server, quando è la lingua della regione, e la sceglie quando non ce n’è nessuna. In quella lingua, le tracce audio della regione vengono riprodotte per prime, e le sue versioni vengono prima quando il server ordina le versioni per lingua.',
      label: 'Regione audio',
      none: 'Nessuna',
      saved: 'Regione audio salvata.',
      regions: {
        'fr-FR': 'Francese (Francia)',
        'fr-CA': 'Francese (Québec)',
        'es-ES': 'Spagnolo (Spagna)',
        'es-419': 'Spagnolo (America Latina)',
        'pt-BR': 'Portoghese (Brasile)',
        'pt-PT': 'Portoghese (Portogallo)',
      },
    },
    interfaceSize: {
      help: 'La dimensione dei testi e dei comandi di questa applicazione di amministrazione in ogni browser in cui accedi. Compatta mostra più di una pagina su un computer; Grande si legge meglio su un televisore, un tablet o da lontano. Un telefono mostra entrambe allo stesso modo. Senza accesso, un browser mantiene l’ultima dimensione che ha mostrato.',
      label: 'Dimensione dell’interfaccia',
      compact: 'Compatta',
      large: 'Grande',
      saved: 'Dimensione dell’interfaccia salvata.',
    },
    sound: {
      help: 'Due modi per rendere i tuoi video più forti e più uniformi di come li riproducono le tue app, ciascuno con il suo costo. Valgono dalla tua prossima riproduzione.',
      boostVolume: 'Aumenta il volume nel lettore web',
      boostVolumeHelp:
        'Rende i video più forti nel lettore web, in un browser e nelle app Jellyfin per Android e iOS: circa 8 dB nei passaggi tranquilli e 5 dB in quelli forti, con un compressore che contiene i picchi, e il volume del lettore continua a funzionare. Il lavoro lo fa il tuo browser, ma perché raggiunga gli stream degli add-on, il server invia esso stesso quegli stream al tuo lettore web invece di mandarlo alla loro sorgente, il che usa la banda del server. Non raggiunge i lettori propri delle app, né gli stream che un iPhone o un iPad riproduce come HLS. Anche il menu delle impostazioni del lettore lo attiva e lo disattiva.',
      convertSound: 'Converti l’audio per uniformarlo',
      convertSoundHelp:
        'Il server converte l’audio dei tuoi video e canali e lo uniforma a -16 LUFS, con l’immagine copiata, così ogni app lo riproduce più forte e in modo uniforme. Il costo: nulla viene riprodotto direttamente, ogni riproduzione usa un po’ del processore del server, e l’audio surround arriva a un amplificatore convertito invece che come traccia originale.',
      saved: 'Audio salvato.',
      group: 'Li imposta il tuo gruppo: un amministratore li cambia nella sua pagina.',
    },
    onNow: {
      help: 'Cosa mostra la fila «In onda ora», nella schermata iniziale e nella pagina Diretta TV del player web e delle app Jellyfin. I tuoi canali preferiti vengono per primi.',
      favoritesOnly: 'Solo canali preferiti',
      favoritesOnlyHelp:
        '«In onda ora» mostra solo i tuoi canali preferiti. Quando nessuno di essi trasmette qualcosa, mostra tutti i canali.',
      on: '«In onda ora» adesso mostra solo i tuoi canali preferiti.',
      off: '«In onda ora» mostra tutti i canali, prima i tuoi preferiti.',
    },
    taste: {
      help: 'Ciò che Polyfin ha imparato dei tuoi gusti dai film e dalle serie che hai finito, rivisto, interrotto presto, apprezzato, non apprezzato, messo tra i preferiti e nascosto, i più recenti contano di più. Quando ti conosce abbastanza, ordina Scelti per te, i titoli simili e i suggerimenti. Resta sul server: lo vedi solo tu.',
      notBuilt: 'Non ancora creato',
      notBuiltHelp: 'Polyfin crea il tuo profilo in background, ogni ora.',
      certainty: 'Quanto ti conosce',
      builtFrom: (titles: number) => `Creato da ${titles === 1 ? '1 titolo' : `${titles} titoli`},`,
      belowGate:
        'Polyfin non ti conosce ancora abbastanza: finisci o metti «Mi piace» ad altri film e serie. Fino ad allora, Scelti per te mostra i titoli più popolari, e le altre liste mantengono il loro ordine abituale.',
      facets: {
        genre: 'Generi',
        director: 'Regia',
        cast: 'Cast',
        decade: 'Decenni',
        language: 'Lingue',
      },
      liked: 'Ti piace',
      disliked: 'Ti piace meno',
      vetoed: 'escluso da Scelti per te',
      taglines: 'Dimmi perché un titolo fa per me',
      taglinesHelp:
        'La pagina di un titolo inizia con «87% per te · perché ti piace …», quando il tuo profilo ti conosce abbastanza.',
      taglinesOn: 'Ora i titoli dicono perché fanno per te.',
      taglinesOff: 'I titoli non dicono più perché fanno per te.',
    },
    homeRows: {
      help: 'Le righe che l’amministratore aggiunge per te alla pagina Home del player web. Disattivane una per escluderla dalla tua pagina Home e, quando lo è anche lì, dalle tue librerie nelle altre applicazioni. Le sezioni proprie del player web restano nelle sue Impostazioni › Home.',
      empty: 'Nessuna riga della Home',
      emptyHelp:
        'L’amministratore non ha aggiunto alcuna riga per te alla pagina Home del player web.',
      watchlistKind: 'La tua playlist Da guardare',
      playlistsKind: 'Una riga per ogni playlist segnata con ♥',
      on: (name: string) => `${name} è di nuovo nella tua pagina Home.`,
      off: (name: string) => `${name} è stata rimossa dalla tua pagina Home.`,
    },
    trackChoices: {
      help: 'Quando scegli una traccia audio o dei sottotitoli diversi da quelli che una serie o un film riproduce in modo predefinito, le riproduzioni successive mantengono quella lingua, in ogni episodio e in qualsiasi versione, in tutte le app. Segue «Imposta la traccia audio sulla base dell’elemento precedente» e «Imposta la traccia sottotitoli sulla base dell’elemento precedente» nelle impostazioni di riproduzione del player web, attive a meno che tu non le abbia disattivate.',
      none: 'Nessuna scelta di tracce salvata.',
      kept: (count: number) =>
        count === 1
          ? 'Scelte di tracce salvate per 1 serie o film.'
          : `Scelte di tracce salvate per ${count} serie e film.`,
      forget: 'Dimentica le mie scelte di tracce',
      title: 'Dimenticare le tue scelte di tracce?',
      confirmHelp:
        'Ogni serie e film riproduce di nuovo le tracce scelte dalle tue preferenze di lingua.',
      confirm: 'Dimentica',
      forgetting: 'Eliminazione…',
      done: 'Le tue scelte di tracce sono state dimenticate.',
    },
    watching: {
      resumeHelp:
        'I titoli in corso nel tuo «Continua a guardare», per le applicazioni che non permettono di rimuoverne uno. Rimuovi toglie un titolo senza cambiarne lo stato di visto. Un’importazione da un servizio di tracciamento o da un’applicazione lo riporta solo con un punto di ripresa più recente.',
      hiddenHelp:
        'I titoli che hai nascosto da librerie, righe della Home, ricerche e titoli simili. Si aprono comunque da un link. Nel player web, il menu ⋮ di un titolo lo nasconde.',
      remove: 'Rimuovi',
      removeLabel: (name: string) => `Rimuovi ${name} da «Continua a guardare»`,
      removed: (name: string) => `${name} è stato rimosso da «Continua a guardare».`,
      resumeEmpty: 'Niente in corso',
      resumeEmptyHelp: 'I film e gli episodi che inizi compaiono qui finché non li finisci.',
      progress: (position: string, runtime: string) => `${position} di ${runtime}`,
      showAgain: 'Mostra di nuovo',
      showLabel: (name: string) => `Mostra di nuovo ${name}`,
      shown: (name: string) => `${name} è di nuovo nelle tue liste.`,
      hiddenEmpty: 'Nessun titolo nascosto',
      hiddenEmptyHelp: 'Nascondi un titolo dal suo menu ⋮ nel player web.',
      hiddenOn: 'Nascosto',
      nextUpHelp:
        'Il prossimo episodio di ogni serie che stai guardando, come le tue applicazioni mostrano «Prossimo». Rimuovi toglie una serie da «Prossimo» senza cambiare ciò che hai guardato, finché non ne riproduci un episodio o ne esce uno nuovo; la sua pagina si apre comunque sul prossimo episodio. Nel player web, il menu ⋮ di una scheda di «Prossimo» fa lo stesso.',
      nextUpRemoveLabel: (name: string) => `Rimuovi ${name} da «Prossimo»`,
      nextUpRemoved: (name: string) => `${name} è stato rimosso da «Prossimo».`,
      nextUpEmpty: 'Niente in «Prossimo»',
      nextUpEmptyHelp: 'Le serie che stai guardando compaiono qui con il loro prossimo episodio.',
      nextUpRemovedList: 'Serie rimosse da «Prossimo»',
      nextUpRemovedOn: 'Rimossa',
      nextUpDroppedList: 'Abbandonate su un servizio di monitoraggio',
      nextUpDroppedHelp:
        'Tornano in «Prossimo», «In arrivo» e «Continua a guardare» appena il servizio non le segna più come abbandonate o riproduci uno dei loro episodi.',
      nextUpDroppedOn: (service: string) => `Abbandonata su ${service}`,
      nextUpShowLabel: (name: string) => `Mostra di nuovo ${name} in «Prossimo»`,
      nextUpShown: (name: string) => `${name} è di nuovo in «Prossimo».`,
      withResume: 'Rimuovere da «Continua a guardare» toglie anche la serie da «Prossimo»',
      withResumeHelp:
        'Rimuovere un episodio da «Continua a guardare» toglie allora anche la sua serie da «Prossimo», allo stesso modo, finché non ne riproduci un episodio o ne esce uno nuovo.',
      withResumeOn: 'Rimuovere da «Continua a guardare» ora toglie anche la serie da «Prossimo».',
      withResumeOff: 'Rimuovere da «Continua a guardare» non toglie più la serie da «Prossimo».',
      kinds: {
        movie: 'Film',
        series: 'Serie TV',
        episode: 'Episodio',
        video: 'Video personale',
        replay: 'Replay',
      } as Record<string, string>,
    },
    reminders: {
      help: 'I programmi della Diretta TV per cui hai chiesto un promemoria dalla loro pagina nel player web. Ogni promemoria arriva sulle tue destinazioni che hanno scelto «Inizio di un programma», con l’anticipo impostato in Notifiche.',
      empty: 'Nessun promemoria',
      emptyHelp:
        'Nella pagina di un programma in arrivo nel player web, «Ricordamelo» ne imposta uno.',
      everyAiring: (time: string) => `Ogni messa in onda verso le ${time}`,
      next: 'Prossima ',
      noAiring: 'Nessuna messa in onda nella guida',
      delete: 'Elimina',
      deleteLabel: (name: string) => `Elimina il promemoria di ${name}`,
      deleted: (name: string) => `Promemoria di ${name} eliminato.`,
      settingsTitle: 'Promemoria',
      before: 'Avvisami prima',
      beforeHelp: 'Quanto tempo prima dell’inizio di un programma arriva il suo promemoria.',
      minutes: (minutes: number) =>
        minutes === 1 ? '1 minuto' : minutes === 60 ? '1 ora' : `${minutes} minuti`,
      onApps: 'Mostra i promemoria anche nelle mie applicazioni',
      onAppsHelp:
        'Ogni promemoria compare anche nelle tue applicazioni Jellyfin che accettano messaggi, come il player web mentre è aperto, come fa «Invia un messaggio».',
      noTarget:
        'Nessuna delle tue destinazioni ha scelto «Inizio di un programma» e le tue applicazioni sono disattivate: i tuoi promemoria non ti raggiungerebbero da nessuna parte.',
      saved: 'Impostazioni dei promemoria salvate.',
    },
    importEvery: (minutes: number) =>
      minutes < 60
        ? `ogni ${minutes} minuti`
        : minutes === 60
          ? 'ogni ora'
          : `ogni ${minutes / 60} ore`,
    serverImport: {
      description:
        'Porta qui i film e gli episodi che hai visto, i punti di ripresa e i preferiti da un server Jellyfin, Emby o Plex che usavi prima, oppure i tuoi film dall’esportazione di Letterboxd. Vanno solo nel tuo account e si aggiungono soltanto a ciò che Polyfin ha già. Sull’altro server non viene scritto nulla.',
      serverKind: 'Server',
      address: 'Indirizzo del server',
      addressHelp:
        'L’indirizzo a cui il server si apre in un browser, ad esempio https://jellyfin.example.com: un indirizzo pubblico, o della rete locale quando importa un amministratore.',
      privateNetwork:
        'Questo server si trova su un indirizzo di rete locale. Solo gli amministratori possono importare da un server di questo tipo: chiedi a uno di loro di avviare l’importazione.',
      name: 'Il tuo nome utente su quel server',
      password: 'La tua password su quel server',
      passwordHelp:
        'Usata solo per questa importazione e mai conservata. Polyfin accede con il tuo account, come fanno le applicazioni del server, poi esce. Lascia vuoto se il tuo account non ha una password.',
      start: 'Importa la mia cronologia di visione',
      starting: 'Avvio…',
      started: 'L’importazione è iniziata. Puoi lasciare questa pagina: prosegue comunque.',
      lastTitle: 'La tua ultima importazione',
      from: (server: string) => `Da ${server}`,
    },
    plexImport: {
      help: 'Accedi a Plex dalla pagina di Plex, poi scegli il server. Polyfin vi legge, a tuo nome, i film e gli episodi che hai riprodotto, segnato come visti o sincronizzato, i tuoi punti di ripresa e le tue valutazioni, e la tua Watchlist di Plex. Polyfin non vede mai la tua password di Plex: ciò che Plex gli fornisce serve solo per questa importazione, poi viene disconnesso.',
      signIn: 'Accedi con Plex',
      signingIn: 'Richiesta a Plex…',
      approve: 'Accedi a Plex dalla sua pagina, che si apre in una nuova scheda, poi torna qui.',
      open: 'Apri la pagina di accesso di Plex',
      waiting: 'In attesa del tuo accesso a Plex…',
      signedInAs: (name: string) => `Accesso a Plex eseguito come ${name}.`,
      profile: 'Profilo Plex Home',
      profileHelp:
        'Il profilo i cui dati di visione vengono importati. Un profilo gestito non ha un accesso proprio: sceglilo qui.',
      managed: (name: string) => `${name} (gestito)`,
      pin: 'PIN del profilo',
      pinHelp: 'Il PIN che questo profilo chiede su Plex.',
      useProfile: 'Usa questo profilo',
      switching: 'Cambio in corso…',
      server: 'Server',
      serverHelp:
        'I server Plex a cui accede questo profilo. Polyfin raggiunge quello scelto agli indirizzi che Plex fornisce: quelli pubblici, e quelli della rete locale quando importa un amministratore.',
      privateNetwork:
        'Questo server non ha risposto a nessun indirizzo pubblico, e i suoi altri indirizzi sono su una rete locale. Solo gli amministratori possono importare da un server di questo tipo: chiedi a uno di loro di avviare l’importazione.',
      owned: (name: string) => `${name} (tuo)`,
      noServers: 'Questo profilo non accede a nessun server Plex.',
      watchlist: 'Watchlist nella mia playlist «Da guardare»',
      watchlistHelp:
        'I film e le serie TV della tua Watchlist di Plex vanno nella tua playlist «Da guardare» di Polyfin, una serie come i suoi episodi trasmessi. Viene aggiunto solo ciò che non hai ancora visto.',
      cancel: 'Annulla',
    },
    letterboxd: {
      option: 'Letterboxd (file di esportazione)',
      help: 'In Letterboxd, apri Settings › Import & Export e scegli Export your data: Letterboxd fornisce un file ZIP. Sceglilo qui così com’è. Polyfin lo legge in memoria e non lo conserva mai.',
      watchedHelp:
        'I film che hai visto vengono segnati come visti, alla data più recente indicata dal tuo diario, tante volte quante vi sono registrati. Ogni film viene cercato per titolo e anno negli add-on dei metadati del server, e viene tenuto quando questi conoscono esattamente un film con quel titolo e quell’anno.',
      noSearch:
        'Nessun add-on dei metadati di questo server cerca film: nessun film dell’esportazione può essere trovato. Chiedi a un amministratore di aggiungerne uno.',
      /** The same, to an administrator, who adds addons themselves. */
      noSearchAdministrator:
        'Nessun add-on dei metadati di questo server cerca film: nessun film dell’esportazione può essere trovato. Aggiungine uno in Contenuti › Origini.',
      file: 'File di esportazione',
      fileHelp: 'Il file ZIP fornito da Letterboxd, di massimo 20 MB.',
      choose: 'Scegli il file',
      chooseAnother: 'Scegli un altro file',
      tooLarge: 'Questo file supera i 20 MB: scegli il file ZIP fornito da Letterboxd.',
      watchlist: 'Watchlist nella mia playlist «Da guardare»',
      watchlistHelp:
        'I film della tua watchlist di Letterboxd vanno nella tua playlist «Da guardare» nelle applicazioni Jellyfin. Vengono aggiunti solo quelli che non hai ancora iniziato.',
      ratings: 'Voti',
      ratingsHelp:
        'Le tue stelle diventano il tuo voto su 10: 3,5 stelle corrispondono a 7. Un voto che hai già in Polyfin resta invariato.',
      likes: 'Film con «Mi piace» come preferiti',
      likesHelp: 'I film a cui hai messo «Mi piace» su Letterboxd diventano i tuoi preferiti.',
      forUser: {
        watchedHelp:
          'I film che ha visto vengono segnati come visti, alla data più recente indicata dal suo diario, tante volte quante vi sono registrati. Ogni film viene cercato per titolo e anno negli add-on dei metadati del server, e viene tenuto quando questi conoscono esattamente un film con quel titolo e quell’anno.',
        watchlist: 'Watchlist nella sua playlist «Da guardare»',
        watchlistHelp:
          'I film della sua watchlist di Letterboxd vanno nella sua playlist «Da guardare» nelle applicazioni Jellyfin. Vengono aggiunti solo quelli che non ha ancora iniziato.',
        ratingsHelp:
          'Le sue stelle diventano il suo voto su 10: 3,5 stelle corrispondono a 7. Un voto che ha già in Polyfin resta invariato.',
        likesHelp: 'I film a cui ha messo «Mi piace» su Letterboxd diventano i suoi preferiti.',
      },
      start: 'Importa da Letterboxd',
      starting: 'Invio…',
      started: 'L’importazione è iniziata. Puoi lasciare questa pagina: prosegue comunque.',
      currentTitle: 'Importazione in corso',
      lastTitle: 'Ultima importazione',
      ownLastTitle: 'La tua ultima importazione',
      from: 'Da un’esportazione di Letterboxd',
      startedLabel: 'Iniziata',
      endedLabel: 'Terminata',
      startedBy: (name: string) => `Avviata da ${name}`,
      states: { running: 'In corso', done: 'Completata', failed: 'Non riuscita' },
      problem:
        'Polyfin ha riscontrato un errore durante l’importazione: il log del server fornisce più dettagli. Ciò che è stato importato viene conservato.',
      searching: (searched: number, movies: number) =>
        `Ricerca dei film: ${searched} di ${movies}.`,
      searchingLabel: 'Film cercati',
      summary: (movies: number, added: string) => `${movies} film: ${added}.`,
      played: (count: number) =>
        count === 1 ? `${count} segnato come visto` : `${count} segnati come visti`,
      addedToWatchlist: (count: number) =>
        count === 1 ? `${count} aggiunto a «Da guardare»` : `${count} aggiunti a «Da guardare»`,
      rated: (count: number) => (count === 1 ? `${count} votato` : `${count} votati`),
      favorites: (count: number) =>
        count === 1 ? `${count} aggiunto ai preferiti` : `${count} aggiunti ai preferiti`,
      unmatchedHelp:
        'Questi film non sono stati importati. Ognuno viene cercato per titolo e anno, e viene tenuto solo quando gli add-on dei metadati del server conoscono esattamente un film con quel titolo e quell’anno.',
      reasons: {
        not_found: 'Non trovato',
        ambiguous: 'Più film con quel titolo e quell’anno',
        search_failed: 'Ricerca non riuscita',
      },
    },
    appImport: {
      description:
        'Porta qui ciò che hai guardato in un’applicazione basata su add-on: i film e gli episodi riprodotti con le relative date, i tuoi punti di ripresa e la libreria dell’applicazione, che finisce nella tua playlist «Da guardare» nelle applicazioni Jellyfin, abbinati tramite IMDb, TMDB o Kitsu. Si aggiungono soltanto a ciò che Polyfin ha già, e nulla viene scritto nell’applicazione.',
      app: 'Applicazione',
      apps: { nuvio: 'Nuvio', stremio: 'Stremio' },
      backend: 'Backend Nuvio',
      backendHelp:
        'Lascia vuoto per usare quello di Nuvio. Funziona anche un backend self-hosted, al suo indirizzo, pubblico, o sulla rete locale quando accede un amministratore.',
      backendPrivateNetwork:
        'Questo backend si trova su un indirizzo di rete locale. Solo gli amministratori possono accedere a un backend di questo tipo.',
      email: 'Email',
      password: 'Password',
      passwordHelp:
        'Usata solo per leggere l’account, e mai conservata. Polyfin accede come fanno le applicazioni Nuvio, legge l’account e poi esce, a meno che tu non resti connesso.',
      signIn: 'Accedi a Nuvio',
      signingIn: 'Accesso in corso…',
      chooseTitle: 'Scegli cosa importare',
      chooseHelp: {
        nuvio:
          'Nuvio conserva una cronologia per ogni profilo: scegli quello da importare. Polyfin conserva ciò che ha letto solo per pochi minuti.',
        stremio:
          'Stremio conserva una cronologia per ogni profilo, o un’unica cronologia per l’intero account senza profili: scegli quella da importare. Polyfin conserva ciò che ha letto solo per pochi minuti.',
      },
      stayConnected: 'Resta connesso',
      stayConnectedHelp: {
        nuvio: (every: string) =>
          `Polyfin conserva la sessione, mai la tua password, e importa di nuovo il profilo che scegli ${every}. La sessione viene cifrata se il server ha una POLYFIN_SECRET_KEY, e conservata così com’è altrimenti. Si limita a leggere l’account. Puoi disconnetterti in qualsiasi momento.`,
        stremio: (every: string) =>
          `Polyfin conserva la chiave di autenticazione, e per un profilo con PIN la sessione di quel profilo, mai il PIN, e importa di nuovo il profilo che scegli ${every}. Vengono cifrate se il server ha una POLYFIN_SECRET_KEY, e conservate così come sono altrimenti. Si limita a leggere l’account. Puoi disconnetterti in qualsiasi momento. I termini di Stremio vietano di estrarne i dati con mezzi automatizzati: leggere il tuo account ${every} rende questa zona grigia più marcata rispetto a un’importazione singola.`,
      },
      unencrypted:
        'Questo server non ha una chiave segreta: un accesso conservato per restare connesso verrebbe salvato senza cifratura.',
      unencryptedAdministrator:
        'Questo server non ha una POLYFIN_SECRET_KEY: un accesso conservato per restare connesso verrebbe salvato senza cifratura. Imposta la chiave, poi riavvia Polyfin, per cifrarlo.',
      unencryptedDocs: 'Chiavi e token salvati',
      staysConnected: (every: string) =>
        `Resti connesso: questo profilo viene importato di nuovo ${every}, allo stesso modo. Gli add-on vengono installati solo ora.`,
      wholeAccount: 'L’intero account',
      profile: 'Profilo',
      profileNumber: (id: string) => `Profilo ${id}`,
      profileCounts: (played: number, resumes: number, library: number) =>
        `${played} visti, ${resumes === 1 ? '1 punto di ripresa' : `${resumes} punti di ripresa`}, ${library} nella libreria.`,
      lockedProfile: (name: string) => `${name} (PIN)`,
      pin: 'PIN',
      pinHelp:
        'Questo profilo chiede il suo PIN. Polyfin lo invia solo a Stremio, per aprire il profilo, e non lo conserva mai.',
      unlock: 'Apri questo profilo',
      unlocking: 'Apertura…',
      addons: 'Add-on',
      addonsHelp:
        'Ogni add-on selezionato diventa uno degli add-on propri dell’account, in Le mie origini. Il suo indirizzo può contenere impostazioni e chiavi: Polyfin non lo mostra mai per intero.',
      addonsOff:
        'Gli add-on personali sono disattivati per questo account: gli add-on dell’applicazione non vengono proposti.',
      addonsParental:
        'Il controllo parentale si applica a questo account: i suoi add-on personali vengono conservati ma non usati, quindi gli add-on dell’applicazione non vengono proposti.',
      noAddons: 'Questo profilo non ha add-on.',
      back: 'Accedi di nuovo',
      start: 'Importa questo profilo',
      starting: 'Avvio…',
      started: 'L’importazione è iniziata. Puoi lasciare questa pagina: prosegue comunque.',
      currentTitle: 'Importazione in corso',
      lastTitle: 'Ultima importazione',
      ownLastTitle: 'La tua ultima importazione',
      from: (app: string, profile: string) =>
        profile === '' ? `Da ${app}` : `Da ${app}, profilo ${profile}`,
      startedLabel: 'Avviata',
      endedLabel: 'Terminata',
      startedBy: (name: string) => `Avviata da ${name}`,
      states: { running: 'In corso', done: 'Completata', failed: 'Non riuscita' },
      problem:
        'Polyfin ha riscontrato un errore durante l’importazione: il registro del server fornisce maggiori dettagli. Ciò che è stato importato viene conservato.',
      read: (count: number) => (count === 1 ? '1 titolo letto.' : `${count} titoli letti.`),
      counts: (read: number, played: number, resumed: number, watchlist: number) =>
        `${read === 1 ? '1 titolo letto' : `${read} titoli letti`}: ${played === 1 ? '1 segnato come visto' : `${played} segnati come visti`}, ${resumed === 1 ? '1 punto di ripresa' : `${resumed} punti di ripresa`}, ${watchlist === 1 ? '1 aggiunto' : `${watchlist} aggiunti`} a «Da guardare».`,
      unmatchedHelp:
        'Questi titoli non sono stati importati: l’applicazione li identifica con un identificatore che Polyfin non riconosce, oppure nessun titolo di Polyfin lo possiede. Per una serie TV, l’applicazione può anche indicare gli episodi visti in base alla loro posizione in un elenco di episodi che gli add-on di Polyfin ordinano diversamente.',
      reasons: {
        other_identifier: 'Non è un identificatore IMDb, TMDB, Kitsu o MyAnimeList',
        not_found: 'Non presente in Polyfin',
        episode_list:
          'I suoi episodi non corrispondono all’elenco di Polyfin: nessuno è stato segnato come visto',
      },
      addonInstalled: 'aggiunto',
      addonWaiting: 'in attesa',
      addonProblems: {
        not_allowed: 'non aggiunto: gli add-on personali erano disattivati',
        exists: 'già installato',
        invalid_address: 'non aggiunto: non è l’indirizzo di un add-on',
        private_network:
          'non aggiunto: si trova su una rete locale, raggiungibile solo dall’importazione di un amministratore',
        unreachable: 'non aggiunto: l’add-on non ha risposto',
        invalid_manifest: 'non aggiunto: non è un add-on',
        internal: 'non aggiunto: Polyfin ha riscontrato un errore',
      },
      stremio: {
        way: 'Accedi con',
        ways: {
          link: 'Un codice di collegamento',
          password: 'Email e password',
          key: 'Una chiave di autenticazione',
        },
        linkHelp:
          'Polyfin chiede un codice a Stremio, come fanno le app TV di Stremio. Lo approvi in un browser in cui hai eseguito l’accesso a Stremio: funziona qualunque sia il modo in cui accedi al tuo account, Facebook e Apple inclusi, e Polyfin non vede mai la tua password.',
        getCode: 'Ottieni un codice di collegamento',
        gettingCode: 'Richiesta a Stremio…',
        codeLabel: 'Codice di collegamento',
        approve:
          'Apri il link in un browser in cui hai eseguito l’accesso a Stremio, verifica che mostri questo codice e approvalo.',
        openLink: 'Apri il link',
        waiting:
          'In attesa della tua approvazione. Il codice dura 5 minuti; una volta approvato, Polyfin legge l’account, poi esce, a meno che tu non resti connesso.',
        cancel: 'Annulla',
        email: 'Email',
        password: 'Password',
        passwordHelp:
          'Usata solo per leggere l’account e mai conservata. Polyfin accede come fanno le app di Stremio, legge l’account, poi esce, a meno che tu non resti connesso. Un account creato con Facebook o Apple non ha una password: usa un codice di collegamento.',
        signIn: 'Accedi a Stremio',
        signingIn: 'Accesso in corso…',
        key: 'Chiave di autenticazione',
        keyHelp:
          'La chiave che l’app web di Stremio conserva dopo l’accesso: nella console del browser su quell’app, JSON.parse(localStorage.getItem("profile")).auth.key la restituisce. Usata per leggere l’account e conservata solo se resti connesso. Polyfin non la disconnette mai, perché ciò disconnetterebbe il tuo browser.',
        readKey: 'Leggi l’account',
        reading: 'Lettura…',
      },
      connections: {
        title: 'App connesse',
        help: (every: string) =>
          `Importate ${every}, come alla prima importazione: lo stesso profilo, senza i loro add-on. Polyfin si limita a leggerle.`,
        connectedAs: 'Connesso come ',
        connected: 'Connesso',
        connectedOn: (date: string) => ` dal ${date}`,
        connectedBy: (name: string) => ` da ${name}`,
        status: {
          connected: 'Connesso',
          importing: 'Importazione',
          paused: 'In pausa',
          stopped: 'Accedi di nuovo',
        },
        never: 'Non ancora importato.',
        lastImport: 'Ultima importazione ',
        colon: ': ',
        nextImport: 'Prossima importazione ',
        paused:
          'Il server non consente più agli utenti di importare la cronologia di visione: questa connessione è in pausa finché non lo consentirà di nuovo.',
        stopped: (app: string) =>
          `${app} ha rifiutato l’accesso conservato da Polyfin: non viene importato nulla finché non accedi di nuovo qui sotto, con «Resta connesso» selezionato. La disconnessione lo elimina.`,
        problems: {
          unreachable: (app: string) =>
            `${app} non ha risposto durante l’ultima importazione. La prossima riproverà.`,
          rate_limited: (app: string) =>
            `${app} ha chiesto a Polyfin di attendere durante l’ultima importazione. La prossima riproverà.`,
          unexpected: (app: string) =>
            `${app} ha risposto all’ultima importazione in un modo che questa versione di Polyfin non sa leggere. La prossima riproverà.`,
          profile_missing: (app: string) =>
            `Il profilo importato non è più presente nell’account ${app}. Accedi di nuovo per sceglierne un altro.`,
          profile_locked: (app: string) =>
            `Il profilo importato ora chiede un PIN, o uno diverso, in ${app}. Accedi di nuovo per sceglierlo con il suo PIN.`,
          sign_in_refused: (app: string) => `${app} ha rifiutato l’accesso conservato da Polyfin.`,
          internal: () =>
            'Polyfin ha riscontrato un errore durante l’ultima importazione: il log del server fornisce maggiori dettagli. La prossima riproverà.',
        },
        importNow: 'Importa ora',
        importing: 'Importazione…',
        disconnect: 'Disconnetti',
        disconnectTitle: (app: string) => `Disconnettere ${app}?`,
        disconnectBody: (app: string) =>
          `Polyfin smette di importare questo account ${app} ed elimina ciò che conservava per leggerlo, dopo aver chiuso la sessione che aveva aperto. Una chiave di autenticazione che hai incollato viene solo eliminata. Ciò che è stato importato resta.`,
        disconnected: (app: string) => `${app} disconnesso.`,
      },
    },
    sharedLinksHelp:
      'Condividi un film o un episodio con qualcuno che non ha un account: lo guarda nel suo browser tramite un link che scade, e conta subito tra le tue riproduzioni.',
    statisticsHelp:
      'Cosa hai guardato su questo server: ore, titoli, applicazioni e dispositivi, e le tue riproduzioni recenti.',
    notificationsHelp:
      'Dove Polyfin ti avvisa dei nuovi episodi delle serie TV che segui, delle tue registrazioni e riproduzioni, delle tue connessioni che si interrompono, dei blocchi del tuo account e dei suoi accessi da nuovi dispositivi, ti ricorda i programmi che hai scelto e ti invia il tuo riepilogo settimanale, il mese in sintesi e l’anno in sintesi.',
    devicesHelp:
      'Le applicazioni che hanno effettuato l’accesso con il tuo account. Un dispositivo che disconnetti ti chiederà la password alla prossima apertura.',
    passwordHelp: 'Cambiare la password disconnette tutti i tuoi dispositivi Jellyfin.',
    currentPassword: 'Password attuale',
    newPassword: 'Nuova password',
    confirmPassword: 'Conferma la nuova password',
    changePassword: 'Cambia password',
    changingPassword: 'Modifica in corso…',
    passwordChanged: 'La tua password è stata modificata.',
    provider: {
      help: (name: string) =>
        `Quando il tuo account è collegato al tuo account presso ${name}, «Accedi con ${name}» lo apre, in questa applicazione di amministrazione e nel lettore web.`,
      linked: 'Collegato',
      notLinked: 'Non collegato',
      link: (name: string) => `Collega con ${name}`,
      otherAddress:
        'Un collegamento parte dall’indirizzo pubblico del server. Apri questa pagina lì:',
      taken:
        'Il collegamento non è stato creato: il tuo account presso il provider è collegato a un altro account qui, oppure questo account è collegato a qualcun altro.',
    },
    twoStep: {
      help: 'Dopo la password, questa applicazione di amministrazione chiede un codice da un’applicazione di autenticazione sul tuo telefono. Le applicazioni Jellyfin non possono chiederlo: una volta attivato, accedono con Quick Connect, che approvi qui, e la sola password non basta più per accedervi. Le applicazioni e i browser che hanno già effettuato l’accesso restano connessi.',
      off: 'Disattivato',
      on: 'Attivo',
      offText: 'Accedi con la sola password.',
      onText: 'Accedi con la password, poi con un codice dalla tua applicazione di autenticazione.',
      required:
        'Gli amministratori devono usare l’accesso in due passaggi su questo server. Attivalo ora, altrimenti ti verrà richiesto al prossimo accesso.',
      requiredOn:
        'Gli amministratori devono usare l’accesso in due passaggi su questo server: resta attivo.',
      unreadable:
        'POLYFIN_SECRET_KEY non riesce più a leggere la chiave della tua applicazione di autenticazione, come dopo un ripristino con un’altra chiave: puoi accedere solo con i codici di recupero. Disattiva l’accesso in due passaggi con la tua password, poi riattivalo.',
      turnOn: 'Attiva',
      starting: 'Preparazione…',
      scan: 'Scansiona questo codice QR con la tua applicazione di autenticazione, oppure inserisci la chiave a mano. Polyfin ha generato il codice da sé: la chiave non va da nessun’altra parte.',
      qrLabel: 'Codice QR della chiave, per la tua applicazione di autenticazione',
      key: 'Chiave',
      openInApp: 'Apri in un’applicazione di autenticazione su questo dispositivo',
      code: 'Codice dall’applicazione',
      codeHelp:
        'Il codice a 6 cifre che l’applicazione mostra per Polyfin. Cambia ogni 30 secondi.',
      confirm: 'Attiva',
      confirming: 'Verifica…',
      turnedOn: 'Accesso in due passaggi attivato.',
      recoveryTitle: 'I tuoi codici di recupero',
      recoveryHelp:
        'Ogni codice ti permette di accedere una volta, al posto di un codice dall’applicazione, nel caso perdessi il telefono. Conservali in un luogo sicuro, come un gestore di password: vengono mostrati solo ora.',
      copy: 'Copia i codici',
      copied: 'Codici copiati.',
      copyFailed: 'Impossibile copiare i codici: selezionali e copiali a mano.',
      saved: 'Li ho salvati',
      codesLeft: (n: number) =>
        n === 1 ? '1 codice di recupero rimasto' : `${n} codici di recupero rimasti`,
      newCodes: 'Nuovi codici di recupero',
      newCodesTitle: 'Generare nuovi codici di recupero?',
      newCodesText: 'I nuovi codici annullano quelli precedenti.',
      making: 'Generazione…',
      turnOff: 'Disattiva',
      turnOffTitle: 'Disattivare l’accesso in due passaggi?',
      turnOffText: 'Accederai quindi con la sola password, qui e nelle applicazioni Jellyfin.',
      turningOff: 'Disattivazione…',
      turnedOff: 'Accesso in due passaggi disattivato.',
      confirmWith: 'Conferma con',
      withCode: 'Un codice',
      withPassword: 'La mia password',
      codeOrRecovery: 'Codice dall’applicazione o codice di recupero',
      password: 'Password',
    },
    tracking: {
      title: 'Monitoraggio',
      description:
        'Collega i servizi che tengono traccia di ciò che guardi e ascolti. Polyfin comunica a ogni servizio collegato i film e gli episodi che guardi, o i brani che riproduci, nelle tue applicazioni Jellyfin.',
      loading: 'Caricamento dei servizi di monitoraggio…',
      status: {
        connected: 'Collegato',
        notConnected: 'Non collegato',
        waiting: 'In attesa del codice',
        waitingSignIn: 'In attesa di te',
        reconnect: 'Da ricollegare',
        unreachable: 'Nuovo tentativo in corso',
        appRefused: 'Applicazione rifiutata',
      },
      /** To an administrator: the services the server has no app for, which members do not see. */
      notSetUp: (names: string, count: number) =>
        count === 1
          ? `${names} non è ancora configurato su questo server: aggiungi la sua applicazione nelle impostazioni per collegarlo qui.`
          : `${names} non sono ancora configurati su questo server: aggiungi le loro applicazioni nelle impostazioni per collegarli qui.`,
      openSettings: 'Apri Impostazioni › Monitoraggio',
      setUpApp: (name: string) => `Configura l’applicazione ${name}`,
      codeIntro: (name: string) =>
        `Collega il tuo account ${name}: Polyfin ti fornisce un codice da inserire sul sito di ${name}.`,
      keyIntro: (name: string) => `Collega il tuo account ${name} con la tua chiave API ${name}.`,
      signInIntro: (name: string) =>
        `Collega il tuo account ${name}: accedi sul sito di ${name} e consenti a Polyfin di inviare i brani che riproduci.`,
      tokenIntro: (name: string) =>
        `Collega il tuo account ${name} con il tuo token utente ${name}, per inviare i brani che riproduci.`,
      keyLabel: (name: string) => `Chiave API ${name}`,
      tokenLabel: (name: string) => `Token utente ${name}`,
      savedKeyHelp:
        'Solo tu puoi visualizzarla. Per usare un’altra chiave, scollega e poi collega di nuovo.',
      keyHelp: {
        mdblist: 'La trovi su mdblist.com, in Preferences, sotto API key.',
        publicmetadb: 'La trovi nel tuo account PublicMetaDB.',
        listenbrainz: 'Lo trovi su listenbrainz.org, nelle tue impostazioni, sotto User token.',
      },
      connect: 'Collega',
      connecting: 'Collegamento…',
      checking: 'Verifica della chiave…',
      reconnect: 'Collega di nuovo',
      newCode: 'Ottieni un nuovo codice',
      signInAgain: 'Ricomincia',
      enterCode: (site: string) => `Vai su ${site}, accedi e inserisci questo codice:`,
      codeLabel: 'Codice da inserire',
      openSite: (site: string) => `Apri ${site}`,
      waiting: 'Questa pagina si aggiorna da sola dopo che hai inserito il codice.',
      expires: (when: string) => `Il codice scade ${when}.`,
      codeEnded:
        'Il codice è scaduto o è stato rifiutato prima di essere inserito. Ottieni un nuovo codice per riprovare.',
      signInStep: (site: string) =>
        `Vai su ${site}, accedi se richiesto e consenti a Polyfin di usare il tuo account.`,
      signInWaiting: 'Questa pagina si aggiorna da sola dopo che hai dato l’autorizzazione.',
      signInExpires: (when: string) => `Questa richiesta scade ${when}.`,
      signInEnded:
        'Polyfin non è stato autorizzato in tempo, oppure è stato rifiutato. Ricomincia per riprovare.',
      pinIntro: (name: string) =>
        `Collega le tue liste ${name}: autorizza Polyfin sul sito di ${name}, poi incolla qui il codice che ti mostra.`,
      redirectIntro: (name: string) =>
        `Collega la tua lista ${name}: autorizza Polyfin sul sito di ${name}, che ti riporterà qui.`,
      pinStep: (site: string) =>
        `Vai su ${site}, accedi se richiesto, autorizza Polyfin, poi copia qui il codice che ti mostra.`,
      redirectStep: (site: string) =>
        `Vai su ${site}, accedi se richiesto e autorizza Polyfin: al termine verrai riportato qui.`,
      codeField: (name: string) => `Codice ${name}`,
      codeFieldHelp: (name: string) =>
        `Il codice che ${name} mostra dopo che hai autorizzato Polyfin.`,
      addressField: 'Indirizzo o codice',
      addressFieldHelp: (name: string) =>
        `Se il browser non è riuscito ad aprire la pagina a cui ${name} l’ha inviato, copia qui l’indirizzo di quella pagina dalla barra degli indirizzi.`,
      pasteEnded:
        'Questa richiesta è scaduta prima che Polyfin venisse autorizzato. Ricomincia per riprovare.',
      invalidCode: (name: string) =>
        `${name} non ha accettato questo codice, oppure appartiene a una richiesta precedente. Ricomincia per ottenerne uno nuovo.`,
      tokenExpires: (date: string) => `, fino al ${date}`,
      returning: (name: string) => `Collegamento del tuo account ${name}…`,
      connectedAs: 'Collegato come ',
      connectedWithKey: 'Collegato con la tua chiave API',
      connected: 'Collegato',
      connectedOn: (date: string) => ` il ${date}`,
      lastSent: ', ultimo invio ',
      nothingSent: ', ancora nulla inviato',
      connectedToast: (name: string) => `${name} collegato.`,
      disconnectedToast: (name: string) => `${name} scollegato.`,
      problemReconnect: (name: string) =>
        `${name} non accetta più questo collegamento, quindi non gli viene inviato nulla. Collega di nuovo per riprendere a inviare ciò che guardi.`,
      problemUnreachable: (name: string) =>
        `Ultimamente non è stato possibile raggiungere ${name}. Polyfin continua a riprovare e invierà ciò che hai guardato appena risponde.`,
      disconnect: 'Scollega',
      disconnectTitle: (name: string) => `Scollegare ${name}?`,
      disconnectBody: (name: string) =>
        `Polyfin smetterà di comunicargli ciò che guardi. Ciò che ha già ricevuto resta su ${name}.`,
      invalidKey: (name: string) =>
        `${name} non ha accettato questa chiave. Copiala di nuovo dal tuo account ${name}.`,
      invalidToken: (name: string) =>
        `${name} non ha accettato questo token. Copialo di nuovo dalle tue impostazioni di ${name}.`,
      serviceUnreachable: (name: string) =>
        `Impossibile raggiungere ${name}. Riprova tra qualche minuto.`,
      notAvailable: (name: string) =>
        `${name} non è configurato su questo server: un amministratore deve prima aggiungere l’applicazione ${name}.`,
      appRefused: (name: string) =>
        `${name} ha rifiutato l’applicazione di questo server. Un amministratore deve verificarne le credenziali in Impostazioni › Monitoraggio.`,
      traktCodeEnded:
        'Il codice è scaduto, oppure Trakt l’ha rifiutato. Se Trakt ha rifiutato il tuo accesso, verifica due cose: che un amministratore abbia aggiunto il tuo nome utente Trakt all’applicazione Trakt di questo server, nei suoi Members; e, con un account Trakt gratuito, che non sia collegata un’altra app, perché Trakt ne consente una sola (scollegala su Trakt, in Settings › Connected apps, oppure usa Trakt VIP). Poi ottieni un nuovo codice.',
      traktAppRefused:
        'Trakt ha rifiutato questo accesso. Verifica che un amministratore abbia aggiunto il tuo nome utente Trakt all’applicazione Trakt di questo server, nei suoi Members, e che al tuo account Trakt gratuito non sia collegata un’altra app, perché Trakt ne consente una sola. Altrimenti, un amministratore deve verificare le credenziali dell’applicazione in Impostazioni › Monitoraggio.',
      history: {
        toggle: (name: string) => `Importa la mia cronologia di ${name}`,
        toggleHelp: (name: string, every: string) =>
          `Segna come visto in Polyfin ciò che hai guardato su ${name} e riprende da dove ti eri fermato, così Continua a guardare e Prossimo corrispondono. Importazione ${every}; nulla viene inviato a ${name}.`,
        listsToggle: (name: string) => `Importa le mie liste di ${name}`,
        listsToggleHelp: (name: string, every: string) =>
          `Segna come visti in Polyfin gli episodi che le tue liste di ${name} contano come visti: fino all’avanzamento di ogni voce per Watching, On hold e Dropped, tutti per Completed. Importazione ${every}; aggiunge soltanto.`,
        listCounts: (played: number, unmapped: number) =>
          `${played === 1 ? '1 titolo segnato come visto' : `${played} titoli segnati come visti`}, ${unmapped === 1 ? '1 titolo non trovato' : `${unmapped} titoli non trovati`} in Polyfin.`,
        importNow: 'Importa ora',
        importing: 'Importazione…',
        importingStatus: 'Importazione della tua cronologia…',
        never: 'Non ancora importato.',
        lastImport: 'Ultima importazione',
        colon: ': ',
        nextImport: 'Prossima importazione',
        counts: (played: number, resumed: number, unmapped: number) =>
          `${played === 1 ? '1 titolo segnato come visto' : `${played} titoli segnati come visti`}, ${resumed === 1 ? '1 punto di ripresa' : `${resumed} punti di ripresa`}, ${unmapped === 1 ? '1 titolo non trovato' : `${unmapped} titoli non trovati`} in Polyfin.`,
        problem: {
          reconnect: (name: string) =>
            `${name} ha rifiutato la connessione durante l’ultima importazione. Connettiti di nuovo per importare la tua cronologia.`,
          unreachable: (name: string) =>
            `Non è stato possibile leggere ${name} per intero durante l’ultima importazione. Ciò che è stato letto è stato importato; la prossima importazione riproverà.`,
          rate_limited: (name: string) =>
            `${name} ha chiesto a Polyfin di attendere durante l’ultima importazione. Ciò che è stato letto è stato importato; la prossima importazione riproverà.`,
        },
        watchlist: {
          lists: {
            trakt: 'watchlist',
            mdblist: 'watchlist',
            simkl: 'lista Plan to Watch',
            anilist: 'lista Plan to Watch',
            myanimelist: 'lista Plan to Watch',
            publicmetadb: 'watchlist',
          },
          toggle: (name: string, list: string) => `Importa la mia ${list} di ${name}`,
          toggleHelp: (name: string, list: string) =>
            `Inserisce i film e le serie TV della tua ${list} di ${name} nella playlist «Da guardare» delle tue applicazioni Jellyfin, a ogni importazione, una serie come i suoi episodi trasmessi. Viene aggiunto solo ciò che non hai ancora visto. Ciò che hai iniziato resta. Un titolo che ${name} non elenca più ne esce, a meno che tu non l’abbia iniziato o aggiunto. Nulla viene inviato a ${name}.`,
          syncToggle: (name: string, list: string) => `Sincronizza la mia ${list} di ${name}`,
          syncHelp: (name: string, list: string) =>
            `Inserisce i film e le serie TV della tua ${list} di ${name} nella playlist «Da guardare» delle tue applicazioni Jellyfin, a ogni importazione, una serie come i suoi episodi trasmessi. Da quando attivi questa opzione, i film e le serie che aggiungi a «Da guardare» o ne togli tu le vengono inviati. Una serie ne esce solo quando non resta nessuno dei suoi episodi. Spostare voci, guardare un titolo o eliminare la playlist non cambia nulla lì.`,
          simklNote:
            'Un titolo che Simkl elenca come in corso, completato, in pausa o abbandonato resta com’è.',
          full: (name: string) =>
            `${name} ha rifiutato l’ultimo titolo inviato: la tua watchlist di ${name} è piena. Fai spazio lì; questo avviso sparisce quando una modifica va a buon fine.`,
          counts: (added: number, unmapped: number) =>
            `${added === 1 ? '1 aggiunto' : `${added} aggiunti`} a «Da guardare», ${unmapped === 1 ? '1 titolo non trovato' : `${unmapped} titoli non trovati`} in Polyfin.`,
          added: (added: number) =>
            `${added === 1 ? '1 aggiunto' : `${added} aggiunti`} a «Da guardare».`,
        },
        ratings: {
          toggle: 'Sincronizza i miei voti',
          toggleHelp: (name: string) =>
            `Invia a ${name} i voti che dai a film e serie TV come tuoi punteggi e, a ogni importazione, assegna ai tuoi titoli senza voto i tuoi punteggi di ${name}. Una serie TV che ${name} suddivide in più voci viene saltata.`,
          counts: (rated: number, skipped: number) =>
            `${rated === 1 ? '1 titolo votato' : `${rated} titoli votati`}, ${skipped === 1 ? '1 voto saltato' : `${skipped} voti saltati`}.`,
        },
      },
    },
  },
  shareLinks: {
    share: 'Condividi un titolo',
    off: 'Al momento non puoi creare link di condivisione: un amministratore li ha disattivati per questo server o per il tuo account. Nel frattempo, i link ancora attivi non vengono riprodotti.',
    empty: 'Nessun link condiviso',
    emptyHelp:
      '«Condividi un titolo» rende disponibile un film o un episodio tramite un link. Nel lettore web, anche la pagina di un film o di un episodio offre «Condividi».',
    userEmpty: 'Questo utente non ha alcun link condiviso.',
    expiresLabel: 'Scade',
    expiredLabel: 'Scaduto',
    revokedLabel: 'Revocato',
    plays: (count: number) => (count === 1 ? '1 riproduzione' : `${count} riproduzioni`),
    viewers: (count: number) =>
      count === 1 ? '1 spettatore alla volta' : `${count} spettatori alla volta`,
    states: { active: 'Attivo', expired: 'Scaduto', revoked: 'Revocato' },
    revoke: 'Revoca',
    revokeLabel: (title: string) => `Revoca il link a ${title}`,
    revokeTitle: 'Revocare questo link condiviso?',
    revokeConfirm:
      'Il link smette subito di funzionare e chi sta guardando tramite il link viene interrotto entro pochi secondi.',
    revoking: 'Revoca in corso…',
    revoked: 'Link condiviso revocato.',
    search: 'Cerca nelle tue librerie',
    searchHelp: 'Un film, oppure una serie TV per sceglierne uno degli episodi.',
    searchButton: 'Cerca',
    searching: 'Ricerca in corso…',
    noTitles: 'Nessun film o serie TV trovato.',
    titlesFound: (term: string) => `Titoli trovati per ${term}`,
    pickTitle: (name: string, details: string) => `Condividi ${name}, ${details}`,
    episodesOf: (series: string) => `Episodi di ${series}`,
    noEpisodes: 'Questa serie TV non ha episodi che puoi condividere.',
    back: 'Torna ai risultati',
    chosen: 'Titolo',
    change: 'Cambia',
    expires: 'Scade dopo',
    expiresHelp: 'Dopo questo periodo nessuno potrà aprire il link. Puoi revocarlo prima.',
    after: (hours: number) =>
      hours === 1 ? '1 ora' : hours === 24 ? '1 giorno' : `${hours / 24} giorni`,
    viewersLabel: 'Spettatori alla volta',
    viewersHelp:
      'Quante persone possono guardare tramite il link contemporaneamente. Ognuna conta come una delle tue riproduzioni simultanee.',
    submit: 'Crea link',
    creating: 'Creazione in corso…',
    createdTitle: 'Link creato',
    createdNotice: (title: string) =>
      `Chiunque abbia questo link può guardare ${title} in un browser, senza account, fino alla scadenza. Copialo ora: viene mostrato solo questa volta.`,
    copy: 'Copia il link',
    copied: 'Link copiato.',
    copyFailed: 'Impossibile copiare il link. Selezionalo e copialo manualmente.',
    done: 'Fatto',
  },
  resetPreferences: {
    button: 'Ripristina le mie preferenze',
    title: 'Ripristinare le tue preferenze?',
    help: 'Ciò che hai scelto tu torna ai valori predefiniti del server:',
    metadataLanguage: 'Lingua dei metadati: Quella del server',
    webTheme:
      'Tema del lettore web: Quello del server, se il tuo amministratore non ha scelto il tuo',
    audioRegion: 'Regione audio: Nessuna',
    homeRows: 'Righe della Home: tutte le righe tornano visibili',
    nextUpWithResume: 'Rimuovi da «Continua a guardare»: lascia «Prossimo» com’è',
    onNowFavoritesOnly:
      'Solo canali preferiti: disattivato, «In onda ora» mostra tutti i canali, prima i tuoi preferiti',
    trackChoices: 'Scelta delle tracce: dimenticata per ogni serie e film',
    appPreferences:
      'Le preferenze che le app Jellyfin hanno salvato nel tuo account: lingue e modalità di audio e sottotitoli, preferenze della schermata Home e di visualizzazione',
    browserSettings:
      'Le impostazioni del lettore web conservate in ogni browser, come il tema di visualizzazione, il CSS personalizzato, il salvaschermo e gli sfondi: dimenticate al successivo caricamento del lettore web in quel browser',
    kept: 'Ciò che hai guardato, i tuoi preferiti, i punti di ripresa, le connessioni e le importazioni restano.',
    confirm: 'Ripristina',
    resetting: 'Ripristino…',
    done: 'Le tue preferenze sono state ripristinate.',
  },
  importTitles: {
    notFound: (count: number) =>
      count === 1 ? '1 titolo non trovato' : `${count} titoli non trovati`,
    linkedCount: (count: number) =>
      count === 1 ? '1 titolo collegato' : `${count} titoli collegati`,
    title: (source: string) => `Titoli non trovati: ${source}`,
    help: 'Collegane uno al suo titolo su IMDb o TMDB: ciò che importerebbe viene aggiunto subito, e di nuovo a ogni importazione successiva.',
    none: 'In questo elenco non resta alcun titolo.',
    trackerReasons: {
      not_found: 'Non presente in Polyfin',
      not_mapped: 'Non identificato da Polyfin',
    },
    morePlaces: (count: number) => `e altri ${count}`,
    fieldLabel: (title: string) => `Collega ${title} a`,
    fieldHint: 'Un ID IMDb o TMDB, o l’indirizzo del titolo su IMDb o TMDB',
    placeholder: 'tt1234567, tmdb:123…',
    link: 'Collega',
    linkedTo: (title: string, by: string | null) =>
      by === null ? `Collegato a ${title}.` : `Collegato a ${title} da ${by}.`,
    marksStay:
      'Rimuovere il collegamento lo ferma alle importazioni successive. I segni già messi restano.',
    unlink: 'Rimuovi il collegamento',
    linked: (title: string, target: string) => `${title} è collegato a ${target}.`,
    unlinked: (title: string) =>
      `Il collegamento di ${title} è stato rimosso. I segni già messi restano.`,
    errors: {
      invalid_target:
        'Inserisci un ID IMDb (tt…), un ID TMDB o l’indirizzo di un titolo su IMDb o TMDB.',
      kind_mismatch:
        'Questo titolo è di un altro tipo: collega un film a un film, e una serie o un episodio a una serie.',
      target_not_found: 'Nessun titolo ha questo ID TMDB.',
    },
    sectionTitle: 'Titoli non trovati',
    sectionHelp:
      'I titoli che le importazioni di questo utente non hanno trovato, per importazione. Collegane uno al suo titolo su IMDb o TMDB: vale subito, e di nuovo alle importazioni successive.',
    sectionNone: 'Le sue importazioni hanno trovato tutti i titoli.',
  },
}

export default account
