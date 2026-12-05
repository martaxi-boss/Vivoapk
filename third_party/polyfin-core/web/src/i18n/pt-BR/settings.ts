import type en from '../en/settings'
import type { RangeText } from '../en/settings'

const settings: typeof en = {
  settings: {
    tracking: {
      description:
        'Cada usuário pode conectar as próprias contas Trakt, Simkl, MDBList, PublicMetaDB, AniList e MyAnimeList na página Minha conta, e o Polyfin informa a esses serviços o que ele assiste; o Last.fm e o ListenBrainz recebem as músicas que ele ouve. Trakt, Simkl, AniList, MyAnimeList e Last.fm precisam primeiro de um aplicativo deste servidor, configurado aqui. MDBList, PublicMetaDB e ListenBrainz não precisam de nada.',
      traktSetup:
        'Crie um aplicativo em developer.trakt.tv, em My Apps: vincule sua conta do GitHub, que o Trakt exige de todo desenvolvedor, e depois crie um aplicativo do tipo Development, com qualquer nome e o URI de redirecionamento abaixo. Em Members, adicione o nome de usuário do Trakt de cada usuário que vai se conectar, até 16 (você sempre pode entrar). Depois copie aqui o client ID e, se o Trakt mostrar um, o client secret.',
      traktOlderApps:
        'Aplicativos criados antes de outubro de 2026 continuam funcionando com o client secret e o URI de redirecionamento urn:ietf:wg:oauth:2.0:oob; vincule sua conta do GitHub a eles até 1º de janeiro de 2027, ou o Trakt deixará de permitir a entrada dos usuários. Uma conta gratuita do Trakt conecta só um aplicativo da comunidade por vez: quem já conectou outro precisa desconectá-lo no Trakt, em Settings › Connected apps, ou usar o Trakt VIP.',
      redirectUri: 'URI de redirecionamento a informar no aplicativo',
      traktClientId: 'Client ID do Trakt',
      traktClientIdHelp:
        'Deixe vazio para desativar o Trakt. Os usuários podem se conectar quando o client ID estiver salvo.',
      traktClientSecret: 'Client secret do Trakt',
      traktClientSecretHelp: 'Opcional: só aplicativos criados antes de outubro de 2026 têm um.',
      simklSetup:
        'Crie um aplicativo em simkl.com, em Settings, Developer, Create new app, do tipo “TV, devices & command line” (o AUTH V2 do Simkl; ele não precisa de URI de redirecionamento, e client IDs de aplicativos AUTH V1 mais antigos são recusados). Dê a ele qualquer nome e copie aqui o client ID.',
      simklClientId: 'Client ID do Simkl',
      simklClientIdHelp: 'Deixe vazio para desativar o Simkl. Nenhum client secret é necessário.',
      lastFmSetup:
        'Crie uma conta de API em last.fm, em last.fm/api/account/create. Dê a ela qualquer nome e deixe a callback URL vazia: os usuários autorizam o Polyfin no Last.fm, e o próprio Polyfin solicita a sessão deles ao Last.fm. Depois, copie aqui a chave da API e o shared secret.',
      lastFmApiKey: 'Chave da API do Last.fm',
      lastFmApiKeyHelp:
        'Deixe vazio para desativar o Last.fm. Os usuários podem se conectar quando a chave da API e o shared secret estiverem salvos.',
      lastFmSecret: 'Shared secret do Last.fm',
      lastFmSecretHelp: 'Exibido na página da sua conta de API em last.fm, abaixo da chave da API.',
      aniListSetup:
        'Crie um aplicativo em anilist.co, em Settings, Developer, Create New Client. Dê a ele qualquer nome e, como URL de redirecionamento, o endereço abaixo, onde o AniList mostra aos usuários o código que eles colam no Polyfin. Depois, copie aqui o client ID e o client secret.',
      aniListClientId: 'Client ID do AniList',
      aniListClientIdHelp:
        'Deixe vazio para desativar o AniList. Os usuários podem se conectar quando o client ID e o client secret estiverem salvos.',
      aniListClientSecret: 'Client secret do AniList',
      aniListClientSecretHelp:
        'Exibido na página do aplicativo em anilist.co, abaixo do client ID.',
      myAnimeListSetup:
        'Crie um aplicativo em myanimelist.net, em Account Settings, API, Create ID, do tipo “web”. Dê a ele qualquer nome e, como URL de redirecionamento, o endereço abaixo: o MyAnimeList envia o navegador dos usuários de volta para lá depois que eles autorizam o Polyfin. Apenas o navegador deles precisa alcançá-lo. Depois, copie aqui o client ID e o client secret.',
      myAnimeListRedirectHelp:
        'O endereço público deste servidor em Configurações › Notificações, ou então o endereço que você usa agora.',
      myAnimeListClientId: 'Client ID do MyAnimeList',
      myAnimeListClientIdHelp:
        'Deixe vazio para desativar o MyAnimeList. Os usuários podem se conectar quando o client ID e o client secret estiverem salvos.',
      myAnimeListClientSecret: 'Client secret do MyAnimeList',
      myAnimeListClientSecretHelp:
        'Exibido na página do aplicativo em myanimelist.net, abaixo do client ID.',
    },
    title: 'Configurações',
    description: 'Opções que se aplicam a todo o servidor.',
    serverName: 'Nome do servidor',
    serverNameHelp: (r: RangeText) =>
      `De ${r.min} a ${r.max} caracteres, exibido nos aplicativos Jellyfin.`,
    quickConnect: 'Permitir Quick Connect',
    quickConnectHelp:
      'Permite que aplicativos de TV e celular entrem com um código aprovado aqui: 6 dígitos nos aplicativos Jellyfin, 8 nos aplicativos de TV do Silo enquanto os aplicativos do Silo estiverem permitidos.',
    language: 'Idioma dos nomes gerados',
    languageHelp:
      'O Polyfin nomeia algumas coisas por conta própria nos aplicativos Jellyfin: temporadas (“Temporada 1”, “Especiais”), episódios sem título e o tipo adicionado a bibliotecas que compartilham um nome (“Populares (Filmes)”).',
    ratingCountry: 'País das classificações',
    ratingCountryHelp:
      'O Polyfin mostra e avalia a classificação de cada título para este país: os aplicativos mostram a classificação dele lá, como VM14 na Itália, e os limites de idade dos usuários são escolhidos entre as classificações dele. Mudá-lo pode afrouxar ou apertar limites, já que um título pode ter lá uma classificação para um público mais novo ou mais velho. Os títulos são lidos de novo com o tempo, então as classificações mudam aos poucos.',
    legacyAuthorization: 'Permitir autorização legada',
    legacyAuthorizationHelp:
      'Aceita os antigos cabeçalhos X-Emby-*, o parâmetro api_key e o esquema Emby para aplicativos que ainda precisam deles. Desativado por padrão, como no Jellyfin 12.4.',
    siloApps: 'Permitir os aplicativos do Silo',
    siloAppsHelp:
      'Permite que os aplicativos do Silo para iPhone, iPad, Apple TV, Mac e Android entrem e reproduzam, pela API do Silo em /api/v2, como os aplicativos Jellyfin, dentro dos limites de cada usuário. Desativado, essa API não responde.',
    moonfin: 'Servir o companheiro do Moonfin',
    moonfinHelp:
      'Os aplicativos do Moonfin encontram então o companheiro próprio do Polyfin: as configurações de cada usuário sincronizadas entre os dispositivos dele, as notas do MDBList e os extras do TMDB. Os outros aplicativos não notam nenhuma mudança. Cada usuário pode ser configurado à parte na página dele, em Usuários.',
    moonfinDefaults: {
      title: 'Padrões do Moonfin',
      help: 'As configurações que os aplicativos do Moonfin usam para o que um usuário nunca configurou. Global vale para todos os dispositivos; TV, Computador e Celular prevalecem sobre ele nesse tipo de dispositivo.',
      profiles: 'Perfis',
      count: (count: number) =>
        count === 0
          ? 'Nenhuma configuração definida'
          : count === 1
            ? '1 configuração definida'
            : `${count} configurações definidas`,
      take: 'Pegar de uma conta',
      takeTitle: (profile: string) => `Pegar o perfil ${profile} de uma conta`,
      takeHelp: (profile: string) =>
        `As configurações sincronizadas de uma conta, no perfil escolhido, substituem os padrões do perfil ${profile}, alterações não salvas incluídas. As chaves de API e os itens ocultos próprios da conta ficam de fora.`,
      account: 'Conta',
      from: 'Perfil dela',
      copy: 'Copiar',
      copied: (profile: string) => `Padrões do perfil ${profile} pegos da conta.`,
      noAccounts:
        'Nenhuma conta tem configurações sincronizadas ainda. Configure primeiro o Moonfin em uma conta.',
      editor: (profile: string) => `Padrões do perfil ${profile} em JSON`,
      editorHelp:
        'Um objeto JSON das configurações do Moonfin, com os nomes delas no aplicativo. Uma configuração ausente continua à escolha do usuário. As chaves de API e os itens ocultos próprios de um usuário nunca são guardados aqui.',
      notObject: 'Escreva um objeto JSON, entre { e }.',
      apply: 'Aplicar aos usuários',
      applyHelp:
        'Grava os padrões salvos nas configurações de cada usuário que sincronizou, cada perfil no mesmo perfil.',
      saveFirst: 'Salve ou descarte as alterações primeiro: os usuários recebem os padrões salvos.',
      applyTitle: 'Aplicar os padrões aos usuários?',
      applyIntro:
        'Os padrões salvos vão para as configurações de cada usuário que sincronizou, cada perfil no mesmo.',
      applyMode: 'Modo',
      merge: 'Mesclar',
      reset: 'Substituir',
      mergeHelp:
        'Cada configuração definida pelos padrões recebe o valor deles; os usuários mantêm as outras configurações.',
      resetHelp:
        'As configurações de cada usuário passam a ser os padrões; só as chaves de API e os itens ocultos dele ficam. Não dá para desfazer.',
      applyConfirm: 'Aplicar',
      applied: (count: number) =>
        count === 0
          ? 'Nenhum usuário tinha configurações sincronizadas.'
          : count === 1
            ? '1 usuário atualizado.'
            : `${count} usuários atualizados.`,
    },
    moonfinMessages: {
      title: 'Mensagens aos apps do Moonfin',
      help: 'Avisos para os usuários dos apps do Moonfin, mostrados na janela de mensagens deles nesta ordem. Cada usuário recebe só as mensagens destinadas a ele, entre as datas delas, mesmo que o app estivesse fechado quando você as escreveu.',
      loading: 'Carregando as mensagens…',
      empty: 'Nenhuma mensagem',
      emptyHint:
        'Escreva uma mensagem para avisar os usuários de uma mudança, uma manutenção ou uma novidade.',
      add: 'Escrever uma mensagem',
      addTitle: 'Escrever uma mensagem',
      editTitle: (name: string) => `Editar ${name}`,
      untitled: 'Mensagem sem título',
      edit: 'Editar',
      delete: 'Excluir',
      deleteTitle: (name: string) => `Excluir ${name}?`,
      deleteBody: 'A mensagem sai na hora dos apps dos usuários a quem era destinada.',
      deleted: (name: string) => `${name} excluída.`,
      saved: (name: string) => `${name} salva. Os apps abertos a mostram na hora.`,
      create: 'Enviar',
      creating: 'Enviando…',
      titleLabel: 'Título',
      body: 'Mensagem',
      bodyHelp: (length: number, max: number) =>
        `Markdown: **negrito**, *itálico*, listas, [links](https://…). ${length} de ${max} caracteres.`,
      noText: 'Escreva um título ou uma mensagem.',
      preview: 'Prévia',
      previewEmpty: 'A mensagem aparece aqui enquanto você a escreve.',
      color: 'Cor',
      colors: { white: 'Branco', blue: 'Azul', green: 'Verde', yellow: 'Amarelo', red: 'Vermelho' },
      delivery: 'Como chega',
      deliveries: { inbox: 'Indicador no menu', popup: 'Abre sozinha' },
      deliveryHelp: {
        inbox: 'O botão de mensagens a mostra como não lida até o usuário abri-la.',
        popup: 'A janela de mensagens abre sozinha, uma vez, assim que o app a recebe.',
      },
      audience: 'Para',
      audiences: { all: 'Todos', users: 'Usuários escolhidos', admins: 'Administradores' },
      noUser: 'Escolha pelo menos um usuário.',
      users: 'Usuários',
      findUser: 'Encontrar um usuário',
      chosenCount: (count: number) =>
        count === 0
          ? 'Nenhum usuário escolhido'
          : count === 1
            ? '1 usuário escolhido'
            : `${count} usuários escolhidos`,
      noUserFound: 'Nenhum usuário tem este nome.',
      administrator: 'Administrador',
      dates: 'Quando',
      start: 'A partir de',
      end: 'Até',
      datesHelp: 'No seu fuso horário. Vazio: a partir de agora e sem fim.',
      dateOrder: 'O fim deve vir depois do início.',
      link: 'Botão de link',
      linkHelp: 'Opcional: um botão abaixo da mensagem que abre um endereço web.',
      linkLabel: 'Texto do botão',
      linkUrl: 'Endereço',
      linkInvalid: 'Escreva um endereço que comece com http:// ou https://.',
      linkHalf: 'Dê ao botão um texto e um endereço, ou nenhum dos dois.',
      shownToAll: 'Para todos',
      shownToAdmins: 'Para os administradores',
      shownToUsers: (names: string[]) =>
        names.length <= 3
          ? `Para ${names.join(', ')}`
          : `Para ${names.slice(0, 2).join(', ')} e mais ${names.length - 2}`,
      someone: 'um usuário desconhecido',
      from: (date: string) => `a partir de ${date}`,
      until: (date: string) => `até ${date}`,
      popupBadge: 'Abre sozinha',
      states: { scheduled: 'Agendada', ended: 'Encerrada' },
    },
    updateCheck: 'Verificar novas versões',
    updateCheckHelp:
      'Uma vez por dia, e logo após a inicialização, o Polyfin consulta o GitHub sobre sua versão mais recente, enviando apenas a própria versão. Uma versão mais nova aparece no Início e em Sistema › Integridade, e é enviada às notificações de Nova versão. Desativado, o Polyfin nunca contata o GitHub.',
    includePrereleases: 'Incluir versões prévias',
    includePrereleasesHelp:
      'A verificação de novas versões e as atualizações do Polyfin Desktop também consideram versões prévias, como 1.4.0-rc.1: uma mais nova aparece no Início e em Sistema › Integridade, e o Polyfin Desktop oferece instalá-la. Versões prévias servem para experimentar o que vem por aí e podem ter bugs. Desativado, só contam as versões publicadas.',
    restartConfirmed: 'O Polyfin é iniciado de novo quando para',
    restartConfirmedHelp:
      'Ative quando o contêiner do Polyfin tiver uma política de reinício que o inicie de novo, como unless-stopped, always ou on-failure, ou quando o gerenciador de serviços fizer isso. Sem o socket do Docker, que ele nunca recebe, o Polyfin não vê a política de reinício do contêiner: enquanto estiver desativado, Reiniciar no Início avisa que o Polyfin pode não voltar.',
    updateToolUrl: 'Endereço da ferramenta de atualização',
    updateToolUrlHelp:
      'A API de atualização de uma ferramenta que você executa ao lado do Polyfin para atualizar o contêiner, como http://updater:8080/v1/update. Atualizar agora, no Início, envia a ela uma requisição POST sem corpo. Vazio, o botão não aparece.',
    updateToolToken: 'Token da ferramenta de atualização',
    updateToolTokenHelp:
      'Enviado no cabeçalho Authorization: Bearer em cada requisição, se a ferramenta pedir um. Criptografado se o servidor tiver uma POLYFIN_SECRET_KEY, como os outros segredos, e guardado como está caso contrário.',
    localDiscovery: 'Responder à descoberta na rede local',
    localDiscoveryHelp:
      'Aplicativos Jellyfin e Emby que procuram servidores na rede local encontram o Polyfin e o listam, sem que seja preciso digitar o endereço. Eles perguntam na porta UDP 7359, e o Polyfin responde apenas a endereços da rede local. Aplica-se imediatamente, sem reinicialização. No Docker, isso exige a rede do host ou a porta 7359/udp publicada: consulte a documentação de instalação.',
    localAddress: 'Endereço na rede local',
    localAddressHelp:
      'O endereço pelo qual os aplicativos da rede local acessam o Polyfin, como http://192.168.1.10:8096. As respostas de descoberta o informam, e os aplicativos Jellyfin o leem como o endereço local do servidor. Vazio, as respostas informam o endereço da interface de rede que alcança o aplicativo, o que é correto, a menos que o Polyfin rode em uma rede bridge do Docker: nesse caso, informe o endereço do host e a porta do Polyfin.',
    torrents: {
      description:
        'Alguns complementos listam torrents em vez de links. O Polyfin pode reproduzi-los: ele entra no swarm de um torrent apenas enquanto uma reprodução o lê, e mantém todo o tráfego em uma única rota, uma interface de rede, como a de uma VPN, um proxy SOCKS5 ou um túnel WireGuard que o próprio Polyfin executa. Nada é enviado por outro caminho. As partes ficam dentro do Espaço em disco para arquivos em leitura, em Configurações › Reprodução.',
      play: 'Reproduzir streams de torrent',
      playHelp:
        'Desativado por padrão. Reproduzir um torrent o baixa de outros peers e compartilha o que foi baixado enquanto o limite de upload permitir: você responde pelo que este servidor baixa e compartilha. Os usuários também precisam de Pode reproduzir streams de torrent, na página deles em Usuários. Requer uma rota.',
      route: 'Rota',
      routeHelp:
        'Todo socket de torrent, para peers, trackers e a DHT, passa apenas por aqui. Quando ela está fora do ar, as versões torrent continuam listadas, mas não iniciam: uma reprodução passa por cima delas, e um torrent já em reprodução continua durante uma queda breve. Sistema › Integridade informa o motivo.',
      routeHelpNoInterface:
        'Todo socket de torrent, para peers, trackers e a DHT, passa apenas por aqui. Este sistema não vincula sockets a uma interface de rede, o que apenas o Linux faz, como no Polyfin Desktop para Windows e macOS: um proxy SOCKS5 ou um túnel WireGuard leva os torrents. Quando ela está fora do ar, as versões torrent continuam listadas, mas não iniciam: uma reprodução passa por cima delas, e um torrent já em reprodução continua durante uma queda breve. Sistema › Integridade informa o motivo.',
      routes: {
        interface: 'Interface de rede',
        proxy: 'Proxy SOCKS5',
        wireguard: 'Túnel WireGuard',
      },
      interface: 'Interface de rede para torrents',
      interfaceHelp:
        'O nome dela, como wg0. Todo socket de torrent é vinculado a ela, e os nomes dos trackers são resolvidos por ela. Apenas Linux. No Docker, o contêiner precisa ver a interface: consulte a documentação de torrents.',
      proxy: 'Proxy SOCKS5 para torrents',
      proxyHelp:
        'O endereço e a porta dele, como 10.0.0.2:1080. Peers e trackers HTTP passam pelo CONNECT dele. Trackers UDP, a DHT e o uTP precisam do UDP ASSOCIATE dele, e ficam desativados sem ele. Por um proxy, nenhum peer consegue se conectar de fora.',
      proxyUser: 'Usuário do proxy',
      proxyUserHelp: 'Vazio quando o proxy não pede nenhum.',
      proxyPassword: 'Senha do proxy',
      proxyPasswordHelp: 'Armazenada criptografada quando POLYFIN_SECRET_KEY está definida.',
      wireGuard: 'Configuração do WireGuard',
      wireGuardHelp:
        'Cole o .conf que seu provedor de VPN fornece para o WireGuard. O Polyfin executa o túnel sozinho, apenas para os torrents, sem nada para configurar neste sistema. Os nomes dos trackers são resolvidos pelo túnel com os servidores DNS dele, nunca de outra forma. Nenhum peer pode se conectar de fora. Armazenada criptografada quando POLYFIN_SECRET_KEY está definida, e nunca mais exibida.',
      wireGuardSaved: (endpoint: string, addresses: string) =>
        `Uma configuração está salva: servidor ${endpoint}, endereços ${addresses}.`,
      wireGuardDns: (servers: string) =>
        `Os nomes dos trackers são resolvidos por ${servers}, pelo túnel.`,
      wireGuardNoDns:
        'Ela não indica nenhum servidor DNS: os trackers indicados por um nome de host não são alcançados, os indicados por um endereço são.',
      wireGuardReplace: 'Cole outra configuração para substituir a salva.',
      downloadLimit: 'Limite de download (Mbps)',
      downloadLimitHelp: (r: RangeText) =>
        `0 significa sem limite. De 0 a ${r.max}; ${r.default} por padrão.`,
      uploadLimit: 'Limite de upload (Mbps)',
      uploadLimitHelp: (r: RangeText) =>
        `Com 0, nada é compartilhado de volta, e os peers favorecem quem compartilha, então o início pode ser mais lento. O compartilhamento para quando a reprodução termina. De 0 a ${r.max}; ${r.default} por padrão.`,
      atOnce: 'Torrents ao mesmo tempo',
      atOnceHelp: (r: RangeText) =>
        `Quantos torrents podem rodar ao mesmo tempo, para todos os usuários juntos. No limite, um título reproduz outra de suas versões que não seja um torrent, ou é informado como impossível de reproduzir por enquanto; uma vaga é liberada quando um torrent para, 30 segundos após sua reprodução, ou na hora quando o mesmo dispositivo ou usuário reproduz outro título. 0 significa sem limite. De 0 a ${r.max}; ${r.default} por padrão.`,
      trackers: 'Trackers adicionados a cada torrent',
      trackersHelp: (r: RangeText) =>
        `URLs de anúncio, uma por linha, como udp://tracker.example:1337/announce. O Polyfin pede a eles os peers de cada torrent, além dos trackers que o complemento indica: assim, um torrent que o complemento lista sem nenhum não depende só da DHT. HTTP, HTTPS e UDP; no máximo ${r.max}. Um torrent privado consulta apenas os próprios trackers. Vazio por padrão: o Polyfin não vem com nenhuma lista.`,
    },
    dlna: {
      title: 'DLNA',
      description:
        'TVs, receivers, consoles e players da rede local que não têm o aplicativo Jellyfin podem navegar pelas bibliotecas e reproduzi-las via DLNA. Um dispositivo não pode entrar: cada um mostra as bibliotecas do usuário escolhido para ele, com os limites desse usuário.',
      share: 'Compartilhar bibliotecas via DLNA',
      shareHelp:
        'Anuncia o Polyfin aos dispositivos da rede local na porta UDP 1900 e responde somente a eles. Aplica-se na hora, sem reiniciar. No Docker, é preciso usar a rede do host ou uma rede que dê ao contêiner seu próprio endereço: consulte a documentação de DLNA.',
      name: 'Nome na rede',
      nameHelp: 'O nome com que os dispositivos listam o Polyfin. Se vazio, o nome do servidor.',
      newDevicesUser: 'Mostrar aos novos dispositivos as bibliotecas de',
      newDevicesUserHelp:
        'O usuário cujas bibliotecas um dispositivo visto pela primeira vez mostra. Com “Ninguém”, um novo dispositivo vê um servidor vazio até que você escolha um usuário para ele abaixo.',
      noOne: 'Ninguém',
      markPlayed: 'Marcar como reproduzido o que os dispositivos DLNA reproduzem',
      markPlayedHelp:
        'Os dispositivos não informam a posição: um título conta como reproduzido assim que o dispositivo lê mais do que “Marcar como reproduzido após (%)” dele. Os dispositivos leem adiantado, então um título pode ser marcado antes da hora.',
      devices: 'Dispositivos',
      devicesEmpty: 'Nenhum dispositivo pediu nada ainda.',
      device: 'Dispositivo',
      address: 'Endereço',
      model: 'Modelo',
      lastSeen: 'Visto por último',
      showsLibrariesOf: 'Mostra as bibliotecas de',
      blocked: 'Bloqueado',
      profile: 'Perfil',
      automaticProfile: (name: string) => `Automático (${name})`,
      forget: 'Esquecer',
      profiles: 'Perfis',
      profilesHelp:
        'Os perfis usam o formato XML do plugin DLNA do Jellyfin. Um dispositivo recebe o primeiro que corresponde ao que ele envia, primeiro os perfis adicionados, senão o genérico.',
      builtin: 'Integrado',
      addProfile: 'Adicionar um perfil',
      replaceProfile: 'Substituir',
      removeProfile: 'Remover',
      profileXml: 'XML do perfil',
      devicesHelp:
        'Os dispositivos da rede local que pediram algo ao Polyfin, o visto mais recentemente primeiro, cada um identificado pelo seu endereço. As alterações se aplicam na hora.',
      devicesLabel: 'Dispositivos DLNA',
      automatic: 'Automático',
      deviceSaved: (name: string) => `${name} salvo.`,
      forgetTitle: (name: string) => `Esquecer ${name}?`,
      forgetBody:
        'O Polyfin esquece o usuário, o bloqueio e o perfil escolhidos para ele. Se ele pedir algo novamente, será um novo dispositivo e mostrará as bibliotecas do usuário escolhido para novos dispositivos.',
      forgotten: (name: string) => `${name} esquecido.`,
      profilesLabel: 'Perfis DLNA',
      added: 'Adicionado',
      viewXml: 'Ver XML',
      profileXmlHelp:
        'Cole o XML de um perfil feito para o plugin DLNA do Jellyfin ou abra o arquivo dele.',
      openFile: 'Abrir um arquivo',
      add: 'Adicionar',
      adding: 'Adicionando…',
      replacing: 'Substituindo…',
      profileAdded: (name: string) => `Perfil ${name} adicionado.`,
      profileReplaced: (name: string) => `Perfil ${name} substituído.`,
      removeTitle: (name: string) => `Remover o perfil ${name}?`,
      removeBody:
        'Os dispositivos aos quais ele é imposto voltam a ter o perfil escolhido a partir do que enviam.',
      profileRemoved: (name: string) => `Perfil ${name} removido.`,
    },
    metrics: 'Expor métricas',
    metricsHelp:
      'Fornece as métricas do Polyfin ao Prometheus em /metrics: reproduções, conversões, solicitações a complementos, importações, notificações, solicitações HTTP, rastreamentos, o banco de dados, o espaço em disco e o processo. Elas não identificam nenhum usuário, título, endereço ou dispositivo. O Prometheus envia o token de métricas em cada solicitação; sem ele, /metrics responde 401 e, enquanto esta opção estiver desativada, 404.',
    metricsToken: 'Token de métricas',
    metricsTokenHelp:
      'Criado pelo Polyfin quando as métricas são ativadas pela primeira vez. O Prometheus o envia como bearer token: consulte a documentação de administração para ver uma configuração de coleta.',
    metricsTokenPending: 'O Polyfin cria o token de métricas quando você salvar.',
    newMetricsToken: 'Criar um novo token',
    newMetricsTokenTitle: 'Criar um novo token de métricas?',
    newMetricsTokenConfirm:
      'O token atual para de funcionar na hora: o Prometheus precisa do novo para ler as métricas.',
    newMetricsTokenMade: 'Novo token de métricas criado',
    signingSecret: 'Segredo de assinatura',
    signingSecretHelp:
      'O Polyfin assina os endereços que dá aos aplicativos para reproduzir e para mostrar imagens, com um segredo guardado no banco de dados. Com POLYFIN_SECRET_KEY, uma cópia do banco de dados sozinha não assina nada; sem ela, o segredo é tão legível quanto o resto do banco de dados. Crie um novo se uma cópia do banco de dados ou um backup pode ter caído em outras mãos: o Polyfin reinicia, e todo endereço assinado antes para de funcionar.',
    newSigningSecret: 'Criar um novo segredo de assinatura',
    legacyWarningTitle: 'Aviso de segurança',
    legacyWarning:
      'Métodos legados podem enviar credenciais em URLs, que acabam ficando em registros, no histórico do navegador e em proxies. Só ative esta opção se um aplicativo que você usa não conseguir entrar de outra forma.',
    prepareAhead: 'Preparar a reprodução com antecedência',
    prepareAheadHelp:
      'O Polyfin lê o arquivo assim que a página de um título é aberta e prepara o próximo episódio perto do fim do atual, para que a reprodução comece na hora. Ele também lista com antecedência as versões dos títulos em Continuar assistindo e A seguir, e dos primeiros títulos das outras fileiras do início, para que as páginas deles as mostrem na hora. Isso envia algumas solicitações a mais às suas fontes, inclusive para títulos que são abertos, mas não reproduzidos, e algumas dezenas por hora no máximo a cada complemento para as outras fileiras.',
    transcoding: 'Conversão (transcodificação)',
    transcodingHelp:
      'Recodifica vídeo e áudio para aplicativos que não conseguem reproduzir um arquivo como ele é. Quando desativada, os aplicativos reproduzem os arquivos como são ou apenas reempacotados, sem recodificação, e um título que um aplicativo não consegue reproduzir assim não será iniciado nesse aplicativo. Isso inclui gravações convertidas para HEVC, em aplicativos que não reproduzem HEVC.',
    analysisTimeout: 'Tempo máximo para analisar uma versão',
    analysisTimeoutHelp: (r: RangeText) =>
      `Antes de uma primeira reprodução, o Polyfin analisa o arquivo ou o canal para saber como reproduzi-lo. Se a fonte não responder dentro desse número de segundos, o Polyfin desiste dessa versão e passa para a próxima. Um número menor passa adiante mais cedo, mas pode desistir de fontes lentas que teriam funcionado. Um canal é analisado por no máximo 8 segundos. De ${r.min} a ${r.max} segundos; ${r.default} por padrão.`,
    versionAttempts: 'Versões tentadas quando uma não funciona',
    versionAttemptsHelp: (r: RangeText) =>
      `Quando um aplicativo reproduz um título sem escolher uma versão, o Polyfin tenta as versões em ordem até que uma funcione, mas não analisa mais do que esse número. As versões já analisadas também são tentadas, pois não custam nada. Um número maior encontra uma versão que funciona com mais frequência, mas um título que não é reproduzido demora mais para indicar isso. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    preferDirectPlay: 'Preferir versões que o aplicativo reproduz sem conversão',
    preferDirectPlayHelp:
      'Quando um aplicativo reproduz um título sem escolher uma versão, o Polyfin escolhe a versão que custa menos ao aplicativo reproduzir: como é, depois apenas reempacotada, depois só com o áudio convertido, depois com o vídeo convertido, um arquivo dentro do limite de taxa de bits do aplicativo antes de um acima dele. Versões de mesmo custo mantêm a ordem, e uma versão mais barata só é escolhida se reproduzir igualmente bem os idiomas do usuário. Depois que um aplicativo reproduz algo desde o início do servidor, os menus de versões dele também listam as versões nessa ordem, para que a reprodução comece pela versão que o menu mostra. Os usuários com “Reproduzir arquivos locais primeiro” mantêm os arquivos locais primeiro. As versões ainda não analisadas contam como versões que precisam de conversão até que uma reprodução, ou “Preparar a reprodução com antecedência”, as analise.',
    sendAppsToSource: 'Enviar os aplicativos para a fonte',
    sendAppsToSourceHelp:
      'Quando um aplicativo reproduz uma versão como ela é e consegue acessar a fonte, o Polyfin pode enviar o aplicativo para o endereço da fonte em vez de fazer a stream passar pelo servidor. Somente os proprietários: os administradores são enviados para os complementos do servidor, e os usuários para os próprios complementos; as fontes IPTV sempre passam pelo servidor, assim como os complementos do servidor para os usuários que não são administradores. Todos: cada usuário é enviado para cada fonte, inclusive IPTV, o que economiza a banda do servidor, mas os usuários que reproduzem de uma fonte passam a ver o endereço dela, com a chave, o nome da conta ou a senha que ele contém. Ninguém: cada reprodução passa pelo servidor, inclusive as dos administradores, de modo que uma conta de provedor que só pode ser usada de um endereço vê apenas o do servidor. Cada reprodução que passa pelo servidor usa a banda dele, de entrada e de saída. Somente os proprietários por padrão.',
    sendToSourceChoices: { owners: 'Somente os proprietários', everyone: 'Todos', none: 'Ninguém' },
    versionNames: 'Nomes das versões',
    versionNamesHelp:
      'Os nomes curtos são escritos pelo Polyfin a partir do que ele sabe de cada versão, iguais em todos os aplicativos, como “4K · DV · HEVC · Atmos 7.1 · IMAX · FR EN · 58 GB · Complemento”: resolução, HDR, codec de vídeo, áudio, edição, idiomas do áudio, tamanho, “Em cache” quando o complemento diz que o provedor dele tem o arquivo pronto, e complemento. Duas versões nunca têm o mesmo nome.',
    versionNameChoices: { addon: 'Como o complemento os escreve', short: 'Curtos' },
    nameHowVersionsPlay: 'Indicar no nome das versões como elas são reproduzidas',
    nameHowVersionsPlayHelp:
      'Os nomes das versões terminam com a forma como o aplicativo reproduz cada uma: “(reprodução direta)”, “(stream direta)” quando copiada sem conversão, “(convertida: motivo)” com o pedido do aplicativo, HDR, o limite de qualidade, as legendas, o vídeo ou o áudio como motivo, ou “(não reproduzível aqui)”. O Polyfin decide isso pelo perfil de dispositivo que o aplicativo enviou na última reprodução nesse dispositivo ou, antes disso, nas capacidades da sessão dele, e o mantém após uma reinicialização até o dispositivo sair, então os nomes não dizem nada enquanto o aplicativo não tiver reproduzido algo uma vez nesse dispositivo, a menos que as capacidades tenham trazido um perfil. As versões analisadas ou descritas indicam isso com exatidão: a que uma reprodução lê primeiro ao abrir um título, com “Preparar a reprodução com antecedência” ativado, as seguintes só se ela falhar, e até três em uma reprodução. As demais recebem uma estimativa a partir dos rótulos, como “(provavelmente convertida: áudio)”, quando eles nomeiam os codecs de vídeo e áudio; ela pode estar errada. Para indicações exatas antes de reproduzir, ative “Descrever versões pelo RemuxDB”, que envia os identificadores IMDb dos títulos a terceiros. Os nomes ficam no idioma dos nomes gerados. Nada é lido para isso.',
    hiddenVersionsGroup: 'Versões ocultas',
    versionOrder: {
      label: 'Ordenar versões por',
      help: 'Cada critério agrupa as versões de um filme ou episódio, e o seguinte as ordena dentro de cada grupo; versões empatadas mantêm a ordem dos complementos. A primeira versão é a que “Reproduzir” inicia, e as versões tentadas quando ela não funciona vêm em seguida. O Polyfin se baseia no que sabe de uma versão sem ler o arquivo: sua análise depois de reproduzida, senão a descrição do RemuxDB, senão as palavras dos seus rótulos. Uma versão sobre a qual um critério não sabe nada fica depois das outras. O idioma de áudio preferido é o de cada usuário, definido no aplicativo dele, ou então o Idioma de áudio padrão: primeiro as versões conhecidas nesse idioma, depois as marcadas como MULTI ou DUAL, depois as de idioma desconhecido. Em Minha conta, um usuário também pode preferir uma região de áudio, como o francês do Québec: entre as versões no idioma dela, primeiro as dessa região, depois as de região desconhecida. “Em cache no provedor primeiro” e “Mais seeders primeiro” se baseiam no que o complemento diz de cada versão: se o provedor dele tem o arquivo pronto, e os seeders que ele informa ou escreve nos rótulos. Sem critérios, as versões que um complemento diz não estarem em cache ficam depois das outras. Enquanto a página de um título estiver aberta, as versões exibidas mantêm suas posições.',
      none: 'Nenhum: as versões mantêm a ordem dos complementos, e as que um complemento diz não estarem em cache ficam por último.',
      add: 'Adicionar critério',
      remove: (name: string) => `Remover ${name}`,
      criterion: (position: number) => `Critério ${position}`,
      sourceTiesOnly: (position: number) =>
        `“Fonte, na ordem abaixo” é o critério ${position}: ele só ordena as versões em que os critérios acima empatam, então as versões de uma pasta no topo da ordem das fontes ainda podem vir depois de outras. Mova-o para o critério 1 para colocar primeiro as versões de uma fonte.`,
      criteria: {
        language: 'Idioma de áudio preferido',
        'resolution-high': 'Resolução, da maior para a menor',
        'resolution-low': 'Resolução, da menor para a maior',
        'size-large': 'Tamanho do arquivo, do maior para o menor',
        'size-small': 'Tamanho do arquivo, do menor para o maior',
        codec: 'Codec de vídeo, na ordem abaixo',
        'hdr-first': 'HDR e Dolby Vision primeiro',
        'hdr-last': 'HDR e Dolby Vision por último',
        source: 'Fonte, na ordem abaixo',
        'size-per-minute': 'Tamanho por minuto de duração, conforme o ajuste abaixo',
        tier: 'Origem: cópia de disco, Blu-ray, web, DVD e depois TV',
        audio: 'Áudio: sem perdas e Atmos primeiro, depois mais canais',
        edition: 'Edição, na ordem abaixo',
        labels: 'Pontuação das regras de rótulos, a mais alta primeiro',
        cached: 'Em cache no provedor primeiro',
        seeders: 'Mais seeders primeiro',
      },
    },
    versionCodecOrder: {
      label: 'Ordem dos codecs de vídeo',
      help: 'A ordem em que o critério “Codec de vídeo” organiza as versões.',
    },
    versionSourceOrder: {
      label: 'Ordem das fontes',
      help: 'A ordem em que o critério “Fonte” organiza as versões: os complementos e pastas do servidor que fornecem versões de filmes e episódios. Uma fonte adicionada depois fica por último até você movê-la, e os complementos próprios dos usuários vêm depois das fontes do servidor. Isso muda apenas a ordem das versões: descrições, legendas e resultados de pesquisa seguem a ordem de Conteúdo › Fontes.',
      none: 'Nenhuma fonte do servidor fornece versões de filmes ou episódios ainda.',
      dragHandle: (name: string) => `Arrastar ${name}`,
    },
    versionEditionOrder: {
      label: 'Ordem das edições',
      help: 'A ordem em que o critério Edição coloca as versões, conforme a edição que seus rótulos nomeiam. Uma versão cujos rótulos não nomeiam nenhuma conta como a versão de cinema.',
    },
    versionEditions: {
      theatrical: 'Versão de cinema',
      extended: 'Versão estendida',
      directors: 'Versão do diretor',
      imax: 'IMAX',
    },
    versionMbPerMinute: 'Tamanho por minuto desejado (MB)',
    versionMbPerMinuteHelp: (r: RangeText) =>
      `O critério Tamanho por minuto coloca primeiro as versões mais próximas desta quantidade de megabytes por minuto de duração, por exemplo 50 para uma boa codificação 1080p; 0 coloca primeiro a maior. A duração é a da versão depois de analisada, senão a do título. Até ${r.max}; ${r.default} por padrão.`,
    versionCodecs: {
      av1: 'AV1',
      hevc: 'HEVC (H.265)',
      vp9: 'VP9',
      h264: 'H.264 (AVC)',
      vc1: 'VC-1',
      mpeg4: 'MPEG-4 Parte 2 (Xvid, DivX)',
      mpeg2video: 'MPEG-2',
    },
    hideVersionsLarger: 'Ocultar versões maiores que (GB)',
    hideVersionsLargerHelp: (r: RangeText) =>
      `Versões sabidamente maiores não são listadas em lugar nenhum: nem nas páginas dos títulos, nem na reprodução, nem nos downloads. Quando as regras abaixo e esta ocultariam todas as versões de um título, nenhuma é ocultada. 0 não oculta nenhuma pelo tamanho. Até ${r.max} GB; ${r.default} por padrão.`,
    hiddenVersionCodecs: 'Ocultar estes codecs de vídeo',
    hiddenVersionCodecsHelp: 'Versões sabidamente nesses codecs não são listadas em lugar nenhum.',
    hiddenVersionWords: 'Ocultar versões cujos rótulos contêm',
    hiddenVersionWordsHelp: (r: RangeText) =>
      `Uma palavra ou expressão por linha, buscada sem diferenciar maiúsculas e minúsculas no nome, na descrição e no nome do arquivo de uma versão: para complementos que indicam nos rótulos que um arquivo ainda não está pronto para reprodução. Até ${r.max} linhas; nenhuma por padrão.`,
    hiddenReleases: 'Ocultar lançamentos de baixa qualidade',
    hiddenReleasesHelp:
      'Versões cujo nome ou nome do arquivo as marca como um destes tipos não são listadas em lugar nenhum. Uma marca conta como palavra inteira depois das palavras do próprio título, sem diferenciar maiúsculas e minúsculas: um filme chamado Cam não é uma cópia de câmera, nem um arquivo .ts um telesync. Nenhum por padrão.',
    releaseKinds: {
      cam: 'Cópias de câmera (CAM, HDCAM)',
      telesync: 'Telesyncs (TS, HDTS, TELESYNC)',
      telecine: 'Telecines (TC, TELECINE)',
      screener: 'Screeners (SCR, DVDSCR)',
      early: 'Cópias antecipadas (R5, WORKPRINT)',
    },
    versionLabelRules: {
      label: 'Regras de rótulos',
      help: (max: string) =>
        `Cada regra lê o nome, a descrição e o nome do arquivo de uma versão, sem diferenciar maiúsculas e minúsculas: uma palavra encontrada em qualquer lugar, ou uma expressão regular. Uma regra oculta as versões que reconhece, depois das regras de ocultar acima e nunca todas as versões de um título, ou soma sua pontuação, de −100 a 100, à delas. O critério Pontuação das regras de rótulos coloca a mais alta primeiro; sem ele, a pontuação ordena as versões depois dos outros critérios. Até ${max} regras; nenhuma por padrão.`,
      none: 'Nenhuma regra: os rótulos não pontuam.',
      add: 'Adicionar uma regra',
      remove: (position: number) => `Remover a regra ${position}`,
      text: (position: number) => `Palavra ou expressão da regra ${position}`,
      action: (position: number) => `O que a regra ${position} faz`,
      points: (position: number) => `Pontuação da regra ${position}`,
      regex: 'Expressão regular',
      score: 'Somar uma pontuação',
      hide: 'Ocultar',
      wordPlaceholder: 'Palavra',
      regexPlaceholder: 'Expressão regular',
    },
    syncAddonSubtitles: 'Sincronizar legendas dos complementos',
    syncAddonSubtitlesHelp:
      'Ajusta o tempo das legendas dos complementos à versão reproduzida, quando estão adiantadas, atrasadas, ou mais rápidas ou mais lentas que ela. Na primeira reprodução de uma versão, o Polyfin identifica em segundo plano quando há fala: a partir de uma legenda em texto dentro do arquivo, senão de três trechos do áudio, lendo no máximo 300 MB do arquivo de um complemento. As versões torrent ficam de fora, pois seria preciso baixá-las do swarm delas. A partir daí, uma legenda que se encaixa claramente melhor deslocada ou acelerada chega sincronizada, com o nome terminando em “(sincronizada)”.',
    remuxDb: 'Descrever versões pelo RemuxDB',
    remuxDbHelp:
      'Mostra as faixas de áudio, legenda e vídeo de uma versão antes da primeira reprodução, como o RemuxDB as encontrou no mesmo arquivo. Quando os detalhes de um título são abertos, o Polyfin consulta o RemuxDB, um banco de dados da comunidade, pelo identificador IMDb do título e encontra as versões pelos nomes de arquivo. A reprodução continua analisando cada versão.',
    remuxDbUrl: 'Endereço do RemuxDB',
    remuxDbUrlHelp: 'O servidor RemuxDB que o Polyfin consulta.',
    playbackHistoryGroup: 'Histórico de reprodução',
    playbackHistory: 'Manter histórico de reprodução',
    playbackHistoryHelp:
      'Guarda cada vídeo reproduzido, com quem o reproduziu, em qual aplicativo e como, para Sistema › Estatísticas e as estatísticas de cada usuário em Minha conta. Desativado, nada mais é guardado; o que já foi guardado permanece até ficar antigo demais.',
    playbackHistoryDays: 'Dias para manter o histórico de reprodução',
    playbackHistoryDaysHelp: (r: RangeText) =>
      `Reproduções mais antigas são excluídas. A verificação é feita todos os dias. De ${r.min} a ${r.max}, ${r.default} por padrão.`,
    defaultLanguagesGroup: 'Idiomas padrão',
    defaultAudioLanguage: 'Idioma de áudio padrão',
    defaultAudioLanguageHelp:
      'Para os usuários que não escolheram um idioma de áudio no aplicativo, o Polyfin reproduz a faixa de áudio neste idioma quando uma versão tem uma, e coloca primeiro as versões conhecidas neste idioma quando as versões são ordenadas por idioma. A escolha do próprio usuário sempre prevalece, e o aplicativo dele continua a mostrá-la como ele a deixou. Este idioma vem antes da faixa que o arquivo marca como padrão, mesmo para usuários cujo aplicativo reproduz a faixa padrão seja qual for o idioma, uma configuração ativada até que eles a desativem; um arquivo sem ele reproduz a faixa marcada. Nenhum por padrão.',
    defaultSubtitleLanguage: 'Idioma de legendas padrão',
    defaultSubtitleLanguageHelp:
      'Para os usuários que não escolheram um idioma de legendas no aplicativo, o Polyfin mostra legendas neste idioma conforme o modo de legendas de cada um. A escolha do próprio usuário sempre prevalece, e o aplicativo dele continua a mostrá-la como ele a deixou. Nenhum por padrão.',
    noDefaultLanguage: 'Nenhum',
    publicAddress: 'Endereço público',
    publicAddressHelp:
      'O endereço em que as pessoas abrem o Polyfin, como https://media.example.org. Os links nas notificações começam com ele; vazio, as mensagens não têm link. Quando começa com https://, “Redirecionar HTTP para HTTPS”, em Configurações › Segurança, leva à porta dele, ou 443 quando nenhuma é indicada.',
    email: 'E-mail',
    emailHelp:
      'Os destinos de e-mail passam por este servidor SMTP. Eles podem ser adicionados depois que um servidor e um endereço de remetente forem salvos.',
    smtpHost: 'Servidor SMTP',
    smtpHostHelp:
      'O nome do host, como smtp.example.org. Vazio, destinos de e-mail não podem ser adicionados.',
    smtpPort: 'Porta SMTP',
    smtpPortHelp: 'Geralmente 587 com STARTTLS e 465 com TLS desde o início.',
    smtpSecurity: 'Criptografia SMTP',
    smtpSecurityHelp:
      'Como a conexão é criptografada. Com STARTTLS, nada é enviado se o servidor não oferecer suporte. Sem criptografia, a senha só é enviada para esta máquina.',
    smtpSecurities: { starttls: 'STARTTLS', tls: 'TLS desde o início', none: 'Nenhuma' },
    smtpUser: 'Usuário SMTP',
    smtpUserHelp: 'Vazio para enviar sem login.',
    smtpPassword: 'Senha SMTP',
    smtpPasswordHelp:
      'Ela nunca mais é exibida. Ela é criptografada se o servidor tiver uma POLYFIN_SECRET_KEY, e guardada como está caso contrário.',
    smtpFrom: 'Endereço do remetente',
    smtpFromHelp: 'O endereço de onde as mensagens vêm, como polyfin@example.org.',
    smtpFromName: 'Nome do remetente',
    smtpFromNameHelp: 'Exibido com o endereço. Vazio, é usado o nome do servidor.',
    weeklySummary: 'Resumo semanal',
    weeklySummaryHelp:
      'Os destinos que escolheram “Resumo semanal” em seus Eventos o recebem uma vez por semana: os destinos do servidor e dos administradores na semana do servidor, os demais na própria semana. Nada é enviado em uma semana sem nada a relatar. Sistema › Agendamento o envia agora.',
    weeklySummaryDay: 'Enviar o resumo semanal em',
    weeklySummaryDayHelp: (day: string) => `${day} por padrão.`,
    weeklySummaryHour: 'Enviar o resumo semanal às',
    weeklySummaryHourHelp: (hour: string) =>
      `No fuso horário do servidor. A retrospectiva do mês e a retrospectiva do ano também são enviadas neste horário, no dia 1º. ${hour} por padrão.`,
    maxConversions: 'Conversões de vídeo simultâneas',
    maxConversionsHelp: (r: RangeText) =>
      `Converter vídeo é o trabalho mais pesado que o servidor faz. Quando esse número de reproduções estiver com o vídeo sendo convertido (incluindo legendas gravadas na imagem), uma nova reprodução recebe uma versão que não precisa de conversão, ou não é iniciada. Reproduções já em andamento nunca são interrompidas. A TV ao Vivo também mantém seus próprios limites: 4 canais por usuário e 16 para o servidor. 0 significa sem limite. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    maxConversionHeight: 'Qualidade máxima do vídeo convertido',
    maxConversionHeightHelp:
      'O vídeo convertido é reduzido no máximo a esta altura, mantendo suas proporções, para que seja reproduzido bem em uma conexão mais lenta. Arquivos reproduzidos como estão ou apenas reempacotados mantêm sua qualidade. Uma placa de vídeo converte até 4K; o processador vai até 1080p e, quando converte HDR para SDR, até “Qualidade máxima do HDR convertido pelo processador”, em Conversão (transcodificação) › HDR.',
    conversionHeightOriginal: 'Original',
    conversionHeight: (height: number) => `${height}p`,
    convertedDownloads: 'Downloads convertidos',
    convertedDownloadsHelp:
      'Aplicativos que solicitam isso, como o Streamyfin, salvam um título na qualidade escolhida pelo usuário: o Polyfin envia uma cópia menor, feita enquanto o aplicativo faz o download e nunca mantida no servidor. Sem isso, eles salvam o arquivo como está. Cada download conta para “Conversões de vídeo simultâneas” enquanto é convertido e como uma das “Reproduções simultâneas” do usuário. O usuário precisa de “Pode fazer download” e de “Pode converter vídeo (transcodificação)” ou “Pode converter áudio (transcodificação)” quando o vídeo ou o áudio é convertido. Um download interrompido recomeça do início. Desativado por padrão.',
    conversion: {
      description:
        'Quando um aplicativo não consegue reproduzir um arquivo como ele está, o Polyfin o converte com o FFmpeg. Estas configurações definem como, para filmes, séries e TV ao Vivo. Os padrões atendem à maioria dos servidores.',
      groups: {
        general: 'Geral',
        subtitles: 'Legendas em imagem',
        gpu: 'Placa de vídeo',
        video: 'Vídeo',
        hdr: 'HDR',
        interlaced: 'Vídeo entrelaçado',
        audio: 'Áudio',
        performance: 'Desempenho',
      },
      subtitleOcr: 'Transformar legendas em imagem em texto',
      subtitleOcrHelp:
        'Legendas PGS e de DVD (VobSub) são imagens, e muitos aplicativos aceitam apenas texto: para eles, o Polyfin incrusta a faixa no vídeo, o que exige uma conversão. Com esta opção ativada, o Tesseract lê cada faixa em imagem uma vez, em segundo plano, gerando uma cópia em texto listada como mais uma faixa marcada “(OCR)”, que é reproduzida sem conversão. Até a cópia ficar pronta, a faixa é incrustada como antes. A faixa em imagem continua disponível: itálicos, cores e posições se perdem, e fontes estilizadas podem ser lidas incorretamente. “Ao reproduzir” lê as faixas de uma versão na primeira vez que um aplicativo que não consegue exibi-las a reproduz; “Também após rastreamentos da biblioteca” também lê as faixas de novos arquivos locais. Desativado por padrão.',
      subtitleOcrChoices: {
        off: 'Desativado',
        played: 'Ao reproduzir',
        scans: 'Também após rastreamentos da biblioteca',
      },
      subtitleOcrTracks: 'Faixas de legendas em imagem lidas ao mesmo tempo',
      subtitleOcrTracksHelp: (r: RangeText) =>
        `Cada faixa é lida por um processo do Tesseract usando um núcleo do processador. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
      subtitleOcrDownload: 'Baixar automaticamente os dados dos idiomas que faltam',
      subtitleOcrDownloadHelp:
        'Na primeira vez que uma faixa está em um idioma sem dados do Tesseract, o Polyfin baixa o arquivo do idioma dos dados oficiais do Tesseract para a pasta indicada por POLYFIN_TESSDATA_DIR, verifica-o e então lê a faixa. Um download que falha é tentado de novo no mínimo uma hora depois, e Sistema › Integridade diz o motivo. Desativado, Integridade oferece um botão Baixar para cada idioma que falta.',
      hardwareAcceleration: 'Placa de vídeo usada para converter',
      hardwareAccelerationHelp:
        'Uma placa de vídeo (GPU) converte vídeo muito mais rápido que o processador. Cada sistema oferece as suas: NVIDIA e VAAPI no Linux, VideoToolbox no macOS, NVIDIA, Intel e AMD no Windows. Sem uma placa que funcione, o processador faz a conversão. Uma alteração é aplicada ao salvar, sem reiniciar.',
      vaapiDevice: 'Placa de vídeo para VAAPI',
      vaapiDeviceHelp:
        'O nó de renderização em que o VAAPI converte o vídeo, quando várias placas de vídeo poderiam fazê-lo. Por padrão, uma de cada vez, a primeira que funcionar.',
      vaapiDeviceEach: 'Uma de cada vez',
      vaapiDeviceMissing: (path: string) => `${path} (não encontrado)`,
      hardware: {
        auto: 'Automático: a primeira que funcionar, na ordem abaixo',
        nvenc: 'NVIDIA (NVENC)',
        vaapi: 'AMD ou Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
        none: 'Nenhuma: somente o processador',
      },
      detected: 'Detectado neste servidor',
      noGpu: 'Nenhuma placa de vídeo é usada: o processador converte o vídeo.',
      gpu: 'Placa de vídeo',
      gpuNames: {
        cuda: 'NVIDIA',
        vaapi: 'AMD ou Intel (VAAPI)',
        videotoolbox: 'VideoToolbox',
        qsv: 'Intel (QSV)',
        amf: 'AMD (AMF)',
      } as Record<string, string>,
      encoders: 'Codificadores na placa',
      gpuToneMapping: 'HDR para SDR na placa',
      processorToneMappingHint:
        'O HDR é então convertido pelo processador, até “Qualidade máxima do HDR convertido pelo processador”.',
      qualityFactor: 'Aceita um número de qualidade',
      processor: 'Codificadores no processador',
      processorToneMapping: 'HDR para SDR no processador',
      hdrPath: {
        term: 'Títulos HDR',
        gpu: 'Convertidos para SDR na placa',
        gpuUpTo: (height: number) => `Convertidos para SDR na placa, até ${height}p`,
        processor: 'Convertidos para SDR no processador, codificados na placa',
        notTimed: 'A velocidade da placa ainda não foi medida, ou não pôde ser.',
        keepsUp: (gpu: string) => `A placa converte o HDR a ${gpu} a velocidade de reprodução.`,
        processorFaster: (gpu: string, processor: string) =>
          `A placa converte o HDR a ${gpu} a velocidade de reprodução, devagar demais; o processador acompanha, a ${processor}.`,
        lowerHeight: (gpu: string, low: string, processor: string | null) =>
          `A placa converte o HDR para 1080p a ${gpu} a velocidade de reprodução, devagar demais, e para 720p a ${low}${processor ? `; o processador a ${processor}, também devagar demais` : ''}.`,
        noneKeepsUp: (gpu: string, low: string, processor: string | null) =>
          `Nenhum acompanha a reprodução: a placa converte o HDR para 1080p a ${gpu} a velocidade de reprodução e para 720p a ${low}${processor ? `, o processador a ${processor}` : ''}. Os títulos HDR podem pausar enquanto são convertidos.`,
        turnedOff: 'HDR para SDR na placa está desativado nas configurações.',
      },
      ffmpeg: 'FFmpeg',
      ffmpegShipped: 'O que acompanha o Polyfin',
      ffmpegOlderDrivers: 'Para drivers NVIDIA anteriores ao 610',
      ffmpegOlderDownloading:
        'Baixando o FFmpeg para drivers NVIDIA anteriores ao 610, de que o NVENC precisa aqui: enquanto isso, o processador converte o vídeo.',
      ffmpegOlderFailed: (error: string) =>
        `Não foi possível baixar o FFmpeg para drivers NVIDIA anteriores ao 610, de que o NVENC precisa aqui: ${error}`,
      ffmpegOlderUnusable: (error: string) =>
        `O NVENC também não codifica com o FFmpeg para drivers NVIDIA anteriores ao 610: ${error}`,
      yes: 'Sim',
      no: 'Não',
      none: 'Nenhum',
      hardwareDecoding: 'Ler estes formatos na placa de vídeo',
      hardwareDecodingHelp:
        'A própria placa lê (decodifica) estes formatos, o que deixa o processador livre. Desmarque um se os vídeos nesse formato não forem convertidos ou ficarem com aparência errada: o processador passa a lê-lo. Outros formatos são tentados na placa. HEVC 10 bits requer HEVC.',
      hardwareDecodingNoGpu:
        'Nenhuma placa de vídeo é usada, então o processador lê todos os formatos.',
      codecs: {
        h264: 'H.264',
        hevc: 'HEVC',
        hevc_10bit: 'HEVC 10 bits',
        vp9: 'VP9',
        av1: 'AV1',
        mpeg2video: 'MPEG-2',
        vc1: 'VC-1',
      },
      encoderPreset: 'Velocidade de codificação',
      encoderPresetHelp:
        'Mais lento gera uma imagem melhor com o mesmo tamanho, mas exige mais processamento. Se os vídeos convertidos travarem, escolha um mais rápido. Automático mantém a escolha do Polyfin: muito rápido no processador, médio em placas NVIDIA e o padrão da própria placa nas demais.',
      presets: {
        auto: 'Automático',
        veryslow: 'Muito lento (melhor imagem)',
        slower: 'Mais lento',
        slow: 'Lento',
        medium: 'Médio',
        fast: 'Rápido',
        faster: 'Mais rápido',
        veryfast: 'Muito rápido',
        superfast: 'Super-rápido',
        ultrafast: 'Ultrarrápido (trabalho mais leve)',
      },
      h264Quality: 'Qualidade H.264',
      hevcQuality: 'Qualidade HEVC',
      qualityHelp: (r: RangeText) =>
        `Um número menor gera uma imagem melhor e mais dados; a taxa de bits continua definindo o máximo. 0 visa apenas a taxa de bits. O Jellyfin usa 23 para H.264 e 28 para HEVC. 0, ou de ${r.min} a ${r.max}; ${r.default} por padrão.`,
      qualityIgnored:
        'Esta placa de vídeo não aceita um número de qualidade: ela continua visando a taxa de bits.',
      allowHevcEncoding: 'Permitir conversão para HEVC',
      allowHevcEncodingHelp:
        'O HEVC precisa de menos dados que o H.264 para a mesma imagem, mas exige mais processamento para ser gerado. Quando ativado, os aplicativos que listam o HEVC primeiro o recebem. Quando desativado, apenas os aplicativos que não conseguem reproduzir H.264 recebem HEVC.',
      noHevcEncoder: 'O FFmpeg não consegue gerar HEVC neste servidor.',
      adaptiveQuality: 'Várias qualidades ao converter',
      adaptiveQualityHelp:
        'Os vídeos convertidos também oferecem até duas qualidades inferiores, como 720p e 480p abaixo de 1080p. Os aplicativos que conseguem alternar passam para elas quando a conexão fica lenta, em vez de parar para carregar. Uma qualidade que o aplicativo deixa continua sendo convertida por 10 segundos, para que voltar a ela não recomece do zero, e todas contam como uma única conversão. Vídeos copiados, TV ao Vivo e música mantêm uma única qualidade. “Rede local” significa o mesmo que nos PINs de redefinição de senha, através dos proxies conhecidos. Desativado por padrão.',
      adaptiveQualities: { off: 'Desativado', remote: 'Fora da rede local', always: 'Sempre' },
      toneMapping: 'Converter HDR em SDR (tone mapping)',
      toneMappingHelp:
        'Mantém corretos as cores e o brilho dos vídeos HDR em telas que exibem apenas SDR. Quando desativado, os vídeos HDR convertidos ficam desbotados, e os vídeos Dolby Vision sem camada HDR10 não são convertidos.',
      toneMappingUnavailable:
        'Nem a placa de vídeo nem o FFmpeg conseguem fazer isso neste servidor: os vídeos HDR só são convertidos quando esta opção está desativada.',
      toneMappingAlgorithm: 'Método de tone mapping',
      toneMappingAlgorithmHelp:
        'Como as partes claras são reduzidas para SDR. Automático usa BT.2390 em placas NVIDIA e Hable no processador. Placas Intel e o VideoToolbox usam o próprio método e ignoram esta escolha.',
      algorithms: {
        auto: 'Automático',
        bt2390: 'BT.2390 (somente placas NVIDIA)',
        hable: 'Hable',
        reinhard: 'Reinhard',
        mobius: 'Möbius',
        clip: 'Recorte',
        linear: 'Linear',
      },
      gpuToneMappingSetting: 'Fazer tone mapping de HDR na placa de vídeo',
      gpuToneMappingSettingHelp:
        'Placas NVIDIA, placas Intel (via VAAPI no Linux, QSV no Windows) e o VideoToolbox no macOS convertem HDR em SDR por conta própria, até 4K. Desative esta opção se as cores parecerem erradas: o processador passa a fazer isso, com qualidade inferior. As placas Intel só aceitam vídeos HDR10 que trazem as informações da tela de masterização, e o VideoToolbox, HDR10 e HLG; o processador converte os demais, e o Dolby Vision sem camada HDR10 só é convertido em placas NVIDIA. Placas AMD nunca fazem isso: o driver delas no Linux falhou ou travou em todas as formas que o Polyfin tentou, e o filtro AMF do FFmpeg no Windows não faz tone mapping.',
      gpuToneMappingUnavailable:
        'A placa de vídeo deste servidor não consegue fazer isso: o processador converte HDR em SDR.',
      processorToneMappingHeight: 'Qualidade máxima do HDR convertido pelo processador',
      processorToneMappingHeightHelp:
        'Converter HDR em SDR é um trabalho pesado para o processador: cerca de quatro vezes a própria codificação em 1080p. Automático mede este servidor na inicialização e de novo quando ele está tranquilo, e mantém a melhor medição dos últimos 7 dias: 1080p quando ele converte pelo menos uma vez e meia mais rápido que a reprodução do vídeo, senão 720p, que também é usado até a primeira medição terminar. Acima de 1080p só vale quando uma placa de vídeo codifica o vídeo: sozinho, o processador para em 1080p.',
      toneMappingHeightAuto: 'Automático (medido)',
      height4k: '4K',
      measuredHeight: (height: number) => `Medido: ${height}p`,
      upToHeight: (height: number) => `até ${height}p`,
      toneMappingPeak: 'Brilho máximo em nits',
      toneMappingDesat: 'Dessaturação das áreas claras',
      toneMappingPeakHelp: (peak: RangeText, desat: RangeText) =>
        `Somente quando o processador converte HDR em SDR: uma placa de vídeo que faz isso os ignora. O pico substitui o nível mais claro que o vídeo diz atingir, que 0 mantém: 0, ou de ${peak.min} a ${peak.max}; ${peak.default} por padrão. A dessaturação atenua a cor das partes muito claras, 0 nada: de ${desat.min} a ${desat.max}; ${desat.default} por padrão.`,
      processorCannotToneMap:
        'O FFmpeg não consegue fazer tone mapping no processador deste servidor.',
      deinterlaceMethod: 'Método de desentrelaçamento',
      deinterlaceMethodHelp:
        'Transmissões de TV e DVDs costumam ser entrelaçados, o que mostra linhas em forma de pente depois de convertidos. O Yadif é rápido; o Bwdif é um pouco mais nítido.',
      noBwdif: 'O FFmpeg deste servidor não tem Bwdif.',
      deinterlacers: { yadif: 'Yadif', bwdif: 'Bwdif' },
      deinterlaceDoubleRate: 'Dobrar a taxa de quadros',
      deinterlaceDoubleRateHelp:
        'Gera uma imagem a partir de cada meio quadro, para movimentos mais suaves em esportes e programas de TV. Somente para vídeos de até 30 quadros por segundo.',
      downmixAlgorithm: 'Mixagem para estéreo',
      downmixAlgorithmHelp:
        'Como o som surround é mixado para duas caixas de som. Dave750 e Modo noturno mantêm as vozes claras; RFC 7845 e AC-4 seguem padrões.',
      downmixes: {
        None: 'Mixagem própria do FFmpeg',
        Dave750: 'Dave750',
        NightmodeDialogue: 'Modo noturno (vozes mais claras)',
        Rfc7845: 'RFC 7845',
        Ac4: 'AC-4',
      },
      downmixBoost: 'Volume ao mixar para estéreo',
      downmixBoostHelp: (r: RangeText) =>
        `Mixagens em estéreo costumam soar mais baixas: o volume é multiplicado por este número, e 1 não muda nada. De ${r.min} a ${r.max}; ${r.default} por padrão, como no Jellyfin. Acima de 1, um limitador evita que as cenas altas distorçam.`,
      normalizeConvertedAudio: 'Equalizar a intensidade sonora dos vídeos convertidos',
      normalizeConvertedAudioHelp:
        'Leva o som dos filmes, episódios e canais que o servidor converte à mesma intensidade sonora, -16 LUFS, para que títulos baixos toquem mais alto e títulos altos mais baixo, com um limitador depois. Enquanto ativado, o volume ao mixar para estéreo não muda mais o nível. A reprodução direta, o som enviado como está e a música nunca mudam. Desativado por padrão.',
      dynamicRangeCompression: 'Faixa dinâmica do áudio Dolby convertido',
      dynamicRangeCompressionHelp:
        'Como as faixas AC-3 e E-AC-3 (Dolby Digital e Dolby Digital Plus) que o servidor converte aplicam a compressão que trazem, que aumenta os trechos baixos e reduz os altos. “Como codificada” é como o FFmpeg e o Jellyfin as decodificam. A reprodução direta e o som enviado como está ficam a cargo do aplicativo.',
      dynamicRangeCompressions: {
        encoded: 'Como codificada',
        none: 'Nenhuma (faixa completa)',
        night: 'Noite (trechos baixos mais altos)',
      },
      maxAudioChannels: 'Máximo de canais de áudio',
      maxAudioChannelsHelp:
        'O som convertido mantém no máximo este número de canais, mesmo que o aplicativo aceite mais.',
      audioChannels: (channels: number): string =>
        channels === 0
          ? 'Quantos o aplicativo aceitar'
          : channels === 1
            ? 'Mono'
            : channels === 2
              ? 'Estéreo'
              : '5.1',
      audioBitratePerChannel: 'Taxa de bits de áudio por canal em kb/s',
      audioBitratePerChannelHelp: (r: RangeText) =>
        `0, automático, gera as taxas de bits do Jellyfin: 128 kb/s em mono, 384 kb/s em estéreo e 640 kb/s em 5.1, menos com um limite de taxa de bits baixo. 0, ou de ${r.min} a ${r.max}; ${r.default} por padrão.`,
      encodingThreads: 'Threads do processador por conversão',
      encodingThreadsHelp: (r: RangeText) =>
        `Limita o quanto do processador uma conversão usa, para deixar espaço para outras tarefas. De ${r.min} a ${r.max}; 0 deixa o FFmpeg escolher.`,
      aheadSeconds: 'Segundos preparados com antecedência',
      aheadSecondsHelp: (r: RangeText) =>
        `O Polyfin prepara um vídeo no máximo este número de segundos além da parte que o aplicativo pediu e depois aguarda. Mais segundos ajudam com fontes lentas e mantêm a conexão delas ocupada, mas usam mais processamento e espaço em disco quando as pessoas param de assistir cedo. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
      keepConvertedVideo: 'Manter o vídeo convertido quando a faixa de áudio mudar',
      keepConvertedVideoHelp:
        'Converte a imagem e o som separadamente, para que escolher outra faixa de áudio no player prepare apenas o novo som: a imagem já convertida continua sendo reproduzida, e a nova faixa começa mais cedo. A imagem é mantida por 30 segundos depois que um player a interrompe e, enquanto isso, conta como uma conversão.',
      fastStart: 'Iniciar mais rápido as reproduções de fontes remotas',
      fastStartHelp:
        'Quando uma reprodução reempacotada ou convertida do link de um complemento ou de um torrent começa por um segmento longo, como com um quadro-chave a cada 10 segundos, esse segmento é dividido em segmentos de 2 segundos convertidos rapidamente em no máximo 720p: a imagem aparece mais cedo, um pouco menos nítida nesses segundos, e depois a reprodução continua normalmente. Vale para as próximas reproduções.',
    },
    catalogsTitle: 'Catálogos',
    catalogLimit: 'Títulos lidos por catálogo de filmes e séries',
    catalogLimitHelp: (r: RangeText) =>
      `Alguns catálogos são quase infinitos, por isso o Polyfin para de ler um catálogo após esta quantidade de títulos. Um número maior mostra mais títulos, mas as listas carregam mais devagar e o complemento recebe mais solicitações. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    channelLimit: 'Canais lidos por catálogo de TV ao Vivo',
    channelLimitHelp: (r: RangeText) =>
      `O Polyfin para de ler um catálogo de TV ao Vivo após esta quantidade de canais e lê no máximo esta quantidade de programas por dia para o guia. Um número maior mostra mais conteúdo, mas carrega mais devagar e o complemento recebe mais solicitações. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    skipButtons: 'Botões para pular abertura e créditos',
    skipButtonsHelp:
      'Os aplicativos oferecem pular aberturas, recapitulações e créditos, encontrados em bancos de dados da comunidade. Quando desativado, os aplicativos não mostram botões de pular e os bancos de dados não são consultados.',
    publicMetaDbKey: 'Chave do PublicMetaDB',
    publicMetaDbKeyHelp:
      'Opcional. Uma chave da API do PublicMetaDB adiciona o PublicMetaDB como fonte de marcadores para pular.',
    theIntroDbKey: 'Chave do TheIntroDB (opcional)',
    theIntroDbKeyHelp:
      'Aumenta o limite diário do TheIntroDB e inclui seus próprios envios. A leitura funciona sem ela.',
    segmentSources: {
      label: 'Fontes de marcadores para pular',
      help: 'Para cada tipo de trecho (abertura, recapitulação, créditos, prévia), vale a primeira fonte ativada nesta lista que o tiver; as seguintes preenchem as lacunas. Fontes desativadas nunca são consultadas.',
      turnOn: (name: string) => `Consultar ${name}`,
      needsKey: 'Requer uma chave',
    },
    audioIntros: 'Encontrar aberturas e créditos no áudio dos episódios locais',
    audioIntrosHelp:
      'Quando um episódio de uma pasta local é reproduzido sem abertura ou créditos vindos de seus capítulos ou das fontes acima, o Polyfin compara em segundo plano o áudio dos episódios da temporada e atribui a cada um o trecho que compartilham perto do início como abertura, e o que compartilham perto do fim como créditos. Os outros episódios da temporada passam então a ter os seus, e o episódio reproduzido os terá a partir da próxima reprodução. Requer os botões de pular ativados.',
    similarTitles: 'Títulos semelhantes',
    similarTitlesHelp:
      'A página de um título lista títulos parecidos, encontrados nos catálogos dos complementos. Quando desativado, a lista fica vazia e os complementos recebem menos solicitações.',
    generateImages: 'Gerar imagens para coleções sem imagem',
    generateImagesHelp:
      'Uma coleção de um complemento sem pôster, e uma lista inteligente exibida como coleção, mostram os pôsteres de seus primeiros títulos com seu nome, desenhados pelo Polyfin depois que seus títulos são lidos. Usuários sob controle parental ou que bloqueiam gêneros não os veem. Quando desativado, elas não mostram imagem. Bibliotecas configuradas com uma imagem gerada a mantêm.',
    tmdbKey: 'Chave da API do TMDB',
    tmdbKeyHelp:
      'Opcional: o Polyfin não traz nenhuma chave. Uma chave da API ou um token de acesso de leitura de uma conta TMDB traz fotos e biografias das pessoas, elenco e equipe de cada título do TMDB na ordem dos créditos com fotos, páginas de pessoas com cada título das bibliotecas em que aparecem e os títulos pelos quais o TMDB mais as conhece, além das bibliotecas, pôsteres de filmes e séries cujo complemento não fornece nenhum, coleções nos apps do Silo e imagens do TMDB no Editar imagens do jellyfin-web, que o Polyfin repassa. Também pesquisa no TMDB os arquivos de uma pasta local cuja pesquisa falha em todos os complementos de metadados. Sem chave, o TMDB nunca é consultado.',
    waitDigitalRelease: 'Aguardar o lançamento digital',
    waitDigitalReleaseHelp:
      'Um filme dos catálogos dos addons só aparece quando já está disponível em casa: seu primeiro lançamento digital ou físico, segundo o TMDB, ou então 90 dias após a estreia nos cinemas. Até lá, ele fica fora das bibliotecas, das linhas da tela inicial, das buscas, dos títulos semelhantes e das páginas de pessoas, não tem versão e não é reproduzido; as listas inteligentes com uma regra de títulos futuros o mostram, com esse dia. Um filme que o TMDB não conhece, ou lançado há mais de um ano, continua aparecendo. Requer a chave da API do TMDB.',
    mdblistRatingsKey: 'Chave da API do MDBList para avaliações',
    mdblistRatingsKeyHelp:
      'Opcional. Com uma chave de uma conta MDBList, filmes e séries mostram a avaliação do IMDb, a nota da crítica e a nota do público do MDBList, buscadas em segundo plano e mantidas para todos os usuários. As chaves do MDBList dos próprios usuários para acompanhamento nunca são usadas para isso. Sem chave, o MDBList nunca é consultado.',
    criticRatingShows: 'A avaliação da crítica mostra',
    criticRatingShowsHelp:
      'Os aplicativos Jellyfin têm um único campo para a avaliação da crítica, de 0 a 100: ele mostra a nota da crítica ou a nota do público. Na página de um título, o player web mostra as duas, com a avaliação do IMDb.',
    criticRatingChoices: { critics: 'Nota da crítica', audience: 'Nota do público' },
    posterBadges: 'Selos nos pôsteres',
    posterBadgesHelp:
      'Desenha sobre o pôster de um filme ou de uma série a avaliação em estrelas, indicando o IMDb quando é a avaliação do IMDb vinda do MDBList, as notas da crítica e do público enquanto houver uma chave da API do MDBList para avaliações, e numa série um episódio novo ou uma temporada nova dos últimos 30 dias. Todos os apps os mostram, pois fazem parte do pôster, só com ícones e números, para qualquer idioma. Enquanto ativado, o player web não mostra avaliações ao passar o ponteiro. Quando desativado, os apps recebem os pôsteres como são.',
    posterBadgeSize: 'Tamanho dos selos',
    posterBadgeSizeHelp:
      'O tamanho dos selos em relação à largura do pôster. Nos cartões pequenos eles mantêm um tamanho mínimo, e cabem menos deles.',
    posterBadgeSizeChoices: { medium: 'Médio', small: 'Pequeno', large: 'Grande' },
    posterPreview: {
      title: 'Prévia',
      help: 'Títulos das suas bibliotecas como os apps os mostram, no tamanho escolhido, antes de salvar, com os selos ativados ou não.',
      original: 'Como é',
      badged: 'Com selos',
      card: 'Num cartão pequeno',
      another: 'Outro título',
      none: 'Nenhum filme ou série das suas bibliotecas é conhecido ainda: abra primeiro uma biblioteca no player web.',
      nothing: 'Este título não tem avaliação nem episódio novo: o pôster não mostra nenhum selo.',
    },
    posterTemplate: 'Modelo de endereço dos pôsteres',
    posterTemplateHelp:
      'Opcional. O endereço de onde os pôsteres de filmes e séries são baixados no lugar dos pôsteres dos complementos, com {imdb_id}, {tmdb_id}, {type}, movie ou series, e {tmdb_type}, movie ou tv, preenchidos. Um título sem um identificador que o endereço indica, ou cujo pôster não pode ser baixado ali, mantém o do seu complemento. Os pôsteres de pastas locais e os enviados continuam tendo prioridade.',
    lyrics: 'Letras de músicas do LRCLIB',
    lyricsHelp:
      'Os aplicativos mostram as letras das músicas, sincronizadas linha por linha quando o LRCLIB, um banco de dados gratuito de letras, as tem. O Polyfin busca uma música uma única vez, pelo artista, título, álbum e duração, quando ela começa a tocar ou quando seus detalhes ou sua letra são abertos. Quando desativado, as músicas ficam sem letra e o LRCLIB nunca é consultado.',
    evenVolume: 'Equalizar o volume entre as músicas',
    evenVolumeHelp:
      'Os aplicativos aumentam ou diminuem cada música, ou cada álbum, para a mesma intensidade sonora, a partir das tags ReplayGain das músicas locais ou da intensidade medida. As próprias músicas não são alteradas. Quando desativado, os aplicativos não recebem ganho e nada é medido.',
    measureLoudness: 'Medir a intensidade sonora de músicas sem ganho',
    measureLoudnessHelp:
      'O FFmpeg mede a intensidade sonora das músicas sem tag ReplayGain, duas de cada vez na prioridade mais baixa, uma única vez cada: músicas locais após um rastreamento, músicas de complementos após a primeira reprodução. Músicas com mais de 15 minutos e audiolivros nunca são medidos.',
    measureLoudnessChoices: {
      off: 'Desativado',
      local: 'Músicas locais',
      all: 'Músicas locais e de complementos',
    },
    playedPercent: 'Marcar como reproduzido após (%)',
    playedPercentHelp: (r: RangeText) =>
      `Um título é marcado como reproduzido quando a reprodução passa desta parte da sua duração. De ${r.min} a ${r.max}; ${r.default} por padrão, como no Jellyfin.`,
    resumePercent: 'Manter ponto de retomada após (%)',
    resumePercentHelp: (r: RangeText) =>
      `O ponto onde a reprodução parou é mantido, para retomar dali, depois de passar desta parte da duração de um título. Deve ser menor que o limite de reproduzido. De ${r.min} a ${r.max}; ${r.default} por padrão, como no Jellyfin. Um título com menos de 5 minutos é marcado como reproduzido assim que passa deste ponto.`,
    versionListMinutes: 'Manter listas de versões por (minutos)',
    versionListMinutesHelp: (r: RangeText) =>
      `Por quanto tempo o Polyfin usa as versões e legendas que os complementos listam para um título antes de consultá-los novamente. Uma lista mais antiga ainda aparece imediatamente quando o título é aberto de novo, enquanto o Polyfin consulta. Manter as listas por mais tempo envia menos solicitações ao complemento de streams, o que ajuda com provedores que recusam solicitações em excesso, mas novas versões aparecem mais tarde. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    catalogRefreshMinutes: 'Atualizar catálogos após (minutos)',
    catalogRefreshMinutesHelp: (r: RangeText) =>
      `Quanto tempo uma página de catálogo lida de um complemento, incluindo o guia da TV ao Vivo, pode ter antes que o Polyfin a leia novamente. Os aplicativos nunca esperam por isso: uma página mais antiga ainda aparece imediatamente enquanto o Polyfin a lê novamente em segundo plano, e ela é mantida por mais um dia. Um tempo maior envia menos solicitações aos complementos, mas novos títulos aparecem mais tarde. De ${r.min} a ${r.max} (um dia); ${r.default} por padrão.`,
    collectionLibraryApps: 'Aplicativos que mostram bibliotecas de coleções por coleção',
    collectionLibraryAppsHelp:
      'As bibliotecas de coleções são apresentadas aos aplicativos como bibliotecas de conteúdo misto, para que o jellyfin-web e o Streamyfin lhes deem uma linha na tela inicial. Os aplicativos marcados são informados de que elas contêm coleções, como faz a visualização Coleções do Jellyfin: os aplicativos que listam uma biblioteca pelo tipo mostram então suas coleções, e os títulos de uma coleção depois que ela é aberta, em vez dos títulos de todas as suas coleções juntos. O jellyfin-web e o Streamyfin deixam essas bibliotecas fora das linhas da tela inicial, então não os marque. A lista mostra os aplicativos que entraram neste servidor.',
    collectionLibraryAppsNone: 'Nenhum aplicativo entrou neste servidor ainda.',
    localScanHours: 'Rastrear pastas locais a cada (horas)',
    localScanHoursHelp: (r: RangeText) =>
      `Com que frequência cada pasta local é rastreada novamente em busca de arquivos adicionados, alterados ou removidos. As pastas também são rastreadas na inicialização, quando você solicita e quando as pastas monitoradas mudam. 0 desativa o agendamento. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    watchlistCheckHours: 'Procurar versões dos títulos para assistir a cada (horas)',
    watchlistCheckHoursHelp: (r: RangeText) =>
      `Com que frequência cada título não iniciado da playlist “Para assistir” de um usuário é verificado novamente em busca de versões, para as linhas iniciais “Já disponível” e “Ainda aguardando” e a mensagem que avisa o usuário de um título disponível. A cada hora, até 20 títulos de cada usuário são verificados, consultando os complementos de streams dele. 0 desativa as verificações. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    watchLocalFolders: 'Monitorar alterações em pastas e compartilhamentos',
    watchLocalFoldersHelp: {
      container:
        'Rastreia novamente uma pasta do contêiner alguns segundos depois que seus arquivos param de mudar, para que arquivos adicionados, renomeados ou removidos apareçam em menos de um minuto.',
      computer:
        'Rastreia novamente uma pasta do computador onde o Polyfin é executado alguns segundos depois que seus arquivos param de mudar, para que arquivos adicionados, renomeados ou removidos apareçam em menos de um minuto.',
    },
    watchSharesHelp:
      'Um compartilhamento SMB é rastreado novamente alguns segundos depois que seu servidor avisa sobre uma alteração. Pastas WebDAV são listadas novamente a cada 2 minutos, buckets S3, pastas SFTP e remotes do rclone com a frequência que cada pasta pedir, um compartilhamento com muitas pastas em várias rodadas, e rastreados novamente quando uma listagem muda. Sistema › Integridade informa como cada compartilhamento é monitorado, quais pastas ou compartilhamentos não podem ser e por quê.',
    personalAddons: 'Permitir complementos próprios dos usuários',
    personalAddonsHelp:
      'Permite que os usuários adicionem seus próprios complementos Stremio, além dos do servidor, e criem suas próprias listas inteligentes. Quando desativado, os complementos e as listas inteligentes deles são mantidos, mas não usados, e seus aplicativos Jellyfin mostram apenas os complementos do servidor.',
    serverImports:
      'Usuários podem importar o histórico de reprodução de outro servidor ou aplicativo',
    serverImportsHelp:
      'Em Minha conta, cada usuário pode importar seus filmes e episódios reproduzidos, pontos de retomada e favoritos de um servidor Jellyfin, Emby ou Plex, ou da sua conta Stremio ou Nuvio, entrando lá com as próprias credenciais, e seus filmes assistidos de uma exportação do Letterboxd. Quando desativado, essas seções ficam ocultas. Um administrador ainda pode importar para um usuário, em Usuários.',
    importEveryMinutes: 'Importar contas conectadas a cada',
    importEveryMinutesHelp:
      'Com que frequência o Polyfin importa novamente as contas do Stremio e do Nuvio às quais os usuários continuam conectados, e os históricos de reprodução que eles importam de serviços de acompanhamento. Uma alteração se aplica imediatamente: cada próxima importação ocorre esse intervalo após a última. Cada importação lê a conta inteira novamente, então um intervalo curto envia mais solicitações a esses serviços e, no caso do Stremio, cujos termos proíbem a extração automatizada, torna essa zona cinzenta mais acentuada. 6 horas por padrão.',
    shareLinks: 'Permitir links de compartilhamento',
    shareLinksHelp:
      'Usuários com “Pode compartilhar títulos”, na página deles em Usuários, podem dar um filme ou um episódio a alguém sem conta, por meio de um link que expira após 1 hora a 30 dias. O convidado assiste em um navegador, em no máximo 1080p e dentro do grupo de qualidade do usuário, e conta imediatamente entre as reproduções do usuário. Quando desativado, nenhum link pode ser criado e todos os links são recusados, sem serem excluídos. Desativado por padrão.',
    importEveryChoice: (minutes: number) => (minutes < 60 ? `${minutes} min` : `${minutes / 60} h`),
    loginAttempts: 'Bloquear uma conta após este número de senhas incorretas',
    loginAttemptsHelp: (r: RangeText) =>
      `Após este número de senhas incorretas seguidas a partir de um mesmo endereço, esse endereço não consegue entrar na conta por 15 minutos, mesmo com a senha correta. Os outros endereços e os dispositivos que a conta já usou continuam entrando. Um administrador pode desbloquear a conta antes na página Usuários. 0 nunca a bloqueia. 0, ou de ${r.min} a ${r.max}.`,
    twoStepAdministrators: 'Exigir login em duas etapas para administradores',
    twoStepAdministratorsHelp:
      'Os administradores entram neste aplicativo de administração com um código de um aplicativo autenticador após a senha. Quem ainda não configurou faz isso logo após a senha, antes de obter uma sessão. A senha sozinha deixa então de entrar em qualquer aplicativo Jellyfin: eles usam o Quick Connect, aprovado aqui. As sessões e os dispositivos já conectados continuam conectados. Desativado por padrão.',
    inactiveDeviceDays: 'Desconectar dispositivos sem uso há (dias)',
    inactiveDeviceDaysHelp: (r: RangeText) =>
      `Aplicativos Jellyfin sem uso há este número de dias são desconectados e precisam entrar novamente. A verificação ocorre a cada hora. O login nesta página de administração não é afetado. 0 nunca os desconecta. De ${r.min} a ${r.max}.`,
    knownProxies: 'Proxies conhecidos',
    knownProxiesHelp: (r: RangeText) =>
      `Os proxies reversos na frente do Polyfin, um por linha: um endereço IP, uma rede como 172.18.0.0/16 ou um nome de host como o nome de um contêiner em uma rede Docker (traefik), até ${r.max}. Um nome é resolvido a cada minuto e cada endereço para o qual ele resolve é considerado confiável, então liste apenas nomes que a sua própria rede resolve. Uma solicitação vinda de um deles vem do cliente indicado no cabeçalho X-Forwarded-For ou X-Real-IP: é esse endereço que limita as falhas de login, aparece nos dispositivos e indica a rede local. De qualquer outro endereço, X-Forwarded-For e X-Real-IP não indicam nenhum cliente, e uma solicitação que os traga conta como externa à rede local. Deixe vazio quando nada estiver na frente do Polyfin.`,
    provider: {
      title: 'Provedor de identidade',
      intro:
        'As pessoas podem entrar neste aplicativo de administração e no player web com um provedor OpenID Connect, que então pede o próprio login em duas etapas: o Polyfin não pede o código de novo. Os aplicativos Jellyfin que não conseguem abrir o provedor entram com o Quick Connect, aprovado a partir de uma sessão aberta por ele. Registre o Polyfin no provedor como cliente confidencial, ou público sem segredo, com o URI de redirecionamento abaixo.',
      redirectUri: 'URI de redirecionamento',
      redirectUriHelp:
        'O endereço para o qual o provedor devolve os navegadores, montado a partir do endereço público. Registre-o no provedor exatamente assim.',
      noPublicAddress:
        'Defina primeiro o endereço público em Configurações › Notificações: o login começa e termina lá, e o provedor devolve os navegadores para ele.',
      issuer: 'Emissor',
      issuerHelp:
        'O emissor (issuer) do provedor, exatamente como o documento de descoberta o informa, como https://id.example.org ou https://id.example.org/realms/home. O Polyfin lê o /.well-known/openid-configuration dele. É um endereço https://, ou um http:// nesta máquina (localhost), a menos que http:// seja permitido abaixo. Vazio desativa o login.',
      allowHttp: 'Permitir um emissor http://',
      allowHttpHelp:
        'Aceita um emissor, e os endpoints dele, em endereços http:// fora desta máquina. Por http://, as respostas do provedor, entre elas as chaves e os tokens, atravessam a rede sem proteção: ative apenas para um provedor em uma rede de total confiança. Desativado por padrão; ativado pela atualização em um servidor cujo emissor era um endereço assim.',
      name: 'Nome do botão',
      nameHelp:
        'O que os botões de login dizem depois de “Entrar com”. Vazio mostra o nome de host do emissor.',
      clientId: 'ID do cliente',
      clientIdHelp: 'O ID que o provedor deu ao cliente do Polyfin. Vazio desativa o login.',
      clientSecret: 'Segredo do cliente',
      clientSecretHelp:
        'O segredo de um cliente confidencial; deixe vazio para um cliente público. Ele nunca mais é exibido. Ele é criptografado se o servidor tiver uma POLYFIN_SECRET_KEY, e guardado como está caso contrário.',
      userClaim: 'Claim que nomeia o usuário',
      userClaimHelp:
        'O claim do token de ID que dá nome a uma conta criada por Criar contas: preferred_username por padrão, o e-mail verificado quando o claim não é um nome válido. Um nome nunca vincula uma conta existente: ela é vinculada em Minha conta, ou com o e-mail que você informar na página do usuário. Os logins seguintes encontram a conta vinculada, diga o que disser o claim.',
      createAccounts: 'Criar contas',
      createAccountsHelp:
        'Quem não tem nenhuma conta vinculada recebe uma nova, com o nome do claim, senão do e-mail, com as permissões de uma conta nova, que entra apenas pelo provedor. Se uma conta já tem esse nome, nenhuma é criada. Desativado, a pessoa é recusada. Desativado por padrão.',
      adminClaim: 'Claim dos administradores',
      adminClaimHelp:
        'O claim que lista os grupos ou funções de uma pessoa, como groups. Com um valor abaixo, quem o tiver no claim vira administrador ao entrar. O Polyfin pede o scope groups quando o claim é groups e o provedor o oferece.',
      adminValue: 'Valor dos administradores',
      adminValueHelp:
        'O grupo ou função que faz administradores, como polyfin-admins. Sair dele depois não torna um administrador membro de novo: mude isso na página Usuários.',
    },
    https: {
      title: 'HTTPS',
      intro:
        'O Polyfin pode servir HTTPS por conta própria, em uma porta exclusiva, sem um proxy reverso na frente. O HTTP continua funcionando na sua porta aconteça o que acontecer com o HTTPS: uma porta que não pode ser aberta, ou um certificado que não pode ser lido ou renovado, aparece em Sistema › Integridade. As alterações se aplicam imediatamente, sem reinicialização.',
      mode: 'Servir HTTPS',
      modeHelp:
        'Arquivos de certificado: um certificado obtido por outra ferramenta, lido novamente quando muda. Let’s Encrypt: um certificado que o próprio Polyfin obtém e renova, para nomes de host públicos que apontam para este servidor. Desativado por padrão.',
      modes: { off: 'Desativado', files: 'Arquivos de certificado', letsencrypt: 'Let’s Encrypt' },
      port: 'Porta HTTPS',
      portHelp: (r: RangeText) =>
        `A porta TCP em que o HTTPS escuta no contêiner: publique-a, como a 8096 é publicada para HTTP. O usuário do contêiner não pode escutar abaixo de 1024: para acessar o Polyfin na 443, encaminhe a 443 para esta porta no roteador ou nas portas do contêiner, e defina o Endereço público, em Configurações › Notificações, como https:// e o nome do host, sem porta. De ${r.min} a ${r.max}; ${r.default} por padrão, como no Jellyfin.`,
      redirect: 'Redirecionar HTTP para HTTPS',
      redirectHelp:
        'Solicitações da internet que chegam por HTTP recebem um redirecionamento permanente (308) para o mesmo endereço por HTTPS, na porta pela qual a internet acessa o HTTPS: a porta do Endereço público, em Configurações › Notificações, quando ele começa com https://, 443 quando ele não indica nenhuma, caso contrário a porta HTTPS. A rede local, as verificações do Let’s Encrypt e as solicitações que um proxy conhecido recebeu por HTTPS permanecem em HTTP. Só se aplica enquanto o HTTPS estiver sendo servido. Desativado por padrão.',
      certificate: 'Certificado',
      certificateHelp:
        'O caminho no contêiner do arquivo PEM do certificado com sua cadeia, como /certs/fullchain.pem. Ao salvar, verifica-se se ele pode ser lido. O Polyfin o lê novamente até um minuto após uma alteração e mantém o último certificado válido enquanto uma alteração não puder ser lida.',
      privateKey: 'Chave privada',
      privateKeyHelp:
        'O caminho no contêiner da chave privada RSA ou ECDSA do certificado, como arquivo PEM, por exemplo /certs/privkey.pem. Ao salvar, verifica-se se ela pertence ao certificado.',
      hosts: 'Nomes de host',
      hostsHelp: (r: RangeText) =>
        `Os nomes públicos que apontam para este servidor, um por linha, como media.example.org, até ${r.max}. Um único certificado contém todos eles. Nomes que só resolvem na rede local, e curingas, exigem o desafio DNS-01, que o Polyfin não responde: para eles, use arquivos de certificado de outra ferramenta.`,
      email: 'E-mail',
      emailHelp: 'Opcional. O Let’s Encrypt pode escrever para este endereço sobre a conta.',
      terms: 'Aceito os termos de serviço do Let’s Encrypt',
      termsHelp:
        'O Let’s Encrypt só emite certificados depois que seus termos de serviço, em letsencrypt.org/repository, forem aceitos.',
      challenge: 'Desafio',
      challengeHelp:
        'Como o Let’s Encrypt verifica que os nomes apontam para este servidor. HTTP-01: o Polyfin responde na sua porta HTTP, que a porta 80 da internet deve alcançar. TLS-ALPN-01: o Polyfin responde na sua porta HTTPS, que a porta 443 da internet deve alcançar. O certificado, sua chave e a chave da conta são guardados no banco de dados, as chaves criptografadas se o servidor tiver uma POLYFIN_SECRET_KEY, e o certificado é renovado quando resta um terço da sua validade.',
      challenges: {
        'http-01': 'HTTP-01 (porta 80 para a porta HTTP)',
        'tls-alpn-01': 'TLS-ALPN-01 (porta 443 para a porta HTTPS)',
      },
      useAddress: (address: string) => `Usar ${address}`,
      offeredAddress:
        'Os endereços em que o Let’s Encrypt serve HTTPS, em Configurações › Segurança: sem porta quando o roteador encaminha a 443 para a porta HTTPS. “Redirecionar HTTP para HTTPS” leva à porta do endereço escolhido.',
    },
    detailedLog: 'Registro detalhado (para diagnosticar um problema)',
    detailedLogHelp:
      'O Polyfin escreve muito mais no seu registro, imediatamente e sem reinicialização. Desative quando o problema for encontrado.',
    saved: 'Configurações salvas.',
    thumbnailsHelp:
      'Imagens geradas a partir dos próprios títulos, depois que são assistidos. Para gerá-las, o Polyfin lê pequenas partes do arquivo na fonte, em ritmo moderado, quando ninguém está reproduzindo dessa fonte: no máximo 60 solicitações por título, uma a cada 3 segundos, e 120 por hora por fonte, nunca o arquivo inteiro. Uma fonte que pede ao Polyfin para desacelerar não recebe solicitações de imagens por 2 horas. Desativado por padrão.',
    trickplay: 'Miniaturas ao navegar por um título',
    trickplayHelp:
      'Os aplicativos mostram uma pequena imagem do momento para o qual o usuário se move na barra de reprodução. O Polyfin as gera depois que um título é assistido, e para o próximo episódio quando a reprodução é preparada com antecedência. Os arquivos das pastas locais recebem as suas da tarefa “Criar as miniaturas”, toda noite por padrão, e os torrents do que suas reproduções leem. Filmes longos recebem miniaturas mais espaçadas: alguns minutos de intervalo em vez de alguns segundos.',
    trickplayInterval: 'Uma miniatura a cada (segundos, no mínimo)',
    trickplayIntervalHelp: (r: RangeText) =>
      `Com que frequência a barra de reprodução muda de imagem. O Polyfin lê no máximo 60 imagens por título, então um título com mais de cerca de 10 minutos recebe uma imagem por intervalo, com os intervalos distribuídos uniformemente pela duração: cerca de 1 minuto para um episódio de 1 hora, 2 minutos para um filme de 2 horas. De ${r.min} a ${r.max}; ${r.default} por padrão, como no Jellyfin.`,
    trickplayWidth: 'Largura das miniaturas',
    trickplayWidthHelp:
      'Miniaturas mais largas ficam mais nítidas em telas grandes, mas ocupam mais espaço. Alterar isso gera novas miniaturas na próxima vez que um título for reproduzido.',
    pixels: (width: number) => `${width} pixels`,
    chapterImages: 'Imagens de capítulos',
    chapterImagesHelp:
      'Os aplicativos mostram uma imagem para cada capítulo de um título, na sua lista de cenas. O Polyfin usa a imagem lida mais próxima do início de cada capítulo, das mesmas leituras usadas para as miniaturas, depois que o título é assistido.',
    thumbnailStorage: 'Espaço para imagens (GB)',
    thumbnailStorageHelp: (r: RangeText) =>
      `As miniaturas e as imagens de capítulos são guardadas no banco de dados. Acima desse tamanho, as imagens dos títulos assistidos há mais tempo são removidas; elas são geradas novamente se o título for reproduzido de novo. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    cacheSize: 'Espaço em disco para arquivos em leitura (GB)',
    cacheSizeHelp: (r: RangeText) =>
      `Espaço que o Polyfin pode usar para guardar as partes dos arquivos em reprodução, para que avanços, retrocessos e reinícios não as baixem novamente. As partes lidas nos últimos 30 segundos são mantidas mesmo acima desse limite. De ${r.min} a ${r.max} GB; ${r.default} por padrão.`,
    sourceCacheGroup: 'Arquivos em leitura',
    sourceCachePreset: 'Espaço em disco e retenção',
    sourceCachePresetHelp: (free: string) =>
      `Quanto dos arquivos reproduzidos o Polyfin guarda em disco, e por quanto tempo, de uma inicialização para a outra: um título reproduzido de novo, ou retomado após uma reinicialização, é então lido do disco em vez da sua fonte. Uma predefinição define os campos abaixo; alterar um deles a torna Personalizada. ${free}`,
    sourceCacheFree: (free: string) => `${free} livres no disco da pasta de arquivos em leitura.`,
    sourceCachePresetNames: {
      off: 'Desativada',
      small: 'Pequena',
      everyday: 'Dia a dia',
      large: 'Grande',
      custom: 'Personalizada',
    },
    sourceCachePresetChoice: (name: string, size: string, days: number) =>
      days > 0
        ? `${name}: ${size} GB, mantidos por ${days} dias`
        : `${name}: ${size} GB, esvaziada a cada inicialização`,
    sourceCacheDays: 'Manter as partes lidas por (dias)',
    sourceCacheDaysHelp: (r: RangeText) =>
      `Por quanto tempo uma parte de um arquivo é mantida após a última leitura, reinicializações incluídas. 0 não mantém nada após uma reinicialização: cada inicialização esvazia o cache. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    sourceCacheCreditDays: 'Dias a mais por nova reprodução',
    sourceCacheCreditDaysHelp: (r: RangeText) =>
      `Um título reproduzido de novo, 6 horas ou mais após a última reprodução, mantém suas partes esse número de dias a mais para cada reprodução após a primeira, no máximo 8, e elas abrem espaço depois das dos títulos reproduzidos uma vez só. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    preloadGroup: 'Pré-carregamento dos próximos episódios',
    preloadNextEpisodes: 'Pré-carregar os próximos episódios',
    preloadNextEpisodesHelp:
      'Enquanto nada é reproduzido, lê antecipadamente os próximos episódios das séries que cada usuário reproduziu ou começou nos últimos 14 dias, no máximo 5 séries por usuário: a primeira versão que Reproduzir escolheria, seus primeiros 128 MiB e seu final, ou o arquivo inteiro. Para assim que algo começa a ser reproduzido e lê no máximo um quarto do espaço em disco acima a cada 15 minutos. Torrents nunca são pré-carregados.',
    preloadEpisodes: 'Episódios por série',
    preloadEpisodesHelp: (r: RangeText) => `De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    preloadMbps: 'Limite de velocidade (Mbit/s)',
    preloadMbpsHelp: (r: RangeText) =>
      `A velocidade média do pré-carregamento, que deixa o resto da conexão para a casa. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    preloadReserveGb: 'Espaço livre a manter (GB)',
    preloadReserveGbHelp: (r: RangeText) =>
      `O pré-carregamento para antes que o disco da pasta de arquivos em leitura tenha menos do que isso livre. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    preloadWholeFiles: 'Pré-carregar arquivos inteiros',
    preloadWholeFilesHelp:
      'Lê episódios inteiros em vez do início e do final, para um disco grande. A predefinição Grande o ativa; alterá-lo torna a predefinição Personalizada.',
    workFolders: {
      conversionFolder: 'Pasta de conversão',
      conversionFolderHelp:
        'Onde são gravados os segmentos dos arquivos convertidos ou reempacotados durante a reprodução: as gravações mais intensas, para as quais convém um disco rápido ou uma pasta em memória. Precisa de espaço para os segmentos de todas as conversões em andamento.',
      readingFolder: 'Pasta de arquivos em leitura',
      readingFolderHelp:
        'Onde são guardadas as partes dos arquivos dos complementos e as peças dos torrents em reprodução, dentro do espaço em disco acima: muitas vezes vários GB, para os quais convém um disco grande.',
      cacheFolder: 'Pasta de cache',
      cacheFolderHelp:
        'Onde são guardadas as imagens repassadas, até 1 GB, de uma inicialização para a outra, junto com os guias e as legendas em imagem em leitura.',
      where: {
        container:
          'Uma pasta do contêiner do Polyfin, onde está montado um disco ou uma pasta em memória; vazia, o cache do seu volume de dados, mostrado. O Polyfin precisa conseguir gravar nela. Uma pasta nova vale a partir da próxima inicialização do Polyfin; a anterior fica como está.',
        computer:
          'Uma pasta do computador em que o Polyfin roda; vazia, o cache da sua pasta de dados, mostrado. O Polyfin precisa conseguir gravar nela. Uma pasta nova vale a partir da próxima inicialização do Polyfin; a anterior fica como está.',
      },
    },
    recordingsTitle: 'Gravações',
    recordingsFolder: (folder: string) => `As gravações são salvas em ${folder}.`,
    recording: 'Gravar TV ao Vivo',
    recordingHelp:
      'Permite que os usuários agendem gravações de programas e séries da TV ao Vivo, salvas na pasta abaixo.',
    recordingsFolderLabel: 'Pasta de gravações',
    recordingsFolderHelp: {
      container:
        'Uma pasta do contêiner do Polyfin (a mostrada quando vazio), no volume de dados dele. Para manter as gravações em outro disco, monte-o ali, ou em outro lugar e digite o caminho dele aqui. O Polyfin precisa poder gravar nela. Alterá-la não move as gravações já feitas.',
      computer:
        'Uma pasta do computador em que o Polyfin roda (a mostrada quando vazio), na pasta de dados dele. Para manter as gravações em outro disco, digite aqui uma pasta desse disco. O Polyfin precisa poder gravar nela. Alterá-la não move as gravações já feitas.',
    },
    recordingPrePadding: 'Iniciar gravações antes (minutos)',
    recordingPrePaddingHelp: (r: RangeText) =>
      `Quantos minutos antes do programa uma gravação começa. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    recordingPostPadding: 'Continuar gravando após o fim (minutos)',
    recordingPostPaddingHelp: (r: RangeText) =>
      `Quantos minutos após o programa uma gravação continua. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    recordingRetentionDays: 'Manter gravações por (dias)',
    recordingRetentionDaysHelp: (r: RangeText) =>
      `Gravações mais antigas que isso são excluídas. A verificação é feita todos os dias. 0 as mantém para sempre. De ${r.min} a ${r.max}.`,
    recordingCommercials: 'Encontrar comerciais nas gravações',
    recordingCommercialsHelp:
      'Quando uma gravação termina, o Polyfin a lê em segundo plano, uma gravação por vez, em busca dos momentos que são ao mesmo tempo pretos e silenciosos, e considera os trechos curtos entre eles como intervalos comerciais. Os aplicativos então oferecem pulá-los, conforme cada usuário escolheu nas configurações de reprodução do seu aplicativo, enquanto os botões de pular abertura e créditos estiverem ativados. Gravações com mais de 4 horas não são lidas.',
    convertRecordings: 'Converter gravações concluídas para HEVC',
    convertRecordingsHelp:
      'As gravações concluídas são convertidas para HEVC, uma por vez, nos horários abaixo, para ocuparem menos espaço. A imagem mantém o tamanho; o áudio e as legendas são copiados como estão. A conversão usa a “Placa de vídeo usada para converter”, com a “Qualidade HEVC” e o “Método de desentrelaçamento” de Conversão (transcodificação), e conta como uma das “Conversões de vídeo simultâneas”: ela espera enquanto as reproduções as ocupam. Ela só começa se houver espaço livre para uma cópia do tamanho da gravação. A cópia só substitui a gravação se tiver a mesma duração, as mesmas faixas, for decodificada até o fim e for menor; caso contrário, ela é excluída, e a gravação é mantida como está e não é tentada novamente. Uma gravação que alguém está reproduzindo é substituída quando a pessoa para; o estado de reprodução, os pontos de retomada e os comerciais são mantidos. Aplicativos que não reproduzem HEVC recebem a gravação convertida ao reproduzi-la: com “Conversão (transcodificação)” desativada, eles não conseguem reproduzi-la. Desativado por padrão.',
    convertRecordingsBetween: 'Converter entre',
    convertRecordingsAnd: 'e',
    convertRecordingsBetweenHelp: (from: string, until: string) =>
      `No fuso horário do servidor. Uma conversão ainda em andamento no fim é interrompida e recomeça do início na noite seguinte. De ${from} a ${until} por padrão.`,
    convertRecordingsFrom: 'Início das conversões',
    convertRecordingsUntil: 'Fim das conversões',
    convertRecordingsOnProcessor: 'Usar o processador quando não houver placa de vídeo',
    convertRecordingsOnProcessorHelp:
      'Sem uma placa de vídeo que codifique HEVC, as gravações são convertidas no processador com x265, na prioridade mais baixa. É lento e mantém o processador ocupado durante os horários acima. Sem placa de vídeo e com esta opção desativada, nada é convertido. Desativado por padrão.',
    liveTvRefreshHours: 'Atualizar listas e guias da TV ao Vivo a cada (horas)',
    liveTvRefreshHoursHelp: (r: RangeText) =>
      `Com que frequência as listas de canais IPTV e os guias de programação XMLTV são baixados novamente. Um download que falhou é tentado novamente antes: após 5 minutos, 15 minutos e depois a cada hora. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    liveTvBufferMinutes: 'Buffer de pausa e retrocesso por canal (minutos)',
    liveTvBufferMinutesHelp: (r: RangeText) =>
      `Os usuários podem pausar um canal e voltar até o momento em que começaram a assisti-lo, no máximo este número de minutos, no jellyfin-web e nos apps cujo player permite. O buffer fica no disco enquanto alguém assiste ao canal e é apagado alguns minutos depois que o último espectador sai. 0 o desativa. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    liveTvBufferGigabytes: 'Espaço em disco para buffers de pausa (GB)',
    liveTvBufferGigabytesHelp: (r: RangeText) =>
      `Os buffers de todos os canais juntos ficam dentro deste espaço e dentro da metade do espaço livre da pasta de segmentos; os minutos mais antigos saem primeiro. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    backupsFolder: (folder: string) => `Os backups do banco de dados são salvos em ${folder}.`,
    backups: 'Fazer backup do banco de dados',
    backupsHelp:
      'Grava uma cópia do banco de dados na pasta abaixo nos horários que Sistema › Agenda define para a tarefa, e exclui as mais antigas além do número mantido.',
    backupFolderLabel: 'Pasta de backups',
    backupFolderHelp: {
      container:
        'Uma pasta do contêiner do Polyfin (a mostrada quando vazio), no volume de dados dele. Os backups ficam mais seguros em um disco diferente do banco de dados: monte um ali, ou em outro lugar e digite o caminho dele aqui. O Polyfin precisa poder gravar nela.',
      computer:
        'Uma pasta do computador em que o Polyfin roda (a mostrada quando vazio), na pasta de dados dele. Os backups ficam mais seguros em um disco diferente do banco de dados: digite aqui uma pasta de um desses discos. O Polyfin precisa poder gravar nela.',
    },
    backupsKept: 'Backups a manter',
    backupsKeptHelp: (r: RangeText) =>
      `Após cada backup, o Polyfin exclui os backups mais antigos além deste número. Outros arquivos da pasta nunca são alterados. De ${r.min} a ${r.max}; ${r.default} por padrão.`,
    backupPassphrase: 'Frase secreta dos backups',
    backupPassphraseHelp: (min: number) =>
      `Criptografa cada backup enquanto ele é gravado, na pasta e em cada destino, que assim não consegue lê-lo. Pelo menos ${min} caracteres. Ela nunca mais é exibida. Ela é criptografada se o servidor tiver uma POLYFIN_SECRET_KEY, e guardada como está caso contrário.`,
    backupPassphraseNew:
      'Guarde esta frase secreta em outro lugar que não este servidor, como um gerenciador de senhas: uma frase secreta perdida significa backups perdidos. Ninguém consegue restaurá-los sem ela, nem o Polyfin. Confira-a com o olho antes de salvar. Os backups já feitos continuam como estão.',
    backupPassphraseRemoved:
      'Os backups feitos a partir de agora não são criptografados. Os já feitos ainda precisam desta frase secreta para ser restaurados.',
    lastBackup: 'Último backup',
    backupDestinations: 'Destinos',
    backupDestinationsHelp:
      'Cada backup também é enviado para estes lugares, com o mesmo nome de arquivo, depois de gravado na pasta: armazenamento compatível com S3, servidores SFTP ou WebDAV. Um envio que falhou é tentado novamente no próximo backup.',
    webPlayerHelp:
      'O que o player web (jellyfin-web, em /web/) mostra além das próprias páginas. O tema e o script são aplicados na próxima vez que uma página do player web for carregada; o player web mantém a mensagem de login por até um minuto.',
    openWebPlayer: 'Abrir o player web',
    webPlayerDefaults: {
      button: 'Restaurar os padrões',
      help: 'Volta o tema, o CSS e o JavaScript personalizados, a mensagem de login e as opções desta seção aos padrões do Polyfin, depois de listar o que muda.',
      none: 'Cada configuração desta seção está no padrão.',
      title: 'Restaurar os padrões do player web?',
      changes: 'Estas configurações voltam ao padrão:',
      value: (setting: string, value: string) => `${setting}: ${value}`,
      emptied: (setting: string) => `${setting}: esvaziado`,
      kept: 'As linhas da tela inicial, os temas escolhidos nas páginas dos usuários e a cópia guardada no Polyfin continuam. As configurações que cada usuário escolheu no player web também: ele redefine as suas com “Redefinir minhas preferências”, em Minha conta.',
      save: 'Os padrões vão para o formulário: “Salvar” os aplica, “Descartar alterações” mantém as configurações como estavam.',
      confirm: 'Restaurar os padrões',
    },
    webTheme: 'Tema do servidor',
    webThemeHelp:
      'A aparência do player web para os usuários que mantêm a do servidor; cada usuário pode ter a sua, na página dele em Usuários. LumaaGlaass é o tema que acompanha o Polyfin. A aparência do jellyfin-web não tem CSS nem script personalizado, e cada usuário escolhe os temas de exibição dela em Configurações › Exibição. Personalizado usa o seu CSS e o seu JavaScript abaixo, mantidos enquanto outro tema é escolhido.',
    webThemeChoices: {
      lumaaglaass: 'LumaaGlaass',
      none: 'Aparência do jellyfin-web',
      custom: 'Personalizado',
    },
    webThemeReload: 'Depois de uma alteração, recarregue as páginas abertas do player web.',
    webThemeTexts: {
      lumaaglaass:
        'O que o Polyfin serve para LumaaGlaass, mostrado aqui e não editável. Escolha Personalizado, ou “Editar como personalizado”, para escrever o seu.',
      none: 'A aparência do jellyfin-web não serve CSS nem JavaScript personalizado. Escolha Personalizado para escrever o seu.',
    },
    editAsCustom: 'Editar como personalizado',
    editAsCustomTitle: 'Substituir seus textos personalizados?',
    editAsCustomConfirm:
      'Seu CSS e seu JavaScript personalizados são substituídos pelos do LumaaGlaass, e o tema passa a Personalizado. Salvar a página mantém a alteração.',
    themeCopy: 'Manter uma cópia no Polyfin',
    themeCopyHelp: (depth: number, file: string, total: string, files: number) =>
      `Salva as folhas de estilos, scripts, fontes e imagens que os textos personalizados carregam de outro lugar, como um tema em um CDN, na pasta de dados do Polyfin, e faz os textos carregarem esses arquivos do Polyfin: o tema funciona então sem acessar o CDN dele. Segue @import, url() e os endereços que os scripts citam, ${depth} níveis abaixo, só de endereços na internet, até ${file} por arquivo, e ${total} e ${files} arquivos no total.`,
    themeCopySaved: (files: number, size: string, date: string) =>
      `Uma cópia de ${files === 1 ? 'um arquivo' : `${files} arquivos`}, ${size}, salva em ${date}.`,
    themeCopyFiles: 'Arquivos salvos',
    themeCopyUnsaved: (count: number) =>
      count === 1
        ? 'Não foi possível salvar um endereço; ele ainda é carregado de outro lugar:'
        : `Não foi possível salvar ${count} endereços; eles ainda são carregados de outro lugar:`,
    themeCopyMissing: (count: number) =>
      count === 1
        ? 'Falta um arquivo da cópia na pasta de dados do Polyfin, como depois de restaurar um backup em outro sistema. Enquanto isso, os navegadores o carregam do endereço original, o que exige internet. Atualize a cópia para baixá-lo de novo.'
        : `Faltam ${count} arquivos da cópia na pasta de dados do Polyfin, como depois de restaurar um backup em outro sistema. Enquanto isso, os navegadores os carregam dos endereços originais, o que exige internet. Atualize a cópia para baixá-los de novo.`,
    themeCopyOutside: (count: number) =>
      count === 1
        ? 'Os textos personalizados carregam um endereço de outro lugar:'
        : `Os textos personalizados carregam ${count} endereços de outro lugar:`,
    themeCopyStillOutside: (count: number) =>
      count === 1
        ? 'Um endereço adicionado depois da cópia é carregado de outro lugar; atualize a cópia para salvá-lo também:'
        : `${count} endereços adicionados depois da cópia são carregados de outro lugar; atualize a cópia para salvá-los também:`,
    themeCopyNothing: 'Os textos personalizados não carregam nada de outro lugar.',
    themeCopyKeep: 'Manter uma cópia no Polyfin',
    themeCopyUpdate: 'Atualizar a cópia',
    themeCopyRemove: 'Remover a cópia',
    themeCopyRemoveTitle: 'Remover a cópia?',
    themeCopyRemoveConfirm:
      'Os arquivos dela são apagados, e os textos personalizados voltam a carregá-los dos endereços originais.',
    themeCopyKept: 'Cópia salva. Recarregue as páginas abertas do player web daqui a um minuto.',
    themeCopyRemoved:
      'Cópia removida. Recarregue as páginas abertas do player web daqui a um minuto.',
    themeCopyFailed: 'Nenhum arquivo pôde ser salvo, então nenhuma cópia foi feita:',
    themeCopySaveFirst:
      'Salve primeiro suas alterações: a cópia é feita a partir dos textos salvos.',
    themeCopyKinds: {
      stylesheet: 'folha de estilos',
      script: 'script',
      font: 'fonte',
      image: 'imagem',
    },
    themeCopyReasons: {
      private_address: 'em uma rede local, ou redirecionado para ela',
      not_http: 'redirecionado para um endereço que não é http nem https',
      unavailable: 'indisponível',
      timeout: 'demorou demais',
      wrong_type: 'não é um arquivo do tipo com que é carregado',
      too_large: 'maior que o limite de um arquivo',
      total_too_large: 'além do limite da cópia inteira',
      too_many_files: 'além do número de arquivos permitido',
      too_deep: 'citado níveis demais abaixo',
      built_at_run_time:
        'completado por um script quando ele roda, o que nenhuma cópia consegue seguir',
    },
    customCss: 'CSS personalizado',
    customCssHelp:
      'Aplicado a todas as páginas do player web, para todos os usuários, como o CSS personalizado do Jellyfin. Os usuários podem desativá-lo em Configurações › Exibição.',
    customJs: 'JavaScript personalizado',
    customJsHelp:
      'Carregado por todas as páginas do player web, após os scripts dele. Vazio, nada é carregado.',
    customJsWarningTitle: 'Cole apenas código em que você confia',
    customJsWarning:
      'Este script é executado no navegador de todos os usuários que abrem o player web neste servidor, com a conta deles. Ele pode ler o que eles veem e agir por eles.',
    loginDisclaimer: 'Mensagem de login',
    loginDisclaimerHelp:
      'Exibida abaixo do formulário de login do player web. Texto simples, Markdown ou HTML; o player web remove HTML inseguro.',
    addVersionsToOpenPage: 'Adicionar versões à página aberta de um título',
    addVersionsToOpenPageHelp:
      'Adiciona as versões que os complementos encontram ao menu de versões da página de um filme ou episódio enquanto ela está aberta, mantendo a versão escolhida. Quando desativado, uma página aberta antes de qualquer versão ser encontrada ainda lista as primeiras à medida que chegam, e os botões de reprodução dela ainda aguardam uma versão; as demais aparecem quando a página é aberta novamente.',
    versionBadges: 'Selos das versões',
    versionBadgesHelp:
      'Mostra uma fileira de selos para a versão escolhida, sob o menu Versão de um título e nos controles de reprodução: resolução, HDR, codec de vídeo, áudio, edição e idiomas do áudio. Eles vêm da análise da versão assim que o Polyfin tem uma, senão dos rótulos do complemento.',
    posterRatings: 'Mostrar avaliações nos pôsteres',
    posterRatingsHelp:
      'Mostra a avaliação em estrelas de um filme ou de uma série sobre o pôster no player web quando o ponteiro ou o foco chega nele, com as notas da crítica e do público enquanto houver uma chave da API do MDBList para avaliações em Configurações › Conteúdo. Para todos os usuários. Enquanto Selos nos pôsteres estiver ativado em Configurações › Conteúdo, os selos aparecem no lugar.',
    homeRows: 'Linhas da tela inicial',
    homeRowsHelp:
      'Linhas que o player web adiciona à página inicial, no lugar delas, para todos os usuários ou para usuários escolhidos. Cada usuário pode desativar uma linha em Minha conta › Linhas da tela inicial; as seções próprias do player web ficam em Configurações › Início. Cada linha deixa de fora o que o usuário não pode ver: títulos acima do controle parental dele, gêneros bloqueados, títulos ocultos e as bibliotecas ocultas para ele.',
    homeRow: {
      loading: 'Carregando as linhas da tela inicial…',
      empty: 'Nenhuma linha na tela inicial',
      emptyHint: 'A página inicial do player web mostra apenas as próprias seções.',
      add: 'Adicionar uma linha',
      addTitle: 'Adicionar uma linha à tela inicial',
      editTitle: (name: string) => `Editar ${name}`,
      edit: 'Editar',
      delete: 'Excluir',
      deleteTitle: (name: string) => `Excluir ${name}?`,
      deleteBody:
        'A linha sai da página inicial de todos os usuários, e a biblioteca dela sai dos outros aplicativos.',
      deleted: (name: string) => `${name} excluída.`,
      saved: (name: string) => `${name} salva.`,
      create: 'Adicionar',
      creating: 'Adicionando…',
      save: 'Salvar',
      saving: 'Salvando…',
      name: 'Nome',
      nameHelp: 'O título da linha na página inicial.',
      becauseNameHelp:
        'Cada linha recebe esse nome, seguido do título a que se refere: “Porque você assistiu Filme de exemplo”.',
      watchlistNameHelp:
        'O nome dela nesta lista. Cada usuário vê a linha com o nome da própria playlist Para assistir: o padrão no idioma dele, ou o que ele deu.',
      playlistsNameHelp:
        'O nome dela nesta lista e em Minha conta. Na página inicial, cada linha leva o nome da sua playlist.',
      kind: 'Tipo',
      kinds: {
        catalog: 'Um catálogo',
        collection: 'Uma coleção',
        because: 'Porque você assistiu',
        new: 'Novidades nas suas bibliotecas',
        available: 'Já disponível',
        waiting: 'Ainda aguardando',
        trakt: 'Recomendados no Trakt',
        picks: 'Escolhas para você',
        watchlist: 'Para assistir',
        playlists: 'Minhas playlists',
        playlist: 'Playlist',
      },
      kindDetails: {
        catalog: 'A primeira página de um catálogo de complementos',
        collection: 'Os títulos de uma coleção',
        because: 'Títulos como os últimos que cada usuário viu',
        new: 'Títulos adicionados nos últimos 7 dias',
        available: 'Títulos para assistir com uma versão encontrada',
        waiting: 'Títulos para assistir ainda sem versão',
        trakt: 'Para usuários que conectaram o Trakt',
        picks: 'Pelo perfil de gostos de cada usuário',
        watchlist: 'A lista para assistir de cada usuário',
        playlists: 'Uma linha por playlist que cada usuário marcou com ♥',
        playlist: 'Uma playlist que você escolhe',
      },
      kindHelp: {
        catalog:
          'A primeira página de um catálogo dos complementos do servidor, seja uma biblioteca ou não, como um catálogo de tendências. Usuários que não usam os complementos do servidor, ou dos quais a biblioteca dele está oculta, não a veem.',
        collection:
          'Os títulos de uma coleção: uma criada por usuários, uma lista inteligente exibida como coleção ou uma coleção de um complemento.',
        because:
          'Uma linha para cada um dos últimos filmes e séries que o usuário reproduziu, com os títulos semelhantes a ele, como as recomendações de filmes os apresentam. Nenhuma enquanto Títulos semelhantes estiver desativado.',
        new: 'Os títulos que entraram nos catálogos das bibliotecas do usuário nos últimos 7 dias, dos mais recentes aos mais antigos. O Polyfin os conta a partir do momento em que viu cada título pela primeira vez em cada catálogo.',
        available:
          'Os títulos não iniciados da playlist “Para assistir” do usuário para os quais a última verificação encontrou versões, dos últimos encontrados aos primeiros. Uma versão encontrada ainda não foi testada: a reprodução dela ainda pode falhar.',
        waiting:
          'Os títulos não iniciados da playlist “Para assistir” do usuário para os quais a última verificação não encontrou nenhuma versão, ou que ainda não foram lançados, na ordem da playlist. Um título ainda não verificado não está em nenhuma das duas linhas.',
        trakt:
          'Os filmes e séries que o Trakt recomenda ao usuário, lidos com a conexão dele ao Trakt a cada 12 horas, sem os da coleção ou da Watchlist dele no Trakt nem os que ele já assistiu. Só os usuários que conectaram o Trakt em Minha conta › Acompanhamento a veem; na primeira vez, ela aparece assim que o Trakt responde.',
        picks:
          'Os filmes e séries das bibliotecas do usuário, listas inteligentes incluídas, que o perfil de gosto dele coloca primeiro, sem os que ele já reproduziu nem os de um gênero de que ele não gosta. Enquanto o perfil não o conhece o suficiente, os primeiros títulos das bibliotecas, os mais populares primeiro. Cada usuário vê o próprio perfil em Minha conta.',
        watchlist:
          'A playlist Para assistir de cada usuário, na ordem dela, com o nome que ela tem para ele.',
        playlists:
          'Uma linha para cada playlist que o usuário marcou com ♥ e pode ver, em ordem de nome, cada uma com o nome da sua playlist. A Para assistir dele fica de fora enquanto uma linha Para assistir for mostrada a ele.',
        playlist:
          'Uma playlist que você escolhe, na ordem dela. Só recebem a linha os usuários que podem vê-la: o dono, aqueles com quem ela é compartilhada, ou todos quando é pública.',
      },
      defaultNames: {
        because: 'Porque você assistiu',
        new: 'Novidades nas suas bibliotecas',
        available: 'Já disponível',
        waiting: 'Ainda aguardando',
        trakt: 'Recomendados no Trakt',
        picks: 'Escolhas para você',
        watchlist: 'Para assistir',
        playlists: 'Minhas playlists',
      },
      catalog: 'Catálogo',
      noCatalog: 'Os complementos do servidor não têm nenhum catálogo para mostrar.',
      collection: 'Coleção',
      noCollection: 'Ainda não há nenhuma coleção.',
      collectionSources: {
        users: 'Criada por usuários',
        smart: 'Lista inteligente',
        addon: 'Complemento',
      },
      playlist: 'Playlist',
      playlistHelp:
        'Uma playlist privada só aparece para o dono e para aqueles com quem é compartilhada, mesmo quando a linha é mostrada a todos.',
      noPlaylist: 'Ainda não há nenhuma playlist. Os usuários as criam nos apps do Jellyfin.',
      playlistAccess: {
        public: 'Pública',
        shared: 'Compartilhada',
        private: 'Privada',
      },
      choose: 'Escolher…',
      unknownCatalog: 'Um catálogo que não é mais oferecido',
      unknownCollection: 'Uma coleção que não é mais oferecida',
      unknownPlaylist: 'Uma playlist que não é mais oferecida',
      count: 'Linhas',
      countHelp: 'Quantos dos últimos filmes e séries reproduzidos ganham uma linha, de 1 a 10.',
      playlistsCountHelp:
        'Quantas playlists marcadas com ♥ ganham uma linha no máximo, de 1 a 10, as primeiras por nome.',
      place: 'Posição',
      places: {
        top: 'No topo',
        resume: 'Depois de Continuar assistindo',
        nextup: 'Depois de A seguir',
        bottom: 'No final',
      },
      placeHelp:
        'Onde o player web a exibe. Quando a página inicial de um usuário não mostra essa seção, a linha ocupa a posição anterior.',
      shownTo: 'Exibida para',
      everyone: 'Todos os usuários',
      chosenUsers: 'Usuários escolhidos',
      users: 'Usuários',
      noUser: 'Escolha pelo menos um usuário.',
      shownToUsers: (count: number) => (count === 1 ? '1 usuário' : `${count} usuários`),
      rowsCount: (count: number) => (count === 1 ? '1 linha' : `${count} linhas`),
      library: 'Também uma biblioteca em outros aplicativos',
      libraryHelp:
        'Não é possível dar aos outros aplicativos um novo tipo de seção da tela inicial: isso torna a linha também uma biblioteca, sem tipo, que eles listam entre as bibliotecas do usuário, com uma linha dos títulos mais recentes dela na tela inicial.',
      libraryBadge: 'Biblioteca',
      note: 'Nota para os usuários',
      noteHelp: (length: number, max: number) =>
        `Mostrada sob o nome da fileira no player web e na notificação, assinada com o seu nome. ${length}/${max}`,
      notify: 'Avisar os usuários',
      notifyHelp:
        'Uma vez, quando a fileira começa a aparecer para cada um: nos seus próprios destinos de notificação e nos seus apps que aceitam mensagens, agora ou na próxima conexão.',
      leavePlayed: 'Tirar os títulos que eles assistiram',
      leavePlayedHelp:
        'Um título que um usuário começou ou assistiu sai da fileira dele e da sua biblioteca.',
      toldCount: (told: number, users: number) => `Avisados: ${told} de ${users}`,
      seenCount: (seen: number, users: number) => `Vista por ${seen} de ${users}`,
      moveLabel: 'Mover',
      schedule: 'Agenda',
      scheduleHelp:
        'Quando a linha aparece, no fuso horário do servidor. Deixada como está, ela aparece o tempo todo.',
      startDate: 'De',
      endDate: 'Até',
      datesHelp: 'As duas datas estão incluídas; qualquer uma pode ficar vazia.',
      dateOrder: 'A data final não pode vir antes da data inicial.',
      days: 'Dias',
      daysHelp: 'Nenhum escolhido: todos os dias.',
      hours: 'Horários',
      allDay: 'O dia todo',
      someHours: 'Certos horários',
      startHour: 'Das',
      endHour: 'Às',
      hoursHelp:
        'Um fim antes do início passa da meia-noite, e essa noite pertence ao dia em que começa: das 22:00 às 02:00 às sextas termina no sábado às 02:00.',
      libraryDatesOnly:
        'Uma linha que também é uma biblioteca segue apenas as datas dela, para não aparecer e sumir de hora em hora nos outros aplicativos.',
      scheduled: 'Agendada',
      notShownNow: 'Não exibida agora',
      preview: 'Visualizar como…',
      previewTitle: 'Visualizar como um usuário',
      previewUser: 'Usuário',
      previewHelp:
        'As linhas que o player web deste usuário mostra agora na página inicial dele, na posição delas, com o controle parental, os gêneros bloqueados, os títulos ocultos, as bibliotecas ocultas para ele e as linhas que ele desativou. As seções próprias do player web não são mostradas.',
      previewChoose: 'Escolha um usuário para ver as linhas da tela inicial dele.',
      previewLoading: 'Carregando a visualização…',
      previewEmpty: 'Este usuário não vê nenhuma linha da tela inicial agora.',
    },
    codeSize: (used: number, max: number) =>
      `${used} KB de ${max >= 1024 ? `${max / 1024} MB` : `${max} KB`}`,
    codeKeys: 'Tab insere espaços; pressione Escape e depois Tab para sair do campo.',
  },
  settingsPage: {
    searchHint: 'Por nome ou descrição.',
    noMatch: 'Nenhuma configuração corresponde a esta pesquisa.',
    sections: {
      variables: 'Variáveis de ambiente',
    },
    variablesHelp:
      'Somente leitura. Elas são definidas no contêiner (ambiente do Docker, arquivo compose ou modelo do Unraid) e se aplicam quando o Polyfin inicia: altere-as lá e reinicie o contêiner. As variáveis que antes definiam outras opções são copiadas para as configurações uma única vez, na primeira inicialização desta versão, e não são mais lidas: altere essas nas configurações. Os segredos ficam ocultos, e o endereço do banco de dados mostra apenas o host e o nome do banco.',
    value: 'Valor em uso',
    defaultValue: 'Padrão',
    setValue: 'Definido',
    hidden: 'Oculto',
    empty: 'Vazio',
    notRead: 'Não lida pelo Polyfin',
    searchPlaceholder: 'Pesquisar uma configuração',
    results: (count: number) =>
      count === 1 ? '1 configuração encontrada' : `${count} configurações encontradas`,
    noMatchHelp: 'Tente outra palavra, como o nome de uma variável ou de um serviço.',
    variableHint: 'Variável de ambiente',
    ledes: {
      general:
        'O nome do servidor, seu idioma, como os aplicativos entram e o encontram, e a verificação de novas versões.',
      moonfin:
        'O companheiro que os apps do Moonfin procuram, as configurações com que começam e as mensagens aos seus usuários.',
      playback:
        'Como o Polyfin prepara e lê o que reproduz, o que guarda dos arquivos lidos, o histórico de reprodução e os idiomas padrão.',
      versions:
        'Qual versão de um filme ou episódio é reproduzida primeiro e quais versões ficam ocultas.',
      content:
        'Botões para pular a introdução, títulos semelhantes, imagens geradas, avaliações, letras de músicas, volume uniforme entre as músicas e limites de reprodução.',
      catalogs: 'Quanto o Polyfin lê dos catálogos dos complementos, e com que frequência.',
      security:
        'Complementos e importações dos próprios usuários, contas bloqueadas, dispositivos sem uso e proxies reversos.',
      liveTv:
        'Com que frequência as listas de canais e os guias IPTV são baixados novamente, e quanto de cada canal é guardado para pausar e voltar.',
      diagnostics: 'O registro detalhado e as variáveis de ambiente em uso.',
      notifications:
        'Onde o Polyfin avisa, para cada usuário, sobre novos episódios, gravações, reproduções e conexões que param, e sobre problemas de integridade, novos usuários, novas versões e contas bloqueadas, e envia o resumo semanal e as retrospectivas do mês e do ano.',
    },
    groups: {
      skip: 'Pular introdução e créditos',
      titlePages: 'Páginas de títulos',
      images: 'Imagens',
      releases: 'Lançamentos de filmes',
      ratings: 'Avaliações',
      posters: 'Pôsteres',
      music: 'Música',
      thresholds: 'Limites de reprodução',
    },
    leaveTitle: 'Sair sem salvar?',
    leaveBody:
      'As alterações feitas nesta seção ainda não foram salvas. Elas serão perdidas se você sair.',
    leave: 'Sair sem salvar',
    stay: 'Ficar',
    variablesEmpty: 'Nenhuma variável para mostrar',
    variablesEmptyHelp: 'Defina variáveis POLYFIN_ no contêiner e reinicie-o.',
  },
}

export default settings
