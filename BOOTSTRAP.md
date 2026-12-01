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

[Instalação 46543537883](https://github.com/martaxi-boss/VPS/actions/runs/46543537883) confirmada pelo resultado interno do REA: `exit.code=0`, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, `four_services_active=true`, `plugin_only=true`. Snapshot de metadados, journal anterior e recibo anterior preservados. Os ZIP exterior/interior foram verificados; SHA256 do artefacto exterior `18151f4456ad00bfceb28a7571127b360db5745c2d62fdcfbf83be973dc23f21`.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais 12.4 | 2820/2348 ficheiros oficiais, preservados |
| Plugin de catálogo e imagens | `180fc6e5b03d138f2586e9a12f07615b4c357912` |
| SHA256 DLL do plugin | `205e64684bbcf40102e733dd3510f406c83318f2b14a68fee4f064bd9b15e206` |
| Backend de imagens, sem alteração nesta instalação | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador da transação existente | `fcb984dd95a45ee8e3d410a92d45e0c81b1efb70` |
| Compilação/autorização do plugin | [46543191195](https://github.com/martaxi-boss/Vivoapk/actions/runs/46543191195), PASS |
| Validação do adaptador | [46543365985](https://github.com/martaxi-boss/Vivoapk/actions/runs/46543365985), PASS |
| Transação | `180fc6e5b03d138f2586e9a12f07615b4c357912`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `12ffbeaf07bb6770593a1bdd9212449097d684a19b7fa2b65ef0f6ce945af12f` |

A instalação anterior [46539743777](https://github.com/martaxi-boss/VPS/actions/runs/46539743777) ativou o backend e as referências cifradas de imagens. A nova instalação atualizou apenas a DLL do conector. Núcleo, Web, backend, qualidade de reprodução, configurações e contas foram preservados. Não houve ensaios do player.

## 5. Apresentação rejeitada; nova correção aguarda observação na app

**A captura real do proprietário após a instalação anterior foi rejeitada:** a página inicial mostrava os cartões da biblioteca «Filmes» e dos programas «No ar» com imagens genéricas. Essa captura não mostra a grelha de cartazes dos filmes; não extrapolar a ausência de todas as imagens a partir dela.

A investigação REA confirmou:
- Login renovado em 30/11 às 23:53; a hipótese de falta de login naquele momento foi descartada.
- Às 23:59, existiam 9.990 referências cifradas e 7.212 localizadores nativos; o índice tinha 163.280 filmes e 65.615 séries. Isto demonstra importação em curso, não que todas as imagens estejam disponíveis na origem ou tenham sido descarregadas.
- As duas bibliotecas nativas tinham zero imagens de capa. O gerador original do Jellyfin utiliza cartazes locais para gerar essas capas.
- A importação intercalava pequenos lotes do catálogo com pedidos individuais de descrições, guia e hierarquias. A versão agora instalada regista primeiro as referências do catálogo; a navegação nativa continua a poder obter a hierarquia de uma série pedida.
- O conector agora pede ao `IProviderManager.QueueRefresh` original uma atualização das capas em falta nas duas bibliotecas, com os providers originais. Sem novo serviço, downloader, fila de cartazes ou imagens inventadas.

A tentativa externa de atualização de capas [46542133165](https://github.com/martaxi-boss/VPS/actions/runs/46542133165) parou antes de qualquer pedido de alteração (`queued=0`), porque não havia sessão administrativa ativa. Não foram criadas chaves nem alteradas credenciais. O hook nativo agora instalado dispensa essa operação externa. A consulta agregada [46540995579](https://github.com/martaxi-boss/VPS/actions/runs/46540995579) excedeu o limite e falhou; foi substituída pelas leituras limitadas [46541358682](https://github.com/martaxi-boss/VPS/actions/runs/46541358682), REA exit0. Não repetir a consulta pesada.

**Próxima ação indispensável:** na aplicação oficial Jellyfin, terminar sessão e entrar novamente em `https://serveriptv.duckdns.org` com as credenciais Mega OTT. O reinício da instalação elimina o snapshot Mega OTT e as credenciais mantidas apenas em RAM; o token Jellyfin guardado no cliente não reconstrói esse snapshot. Fechar/reabrir a app não equivale a novo login.

**A criação efetiva das novas capas e a apresentação visual ainda não foram observadas depois desta correção.** Não confundir hook instalado/compilação aprovada com capa gerada ou aceitação real. Observar na app oficial as bibliotecas, grelha de filmes, séries/temporadas/episódios, TV/logótipos/guia conforme a origem e reprodução exclusivamente no player original. Não inventar imagens de programas que a origem não forneça.

Não reinstalar a mesma versão nem repetir higiene/ensaios do player. Investigar apenas falhas concretas observadas na versão atual. O histórico detalhado anterior permanece na revisão Git, não é uma lista de tarefas.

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

