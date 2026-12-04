# VivoAPK — Mega OTT/Xtream autorizado ↔ Jellyfin original

**Ramo funcional: CI 3/3 aprovado; candidato ainda não instalado.** Fonte `9d7bafcac5dd04b566dbc94bb0f131140de7baf2`, [validação](https://github.com/martaxi-boss/Vivoapk/actions/runs/47393544091), [artefacto](https://github.com/martaxi-boss/Vivoapk/actions/runs/47393544091/artifacts/15876161142). O estado de produção documentado permanece `be7dbdfe4107374798d5e98710dce01a3b222cd2`; [estado canónico](https://github.com/martaxi-boss/Vivoapk/blob/64a08f89283bc57c68e643f240c1e24e600a5b13/docs/ESTADO_PRODUCAO.md) e [manifesto canónico](https://github.com/martaxi-boss/Vivoapk/blob/64a08f89283bc57c68e643f240c1e24e600a5b13/docs/CANDIDATO.json). Não confundir o CANDIDATO.json histórico local com o pacote atual. Não instalar sem smoke exato, gate de atualização/rollback e autorização.

O VivoAPK integra o núcleo independente Polyfin v0.101.1 e as adaptações comerciais de autenticação, DNS, quotas e isolamento. Apps originais Jellyfin via https://serveriptv.duckdns.org, PostgreSQL existente com schema dedicado. Sem segundo servidor, APK/leitor/painel, novo PostgreSQL ou media armazenada permanentemente.

Build exclusivamente em `third_party/polyfin-core/cmd/polyfin`. Não compilar a raiz/main histórico. [BOOTSTRAP](BOOTSTRAP.md) · [Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Núcleo e proveniência](docs/NUCLEO_POLYFIN.md) · [Correção consolidada](docs/CORRECAO_CONSOLIDADA_PRE_VPS_20261204.md) · [Arquivo](docs/ARQUIVO.md) · [Contrato de aceitação](docs/ACEITACAO_20261204.md).

Próximo gate: verificação do pacote exato e atualização/rollback em ambiente de teste; aceitação real em clientes oficiais continua pendente. Preservar cofres, tokens, recuperação e configuração. Nenhuma intervenção na VPS nesta auditoria documental.
