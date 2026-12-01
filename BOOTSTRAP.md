# BOOTSTRAP — VivoAPK / Mega OTT / Jellyfin original

## 1. Ordem definitiva do proprietário — 30/11/2026

**Fazer exclusivamente a ligação direta e compatível do Mega OTT ao Jellyfin original, através do nosso DuckDNS. A experiência do cliente deve ser equivalente à do IPTV Smarters Pro ou XCIPTV: endereço, utilizador, palavra-passe e acesso automático aos conteúdos autorizados.**

Esta ordem tem precedência sobre todos os planos, experiências, decisões e instruções anteriores. O histórico não é uma lista de tarefas a retomar.

### Experiência obrigatória do cliente

1. Abrir a aplicação oficial Jellyfin.
2. Introduzir `https://serveriptv.duckdns.org`.
3. Introduzir o utilizador e a palavra-passe da subscrição Mega OTT.
4. Encontrar automaticamente canais de TV, filmes e séries, respetivas categorias, cartazes, logótipos, temporadas, episódios e guia TV quando disponíveis na origem.
5. Reproduzir no player original do Jellyfin, sem configurar um segundo leitor, lista M3U, endereço do fornecedor ou outra conta.

Não exigir que o cliente percorra o catálogo para importar as imagens. Não apresentar ícones genéricos quando a origem fornece cartazes. Não substituir imagens em falta por dados inventados.

## 2. Arquitetura única

```text
Mega OTT / Xtream autorizado
          |
          | autenticação, catálogo, metadados e fontes originais
          v
Conector mínimo compatível com Jellyfin
          |
          v
serveriptv.duckdns.org -> Jellyfin original
          |
          v
Aplicações oficiais Jellyfin
```

O DuckDNS é o endereço público único; não traduz APIs. O Jellyfin original não é um cliente Xtream nativo. A única adaptação admitida é a estritamente necessária para ligar as interfaces suportadas do Jellyfin à origem Mega OTT, mantendo a identidade e os direitos de cada subscritor.

Utilizar os mecanismos nativos de autenticação, catálogo/bibliotecas, metadados, TV em direto e fontes remotas que sejam compatíveis. O Jellyfin original gere a apresentação, pesquisa, favoritos, histórico, player e seleção de formatos suportados. O conector fornece dados e referências autorizadas, não implementa outro player.

Privilegiar DirectPlay e passagem dos bytes originais quando suportados pelo equipamento. Não impor codecs, resolução, FPS, bitrate, presets ou conversões. Se a app exigir adaptação, a decisão e reprodução pertencem ao motor original do Jellyfin. Não confundir ligação direta na experiência do utilizador com uma ligação Xtream nativa que o Jellyfin não oferece. Manter a passagem privada estritamente necessária para não revelar a origem Mega OTT; não guardar filmes, séries ou transmissões completos na VPS.

## 3. Proibições expressas

- Não criar nova APK, leitor, interface, painel, servidor de reprodução ou imitação de Smarters.
- Não alterar o núcleo Jellyfin, a Web original ou substituir DLL oficiais por DLL modificadas.
- Não recuperar nem reativar DLL antigas, protótipos, pilotos, experiências de encoder, fixtures, implementações de reprodução rejeitadas ou ideias abandonadas do histórico.
- Não voltar ao ciclo de testes sintéticos do player, comparações de FFmpeg, experiências de transcodificação ou afinações de cache como objetivo do trabalho. O player é o original da aplicação final.
- Não criar novas filas, serviços, caches ou sistemas paralelos para contornar um problema que as interfaces nativas já resolvem.
- Não aumentar armazenamento indiscriminadamente nem obrigar a descarregar todo o catálogo de imagens em disco.
- Não repetir etapas já concluídas sem uma falha concreta e verificável. Não tratar um resultado verde de CI como aceitação real pelo proprietário.

Não confundir a DLL do conector indispensável com as DLL do núcleo Jellyfin. Qualquer alteração futura ao conector deve limitar-se à compatibilidade de ligação e importação, e não reintroduzir os mecanismos antigos. A remoção de código redundante deve respeitar as dependências e o isolamento atuais; não desativar proteções de segurança para simplificar.

