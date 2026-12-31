# VivoAPK em produção

A [revisão ab7b0ae](https://github.com/martaxi-boss/Vivoapk/commit/ab7b0ae08da3e1e94af0c5ab9faf1d2b4a37547a) está instalada. Fechar completamente a aplicação e reabri-la para receber a atualização dos menus. Pode manter-se o APK oficial.

## Apresentação horizontal

O formulário do VivoAPK, o Início, os menus, a ficha e o leitor Web usam a apresentação horizontal. A página pede ao cliente que mantenha a orientação ao navegar e ao fechar o vídeo. Já não há um interruptor no menu para regressar à vertical.

Se a janela permanecer mais alta do que larga, a página usa a altura disponível como largura e orienta o conteúdo inteiro para se poder virar o aparelho. Quando o sistema entrega uma janela horizontal, esse ajuste termina. Os cartões de TV ao vivo, Filmes e Séries mantêm a proporção de 16 por 9 e ficam juntos na mesma linha.

O Jellyfin instalado controla os ecrãs anteriores à ligação ao servidor e o leitor nativo. Ao fechar o leitor integrado, o Android pode mostrar uma breve animação de rotação. A página conserva a disposição horizontal quando volta a ter controlo. No iPhone, a aplicação decide se aceita o pedido de acordo com a preferência de rotação do Jellyfin Mobile. No iPad e nos navegadores que recusam o pedido, aplica-se a adaptação da página.

### O que foi medido

No [Android 15 emulado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802786/job/164232707491), a aplicação oficial 2.7.3 mostrou o formulário, o Início, as bibliotecas e os vídeos de ensaio a 1920 × 1080. Para cada formato, as três amostras da ficha depois de fechar o leitor e a verificação seguinte da biblioteca também deram 1920 × 1080.

O ensaio ativou as animações do sistema a velocidade normal nos dois regressos. O Android apresentou altura igual ou superior à largura em 5 de 37 amostras do sistema. Em 45 medições independentes do documento, a página ocupou os limites da janela e manteve a dimensão maior como largura. O teste não permite excluir uma animação do sistema por cima da aplicação.

| Percurso | Formato | Sistema vertical / total | Página horizontal | Página ajustada à janela vertical | Página estreita | Página fora dos limites |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Leitor para ficha | MKV | 1 / 10 | 11 | 3 | 0 | 0 |
| Ficha para lista | MKV | 1 / 9 | 8 | 1 | 0 | 0 |
| Leitor para ficha | MP4 | 2 / 10 | 9 | 2 | 0 | 0 |
| Ficha para lista | MP4 | 1 / 8 | 9 | 2 | 0 | 0 |

Durante 3,2 segundos por regresso, o emulador leu as dimensões do ecrã. Em paralelo, a página comunicou a classificação da geometria quando esta mudou e a intervalos de pelo menos 240 ms enquanto permaneceu igual. O servidor usado para estas medições só existe no ambiente de ensaio. A contagem da página não representa o número de fotogramas de vídeo.

O [ensaio Web](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585/job/164229608060) mediu dimensões, proporções e pontos de toque dos três cartões em 27 verificações, 14 delas com a janela na vertical. Além disso, confirmou nove regressos a partir de Filmes, Séries e TV ao vivo. O teste abrangeu 1920 × 864 e 800 × 360 nos dois sentidos. Os cartões ficaram dentro dos limites depois de o navegador voltar a medir a barra superior.

O [WebKit no simulador de iPhone](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802786/job/164236461466) e os [navegadores de Windows, macOS e Linux](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802596) usaram uma página de ensaio com a extensão desta revisão. Em cinco etapas de redimensionamento verificaram a altura reservada para a barra, os limites da área de vídeo e a resposta do botão. A verificação da comunicação com o Jellyfin Mobile simulou a resposta do sistema. Continua pendente a confirmação nos aparelhos físicos com o fornecedor.

### Ensaios repetidos

No [primeiro ensaio Android](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802786/job/164229607708), a automatização não encontrou Português na lista de legendas do MKV. Na repetição, o menu permitiu a escolha e a imagem confirmou a língua em três leituras seguidas para cada opção, incluindo as duas faixas portuguesas do MP4.

O [primeiro ensaio Samsung Full HD](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585/job/164229607346) identificou a legenda portuguesa no início, mas excedeu o tempo de espera após o avanço. Na [repetição](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585/job/164231672870), confirmou o texto antes e depois do avanço para os 29 segundos. As duas repetições mantiveram o código e os critérios de aprovação. A causa das falhas iniciais ficou por determinar.

## Verificação do servidor

O [pacote testado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-ab7b0ae) passou a [validação completa](https://github.com/martaxi-boss/Vivoapk/actions/runs/53040169097), incluindo PostgreSQL restrito, FFmpeg, escala, atualização e recuperação isolada. A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53043867420) passou 34 verificações. O instalador verificou a inatividade dos dispositivos nos sete minutos anteriores, recolheu seis amostras sem ligações nem processos auxiliares e voltou a verificar a inatividade antes de reiniciar apenas o VivoAPK. Preservou o executável fd0862b e as contagens do catálogo.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/53044100614) passou 44 verificações às 21h52 UTC. Confirmou que o executável ativo corresponde ao testado, que a cópia de recuperação está disponível e que os ficheiros temporários da entrega já foram retirados. O código de navegação, as legendas Web e a apresentação de TV coincidiram nos acessos local e público. Ver [recibo de consolidação](RECIBO_CONSOLIDACAO.json) e [registo da instalação](RECIBO_INSTALACAO.json).

## LG webOS e Samsung Tizen

A correção da revisão c1c8fc7 mantém-se. Os [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585) passaram a regressão com a nova revisão. As observações seguintes descrevem o diagnóstico e os testes da revisão c1c8fc7.

A [auditoria de leitura](https://github.com/martaxi-boss/VPS/pull/679) encontrou reprodução direta com áudio inglês e uma faixa portuguesa ainda sem texto disponível. EN identifica a língua do áudio. A preferência de idioma guardada não permite reconstituir o pedido de cada sessão anterior. O catálogo tinha oito fichas de pessoas sem retrato associado.

A alteração identifica o áudio e mostra a língua das legendas ao receber texto no leitor compatível. Mantém a faixa escolhida ao carregar em Play e ao avançar. Os cartões sem retrato passam a apresentar o nome e a ação Ver ficha. As páginas de TV em memória deixam de desviar a grelha da página visível.

Nos [ensaios de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624), o comando escolheu Desativado e depois Português antes de iniciar um MKV com som inglês 5.1 e 25 legendas. Os quatro perfis enviaram e receberam o índice 6. O texto visível nas capturas estava em português no início e depois do avanço. A tecla de confirmação abriu a ficha de uma pessoa sem fotografia. As capturas de TV ao vivo, Filmes e Séries da LG e das duas Samsung com extensão diferiram apenas no último algarismo do relógio. A aplicação Samsung de origem conservou a grelha nativa.

- Na LG e na Samsung com extensão em Full HD e UHD, a faixa selecionada ainda estava em preparação. O leitor pediu as falas correspondentes à posição do vídeo, sem depender de um cookie do navegador.
- Na aplicação de origem da Samsung, o ensaio usou uma legenda já preparada. O indicador de legendas junto ao título requer a extensão. O [pacote Tizen com a extensão](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624/artifacts/18332629357) está previsto ficar disponível até 7 de janeiro de 2027 às 13h45 UTC. Requer assinatura e instalação locais. O servidor não atualiza o Web incorporado na aplicação Samsung.
- No ensaio separado do MP4 com 30 legendas, o leitor recuperou de dois erros de formato em cada perfil e completou as seis escolhas de legendas.
- A prova usou os clientes oficiais com interfaces de televisão simuladas em Chromium e vídeo de ensaio. A reprodução no equipamento físico com o fornecedor continua pendente.

A [comparação com Polyfin e Jellyfin](PARIDADE_POLYFIN.md) descreve os critérios de entrega. No teste de TV ao vivo o perfil Tizen Full HD demorou cerca de quatro segundos a apresentar movimento. Os perfis webOS e Tizen UHD demoraram cerca de um terço de segundo. Estes valores pertencem ao ensaio simulado.

## Ficheiro longo e ligação única

Nos seis cenários de regressão do servidor, o perfil Android manteve uma ligação de cada vez à origem e o conteúdo recebido coincidiu com os bytes esperados no início da reprodução e após o avanço. Os tempos estão em milissegundos. Os testes correram em máquinas temporárias diferentes.

| Ficheiro | Acesso | PlaybackInfo anterior | PlaybackInfo atual | Primeiro byte | Primeiro byte ao avançar | Leitura de 16 MiB ao avançar |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| MKV com legenda | Inicial | 298 | 299 | 4 | 280 | 1947 |
| MKV com legenda | Repetição | 5 | 4 | 4 | 4 | 10 |
| MP4 sem legenda | Inicial | 1497 | 1640 | 4 | 282 | 1951 |
| MP4 com legenda reativada | Repetição | 5 | 4 | 9 | 6 | 11 |
| MP4 com legenda | Inicial | 1486 | 1640 | 5 | 283 | 1944 |
| MP4 com legenda | Repetição | 4 | 4 | 4 | 5 | 10 |

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
