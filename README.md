# VivoAPK — Jellyfin original

**Único ramo operacional: `main`.**

**Produção — 11/12/2026:** fonte instalada `937214bbf8b4bf826029364f0f97e749a19a847f`, árvore nativa `fd39177b034686255fe0b0dc204c896ccdd19478`, binário SHA256 `8d753415e106d776a34e90c250694fbaea34125fa329cf667c1315f07e22956e`. [CI, smoke, recuperação e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48864193282) 6/6 PASS. Instalação manual pelo proprietário via ConnectBot, comprovada por resultado terminal: hashes do pacote, executável instalado e processo ativo OK; HTTPS, Nginx, PostgreSQL e recuperação verificados. [Recibo](docs/RECIBO_INSTALACAO.json). Auditoria independente pós-instalação pendente; aceitação real dos canais NOT_RUN. `main` é o único ramo operacional.

**Higiene anterior à instalação — 11/12/2026:** [auditoria de caminhos](https://github.com/martaxi-boss/VPS/actions/runs/48863365758) 10/10 e [higiene física](https://github.com/martaxi-boss/VPS/actions/runs/48864675257) 6/6; retirados 113 pedidos, 11 workflows, 32 scripts/testes e 42 branches históricas comuns do PINK. Duas referências reservadas de assinatura/custódia preservadas. Não confundir estas medições com auditoria da nova versão.

[Contrato vigente](BOOTSTRAP.md) · [Manifesto de produção](docs/CANDIDATO.json) · [Estado efetivo](docs/ESTADO_PRODUCAO.md) · [Arquivo e recuperação](docs/ARQUIVO.md).

O único núcleo executável é `third_party/polyfin-core/cmd/polyfin` (Polyfin v0.101.1, MIT). O antigo bridge não faz parte da árvore operacional. A VPS utiliza o pacote publicado de hash exato, não um checkout. Não criar ramos adicionais, não instalar um candidato não validado e não reintroduzir o backend antigo.
