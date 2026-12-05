import type en from '../en/settings'
import type { RangeText } from '../en/settings'

const settings: typeof en = {
  settings: {
    tracking: {
      description:
        'Cada usuario puede conectar sus propias cuentas de Trakt, Simkl, MDBList, PublicMetaDB, AniList y MyAnimeList desde su página Mi cuenta, y Polyfin informa a esos servicios de lo que ve; Last.fm y ListenBrainz reciben las canciones que reproduce. Trakt, Simkl, AniList, MyAnimeList y Last.fm necesitan antes una aplicación de este servidor, que se configura aquí. MDBList, PublicMetaDB y ListenBrainz no necesitan nada.',
      traktSetup:
        'Cree una aplicación en developer.trakt.tv, en My Apps: vincule su cuenta de GitHub, que Trakt pide a todo desarrollador, y luego cree una aplicación de tipo Development, con cualquier nombre y la URI de redirección indicada abajo. En sus Members, añada el nombre de usuario de Trakt de cada usuario que vaya a conectarse, 16 como máximo (usted siempre puede iniciar sesión). Luego copie aquí su client ID, y su client secret si Trakt muestra uno.',
      traktOlderApps:
        'Las aplicaciones creadas antes de octubre de 2026 siguen funcionando con su client secret y su URI de redirección, urn:ietf:wg:oauth:2.0:oob; vincúleles su cuenta de GitHub antes del 1 de enero de 2027, o Trakt dejará de permitir el acceso a los usuarios. Una cuenta gratuita de Trakt conecta una sola aplicación de la comunidad a la vez: un usuario que ya haya conectado otra debe desconectarla en Trakt, en Settings › Connected apps, o usar Trakt VIP.',
      redirectUri: 'URI de redirección que debe introducirse en la aplicación',
      traktClientId: 'Client ID de Trakt',
      traktClientIdHelp:
        'Déjelo vacío para desactivar Trakt. Los usuarios podrán conectarse cuando se haya guardado el client ID.',
      traktClientSecret: 'Client secret de Trakt',
      traktClientSecretHelp:
        'Opcional: solo las aplicaciones creadas antes de octubre de 2026 tienen uno.',
      simklSetup:
        'Cree una aplicación en simkl.com, en Settings, Developer, Create new app, del tipo «TV, devices & command line» (el AUTH V2 de Simkl; no necesita URI de redirección, y se rechazan los client ID de las aplicaciones AUTH V1 antiguas). Póngale cualquier nombre y copie aquí su client ID.',
      simklClientId: 'Client ID de Simkl',
      simklClientIdHelp: 'Déjelo vacío para desactivar Simkl. No se necesita client secret.',
      lastFmSetup:
        'Cree una cuenta de API en last.fm, en last.fm/api/account/create. Póngale cualquier nombre y deje vacía su callback URL: los usuarios autorizan a Polyfin en Last.fm, y el propio Polyfin solicita su sesión a Last.fm. Después, copie aquí su clave API y su secreto compartido.',
      lastFmApiKey: 'Clave API de Last.fm',
      lastFmApiKeyHelp:
        'Déjelo vacío para desactivar Last.fm. Los usuarios podrán conectarse cuando se hayan guardado la clave API y el secreto compartido.',
      lastFmSecret: 'Secreto compartido de Last.fm',
      lastFmSecretHelp:
        'Se muestra en la página de su cuenta de API en last.fm, debajo de la clave API.',
      aniListSetup:
        'Cree una aplicación en anilist.co, en Settings, Developer, Create New Client. Póngale cualquier nombre y, como URL de redirección, la dirección que aparece abajo, donde AniList muestra a los usuarios el código que pegan en Polyfin. Después, copie aquí su client ID y su client secret.',
      aniListClientId: 'Client ID de AniList',
      aniListClientIdHelp:
        'Déjelo vacío para desactivar AniList. Los usuarios podrán conectarse cuando se hayan guardado el client ID y el client secret.',
      aniListClientSecret: 'Client secret de AniList',
      aniListClientSecretHelp:
        'Se muestra en la página de la aplicación en anilist.co, debajo del client ID.',
      myAnimeListSetup:
        'Cree una aplicación en myanimelist.net, en Account Settings, API, Create ID, del tipo «web». Póngale cualquier nombre y, como URL de redirección, la dirección que aparece abajo: MyAnimeList devuelve allí el navegador de los usuarios cuando autorizan a Polyfin. Solo sus navegadores necesitan poder acceder a ella. Después, copie aquí su client ID y su client secret.',
      myAnimeListRedirectHelp:
        'La dirección pública de este servidor, en Ajustes › Notificaciones; si no hay, la dirección que utiliza ahora.',
      myAnimeListClientId: 'Client ID de MyAnimeList',
      myAnimeListClientIdHelp:
        'Déjelo vacío para desactivar MyAnimeList. Los usuarios podrán conectarse cuando se hayan guardado el client ID y el client secret.',
      myAnimeListClientSecret: 'Client secret de MyAnimeList',
      myAnimeListClientSecretHelp:
        'Se muestra en la página de la aplicación en myanimelist.net, debajo del client ID.',
    },
    title: 'Ajustes',
    description: 'Opciones que se aplican a todo el servidor.',
    serverName: 'Nombre del servidor',
    serverNameHelp: (r: RangeText) =>
      `De ${r.min} a ${r.max} caracteres; se muestra en las aplicaciones de Jellyfin.`,
    quickConnect: 'Permitir Quick Connect',
    quickConnectHelp:
      'Permite que las aplicaciones de televisión y móvil inicien sesión con un código aprobado aquí: 6 dígitos en las aplicaciones de Jellyfin, 8 en las aplicaciones de Silo para televisor mientras estén permitidas.',
    language: 'Idioma de los nombres generados',
    languageHelp:
      'Polyfin asigna él mismo algunos nombres en las aplicaciones de Jellyfin: las temporadas («Temporada 1», «Especiales»), los episodios sin título y el tipo que se añade a las bibliotecas que comparten nombre («Populares (Películas)»).',
    ratingCountry: 'País de las clasificaciones',
    ratingCountryHelp:
      'Polyfin muestra y juzga la clasificación de cada título para este país: las aplicaciones muestran su clasificación allí, como VM14 en Italia, y los límites de edad de los usuarios se eligen entre sus clasificaciones. Cambiarlo puede suavizar o endurecer límites, ya que un título puede estar clasificado allí para un público más joven o mayor. Los títulos se vuelven a leer con el tiempo, así que sus clasificaciones cambian poco a poco.',
    legacyAuthorization: 'Permitir la autorización heredada',
    legacyAuthorizationHelp:
      'Acepta las antiguas cabeceras X-Emby-*, el parámetro api_key y el esquema Emby para las aplicaciones que todavía los necesitan. Desactivado de forma predeterminada, como en Jellyfin 12.4.',
    siloApps: 'Permitir las aplicaciones de Silo',
    siloAppsHelp:
      'Permite que las aplicaciones de Silo para iPhone, iPad, Apple TV, Mac y Android inicien sesión y reproduzcan, mediante la API de Silo en /api/v2, como las aplicaciones de Jellyfin, dentro de los límites de cada usuario. Desactivado, esa API no responde.',
    moonfin: 'Servir el compañero de Moonfin',
    moonfinHelp:
      'Las aplicaciones de Moonfin encuentran entonces el compañero propio de Polyfin: los ajustes de cada usuario sincronizados entre sus dispositivos, las valoraciones de MDBList y los extras de TMDB. Las demás aplicaciones no notan ningún cambio. Cada usuario puede ajustarse aparte en su página, en Usuarios.',
    moonfinDefaults: {
      title: 'Valores predeterminados de Moonfin',
      help: 'Los ajustes que toman las aplicaciones de Moonfin para lo que un usuario nunca ajustó. Global vale para todos los dispositivos; TV, Escritorio y Móvil prevalecen sobre él en ese tipo de dispositivo.',
      profiles: 'Perfiles',
      count: (count: number) =>
        count === 0
          ? 'Ningún ajuste definido'
          : count === 1
            ? '1 ajuste definido'
            : `${count} ajustes definidos`,
      take: 'Tomar de una cuenta',
      takeTitle: (profile: string) => `Tomar el perfil ${profile} de una cuenta`,
      takeHelp: (profile: string) =>
        `Los ajustes sincronizados de una cuenta, en el perfil elegido, sustituyen a los valores predeterminados del perfil ${profile}, cambios sin guardar incluidos. Las claves de API y los elementos ocultos propios de la cuenta se dejan fuera.`,
      account: 'Cuenta',
      from: 'Su perfil',
      copy: 'Copiar',
      copied: (profile: string) =>
        `Valores predeterminados del perfil ${profile} tomados de la cuenta.`,
      noAccounts:
        'Ninguna cuenta tiene aún ajustes sincronizados. Configure primero Moonfin en una cuenta.',
      editor: (profile: string) => `Valores predeterminados del perfil ${profile} en JSON`,
      editorHelp:
        'Un objeto JSON de los ajustes de Moonfin, con sus nombres en la aplicación. Un ajuste que falta queda a elección del usuario. Las claves de API y los elementos ocultos propios de un usuario nunca se guardan aquí.',
      notObject: 'Escriba un objeto JSON, entre { y }.',
      apply: 'Aplicar a los usuarios',
      applyHelp:
        'Escribe los valores predeterminados guardados en los ajustes de cada usuario que sincronizó, cada perfil en el mismo perfil.',
      saveFirst:
        'Guarde o descarte primero los cambios: los usuarios reciben los valores guardados.',
      applyTitle: '¿Aplicar los valores predeterminados a los usuarios?',
      applyIntro:
        'Los valores predeterminados guardados van a los ajustes de cada usuario que sincronizó, cada perfil al mismo.',
      applyMode: 'Modo',
      merge: 'Combinar',
      reset: 'Sustituir',
      mergeHelp:
        'Cada ajuste que definen los valores predeterminados toma su valor; los usuarios conservan sus demás ajustes.',
      resetHelp:
        'Los ajustes de cada usuario pasan a ser los valores predeterminados; solo se quedan sus claves de API y sus elementos ocultos. No se puede deshacer.',
      applyConfirm: 'Aplicar',
      applied: (count: number) =>
        count === 0
          ? 'Ningún usuario tenía ajustes sincronizados.'
          : count === 1
            ? '1 usuario actualizado.'
            : `${count} usuarios actualizados.`,
    },
    moonfinMessages: {
      title: 'Mensajes a las apps de Moonfin',
      help: 'Avisos para los usuarios de las apps de Moonfin, mostrados en su ventana de mensajes en este orden. Cada usuario recibe solo los mensajes destinados a él, entre sus fechas, aunque su app estuviera cerrada cuando los escribió.',
      loading: 'Cargando los mensajes…',
      empty: 'Ningún mensaje',
      emptyHint:
        'Escriba un mensaje para avisar a los usuarios de un cambio, un mantenimiento o una novedad.',
      add: 'Escribir un mensaje',
      addTitle: 'Escribir un mensaje',
      editTitle: (name: string) => `Editar ${name}`,
      untitled: 'Mensaje sin título',
      edit: 'Editar',
      delete: 'Eliminar',
      deleteTitle: (name: string) => `¿Eliminar ${name}?`,
      deleteBody:
        'El mensaje desaparece al instante de las apps de los usuarios a los que iba destinado.',
      deleted: (name: string) => `${name} eliminado.`,
      saved: (name: string) => `${name} guardado. Las apps abiertas lo muestran al instante.`,
      create: 'Enviar',
      creating: 'Enviando…',
      titleLabel: 'Título',
      body: 'Mensaje',
      bodyHelp: (length: number, max: number) =>
        `Markdown: **negrita**, *cursiva*, listas, [enlaces](https://…). ${length} de ${max} caracteres.`,
      noText: 'Escriba un título o un mensaje.',
      preview: 'Vista previa',
      previewEmpty: 'El mensaje aparece aquí a medida que lo escribe.',
      color: 'Color',
      colors: { white: 'Blanco', blue: 'Azul', green: 'Verde', yellow: 'Amarillo', red: 'Rojo' },
      delivery: 'Cómo llega',
      deliveries: { inbox: 'Indicador en el menú', popup: 'Se abre solo' },
      deliveryHelp: {
        inbox: 'El botón de mensajes lo muestra sin leer hasta que el usuario lo abre.',
        popup: 'La ventana de mensajes se abre sola, una vez, en cuanto la app lo recibe.',
      },
      audience: 'Para',
      audiences: { all: 'Todos', users: 'Usuarios elegidos', admins: 'Administradores' },
      noUser: 'Elija al menos un usuario.',
      users: 'Usuarios',
      findUser: 'Buscar un usuario',
      chosenCount: (count: number) =>
        count === 0
          ? 'Ningún usuario elegido'
          : count === 1
            ? '1 usuario elegido'
            : `${count} usuarios elegidos`,
      noUserFound: 'Ningún usuario tiene este nombre.',
      administrator: 'Administrador',
      dates: 'Cuándo',
      start: 'Desde',
      end: 'Hasta',
      datesHelp: 'En su zona horaria. Vacío: desde ahora y sin fin.',
      dateOrder: 'El fin debe ser posterior al inicio.',
      link: 'Botón de enlace',
      linkHelp: 'Opcional: un botón bajo el mensaje que abre una dirección web.',
      linkLabel: 'Texto del botón',
      linkUrl: 'Dirección',
      linkInvalid: 'Escriba una dirección que empiece por http:// o https://.',
      linkHalf: 'Dé al botón un texto y una dirección, o ninguno de los dos.',
      shownToAll: 'Para todos',
      shownToAdmins: 'Para los administradores',
      shownToUsers: (names: string[]) =>
        names.length <= 3
          ? `Para ${names.join(', ')}`
          : `Para ${names.slice(0, 2).join(', ')} y ${names.length - 2} más`,
      someone: 'un usuario desconocido',
      from: (date: string) => `desde el ${date}`,
      until: (date: string) => `hasta el ${date}`,
      popupBadge: 'Se abre solo',
      states: { scheduled: 'Programado', ended: 'Terminado' },
    },
    updateCheck: 'Buscar nuevas versiones',
    updateCheckHelp:
      'Una vez al día, y poco después del arranque, Polyfin consulta a GitHub su última versión publicada, enviando solo su propia versión. Si hay una más reciente, se muestra en Inicio y en Sistema › Estado del sistema, y se envía a las notificaciones de «Nueva versión». Si está desactivado, Polyfin nunca contacta con GitHub.',
    includePrereleases: 'Incluir versiones preliminares',
    includePrereleasesHelp:
      'La búsqueda de nuevas versiones y las actualizaciones de Polyfin Desktop también tienen en cuenta las versiones preliminares, como 1.4.0-rc.1: si hay una más reciente, se muestra en Inicio y en Sistema › Estado del sistema, y Polyfin Desktop ofrece instalarla. Las versiones preliminares sirven para probar lo que viene y pueden tener errores. Si está desactivado, solo cuentan las versiones publicadas.',
    restartConfirmed: 'Polyfin se vuelve a iniciar cuando se detiene',
    restartConfirmedHelp:
      'Actívelo cuando el contenedor de Polyfin tenga una política de reinicio que lo vuelva a iniciar, como unless-stopped, always u on-failure, o cuando lo haga su gestor de servicios. Polyfin no puede ver la política de reinicio de su contenedor sin el socket de Docker, que nunca recibe: mientras esté desactivado, Reiniciar en Inicio avisa de que Polyfin podría no volver.',
    updateToolUrl: 'Dirección de la herramienta de actualización',
    updateToolUrlHelp:
      'La API de actualización de una herramienta que ejecuta junto a Polyfin para actualizar su contenedor, como http://updater:8080/v1/update. Actualizar ahora, en Inicio, le envía una petición POST sin cuerpo. Vacía, el botón no se muestra.',
    updateToolToken: 'Token de la herramienta de actualización',
    updateToolTokenHelp:
      'Se envía como cabecera Authorization: Bearer con cada petición, si la herramienta lo pide. Se cifra si el servidor tiene una POLYFIN_SECRET_KEY, como los demás secretos, y se guarda tal cual si no.',
    localDiscovery: 'Responder a la detección en la red local',
    localDiscoveryHelp:
      'Las aplicaciones de Jellyfin y Emby que buscan servidores en la red local encuentran Polyfin y lo muestran, sin necesidad de escribir su dirección. Preguntan por el puerto UDP 7359, y Polyfin solo responde a direcciones de la red local. Se aplica al instante, sin reiniciar. En Docker, requiere la red del host o publicar el puerto 7359/udp: consulte la documentación de instalación.',
    localAddress: 'Dirección en la red local',
    localAddressHelp:
      'La dirección con la que las aplicaciones de la red local acceden a Polyfin, como http://192.168.1.10:8096. Las respuestas de detección la facilitan, y las aplicaciones de Jellyfin la toman como la dirección local del servidor. Si está vacía, las respuestas dan la dirección de la interfaz de red que llega a la aplicación, lo cual es correcto salvo que Polyfin se ejecute en una red bridge de Docker: en ese caso, introduzca la dirección del host y el puerto de Polyfin.',
    torrents: {
      description:
        'Algunas extensiones muestran torrents en lugar de enlaces. Polyfin puede reproducirlos: solo se une al enjambre de un torrent mientras una reproducción lo lee, y mantiene todo su tráfico en una única ruta, una interfaz de red como la de una VPN, un proxy SOCKS5 o un túnel WireGuard que el propio Polyfin ejecuta. Nunca se envía nada por otro camino. Las piezas se guardan dentro del Espacio en disco para archivos en lectura, en Ajustes › Reproducción.',
      play: 'Reproducir transmisiones torrent',
      playHelp:
        'Desactivado de forma predeterminada. Reproducir un torrent lo descarga de otros pares y comparte lo descargado mientras el límite de subida lo permita: usted es responsable de lo que este servidor descarga y comparte. Los usuarios también necesitan Puede reproducir transmisiones torrent, en su página de Usuarios. Requiere una ruta.',
      route: 'Ruta',
      routeHelp:
        'Todos los sockets de torrent, para pares, trackers y la DHT, salen únicamente por aquí. Cuando no está disponible, las versiones torrent siguen en la lista pero no se inician: una reproducción las pasa por alto, y un torrent que ya se reproduce continúa durante una interrupción breve. Sistema › Estado del sistema indica el motivo.',
      routeHelpNoInterface:
        'Todos los sockets de torrent, para pares, trackers y la DHT, salen únicamente por aquí. Este sistema no vincula sockets a una interfaz de red, algo que solo hace Linux, como ocurre en Polyfin Desktop para Windows y macOS: un proxy SOCKS5 o un túnel WireGuard lleva los torrents. Cuando no está disponible, las versiones torrent siguen en la lista pero no se inician: una reproducción las pasa por alto, y un torrent que ya se reproduce continúa durante una interrupción breve. Sistema › Estado del sistema indica el motivo.',
      routes: { interface: 'Interfaz de red', proxy: 'Proxy SOCKS5', wireguard: 'Túnel WireGuard' },
      interface: 'Interfaz de red para torrents',
      interfaceHelp:
        'Su nombre, como wg0. Todos los sockets de torrent se vinculan a ella, y los nombres de los trackers se resuelven a través de ella. Solo Linux. En Docker, el contenedor debe ver la interfaz: consulte la documentación de torrents.',
      proxy: 'Proxy SOCKS5 para torrents',
      proxyHelp:
        'Su dirección y puerto, como 10.0.0.2:1080. Los pares y los trackers HTTP pasan por su CONNECT. Los trackers UDP, la DHT y uTP necesitan su UDP ASSOCIATE y, sin él, permanecen desactivados. A través de un proxy, ningún par puede conectarse de entrada.',
      proxyUser: 'Usuario del proxy',
      proxyUserHelp: 'Vacío si el proxy no lo pide.',
      proxyPassword: 'Contraseña del proxy',
      proxyPasswordHelp: 'Se guarda cifrada cuando POLYFIN_SECRET_KEY está definida.',
      wireGuard: 'Configuración de WireGuard',
      wireGuardHelp:
        'Pegue el .conf que su proveedor de VPN da para WireGuard. Polyfin ejecuta el túnel por sí mismo, solo para los torrents, sin nada que configurar en este sistema. Los nombres de los trackers se resuelven a través del túnel con sus servidores DNS, nunca de otro modo. Ningún par puede conectarse desde fuera. Se guarda cifrada cuando POLYFIN_SECRET_KEY está definida, y no se vuelve a mostrar.',
      wireGuardSaved: (endpoint: string, addresses: string) =>
        `Hay una configuración guardada: servidor ${endpoint}, direcciones ${addresses}.`,
      wireGuardDns: (servers: string) =>
        `Los nombres de los trackers los resuelve ${servers}, a través del túnel.`,
      wireGuardNoDns:
        'No indica ningún servidor DNS: no se llega a los trackers designados por un nombre de host, sí a los designados por una dirección.',
      wireGuardReplace: 'Pegue otra configuración para sustituir la guardada.',
      downloadLimit: 'Límite de descarga (Mbps)',
      downloadLimitHelp: (r: RangeText) =>
        `0 significa sin límite. De 0 a ${r.max}; ${r.default} de forma predeterminada.`,
      uploadLimit: 'Límite de subida (Mbps)',
      uploadLimitHelp: (r: RangeText) =>
        `Con 0 no se comparte nada, y los pares favorecen a quienes comparten, así que el inicio puede ser más lento. Se deja de compartir cuando termina la reproducción. De 0 a ${r.max}; ${r.default} de forma predeterminada.`,
      atOnce: 'Torrents a la vez',
      atOnceHelp: (r: RangeText) =>
        `Cuántos torrents pueden funcionar a la vez, para todos los usuarios juntos. En el límite, un título reproduce otra de sus versiones que no sea un torrent, o se indica que no se puede reproducir por ahora; un lugar se libera cuando un torrent se detiene, 30 segundos después de su reproducción, o enseguida cuando el mismo dispositivo o usuario reproduce otro título. 0 significa sin límite. De 0 a ${r.max}; ${r.default} de forma predeterminada.`,
      trackers: 'Trackers añadidos a cada torrent',
      trackersHelp: (r: RangeText) =>
        `URL de anuncio, una por línea, como udp://tracker.example:1337/announce. Polyfin les pide los pares de cada torrent, además de los trackers que indica su extensión: así, un torrent que la extensión lista sin ninguno no depende solo de la DHT. HTTP, HTTPS y UDP; ${r.max} como máximo. Un torrent privado solo pregunta a sus propios trackers. Vacío de forma predeterminada: Polyfin no incluye ninguna lista.`,
    },
    dlna: {
      title: 'DLNA',
      description:
        'Los televisores, receptores, consolas y reproductores de la red local que no tienen aplicación de Jellyfin pueden explorar y reproducir las bibliotecas mediante DLNA. Un dispositivo no puede iniciar sesión: cada uno muestra las bibliotecas del usuario elegido para él, con los límites de ese usuario.',
      share: 'Compartir bibliotecas mediante DLNA',
      shareHelp:
        'Anuncia Polyfin a los dispositivos de la red local en el puerto UDP 1900 y solo les responde a ellos. Se aplica de inmediato, sin reiniciar. En Docker, requiere la red del host o una red que dé al contenedor su propia dirección: consulte la documentación de DLNA.',
      name: 'Nombre en la red',
      nameHelp:
        'El nombre con el que los dispositivos muestran Polyfin. Si se deja vacío, el nombre del servidor.',
      newDevicesUser: 'Mostrar a los dispositivos nuevos las bibliotecas de',
      newDevicesUserHelp:
        'El usuario cuyas bibliotecas muestra un dispositivo detectado por primera vez. Con «Nadie», un dispositivo nuevo ve un servidor vacío hasta que se le elija un usuario más abajo.',
      noOne: 'Nadie',
      markPlayed: 'Marcar como visto lo que reproducen los dispositivos DLNA',
      markPlayedHelp:
        'Los dispositivos no informan de su posición: un título cuenta como visto cuando el dispositivo ha leído más allá de «Marcar como visto después de (%)». Los dispositivos leen por adelantado, así que un título puede marcarse antes de tiempo.',
      devices: 'Dispositivos',
      devicesEmpty: 'Ningún dispositivo ha solicitado nada todavía.',
      device: 'Dispositivo',
      address: 'Dirección',
      model: 'Modelo',
      lastSeen: 'Visto por última vez',
      showsLibrariesOf: 'Muestra las bibliotecas de',
      blocked: 'Bloqueado',
      profile: 'Perfil',
      automaticProfile: (name: string) => `Automático (${name})`,
      forget: 'Olvidar',
      profiles: 'Perfiles',
      profilesHelp:
        'Los perfiles usan el formato XML del complemento DLNA de Jellyfin. Un dispositivo recibe el primero que coincide con lo que envía, primero los perfiles añadidos y, si no, el genérico.',
      builtin: 'Integrado',
      addProfile: 'Añadir un perfil',
      replaceProfile: 'Reemplazar',
      removeProfile: 'Eliminar',
      profileXml: 'XML del perfil',
      devicesHelp:
        'Los dispositivos de la red local que han solicitado algo a Polyfin, del más reciente al más antiguo, cada uno identificado por su dirección. Los cambios se aplican de inmediato.',
      devicesLabel: 'Dispositivos DLNA',
      automatic: 'Automático',
      deviceSaved: (name: string) => `${name} guardado.`,
      forgetTitle: (name: string) => `¿Olvidar ${name}?`,
      forgetBody:
        'Polyfin olvida el usuario, el bloqueo y el perfil elegidos para él. Si vuelve a solicitar algo, será un dispositivo nuevo y mostrará las bibliotecas del usuario elegido para los dispositivos nuevos.',
      forgotten: (name: string) => `${name} olvidado.`,
      profilesLabel: 'Perfiles DLNA',
      added: 'Añadido',
      viewXml: 'Ver XML',
      profileXmlHelp:
        'Pegue el XML de un perfil creado para el complemento DLNA de Jellyfin o abra su archivo.',
      openFile: 'Abrir un archivo',
      add: 'Añadir',
      adding: 'Añadiendo…',
      replacing: 'Reemplazando…',
      profileAdded: (name: string) => `Perfil ${name} añadido.`,
      profileReplaced: (name: string) => `Perfil ${name} reemplazado.`,
      removeTitle: (name: string) => `¿Eliminar el perfil ${name}?`,
      removeBody:
        'A los dispositivos a los que se impone se les volverá a elegir el perfil según lo que envían.',
      profileRemoved: (name: string) => `Perfil ${name} eliminado.`,
    },
    metrics: 'Exponer métricas',
    metricsHelp:
      'Sirve las métricas de Polyfin a Prometheus en /metrics: reproducciones, conversiones, solicitudes a extensiones, importaciones, notificaciones, solicitudes HTTP, escaneos, la base de datos, el espacio en disco y el proceso. No incluyen ningún usuario, título, dirección ni dispositivo. Prometheus envía el token de métricas con cada solicitud; sin él, /metrics responde 401 y, mientras esta opción esté desactivada, 404.',
    metricsToken: 'Token de métricas',
    metricsTokenHelp:
      'Polyfin lo crea la primera vez que se activan las métricas. Prometheus lo envía como token bearer: consulte la documentación de administración para ver una configuración de recogida.',
    metricsTokenPending: 'Polyfin creará el token de métricas al guardar.',
    newMetricsToken: 'Crear un token nuevo',
    newMetricsTokenTitle: '¿Crear un token de métricas nuevo?',
    newMetricsTokenConfirm:
      'El token actual deja de funcionar de inmediato: Prometheus necesitará el nuevo para leer las métricas.',
    newMetricsTokenMade: 'Nuevo token de métricas creado',
    signingSecret: 'Secreto de firma',
    signingSecretHelp:
      'Polyfin firma las direcciones que da a las aplicaciones para reproducir y para mostrar imágenes, con un secreto guardado en su base de datos. Con POLYFIN_SECRET_KEY, una copia de la base de datos por sí sola no firma nada; sin ella, el secreto es tan legible como el resto de la base de datos. Cree uno nuevo si una copia de la base de datos o una copia de seguridad ha podido llegar a otras manos: Polyfin se reinicia, y todas las direcciones firmadas antes dejan de funcionar.',
    newSigningSecret: 'Crear un secreto de firma nuevo',
    legacyWarningTitle: 'Advertencia de seguridad',
    legacyWarning:
      'Los métodos heredados pueden enviar credenciales en las URL, que acaban en los registros, el historial del navegador y los proxies. Active esta opción solo si una aplicación que usa no puede iniciar sesión de otro modo.',
    prepareAhead: 'Preparar la reproducción por adelantado',
    prepareAheadHelp:
      'Polyfin lee el archivo en cuanto se abre la página de un título y prepara el siguiente episodio cerca del final del actual, para que la reproducción empiece al instante. También obtiene por adelantado las versiones de los títulos de «Seguir viendo» y «A continuación», y de los primeros títulos de las demás filas de inicio, para que sus páginas las muestren de inmediato. Esto envía algunas solicitudes más a sus fuentes, también para títulos que se abren pero no se reproducen, y unas pocas decenas por hora como máximo a cada complemento para las demás filas.',
    transcoding: 'Conversión (transcodificación)',
    transcodingHelp:
      'Vuelve a codificar el vídeo y el audio para las aplicaciones que no pueden reproducir un archivo tal cual. Si está desactivada, las aplicaciones reproducen los archivos tal cual o simplemente reempaquetados sin recodificar, y un título que una aplicación no pueda reproducir así no se iniciará en ella. Esto incluye las grabaciones convertidas a HEVC en aplicaciones que no reproducen HEVC.',
    analysisTimeout: 'Tiempo máximo para analizar una versión',
    analysisTimeoutHelp: (r: RangeText) =>
      `Antes de una primera reproducción, Polyfin analiza el archivo o el canal para saber cómo reproducirlo. Si la fuente no responde en este número de segundos, Polyfin descarta esa versión y pasa a la siguiente. Un número menor pasa antes a la siguiente, pero puede descartar fuentes lentas que habrían funcionado. Un canal se analiza durante 8 segundos como máximo. De ${r.min} a ${r.max} segundos; ${r.default} de forma predeterminada.`,
    versionAttempts: 'Versiones probadas cuando una no funciona',
    versionAttemptsHelp: (r: RangeText) =>
      `Cuando una aplicación reproduce un título sin elegir versión, Polyfin prueba las versiones en orden hasta que una funciona, pero no analiza más de este número. También se prueban las versiones ya analizadas, ya que no cuestan nada. Un número mayor encuentra con más frecuencia una versión que funcione, pero un título que no se reproduce tarda más en indicarlo. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    preferDirectPlay: 'Preferir versiones que la aplicación reproduce sin conversión',
    preferDirectPlayHelp:
      'Cuando una aplicación reproduce un título sin elegir versión, Polyfin escoge la versión que menos le cuesta reproducir a la aplicación: tal cual, luego simplemente reempaquetada, luego con solo el audio convertido, luego con el vídeo convertido, un archivo dentro del límite de tasa de bits de la aplicación antes que uno por encima. Las versiones del mismo coste conservan su orden, y una versión más barata solo se elige si reproduce igual de bien los idiomas del usuario. Una vez que una aplicación ha reproducido algo desde que se inició el servidor, sus menús de versiones también muestran las versiones en ese orden, para que la reproducción empiece por la versión que muestra el menú. Los usuarios con «Reproducir primero los archivos locales» conservan primero sus archivos locales. Las versiones aún no analizadas cuentan como versiones que necesitan conversión hasta que una reproducción, o «Preparar la reproducción por adelantado», las analiza.',
    sendAppsToSource: 'Enviar las aplicaciones a la fuente',
    sendAppsToSourceHelp:
      'Cuando una aplicación reproduce una versión tal cual y puede acceder a su fuente, Polyfin puede enviar la aplicación a la dirección de la fuente en lugar de hacer pasar la transmisión por el servidor. Solo los propietarios: los administradores se envían a las extensiones del servidor, y los usuarios a sus propias extensiones; las fuentes IPTV pasan siempre por el servidor, igual que las extensiones del servidor para los usuarios que no son administradores. Todos: cada usuario se envía a cada fuente, IPTV incluida, lo que ahorra ancho de banda del servidor, pero los usuarios que reproducen desde una fuente ven entonces su dirección, con la clave, el nombre de cuenta o la contraseña que contenga. Nadie: cada reproducción pasa por el servidor, incluidas las de los administradores, de modo que una cuenta de proveedor que solo puede usarse desde una dirección ve únicamente la del servidor. Cada reproducción que pasa por el servidor usa su ancho de banda, de entrada y de salida. Solo los propietarios de forma predeterminada.',
    sendToSourceChoices: { owners: 'Solo los propietarios', everyone: 'Todos', none: 'Nadie' },
    versionNames: 'Nombres de las versiones',
    versionNamesHelp:
      'Polyfin escribe los nombres cortos a partir de lo que sabe de cada versión, iguales en todas las aplicaciones, como «4K · DV · HEVC · Atmos 7.1 · IMAX · FR EN · 58 GB · Extensión»: resolución, HDR, códec de vídeo, audio, edición, idiomas de audio, tamaño, «En caché» cuando la extensión dice que su proveedor tiene el archivo listo, y extensión. Dos versiones nunca comparten nombre.',
    versionNameChoices: { addon: 'Como los escribe la extensión', short: 'Cortos' },
    nameHowVersionsPlay: 'Indicar en el nombre de las versiones cómo se reproducen',
    nameHowVersionsPlayHelp:
      'Los nombres de las versiones terminan indicando cómo las reproduce la aplicación: «(reproducción directa)», «(transmisión directa)» cuando se copia sin conversión, «(convertida: motivo)» con el pedido de la aplicación, HDR, el límite de calidad, los subtítulos, el vídeo o el audio como motivo, o «(no se puede reproducir aquí)». Polyfin lo decide según el perfil de dispositivo que la aplicación envió en su última reproducción en ese dispositivo o, antes, en las capacidades de su sesión, y lo conserva tras un reinicio hasta que el dispositivo cierra la sesión, así que los nombres no indican nada mientras la aplicación no haya reproducido algo una vez en ese dispositivo, salvo si sus capacidades traían un perfil. Las versiones analizadas o descritas lo indican con exactitud: la que una reproducción lee primero al abrir un título, con «Preparar la reproducción por adelantado» activado, las siguientes solo si falla, y hasta tres en una reproducción. Las demás reciben una estimación a partir de sus etiquetas, como «(probablemente convertida: audio)», cuando estas nombran los códecs de vídeo y audio; puede equivocarse. Para indicaciones exactas antes de reproducir, active «Describir las versiones con RemuxDB», que envía los identificadores IMDb de los títulos a un tercero. Los nombres están en el idioma de los nombres generados. No se lee nada para ello.',
    hiddenVersionsGroup: 'Versiones ocultas',
    versionOrder: {
      label: 'Ordenar las versiones por',
      help: 'Cada criterio agrupa las versiones de una película o un episodio, y el siguiente las ordena dentro de cada grupo; las versiones empatadas conservan el orden de las extensiones. La primera versión es la que inicia «Reproducir», y a continuación van las versiones que se prueban cuando esta no funciona. Polyfin se basa en lo que sabe de una versión sin leer el archivo: su análisis una vez reproducida, si no, la descripción de RemuxDB, y si no, las palabras de sus etiquetas. Una versión de la que un criterio no sabe nada va detrás de las demás. El idioma de audio preferido es el de cada usuario, configurado en su aplicación, o si no el Idioma de audio predeterminado: primero van las versiones que se sabe que están en ese idioma, luego las etiquetadas como MULTI o DUAL y después las de idioma desconocido. En Mi cuenta, un usuario también puede preferir una región de audio, como el francés de Quebec: entre las versiones en su idioma, primero van las de esa región y luego las de región desconocida. «En caché en el proveedor primero» y «Más seeders primero» se basan en lo que la extensión dice de cada versión: si su proveedor tiene el archivo listo, y los seeders que indica o escribe en las etiquetas. Sin criterios, las versiones que una extensión indica que no están en caché van detrás de las demás. Mientras la página de un título está abierta, las versiones que muestra conservan su posición.',
      none: 'Ninguno: las versiones conservan el orden de las extensiones, y las que una extensión indica que no están en caché van al final.',
      add: 'Añadir un criterio',
      remove: (name: string) => `Eliminar «${name}»`,
      criterion: (position: number) => `Criterio ${position}`,
      sourceTiesOnly: (position: number) =>
        `«Fuente, en el orden de abajo» es el criterio ${position}: solo ordena las versiones en las que empatan los criterios de arriba, así que las versiones de una carpeta situada en primer lugar en el orden de las fuentes pueden quedar detrás de otras. Muévalo al criterio 1 para poner primero las versiones de una fuente.`,
      criteria: {
        language: 'Idioma de audio preferido',
        'resolution-high': 'Resolución, la más alta primero',
        'resolution-low': 'Resolución, la más baja primero',
        'size-large': 'Tamaño de archivo, el mayor primero',
        'size-small': 'Tamaño de archivo, el menor primero',
        codec: 'Códec de vídeo, en el orden de abajo',
        'hdr-first': 'HDR y Dolby Vision primero',
        'hdr-last': 'HDR y Dolby Vision al final',
        source: 'Fuente, en el orden de abajo',
        'size-per-minute': 'Tamaño por minuto de duración, según el ajuste de abajo',
        tier: 'Fuente: copia de disco, Blu-ray, web, DVD y luego TV',
        audio: 'Audio: sin pérdida y Atmos primero, luego más canales',
        edition: 'Edición, en el orden de abajo',
        labels: 'Puntuación de las reglas de etiquetas, la más alta primero',
        cached: 'En caché en el proveedor primero',
        seeders: 'Más seeders primero',
      },
    },
    versionCodecOrder: {
      label: 'Orden de los códecs de vídeo',
      help: 'El orden en el que el criterio «Códec de vídeo» coloca las versiones.',
    },
    versionSourceOrder: {
      label: 'Orden de las fuentes',
      help: 'El orden en el que el criterio «Fuente» coloca las versiones: las extensiones y carpetas del servidor que ofrecen versiones de películas y episodios. Una fuente añadida más tarde va al final hasta que la mueva, y las extensiones propias de los usuarios van detrás de las fuentes del servidor. Esto solo cambia el orden de las versiones: las descripciones, los subtítulos y los resultados de búsqueda siguen el orden de Contenido › Fuentes.',
      none: 'Ninguna fuente del servidor ofrece todavía versiones de películas o episodios.',
      dragHandle: (name: string) => `Arrastrar ${name}`,
    },
    versionEditionOrder: {
      label: 'Orden de las ediciones',
      help: 'El orden en que el criterio Edición pone las versiones, según la edición que nombran sus etiquetas. Una versión cuyas etiquetas no nombran ninguna cuenta como la versión de cine.',
    },
    versionEditions: {
      theatrical: 'Versión de cine',
      extended: 'Versión extendida',
      directors: 'Montaje del director',
      imax: 'IMAX',
    },
    versionMbPerMinute: 'Tamaño por minuto buscado (MB)',
    versionMbPerMinuteHelp: (r: RangeText) =>
      `El criterio Tamaño por minuto pone primero las versiones más cercanas a esta cantidad de megabytes por minuto de duración, por ejemplo 50 para una buena codificación 1080p; 0 pone primero la mayor. La duración es la de la versión una vez analizada, si no la del título. Hasta ${r.max}; ${r.default} por defecto.`,
    versionCodecs: {
      av1: 'AV1',
      hevc: 'HEVC (H.265)',
      vp9: 'VP9',
      h264: 'H.264 (AVC)',
      vc1: 'VC-1',
      mpeg4: 'MPEG-4 parte 2 (Xvid, DivX)',
      mpeg2video: 'MPEG-2',
    },
    hideVersionsLarger: 'Ocultar versiones de más de (GB)',
    hideVersionsLargerHelp: (r: RangeText) =>
      `Las versiones que se sabe que son más grandes no aparecen en ningún sitio: ni en las páginas de los títulos, ni en la reproducción, ni en las descargas. Si esta regla y las siguientes ocultaran todas las versiones de un título, no se oculta ninguna. 0 no oculta ninguna por tamaño. Hasta ${r.max} GB; ${r.default} de forma predeterminada.`,
    hiddenVersionCodecs: 'Ocultar estos códecs de vídeo',
    hiddenVersionCodecsHelp:
      'Las versiones que se sabe que usan estos códecs no aparecen en ningún sitio.',
    hiddenVersionWords: 'Ocultar las versiones cuyas etiquetas contengan',
    hiddenVersionWordsHelp: (r: RangeText) =>
      `Una palabra o frase por línea, buscada sin distinguir mayúsculas y minúsculas en el nombre, la descripción y el nombre de archivo de una versión: para extensiones que indican en sus etiquetas que un archivo aún no está listo para reproducirse. Hasta ${r.max} líneas; ninguna de forma predeterminada.`,
    hiddenReleases: 'Ocultar las versiones de baja calidad',
    hiddenReleasesHelp:
      'Las versiones cuyo nombre o nombre de archivo las marca como uno de estos tipos no aparecen en ningún sitio. Una marca cuenta como palabra completa tras las palabras del propio título, sin distinguir mayúsculas y minúsculas: una película llamada Cam no es una copia de cámara, ni un archivo .ts un telesync. Ninguno de forma predeterminada.',
    releaseKinds: {
      cam: 'Copias de cámara (CAM, HDCAM)',
      telesync: 'Telesyncs (TS, HDTS, TELESYNC)',
      telecine: 'Telecines (TC, TELECINE)',
      screener: 'Screeners (SCR, DVDSCR)',
      early: 'Copias anticipadas (R5, WORKPRINT)',
    },
    versionLabelRules: {
      label: 'Reglas de etiquetas',
      help: (max: string) =>
        `Cada regla lee el nombre, la descripción y el nombre de archivo de una versión, sin distinguir mayúsculas y minúsculas: una palabra que aparezca en cualquier parte, o una expresión regular. Una regla oculta las versiones que coinciden, después de las reglas de ocultación de arriba y nunca todas las versiones de un título, o suma su puntuación, de −100 a 100, a la de ellas. El criterio Puntuación de las reglas de etiquetas pone primero la más alta; sin él, la puntuación ordena las versiones después de los demás criterios. Hasta ${max} reglas; ninguna por defecto.`,
      none: 'Sin reglas: las etiquetas no puntúan.',
      add: 'Añadir una regla',
      remove: (position: number) => `Quitar la regla ${position}`,
      text: (position: number) => `Palabra o expresión de la regla ${position}`,
      action: (position: number) => `Qué hace la regla ${position}`,
      points: (position: number) => `Puntuación de la regla ${position}`,
      regex: 'Expresión regular',
      score: 'Sumar una puntuación',
      hide: 'Ocultar',
      wordPlaceholder: 'Palabra',
      regexPlaceholder: 'Expresión regular',
    },
    syncAddonSubtitles: 'Sincronizar los subtítulos de las extensiones',
    syncAddonSubtitlesHelp:
      'Ajusta los subtítulos de las extensiones a la versión reproducida cuando van adelantados, retrasados, o más rápidos o más lentos que ella. En la primera reproducción de una versión, Polyfin detecta en segundo plano cuándo se habla: a partir de un subtítulo de texto incluido en el archivo o, si no, de tres fragmentos de su audio, leyendo como máximo 300 MB del archivo de una extensión. Las versiones torrent quedan fuera, ya que habría que descargarlas de su enjambre. A partir de entonces, un subtítulo que encaja claramente mejor desplazado o acelerado llega sincronizado, con su nombre terminado en «(sincronizado)».',
    remuxDb: 'Describir las versiones con RemuxDB',
    remuxDbHelp:
      'Muestra las pistas de audio, subtítulos y vídeo de una versión antes de su primera reproducción, tal como RemuxDB las encontró en el mismo archivo. Al abrir los detalles de un título, Polyfin consulta RemuxDB, una base de datos comunitaria, con el identificador IMDb del título, y encuentra las versiones por sus nombres de archivo. La reproducción sigue analizando cada versión.',
    remuxDbUrl: 'Dirección de RemuxDB',
    remuxDbUrlHelp: 'El servidor RemuxDB que consulta Polyfin.',
    playbackHistoryGroup: 'Historial de reproducción',
    playbackHistory: 'Guardar un historial de reproducción',
    playbackHistoryHelp:
      'Guarda cada vídeo reproducido, con quién lo reprodujo, en qué aplicación y cómo, para Sistema › Estadísticas y las estadísticas de cada usuario en Mi cuenta. Si se desactiva, no se guarda nada más; lo guardado se conserva hasta que sea demasiado antiguo.',
    playbackHistoryDays: 'Días de conservación del historial de reproducción',
    playbackHistoryDaysHelp: (r: RangeText) =>
      `Las reproducciones más antiguas se borran. Se comprueba cada día. De ${r.min} a ${r.max}, ${r.default} de forma predeterminada.`,
    defaultLanguagesGroup: 'Idiomas predeterminados',
    defaultAudioLanguage: 'Idioma de audio predeterminado',
    defaultAudioLanguageHelp:
      'Para los usuarios que no eligieron ningún idioma de audio en su aplicación, Polyfin reproduce la pista de audio en este idioma cuando una versión la tiene, y pone primero las versiones que se sabe que están en este idioma cuando las versiones se ordenan por idioma. La elección propia de un usuario siempre prevalece, y su aplicación la sigue mostrando como la dejó. Este idioma va antes que la pista que el archivo marca como predeterminada, incluso para los usuarios cuya aplicación reproduce la pista predeterminada sea cual sea su idioma, un ajuste activado mientras no lo desactiven; un archivo sin él reproduce su pista marcada. Ninguno de forma predeterminada.',
    defaultSubtitleLanguage: 'Idioma de subtítulos predeterminado',
    defaultSubtitleLanguageHelp:
      'Para los usuarios que no eligieron ningún idioma de subtítulos en su aplicación, Polyfin muestra subtítulos en este idioma según el modo de subtítulos de cada uno. La elección propia de un usuario siempre prevalece, y su aplicación la sigue mostrando como la dejó. Ninguno de forma predeterminada.',
    noDefaultLanguage: 'Ninguno',
    publicAddress: 'Dirección pública',
    publicAddressHelp:
      'La dirección en la que se abre Polyfin, como https://media.example.org. Los enlaces de las notificaciones empiezan por ella; si está vacía, los mensajes no llevan enlace. Cuando empieza por https://, «Redirigir HTTP a HTTPS», en Ajustes › Seguridad, lleva a su puerto, o al 443 si no indica ninguno.',
    email: 'Correo electrónico',
    emailHelp:
      'Los destinos de correo electrónico pasan por este servidor SMTP. Se pueden añadir una vez guardados un servidor y una dirección de remitente.',
    smtpHost: 'Servidor SMTP',
    smtpHostHelp:
      'Su nombre de host, como smtp.example.org. Si está vacío, no se pueden añadir destinos de correo electrónico.',
    smtpPort: 'Puerto SMTP',
    smtpPortHelp: 'Normalmente 587 con STARTTLS y 465 con TLS desde el inicio.',
    smtpSecurity: 'Cifrado SMTP',
    smtpSecurityHelp:
      'Cómo se cifra la conexión. Con STARTTLS, no se envía nada si el servidor no lo ofrece. Sin cifrado, la contraseña solo se envía a este equipo.',
    smtpSecurities: { starttls: 'STARTTLS', tls: 'TLS desde el inicio', none: 'Ninguno' },
    smtpUser: 'Usuario SMTP',
    smtpUserHelp: 'Déjelo vacío para enviar sin iniciar sesión.',
    smtpPassword: 'Contraseña SMTP',
    smtpPasswordHelp:
      'No se vuelve a mostrar. Se cifra si el servidor tiene una POLYFIN_SECRET_KEY, y se guarda tal cual si no.',
    smtpFrom: 'Dirección del remitente',
    smtpFromHelp: 'La dirección desde la que llegan los mensajes, como polyfin@example.org.',
    smtpFromName: 'Nombre del remitente',
    smtpFromNameHelp:
      'Se muestra con la dirección. Si está vacío, se muestra el nombre del servidor.',
    weeklySummary: 'Resumen semanal',
    weeklySummaryHelp:
      'Los destinos que eligieron «Resumen semanal» en sus Eventos lo reciben una vez por semana: los destinos del servidor y de los administradores, según la semana del servidor; los demás, según su propia semana. No se envía nada en una semana sin nada que contar. Sistema › Programación lo envía ahora.',
    weeklySummaryDay: 'Enviar el resumen semanal el',
    weeklySummaryDayHelp: (day: string) => `${day} de forma predeterminada.`,
    weeklySummaryHour: 'Enviar el resumen semanal a las',
    weeklySummaryHourHelp: (hour: string) =>
      `En la zona horaria del servidor. El resumen del mes y el resumen del año también se envían a esta hora, el día 1. ${hour} de forma predeterminada.`,
    maxConversions: 'Conversiones de vídeo simultáneas',
    maxConversionsHelp: (r: RangeText) =>
      `Convertir vídeo es el trabajo más pesado que realiza el servidor. Cuando se alcanza este número de reproducciones con el vídeo convertido (incluidos los subtítulos incrustados en la imagen), una nueva reproducción recibe una versión que no necesita conversión, o no se inicia. Las reproducciones en curso nunca se cortan. La televisión en directo también mantiene sus propios límites: 4 canales por usuario y 16 para el servidor. 0 significa sin límite. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    maxConversionHeight: 'Calidad máxima del vídeo convertido',
    maxConversionHeightHelp:
      'El vídeo convertido se reduce como máximo a esta altura, conservando sus proporciones, para que se reproduzca bien en una conexión más lenta. Los archivos reproducidos tal cual o simplemente reempaquetados conservan su calidad. Una tarjeta gráfica convierte hasta 4K; el procesador se detiene en 1080p y, cuando convierte HDR a SDR, en «Calidad máxima del HDR convertido por el procesador», en Conversión (transcodificación) › HDR.',
    conversionHeightOriginal: 'Original',
    conversionHeight: (height: number) => `${height}p`,
    convertedDownloads: 'Descargas convertidas',
    convertedDownloadsHelp:
      'Las aplicaciones que lo solicitan, como Streamyfin, guardan un título en la calidad que elige el usuario: Polyfin envía una copia más ligera, creada mientras la aplicación la descarga y que nunca se guarda en el servidor. Si no, guardan el archivo tal cual. Cada descarga cuenta en «Conversiones de vídeo simultáneas» mientras se convierte, y como una de las «Reproducciones simultáneas» del usuario. El usuario necesita «Puede descargar», y «Puede convertir el vídeo (transcodificación)» o «Puede convertir el audio (transcodificación)» cuando se convierte el vídeo o el audio. Una descarga interrumpida vuelve a empezar desde el principio. Desactivado de forma predeterminada.',
    conversion: {
      description:
        'Cuando una aplicación no puede reproducir un archivo tal cual, Polyfin lo convierte con FFmpeg. Estos ajustes determinan cómo, tanto para películas y series como para la televisión en directo. Los valores predeterminados son adecuados para la mayoría de los servidores.',
      groups: {
        general: 'General',
        subtitles: 'Subtítulos en imagen',
        gpu: 'Tarjeta gráfica',
        video: 'Vídeo',
        hdr: 'HDR',
        interlaced: 'Vídeo entrelazado',
        audio: 'Audio',
        performance: 'Rendimiento',
      },
      subtitleOcr: 'Convertir en texto los subtítulos en imagen',
      subtitleOcrHelp:
        'Los subtítulos PGS y de DVD (VobSub) son imágenes, y muchas aplicaciones solo admiten texto: para ellas, Polyfin incrusta la pista en el vídeo, lo que requiere una conversión. Con esta opción activada, Tesseract lee una vez cada pista en imagen, en segundo plano, y crea una copia en texto que aparece como una pista más marcada «(OCR)», que se reproduce sin conversión. Hasta que la copia esté lista, la pista se incrusta como antes. La pista en imagen se conserva: se pierden las cursivas, los colores y las posiciones, y las fuentes estilizadas pueden leerse mal. «Al reproducir» lee las pistas de una versión la primera vez que la reproduce una aplicación que no puede mostrarlas; «También tras los escaneos de bibliotecas» lee además las pistas de los nuevos archivos locales. Desactivado de forma predeterminada.',
      subtitleOcrChoices: {
        off: 'Desactivado',
        played: 'Al reproducir',
        scans: 'También tras los escaneos de bibliotecas',
      },
      subtitleOcrTracks: 'Pistas de subtítulos en imagen leídas a la vez',
      subtitleOcrTracksHelp: (r: RangeText) =>
        `Cada pista la lee un proceso de Tesseract que usa un núcleo del procesador. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
      subtitleOcrDownload: 'Descargar automáticamente los datos de los idiomas que faltan',
      subtitleOcrDownloadHelp:
        'La primera vez que una pista está en un idioma sin datos de Tesseract, Polyfin descarga el archivo del idioma desde los datos oficiales de Tesseract en la carpeta que indica POLYFIN_TESSDATA_DIR, lo comprueba y luego lee la pista. Una descarga que falla se vuelve a intentar una hora después como pronto, y Sistema › Estado del sistema indica por qué. Desactivado, Estado del sistema ofrece un botón Descargar para cada idioma que falta.',
      hardwareAcceleration: 'Tarjeta gráfica para convertir',
      hardwareAccelerationHelp:
        'Una tarjeta gráfica (GPU) convierte el vídeo mucho más rápido que el procesador. Cada sistema ofrece las suyas: NVIDIA y VAAPI en Linux, VideoToolbox en macOS, NVIDIA, Intel y AMD en Windows. Sin una tarjeta que funcione, convierte el procesador. Los cambios se aplican al guardar, sin reiniciar.',
      vaapiDevice: 'Tarjeta gráfica para VAAPI',
      vaapiDeviceHelp:
        'El nodo de renderizado en el que VAAPI convierte el vídeo, cuando hay varias tarjetas gráficas que podrían hacerlo. De forma predeterminada, se prueba cada una por turno y se usa la primera que funcione.',
      vaapiDeviceEach: 'Cada una por turno',
      vaapiDeviceMissing: (path: string) => `${path} (no encontrado)`,
      hardware: {
        auto: 'Automática: la primera que funcione, en el orden siguiente',
        nvenc: 'NVIDIA (NVENC)',
        vaapi: 'AMD o Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
        none: 'Ninguna: solo el procesador',
      },
      detected: 'Detectado en este servidor',
      noGpu: 'No se usa ninguna tarjeta gráfica: el procesador convierte el vídeo.',
      gpu: 'Tarjeta gráfica',
      gpuNames: {
        cuda: 'NVIDIA',
        vaapi: 'AMD o Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
      } as Record<string, string>,
      encoders: 'Codificadores de la tarjeta',
      gpuToneMapping: 'HDR a SDR en la tarjeta',
      processorToneMappingHint:
        'En ese caso, el HDR lo convierte el procesador, hasta «Calidad máxima del HDR convertido por el procesador».',
      qualityFactor: 'Admite un valor de calidad',
      processor: 'Codificadores del procesador',
      processorToneMapping: 'HDR a SDR en el procesador',
      hdrPath: {
        term: 'Títulos HDR',
        gpu: 'Convertidos a SDR en la tarjeta',
        gpuUpTo: (height: number) => `Convertidos a SDR en la tarjeta, hasta ${height}p`,
        processor: 'Convertidos a SDR en el procesador, codificados en la tarjeta',
        notTimed: 'La velocidad de la tarjeta aún no se ha medido, o no se pudo medir.',
        keepsUp: (gpu: string) =>
          `La tarjeta convierte el HDR a ${gpu} la velocidad de reproducción.`,
        processorFaster: (gpu: string, processor: string) =>
          `La tarjeta convierte el HDR a ${gpu} la velocidad de reproducción, demasiado lento; el procesador la sigue, a ${processor}.`,
        lowerHeight: (gpu: string, low: string, processor: string | null) =>
          `La tarjeta convierte el HDR a 1080p a ${gpu} la velocidad de reproducción, demasiado lento, y a 720p a ${low}${processor ? `; el procesador a ${processor}, también demasiado lento` : ''}.`,
        noneKeepsUp: (gpu: string, low: string, processor: string | null) =>
          `Ninguno sigue la reproducción: la tarjeta convierte el HDR a 1080p a ${gpu} la velocidad de reproducción y a 720p a ${low}${processor ? `, el procesador a ${processor}` : ''}. Los títulos HDR pueden pausarse mientras se convierten.`,
        turnedOff: 'HDR a SDR en la tarjeta está desactivado en los ajustes.',
      },
      ffmpeg: 'FFmpeg',
      ffmpegShipped: 'El que incluye Polyfin',
      ffmpegOlderDrivers: 'Para controladores NVIDIA anteriores a 610',
      ffmpegOlderDownloading:
        'Descargando el FFmpeg para controladores NVIDIA anteriores a 610, que NVENC necesita aquí: mientras tanto, el procesador convierte el vídeo.',
      ffmpegOlderFailed: (error: string) =>
        `No se pudo descargar el FFmpeg para controladores NVIDIA anteriores a 610, que NVENC necesita aquí: ${error}`,
      ffmpegOlderUnusable: (error: string) =>
        `NVENC tampoco codifica con el FFmpeg para controladores NVIDIA anteriores a 610: ${error}`,
      yes: 'Sí',
      no: 'No',
      none: 'Ninguno',
      hardwareDecoding: 'Leer estos formatos con la tarjeta gráfica',
      hardwareDecodingHelp:
        'La tarjeta lee (decodifica) estos formatos por sí misma, lo que deja libre el procesador. Desmarque uno si sus vídeos no se convierten o se ven mal: entonces lo leerá el procesador. Los demás formatos se intentan en la tarjeta. HEVC 10 bits requiere HEVC.',
      hardwareDecodingNoGpu:
        'No se usa ninguna tarjeta gráfica, así que el procesador lee todos los formatos.',
      codecs: {
        h264: 'H.264',
        hevc: 'HEVC',
        hevc_10bit: 'HEVC 10 bits',
        vp9: 'VP9',
        av1: 'AV1',
        mpeg2video: 'MPEG-2',
        vc1: 'VC-1',
      },
      encoderPreset: 'Velocidad de codificación',
      encoderPresetHelp:
        'Más lento ofrece mejor imagen con el mismo tamaño, pero requiere más potencia. Si los vídeos convertidos van a tirones, elija uno más rápido. Automático mantiene la elección de Polyfin: muy rápido en el procesador, medio en las tarjetas NVIDIA y el propio de la tarjeta en las demás.',
      presets: {
        auto: 'Automático',
        veryslow: 'Muy lento (mejor imagen)',
        slower: 'Más lento',
        slow: 'Lento',
        medium: 'Medio',
        fast: 'Rápido',
        faster: 'Más rápido',
        veryfast: 'Muy rápido',
        superfast: 'Superrápido',
        ultrafast: 'Ultrarrápido (menor carga)',
      },
      h264Quality: 'Calidad H.264',
      hevcQuality: 'Calidad HEVC',
      qualityHelp: (r: RangeText) =>
        `Un número más bajo ofrece mejor imagen y más datos; la tasa de bits sigue marcando el máximo. 0 se ciñe solo a la tasa de bits. Jellyfin usa 23 para H.264 y 28 para HEVC. 0, o de ${r.min} a ${r.max}; ${r.default} por defecto.`,
      qualityIgnored:
        'Esta tarjeta gráfica no admite un número de calidad: sigue ciñéndose a la tasa de bits.',
      allowHevcEncoding: 'Permitir convertir a HEVC',
      allowHevcEncodingHelp:
        'HEVC necesita menos datos que H.264 para la misma imagen, pero requiere más potencia para generarlo. Si está activado, las aplicaciones que indican HEVC en primer lugar lo reciben. Si está desactivado, solo reciben HEVC las aplicaciones que no pueden reproducir H.264.',
      noHevcEncoder: 'FFmpeg no puede generar HEVC en este servidor.',
      adaptiveQuality: 'Varias calidades al convertir',
      adaptiveQualityHelp:
        'Los vídeos convertidos ofrecen también hasta dos calidades inferiores, como 720p y 480p por debajo de 1080p. Las aplicaciones que pueden cambiar de calidad bajan a ellas cuando su conexión se ralentiza, en lugar de detenerse a cargar. Una calidad que la aplicación abandona se sigue convirtiendo durante 10 segundos, para que volver a ella no empiece de cero, y todas cuentan como una sola conversión. Los vídeos copiados, la televisión en directo y la música mantienen una sola calidad. «Red local» significa lo mismo que para los PIN de restablecimiento de contraseña, a través de los proxies conocidos. Desactivado por defecto.',
      adaptiveQualities: { off: 'Desactivado', remote: 'Fuera de la red local', always: 'Siempre' },
      toneMapping: 'Convertir HDR a SDR (mapeo de tonos)',
      toneMappingHelp:
        'Mantiene correctos los colores y el brillo de los vídeos HDR en pantallas que solo muestran SDR. Si está desactivado, los vídeos HDR convertidos se ven apagados, y los vídeos Dolby Vision sin capa HDR10 no se convierten.',
      toneMappingUnavailable:
        'Ni la tarjeta gráfica ni FFmpeg pueden hacerlo en este servidor: los vídeos HDR solo se convierten si esta opción está desactivada.',
      toneMappingAlgorithm: 'Método de mapeo de tonos',
      toneMappingAlgorithmHelp:
        'Cómo se reducen las partes brillantes a SDR. Automático usa BT.2390 en tarjetas NVIDIA y Hable en el procesador. Las tarjetas Intel y VideoToolbox usan su propio método e ignoran esta opción.',
      algorithms: {
        auto: 'Automático',
        bt2390: 'BT.2390 (solo tarjetas NVIDIA)',
        hable: 'Hable',
        reinhard: 'Reinhard',
        mobius: 'Möbius',
        clip: 'Recorte',
        linear: 'Lineal',
      },
      gpuToneMappingSetting: 'Mapear tonos HDR en la tarjeta gráfica',
      gpuToneMappingSettingHelp:
        'Las tarjetas NVIDIA, las tarjetas Intel (mediante VAAPI en Linux y QSV en Windows) y VideoToolbox en macOS convierten HDR a SDR por sí mismas, hasta 4K. Desactive esta opción si sus colores no se ven bien: entonces lo hace el procesador, con menor calidad. Las tarjetas Intel solo aceptan vídeos HDR10 que incluyan la información de su pantalla de masterización, y VideoToolbox, HDR10 y HLG; el procesador convierte los demás, y Dolby Vision sin capa HDR10 solo se convierte en tarjetas NVIDIA. Las tarjetas AMD nunca lo hacen: su controlador de Linux falló o se bloqueó con cada método que probó Polyfin, y el filtro AMF de FFmpeg en Windows no mapea tonos.',
      gpuToneMappingUnavailable:
        'La tarjeta gráfica de este servidor no puede hacerlo: el procesador convierte HDR a SDR.',
      processorToneMappingHeight: 'Calidad máxima del HDR convertido por el procesador',
      processorToneMappingHeightHelp:
        'Convertir HDR a SDR supone mucho trabajo para el procesador: unas cuatro veces la propia codificación a 1080p. Automático mide este servidor al iniciarse y de nuevo cuando está tranquilo, y conserva la mejor medición de los últimos 7 días: 1080p si convierte al menos una vez y media más rápido de lo que se reproduce el vídeo; si no, 720p, que también se usa hasta que termina la primera medición. Por encima de 1080p solo cuenta cuando una tarjeta gráfica codifica el vídeo: por sí solo, el procesador se detiene en 1080p.',
      toneMappingHeightAuto: 'Automático (medido)',
      height4k: '4K',
      measuredHeight: (height: number) => `Medido: ${height}p`,
      upToHeight: (height: number) => `hasta ${height}p`,
      toneMappingPeak: 'Brillo máximo en nits',
      toneMappingDesat: 'Desaturación de las luces altas',
      toneMappingPeakHelp: (peak: RangeText, desat: RangeText) =>
        `Solo cuando el procesador convierte HDR a SDR: una tarjeta gráfica que lo haga los ignora. El brillo máximo sustituye al nivel más brillante que el vídeo indica alcanzar, que 0 conserva: 0, o de ${peak.min} a ${peak.max}; ${peak.default} por defecto. La desaturación atenúa el color de las partes muy brillantes, 0 nada: de ${desat.min} a ${desat.max}; ${desat.default} por defecto.`,
      processorCannotToneMap: 'FFmpeg no puede mapear tonos en el procesador de este servidor.',
      deinterlaceMethod: 'Método de desentrelazado',
      deinterlaceMethodHelp:
        'Las emisiones de televisión y los DVD suelen estar entrelazados, lo que muestra líneas en forma de peine una vez convertidos. Yadif es rápido; Bwdif es algo más nítido.',
      noBwdif: 'FFmpeg no dispone de Bwdif en este servidor.',
      deinterlacers: { yadif: 'Yadif', bwdif: 'Bwdif' },
      deinterlaceDoubleRate: 'Duplicar la frecuencia de fotogramas',
      deinterlaceDoubleRateHelp:
        'Crea una imagen a partir de cada medio fotograma, para un movimiento más fluido en deportes y programas de televisión. Solo para vídeos de hasta 30 fotogramas por segundo.',
      downmixAlgorithm: 'Mezclar a estéreo',
      downmixAlgorithmHelp:
        'Cómo se mezcla el sonido envolvente para dos altavoces. Dave750 y Modo nocturno mantienen las voces claras; RFC 7845 y AC-4 siguen estándares.',
      downmixes: {
        None: 'Mezcla propia de FFmpeg',
        Dave750: 'Dave750',
        NightmodeDialogue: 'Modo nocturno (voces más claras)',
        Rfc7845: 'RFC 7845',
        Ac4: 'AC-4',
      },
      downmixBoost: 'Volumen al mezclar a estéreo',
      downmixBoostHelp: (r: RangeText) =>
        `Las mezclas estéreo suelen sonar más bajas: el volumen se multiplica por este número, y 1 no cambia nada. De ${r.min} a ${r.max}; ${r.default} por defecto, como en Jellyfin. Por encima de 1, un limitador evita que las escenas fuertes se distorsionen.`,
      normalizeConvertedAudio: 'Igualar la sonoridad de los vídeos convertidos',
      normalizeConvertedAudioHelp:
        'Lleva el sonido de las películas, episodios y canales que convierte el servidor a la misma sonoridad, -16 LUFS, de modo que los títulos bajos suenan más fuerte y los fuertes más bajo, con un limitador después. Mientras está activado, el volumen al mezclar a estéreo ya no cambia el nivel. La reproducción directa, el sonido enviado tal cual y la música nunca cambian. Desactivado por defecto.',
      dynamicRangeCompression: 'Rango dinámico del audio Dolby convertido',
      dynamicRangeCompressionHelp:
        'Cómo las pistas AC-3 y E-AC-3 (Dolby Digital y Dolby Digital Plus) que convierte el servidor aplican la compresión que llevan, que sube los pasajes suaves y baja los fuertes. «Tal como está codificada» es como las decodifican FFmpeg y Jellyfin. La reproducción directa y el sonido enviado tal cual quedan a cargo de la aplicación.',
      dynamicRangeCompressions: {
        encoded: 'Tal como está codificada',
        none: 'Ninguna (rango completo)',
        night: 'Noche (pasajes suaves más fuertes)',
      },
      maxAudioChannels: 'Máximo de canales de audio',
      maxAudioChannelsHelp:
        'El sonido convertido conserva como máximo este número de canales, aunque la aplicación admita más.',
      audioChannels: (channels: number): string =>
        channels === 0
          ? 'Tantos como admita la aplicación'
          : channels === 1
            ? 'Mono'
            : channels === 2
              ? 'Estéreo'
              : '5.1',
      audioBitratePerChannel: 'Tasa de bits de audio por canal en kb/s',
      audioBitratePerChannelHelp: (r: RangeText) =>
        `0, automática, ofrece las tasas de bits de Jellyfin: 128 kb/s en mono, 384 kb/s en estéreo y 640 kb/s en 5.1, menos con un límite de tasa de bits bajo. 0, o de ${r.min} a ${r.max}; ${r.default} por defecto.`,
      encodingThreads: 'Hilos del procesador por conversión',
      encodingThreadsHelp: (r: RangeText) =>
        `Limita cuánto procesador usa una conversión, para dejar margen a otras tareas. De ${r.min} a ${r.max}; 0 deja que FFmpeg elija.`,
      aheadSeconds: 'Segundos preparados por adelantado',
      aheadSecondsHelp: (r: RangeText) =>
        `Polyfin prepara un vídeo como máximo este número de segundos más allá de la parte que pidió la aplicación y luego espera. Un valor mayor ayuda con fuentes lentas y mantiene ocupada su conexión, pero consume más potencia y espacio en disco cuando se deja de ver antes de tiempo. De ${r.min} a ${r.max}; ${r.default} por defecto.`,
      keepConvertedVideo: 'Conservar el vídeo convertido al cambiar la pista de audio',
      keepConvertedVideoHelp:
        'Convierte la imagen y el sonido por separado, de modo que elegir otra pista de audio en el reproductor solo prepara el nuevo sonido: la imagen ya convertida sigue reproduciéndose y la nueva pista empieza antes. La imagen se conserva 30 segundos después de que un reproductor la detenga, y mientras tanto cuenta como una conversión.',
      fastStart: 'Iniciar antes las reproducciones de fuentes remotas',
      fastStartHelp:
        'Cuando una reproducción reempaquetada o convertida del enlace de una extensión o de un torrent empieza en un segmento largo, como con un fotograma clave cada 10 segundos, ese segmento se divide en segmentos de 2 segundos convertidos rápidamente a 720p como máximo: la imagen aparece antes, algo menos nítida durante esos segundos, y luego la reproducción sigue como siempre. Se aplica a las siguientes reproducciones.',
    },
    catalogsTitle: 'Catálogos',
    catalogLimit: 'Títulos leídos por catálogo de películas y series',
    catalogLimitHelp: (r: RangeText) =>
      `Algunos catálogos son casi infinitos, así que Polyfin deja de leer un catálogo tras este número de títulos. Un número mayor muestra más títulos, pero las listas cargan más despacio y la extensión recibe más solicitudes. De ${r.min} a ${r.max}; ${r.default} por defecto.`,
    channelLimit: 'Canales leídos por catálogo de Televisión en vivo',
    channelLimitHelp: (r: RangeText) =>
      `Polyfin deja de leer un catálogo de Televisión en vivo tras este número de canales, y lee como máximo este número de programas por día para la guía. Un número mayor muestra más contenido, pero carga más despacio y la extensión recibe más solicitudes. De ${r.min} a ${r.max}; ${r.default} por defecto.`,
    skipButtons: 'Botones para omitir la introducción y los créditos',
    skipButtonsHelp:
      'Las aplicaciones ofrecen omitir introducciones, resúmenes y créditos, localizados en bases de datos comunitarias. Si se desactiva, las aplicaciones no muestran botones para omitir y no se consultan las bases de datos.',
    publicMetaDbKey: 'Clave de PublicMetaDB',
    publicMetaDbKeyHelp:
      'Opcional. Una clave API de PublicMetaDB añade PublicMetaDB como fuente de marcas para omitir.',
    theIntroDbKey: 'Clave de TheIntroDB (opcional)',
    theIntroDbKeyHelp:
      'Aumenta el límite diario de TheIntroDB e incluye sus propias aportaciones. La lectura funciona sin ella.',
    segmentSources: {
      label: 'Fuentes de marcas para omitir',
      help: 'Para cada tipo de fragmento (introducción, resumen, créditos, avance), prevalece la primera fuente activada de esta lista que lo tenga; las siguientes completan lo que falte. Las fuentes desactivadas nunca se consultan.',
      turnOn: (name: string) => `Consultar ${name}`,
      needsKey: 'Requiere una clave',
    },
    audioIntros: 'Detectar introducciones y créditos en el audio de los episodios locales',
    audioIntrosHelp:
      'Cuando se reproduce un episodio de una carpeta local sin introducción ni créditos procedentes de sus capítulos o de las fuentes anteriores, Polyfin compara en segundo plano el audio de los episodios de su temporada, y asigna a cada uno como introducción el fragmento que comparten cerca del principio, y como créditos el que comparten cerca del final. Los demás episodios de la temporada ya tienen los suyos, y el reproducido los tendrá a partir de su siguiente reproducción. Requiere los botones para omitir activados.',
    similarTitles: 'Títulos similares',
    similarTitlesHelp:
      'La página de un título muestra títulos parecidos, localizados en los catálogos de las extensiones. Si se desactiva, la lista queda vacía y las extensiones reciben menos solicitudes.',
    generateImages: 'Generar imágenes para las colecciones que no tienen',
    generateImagesHelp:
      'Una colección de una extensión sin póster, y una lista inteligente mostrada como colección, muestran los pósteres de sus primeros títulos con su nombre, generados por Polyfin una vez leídos sus títulos. Los usuarios con control parental o con géneros bloqueados no los ven. Si se desactiva, no muestran ninguna imagen. Las bibliotecas configuradas con una imagen generada la conservan.',
    tmdbKey: 'Clave API de TMDB',
    tmdbKeyHelp:
      'Opcional: Polyfin no incluye ninguna clave. Una clave API o un token de acceso de lectura de una cuenta de TMDB aporta fotos y biografías de las personas, el reparto y el equipo de cada título desde TMDB en el orden de los créditos con fotos, páginas de personas con cada título de las bibliotecas en que aparecen y los títulos por los que TMDB mejor las conoce, más allá de las bibliotecas, pósteres de películas y series cuya extensión no da ninguno, colecciones en las apps de Silo e imágenes de TMDB en «Edit images» de jellyfin-web, que Polyfin transmite. También busca en TMDB los archivos de una carpeta local cuya búsqueda falla en todas las extensiones de metadatos. Sin clave, nunca se consulta TMDB.',
    waitDigitalRelease: 'Esperar al estreno digital',
    waitDigitalReleaseHelp:
      'Una película de los catálogos de los addons aparece solo cuando ya está disponible en casa: su primer estreno digital o físico, según TMDB, o si no 90 días después de su estreno en cines. Hasta entonces no aparece en las bibliotecas, las filas de inicio, las búsquedas, los títulos similares ni las páginas de personas, no tiene ninguna versión y no se reproduce; las listas inteligentes con una regla de títulos próximos la muestran, con ese día. Una película que TMDB no conoce, o estrenada hace más de un año, sigue apareciendo. Necesita la clave API de TMDB.',
    mdblistRatingsKey: 'Clave API de MDBList para valoraciones',
    mdblistRatingsKeyHelp:
      'Opcional. Con una clave de una cuenta de MDBList, las películas y series muestran su valoración de IMDb, la puntuación de la crítica y la del público según MDBList, obtenidas en segundo plano y guardadas para todos los usuarios. Las claves de MDBList propias de los usuarios para el seguimiento nunca se usan para esto. Sin clave, nunca se consulta MDBList.',
    criticRatingShows: 'La valoración de la crítica muestra',
    criticRatingShowsHelp:
      'Las aplicaciones de Jellyfin tienen un único campo para la valoración de la crítica, de 0 a 100: muestra la puntuación de la crítica o la del público. En la página de un título, el reproductor web muestra ambas, junto con la valoración de IMDb.',
    criticRatingChoices: {
      critics: 'Puntuación de la crítica',
      audience: 'Puntuación del público',
    },
    posterBadges: 'Insignias en los pósteres',
    posterBadgesHelp:
      'Dibuja sobre el póster de una película o una serie su valoración con estrella, con el nombre de IMDb cuando es la valoración de IMDb de MDBList, las puntuaciones de la crítica y del público mientras haya una clave API de MDBList para valoraciones, y en una serie un episodio nuevo o una temporada nueva de los últimos 30 días. Todas las aplicaciones las muestran, ya que forman parte del póster, solo con iconos y números, para cualquier idioma. Mientras está activado, el reproductor web no muestra valoraciones al pasar el puntero. Si está desactivado, las aplicaciones reciben los pósteres tal cual.',
    posterBadgeSize: 'Tamaño de las insignias',
    posterBadgeSizeHelp:
      'Qué tamaño tienen las insignias según el ancho del póster. En las tarjetas pequeñas conservan un tamaño mínimo, y caben menos.',
    posterBadgeSizeChoices: { medium: 'Mediano', small: 'Pequeño', large: 'Grande' },
    posterPreview: {
      title: 'Vista previa',
      help: 'Títulos de sus bibliotecas como los muestran las aplicaciones, con el tamaño elegido, antes de guardarlo, estén las insignias activadas o no.',
      original: 'Tal cual',
      badged: 'Con insignias',
      card: 'En una tarjeta pequeña',
      another: 'Otro título',
      none: 'Aún no se conoce ninguna película ni serie de sus bibliotecas: abra primero una biblioteca en el reproductor web.',
      nothing:
        'Este título no tiene valoración ni episodio nuevo: su póster no muestra ninguna insignia.',
    },
    posterTemplate: 'Plantilla de dirección de pósteres',
    posterTemplateHelp:
      'Opcional. La dirección de la que se descargan los pósteres de películas y series en lugar de los de las extensiones, con {imdb_id}, {tmdb_id}, {type}, movie o series, y {tmdb_type}, movie o tv, completados. Un título sin un identificador que nombre la dirección, o cuyo póster no pueda descargarse allí, conserva el de su extensión. Los pósteres de carpetas locales y los subidos siguen teniendo prioridad.',
    lyrics: 'Letras de canciones de LRCLIB',
    lyricsHelp:
      'Las aplicaciones muestran la letra de las canciones, sincronizada línea a línea cuando LRCLIB, una base de datos de letras gratuita, la tiene. Polyfin busca cada canción una sola vez, por su artista, título, álbum y duración, cuando empieza a reproducirse o se abren sus detalles o su letra. Si se desactiva, las canciones no tienen letra y nunca se consulta LRCLIB.',
    evenVolume: 'Igualar el volumen entre canciones',
    evenVolumeHelp:
      'Las aplicaciones suben o bajan cada canción, o cada álbum, a la misma sonoridad, según las etiquetas ReplayGain de las canciones locales o su sonoridad medida. Las canciones en sí no se modifican. Si se desactiva, las aplicaciones no reciben ninguna ganancia y no se mide nada.',
    measureLoudness: 'Medir la sonoridad de las canciones sin ganancia',
    measureLoudnessHelp:
      'FFmpeg mide la sonoridad de las canciones sin etiqueta ReplayGain, de dos en dos con la prioridad más baja, una sola vez cada una: las canciones locales tras un escaneo y las de extensiones tras su primera reproducción. Las canciones de más de 15 minutos y los audiolibros nunca se miden.',
    measureLoudnessChoices: {
      off: 'Desactivado',
      local: 'Canciones locales',
      all: 'Canciones locales y de extensiones',
    },
    playedPercent: 'Marcar como visto después de (%)',
    playedPercentHelp: (r: RangeText) =>
      `Un título se marca como visto cuando la reproducción supera este porcentaje de su duración. De ${r.min} a ${r.max}; ${r.default} por defecto, como en Jellyfin.`,
    resumePercent: 'Guardar el punto de reanudación después de (%)',
    resumePercentHelp: (r: RangeText) =>
      `El punto donde se detuvo la reproducción se guarda, para reanudar desde ahí, una vez superado este porcentaje de la duración de un título. Debe ser inferior al umbral de visto. De ${r.min} a ${r.max}; ${r.default} por defecto, como en Jellyfin. Un título de menos de 5 minutos se marca como visto en cuanto supera este punto.`,
    versionListMinutes: 'Conservar las listas de versiones durante (minutos)',
    versionListMinutesHelp: (r: RangeText) =>
      `Tiempo durante el que Polyfin usa las versiones y los subtítulos que las extensiones indican para un título antes de volver a consultarlas. Una lista más antigua se sigue mostrando al instante al volver a abrir el título, mientras Polyfin consulta. Conservar las listas más tiempo envía menos solicitudes a la extensión de transmisiones, lo que ayuda con los proveedores que rechazan demasiadas solicitudes, pero las nuevas versiones aparecen más tarde. De ${r.min} a ${r.max}; ${r.default} por defecto.`,
    catalogRefreshMinutes: 'Actualizar los catálogos después de (minutos)',
    catalogRefreshMinutesHelp: (r: RangeText) =>
      `Antigüedad máxima que puede alcanzar una página de catálogo leída de una extensión, incluida la guía de Televisión en vivo, antes de que Polyfin vuelva a leerla. Las aplicaciones nunca esperan: una página más antigua se sigue mostrando al instante mientras Polyfin la vuelve a leer en segundo plano, y se conserva un día más. Un tiempo mayor envía menos solicitudes a las extensiones, pero los nuevos títulos aparecen más tarde. De ${r.min} a ${r.max} (un día); ${r.default} por defecto.`,
    collectionLibraryApps: 'Aplicaciones que muestran las bibliotecas de colecciones por colección',
    collectionLibraryAppsHelp:
      'Las bibliotecas de colecciones se presentan a las aplicaciones como bibliotecas de contenido mixto, para que jellyfin-web y Streamyfin les den una fila en la pantalla de inicio. A las aplicaciones marcadas se les indica que contienen colecciones, como hace la vista Colecciones de Jellyfin: las aplicaciones que muestran una biblioteca según su tipo muestran entonces sus colecciones, y los títulos de una colección al abrirla, en lugar de los títulos de todas sus colecciones juntos. jellyfin-web y Streamyfin excluyen esas bibliotecas de las filas de su pantalla de inicio, así que no las marque. La lista muestra las aplicaciones que han iniciado sesión en este servidor.',
    collectionLibraryAppsNone: 'Ninguna aplicación ha iniciado sesión en este servidor todavía.',
    localScanHours: 'Escanear las carpetas locales cada (horas)',
    localScanHoursHelp: (r: RangeText) =>
      `Frecuencia con la que se vuelve a escanear cada carpeta local en busca de archivos añadidos, modificados o eliminados. Las carpetas también se escanean al iniciar, cuando usted lo solicita y cuando cambian las vigiladas. 0 desactiva la programación. De ${r.min} a ${r.max}; ${r.default} por defecto.`,
    watchlistCheckHours: 'Buscar versiones de los títulos para ver cada (horas)',
    watchlistCheckHoursHelp: (r: RangeText) =>
      `Frecuencia con la que se vuelve a buscar versiones de cada título no empezado de la lista de reproducción «Para ver» de un usuario, para las filas de inicio «Ya disponible» y «Aún en espera» y el mensaje que avisa a un usuario de un título disponible. Cada hora se comprueban hasta 20 títulos de cada usuario, preguntando a sus extensiones de streams. 0 desactiva las comprobaciones. De ${r.min} a ${r.max}; ${r.default} por defecto.`,
    watchLocalFolders: 'Vigilar los cambios en carpetas y recursos compartidos',
    watchLocalFoldersHelp: {
      container:
        'Vuelve a escanear una carpeta del contenedor unos segundos después de que sus archivos dejen de cambiar, para que los archivos añadidos, renombrados o eliminados aparezcan en menos de un minuto.',
      computer:
        'Vuelve a escanear una carpeta del equipo en el que se ejecuta Polyfin unos segundos después de que sus archivos dejen de cambiar, para que los archivos añadidos, renombrados o eliminados aparezcan en menos de un minuto.',
    },
    watchSharesHelp:
      'Un recurso compartido SMB se vuelve a escanear unos segundos después de que su servidor notifique un cambio. Las carpetas WebDAV se vuelven a listar cada 2 minutos, y los buckets S3, las carpetas SFTP y los remotos de rclone con la frecuencia que pida cada carpeta (un recurso con muchas carpetas, en varias rondas), y se vuelven a escanear cuando un listado ha cambiado. Sistema › Estado del sistema indica cómo se vigila cada recurso compartido, y qué carpetas o recursos no se pueden vigilar y por qué.',
    personalAddons: 'Permitir extensiones propias de los usuarios',
    personalAddonsHelp:
      'Permite a los usuarios añadir sus propias extensiones de Stremio, además de las del servidor, y crear sus propias listas inteligentes. Si se desactiva, sus extensiones y listas inteligentes se conservan pero no se usan, y sus aplicaciones de Jellyfin solo muestran las extensiones del servidor.',
    serverImports:
      'Los usuarios pueden importar su historial de reproducción desde otro servidor o aplicación',
    serverImportsHelp:
      'En Mi cuenta, cada usuario puede importar sus películas y episodios vistos, puntos de reanudación y favoritos desde un servidor Jellyfin, Emby o Plex, o desde su cuenta de Stremio o Nuvio, iniciando sesión allí con sus propias credenciales, y sus películas vistas desde una exportación de Letterboxd. Si se desactiva, esas secciones se ocultan. Un administrador puede seguir importando para un usuario, en Usuarios.',
    importEveryMinutes: 'Importar las cuentas conectadas cada',
    importEveryMinutesHelp:
      'Con qué frecuencia Polyfin vuelve a importar las cuentas de Stremio y Nuvio a las que los usuarios siguen conectados, y los historiales de reproducción que importan desde servicios de seguimiento. Un cambio se aplica de inmediato: cada siguiente importación se produce este tiempo después de la anterior. Cada importación vuelve a leer toda la cuenta, así que un intervalo corto envía más solicitudes a esos servicios y, en el caso de Stremio, cuyas condiciones prohíben la extracción automatizada, acentúa esa zona gris. 6 horas de forma predeterminada.',
    shareLinks: 'Permitir enlaces para compartir',
    shareLinksHelp:
      'Los usuarios con «Puede compartir títulos», en su página de Usuarios, pueden dar una película o un episodio a alguien sin cuenta mediante un enlace que caduca entre 1 hora y 30 días después. El invitado lo ve en un navegador, a 1080p como máximo y dentro del grupo de calidad del usuario, y cuenta entre las reproducciones simultáneas del usuario. Si está desactivado, no se puede crear ningún enlace y todos los enlaces se rechazan, sin borrarse. Desactivado de forma predeterminada.',
    importEveryChoice: (minutes: number) => (minutes < 60 ? `${minutes} min` : `${minutes / 60} h`),
    loginAttempts: 'Bloquear una cuenta tras este número de contraseñas incorrectas',
    loginAttemptsHelp: (r: RangeText) =>
      `Tras este número de contraseñas incorrectas seguidas desde una misma dirección, esa dirección no puede iniciar sesión en la cuenta durante 15 minutos, ni siquiera con la contraseña correcta. Las demás direcciones y los dispositivos que la cuenta ya ha usado siguen iniciando sesión. Un administrador puede desbloquear la cuenta antes en la página Usuarios. 0 nunca la bloquea. 0, o de ${r.min} a ${r.max}.`,
    twoStepAdministrators: 'Exigir el inicio de sesión en dos pasos a los administradores',
    twoStepAdministratorsHelp:
      'Los administradores inician sesión en esta aplicación de administración con un código de una aplicación de autenticación después de su contraseña. Quien no lo haya configurado lo hace justo después de su contraseña, antes de obtener una sesión. A partir de entonces, su contraseña sola no inicia sesión en ninguna aplicación de Jellyfin: debe usar Quick Connect, aprobado aquí. Las sesiones y los dispositivos ya conectados siguen conectados. Desactivado de forma predeterminada.',
    inactiveDeviceDays: 'Cerrar sesión en dispositivos sin usar durante (días)',
    inactiveDeviceDaysHelp: (r: RangeText) =>
      `Las aplicaciones de Jellyfin que no se usen durante este número de días cierran sesión y deben volver a iniciarla. Se comprueba cada hora. No afecta al inicio de sesión en esta página de administración. 0 nunca cierra su sesión. De ${r.min} a ${r.max}.`,
    knownProxies: 'Proxies conocidos',
    knownProxiesHelp: (r: RangeText) =>
      `Los proxies inversos situados delante de Polyfin, uno por línea: una dirección IP, una red como 172.18.0.0/16 o un nombre de host como el nombre de un contenedor en una red Docker (traefik), hasta ${r.max}. Un nombre se resuelve cada minuto y se confía en cada dirección a la que apunte, así que indique solo nombres que resuelva su propia red. Una solicitud de uno de ellos se atribuye al cliente que indique su cabecera X-Forwarded-For o X-Real-IP: esa dirección limita los inicios de sesión fallidos, aparece en los dispositivos e identifica la red local. Desde cualquier otra dirección, X-Forwarded-For y X-Real-IP no indican ningún cliente, y una solicitud que las lleve cuenta como externa a la red local. Déjelo vacío si no hay nada delante de Polyfin.`,
    provider: {
      title: 'Proveedor de identidad',
      intro:
        'Las personas pueden iniciar sesión en esta aplicación de administración y en el reproductor web con un proveedor OpenID Connect, que pide entonces su propio inicio de sesión en dos pasos: Polyfin no vuelve a pedir el código. Las aplicaciones de Jellyfin que no pueden abrir el proveedor inician sesión con Quick Connect, aprobado desde una sesión abierta con él. Registre Polyfin en el proveedor como cliente confidencial, o como cliente público sin secreto, con el URI de redirección de abajo.',
      redirectUri: 'URI de redirección',
      redirectUriHelp:
        'La dirección a la que el proveedor devuelve los navegadores, construida a partir de la dirección pública. Regístrela en el proveedor tal como aparece.',
      noPublicAddress:
        'Indique primero la dirección pública en Ajustes › Notificaciones: el inicio de sesión empieza y termina allí, y el proveedor devuelve los navegadores a ella.',
      issuer: 'Emisor',
      issuerHelp:
        'El emisor (issuer) del proveedor, tal como lo da su documento de descubrimiento, como https://id.example.org o https://id.example.org/realms/home. Polyfin lee su /.well-known/openid-configuration. Es una dirección https://, o una http:// en esta máquina (localhost), salvo que se permita http:// abajo. Vacío desactiva el inicio de sesión.',
      allowHttp: 'Permitir un emisor http://',
      allowHttpHelp:
        'Acepta un emisor, y sus endpoints, en direcciones http:// fuera de esta máquina. Por http://, las respuestas del proveedor, entre ellas sus claves y tokens, cruzan la red sin protección: actívelo solo para un proveedor en una red de total confianza. Desactivado por defecto; activado por la actualización en un servidor cuyo emisor era una dirección así.',
      name: 'Nombre del botón',
      nameHelp:
        'Lo que dicen los botones de inicio de sesión después de «Iniciar sesión con». Vacío muestra el nombre de host del emisor.',
      clientId: 'ID de cliente',
      clientIdHelp:
        'El ID que el proveedor dio al cliente de Polyfin. Vacío desactiva el inicio de sesión.',
      clientSecret: 'Secreto de cliente',
      clientSecretHelp:
        'El secreto de un cliente confidencial; déjelo vacío para un cliente público. No se vuelve a mostrar. Se cifra si el servidor tiene una POLYFIN_SECRET_KEY, y se guarda tal cual si no.',
      userClaim: 'Claim que nombra al usuario',
      userClaimHelp:
        'El claim del token de ID que da nombre a una cuenta creada por Crear cuentas: preferred_username por defecto, el correo verificado cuando el claim no es un nombre válido. Un nombre nunca vincula una cuenta existente: esta se vincula en Mi cuenta, o con el correo que usted indique en la página del usuario. Los inicios de sesión posteriores encuentran la cuenta vinculada diga lo que diga el claim.',
      createAccounts: 'Crear cuentas',
      createAccountsHelp:
        'Quien no tiene ninguna cuenta vinculada recibe una nueva, con el nombre del claim, si no del correo, con los permisos de una cuenta nueva, que inicia sesión solo con el proveedor. Si una cuenta ya lleva ese nombre, no se crea ninguna. Desactivado, se rechaza. Desactivado por defecto.',
      adminClaim: 'Claim de los administradores',
      adminClaimHelp:
        'El claim que enumera los grupos o roles de una persona, como groups. Con un valor abajo, quien lo tenga en su claim se convierte en administrador al iniciar sesión. Polyfin pide el scope groups cuando el claim es groups y el proveedor lo ofrece.',
      adminValue: 'Valor de los administradores',
      adminValueHelp:
        'El grupo o rol que hace administradores, como polyfin-admins. Dejarlo después no vuelve a hacer miembro a un administrador: cámbielo en la página Usuarios.',
    },
    https: {
      title: 'HTTPS',
      intro:
        'Polyfin puede servir HTTPS por sí mismo, en un puerto propio, sin un proxy inverso delante. HTTP sigue funcionando en su puerto pase lo que pase con HTTPS: un puerto que no se puede abrir, o un certificado que no se puede leer o renovar, aparece en Sistema › Estado del sistema. Los cambios se aplican de inmediato, sin reiniciar.',
      mode: 'Servir HTTPS',
      modeHelp:
        'Archivos de certificado: un certificado que obtiene otra herramienta, que se vuelve a leer cuando cambia. Let’s Encrypt: un certificado que Polyfin obtiene y renueva por sí mismo, para nombres de host públicos que apuntan a este servidor. Desactivado de forma predeterminada.',
      modes: { off: 'Desactivado', files: 'Archivos de certificado', letsencrypt: 'Let’s Encrypt' },
      port: 'Puerto HTTPS',
      portHelp: (r: RangeText) =>
        `El puerto TCP en el que HTTPS escucha dentro del contenedor: publíquelo, como se hace con 8096 para HTTP. El usuario del contenedor no puede escuchar por debajo de 1024: para acceder a Polyfin en el 443, redirija el 443 a este puerto en el router o en los puertos del contenedor, y establezca la dirección pública, en Ajustes › Notificaciones, en https:// y el nombre de host, sin puerto. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada, como Jellyfin.`,
      redirect: 'Redirigir HTTP a HTTPS',
      redirectHelp:
        'Las solicitudes desde internet que llegan por HTTP reciben una redirección permanente (308) a la misma dirección por HTTPS, en el puerto por el que internet llega a HTTPS: el puerto de la dirección pública, en Ajustes › Notificaciones, si empieza por https://; el 443 si no indica ninguno; y, si no, el puerto HTTPS. La red local, las comprobaciones de Let’s Encrypt y las solicitudes que un proxy conocido recibió por HTTPS se quedan en HTTP. Solo se aplica mientras se sirve HTTPS. Desactivado de forma predeterminada.',
      certificate: 'Certificado',
      certificateHelp:
        'La ruta dentro del contenedor del archivo PEM del certificado con su cadena, como /certs/fullchain.pem. Al guardar se comprueba que se puede leer. Polyfin lo vuelve a leer en el minuto siguiente a un cambio y conserva el último certificado válido mientras no se pueda leer un cambio.',
      privateKey: 'Clave privada',
      privateKeyHelp:
        'La ruta dentro del contenedor de la clave privada RSA o ECDSA del certificado, como archivo PEM, por ejemplo /certs/privkey.pem. Al guardar se comprueba que corresponde al certificado.',
      hosts: 'Nombres de host',
      hostsHelp: (r: RangeText) =>
        `Los nombres públicos que apuntan a este servidor, uno por línea, como media.example.org, hasta ${r.max}. Un solo certificado los incluye todos. Los nombres que solo se resuelven en la red local, y los comodines, requieren el desafío DNS-01, al que Polyfin no responde: para ellos, use archivos de certificado de otra herramienta.`,
      email: 'Correo electrónico',
      emailHelp: 'Opcional. Let’s Encrypt puede escribir a esta dirección sobre la cuenta.',
      terms: 'Acepto las condiciones del servicio de Let’s Encrypt',
      termsHelp:
        'Let’s Encrypt solo emite certificados una vez aceptadas sus condiciones del servicio, en letsencrypt.org/repository.',
      challenge: 'Desafío',
      challengeHelp:
        'Cómo comprueba Let’s Encrypt que los nombres apuntan a este servidor. HTTP-01: Polyfin responde en su puerto HTTP, al que debe llegar el puerto 80 de internet. TLS-ALPN-01: Polyfin responde en su puerto HTTPS, al que debe llegar el puerto 443 de internet. El certificado, su clave y la clave de la cuenta se guardan en la base de datos, con las claves cifradas si el servidor tiene una POLYFIN_SECRET_KEY, y el certificado se renueva cuando le queda un tercio de su vigencia.',
      challenges: {
        'http-01': 'HTTP-01 (puerto 80 al puerto HTTP)',
        'tls-alpn-01': 'TLS-ALPN-01 (puerto 443 al puerto HTTPS)',
      },
      useAddress: (address: string) => `Usar ${address}`,
      offeredAddress:
        'Las direcciones en las que Let’s Encrypt sirve HTTPS, en Ajustes › Seguridad: sin puerto una vez que el router redirige el 443 al puerto HTTPS. «Redirigir HTTP a HTTPS» lleva al puerto de la dirección elegida.',
    },
    detailedLog: 'Registro detallado (para diagnosticar un problema)',
    detailedLogHelp:
      'Polyfin escribe mucho más en su registro, de inmediato y sin reiniciar. Desactívelo cuando encuentre el problema.',
    saved: 'Configuración guardada.',
    thumbnailsHelp:
      'Imágenes extraídas de los propios títulos, después de verlos. Para crearlas, Polyfin lee pequeñas partes del archivo desde la fuente, a un ritmo moderado, cuando nadie está reproduciendo desde esa fuente: como máximo 60 solicitudes por título, una cada 3 segundos, y 120 por hora y fuente, nunca el archivo completo. Una fuente que pide a Polyfin que vaya más despacio no recibe solicitudes de imágenes durante 2 horas. Desactivado de forma predeterminada.',
    trickplay: 'Miniaturas al desplazarse por un título',
    trickplayHelp:
      'Las aplicaciones muestran una pequeña imagen del momento al que se desplaza el usuario en la barra de reproducción. Polyfin las crea una vez visto un título, y para el siguiente episodio cuando la reproducción se prepara por adelantado. Los archivos de las carpetas locales reciben las suyas de la tarea «Crear las miniaturas», cada noche por defecto, y los torrents de lo que leen sus reproducciones. Las películas largas tienen miniaturas más espaciadas: cada pocos minutos en lugar de cada pocos segundos.',
    trickplayInterval: 'Una miniatura cada (segundos, como mínimo)',
    trickplayIntervalHelp: (r: RangeText) =>
      `Con qué frecuencia cambia la imagen de la barra de reproducción. Polyfin lee como máximo 60 imágenes por título, así que un título de más de unos 10 minutos tiene una imagen por intervalo, con los intervalos repartidos por igual a lo largo de su duración: aproximadamente 1 minuto para un episodio de 1 hora, 2 minutos para una película de 2 horas. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada, como Jellyfin.`,
    trickplayWidth: 'Ancho de las miniaturas',
    trickplayWidthHelp:
      'Las miniaturas más anchas se ven más nítidas en pantallas grandes, pero ocupan más espacio. Al cambiarlo se crean nuevas miniaturas la próxima vez que se reproduzca un título.',
    pixels: (width: number) => `${width} píxeles`,
    chapterImages: 'Imágenes de capítulos',
    chapterImagesHelp:
      'Las aplicaciones muestran una imagen para cada capítulo de un título, en su lista de escenas. Polyfin usa la imagen leída más cercana al inicio de cada capítulo, de las mismas lecturas que las miniaturas, una vez visto el título.',
    thumbnailStorage: 'Espacio para imágenes (GB)',
    thumbnailStorageHelp: (r: RangeText) =>
      `Las miniaturas y las imágenes de capítulos se guardan en la base de datos. Por encima de este tamaño, se eliminan las imágenes de los títulos vistos hace más tiempo; se vuelven a crear si el título se reproduce de nuevo. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    cacheSize: 'Espacio en disco para archivos en lectura (GB)',
    cacheSizeHelp: (r: RangeText) =>
      `Espacio que Polyfin puede usar para conservar las partes de los archivos que se están reproduciendo, para que los saltos y reinicios no vuelvan a descargarlas. Las partes leídas en los últimos 30 segundos se conservan incluso por encima de este límite. De ${r.min} a ${r.max} GB; ${r.default} de forma predeterminada.`,
    sourceCacheGroup: 'Archivos en lectura',
    sourceCachePreset: 'Espacio en disco y conservación',
    sourceCachePresetHelp: (free: string) =>
      `Cuánto de los archivos reproducidos conserva Polyfin en disco, y durante cuánto tiempo, de un inicio al siguiente: un título reproducido de nuevo, o reanudado tras un reinicio, se lee entonces del disco en lugar de su fuente. Un ajuste predefinido fija los campos de abajo; cambiar uno de ellos lo convierte en Personalizado. ${free}`,
    sourceCacheFree: (free: string) =>
      `${free} libres en el disco de la carpeta de archivos en lectura.`,
    sourceCachePresetNames: {
      off: 'Desactivado',
      small: 'Pequeño',
      everyday: 'Cotidiano',
      large: 'Grande',
      custom: 'Personalizado',
    },
    sourceCachePresetChoice: (name: string, size: string, days: number) =>
      days > 0
        ? `${name}: ${size} GB, conservado ${days} días`
        : `${name}: ${size} GB, vaciado en cada inicio`,
    sourceCacheDays: 'Conservar las partes leídas (días)',
    sourceCacheDaysHelp: (r: RangeText) =>
      `Cuánto tiempo se conserva una parte de un archivo tras su última lectura, reinicios incluidos. 0 no conserva nada tras un reinicio: cada inicio vacía la caché. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    sourceCacheCreditDays: 'Días extra por cada nueva reproducción',
    sourceCacheCreditDaysHelp: (r: RangeText) =>
      `Un título reproducido de nuevo, 6 horas o más después de su última reproducción, conserva sus partes estos días más por cada reproducción tras la primera, 8 como máximo, y dejan sitio después de las de los títulos reproducidos una sola vez. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    preloadGroup: 'Precarga de los siguientes episodios',
    preloadNextEpisodes: 'Precargar los siguientes episodios',
    preloadNextEpisodesHelp:
      'Mientras no se reproduce nada, lee por adelantado los siguientes episodios de las series que cada usuario reprodujo o empezó en los últimos 14 días, 5 series por usuario como máximo: la primera versión que elegiría Reproducir, sus primeros 128 MiB y su final, o el archivo entero. Se detiene en cuanto algo se reproduce y lee como máximo una cuarta parte del espacio en disco de arriba cada 15 minutos. Los torrents nunca se precargan.',
    preloadEpisodes: 'Episodios por serie',
    preloadEpisodesHelp: (r: RangeText) =>
      `De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    preloadMbps: 'Límite de velocidad (Mbit/s)',
    preloadMbpsHelp: (r: RangeText) =>
      `La velocidad media a la que lee la precarga, que deja el resto de la conexión al hogar. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    preloadReserveGb: 'Espacio libre que conservar (GB)',
    preloadReserveGbHelp: (r: RangeText) =>
      `La precarga se detiene antes de que el disco de la carpeta de archivos en lectura tenga menos de este espacio libre. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    preloadWholeFiles: 'Precargar archivos enteros',
    preloadWholeFilesHelp:
      'Lee episodios enteros en lugar de su comienzo y su final, para un disco grande. El ajuste Grande lo activa; cambiarlo convierte el ajuste en Personalizado.',
    workFolders: {
      conversionFolder: 'Carpeta de conversión',
      conversionFolderHelp:
        'Donde se escriben los segmentos de los archivos convertidos o reempaquetados mientras se reproducen: las escrituras más intensas, para las que conviene un disco rápido o una carpeta en memoria. Necesita espacio para los segmentos de todas las conversiones en curso.',
      readingFolder: 'Carpeta de archivos en lectura',
      readingFolderHelp:
        'Donde se conservan las partes de los archivos de las extensiones y las piezas de los torrents que se están reproduciendo, dentro del espacio en disco de arriba: a menudo varios GB, para los que conviene un disco grande.',
      cacheFolder: 'Carpeta de caché',
      cacheFolderHelp:
        'Donde se conservan las imágenes retransmitidas, hasta 1 GB, de un inicio al siguiente, junto con las guías y los subtítulos en imagen que se están leyendo.',
      where: {
        container:
          'Una carpeta del contenedor de Polyfin, donde se monta un disco o una carpeta en memoria; vacía, la caché de su volumen de datos, que se muestra. Polyfin debe poder escribir en ella. Una carpeta nueva se aplica cuando Polyfin vuelve a iniciarse; la anterior se deja como está.',
        computer:
          'Una carpeta del equipo donde se ejecuta Polyfin; vacía, la caché de su carpeta de datos, que se muestra. Polyfin debe poder escribir en ella. Una carpeta nueva se aplica cuando Polyfin vuelve a iniciarse; la anterior se deja como está.',
      },
    },
    recordingsTitle: 'Grabaciones',
    recordingsFolder: (folder: string) => `Las grabaciones se guardan en ${folder}.`,
    recording: 'Grabar Televisión en vivo',
    recordingHelp:
      'Permite a los usuarios programar grabaciones de programas y series de televisión en directo, que se guardan en la carpeta siguiente.',
    recordingsFolderLabel: 'Carpeta de grabaciones',
    recordingsFolderHelp: {
      container:
        'Una carpeta del contenedor de Polyfin, la que se muestra si está vacío, en su volumen de datos. Para guardar las grabaciones en otro disco, móntelo ahí, o en otro lugar e introduzca aquí su ruta. Polyfin debe poder escribir en ella. Cambiarla no mueve las grabaciones ya hechas.',
      computer:
        'Una carpeta del ordenador en el que se ejecuta Polyfin, la que se muestra si está vacío, en su carpeta de datos. Para guardar las grabaciones en otro disco, introduzca aquí una carpeta de ese disco. Polyfin debe poder escribir en ella. Cambiarla no mueve las grabaciones ya hechas.',
    },
    recordingPrePadding: 'Empezar las grabaciones antes (minutos)',
    recordingPrePaddingHelp: (r: RangeText) =>
      `Cuántos minutos antes del programa empieza una grabación. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    recordingPostPadding: 'Seguir grabando tras el final (minutos)',
    recordingPostPaddingHelp: (r: RangeText) =>
      `Cuántos minutos después del programa continúa una grabación. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    recordingRetentionDays: 'Conservar las grabaciones durante (días)',
    recordingRetentionDaysHelp: (r: RangeText) =>
      `Las grabaciones más antiguas se borran. Se comprueba cada día. 0 las conserva siempre. De ${r.min} a ${r.max}.`,
    recordingCommercials: 'Detectar anuncios en las grabaciones',
    recordingCommercialsHelp:
      'Cuando termina una grabación, Polyfin la lee en segundo plano, una grabación cada vez, en busca de los momentos que son a la vez negros y silenciosos, y toma los fragmentos cortos entre ellos como pausas publicitarias. Las aplicaciones ofrecen entonces saltarlos, según lo que haya elegido cada usuario en los ajustes de reproducción de su aplicación, mientras los botones de saltar la introducción y los créditos estén activados. Las grabaciones de más de 4 horas no se leen.',
    convertRecordings: 'Convertir las grabaciones terminadas a HEVC',
    convertRecordingsHelp:
      'Las grabaciones terminadas se convierten a HEVC, una cada vez, en el horario indicado abajo, para que ocupen menos espacio. La imagen conserva su tamaño; el audio y los subtítulos se copian tal cual. La conversión usa la «Tarjeta gráfica para convertir», con la «Calidad HEVC» y el «Método de desentrelazado» de Conversión (transcodificación), y cuenta como una de las «Conversiones de vídeo simultáneas»: espera mientras las reproducciones las ocupen todas. Solo empieza si hay espacio libre para una copia tan grande como la grabación. La copia sustituye a la grabación solo si dura lo mismo, contiene las mismas pistas, se decodifica hasta el final y es más pequeña; si no, se borra, y la grabación se conserva tal cual y no se vuelve a intentar. Una grabación que alguien está reproduciendo se sustituye cuando deja de reproducirla; se mantienen su estado de visto, sus puntos de reanudación y sus anuncios. Las aplicaciones que no reproducen HEVC reciben la grabación convertida al reproducirla: con «Conversión (transcodificación)» desactivada, no pueden reproducirla. Desactivado de forma predeterminada.',
    convertRecordingsBetween: 'Convertir entre las',
    convertRecordingsAnd: 'y las',
    convertRecordingsBetweenHelp: (from: string, until: string) =>
      `En la zona horaria del servidor. Una conversión que siga en curso al final se detiene y vuelve a empezar desde el principio la noche siguiente. De ${from} a ${until} de forma predeterminada.`,
    convertRecordingsFrom: 'Inicio de las conversiones',
    convertRecordingsUntil: 'Fin de las conversiones',
    convertRecordingsOnProcessor: 'Usar el procesador si no hay tarjeta gráfica',
    convertRecordingsOnProcessorHelp:
      'Sin una tarjeta gráfica que codifique HEVC, las grabaciones se convierten en el procesador con x265, con su prioridad más baja. Es lento y mantiene ocupado el procesador durante el horario indicado arriba. Sin tarjeta gráfica y con esta opción desactivada, no se convierte nada. Desactivado de forma predeterminada.',
    liveTvRefreshHours: 'Actualizar las listas y guías de Televisión en vivo cada (horas)',
    liveTvRefreshHoursHelp: (r: RangeText) =>
      `Con qué frecuencia se vuelven a descargar las listas de canales IPTV y las guías de programación XMLTV. Una descarga que ha fallado se reintenta antes: a los 5 minutos, a los 15 minutos y después cada hora. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    liveTvBufferMinutes: 'Búfer de pausa y retroceso por canal (minutos)',
    liveTvBufferMinutesHelp: (r: RangeText) =>
      `Los usuarios pueden pausar un canal y retroceder hasta el momento en que empezaron a verlo, como máximo este número de minutos, en jellyfin-web y en las aplicaciones cuyo reproductor lo permita. El búfer se guarda en el disco mientras alguien ve el canal y se borra unos minutos después de que se vaya el último espectador. 0 lo desactiva. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    liveTvBufferGigabytes: 'Espacio en disco para los búferes de pausa (GB)',
    liveTvBufferGigabytesHelp: (r: RangeText) =>
      `Los búferes de todos los canales juntos no superan este espacio ni la mitad del espacio libre de la carpeta de segmentos; los minutos más antiguos se borran primero. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    backupsFolder: (folder: string) =>
      `Las copias de seguridad de la base de datos se guardan en ${folder}.`,
    backups: 'Hacer copias de seguridad de la base de datos',
    backupsHelp:
      'Escribe una copia de la base de datos en la carpeta indicada abajo en los momentos que Sistema › Programación fija para su tarea, y borra las más antiguas que superen el número conservado.',
    backupFolderLabel: 'Carpeta de copias de seguridad',
    backupFolderHelp: {
      container:
        'Una carpeta del contenedor de Polyfin, la que se muestra si está vacío, en su volumen de datos. Las copias de seguridad están más seguras en un disco distinto del de la base de datos: monte uno ahí, o en otro lugar e introduzca aquí su ruta. Polyfin debe poder escribir en ella.',
      computer:
        'Una carpeta del ordenador en el que se ejecuta Polyfin, la que se muestra si está vacío, en su carpeta de datos. Las copias de seguridad están más seguras en un disco distinto del de la base de datos: introduzca aquí una carpeta de uno. Polyfin debe poder escribir en ella.',
    },
    backupsKept: 'Copias de seguridad que conservar',
    backupsKeptHelp: (r: RangeText) =>
      `Tras cada copia de seguridad, Polyfin borra sus copias más antiguas que superen este número. Los demás archivos de la carpeta nunca se tocan. De ${r.min} a ${r.max}; ${r.default} de forma predeterminada.`,
    backupPassphrase: 'Frase de contraseña de las copias de seguridad',
    backupPassphraseHelp: (min: number) =>
      `Cifra cada copia de seguridad mientras se escribe, en la carpeta y en cada destino, que así no puede leerla. Al menos ${min} caracteres. No se vuelve a mostrar. Se cifra si el servidor tiene una POLYFIN_SECRET_KEY, y se guarda tal cual si no.`,
    backupPassphraseNew:
      'Guarde esta frase de contraseña en otro lugar que este servidor, como un gestor de contraseñas: una frase de contraseña perdida significa copias de seguridad perdidas. Nadie puede restaurarlas sin ella, ni siquiera Polyfin. Compruébela con el ojo antes de guardar. Las copias de seguridad ya hechas se quedan como están.',
    backupPassphraseRemoved:
      'Las copias de seguridad hechas a partir de ahora no se cifran. Las ya hechas siguen necesitando esta frase de contraseña para restaurarse.',
    lastBackup: 'Última copia de seguridad',
    backupDestinations: 'Destinos',
    backupDestinationsHelp:
      'Cada copia de seguridad se envía también a estos lugares, con el mismo nombre de archivo, una vez escrita en la carpeta: almacenamiento compatible con S3, servidores SFTP o WebDAV. Una subida fallida se reintenta en la siguiente copia de seguridad.',
    webPlayerHelp:
      'Lo que el reproductor web (jellyfin-web, en /web/) muestra además de sus propias páginas. El tema y el script se aplican la próxima vez que se cargue una página del reproductor web; el reproductor web conserva el mensaje de inicio de sesión hasta un minuto.',
    openWebPlayer: 'Abrir el reproductor web',
    webPlayerDefaults: {
      button: 'Restaurar los valores predeterminados',
      help: 'Devuelve el tema, el CSS y el JavaScript personalizados, el mensaje de inicio de sesión y las opciones de esta sección a los valores predeterminados de Polyfin, tras listar lo que cambia.',
      none: 'Cada ajuste de esta sección tiene su valor predeterminado.',
      title: '¿Restaurar los valores predeterminados del reproductor web?',
      changes: 'Estos ajustes vuelven a su valor predeterminado:',
      value: (setting: string, value: string) => `${setting}: ${value}`,
      emptied: (setting: string) => `${setting}: vaciado`,
      kept: 'Las filas de inicio, los temas elegidos en las páginas de los usuarios y la copia guardada en Polyfin se mantienen. También los ajustes que cada usuario eligió en el reproductor web: los restablece con «Restablecer mis preferencias», en Mi cuenta.',
      save: 'Los valores predeterminados van al formulario: «Guardar» los aplica, «Descartar cambios» deja los ajustes como estaban.',
      confirm: 'Restaurar los valores predeterminados',
    },
    webTheme: 'Tema del servidor',
    webThemeHelp:
      'El aspecto del reproductor web para los usuarios que conservan el del servidor; cada usuario puede tener el suyo, en su página en Usuarios. LumaaGlaass es el tema que incluye Polyfin. El aspecto propio de jellyfin-web no tiene CSS ni script personalizados, y cada usuario elige sus temas de visualización en Ajustes › Visualización. Personalizado usa su propio CSS y JavaScript de abajo, que se conservan mientras se elige otro tema.',
    webThemeChoices: {
      lumaaglaass: 'LumaaGlaass',
      none: 'Aspecto propio de jellyfin-web',
      custom: 'Personalizado',
    },
    webThemeReload: 'Tras un cambio, vuelva a cargar las páginas abiertas del reproductor web.',
    webThemeTexts: {
      lumaaglaass:
        'Lo que Polyfin sirve para LumaaGlaass, mostrado aquí sin poder editarse. Elija Personalizado, o «Editar como personalizado», para escribir el suyo.',
      none: 'El aspecto propio de jellyfin-web no sirve CSS ni JavaScript personalizado. Elija Personalizado para escribir el suyo.',
    },
    editAsCustom: 'Editar como personalizado',
    editAsCustomTitle: '¿Reemplazar sus textos personalizados?',
    editAsCustomConfirm:
      'Su CSS y JavaScript personalizados se reemplazan por los de LumaaGlaass, y el tema pasa a Personalizado. Guardar la página conserva el cambio.',
    themeCopy: 'Guardar una copia en Polyfin',
    themeCopyHelp: (depth: number, file: string, total: string, files: number) =>
      `Guarda las hojas de estilos, scripts, fuentes e imágenes que los textos personalizados cargan desde otro sitio, como un tema en un CDN, en la carpeta de datos de Polyfin, y hace que los textos los carguen desde Polyfin: el tema funciona entonces sin llegar a su CDN. Sigue @import, url() y las direcciones que nombran los scripts, ${depth} niveles hacia abajo, solo desde direcciones de internet, hasta ${file} por archivo, y ${total} y ${files} archivos en total.`,
    themeCopySaved: (files: number, size: string, date: string) =>
      `Una copia de ${files === 1 ? 'un archivo' : `${files} archivos`}, ${size}, guardada el ${date}.`,
    themeCopyFiles: 'Archivos guardados',
    themeCopyUnsaved: (count: number) =>
      count === 1
        ? 'No se pudo guardar una dirección; se sigue cargando desde otro sitio:'
        : `No se pudieron guardar ${count} direcciones; se siguen cargando desde otro sitio:`,
    themeCopyMissing: (count: number) =>
      count === 1
        ? 'Falta un archivo de la copia en la carpeta de datos de Polyfin, como tras restaurar una copia de seguridad en otro sistema. Mientras tanto, los navegadores lo cargan desde su dirección original, lo que requiere internet. Actualice la copia para descargarlo de nuevo.'
        : `Faltan ${count} archivos de la copia en la carpeta de datos de Polyfin, como tras restaurar una copia de seguridad en otro sistema. Mientras tanto, los navegadores los cargan desde sus direcciones originales, lo que requiere internet. Actualice la copia para descargarlos de nuevo.`,
    themeCopyOutside: (count: number) =>
      count === 1
        ? 'Los textos personalizados cargan una dirección desde otro sitio:'
        : `Los textos personalizados cargan ${count} direcciones desde otro sitio:`,
    themeCopyStillOutside: (count: number) =>
      count === 1
        ? 'Una dirección añadida después de la copia se carga desde otro sitio; actualice la copia para guardarla también:'
        : `${count} direcciones añadidas después de la copia se cargan desde otro sitio; actualice la copia para guardarlas también:`,
    themeCopyNothing: 'Los textos personalizados no cargan nada desde otro sitio.',
    themeCopyKeep: 'Guardar una copia en Polyfin',
    themeCopyUpdate: 'Actualizar la copia',
    themeCopyRemove: 'Quitar la copia',
    themeCopyRemoveTitle: '¿Quitar la copia?',
    themeCopyRemoveConfirm:
      'Sus archivos se borran, y los textos personalizados vuelven a cargarlos desde sus direcciones originales.',
    themeCopyKept:
      'Copia guardada. Vuelva a cargar las páginas abiertas del reproductor web dentro de un minuto.',
    themeCopyRemoved:
      'Copia quitada. Vuelva a cargar las páginas abiertas del reproductor web dentro de un minuto.',
    themeCopyFailed: 'No se pudo guardar ningún archivo, así que no se hizo ninguna copia:',
    themeCopySaveFirst:
      'Guarde primero sus cambios: la copia se hace a partir de los textos guardados.',
    themeCopyKinds: {
      stylesheet: 'hoja de estilos',
      script: 'script',
      font: 'fuente',
      image: 'imagen',
    },
    themeCopyReasons: {
      private_address: 'en una red local, o redirigida a ella',
      not_http: 'redirigida a una dirección que no es http ni https',
      unavailable: 'no disponible',
      timeout: 'tardó demasiado',
      wrong_type: 'no es un archivo del tipo con que se carga',
      too_large: 'mayor que el límite de un archivo',
      total_too_large: 'más allá del límite de toda la copia',
      too_many_files: 'más allá del número de archivos permitido',
      too_deep: 'nombrada demasiados niveles más abajo',
      built_at_run_time: 'la completa un script al ejecutarse, algo que ninguna copia puede seguir',
    },
    customCss: 'CSS personalizado',
    customCssHelp:
      'Se aplica a todas las páginas del reproductor web, para todos los usuarios, como el CSS personalizado de Jellyfin. Los usuarios pueden desactivarlo en Ajustes › Visualización.',
    customJs: 'JavaScript personalizado',
    customJsHelp:
      'Lo carga cada página del reproductor web, después de sus propios scripts. Vacío, no carga nada.',
    customJsWarningTitle: 'Pegue solo código de confianza',
    customJsWarning:
      'Este script se ejecuta en el navegador de cada usuario que abre el reproductor web de este servidor, con su cuenta. Puede leer lo que ve y actuar en su nombre.',
    loginDisclaimer: 'Mensaje de inicio de sesión',
    loginDisclaimerHelp:
      'Se muestra bajo el formulario de inicio de sesión del reproductor web. Texto sin formato, Markdown o HTML; el reproductor web elimina el HTML no seguro.',
    addVersionsToOpenPage: 'Añadir versiones a la página abierta de un título',
    addVersionsToOpenPageHelp:
      'Añade las versiones que encuentran las extensiones al menú de versiones de la página de una película o un episodio mientras está abierta, manteniendo la versión elegida. Si está desactivado, una página abierta antes de encontrarse ninguna versión sigue mostrando las primeras a medida que llegan, y sus botones de reproducción siguen esperando una versión; las demás aparecen al volver a abrir la página.',
    versionBadges: 'Insignias de las versiones',
    versionBadgesHelp:
      'Muestra una fila de insignias para la versión elegida, bajo el menú Versión de un título y en los controles de reproducción: su resolución, HDR, códec de vídeo, audio, edición e idiomas de audio. Proceden del análisis de la versión en cuanto Polyfin tiene uno o, si no, de las etiquetas de la extensión.',
    posterRatings: 'Mostrar valoraciones en los pósteres',
    posterRatingsHelp:
      'Muestra la valoración con estrella de una película o una serie sobre su póster en el reproductor web cuando llega el puntero o el foco, con las puntuaciones de la crítica y del público mientras haya una clave API de MDBList para valoraciones en Ajustes › Contenido. Para todos los usuarios. Mientras Insignias en los pósteres está activado en Ajustes › Contenido, se muestran las insignias en su lugar.',
    homeRows: 'Filas de inicio',
    homeRowsHelp:
      'Filas que el reproductor web añade a su página de inicio, en su lugar, para todos los usuarios o para los usuarios elegidos. Cada usuario puede desactivar una fila en Mi cuenta › Filas de inicio; las secciones propias del reproductor web siguen en sus Ajustes › Inicio. Cada fila omite lo que el usuario no puede ver: los títulos por encima de su control parental, los géneros bloqueados, los títulos ocultos y las bibliotecas que tiene ocultas.',
    homeRow: {
      loading: 'Cargando las filas de inicio…',
      empty: 'Ninguna fila de inicio',
      emptyHint: 'La página de inicio del reproductor web solo muestra sus propias secciones.',
      add: 'Añadir una fila',
      addTitle: 'Añadir una fila de inicio',
      editTitle: (name: string) => `Editar ${name}`,
      edit: 'Editar',
      delete: 'Borrar',
      deleteTitle: (name: string) => `¿Borrar ${name}?`,
      deleteBody:
        'La fila desaparece de la página de inicio de todos los usuarios, y su biblioteca desaparece de las demás aplicaciones.',
      deleted: (name: string) => `Se ha borrado ${name}.`,
      saved: (name: string) => `Se ha guardado ${name}.`,
      create: 'Añadir',
      creating: 'Añadiendo…',
      save: 'Guardar',
      saving: 'Guardando…',
      name: 'Nombre',
      nameHelp: 'El título de la fila en la página de inicio.',
      becauseNameHelp:
        'Cada fila lleva este nombre, seguido del título al que corresponde: «Porque ha visto Película de ejemplo».',
      watchlistNameHelp:
        'Su nombre en esta lista. Cada usuario ve la fila con el nombre de su propia lista Para ver: el predeterminado en su idioma, o el que le dio.',
      playlistsNameHelp:
        'Su nombre en esta lista y en Mi cuenta. En la página de inicio, cada fila lleva el nombre de su lista de reproducción.',
      kind: 'Tipo',
      kinds: {
        catalog: 'Un catálogo',
        collection: 'Una colección',
        because: 'Porque ha visto',
        new: 'Novedades en sus bibliotecas',
        available: 'Ya disponible',
        waiting: 'Aún en espera',
        trakt: 'Recomendado en Trakt',
        picks: 'Recomendados para usted',
        watchlist: 'Para ver',
        playlists: 'Mis listas de reproducción',
        playlist: 'Lista de reproducción',
      },
      kindDetails: {
        catalog: 'La primera página de un catálogo de extensiones',
        collection: 'Los títulos de una colección',
        because: 'Títulos como los últimos que vio cada usuario',
        new: 'Títulos añadidos en los últimos 7 días',
        available: 'Títulos de Para ver con una versión encontrada',
        waiting: 'Títulos de Para ver aún sin versión',
        trakt: 'Para usuarios que conectaron Trakt',
        picks: 'Según el perfil de gustos de cada usuario',
        watchlist: 'La lista Para ver de cada usuario',
        playlists: 'Una fila por lista que cada usuario marcó con ♥',
        playlist: 'Una lista de reproducción que usted elige',
      },
      kindHelp: {
        catalog:
          'La primera página de un catálogo de las extensiones del servidor, sea o no una biblioteca, como uno de tendencias. Los usuarios que no usan las extensiones del servidor, o para quienes su biblioteca está oculta, no la ven.',
        collection:
          'Los títulos de una colección: una creada por los usuarios, una lista inteligente mostrada como colección o una colección de una extensión.',
        because:
          'Una fila por cada una de las últimas películas y series que reprodujo el usuario, con los títulos similares, tal como los ofrecen las recomendaciones de películas. Ninguna mientras «Títulos similares» esté desactivado.',
        new: 'Los títulos que llegaron a los catálogos de las bibliotecas del usuario en los últimos 7 días, de más reciente a más antiguo. Polyfin los cuenta desde la primera vez que vio cada título en cada catálogo.',
        available:
          'Los títulos no empezados de la lista de reproducción «Para ver» del usuario para los que la última comprobación encontró versiones, de la última encontrada a la primera. Una versión encontrada aún no se ha probado: su reproducción todavía puede fallar.',
        waiting:
          'Los títulos no empezados de la lista de reproducción «Para ver» del usuario para los que la última comprobación no encontró ninguna versión, o que aún no se han estrenado, en el orden de la lista de reproducción. Un título aún no comprobado no está en ninguna de las dos filas.',
        trakt:
          'Las películas y series que Trakt recomienda al usuario, leídas con su conexión a Trakt cada 12 horas, sin las de su colección o su Watchlist de Trakt ni las que ya vio. Solo la ven los usuarios que conectaron Trakt en Mi cuenta › Seguimiento; la primera vez, aparece en cuanto Trakt responde.',
        picks:
          'Las películas y series de las bibliotecas del usuario, listas inteligentes incluidas, que su perfil de gustos sitúa primero, sin las que ya reprodujo ni las de un género que no le gusta. Mientras el perfil no lo conozca lo suficiente, los primeros títulos de las bibliotecas, los más populares primero. Cada usuario ve su perfil en Mi cuenta.',
        watchlist:
          'La lista Para ver de cada usuario, en su orden, con el nombre que tiene para él.',
        playlists:
          'Una fila por cada lista de reproducción que el usuario marcó con ♥ y puede ver, por orden de nombre, cada una con el nombre de su lista. Su lista Para ver queda fuera mientras se le muestre una fila Para ver.',
        playlist:
          'Una lista de reproducción que usted elige, en su orden. Solo la reciben los usuarios que pueden verla: su propietario, aquellos con quienes se comparte, o todos cuando es pública.',
      },
      defaultNames: {
        because: 'Porque ha visto',
        new: 'Novedades en sus bibliotecas',
        available: 'Ya disponible',
        waiting: 'Aún en espera',
        trakt: 'Recomendado en Trakt',
        picks: 'Recomendados para usted',
        watchlist: 'Para ver',
        playlists: 'Mis listas de reproducción',
      },
      catalog: 'Catálogo',
      noCatalog: 'Las extensiones del servidor no tienen ningún catálogo que mostrar.',
      collection: 'Colección',
      noCollection: 'Todavía no hay ninguna colección.',
      collectionSources: {
        users: 'Creada por los usuarios',
        smart: 'Lista inteligente',
        addon: 'Extensión',
      },
      playlist: 'Lista de reproducción',
      playlistHelp:
        'Una lista privada solo se muestra a su propietario y a aquellos con quienes se comparte, aunque la fila se muestre a todos.',
      noPlaylist:
        'Todavía no hay ninguna lista de reproducción. Los usuarios las crean en las apps de Jellyfin.',
      playlistAccess: {
        public: 'Pública',
        shared: 'Compartida',
        private: 'Privada',
      },
      choose: 'Elegir…',
      unknownCatalog: 'Un catálogo que ya no está disponible',
      unknownCollection: 'Una colección que ya no está disponible',
      unknownPlaylist: 'Una lista de reproducción que ya no está disponible',
      count: 'Filas',
      countHelp:
        'Cuántas de las últimas películas y series reproducidas tienen una fila, de 1 a 10.',
      playlistsCountHelp:
        'Cuántas listas marcadas con ♥ tienen fila como máximo, de 1 a 10, las primeras por nombre.',
      place: 'Posición',
      places: {
        top: 'Arriba del todo',
        resume: 'Después de «Seguir viendo»',
        nextup: 'Después de «A continuación»',
        bottom: 'Abajo del todo',
      },
      placeHelp:
        'Dónde la muestra el reproductor web. Cuando la página de inicio de un usuario no muestra esa sección, la fila ocupa la posición anterior.',
      shownTo: 'Visible para',
      everyone: 'Todos los usuarios',
      chosenUsers: 'Usuarios elegidos',
      users: 'Usuarios',
      noUser: 'Elija al menos un usuario.',
      shownToUsers: (count: number) => (count === 1 ? '1 usuario' : `${count} usuarios`),
      rowsCount: (count: number) => (count === 1 ? '1 fila' : `${count} filas`),
      library: 'También una biblioteca en otras aplicaciones',
      libraryHelp:
        'No se puede dar a otras aplicaciones un nuevo tipo de sección de inicio: esto convierte la fila también en una biblioteca, sin tipo, que muestran entre las bibliotecas del usuario, con una fila de sus últimos títulos en su inicio.',
      libraryBadge: 'Biblioteca',
      note: 'Nota para los usuarios',
      noteHelp: (length: number, max: number) =>
        `Se muestra bajo el nombre de la fila en el reproductor web y en la notificación, firmada con su nombre. ${length}/${max}`,
      notify: 'Avisar a los usuarios',
      notifyHelp:
        'Una vez, cuando la fila empieza a mostrarse a cada uno: en sus propios destinos de notificación y en sus aplicaciones que aceptan mensajes, ahora o en su próxima conexión.',
      leavePlayed: 'Quitar los títulos que vieron',
      leavePlayedHelp: 'Un título que un usuario empezó o vio sale de su fila y de su biblioteca.',
      toldCount: (told: number, users: number) => `Avisados: ${told} de ${users}`,
      seenCount: (seen: number, users: number) => `Vista por ${seen} de ${users}`,
      moveLabel: 'Mover',
      schedule: 'Horario',
      scheduleHelp:
        'Cuándo se muestra la fila, en la zona horaria del servidor. Si no se cambia, se muestra siempre.',
      startDate: 'Desde',
      endDate: 'Hasta',
      datesHelp: 'Ambas fechas están incluidas; cualquiera puede quedar vacía.',
      dateOrder: 'La fecha de fin no puede ser anterior a la de inicio.',
      days: 'Días',
      daysHelp: 'Ninguno elegido: todos los días.',
      hours: 'Horas',
      allDay: 'Todo el día',
      someHours: 'Ciertas horas',
      startHour: 'De',
      endHour: 'A',
      hoursHelp:
        'Un fin anterior al inicio pasa la medianoche, y esa noche pertenece al día en que empieza: de 22:00 a 02:00 los viernes termina el sábado a las 02:00.',
      libraryDatesOnly:
        'Una fila que también es una biblioteca solo sigue sus fechas, para que no aparezca y desaparezca cada hora en otras aplicaciones.',
      scheduled: 'Programada',
      notShownNow: 'No se muestra ahora',
      preview: 'Vista previa como…',
      previewTitle: 'Vista previa como un usuario',
      previewUser: 'Usuario',
      previewHelp:
        'Las filas que el reproductor web de este usuario muestra ahora en su página de inicio, en su posición, con su control parental, sus géneros bloqueados, sus títulos ocultos, las bibliotecas ocultas para él y las filas que desactivó. No se muestran las secciones propias del reproductor web.',
      previewChoose: 'Elija un usuario para ver sus filas de inicio.',
      previewLoading: 'Cargando la vista previa…',
      previewEmpty: 'Este usuario no ve ninguna fila de inicio ahora.',
    },
    codeSize: (used: number, max: number) =>
      `${used} KB de ${max >= 1024 ? `${max / 1024} MB` : `${max} KB`}`,
    codeKeys: 'Tab inserta espacios; pulse Escape y luego Tab para salir del campo.',
  },
  settingsPage: {
    searchHint: 'Por nombre o descripción.',
    noMatch: 'Ningún ajuste coincide con esta búsqueda.',
    sections: {
      variables: 'Variables de entorno',
    },
    variablesHelp:
      'Solo lectura. Se definen en el contenedor (entorno de Docker, archivo compose o plantilla de Unraid) y se aplican al iniciarse Polyfin: modifíquelas allí y reinicie el contenedor. Las variables que antes definían otras opciones se copian una sola vez en los ajustes, en el primer inicio de esta versión, y ya no se leen: modifíquelas en los ajustes. Los secretos se ocultan, y la dirección de la base de datos solo muestra su host y el nombre de la base de datos.',
    value: 'Valor en vigor',
    defaultValue: 'Predeterminado',
    setValue: 'Definida',
    hidden: 'Oculta',
    empty: 'Vacía',
    notRead: 'Polyfin no la lee',
    searchPlaceholder: 'Buscar un ajuste',
    results: (count: number) =>
      count === 1 ? '1 ajuste encontrado' : `${count} ajustes encontrados`,
    noMatchHelp: 'Pruebe con otra palabra, como el nombre de una variable o de un servicio.',
    variableHint: 'Variable de entorno',
    ledes: {
      general:
        'El nombre del servidor, su idioma, cómo inician sesión las aplicaciones y cómo lo encuentran, y la búsqueda de nuevas versiones.',
      moonfin:
        'El compañero que buscan las aplicaciones de Moonfin, los ajustes con los que empiezan y los mensajes a sus usuarios.',
      playback:
        'Cómo prepara y lee Polyfin lo que reproduce, qué guarda de los archivos leídos, el historial de reproducción y los idiomas predeterminados.',
      versions:
        'Qué versión de una película o un episodio se reproduce primero y qué versiones se ocultan.',
      content:
        'Botones para saltar la introducción, títulos similares, imágenes generadas, valoraciones, letras de canciones, volumen uniforme entre canciones y umbrales de reproducción.',
      catalogs: 'Cuánto lee Polyfin de los catálogos de las extensiones, y con qué frecuencia.',
      security:
        'Extensiones e importaciones propias de los usuarios, cuentas bloqueadas, dispositivos sin usar y proxies inversos.',
      liveTv:
        'Con qué frecuencia se vuelven a descargar las listas de canales y las guías IPTV, y cuánto de cada canal se guarda para pausar y retroceder.',
      diagnostics: 'El registro detallado y las variables de entorno en vigor.',
      notifications:
        'Dónde avisa Polyfin, para cada usuario, de nuevos episodios, grabaciones, reproducciones y conexiones que se detienen, y de problemas del estado del sistema, nuevos usuarios, nuevas versiones y cuentas bloqueadas, y dónde envía el resumen semanal y los resúmenes del mes y del año.',
    },
    groups: {
      skip: 'Saltar introducción y créditos',
      titlePages: 'Páginas de títulos',
      images: 'Imágenes',
      releases: 'Estrenos de películas',
      ratings: 'Valoraciones',
      posters: 'Pósteres',
      music: 'Música',
      thresholds: 'Umbrales de reproducción',
    },
    leaveTitle: '¿Salir sin guardar?',
    leaveBody:
      'Los cambios realizados en esta sección aún no se han guardado. Se perderán si sale.',
    leave: 'Salir sin guardar',
    stay: 'Quedarse',
    variablesEmpty: 'No hay variables que mostrar',
    variablesEmptyHelp: 'Defina variables POLYFIN_ en el contenedor y reinícielo.',
  },
}

export default settings
