# VivoAPK — ligação Xtream Codes ↔ API Jellyfin

[BOOTSTRAP.md](BOOTSTRAP.md) é o contrato único. Interface Go especializada baseada em mecanismos comprovados do Polyfin v0.100.1: login Mega OTT com https://serveriptv.duckdns.org nas aplicações oficiais Jellyfin. Sem Jellyfin Server, Polyfin integral, outra APK ou painel.

[Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Implementação corrente e divergências](docs/IMPLEMENTACAO_20261202.md) · [Estado de produção](docs/ESTADO_PRODUCAO.md) · [Histórico não executável](docs/ARQUIVO.md).

A arquitetura anterior foi desinstalada em 02/12/2026. Não há novo conector instalado. A CI verifica contrato offline, não compatibilidade real. Revisão atual corrige as cinco divergências de limites antes de prosseguir; produção bloqueada.

Branch operacional: vivoapk/authorized-http-media-20261126; main espelha a mesma árvore. Não recuperar instaladores antigos, nem reativar serviços históricos.
