import type en from '../en/system'

const system: typeof en = {
  apiKeys: {
    title: 'Claves API',
    description:
      'Las claves permiten que herramientas y aplicaciones, como gestores de solicitudes o scripts, usen la API de Jellyfin de este servidor con permisos de administrador. Cualquier persona que tenga una clave tiene estos permisos: mantenga las claves en privado y revoque las que ya no use. Una clave se revoca en cuanto el administrador que la creó cambia su contraseña, se desactiva, deja de ser administrador o se elimina.',
    listTitle: 'Claves',
    empty: 'Todavía no hay ninguna clave API.',
    created: 'Creada',
    lastUsed: 'Último uso',
    madeBy: 'Creada por',
    madeBefore: 'Creada antes de que las claves tuvieran propietario',
    createTitle: 'Crear una clave',
    app: 'Nombre de la aplicación',
    appHint: 'Quién usará esta clave, para reconocerla más adelante. De 1 a 64 caracteres.',
    create: 'Crear clave',
    creating: 'Creando…',
    newKeyTitle: (app: string) => `Clave para ${app}`,
    newKeyNotice: 'Copie esta clave ahora: no se volverá a mostrar.',
    copy: 'Copiar',
    copied: 'Copiada.',
    copyFailed: 'No se pudo copiar la clave. Selecciónela y cópiela manualmente.',
    done: 'Ya la he copiado',
    revoke: 'Revocar',
    revoking: 'Revocando…',
    revokeConfirm: (app: string) =>
      `¿Revocar la clave para ${app}? Las herramientas y aplicaciones que la usen dejarán de funcionar. Esta acción no se puede deshacer.`,
    revoked: (app: string) => `Se ha revocado la clave para ${app}.`,
    emptyHint:
      'Cree una a continuación para cada herramienta o aplicación, de modo que cada una pueda revocarse por separado.',
    revokeTitle: '¿Revocar esta clave?',
    revokeLabel: (app: string) => `Revocar la clave para ${app}`,
  },
  system: {
    schedule: {
      title: 'Programación',
      description:
        'Las tareas del servidor, las próximas grabaciones y las próximas actualizaciones de Televisión en vivo.',
      tasksTitle: 'Tareas',
      lastRun: 'Última ejecución',
      nextRun: 'Próxima ejecución',
      notRunYet: 'Aún no se ha ejecutado',
      byHandOnly: 'Solo ejecución manual',
      fixed: 'Programación fija',
      took: (span: string) => `duró ${span}`,
      results: {
        Completed: 'Completada',
        Failed: 'Fallida',
        Cancelled: 'Detenida',
      } as Record<string, string>,
      running: 'En ejecución',
      cancelling: 'Deteniendo',
      runNow: 'Ejecutar ahora',
      runLabel: (name: string) => `Ejecutar ${name} ahora`,
      confirm: {
        title: (name: string) => `¿Ejecutar «${name}» ahora?`,
        sends: 'Los mensajes enviados no se pueden recuperar.',
        forgets: 'Lo que se olvida no se puede recuperar: se vuelve a obtener cuando hace falta.',
      },
      stop: 'Detener',
      stopLabel: (name: string) => `Detener ${name}`,
      started: (name: string) => `Se ha iniciado ${name}.`,
      triggersButton: 'Disparadores',
      triggersLabel: (name: string) => `Cambiar los disparadores de ${name}`,
      triggers: {
        title: (name: string) => `Disparadores: ${name}`,
        serverTime: 'Las horas son las de la zona horaria del servidor.',
        none: 'Ningún disparador: esta tarea solo se ejecuta a mano.',
        keepOne: 'Esta tarea necesita al menos un disparador.',
        locked: {
          settings: 'La programación de esta tarea es fija: sigue sus ajustes.',
          recordings:
            'La programación de esta tarea es fija: las grabaciones de series dependen de ella.',
          notifications:
            'La programación de esta tarea es fija: el resumen se envía solo, como indica Ajustes › Notificaciones.',
          byHand: 'La programación de esta tarea es fija: solo se ejecuta cuando se inicia a mano.',
        },
        daily: (time: string) => `Todos los días a las ${time}`,
        weekly: (day: string, _index: number, time: string) => `Cada ${day} a las ${time}`,
        interval: (count: number, unit: 'minute' | 'hour' | 'day') =>
          ({
            minute: count === 1 ? 'Cada minuto' : `Cada ${count} minutos`,
            hour: count === 1 ? 'Cada hora' : `Cada ${count} horas`,
            day: count === 1 ? 'Cada día' : `Cada ${count} días`,
          })[unit],
        startup: 'Al iniciar',
        stopsAfter: (span: string) => `Se detiene tras ${span}`,
        remove: 'Quitar',
        removeLabel: (trigger: string) => `Quitar el disparador «${trigger}»`,
        add: 'Añadir un disparador',
        type: 'Cuándo',
        types: {
          daily: 'Todos los días',
          weekly: 'Cada semana',
          interval: 'A intervalos',
          startup: 'Al iniciar',
        },
        time: 'Hora',
        day: 'Día',
        intervalLabel: 'Intervalo',
        duplicate: 'Este disparador ya está en la lista.',
        full: (max: number) => `Una tarea tiene como máximo ${max} disparadores.`,
        reset: 'Restablecer los predeterminados',
        saved: (name: string) => `Disparadores guardados: ${name}`,
        resetDone: (name: string) => `Disparadores predeterminados restablecidos: ${name}`,
      },
      autoRefresh: 'Se actualiza cada 5 segundos.',
      recordingsTitle: 'Próximas grabaciones',
      recordingsOff: 'La grabación está desactivada. Actívela en Ajustes › Grabaciones.',
      noTimers: 'No hay ninguna grabación programada.',
      recordingNow: 'Grabando',
      failed: 'Fallida',
      series: 'Serie',
      scheduledBy: (name: string) => `Programada por ${name}`,
      unknownChannel: 'No se encontró el canal',
      refreshesTitle: 'Actualizaciones de Televisión en vivo',
      refreshesHelp: (hours: number) =>
        `Las listas de canales IPTV y las guías de programación, tanto las del servidor como las de los usuarios, se vuelven a descargar cada ${hours} h (Ajustes › Televisión en vivo) mediante la tarea «Actualizar guías de Televisión en vivo».`,
      noRefreshes: 'No hay ninguna fuente IPTV ni guía de programación.',
      channelList: 'Lista de canales',
      iptvLists: 'Listas de canales, películas y series',
      guide: 'Guía de programación',
      due: 'En la próxima comprobación',
      lastDownload: 'Última descarga',
      nextDownload: 'Próxima descarga',
      notYet: 'Todavía no',
      noTasks: 'No hay tareas.',
      noTasksHint: 'El servidor muestra aquí sus tareas una vez iniciado.',
      recordingsHint:
        'Las grabaciones programadas desde una aplicación o desde la guía aparecen aquí.',
      refreshesHint:
        'Añada una fuente IPTV en Contenido › Fuentes, o una guía de programación a un catálogo de TV, y sus descargas aparecerán aquí.',
      backupsTitle: 'Copias de seguridad de la base de datos',
      backUpNow: 'Hacer copia de seguridad ahora',
    },
    health: {
      title: 'Estado del sistema',
      noIptv: 'No hay ninguna fuente IPTV.',
      owner: { server: 'Servidor', user: (name: string) => `Extensiones de ${name}` },
      description:
        'Cómo funcionan el servidor y sus fuentes, según lo que Polyfin ya registra: esta página no les envía ninguna solicitud.',
      problemsTitle: 'Por revisar',
      allGood: 'No se ha encontrado ningún problema.',
      update: (version: string) => `Polyfin ${version} está disponible`,
      updateRunning: (version: string) => `Este servidor ejecuta la versión ${version}.`,
      updateKind: 'Actualización',
      releaseNotes: 'Notas de la versión',
      checkedAt: (time: string) => `Comprobado a las ${time}. Se actualiza cada 10 segundos.`,
      ok: 'Correcto',
      problemAction: {
        details: 'Ver los detalles',
        settings: 'Abrir los ajustes',
        sources: 'Abrir Fuentes',
        source: 'Abrir la fuente',
        user: 'Abrir el usuario',
        schedule: 'Abrir la programación',
        open: 'Abrir',
      },
      checksTitle: 'Comprobaciones',
      moreTitle: 'Otras medidas',
      checks: {
        summary: (total: number, parts: string[]) =>
          `${total === 1 ? '1 comprobación' : `${total} comprobaciones`}${parts.length > 0 ? ` · ${parts.join(', ')}` : ''}`,
        fineCount: (count: number) => `${count} correctas`,
        failingCount: (count: number) => `${count} con fallos`,
        quietCount: (count: number) => `${count} desactivadas o en espera`,
        none: 'Ninguna',
        off: 'Desactivado',
        failedLately: 'Fallos recientes',
        full: 'Al límite',
        notEncrypted: 'Sin cifrar',
        keySet: 'Clave secreta definida',
        keyNotSet: 'Sin clave secreta',
        processor: 'Solo el procesador',
        databaseSize: 'Tamaño en disco',
        details: 'Detalles',
        openSettings: 'Ajustes › Copias de seguridad',
        noKey: 'Sin clave de TMDB',
        held: 'En pausa',
        unknown: 'El servidor no informa nada de esta parte por ahora.',
        addons: (count: number) => (count === 1 ? '1 extensión' : `${count} extensiones`),
        iptv: (count: number) => (count === 1 ? '1 fuente IPTV' : `${count} fuentes IPTV`),
        guides: (count: number) =>
          count === 1 ? '1 guía de programación' : `${count} guías de programación`,
        moreFolders: (folder: string, more: number) => `${folder} y ${more} más`,
        versionUptime: (version: string, span: string) =>
          `${version} · en marcha desde hace ${span}`,
      },
      problems: {
        database: 'La base de datos no responde.',
        disk: (folder: string, free: string) =>
          `Queda poco espacio para la carpeta ${folder}: ${free} libres.`,
        addon: (name: string, failure: string) => `${name}: ${failure}`,
        addonCopies: (name: string, copies: number) =>
          copies === 1 ? `${name} (y 1 copia más)` : `${name} (y ${copies} copias más)`,
        addonTimingOut: (name: string, until: string) =>
          `${name} no responde a tiempo cuando se le piden versiones: las solicitudes en segundo plano de Polyfin a su servidor se pausan hasta las ${until}. Las reproducciones siguen consultándola. Si reúne las versiones de otras extensiones, desactive allí la que ya no responde o acorte el tiempo que las espera; si no, desactívela.`,
        iptv: (name: string) => `${name}: ha fallado la última descarga de la lista de canales.`,
        iptvDescriptions: (name: string, count: number) =>
          count === 1
            ? `${name}: 1 título no se ha podido describir con las extensiones de metadatos, varias veces seguidas. Se volverá a intentar en una descripción posterior, una vez pasada su espera.`
            : `${name}: ${count} títulos no se han podido describir con las extensiones de metadatos, varias veces seguidas. Se volverán a intentar en una descripción posterior, una vez pasada su espera.`,
        tuner: (name: string) => `${name}: el sintonizador no ha podido reproducir un canal.`,
        tunerUnreachable: (name: string) => `${name}: el sintonizador no responde.`,
        folder: (name: string) =>
          `${name}: Polyfin no puede leer esta carpeta local. Compruebe que está montada y que el usuario 65532 puede leerla.`,
        share: (name: string) =>
          `${name}: Polyfin no puede leer este recurso compartido de red. Compruebe su dirección y que su usuario tiene permiso de lectura.`,
        shareUnreachable: (name: string) =>
          `${name}: Polyfin no puede acceder a este recurso compartido de red.`,
        shareRefused: (name: string) =>
          `${name}: el recurso compartido de red rechaza el usuario o la contraseña de Polyfin.`,
        shareHostKey: (name: string) =>
          `${name}: el servidor SFTP presenta una clave de host distinta de la guardada, y Polyfin la rechaza hasta que se acepte.`,
        shareTooLarge: (name: string) =>
          `${name}: este recurso compartido de red contiene más de lo que Polyfin lee en un escaneo. Su página indica el límite alcanzado.`,
        shareTooSlow: (name: string) =>
          `${name}: un escaneo de este recurso compartido de red duró más de 12 horas y se detuvo. El próximo escaneo continúa desde ahí.`,
        folderWatchLimit: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de esta carpeta local: se ha alcanzado el límite de carpetas vigiladas del sistema. Se sigue escaneando según su programación. Aumente fs.inotify.max_user_watches en el host.`,
        folderInstanceLimit: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de esta carpeta local: se ha alcanzado el límite de observadores o de archivos abiertos del sistema. Se sigue escaneando según su programación. Aumente fs.inotify.max_user_instances en el host, o el límite de archivos abiertos del contenedor.`,
        folderOpenFilesLimit: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de esta carpeta local: se ha alcanzado el límite de archivos abiertos del sistema, ya que macOS vigila cada carpeta y archivo mediante uno. Se sigue escaneando según su programación. Aumente kern.maxfilesperproc y kern.maxfiles con sysctl.`,
        folderUnwatched: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de esta carpeta local. Se sigue escaneando según su programación.`,
        shareUnwatchedUnreachable: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de este recurso compartido de red: no se puede acceder a él. Se escanea según su programación, y de nuevo en cuanto responda.`,
        shareUnwatchedRefused: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de este recurso compartido de red: rechaza el usuario o la contraseña de Polyfin. Compruébelos e introdúzcalos de nuevo.`,
        shareUnwatched: (name: string) =>
          `${name}: Polyfin no puede vigilar los cambios de este recurso compartido de red. Se sigue escaneando según su programación.`,
        folderNoSearch: (name: string) =>
          `${name}: ninguna extensión del servidor describe ni busca los títulos de sus archivos, así que siguen sin asociar. Añada una en Contenido › Fuentes: las extensiones propias de los usuarios, en Mis fuentes, no cuentan.`,
        folderSearch: (name: string, addon: string, failure: string) =>
          `${name}: no se pudieron buscar los títulos de sus archivos${addon === '' ? '' : failure === '' ? ` (${addon})` : ` (${addon}: ${failure})`}. Siguen sin asociar hasta que una búsqueda salga bien, lo que Polyfin vuelve a intentar por sí solo, al cabo de unos minutos y luego con menos frecuencia.`,
        searchLate: (name: string) =>
          `${name}: su búsqueda no respondió a tiempo. Las búsquedas lo dejan fuera unos minutos y luego vuelven a consultarlo.`,
        smartListEmpty: (name: string, owner: string | null) =>
          owner === null
            ? `La lista inteligente ${name} no lista nada: los catálogos de los que tomaba sus títulos han desaparecido. Elija otros catálogos para ella.`
            : `La lista inteligente ${name} de ${owner} no lista nada: los catálogos de los que tomaba sus títulos han desaparecido. Hay que elegirle otros.`,
        virtualChannelSource: (name: string) =>
          `El canal ${name} emite una fuente que ya no existe. Elija otra fuente para él.`,
        guide: (name: string) =>
          `${name}: ha fallado la última obtención de la guía de programación.`,
        paused: (host: string) =>
          `Miniaturas en pausa para ${host}: ha pedido reducir la velocidad.`,
        hostErrorFile: (host: string, since: string) =>
          `El host ${host} responde con un archivo de error en lugar de los vídeos, desde las ${since}.`,
        hostErrorFileHint:
          'Esto suele significar que la cuenta en ese servicio requiere atención (un cambio de contraseña, una suscripción, un límite alcanzado), que los archivos pedidos no están disponibles en él por ahora o que el servicio no funciona: compruébelo en su sitio.',
        unknownProxy: (address: string) =>
          `${address} reenvía solicitudes (X-Forwarded-For) pero no es un proxy conocido, así que las solicitudes que pasan por él cuentan como procedentes de fuera de la red local. Los usuarios que solo pueden conectarse desde la red local son rechazados a través de él, y sus clientes comparten un mismo límite de inicios de sesión fallidos. Si es su proxy inverso, añádalo a «Proxies conocidos» en Ajustes › Seguridad.`,
        discoveryPort: (port: number) =>
          `Polyfin no puede escuchar en el puerto UDP ${port}, así que las aplicaciones de Jellyfin de la red local no lo encuentran por sí solas. Probablemente otro programa lo está usando, como un servidor Jellyfin en el mismo host. Al guardar los ajustes se vuelve a intentar.`,
        torrentRoute: (why: string) =>
          `Las transmisiones torrent no se reproducen: ${why}. No se envía nada por otra vía; compruebe la ruta en Ajustes › Torrents.`,
        torrentRouteRiding: (why: string, seconds: number) =>
          `${why}. Los torrents en reproducción continúan hasta ${seconds} s; los nuevos no pueden iniciarse. No se envía nada por otra vía; compruebe la ruta en Ajustes › Torrents.`,
        torrentWhy: {
          interface_missing: (name: string) => `no se encuentra la interfaz de red ${name}`,
          interface_down: (name: string) => `la interfaz de red ${name} está desactivada`,
          interface_no_address: (name: string) => `la interfaz de red ${name} no tiene dirección`,
          interface_unsupported: () => 'las interfaces de red solo funcionan en Linux',
          proxy_unreachable: (name: string) => `el proxy SOCKS5 ${name} no responde`,
          proxy_refused: (name: string) =>
            `el proxy SOCKS5 ${name} ha rechazado el usuario y la contraseña`,
          wireguard_endpoint: (name: string) => `no se encuentra el servidor WireGuard ${name}`,
          wireguard_down: (name: string) => `el túnel WireGuard hacia ${name} no puede iniciarse`,
          wireguard_handshake: (name: string) =>
            `el servidor WireGuard ${name} no responde a la negociación: no se puede contactar o una clave de la configuración es incorrecta`,
          no_route: () => 'no hay ninguna ruta definida',
        },
        torrentUdp: (name: string) =>
          `El proxy SOCKS5 ${name} no ofrece UDP ASSOCIATE: los torrents se reproducen por TCP, sin trackers UDP ni DHT.`,
        torrentStart: (why: string) =>
          `Un torrent no se inició a tiempo: ${why}. Compruebe que la ruta llega a Internet; el registro indica la respuesta de cada tracker en el nivel de depuración.`,
        torrentStartWhy: {
          no_udp:
            'no se encontró ningún par y la ruta no transporta UDP, que necesitan la DHT y los trackers UDP',
          refused:
            'sus trackers rechazaron el anuncio o no respondieron, y la DHT no encontró ningún par',
          no_peers: 'sus trackers y la DHT no encontraron ningún par',
          no_trackers: 'la extensión no indicó ningún tracker, y la DHT no encontró ningún par',
          silent: 'se encontraron pares, pero ninguno lo envió',
        },
        torrentStopped: (at: string, why: string) =>
          `Un torrent se detuvo durante la reproducción a las ${at}: ${why}. No se envió nada por otra vía. Compruebe que la ruta sigue accesible; la próxima reproducción vuelve a iniciar el torrent.`,
        torrentStoppedWhy: {
          interface_missing: (name: string) => `la interfaz de red ${name} desapareció`,
          interface_down: (name: string) => `la interfaz de red ${name} se desactivó`,
          interface_no_address: (name: string) => `la interfaz de red ${name} perdió su dirección`,
          proxy_unreachable: (name: string) => `el proxy SOCKS5 ${name} no respondió`,
          proxy_refused: (name: string) =>
            `el proxy SOCKS5 ${name} rechazó el usuario y la contraseña`,
          wireguard_endpoint: (name: string) =>
            `no se pudo encontrar el servidor WireGuard ${name}`,
          wireguard_down: (name: string) => `el túnel WireGuard hacia ${name} se detuvo`,
          wireguard_handshake: (name: string) =>
            `el servidor WireGuard ${name} no respondió a la negociación`,
          route: () => 'su ruta no respondió',
        },
        torrentStartPeers: (found: number, why: string) =>
          `${found} ${found === 1 ? 'par encontrado' : 'pares encontrados'}: ${why}`,
        torrentPeerWhy: {
          connected: (n: number) => `${n} ${n === 1 ? 'conectado' : 'conectados'}`,
          timedOut: (n: number) => `${n} sin respuesta a tiempo`,
          refused: (n: number) => `${n} ${n === 1 ? 'rechazó' : 'rechazaron'} la conexión`,
          unreachable: (n: number) => `${n} ${n === 1 ? 'inaccesible' : 'inaccesibles'}`,
          proxy: (n: number) => `${n} ${n === 1 ? 'rechazado' : 'rechazados'} por el proxy`,
          closed: (n: number) => `${n} ${n === 1 ? 'cerró' : 'cerraron'} la conexión en el saludo`,
          left: (n: number) =>
            `${n} ${n === 1 ? 'conectado y luego desconectado' : 'conectados y luego desconectados'}`,
          other: (n: number) => `${n} ${n === 1 ? 'falló' : 'fallaron'} por otro motivo`,
          untried: (n: number) => `${n} aún sin contactar`,
        },
        dlnaPort: (port: number) =>
          `Polyfin no puede escuchar en el puerto UDP ${port}, así que los dispositivos DLNA de la red local no lo encuentran por sí solos. Probablemente otro programa lo está usando, como otro servidor DLNA en el mismo host. Al guardar los ajustes se vuelve a intentar.`,
        discoveryAddress: (address: string) =>
          `Las aplicaciones de Jellyfin que buscan servidores en la red local reciben ${address}, una dirección del contenedor de Polyfin a la que no pueden acceder. Defina «Dirección en la red local» en Ajustes › General.`,
        proxyNameUnresolved: (name: string) =>
          `El proxy conocido ${name} no se resuelve en ninguna dirección, así que no se confía en que ninguna solicitud proceda de él. Compruebe su nombre en Ajustes › Seguridad y que Polyfin comparte una red con él.`,
        task: (name: string) => `Ha fallado la tarea «${name}».`,
        httpsPort: (port: number) =>
          `Polyfin no puede escuchar en el puerto TCP ${port}, así que no se sirve HTTPS. HTTP sigue funcionando. Probablemente otro programa lo está usando, o es inferior a 1024. Elija otro puerto HTTPS en Ajustes › Seguridad.`,
        httpsFileMissing: (file: string) =>
          `El archivo de certificado HTTPS ${file} no existe. Se sigue usando el último certificado leído.`,
        httpsFilesMismatch:
          'La clave privada HTTPS no corresponde al certificado. Se sigue usando el último certificado leído.',
        httpsFileUnreadable: (file: string) =>
          `Polyfin no puede leer el archivo de certificado HTTPS ${file}, o no contiene ningún certificado ni clave PEM que pueda leer. Se sigue usando el último certificado leído.`,
        httpsRenewal: (error: string) =>
          `Let’s Encrypt no ha emitido el certificado HTTPS: ${error}`,
        httpsExpires: (date: string) => `El certificado HTTPS caduca el ${date}.`,
        httpsExpired: (date: string) => `El certificado HTTPS caducó el ${date}.`,
        subtitleOcrLanguage: (name: string, file: string) =>
          `Los subtítulos en imagen en ${name} no se convierten a texto: Tesseract no tiene datos para este idioma. Añada el archivo ${file} a la carpeta que indica POLYFIN_TESSDATA_DIR.`,
        subtitleOcrDownloadFailed: (error: string) =>
          `La última descarga de sus datos falló: ${error}`,
        metadataLanguages: (name: string) =>
          `${name}: todas las extensiones de metadatos del servidor tienen un idioma, así que describen los títulos en su idioma para todos los usuarios, sea cual sea su idioma de los metadatos. Deje «Idioma de sus descripciones» en «Ninguno» en esta extensión o en otra extensión de metadatos más.`,
        desktopRolledBack: (version: string, previous: string, error: string) =>
          `Polyfin Desktop volvió a la versión ${previous}, ya que la versión ${version} no se inició: ${error}. Esa versión ya no se ofrece; la siguiente sí.`,
        dataFolderTemporary: (path: string, moveTo: string) =>
          `Polyfin guarda sus archivos en ${path}, la carpeta de datos predeterminada de las versiones anteriores, en la carpeta temporal del sistema, que el sistema puede vaciar. Detenga Polyfin, mueva esta carpeta a ${moveTo} y vuelva a iniciar Polyfin; o indique la carpeta que se debe usar en POLYFIN_DATA_DIR.`,
        dataFolderShared: (failure: 'owner' | 'mode', path: string, command: string) =>
          failure === 'owner'
            ? `La carpeta de datos de Polyfin, ${path}, pertenece a otro usuario de este sistema, que puede cambiar los archivos que Polyfin guarda y ejecuta allí. Désela al usuario con el que se ejecuta Polyfin mediante ${command} y luego reinicie Polyfin.`
            : `La carpeta de datos de Polyfin, ${path}, admite escritura de su grupo o de otros: otra cuenta de este sistema puede cambiar los archivos que Polyfin guarda y ejecuta allí. Quite ese permiso con ${command} y luego reinicie Polyfin.`,
        collationVersion: (name: string, recorded: string, actual: string) =>
          `La versión de intercalación (collation) de la base de datos ${name} cambió: PostgreSQL registró ${recorded}, y la biblioteca de intercalación del sistema ahora proporciona ${actual}. Sus índices de texto pueden estar desordenados, lo que puede ocultar filas o duplicarlas.`,
        collationRepair:
          'Para repararlos, detenga Polyfin y luego, conectado como propietario de la base de datos, ejecute estos comandos uno tras otro:',
        collationCopy: 'Copiar los comandos',
        collationCopied: 'Los comandos se copiaron.',
        collationCopyFailed: 'No se pudieron copiar los comandos: selecciónelos y cópielos a mano.',
        collationDocs: 'Cómo repararlo',
        themeCopyMissing: (missing: number, files: number) =>
          `A la copia del tema del reproductor web le faltan ${missing} de sus ${files} archivos en la carpeta de datos de Polyfin, como tras restaurar una copia de seguridad en otro sistema: mientras tanto, los navegadores los cargan desde sus direcciones originales, lo que requiere internet. Actualice la copia en Ajustes › Reproductor web, o elija otro tema.`,
        folderUnwritable: (name: string, path: string) =>
          `${name} (${path}): Polyfin no puede escribir en esta carpeta y, mientras tanto, guarda estos archivos en la caché de su carpeta de datos. Haga que la carpeta admita escritura o elija otra, y luego reinicie Polyfin.`,
        folderOccupied: (name: string, path: string, held: string) =>
          `${name} (${path}): esta carpeta ya contiene «${held}», que Polyfin no creó. Polyfin lo deja como está y, mientras tanto, guarda sus propios archivos en la caché de su carpeta de datos. Elija otra carpeta, o mueva «${held}» a otro lugar, y luego reinicie Polyfin.`,
        nvidiaDriver: (version: string) =>
          `La tarjeta gráfica NVIDIA no convierte el vídeo: su controlador es anterior a la versión ${version}, que FFmpeg necesita para NVENC. Actualice el controlador para usar la tarjeta.`,
        nvidiaOlderFFmpeg: (failure: 'download' | 'encode', error: string) =>
          failure === 'download'
            ? `La tarjeta gráfica NVIDIA no convierte el vídeo: su controlador es anterior a la versión 610 y no se pudo descargar el FFmpeg para esos controladores: ${error}. Polyfin lo vuelve a intentar en su próximo inicio o cuando se guardan los ajustes de conversión.`
            : `La tarjeta gráfica NVIDIA no convierte el vídeo, tampoco con el FFmpeg para controladores anteriores a la versión 610: ${error}`,
        backupFailed: 'Ha fallado la última copia de seguridad de la base de datos.',
        backupStale:
          'La última copia de seguridad de la base de datos está atrasada: es más antigua de lo que permite su programación.',
        backupDestinationFailed: (name: string) =>
          `${name}: ha fallado la última subida de las copias de seguridad de la base de datos.`,
        backupDestinationStale: (name: string) =>
          `${name}: la copia de seguridad de la base de datos más reciente que hay ahí tiene más de dos días.`,
        conversionsFull:
          'Las conversiones de vídeo están al límite: las nuevas esperan o se reproducen de otro modo.',
        unreadableSecrets: (names: string) =>
          `Algunas claves guardadas no se pueden descifrar con POLYFIN_SECRET_KEY y se consideran no definidas: ${names}. Vuelva a definir la clave con la que se cifraron, o introdúzcalas de nuevo.`,
        plaintextSecrets:
          'Las claves y los tokens se guardan sin cifrar. Defina POLYFIN_SECRET_KEY para cifrarlos.',
        appStopped: (app: string, user: string) =>
          `${app} ha rechazado el inicio de sesión que Polyfin guardaba para ${user}: no se importa nada hasta que ${user} vuelva a iniciar sesión en «Mi cuenta», con «Mantener la sesión iniciada» marcado.`,
        trackingStopped: (service: string, user: string) =>
          `${service} ha rechazado el token o la clave que Polyfin guardaba para ${user}: no se le envía ni se importa nada hasta que ${user} vuelva a pulsar «Conectar» en Mi cuenta › Seguimiento.`,
      },
      addonsTitle: 'Extensiones',
      addonsHelp:
        'Según las solicitudes hechas a cada extensión desde que se inició el servidor, para las aplicaciones y en segundo plano. «Comprobar» pide su manifiesto a una extensión una vez, como máximo una vez por minuto. «Comprobar todo» lo hace con cada extensión, las de un mismo servidor una tras otra.',
      noAddons: 'El servidor no tiene ninguna extensión.',
      addonStatus: {
        ok: 'Responde',
        failing: 'Con errores',
        unknown: 'Ninguna solicitud desde el inicio',
        off: 'Desactivada',
      },
      failures: {
        unreachable: 'no se pudo contactar',
        timeout: 'no respondió a tiempo',
        private_network: 'está en una red local',
        rate_limited: 'pidió reducir el ritmo (demasiadas solicitudes)',
        server_error: 'respondió con un error del servidor',
        http_error: 'rechazó la solicitud',
        invalid_response: 'envió una respuesta demasiado grande',
      } as Record<string, string>,
      lastSuccess: 'Última respuesta',
      lastFailure: 'Último error',
      responseTime: 'Tiempo de respuesta',
      requestsTerm: 'Solicitudes',
      requests: (count: number, failures: number) =>
        `${count} ${count === 1 ? 'solicitud' : 'solicitudes'}, ${failures} ${failures === 1 ? 'fallida' : 'fallidas'}`,
      addonRateLimited: 'Informa de límites de solicitudes',
      backgroundPaused: (until: string, reason: 'rate_limited' | 'timeout') =>
        reason === 'rate_limited'
          ? `Las solicitudes en segundo plano de Polyfin a su servidor se pausan hasta las ${until}, porque rechazó una por exceso de solicitudes. Las reproducciones siguen consultándola.`
          : `Las solicitudes en segundo plano de Polyfin a su servidor se pausan hasta las ${until}, porque no respondió a tiempo a las peticiones de versiones. Las reproducciones siguen consultándola.`,
      trafficTitle: 'Solicitudes por origen',
      trafficNone: 'Ninguna solicitud en las últimas 24 horas.',
      trafficSummary: (count: number, background: number) =>
        count === 0
          ? 'Ninguna solicitud en la última hora.'
          : `${count} ${count === 1 ? 'solicitud' : 'solicitudes'} en la última hora, ${background} de ellas en segundo plano (${Math.round((background / count) * 100)} %)`,
      trafficOrigin: 'Origen',
      trafficHour: 'Última hora',
      trafficDay: 'Últimas 24 h',
      trafficOrigins: {
        apps: 'Reproducciones y páginas en las aplicaciones',
        preload: 'Precarga',
        watchlists: 'Comprobación de las listas para ver',
        catalogs: 'Catálogos y filas de inicio',
        ratings: 'Clasificaciones',
        refresh: 'Actualización de las fuentes',
        imports: 'Importaciones',
        descriptions: 'Descripciones leídas',
        other: 'Otro trabajo en segundo plano',
      },
      trafficFailed: (count: number) => `${count} ${count === 1 ? 'fallida' : 'fallidas'}`,
      noticesTitle: 'Avisos en sus respuestas',
      noticesHelp:
        'Lo que dijeron sus respuestas en lugar de ofrecer algo que reproducir, en las últimas 24 horas, como el fallo de una extensión que reúne. Los enlaces y las claves se ocultan.',
      noticeRateLimited: 'Demasiadas solicitudes',
      noticeSeen: (answers: number, background: number, since: string) =>
        `${answers} ${answers === 1 ? 'respuesta' : 'respuestas'} desde ${since}, ${background} de ellas al trabajo en segundo plano`,
      check: 'Comprobar',
      checkLabel: (name: string) => `Comprobar ${name} ahora`,
      checking: 'Comprobando…',
      checkAll: 'Comprobar todo',
      checkingAll: (checked: number, total: number) => `Comprobando ${checked} de ${total}`,
      checkedAll: (checked: number, total: number) =>
        `${checked} de ${total} ${checked === 1 ? 'comprobada' : 'comprobadas'}`,
      checkSkipped: {
        checked_lately: 'Comprobada hace menos de un minuto',
        out_of_time: 'No comprobada a tiempo',
      },
      failuresAgo: (count: number) => (count === 1 ? '1 fallo' : `${count} fallos seguidos`),
      serverWaits: (until: string) => `Su servidor pidió esperar hasta las ${until}`,
      downloadLanguage: 'Descargar',
      downloadLanguageLabel: (name: string) => `Descargar los datos de Tesseract para ${name}`,
      downloadingLanguage: 'Descargando…',
      iptvTitle: 'Fuentes IPTV',
      guidesTitle: 'Guías de programación',
      sharesTitle: 'Recursos compartidos de red',
      shareKinds: {
        smb: 'SMB',
        webdav: 'WebDAV',
        s3: 'S3',
        sftp: 'SFTP',
        rclone: 'rclone',
      } as Record<string, string>,
      shareStatus: {
        notified: 'Notificado',
        polled: 'Sondeado',
        unwatched: 'No vigilado',
        scans: 'Solo en los escaneos',
      },
      sharePolledEvery: (share: string, minutes: number) =>
        `${share === 's3' ? 'Los buckets S3 no avisan' : share === 'sftp' ? 'Los servidores SFTP no avisan' : 'Los remotos de rclone no avisan'} de los cambios: las carpetas de la carpeta se vuelven a listar ${minutes === 1 ? 'cada minuto' : `cada ${minutes} minutos`}, según indican sus ajustes.`,
      shareScansOnly:
        'Sus ajustes indican buscar cambios solo en sus escaneos: la carpeta se lee según su programación y cuando se escanea manualmente.',
      shareNotified:
        'El servidor avisa a Polyfin de cada cambio: el recurso compartido se vuelve a escanear unos segundos después. Sus carpetas también se listan cada 10 minutos, por si algún cambio no se notifica.',
      sharePartial:
        'El servidor avisa a Polyfin de los cambios hechos a través de la red, pero se le pasó uno en una carpeta del recurso compartido, como los hechos en el propio disco del servidor: las carpetas del recurso compartido también se vuelven a listar cada 2 minutos.',
      sharePolled: {
        webdav:
          'Los servidores WebDAV no avisan de los cambios: las carpetas del recurso compartido se vuelven a listar cada 2 minutos.',
        unsupported:
          'Este servidor SMB no avisa de los cambios: las carpetas del recurso compartido se vuelven a listar cada 2 minutos.',
        silent:
          'Este servidor SMB no avisó de un cambio que se detectó al listar: las carpetas del recurso compartido se vuelven a listar cada 2 minutos.',
        failed:
          'Polyfin ha perdido las notificaciones del servidor y volverá a solicitarlas en breve. Mientras tanto, las carpetas del recurso compartido se vuelven a listar cada 2 minutos.',
        starting:
          'Polyfin está pidiendo al servidor que avise de los cambios. Mientras tanto, las carpetas del recurso compartido se vuelven a listar cada 2 minutos.',
      } as Record<string, string>,
      shareUnwatched: {
        unreachable:
          'No se puede contactar con el recurso compartido. Se escanea según su programación y de nuevo en cuanto responda.',
        refused:
          'El recurso compartido rechaza el usuario o la contraseña de Polyfin. Compruébelos e introdúzcalos de nuevo.',
        host_key_changed:
          'El servidor SFTP presenta una clave de host distinta de la guardada. Acéptela en «Editar la carpeta» si el cambio es esperado.',
        failed:
          'Polyfin no puede vigilar este recurso compartido. Se sigue escaneando según su programación.',
      } as Record<string, string>,
      sharesOff:
        'La vigilancia de cambios está desactivada en los ajustes: los recursos compartidos solo se escanean según su programación.',
      transcoderTitle: 'Transcodificador',
      gpu: 'GPU',
      noGpu: 'Ninguna: el vídeo se convierte en la CPU',
      toneMapping: 'HDR a SDR en la GPU',
      cpuEncoders: 'Codificadores de CPU',
      ffmpeg: 'FFmpeg',
      ffmpegShipped: 'El que incluye Polyfin',
      ffmpegOlderDrivers: 'Para controladores NVIDIA anteriores a 610',
      ffmpegOlderDownloading: 'Descargando el de controladores NVIDIA anteriores a 610',
      conversions: 'Conversiones de vídeo',
      noLimit: 'sin límite',
      remuxes: 'Remuxados',
      maxHeight: 'Conversión hasta',
      transcodingOff: 'La conversión está desactivada en los ajustes.',
      databaseTitle: 'Base de datos',
      reachable: 'Responde',
      busy: 'Responde, ocupada',
      unreachable: 'No responde',
      size: 'Tamaño',
      cacheTitle: 'Caché de fuentes',
      cacheHelp:
        'Partes de los archivos reproducidos, guardadas en disco hasta el tamaño fijado en Ajustes › Reproducción, de un inicio al siguiente. Es normal que la caché esté llena: las partes leídas hace más tiempo dejan sitio, las de los títulos reproducidos de nuevo al final.',
      cacheUse: (used: string, limit: string) => `${used} de ${limit}`,
      imagesTitle: 'Caché de imágenes',
      imagesHelp:
        'Las imágenes que se reenvían a las aplicaciones, sus copias redimensionadas y las imágenes que dibuja Polyfin, guardadas en disco hasta su límite, primero se van las usadas hace más tiempo. Vaciarla hace que cada imagen se descargue, redimensione o dibuje de nuevo en su siguiente petición. Las miniaturas para avanzar, las imágenes subidas, las imágenes de las carpetas locales y el tema del reproductor web no forman parte de ella.',
      imagesFiles: 'Imágenes en disco',
      imagesMemory: 'En memoria',
      clearImages: 'Vaciar la caché de imágenes',
      imagesCleared: (images: string, bytes: string) =>
        `Caché de imágenes vaciada: ${images} imágenes, ${bytes} liberados en disco.`,
      sourcesOpen: 'Archivos abiertos',
      torrentPieces: 'De ellos, piezas de torrents',
      sourcesKept: 'Archivos conservados',
      hitRatio: 'Leído del disco',
      hitRatioValue: (percent: string, read: string) =>
        `${percent} de los ${read} leídos desde el inicio`,
      keptFor: (days: number) =>
        days > 0
          ? `Conservados ${days} días tras su última lectura, reinicios incluidos`
          : 'Vaciada en cada inicio',
      torrentsTitle: 'Torrents',
      torrentsHelp:
        'Los torrents que la reproducción está leyendo ahora, solo por su ruta. Un torrent se detiene cuando termina su reproducción: sin más pares, sin más compartición.',
      torrentRoute: {
        interface: 'Interfaz de red',
        proxy: 'Proxy SOCKS5',
        wireguard: 'Túnel WireGuard',
        '': 'Sin ruta',
      },
      torrentAddresses: 'Direcciones del túnel',
      torrentHandshake: 'Última negociación',
      torrentNoHandshake: 'Ninguna todavía',
      torrentsPlaying: 'Torrents en reproducción',
      torrentsPlayingOf: (playing: number, atOnce: number) => `${playing} de ${atOnce}`,
      torrentPeers: 'Pares',
      torrentUTPPeers: 'Pares por uTP',
      torrentsShared: 'Compartido desde el inicio',
      torrentOutageAt: (at: string) => `Corte a las ${at}`,
      torrentOutage: {
        interface: (span: string) =>
          `la interfaz de red no respondió durante ${span}; la reproducción continuó`,
        proxy: (span: string) => `el proxy no respondió durante ${span}; la reproducción continuó`,
        wireguard: (span: string) =>
          `el servidor WireGuard no respondió durante ${span}; la reproducción continuó`,
        '': (span: string) => `la ruta no respondió durante ${span}; la reproducción continuó`,
      },
      disksTitle: 'Espacio en disco',
      folders: {
        cache: 'caché',
        conversion: 'de conversión',
        reading: 'de archivos en lectura',
        recordings: 'grabaciones',
        backups: 'copias de seguridad',
      } as Record<string, string>,
      folderTitle: {
        cache: 'Carpeta de caché',
        conversion: 'Carpeta de conversión',
        reading: 'Carpeta de archivos en lectura',
        recordings: 'Carpeta de grabaciones',
        backups: 'Carpeta de copias de seguridad',
      } as Record<string, string>,
      free: (free: string) => `${free} libres`,
      notMeasured: 'No se puede medir aquí.',
      thumbnailsTitle: 'Miniaturas (trickplay)',
      thumbnailsOff:
        'Las miniaturas y las imágenes de capítulos están desactivadas en Ajustes › Miniaturas (trickplay).',
      waiting: (count: number, length: number) => `${count} de ${length} en espera`,
      working: 'Creando imágenes',
      idle: 'Inactivo',
      pausedHosts: 'Fuentes en pausa',
      noPausedHosts: 'No hay ninguna fuente en pausa.',
      localMade: 'Archivos locales con miniaturas',
      localCannot: 'Archivos locales que no pueden tenerlas',
      localFailed: 'Archivos locales con error',
      until: (time: string) => `hasta las ${time}`,
      ratingsTitle: 'Valoraciones de MDBList',
      ratingsHelp:
        'Las solicitudes que MDBList permite cada día a la clave de valoraciones del servidor, y las que quedan hasta su reinicio diario. Los títulos cuyas valoraciones no se conservan se consultan por lotes, en segundo plano.',
      requestsLeft: 'Solicitudes restantes hoy',
      requestsLeftOf: (left: string, limit: string) => `${left} de ${limit}`,
      notToldYet: 'Se sabrá en la próxima consulta a MDBList',
      resets: 'Reinicio diario',
      ratingsHeld: 'Nueva consulta',
      heldReasons: {
        limit: 'MDBList limita las solicitudes',
        refused: 'MDBList rechazó la clave',
        failed: 'MDBList no respondió',
      } as Record<string, string>,
      notHeld: 'Ahora',
      titlesWaiting: 'Títulos en espera',
      titlesKept: 'Títulos con valoraciones conservadas',
      artworkTitle: 'Ilustraciones',
      artworkHelp:
        'Las descargas de ilustraciones desde los servidores de imágenes de las extensiones que fallaron en la última hora. Una imagen fallida se vuelve a pedir más tarde, cada vez más tarde si sigue fallando; a un servidor que pide esperar no se le pide nada hasta entonces.',
      artworkFailed: 'Fallidas en la última hora',
      artworkKinds: {
        not_found: 'No encontradas',
        rate_limited: 'Pidieron ir más despacio',
        timeout: 'Tiempo agotado',
        server_error: 'Errores del servidor',
        other: 'Otros fallos',
      } as Record<string, string>,
      artworkHosts: 'Servidores que fallaron',
      artworkNoFailures: 'Ninguna descarga de ilustraciones falló en la última hora.',
      artworkWaiting: 'Servidores en espera',
      artworkNoWaiting: 'No se espera a ningún servidor.',
      artworkWaitingUntil: (time: string) => `sin peticiones hasta las ${time}`,
      artworkSparedUntil: (time: string) => `menos peticiones a la vez hasta las ${time}`,
      peopleTitle: 'Personas',
      peopleHelp:
        'Fotos y biografías de personas desde TMDB. Una persona se busca en cuanto el reparto de un título la muestra sin foto, o se abre su página.',
      peopleNoKey:
        'No hay ninguna clave API de TMDB guardada en Ajustes › Contenido: las personas y los repartos solo muestran lo que dan las extensiones. Una clave de una cuenta gratuita de TMDB aporta:',
      peopleNoKeyBrings: [
        'Fotos y biografías de las personas',
        'El reparto y el equipo de cada título desde TMDB, en el orden de los créditos, con fotos',
        'Páginas de personas con cada título de las bibliotecas en que aparecen',
        'Los títulos por los que TMDB conoce mejor a cada persona, en su página, más allá de las bibliotecas',
        'Pósteres de películas y series cuya extensión no da ninguno',
        'Colecciones en las apps de Silo',
        'Imágenes de TMDB en «Edit images»',
      ],
      peopleNoKeyLink: 'Añadir la clave en Ajustes › Contenido',
      tmdbKey: 'Clave API de TMDB',
      tmdbKeySaved: 'Guardada',
      peopleFound: 'Encontradas en TMDB',
      peopleNotFound: 'No encontradas',
      peopleFailing: 'Búsquedas fallidas',
      peopleWaiting: 'Búsquedas en espera',
      tmdbLimited: 'Último límite de TMDB',
      tmdbNeverLimited: 'Ninguno desde que se inició el servidor',
      tmdbLimitedAt: (time: string, wait: string) =>
        wait ? `${time}, pidió esperar ${wait}` : time,
      backupTitle: 'Copias de seguridad',
      backupOff:
        'Las copias de seguridad están desactivadas. Actívelas en Ajustes › Copias de seguridad.',
      backup: {
        result: 'Última ejecución',
        none: 'Aún no hay ninguna copia de seguridad',
        succeeded: 'Correcta',
        failed: 'Fallida',
        made: 'Última copia de seguridad realizada',
        file: 'Archivo',
        size: 'Tamaño',
        next: 'Próxima copia de seguridad',
        runHint:
          'Ejecute «Hacer copia de seguridad de la base de datos» en la página Programación para hacerla ahora.',
      },
      processTitle: 'Polyfin',
      version: 'Versión',
      uptime: 'En ejecución desde hace',
      memory: 'Memoria',
      heap: 'En uso',
      goroutines: 'Goroutines',
      goroutinesDownload: 'Descargar las goroutines',
      goroutinesHelp:
        'Cuando una solicitud nunca recibe respuesta, descarga lo que está haciendo el servidor y envíalo con tu informe. No contiene direcciones ni secretos.',
      lastCrash: 'Último fallo',
      noCrash: 'Ninguno',
      lastCrashHelp:
        'El comienzo del rastro del error que detuvo Polyfin por última vez, leído al reiniciar. De las direcciones solo queda el host, y los tokens y claves se ocultan.',
      secretsTitle: 'Claves almacenadas',
      secretsHelp:
        'Las claves del servidor, los tokens y claves de seguimiento de los usuarios, y las contraseñas de los recursos compartidos de red, cifrados en la base de datos con POLYFIN_SECRET_KEY (openssl rand -base64 32).',
      encryption: 'Cifrado',
      encrypted: 'Activado',
      notEncrypted: 'Desactivado: POLYFIN_SECRET_KEY no está definida',
      storedPlain: 'Almacenadas sin cifrar',
      unreadable: 'No se pueden descifrar',
      noneUnreadable: 'Ninguna',
      proxiesTitle: 'Proxies conocidos',
      proxiesHelp:
        'Los nombres de host indicados en Proxies conocidos, resueltos en cada cambio de los ajustes, cada minuto y en cuanto una dirección desconocida reenvía solicitudes. Cada dirección a la que se resuelve un nombre se considera de confianza como proxy.',
      resolvesToNothing: 'No se resuelve a ninguna dirección',
      secretNames: {
        publicMetaDbKey: 'Clave de PublicMetaDB',
        theIntroDbKey: 'Clave de TheIntroDB',
        mdblistRatingsKey: 'Clave API de MDBList para valoraciones',
        tmdbKey: 'Clave API de TMDB',
        traktClientSecret: 'Secreto de cliente de Trakt',
        lastFmSecret: 'Secreto compartido de Last.fm',
        aniListClientSecret: 'Secreto de cliente de AniList',
        myAnimeListClientSecret: 'Secreto de cliente de MyAnimeList',
        smtpPassword: 'Contraseña SMTP',
        backupPassphrase: 'Frase de contraseña de las copias de seguridad',
        torrentProxyPassword: 'Contraseña del proxy SOCKS5 de los torrents',
        torrentWireGuard: 'Configuración de WireGuard de los torrents',
        metricsToken: 'Token de métricas',
        updateToolToken: 'Token de la herramienta de actualización',
      },
      connectionOf: (service: string, user: string) => `conexión de ${service} de ${user}`,
      targetOf: (target: string, user: string) =>
        `destino de notificaciones «${target}» de ${user}`,
      serverTargetOf: (target: string) => `destino de notificaciones del servidor «${target}»`,
      sharePasswordOf: (folder: string) => `contraseña o clave del recurso compartido «${folder}»`,
      destinationSecretOf: (name: string) =>
        `contraseña o clave del destino de las copias de seguridad «${name}»`,
      certificateKeys: 'claves del certificado de Let’s Encrypt',
      twoStepOf: (user: string) => `clave del inicio de sesión en dos pasos de ${user}`,
      addressOf: (name: string) => `dirección de «${name}»`,
      guideAddressOf: (name: string) => `dirección de la guía de programación de «${name}»`,
      noAddonsHint: 'Añada una extensión de Stremio en Contenido › Fuentes.',
      noIptvHint: 'Añada una cuenta IPTV en Contenido › Fuentes.',
      noGuides: 'No hay ninguna guía de programación.',
      noGuidesHint:
        'Añada una guía de programación a un catálogo de TV en Contenido › Televisión en vivo.',
    },
    logs: {
      title: 'Registros',
      description:
        'Las últimas líneas del registro del servidor, guardadas en memoria. De las direcciones solo se conserva el host, y las contraseñas, tokens y claves se ocultan.',
      follow: 'Seguir',
      pause: 'Pausar',
      level: 'Nivel',
      levels: {
        all: 'Todos',
        info: 'Información y superior',
        warn: 'Advertencias y errores',
        error: 'Solo errores',
      },
      search: 'Buscar',
      download: 'Descargar',
      clear: 'Limpiar la vista',
      empty: 'Aún no hay ninguna línea.',
      noMatch: 'Ninguna línea coincide.',
      shown: (shown: number, total: number) => `Se muestran ${shown} de ${total} líneas.`,
      following: 'Siguiendo: las nuevas líneas aparecen cada 2 segundos.',
      paused: 'En pausa: las líneas escritas mientras tanto aparecerán al volver a seguir.',
      detailedHint:
        'Las líneas de depuración aparecen al activar «Registro detallado», en Ajustes › Diagnóstico.',
      region: 'Registro del servidor',
      emptyHint: 'Las líneas aparecen aquí a medida que el servidor las escribe.',
      noMatchHint: 'Elija otro nivel o modifique la búsqueda.',
      filters: 'Filtrar el registro',
    },
  },
}

export default system
