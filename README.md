# VivoAPK — ligação Xtream Codes ↔ API Jellyfin

**Contrato único: [BOOTSTRAP.md](BOOTSTRAP.md).** O objetivo é uma interface mínima independente, inspirada no sistema de compatibilidade do Polyfin, entre o Mega OTT e as aplicações oficiais Jellyfin. Login na aplicação com `https://serveriptv.duckdns.org` e credenciais Mega OTT; sem servidor Jellyfin original ou Polyfin integral na arquitetura pretendida.

**Estado real:** r542 (servidor Jellyfin + plugin/backend anteriores) mantém-se instalada; r545 não foi ativada e r546 foi inventário sem mutações. A nova arquitetura não foi implementada nem instalada. Desenvolvimento e novas ativações da arquitetura anterior congelados. Limpeza manual parcial em 02/12: retirado o payload redundante r539, 3,28 GiB libertados e quatro serviços ativos conforme capturas do proprietário. Recuperação ativa preservada; a nova arquitetura continua não instalada.

- [Arquitetura pretendida e estado anterior](docs/ARQUITETURA_VIVOAPK.md)
- [Estado instalado e evidência](docs/ESTADO_PRODUCAO.md)
- [Histórico — não executar](docs/ARQUIVO.md)

A branch operacional é `vivoapk/authorized-http-media-20261126`; `main` é o espelho da mesma árvore. Código, instaladores e recuperação da r542 são históricos, não devem voltar a ser utilizados. A desinstalação prévia foi autorizada em 02/12; execução ainda não confirmada. Não executar os instaladores anteriores como caminho de desenvolvimento. Usar apenas mecanismos autorizados.


## Ordem posterior do proprietário — 02/12/2026: desinstalação antes de implementar

O proprietário autorizou expressamente a descontinuação e remoção da arquitetura antiga antes de iniciar a nova, aceitando a indisponibilidade IPTV durante a transição. Esta ordem substitui a obrigação anterior de conservar r542 até à migração. Não criar novos backups nem restaurar versões antigas. Retirar apenas os serviços exclusivos `jellyfin-pink.service` e `vivoapk-backend.service`, os binários, plugin, catálogo, metadados, dados nativos, snapshots, pré-restauros, staging, caches e outros resíduos exclusivos da arquitetura anterior, por procedimento de desinstalação autorizado, depois de verificar que não existem dependências de outros projetos, montagens ou processos. A perda do estado local antigo (contas locais, favoritos, histórico) é consequência da remoção do servidor antigo; as subscrições no Mega OTT não devem ser alteradas. Conservar DuckDNS, TLS, configuração de encaminhamento indispensável, credenciais autorizadas protegidas e infraestrutura comum (Nginx, PostgreSQL, SSH, GitHub/Ferrari/REA e restantes projetos). Não apagar configurações ou bases de dados partilhadas, nem segredos necessários. Não utilizar um bypass de bloqueios remotos. Não declarar remoção efetuada sem prova. A última observação do proprietário ainda mostra os quatro serviços ativos, 20G livres e os dois diretórios da arquitetura antiga com 9,7G no total (du -h, valores arredondados). A desinstalação completa está autorizada, mas não confirmada; a nova arquitetura continua não instalada.
