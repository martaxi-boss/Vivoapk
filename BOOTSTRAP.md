# BOOTSTRAP — VivoAPK: interface mínima Xtream Codes ↔ API Jellyfin

## 1. Ordem definitiva do proprietário — 01/12/2026

**Único objetivo:** ligar o Mega OTT às aplicações oficiais Jellyfin pelo endereço `https://serveriptv.duckdns.org`, com as próprias credenciais Mega OTT. Não instalar o servidor Jellyfin original nem o Polyfin completo na nova arquitetura. O VivoAPK será apenas a interface de compatibilidade e passagem autorizada, baseada no estudo do sistema independente Polyfin. Esta ordem substitui as ordens anteriores de desenvolvimento do plugin. A instalação existente é histórica, ainda ativa e congelada.

O cliente introduz somente servidor, utilizador e palavra-passe Mega OTT na aplicação oficial Jellyfin. O conector valida a subscrição na origem e fornece um identificador de utilizador e token Jellyfin próprios, automaticamente, sem nova conta manual. A aplicação apresenta TV em direto, filmes, séries, categorias, cartazes, logótipos, temporadas/episódios e guia quando disponíveis, e reproduz no leitor original.

## Ordem posterior do proprietário — 02/12/2026: desinstalação antes de implementar

O proprietário autorizou expressamente a descontinuação e remoção da arquitetura antiga antes de iniciar a nova, aceitando a indisponibilidade IPTV durante a transição. Esta ordem substitui a obrigação anterior de conservar r542 até à migração. Não criar novos backups nem restaurar versões antigas. Retirar apenas os serviços exclusivos `jellyfin-pink.service` e `vivoapk-backend.service`, os binários, plugin, catálogo, metadados, dados nativos, snapshots, pré-restauros, staging, caches e outros resíduos exclusivos da arquitetura anterior, por procedimento de desinstalação autorizado, depois de verificar que não existem dependências de outros projetos, montagens ou processos. A perda do estado local antigo (contas locais, favoritos, histórico) é consequência da remoção do servidor antigo; as subscrições no Mega OTT não devem ser alteradas. Conservar DuckDNS, TLS, configuração de encaminhamento indispensável, credenciais autorizadas protegidas e infraestrutura comum (Nginx, PostgreSQL, SSH, GitHub/Ferrari/REA e restantes projetos). Não apagar configurações ou bases de dados partilhadas, nem segredos necessários. Não utilizar um bypass de bloqueios remotos. Não declarar remoção efetuada sem prova. A última observação do proprietário ainda mostra os quatro serviços ativos, 20G livres e os dois diretórios da arquitetura antiga com 9,7G no total (du -h, valores arredondados). A desinstalação completa está autorizada, mas não confirmada; a nova arquitetura continua não instalada.

## 2. Arquitetura pretendida (a demonstrar antes de instalação)

```text
App oficial Jellyfin
    ↕ HTTPS / API Jellyfin compatível
serveriptv.duckdns.org → conector mínimo VivoAPK
    ↕ API Xtream Codes + media autorizada sob pedido
Mega OTT
```

O DuckDNS é um endereço; algum equipamento deve executar o conector. Uma VPS que só encaminha é possível apenas se a tradução for executada noutro equipamento. Não afirmar compatibilidade integral, armazenamento zero ou latência zero sem evidência. Não modificar as aplicações oficiais, utilizar um leitor alternativo, instalar uma APK, nem recorrer a servidores Jellyfin de terceiros.

