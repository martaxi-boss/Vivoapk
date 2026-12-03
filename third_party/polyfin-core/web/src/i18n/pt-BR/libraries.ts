import type en from '../en/libraries'

const libraries: typeof en = {
  libraries: {
    title: 'Bibliotecas',
    description:
      'Escolha quais catálogos dos complementos do servidor aparecem como bibliotecas nos aplicativos Jellyfin, para todos os usuários.',
    shownTitle: 'Exibidas nos aplicativos Jellyfin',
    shownHelp:
      'As bibliotecas aparecem nesta ordem. Deixe um nome vazio para usar o nome do catálogo. Bibliotecas com o mesmo nome recebem o tipo nos aplicativos, por exemplo “Populares (Filmes)”.',
    shownHelpMine:
      'As bibliotecas aparecem nesta ordem, depois das bibliotecas do servidor, se você as usar. Deixe um nome vazio para usar o nome do catálogo. Bibliotecas com o mesmo nome recebem o tipo nos aplicativos, por exemplo “Populares (Filmes)”.',
    defaultHelp:
      'Quando um complemento é instalado, seus catálogos de coleções se tornam bibliotecas: cada uma exibe suas coleções (por exemplo, gêneros ou décadas), que abrem seus filmes e séries. Um complemento sem coleções tem seus catálogos de filmes, séries e TV transformados em bibliotecas. O Polyfin faz isso só até o servidor ter 20 bibliotecas no total, contando as de todos os complementos, exceto os catálogos de TV, que sempre se tornam bibliotecas. Um catálogo que um complemento adiciona depois nunca vira uma biblioteca sozinho: um novo catálogo de TV fica marcado como novo em Catálogos disponíveis. Isso é apenas um ponto de partida: ative quantos catálogos quiser. Cada biblioteca adiciona uma linha à tela inicial dos aplicativos Jellyfin, exceto os catálogos de TV, cujos canais aparecem na TV ao Vivo.',
    manyWarning:
      'Mais de 20 bibliotecas podem deixar a tela inicial dos aplicativos Jellyfin pesada.',
    noAddons: 'Adicione uma fonte primeiro: os catálogos dela serão listados aqui.',
    noCatalogsYet:
      'Nenhuma fonte tem catálogo ainda: os catálogos serão listados aqui quando as fontes os trouxerem.',
    shownEmpty: 'Nenhuma biblioteca: os aplicativos Jellyfin não exibem nada desses complementos.',
    name: 'Nome nos aplicativos',
    nameHelp: 'Deixe vazio para usar o nome do catálogo.',
    options: 'Opções',
    optionsLabel: (name: string) => `Opções de ${name}`,
    appName: (name: string) => `Exibida nos aplicativos como “${name}”.`,
    liveTv: 'Os canais aparecem na TV ao Vivo dos aplicativos Jellyfin.',
    iptvVod: 'De uma fonte IPTV.',
    iptvVodLink: 'Opções de importação',
    addonOff: 'Complemento desativado',
    missing: 'Não está mais disponível',
    hideInMenus: 'Ocultar da barra superior do player web',
    hideInMenusHelp:
      'Ela mantém sua linha na tela inicial. O menu lateral do player web também a omite; outros aplicativos Jellyfin continuam a listá-la. Aplica-se na próxima vez que o player web for carregado.',
    hiddenInMenus: 'Oculta da barra superior',
    skipLocal: 'Omitir os títulos que as pastas locais têm',
    skipLocalHelp:
      'Um filme ou série que a biblioteca de uma pasta local lista, vinculado ao mesmo identificador, aparece só lá. Suas versões e o estado de assistido continuam os mesmos, e a busca o encontra uma vez. Um usuário que não vê a biblioteca da pasta continua a encontrá-lo aqui.',
    skippedLocal: 'Sem os títulos das pastas locais',
    showAs: {
      label: 'Mostrar como',
      choices: {
        home_videos: 'Vídeos caseiros',
        listed: 'Como o catálogo',
        movies_and_shows: 'Filmes e séries',
        shows: 'Séries',
        movies: 'Filmes',
      },
      pill: {
        home_videos: 'Mostrada como vídeos caseiros',
        listed: 'Mostrada como o catálogo',
        movies_and_shows: 'Mostrada como filmes e séries',
        shows: 'Mostrada como séries',
        movies: 'Mostrada como filmes',
      },
      help: {
        home_videos:
          'Cada título é uma pasta dos seus vídeos, ou um só vídeo, como numa biblioteca de vídeos caseiros. Os aplicativos que listam só filmes e séries deixam a biblioteca de fora.',
        listed:
          'Uma biblioteca de filmes ou de séries, conforme o tipo do catálogo: um título do outro tipo conta no total, mas nenhuma das suas abas o mostra.',
        titles:
          'Para os aplicativos Jellyfin que listam só filmes e séries: um título com vários vídeos, ou com um numerado como episódio, vira uma série, seus vídeos seus episódios; um título sem vídeos, ou com um só arquivo, um filme. Os títulos que o catálogo marca como filmes ou séries ficam como estão. As marcações de assistido, os pontos de retomada e os favoritos os acompanham ao salvar.',
        shows:
          'Uma biblioteca de séries: os apps preenchem suas abas só com séries, então os filmes do catálogo contam no total mas nenhuma aba os mostra, e os apps que copiam as bibliotecas para a sua não levam nenhum. A busca ainda os encontra.',
        movies:
          'Uma biblioteca de filmes: os apps preenchem suas abas só com filmes, então as séries do catálogo contam no total mas nenhuma aba as mostra, e os apps que copiam as bibliotecas para a sua não levam nenhuma. A busca ainda as encontra.',
        titlesMovies:
          'Uma biblioteca de filmes com os títulos, para que a maioria dos apps os mostre como pôsteres: um título sem vídeos, ou com um só arquivo, vira um filme; um título com vários vídeos, ou com um numerado como episódio, uma série, que conta no total mas que nenhuma aba mostra. A busca ainda a encontra. Indicada para um catálogo de filmes: a maioria dos apps mostra então cartões verticais, que cortam imagens quadradas ou largas; a grade da biblioteca do player web mantém o formato dos pôsteres. As marcações de assistido, os pontos de retomada e os favoritos acompanham os títulos ao salvar.',
        anime:
          'Uma biblioteca sem tipo: cada app lista cada título como o filme ou a série que é, com totais exatos.',
        mixed:
          'Uma biblioteca sem tipo, como as bibliotecas mistas de filmes e séries do Jellyfin: cada título aparece como o filme ou a série que é, então as suas abas mostram também uma série que um catálogo de filmes lista, com totais exatos. As marcações de assistido e os favoritos ficam.',
      },
      undecided:
        'O Polyfin a mostra como filmes e séries assim que lê a primeira página do catálogo, se cada título ali for um filme ou uma série.',
    },
    removeLabel: (name: string) => `Remover ${name}`,
    moreActions: (name: string) => `Mais ações para ${name}`,
    userOrders: {
      help: 'Um usuário que ordenou as bibliotecas em Configurações › Início do player web mantém essa ordem, até “Aplicar esta ordem a todos os usuários” ou o seu próprio “Redefinir minhas preferências”.',
      apply: 'Aplicar esta ordem a todos os usuários',
      saveFirst: 'Salve a lista primeiro: a ordem aplicada é a salva.',
      title: 'Aplicar esta ordem a todos os usuários?',
      counting: 'Contando os usuários com uma ordem própria…',
      none: 'Todos os usuários já seguem esta ordem: nenhum ordenou as bibliotecas em Configurações › Início do player web.',
      some: (count: number) =>
        `${count === 1 ? '1 usuário ordenou' : `${count} usuários ordenaram`} as bibliotecas em Configurações › Início do player web. A ordem deles é esquecida, e os aplicativos deles listam as bibliotecas nesta ordem, a salva; o player web, em até um minuto. As outras configurações deles continuam.`,
      applied: (count: number) =>
        count === 0
          ? 'Todos os usuários seguem esta ordem.'
          : count === 1
            ? 'Esta ordem agora vale para todos: a ordem própria de 1 usuário foi esquecida.'
            : `Esta ordem agora vale para todos: a ordem própria de ${count} usuários foi esquecida.`,
    },
    refresh: {
      start: 'Atualizar as descrições',
      stop: 'Parar a atualização',
      queued: 'Aguardando para atualizar as descrições',
      running: (done: string, titles: string) => `Atualizando as descrições: ${done} de ${titles}`,
      done: (done: string, failed: number, figure: string) =>
        failed === 0
          ? `Descrições atualizadas: ${done}`
          : `Descrições atualizadas: ${done}, ${figure} sem descrição`,
      stopped: (done: string, titles: string) => `Atualização parada em ${done} de ${titles}`,
      failed: 'Não foi possível atualizar as descrições',
      started: (name: string) => `${name}: as descrições são lidas de novo, 30 por minuto.`,
      progress: (name: string) => `Atualização de ${name}`,
    },
    removedLive: (name: string) => `${name} removido das bibliotecas.`,
    dragHandle: (name: string) => `Arrastar ${name}`,
    availableTitle: 'Catálogos disponíveis',
    availableHelp: 'Adicionar um catálogo o exibe como biblioteca, no final da lista acima.',
    filter: 'Filtrar',
    filterPlaceholder: 'Nome do catálogo ou do complemento',
    type: 'Tipo',
    allTypes: 'Todos os tipos',
    add: 'Adicionar',
    newBadge: 'Novo',
    newCatalogs: (count: number, names: string) =>
      count === 1
        ? `Novo catálogo de TV: ${names}. O complemento dele o adicionou depois de instalado, e o Polyfin não o adiciona sozinho: adicione-o para exibir os canais dele na TV ao Vivo. Ele fica marcado como novo até as bibliotecas serem salvas.`
        : `Novos catálogos de TV: ${names}. Os complementos deles os adicionaram depois de instalados, e o Polyfin não os adiciona sozinho: adicione-os para exibir os canais deles na TV ao Vivo. Eles ficam marcados como novos até as bibliotecas serem salvas.`,
    newCatalogsAdd: (count: number) => (count === 1 ? 'Adicionar' : 'Adicionar todos'),
    newAddedLive: (count: number) => `${count} novos catálogos de TV adicionados às bibliotecas.`,
    addLabel: (name: string) => `Adicionar ${name}`,
    addedLive: (name: string, position: number) =>
      `${name} adicionado como biblioteca ${position}.`,
    notBrowsable: 'Indisponível',
    notBrowsableHelp: 'Requer uma pesquisa ou outro valor, por isso não pode ser uma biblioteca.',
    availableEmpty: 'Todos os catálogos já estão exibidos.',
    noMatch: 'Nenhum catálogo corresponde a este filtro.',
    saved: 'Bibliotecas salvas.',
    guideAfterSave: 'Salve as bibliotecas para adicionar um guia de programação a este catálogo.',
    guideFetched: 'Última obtenção',
    guideNever: 'Ainda não obtido.',
    loading: 'Carregando bibliotecas…',
    listLabel: 'Bibliotecas, na ordem em que os aplicativos as exibem',
    shownEmptyTitle: 'Nenhuma biblioteca ainda',
    shownEmptyHow: 'Adicione catálogos da lista abaixo: cada um se torna uma biblioteca.',
    noAddonsTitle: 'Nenhum catálogo ainda',
    addSource: 'Adicionar uma fonte',
    defaultTitle: 'Como as primeiras bibliotecas são escolhidas',
    availableLabel: (addon: string) => `Catálogos de ${addon}`,
    music: {
      library: {
        music: 'Biblioteca de músicas',
        audiobook: 'Biblioteca de livros',
        podcast: 'Biblioteca de músicas',
      } as Record<string, string>,
      help: {
        music: 'Os itens aparecem na seção de músicas dos aplicativos Jellyfin.',
        audiobook: 'Os audiolivros aparecem em uma biblioteca de livros dos aplicativos Jellyfin.',
        podcast: 'Os episódios aparecem na seção de músicas dos aplicativos Jellyfin.',
      } as Record<string, string>,
    },
    image: {
      label: 'Imagem nos aplicativos',
      edit: (name: string, state: string) => `Imagem de ${name}: ${state}`,
      choices: {
        none: 'Nenhuma',
        automatic: 'Automática',
        generated: 'Gerada',
        custom: 'Personalizada',
      },
      help: {
        none: 'Os aplicativos exibem esta biblioteca sem imagem, como antes.',
        automatic:
          'O Polyfin a obtém do catálogo: a imagem de fundo de um dos primeiros títulos, ou então um pôster.',
        generated:
          'O Polyfin a cria com os pôsteres dos primeiros títulos do catálogo, ou das primeiras coleções de uma biblioteca de coleções, junto com o nome da biblioteca, depois de lê-los.',
        custom:
          'Uma imagem que você envia, ou que o Polyfin baixa uma vez de um endereço. Imagens largas em 16:9 se encaixam melhor nos blocos das bibliotecas. JPEG, PNG ou WebP, no máximo 10 MB.',
      },
      parental: 'Usuários sob controle parental ou que bloqueiam gêneros não a veem.',
      notFound: {
        automatic:
          'Nada encontrado neste catálogo por enquanto, então os aplicativos não exibem imagem.',
        generated:
          'Nenhum pôster lido deste catálogo ainda, então os aplicativos não exibem imagem. O Polyfin a cria quando a biblioteca for aberta em um aplicativo.',
      },
      noImage: 'Sem imagem',
      upload: 'Enviar uma imagem',
      uploadAnother: 'Enviar outra imagem',
      address: 'Ou um endereço de imagem',
      addressHelp: 'O Polyfin a baixa uma vez e guarda uma cópia.',
      useAddress: 'Usar este endereço',
      remove: 'Remover a imagem',
      removeTitle: (name: string) => `Remover a imagem de ${name}?`,
      removeToNone:
        'A imagem enviada será excluída. Os aplicativos exibirão esta biblioteca sem imagem.',
      removeToAutomatic:
        'A imagem enviada será excluída. Os aplicativos exibirão a imagem encontrada no catálogo.',
      removeToGenerated:
        'A imagem enviada será excluída. Os aplicativos exibirão a imagem criada pelo Polyfin.',
      removeConfirm: 'Remover',
      saved: 'Imagem salva.',
      removed: 'Imagem removida.',
      atOnce: 'As alterações de imagem são salvas imediatamente.',
      afterSave: 'Salve as bibliotecas primeiro e depois escolha a imagem desta biblioteca.',
      close: (name: string) => `Fechar a imagem de ${name}`,
    },
    narrow: {
      genre: 'Gênero',
      allGenres: 'Todos os gêneros',
      genreHelp: 'Exibe apenas os títulos deste gênero.',
      maxItems: 'Máximo de títulos',
      maxHelp: (max: string, where: string) =>
        `Exibe no máximo esta quantidade de títulos na biblioteca, e a mesma quantidade em cada uma de suas coleções, no lugar do limite do catálogo em ${where}. De 1 a ${max}. Vazio: esse limite se aplica.`,
      maxHelpMine: (max: string) =>
        `Exibe no máximo esta quantidade de títulos na biblioteca, e a mesma quantidade em cada uma de suas coleções, no lugar do limite do servidor. De 1 a ${max}. Vazio: o limite do servidor se aplica.`,
      maxRange: (max: string) => `Digite um número inteiro de 1 a ${max}, ou deixe vazio.`,
      maxBadge: (count: string) => `máx. ${count}`,
    },
  },
  smartLists: {
    title: 'Listas inteligentes',
    help: 'Listas criadas a partir de regras sobre os títulos dos catálogos do servidor, como “Filmes franceses dos anos 1990 ainda não assistidos”. Todos os usuários as veem, dentro das bibliotecas que podem ver.',
    helpMine:
      'Listas criadas a partir de regras sobre os títulos dos seus catálogos, e dos do servidor enquanto você os usa. Só você as vê.',
    helpKept:
      'Mantidas, mas não usadas: seus aplicativos Jellyfin não as mostram, e elas não podem ser alteradas até que suas próprias fontes voltem a ser usadas. Você pode excluí-las.',
    add: 'Adicionar uma lista inteligente',
    emptyTitle: 'Nenhuma lista inteligente ainda',
    emptyHow:
      'Uma lista inteligente mantém os títulos dos catálogos escolhidos que atendem às suas regras e acompanha esses catálogos conforme eles mudam.',
    loading: 'Carregando listas inteligentes…',
    shownAsLibrary: 'Biblioteca',
    shownAsCollection: 'Coleção',
    catalogCount: (count: number) => (count === 1 ? '1 catálogo' : `${count} catálogos`),
    ruleCount: (count: number) => (count === 1 ? '1 regra' : `${count} regras`),
    maxBadge: (count: string) => `${count} no máx.`,
    newTitle: 'Nova lista inteligente',
    back: 'Bibliotecas',
    backMine: 'Minhas fontes',
    lede: 'Escolha os catálogos de onde ela tira os títulos e as regras que eles devem atender. A prévia mostra os títulos como estão agora, antes de salvar.',
    notFound: 'Esta lista inteligente não existe.',
    name: 'Nome',
    nameHelp: 'O nome exibido pelos aplicativos Jellyfin.',
    shownAs: 'Exibida como',
    shownAsChoices: { library: 'Uma biblioteca', collection: 'Uma coleção' },
    shownAsHelp: {
      library:
        'Uma biblioteca própria nos aplicativos Jellyfin, com sua fileira na tela inicial: uma biblioteca de filmes ou de séries quando todos os seus catálogos são de um mesmo tipo.',
      collection:
        'Uma coleção na visualização Coleções, ao lado das criadas pelos usuários. Os aplicativos não podem adicionar nem remover títulos dela.',
    },
    catalogs: 'Catálogos',
    catalogsHelp:
      'Os títulos vêm dos catálogos de addons, de pastas locais e compartilhamentos de rede, e dos filmes e séries das fontes IPTV. O catálogo de um addon é lido até o seu máximo: o da própria biblioteca quando o catálogo é uma das suas bibliotecas, senão Títulos lidos por catálogo de filmes e séries. Os títulos de uma pasta ou de uma fonte IPTV são lidos inteiros. A música não é oferecida.',
    sourceKinds: {
      addon: 'Addons',
      folder: 'Pastas locais e compartilhamentos de rede',
      iptv: 'Fontes IPTV',
    } as Record<string, string>,
    catalogFilter: 'Filtrar catálogos',
    catalogFilterPlaceholder: 'Nome do catálogo ou do complemento',
    serverBadge: 'Servidor',
    noCatalogs: 'Nenhum catálogo disponível ainda: adicione uma fonte primeiro.',
    noCatalogMatch: 'Nenhum catálogo corresponde a este filtro.',
    catalogsGone:
      'Os catálogos de onde esta lista tirava os títulos não existem mais: foram removidos com os complementos deles ou retirados por eles. Escolha outros; até lá, ela não lista nada.',
    rules: 'Regras',
    rulesHelp: 'Sem regras, a lista mantém todos os títulos dos seus catálogos.',
    exclude: 'Exclusões',
    excludeHelp:
      'Os títulos que atendem a estas regras ficam de fora, seja o que for que as regras acima digam. Sem exclusões, nenhum fica.',
    excludeMatch: 'Deixar de fora os títulos que atendem a',
    match: 'Os títulos atendem a',
    matchChoices: { all: 'Todas as regras', any: 'Qualquer uma das regras' },
    groupMatch: 'Este grupo atende a',
    addRule: 'Adicionar regra',
    addGroup: 'Adicionar grupo',
    removeRule: 'Remover esta regra',
    removeGroup: 'Remover este grupo',
    field: 'Analisa',
    fields: {
      genre: 'Gênero',
      year: 'Ano',
      rating: 'Avaliação IMDb',
      language: 'Idioma',
      type: 'Filme ou série',
      rank: 'Posição no catálogo',
      state: 'Estado de reprodução',
      released: 'Data de lançamento',
      homeRelease: 'Lançamento em casa',
      votes: 'Votos no IMDb',
      runtime: 'Duração',
      contentRating: 'Classificação indicativa',
      person: 'Ator ou diretor',
      studio: 'Estúdio ou emissora',
      service: 'Serviço de streaming',
      tag: 'Etiqueta',
      country: 'País',
      critics: 'Nota da crítica (Rotten Tomatoes)',
      metacritic: 'Nota do Metacritic',
      localFile: 'Tem um arquivo local',
    } as Record<string, string>,
    negation: 'Corresponde ou não',
    is: 'é',
    isNot: 'não é',
    genre: 'Gênero',
    from: 'De',
    to: 'Até',
    language: 'Idioma',
    rankMax: 'Entre os primeiros',
    minutes: 'minutos',
    outOf100: 'de 100',
    atMost: 'No máximo',
    releasedWhen: 'Quando',
    releasedWithin: { last: 'Nos últimos', next: 'Nos próximos' } as Record<string, string>,
    homeReleaseWithin: {
      released: 'Lançado nos últimos',
      upcoming: 'Lança nos próximos',
      both: 'Em até',
    } as Record<string, string>,
    days: 'dias',
    namePlaceholder: {
      person: 'O nome',
      studio: 'O nome',
      service: 'O nome',
      tag: 'A etiqueta',
    } as Record<string, string>,
    types: { movie: 'Um filme', series: 'Uma série' } as Record<string, string>,
    states: {
      played: 'Reproduzido',
      unplayed: 'Não reproduzido',
      started: 'Iniciado, não concluído',
      favorite: 'Favorito',
      watchlist: 'Em Para assistir',
    } as Record<string, string>,
    stateHelp:
      'As regras de reproduzido, iniciado, favorito e Para assistir seguem o que cada usuário fez: cada um vê a sua própria lista. Uma série está em Para assistir enquanto um dos seus episódios estiver.',
    describedHelp:
      'O idioma e os países de um título, e sua duração, classificação indicativa, pessoas e data de lançamento quando o catálogo não os informa, vêm com a sua descrição, que o Polyfin lê em segundo plano: um título ainda não descrito fica de fora até que seja. Um título de uma pasta local ou de uma fonte IPTV é descrito pelos addons que o descrevem; um título IPTV sem identificador do IMDb tem apenas a sua entrada de lista. Um título a que falta o que uma regra olha não atende nem à regra nem ao seu contrário.',
    votesHelp:
      'Os votos no IMDb vêm do MDBList, com a chave da API do MDBList para avaliações em Configurações › Conteúdo, consultados em segundo plano. Sem essa chave, nenhum título tem votos.',
    criticsHelp:
      'As notas da crítica (Rotten Tomatoes) e do Metacritic, de 0 a 100, vêm do MDBList, com a chave da API do MDBList para avaliações em Configurações › Conteúdo, consultadas em segundo plano. Sem essa chave, nenhum título as tem.',
    studioHelp:
      'Os estúdios e as emissoras vêm do TMDB, com a chave da API do TMDB em Configurações › Conteúdo, consultados em segundo plano e guardados: a lista cresce à medida que chegam. Sem essa chave, contam apenas os estúdios que um administrador definiu nos metadados de um título.',
    serviceHelp:
      'Os serviços de streaming vêm do TMDB, com a chave da API do TMDB em Configurações › Conteúdo, para o país das classificações de Configurações › Geral, apenas assinaturas e ofertas gratuitas, consultados em segundo plano e guardados: a lista cresce à medida que chegam. Sem essa chave, nenhum título tem um.',
    tagHelp: 'As etiquetas são as que um administrador definiu nos metadados de um título.',
    localFileHelp:
      'Um título tem um arquivo local quando uma pasta local ou um compartilhamento de rede contém um, seja qual for o catálogo que o lista.',
    homeReleaseHelp:
      'O lançamento em casa de um filme é seu primeiro lançamento digital ou físico, ou então 90 dias após a estreia nos cinemas, segundo o TMDB, com a chave da API do TMDB em Configurações › Conteúdo, consultado em segundo plano e guardado: a lista cresce à medida que chegam. O de uma série é sua data de estreia. Com Aguardar o lançamento digital ativado, um filme ainda não lançado só aparece nas listas com uma regra de títulos futuros.',
    sort: 'Ordenação',
    sorts: {
      catalog: 'Como os catálogos os listam, um de cada por vez',
      premiere: 'Data de estreia, mais recentes primeiro',
      latestEpisode: 'Último episódio exibido, mais recentes primeiro',
      seasonPremiere: 'Última estreia de temporada, mais recentes primeiro',
      rating: 'Avaliação IMDb, maiores primeiro',
      name: 'Nome',
      random: 'Aleatória, sorteada novamente a cada dia',
      datePlayed: 'Data de reprodução, a mais recente primeiro',
    } as Record<string, string>,
    episodeSortHelp:
      'As séries vêm pelo último episódio regular exibido, ou pela estreia da última temporada, como diz a descrição, sem especiais nem episódios por vir; os filmes pela data de lançamento. Uma série cuja descrição ainda não foi lida vem por último até que seja.',
    datePlayedHelp:
      'Cada usuário vê primeiro os títulos que reproduziu mais recentemente, uma série pelo último episódio assistido inteiro, depois os outros como os catálogos os listam. Com uma regra Reproduzido, é o seu histórico.',
    maxItems: 'Máximo de títulos',
    maxHelp: (max: string) => `De 1 a ${max}. Vazio: sem máximo.`,
    create: 'Criar lista',
    notCreated: 'Ainda não criada.',
    created: 'Lista inteligente criada.',
    saved: 'Lista inteligente salva.',
    delete: 'Excluir',
    deleteTitle: (name: string) => `Excluir ${name}?`,
    deleteBody:
      'Os aplicativos Jellyfin deixam de exibi-la. Os títulos dela continuam nos catálogos.',
    deleteLabel: (name: string) => `Excluir ${name}`,
    deleteKeptBody:
      'Ela não volta com suas próprias fontes. Os títulos dela continuam nos catálogos.',
    deleted: 'Lista inteligente excluída.',
    preview: 'Pré-visualização',
    previewHelp:
      'Os títulos que a lista mostra para você agora. Cada usuário a vê com os próprios títulos reproduzidos.',
    refresh: 'Atualizar',
    listed: (count: string) => (count === '1' ? '1 título' : `${count} títulos`),
    firstOf: (shown: string, listed: string) => `Os primeiros ${shown} de ${listed}.`,
    unknown: (count: string) =>
      count === '1'
        ? '1 título ainda espera o que as suas regras olham: a descrição, as notas, os estúdios ou os serviços de streaming. A lista cresce à medida que chegam.'
        : `${count} títulos ainda esperam o que as suas regras olham: a descrição, as notas, os estúdios ou os serviços de streaming. A lista cresce à medida que chegam.`,
    incomplete:
      'Alguns catálogos não responderam a tempo: a lista mostra o que foi lido até agora e lê o restante.',
    previewEmpty: 'Nenhum título corresponde a estas regras por enquanto.',
    previewNeedsCatalog: 'Escolha pelo menos um catálogo para ver a lista.',
    previewLabel: 'Títulos da lista',
    columns: {
      title: 'Título',
      type: 'Tipo',
      year: 'Ano',
      rating: 'IMDb',
      genres: 'Gêneros',
      languages: 'Idioma',
    },
  },
  /** Episode orders: the order a series shows its seasons and episodes in, for every user. */
  episodeOrders: {
    title: 'Ordens de episódios',
    help: 'Uma série mostra suas temporadas e episódios como o complemento os numera, na ordem de exibição. Mostre uma em outra ordem do TMDB, como DVD, absoluta ou arco narrativo, para todos os usuários, como faz a ordem de exibição do editor de metadados do jellyfin-web. Seus episódios mantêm a própria temporada e número para reprodução, histórico e acompanhamento.',
    loading: 'Carregando as ordens de episódios…',
    emptyTitle: 'Todas as séries aparecem na ordem de exibição',
    emptyHow: 'Encontre uma série abaixo para mostrá-la em outra ordem.',
    search: 'Encontrar uma série',
    searchPlaceholder: 'Nome da série',
    searchButton: 'Buscar',
    searching: 'Buscando…',
    results: 'Séries encontradas',
    noSeries: 'Nenhuma série tem esse nome.',
    editTitle: (name: string) => `Ordem dos episódios de ${name}`,
    order: 'Ordem',
    orderHelp:
      'Os grupos de episódios que o TMDB dá para esta série. As partes de um grupo viram as temporadas dele.',
    aired: 'Ordem de exibição',
    types: {
      originalAirDate: 'Data de exibição original',
      absolute: 'Absoluta',
      dvd: 'DVD',
      digital: 'Digital',
      storyArc: 'Arco narrativo',
      production: 'Produção',
      tv: 'TV',
    },
    counts: (seasons: number, episodes: number) =>
      `${seasons === 1 ? '1 temporada' : `${seasons} temporadas`}, ${episodes === 1 ? '1 episódio' : `${episodes} episódios`}`,
    lookup: {
      no_key:
        'Adicione uma chave do TMDB em Configurações › Conteúdo para listar as ordens desta série.',
      unknown: 'O TMDB não conhece esta série: ela aparece na ordem de exibição.',
      failed:
        'Não foi possível acessar o TMDB para listar as ordens desta série. Tente de novo em instantes.',
    },
    specials: 'Especiais',
    specialsHelp:
      'Onde a temporada 0 aparece entre as temporadas. Especiais ocultos continuam tocando a partir de Continuar assistindo ou de um link.',
    specialsFirst: 'Primeiro',
    specialsLast: 'Por último',
    specialsHidden: 'Ocultos',
    specialsSummary: { last: 'Especiais por último', hidden: 'Especiais ocultos' },
    saved: (name: string) => `${name}: ordem dos episódios salva.`,
  },
  collections: {
    title: 'Coleções',
    help: 'As coleções do servidor, que todos os usuários veem. Usuários que podem gerenciar coleções também as criam e alteram nos seus apps Jellyfin. Uma coleção pode conter títulos e outras coleções.',
    loading: 'Carregando coleções…',
    emptyTitle: 'Nenhuma coleção',
    emptyHow: 'Uma coleção reúne filmes, séries e outras coleções sob um mesmo nome.',
    add: 'Adicionar uma coleção',
    newTitle: 'Nova coleção',
    name: 'Nome',
    nameHelp: 'O nome exibido pelos aplicativos Jellyfin.',
    create: 'Criar',
    created: (name: string) => `Coleção “${name}” criada.`,
    entryCount: (n: number) => (n === 1 ? '1 item' : `${n} itens`),
    collectionCount: (n: number) => (n === 1 ? '1 coleção' : `${n} coleções`),
    back: 'Bibliotecas',
    notFound: 'Esta coleção não existe mais.',
    saved: 'Coleção salva.',
    displayOrder: 'Ordem de exibição',
    displayOrders: { premiere: 'Data de lançamento', chosen: 'Ordem escolhida' },
    displayOrderHelp: {
      premiere:
        'Apps Jellyfin, linhas da tela inicial e canais listam os itens por data de lançamento.',
      chosen: 'Apps Jellyfin, linhas da tela inicial e canais listam os itens na ordem abaixo.',
    },
    delete: 'Excluir',
    deleteTitle: (name: string) => `Excluir “${name}”?`,
    deleteBody:
      'Seus títulos continuam na biblioteca. Ela também sai de todas as coleções que a contêm.',
    deleted: 'Coleção excluída.',
    entries: 'Itens',
    entriesEmptyTitle: 'Nada nesta coleção ainda',
    entriesEmptyHow: 'Adicione filmes, séries ou outras coleções abaixo.',
    premiereNote:
      'Os apps listam esta coleção por data de lançamento. A ordem aqui vale quando a ordem de exibição é “Ordem escolhida”.',
    dragHandle: (name: string) => `Arraste para mover ${name}`,
    removeLabel: (name: string) => `Remover ${name} da coleção`,
    removed: (name: string) => `${name} removido.`,
    kinds: {
      movie: 'Filme',
      series: 'Série',
      season: 'Temporada',
      episode: 'Episódio',
      video: 'Vídeo',
      folder: 'Pasta',
      channel: 'Canal',
      smartList: 'Lista inteligente',
      addonCollection: 'Coleção de addon',
    },
    collectionMeta: (n: number) => `Coleção · ${n === 1 ? '1 item' : `${n} itens`}`,
    missing: 'Título não disponível',
    heldBy: 'Contida em',
    heldByHelp: 'As coleções que contêm esta.',
    addTitle: 'Adicionar itens',
    search: 'Pesquisar',
    searchPlaceholder: 'Um filme, uma série ou uma coleção',
    searchButton: 'Pesquisar',
    searching: 'Pesquisando…',
    searchHint:
      'Pesquise para encontrar filmes, séries, vídeos e canais para adicionar, como a pesquisa do player web os encontra.',
    titlesGroup: 'Títulos',
    collectionsGroup: 'Coleções',
    noTitles: 'Nada corresponde a esta pesquisa.',
    noCollections: 'Nenhuma outra coleção.',
    addLabel: (name: string) => `Adicionar ${name}`,
    addedBadge: 'Adicionado',
    added: (name: string) => `${name} adicionado.`,
    refusals: {
      self: 'Esta própria coleção',
      holds: 'Contém esta coleção',
      tooDeep: 'Passaria de quatro níveis de aninhamento',
    },
    errors: {
      invalid_name: 'Informe um nome de 1 a 500 caracteres.',
      collection_cycle: 'Essa coleção contém esta: adicioná-la criaria um ciclo.',
      collection_too_deep: 'Coleções se aninham em no máximo quatro níveis.',
      entries_changed:
        'Os itens mudaram nesse meio tempo: eles são mostrados como estão agora. Tente de novo.',
      unknown_entry: 'Este título ou coleção não existe mais.',
    },
  },
}

export default libraries
