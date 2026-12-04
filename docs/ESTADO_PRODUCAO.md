# Estado efetivo — VivoAPK — 04/12/2026

A referência única de produção é o [estado canónico fixado em 64a08f8](https://github.com/martaxi-boss/Vivoapk/blob/64a08f89283bc57c68e643f240c1e24e600a5b13/docs/ESTADO_PRODUCAO.md) e o [manifesto correspondente](https://github.com/martaxi-boss/Vivoapk/blob/64a08f89283bc57c68e643f240c1e24e600a5b13/docs/CANDIDATO.json). Última versão instalada documentada: `be7dbdfe4107374798d5e98710dce01a3b222cd2` (14:13 UTC). Esta auditoria leu os recibos GitHub; não inspecionou nem alterou a VPS diretamente.

Candidato funcional `9d7bafcac5dd04b566dbc94bb0f131140de7baf2`: [CI 3/3 SUCCESS](https://github.com/martaxi-boss/Vivoapk/actions/runs/47393544091), [pacote #15876161142](https://github.com/martaxi-boss/Vivoapk/actions/runs/47393544091/artifacts/15876161142), NÃO instalado. [Smoke #47398895628](https://github.com/martaxi-boss/Vivoapk/actions/runs/47398895628) SUCCESS; atualização/rollback verificados no runner, não na VPS. Aceitação real pendente. Não utilizar o CANDIDATO.json local (histórico c08eab1) para instalar o candidato. [Evidência](CORRECAO_CONSOLIDADA_PRE_VPS_20261204.md).

[Estado histórico deste ramo antes da higienização](https://github.com/martaxi-boss/Vivoapk/blob/9d7bafcac5dd04b566dbc94bb0f131140de7baf2/docs/ESTADO_PRODUCAO.md). Preservar recuperação, tokens/cofres, Nginx/TLS/DuckDNS, PostgreSQL existente e demais serviços.

Pacote exato preservado ([release](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-9d7bafc), [entrega #47399780266](https://github.com/martaxi-boss/Vivoapk/actions/runs/47399780266) SUCCESS, SHA256 idêntico). Próximo passo: atualização controlada mediante autorização explícita; aceitação real continua pendente. Sem escrita VPS.
