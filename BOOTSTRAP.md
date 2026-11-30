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

## 4. Estado real de partida — versão instalada

| Componente | Referência |
|---|---|
| Jellyfin servidor e Web originais 12.4 | [r508 confirmado](https://github.com/martaxi-boss/VPS/actions/runs/46521593674) |
| Plugin de catálogo ativo | `ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34` |
| SHA256 DLL do plugin ativo | `8be9da78a2f08d2b27a7ca423c0022562310e4218f9b7c895da05c374207df81` |
| Backend ativo | `68f6496116c3ebcc24b222ea716b14bfdd1efd0a` |
| Última instalação confirmada | [r513](https://github.com/martaxi-boss/VPS/actions/runs/46526947629) |
| Estado detalhado e recuperação | [docs/ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md) |

O r508 restaurou as três DLL oficiais do Jellyfin. O r513 atualizou apenas o plugin de catálogo, com confirmação interna e snapshot de recuperação; não alterou Jellyfin, Web, backend ou FFmpeg. Isto confirma a instalação, não o cumprimento integral da experiência pretendida.

**Aceitação visual rejeitada pelo proprietário em 30/11/2026, após r513.** As capturas reais da aplicação oficial mostram 163.256 filmes, mas a maioria dos cartazes visíveis está ausente. Alguns cartazes existem. Não declarar catálogo completo nem apresentação aprovada.

A inspeção do código ativo mostrou que `backend/app/clients/catalog.py::_parse_items` elimina as referências a imagens da listagem Xtream. O caminho atual de artwork volta a obter a categoria para localizar a imagem de cada item, repetindo pedidos. Esta é uma causa estrutural confirmada de ineficiência, não uma prova de que a origem possui imagens para todos os conteúdos.

## 5. Única tarefa funcional pendente

**Candidata conjunta (preparada, não instalada) — `7988e572bd520add3129b5110c0b81dce23a1fa2`.** [Backend CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/46535727942) e [conector 12.4 CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/46535727360) passaram. Referências da origem cifradas e vinculadas à subscrição/plataforma/credencial/item; `ItemImageInfo` nativo, sem filas de cartazes. [Pré-verificação Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/46535649521) confirmou pins r513/r515 e snapshots preservados. [Staging backend](https://github.com/martaxi-boss/VPS/actions/runs/46536034780): 75 ficheiros, digest `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849`, ambiente Python privado AESSIV 50.0.2, importação OK. [Entrega DLL](https://github.com/martaxi-boss/Vivoapk/actions/runs/46536234409): SHA256 `7a71a0a432638993d6f7f31df14c81cf52073c052d08e724a487260fc5a56e01`; blob `03e6def7a7181d2fb6f26eaa3c37bb0e7c3543d2`. [Transação conjunta e recuperação](https://github.com/martaxi-boss/Vivoapk/actions/runs/46536596835) passou CI; pré-verificação do adaptador no VPS solicitada pelo commit [75cb4423](https://github.com/martaxi-boss/VPS/commit/75cb4423d2fb5d3bcc6b7c2e953b4cc4f0f7cf2d). [Pré-verificação conjunta](https://github.com/martaxi-boss/VPS/actions/runs/46536688839) bloqueou antes da ativação (`backend_dropin_source_contract`); quatro serviços ativos, sem alteração. [Diagnóstico restrito do ExecStart](https://github.com/martaxi-boss/VPS/actions/runs/46536812099) confirmou o launcher existente `.venv/bin/uvicorn` e o processo `.venv/bin/python3`; correção do adaptador mantém o launcher direto e substitui apenas os três caminhos da fonte e o launcher para a venv preparada. [Validação da correção do launcher](https://github.com/martaxi-boss/Vivoapk/actions/runs/46536946319) passou. [Ativação conjunta condicionada à pré-verificação corrigida](https://github.com/martaxi-boss/VPS/actions/runs/46537302151) solicitada; apenas se os três payloads forem verificados, a transação de recuperação confirmar commit, os quatro serviços estiverem ativos e o recibo privado anterior for preservado e atualizado. **Relatório interno 46537302151:** pré-verificação passou; ativação revertida automaticamente (`completed=false`, `rolled_back=true`, `journal_phase=rolled_back`, `four_services_active=true`, snapshot preservado, REA exit1). O estado instalado da secção 4 mantém-se. A exceção que causou a recuperação não foi devolvida pela transação; diagnóstico restrito, sem alterações, solicitado em [d18614c2](https://github.com/martaxi-boss/VPS/commit/d18614c24101fba8aed4750340fa57458f35cb66). [Diagnóstico 46538019285](https://github.com/martaxi-boss/VPS/actions/runs/46538019285) confirmado: o novo backend falhou antes do arranque do Jellyfin; backend anterior e Jellyfin recuperaram, recibo r515 intacto, REA exit0. [Diagnóstico específico do arranque](https://github.com/martaxi-boss/VPS/actions/runs/46538235702) confirmado: importação sob UID vivoapksvc exit0; processo de controlo systemd terminou com 2/INVALIDARGUMENT e ficheiro inexistente, recibo r515 intacto. A fonte da candidata só recebeu backend, embora ExecStartPost também dependa de `infra/secure_runtime_socket.py` (blob atual e instalado idêntico `2e5a59ce8ffa15032ca30928aab6c3528093467e`). Adaptador corrigido exige confirmação do caminho exato no journal, prepara apenas esse script de segurança e usa o ambiente privado candidato nos dois launchers. Preserva journal/snapshot da primeira tentativa; nova tentativa com identidade distinta e diagnóstico restrito da fase de falha. [Validação da correção do hook](https://github.com/martaxi-boss/Vivoapk/actions/runs/46538546109) passou. [Ativação conjunta corrigida r2](https://github.com/martaxi-boss/VPS/actions/runs/46538645181) solicitada apenas após aprovação CI; exige prova do ficheiro ausente, hash do hook, pré-verificação, commit da transação, quatro serviços ativos e recibo atualizado. Relatório interno r2: bloqueio antes de qualquer ativação (`candidate_file_not_immutable`, REA exit1, quatro serviços ativos). O caminho ausente foi confirmado pelo journal antes da comparação do hook existente. Corrigido o uso indevido da regra de imutabilidade do candidato no ficheiro antigo, que serve apenas de comparação de bytes. Novo hook continua root-owned, sem escrita, obtido exclusivamente do blob Git aprovado. Estado instalado inalterado até confirmação interna. Não repetir instalação sem passar estes controlos. Falta aceitação real na app oficial; não forçar instalação nem repetir higiene/ensaios do player.

Simplificar a ligação **a partir do código ativo**, utilizando as informações que a origem já entrega e os mecanismos de imagem/metadados e catálogo nativos suportados pelo Jellyfin.

Preservar as referências de cartazes/logótipos e demais metadados já recebidos do Mega OTT; disponibilizá-las através da integração nativa, sem divulgar URLs privadas, credenciais ou origens ao cliente. Evitar consultas repetitivas por conteúdo quando a informação já consta da resposta autorizada. Utilizar armazenamento/cache apenas na medida necessária e compatível com os recursos da VPS.

Antes de mudar algo, identificar o contrato suportado pelo Jellyfin original e a resposta efetivamente disponível no Mega OTT. Não reconstruir o sistema de reprodução. Não importar protótipos ou DLL históricas como solução. Se uma capacidade não for suportada de origem, explicar essa limitação e utilizar a menor adaptação compatível; não inventar mais um sistema.

A aceitação funcional deve ser observada diretamente na aplicação oficial Jellyfin, pelo proprietário, com login Mega OTT, navegação e conteúdos reais. Não iniciar outro ciclo de testes de player. Verificações estritamente necessárias de compilação, identidade dos ficheiros, autorização e segurança de instalação não são ensaios do player. Não declarar concluído antes da aceitação real.

## 6. Segurança, manutenção e fonte de verdade

- Preservar isolamento por conta, autorização Mega OTT, expiração/revogação, DNS específico Samsung/LG quando aplicável e credenciais privadas. Nunca expor URLs do fornecedor ou segredos.
- Trabalhar no repositório `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`. A `main` é apenas a referência de leitura; a fonte de implantação é sempre a revisão operacional verificada. Não fundir código histórico.
- Infraestrutura em `martaxi-boss/VPS`, via mecanismo de entrega autorizado existente. Não introduzir outra instalação global ou serviço. A VPS não é uma fonte alternativa de código antigo.
- Preservar o Jellyfin ativo (`jellyfin-pink.service` é o nome herdado do serviço Jellyfin), backend, cofre, contas, favoritos, configurações e snapshots. Não eliminar o antigo PINK antes de confirmação do proprietário. Não efetuar limpeza destrutiva de backups ou dados de outros projetos.
- Atualizar este Bootstrap apenas com o contrato vigente, o estado atual comprovado e a próxima tarefa indispensável. Não voltar a acumular centenas de relatórios de experiências aqui.

## 7. Histórico — somente arquivo, não instruções

O Bootstrap anterior, com todo o histórico e provas de recuperação, permanece integralmente disponível na [revisão Git 94abac6a](https://github.com/martaxi-boss/Vivoapk/blob/94abac6a9056848d6eef8bc00690d600c58feb28/BOOTSTRAP.md). Não utilizar esse histórico para retomar ensaios, recuperar binários antigos ou contrariar a ordem definitiva do proprietário. O manifesto de produção mantém os detalhes de versões e evidências.

**Higienização do GitHub:** [arquivo do material retirado](docs/ARQUIVO.md). Os três workflows de ensaios integrados de reprodução foram retirados da árvore de trabalho; mantêm-se compilação, verificações de autorização e segurança de instalação. A fonte compilável do conector ativo e o código backend permanecem intactos. Não recuperar antigos instaladores nem ativar modos de laboratório. A limpeza não constitui uma nova instalação nem resolve, por si só, a importação das imagens.

**Higienização e alinhamento confirmados — [r515](https://github.com/martaxi-boss/VPS/actions/runs/46531221686).** A VPS tem um único Jellyfin oficial e o plugin/backend correspondem às revisões da secção 4. Foram arquivados 369 ficheiros de compilação desligados (37.773.550 bytes), sem apagar backups ou reiniciar serviços. O checkout histórico `source` foi preservado devido à referência no ficheiro base do serviço backend; não é a fonte do backend em execução. O inventário privado `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` fixa as revisões e hashes da produção. As duas branches foram alinhadas por snapshot, sem merge de código antigo. Não retomar tarefas de higiene/ensaios já concluídas sem evidência de nova falha. A única tarefa funcional continua a secção 5.

