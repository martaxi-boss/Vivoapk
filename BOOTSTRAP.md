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

## 4. Estado instalado — confirmado em 30/11/2026

Instalação conjunta confirmada pelo resultado interno do REA em [46539743777](https://github.com/martaxi-boss/VPS/actions/runs/46539743777): `exit.code=0`, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, `four_services_active=true`. ZIP exterior e interior íntegros; SHA256 do artefacto exterior `1194d9622117f529f1c74655822d122c7a2b6ebfd7cbad7680afa4e79afd00be`. O estado verde do transporte não foi usado como prova isolada.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais 12.4 | 2820/2348 ficheiros oficiais, preservados |
| Plugin e backend de catálogo/imagens | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| SHA256 DLL do plugin | `7a71a0a432638993d6f7f31df14c81cf52073c052d08e724a487260fc5a56e01` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador de instalação corrigido | `1bed4288daddc860908e0fe2d84980af770ebe83`, [CI aprovada](https://github.com/martaxi-boss/Vivoapk/actions/runs/46538964314) |
| Hook de segurança, blob Git | `2e5a59ce8ffa15032ca30928aab6c3528093467e` |
| Transação | `2f8a35b8b0cf474854d21418f19e56dacb8b4845`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `9d65258d306b33c17a6553d75f47fc731b133b7dd0470fca543f9bbe03875260` |

A correção de permissões distingue o helper antigo, usado apenas para comparar bytes, do novo helper root-owned sem escrita. Nenhuma proteção do candidato foi removida. A pré-verificação, identidade do hook e três payloads passaram antes da ativação; o snapshot de metadados e o journal da recuperação anterior foram preservados. O recibo anterior foi guardado na transação. Não repetir a instalação.

A versão instalada preserva as referências de imagens recebidas do fornecedor, cifradas e vinculadas à subscrição/plataforma/credencial/item, e usa `ItemImageInfo` nativo, sem filas de cartazes. Não houve testes de player. Não houve amostra local elegível para a verificação de imagem nativa anónima (`anonymous_image_sample_available=false`); não declarar essa verificação aprovada. A validação de saúde/autorização prevista no adaptador passou. Detalhes em [docs/ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md).

## 5. Única tarefa funcional pendente — aceitação na aplicação oficial

**Instalação concluída; aceitação visual e funcional pendente.** A rejeição anterior dizia respeito à apresentação da versão r513. Ainda não existe observação do proprietário que aprove a nova versão.

Na aplicação oficial Jellyfin, usar `https://serveriptv.duckdns.org` e as credenciais Mega OTT. Observar o catálogo real: filmes e cartazes, séries/temporadas/episódios, TV/logótipos/guia quando disponíveis na origem, e reprodução exclusivamente no player original. Não declarar imagens completas nem reprodução aprovada com base no CI ou na instalação.

Se a aplicação mostrar uma falha concreta, investigar apenas essa falha a partir da versão instalada e do contrato atual. Não reinstalar a mesma candidata, repetir higiene, recuperar código antigo ou iniciar ensaios sintéticos do player. A origem pode não fornecer imagens para todos os conteúdos; não inventar dados.

## 6. Segurança, manutenção e fonte de verdade

- Preservar isolamento por conta, autorização Mega OTT, expiração/revogação, DNS específico Samsung/LG quando aplicável e credenciais privadas. Nunca expor URLs do fornecedor ou segredos.
- Trabalhar no repositório `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`. A `main` é apenas a referência de leitura; a fonte de implantação é sempre a revisão operacional verificada. Não fundir código histórico.
- Infraestrutura em `martaxi-boss/VPS`, via mecanismo de entrega autorizado existente. Não introduzir outra instalação global ou serviço. A VPS não é uma fonte alternativa de código antigo.
- Preservar o Jellyfin ativo (`jellyfin-pink.service` é o nome herdado do serviço Jellyfin), backend, cofre, contas, favoritos, configurações e snapshots. Não eliminar o antigo PINK antes de confirmação do proprietário. Não efetuar limpeza destrutiva de backups ou dados de outros projetos.
- Atualizar este Bootstrap apenas com o contrato vigente, o estado atual comprovado e a próxima tarefa indispensável. Não voltar a acumular centenas de relatórios de experiências aqui.

## 7. Histórico — somente arquivo, não instruções

O Bootstrap anterior, com todo o histórico e provas de recuperação, permanece integralmente disponível na [revisão Git 94abac6a](https://github.com/martaxi-boss/Vivoapk/blob/94abac6a9056848d6eef8bc00690d600c58feb28/BOOTSTRAP.md). Não utilizar esse histórico para retomar ensaios, recuperar binários antigos ou contrariar a ordem definitiva do proprietário. O manifesto de produção mantém os detalhes de versões e evidências.

**Higienização do GitHub:** [arquivo do material retirado](docs/ARQUIVO.md). Os três workflows de ensaios integrados de reprodução foram retirados da árvore de trabalho; mantêm-se compilação, verificações de autorização e segurança de instalação. A fonte compilável do conector ativo e o código backend permanecem intactos. Não recuperar antigos instaladores nem ativar modos de laboratório. A limpeza não constitui uma nova instalação nem resolve, por si só, a importação das imagens.

**Higienização e alinhamento confirmados — [r515](https://github.com/martaxi-boss/VPS/actions/runs/46531221686).** Naquele momento, a VPS tinha um único Jellyfin oficial e o plugin/backend correspondiam às revisões r513. O estado atual é o da secção 4. Foram arquivados 369 ficheiros de compilação desligados (37.773.550 bytes), sem apagar backups ou reiniciar serviços. O checkout histórico `source` foi preservado devido à referência no ficheiro base do serviço backend; não é a fonte do backend em execução. O inventário privado `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` fixa as revisões e hashes da produção. As duas branches foram alinhadas por snapshot, sem merge de código antigo. Não retomar tarefas de higiene/ensaios já concluídas sem evidência de nova falha. A higiene mantém-se concluída; a instalação posterior da secção 4 substitui os pins r513. A única tarefa funcional continua a secção 5.

