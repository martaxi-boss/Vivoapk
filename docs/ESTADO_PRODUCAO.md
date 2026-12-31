# VivoAPK em produção

A [revisão fd0862b](https://github.com/martaxi-boss/Vivoapk/commit/fd0862b6b51027b2a356427becfba6de3bca737d) está instalada. Fechar completamente a aplicação e reabri-la para receber a atualização dos menus. Pode manter-se o APK oficial.

## Orientação durante a sessão

A entrada conserva a orientação do aparelho. Com a sessão iniciada, o VivoAPK pede a horizontal ao abrir o Início num ecrã vertical. Quando se sai de um filme, episódio ou canal, o pedido volta a ser feito se o ecrã regressar à vertical. O primeiro «Voltar» deve mostrar a ficha na horizontal, sem ter de passar pelo Início.

A mesma regra aplica-se a clientes compatíveis de qualquer marca que carreguem a extensão do servidor. O menu lateral guarda a escolha **Horizontal automático** no dispositivo. A aplicação liberta a orientação que pediu quando se termina a sessão. O leitor mantém os seus controlos.

No iPhone, manter «Bloquear rotação» ativo nas definições do Jellyfin Mobile para permitir a mudança. O iPad, alguns tablets Android e os navegadores podem recusar o pedido. Os três cartões mantêm as imagens inteiras. Na horizontal ficam na mesma linha. Num ecrã vertical estreito, TV ao vivo fica por cima de Filmes e Séries.

### Testes do regresso

O [ensaio Android](https://github.com/martaxi-boss/Vivoapk/actions/runs/53015871589/job/164156805267) usou a aplicação oficial 2.7.3 no Android 15 emulado com dois logins e ficheiros de ensaio. O formulário apareceu a 1080 × 1920. O Início, Filmes, Séries e o vídeo abriram a 1920 × 1080. Após fechar o leitor de MKV e o de MP4, o teste encontrou a ficha a 1920 × 1080 em três amostras por formato. Ao voltar novamente, encontrou a biblioteca na horizontal.

O [teste de apresentação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53015872211/job/164161774322) mediu as imagens completas em dez combinações de tamanho e perfil de telemóvel e cinco de ecrã vertical em modo computador. O teste de comunicação com o iOS simulou o sistema operativo. A verificação física nos aparelhos com o fornecedor continua pendente.

## Verificação do servidor

O [pacote testado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-fd0862b) passou a [validação completa](https://github.com/martaxi-boss/Vivoapk/actions/runs/53019535219), incluindo PostgreSQL restrito, FFmpeg, escala, atualização e recuperação isolada. A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53023819018) passou 32 verificações. O instalador verificou a inatividade dos dispositivos nos sete minutos anteriores, recolheu seis amostras sem ligações nem processos auxiliares e voltou a verificar a inatividade antes de reiniciar apenas o VivoAPK. Preservou o executável debb9d1 e as contagens do catálogo.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/53024056291) passou 42 verificações às 19h18 UTC. Confirmou que o executável ativo corresponde ao testado, que a cópia de recuperação está disponível e que os ficheiros temporários da entrega já foram retirados. O código de navegação, as legendas Web e a apresentação de TV coincidiram nos acessos local e público. Ver [recibo de consolidação](RECIBO_CONSOLIDACAO.json) e [registo da instalação](RECIBO_INSTALACAO.json).

## LG webOS e Samsung Tizen

A correção da revisão c1c8fc7 mantém-se. Os [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53015872211) passaram a regressão com a nova revisão. As observações seguintes descrevem o diagnóstico e os testes da revisão c1c8fc7.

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
| MKV com legenda | Inicial | 311 | 298 | 9 | 275 | 1899 |
| MKV com legenda | Repetição | 9 | 5 | 4 | 5 | 12 |
| MP4 sem legenda | Inicial | 1682 | 1497 | 5 | 275 | 1905 |
| MP4 com legenda reativada | Repetição | 8 | 5 | 4 | 5 | 12 |
| MP4 com legenda | Inicial | 1690 | 1486 | 4 | 280 | 1909 |
| MP4 com legenda | Repetição | 8 | 4 | 4 | 5 | 12 |

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
