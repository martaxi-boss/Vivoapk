# Estado efetivo — 13/12/2026

## Produção instalada

- Fonte: `b4e981e29e9a9b410dda0d5bea100f3af646a748`.
- Árvore nativa: `6d9d4683d0a30c82b20a5a2251421fda07db8f7f`.
- Binário SHA256: `fd9aca1b49d82c610f8aa338674fa0cb8e084c451dd1e77073cb02a72b89511d`.
- [Pacote instalado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-b4e981e), ZIP SHA256 `f83691acf52346a3ea702ee1cb2ca82bd430e78baf36e8fbf525f2948b2b2ed7`.
- Runtime canónico: `/srv/projects/Vivoapk`, serviço `vivoapk-bridge.service`, schema PostgreSQL `vivoapk_native`, HTTPS `https://serveriptv.duckdns.org`. Sem checkout Git.
- [Auditoria física](https://github.com/martaxi-boss/VPS/actions/runs/49056356060): **20/20 PASS**, 13/12 às 02:26:55 UTC. Binário idêntico, zero aliases/caminhos antigos/staging, serviços antigos inativos, PostgreSQL restrito, recuperação preservada. Web local e pública: 30.309 bytes exatos e 13/13 âncoras canónicas. [Alinhamento](https://github.com/martaxi-boss/Vivoapk/actions/runs/49056518543): PASS. Esta é a última prova física, não uma inspeção nova nesta revisão documental.
- Manifesto e recibos: [CANDIDATO.json](CANDIDATO.json), [RECIBO_INSTALACAO.json](RECIBO_INSTALACAO.json), [RECIBO_CONSOLIDACAO.json](RECIBO_CONSOLIDACAO.json). [Recuperação](ARQUIVO.md).

## Candidato único em validação (não instalado)

- Último pacote aprovado, ainda não instalado: [85cb65a](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-85cb65a), [6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/49052313815), ZIP SHA256 `12ad7cbe420157d6cd3b93c387c4526df5e434dc8c5b61993f06878fa8c0072f`.
- Candidato vigente: `45a83aca707a16267cb8b24e49359f3dd31bc70b`, árvore `ebcf3438569fc3419a8dd9dae2f1b868cc38515c`, fixture MOV_TEXT positiva `a87af8e26d313c4e793d8ea643575e514c29555f`, [validação 49098523705](https://github.com/martaxi-boss/Vivoapk/actions/runs/49098523705). Estado final a consultar na execução; não declarado aprovado.
- Contém as correções cumulativas de MOV_TEXT/TX3G, sessões/revogação, eventos tardios, quota, dependências, SQL diferencial, filtros e ordenação comercial. Prova anterior de 50.007 títulos passou com seis novos registos completos, isolamento e compilação aprovados. O teste positivo de legendas recuperado verifica SRT Android, WebVTT/TrackEvents Web, índices e texto de todas as faixas, MKV controlo, MP4 filme/episódio, áudio e bytes intactos.
- [PENDING_RELEASE.json](PENDING_RELEASE.json) é o único pedido vigente. `deploy=false`. Login e árvore instalada intocados. Não lançar candidato concorrente.

## Pendências reais

Resultado integral da nova validação; autorização de instalação do pacote aprovado; aceitação física nos clientes oficiais; investigação restante de paridade, desempenho e orientação em [PARIDADE_POLYFIN.md](PARIDADE_POLYFIN.md). Não confundir prova sintética com reprodução real nem atualizar o estado a partir de relatórios ultrapassados.
