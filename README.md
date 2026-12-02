# VivoAPK — ligação Xtream Codes ↔ API Jellyfin

**Contrato único: [BOOTSTRAP.md](BOOTSTRAP.md).** O objetivo é uma interface mínima independente, inspirada no sistema de compatibilidade do Polyfin, entre o Mega OTT e as aplicações oficiais Jellyfin. Login na aplicação com `https://serveriptv.duckdns.org` e credenciais Mega OTT; sem servidor Jellyfin original ou Polyfin integral na arquitetura pretendida.

**Estado real:** r542 (servidor Jellyfin + plugin/backend anteriores) mantém-se instalada; r545 não foi ativada e r546 foi inventário sem mutações. A nova arquitetura não foi implementada nem instalada. Desenvolvimento e novas ativações da arquitetura anterior congelados. Limpeza manual parcial em 02/12: retirado o payload redundante r539, 3,28 GiB libertados e quatro serviços ativos conforme capturas do proprietário. Recuperação ativa preservada; a nova arquitetura continua não instalada.

- [Arquitetura pretendida e estado anterior](docs/ARQUITETURA_VIVOAPK.md)
- [Estado instalado e evidência](docs/ESTADO_PRODUCAO.md)
- [Histórico — não executar](docs/ARQUIVO.md)

A branch operacional é `vivoapk/authorized-http-media-20261126`; `main` é o espelho da mesma árvore. Código, instaladores e recuperação da r542 permanecem temporariamente por dependência da produção. Não executar os instaladores anteriores como caminho de desenvolvimento. Usar apenas mecanismos autorizados.
