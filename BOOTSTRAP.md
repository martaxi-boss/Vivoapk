# BOOTSTRAP — VivoAPK: interface mínima Xtream Codes ↔ API Jellyfin

## 1. Ordem definitiva do proprietário — 02/12/2026

**Único objetivo:** ligar o Mega OTT às aplicações oficiais Jellyfin pelo endereço `https://serveriptv.duckdns.org`, com as próprias credenciais Mega OTT. Não instalar o servidor Jellyfin original nem o Polyfin completo. O VivoAPK será apenas a interface de compatibilidade e passagem autorizada, baseada no estudo do sistema independente Polyfin.

O cliente introduz somente servidor, utilizador e palavra-passe Mega OTT na aplicação oficial Jellyfin. O conector valida a subscrição na origem e fornece um identificador de utilizador e token Jellyfin próprios, automaticamente, sem nova conta manual. A aplicação apresenta TV em direto, filmes, séries, categorias, cartazes, logótipos, temporadas/episódios e guia quando disponíveis, e reproduz no leitor original.

A ordem de 02/12 determinou a desinstalação da arquitetura anterior antes de implementar a nova, aceitando indisponibilidade temporária. A intervenção foi executada pelo proprietário. Não existem motivos para reativar o plugin antigo, repor o catálogo antigo ou restaurar a r542. Conservar apenas infraestrutura partilhada e segredos necessários, não criar backups completos de catálogo.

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
- Não executar r545 nem outros instaladores do plugin antigo. Iniciar a nova implementação somente a partir do contrato e das referências atuais, sem reutilizar a árvore de código antiga. A desinstalação prévia foi executada pelo proprietário em 02/12 e registada abaixo; não reinstalar ou restaurar o servidor antigo. Não apagar dados de outros projetos ou credenciais necessárias.
- Trabalhar no GitHub `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`, `main` como espelho por árvore idêntica. Infra `martaxi-boss/VPS`; PINK IPTV apenas referência histórica, sem recuperação de código antigo. Usar mecanismos existentes e autorizados de GitHub Actions/Ferrari/REA, sem ultrapassar bloqueios.
- Aceitação só nas aplicações oficiais, com conta autorizada: login direto, TV e mudança de canal, filme, episódio, imagens/guia, qualidade, Stop, isolamento e expiração. Sem testes de reprodução fabricados. Compilação verde e HTTP 200 não equivalem a aceitação.

## Desinstalação executada — 02/12/2026

Evidência: captura do ConnectBot apresentada pelo proprietário após execução do bloco de desinstalação às 00:12 (hora mostrada no telefone). O script, com interrupção em caso de erro, desativou e parou `jellyfin-pink.service` e `vivoapk-backend.service`, eliminou `/srv/projects/Vivoapk` e os conteúdos de `/srv/projects/jellyfin-server` exceto `acme` e `secrets`, removeu as duas unidades dedicadas e efetuou daemon-reload. O terminal confirmou a remoção dos dois links de arranque, `nginx -t` bem-sucedido e Nginx e PostgreSQL ativos. O disco mostrou 72G totais, 43G usados, 29G livres, 60% de ocupação (valores arredondados de df -h); no início da limpeza eram 16G livres e 78%. Antes desta desinstalação o proprietário já tinha retirado a cópia r539, libertando 3,28 GiB.

A arquitetura r542 deixou de estar instalada no âmbito removido. Catálogo nativo, backups, pré-restauro, staging, binários, plugin e backend existentes nos diretórios retirados deixam de ser recursos de recuperação. Não restaurar nem reativar. À data da desinstalação, a nova interface ainda não estava implementada nem instalada.

**Limites da prova original:** a captura foi apresentada pelo proprietário. A auditoria independente posterior foi concluída às 00:17 UTC, ver certificação abaixo. Não foi feita inspeção exaustiva de todo o host, de bases de dados individuais no PostgreSQL partilhado, nem de resíduos fora dos dois diretórios. Foram deliberadamente preservados ACME, secrets, infraestrutura partilhada e configuração Nginx. A rota antiga pode continuar a apontar para um socket já inexistente; só deverá ser ligada ao conector novo quando este estiver pronto, preservando DuckDNS e TLS. O IPTV está temporariamente indisponível. Não apagar bases de dados, credenciais ou configurações partilhadas sem prova de propriedade exclusiva. Não alegar que a VPS inteira está livre de resíduos ou que a nova solução funciona.

**Higiene GitHub:** a árvore de trabalho deixa de conter os 139 ficheiros exclusivos dos workflows, backend, infra de implantação antiga e plugin Jellyfin (`.github/`, `backend/`, `infra/`, `jellyfin-auth/`). Permanecem no histórico Git, na [revisão imediatamente anterior](https://github.com/martaxi-boss/Vivoapk/tree/2efca370648dbbff129f3adaf1debd12523e8327), apenas como evidência; não são ponto de partida para a nova implementação. Nenhum novo backup de disco criado. As duas branches devem partilhar a mesma árvore.

Histórico e provas anteriores: [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md), [ARQUIVO.md](docs/ARQUIVO.md), [BOOTSTRAP anterior à desinstalação](https://github.com/martaxi-boss/Vivoapk/blob/2efca370648dbbff129f3adaf1debd12523e8327/BOOTSTRAP.md). A partir de agora a orientação funcional é exclusivamente a arquitetura da secção 2.

## Certificação independente da desinstalação e estado do novo código — 02/12/2026

[Execução Ferrari/REA #46777424321](https://github.com/martaxi-boss/VPS/actions/runs/46777424321): relatório interno lido, exit 0, pass=true, zero mutações. VivoAPK ausente, raiz Jellyfin apenas com acme e secrets, duas unidades ausentes, Nginx/PostgreSQL ativos, sem montagens nos caminhos auditados, Nginx válido, configuração DuckDNS presente e referência ao socket antigo ainda existente. Disco: 30 993 403 904 bytes livres (28,9 GiB). Não repetir limpeza. Não certifica valores das credenciais nem bases de dados individuais fora do âmbito.

[Commit de código 51c854a](https://github.com/martaxi-boss/Vivoapk/commit/51c854a491e44345f12e80d75ffeaf90c27706f8): primeira base definitiva do conector em Go, construída a partir do contrato e fontes Polyfin v0.100.1, sem código legado. [CI offline #46778746410](https://github.com/martaxi-boss/Vivoapk/actions/runs/46778746410) concluída com sucesso: go vet, cinco grupos de testes com race detector, binário estático Go de 6 697 122 bytes. Não é teste de streaming nem certificação dos equipamentos. [Estudo, âmbito e gate](docs/IMPLEMENTACAO_20261202.md).

**Estado operacional:** código publicado, mas conector não instalado; autenticação real Mega OTT e validação de segredos pendentes. Uma tentativa de auditoria da configuração privada foi bloqueada pelo controlo de segurança antes da escrita do pedido; não contornar. Continuam pendentes detalhes, imagens, EPG, negociação e transmissão de media, sessões de reprodução, recursos web oficiais e testes reais por equipamento. A política do código desativa reprodução enquanto não implementada. Sem alterações à VPS, Nginx ou dados privados nesta etapa. Não implantar esta revisão de contrato. A produção permanece bloqueada até cumprir integralmente as regras acima.
