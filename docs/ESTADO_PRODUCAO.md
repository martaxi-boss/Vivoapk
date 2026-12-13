# Estado efetivo — 13/12/2026

## Produção instalada

- Fonte: `b4e981e29e9a9b410dda0d5bea100f3af646a748`.
- Árvore nativa: `6d9d4683d0a30c82b20a5a2251421fda07db8f7f`.
- Binário SHA256: `fd9aca1b49d82c610f8aa338674fa0cb8e084c451dd1e77073cb02a72b89511d`.
- [Pacote instalado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-b4e981e), ZIP SHA256 `f83691acf52346a3ea702ee1cb2ca82bd430e78baf36e8fbf525f2948b2b2ed7`.
- Runtime canónico: `/srv/projects/Vivoapk`, serviço `vivoapk-bridge.service`, schema PostgreSQL `vivoapk_native`, HTTPS `https://serveriptv.duckdns.org`. Sem checkout Git.
- [Auditoria física](https://github.com/martaxi-boss/VPS/actions/runs/49056356060): **20/20 PASS**, 13/12 às 02:26:55 UTC. Binário idêntico, zero aliases/caminhos antigos/staging, serviços antigos inativos, PostgreSQL restrito, recuperação preservada. Web local e pública: 30.309 bytes exatos e 13/13 âncoras canónicas. [Alinhamento](https://github.com/martaxi-boss/Vivoapk/actions/runs/49056518543): PASS. Esta é a última prova física, não uma inspeção nova nesta revisão documental.
- Manifesto e recibos: [CANDIDATO.json](CANDIDATO.json), [RECIBO_INSTALACAO.json](RECIBO_INSTALACAO.json), [RECIBO_CONSOLIDACAO.json](RECIBO_CONSOLIDACAO.json). [Recuperação](ARQUIVO.md).

## Candidato aprovado (não instalado)

- [45a83ac](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-45a83ac), [validação integral 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/49098523705), árvore `ebcf3438569fc3419a8dd9dae2f1b868cc38515c`. ZIP SHA256 `2851516d5e2cfe640f20151c812188b18b52152f5804517382b4e140bba52c49`. [Recibo único aprovado](VALIDATED_RELEASE.json).
- Correções cumulativas de MOV_TEXT/TX3G, sessões/revogação, eventos tardios, quota, dependências, SQL diferencial, filtros e ordenação comercial. Prova de 50.007 títulos, isolamento, PostgreSQL, FFmpeg e upgrade/rollback aprovados.
- Pedido de validação concluído retirado. Sem pedido novo, publicação concorrente ou autorização de instalação. Teste positivo canónico MOV_TEXT por blob `a87af8e26d313c4e793d8ea643575e514c29555f`; gate de planeamento, checkout e publicação exige correspondência integral de .github e presença do mecanismo MP4. Sem fallback negativo ativo. A validação desta proteção é independente e não modifica a versão instalada.

## Pendências reais

Autorização de instalação do pacote aprovado, aceitação física nos clientes oficiais, investigação restante de paridade, desempenho e orientação em [PARIDADE_POLYFIN.md](PARIDADE_POLYFIN.md). Não confundir prova sintética com reprodução real nem atualizar o estado a partir de relatórios ultrapassados.
