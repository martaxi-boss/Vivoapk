# Estado efetivo — VivoAPK — 04/12/2026

**NO-GO VPS.** Ramo de trabalho `vivoapk/alignment-fixes-20261204`. As alterações de código são posteriores à auditoria e ainda não têm CI/smoke aprovados. O ramo de trabalho não está instalado. O quadro de lacunas e estado corrente está exclusivamente no [BOOTSTRAP](../BOOTSTRAP.md), para evitar duplicar ou contradizer a situação operacional.

Código de trabalho até `d3f32e274f4db2ad76f2c176a606b3ad1cc0795c`: correções de alinhamento L1–L6, incluindo regressões de projeção pessoal entre registos conhecidos, prontidão inicial, epoch de media, cifra do EPG e registos derivados, manutenção local de snapshots. CI consolidada configurada para este ramo, sem deploy. Execuções [#47240383071](https://github.com/martaxi-boss/Vivoapk/actions/runs/47240383071) (interface), [#47242135578](https://github.com/martaxi-boss/Vivoapk/actions/runs/47242135578) (fixture de fontes), [#47242937055](https://github.com/martaxi-boss/Vivoapk/actions/runs/47242937055) (Native SUCCESS; PostgreSQL16 falhou em TestVivoAPKPrivateGuideArtwork, os checks anteriores incluindo fontes, prontidão e projeção passaram). Causa rastreada à segunda leitura nativa de EPG: airingGuidePrograms não abria o ícone cifrado, ao contrário de guidePrograms e guideProgramme. Higienização conjunta: mesma fronteira de leitura para os três percursos, regressão curto/longo/detalhe/relay e proteção SQL, relatório de todos os testes de integração com gate de falha preservado, backoff do polling por socket. Sem prova de compilação/CI do novo commit. O estado atual, limites e pendências de prova permanecem no BOOTSTRAP. Não substituir as evidências históricas por alegações de aprovação do novo candidato.

## Referência histórica — última revisão que passou

Fonte validada: `844ebc1c1e1b1370b3032c8de61a14deb788d947`, árvore nativa `41a3dfb5d8bf7c1b3f3a8f5acd199c50bc119ee3`, branch `vivoapk/native-preflight-20261203`. CI [#47225509827](https://github.com/martaxi-boss/Vivoapk/actions/runs/47225509827) e smoke [#47232679470](https://github.com/martaxi-boss/Vivoapk/actions/runs/47232679470) SUCCESS. [Auditoria e lacunas de origem](AUDITORIA_ALINHAMENTO_20261204.md). A revisão histórica continua preservada e não deve ser promovida.

## Pacote exato histórico — não promover

- [Artefacto #15784667237](https://github.com/martaxi-boss/Vivoapk/actions/runs/47225509827/artifacts/15784667237), ZIP 22411644 bytes, SHA256 519f08fdea91ad1e6732c4be029c7dd4a1d97c66ba3ed2bdfb90dad95ce2c2b9. Expira 10/12/2026 23:36:18 UTC. Não promover artefactos históricos.
- ELF amd64 62804128 bytes, SHA256 147051206da2dec8af933399c80dc8962d6728d2daadda34acdca9c2b4fd0baa; versão 0.101.1-vivoapk.844ebc1c.
- Web original 12.4, #15556704676, SHA256 0f09534aa80a413768a9c687a80d76c37d54a7229788823a355a4c4c3565d3a0; FFmpeg/ffprobe 9.1 pinado, SHA256 arquivo 85073619134aceab23f39b27e60fc7fed27a59e15b40ad12555b172bf4b595a5.
- Smoke: START_1/2=PASS, RESTRICTED_ROLE_TEMP_AND_EPG_MAINTENANCE_1/2=PASS, NATIVE_RESTART_IDENTITY_PERSISTENT=PASS, NATIVE_STARTUP_AND_SHUTDOWN=PASS, LEGACY_SCHEMA_SENTINELS=PASS, DISPOSABLE_STATE_REMOVED=PASS, REAL_CLIENT_ACCEPTANCE=NOT_RUN.

## Provas históricas e limites

- CI native/postgres16/package verdes. VOD e TV privada em escala, 163466 filmes/65713 séries/7611 canais; duas origens iguais 229179 títulos físicos e 458358 lógicos, 7611 metadados TV e 15222 rotas cifradas. EPG: 1278648 programas físicos/2557296 lógicos para dois DNS iguais, rollback/Replay/revogação, seis refreshes e staging permanente 57344 bytes sem crescimento. Valores e limites em [auditoria](AUDITORIA_ALINHAMENTO_20261204.md).
- Dedup física validada; favoritos/retoma/IDs continuam por origem. Lacunas L1–L7 do relatório atual, incluindo possível inversão de locks, cobertura de URLs sensíveis, detalhes a pedido, quota e aceite real. Nenhuma alegação de incidente real.
- Último pré-gate VPS histórico, exclusivamente de leitura: [#47163199807](https://github.com/martaxi-boss/VPS/actions/runs/47163199807), [#47163638914](https://github.com/martaxi-boss/VPS/actions/runs/47163638914). Bridge ativo naquela data; schema/config nativa ausentes; PostgreSQL 16.15, 30298656768 bytes livres. Não revalidado agora. Nenhuma escrita nem instalação na VPS.
- Próximo gate: fechar lacunas aplicáveis ao GitHub, CI e smoke exato se alterar código; autorização expressa e preparação segura com recuperação; aceitação real nas apps Jellyfin e Mega OTT autorizado, medir recursos. Não instalar Jellyfin Server, Polyfin separado, APK/leitor/painel, novo PostgreSQL, nem restaurar PINK. Preservar dois tokens/cofres e serviço atual.

[Histórico completo do estado anterior](https://github.com/martaxi-boss/Vivoapk/blob/617470d42711b1070350c5e12ff3cc51558e5a71/docs/ESTADO_PRODUCAO.md) · [Registo integrado de implementações e evidências](CORRECAO_INTEGRADA_20261203.md) · [Contrato](../BOOTSTRAP.md).
