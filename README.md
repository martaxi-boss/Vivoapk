# VivoAPK — Mega OTT/Xtream autorizado ↔ Jellyfin original

**Estado consolidado — 04/12/2026, 11:16 UTC:** produção c08eab1 ativa e confirmada; aceitação Android parcial (filmes, séries, áudio e legendas funcionais; Replay em reprodução). Canais/Programas bloqueados, paginação ordenada VOD limitada a 50.000, EPG/metadados e restantes clientes pendentes. Correção Live TV 8493d4a em validação, não instalada. [Auditoria consolidada](docs/AUDITORIA_CONSOLIDADA_20261204.md).

**Versão única instalada e ativa; CI, smoke e validação técnica aprovados. Aceitação real pendente.** Fonte `c08eab1a6a01437e3be9d70e17915c0b487157ec`; [manifesto](docs/CANDIDATO.json), [contrato BOOTSTRAP](BOOTSTRAP.md) e [estado de produção](docs/ESTADO_PRODUCAO.md). Não utilizar o código antigo do main nem outro artefacto. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47246825688) · [Smoke exato](https://github.com/martaxi-boss/Vivoapk/actions/runs/47302101280).

O VivoAPK integra o núcleo independente Polyfin v0.101.1 e as adaptações comerciais de autenticação, DNS, quotas e isolamento. Apps originais Jellyfin via https://serveriptv.duckdns.org, PostgreSQL existente com schema dedicado. Sem segundo servidor, APK/leitor/painel, novo PostgreSQL ou media armazenada permanentemente.

Build exclusivamente em `third_party/polyfin-core/cmd/polyfin`. A árvore nativa coincide com a revisão aprovada; o código bridge foi retirado deste ramo e continua no histórico e main para recuperação. Não compilar a raiz. [Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Núcleo e proveniência](docs/NUCLEO_POLYFIN.md) · [Arquivo](docs/ARQUIVO.md) · [Contrato de aceitação](docs/ACEITACAO_20261204.md).

A instalação técnica foi confirmada em [#47313607029](https://github.com/martaxi-boss/VPS/actions/runs/47313607029). [Recibo pós-instalação](docs/POS_INSTALACAO_20261204.md). Próximo passo: fechar lacunas da aceitação Android e validar um candidato integrado. Não repetir a instalação nem alterar tokens/cofres.

[Consolidação aprovada e pacote preservado por 90 dias](docs/RECIBO_CONSOLIDACAO.json). As duas aprovações anteriores e a consolidação não substituem a aceitação real.
