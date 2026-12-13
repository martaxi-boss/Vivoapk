# Estado efetivo — 13/12/2026

## Produção instalada

- Fonte instalada: `45a83aca707a16267cb8b24e49359f3dd31bc70b`. Árvore nativa `ebcf3438569fc3419a8dd9dae2f1b868cc38515c`.
- [Pacote ativo](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-45a83ac), ZIP SHA256 `2851516d5e2cfe640f20151c812188b18b52152f5804517382b4e140bba52c49`; binário SHA256 `6124eab3a717bab2c02990cde807d4f2e7f11827095f9e6467dc67ae4b973e59`.
- [Validação integral 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/49098523705), [instalação 19/19 PASS](https://github.com/martaxi-boss/VPS/actions/runs/49102662017), [auditoria independente 21/21 PASS](https://github.com/martaxi-boss/VPS/actions/runs/49102822473).
- Processo nativo em `/srv/projects/Vivoapk`, serviço `vivoapk-bridge.service`, schema PostgreSQL `vivoapk_native`, HTTPS `https://serveriptv.duckdns.org`. Binário exato em execução; sem checkout Git, aliases, caminhos/serviços antigos ou staging.
- PostgreSQL: oito migrações preservadas; utilizadores, dispositivos e contagens de catálogo iguais durante a atualização. Web local e pública: 30.309 bytes exatos, 13/13 âncoras canónicas. Recuperação imediata [b4e981e](archive/b4e981e/CANDIDATO.json) confirmada por hash.
- Recibos: [manifesto instalado](CANDIDATO.json), [instalação](RECIBO_INSTALACAO.json), [consolidação e auditoria](RECIBO_CONSOLIDACAO.json). [Recuperação](ARQUIVO.md).
- Pedido de instalação e auditoria retirados da árvore ativa da VPS. Candidato aprovado consumido; nenhum pedido de validação/instalação novo. Login, configuração, esquema SQL e serviços partilhados preservados.

## Aceitação física pendente

O pacote instalado inclui correções MOV_TEXT/TX3G (SRT Android, WebVTT/TrackEvents Web), segurança de sessões e quota, eventos tardios, dependências, SQL diferencial, filtros e ordenação comercial. Prova sintética 12 legendas e dois áudios em filme MKV, filme MP4 e episódio MP4, 24 faixas externas Android, catálogo de 50.007 títulos, isolamento e upgrade/rollback aprovados. A prova real nos dispositivos oficiais ainda não foi realizada. Próximo passo: repetir o mesmo filme/episódio problemático no Android, sem alterar a APK ou o login; depois os restantes clientes e a comparação [Polyfin](PARIDADE_POLYFIN.md).
