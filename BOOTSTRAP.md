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

## 4. Estado instalado — confirmado em 01/12/2026 às 17:03 UTC

**Fonte de verdade da produção: o recibo real da VPS e os hashes instalados, não os commits antigos nem uma execução verde isolada.** A correção das múltiplas faixas de um filme real (14 faixas perante o limite anterior de 9) foi instalada pelo mecanismo plugin-only existente. Referência da instalação: [46629198596](https://github.com/martaxi-boss/VPS/actions/runs/46629198596). A leitura independente [46698444824](https://github.com/martaxi-boss/VPS/actions/runs/46698444824), REA exit 0 e completed=true, confirmou o recibo e a DLL coincidentes, uma única instância Jellyfin e a revisão de origem. Os quatro serviços, os sockets e os 75 ficheiros do backend foram confirmados na leitura [46698252924](https://github.com/martaxi-boss/VPS/actions/runs/46698252924); essa operação terminou com exit 1 por referências documentais antigas e uma corrida de leitura em /proc, sem mutações, e não constitui aprovação integral.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0; recibo indica 2820/2348 ficheiros oficiais |
| Plugin | `505c6664139723c83835b7487039ec2183fdd054` |
| SHA256 DLL plugin | `de5a94c4ae5c51ce0c4d95b086a1494fb4daa98b31f260c39876f4834dffbe03` |
| Backend | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador usado no pedido de instalação | `a5e7c52760493e6684be2ded559dfc5c7b56f866` |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `fa79d94828f8dc3d2a13056a2f659e6632c9352b79aea7c97a40b80b7cce4152` |

A revisão operacional do repositório contém a correção de múltiplas faixas e o suporte para snapshot completo da base de dados nativa medido em 2,96 GB. Preservar estes componentes. Não repetir a instalação, não repor o plugin anterior e não confundir correção de admissão dos metadados com aceitação real da reprodução. Os campos históricos de mirror e clean_tree do recibo não são instruções de implantação.

## 5. Investigação pré-validação — 01/12/2026

**Não repetir investigação de compatibilidade genérica nem reinstalar.** A revisão viva foi reconfirmada em [r519](https://github.com/martaxi-boss/VPS/actions/runs/46701411816) e [r520](https://github.com/martaxi-boss/VPS/actions/runs/46701801687). Ambos os ZIPs (CRC exterior/interior e SHA256) foram verificados; REA exit 0, produção inalterada, zero pedidos de media, zero reinícios. r520 é parcial na correlação de logs: journal filtrado excedeu o tempo; 21 avisos de sincronização em logs sem data correlacionável; o vhost não declarou log próprio. Os 5 HTTP 404 de PlaybackInfo, 2 de vídeo e 13 HTTP 502 de WebSocket do r519 pertencem a uma amostra não exclusiva de logs Nginx e NÃO são atribuíveis ao cliente/release atual. Não confundir a auditoria com reprodução comprovada.

- **Confirmado na VPS:** HTTPS público 200, TLS 1.3, certificado válido até 20/02/2027; Nginx válido com WebSocket e buffering desligado; sockets Jellyfin/backend 200; PostgreSQL SELECT 1; DLL carregada, recibo e 75 ficheiros backend coincidentes; 4 pastas staging. A origem HTTP autorizada, TS da playlist e redirecionamentos permitidos estão configurados. NativePresentation, NativePrivatePlayback e NativeProgressivePlayback estão ativos; PilotLiveChannels e CategoryNavigation são dependências atuais e não podem ser desligados só pelo nome. Manter DuckDNS, HTTPS e Jellyfin original.
- **P0 — diagnóstico de uma recusa real:** NativePlaybackFilter/PrivateNativeHls devolvem recusas genéricas ou fonte vazia em várias condições. Registar apenas etapas, tipos de falha e tempos no servidor privado (sem tokens, URLs, nomes ou passwords); distinguir sessão ausente, autorização, limite, consulta de catálogo, probe, negociação nativa e entrega. Não reduzir a autorização nem contornar 401/403 do fornecedor. Primeiro confirmar a primeira etapa que falha; não mudar a arquitetura.
- **P0 — tempos e concorrência:** MegaResolverClient tem timeout de 10 s para resposta HTTP, enquanto uma consulta de catálogo upstream tem timeout de 12 s e a operação agrega autorização + catálogo; a causa de um ecrã preto ainda não está comprovada. A negociação consulta a categoria/episódio antes da admissão, que verifica novamente a pertença e a autorização. PrivateNativeHls usa um bloqueio global durante a admissão e probe; o probe tem limites de 20 s Live/75 s finito. Harmonizar orçamentos por operação e medir as etapas reais; eliminar só trabalho redundante dentro do mesmo contexto autorizado e manter revogação/isolamento. Não aumentar indiscriminadamente timeouts.
- **P0/P1 — sessões:** PrivateLiveRecovery limita globalmente a 2 sessões, uma por proprietário; janela de inatividade 80 s. Uma sessão anterior pode impedir novo arranque/mudança de canal. Confirmar Stop, troca de canal e reconexão, mantendo limites autorizados do fornecedor. O snapshot em RAM expira após 12 h ou reinício: evitar ecrã vazio com token Jellyfin ainda válido; utilizar recuperação segura suportada ou pedir nova autenticação nativa, sem guardar passwords em claro.
- **P1 — subscrições e escala:** MonitorEntitlements=false no XML; backend revalida o acesso a media/catálogo, mas a tarefa periódica de suspensão não está ativa. Validar o mecanismo existente antes de ativar. Há 64 reservas permanentes de identidade (1 ocupada na leitura); esgotamento pode resultar em login sem catálogo. Sincronização nativa usa um consumidor, lotes de 256, refresco após conclusão e reserva de 8 GiB. Inventário r520: dados Jellyfin 3,05 GB, backups VivoAPK 11,71 GB, cache 23,8 MB; espaço livre r519 12,78 GB. Antes da comercialização, validar capacidade e crescimento, nunca apagar backups indiscriminadamente. Confirmar redacção de tokens nos logs do proxy, pois a fonte progressiva usa ApiKey no URL nativo.
- **Aceitação real ainda pendente:** uma sessão autorizada na aplicação oficial, canal (incluindo mudança), filme com múltiplas faixas e episódio. Imagem e som; DirectPlay quando o perfil permite e motor Jellyfin quando necessário; Stop, retomada, legendas e limpeza. Não repetir testes sintéticos. Depois, confirmar Android, iOS, Windows, Samsung e LG separadamente, incluindo DNS de origem específico das TVs e compatibilidade da app instalada. As capas das bibliotecas, temporadas/episódios e metadados disponíveis na origem permanecem por confirmar. As três imagens vazias de origem e um cartaz válido da leitura anterior [46546052388](https://github.com/martaxi-boss/VPS/actions/runs/46546052388) não representam todo o catálogo. Não inventar imagens nem impor codecs.
- **Escopo:** investigação e atualização documental apenas. Não há causa definitiva comprovada para o último ecrã preto nem aprovação funcional. Não alterar configuração ou código em produção antes de uma intervenção focalizada, revista e ancorada em evidência.

## 6. Segurança, manutenção e fonte de verdade

- Trabalhar exclusivamente em `martaxi-boss/Vivoapk`, branch operacional `vivoapk/authorized-http-media-20261126`, a partir da revisão comprovada. A main é um espelho de leitura do estado operacional; sincronizar por snapshot, sem merge de código antigo. Antes de qualquer alteração, confirmar recibo e hashes reais da VPS. Se houver divergência, parar e reconciliar, nunca reinstalar por rotina.
- Preservar isolamento por conta, autorização Mega OTT, expiração/revogação, DNS específico Samsung/LG quando aplicável, credenciais privadas e os mecanismos de recuperação. Nunca expor URLs do fornecedor ou segredos.
- Usar apenas o mecanismo Ferrari/REA de GitHub Actions existente no repositório VPS. Não criar outro serviço, instalação global ou ponte. Manter Jellyfin original, backend, Nginx, PostgreSQL, contas, favoritos, configurações e snapshots.
- O nome herdado `jellyfin-pink.service` pertence ao Jellyfin ativo. A antiga pasta de compilação `/srv/projects/Vivoapk/jellyfin-auth` está ausente. A pasta histórica `source` permanece por existir uma referência no serviço base; não é fonte do backend em execução. Higienização de staging concluída em 01/12/2026 — [r517 inventário](https://github.com/martaxi-boss/VPS/actions/runs/46699174322) e [r518 remoção verificada](https://github.com/martaxi-boss/VPS/actions/runs/46700132389). REA exit 0, `completed=true`, 22/26 pastas eliminadas (40.516.890 bytes lógicos; aumento observado de espaço livre 49.483.776 bytes). Permanecem exclusivamente `505c6664139723c83835b7487039ec2183fdd054` (plugin), `7988e572bd520add3129b5110c0b81dce23a1fa2` (backend), `1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4` (helper de recuperação stock) e `68f6496116c3ebcc24b222ea716b14bfdd1efd0a` (helper e caminho rollback). 22 journals encerrados (19 committed, 3 rolled_back), cinco componentes de rollback verificados, quatro serviços ativos, PIDs e hashes de produção e rollback inalterados. Nenhuma instalação/reinício. Espaço livre observado 12.780.130.304 bytes. Não recuperar as 22 árvores eliminadas; preservar as quatro restantes. A limpeza não constitui teste de reprodução. O relatório interno confirmou zero leituras incertas na verificação privilegiada; o REA exterior assinalou duas leituras de ambiente de processos sem permissão durante a sua própria observação. SHA256 do ZIP r518 `85e09c5ede1953bb55de1b2279395ae8d29ca35df0ef3e4fe32d6deaa80816d7`.
- Não recuperar material histórico como fonte de trabalho. O [arquivo](docs/ARQUIVO.md) e a [higiene anterior r515](https://github.com/martaxi-boss/VPS/actions/runs/46531221686) servem exclusivamente de evidência e recuperação autorizada. A revisão anterior deste Bootstrap encontra-se no histórico Git. Não repetir auditorias e limpezas já verificadas nem apagar backups por tentativa.

