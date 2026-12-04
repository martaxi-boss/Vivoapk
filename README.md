# VivoAPK — Mega OTT/Xtream autorizado ↔ Jellyfin original

**Candidato único consolidado; CI e smoke aprovados. NÃO AUTORIZADO PARA INSTALAÇÃO.** Fonte `c08eab1a6a01437e3be9d70e17915c0b487157ec`; [manifesto](docs/CANDIDATO.json), [contrato BOOTSTRAP](BOOTSTRAP.md) e [estado de produção](docs/ESTADO_PRODUCAO.md). Não utilizar o código antigo do main nem outro artefacto. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47246825688) · [Smoke exato](https://github.com/martaxi-boss/Vivoapk/actions/runs/47302101280).

O VivoAPK integra o núcleo independente Polyfin v0.101.1 e as adaptações comerciais de autenticação, DNS, quotas e isolamento. Apps originais Jellyfin via https://serveriptv.duckdns.org, PostgreSQL existente com schema dedicado. Sem segundo servidor, APK/leitor/painel, novo PostgreSQL ou media armazenada permanentemente.

Build exclusivamente em `third_party/polyfin-core/cmd/polyfin`. A árvore nativa coincide com a revisão aprovada; o código bridge foi retirado deste ramo e continua no histórico e main para recuperação. Não compilar a raiz. [Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Núcleo e proveniência](docs/NUCLEO_POLYFIN.md) · [Arquivo](docs/ARQUIVO.md) · [Contrato de aceitação](docs/ACEITACAO_20261204.md).

A próxima auditoria final é de leitura. Só após autorização expressa será possível preparar a VPS e executar aceitação real. Não criar pedidos de instalação, não alterar serviços, tokens ou cofres.

[Consolidação aprovada e pacote preservado por 90 dias](docs/RECIBO_CONSOLIDACAO.json). As duas aprovações anteriores e a consolidação não substituem a aceitação real.
