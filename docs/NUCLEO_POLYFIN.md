# Núcleo Polyfin nativo — candidato validado, NÃO instalado

## Estado vigente único — 03/12/2026, 17:19 UTC

**Candidato aprovado no GitHub; instalação na VPS NÃO AUTORIZADA.** Núcleo original Polyfin v0.101.1 incorporado no VivoAPK; referência de código `99191d8c53fdfb0912ddf870cbee97fd99e278f3`, branch `vivoapk/native-preflight-20261203`. [CI #47156975081](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081) completa e verde; [artefacto #15754165940](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081/artifacts/15754165940) amd64 publicado com checksums e proveniência. Nenhuma nova medição real, alteração na VPS ou aceitação nas apps. O último runtime comprovado continua o bridge a0f085a85c69ae7fd1e05732dfe021edf9030a04 (REA #47110895240); não reinstalar ou recuperar bridge, PINK ou bb9e847. A arquitetura anterior fica exclusivamente como recuperação até aceitação.

- A revisão de código e pacote está concluída nos testes executados. Teste sintético: 236790 entradas, 20,02 s, 131431447 bytes de base, 410744 KiB de pico RSS. Não são medições da VPS.
- Próximo gate: arranque completo em ambiente descartável e pré-gate VPS exclusivamente de leitura, validação do pacote e preparação privada de recuperação. Só depois de aprovação e autorização de instalação, aceitação real; só depois desta, promoção e limpeza definitiva do legado. Não executar ordens históricas nem confundir código aprovado com produção.

Snapshot upstream v0.101.1, commit 0d5f5adbf1f13b9355c74187268a9356531df80e. 3620 dos 3643 blobs originais intactos, 23 modificados e 21 acrescentados. [Auditoria final](AUDITORIA_FINAL_GITHUB_20261203.md) · [Histórico da integração e correções](https://github.com/martaxi-boss/Vivoapk/blob/99191d8c53fdfb0912ddf870cbee97fd99e278f3/docs/NUCLEO_POLYFIN.md).
