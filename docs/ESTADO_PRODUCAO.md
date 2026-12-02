# Estado efetivo — 02/12/2026

## Revisão instalada e integridade

O candidato de resolução por subscrição `d2c81da802fe808d6feefd4758cd5dd7225c47c1` foi aprovado no [Contract + Media #46995160449](https://github.com/martaxi-boss/Vivoapk/actions/runs/46995160449), empacotado e verificado no [#46997281321](https://github.com/martaxi-boss/Vivoapk/actions/runs/46997281321), e instalado privadamente no [REA #46997406270](https://github.com/martaxi-boss/VPS/actions/runs/46997406270).

O relatório interno do REA, artefacto 15668865816, confirma `pass=true`, `installed_new=true`, `stage_residue_absent=true`, `official_dependencies_unchanged=true`, `service_started=false`, `public_route_changed=false` e `real_client_acceptance=false`. Binário: 9 314 466 bytes, SHA256 `2d2a83b7ba48c2f4ef639a90d45760171c573bd27ee79abb88f9319e86372251`. Web oficial e FFmpeg preservados; a revisão anterior 164633f foi substituída sem reinstalação de dependências. Nenhum dado do cofre foi exportado.

## Gate privado e aceitação

[Pré-validação privada #46997992201](https://github.com/martaxi-boss/VPS/actions/runs/46997992201), artefacto 15668151634: transporte Ferrari concluído, mas relatório interno `pass=false`, `api_http_status=403`, `subscription_read_negative_lookup=false`, `private_process_exit=1`, `loopback_listener_absent_after=true`, `shared_services_preserved=true`, `permanent_mutations=0`. O token do cofre dedicado foi usado apenas no processo privado para o endpoint oficial; nenhum valor foi exportado. O conector temporário não chegou a arrancar; descoberta local, Web, login e catálogo não foram testados nesta execução. A autorização `subscription_read` ou acesso API da conta deve ser regularizada pelo titular no fornecedor antes de repetir. Não recorrer a outros tokens nem contornar o 403.

Continuam obrigatórios: confirmar os DNS reais normal e Samsung/LG de uma subscrição de teste autorizada, autenticação real, catálogo, reprodução e limites de recursos nas aplicações oficiais, validação HTTPS/Nginx/DuckDNS, isolamento e revogação. Não inventar domínios Smart TV nem ativar produção antes da aceitação real. [Contrato Mega OTT](MEGAOTT_RESOLUCAO.md). As revisões documentais posteriores não alteram a identidade do binário.

[Estado anterior e histórico](https://github.com/martaxi-boss/Vivoapk/blob/d2c81da802fe808d6feefd4758cd5dd7225c47c1/docs/ESTADO_PRODUCAO.md).
