# Arquivo histórico — NÃO EXECUTAR

A regra única encontra-se em [BOOTSTRAP.md](../BOOTSTRAP.md). Esta limpeza retirou 59 ficheiros antigos (790572 bytes de conteúdo na árvore corrente), incluindo relatórios, instaladores iniciais/pilotos, workflows de ensaios de reprodução e harnesses. Não há eliminação de histórico nem recuperação de DLL antigas.

Todos os ficheiros estão integralmente disponíveis na [árvore anterior 3675ae0c](https://github.com/martaxi-boss/Vivoapk/tree/3675ae0c3bda2c87e0f3355854bc48a5927b2ec7). O Bootstrap longo anterior permanece na revisão 94abac6a9056848d6eef8bc00690d600c58feb28. Apenas para prova e recuperação autorizada, nunca para orientar a ligação direta.

Os módulos de recuperação que a instalação atual importa permanecem; não alterar nem executar versões anteriores. A fonte compilável do plugin e o código backend não foram modificados.

## Ficheiros retirados

- `.github/workflows/vivoapk-native-presentation-ci.yml`
- `.github/workflows/vivoapk-private-loopback-ci.yml`
- `.github/workflows/vivoapk-stock-playback-check.yml`
- `docs/AUDITORIA_COMPARATIVA_PINK_VIVOAPK_JELLYFIN_20261130.md`
- `docs/AUDITORIA_FERRARI_REA_VIVOAPK_20261123.md`
- `docs/AUDITORIA_HIGIENE_BOOTSTRAP_20261123.md`
- `docs/DEPLOY_GITHUB_VPS_20261122.md`
- `docs/ESTUDO-APP-DIRETA-2026-11-22.md`
- `docs/INTEGRACAO_JELLYFIN_EXECUCAO_E_BLOQUEIOS_20261122.md`
- `docs/INVESTIGACAO.md`
- `docs/JELLYFIN_LOGIN_MEGA_OTT_20261122.md`
- `docs/JELLYFIN_MULTICLIENTE_ISOLAMENTO_20261123.md`
- `docs/MEGA_MENU_PLATAFORMAS_LOGIN.md`
- `docs/MIGRACAO_PINK_PARA_VIVOAPK.md`
- `docs/NATIVE_ACCEPTANCE_125B_20261129.json`
- `docs/NATIVE_ACCEPTANCE_28A_20261130.json`
- `docs/NATIVE_ACCEPTANCE_3315_20261129.json`
- `docs/NATIVE_ACCEPTANCE_627_20261130.json`
- `docs/NATIVE_ACCEPTANCE_CURSOR_20261130.json`
- `docs/NATIVE_ACCEPTANCE_F1C_20261129.json`
- `docs/NATIVE_PRESENTATION_20261129.md`
- `docs/NATIVE_PROGRESSIVE_ACCEPTANCE_20261130.json`
- `docs/NATIVE_SERVER_PLAYBACK_LAB_20261125.md`
- `docs/PINK_DNS_BASE_VERIFICADO_20261122.md`
- `docs/PINK_MEGA_INTEROPERABILIDADE.md`
- `docs/PLAYBACK_PATH_AUDIT_20261126.md`
- `docs/PONTO_2_JELLYFIN_ATIVADO_20261123.md`
- `docs/PONTO_3_CATALOGO_PRIVADO_DESENVOLVIMENTO_20261123.md`
- `docs/RESULTADOS-2026-11-22.md`
- `docs/RTP1_ANDROID_PLAYBACK_FIX_20261123.md`
- `docs/acceptance/native-review-20261130.md`
- `docs/acceptance/native-reviewed-gates-68f64961.json`
- `infra/JELLYFIN_AUTH_DEPLOY.md`
- `infra/NATIVE_RELEASE.md`
- `infra/PINK_API_KEY_ALIGNMENT.md`
- `infra/deploy.py`
- `infra/deploy_jellyfin_auth.py`
- `infra/tests/test_deploy.py`
- `infra/tests/test_deploy_jellyfin_auth.py`
- `infra/tests/test_upgrade_backend_catalog.py`
- `infra/tests/test_upgrade_jellyfin_multimedia.py`
- `infra/upgrade_backend_catalog.py`
- `infra/upgrade_jellyfin_multimedia.py`
- `infra/upgrade_live_preview.py`
- `jellyfin-auth/Vivoapk.PrivateHls.Harness/FiniteFixture.cs`
- `jellyfin-auth/Vivoapk.PrivateHls.Harness/Program.cs`
- `jellyfin-auth/Vivoapk.PrivateHls.Harness/Vivoapk.PrivateHls.Harness.csproj`
- `jellyfin-auth/tests/catalog_concurrency_probe.py`
- `jellyfin-auth/tests/finite_probe_delay.py`
- `jellyfin-auth/tests/jellyfin_12_4_smoke.py`
- `jellyfin-auth/tests/native_presentation_smoke.py`
- `jellyfin-auth/tests/native_progressive_smoke.py`
- `jellyfin-auth/tests/prepare_live_window.py`
- `jellyfin-auth/tests/prepare_stop_exit.py`
- `jellyfin-auth/tests/prepare_tail_seek.py`
- `jellyfin-auth/tests/private_backend_fixture.py`
- `jellyfin-auth/tests/upstream-jellyfin-18231.patch`
- `tools/mega_samsung_lg_lookup.py`
- `tools/xtream_diagnostic.py`

## Arquitetura do plugin congelada em 01/12/2026

O [contrato anterior](https://github.com/martaxi-boss/Vivoapk/blob/9c9e6ef4bc3ae831d709453092123210e5636b87/BOOTSTRAP.md) e a árvore correspondente permanecem disponíveis apenas como evidência e recuperação necessária. A r542 mantém-se ativa; r545 não instalada. Não retomar a integração do plugin nem os planos antigos. O código ativo ainda dependente da instalação não foi removido. Ver a nova ordem no BOOTSTRAP.


## Desinstalação executada — 02/12/2026

Evidência: captura do ConnectBot apresentada pelo proprietário após execução do bloco de desinstalação às 00:12 (hora mostrada no telefone). O script, com interrupção em caso de erro, desativou e parou `jellyfin-pink.service` e `vivoapk-backend.service`, eliminou `/srv/projects/Vivoapk` e os conteúdos de `/srv/projects/jellyfin-server` exceto `acme` e `secrets`, removeu as duas unidades dedicadas e efetuou daemon-reload. O terminal confirmou a remoção dos dois links de arranque, `nginx -t` bem-sucedido e Nginx e PostgreSQL ativos. O disco mostrou 72G totais, 43G usados, 29G livres, 60% de ocupação (valores arredondados de df -h); no início da limpeza eram 16G livres e 78%. Antes desta desinstalação o proprietário já tinha retirado a cópia r539, libertando 3,28 GiB.

A arquitetura r542 deixou de estar instalada no âmbito removido. Catálogo nativo, backups, pré-restauro, staging, binários, plugin e backend existentes nos diretórios retirados deixam de ser recursos de recuperação. Não restaurar nem reativar. A nova interface ainda não foi implementada nem instalada.

**Limites da prova:** resultado apresentado pelo proprietário, não execução REA nem auditoria independente posterior. Não foi feita inspeção exaustiva de todo o host, de bases de dados individuais no PostgreSQL partilhado, nem de resíduos fora dos dois diretórios. Foram deliberadamente preservados ACME, secrets, infraestrutura partilhada e configuração Nginx. A rota antiga pode continuar a apontar para um socket já inexistente; só deverá ser ligada ao conector novo quando este estiver pronto, preservando DuckDNS e TLS. O IPTV está temporariamente indisponível. Não apagar bases de dados, credenciais ou configurações partilhadas sem prova de propriedade exclusiva. Não alegar que a VPS inteira está livre de resíduos ou que a nova solução funciona.

**Higiene GitHub:** a árvore de trabalho deixa de conter os 139 ficheiros exclusivos dos workflows, backend, infra de implantação antiga e plugin Jellyfin (`.github/`, `backend/`, `infra/`, `jellyfin-auth/`). Permanecem no histórico Git, na [revisão imediatamente anterior](https://github.com/martaxi-boss/Vivoapk/tree/2efca370648dbbff129f3adaf1debd12523e8327), apenas como evidência; não são ponto de partida para a nova implementação. Nenhum novo backup de disco criado. As duas branches devem partilhar a mesma árvore.
