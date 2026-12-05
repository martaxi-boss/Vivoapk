import type en from '../en/iptv'

const iptv: typeof en = {
  iptv: {
    address: 'Endereço',
    lastFetch: 'Último download',
    nextFetch: 'Próximo download',
    never: 'Nunca',
    errors: {
      unreachable:
        'O último download falhou: não foi possível acessar o servidor. Os canais anteriores foram mantidos.',
      private_network:
        'O último download falhou: este endereço está em uma rede local. Apenas administradores podem usar esse tipo de endereço.',
      too_large:
        'O último download falhou: a lista é grande demais. Os canais anteriores foram mantidos.',
      malformed:
        'O último download falhou: o servidor não retornou uma lista de canais ou recusou o login. Os canais anteriores foram mantidos.',
      rate_limited:
        'O último download falhou: o servidor pediu ao Polyfin para reduzir a frequência. Uma nova tentativa será feita em alguns minutos; os canais anteriores foram mantidos.',
      file_unreadable:
        'O último download falhou: o arquivo sumiu, ou o Polyfin não consegue mais lê-lo. Os canais anteriores foram mantidos.',
      file_refused:
        'O último download falhou: só administradores podem usar um arquivo do servidor. Os canais anteriores foram mantidos.',
    } as Record<string, string>,
  },
  lineup: {
    open: 'Abrir a fonte',
    description:
      'O que esta fonte importa e como os aplicativos Jellyfin a exibem: seus canais de TV ao Vivo, com ordem, nomes e guias de programação, e seus filmes e séries.',
    backMine: 'Voltar para minhas fontes',
    notFoundTitle: 'Fonte não encontrada',
    reset: 'Redefinir',
    unmappedNotice: (count: string) => `${count} canais não têm guia.`,
    openMapping: 'Abrir o mapeamento',
    archivedNotice: (count: number, formatted: string) =>
      count === 1
        ? 'Um canal mantém seus programas anteriores: os aplicativos Jellyfin os reproduzem a partir do Replay.'
        : `${formatted} canais mantêm seus programas anteriores: os aplicativos Jellyfin os reproduzem a partir do Replay.`,
    openArchived: 'Ver canais',
    channelsEmpty: 'Nenhum canal ainda',
    channelsEmptyHelp:
      'A lista não foi baixada ou nada está sendo importado. Baixe-a novamente pelo cabeçalho ou altere o que importar.',
    guidesNoneHelp: 'Adicione o endereço de um guia XMLTV abaixo e depois salve.',
    dragHandle: (name: string) => `Arrastar ${name}`,
    guideErrors: {
      unreachable:
        'A última busca falhou: não foi possível baixar o guia. Verifique o endereço e tente novamente.',
      private_network:
        'A última busca falhou: este guia está em um endereço de rede local. Somente administradores podem usar esses endereços.',
      too_large: 'A última busca falhou: o guia tem mais de 300 MB.',
      malformed: 'A última busca falhou: este arquivo não é um guia XMLTV.',
      channels_unreachable:
        'A última busca falhou: o complemento não listou os canais deste catálogo. Tente novamente mais tarde.',
      rate_limited:
        'A última busca falhou: o servidor pediu ao Polyfin que diminuísse o ritmo. Uma nova tentativa será feita em alguns minutos.',
      file_unreadable:
        'A última busca falhou: o arquivo sumiu, ou o Polyfin não consegue mais lê-lo.',
      file_refused: 'A última busca falhou: só administradores podem usar um arquivo do servidor.',
      empty:
        'A última busca falhou: o guia respondeu sem nenhum programa. O último guia baixado é mantido.',
    } as Record<string, string>,
    sectionsLabel: 'Seções',
    sections: {
      summary: 'Resumo',
      options: 'Opções de importação',
      categories: 'Categorias',
      channels: 'Canais',
      guides: 'Guias',
      mapping: 'Mapeamento de guias',
    },
    close: 'Fechar',
    pager: {
      label: 'Páginas',
      labelEnd: 'Páginas, abaixo da lista',
      range: (from: string, to: string, total: string) => `${from}–${to} de ${total}`,
      previous: 'Anterior',
      next: 'Próxima',
    },
    summary: {
      categories: 'Categorias ativadas',
      shown: 'Canais exibidos',
      mappedOf: (mapped: string, total: string) => `${mapped} de ${total} com guia`,
      shownOf: (shown: string, total: string) => `${shown} exibidos de ${total}`,
      mapped: 'Com guia',
      entries: 'Entradas ao vivo',
      listTitle: 'Listas',
      refreshHelp:
        'Baixa as listas novamente (a lista ao vivo e as listas de filmes e séries, quando importadas) e depois atualiza a lista de canais, o mapeamento de guias e as bibliotecas. Suas edições são mantidas para todos os canais que continuam na lista.',
      refresh: 'Baixar novamente',
      refreshing: 'Baixando…',
      refreshed: 'As listas foram baixadas novamente e a fonte foi atualizada.',
      vodTitle: 'Filmes e séries',
      movies: 'Filmes importados',
      series: 'Séries importadas',
      episodes: 'Episódios conhecidos',
      vodShort: (movies: string, series: string) =>
        `${movies} filmes e ${series} séries importados`,
      lastAttempt: 'Última tentativa',
      allChannels: (count: string) => `Todos os ${count} canais`,
      hidden: 'Oculto',
      noGuide: 'Sem guia',
    },
    descriptions: {
      title: 'Descrições dos metadados',
      counts: (described: string, titles: string, notFound: string, noId: string) =>
        `${described} de ${titles} títulos com id do TMDB ou IMDb descritos, ${notFound} não encontrados pelos complementos de metadados, ${noId} sem id`,
      failing: (count: number, figure: string) =>
        count === 1
          ? '1 título falhou: ele será tentado de novo em uma descrição posterior, passada a sua espera.'
          : `${figure} títulos falharam: eles serão tentados de novo em uma descrição posterior, passada a sua espera.`,
      start: 'Descrever os títulos agora',
      stop: 'Parar de descrever',
      started: 'Os títulos estão sendo descritos em segundo plano.',
      ended: 'A descrição dos títulos terminou.',
      memberHelp:
        'Os títulos são descritos pelos complementos de metadados quando são abertos. Só os administradores descrevem títulos em segundo plano.',
      help: 'Descreve em segundo plano, com os complementos de metadados, os títulos cujo id do TMDB ou IMDb a lista do provedor informa e que ainda não foram descritos, como abri-los faria. Um título que os complementos não encontram mantém o nome do provedor.',
      nothingWaiting:
        'Todo título com id do TMDB ou IMDb está descrito, ou aguarda antes de ser tentado de novo.',
      enrichmentOff:
        'Os títulos não são descritos pelos complementos de metadados: ative isso em Opções de importação.',
      confirmTitle: (count: number, figure: string) =>
        count === 1
          ? 'Descrever 1 título com os complementos de metadados?'
          : `Descrever ${figure} títulos com os complementos de metadados?`,
      confirmBody: (pace: string, span: string, named: boolean) =>
        `Um título a cada ${pace} segundos: cerca de ${span} neste ritmo.` +
        (named
          ? ' Os títulos encontrados recebem o nome do complemento em todos os aplicativos.'
          : ''),
      queued: 'Aguardando para descrever os títulos',
      running: (done: string, titles: string) => `Descrevendo títulos: ${done} de ${titles}`,
      progress: 'Progresso das descrições',
      stopped: (done: string, titles: string) => `Parado em ${done} de ${titles}`,
      failed: 'Não foi possível descrever os títulos',
    },
    tuner: {
      title: 'Sintonizador',
      help: 'O sintonizador reproduz tantos canais ao mesmo tempo quanto o número de sintonizadores que possui. Vários espectadores de um mesmo canal compartilham um sintonizador; uma gravação ocupa o sintonizador de um canal que só está sendo assistido.',
      model: 'Modelo',
      device: 'ID do dispositivo',
      tuners: 'Sintonizadores',
      tunersHelp: 'Canais reproduzidos ao mesmo tempo',
      favoritesSaved: (on: boolean): string =>
        on
          ? 'Somente os canais favoritos do sintonizador são mantidos.'
          : 'Todos os canais do sintonizador são mantidos.',
      scan: 'Rastrear canais',
      scanHelp:
        'O sintonizador busca canais novamente em suas frequências, o que leva alguns minutos e mantém seus sintonizadores ocupados; seus canais são lidos novamente quando o rastreamento termina.',
      scanning: 'Rastreando…',
      scanStarted: 'O sintonizador começou a rastrear canais.',
      scanDone: 'O rastreamento terminou e os canais do sintonizador foram lidos novamente.',
      scanProgress: 'Progresso do rastreamento',
      scanFound: (progress: string, found: string) =>
        `${progress}% rastreado, ${found} canais encontrados`,
      unreachable: 'O sintonizador não respondeu quando um canal foi aberto.',
      failed: 'O sintonizador não conseguiu reproduzir um canal.',
    },
    options: {
      title: 'Opções de importação',
      help: 'Salvar reconstrói a lista de canais e as bibliotecas a partir das listas já baixadas; só é baixado um tipo de título que acabou de ser ativado. Nomes, ordem, movimentações, números, canais ativados e mapeamentos do guia são mantidos para todo canal que continuar presente.',
      categoriesMode: 'Categorias',
      categoriesModeHelp: 'Os grupos do provedor, ou uma categoria por país encontrado nos nomes.',
      categoriesOriginal: 'Como o provedor os agrupa',
      categoriesCountry: 'Uma por país',
      channelsMode: 'Canais',
      channelsModeHelp:
        'Mesclar transforma as entradas de mesmo nome em uma categoria (como FHD, HD e SD) em um único canal com várias streams, a melhor primeiro.',
      channelsOriginal: 'Um por entrada',
      channelsMerged: 'Mesclar variantes de qualidade',
      numbering: 'Numeração',
      numberingHelp: 'Um canal com número fixo o mantém.',
      numberingProvider: 'Os números do provedor',
      numberingSequential: 'Na ordem da lista de canais',
      newChannels: 'Ativar novos canais',
      newChannelsHelp:
        'Os canais que aparecem quando a lista é baixada novamente chegam ativados. Se desativado, eles chegam desativados para você revisar.',
      save: 'Salvar e reconstruir',
      saving: 'Reconstruindo…',
      saved: 'Opções salvas. A fonte foi reconstruída.',
    },
    content: {
      title: 'O que importar',
      help: 'Escolha o que esta fonte traz para os aplicativos Jellyfin. Você pode alterar isso depois na página da fonte.',
      liveTv: 'Canais de TV ao Vivo',
      liveTvHelp: 'Os canais ao vivo, com suas categorias, números e guias de programação.',
      movies: 'Filmes',
      moviesHelp: 'Os filmes sob demanda do provedor, em bibliotecas de filmes.',
      series: 'Séries',
      seriesHelp: 'As séries sob demanda do provedor, com suas temporadas e episódios.',
      none: 'Escolha pelo menos um.',
      liveTitle: 'TV ao Vivo',
      vodTitle: 'Filmes e séries',
      liveOffWarning:
        'Desativar a TV ao Vivo remove a biblioteca e os guias dela (será preciso adicionar os guias novamente). As categorias, os canais e suas edições são mantidos para quando você a ativar de novo.',
      liveOff: 'Os canais de TV ao Vivo não são importados desta fonte.',
      liveOffAction: 'Alterar em Opções de importação',
      notImported: 'Não importado',
    },
    vod: {
      libraries: 'Bibliotecas',
      librariesHelp:
        'Uma biblioteca Filmes e uma biblioteca Séries, com a categoria de cada título virando seu gênero; ou uma biblioteca por categoria do provedor. Com muitas categorias, isso gera muitas bibliotecas: você escolhe quais os aplicativos Jellyfin mostram em Bibliotecas.',
      librariesType: 'Uma por tipo: Filmes, Séries',
      librariesCategory: 'Uma por categoria do provedor',
      enrichment: 'Descrever títulos com os complementos de metadados',
      enrichmentHelp:
        'Quando um filme ou série tem um ID do TMDB ou do IMDb, abri-lo solicita ao complemento de metadados do servidor sua descrição, imagens e classificação etária: uma solicitação por título, na primeira vez que é aberto, depois mantida. Se desativado, os títulos mostram apenas o que o provedor fornece, sem classificação etária, então usuários que bloqueiam títulos sem classificação não os veem.',
      metadataNames: 'Nomear títulos pelos complementos de metadados',
      metadataNamesHelp:
        'Depois de aberto, um filme ou série descrito pelo complemento de metadados recebe o nome dele, e os episódios, os títulos dele; a busca o encontra por qualquer um dos nomes. Títulos ainda não abertos mantêm o nome do provedor, então as listas misturam os dois até serem abertos. Um nome definido em Editar metadados continua tendo prioridade. Se desativado, os nomes do provedor voltam, e os nomes aprendidos ficam guardados para quando for reativado. Só funciona enquanto os títulos são descritos com os complementos de metadados.',
      describeAfterDownload: 'Descrever os títulos novos após cada download',
      describeAfterDownloadHelp:
        'Após cada download, os títulos novos, ou cujo id do TMDB ou IMDb mudou, são descritos em segundo plano pelos complementos de metadados, um a cada 2 segundos, e recebem o nome deles enquanto Nomear títulos pelos complementos de metadados estiver ativado. Na primeira vez, são todos os títulos ainda não descritos, o que leva horas para uma lista grande. Os títulos sem id na lista do provedor ficam como estão. Só funciona enquanto os títulos são descritos pelos complementos de metadados.',
      titleVersions: 'Agrupar cópias de um título como versões',
      titleVersionsHelp:
        'Um filme ou série que o provedor lista mais de uma vez com o mesmo ID do TMDB vira um só título, cujas versões são o arquivo de cada cópia, identificadas por qualidade e categoria. Os episódios de uma série são associados pelo número da temporada e do episódio; um episódio que só uma cópia tem é mantido. Abrir um título assim pede ao provedor os detalhes de cada cópia, cerca de uma solicitação por segundo. O que os usuários fizeram com cada cópia (assistido, ponto de retomada, favorito, avaliação) passa para o título. Se desativado, as cópias voltam a ser títulos próprios, cada uma com seus dados, e os do grupo ficam no título da primeira cópia. Uma cópia associada por um ID do TMDB errado pode ser mantida à parte em Conteúdo › Versões.',
    },
    vodExclusions: {
      title: 'Categorias a importar',
      help: 'As categorias desmarcadas não são importadas. Uma categoria que o provedor adicionar depois será importada.',
      by: 'Mostrar',
      byMovie: 'Filmes',
      bySeries: 'Séries',
      search: 'Pesquisar as categorias',
      includeAll: 'Incluir todas',
      excludeAll: 'Excluir todas',
      includeListed: 'Incluir as listadas',
      excludeListed: 'Excluir as listadas',
      keptInView: (kept: string, total: string) =>
        `Nesta visualização, ${kept} de ${total} títulos importados`,
      excludedKeys: (movies: number, series: number) =>
        [
          movies > 0
            ? movies === 1
              ? '1 categoria de filmes'
              : `${movies} categorias de filmes`
            : '',
          series > 0
            ? series === 1
              ? '1 categoria de séries'
              : `${series} categorias de séries`
            : '',
        ]
          .filter(Boolean)
          .join(' e ') + (movies + series === 1 ? ' deixada de fora' : ' deixadas de fora'),
      titleCount: (count: number) => (count === 1 ? '1 título' : `${count} títulos`),
      noCategory: 'Sem categoria',
      noMatch: 'Nenhuma categoria corresponde.',
      tooMany: 'No máximo 5.000 categorias podem ser deixadas de fora.',
    },
    exclusions: {
      title: 'Categorias a importar',
      help: 'As categorias desmarcadas não são importadas. Grupos e países podem ser desmarcados: uma entrada em qualquer um deles é deixada de fora.',
      by: 'Mostrar',
      byGroup: 'Por grupo',
      byCountry: 'Por país',
      search: 'Pesquisar as categorias',
      includeAll: 'Incluir todas',
      excludeAll: 'Excluir todas',
      includeListed: 'Incluir as listadas',
      excludeListed: 'Excluir as listadas',
      keptInView: (kept: string, total: string) =>
        `Nesta visualização, ${kept} de ${total} entradas importadas`,
      excludedKeys: (groups: number, countries: number) =>
        [
          groups > 0 ? (groups === 1 ? '1 grupo' : `${groups} grupos`) : '',
          countries > 0 ? (countries === 1 ? '1 país' : `${countries} países`) : '',
        ]
          .filter(Boolean)
          .join(' e ') + (groups + countries === 1 ? ' deixado de fora' : ' deixados de fora'),
      channelCount: (count: number) => (count === 1 ? '1 canal' : `${count} canais`),
      noGroup: 'Sem grupo',
      otherCountries: 'Outros países',
      noMatch: 'Nenhuma categoria corresponde.',
      tooMany: 'No máximo 5.000 categorias podem ser deixadas de fora.',
    },
    categories: {
      title: 'Categorias',
      help: 'Exibidas nesta ordem nos aplicativos Jellyfin. Arraste uma categoria, ou use as setas dela, para movê-la.',
      reorderOff: 'Limpe a pesquisa para alterar a ordem.',
      search: 'Pesquisar as categorias',
      enableAll: 'Ativar todas',
      disableAll: 'Desativar todas',
      enableListed: 'Ativar as listadas',
      disableListed: 'Desativar as listadas',
      bulkDone: (count: number) =>
        count === 1 ? '1 categoria alterada.' : `${count} categorias alteradas.`,
      empty: 'Nenhuma categoria ainda: a lista não foi baixada.',
      noMatch: 'Nenhuma categoria corresponde.',
      createTitle: 'Nova categoria',
      createHelp: 'Uma categoria sua, para reunir canais de qualquer categoria.',
      createLabel: 'Nome',
      create: 'Criar',
      created: (name: string) => `${name} foi criada, no fim da lista.`,
      enabledLabel: (name: string) => `Mostrar ${name}`,
      custom: 'Sua',
      providerName: (name: string) => `Nome do provedor: ${name}`,
      channelCounts: (enabled: string, total: string) => `${enabled} de ${total} canais ativados`,
      channels: 'Canais',
      channelsLabel: (name: string) => `Canais de ${name}`,
      renameLabel: (name: string) => `Renomear ${name}`,
      delete: 'Excluir',
      deleteLabel: (name: string) => `Excluir ${name}`,
      resetNameLabel: (name: string) => `Usar o nome do provedor para ${name}`,
      deleteConfirm: (name: string) =>
        `Excluir ${name}? Os canais dela voltam para a categoria original do provedor.`,
    },
    channels: {
      title: 'Canais',
      help: 'Escolha uma categoria, sem outros filtros, para alterar a ordem dos canais dela.',
      reorderHelp: 'Arraste um canal, ou use as setas dele, para movê-lo dentro da categoria.',
      search: 'Pesquisar por nome ou ID do guia',
      category: 'Categoria',
      allCategories: 'Todas as categorias',
      enabledFilter: 'Ativado ou desativado',
      shownFilter: 'Nos aplicativos',
      mappedFilter: 'Guia',
      archiveFilter: 'Arquivo',
      any: 'Todos',
      on: 'Ativados',
      off: 'Desativados',
      shown: 'Exibidos',
      hidden: 'Não exibido',
      hiddenHelp:
        'Ativado, mas a categoria está desativada ou nenhuma das streams dele está ativada.',
      needsDrm: 'Precisa de um DRM',
      needsDrmHelp:
        'Cada uma das streams ativadas dele precisa de um DRM que o Polyfin não suporta, como Widevine.',
      mapped: 'Com guia',
      unmapped: 'Sem guia',
      archived: 'Com arquivo',
      notArchived: 'Sem arquivo',
      archiveDays: (days: number) => (days === 1 ? 'Replay, 1 dia' : `Replay, ${days} dias`),
      archiveHelp:
        'O provedor guarda os programas anteriores deste canal por esse tempo: os aplicativos Jellyfin os reproduzem a partir do Replay.',
      manual: 'Guia definido manualmente',
      streamCount: (count: number) => `${count} streams`,
      selectPage: 'Selecionar esta página',
      select: (name: string) => `Selecionar ${name}`,
      selected: (count: number) => (count === 1 ? '1 selecionado' : `${count} selecionados`),
      turnOn: 'Ativar',
      turnOff: 'Desativar',
      clearSelection: 'Limpar a seleção',
      bulkDone: (count: number) =>
        count === 1 ? '1 canal alterado.' : `${count} canais alterados.`,
      noMatch: 'Nenhum canal corresponde a estes filtros.',
      enabledLabel: (name: string) => `Ativar ${name}`,
      edit: 'Editar',
      editLabel: (name: string) => `Editar ${name}`,
    },
    keyword: {
      title: 'Alterar por palavra-chave',
      help: 'Ativa ou desativa todos os canais cujo nome, nome do provedor ou ID do guia contém uma palavra, depois de contá-los.',
      label: 'Palavra-chave',
      hint: 'Pelo menos 2 caracteres, como “4K” ou “Esportes”.',
      inCategory: 'Somente na categoria escolhida acima',
      count: 'Contar',
      counting: 'Contando…',
      matched: (count: string) => `${count} canais correspondem.`,
      turnOn: (count: string) => `Ativar os ${count}`,
      turnOff: (count: string) => `Desativar os ${count}`,
      done: (count: number) => (count === 1 ? '1 canal alterado.' : `${count} canais alterados.`),
    },
    editor: {
      title: (name: string) => `Editar ${name}`,
      shownInApps: 'Exibido nos aplicativos Jellyfin',
      notShownInApps: 'Não exibido nos aplicativos Jellyfin',
      needsDrm: 'As streams ativadas dele precisam de um DRM que o Polyfin não suporta.',
      numberNow: (number: string) => `número ${number}`,
      name: 'Nome',
      providerValue: (value: string) => `Do provedor: ${value}`,
      resetName: 'Usar o nome do provedor',
      logo: 'Endereço do logotipo',
      logoHint: 'Um endereço de imagem https://.',
      resetLogo: 'Usar o logotipo do provedor',
      description: 'Descrição',
      category: 'Categoria',
      providerCategory: '(do provedor)',
      movedHint: 'Movido da categoria do provedor.',
      number: 'Número fixo',
      numberHint: 'De 1 a 99.999. Vazio: vale a numeração da lista de canais.',
      numberInvalid: 'Digite um número inteiro de 1 a 99.999 ou deixe em branco.',
      saved: 'Canal salvo.',
      guideTitle: 'Guia de programação',
      providerGuideId: 'ID do guia do provedor',
      mappedTo: 'Usa o guia de',
    },
    streams: {
      title: 'Streams',
      help: 'Os aplicativos reproduzem a primeira stream ativada; as seguintes são tentadas quando ela falha.',
      provider: 'Do provedor',
      custom: 'Suas',
      unnamed: 'Stream',
      save: 'Salvar as streams',
      saveFirst: 'Salve a ordem primeiro.',
      removeLabel: (label: string) => `Remover a stream ${label}`,
      addTitle: 'Adicionar uma stream',
      url: 'Endereço da stream',
      urlHint: 'Um endereço http(s). Ele pode conter um login: nunca é exibido por completo.',
      label: 'Rótulo',
      labelHint: 'Até 32 caracteres.',
      defaultLabel: 'Personalizada',
      add: 'Adicionar a stream',
      adding: 'Adicionando…',
      drm: (name: string) => `Precisa de ${name}, que o Polyfin não suporta`,
      failures: {
        dead: 'Nenhuma stream ao vivo',
        refused: 'Recusada pelo provedor',
        timeout: 'Nada chegou',
        drm: 'Precisa de um DRM que o Polyfin não suporta',
        keys: 'As chaves da lista não a descriptografam',
      },
      leftOutUntil: 'deixada de fora até',
      retry: 'Tentar todas as streams novamente',
      retried: 'Todas as streams serão tentadas na próxima inicialização.',
    },
    guides: {
      title: 'Guias',
      help: 'Guias XMLTV, em ordem: um canal obtém sua programação do primeiro guia que o contém. Os endereços podem conter um login: nunca são exibidos por completo.',
      channels: 'Canais',
      mapped: 'Com guia',
      unmapped: 'Sem guia',
      manual: 'Definidos manualmente',
      none: 'Nenhum guia ainda.',
      address: 'Endereço do guia',
      addressHint: 'Arquivo XMLTV simples ou compactado (.gz). No máximo 10 guias.',
      addressOrFile: 'Endereço ou arquivo do guia',
      addressOrFileHint:
        'Arquivo XMLTV simples ou compactado (.gz), pelo endereço ou pelo caminho no servidor. No máximo 10 guias.',
      keptHint:
        'Um guia salvo mantém seu endereço: para alterá-lo, adicione o novo endereço e depois remova o guia antigo. Os canais mapeados manualmente para o guia antigo voltam ao mapeamento automático.',
      tooMany: 'Este catálogo tem 10 guias: remova um para adicionar outro.',
      add: 'Adicionar',
      remove: 'Remover',
      removeLabel: (url: string) => `Remover o guia ${url}`,
      notSaved: 'Baixado após salvar.',
      save: 'Salvar e baixar',
      saving: 'Baixando…',
      saved: 'Guias salvos e baixados.',
      saveFirst: 'Salve a lista primeiro.',
      refresh: 'Baixar os guias',
      refreshing: 'Baixando os guias…',
      refreshed: 'Guias baixados novamente e canais mapeados.',
      ok: 'Baixado',
      failing: 'Com falha',
      notYet: 'Ainda não baixado',
      fetched: 'Último download',
      contents: (channels: string, programmes: string) =>
        `${channels} canais, ${programmes} programas`,
      next: 'Próximo download',
    },
    automap: {
      title: 'Mapeamento automático',
      help: 'Associa os canais aos canais dos guias pelo ID do guia e depois pelo nome, percorrendo os guias em ordem. Os mapeamentos definidos manualmente são mantidos, a menos que você remapeie todos os canais.',
      unmapped: 'Mapear canais sem guia',
      remap: 'Remapear todos os canais',
      remapConfirm:
        'Remapear todos os canais? Os mapeamentos definidos manualmente, incluindo “sem guia”, serão descartados.',
      running: 'Mapeando…',
      done: (changed: string, mapped: string, channels: string) =>
        `${changed} alterados. ${mapped} de ${channels} canais têm guia.`,
    },
    mapping: {
      title: 'Mapeamento do guia',
      help: 'O canal do guia de onde cada canal obtém sua programação. Defina um manualmente quando a correspondência automática estiver errada ou ausente.',
      show: 'Mostrar',
      states: {
        all: 'Todos',
        mapped: 'Com guia',
        unmapped: 'Sem guia',
        manual: 'Definidos manualmente',
      },
      search: 'Pesquisar canais',
      empty: 'Nenhum canal corresponde.',
      emptyHow:
        'Os canais aparecerão aqui quando forem listados, cada um com o canal do guia que usa.',
      none: 'Sem guia',
      manualNone: 'Definido manualmente',
      manual: 'Definido manualmente',
      automatic: 'Automático',
      change: 'Alterar',
      changeLabel: (name: string) => `Alterar o canal do guia de ${name}`,
      noGuide: 'Sem guia',
      noGuideLabel: (name: string) => `Sem guia para ${name}`,
      backToAutomatic: 'Voltar ao automático',
      automaticLabel: (name: string) => `Mapear ${name} automaticamente de novo`,
      changed: (name: string, guide: string) => `${name}: ${guide}.`,
    },
    picker: {
      title: (name: string) => `Canal do guia para ${name}`,
      search: 'Pesquisar guias por nome ou ID',
      guide: 'Guia',
      allGuides: 'Todos os guias',
      guideN: (position: number) => `Guia ${position}`,
      alsoNamed: (names: string) => `Também: ${names}`,
      now: (title: string, start: string, end: string) => `Agora: ${title} (${start}–${end})`,
      nothingNow: 'Nada passando agora',
      choose: 'Escolher',
      chooseLabel: (name: string) => `Escolher ${name}`,
      empty: 'Nenhum canal do guia corresponde.',
      noGuides: 'Este catálogo ainda não tem guia: adicione um em Guias.',
    },
    catalog: {
      titleLoading: 'Guias',
    },
    library: {
      guides: (count: number) => (count === 1 ? '1 guia' : `${count} guias`),
      mapped: (mapped: string, channels: string) => `${mapped} de ${channels} canais com guia`,
    },
  },
}

export default iptv
