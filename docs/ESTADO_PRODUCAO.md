# Estado efetivo — VivoAPK — 12/12/2026

**Produção — 12/12/2026:** fonte instalada `a5510e5d669d3e68712138b788a9fe4fc4ab0d4b`, árvore nativa `7b8b491794afec893fb375c4b1d56ebcf5ab26d8`, binário SHA256 `284fce68d5233d1a58c13f471a560cf1e30911ff076a4055acd0891243569697`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48907865410) 6/6 PASS. [Instalação controlada Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48912138245) 10/10 PASS às 01:21:05 UTC: binário ativo, HTTPS, apresentação Web Canais, contas, catálogo, configuração, serviços e recuperação preservados; temporários removidos. 189007 filmes, 71872 séries, 13680 canais, zero EPG, 1 conta e 2 dispositivos antes/depois iguais. [Auditoria independente 17/17 PASS](https://github.com/martaxi-boss/VPS/actions/runs/48914186837), sem aliases, caminhos antigos ou staging; [alinhamento da produção PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/48914260237). Pedidos de instalação, publicação e auditoria retirados. Áudio funcional confirmado pelo proprietário no Android; aceitação integral ainda pendente. Causa anterior não isolada. Único ramo operacional `main`.

## Identidade

- Fonte: `a5510e5d669d3e68712138b788a9fe4fc4ab0d4b`; árvore `7b8b491794afec893fb375c4b1d56ebcf5ab26d8`.
- SHA256 ZIP: `c82d2882d72df21fcc6872e2bd78f0db2cf701b30725ba214e88455a90d121ca`; binário `284fce68d5233d1a58c13f471a560cf1e30911ff076a4055acd0891243569697`, 63021216 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata ca49164 verificada; [manifesto](CANDIDATO.json) · [instalação](RECIBO_INSTALACAO.json).

## Aceitação

Mecanismos de reprodução Polyfin originais mantidos. Imagens e grupos comerciais validados em ambiente isolado. Áudio funcional confirmado no Android. Reprodução continuada, troca de canal, ordenação após atualização autorizada e clientes independentes ainda pendentes. Não confundir CI com aceitação real. Estado anterior: [ca49164](archive/ca49164/ESTADO_PRODUCAO.md).

**Aceitação Android — 12/12/2026, versão a5510e5:** proprietário confirmou áudio funcional nos canais e mostrou a grelha agrupada (7647 canais visíveis, France Divertissement 95), imagens comerciais de Filmes e Séries e ecrã inicial. Não certifica todos os canais, duração, troca de canal, VOD nem clientes independentes. Preservar integralmente o motor original. Pedido seguinte: ordem predefinida TV AO VIVO, FILMES, SÉRIES; atualização imediata do catálogo autorizado a pedido (ou em ligação controlada), mantendo a sincronização automática original de 12 h. As remoções do fornecedor devem refletir-se atomicamente no catálogo do cliente, sem EPG, sem recriar o importador nem expor tarefas administrativas globais. Ainda não implementado. Diagnosticar a última atualização e a resposta da origem antes de alterar código.
