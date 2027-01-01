# VivoAPK em produção

A [revisão 47b1b29](https://github.com/martaxi-boss/Vivoapk/commit/47b1b29b8e230018a0263c6e3ff60cc6184cb355) está instalada desde 2027-01-01. Mantém as aplicações oficiais do Jellyfin, o ExoPlayer e os perfis de qualidade já usados. A escolha do leitor continua a pertencer ao utilizador.

## Versão validada a aguardar instalação

O [pacote 64b61e8](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-64b61e8) passou a [validação integral](https://github.com/martaxi-boss/Vivoapk/actions/runs/53204402968). O [recibo](VALIDATED_RELEASE.json) identifica a versão exata. A versão instalada continua a ser 47b1b29 até à confirmação da entrega e da auditoria independente.

A [primeira validação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53199028431) impediu a publicação de 0c99ec1. A revisão 64b61e8 corrige a saída quando o aparelho ainda não comunicou uma reprodução e mantém as regras de retoma do Polyfin 0.190.0. Os [testes do pedido de integração](https://github.com/martaxi-boss/Vivoapk/pull/70/checks) usaram dados sintéticos e simuladores. A aplicação oficial pode rodar brevemente ao sair do leitor.

## Apresentação horizontal e reprodução

### O que foi medido

No Android 15 emulado com Jellyfin 2.7.3, o primeiro regresso sai do filme para a ficha. Os outros dois voltam à biblioteca e ao início. Os resultados distinguem a janela do Android do conteúdo que a página roda dentro dela.

| Código e sensor | Sessão | Filme → ficha | Biblioteca e início |
| --- | --- | --- | --- |
| [Instalado, MKV de lado, automático](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712499) | DirectPlay | Horizontal | 2/2 horizontais |
| [Proposta, MKV de lado, automático](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712540) | DirectPlay | Horizontal | 2/2 horizontais |
| [Proposta, MP4 de lado, automático](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712538) | DirectPlay | Horizontal | 2/2 horizontais |
| [Proposta, MKV de lado, bloqueio de rotação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712619) | DirectPlay | Horizontal | 2/2 horizontais |
| [Proposta, MKV ao alto, automático](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712466) | DirectPlay | **90° → 0° → 90°** | 2/2 horizontais |

**Limites.** A versão instalada já passou o regresso de lado com rotação automática. Sem comparação da versão instalada com o bloqueio ligado, esse caso não permite atribuir o resultado à alteração. Nos menus, os dois movimentos graduais fizeram a janela rodar na versão instalada. A proposta evitou ambas as rotações. Com uma mudança instantânea do sensor, a janela ainda rodou nas duas versões, com o conteúdo completo. Não há garantia de horizontal permanente nem aceitação em aparelhos físicos.

**Reprodução.** O início e o progresso usaram DirectPlay nos cinco ensaios integrados acima. Todos respeitaram uma ligação simultânea à origem. O MP4 passou também a verificação de ficheiro e intervalos de bytes. O teto de 2 Mbps do MKV corresponde à rede simulada, sem alteração da preferência real. Os controlos com escolha explícita do leitor Web registaram Transcode em [MP4](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712676) e [MKV a 175 kbps](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712536). A indicação de conversão, por si só, não identifica a pista recodificada.

**Outros clientes.** Passaram as verificações de [legendas e áudio](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157452), [apresentação Web](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157410), [iPhone e iPad em simulador](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157422) e [quatro perfis webOS e Tizen em Chrome](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157401). A regressão com a resposta vazia foi reproduzida no teste de código. Na simulação Samsung Full HD, a primeira resposta aos 29 segundos já trazia a legenda.

O [ensaio integrado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157405/job/164574712270) reproduziu a passagem pela vertical ao fechar os dois formatos com o emulador ao alto. A ficha voltou depois à horizontal. As legendas portuguesas apareceram na seleção automática e a 4 Mbps. O limite manual de 175 kbps com extração pendente continuou sem mostrar a legenda. A preferência de qualidade foi preservada.

A proposta mantém a escolha original de leitor. O [cliente Android](https://github.com/jellyfin/jellyfin-android/blob/v2.7.3/app/src/main/java/org/jellyfin/mobile/player/ui/PlayerFragment.kt#L436-L444) liberta a orientação nativa ao fechar o leitor. A página Android segura pede novamente a horizontal nas mudanças graduais de posição e remove o observador ao sair. Na TV, a primeira resposta vazia já assinalada como pronta depois de avançar ou recuar recebe uma confirmação de texto. O [ensaio de reprodução no computador](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157455) cobre Windows, macOS e Linux.

## Instalação e recuperação

O [pacote](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-47b1b29) passou a [validação integral](https://github.com/martaxi-boss/Vivoapk/actions/runs/53149788174). Nos seis cenários de [reprodução longa](https://github.com/martaxi-boss/Vivoapk/actions/runs/53149788174/job/164586192375), os bytes iniciais e os intervalos pedidos ao avançar coincidiram com a origem. O máximo de ligações simultâneas à origem foi um.

A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53156589480) preservou a revisão e9d3d3d. Antes da troca e do reinício exclusivo do VivoAPK, verificou a ausência de atividade recente, processos auxiliares e ligações em curso. A [verificação independente](https://github.com/martaxi-boss/VPS/actions/runs/53156910921) passou 53 controlos, incluindo o executável ativo, as cópias de recuperação, o catálogo, os serviços e o conteúdo local e público. O [manifesto](CANDIDATO.json), o [recibo](RECIBO_INSTALACAO.json) e a [consolidação](RECIBO_CONSOLIDACAO.json) registam as versões e os resultados.

## Legendas no Android

O Jellyfin Web pode dividir por oito uma velocidade que o aparelho já indica em megabits por segundo. Se o limite ficar abaixo do débito do filme, a conversão pode deixar o nome da faixa no menu enquanto o ficheiro externo de legendas ainda está incompleto.

O ajuste aplica-se a filmes e episódios no leitor integrado do Android. Só atua quando o limite coincide com esse cálculo e uma medição recente do próprio Jellyfin confirma capacidade. Mantém a margem de 30% sobre o débito medido e respeita a capacidade anunciada pela ligação. A qualidade manual, a poupança de dados, as preferências guardadas e os outros leitores mantêm-se.

| Ensaio com o MKV de 32 faixas | Pedido | Texto em português |
| --- | ---: | --- |
| Automático antes da correção | 175 kbps | Ausente |
| Automático com a correção | 2 Mbps | Visível |
| Manual a 4 Mbps | 4 Mbps | Visível |
| Manual a 175 kbps com extração pendente | 175 kbps | Ausente |

O [ensaio inicial](https://github.com/martaxi-boss/Vivoapk/actions/runs/53074179979/job/164348467799) e a [repetição](https://github.com/martaxi-boss/Vivoapk/actions/runs/53078825882/job/164363441226) usaram o Jellyfin 2.7.3 no emulador Android 15 e conteúdo sintético. A medição do modo automático simulou uma ligação anunciada de 2 Mbps. O teste confirmou a marca de Português em três imagens seguidas e o desaparecimento do texto ao desligar as legendas. Também confirmou duas faixas portuguesas, a opção de desligar e Inglês no MP4. A conta temporária usou uma ligação de cada vez.

Uma ligação lenta ou uma conversão obrigatória pode deixar a pista indisponível até existir uma legenda externa completa. Na sessão observada no servidor houve conversão e a extração da faixa estava incompleta. A leitura posterior das preferências não comprova o limite que estava em vigor no momento da reprodução. Fica por comprovar a reprodução do filme original no aparelho físico.

## LG webOS e Samsung Tizen

Os [quatro perfis de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157401) apresentaram a legenda portuguesa depois de avançar e mantiveram a emissão em direto. O ensaio usa Chrome e os clientes oficiais. Falta a confirmação em televisores. A LG carrega a página do servidor. Num cliente Samsung que incorpore os ficheiros Web, a nova verificação de texto só estará ativa quando o pacote local incluir o ficheiro atualizado.

A correção da revisão c1c8fc7 mantém-se. Os [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585) passaram a regressão com a nova revisão. As observações seguintes descrevem o diagnóstico e os testes da revisão c1c8fc7.

A [auditoria de leitura](https://github.com/martaxi-boss/VPS/pull/679) encontrou reprodução direta com áudio inglês e uma faixa portuguesa ainda sem texto disponível. EN identifica a língua do áudio. A preferência de idioma guardada não permite reconstituir o pedido de cada sessão anterior. O catálogo tinha oito fichas de pessoas sem retrato associado.

A alteração identifica o áudio e mostra a língua das legendas ao receber texto no leitor compatível. Mantém a faixa escolhida ao carregar em Play e ao avançar. Os cartões sem retrato passam a apresentar o nome e a ação Ver ficha. As páginas de TV em memória deixam de desviar a grelha da página visível.

Nos [ensaios de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624), o comando escolheu Desativado e depois Português antes de iniciar um MKV com som inglês 5.1 e 25 legendas. Os quatro perfis enviaram e receberam o índice 6. O texto visível nas capturas estava em português no início e depois do avanço. A tecla de confirmação abriu a ficha de uma pessoa sem fotografia. As capturas de TV ao vivo, Filmes e Séries da LG e das duas Samsung com extensão diferiram apenas no último algarismo do relógio. A aplicação Samsung de origem conservou a grelha nativa.

- Na LG e na Samsung com extensão em Full HD e UHD, a faixa selecionada ainda estava em preparação. O leitor pediu as falas correspondentes à posição do vídeo, sem depender de um cookie do navegador.
- Na aplicação de origem da Samsung, o ensaio usou uma legenda já preparada. O indicador de legendas junto ao título requer a extensão. O [pacote Tizen com a extensão](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624/artifacts/18332629357) está previsto ficar disponível até 7 de janeiro de 2027 às 13h45 UTC. Requer assinatura e instalação locais. O servidor não atualiza o Web incorporado na aplicação Samsung.
- No ensaio separado do MP4 com 30 legendas, o leitor recuperou de dois erros de formato em cada perfil e completou as seis escolhas de legendas.
- A prova usou os clientes oficiais com interfaces de televisão simuladas em Chromium e vídeo de ensaio. A reprodução no equipamento físico com o fornecedor continua pendente.

A [comparação com Polyfin e Jellyfin](PARIDADE_POLYFIN.md) descreve os critérios de entrega. No teste de TV ao vivo o perfil Tizen Full HD demorou cerca de quatro segundos a apresentar movimento. Os perfis webOS e Tizen UHD demoraram cerca de um terço de segundo. Estes valores pertencem ao ensaio simulado.

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
