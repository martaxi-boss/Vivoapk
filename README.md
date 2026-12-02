# VivoAPK — ligação Xtream Codes ↔ API Jellyfin

**Contrato único: [BOOTSTRAP.md](BOOTSTRAP.md).** Interface mínima autónoma, inspirada no sistema Polyfin, entre o Mega OTT e aplicações oficiais Jellyfin. Login na aplicação com `https://serveriptv.duckdns.org` e credenciais Mega OTT. Sem instalar Jellyfin Server ou Polyfin integral.

**Estado em 02/12/2026:** a desinstalação da arquitetura anterior foi executada pelo proprietário; 29G livres e 60% de ocupação, Nginx e PostgreSQL ativos. Removidos os ficheiros exclusivos da antiga implementação dos ramos de trabalho GitHub. Não há novo conector instalado. IPTV temporariamente indisponível. A remoção comprovada abrange as instalações dedicadas, não uma auditoria integral do host ou do PostgreSQL partilhado. Ver o Bootstrap para limites e regras.

- [Arquitetura pretendida](docs/ARQUITETURA_VIVOAPK.md)
- [Estado e evidência](docs/ESTADO_PRODUCAO.md)
- [Histórico — não executar](docs/ARQUIVO.md)

A branch operacional é `vivoapk/authorized-http-media-20261126`; `main` espelha a mesma árvore. O código antigo permanece apenas no histórico; não recuperar nem executar os instaladores anteriores. 

## Nova base do conector (não instalada)

[Estudo do Polyfin, limites e gate de produção](docs/IMPLEMENTACAO_20261202.md). O código Go está em `cmd/vivoapk` e `internal/bridge`; não é ainda uma release para reprodução ou implantação. A CI verifica somente o contrato offline.

**CI verificada:** [#46778746410](https://github.com/martaxi-boss/Vivoapk/actions/runs/46778746410), compilação 6 697 122 bytes e testes offline PASS. Produção bloqueada até completar e aceitar as funcionalidades reais; não alterar a VPS nesta fase.
