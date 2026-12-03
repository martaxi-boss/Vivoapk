# Estado efetivo — VivoAPK

## Estado vigente único — 03/12/2026, 17:19 UTC

**Candidato aprovado no GitHub; instalação na VPS NÃO AUTORIZADA.** Núcleo original Polyfin v0.101.1 incorporado no VivoAPK; referência de código `99191d8c53fdfb0912ddf870cbee97fd99e278f3`, branch `vivoapk/native-preflight-20261203`. [CI #47156975081](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081) completa e verde; [artefacto #15754165940](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081/artifacts/15754165940) amd64 publicado com checksums e proveniência. Nenhuma nova medição real, alteração na VPS ou aceitação nas apps. O último runtime comprovado continua o bridge a0f085a85c69ae7fd1e05732dfe021edf9030a04 (REA #47110895240); não reinstalar ou recuperar bridge, PINK ou bb9e847. A arquitetura anterior fica exclusivamente como recuperação até aceitação.

- A revisão de código e pacote está concluída nos testes executados. Teste sintético: 236790 entradas, 20,02 s, 131431447 bytes de base, 410744 KiB de pico RSS. Não são medições da VPS.
- Próximo gate: arranque completo em ambiente descartável e pré-gate VPS exclusivamente de leitura, validação do pacote e preparação privada de recuperação. Só depois de aprovação e autorização de instalação, aceitação real; só depois desta, promoção e limpeza definitiva do legado. Não executar ordens históricas nem confundir código aprovado com produção.

Última evidência de runtime: [REA #47110895240](https://github.com/martaxi-boss/VPS/actions/runs/47110895240) confirmou 163466 filmes, 65713 séries, 7611 canais, serviço ativo e descoberta HTTPS 200; base 125877271 bytes, schema antigo 117096448 bytes, projeto 311468032 bytes, cache 4096 bytes; nenhuma nova medição nesta revisão. Incidente posterior [REA #47113247235](https://github.com/martaxi-boss/VPS/actions/runs/47113247235) e [#47113659797](https://github.com/martaxi-boss/VPS/actions/runs/47113659797): zero cartazes/logos e guia; playback real não confirmado. Não atribuir esses problemas ao candidato nativo ainda não instalado.

[AUDITORIA FINAL](AUDITORIA_FINAL_GITHUB_20261203.md). [Registo anterior integral](https://github.com/martaxi-boss/Vivoapk/blob/99191d8c53fdfb0912ddf870cbee97fd99e278f3/docs/ESTADO_PRODUCAO.md). Manter recuperação até aceitação, não executar ações antigas.
