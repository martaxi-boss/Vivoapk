# Estado efetivo — 02/12/2026

## Revisão instalada e integridade

O candidato de resolução por subscrição `d2c81da802fe808d6feefd4758cd5dd7225c47c1` foi aprovado no [Contract + Media #46995160449](https://github.com/martaxi-boss/Vivoapk/actions/runs/46995160449), empacotado e verificado no [#46997281321](https://github.com/martaxi-boss/Vivoapk/actions/runs/46997281321), e instalado privadamente no [REA #46997406270](https://github.com/martaxi-boss/VPS/actions/runs/46997406270).

O relatório interno do REA, artefacto 15668865816, confirma `pass=true`, `installed_new=true`, `stage_residue_absent=true`, `official_dependencies_unchanged=true`, `service_started=false`, `public_route_changed=false` e `real_client_acceptance=false`. Binário: 9 314 466 bytes, SHA256 `2d2a83b7ba48c2f4ef639a90d45760171c573bd27ee79abb88f9319e86372251`. Web oficial e FFmpeg preservados; a revisão anterior 164633f foi substituída sem reinstalação de dependências. Nenhum dado do cofre foi exportado.

## Gate privado e aceitação

[Pré-validação privada #46997992201](https://github.com/martaxi-boss/VPS/actions/runs/46997992201): pedido de verificação da configuração autorizada pela execução privada, consulta negativa sintética à API oficial, descoberta local Jellyfin, Web original e recusa de catálogo/login não autorizado, sem persistir sessões nem abrir a produção. O resultado deve ser confirmado pelo relatório interno; não equivale a login ou reprodução de cliente real.

Continuam obrigatórios: confirmar os DNS reais normal e Samsung/LG de uma subscrição de teste autorizada, autenticação real, catálogo, reprodução e limites de recursos nas aplicações oficiais, validação HTTPS/Nginx/DuckDNS, isolamento e revogação. Não inventar domínios Smart TV nem ativar produção antes da aceitação real. [Contrato Mega OTT](MEGAOTT_RESOLUCAO.md). As revisões documentais posteriores não alteram a identidade do binário.

[Estado anterior e histórico](https://github.com/martaxi-boss/Vivoapk/blob/d2c81da802fe808d6feefd4758cd5dd7225c47c1/docs/ESTADO_PRODUCAO.md).
