# VivoAPK — Mega OTT/Xtream autorizado ↔ Jellyfin original

**Estado vigente — 04/12/2026, 13:08 UTC:** `0587a3fcfad2b11eecb59a10f0a347342b3febdf` instalado e ativo; árvore nativa `9bf468a475a8a7e2ca6c0d4fd86d505a01d3db9a`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47332377424), [smoke exato upgrade/rollback](https://github.com/martaxi-boss/Vivoapk/actions/runs/47337868228), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47338860434), [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47339280087) e [higiene pós-atualização](https://github.com/martaxi-boss/VPS/actions/runs/47340844349) SUCCESS. Resultado REA interno exit 0/pass=true, 15/15 checks, nenhum staging, 0 mutações. Aceitação real da versão 0587a3f ainda NOT_RUN.

**Referência única:** [manifesto de produção](docs/CANDIDATO.json) · [BOOTSTRAP](BOOTSTRAP.md) · [estado de produção](docs/ESTADO_PRODUCAO.md). Fonte exata `0587a3fcfad2b11eecb59a10f0a347342b3febdf`; ramo canónico `vivoapk/release-candidate-20261204`. Não utilizar `main` nem o bridge histórico como versão operacional.

Apps originais Jellyfin via https://serveriptv.duckdns.org; núcleo Polyfin v0.101.1 integrado e adaptações comerciais de autenticação, DNS, quotas e isolamento; PostgreSQL existente com schema dedicado. Sem segundo servidor, APK/leitor/painel, novo PostgreSQL ou media armazenada permanentemente.

Código nativo exclusivamente em `third_party/polyfin-core/cmd/polyfin`. A árvore neste ramo é idêntica à da fonte executável validada. Usar pacote exato com hash confirmado, não recompilar/reinstalar só porque a documentação mudou. [Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Núcleo e proveniência](docs/NUCLEO_POLYFIN.md) · [Arquivo e recuperação](docs/ARQUIVO.md) · [Contrato de aceitação](docs/ACEITACAO_20261204.md).

A versão c08eab1 permanece exclusivamente como recuperação, com [manifesto e recibo preservados](docs/archive/c08eab1/RECIBO_CONSOLIDACAO.json). Próximo passo: aceitação Live TV real no Jellyfin, sem modificar produção durante os ensaios. Não declarar 100% funcional sem provas.
