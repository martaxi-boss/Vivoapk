# VivoAPK em produção

A [versão b4759d4](https://github.com/martaxi-boss/Vivoapk/commit/b4759d442aac0d6eefe0743b492ef82c85b49617) entrou em serviço em 2 de janeiro de 2027, às 03h23 UTC. Corrige o idioma da primeira legenda num tipo de MKV no Jellyfin Android 2.7.3 e evita leituras adicionais da origem comercial no arranque. Mantém a base Polyfin 0.101.1, a retoma de filmes e episódios, o login Mega OTT, os limites de ligação e os leitores oficiais.

O [manifesto](CANDIDATO.json), o [recibo de instalação](RECIBO_INSTALACAO.json) e o [resultado consolidado](RECIBO_CONSOLIDACAO.json) identificam o código, o executável e as verificações. A entrega terminou. Falta a aceitação em aparelhos físicos com a origem comercial.

## Versão validada a aguardar instalação

O [pacote 230b537](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-230b537) passou as [32 tarefas de compatibilidade](https://github.com/martaxi-boss/Vivoapk/pull/77/checks) e as [seis tarefas da versão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53296207544). O [recibo](VALIDATED_RELEASE.json) regista o executável e o pacote verificados. A VPS mantém b4759d4 até à instalação confirmada.

O VivoAPK adaptou as melhorias do Polyfin [0.192.0](https://github.com/moodiness/polyfin/pull/2009) e [0.193.0](https://github.com/moodiness/polyfin/pull/2011). A lista começa pelos identificadores, agrupa os títulos que precisa de verificar e consulta o histórico da série atual antes de carregar as fichas. A paginação limita o tamanho pedido ao número de títulos disponíveis. O servidor continua a verificar a conta, o acesso de cada dispositivo, os títulos ocultos e a posição que o utilizador guardou.

Nos ensaios com [b4759d4](https://github.com/martaxi-boss/Vivoapk/actions/runs/53285771265/job/165018748687) e [230b537](https://github.com/martaxi-boss/Vivoapk/actions/runs/53286290091/job/165020399108), o histórico continha 192 episódios de 12 séries. Cada consulta foi repetida 11 vezes, com verificação dos identificadores, da ordem e dos totais. Os 11 testes específicos passaram, incluindo a separação de utilizadores, a mudança de catálogo e a remoção de uma posição.

| Pedido | Consultas SQL antes | Consultas SQL depois | Mediana antes | Mediana depois |
| --- | ---: | ---: | ---: | ---: |
| Um filme num histórico só de episódios | 579 | 1 | 46,64 ms | 0,21 ms |
| Pesquisa sem resultados | 579 | 22 | 68,05 ms | 11,37 ms |
| Episódios 2 a 4 da lista de uma série, sem total | 1 019 | 8 | 59,75 ms | 2,78 ms |
| Mesma página com total | 887 | 8 | 40,48 ms | 3,61 ms |
| Primeiro título sem filtros | 7 | 7 | 2,28 ms | 2,63 ms |
| Página de tamanho zero sem total | 6 | 0 | 2,86 ms | 0,08 ms |

As contagens referem-se às consultas da operação medida em PostgreSQL 16. Os tempos foram obtidos em máquinas diferentes do GitHub Actions com dados sintéticos. Não permitem estimar a latência no aparelho do cliente.

O [primeiro ensaio de duas legendas no iPhone](https://github.com/martaxi-boss/Vivoapk/actions/runs/53286637561/job/165043585752) ultrapassou o tempo de espera com a segunda legenda visível e o vídeo nos 5,86 s. A [repetição com as mesmas amostras](https://github.com/martaxi-boss/Vivoapk/actions/runs/53286637561/job/165047077256) confirmou as duas pistas aos 13 s em TS e fMP4. A causa da paragem inicial ficou por determinar. A comparação local com as amostras de b4759d4 encontrou os mesmos ficheiros de legendas e os mesmos tempos das 250 imagens iniciais. O FFmpeg assinalou uma descontinuidade na transição do vídeo TS aos 10,4 s nas duas revisões.

Os sete perfis Android completaram 21 regressos e mantiveram a orientação do sistema em 20. No [regresso à ficha com o telefone ao alto](https://github.com/martaxi-boss/Vivoapk/actions/runs/53286637561/job/165021487357) houve uma amostra na vertical em dez. O [leitor integrado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53286637561/job/165021487098) voltou a mostrar português em Automático, a 4 Mbps e a 175 kbps com as pistas disponíveis. A 175 kbps continuou sem texto durante a extração pendente. São medições em emuladores e simuladores.

O [ensaio de carga e reprodução](https://github.com/martaxi-boss/Vivoapk/actions/runs/53296207544/job/165051550016) usou dados sintéticos com 163 466 filmes, 65 713 séries e 7 611 entradas em direto. Os seis ensaios de vídeo longo mantiveram reprodução direta, uma ligação de cada vez e os bytes esperados no vídeo e no avanço. A primeira preparação demorou 215 ms no MKV, 1 486 ms no MP4 sem legendas e 1 474 ms no MP4 com legenda. Nas repetições foram 5, 5 e 4 ms. O [ensaio isolado de recuperação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53296207544/job/165060968063) confirmou o arranque, a atualização, o reinício e o regresso à versão anterior.

## Primeira legenda no Android

No [ensaio da versão 64b61e8](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057), a ficha enviava a posição 25, correspondente ao português no ficheiro. O leitor integrado colocava o vídeo PNG antes das legendas e nessa posição mostrava polaco. O [cliente Android](https://github.com/jellyfin/jellyfin-android/blob/9a5f9be6a76da47ca07733b982a12dbd0f75539b/app/src/main/java/org/jellyfin/mobile/player/source/JellyfinMediaSource.kt) dá prioridade à seleção explícita sobre a preferência devolvida pelo servidor.

A [adaptação no início da reprodução](https://github.com/martaxi-boss/Vivoapk/blob/b4759d442aac0d6eefe0743b492ef82c85b49617/third_party/polyfin-core/internal/server/vivoapk-channels-web.js) traduz a posição 25 para 26 quando a ficha usa a ordem física do MKV em causa. Preserva as listas já convertidas, as legendas desligadas e as escolhas dos outros leitores. A [comparação com Polyfin](PARIDADE_POLYFIN.md) descreve as condições.

O [Jellyfin Android 2.7.3 emulado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840594714) reproduziu um MKV sintético com 32 pistas SubRip. O teste lê o idioma em três imagens consecutivas antes de abrir o menu nos casos com índice disponível.

| Qualidade | Estado das pistas | Ao iniciar | Ao desligar | Ao voltar a escolher Português |
| --- | --- | --- | --- | --- |
| Automática, ligação de 2 Mbps | Índice normal | Português | Sem texto | Português |
| 4 Mbps | Índice normal | Português | Sem texto | Português |
| 175 kbps | Pistas localizadas | Português | Sem texto | Português |
| 175 kbps | Extração pendente | Sem medição inicial | Sem texto | Sem texto |

Na conversão a 175 kbps, o leitor depende de uma pista externa utilizável. Se as pistas ainda estiverem em preparação, a escolha pode continuar sem texto. O ensaio confirmou também a troca manual entre português, romeno e polaco no MKV, bem como duas pistas portuguesas, a opção de desligar e inglês no MP4.

## Continuar a ver

Os [testes de retoma e sessão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348256) verificaram filmes e episódios. Uma saída nos primeiros segundos preserva os 20 minutos guardados. Uma posição atrasada não substitui a sessão mais recente. Uma segunda paragem sem posição não dá o título como visto. Recuar de propósito e retirar o título da lista continuam a funcionar. O regresso imediato do vídeo Web à mesma biblioteca repõe o filtro e a página de «Continuar a ver».

A [primeira validação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53199028431) encontrou três falhas ao sair ou substituir um dispositivo que ainda não tinha iniciado a reprodução. O [pedido 70](https://github.com/martaxi-boss/Vivoapk/pull/70) trata a ausência de sessão e testa também a limpeza repetida e o isolamento entre dispositivos.

## Clientes e orientação

As [32 tarefas de compatibilidade](https://github.com/martaxi-boss/Vivoapk/pull/74/checks) passaram com dados sintéticos. Os ensaios incluem Android, Android TV, Web, Windows, macOS, Linux, iPhone e iPad em simulador e [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000870) em Chromium. O ensaio de TV ao vivo recebeu segmentos nos quatro perfis. Os resultados de laboratório não certificam dispositivos físicos ou o débito do fornecedor.

Nos [sete perfis HTTPS do Android](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861), 20 dos 21 regressos mantiveram a orientação do sistema. Nenhuma amostra dos regressos apresentou conteúdo cortado. O Android pode rodar brevemente no primeiro regresso à ficha se o telefone estiver ao alto. Uma mudança brusca no sensor também pode rodar a janela. A página recuperou o enquadramento horizontal nos ensaios.

| Jellyfin Android 2.7.3 no emulador | Reprodução | Regressos sem rotação do sistema | Amostras com conteúdo cortado |
| --- | --- | ---: | ---: |
| [MKV de lado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840595032) | DirectPlay | 3/3 | 0 |
| [MP4 de lado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840595112) | DirectPlay | 3/3 | 0 |
| [MKV com rotação bloqueada](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840594987) | DirectPlay | 3/3 | 0 |
| [MKV ao alto](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840594937) | DirectPlay | 2/3 | 0 |
| [MKV de referência](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840595010) | DirectPlay | 3/3 | 0 |
| [MKV a 175 kbps](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840595039) | Conversão | 3/3 | 0 |
| [MP4 com conversão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840594927) | Conversão | 3/3 | 0 |

## Desempenho e catálogo

A [validação dos vídeos longos](https://github.com/martaxi-boss/Vivoapk/actions/runs/53232239333/job/164847847009) confirmou a reprodução direta, os bytes exatos do vídeo e do avanço e o limite de uma ligação por cenário. O perfil comercial aproveita os dados disponíveis em memória para identificar o vídeo sem abrir ligações adicionais para esse fim. O ensaio mede o tempo de preparação no servidor. A apresentação da primeira imagem também depende da rede e do aparelho.

| Cenário | Pedidos iniciais em [64b61e8](https://github.com/martaxi-boss/Vivoapk/actions/runs/53204402968/job/164758721088) | Pedidos iniciais em b4759d4 | Primeira preparação em b4759d4 | Repetição em b4759d4 |
| --- | ---: | ---: | ---: | ---: |
| MKV com legenda | 3 | 2 | 228 ms | 7 ms |
| MP4 com legendas desativadas | 6 | 4 | 1 626 ms | 7 ms |
| MP4 com legenda | 6 | 4 | 1 642 ms | 5 ms |

A [comparação com 36 medições](https://github.com/martaxi-boss/Vivoapk/actions/runs/53228401835/job/164835406491) também cobriu o MP4 com o índice no início. Na repetição dos três cenários da versão publicada não houve pedidos novos antes da resposta de preparação.

A consulta de pesquisa anterior foi mantida. A [alternativa medida](https://github.com/martaxi-boss/Vivoapk/actions/runs/53195193488) fez uma pesquisa de filmes passar de 149 para 2 778 ms. O [ensaio de referência](https://github.com/martaxi-boss/Vivoapk/actions/runs/53196029088) não justifica uma alteração à pesquisa ou à abertura de temporadas.

## Entrega e recuperação

O [pacote publicado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-b4759d4) passou as [seis tarefas da versão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53232239333) antes da [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53241516828). A [verificação do recibo](https://github.com/martaxi-boss/VPS/actions/runs/53280865960) confirmou os 43 controlos, incluindo a cópia da [versão 64b61e8](archive/64b61e8/CANDIDATO.json), seis amostras sem ligações nem processos auxiliares do leitor e sete minutos sem atividade recente. O instalador repetiu a verificação antes da troca e do reinício exclusivo do VivoAPK. Os ficheiros temporários da entrega foram retirados.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/53280946869) passou os [58 controlos](https://github.com/martaxi-boss/VPS/actions/runs/53281082154) às 09h53 UTC. O binário ativo e os ficheiros Web locais e públicos corresponderam aos aprovados. O catálogo manteve 285 099 filmes, 114 067 séries, 41 580 canais e oito migrações. Não havia erros nas fontes ativas, bloqueios em espera ou ficheiros parciais antigos. O disco tinha 27,01 GB livres. As nove sondagens locais e públicas receberam HTTP 200. O diário do serviço devolveu zero linhas no intervalo consultado.

Os [pedidos concluídos](https://github.com/martaxi-boss/VPS/actions/runs/53281136726) e o [verificador temporário](https://github.com/martaxi-boss/VPS/actions/runs/53281260192) foram retirados. O [histórico da versão anterior](https://github.com/martaxi-boss/Vivoapk/blob/726df1555e280b30f0668182a3dc6dc66fe2e7d6/docs/ESTADO_PRODUCAO.md) conserva os ensaios e as medições de 64b61e8.

## Ensaios anteriores de legendas no Android

O Jellyfin Web pode dividir por oito uma velocidade que o aparelho já indica em megabits por segundo. Se o limite ficar abaixo do débito do filme, a conversão pode deixar o nome da faixa no menu enquanto o ficheiro externo de legendas ainda está incompleto.

O ajuste aplica-se a filmes e episódios no leitor integrado do Android. Só atua quando o limite coincide com esse cálculo e uma medição recente do próprio Jellyfin confirma capacidade. Mantém a margem de 30% sobre o débito medido e respeita a capacidade anunciada pela ligação. A qualidade manual, a poupança de dados, as preferências guardadas e os outros leitores mantêm-se.

| Ensaio com o MKV de 32 faixas | Pedido | Português após seleção no leitor |
| --- | ---: | --- |
| Automático antes da correção | 175 kbps | Ausente |
| Automático com a correção | 2 Mbps | Visível |
| Manual a 4 Mbps | 4 Mbps | Visível |
| Manual a 175 kbps com extração pendente | 175 kbps | Ausente |

O [ensaio inicial](https://github.com/martaxi-boss/Vivoapk/actions/runs/53074179979/job/164348467799) e a [repetição](https://github.com/martaxi-boss/Vivoapk/actions/runs/53078825882/job/164363441226) usaram o Jellyfin 2.7.3 no emulador Android 15 e conteúdo sintético. A medição do modo automático simulou uma ligação anunciada de 2 Mbps. O teste confirmou a marca de Português em três imagens seguidas e o desaparecimento do texto ao desligar as legendas. Também confirmou duas faixas portuguesas, a opção de desligar e Inglês no MP4. A conta temporária usou uma ligação de cada vez.

Uma ligação lenta ou uma conversão obrigatória pode deixar a pista indisponível até existir uma legenda externa completa. Na sessão observada no servidor houve conversão e a extração da faixa estava incompleta. A leitura posterior das preferências não comprova o limite que estava em vigor no momento da reprodução. Fica por comprovar a reprodução do filme original no aparelho físico.

## Compatibilidade e ensaios anteriores em LG webOS e Samsung Tizen

Os [quatro perfis de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157401) apresentaram a legenda portuguesa depois de avançar e mantiveram a emissão em direto. O ensaio usa Chrome e os clientes oficiais. Falta a confirmação em televisores. A LG carrega a página do servidor. Num cliente Samsung que incorpore os ficheiros Web, a nova verificação de texto só estará ativa quando o pacote local incluir o ficheiro atualizado.

A correção da revisão c1c8fc7 mantém-se. Os [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585) passaram a regressão com a nova revisão. As observações seguintes descrevem o diagnóstico e os testes da revisão c1c8fc7.

A [auditoria de leitura](https://github.com/martaxi-boss/VPS/pull/679) encontrou reprodução direta com áudio inglês e uma faixa portuguesa ainda sem texto disponível. EN identifica a língua do áudio. A preferência de idioma guardada não permite reconstituir o pedido de cada sessão anterior. O catálogo tinha oito fichas de pessoas sem retrato associado.

A alteração identifica o áudio e mostra a língua das legendas ao receber texto no leitor compatível. Mantém a faixa escolhida ao carregar em Play e ao avançar. Os cartões sem retrato passam a apresentar o nome e a ação Ver ficha. As páginas de TV em memória deixam de desviar a grelha da página visível.

Nos [ensaios de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624), o comando escolheu Desativado e depois Português antes de iniciar um MKV com som inglês 5.1 e 25 legendas. Os quatro perfis enviaram e receberam o índice 6. O texto visível nas capturas estava em português no início e depois do avanço. A tecla de confirmação abriu a ficha de uma pessoa sem fotografia. As capturas de TV ao vivo, Filmes e Séries da LG e das duas Samsung com extensão diferiram apenas no último algarismo do relógio. A aplicação Samsung de origem conservou a grelha nativa.

- Na LG e na Samsung com extensão em Full HD e UHD, a faixa selecionada ainda estava em preparação. O leitor pediu as falas correspondentes à posição do vídeo, sem depender de um cookie do navegador.
- Na aplicação de origem da Samsung, o ensaio usou uma legenda já preparada. O indicador de legendas junto ao título requer a extensão. O [pacote Tizen do ensaio de b4759d4](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000870/artifacts/18437669038) tem expiração prevista para 9 de janeiro de 2027 às 01h36 UTC. Requer assinatura e instalação locais. O servidor não atualiza o Web incorporado na aplicação Samsung.
- No ensaio separado do MP4 com 30 legendas, o leitor recuperou de dois erros de formato em cada perfil e completou as seis escolhas de legendas.
- A prova usou os clientes oficiais com interfaces de televisão simuladas em Chromium e vídeo de ensaio. A reprodução no equipamento físico com o fornecedor continua pendente.

A [comparação com Polyfin e Jellyfin](PARIDADE_POLYFIN.md) descreve os critérios de entrega. No teste de TV ao vivo o perfil Tizen Full HD demorou cerca de quatro segundos a apresentar movimento. Os perfis webOS e Tizen UHD demoraram cerca de um terço de segundo. Estes valores pertencem ao ensaio simulado.

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
