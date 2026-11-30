# VivoAPK — índice de produção

**Atenção: esta branch main conserva desenvolvimento histórico e não corresponde à versão atualmente instalada. Não implantar a main.**

A produção foi migrada para Jellyfin 12.4 original em 30/11/2026, [r508](https://github.com/martaxi-boss/VPS/actions/runs/46521593674).

- [Branch operacional e código ativo](https://github.com/martaxi-boss/Vivoapk/tree/vivoapk/authorized-http-media-20261126)
- [Manifesto atualizado da instalação](https://github.com/martaxi-boss/Vivoapk/blob/vivoapk/authorized-http-media-20261126/docs/ESTADO_PRODUCAO.md)
- [Contrato de arquitetura](https://github.com/martaxi-boss/Vivoapk/blob/vivoapk/authorized-http-media-20261126/BOOTSTRAP.md)
- [Plugin efetivamente instalado — fonte imutável](https://github.com/martaxi-boss/Vivoapk/tree/1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4/jellyfin-auth)
- [Backend efetivamente instalado — fonte imutável](https://github.com/martaxi-boss/Vivoapk/tree/68f6496116c3ebcc24b222ea716b14bfdd1efd0a/backend)

O cliente utiliza apenas a aplicação oficial Jellyfin, servidor `https://serveriptv.duckdns.org`, utilizador e palavra-passe Mega OTT. Sem APK ou leitor adicional. A VPS preserva o Jellyfin e o backend autorizado, com qualidade original sempre que a app suporta DirectPlay.

A main tinha 128 commits exclusivos e a branch operacional 256 exclusivos na comparação anterior à higienização. O histórico é preservado, sem reset, force-push ou merge automático. A documentação antiga nesta branch descreve fases de desenvolvimento, não a situação de produção. O catálogo integral e as aplicações físicas ainda necessitam de confirmação.

README anterior: [revisão histórica](https://github.com/martaxi-boss/Vivoapk/blob/3e8abda2b922e24541ee5449c257757b2e9f9385/README.md).
