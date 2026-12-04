# VivoAPK — Mega OTT/Xtream autorizado ↔ aplicações Jellyfin oficiais

[BOOTSTRAP.md](BOOTSTRAP.md) é o contrato vinculativo. O VivoAPK integra o núcleo independente Polyfin v0.101.1 num único executável, com adaptações comerciais de autenticação, DNS, isolamento, quotas e persistência privada. Jellyfin Web e apps originais. PostgreSQL existente com schema dedicado; sem outro servidor, APK ou leitor.

## Estado atual — 04/12/2026

**NO-GO VPS.** Revisão nativa `844ebc1c1e1b1370b3032c8de61a14deb788d947`, branch `vivoapk/native-preflight-20261203`, CI [#47225509827](https://github.com/martaxi-boss/Vivoapk/actions/runs/47225509827) e smoke [#47232679470](https://github.com/martaxi-boss/Vivoapk/actions/runs/47232679470) verdes. A [auditoria de alinhamento](docs/AUDITORIA_ALINHAMENTO_20261204.md) identifica lacunas ainda por fechar; não confundir CI com aceitação real. [Estado efetivo](docs/ESTADO_PRODUCAO.md) contém pacote exato e medições. Não alterar VPS, cofres/tokens ou serviço existente sem autorização expressa.

Servidor para clientes: https://serveriptv.duckdns.org; mesmas credenciais individuais Mega OTT em Android/iOS/Windows/Samsung/LG. DNS atribuído selecionado internamente; quota comum por subscrição. Listas iguais reutilizam armazenamento, mas IDs e dados pessoais por DNS ainda não estão unificados.

[Aquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Núcleo e proveniência](docs/NUCLEO_POLYFIN.md) · [Arquivo histórico](docs/ARQUIVO.md). Build candidato exclusivamente em third_party/polyfin-core; bridge da raiz e main são recuperação, não build vigente. Não promover versões antigas.