**Referências:** [Polyfin v0.100.1](https://github.com/moodiness/polyfin/tree/v0.100.1), [licença MIT](https://github.com/moodiness/polyfin/blob/v0.100.1/LICENSE), código `internal/jellyfin/jellyfin.go`, `users.go`, `system.go`, `browse.go`, `livetv.go`, `playback.go`, `images.go`, `internal/iptv/fetch.go`, `vodserve.go`, `source.go`, e documentação `docs/iptv.md`, `docs/iptv-movies-and-series.md`, `docs/playback.md`. A implementação Polyfin usa PostgreSQL e contas próprias; não prova por si só uma interface sem base de dados de catálogo ou login Xtream direto. Estudar o contrato público e as dependências reais, manter licenças e avisos aplicáveis. Não copiar toda a arquitetura.

## 3. Requisitos e limites

- Autenticação na origem autorizada. Identificadores estáveis e tokens imprevisíveis, proteção de segredos, isolamento por subscrição e dispositivo, expiração/revogação e limites de conexões. Sem validações falsas, bypass de recusas, exposição de credenciais em URLs ao cliente ou logs. Nenhuma sessão de um cliente pode servir dados de outro.
- Servir os pedidos e formatos Jellyfin necessários a todas as aplicações pretendidas. Inventariar os endpoints reais de descoberta, login, bibliotecas, listagens paginadas, pesquisa, imagens, TV/EPG, séries/episódios, reprodução, progresso e Stop. Compatibilidade por plataforma a demonstrar; não inventar respostas nem declarar funcionalidades não implementadas.
- Consultar as listas Xtream autorizadas e traduzi-las. Importação das três secções sem barreiras desnecessárias; detalhes VOD e hierarquia de séries sob pedido. Aproveitar `stream_icon`/`cover`, dados XMLTV/EPG disponíveis. Evitar pedir todas as temporadas ou descarregar todos os cartazes antecipadamente. Sem perda silenciosa de itens nem truncamento apresentado como conclusão.
- Sem servidor Jellyfin, Polyfin integral, PostgreSQL dedicado novo, catálogo persistente paralelo, backups completos de catálogo, armazenamento permanente de media, cache ilimitada ou filas adicionais na nova arquitetura. Estado mínimo de sessão, identificadores e metadados temporários estritamente limitados; documentar RAM/disco, TTL e limites. Se for demonstrada a necessidade de persistência adicional para compatibilidade ou histórico, explicitar antes de a introduzir. O objetivo de cerca de 150 MB de instalação não é medição e não inclui dependências/estado temporário.
- Reproduzir sob pedido, entregar bytes originais quando o cliente suporta o formato, proteger endereços/segredos da origem, fechar transmissão no Stop e não consultar listas ou repetir login a cada mudança de canal. Remux/transcodificação apenas quando imprescindível à compatibilidade, com custo e dependências explicitados. Sem promessa de zero atraso ou zero paragens.
- Antes de alterar a VPS, investigar a fonte e o contrato, construir e verificar fora da VPS; demonstrar viabilidade e consumo com provas concretas. Não voltar ao ciclo de testes sintéticos do player. Não recuperar nem reativar DLL antigas. Sem experiências em produção, reinstalações sucessivas, cópias completas ou arquiteturas simultâneas permanentes.
- Não executar r545 nem outros instaladores do plugin antigo. Não introduzir código da nova solução neste trabalho de higiene documental. A desinstalação prévia da arquitetura antiga está autorizada pela ordem de 02/12 acima; não confundir código GitHub com execução na VPS. Não apagar dados de outros projetos ou credenciais necessárias.
- Trabalhar no GitHub `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`, `main` como espelho por árvore idêntica. Infra `martaxi-boss/VPS`; PINK IPTV apenas referência histórica, sem recuperação de código antigo. Usar mecanismos existentes e autorizados de GitHub Actions/Ferrari/REA, sem ultrapassar bloqueios.
- Aceitação só nas aplicações oficiais, com conta autorizada: login direto, TV e mudança de canal, filme, episódio, imagens/guia, qualidade, Stop, isolamento e expiração. Sem testes de reprodução fabricados. Compilação verde e HTTP 200 não equivalem a aceitação.

## 4. Produção anterior, congelada — última verificação r546, 01/12/2026

**A fonte de verdade é a instalação efetiva, o recibo e os hashes.** [r541](https://github.com/martaxi-boss/VPS/actions/runs/46749964729) preparou o backend; [r542](https://github.com/martaxi-boss/VPS/actions/runs/46750818216) confirmou internamente REA exit 0, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, recibo atualizado, quatro serviços ativos e recuperação verificada. Backend e plugin progressivos estão ativos; zero ensaios do player.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0, 2820/2348 ficheiros oficiais preservados |
| Plugin e backend | `5d0b5b0503762546e1d810875aabc90aa155fed4` |
| SHA256 DLL plugin | `6356fcccff1d5e462c59cfee55c15f30df61d4feda0a09ea75ebda9a56a21a17` |
| Digest backend, 77 ficheiros | `bc133963f2de2567bb324678900c5b0d2c48c2b371b6e472aa15a50f059a3cbf` |
| Adaptador | `a1faebb90b442f00aa5288d5e8676282ff648cde` |
| Compilação/autorização | [46749569734](https://github.com/martaxi-boss/Vivoapk/actions/runs/46749569734), sucesso |
| Validação backend | [46749569897](https://github.com/martaxi-boss/Vivoapk/actions/runs/46749569897), sucesso |
| ZIP do plugin | `34f9000e54853e3bbc6fcc7f5aeb48d839c98e7850d59e155e53116444482899` |
| Blob imutável | `a24cdb226f92fd5d2aa9592348f3ce4ddbd0f68e` |
| Validação adaptador | [46750674947](https://github.com/martaxi-boss/Vivoapk/actions/runs/46750674947), sucesso |
| Transação | `e9cba951d8022274918b0885dcc5e214bab2b0e0`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `c68f3f3d6b79b441b9658e6b7afbf8c19c0a6532f90c9ce92fa0ae46df99380d` |

Núcleo e Web oficiais preservados, adaptador temporário removido, manifesto e cópias de controlo da recuperação ativa verificados; journal anterior preservado. Espaço livre após r542: 18.251.087.872 bytes. A verificação de acesso anónimo à nova rota privada passou. O relatório não certificou a amostra de imagem nativa (anonymous_native_artwork_denied=false, sem demonstração de acesso indevido). Aceitação do catálogo completo, imagens/EPG e reprodução real continua pendente. Não reinstalar por rotina.

**Bloqueio operacional r545 (01/12/2026, 21:54 UTC):** [execução GitHub](https://github.com/martaxi-boss/VPS/actions/runs/46753938007) verde na infraestrutura, mas o relatório REA devolveu `completed=false`, `production_activation=false`, `reason=snapshot_space_or_budget`, `rolled_back=false`, quatro serviços ativos, journal anterior intacto e adaptador temporário removido. A correção de imagens candidata `c8f2d2ad041fa08c94023d9499fc8c7fd047f67e` passou [compilação e autorização](https://github.com/martaxi-boss/Vivoapk/actions/runs/46753385821); o adaptador `684ff9e8acb7eb518832b099ac9c159c11a478ac` passou [proteções](https://github.com/martaxi-boss/Vivoapk/actions/runs/46753806658). Não foi instalada. O estado ativo continua r542. A reserva exigida inclui 8 GiB livres mais três vezes o tamanho lógico do snapshot e 256 MiB. Não baixar essa proteção, repetir a instalação sem capacidade comprovada ou criar novos snapshots por rotina. A remoção de recuperação redundante anteriormente solicitada foi bloqueada pela verificação de segurança; manter os dados intactos até existir classificação segura e execução permitida.

## 5. Higiene e migração

Em 01/12/2026, o proprietário substituiu a arquitetura baseada no plugin Jellyfin e backend por uma ordem de desenvolvimento de interface autónoma compatível com a API Jellyfin, inspirada na implementação independente do Polyfin. Na ordem de 01/12, a produção r542 permanecia congelada até migração autorizada e comprovada; essa regra foi substituída pela autorização de desinstalação de 02/12. A r545 foi recusada por `snapshot_space_or_budget`; r546 foi apenas inventário (REA exit 0, zero mutações). O recibo e a DLL r542 foram confirmados inalterados. Não instalar r545, não retomar a importação no servidor anterior, não gerar novos snapshots completos. Antes da intervenção manual de 02/12, a higienização física dos backups não tinha sido efetuada: a operação remota anterior foi bloqueada pela ferramenta. Não contornar o bloqueio. Não declarar VPS limpa ou versão nova instalada. Preservar segredos necessários e outros projetos; a conservação de dados locais da arquitetura antiga deixou de ser obrigatória pela ordem de 02/12. O inventário encontrou 3.537.649.664 + 3.537.661.952 bytes em dois snapshots completos (anterior r539 e ativo r542), 10 árvores de staging e uma pasta pre-restore; 17.846.816.768 bytes livres na observação, não medição atual. Não confundir inventário com autorização de remoção.

Histórico anterior preservado em [BOOTSTRAP antes da mudança](https://github.com/martaxi-boss/Vivoapk/blob/9c9e6ef4bc3ae831d709453092123210e5636b87/BOOTSTRAP.md), [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md) e [ARQUIVO.md](docs/ARQUIVO.md). É evidência, não trabalho a retomar. A partir de agora a orientação funcional é exclusivamente a arquitetura da secção 2.


**Atualização de 02/12/2026 — limpeza manual confirmada por capturas do ConnectBot do proprietário:** os payloads data/config do snapshot anterior r539 (`2f6ef682f64d93102f6b034c6c421079f5636b0f`) foram retirados pelo proprietário; o comando reportou 3,28 GiB libertados e preservação dos manifestos e marcadores de retirada. `df -h /` passou de 78% (16G disponíveis) para 74% (20G disponíveis); `systemctl is-active jellyfin-pink vivoapk-backend nginx postgresql` devolveu active quatro vezes. A recuperação r542 foi preservada pelo comando. Não houve nova implantação nem confirmação de reprodução. Inventário posterior: backups VivoAPK 3,6G, dados Jellyfin 3,5G, `.vivoapk-prerestore-27e5960d977bacf7` 1,6G, native-release-stage 295M, native-presentation-stage 245M, logs 109M, cache 25M (valores arredondados de `du -h`). A limpeza física é parcial; as dependências da cópia pré-restauro e das pastas de staging ainda não estão verificadas. Evidência fornecida pelo proprietário, não uma execução REA nem uma nova verificação dos hashes.
