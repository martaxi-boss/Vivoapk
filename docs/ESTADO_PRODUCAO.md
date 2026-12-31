# VivoAPK em produção

A [revisão c1c8fc7](https://github.com/martaxi-boss/Vivoapk/commit/c1c8fc7aa1297abae9497e9f21d59255e02eafa9) está instalada. Na LG, fechar por completo e voltar a abrir a aplicação para receber a correção. «Áudio EN» identifica o som em inglês. Quando o leitor recebe texto em português, aparece «Legendas PT» junto ao título. Na Samsung, a mesma função requer o pacote Tizen com a extensão.

## Verificação do servidor

O [pacote testado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-c1c8fc7) passou a [validação completa](https://github.com/martaxi-boss/Vivoapk/actions/runs/52979260454), com PostgreSQL restrito, FFmpeg, escala, atualização e recuperação isoladas. A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/52984039926) passou 28 verificações. A troca ocorreu sem atividade recente de dispositivos nem ligações ou processos auxiliares do VivoAPK. O processo confirmou as condições imediatamente antes do reinício, guardou o binário 878d666 e reiniciou apenas o VivoAPK.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/52984294995) passou 39 verificações. O processo em memória corresponde ao pacote. Os scripts de menus e de legendas e as regras de estilo coincidem nas respostas local e pública. O [recibo de consolidação](RECIBO_CONSOLIDACAO.json) e o [registo da instalação](RECIBO_INSTALACAO.json) conservam os resultados e a versão de recuperação.

Às 14:45 UTC, todas as fontes ativas tinham sido atualizadas nas últimas 13 horas e indicavam zero erros. Filmes, Séries e TV ao vivo tinham registos disponíveis.

A consulta de leitura confirmou a integridade das associações do catálogo. O PostgreSQL conservou as oito migrações e a aplicação não tinha pedidos em espera por bloqueios. A auditoria confirmou as cópias de recuperação e a remoção dos ficheiros temporários da instalação.

Na amostra das últimas oito horas, o serviço registou 0 erros e 3 avisos. Houve 3 cancelamentos ao listar o catálogo de TV. A contagem não permite determinar o efeito nos clientes.

## LG webOS e Samsung Tizen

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
| MKV com legenda | Inicial | 305 | 294 | 8 | 275 | 1902 |
| MKV com legenda | Repetição | 6 | 4 | 4 | 4 | 13 |
| MP4 sem legenda | Inicial | 1596 | 1492 | 4 | 279 | 1909 |
| MP4 com legenda reativada | Repetição | 6 | 4 | 3 | 5 | 12 |
| MP4 com legenda | Inicial | 1570 | 1493 | 4 | 278 | 1906 |
| MP4 com legenda | Repetição | 5 | 4 | 4 | 5 | 12 |

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