## 4. Estado instalado — confirmado em 01/12/2026

[Instalação 46546849308](https://github.com/martaxi-boss/VPS/actions/runs/46546849308) confirmada pelo resultado interno REA: `exit.code=0`, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, `four_services_active=true`, `plugin_only=true`. Snapshot de metadados, journal anterior e recibo anterior preservados. CRC dos ZIP exterior/interior válido; SHA256 do artefacto exterior `e41f49bee279ecc3003a1e665140861afe4fafedff14c89f2cf84ebb32508dcf`.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais 12.4 | 2820/2348 ficheiros oficiais, preservados |
| Plugin | `643819777d23262ea8e0723594850f0baccb0e56` |
| SHA256 DLL plugin | `685e9b83ceda65bd0c5fb4c128913066e7d625a9fa9c6cddbd1fbd3f342f8060` |
| Backend, preservado nesta instalação | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador existente | `58934465fe5f31294853cd174f71cf07d5f36bda` |
| Compilação/autorização | [46546521000](https://github.com/martaxi-boss/Vivoapk/actions/runs/46546521000), PASS |
| Validação adaptador | [46546769857](https://github.com/martaxi-boss/Vivoapk/actions/runs/46546769857), PASS |
| Transação | `643819777d23262ea8e0723594850f0baccb0e56`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `5c26cae5cc4f2ec0fa4d0fae51a66c8479bfcfc1ec4ad423850f2f748bff3d4e` |

A versão mantém a prioridade de registo das referências do catálogo antes de pedidos individuais de detalhes. Corrige o bloqueio de metadados apenas dos containers de biblioteca Filmes/Séries (`collection.IsLocked=false`) para permitir os providers originais de capas; as entidades de filmes/séries mantêm o bloqueio de metadados e as permissões das contas não foram alteradas. A atualização de capas usa a fila original do `IProviderManager`, com prioridade High, sem novo renderer, downloader ou serviço. A geração efetiva das novas capas ainda precisa de observação na app.

Núcleo, Web, backend, qualidade de reprodução, contas, favoritos e configurações foram preservados. Zero ensaios do player. Não repetir a instalação.

## 5. Apresentação rejeitada e diagnóstico real dos cartazes

As quatro capturas reais do proprietário em 01/12, 00:21–00:22, mostram a página inicial ainda genérica e uma grelha mista de cartazes/imagens em falta. **A apresentação continua sem aceitação final.** O login às 00:21 foi confirmado; não atribuir estas capturas a falta de novo login. Na leitura [46545026609](https://github.com/martaxi-boss/VPS/actions/runs/46545026609), havia 47.032 referências, ambas as bibliotecas sem capa e três avisos de sincronização. Isso não prova importação completa nem explica todos os itens vazios.

Foi comparada a origem dos mesmos títulos, com vinculação exata ao proprietário e autenticação normal pelo backend existente. [Listagem autorizada 46545736109](https://github.com/martaxi-boss/VPS/actions/runs/46545736109) e [fichas detalhadas 46546052388](https://github.com/martaxi-boss/VPS/actions/runs/46546052388): REA exit0, respostas reais, sem URLs privadas ou credenciais publicadas.

| Exemplo das capturas | Resposta Mega OTT verificada |
|---|---|
| 2K_Love_Story | Campos de cartaz vazios na listagem e ficha detalhada |
| Lovenia | Campos de cartaz vazios na listagem e ficha detalhada |
| Anissa | Campos de cartaz vazios na listagem e ficha detalhada |
| 2 Hearts | Referência emitida, imagem válida obtida, HTTP 200, 69.162 bytes; cartaz local e visível na captura |

Estas provas aplicam-se aos quatro exemplos, não a todos os itens sem imagem. Não afirmar que os três primeiros cartazes se perderam na importação, que vão surgir por esperar mais, nem preencher com imagens inventadas. Não presumir o resultado desses mesmos títulos noutros clientes sem comparação. A tentativa de diagnóstico por sessão HTTP nativa [46545466307](https://github.com/martaxi-boss/VPS/actions/runs/46545466307) falhou ao obter contexto utilizável; não significa que o cliente não estivesse autenticado. Os testes posteriores da origem declaram expressamente `native_http_access_tested=false`; não substituem a aceitação final na aplicação.

O Jellyfin original não interpreta Xtream nativamente. O DuckDNS fornece o endereço; o conector faz a adaptação de autenticação/catálogo/metadados para interfaces nativas. Os outros clientes não foram testados nesta ronda. Preservar esta distinção sem usar a complexidade como aceitação de um resultado incompleto.

**Próxima ação indispensável após esta nova instalação:** terminar sessão e entrar novamente na aplicação oficial Jellyfin com `https://serveriptv.duckdns.org` e as credenciais Mega OTT. O reinício elimina o snapshot Mega OTT e as credenciais guardadas apenas em RAM; o token Jellyfin já guardado no cliente não reconstrói esse snapshot. Esta necessidade de login após reinício não é a causa dos três cartazes vazios na origem.

Observar na aplicação oficial as capas das bibliotecas, os restantes cartazes, séries/temporadas/episódios, TV/logótipos/guia conforme a origem e reprodução exclusivamente no player original. Investigar apenas falhas concretas restantes; não repetir higiene nem ensaios sintéticos. Não declarar catálogo completo, novas capas geradas ou apresentação aprovada antes dessa observação.

## 6. Segurança, manutenção e fonte de verdade

- Preservar isolamento por conta, autorização Mega OTT, expiração/revogação, DNS específico Samsung/LG quando aplicável e credenciais privadas. Nunca expor URLs do fornecedor ou segredos.
- Trabalhar no repositório `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`. A `main` é apenas a referência de leitura; a fonte de implantação é sempre a revisão operacional verificada. Não fundir código histórico.
- Infraestrutura em `martaxi-boss/VPS`, via mecanismo de entrega autorizado existente. Não introduzir outra instalação global ou serviço. A VPS não é uma fonte alternativa de código antigo.
- Preservar o Jellyfin ativo (`jellyfin-pink.service` é o nome herdado do serviço Jellyfin), backend, cofre, contas, favoritos, configurações e snapshots. Não eliminar o antigo PINK antes de confirmação do proprietário. Não efetuar limpeza destrutiva de backups ou dados de outros projetos.
- Atualizar este Bootstrap apenas com o contrato vigente, o estado atual comprovado e a próxima tarefa indispensável. Não voltar a acumular centenas de relatórios de experiências aqui.

## 7. Histórico — somente arquivo, não instruções

O Bootstrap anterior, com todo o histórico e provas de recuperação, permanece integralmente disponível na [revisão Git 94abac6a](https://github.com/martaxi-boss/Vivoapk/blob/94abac6a9056848d6eef8bc00690d600c58feb28/BOOTSTRAP.md). Não utilizar esse histórico para retomar ensaios, recuperar binários antigos ou contrariar a ordem definitiva do proprietário. O manifesto de produção mantém os detalhes de versões e evidências.

**Higienização do GitHub:** [arquivo do material retirado](docs/ARQUIVO.md). Os três workflows de ensaios integrados de reprodução foram retirados da árvore de trabalho; mantêm-se compilação, verificações de autorização e segurança de instalação. A fonte compilável do conector ativo e o código backend permanecem intactos. Não recuperar antigos instaladores nem ativar modos de laboratório. A limpeza não constitui uma nova instalação nem resolve, por si só, a importação das imagens.

**Higienização e alinhamento confirmados — [r515](https://github.com/martaxi-boss/VPS/actions/runs/46531221686).** Naquele momento, a VPS tinha um único Jellyfin oficial e os pins r513. O estado atual é o da secção 4. Foram arquivados 369 ficheiros de compilação desligados (37.773.550 bytes), sem apagar backups ou reiniciar serviços. O checkout histórico `source` foi preservado devido à referência no ficheiro base do serviço backend; não é a fonte do backend em execução. O inventário privado `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` fixa as revisões e hashes da produção. As duas branches foram alinhadas por snapshot, sem merge de código antigo. Não retomar tarefas de higiene/ensaios já concluídas sem evidência de nova falha. A higiene mantém-se concluída. A secção 4 fixa as instalações posteriores e a secção 5 a próxima ação indispensável.

