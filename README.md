# VivoAPK — Jellyfin original

**Único ramo operacional: `main`.**

**Produção — 05/12/2026:** fonte instalada `e0e3826f430cd2d969553190e9547d8809d2864a`, árvore nativa `b3a115535e82d45bad469938ffeb497735b347dc`, binário SHA256 `67b2c83cb3a7ec6a65eee2cce082741c4c2ac67a1a85d3cff169e37855b9a797`. [Instalação](https://github.com/martaxi-boss/VPS/actions/runs/47455614428) 9/9; [higiene independente](https://github.com/martaxi-boss/VPS/actions/runs/47458764212) 14/14, recibo 15906636392: 1 cliente/1 dispositivo, 163561 filmes, 65779 séries, 7610 canais, 0 EPG, zero staging, 29061316608 bytes livres, 57798656 bytes RAM. A aceitação real do Live TV falhou; não declarar resolução. [Correção pendente](https://github.com/martaxi-boss/Vivoapk/actions/runs/47458673549), fonte `021711c4c76ff3444f63b8bc489128bba901b736`, não instalada. `main` é a única referência operacional; o seu código corresponde à versão ativa. As versões anteriores ficam em releases e histórico, não em ramos ativos. Nova instalação apenas após gate.

[Contrato vigente](BOOTSTRAP.md) · [Manifesto de produção](docs/CANDIDATO.json) · [Estado efetivo](docs/ESTADO_PRODUCAO.md) · [Arquivo e recuperação](docs/ARQUIVO.md).

O único núcleo executável é `third_party/polyfin-core/cmd/polyfin` (Polyfin v0.101.1, MIT). O antigo bridge não faz parte da árvore operacional. A VPS utiliza o pacote publicado de hash exato, não um checkout. Não criar ramos adicionais, não instalar um candidato não validado e não reintroduzir o backend antigo.
