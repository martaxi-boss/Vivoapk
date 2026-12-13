# Estado efetivo — 13/12/2026

## Produção instalada

- Fonte instalada: `039d9e31388a29b8d139bc7366ad04f523e2a898`. Árvore nativa `0c00fe83f71ce84d82f511ed91963c03418d7e12`.
- [Pacote ativo](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-039d9e3), ZIP SHA256 `c8099572be9c35d7c46b7cf829bb32c0baf70d3dc40a929e43f07e1f036eb8c9`; binário SHA256 `f1f882844cea1106cf2a2ab7cc9672c42a469abe3de76b291581a6972bcd092c`.
- [Validação integral 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/49108205960), [instalação 19/19 PASS](https://github.com/martaxi-boss/VPS/actions/runs/49113752826), [auditoria independente 22/22 PASS](https://github.com/martaxi-boss/VPS/actions/runs/49114045676), [higienização do pedido concluído](https://github.com/martaxi-boss/VPS/actions/runs/49114148486).
- Processo nativo em `/srv/projects/Vivoapk`, serviço `vivoapk-bridge.service`, schema PostgreSQL `vivoapk_native`, HTTPS `https://serveriptv.duckdns.org`. Binário exato em execução; sem checkout Git, aliases, caminhos/serviços antigos ou staging.
- PostgreSQL: oito migrações preservadas; 2 utilizadores, 4 dispositivos, 214.048 filmes, 77.796 séries, 40.205 canais, 0 programas, iguais antes e depois da instalação. Web local e pública: 30.309 bytes exatos, 13/13 âncoras canónicas. Recuperação imediata [45a83ac](archive/45a83ac/CANDIDATO.json) confirmada por hash.
- Recibos: [manifesto instalado](CANDIDATO.json), [instalação](RECIBO_INSTALACAO.json), [consolidação e auditoria](RECIBO_CONSOLIDACAO.json). [Recuperação](ARQUIVO.md).
- Pedidos de instalação, auditoria e validação concluídos retirados das árvores ativas. Candidato consumido. Login, configuração, esquema SQL e serviços partilhados preservados. Sem nova instalação autorizada. Aceitação física Android: FAIL_REPORTED (ver incidente abaixo); outros clientes: não testados. Os recibos de CI/instalação mantêm o estado histórico NOT_RUN à data da sua emissão.

## Incidente anterior — 45a83ac; aceitação física da nova versão pendente

Em 13/12/2026, 11:26–11:27 UTC, o utilizador reportou carregamento lento/interrupções no Android após a instalação de 45a83ac. Não foi possível confirmar a apresentação das legendas. As aprovações de instalação, integridade e media sintética não certificam desempenho nem aceitação real.

Investigação exclusivamente de leitura: [auditoria dos registos e índices](https://github.com/martaxi-boss/VPS/actions/runs/49104923045) e [metadados técnicos dos ficheiros](https://github.com/martaxi-boss/VPS/actions/runs/49105194972). Os dois índices criados durante o incidente representam um MKV de 5.166,2 s, 832.050.691 bytes, 27 SUBRIP (0 localizadas/27 pendentes), e um MP4 de 3.264,4 s, 2.687.233.758 bytes, 30 MOV_TEXT (10 localizadas/20 pendentes). Nenhuma faixa guardada. Processo ativo, zero reinícios; não há registos de reprodução suficientes para atribuição causal definitiva. Os pedidos de diagnóstico concluídos foram retirados da árvore ativa; [higienização aprovada](https://github.com/martaxi-boss/VPS/actions/runs/49105412034).

O teste aprovado utilizava media de seis segundos e 12 faixas; não representa a concorrência e os limites de leitura dos ficheiros reais. Hipóteses prioritárias: leitura síncrona do índice MP4 antes de PlaybackInfo, prefetch de faixa completa concorrente com vídeo na quota física, e novo Hold na preparação HLS. O MKV também apresentou espera; não atribuir toda a regressão ao MOV_TEXT sem prova. A investigação comparativa b4e981e/45a83ac foi concluída e registada abaixo. A correção incremental foi validada em isolamento; o proprietário autorizou a instalação após a publicação aprovada. A prova comparativa de desempenho usa o mesmo fixture de longa duração, os perfis oficiais, quotas físicas de uma ligação, leituras Range individuais e pedidos concorrentes de vídeo/legendas. A auditoria comparativa mediu as duas versões em runners isolados; o ensaio foi integrado no gate obrigatório de candidatos, sem duplicação de workflow.

### Comparação isolada concluída — 13/12/2026

[Execução 49106685323](https://github.com/martaxi-boss/Vivoapk/actions/runs/49106685323), ambos os jobs concluídos: 12 medições, mesmas fixtures sintéticas longas (MKV 278.566.400 bytes/5.166 s; MP4 282.560.774 bytes/3.264 s), uma ligação física, resposta individual Range, perfil Android oficial, cache fria e repetição. Versões anteriores usadas apenas para medir, não para reinstalar.

| Cenário frio | PlaybackInfo b4e981e/45a83ac (ms) | Pedidos origem b4e981e/45a83ac | Legendas externas 45a83ac (OK/falha) | Primeiros bytes vídeo b4e981e/45a83ac (ms, após PlaybackInfo) |
|---|---:|---:|---:|---:|
| MKV selecionada | 309/446 | 5/5 | 0/0 | 11/8 |
| MP4 desativada | 1628/1801 | 6/287 | 7/3 | 5/21 |
| MP4 selecionada | 1620/1612 | 6/285 | 6/4 | 5/16 |

Todas as respostas de vídeo foram 206 e os primeiros 2 MiB corresponderam ao original; pico de pedidos simultâneos no fornecedor simulado 1. Em MP4 a versão 45a83ac anunciou 10 legendas externas até com legendas desativadas. Pedidos concorrentes terminaram parcialmente no limite de diagnóstico de 35 s; repetição entregou 10/10 em cerca de 9 s, ainda com 72 pedidos. A sobrecarga é reproduzível; o bloqueio integral do leitor físico não foi reproduzido. Não atribuir causalidade exclusiva ao Hold HLS, nem afirmar que a VPS mediu estes tempos: foram runners isolados. A amostra de uma execução não certifica desempenho de produção.

Decisão: correção incremental da integração MOV_TEXT e da concorrência/extração desnecessária, preservando o mecanismo nativo de vídeo, áudio, MKV, autenticação, quotas, catálogo, sessões e melhorias aprovadas. Provar a seleção e troca de legendas reais antes de limitar anúncios externos; não esconder faixas nem fabricar conteúdo. Não reverter o projeto. O ensaio de diagnóstico foi substituído por uma única prova obrigatória de regressão; o novo gate foi aprovado.

As provas sintéticas dos 50.007 títulos, 12 legendas por título, duas faixas de áudio e atualização/recuperação continuam válidas no seu âmbito. A aceitação física formal da nova versão permanece por concluir; a regressão foi observada na versão anterior. Consultar [paridade](PARIDADE_POLYFIN.md).

## Correção incremental instalada — Android 2.7.3

O Android oficial usa Media3 1.8.0 (b7bbc6e2bc3e45ff3ed99884c114c50f03bba5c9). BoxParser reconhece tx3g e DefaultSubtitleParserFactory usa Tx3gParser. TrackSelectionHelper seleciona Embed pela posição original; só reinicia o leitor para Encode, pelo que anunciar apenas a legenda selecionada como externa quebraria a troca das restantes. O relatório upstream Jellyfin Android #2270 confirma a lacuna de MOV_TEXT no cliente, não prova a nossa correção. A adaptação incremental usa Embed apenas no cliente integrado 2.7.3 e layout MP4/TX3G verificável, sem consulta adicional do índice, mantendo conversão externa existente para clientes/layouts não comprovados e WebVTT/TrackEvents. Não força DirectPlay nem altera vídeo/áudio/login/quota. O ensaio anterior enviava SubtitleStreamIndex sem MediaSourceId; a nova prova exige explicitamente o ID e confirma a seleção devolvida, incluindo desativar e mudar para faixa alta. Os tempos anteriores são evidência de carga externa, não certificação da escolha efetiva. Gate de media longo exige vídeo e seek exatos, todas as faixas nativas, zero externos e limites de pedidos/latência no cenário sintético. A instalação foi autorizada e verificada; o ensaio físico posterior não foi aprovado (ver abaixo).

- Gate longo: seis cenários aprovados; MP4 com legendas desligadas passou de 287 para 6 pedidos à origem, com legendas selecionadas de 285 para 6; 30 faixas Embed, zero externas, vídeo e seek exatos, pico de uma ligação. Resultados sintéticos, não aceitação física.

## Aceitação física da versão 039d9e3 — NÃO APROVADA

Em 13/12/2026, 13:24 UTC, o proprietário mostrou o leitor integrado Android em reprodução, com o ícone de legendas riscado mesmo após selecionar uma faixa, e reportou ausência de legendas e atraso de 3–4 segundos no arranque, antes imediato. O formato efetivo, a seleção do grupo Media3 e a causa de cada atraso não foram confirmados. O vídeo reproduz; não há prova de aprovação física. O título da amostra e imagens ficam apenas no chat.

Investigar separadamente o tempo total desde Play até à primeira imagem (pedido PlaybackInfo, análise, índices, origem, preparação/buffer do cliente) e o contrato real de seleção de faixas no cliente oficial. TrackSelectionHelper v2.7.3 seleciona Embed pela posição em currentTracks.groups e External pelo ID estável; o perfil original não anuncia mov_text. A capacidade de descodificação TX3G da Media3 não prova associação do grupo correto. Não atribuir a causa sem medir; não forçar Embed, renumerar indiscriminadamente faixas, reverter a instalação, alterar login, catálogo, áudio, quotas ou criar APK próprio. Preservar todos os testes aprovados e exigir prova de seleção efetiva e latência fim-a-fim antes de nova aceitação. Nenhuma nova instalação autorizada.
