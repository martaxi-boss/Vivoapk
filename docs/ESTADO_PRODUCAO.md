# Estado efetivo — 13/12/2026

## Produção instalada

- Fonte instalada: `45a83aca707a16267cb8b24e49359f3dd31bc70b`. Árvore nativa `ebcf3438569fc3419a8dd9dae2f1b868cc38515c`.
- [Pacote ativo](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-45a83ac), ZIP SHA256 `2851516d5e2cfe640f20151c812188b18b52152f5804517382b4e140bba52c49`; binário SHA256 `6124eab3a717bab2c02990cde807d4f2e7f11827095f9e6467dc67ae4b973e59`.
- [Validação integral 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/49098523705), [instalação 19/19 PASS](https://github.com/martaxi-boss/VPS/actions/runs/49102662017), [auditoria independente 21/21 PASS](https://github.com/martaxi-boss/VPS/actions/runs/49102822473).
- Processo nativo em `/srv/projects/Vivoapk`, serviço `vivoapk-bridge.service`, schema PostgreSQL `vivoapk_native`, HTTPS `https://serveriptv.duckdns.org`. Binário exato em execução; sem checkout Git, aliases, caminhos/serviços antigos ou staging.
- PostgreSQL: oito migrações preservadas; utilizadores, dispositivos e contagens de catálogo iguais durante a atualização. Web local e pública: 30.309 bytes exatos, 13/13 âncoras canónicas. Recuperação imediata [b4e981e](archive/b4e981e/CANDIDATO.json) confirmada por hash.
- Recibos: [manifesto instalado](CANDIDATO.json), [instalação](RECIBO_INSTALACAO.json), [consolidação e auditoria](RECIBO_CONSOLIDACAO.json). [Recuperação](ARQUIVO.md).
- Pedido de instalação e auditoria retirados da árvore ativa da VPS. O candidato 45a83ac foi consumido; o candidato incremental 039d9e3 tem recibo separado, aprovado e não instalado. Login, configuração, esquema SQL e serviços partilhados preservados.

## Aceitação física NÃO APROVADA — streaming degradado

Em 13/12/2026, 11:26–11:27 UTC, o utilizador reportou carregamento lento/interrupções no Android após a instalação de 45a83ac. Não foi possível confirmar a apresentação das legendas. As aprovações de instalação, integridade e media sintética não certificam desempenho nem aceitação real.

Investigação exclusivamente de leitura: [auditoria dos registos e índices](https://github.com/martaxi-boss/VPS/actions/runs/49104923045) e [metadados técnicos dos ficheiros](https://github.com/martaxi-boss/VPS/actions/runs/49105194972). Os dois índices criados durante o incidente representam um MKV de 5.166,2 s, 832.050.691 bytes, 27 SUBRIP (0 localizadas/27 pendentes), e um MP4 de 3.264,4 s, 2.687.233.758 bytes, 30 MOV_TEXT (10 localizadas/20 pendentes). Nenhuma faixa guardada. Processo ativo, zero reinícios; não há registos de reprodução suficientes para atribuição causal definitiva. Os pedidos de diagnóstico concluídos foram retirados da árvore ativa; [higienização aprovada](https://github.com/martaxi-boss/VPS/actions/runs/49105412034).

O teste aprovado utilizava media de seis segundos e 12 faixas; não representa a concorrência e os limites de leitura dos ficheiros reais. Hipóteses prioritárias: leitura síncrona do índice MP4 antes de PlaybackInfo, prefetch de faixa completa concorrente com vídeo na quota física, e novo Hold na preparação HLS. O MKV também apresentou espera; não atribuir toda a regressão ao MOV_TEXT sem prova. A investigação comparativa b4e981e/45a83ac foi concluída e registada abaixo. A correção incremental foi validada em isolamento; o proprietário autorizou a instalação após a publicação aprovada. A prova comparativa de desempenho usa o mesmo fixture de longa duração, os perfis oficiais, quotas físicas de uma ligação, leituras Range individuais e pedidos concorrentes de vídeo/legendas. A auditoria comparativa mediu as duas versões em runners isolados; o ensaio foi integrado no gate obrigatório de candidatos, sem duplicação de workflow.

### Comparação isolada concluída — 13/12/2026

[Execução 49106685323](https://github.com/martaxi-boss/Vivoapk/actions/runs/49106685323), ambos os jobs concluídos: 12 medições, mesmas fixtures sintéticas longas (MKV 278.566.400 bytes/5.166 s; MP4 282.560.774 bytes/3.264 s), uma ligação física, resposta individual Range, perfil Android oficial, cache fria e repetição. Versões anteriores usadas apenas para medir, não para reinstalar.

| Cenário frio | PlaybackInfo anterior/atual (ms) | Pedidos origem anterior/atual | Legendas externas atual (OK/falha) | Primeiros bytes vídeo anterior/atual (ms, após PlaybackInfo) |
|---|---:|---:|---:|---:|
| MKV selecionada | 309/446 | 5/5 | 0/0 | 11/8 |
| MP4 desativada | 1628/1801 | 6/287 | 7/3 | 5/21 |
| MP4 selecionada | 1620/1612 | 6/285 | 6/4 | 5/16 |

Todas as respostas de vídeo foram 206 e os primeiros 2 MiB corresponderam ao original; pico de pedidos simultâneos no fornecedor simulado 1. Em MP4 a versão atual anunciou 10 legendas externas até com legendas desativadas. Pedidos concorrentes terminaram parcialmente no limite de diagnóstico de 35 s; repetição entregou 10/10 em cerca de 9 s, ainda com 72 pedidos. A sobrecarga é reproduzível; o bloqueio integral do leitor físico não foi reproduzido. Não atribuir causalidade exclusiva ao Hold HLS, nem afirmar que a VPS mediu estes tempos: foram runners isolados. A amostra de uma execução não certifica desempenho de produção.

Decisão: correção incremental da integração MOV_TEXT e da concorrência/extração desnecessária, preservando o mecanismo nativo de vídeo, áudio, MKV, autenticação, quotas, catálogo, sessões e melhorias aprovadas. Provar a seleção e troca de legendas reais antes de limitar anúncios externos; não esconder faixas nem fabricar conteúdo. Não reverter o projeto. O ensaio de diagnóstico foi substituído por uma única prova obrigatória de regressão; o novo gate foi aprovado.

As provas sintéticas dos 50.007 títulos, 12 legendas por título, duas faixas de áudio e atualização/recuperação continuam válidas no seu âmbito. A aceitação física formal permanece por concluir, com regressão observada no Android. Consultar [paridade](PARIDADE_POLYFIN.md).

## Candidato incremental aprovado, não instalado — Android 2.7.3

O Android oficial usa Media3 1.8.0 (b7bbc6e2bc3e45ff3ed99884c114c50f03bba5c9). BoxParser reconhece tx3g e DefaultSubtitleParserFactory usa Tx3gParser. TrackSelectionHelper seleciona Embed pela posição original; só reinicia o leitor para Encode, pelo que anunciar apenas a legenda selecionada como externa quebraria a troca das restantes. O relatório upstream Jellyfin Android #2270 confirma a lacuna de MOV_TEXT no cliente, não prova a nossa correção. A adaptação incremental usa Embed apenas no cliente integrado 2.7.3 e layout MP4/TX3G verificável, sem consulta adicional do índice, mantendo conversão externa existente para clientes/layouts não comprovados e WebVTT/TrackEvents. Não força DirectPlay nem altera vídeo/áudio/login/quota. O ensaio anterior enviava SubtitleStreamIndex sem MediaSourceId; a nova prova exige explicitamente o ID e confirma a seleção devolvida, incluindo desativar e mudar para faixa alta. Os tempos anteriores são evidência de carga externa, não certificação da escolha efetiva. Gate de media longo exige vídeo e seek exatos, todas as faixas nativas, zero externos e limites de pedidos/latência no cenário sintético. A aceitação física continua pendente; a autorização do proprietário para a instalação foi dada nesta conversa após confirmação dos resultados.

- [Recibo aprovado](VALIDATED_RELEASE.json): fonte `039d9e31388a29b8d139bc7366ad04f523e2a898`, árvore nativa `0c00fe83f71ce84d82f511ed91963c03418d7e12`. [Validação integral 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/49108205960) concluída às 12:43 UTC; [pacote publicado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-039d9e3) com SHA256 `c8099572be9c35d7c46b7cf829bb32c0baf70d3dc40a929e43f07e1f036eb8c9`. Pedido concluído retirado. Versão instalada 45a83ac permanece até prova da instalação.
- Gate longo: seis cenários aprovados; MP4 com legendas desligadas passou de 287 para 6 pedidos à origem, com legendas selecionadas de 285 para 6; 30 faixas Embed, zero externas, vídeo e seek exatos, pico de uma ligação. Resultados sintéticos, não aceitação física.
