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
