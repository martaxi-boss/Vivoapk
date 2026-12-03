# VivoAPK — ligação Xtream Codes ↔ API Jellyfin

[BOOTSTRAP.md](BOOTSTRAP.md) é o contrato vinculativo, atualizado em 03/12/2026. Objetivo: ligação especializada Mega OTT às aplicações oficiais Jellyfin por https://serveriptv.duckdns.org, reutilizando os mecanismos originais Polyfin v0.100.1, incluindo catálogo persistente no PostgreSQL partilhado da VPS, sem servidor novo ou Polyfin integral, outra APK/leitor/painel.

[Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Estado efetivo](docs/ESTADO_PRODUCAO.md) · [Implementação e divergências históricas](docs/IMPLEMENTACAO_20261202.md) · [Histórico não executável](docs/ARQUIVO.md).

**Estado atual:** VPS com candidato 7b8f8e1 em aceitação controlada; candidato de código fdccb62 com Contract e Media verdes, não instalado. O catálogo atual ainda é RAM. A primeira componente SQL VOD original está em `internal/polyfiniptv`; não está ligada ao conector. Migração completa, sincronização e cache autorizadas ainda pendentes. Não confundir a atualização deste contrato com implantação. CI local não certifica clientes reais nem acesso a conteúdos Mega OTT.

Manter Web/FFmpeg oficiais, autenticação por subscrição, dois tokens/cofres e DNS protegidos. Usar apenas mecanismos autorizados de entrega. Não recuperar instaladores ou serviços PINK. Provas detalhadas de compatibilidade e segurança anteriores permanecem no histórico.

Branches operacionais: main e vivoapk/authorized-http-media-20261126. Alinhar código e VPS após gate integrado e aceitação real. 
