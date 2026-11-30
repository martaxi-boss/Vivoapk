# VivoAPK — ligação direta compatível com Jellyfin original

**Regra única: [BOOTSTRAP.md](BOOTSTRAP.md).** O cliente abre a aplicação oficial Jellyfin, introduz `https://serveriptv.duckdns.org`, o utilizador e a palavra-passe Mega OTT. O conector fornece autenticação, catálogo, metadados e fontes autorizadas; apresentação e reprodução pertencem ao Jellyfin original.

Produção confirmada: Jellyfin 12.4 original [r508](https://github.com/martaxi-boss/VPS/actions/runs/46521593674), plugin [r513](https://github.com/martaxi-boss/VPS/actions/runs/46526947629). O catálogo tem imagens em falta e não foi aceite pelo proprietário. A única tarefa funcional pendente é simplificar a ligação de catálogo e imagens usando as referências já disponíveis na origem.

- [Estado instalado e referências de recuperação](docs/ESTADO_PRODUCAO.md)
- [Arquitetura única](docs/ARQUITETURA_VIVOAPK.md)
- [Arquivo histórico — não executar](docs/ARQUIVO.md)

A branch de implantação é `vivoapk/authorized-http-media-20261126`, com revisões imutáveis verificadas. Não misturar código de branches antigas. `backend/` e `jellyfin-auth/Vivoapk.Jellyfin.Auth/` contêm a fonte ativa. `infra/` conserva os mecanismos necessários de instalação e recuperação. Não utilizar módulos históricos como novos instaladores. Os workflows ativos limitam-se à compilação e verificações de autorização/segurança; não existem workflows automáticos de ensaios do player.
