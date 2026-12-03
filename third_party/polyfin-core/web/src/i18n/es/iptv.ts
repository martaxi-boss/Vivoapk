import type en from '../en/iptv'

const iptv: typeof en = {
  iptv: {
    address: 'Dirección',
    lastFetch: 'Última descarga',
    nextFetch: 'Próxima descarga',
    never: 'Nunca',
    errors: {
      unreachable:
        'La última descarga ha fallado: no se pudo conectar con el servidor. Se conservan los canales anteriores.',
      private_network:
        'La última descarga ha fallado: esta dirección pertenece a una red local. Solo los administradores pueden usar este tipo de direcciones.',
      too_large:
        'La última descarga ha fallado: la lista es demasiado grande. Se conservan los canales anteriores.',
      malformed:
        'La última descarga ha fallado: el servidor no devolvió una lista de canales o rechazó el inicio de sesión. Se conservan los canales anteriores.',
      rate_limited:
        'La última descarga ha fallado: el servidor ha pedido a Polyfin que reduzca la frecuencia. Se volverá a intentar en unos minutos; se conservan los canales anteriores.',
      file_unreadable:
        'La última descarga ha fallado: el archivo ya no está, o Polyfin ya no puede leerlo. Se conservan los canales anteriores.',
      file_refused:
        'La última descarga ha fallado: solo los administradores pueden usar un archivo del servidor. Se conservan los canales anteriores.',
    } as Record<string, string>,
  },
  lineup: {
    open: 'Abrir la fuente',
    description:
      'Lo que esta fuente importa y cómo la muestran las aplicaciones de Jellyfin: sus canales de televisión en vivo, con su orden, nombres y guías de programación, y sus películas y series.',
    backMine: 'Volver a mis fuentes',
    notFoundTitle: 'Fuente no encontrada',
    reset: 'Restablecer',
    unmappedNotice: (count: string) => `${count} canales no tienen guía.`,
    openMapping: 'Abrir la asignación',
    archivedNotice: (count: number, formatted: string) =>
      count === 1
        ? 'Un canal conserva sus programas pasados: las aplicaciones de Jellyfin los reproducen desde Replay.'
        : `${formatted} canales conservan sus programas pasados: las aplicaciones de Jellyfin los reproducen desde Replay.`,
    openArchived: 'Verlos',
    channelsEmpty: 'Todavía no hay canales',
    channelsEmptyHelp:
      'La lista no se ha descargado o no se importa nada. Vuelva a descargarla desde la cabecera o cambie lo que se importa.',
    guidesNoneHelp: 'Añada abajo la dirección de una guía XMLTV y, después, guarde.',
    dragHandle: (name: string) => `Arrastrar ${name}`,
    guideErrors: {
      unreachable:
        'La última descarga falló: no se pudo descargar la guía. Compruebe la dirección e inténtelo de nuevo.',
      private_network:
        'La última descarga falló: esta guía está en una dirección de red local. Solo los administradores pueden usar este tipo de direcciones.',
      too_large: 'La última descarga falló: la guía supera los 300 MB.',
      malformed: 'La última descarga falló: este archivo no es una guía XMLTV.',
      channels_unreachable:
        'La última descarga falló: la extensión no devolvió los canales de este catálogo. Inténtelo de nuevo más tarde.',
      rate_limited:
        'La última descarga falló: el servidor pidió a Polyfin que redujera el ritmo. Se volverá a intentar en unos minutos.',
      file_unreadable:
        'La última descarga falló: el archivo ya no está, o Polyfin ya no puede leerlo.',
      file_refused:
        'La última descarga falló: solo los administradores pueden usar un archivo del servidor.',
      empty:
        'La última descarga falló: la guía respondió sin ningún programa. Se conserva la última guía descargada.',
    } as Record<string, string>,
    sectionsLabel: 'Secciones',
    sections: {
      summary: 'Resumen',
      options: 'Opciones de importación',
      categories: 'Categorías',
      channels: 'Canales',
      guides: 'Guías',
      mapping: 'Asignación de guías',
    },
    close: 'Cerrar',
    pager: {
      label: 'Páginas',
      labelEnd: 'Páginas, debajo de la lista',
      range: (from: string, to: string, total: string) => `${from}–${to} de ${total}`,
      previous: 'Anterior',
      next: 'Siguiente',
    },
    summary: {
      categories: 'Categorías activadas',
      shown: 'Canales mostrados',
      mappedOf: (mapped: string, total: string) => `${mapped} de ${total} con guía`,
      shownOf: (shown: string, total: string) => `${shown} mostrados de ${total}`,
      mapped: 'Con guía',
      entries: 'Entradas en directo',
      listTitle: 'Listas',
      refreshHelp:
        'Vuelve a descargar las listas (la lista en directo y, si se importan, las de películas y series) y, después, actualiza la parrilla de canales, la asignación de guías y las bibliotecas. Sus cambios se conservan en todos los canales que sigan en la lista.',
      refresh: 'Volver a descargar',
      refreshing: 'Descargando…',
      refreshed: 'Las listas se han vuelto a descargar y la fuente se ha actualizado.',
      vodTitle: 'Películas y series',
      movies: 'Películas importadas',
      series: 'Series importadas',
      episodes: 'Episodios conocidos',
      vodShort: (movies: string, series: string) =>
        `${movies} películas y ${series} series importadas`,
      lastAttempt: 'Último intento',
      allChannels: (count: string) => `Los ${count} canales`,
      hidden: 'Oculto',
      noGuide: 'Sin guía',
    },
    descriptions: {
      title: 'Descripciones de metadatos',
      counts: (described: string, titles: string, notFound: string, noId: string) =>
        `${described} de ${titles} títulos con id de TMDB o IMDb descritos, ${notFound} no encontrados por las extensiones de metadatos, ${noId} sin id`,
      failing: (count: number, figure: string) =>
        count === 1
          ? '1 título falló: se volverá a intentar en una descripción posterior, una vez pasada su espera.'
          : `${figure} títulos fallaron: se volverán a intentar en una descripción posterior, una vez pasada su espera.`,
      start: 'Describir los títulos ahora',
      stop: 'Dejar de describir',
      started: 'Los títulos se están describiendo en segundo plano.',
      ended: 'La descripción de los títulos ha terminado.',
      memberHelp:
        'Los títulos se describen con las extensiones de metadatos al abrirlos. Solo los administradores describen títulos en segundo plano.',
      help: 'Describe en segundo plano, con las extensiones de metadatos, los títulos cuyo id de TMDB o IMDb da la lista del proveedor y que aún no se han descrito, como lo haría abrirlos. Un título que las extensiones no encuentran conserva el nombre del proveedor.',
      nothingWaiting:
        'Todos los títulos con id de TMDB o IMDb están descritos, o esperan antes de volver a intentarse.',
      enrichmentOff:
        'Los títulos no se describen con las extensiones de metadatos: actívelo en Opciones de importación.',
      confirmTitle: (count: number, figure: string) =>
        count === 1
          ? '¿Describir 1 título con las extensiones de metadatos?'
          : `¿Describir ${figure} títulos con las extensiones de metadatos?`,
      confirmBody: (pace: string, span: string, named: boolean) =>
        `Un título cada ${pace} segundos: unos ${span} a este ritmo.` +
        (named
          ? ' Los títulos encontrados toman el nombre de la extensión en todas las aplicaciones.'
          : ''),
      queued: 'Esperando para describir los títulos',
      running: (done: string, titles: string) => `Describiendo títulos: ${done} de ${titles}`,
      progress: 'Progreso de las descripciones',
      stopped: (done: string, titles: string) => `Detenido en ${done} de ${titles}`,
      failed: 'No se han podido describir los títulos',
    },
    tuner: {
      title: 'Sintonizador',
      help: 'El sintonizador reproduce a la vez tantos canales como sintonizadores tiene. Varios espectadores de un mismo canal comparten un sintonizador; una grabación ocupa el sintonizador de un canal que solo se está viendo.',
      model: 'Modelo',
      device: 'ID del dispositivo',
      tuners: 'Sintonizadores',
      tunersHelp: 'Canales reproducidos a la vez',
      favoritesSaved: (on: boolean): string =>
        on
          ? 'Solo se conservan los canales favoritos del sintonizador.'
          : 'Se conservan todos los canales del sintonizador.',
      scan: 'Buscar canales',
      scanHelp:
        'El sintonizador vuelve a recorrer sus frecuencias en busca de canales, lo que tarda unos minutos y mantiene ocupados sus sintonizadores; sus canales se vuelven a leer al terminar el escaneo.',
      scanning: 'Escaneando…',
      scanStarted: 'El sintonizador ha empezado a buscar canales.',
      scanDone: 'El escaneo ha terminado y se han vuelto a leer los canales del sintonizador.',
      scanProgress: 'Progreso del escaneo',
      scanFound: (progress: string, found: string) =>
        `${progress} % escaneado, ${found} canales encontrados`,
      unreachable: 'El sintonizador no respondió al abrir un canal.',
      failed: 'El sintonizador no pudo reproducir un canal.',
    },
    options: {
      title: 'Opciones de importación',
      help: 'Al guardar se reconstruyen la parrilla de canales y las bibliotecas a partir de las listas ya descargadas; solo se descarga un tipo de título que se acabe de activar. Los nombres, el orden, los traslados, los números, los canales activados y las asignaciones de la guía se conservan para cada canal que siga presente.',
      categoriesMode: 'Categorías',
      categoriesModeHelp:
        'Los grupos del proveedor, o una categoría por cada país encontrado en los nombres.',
      categoriesOriginal: 'Como los agrupa el proveedor',
      categoriesCountry: 'Una por país',
      channelsMode: 'Canales',
      channelsModeHelp:
        'Al fusionar, las entradas con el mismo nombre en una categoría (como FHD, HD y SD) pasan a ser un solo canal con varias transmisiones, la mejor en primer lugar.',
      channelsOriginal: 'Uno por entrada',
      channelsMerged: 'Fusionar variantes de calidad',
      numbering: 'Numeración',
      numberingHelp: 'Un canal con un número fijo lo conserva.',
      numberingProvider: 'Los números del proveedor',
      numberingSequential: 'En el orden de la parrilla',
      newChannels: 'Activar canales nuevos',
      newChannelsHelp:
        'Los canales que aparecen al volver a descargar la lista llegan activados. Si está desactivado, llegan desactivados para que los revise.',
      save: 'Guardar y reconstruir',
      saving: 'Reconstruyendo…',
      saved: 'Opciones guardadas. Se ha reconstruido la fuente.',
    },
    content: {
      title: 'Qué importar',
      help: 'Elija lo que esta fuente aporta a las aplicaciones de Jellyfin. Puede cambiarlo más adelante desde la página de la fuente.',
      liveTv: 'Canales de televisión en vivo',
      liveTvHelp: 'Los canales en directo, con sus categorías, números y guías de programación.',
      movies: 'Películas',
      moviesHelp: 'Las películas a la carta del proveedor, en bibliotecas de películas.',
      series: 'Series',
      seriesHelp: 'Las series a la carta del proveedor, con sus temporadas y episodios.',
      none: 'Elija al menos una opción.',
      liveTitle: 'Televisión en vivo',
      vodTitle: 'Películas y series',
      liveOffWarning:
        'Desactivar la televisión en vivo elimina su biblioteca y sus guías (tendría que volver a añadir las guías). Las categorías, los canales y sus cambios se conservan para cuando la vuelva a activar.',
      liveOff: 'Los canales de televisión en vivo no se importan desde esta fuente.',
      liveOffAction: 'Cambiarlo en Opciones de importación',
      notImported: 'No importado',
    },
    vod: {
      libraries: 'Bibliotecas',
      librariesHelp:
        'Una biblioteca de Películas y otra de Series, en las que la categoría de cada título pasa a ser su género; o una biblioteca por cada categoría del proveedor. Con muchas categorías, eso supone muchas bibliotecas: usted elige cuáles muestran las aplicaciones de Jellyfin en Bibliotecas.',
      librariesType: 'Una por tipo: Películas, Series',
      librariesCategory: 'Una por categoría del proveedor',
      enrichment: 'Describir los títulos con las extensiones de metadatos',
      enrichmentHelp:
        'Cuando una película o serie tiene un id de TMDB o IMDb, al abrirla se piden a la extensión de metadatos del servidor su descripción, ilustraciones y valoración: una solicitud por título, la primera vez que se abre, y después se conserva. Si está desactivado, los títulos muestran solo lo que da el proveedor, sin clasificación, por lo que los usuarios que bloquean los títulos sin clasificar no los ven.',
      metadataNames: 'Nombrar los títulos según las extensiones de metadatos',
      metadataNamesHelp:
        'Una vez abierta, una película o serie que describe la extensión de metadatos toma su nombre, y sus episodios sus títulos; las búsquedas la encuentran por cualquiera de los dos nombres. Los títulos aún no abiertos conservan el nombre del proveedor, así que las listas mezclan ambos hasta que se abren. Un nombre puesto con Editar metadatos sigue teniendo prioridad. Si está desactivado, vuelven los nombres del proveedor, y los nombres aprendidos se conservan para cuando se vuelva a activar. Solo funciona mientras los títulos se describen con las extensiones de metadatos.',
      describeAfterDownload: 'Describir los títulos nuevos tras cada descarga',
      describeAfterDownloadHelp:
        'Tras cada descarga, los títulos nuevos, o cuyo id de TMDB o IMDb cambió, se describen en segundo plano con las extensiones de metadatos, uno cada 2 segundos, y toman su nombre mientras Nombrar los títulos según las extensiones de metadatos esté activado. La primera vez son todos los títulos aún no descritos, lo que lleva horas en una lista grande. Los títulos sin id en la lista del proveedor quedan como están. Solo funciona mientras los títulos se describen con las extensiones de metadatos.',
      titleVersions: 'Agrupar las copias de un título como versiones',
      titleVersionsHelp:
        'Una película o serie que el proveedor lista más de una vez con el mismo id de TMDB se convierte en un solo título, cuyas versiones son el archivo de cada copia, con su calidad y su categoría como nombre. Los episodios de una serie se emparejan por número de temporada y de episodio; un episodio que solo tiene una copia se conserva. Al abrir un título así se piden al proveedor los detalles de cada copia, alrededor de una solicitud por segundo. Lo que los usuarios hicieron con cada copia (visto, punto de reanudación, favorito, valoración) pasa al título. Si está desactivado, las copias vuelven a ser títulos propios, cada una con sus datos, y los del grupo quedan en el título de la primera copia. Una copia emparejada con un id de TMDB erróneo puede mantenerse aparte en Contenido › Versiones.',
    },
    vodExclusions: {
      title: 'Categorías que importar',
      help: 'Las categorías desmarcadas no se importan. Las categorías que el proveedor añada más adelante sí se importarán.',
      by: 'Mostrar',
      byMovie: 'Películas',
      bySeries: 'Series',
      search: 'Buscar en las categorías',
      includeAll: 'Incluir todas',
      excludeAll: 'Excluir todas',
      includeListed: 'Incluir las mostradas',
      excludeListed: 'Excluir las mostradas',
      keptInView: (kept: string, total: string) =>
        `En esta vista, se importan ${kept} de ${total} títulos`,
      excludedKeys: (movies: number, series: number) =>
        [
          movies > 0
            ? movies === 1
              ? '1 categoría de películas'
              : `${movies} categorías de películas`
            : '',
          series > 0
            ? series === 1
              ? '1 categoría de series'
              : `${series} categorías de series`
            : '',
        ]
          .filter(Boolean)
          .join(' y ') + (movies + series === 1 ? ' excluida' : ' excluidas'),
      titleCount: (count: number) => (count === 1 ? '1 título' : `${count} títulos`),
      noCategory: 'Sin categoría',
      noMatch: 'Ninguna categoría coincide.',
      tooMany: 'Se pueden excluir como máximo 5.000 categorías.',
    },
    exclusions: {
      title: 'Categorías que importar',
      help: 'Las categorías desmarcadas no se importan. Se pueden desmarcar tanto grupos como países: una entrada que esté en cualquiera de ellos queda excluida.',
      by: 'Mostrar',
      byGroup: 'Por grupo',
      byCountry: 'Por país',
      search: 'Buscar en las categorías',
      includeAll: 'Incluir todas',
      excludeAll: 'Excluir todas',
      includeListed: 'Incluir las mostradas',
      excludeListed: 'Excluir las mostradas',
      keptInView: (kept: string, total: string) =>
        `En esta vista, se importan ${kept} de ${total} entradas`,
      excludedKeys: (groups: number, countries: number) =>
        [
          groups > 0 ? (groups === 1 ? '1 grupo' : `${groups} grupos`) : '',
          countries > 0 ? (countries === 1 ? '1 país' : `${countries} países`) : '',
        ]
          .filter(Boolean)
          .join(' y ') + (groups + countries === 1 ? ' excluido' : ' excluidos'),
      channelCount: (count: number) => (count === 1 ? '1 canal' : `${count} canales`),
      noGroup: 'Sin grupo',
      otherCountries: 'Otros países',
      noMatch: 'Ninguna categoría coincide.',
      tooMany: 'Se pueden excluir como máximo 5.000 categorías.',
    },
    categories: {
      title: 'Categorías',
      help: 'Se muestran en este orden en las aplicaciones de Jellyfin. Arrastre una categoría, o use sus flechas, para moverla.',
      reorderOff: 'Borre la búsqueda para cambiar el orden.',
      search: 'Buscar en las categorías',
      enableAll: 'Activar todas',
      disableAll: 'Desactivar todas',
      enableListed: 'Activar las mostradas',
      disableListed: 'Desactivar las mostradas',
      bulkDone: (count: number) =>
        count === 1 ? '1 categoría modificada.' : `${count} categorías modificadas.`,
      empty: 'Todavía no hay categorías: no se ha descargado la lista.',
      noMatch: 'Ninguna categoría coincide.',
      createTitle: 'Nueva categoría',
      createHelp: 'Una categoría propia, para reunir canales de cualquier categoría.',
      createLabel: 'Nombre',
      create: 'Crear',
      created: (name: string) => `Se ha creado ${name} al final de la lista.`,
      enabledLabel: (name: string) => `Mostrar ${name}`,
      custom: 'Propia',
      providerName: (name: string) => `Nombre del proveedor: ${name}`,
      channelCounts: (enabled: string, total: string) => `${enabled} de ${total} canales activados`,
      channels: 'Canales',
      channelsLabel: (name: string) => `Canales de ${name}`,
      renameLabel: (name: string) => `Cambiar el nombre de ${name}`,
      delete: 'Borrar',
      deleteLabel: (name: string) => `Borrar ${name}`,
      resetNameLabel: (name: string) => `Usar el nombre del proveedor para ${name}`,
      deleteConfirm: (name: string) =>
        `¿Borrar ${name}? Sus canales vuelven a la categoría de su proveedor.`,
    },
    channels: {
      title: 'Canales',
      help: 'Elija una categoría, sin otros filtros, para cambiar el orden de sus canales.',
      reorderHelp: 'Arrastre un canal, o use sus flechas, para moverlo dentro de su categoría.',
      search: 'Buscar por nombre o id. de guía',
      category: 'Categoría',
      allCategories: 'Todas las categorías',
      enabledFilter: 'Activado o no',
      shownFilter: 'En las aplicaciones',
      mappedFilter: 'Guía',
      archiveFilter: 'Archivo',
      any: 'Todos',
      on: 'Activados',
      off: 'Desactivados',
      shown: 'Visibles',
      hidden: 'No visible',
      hiddenHelp:
        'Activado, pero su categoría está desactivada o ninguna de sus transmisiones está activada.',
      needsDrm: 'Necesita un DRM',
      needsDrmHelp:
        'Cada una de sus transmisiones activadas necesita un DRM que Polyfin no admite, como Widevine.',
      mapped: 'Con guía',
      unmapped: 'Sin guía',
      archived: 'Con archivo',
      notArchived: 'Sin archivo',
      archiveDays: (days: number) => (days === 1 ? 'Replay, 1 día' : `Replay, ${days} días`),
      archiveHelp:
        'El proveedor conserva durante ese tiempo los programas pasados de este canal: las aplicaciones de Jellyfin los reproducen desde Replay.',
      manual: 'Guía asignada manualmente',
      streamCount: (count: number) => `${count} transmisiones`,
      selectPage: 'Seleccionar esta página',
      select: (name: string) => `Seleccionar ${name}`,
      selected: (count: number) => (count === 1 ? '1 seleccionado' : `${count} seleccionados`),
      turnOn: 'Activar',
      turnOff: 'Desactivar',
      clearSelection: 'Borrar la selección',
      bulkDone: (count: number) =>
        count === 1 ? '1 canal modificado.' : `${count} canales modificados.`,
      noMatch: 'Ningún canal coincide con estos filtros.',
      enabledLabel: (name: string) => `Activar ${name}`,
      edit: 'Editar',
      editLabel: (name: string) => `Editar ${name}`,
    },
    keyword: {
      title: 'Modificar por palabra clave',
      help: 'Activa o desactiva todos los canales cuyo nombre, nombre del proveedor o id. de guía contiene una palabra, después de contarlos.',
      label: 'Palabra clave',
      hint: 'Al menos 2 caracteres, por ejemplo «4K» o «Deportes».',
      inCategory: 'Solo en la categoría elegida arriba',
      count: 'Contar',
      counting: 'Contando…',
      matched: (count: string) => `${count} canales coinciden.`,
      turnOn: (count: string) => `Activar los ${count}`,
      turnOff: (count: string) => `Desactivar los ${count}`,
      done: (count: number) =>
        count === 1 ? '1 canal modificado.' : `${count} canales modificados.`,
    },
    editor: {
      title: (name: string) => `Editar ${name}`,
      shownInApps: 'Visible en las aplicaciones de Jellyfin',
      notShownInApps: 'No visible en las aplicaciones de Jellyfin',
      needsDrm: 'Sus transmisiones activadas necesitan un DRM que Polyfin no admite.',
      numberNow: (number: string) => `número ${number}`,
      name: 'Nombre',
      providerValue: (value: string) => `Del proveedor: ${value}`,
      resetName: 'Usar el nombre del proveedor',
      logo: 'Dirección del logotipo',
      logoHint: 'Una dirección de imagen https://.',
      resetLogo: 'Usar el logotipo del proveedor',
      description: 'Descripción',
      category: 'Categoría',
      providerCategory: '(del proveedor)',
      movedHint: 'Movido desde la categoría del proveedor.',
      number: 'Número fijo',
      numberHint: 'De 1 a 99.999. Vacío: se aplica la numeración de la parrilla de canales.',
      numberInvalid: 'Introduzca un número entero de 1 a 99.999, o déjelo vacío.',
      saved: 'Canal guardado.',
      guideTitle: 'Guía de programación',
      providerGuideId: 'Id. de guía del proveedor',
      mappedTo: 'Toma su guía de',
    },
    streams: {
      title: 'Transmisiones',
      help: 'Las aplicaciones reproducen la primera transmisión activada; si falla, se prueban las siguientes.',
      provider: 'Del proveedor',
      custom: 'Propias',
      unnamed: 'Transmisión',
      save: 'Guardar las transmisiones',
      saveFirst: 'Guarde primero el orden.',
      removeLabel: (label: string) => `Eliminar la transmisión ${label}`,
      addTitle: 'Añadir una transmisión',
      url: 'Dirección de la transmisión',
      urlHint: 'Una dirección http(s). Puede contener credenciales: nunca se muestra completa.',
      label: 'Etiqueta',
      labelHint: 'Hasta 32 caracteres.',
      defaultLabel: 'Personalizada',
      add: 'Añadir la transmisión',
      adding: 'Añadiendo…',
      drm: (name: string) => `Necesita ${name}, que Polyfin no admite`,
      failures: {
        dead: 'Ninguna transmisión en directo',
        refused: 'Rechazada por el proveedor',
        timeout: 'No llegó nada',
        drm: 'Necesita un DRM que Polyfin no admite',
        keys: 'Las claves de la lista no la descifran',
      },
      leftOutUntil: 'descartada hasta',
      retry: 'Reintentar todas las transmisiones',
      retried: 'Se probarán todas las transmisiones en el próximo inicio.',
    },
    guides: {
      title: 'Guías',
      help: 'Guías XMLTV, por orden: cada canal toma su programación de la primera guía que lo incluya. Las direcciones pueden contener credenciales: nunca se muestran completas.',
      channels: 'Canales',
      mapped: 'Con guía',
      unmapped: 'Sin guía',
      manual: 'Asignados manualmente',
      none: 'Aún no hay ninguna guía.',
      address: 'Dirección de la guía',
      addressHint: 'Archivo XMLTV sin comprimir o comprimido (.gz). Como máximo 10 guías.',
      addressOrFile: 'Dirección o archivo de la guía',
      addressOrFileHint:
        'Archivo XMLTV sin comprimir o comprimido (.gz), por su dirección o su ruta en el servidor. Como máximo 10 guías.',
      keptHint:
        'Una guía guardada conserva su dirección: para cambiarla, añada la nueva dirección y luego elimine la guía anterior. Los canales asignados manualmente a la guía anterior vuelven a la asignación automática.',
      tooMany: 'Este catálogo tiene 10 guías: elimine una para añadir otra.',
      add: 'Añadir',
      remove: 'Eliminar',
      removeLabel: (url: string) => `Eliminar la guía ${url}`,
      notSaved: 'Se descargará al guardar.',
      save: 'Guardar y descargar',
      saving: 'Descargando…',
      saved: 'Guías guardadas y descargadas.',
      saveFirst: 'Guarde primero la lista.',
      refresh: 'Descargar las guías',
      refreshing: 'Descargando las guías…',
      refreshed: 'Guías descargadas de nuevo y canales asignados.',
      ok: 'Descargada',
      failing: 'Con errores',
      notYet: 'Aún no descargada',
      fetched: 'Última descarga',
      contents: (channels: string, programmes: string) =>
        `${channels} canales, ${programmes} programas`,
      next: 'Próxima descarga',
    },
    automap: {
      title: 'Asignación automática',
      help: 'Asocia los canales con los canales de las guías por identificador de guía y luego por nombre, recorriendo las guías por orden. Las asignaciones manuales se conservan, salvo que reasigne todos los canales.',
      unmapped: 'Asignar los canales sin guía',
      remap: 'Reasignar todos los canales',
      remapConfirm:
        '¿Reasignar todos los canales? Se descartarán las asignaciones manuales, incluidas las de «sin guía».',
      running: 'Asignando…',
      done: (changed: string, mapped: string, channels: string) =>
        `${changed} modificados. ${mapped} de ${channels} canales tienen guía.`,
    },
    mapping: {
      title: 'Asignación de guías',
      help: 'El canal de la guía del que cada canal toma su programación. Asígnelo manualmente cuando la coincidencia automática sea incorrecta o no exista.',
      show: 'Mostrar',
      states: {
        all: 'Todos',
        mapped: 'Con guía',
        unmapped: 'Sin guía',
        manual: 'Asignados manualmente',
      },
      search: 'Buscar en los canales',
      empty: 'Ningún canal coincide.',
      emptyHow:
        'Sus canales aparecerán aquí cuando se listen, cada uno con el canal de la guía que usa.',
      none: 'Sin guía',
      manualNone: 'Asignado manualmente',
      manual: 'Asignado manualmente',
      automatic: 'Automático',
      change: 'Cambiar',
      changeLabel: (name: string) => `Cambiar el canal de la guía de ${name}`,
      noGuide: 'Sin guía',
      noGuideLabel: (name: string) => `Sin guía para ${name}`,
      backToAutomatic: 'Volver a automático',
      automaticLabel: (name: string) => `Volver a asignar ${name} automáticamente`,
      changed: (name: string, guide: string) => `${name}: ${guide}.`,
    },
    picker: {
      title: (name: string) => `Canal de la guía para ${name}`,
      search: 'Buscar en las guías por nombre o ID',
      guide: 'Guía',
      allGuides: 'Todas las guías',
      guideN: (position: number) => `Guía ${position}`,
      alsoNamed: (names: string) => `También: ${names}`,
      now: (title: string, start: string, end: string) => `Ahora: ${title} (${start}–${end})`,
      nothingNow: 'No se emite nada ahora',
      choose: 'Elegir',
      chooseLabel: (name: string) => `Elegir ${name}`,
      empty: 'Ningún canal de la guía coincide.',
      noGuides: 'Este catálogo aún no tiene ninguna guía: añada una en «Guías».',
    },
    catalog: {
      titleLoading: 'Guías',
    },
    library: {
      guides: (count: number) => (count === 1 ? '1 guía' : `${count} guías`),
      mapped: (mapped: string, channels: string) => `${mapped} de ${channels} canales con guía`,
    },
  },
}

export default iptv
