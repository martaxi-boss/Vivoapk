# Consolidação pré-instalação — resultado final da CI

## Estado vigente único — 03/12/2026

**Candidato aprovado no GitHub e arranque isolado validado; instalação na VPS NÃO AUTORIZADA.** Núcleo original Polyfin v0.101.1, código `99191d8c53fdfb0912ddf870cbee97fd99e278f3`, branch `vivoapk/native-preflight-20261203`. [CI #47156975081](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081) verde; [artefacto #15754165940](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081/artifacts/15754165940) verificado integralmente, executável 62685344 bytes, SHA256 e32600ae5b68b18d9a435d0cffd7e66850b98226a54819ccf2b7270b288321a9. [Smoke #47163294102](https://github.com/martaxi-boss/Vivoapk/actions/runs/47163294102) verde com dois arranques, identidade persistente, PostgreSQL 16 restrito, Web/FFmpeg oficiais e limpeza do runner. Sem aceitação real nas apps.

- Teste sintético anterior: 236790 entradas, 20,02 s, 131431447 bytes de base, 410744 KiB de pico RSS. Não são medições da VPS.
- Pré-gate VPS exclusivamente de leitura concluído nos [REA #47163199807](https://github.com/martaxi-boss/VPS/actions/runs/47163199807) e [#47163638914](https://github.com/martaxi-boss/VPS/actions/runs/47163638914): serviço bridge a0f085a85c69ae7fd1e05732dfe021edf9030a04 continua ativo, PostgreSQL 16.15, role restrita, proxy loopback/HTTPS e dependências presentes, 30298656768 bytes livres; recuperação existente verificada. Nenhuma alteração de produção. Não reinstalar bridge, PINK ou bb9e847.
- Próximo gate, sujeito a autorização expressa: preparar schema nativo isolado e configuração POLYFIN_* (ambos ausentes), executar recuperação privada verificável antes de qualquer troca e validar a instalação e apps reais. A arquitetura anterior fica exclusivamente como recuperação até aceitação. [Pré-gate, evidências e recuperação](PRE_GATE_VPS_20261203.md). Não executar ordens históricas nem confundir código aprovado com produção.

[Auditoria final e gates](AUDITORIA_FINAL_GITHUB_20261203.md). [Registo integral das correções e da CI anterior](https://github.com/martaxi-boss/Vivoapk/blob/99191d8c53fdfb0912ddf870cbee97fd99e278f3/docs/CONSOLIDACAO_PRE_INSTALACAO.md).
