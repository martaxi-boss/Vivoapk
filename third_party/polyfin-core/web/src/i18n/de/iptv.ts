import type en from '../en/iptv'

const iptv: typeof en = {
  iptv: {
    address: 'Adresse',
    lastFetch: 'Letzter Download',
    nextFetch: 'Nächster Download',
    never: 'Nie',
    errors: {
      unreachable:
        'Der letzte Download ist fehlgeschlagen: Der Server war nicht erreichbar. Die bisherigen Kanäle bleiben erhalten.',
      private_network:
        'Der letzte Download ist fehlgeschlagen: Diese Adresse liegt in einem lokalen Netzwerk. Nur Administratoren können solche Adressen verwenden.',
      too_large:
        'Der letzte Download ist fehlgeschlagen: Die Liste ist zu groß. Die bisherigen Kanäle bleiben erhalten.',
      malformed:
        'Der letzte Download ist fehlgeschlagen: Der Server hat keine Kanalliste zurückgegeben oder die Anmeldung abgelehnt. Die bisherigen Kanäle bleiben erhalten.',
      rate_limited:
        'Der letzte Download ist fehlgeschlagen: Der Server hat Polyfin gebeten, langsamer zu werden. In einigen Minuten wird es erneut versucht; die bisherigen Kanäle bleiben erhalten.',
      file_unreadable:
        'Der letzte Download ist fehlgeschlagen: Die Datei ist weg, oder Polyfin kann sie nicht mehr lesen. Die bisherigen Kanäle bleiben erhalten.',
      file_refused:
        'Der letzte Download ist fehlgeschlagen: Nur Administratoren können eine Datei des Servers verwenden. Die bisherigen Kanäle bleiben erhalten.',
    } as Record<string, string>,
  },
  lineup: {
    open: 'Quelle öffnen',
    description:
      'Was diese Quelle importiert und wie Jellyfin-Apps es anzeigen: ihre Live-TV-Kanäle mit Reihenfolge, Namen und Fernsehprogramm sowie ihre Filme und Serien.',
    backMine: 'Zurück zu meinen Quellen',
    notFoundTitle: 'Quelle nicht gefunden',
    reset: 'Zurücksetzen',
    unmappedNotice: (count: string) => `${count} Kanäle haben kein Fernsehprogramm.`,
    openMapping: 'Zuordnung öffnen',
    archivedNotice: (count: number, formatted: string) =>
      count === 1
        ? 'Ein Kanal behält seine vergangenen Sendungen: Jellyfin-Apps spielen sie über Replay ab.'
        : `${formatted} Kanäle behalten ihre vergangenen Sendungen: Jellyfin-Apps spielen sie über Replay ab.`,
    openArchived: 'Anzeigen',
    channelsEmpty: 'Noch keine Kanäle',
    channelsEmptyHelp:
      'Die Liste wurde nicht heruntergeladen, oder es wird nichts importiert. Lade sie über die Kopfzeile erneut herunter oder ändere, was importiert werden soll.',
    guidesNoneHelp: 'Gib unten die Adresse eines XMLTV-Fernsehprogramms ein und speichere dann.',
    dragHandle: (name: string) => `${name} verschieben`,
    guideErrors: {
      unreachable:
        'Der letzte Abruf ist fehlgeschlagen: Das Fernsehprogramm konnte nicht heruntergeladen werden. Prüfe die Adresse und versuche es erneut.',
      private_network:
        'Der letzte Abruf ist fehlgeschlagen: Dieses Fernsehprogramm liegt unter einer lokalen Netzwerkadresse. Nur Administratoren können solche Adressen verwenden.',
      too_large: 'Der letzte Abruf ist fehlgeschlagen: Das Fernsehprogramm ist größer als 300 MB.',
      malformed: 'Der letzte Abruf ist fehlgeschlagen: Diese Datei ist kein XMLTV-Fernsehprogramm.',
      channels_unreachable:
        'Der letzte Abruf ist fehlgeschlagen: Das Add-on hat die Kanäle dieses Katalogs nicht aufgelistet. Versuche es später erneut.',
      rate_limited:
        'Der letzte Abruf ist fehlgeschlagen: Der Server hat Polyfin gebeten, langsamer zu werden. In einigen Minuten wird es erneut versucht.',
      file_unreadable:
        'Der letzte Abruf ist fehlgeschlagen: Die Datei ist weg, oder Polyfin kann sie nicht mehr lesen.',
      file_refused:
        'Der letzte Abruf ist fehlgeschlagen: Nur Administratoren können eine Datei des Servers verwenden.',
      empty:
        'Der letzte Abruf ist fehlgeschlagen: Das Fernsehprogramm enthielt keine Sendungen. Das zuletzt heruntergeladene Fernsehprogramm bleibt erhalten.',
    } as Record<string, string>,
    sectionsLabel: 'Abschnitte',
    sections: {
      summary: 'Zusammenfassung',
      options: 'Importoptionen',
      categories: 'Kategorien',
      channels: 'Kanäle',
      guides: 'Fernsehprogramme',
      mapping: 'Programmzuordnung',
    },
    close: 'Schließen',
    pager: {
      label: 'Seiten',
      labelEnd: 'Seiten, unter der Liste',
      range: (from: string, to: string, total: string) => `${from}–${to} von ${total}`,
      previous: 'Zurück',
      next: 'Weiter',
    },
    summary: {
      categories: 'Aktive Kategorien',
      shown: 'Angezeigte Kanäle',
      mappedOf: (mapped: string, total: string) => `${mapped} von ${total} mit Fernsehprogramm`,
      shownOf: (shown: string, total: string) => `${shown} von ${total} angezeigt`,
      mapped: 'Mit Fernsehprogramm',
      entries: 'Live-Einträge',
      listTitle: 'Listen',
      refreshHelp:
        'Lädt die Listen erneut herunter (die Live-Liste sowie die Film- und Serienlisten, wenn sie importiert werden) und aktualisiert dann die Senderliste, die Programmzuordnung und die Bibliotheken. Deine Änderungen bleiben für jeden Kanal erhalten, der noch in der Liste ist.',
      refresh: 'Erneut herunterladen',
      refreshing: 'Wird heruntergeladen…',
      refreshed: 'Die Listen wurden erneut heruntergeladen und die Quelle aktualisiert.',
      vodTitle: 'Filme und Serien',
      movies: 'Importierte Filme',
      series: 'Importierte Serien',
      episodes: 'Bekannte Folgen',
      vodShort: (movies: string, series: string) =>
        `${movies} Filme und ${series} Serien importiert`,
      lastAttempt: 'Letzter Versuch',
      allChannels: (count: string) => `Alle ${count} Kanäle`,
      hidden: 'Ausgeblendet',
      noGuide: 'Ohne Fernsehprogramm',
    },
    descriptions: {
      title: 'Beschreibungen aus den Metadaten',
      counts: (described: string, titles: string, notFound: string, noId: string) =>
        `${described} von ${titles} Titeln mit TMDB- oder IMDb-ID beschrieben, ${notFound} von den Metadaten-Add-ons nicht gefunden, ${noId} ohne ID`,
      failing: (count: number, figure: string) =>
        count === 1
          ? '1 Titel ist fehlgeschlagen: Er wird bei einer späteren Beschreibung erneut versucht, sobald seine Wartezeit abgelaufen ist.'
          : `${figure} Titel sind fehlgeschlagen: Sie werden bei einer späteren Beschreibung erneut versucht, sobald ihre Wartezeit abgelaufen ist.`,
      start: 'Titel jetzt beschreiben',
      stop: 'Beschreiben beenden',
      started: 'Die Titel werden im Hintergrund beschrieben.',
      ended: 'Das Beschreiben der Titel ist beendet.',
      memberHelp:
        'Titel werden mit den Metadaten-Add-ons beschrieben, sobald sie geöffnet werden. Nur Administratoren beschreiben Titel im Hintergrund.',
      help: 'Beschreibt im Hintergrund mit den Metadaten-Add-ons die Titel, deren TMDB- oder IMDb-ID die Liste des Anbieters angibt und die noch nicht beschrieben sind, wie es ihr Öffnen täte. Ein Titel, den die Add-ons nicht finden, behält den Namen des Anbieters.',
      nothingWaiting:
        'Jeder Titel mit TMDB- oder IMDb-ID ist beschrieben oder wartet auf den nächsten Versuch.',
      enrichmentOff:
        'Titel werden nicht mit den Metadaten-Add-ons beschrieben: Schalte es unter Importoptionen ein.',
      confirmTitle: (count: number, figure: string) =>
        count === 1
          ? '1 Titel mit den Metadaten-Add-ons beschreiben?'
          : `${figure} Titel mit den Metadaten-Add-ons beschreiben?`,
      confirmBody: (pace: string, span: string, named: boolean) =>
        `Ein Titel alle ${pace} Sekunden: etwa ${span} bei diesem Tempo.` +
        (named ? ' Gefundene Titel tragen in allen Apps den Namen des Add-ons.' : ''),
      queued: 'Wartet darauf, die Titel zu beschreiben',
      running: (done: string, titles: string) => `Titel werden beschrieben: ${done} von ${titles}`,
      progress: 'Fortschritt der Beschreibungen',
      stopped: (done: string, titles: string) => `Beendet bei ${done} von ${titles}`,
      failed: 'Die Titel konnten nicht beschrieben werden',
    },
    tuner: {
      title: 'Tuner',
      help: 'Der Tuner spielt so viele Kanäle gleichzeitig ab, wie er Tuner hat. Mehrere Zuschauer desselben Kanals teilen sich einen Tuner; eine Aufnahme übernimmt den Tuner eines Kanals, der nur angesehen wird.',
      model: 'Modell',
      device: 'Geräte-ID',
      tuners: 'Tuner',
      tunersHelp: 'Gleichzeitig abgespielte Kanäle',
      favoritesSaved: (on: boolean): string =>
        on
          ? 'Nur die Lieblingskanäle des Tuners werden behalten.'
          : 'Alle Kanäle des Tuners werden behalten.',
      scan: 'Nach Kanälen suchen',
      scanHelp:
        'Der Tuner durchsucht seine Frequenzen erneut nach Kanälen. Das dauert einige Minuten und belegt seine Tuner; nach Ende des Scans werden seine Kanäle neu eingelesen.',
      scanning: 'Wird gescannt…',
      scanStarted: 'Der Tuner hat mit der Kanalsuche begonnen.',
      scanDone: 'Der Scan ist beendet und die Kanäle des Tuners wurden neu eingelesen.',
      scanProgress: 'Scan-Fortschritt',
      scanFound: (progress: string, found: string) =>
        `${progress} % gescannt, ${found} Kanäle gefunden`,
      unreachable: 'Der Tuner hat beim Öffnen eines Kanals nicht geantwortet.',
      failed: 'Der Tuner konnte einen Kanal nicht abspielen.',
    },
    options: {
      title: 'Importoptionen',
      help: 'Beim Speichern werden die Senderliste und die Bibliotheken aus den bereits heruntergeladenen Listen neu aufgebaut; nur ein gerade aktivierter Titeltyp wird heruntergeladen. Namen, Reihenfolge, Verschiebungen, Nummern, aktivierte Kanäle und Zuordnungen zum Fernsehprogramm bleiben für jeden noch vorhandenen Kanal erhalten.',
      categoriesMode: 'Kategorien',
      categoriesModeHelp:
        'Die Gruppen des Anbieters oder eine Kategorie pro Land, das in den Namen gefunden wird.',
      categoriesOriginal: 'Wie der Anbieter sie gruppiert',
      categoriesCountry: 'Eine pro Land',
      channelsMode: 'Kanäle',
      channelsModeHelp:
        'Beim Zusammenführen werden gleichnamige Einträge einer Kategorie (etwa FHD, HD und SD) zu einem Kanal mit mehreren Streams, der beste zuerst.',
      channelsOriginal: 'Einer pro Eintrag',
      channelsMerged: 'Qualitätsvarianten zusammenführen',
      numbering: 'Nummerierung',
      numberingHelp: 'Ein Kanal mit fester Nummer behält sie.',
      numberingProvider: 'Nummern des Anbieters',
      numberingSequential: 'In Reihenfolge der Senderliste',
      newChannels: 'Neue Kanäle aktivieren',
      newChannelsHelp:
        'Kanäle, die beim erneuten Herunterladen der Liste hinzukommen, werden aktiviert. Wenn aus, kommen sie deaktiviert an, damit du sie prüfen kannst.',
      save: 'Speichern und neu aufbauen',
      saving: 'Wird neu aufgebaut…',
      saved: 'Optionen gespeichert. Die Quelle wurde neu aufgebaut.',
    },
    content: {
      title: 'Was importiert wird',
      help: 'Wähle, was diese Quelle in die Jellyfin-Apps bringt. Du kannst es später auf der Seite der Quelle ändern.',
      liveTv: 'Live-TV-Kanäle',
      liveTvHelp: 'Die Live-Kanäle mit ihren Kategorien, Nummern und Fernsehprogrammen.',
      movies: 'Filme',
      moviesHelp: 'Die Filme auf Abruf des Anbieters, in Filmbibliotheken.',
      series: 'Serien',
      seriesHelp: 'Die Serien auf Abruf des Anbieters, mit ihren Staffeln und Folgen.',
      none: 'Wähle mindestens eines aus.',
      liveTitle: 'Live-TV',
      vodTitle: 'Filme und Serien',
      liveOffWarning:
        'Das Deaktivieren von Live-TV entfernt dessen Bibliothek und Fernsehprogramme (du müsstest die Fernsehprogramme erneut hinzufügen). Kategorien, Kanäle und deine Änderungen bleiben erhalten, falls du es wieder aktivierst.',
      liveOff: 'Live-TV-Kanäle werden aus dieser Quelle nicht importiert.',
      liveOffAction: 'In den Importoptionen ändern',
      notImported: 'Nicht importiert',
    },
    vod: {
      libraries: 'Bibliotheken',
      librariesHelp:
        'Eine Bibliothek „Filme“ und eine Bibliothek „Serien“, wobei die Kategorie jedes Titels zu seinem Genre wird; oder eine Bibliothek pro Anbieterkategorie. Bei vielen Kategorien ergibt das viele Bibliotheken: Du wählst, welche die Jellyfin-Apps unter „Bibliotheken“ anzeigen.',
      librariesType: 'Eine pro Typ: Filme, Serien',
      librariesCategory: 'Eine pro Anbieterkategorie',
      enrichment: 'Titel mit den Metadaten-Add-ons beschreiben',
      enrichmentHelp:
        'Hat ein Film oder eine Serie eine TMDB- oder IMDb-ID, fragt das Öffnen beim Metadaten-Add-on des Servers Beschreibung, Bildmaterial und Altersfreigabe ab: eine Anfrage pro Titel beim ersten Öffnen, danach gespeichert. Wenn aus, zeigen Titel nur, was der Anbieter liefert, ohne Altersfreigabe, sodass Benutzer, die Titel ohne Altersfreigabe sperren, sie nicht sehen.',
      metadataNames: 'Titel nach den Metadaten-Add-ons benennen',
      metadataNamesHelp:
        'Nach dem Öffnen erhält ein Film oder eine Serie, die das Metadaten-Add-on beschreibt, dessen Namen und die Folgen dessen Titel; die Suche findet den Titel unter beiden Namen. Noch nicht geöffnete Titel behalten den Namen des Anbieters, Listen mischen also beide, bis die Titel geöffnet wurden. Ein mit Metadaten bearbeiten gesetzter Name hat weiterhin Vorrang. Wenn aus, erscheinen wieder die Namen des Anbieters, und die gelernten Namen bleiben für das erneute Einschalten erhalten. Wirkt nur, solange Titel mit den Metadaten-Add-ons beschrieben werden.',
      describeAfterDownload: 'Neue Titel nach jedem Download beschreiben',
      describeAfterDownloadHelp:
        'Nach jedem Download werden die neuen Titel, oder die mit geänderter TMDB- oder IMDb-ID, im Hintergrund mit den Metadaten-Add-ons beschrieben, einer alle 2 Sekunden, und tragen deren Namen, solange Titel nach den Metadaten-Add-ons benennen an ist. Beim ersten Mal sind das alle noch nicht beschriebenen Titel, was bei einer großen Liste Stunden dauert. Titel ohne ID in der Liste des Anbieters bleiben, wie sie sind. Funktioniert nur, solange Titel mit den Metadaten-Add-ons beschrieben werden.',
      titleVersions: 'Kopien eines Titels als Versionen zusammenfassen',
      titleVersionsHelp:
        'Ein Film oder eine Serie, die der Anbieter mehrmals mit derselben TMDB-ID listet, wird ein Titel, dessen Versionen die Dateien der einzelnen Kopien sind, benannt nach Qualität und Kategorie. Die Folgen einer Serie werden nach Staffel- und Folgennummer zugeordnet; eine Folge, die nur eine Kopie hat, bleibt erhalten. Das Öffnen eines solchen Titels fragt beim Anbieter die Angaben jeder Kopie ab, etwa eine Anfrage pro Sekunde. Was Benutzer mit jeder Kopie getan haben (gesehen, Fortsetzungspunkt, Favorit, Bewertung), geht auf den Titel über. Wenn aus, sind die Kopien wieder eigene Titel, jede mit ihren eigenen Daten, und die der Gruppe bleiben beim Titel der ersten Kopie. Eine Kopie mit falscher TMDB-ID kann unter Inhalte › Versionen getrennt gehalten werden.',
    },
    vodExclusions: {
      title: 'Zu importierende Kategorien',
      help: 'Nicht angehakte Kategorien werden nicht importiert. Eine Kategorie, die der Anbieter später hinzufügt, wird importiert.',
      by: 'Anzeigen',
      byMovie: 'Filme',
      bySeries: 'Serien',
      search: 'Kategorien durchsuchen',
      includeAll: 'Alle einschließen',
      excludeAll: 'Alle ausschließen',
      includeListed: 'Angezeigte einschließen',
      excludeListed: 'Angezeigte ausschließen',
      keptInView: (kept: string, total: string) =>
        `In dieser Ansicht werden ${kept} von ${total} Titeln importiert`,
      excludedKeys: (movies: number, series: number) =>
        [
          movies > 0 ? (movies === 1 ? '1 Filmkategorie' : `${movies} Filmkategorien`) : '',
          series > 0 ? (series === 1 ? '1 Serienkategorie' : `${series} Serienkategorien`) : '',
        ]
          .filter(Boolean)
          .join(' und ') + ' ausgelassen',
      titleCount: (count: number) => (count === 1 ? '1 Titel' : `${count} Titel`),
      noCategory: 'Keine Kategorie',
      noMatch: 'Keine Kategorie gefunden.',
      tooMany: 'Es können höchstens 5.000 Kategorien ausgelassen werden.',
    },
    exclusions: {
      title: 'Zu importierende Kategorien',
      help: 'Nicht angehakte Kategorien werden nicht importiert. Gruppen und Länder können beide abgewählt werden: Ein Eintrag in einer davon wird ausgelassen.',
      by: 'Anzeigen',
      byGroup: 'Nach Gruppe',
      byCountry: 'Nach Land',
      search: 'Kategorien durchsuchen',
      includeAll: 'Alle einschließen',
      excludeAll: 'Alle ausschließen',
      includeListed: 'Angezeigte einschließen',
      excludeListed: 'Angezeigte ausschließen',
      keptInView: (kept: string, total: string) =>
        `In dieser Ansicht werden ${kept} von ${total} Einträgen importiert`,
      excludedKeys: (groups: number, countries: number) =>
        [
          groups > 0 ? (groups === 1 ? '1 Gruppe' : `${groups} Gruppen`) : '',
          countries > 0 ? (countries === 1 ? '1 Land' : `${countries} Länder`) : '',
        ]
          .filter(Boolean)
          .join(' und ') + ' ausgelassen',
      channelCount: (count: number) => (count === 1 ? '1 Kanal' : `${count} Kanäle`),
      noGroup: 'Keine Gruppe',
      otherCountries: 'Andere Länder',
      noMatch: 'Keine Kategorie gefunden.',
      tooMany: 'Es können höchstens 5.000 Kategorien ausgelassen werden.',
    },
    categories: {
      title: 'Kategorien',
      help: 'Wird in dieser Reihenfolge in Jellyfin-Apps angezeigt. Ziehe eine Kategorie oder nutze ihre Pfeile, um sie zu verschieben.',
      reorderOff: 'Leere die Suche, um die Reihenfolge zu ändern.',
      search: 'Kategorien durchsuchen',
      enableAll: 'Alle einschalten',
      disableAll: 'Alle ausschalten',
      enableListed: 'Angezeigte einschalten',
      disableListed: 'Angezeigte ausschalten',
      bulkDone: (count: number) =>
        count === 1 ? '1 Kategorie geändert.' : `${count} Kategorien geändert.`,
      empty: 'Noch keine Kategorie: Die Liste wurde noch nicht heruntergeladen.',
      noMatch: 'Keine Kategorie gefunden.',
      createTitle: 'Neue Kategorie',
      createHelp: 'Eine eigene Kategorie, um Kanäle aus beliebigen Kategorien zu sammeln.',
      createLabel: 'Name',
      create: 'Erstellen',
      created: (name: string) => `${name} wurde am Ende der Liste erstellt.`,
      enabledLabel: (name: string) => `${name} anzeigen`,
      custom: 'Eigene',
      providerName: (name: string) => `Name beim Anbieter: ${name}`,
      channelCounts: (enabled: string, total: string) =>
        `${enabled} von ${total} Kanälen eingeschaltet`,
      channels: 'Kanäle',
      channelsLabel: (name: string) => `Kanäle von ${name}`,
      renameLabel: (name: string) => `${name} umbenennen`,
      delete: 'Löschen',
      deleteLabel: (name: string) => `${name} löschen`,
      resetNameLabel: (name: string) => `Namen des Anbieters für ${name} verwenden`,
      deleteConfirm: (name: string) =>
        `${name} löschen? Die Kanäle kehren in ihre Kategorie beim Anbieter zurück.`,
    },
    channels: {
      title: 'Kanäle',
      help: 'Wähle eine Kategorie ohne weitere Filter, um die Reihenfolge ihrer Kanäle zu ändern.',
      reorderHelp:
        'Zieh einen Kanal oder nutze seine Pfeile, um ihn innerhalb seiner Kategorie zu verschieben.',
      search: 'Nach Name oder Programm-ID suchen',
      category: 'Kategorie',
      allCategories: 'Alle Kategorien',
      enabledFilter: 'Ein oder aus',
      shownFilter: 'In Apps',
      mappedFilter: 'Fernsehprogramm',
      archiveFilter: 'Archiv',
      any: 'Alle',
      on: 'Ein',
      off: 'Aus',
      shown: 'Angezeigt',
      hidden: 'Nicht angezeigt',
      hiddenHelp: 'Ein, aber seine Kategorie ist aus oder keiner seiner Streams ist ein.',
      needsDrm: 'Braucht ein DRM',
      needsDrmHelp:
        'Jeder seiner eingeschalteten Streams braucht ein DRM, das Polyfin nicht unterstützt, etwa Widevine.',
      mapped: 'Mit Fernsehprogramm',
      unmapped: 'Ohne Fernsehprogramm',
      archived: 'Mit Archiv',
      notArchived: 'Ohne Archiv',
      archiveDays: (days: number) => (days === 1 ? 'Replay, 1 Tag' : `Replay, ${days} Tage`),
      archiveHelp:
        'So lange bewahrt der Anbieter vergangene Sendungen dieses Kanals auf: Jellyfin-Apps spielen sie über Replay ab.',
      manual: 'Fernsehprogramm manuell festgelegt',
      streamCount: (count: number) => (count === 1 ? '1 Stream' : `${count} Streams`),
      selectPage: 'Diese Seite auswählen',
      select: (name: string) => `${name} auswählen`,
      selected: (count: number) => (count === 1 ? '1 ausgewählt' : `${count} ausgewählt`),
      turnOn: 'Einschalten',
      turnOff: 'Ausschalten',
      clearSelection: 'Auswahl aufheben',
      bulkDone: (count: number) =>
        count === 1 ? '1 Kanal geändert.' : `${count} Kanäle geändert.`,
      noMatch: 'Kein Kanal entspricht diesen Filtern.',
      enabledLabel: (name: string) => `${name} einschalten`,
      edit: 'Bearbeiten',
      editLabel: (name: string) => `${name} bearbeiten`,
    },
    keyword: {
      title: 'Nach Stichwort ändern',
      help: 'Schaltet alle Kanäle ein oder aus, deren Name, Anbietername oder Programm-ID ein Wort enthält, nachdem sie gezählt wurden.',
      label: 'Stichwort',
      hint: 'Mindestens 2 Zeichen, etwa „4K“ oder „Sport“.',
      inCategory: 'Nur in der oben gewählten Kategorie',
      count: 'Zählen',
      counting: 'Wird gezählt…',
      matched: (count: string) => `${count} Kanäle stimmen überein.`,
      turnOn: (count: string) => `${count} einschalten`,
      turnOff: (count: string) => `${count} ausschalten`,
      done: (count: number) => (count === 1 ? '1 Kanal geändert.' : `${count} Kanäle geändert.`),
    },
    editor: {
      title: (name: string) => `${name} bearbeiten`,
      shownInApps: 'In Jellyfin-Apps angezeigt',
      notShownInApps: 'Nicht in Jellyfin-Apps angezeigt',
      needsDrm: 'Seine eingeschalteten Streams brauchen ein DRM, das Polyfin nicht unterstützt.',
      numberNow: (number: string) => `Nummer ${number}`,
      name: 'Name',
      providerValue: (value: string) => `Vom Anbieter: ${value}`,
      resetName: 'Namen des Anbieters verwenden',
      logo: 'Logo-Adresse',
      logoHint: 'Eine https://-Bildadresse.',
      resetLogo: 'Logo des Anbieters verwenden',
      description: 'Beschreibung',
      category: 'Kategorie',
      providerCategory: '(vom Anbieter)',
      movedHint: 'Aus der Kategorie des Anbieters verschoben.',
      number: 'Feste Nummer',
      numberHint: 'Von 1 bis 99.999. Leer: Die Nummerierung der Senderliste gilt.',
      numberInvalid: 'Gib eine ganze Zahl von 1 bis 99.999 ein oder lass das Feld leer.',
      saved: 'Kanal gespeichert.',
      guideTitle: 'Fernsehprogramm',
      providerGuideId: 'Programm-ID des Anbieters',
      mappedTo: 'Übernimmt das Fernsehprogramm von',
    },
    streams: {
      title: 'Streams',
      help: 'Apps spielen den ersten aktivierten Stream ab; schlägt er fehl, werden die nächsten versucht.',
      provider: 'Vom Anbieter',
      custom: 'Eigene',
      unnamed: 'Stream',
      save: 'Streams speichern',
      saveFirst: 'Speichere zuerst die Reihenfolge.',
      removeLabel: (label: string) => `Stream ${label} entfernen`,
      addTitle: 'Stream hinzufügen',
      url: 'Stream-Adresse',
      urlHint:
        'Eine http(s)-Adresse. Sie kann Anmeldedaten enthalten: Sie wird nie vollständig angezeigt.',
      label: 'Bezeichnung',
      labelHint: 'Bis zu 32 Zeichen.',
      defaultLabel: 'Eigener',
      add: 'Stream hinzufügen',
      adding: 'Wird hinzugefügt…',
      drm: (name: string) => `Braucht ${name}, das Polyfin nicht unterstützt`,
      failures: {
        dead: 'Kein Live-Stream',
        refused: 'Vom Anbieter abgelehnt',
        timeout: 'Keine Antwort',
        drm: 'Braucht ein DRM, das Polyfin nicht unterstützt',
        keys: 'Die Schlüssel der Liste entschlüsseln ihn nicht',
      },
      leftOutUntil: 'ausgelassen bis',
      retry: 'Alle Streams erneut versuchen',
      retried: 'Beim nächsten Start werden alle Streams versucht.',
    },
    guides: {
      title: 'Fernsehprogramme',
      help: 'XMLTV-Fernsehprogramme, der Reihe nach: Ein Kanal übernimmt seine Sendungen aus dem ersten Fernsehprogramm, das ihn enthält. Adressen können Anmeldedaten enthalten: Sie werden nie vollständig angezeigt.',
      channels: 'Kanäle',
      mapped: 'Mit Fernsehprogramm',
      unmapped: 'Ohne Fernsehprogramm',
      manual: 'Manuell festgelegt',
      none: 'Noch kein Fernsehprogramm.',
      address: 'Adresse des Fernsehprogramms',
      addressHint:
        'Unkomprimierte oder komprimierte (.gz) XMLTV-Datei. Höchstens 10 Fernsehprogramme.',
      addressOrFile: 'Adresse oder Datei des Fernsehprogramms',
      addressOrFileHint:
        'Unkomprimierte oder komprimierte (.gz) XMLTV-Datei, über ihre Adresse oder ihren Pfad auf dem Server. Höchstens 10 Fernsehprogramme.',
      keptHint:
        'Ein gespeichertes Fernsehprogramm behält seine Adresse: Um sie zu ändern, füge die neue Adresse hinzu und entferne dann das alte Fernsehprogramm. Manuell dem alten Fernsehprogramm zugeordnete Kanäle kehren zur automatischen Zuordnung zurück.',
      tooMany:
        'Dieser Katalog hat 10 Fernsehprogramme: Entferne eines, um ein weiteres hinzuzufügen.',
      add: 'Hinzufügen',
      remove: 'Entfernen',
      removeLabel: (url: string) => `Fernsehprogramm ${url} entfernen`,
      notSaved: 'Wird nach dem Speichern heruntergeladen.',
      save: 'Speichern und herunterladen',
      saving: 'Wird heruntergeladen…',
      saved: 'Fernsehprogramme gespeichert und heruntergeladen.',
      saveFirst: 'Speichere zuerst die Liste.',
      refresh: 'Fernsehprogramme herunterladen',
      refreshing: 'Fernsehprogramme werden heruntergeladen…',
      refreshed: 'Fernsehprogramme erneut heruntergeladen und Kanäle zugeordnet.',
      ok: 'Heruntergeladen',
      failing: 'Fehlerhaft',
      notYet: 'Noch nicht heruntergeladen',
      fetched: 'Letzter Download',
      contents: (channels: string, programmes: string) =>
        `${channels} Kanäle, ${programmes} Sendungen`,
      next: 'Nächster Download',
    },
    automap: {
      title: 'Automatische Zuordnung',
      help: 'Ordnet Kanäle den Kanälen der Fernsehprogramme zu, zuerst per Programm-ID, dann per Name, der Reihe nach über alle Fernsehprogramme. Manuell festgelegte Zuordnungen bleiben erhalten, es sei denn, du ordnest alle Kanäle neu zu.',
      unmapped: 'Kanäle ohne Fernsehprogramm zuordnen',
      remap: 'Alle Kanäle neu zuordnen',
      remapConfirm:
        'Alle Kanäle neu zuordnen? Die manuell festgelegten Zuordnungen, einschließlich „kein Fernsehprogramm“, werden verworfen.',
      running: 'Wird zugeordnet…',
      done: (changed: string, mapped: string, channels: string) =>
        `${changed} geändert. ${mapped} von ${channels} Kanälen haben ein Fernsehprogramm.`,
    },
    mapping: {
      title: 'Programmzuordnung',
      help: 'Der Programmkanal, aus dem jeder Kanal seine Sendungen bezieht. Lege ihn manuell fest, wenn die automatische Zuordnung falsch ist oder fehlt.',
      show: 'Anzeigen',
      states: {
        all: 'Alle',
        mapped: 'Mit Fernsehprogramm',
        unmapped: 'Ohne Fernsehprogramm',
        manual: 'Manuell festgelegt',
      },
      search: 'Kanäle durchsuchen',
      empty: 'Kein Kanal entspricht der Suche.',
      emptyHow:
        'Seine Kanäle erscheinen hier, sobald sie aufgelistet sind, jeder mit seinem Programmkanal.',
      none: 'Kein Fernsehprogramm',
      manualNone: 'Manuell festgelegt',
      manual: 'Manuell festgelegt',
      automatic: 'Automatisch',
      change: 'Ändern',
      changeLabel: (name: string) => `Programmkanal für ${name} ändern`,
      noGuide: 'Kein Fernsehprogramm',
      noGuideLabel: (name: string) => `Kein Fernsehprogramm für ${name}`,
      backToAutomatic: 'Zurück zu automatisch',
      automaticLabel: (name: string) => `${name} wieder automatisch zuordnen`,
      changed: (name: string, guide: string) => `${name}: ${guide}.`,
    },
    picker: {
      title: (name: string) => `Programmkanal für ${name}`,
      search: 'Fernsehprogramme nach Name oder ID durchsuchen',
      guide: 'Fernsehprogramm',
      allGuides: 'Alle Fernsehprogramme',
      guideN: (position: number) => `Fernsehprogramm ${position}`,
      alsoNamed: (names: string) => `Auch: ${names}`,
      now: (title: string, start: string, end: string) => `Jetzt: ${title} (${start}–${end})`,
      nothingNow: 'Läuft gerade nichts',
      choose: 'Auswählen',
      chooseLabel: (name: string) => `${name} auswählen`,
      empty: 'Kein Programmkanal entspricht der Suche.',
      noGuides:
        'Dieser Katalog hat noch kein Fernsehprogramm: Füge eines unter „Fernsehprogramme“ hinzu.',
    },
    catalog: {
      titleLoading: 'Fernsehprogramme',
    },
    library: {
      guides: (count: number) => (count === 1 ? '1 Fernsehprogramm' : `${count} Fernsehprogramme`),
      mapped: (mapped: string, channels: string) =>
        `${mapped} von ${channels} Kanälen mit Fernsehprogramm`,
    },
  },
}

export default iptv
