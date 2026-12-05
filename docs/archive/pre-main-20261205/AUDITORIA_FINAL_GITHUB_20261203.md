# Auditoria final do candidato GitHub — VivoAPK — 03/12/2026

> Atualização posterior: [pré-gate VPS e arranque validado](PRE_GATE_VPS_20261203.md). O relatório abaixo conserva o estado da auditoria original.

**Decisão: candidato de código e pacote aprovados na CI; NÃO INSTALAR na VPS.** Auditoria de árvores Git, código de arranque/política, workflows, logs e metadados do pacote. Sem nova sessão SSH, medição real ou alterações no runtime. O passo seguinte é um pré-gate de infraestrutura exclusivamente de leitura e prova de arranque isolado do executável; promoção somente depois dos gates e autorização explícita. Não retomar o bridge nem a correção parcial bb9e847.

## Identidade única e proveniência

- Candidato aprovado: `99191d8c53fdfb0912ddf870cbee97fd99e278f3`, branch `vivoapk/native-preflight-20261203`; [CI #47156975081](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081), success em 03/12/2026 17:19:04 UTC. Referência de código imutável; commits posteriores exclusivamente documentais não substituem o SHA aprovado.
- Polyfin v0.101.1, commit upstream `0d5f5adbf1f13b9355c74187268a9356531df80e`, árvore `cddbce60ace4de8d3d0ea007f64939bfa7e21ce5`, licença MIT. Núcleo integrado em `third_party/polyfin-core`, árvore candidata `ff0ab7ae16cc52f2b3beaaf908ee8fdf55af9cd6`. Comparação recursiva completa, por caminho e SHA de blob: 3643 blobs originais, 3620 idênticos (99,37%), 23 modificados, 21 acrescentados, zero removidos; 3664 blobs no núcleo candidato. A percentagem mede identidade de ficheiros, não compatibilidade funcional. Dependências Go pinadas continuam externas.
- [Artefacto amd64 #15754165940](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081/artifacts/15754165940) `vivoapk-native-candidate-linux-amd64`, 22363759 bytes (ZIP); digest publicado pelo GitHub `sha256:30b38d132b3cd11ac2c3731303ab2a5af296c90f8a00108c6b6bf8013639332a`; expira 10/12/2026 17:18:57 UTC. O job package verificou vivoapk, SOURCE_COMMIT, UPSTREAM_COMMIT, LICENSE, ACCEPTANCE e SHA256SUMS. A auditoria consultou logs e metadados, não extraiu independentemente o ZIP; antes de utilizar, verificar o digest do ZIP e todos os checksums internos, incluindo SHA256 do executável, arquitetura ELF e proveniência. Se expirado, reconstruir exclusivamente a partir do SHA aprovado e revalidar a proveniência; não usar pacote antigo nem release bridge.

## Fecho das lacunas de código e evidência CI

| Gate | Resultado |
| --- | --- |
| Snapshot atualizado e migrações upstream 0299–0303 | Integrado; ledger comercial separado, três migrações com checksums |
| Backup/restauro em base partilhada | Bloqueado em runtime comercial; regressão do guarda aprovada; recuperação privada restrita ainda a preparar |
| Login inicial e catálogo | Importação diferida pelo scheduler nativo, uma importação pesada de cada vez, COPY incremental; testes sintéticos de provisionamento/staging aprovados |
| Ciclo comercial | DNS exatos e variantes, sessão/dispositivo, revogação/rotação e Retry-After persistente; autorização local limitada a 24h sem confirmação; integração sintética aprovada |
| Compatibilidade PostgreSQL 16 | Job 144433584432 success; suites database, IPTV, accounts, library, Jellyfin, playback, HLS, source, media, forwarded, XMLTV com race detector |
| FFmpeg | FFmpeg 9.1 upstream pinado e verificado no runner; regressões aprovadas |
| Compilação/segurança/configuração | Job 144433584808 success; não é ensaio de arranque completo do executável |
| Pacote | Job 144447143045 success, sem instalação |

A falha da CI anterior #47146857351 foi corrigida no SHA aprovado: prova de MigrateAs distingue schema original e schema comercial completo, valida ledger, idempotência e recusa de checksum adulterado; prova TOAST lê a relação física no PostgreSQL descartável sem função ausente da v16. Nenhuma migração numerada ou código de runtime foi alterado nessa correção. A nova CI não omitiu as duas suítes com falhas.

## Capacidade e política

A fixture sintética de escala no runner, não a VPS, importou 163466 filmes, 65713 séries e 7611 entradas de TV = 236790. Tempo interno 20,0156 s; base descartável 131431447 bytes (131,4 MB); pico RSS 410744 KiB (~401 MiB), inclui processo de teste/fixture. Não extrapolar diretamente para tráfego real, múltiplos catálogos, WAL, imagens ou FFmpeg concorrente.

A política comercial usa cache Off, cache de leitura de 2 GB decimais, retenção 0, timeshift 0, ambos os preloads desligados, refresh 12h; gravações, backups, trickplay, imagens de capítulos e downloads convertidos desligados. Mantém relay para proteger origem e Direct Play/remux antes de transcode. 2 GB não é limite total de disco. Verificar limpeza real dos segmentos, concorrência, espaço da base e consumo de recursos.

## Higiene e âmbito da revisão

A única fonte vigente de implementação é `third_party/polyfin-core/cmd/polyfin`. A raiz `cmd/`, `internal/`, go.mod/go.sum e dependências bridge, o workflow bridge-ci (disparo automático na main para código bridge, não para alterações documentais) e ramas antigas são recuperação histórica, não fontes de novas builds de instalação. O workflow official-web conserva o pacote oficial Web; não restaurar servidor Jellyfin. Auxiliares one-shot da reconciliação já retirados em dd9fdc6. Não eliminar a recuperação nem fundir a branch candidata antes da aceitação; eliminar legado ativo apenas depois de prova e rollback seguro. Esta revisão só alinha documentação e substitui descrições contraditórias por referências imutáveis ao histórico. Nenhuma alteração ao código aprovado, CI, VPS, tokens, base, serviço ou configurações.

## Gate seguinte — ainda bloqueado

1. Provar arranque completo do executável exato, com PostgreSQL 16 e role restrita num ambiente descartável, healthz e System/Info/Public, encerramento/rearranque e identidade persistente; sem credenciais reais nem tráfego do fornecedor. CI atual prova módulos e migrações, não este arranque completo.
2. Pré-gate VPS somente leitura por Ferrari/REA autorizado: confirmar identidade/hash do binário em serviço, unit/rota/Nginx/TLS, arquitetura, paths/permissões, espaço livre, cgroup, versão e capacidades FFmpeg/ffprobe instalados e Web oficial. Confirmar se são adequados ao núcleo v0.101.1; não instalar nem atualizar dependências globais. O runtime novo exige POLYFIN_DATABASE_URL com search_path exclusivamente vivoapk_native, schema existente com proprietário restrito (não superuser), POLYFIN_SECRET_KEY persistente de 32 bytes, POLYFIN_LISTEN loopback, POLYFIN_DATA_DIR dedicado e POLYFIN_FFMPEG/POLYFIN_FFPROBE/POLYFIN_WEB_DIR compatíveis; mapear configurações existentes sem divulgar valores. Nunca executar o binário de produção com valores por defeito, nem criar segundo cluster/base/serviço.
3. Preparar recuperação privada e reversível do executável/unit/configuração/estado e do schema dedicado, preservar ambos os tokens e sessions.enc. Backup/restauro nativo permanece bloqueado; nenhuma recuperação automática de base partilhada. Preservar catálogo antigo; não copiar tokens/hashes nem impor novo login até autorização. Verificar se favoritos/histórico podem ser preservados sem expor ou reativar sessões.
4. Apenas após aprovação do pré-gate e autorização de instalação, substituir controladamente o serviço existente e validar com subscrição própria autorizada nas aplicações oficiais Jellyfin: login, catálogo completo, cartazes/logos, guia se disponível, TV/filmes/séries/episódios, reprodução/seek/Stop, reabertura, proteção de origem, quotas reais dos dois DNS, revogação em reprodução, latência/qualidade/consumo/limpeza. Nenhuma promessa de zero delay; conversão só quando indispensável. Marcar resultados não testados em Android, iOS, Windows, Samsung e LG.
5. Depois da aceitação real, alinhar main de código, SHA em execução e VPS; higienizar resíduos do bridge comprovadamente dispensáveis. Não executar pedidos antigos nem apagar cofres, configurações ou histórico de recuperação.

Último runtime comprovado documentalmente: bridge a0f085a85c69ae7fd1e05732dfe021edf9030a04 ([REA #47110895240](https://github.com/martaxi-boss/VPS/actions/runs/47110895240)). Importou realmente 236790 entradas, mas o incidente Android posterior mostrou zero cartazes/logos e guia, 503 e reprodução não comprovada. A documentação não é nova observação da VPS; a aceitação real continua NOT_RUN e o deploy NOT_AUTHORIZED. [Auditoria anterior imutável](https://github.com/martaxi-boss/Vivoapk/blob/38f32fac35ba6d68bb70c5c6c28514cd55490111/docs/AUDITORIA_PRE_INSTALACAO_20261203.md) · [Consolidação das correções](https://github.com/martaxi-boss/Vivoapk/blob/99191d8c53fdfb0912ddf870cbee97fd99e278f3/docs/CONSOLIDACAO_PRE_INSTALACAO.md) · [Histórico VPS](https://github.com/martaxi-boss/VPS/blob/0c2a1d694e52608677b33559f11ca49180fafcdf/docs/vivoapk/ETAPA4_20261202.md).
