# VivoAPK — Jellyfin original

**Único ramo operacional: `main`.**

**Produção — 11/12/2026:** fonte instalada `ca49164ab256cd2671dcbad5ed7f4b2144091795`, árvore nativa `0ad20d562925cc944d2ab4b3573d4bd6743dc254`, binário SHA256 `74f1befa77c439f256469bd3ec17da64622222a7c95fab86de6727e47d8b0678`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48873673742) 6/6 PASS. [Instalação controlada Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48887051748) 10/10 PASS às 22:14:48 UTC: binário ativo, HTTPS, apresentação Web Canais, catálogo inalterado, configuração e serviços preservados, recuperação validada, temporários removidos. Auditoria independente pós-instalação [48887265983](https://github.com/martaxi-boss/VPS/actions/runs/48887265983) 16/16 PASS: binário ativo, apresentação Web Canais local/pública, catálogo preservado, recuperações verificadas, zero aliases, caminhos operacionais antigos e staging. Pedidos de instalação e auditoria retirados do repositório VPS. Aceitação real dos clientes NOT_RUN; não declarar Live TV resolvido antes de prova real. Único ramo operacional `main`.

**Higiene anterior à instalação — 11/12/2026:** [auditoria de caminhos](https://github.com/martaxi-boss/VPS/actions/runs/48863365758) 10/10 e [higiene física](https://github.com/martaxi-boss/VPS/actions/runs/48864675257) 6/6; retirados 113 pedidos, 11 workflows, 32 scripts/testes e 42 branches históricas comuns do PINK. Duas referências reservadas de assinatura/custódia preservadas. Não confundir estas medições com auditoria da nova versão.

**Apresentação Live TV:** a versão instalada aplica a rota nativa Canais (`tab=2`) e apresentação Mega OTT (Live TV) no ponto de extensão Web do Polyfin. O leitor e bundles oficiais Jellyfin mantêm-se. Validação de navegação simulada e atualização/reinício/recuperação PASS; a interface dos clientes nativos independentes e a reprodução real ainda precisam de aceitação. Nenhum novo teste real solicitado antes de fechar a auditoria técnica.

[Contrato vigente](BOOTSTRAP.md) · [Manifesto de produção](docs/CANDIDATO.json) · [Estado efetivo](docs/ESTADO_PRODUCAO.md) · [Arquivo e recuperação](docs/ARQUIVO.md).

O único núcleo executável é `third_party/polyfin-core/cmd/polyfin` (Polyfin v0.101.1, MIT). O antigo bridge não faz parte da árvore operacional. A VPS utiliza o pacote publicado de hash exato, não um checkout. Não criar ramos adicionais, não instalar um candidato não validado e não reintroduzir o backend antigo.
