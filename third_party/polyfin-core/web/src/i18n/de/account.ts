import type en from '../en/account'

const account: typeof en = {
  account: {
    title: 'Mein Konto',
    signedInAs: 'Angemeldet als ',
    roles: { administrator: 'Administrator', member: 'Mitglied' },
    sectionsLabel: 'Kontobereiche',
    /** The link to Content › Sources, for an administrator told to change something there. */
    openSources: 'Quellen öffnen',
    /** The words above each group of sections, in the list of sections. */
    groups: {
      account: 'Konto',
      watching: 'Was ich schaue',
      languageSound: 'Sprachen und Ton',
      services: 'Dienste',
      import: 'Importieren',
    },
    sections: {
      statistics: 'Statistiken',
      tracking: 'Tracking',
      resume: 'Weiterschauen',
      nextUp: 'Als Nächstes',
      hidden: 'Ausgeblendete Titel',
      homeRows: 'Startseitenzeilen',
      trackChoices: 'Spurauswahl',
      taste: 'Geschmacksprofil',
      metadataLanguage: 'Metadatensprache',
      webTheme: 'Theme des Web-Players',
      appearance: 'Darstellung',
      languages: 'Sprachen',
      moonfin: 'Moonfin',
      browserScript: 'Browser-Skript',
      sound: 'Ton',
      sharedLinks: 'Freigabelinks',
      reminders: 'Erinnerungen',
      liveTv: 'Live-TV',
      import: 'Von einem anderen Server importieren',
      appImport: 'Aus einer App importieren',
      notifications: 'Benachrichtigungen',
      devices: 'Geräte',
      password: 'Passwort',
      twoStep: 'Zweistufige Anmeldung',
      provider: 'Identitätsanbieter',
    },
    metadataLanguage: {
      help: 'Die Sprache der Namen, Beschreibungen und Bilder von Titeln in deinen Apps, sofern eines der Add-ons des Servers sie in dieser Sprache beschreibt. Titel, die kein Add-on darin beschreibt, behalten die Beschreibung des Servers. Genres, Altersfreigaben und Personen bleiben für alle gleich. Namen, die Polyfin selbst erzeugt, etwa für Staffeln, folgen ihr, wenn Polyfin sie spricht: Englisch, Französisch, Deutsch, Spanisch, Italienisch oder Portugiesisch.',
      label: 'Metadatensprache',
      server: 'Die des Servers',
      noLanguage:
        'Noch kein Add-on des Servers hat eine Sprache, daher werden Titel in der Sprache des Servers beschrieben. Ein Administrator weist Add-ons unter Inhalte › Quellen eine Sprache zu.',
      /** The same, to an administrator, who gives addons a language themselves. */
      noLanguageAdministrator:
        'Noch kein Add-on des Servers hat eine Sprache, daher werden Titel in der Sprache des Servers beschrieben. Weise einem auf seiner Seite unter Inhalte › Quellen eine Sprache zu.',
      saved: 'Metadatensprache gespeichert.',
    },
    webTheme: {
      help: 'Das Aussehen des Web-Players in jedem Browser, in dem du dich anmeldest. Das Aussehen von jellyfin-web ist leichter, für Fernseher und ältere Telefone; Browser, die für LumaaGlaass zu alt sind, erhalten es von selbst. Ein Browser zeigt eine Änderung, sobald der Web-Player dort wieder geöffnet wird oder du dich dort anmeldest.',
      label: 'Theme des Web-Players',
      server: (theme: string) => `Das des Servers (${theme})`,
      choices: {
        lumaaglaass: 'LumaaGlaass',
        none: 'Aussehen von jellyfin-web',
        custom: 'Benutzerdefiniert',
      },
      saved: 'Theme des Web-Players gespeichert.',
    },
    moonfin: {
      sectionHelp:
        'Die Apps von Moonfin finden Polyfins Begleiter: deine Einstellungen, über deine Geräte synchronisiert, MDBList-Bewertungen und TMDB-Extras. Andere Apps merken keinen Unterschied.',
      label: 'Moonfins Begleiter',
      help: 'Ausgeschaltet arbeiten die Apps von Moonfin wie mit jedem Server: Deine Einstellungen bleiben auf jedem Gerät.',
      server: (state: string) => `Vorgabe des Servers (${state})`,
      saved: 'Moonfins Begleiter gespeichert.',
      sync: 'Synchronisierte Einstellungen',
      notSynced: 'Noch nicht synchronisiert',
      settings: (count: number) => (count === 1 ? '1 Einstellung' : `${count} Einstellungen`),
      settingsIn: (count: string, profiles: string) => `${count} in ${profiles}`,
      lastSaved: (when: string) => `Zuletzt gespeichert ${when}`,
      lastSavedBy: (when: string, app: string) => `Zuletzt gespeichert ${when} von ${app}`,
      profiles: { global: 'Global', tv: 'TV', desktop: 'Desktop', mobile: 'Mobil' },
      reset: 'Meine synchronisierten Einstellungen zurücksetzen',
      resetTitle: 'Deine synchronisierten Einstellungen zurücksetzen?',
      resetConfirm:
        'Polyfin vergisst die Einstellungen, die die Apps von Moonfin für dich synchronisiert haben. Deine Geräte beginnen dann wieder bei den Standardwerten des Servers.',
      resetUser: 'Zurücksetzen',
      resetDone: 'Synchronisierte Einstellungen zurückgesetzt.',
      pin: {
        title: 'Anmelde-PIN',
        none: 'Keine. Eine in einer App von Moonfin festgelegte PIN kommt hierher, sobald sie das nächste Mal eingegeben wird.',
        ownSet:
          'Die Apps von Moonfin fragen danach, bevor sie dein Profil öffnen, auf jedem Gerät.',
        userSet:
          'Die Apps von Moonfin fragen danach, bevor sie dieses Profil öffnen, auf jedem Gerät.',
        waiting: (time: string) => `Zu viele falsche Versuche: Vor ${time} wird keiner geprüft.`,
        wrong: (count: number) =>
          count === 1
            ? '1 falscher Versuch seit der letzten richtigen PIN.'
            : `${count} falsche Versuche seit der letzten richtigen PIN.`,
        add: 'PIN festlegen',
        change: 'PIN ändern',
        remove: 'PIN entfernen',
        addTitle: 'Anmelde-PIN festlegen',
        changeTitle: 'Anmelde-PIN ändern',
        ownText:
          'Die Apps von Moonfin fragen in ihrer Benutzerauswahl danach, bevor sie dein Profil öffnen, auf jedem Gerät. Andere Apps und die Anmeldung bei Polyfin fragen nie danach.',
        userText: (name: string) =>
          `Die Apps von Moonfin fragen in ihrer Benutzerauswahl danach, bevor sie das Profil von ${name} öffnen. Eine neue PIN ersetzt die alte, ohne nach ihr zu fragen: So wird eine vergessene PIN zurückgesetzt, und jede Wartezeit nach falschen Versuchen endet.`,
        current: 'Aktuelle PIN',
        forgot: 'Vergessen? Ein Administrator kann eine neue festlegen.',
        new: 'Neue PIN',
        digits: 'Vier Ziffern.',
        save: 'PIN speichern',
        removeTitle: 'Deine Anmelde-PIN entfernen?',
        removeText: 'Die Apps von Moonfin öffnen dein Profil dann, ohne nach einer PIN zu fragen.',
        userRemoveTitle: (name: string) => `Die Anmelde-PIN von ${name} entfernen?`,
        userRemoveText:
          'Die Apps von Moonfin öffnen das Profil dann, ohne nach einer PIN zu fragen.',
        saved: 'PIN gespeichert.',
        removed: 'PIN entfernt.',
      },
    },
    browserScript: {
      sectionHelp:
        'Ein Polyfin-Button auf den Titelseiten von IMDb, TMDB, Trakt, Letterboxd und TheTVDB. Er findet den Titel auf diesem Server, spielt ihn auf einem deiner Geräte ab, bereitet ihn vor oder fügt ihn deinen Favoriten, deiner Merkliste oder deinen Playlists hinzu. Er spricht nur mit diesem Server.',
      managers:
        'Es läuft in einem Userscript-Manager, den du einmal in jedem Browser installierst:',
      browsers: {
        chromium: {
          name: 'Chrome, Edge und Brave',
          how: 'Violentmonkey. Öffne dann auf der Erweiterungsseite des Browsers die Details des Managers und schalte die Option ein, die Nutzerskripte erlaubt. Tampermonkey führt das Skript in der Seite aus, wo es abgeschaltet bleibt.',
        },
        firefox: {
          name: 'Firefox',
          how: 'Violentmonkey. Tampermonkey führt das Skript in der Seite aus, wo es abgeschaltet bleibt.',
        },
        safari: {
          name: 'Safari auf Mac, iPhone und iPad',
          how: 'Die App Userscripts aus dem App Store. Schalte sie in den Erweiterungen von Safari ein und erlaube sie auf den fünf Seiten und, um das Skript zu installieren, auf der Adresse dieses Servers. Bei einem Server mit http:// aktualisiert sie das Skript nicht: Installiere es nach einem Update von Polyfin erneut, oder nutze HTTPS mit einem Zertifikat, dem deine Geräte vertrauen.',
        },
      },
      install: 'Browser-Skript installieren',
      installHelp:
        'Dein Manager zeigt das Skript und bittet dich, es zu bestätigen. Danach hält er es mit diesem Server aktuell; in Safari allerdings nur über HTTPS.',
      signIn:
        'Öffne dann eine Titelseite auf einer der fünf Seiten und melde dich über den Polyfin-Button mit Quick Connect an: Dein Passwort wird dort nie eingegeben.',
      docs: 'So funktioniert es',
    },
    audioRegion: {
      help: 'Die Synchronfassung, die du bevorzugst, wenn eine Sprache für eine Region eigens synchronisiert wird: Französisch für Frankreich oder für Québec, Spanisch für Spanien oder für Lateinamerika, Portugiesisch für Brasilien oder für Portugal. Sie gilt für die Audiosprache, die du in deinen Apps gewählt hast, sonst die des Servers, wenn es die Sprache der Region ist, und legt sie fest, wenn keine gewählt ist. In dieser Sprache werden die Audiospuren der Region zuerst abgespielt, und ihre Versionen kommen zuerst, wenn der Server Versionen nach Sprache sortiert.',
      label: 'Audioregion',
      none: 'Keine',
      saved: 'Audioregion gespeichert.',
      regions: {
        'fr-FR': 'Französisch (Frankreich)',
        'fr-CA': 'Französisch (Québec)',
        'es-ES': 'Spanisch (Spanien)',
        'es-419': 'Spanisch (Lateinamerika)',
        'pt-BR': 'Portugiesisch (Brasilien)',
        'pt-PT': 'Portugiesisch (Portugal)',
      },
    },
    interfaceSize: {
      help: 'Die Größe der Texte und Bedienelemente dieser Admin-App in jedem Browser, in dem du dich anmeldest. Kompakt zeigt auf einem Computer mehr von einer Seite, Groß ist auf einem Fernseher, einem Tablet oder aus der Ferne besser lesbar. Auf einem Smartphone sehen beide gleich aus. Abgemeldet behält ein Browser die Größe, die er zuletzt gezeigt hat.',
      label: 'Größe der Oberfläche',
      compact: 'Kompakt',
      large: 'Groß',
      saved: 'Größe der Oberfläche gespeichert.',
    },
    sound: {
      help: 'Zwei Wege, Ihre Videos lauter und gleichmäßiger zu machen, als Ihre Apps sie abspielen, jeder mit seinem Preis. Sie gelten ab Ihrer nächsten Wiedergabe.',
      boostVolume: 'Lautstärke im Web-Player anheben',
      boostVolumeHelp:
        'Macht Videos im Web-Player lauter, im Browser und in den Jellyfin-Apps für Android und iOS: etwa 8 dB bei leisen Stellen und 5 dB bei lauten, ein Kompressor hält die Spitzen, und die Lautstärke des Players funktioniert weiter. Die Arbeit macht Ihr Browser, doch damit sie die Streams der Add-ons erreicht, sendet der Server Ihrem Web-Player diese Streams selbst, statt ihn zu ihrer Quelle zu schicken, was Bandbreite des Servers beansprucht. Die eigenen Player der Apps erreicht es nicht, ebenso wenig Streams, die ein iPhone oder iPad als HLS abspielt. Das Einstellungsmenü des Players schaltet es ebenfalls ein und aus.',
      convertSound: 'Ton konvertieren und angleichen',
      convertSoundHelp:
        'Der Server konvertiert den Ton Ihrer Videos und Sender und gleicht ihn auf -16 LUFS an, das Bild wird kopiert, sodass jede App ihn lauter und gleichmäßig abspielt. Der Preis: Nichts wird direkt abgespielt, jede Wiedergabe beansprucht etwas vom Prozessor des Servers, und Surround-Ton erreicht einen Receiver konvertiert statt als Originalspur.',
      saved: 'Ton gespeichert.',
      group: 'Ihre Gruppe legt diese fest: Ein Administrator ändert sie auf ihrer Seite.',
    },
    onNow: {
      help: 'Was die Reihe „Gerade läuft“ zeigt, auf dem Startbildschirm und der Live-TV-Seite des Web-Players und der Jellyfin-Apps. Ihre Lieblingssender stehen zuerst.',
      favoritesOnly: 'Nur Lieblingssender',
      favoritesOnlyHelp:
        '„Gerade läuft“ zeigt nur Ihre Lieblingssender. Wenn keiner von ihnen etwas sendet, zeigt es alle Sender.',
      on: '„Gerade läuft“ zeigt jetzt nur Ihre Lieblingssender.',
      off: '„Gerade läuft“ zeigt jetzt alle Sender, Ihre Lieblingssender zuerst.',
    },
    taste: {
      help: 'Was Polyfin über deinen Geschmack gelernt hat, aus den Filmen und Serien, die du zu Ende gesehen, erneut gesehen, früh abgebrochen, gemocht, nicht gemocht, zu Favoriten gemacht und ausgeblendet hast, die neuesten zählen am meisten. Sobald es dich gut genug kennt, ordnet es Top-Tipps für dich sowie ähnliche Titel und Vorschläge. Es bleibt auf dem Server: Nur du siehst es.',
      notBuilt: 'Noch nicht erstellt',
      notBuiltHelp: 'Polyfin erstellt dein Profil im Hintergrund, jede Stunde.',
      certainty: 'Wie gut es dich kennt',
      builtFrom: (titles: number) =>
        `Erstellt aus ${titles === 1 ? '1 Titel' : `${titles} Titeln`},`,
      belowGate:
        'Polyfin kennt dich noch nicht gut genug: Sieh dir noch ein paar Filme und Serien zu Ende an oder markiere sie mit „Gefällt mir“. Bis dahin zeigt Top-Tipps für dich die beliebtesten Titel, und die anderen Listen behalten ihre gewohnte Reihenfolge.',
      facets: {
        genre: 'Genres',
        director: 'Regie',
        cast: 'Besetzung',
        decade: 'Jahrzehnte',
        language: 'Sprachen',
      },
      liked: 'Du magst',
      disliked: 'Du magst weniger',
      vetoed: 'aus Top-Tipps ausgeschlossen',
      taglines: 'Mir sagen, warum ein Titel zu mir passt',
      taglinesHelp:
        'Die Seite eines Titels beginnt mit „87 % für dich · weil du … magst“, sobald dein Profil dich gut genug kennt.',
      taglinesOn: 'Titel sagen jetzt, warum sie zu dir passen.',
      taglinesOff: 'Titel sagen nicht mehr, warum sie zu dir passen.',
    },
    homeRows: {
      help: 'Die Zeilen, die der Administrator für dich zur Startseite des Web-Players hinzufügt. Schalte eine aus, um sie von deiner Startseite zu entfernen, und auch aus deinen Bibliotheken in anderen Apps, wenn sie dort ebenfalls eine ist. Die eigenen Bereiche des Web-Players bleiben in seinen Einstellungen › Startseite.',
      empty: 'Keine Startseitenzeile',
      emptyHelp:
        'Der Administrator hat für dich keine Zeile zur Startseite des Web-Players hinzugefügt.',
      watchlistKind: 'Deine Merkliste',
      playlistsKind: 'Eine Zeile je Liste, die du mit ♥ markiert hast',
      on: (name: string) => `${name} ist wieder auf deiner Startseite.`,
      off: (name: string) => `${name} ist nicht mehr auf deiner Startseite.`,
    },
    trackChoices: {
      help: 'Wenn Sie eine andere Tonspur oder andere Untertitel wählen als die, die eine Serie oder ein Film standardmäßig abspielt, behalten die nächsten Wiedergaben diese Sprache bei, in jeder Folge und in jeder Version, in allen Apps. Das folgt „Tonspur auf Basis des letzten Objekt auswählen“ und „Untertitel auf Basis des letzten Objekts auswählen“ in den Wiedergabeeinstellungen des Webplayers, die eingeschaltet sind, sofern Sie sie nicht ausgeschaltet haben.',
      none: 'Keine Spurauswahl gespeichert.',
      kept: (count: number) =>
        count === 1
          ? 'Spurauswahl für 1 Serie oder Film gespeichert.'
          : `Spurauswahl für ${count} Serien und Filme gespeichert.`,
      forget: 'Meine Spurauswahl vergessen',
      title: 'Ihre Spurauswahl vergessen?',
      confirmHelp:
        'Alle Serien und Filme spielen wieder die Spuren, die Ihre Spracheinstellungen wählen.',
      confirm: 'Vergessen',
      forgetting: 'Wird vergessen…',
      done: 'Ihre Spurauswahl wurde vergessen.',
    },
    watching: {
      resumeHelp:
        'Die begonnenen Titel in deinem Weiterschauen, für Apps, die keinen daraus entfernen können. Entfernen nimmt einen Titel heraus, ohne zu ändern, ob er als gesehen gilt. Ein Import aus einem Tracking-Dienst oder einer App bringt ihn nur mit einem neueren Fortsetzungspunkt zurück.',
      hiddenHelp:
        'Die Titel, die du in deinen Bibliotheken, Startseitenzeilen, Suchen und ähnlichen Titeln ausgeblendet hast. Über einen Link lassen sie sich weiterhin öffnen. Im Web-Player blendet das ⋮-Menü eines Titels ihn aus.',
      remove: 'Entfernen',
      removeLabel: (name: string) => `${name} aus Weiterschauen entfernen`,
      removed: (name: string) => `${name} ist nicht mehr in Weiterschauen.`,
      resumeEmpty: 'Nichts begonnen',
      resumeEmptyHelp: 'Filme und Folgen, die du beginnst, erscheinen hier, bis du sie beendest.',
      progress: (position: string, runtime: string) => `${position} von ${runtime}`,
      showAgain: 'Wieder anzeigen',
      showLabel: (name: string) => `${name} wieder anzeigen`,
      shown: (name: string) => `${name} ist wieder in deinen Listen.`,
      hiddenEmpty: 'Kein ausgeblendeter Titel',
      hiddenEmptyHelp: 'Blende einen Titel über sein ⋮-Menü im Web-Player aus.',
      hiddenOn: 'Ausgeblendet',
      nextUpHelp:
        'Die nächste Folge jeder Serie, die du schaust, wie deine Apps „Als Nächstes“ anzeigen. Entfernen nimmt eine Serie aus „Als Nächstes“, ohne zu ändern, was du gesehen hast, bis du eine ihrer Folgen abspielst oder eine neue erscheint; ihre Seite öffnet weiterhin ihre nächste Folge. Im Web-Player tut das ⋮-Menü einer Karte in „Als Nächstes“ dasselbe.',
      nextUpRemoveLabel: (name: string) => `${name} aus „Als Nächstes“ entfernen`,
      nextUpRemoved: (name: string) => `${name} ist nicht mehr in „Als Nächstes“.`,
      nextUpEmpty: 'Nichts als Nächstes',
      nextUpEmptyHelp: 'Die Serien, die du schaust, erscheinen hier mit ihrer nächsten Folge.',
      nextUpRemovedList: 'Aus „Als Nächstes“ entfernte Serien',
      nextUpRemovedOn: 'Entfernt',
      nextUpDroppedList: 'Auf einem Tracking-Dienst abgebrochen',
      nextUpDroppedHelp:
        'Sie kehren in „Als Nächstes“, „Demnächst“ und Weiterschauen zurück, sobald der Dienst sie nicht mehr als abgebrochen führt oder du eine ihrer Folgen abspielst.',
      nextUpDroppedOn: (service: string) => `Auf ${service} abgebrochen`,
      nextUpShowLabel: (name: string) => `${name} wieder in „Als Nächstes“ anzeigen`,
      nextUpShown: (name: string) => `${name} ist wieder in „Als Nächstes“.`,
      withResume: 'Aus Weiterschauen entfernen nimmt die Serie auch aus „Als Nächstes“',
      withResumeHelp:
        'Eine Folge aus Weiterschauen zu entfernen nimmt dann auch ihre Serie aus „Als Nächstes“, auf dieselbe Weise, bis du eine ihrer Folgen abspielst oder eine neue erscheint.',
      withResumeOn: 'Aus Weiterschauen entfernen nimmt die Serie jetzt auch aus „Als Nächstes“.',
      withResumeOff: 'Aus Weiterschauen entfernen nimmt die Serie nicht mehr aus „Als Nächstes“.',
      kinds: {
        movie: 'Film',
        series: 'Serie',
        episode: 'Folge',
        video: 'Heimvideo',
        replay: 'Replay',
      } as Record<string, string>,
    },
    reminders: {
      help: 'Die Live-TV-Sendungen, an die du dich über ihre Seite im Web-Player erinnern lassen wolltest. Jede Erinnerung erscheint auf deinen Zielen, die „Sendungsbeginn“ gewählt haben, so lange vorher, wie du es unter Benachrichtigungen eingestellt hast.',
      empty: 'Keine Erinnerung',
      emptyHelp:
        'Auf der Seite einer kommenden Sendung im Web-Player legt „Erinnere mich“ eine an.',
      everyAiring: (time: string) => `Jede Ausstrahlung gegen ${time}`,
      next: 'Nächste ',
      noAiring: 'Keine Ausstrahlung im Fernsehprogramm',
      delete: 'Löschen',
      deleteLabel: (name: string) => `Erinnerung an ${name} löschen`,
      deleted: (name: string) => `Die Erinnerung an ${name} wurde gelöscht.`,
      settingsTitle: 'Erinnerungen',
      before: 'Erinnere mich vorher',
      beforeHelp: 'Wie lange vor Beginn einer Sendung ihre Erinnerung erscheint.',
      minutes: (minutes: number) =>
        minutes === 1 ? '1 Minute' : minutes === 60 ? '1 Stunde' : `${minutes} Minuten`,
      onApps: 'Erinnerungen auch in meinen Apps anzeigen',
      onAppsHelp:
        'Jede Erinnerung erscheint auch in deinen Jellyfin-Apps, die Nachrichten annehmen, etwa im Web-Player, solange er geöffnet ist, so wie „Nachricht senden“ eine anzeigt.',
      noTarget:
        'Keines deiner Ziele hat „Sendungsbeginn“ gewählt, und deine Apps sind ausgeschaltet: Deine Erinnerungen würden dich nirgends erreichen.',
      saved: 'Erinnerungseinstellungen gespeichert.',
    },
    importEvery: (minutes: number) =>
      minutes < 60
        ? `alle ${minutes} Minuten`
        : minutes === 60
          ? 'stündlich'
          : `alle ${minutes / 60} Stunden`,
    serverImport: {
      description:
        'Übernimm deine gesehenen Filme und Folgen, Fortsetzungspunkte und Favoriten von einem Jellyfin-, Emby- oder Plex-Server, den du früher genutzt hast, oder deine Filme aus deinem Letterboxd-Export. Sie landen nur in deinem Konto und ergänzen nur, was Polyfin bereits hat. Auf den anderen Server wird nichts geschrieben.',
      serverKind: 'Server',
      address: 'Serveradresse',
      addressHelp:
        'Die Adresse, unter der sich der Server im Browser öffnet, z. B. https://jellyfin.example.com: eine öffentliche Adresse, oder eine im lokalen Netzwerk, wenn ein Administrator importiert.',
      privateNetwork:
        'Dieser Server liegt unter einer Adresse im lokalen Netzwerk. Nur Administratoren können von einem solchen Server importieren: Bitte einen von ihnen, den Import zu starten.',
      name: 'Dein Benutzername dort',
      password: 'Dein Passwort dort',
      passwordHelp:
        'Wird nur für diesen Import verwendet und nie gespeichert. Polyfin meldet sich wie die Apps des Servers mit deinem Konto an und danach wieder ab. Lass das Feld leer, wenn dein Konto kein Passwort hat.',
      start: 'Meinen Wiedergabeverlauf importieren',
      starting: 'Wird gestartet…',
      started: 'Der Import wurde gestartet. Du kannst diese Seite verlassen: Er läuft weiter.',
      lastTitle: 'Dein letzter Import',
      from: (server: string) => `Von ${server}`,
    },
    plexImport: {
      help: 'Melde dich auf der Seite von Plex bei Plex an und wähle dann den Server. Polyfin liest dort in deinem Namen die Filme und Folgen, die du abgespielt, als gesehen markiert oder synchronisiert hast, deine Fortsetzungspunkte und Bewertungen sowie deine Plex-Watchlist. Polyfin sieht dein Plex-Passwort nie: Was Plex ihm gibt, wird nur für diesen Import verwendet und danach abgemeldet.',
      signIn: 'Mit Plex anmelden',
      signingIn: 'Plex wird gefragt…',
      approve:
        'Melde dich auf der Seite von Plex an, die sich in einem neuen Tab öffnet, und komm dann hierher zurück.',
      open: 'Anmeldeseite von Plex öffnen',
      waiting: 'Warte auf deine Anmeldung bei Plex…',
      signedInAs: (name: string) => `Bei Plex angemeldet als ${name}.`,
      profile: 'Plex-Home-Profil',
      profileHelp:
        'Das Profil, dessen Wiedergabedaten übernommen werden. Ein verwaltetes Profil hat keine eigene Anmeldung: Wähle es hier.',
      managed: (name: string) => `${name} (verwaltet)`,
      pin: 'PIN des Profils',
      pinHelp: 'Die PIN, die dieses Profil bei Plex verlangt.',
      useProfile: 'Dieses Profil verwenden',
      switching: 'Wird gewechselt…',
      server: 'Server',
      serverHelp:
        'Die Plex-Server, auf die dieses Profil zugreift. Polyfin erreicht den gewählten unter den Adressen, die Plex für ihn angibt: den öffentlichen, und denen im lokalen Netzwerk, wenn ein Administrator importiert.',
      privateNetwork:
        'Dieser Server hat unter keiner öffentlichen Adresse geantwortet, und seine anderen Adressen liegen in einem lokalen Netzwerk. Nur Administratoren können von einem solchen Server importieren: Bitte einen von ihnen, den Import zu starten.',
      owned: (name: string) => `${name} (deiner)`,
      noServers: 'Dieses Profil greift auf keinen Plex-Server zu.',
      watchlist: 'Watchlist in meine Merkliste',
      watchlistHelp:
        'Die Filme und Serien deiner Plex-Watchlist kommen in deine Wiedergabeliste „Merkliste“ in Polyfin, eine Serie als ihre ausgestrahlten Folgen. Nur was du noch nicht gesehen hast, wird hinzugefügt.',
      cancel: 'Abbrechen',
    },
    letterboxd: {
      option: 'Letterboxd (Exportdatei)',
      help: 'Öffne in Letterboxd Settings › Import & Export und wähle Export your data: Letterboxd erstellt eine ZIP-Datei. Wähle sie hier unverändert aus. Polyfin liest sie im Arbeitsspeicher und speichert sie nie.',
      watchedHelp:
        'Die Filme, die du gesehen hast, werden als gesehen markiert, mit dem letzten Datum aus deinem Tagebuch und so oft, wie es sie verzeichnet. Jeder Film wird anhand von Name und Jahr in den Metadaten-Add-ons des Servers gesucht und übernommen, wenn diese genau einen Film mit diesem Namen und Jahr kennen.',
      noSearch:
        'Kein Metadaten-Add-on dieses Servers sucht nach Filmen: Kein Film aus dem Export kann gefunden werden. Bitte einen Administrator, eines hinzuzufügen.',
      /** The same, to an administrator, who adds addons themselves. */
      noSearchAdministrator:
        'Kein Metadaten-Add-on dieses Servers sucht nach Filmen: Kein Film aus dem Export kann gefunden werden. Füge unter Inhalte › Quellen eines hinzu.',
      file: 'Exportdatei',
      fileHelp: 'Die ZIP-Datei von Letterboxd, höchstens 20 MB groß.',
      choose: 'Datei auswählen',
      chooseAnother: 'Andere Datei auswählen',
      tooLarge: 'Diese Datei ist größer als 20 MB: Wähle die ZIP-Datei von Letterboxd aus.',
      watchlist: 'Watchlist in meine Merkliste',
      watchlistHelp:
        'Die Filme deiner Letterboxd-Watchlist kommen in deine Wiedergabeliste „Merkliste“ in den Jellyfin-Apps. Nur die, die du noch nicht begonnen hast, werden hinzugefügt.',
      ratings: 'Bewertungen',
      ratingsHelp:
        'Deine Sterne werden zu deiner Bewertung von 10: 3,5 Sterne ergeben 7. Eine Bewertung, die du in Polyfin bereits hast, bleibt erhalten.',
      likes: 'Gelikte Filme als Favoriten',
      likesHelp: 'Die Filme, die du auf Letterboxd gelikt hast, werden zu deinen Favoriten.',
      forUser: {
        watchedHelp:
          'Die gesehenen Filme werden als gesehen markiert, mit dem letzten Datum aus dem Tagebuch und so oft, wie es sie verzeichnet. Jeder Film wird anhand von Name und Jahr in den Metadaten-Add-ons des Servers gesucht und übernommen, wenn diese genau einen Film mit diesem Namen und Jahr kennen.',
        watchlist: 'Watchlist in die Merkliste des Benutzers',
        watchlistHelp:
          'Die Filme der Letterboxd-Watchlist kommen in die Wiedergabeliste „Merkliste“ des Benutzers in den Jellyfin-Apps. Nur die, die er noch nicht begonnen hat, werden hinzugefügt.',
        ratingsHelp:
          'Die Sterne werden zur Bewertung von 10: 3,5 Sterne ergeben 7. Eine bereits vorhandene Bewertung in Polyfin bleibt erhalten.',
        likesHelp: 'Die auf Letterboxd gelikten Filme werden zu Favoriten des Benutzers.',
      },
      start: 'Von Letterboxd importieren',
      starting: 'Wird gesendet…',
      started: 'Der Import wurde gestartet. Du kannst diese Seite verlassen: Er läuft weiter.',
      currentTitle: 'Import läuft',
      lastTitle: 'Letzter Import',
      ownLastTitle: 'Dein letzter Import',
      from: 'Aus einem Letterboxd-Export',
      startedLabel: 'Gestartet',
      endedLabel: 'Beendet',
      startedBy: (name: string) => `Gestartet von ${name}`,
      states: { running: 'Läuft', done: 'Fertig', failed: 'Fehlgeschlagen' },
      problem:
        'Bei Polyfin ist während des Imports ein Fehler aufgetreten: Details stehen im Serverprotokoll. Bereits Importiertes bleibt erhalten.',
      searching: (searched: number, movies: number) =>
        `Filme werden gesucht: ${searched} von ${movies}.`,
      searchingLabel: 'Gesuchte Filme',
      summary: (movies: number, added: string) =>
        `${movies === 1 ? '1 Film' : `${movies} Filme`}: ${added}.`,
      played: (count: number) => `${count} als gesehen markiert`,
      addedToWatchlist: (count: number) => `${count} zur Merkliste hinzugefügt`,
      rated: (count: number) => `${count} bewertet`,
      favorites: (count: number) => `${count} zu Favoriten gemacht`,
      unmatchedHelp:
        'Diese Filme wurden nicht importiert. Jeder Film wird anhand von Name und Jahr gesucht und nur übernommen, wenn die Metadaten-Add-ons des Servers genau einen Film mit diesem Namen und Jahr kennen.',
      reasons: {
        not_found: 'Nicht gefunden',
        ambiguous: 'Mehrere Filme mit diesem Namen und Jahr',
        search_failed: 'Suche fehlgeschlagen',
      },
    },
    appImport: {
      description:
        'Übernimm, was du in einer App auf Basis von Add-ons geschaut hast: die abgespielten Filme und Folgen mit ihren Daten, deine Fortsetzungspunkte und die Bibliothek der App, die in Jellyfin-Apps in deine Wiedergabeliste „Merkliste“ kommt, zugeordnet über IMDb, TMDB oder Kitsu. Sie ergänzen nur, was Polyfin bereits hat, und in die App wird nichts geschrieben.',
      app: 'App',
      apps: { nuvio: 'Nuvio', stremio: 'Stremio' },
      backend: 'Nuvio-Backend',
      backendHelp:
        'Leer lassen für das eigene Backend von Nuvio. Ein selbst gehostetes Backend funktioniert ebenfalls, unter seiner Adresse, einer öffentlichen, oder im lokalen Netzwerk, wenn sich ein Administrator anmeldet.',
      backendPrivateNetwork:
        'Dieses Backend liegt unter einer Adresse im lokalen Netzwerk. Nur Administratoren können sich bei einem solchen Backend anmelden.',
      email: 'E-Mail',
      password: 'Passwort',
      passwordHelp:
        'Wird nur zum Lesen des Kontos verwendet und nie gespeichert. Polyfin meldet sich wie die Apps von Nuvio an, liest das Konto und meldet sich dann wieder ab, außer du bleibst verbunden.',
      signIn: 'Bei Nuvio anmelden',
      signingIn: 'Wird angemeldet…',
      chooseTitle: 'Auswählen, was importiert wird',
      chooseHelp: {
        nuvio:
          'Nuvio führt für jedes Profil einen eigenen Verlauf: Wähle das Profil aus, das importiert werden soll. Polyfin behält das Gelesene nur wenige Minuten.',
        stremio:
          'Stremio führt für jedes Profil einen eigenen Verlauf, oder einen einzigen für das gesamte Konto ohne Profile: Wähle den, der importiert werden soll. Polyfin behält das Gelesene nur wenige Minuten.',
      },
      stayConnected: 'Verbunden bleiben',
      stayConnectedHelp: {
        nuvio: (every: string) =>
          `Polyfin speichert die Sitzung, niemals dein Passwort, und importiert das gewählte Profil ${every} erneut. Die Sitzung wird verschlüsselt, wenn der Server einen POLYFIN_SECRET_KEY hat, und sonst unverändert gespeichert. Das Konto wird nur gelesen. Du kannst die Verbindung jederzeit trennen.`,
        stremio: (every: string) =>
          `Polyfin speichert den Authentifizierungsschlüssel, bei einem Profil mit PIN auch die Sitzung dieses Profils, niemals die PIN, und importiert das gewählte Profil ${every} erneut. Sie werden verschlüsselt, wenn der Server einen POLYFIN_SECRET_KEY hat, und sonst unverändert gespeichert. Das Konto wird nur gelesen. Du kannst die Verbindung jederzeit trennen. Die Nutzungsbedingungen von Stremio verbieten das Auslesen der Daten mit automatisierten Mitteln: Dein Konto ${every} auszulesen, macht diese Grauzone deutlicher als ein einmaliger Import.`,
      },
      unencrypted:
        'Dieser Server hat keinen geheimen Schlüssel: Eine Anmeldung, die gespeichert wird, um verbunden zu bleiben, läge dort unverschlüsselt.',
      unencryptedAdministrator:
        'Dieser Server hat keinen POLYFIN_SECRET_KEY: Eine Anmeldung, die gespeichert wird, um verbunden zu bleiben, läge dort unverschlüsselt. Lege den Schlüssel fest und starte Polyfin neu, um sie zu verschlüsseln.',
      unencryptedDocs: 'Gespeicherte Schlüssel und Tokens',
      staysConnected: (every: string) =>
        `Du bleibst verbunden: Dieses Profil wird ${every} auf die gleiche Weise erneut importiert. Add-ons werden nur jetzt installiert.`,
      wholeAccount: 'Das gesamte Konto',
      profile: 'Profil',
      profileNumber: (id: string) => `Profil ${id}`,
      profileCounts: (played: number, resumes: number, library: number) =>
        `${played} gesehen, ${resumes === 1 ? '1 Fortsetzungspunkt' : `${resumes} Fortsetzungspunkte`}, ${library} in der Bibliothek.`,
      lockedProfile: (name: string) => `${name} (PIN)`,
      pin: 'PIN',
      pinHelp:
        'Dieses Profil verlangt seine PIN. Polyfin sendet sie nur an Stremio, um das Profil zu öffnen, und speichert sie nie.',
      unlock: 'Dieses Profil öffnen',
      unlocking: 'Wird geöffnet…',
      addons: 'Add-ons',
      addonsHelp:
        'Jedes angehakte Add-on wird zu einem eigenen Add-on des Kontos, unter „Meine Quellen“. Seine Adresse kann Einstellungen und Schlüssel enthalten: Polyfin zeigt sie nie vollständig an.',
      addonsOff:
        'Eigene Add-ons sind für dieses Konto deaktiviert: Die Add-ons der App werden nicht angeboten.',
      addonsParental:
        'Für dieses Konto gilt die Kindersicherung: Seine eigenen Add-ons bleiben erhalten, werden aber nicht verwendet, daher werden die Add-ons der App nicht angeboten.',
      noAddons: 'Dieses Profil hat keine Add-ons.',
      back: 'Erneut anmelden',
      start: 'Dieses Profil importieren',
      starting: 'Wird gestartet…',
      started: 'Der Import wurde gestartet. Du kannst diese Seite verlassen: Er läuft weiter.',
      currentTitle: 'Import läuft',
      lastTitle: 'Letzter Import',
      ownLastTitle: 'Dein letzter Import',
      from: (app: string, profile: string) =>
        profile === '' ? `Aus ${app}` : `Aus ${app}, Profil ${profile}`,
      startedLabel: 'Gestartet',
      endedLabel: 'Beendet',
      startedBy: (name: string) => `Gestartet von ${name}`,
      states: { running: 'Läuft', done: 'Abgeschlossen', failed: 'Fehlgeschlagen' },
      problem:
        'Beim Import ist in Polyfin ein Fehler aufgetreten: Mehr dazu steht im Serverprotokoll. Was bereits importiert wurde, bleibt erhalten.',
      read: (count: number) => (count === 1 ? '1 Titel gelesen.' : `${count} Titel gelesen.`),
      counts: (read: number, played: number, resumed: number, watchlist: number) =>
        `${read === 1 ? '1 Titel gelesen' : `${read} Titel gelesen`}: ${played} als gesehen markiert, ${resumed === 1 ? '1 Fortsetzungspunkt' : `${resumed} Fortsetzungspunkte`}, ${watchlist} zur Merkliste hinzugefügt.`,
      unmatchedHelp:
        'Diese Titel wurden nicht importiert: Die App bezeichnet sie mit einer Kennung, die Polyfin nicht zuordnet, oder kein Titel in Polyfin hat diese Kennung. Bei einer Serie kann die App die gesehenen Folgen auch über ihre Position in einer Folgenliste angeben, die die Add-ons von Polyfin anders aufführen.',
      reasons: {
        other_identifier: 'Keine IMDb-, TMDB-, Kitsu- oder MyAnimeList-Kennung',
        not_found: 'Nicht in Polyfin',
        episode_list:
          'Die Folgen stimmen nicht mit der Liste von Polyfin überein: Keine wurde als gesehen markiert',
      },
      addonInstalled: 'hinzugefügt',
      addonWaiting: 'wartet',
      addonProblems: {
        not_allowed: 'nicht hinzugefügt: Eigene Add-ons wurden deaktiviert',
        exists: 'bereits installiert',
        invalid_address: 'nicht hinzugefügt: keine Add-on-Adresse',
        private_network:
          'nicht hinzugefügt: in einem lokalen Netzwerk, das nur der Import eines Administrators erreicht',
        unreachable: 'nicht hinzugefügt: Das Add-on hat nicht geantwortet',
        invalid_manifest: 'nicht hinzugefügt: kein Add-on',
        internal: 'nicht hinzugefügt: In Polyfin ist ein Fehler aufgetreten',
      },
      stremio: {
        way: 'Anmelden mit',
        ways: {
          link: 'Einem Verknüpfungscode',
          password: 'E-Mail und Passwort',
          key: 'Einem Auth-Schlüssel',
        },
        linkHelp:
          'Polyfin fragt Stremio nach einem Code, wie es die TV-Apps von Stremio tun. Du bestätigst ihn in einem Browser, in dem du bei Stremio angemeldet bist: Das funktioniert unabhängig davon, wie sich dein Konto anmeldet, auch mit Facebook und Apple, und Polyfin sieht dein Passwort nie.',
        getCode: 'Verknüpfungscode anfordern',
        gettingCode: 'Stremio wird gefragt…',
        codeLabel: 'Verknüpfungscode',
        approve:
          'Öffne den Link in einem Browser, in dem du bei Stremio angemeldet bist, prüfe, ob dort dieser Code angezeigt wird, und bestätige ihn.',
        openLink: 'Link öffnen',
        waiting:
          'Warten auf deine Bestätigung. Der Code ist 5 Minuten gültig. Sobald du ihn bestätigst, liest Polyfin das Konto und meldet sich dann ab, außer du bleibst verbunden.',
        cancel: 'Abbrechen',
        email: 'E-Mail',
        password: 'Passwort',
        passwordHelp:
          'Wird nur zum Lesen des Kontos verwendet und nie gespeichert. Polyfin meldet sich an wie die Apps von Stremio, liest das Konto und meldet sich dann ab, außer du bleibst verbunden. Ein mit Facebook oder Apple erstelltes Konto hat kein Passwort: Verwende einen Verknüpfungscode.',
        signIn: 'Bei Stremio anmelden',
        signingIn: 'Anmeldung läuft…',
        key: 'Auth-Schlüssel',
        keyHelp:
          'Der Schlüssel, den die Web-App von Stremio nach der Anmeldung speichert: In der Konsole deines Browsers liefert ihn dort JSON.parse(localStorage.getItem("profile")).auth.key. Wird zum Lesen des Kontos verwendet und nur gespeichert, wenn du verbunden bleibst. Polyfin meldet ihn nie ab, da dies deinen Browser abmelden würde.',
        readKey: 'Konto lesen',
        reading: 'Wird gelesen…',
      },
      connections: {
        title: 'Verbundene Apps',
        help: (every: string) =>
          `Werden ${every} importiert, so wie beim ersten Import: dasselbe Profil, ohne ihre Add-ons. Polyfin liest sie nur.`,
        connectedAs: 'Verbunden als ',
        connected: 'Verbunden',
        connectedOn: (date: string) => ` seit ${date}`,
        connectedBy: (name: string) => ` von ${name}`,
        status: {
          connected: 'Verbunden',
          importing: 'Import läuft',
          paused: 'Pausiert',
          stopped: 'Erneut anmelden',
        },
        never: 'Noch nicht importiert.',
        lastImport: 'Letzter Import ',
        colon: ': ',
        nextImport: 'Nächster Import ',
        paused:
          'Der Server erlaubt Benutzern nicht mehr, ihren Wiedergabeverlauf zu importieren: Diese Verbindung ist pausiert, bis er es wieder erlaubt.',
        stopped: (app: string) =>
          `${app} hat die von Polyfin gespeicherte Anmeldung abgelehnt: Es wird nichts importiert, bis du dich unten erneut anmeldest, mit aktiviertem „Verbunden bleiben“. Durch Trennen wird sie verworfen.`,
        problems: {
          unreachable: (app: string) =>
            `${app} hat beim letzten Import nicht geantwortet. Der nächste versucht es erneut.`,
          rate_limited: (app: string) =>
            `${app} hat Polyfin beim letzten Import gebeten zu warten. Der nächste versucht es erneut.`,
          unexpected: (app: string) =>
            `${app} hat beim letzten Import auf eine Weise geantwortet, die diese Version von Polyfin nicht lesen kann. Der nächste versucht es erneut.`,
          profile_missing: (app: string) =>
            `Das importierte Profil ist nicht mehr im ${app}-Konto vorhanden. Melde dich erneut an, um ein anderes auszuwählen.`,
          profile_locked: (app: string) =>
            `Das importierte Profil verlangt in ${app} jetzt eine PIN oder eine andere. Melde dich erneut an, um es mit seiner PIN auszuwählen.`,
          sign_in_refused: (app: string) =>
            `${app} hat die von Polyfin gespeicherte Anmeldung abgelehnt.`,
          internal: () =>
            'Bei Polyfin ist während des letzten Imports ein Fehler aufgetreten: Das Serverprotokoll enthält weitere Details. Der nächste versucht es erneut.',
        },
        importNow: 'Jetzt importieren',
        importing: 'Wird importiert…',
        disconnect: 'Trennen',
        disconnectTitle: (app: string) => `${app} trennen?`,
        disconnectBody: (app: string) =>
          `Polyfin beendet den Import aus diesem ${app}-Konto und verwirft die zum Lesen gespeicherten Daten, nachdem die geöffnete Sitzung abgemeldet wurde. Ein eingefügter Auth-Schlüssel wird nur verworfen. Bereits Importiertes bleibt erhalten.`,
        disconnected: (app: string) => `${app} getrennt.`,
      },
    },
    sharedLinksHelp:
      'Teile einen Film oder eine Folge mit jemandem ohne Konto: Die Person schaut über einen Link, der abläuft, im Browser und zählt sofort zu deinen Wiedergaben.',
    statisticsHelp:
      'Was du auf diesem Server geschaut hast: Stunden, Titel, Apps und Geräte sowie deine letzten Wiedergaben.',
    notificationsHelp:
      'Hier informiert dich Polyfin über neue Folgen der Serien, denen du folgst, über deine Aufnahmen und Wiedergaben, abbrechende Verbindungen, Sperren deines Kontos und Anmeldungen auf neuen Geräten, erinnert dich an die Sendungen, die du ausgewählt hast, und schickt dir deine Wochenzusammenfassung sowie deinen Monats- und Jahresrückblick.',
    devicesHelp:
      'Die Apps, die mit deinem Konto angemeldet sind. Ein Gerät, das du abmeldest, fragt beim nächsten Öffnen nach deinem Passwort.',
    passwordHelp: 'Wenn du dein Passwort änderst, werden alle deine Jellyfin-Geräte abgemeldet.',
    currentPassword: 'Aktuelles Passwort',
    newPassword: 'Neues Passwort',
    confirmPassword: 'Neues Passwort bestätigen',
    changePassword: 'Passwort ändern',
    changingPassword: 'Wird geändert…',
    passwordChanged: 'Dein Passwort wurde geändert.',
    provider: {
      help: (name: string) =>
        `Sobald dein Konto mit deinem Konto bei ${name} verknüpft ist, öffnet „Mit ${name} anmelden“ es, in dieser Admin-App und im Web-Player.`,
      linked: 'Verknüpft',
      notLinked: 'Nicht verknüpft',
      link: (name: string) => `Mit ${name} verknüpfen`,
      otherAddress:
        'Eine Verknüpfung beginnt an der öffentlichen Adresse des Servers. Öffne diese Seite dort:',
      taken:
        'Die Verknüpfung wurde nicht erstellt: Dein Konto beim Anbieter ist hier mit einem anderen Konto verknüpft, oder dieses Konto ist mit jemand anderem verknüpft.',
    },
    twoStep: {
      help: 'Nach deinem Passwort fragt diese Admin-App nach einem Code aus einer Authenticator-App auf deinem Smartphone. Jellyfin-Apps können keinen Code abfragen: Sobald die Funktion aktiv ist, melden sie sich über Quick Connect an, das du hier bestätigst, und dein Passwort allein reicht für sie nicht mehr aus. Bereits angemeldete Apps und Browser bleiben angemeldet.',
      off: 'Aus',
      on: 'Ein',
      offText: 'Du meldest dich nur mit deinem Passwort an.',
      onText:
        'Du meldest dich mit deinem Passwort und danach mit einem Code aus deiner Authenticator-App an.',
      required:
        'Administratoren müssen auf diesem Server die zweistufige Anmeldung verwenden. Aktiviere sie jetzt, sonst wirst du bei deiner nächsten Anmeldung dazu aufgefordert.',
      requiredOn:
        'Administratoren müssen auf diesem Server die zweistufige Anmeldung verwenden: Sie bleibt aktiviert.',
      unreadable:
        'POLYFIN_SECRET_KEY kann den Schlüssel deiner Authenticator-App nicht mehr lesen, etwa nach einer Wiederherstellung mit einem anderen Schlüssel: Du kannst dich nur noch mit deinen Wiederherstellungscodes anmelden. Deaktiviere die zweistufige Anmeldung mit deinem Passwort und aktiviere sie dann erneut.',
      turnOn: 'Aktivieren',
      starting: 'Wird vorbereitet…',
      scan: 'Scanne diesen QR-Code mit deiner Authenticator-App oder gib den Schlüssel manuell ein. Polyfin hat den Code selbst erstellt: Der Schlüssel wird nirgendwohin übertragen.',
      qrLabel: 'QR-Code des Schlüssels für deine Authenticator-App',
      key: 'Schlüssel',
      openInApp: 'In einer Authenticator-App auf diesem Gerät öffnen',
      code: 'Code aus der App',
      codeHelp:
        'Der 6-stellige Code, den die App für Polyfin anzeigt. Er ändert sich alle 30 Sekunden.',
      confirm: 'Aktivieren',
      confirming: 'Wird geprüft…',
      turnedOn: 'Die zweistufige Anmeldung ist aktiviert.',
      recoveryTitle: 'Deine Wiederherstellungscodes',
      recoveryHelp:
        'Mit jedem Code kannst du dich einmal anmelden, statt mit einem Code aus deiner App, falls du dein Smartphone verlierst. Bewahre sie sicher auf, zum Beispiel in einem Passwort-Manager: Sie werden nur jetzt angezeigt.',
      copy: 'Codes kopieren',
      copied: 'Die Codes wurden kopiert.',
      copyFailed: 'Die Codes konnten nicht kopiert werden: Markiere sie und kopiere sie manuell.',
      saved: 'Ich habe sie gespeichert',
      codesLeft: (n: number) =>
        n === 1 ? '1 Wiederherstellungscode übrig' : `${n} Wiederherstellungscodes übrig`,
      newCodes: 'Neue Wiederherstellungscodes',
      newCodesTitle: 'Neue Wiederherstellungscodes erstellen?',
      newCodesText: 'Die neuen Codes machen die bisherigen ungültig.',
      making: 'Wird erstellt…',
      turnOff: 'Deaktivieren',
      turnOffTitle: 'Zweistufige Anmeldung deaktivieren?',
      turnOffText: 'Du meldest dich dann nur mit deinem Passwort an, hier und in Jellyfin-Apps.',
      turningOff: 'Wird deaktiviert…',
      turnedOff: 'Die zweistufige Anmeldung ist deaktiviert.',
      confirmWith: 'Bestätigen mit',
      withCode: 'Einem Code',
      withPassword: 'Meinem Passwort',
      codeOrRecovery: 'Code aus der App oder Wiederherstellungscode',
      password: 'Passwort',
    },
    tracking: {
      title: 'Tracking',
      description:
        'Verbinde die Dienste, die festhalten, was du schaust und hörst. Polyfin teilt jedem verbundenen Dienst die Filme und Folgen mit, die du in deinen Jellyfin-Apps schaust, oder die Songs, die du abspielst.',
      loading: 'Tracking-Dienste werden geladen…',
      status: {
        connected: 'Verbunden',
        notConnected: 'Nicht verbunden',
        waiting: 'Warten auf den Code',
        waitingSignIn: 'Warten auf dich',
        reconnect: 'Erneute Verbindung nötig',
        unreachable: 'Wird erneut versucht',
        appRefused: 'App abgelehnt',
      },
      /** To an administrator: the services the server has no app for, which members do not see. */
      notSetUp: (names: string, count: number) =>
        count === 1
          ? `${names} ist auf diesem Server noch nicht eingerichtet: Füge die App in den Einstellungen hinzu, um den Dienst hier zu verbinden.`
          : `${names} sind auf diesem Server noch nicht eingerichtet: Füge ihre Apps in den Einstellungen hinzu, um sie hier zu verbinden.`,
      openSettings: 'Einstellungen › Tracking öffnen',
      setUpApp: (name: string) => `${name}-App einrichten`,
      codeIntro: (name: string) =>
        `Verbinde dein ${name}-Konto: Polyfin gibt dir einen Code, den du auf der ${name}-Website eingibst.`,
      keyIntro: (name: string) => `Verbinde dein ${name}-Konto mit deinem ${name}-API-Schlüssel.`,
      signInIntro: (name: string) =>
        `Verbinde dein ${name}-Konto: Melde dich auf der ${name}-Website an und erlaube Polyfin, die Songs zu scrobbeln, die du abspielst.`,
      tokenIntro: (name: string) =>
        `Verbinde dein ${name}-Konto mit deinem ${name}-Benutzertoken, damit die Songs, die du abspielst, gescrobbelt werden.`,
      keyLabel: (name: string) => `${name}-API-Schlüssel`,
      tokenLabel: (name: string) => `${name}-Benutzertoken`,
      savedKeyHelp:
        'Nur du kannst ihn anzeigen. Um einen anderen Schlüssel zu verwenden, trenne die Verbindung und verbinde dann erneut.',
      keyHelp: {
        mdblist: 'Du findest ihn auf mdblist.com unter Preferences, im Bereich API key.',
        publicmetadb: 'Du findest ihn in deinem PublicMetaDB-Konto.',
        listenbrainz:
          'Du findest ihn auf listenbrainz.org in deinen Einstellungen, unter User token.',
      },
      connect: 'Verbinden',
      connecting: 'Wird verbunden…',
      checking: 'Schlüssel wird geprüft…',
      reconnect: 'Erneut verbinden',
      newCode: 'Neuen Code anfordern',
      signInAgain: 'Neu starten',
      enterCode: (site: string) => `Öffne ${site}, melde dich an und gib diesen Code ein:`,
      codeLabel: 'Einzugebender Code',
      openSite: (site: string) => `${site} öffnen`,
      waiting: 'Diese Seite aktualisiert sich von selbst, sobald du ihn eingegeben hast.',
      expires: (when: string) => `Der Code läuft ${when} ab.`,
      codeEnded:
        'Der Code ist abgelaufen oder wurde abgelehnt, bevor er eingegeben wurde. Fordere einen neuen Code an, um es erneut zu versuchen.',
      signInStep: (site: string) =>
        `Öffne ${site}, melde dich bei Bedarf an und erlaube Polyfin, dein Konto zu verwenden.`,
      signInWaiting: 'Diese Seite aktualisiert sich von selbst, sobald du es erlaubt hast.',
      signInExpires: (when: string) => `Diese Anfrage läuft ${when} ab.`,
      signInEnded:
        'Polyfin wurde nicht rechtzeitig erlaubt oder wurde abgelehnt. Starte neu, um es noch einmal zu versuchen.',
      pinIntro: (name: string) =>
        `Verbinde deine ${name}-Listen: Erlaube Polyfin auf der ${name}-Website und füge dann hier den Code ein, der dir angezeigt wird.`,
      redirectIntro: (name: string) =>
        `Verbinde deine ${name}-Liste: Erlaube Polyfin auf der ${name}-Website, die dich danach hierher zurückbringt.`,
      pinStep: (site: string) =>
        `Öffne ${site}, melde dich bei Bedarf an, erlaube Polyfin und kopiere dann den angezeigten Code hierher.`,
      redirectStep: (site: string) =>
        `Öffne ${site}, melde dich bei Bedarf an und erlaube Polyfin: Danach wirst du hierher zurückgebracht.`,
      codeField: (name: string) => `${name}-Code`,
      codeFieldHelp: (name: string) =>
        `Der Code, den ${name} anzeigt, sobald du Polyfin erlaubt hast.`,
      addressField: 'Adresse oder Code',
      addressFieldHelp: (name: string) =>
        `Falls dein Browser die Seite, an die ${name} ihn weitergeleitet hat, nicht öffnen konnte, kopiere die Adresse dieser Seite aus der Adressleiste hierher.`,
      pasteEnded:
        'Diese Anfrage ist abgelaufen, bevor Polyfin erlaubt wurde. Starte neu, um es noch einmal zu versuchen.',
      invalidCode: (name: string) =>
        `${name} hat diesen Code nicht akzeptiert, oder er gehört zu einer früheren Anfrage. Starte neu, um einen neuen zu erhalten.`,
      tokenExpires: (date: string) => `, bis ${date}`,
      returning: (name: string) => `Dein ${name}-Konto wird verbunden…`,
      connectedAs: 'Verbunden als ',
      connectedWithKey: 'Mit deinem API-Schlüssel verbunden',
      connected: 'Verbunden',
      connectedOn: (date: string) => ` am ${date}`,
      lastSent: ', zuletzt gesendet ',
      nothingSent: ', noch nichts gesendet',
      connectedToast: (name: string) => `${name} verbunden.`,
      disconnectedToast: (name: string) => `${name} getrennt.`,
      problemReconnect: (name: string) =>
        `${name} akzeptiert diese Verbindung nicht mehr, daher wird nichts mehr gesendet. Verbinde erneut, um wieder zu senden, was du schaust.`,
      problemUnreachable: (name: string) =>
        `${name} war in letzter Zeit nicht erreichbar. Polyfin versucht es weiter und sendet, was du geschaut hast, sobald der Dienst antwortet.`,
      disconnect: 'Trennen',
      disconnectTitle: (name: string) => `${name} trennen?`,
      disconnectBody: (name: string) =>
        `Polyfin teilt dem Dienst nicht mehr mit, was du schaust. Was bereits übertragen wurde, bleibt bei ${name}.`,
      invalidKey: (name: string) =>
        `${name} hat diesen Schlüssel nicht akzeptiert. Kopiere ihn erneut aus deinem ${name}-Konto.`,
      invalidToken: (name: string) =>
        `${name} hat dieses Token nicht akzeptiert. Kopiere es erneut aus deinen ${name}-Einstellungen.`,
      serviceUnreachable: (name: string) =>
        `${name} war nicht erreichbar. Versuche es in ein paar Minuten erneut.`,
      notAvailable: (name: string) =>
        `${name} ist auf diesem Server nicht eingerichtet: Ein Administrator muss zuerst die ${name}-App hinzufügen.`,
      appRefused: (name: string) =>
        `${name} hat die App dieses Servers abgelehnt. Ein Administrator muss ihre Zugangsdaten unter Einstellungen › Tracking prüfen.`,
      traktCodeEnded:
        'Der Code ist abgelaufen, oder Trakt hat ihn abgelehnt. Falls Trakt deine Anmeldung abgelehnt hat, prüfe zweierlei: Ein Administrator hat deinen Trakt-Benutzernamen unter Members zur Trakt-App dieses Servers hinzugefügt; und bei einem kostenlosen Trakt-Konto ist keine andere App verbunden, da Trakt nur eine erlaubt (trenne sie auf Trakt unter Settings › Connected apps oder nutze Trakt VIP). Fordere dann einen neuen Code an.',
      traktAppRefused:
        'Trakt hat diese Anmeldung abgelehnt. Prüfe, ob ein Administrator deinen Trakt-Benutzernamen unter Members zur Trakt-App dieses Servers hinzugefügt hat und ob mit deinem kostenlosen Trakt-Konto keine andere App verbunden ist, da Trakt nur eine erlaubt. Andernfalls muss ein Administrator die Zugangsdaten der App unter Einstellungen › Tracking prüfen.',
      history: {
        toggle: (name: string) => `Meinen ${name}-Verlauf importieren`,
        toggleHelp: (name: string, every: string) =>
          `Markiert in Polyfin als gesehen, was du auf ${name} geschaut hast, und übernimmt, wo du aufgehört hast, damit „Weiterschauen“ und „Als Nächstes“ übereinstimmen. Wird ${every} importiert; nichts wird an ${name} zurückgesendet.`,
        listsToggle: (name: string) => `Meine ${name}-Listen importieren`,
        listsToggleHelp: (name: string, every: string) =>
          `Markiert in Polyfin die Folgen als gesehen, die deine ${name}-Listen als geschaut zählen: bis zum Fortschritt des jeweiligen Eintrags bei Watching, On hold und Dropped, alle bei Completed. Wird ${every} importiert; es wird nur hinzugefügt.`,
        listCounts: (played: number, unmapped: number) =>
          `${played === 1 ? '1 Titel' : `${played} Titel`} als gesehen markiert, ${unmapped === 1 ? '1 Titel' : `${unmapped} Titel`} nicht in Polyfin gefunden.`,
        importNow: 'Jetzt importieren',
        importing: 'Wird importiert…',
        importingStatus: 'Dein Verlauf wird importiert…',
        never: 'Noch nicht importiert.',
        lastImport: 'Letzter Import',
        colon: ': ',
        nextImport: 'Nächster Import',
        counts: (played: number, resumed: number, unmapped: number) =>
          `${played === 1 ? '1 Titel' : `${played} Titel`} als gesehen markiert, ${resumed === 1 ? '1 Fortsetzungspunkt' : `${resumed} Fortsetzungspunkte`}, ${unmapped === 1 ? '1 Titel' : `${unmapped} Titel`} nicht in Polyfin gefunden.`,
        problem: {
          reconnect: (name: string) =>
            `${name} hat die Verbindung beim letzten Import abgelehnt. Verbinde dich erneut, um deinen Verlauf zu importieren.`,
          unreachable: (name: string) =>
            `${name} konnte beim letzten Import nicht vollständig gelesen werden. Was gelesen wurde, wurde importiert; der nächste Import versucht es erneut.`,
          rate_limited: (name: string) =>
            `${name} hat Polyfin beim letzten Import gebeten zu warten. Was gelesen wurde, wurde importiert; der nächste Import versucht es erneut.`,
        },
        watchlist: {
          lists: {
            trakt: 'Watchlist',
            mdblist: 'Watchlist',
            simkl: 'Plan-to-Watch-Liste',
            anilist: 'Plan-to-Watch-Liste',
            myanimelist: 'Plan-to-Watch-Liste',
            publicmetadb: 'Watchlist',
          },
          toggle: (name: string, list: string) => `Meine ${name}-${list} importieren`,
          toggleHelp: (name: string, list: string) =>
            `Übernimmt bei jedem Import die Filme und Serien deiner ${name}-${list} in die Wiedergabeliste „Merkliste“ deiner Jellyfin-Apps, eine Serie als ihre ausgestrahlten Folgen. Nur was du noch nicht gesehen hast, wird hinzugefügt. Was du begonnen hast, bleibt. Ein Titel, den ${name} nicht mehr aufführt, verschwindet daraus, außer du hast ihn begonnen oder selbst hinzugefügt. Nichts wird an ${name} zurückgesendet.`,
          syncToggle: (name: string, list: string) => `Meine ${name}-${list} synchronisieren`,
          syncHelp: (name: string, list: string) =>
            `Übernimmt bei jedem Import die Filme und Serien deiner ${name}-${list} in die Wiedergabeliste „Merkliste“ deiner Jellyfin-Apps, eine Serie als ihre ausgestrahlten Folgen. Ab dem Einschalten werden Filme und Serien, die du selbst zur Merkliste hinzufügst oder daraus entfernst, an sie gesendet. Eine Serie verschwindet dort erst, wenn keine ihrer Folgen mehr übrig ist. Einträge verschieben, einen Titel ansehen oder die Wiedergabeliste löschen ändert dort nichts.`,
          simklNote:
            'Ein Titel, den Simkl als laufend, abgeschlossen, pausiert oder abgebrochen führt, bleibt, wie er ist.',
          full: (name: string) =>
            `${name} hat den zuletzt gesendeten Titel abgelehnt: Deine ${name}-Watchlist ist voll. Schaffe dort Platz; dieser Hinweis verschwindet, sobald eine Änderung durchgeht.`,
          counts: (added: number, unmapped: number) =>
            `${added} zur Merkliste hinzugefügt, ${unmapped === 1 ? '1 Titel' : `${unmapped} Titel`} nicht in Polyfin gefunden.`,
          added: (added: number) => `${added} zur Merkliste hinzugefügt.`,
        },
        ratings: {
          toggle: 'Meine Bewertungen synchronisieren',
          toggleHelp: (name: string) =>
            `Sendet die Bewertungen, die du Filmen und Serien gibst, als deine Bewertungen an ${name} und überträgt bei jedem Import deine ${name}-Bewertungen auf deine unbewerteten Titel. Eine Serie, die ${name} in mehrere Einträge aufteilt, wird übersprungen.`,
          counts: (rated: number, skipped: number) =>
            `${rated === 1 ? '1 Titel' : `${rated} Titel`} bewertet, ${skipped === 1 ? '1 Bewertung' : `${skipped} Bewertungen`} übersprungen.`,
        },
      },
    },
  },
  shareLinks: {
    share: 'Titel teilen',
    off: 'Du kannst derzeit keine Freigabelinks erstellen: Ein Administrator hat sie für diesen Server oder für dein Konto deaktiviert. Noch aktive Links werden in der Zwischenzeit nicht abgespielt.',
    empty: 'Kein Freigabelink',
    emptyHelp:
      '„Titel teilen“ gibt einen Film oder eine Folge über einen Link frei. Im Web-Player bietet auch die Seite eines Films oder einer Folge „Teilen“ an.',
    userEmpty: 'Dieser Benutzer hat keinen Freigabelink.',
    expiresLabel: 'Läuft ab',
    expiredLabel: 'Abgelaufen',
    revokedLabel: 'Widerrufen',
    plays: (count: number) => (count === 1 ? '1 Wiedergabe' : `${count} Wiedergaben`),
    viewers: (count: number) =>
      count === 1 ? '1 Zuschauer gleichzeitig' : `${count} Zuschauer gleichzeitig`,
    states: { active: 'Aktiv', expired: 'Abgelaufen', revoked: 'Widerrufen' },
    revoke: 'Widerrufen',
    revokeLabel: (title: string) => `Link zu ${title} widerrufen`,
    revokeTitle: 'Diesen Freigabelink widerrufen?',
    revokeConfirm:
      'Der Link funktioniert sofort nicht mehr, und wer gerade darüber schaut, wird innerhalb von Sekunden gestoppt.',
    revoking: 'Wird widerrufen…',
    revoked: 'Der Freigabelink wurde widerrufen.',
    search: 'Deine Bibliotheken durchsuchen',
    searchHelp: 'Einen Film oder eine Serie, um eine ihrer Folgen auszuwählen.',
    searchButton: 'Suchen',
    searching: 'Wird gesucht…',
    noTitles: 'Kein Film und keine Serie gefunden.',
    titlesFound: (term: string) => `Gefundene Titel für ${term}`,
    pickTitle: (name: string, details: string) => `${name} teilen, ${details}`,
    episodesOf: (series: string) => `Folgen von ${series}`,
    noEpisodes: 'Diese Serie hat keine Folge, die du teilen kannst.',
    back: 'Zurück zu den Ergebnissen',
    chosen: 'Titel',
    change: 'Ändern',
    expires: 'Läuft ab nach',
    expiresHelp: 'Danach kann niemand den Link mehr öffnen. Du kannst ihn auch früher widerrufen.',
    after: (hours: number) =>
      hours === 1 ? '1 Stunde' : hours === 24 ? '1 Tag' : `${hours / 24} Tagen`,
    viewersLabel: 'Gleichzeitige Zuschauer',
    viewersHelp:
      'Wie viele Personen gleichzeitig über den Link schauen dürfen. Jede zählt als eine deiner gleichzeitigen Wiedergaben.',
    submit: 'Link erstellen',
    creating: 'Wird erstellt…',
    createdTitle: 'Link erstellt',
    createdNotice: (title: string) =>
      `Jeder mit diesem Link kann ${title} bis zum Ablauf in einem Browser ansehen, ohne Konto. Kopiere ihn jetzt: Er wird nur dieses eine Mal angezeigt.`,
    copy: 'Link kopieren',
    copied: 'Link kopiert.',
    copyFailed: 'Der Link konnte nicht kopiert werden. Markiere ihn und kopiere ihn manuell.',
    done: 'Fertig',
  },
  resetPreferences: {
    button: 'Meine Einstellungen zurücksetzen',
    title: 'Ihre Einstellungen zurücksetzen?',
    help: 'Was Sie selbst gewählt haben, erhält wieder die Standardwerte des Servers:',
    metadataLanguage: 'Metadatensprache: Die des Servers',
    webTheme: 'Theme des Web-Players: Das des Servers, außer Ihr Administrator hat Ihres gewählt',
    audioRegion: 'Audioregion: Keine',
    homeRows: 'Startseitenzeilen: Alle Zeilen werden wieder angezeigt',
    nextUpWithResume: 'Aus Weiterschauen entfernen: lässt „Als Nächstes“ unverändert',
    onNowFavoritesOnly:
      'Nur Lieblingssender: aus, „Gerade läuft“ zeigt alle Sender, Ihre Lieblingssender zuerst',
    trackChoices: 'Spurauswahl: für alle Serien und Filme vergessen',
    appPreferences:
      'Die Einstellungen, die Jellyfin-Apps in Ihrem Konto gespeichert haben: Audio- und Untertitelsprachen und -modus, Startbildschirm- und Anzeigeeinstellungen',
    browserSettings:
      'Die Einstellungen des Web-Players, die jeder Browser speichert, etwa sein Anzeige-Theme, sein benutzerdefiniertes CSS, sein Bildschirmschoner und seine Hintergründe: vergessen, sobald der Web-Player dort das nächste Mal lädt',
    kept: 'Was Sie angesehen haben, Ihre Favoriten, Fortsetzungspunkte, Verbindungen und Importe bleiben.',
    confirm: 'Zurücksetzen',
    resetting: 'Wird zurückgesetzt…',
    done: 'Ihre Einstellungen wurden zurückgesetzt.',
  },
  importTitles: {
    notFound: (count: number) =>
      count === 1 ? '1 Titel nicht gefunden' : `${count} Titel nicht gefunden`,
    linkedCount: (count: number) =>
      count === 1 ? '1 Titel verknüpft' : `${count} Titel verknüpft`,
    title: (source: string) => `Nicht gefundene Titel: ${source}`,
    help: 'Verknüpfe einen davon mit seinem Titel auf IMDb oder TMDB: Was er importieren würde, wird sofort hinzugefügt, und bei jedem späteren Import erneut.',
    none: 'In dieser Liste ist kein Titel mehr.',
    trackerReasons: {
      not_found: 'Nicht in Polyfin',
      not_mapped: 'Von Polyfin nicht erkannt',
    },
    morePlaces: (count: number) => `und ${count} weitere`,
    fieldLabel: (title: string) => `${title} verknüpfen mit`,
    fieldHint: 'Eine IMDb- oder TMDB-ID, oder die Adresse des Titels auf IMDb oder TMDB',
    placeholder: 'tt1234567, tmdb:123…',
    link: 'Verknüpfen',
    linkedTo: (title: string, by: string | null) =>
      by === null ? `Verknüpft mit ${title}.` : `Von ${by} verknüpft mit ${title}.`,
    marksStay:
      'Das Entfernen der Verknüpfung beendet sie bei späteren Importen. Bereits gesetzte Markierungen bleiben.',
    unlink: 'Verknüpfung entfernen',
    linked: (title: string, target: string) => `${title} ist mit ${target} verknüpft.`,
    unlinked: (title: string) =>
      `Die Verknüpfung von ${title} ist entfernt. Bereits gesetzte Markierungen bleiben.`,
    errors: {
      invalid_target:
        'Gib eine IMDb-ID (tt…), eine TMDB-ID oder die Adresse eines Titels auf IMDb oder TMDB ein.',
      kind_mismatch:
        'Dieser Titel ist von anderer Art: Verknüpfe einen Film mit einem Film und eine Serie oder eine Folge mit einer Serie.',
      target_not_found: 'Kein Titel hat diese TMDB-ID.',
    },
    sectionTitle: 'Nicht gefundene Titel',
    sectionHelp:
      'Die Titel, die die Importe dieses Benutzers nicht gefunden haben, nach Import. Verknüpfe einen mit seinem Titel auf IMDb oder TMDB: Das gilt sofort und bei späteren Importen erneut.',
    sectionNone: 'Die Importe haben jeden Titel gefunden.',
  },
}

export default account
