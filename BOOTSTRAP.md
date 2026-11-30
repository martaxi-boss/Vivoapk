# BOOTSTRAP — VivoAPK / Jellyfin / Mega OTT

## Contrato de arquitetura obrigatório — decisão do proprietário de 30/11/2026

**Este requisito substitui as decisões anteriores que admitiam modificar o núcleo Jellyfin.** O objetivo é eliminar o PINK IPTV e utilizar exclusivamente Jellyfin original (servidor e aplicações oficiais Android/Android TV, iOS, Windows, Samsung/LG quando suportados). Não construir uma nova APK, leitor, interface, servidor compatível por imitação da API Jellyfin, nem aplicar patches/substituir DLL do núcleo Jellyfin para contornar incompatibilidades. O estado atual com três DLL adaptadas é uma referência operacional a migrar, não a arquitetura final.

- Entrada pública única: https://serveriptv.duckdns.org. DuckDNS é DNS público, não tradução de protocolo nem anonimização por si só. Não devolver ao cliente origens, URLs, credenciais ou redirecionamentos para o fornecedor Mega OTT.
- Login normal na aplicação oficial Jellyfin com utilizador/password da subscrição Mega OTT. VivoAPK valida internamente por Xtream Codes (não exigir M3U, portal, URL adicional ou nova conta ao cliente), resolve o DNS exato e autorizado da subscrição e respeita os campos específicos Samsung/LG. As apps oficiais falam a API Jellyfin; não presumir que falam Xtream nativamente.
- VivoAPK é a ponte mínima de autenticação, autorização, catálogo, metadados e passagem dos conteúdos autorizados, não um segundo motor multimédia. Utilizar somente interfaces/configuração oficialmente suportadas pelo Jellyfin stock. Um conector/plugin padrão de autenticação, catálogo ou fonte é distinto de modificar o núcleo; caso necessário, provar compatibilidade stock e reduzir ao estritamente indispensável. Não adicionar componentes redundantes.
- O Jellyfin original assume as bibliotecas Filmes/Séries/TV, pesquisa, favoritos, imagens, guia, reprodução, codecs e gestão normal de cache. Não armazenar filmes, séries ou fluxos completos na VPS. Manter apenas configurações, metadados, base de dados e cache transitória estritamente necessária; privilegiar passagem dos bytes originais e Direct Play/remux nativo quando compatível. Não impor redução de qualidade. Sem prometer latência zero ou transcodificação 4K sustentada.
- Preservar isolamento por subscrição, validação de expiração/revogação, credenciais, direitos de acesso e limites do fornecedor. Não usar M3U global partilhada para clientes de direitos diferentes; se formato interno M3U/XMLTV for necessário para a interface nativa Live TV, não o apresentar como método de login nem assumir que resolve o isolamento. Referências leves de VOD/episódios são uma opção a verificar, não solução certificada.
- A próxima implementação deve trabalhar no próprio VivoAPK e validar o caminho mínimo com distribuição oficial Jellyfin intacta (hashes oficiais de todos os binários, sem substituir core), catálogo representativo, login e imagem/áudio/Stop em conteúdos autorizados, isolamento de duas contas, ausência de exposição do fornecedor, ocupação e latência. Aproveitar os componentes existentes; não repetir os ensaios que dependiam das DLL adaptadas como prova de stock. Se uma capacidade não for suportada no núcleo stock, reportar a limitação e procurar uma interface suportada, não patchar o Jellyfin.
- Remover o PINK IPTV só depois da substituição funcional e verificação do inventário/serviços/rollback. O serviço jellyfin-pink.service é o Jellyfin ativo e não pode ser confundido com o antigo PINK. Não apagar backups/cofre ou fundir branches divergentes automaticamente.

A confirmação documental de plugins oficiais de autenticação, canais e TV consta em https://jellyfin.org/docs/general/server/plugins/ ; M3U/XMLTV em https://jellyfin.org/docs/general/server/live-tv/ ; modos nativos em https://jellyfin.org/docs/general/post-install/transcoding/ . O código existente MegaAuthenticationProvider.cs implementa IAuthenticationProvider; já existe resolução DNS e autenticação, pelo que não é necessário reinventar esses componentes. A auditoria comparativa e as secções abaixo são histórico e evidência, não aprovação do núcleo modificado como produto final.

**Estado desta alteração: requisitos fixados; implementação stock ainda não certificada.** Nenhuma alteração operacional à VPS ou aos binários nesta atualização do contrato.


## Retoma — simplificação do catálogo: hierarquia de séries e prioridade à navegação (30/11/2026)

O utilizador autorizou avançar com catálogo, temporadas/episódios/imagens. Candidata ainda não instalada. Commits [f6db3d16f9788c91346d6c21ee576d7ddec3a118](https://github.com/martaxi-boss/Vivoapk/commit/f6db3d16f9788c91346d6c21ee576d7ddec3a118) e [ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34](https://github.com/martaxi-boss/Vivoapk/commit/ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34), somente VivoapkLivePreviewChannel.cs, VivoapkNativePresentation.cs, VivoapkNativeMetadataFilter.cs. Core, Web, FFmpeg, DNS, backend, protocolos de reprodução e configuração da VPS não alterados.

Causa estrutural confirmada no código: FIFO de roots/categories/entries/seasons/episodes colocava dezenas de milhares de temporadas antes dos primeiros episódios. MegaResolverClient.SeriesDetailAsync/backend CatalogService.series_detail já devolvem temporadas+episódios do mesmo get_series_info autorizado; chamada separada por temporada era redundante. Reutilizada a mesma transformação ChannelItemInfo e IDs existentes, sem mudar origem ou autorização. Fila de hierarquias separada, intercalada com páginas top-level; 1 série por passagem com páginas restantes, até 4 depois. Rotação em falha preserva trabalho pendente e não bloqueia outras séries. O mesmo materializador responde à navegação real de utilizador autenticado em TvShowsController.GetSeasons/GetEpisodes e ItemsController.GetItems/GetItemsByUserIdLegacy, com verificação de visibilidade nativa, slot, família, snapshot e prazo 20s. Não substitui o resultado da API: controller Jellyfin original aplica paginação/ordenação/visibilidade. Marker de hierarquia completa (5min) evita pedido duplicado imediato; falhas preservam índice, sem certificar disponibilidade ou rapidez de todas as séries. Locks por 64 stripes serializam gravação/enrichment/reconciliação de hierarquia; alterações recentes não são removidas pela reconciliação de um percurso anterior. Não é uma certificação real, ainda falta CI e confirmação na app.

Cartazes/logótipos: aproveita a fila/obtenção de imagens existente. Páginas reais da app priorizam até 12 itens sem imagem, conjunto pendente limitado512 e fila visível32 por cursor; reverificação de propriedade no consumidor. Preservado limite de 128MiB para imagens em segundo plano; até512MiB por subscritor para navegação real, apenas com reserva de 8GiB livres (limites escolhidos para proteger VPS). Isto não garante imagens de todo o catálogo nem resolve definitivamente o teto para centenas de milhares de títulos. Não inventar imagens, não baixar vídeos completos. Não aumentar ilimitadamente a cache. Não alterar monitor de entitlements nesta correção.

Primeira compilação f6db3d16 run46524713407 success. Candidata final ef3ec44b: [build 46524972914](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524972914), [presentation 46524973056](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524973056), [stock 46524972908](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524972908) observadas in_progress. Só CI existente, não criar novos ensaios de encoder. A seguir confirmar três resultados, artefacto exato e transferência pinada; migração de plugin apenas com rollback, sem reinstalar core/backend nem iniciar experiências sintéticas na VPS. Produção mantém r508 e manifesto anterior; catálogo incompleto até prova real. Preservar dados, backups e cofre.

## Auditoria de produção e higienização — r509 / r510 / r511 (30/11/2026)

**Alinhamento confirmado:** r509 [46522788591](https://github.com/martaxi-boss/VPS/actions/runs/46522788591), artefacto SHA256 01df2d01a5665adb8d232c9b7a2154667a870792bf2f7b29699c3652062db3ae, CRC válido. Todos os pins core/plugin/backend/Web e bibliotecas carregadas corresponderam, incluindo 2820 ficheiros servidor, 2348 Web, backend 73 ficheiros, configuração encoder intacta, um Jellyfin, zero FFmpeg/FFprobe, zero resíduos r501–506, cache vídeo 0 bytes, snapshot de rollback presente, quatro serviços ativos, unidades antigas PINK backend/VPN not-found/inactive. A consulta antiga de imagens excedeu o orçamento e o relatório r509 terminou completed=false (OperationalError), sem alteração da produção; não ocultar essa limitação.

**Higiene VPS confirmada:** [r510 / 46523339599](https://github.com/martaxi-boss/VPS/actions/runs/46523339599) completed=true, exit0, SHA256 f2bad5cbb25e59396f17fe1af56a6c7b7fe4026c875daa22f1291ff09d34ca20. Eliminou 12 diretórios bin/obj gerados em checkouts antigos, 2662020 bytes, zero referências não verificadas, preservou snapshot e plugin; sem restart. [r511 / 46523660598](https://github.com/martaxi-boss/VPS/actions/runs/46523660598) completed=true, exit0, SHA256 e5da7e6a23b43461e92a5e60a378180855ffd7b7d852a2d73727639f76808eaf. Eliminou 31 versões de pacotes NuGet regeneráveis (156672451 bytes), zero referências ativas/incertas, preservou dotnet-home e snapshot, serviços inalterados. Total 159334471 bytes libertados; espaço livre 30770278400 bytes. Não apagar backups, stages de rollback, cofre, tool runtime compartilhado, nem checkout histórico /srv/projects/Vivoapk/source (HEAD 74b6a02be199a29c305058d2875063eb46c1b61d, não é o backend ativo). Build-cache restante 35623849 bytes preservado por prudência; não é componente de reprodução. Cache media 0 bytes.

**GitHub:** branch operacional commit 23f3e07bd0a1b587c930cc8e01fb3ad75c63fde7 atualizou README, arquitetura, manifesto e retirou dois workflows históricos de núcleo modificado. A árvore jellyfin-auth SHA 3a42445a6aab902370cf5df875d2b4aa36ccf451 corresponde à fonte instalada 1526f9c4; árvore backend 87f748a5eab9a26c1af9194bed394351803b943e corresponde à fonte instalada 68f64961. Não recompilar por alterações documentais. Main anterior divergente (256/128 commits) marcada não implantável no commit ac0362f7de2d5bdf3eda91e8765fb529fe23a820; sem merge/reset. VPS commit 5c21cfa1feb153061de02a7141436fb974e8c2f7 retirou 498 pedidos históricos até r492 (13498818 bytes na árvore atual), zero restantes nesse intervalo, preservados no histórico. Run 46523206587 falhou na validação porque índice Markdown estava na pasta de pedidos; não chegou a SSH. Corrigido em f044751ac7cb6b35c437598cb1a4e64ea6483cc1, índice fora dos pedidos em docs/VIVOAPK-HISTORICO-FERRARI.md. Nenhuma execução antiga reativada. Os README internos de código e ferramentas de migração antigas ficam como histórico; manifesto operacional tem precedência. Não utilizar fonte de main ou checkout VPS antigo para instalar.

**LIMITE REAL antes de teste físico:** r510 contagem de entidades nativas indexadas (não total de catálogo autorizado confirmado): LiveTvChannel 7859, Movie 163256, Series 65615, Season 504; nenhuma linha Episode encontrada na consulta. Imagens associadas: 1502 canais, 1382 filmes; 2884 ficheiros, 134217533 bytes, praticamente teto de 128 MiB por dono definido no código. Não observada conclusão integral do percurso de catálogo nos logs desde r508. A fila atual indexa em lotes até 256, com categorias/entradas antes das temporadas/episódios; cursores em RAM recomeçam no login após restart. Isso pode explicar a incompletude; não inventar causa única sem confirmação. Não declarar importação completa, apresentação profissional completa ou revogação contínua de contas. Config ativa NativePresentation, NativeProgressivePlayback, NativePrivatePlayback, CategoryNavigation, PilotLiveChannels; MonitorEntitlements=false; 1 slot reservado. O plugin mantém classes de nome piloto usadas para origem/autorizações; build normal exclui VIVOAPK_NATIVE_PLAYBACK_LAB. A ponte privada e o decorador ITranscodeManager para HLS fallback são código nosso ativo, não funções fornecidas apenas por DNS. Jellyfin core e Web são originais; aplicação física DirectPlay ainda por testar. Não introduzir outra APK, serviço, FFmpeg ou afinação de qualidade. Próxima prioridade funcional é catálogo nativo completo/temporadas/episódios/imagens com mínimo conector, não mais experiências de encoder.

## Estado de produção confirmado — r508 (30/11/2026)

O relatório interno do [r508](https://github.com/martaxi-boss/VPS/actions/runs/46521593674) tem completed=true, production_activation=true, journal_phase=committed, four_services_active=true, rollback=false. ZIP SHA256 a758e9e055e06167d68b4af9228cd47d427a9d3e716b6da0e1078f8049f9aa72, CRC exterior e interior válidos, REA exit0. Instalados 2820 ficheiros de servidor Jellyfin 12.4 original e 2348 Web originais; restauradas as três DLL stock. Plugin fonte 1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4, hash 18eb541225688f4a910507d638c44ebae983300b70d4d9ae27186f9693ee0f24. Backend 68f64961 preservado; configurações de qualidade intactas. Snapshot/rollback preservado. A auditoria de produção e higiene r509 está [aqui](https://github.com/martaxi-boss/VPS/actions/runs/46522788591). Não afirmar DirectPlay live físico ou catálogo completo até confirmar. Fonte de verdade de versões: [docs/ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md). As secções anteriores são histórico, não instruções para instalar versões antigas. A main antiga está divergente e não deve ser utilizada para implantação.

## Retoma — r507 aprovado; instalação original r508 submetida

[r507 / 46520361752](https://github.com/martaxi-boss/VPS/actions/runs/46520361752) SUCCESS transporte e relatório interno completed=true, exit 0; artefacto 15428025516 descarregado, SHA256 64393890f2e30ee91067dce5faee0d4587758a7fcf64da9efd69037cd1465a10, CRC exterior/interior válidos. 2820 ficheiros stock e instalados: exatamente as três DLL anteriormente modificadas diferem, zero diferenças inesperadas; 2348 ficheiros Web integralmente stock. Backend 73 ficheiros/digest preservado. Seis ficheiros preparados no stage root-owned 1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4, receipt SHA256 6a958811b6b47680264d848db6e9a9c1315196f71fcd31a09dca730acc6db824. Produção intocada no r507.

Por indicação do utilizador, avançar para instalação sem repetir ensaios de encoder. Adaptação mínima do mecanismo de migração existente em commits 801233f8350e60436347c130872b20c4771fba02 e a85aab3ff0bc6a3dbe2384178baf55587f855a54. Reutiliza NativePresentationTransaction/NativeMetadataSnapshot: seis alvos (plugin, XML existente sem mudança de conteúdo, 3 DLL oficiais, drop-in Jellyfin acrescenta VIVOAPK_STOCK_LIVE_WINDOW=1 para a política HLS fallback já aprovada; nenhuma alteração aos codecs/presets). Backend, nginx e PostgreSQL permanecem ativos e com PID preservado; não reinicia backend. Verifica antes ausência de encoder e conexões TCP privadas estabelecidas, espaço snapshot/rollback, hashes exatos do stage e produção, identidade plugin, administrador, configuração, proteção e serviços. A verificação de inatividade é conservadora, não prova ausência de todos os clientes entre pedidos. Snapshot offline data/config + backups de alvos; rollback em falha; novo processo Jellyfin original mapeia os três binários oficiais e plugin aprovado; verifica inventários completos runtime/web inalterados salvo três DLL, backend e configuração FFmpeg intactos, health/API e proteção. Nenhum novo servidor/player.

**r508** [execução 46521593674](https://github.com/martaxi-boss/VPS/actions/runs/46521593674), commit VPS a5200571472a4dcc5ed40a4068530a15621601cb, request ferrari-requests/job-vivoapk-activate-original-jellyfin-20261130-r508.json. Observado in_progress; script obtém cinco módulos pinados a blobs Git imutáveis do commit a85aab3f, verifica hashes/sintaxe antes de executar a transação. Confirmar artefacto interno: completed=true, production_activation=true, journal_phase=committed, four_services_active=true. Se bloqueado, verificar motivo real e journal antes de reexecutar; não ignorar atividade de utilizadores, não repetir migração cegamente, não apagar backups/cofre/PINK. Só depois de instalação confirmada, validar na app oficial e confirmar catálogo completo. DirectPlay live físico ainda não certificado. Se falha ou timeout, verificar estado e journal; recuperar apenas transação exata com mesmo adapter, nunca sobrescrever release posterior.

## Retoma — 30/11/2026, CI original aprovada; preparação dos ficheiros de instalação r507

Candidata exata **1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4**, [build 46518805690](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805690) SUCCESS 21:38:48, [presentation 46518805819](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805819) SUCCESS 21:41:44, [stock 46518805646](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805646) SUCCESS 21:44:00. Registo job 142201622699: finite e live PASS; stock core unchanged PASS; sete Live TV HLS com 25 frames vídeo/46 áudio, primeira amostra 2.402–2.702s, Stop 2.502–2.936s, zero recuperações closed-pipe; janela sequência16/pico24, inicial eliminado e amostra tardia descodificada. Seis famílias de perfil e reutilização da fonte vinculada passaram. São ensaios automáticos anteriores de regressão, não prova de DirectPlay live em dispositivo físico; não confundir com aprovação de todos os equipamentos.

Artefacto ordinário 15427130176 descarregado e verificado: ZIP CRC válido, SHA256 19f7feb0cab03c53951aab350215791c5f17f116dd24a1d94d63b14bc4a1c3b7, DLL 18eb541225688f4a910507d638c44ebae983300b70d4d9ae27186f9693ee0f24, meta 253dd2f2e9b2516a4b754874d03ae86d7d27d84e008f93f3a3bd3bfaf8ad4873. Transfer-only workflow pinado commit 19fde71a37599f0e40c7921f7231f83699c3ecac, [run 46520123217](https://github.com/martaxi-boss/Vivoapk/actions/runs/46520123217) SUCCESS: verificou três CIs do mesmo source, ZIP e DLL, criou blob imutável 9924f3b031d489136d4822b15299bcd1ba673e87 e readback idêntico. Não fez novos ensaios nem instalou nada.

Preparação real dos ficheiros na VPS **r507** [run 46520361752](https://github.com/martaxi-boss/VPS/actions/runs/46520361752), commit 2b4feba12930e82ed4b40e18fb5e5212f170e06b, request ferrari-requests/job-vivoapk-stage-approved-stock-directplay-20261130-r507.json, observado in_progress. Reutiliza transporte Ferrari/REA e pasta existente native-presentation-stage; escreve somente release isolada 1526f9c4... com DLL/meta aprovadas, três DLL originais retiradas de archive servidor oficial de SHA pinado e release.json root-controlled. Compara todos os ficheiros do runtime atual com stock (espera exatamente as três DLL modificadas), Web com pacote original pinado, backend existente73 ficheiros/digest 68f64961, produção plugin/core e estado/PID dos quatro serviços antes/depois. Downloads/extrações temporários limpos; nenhum teste de reprodução, novo player, alteração do encoder, restart ou ativação. Se houver diferença extra de runtime ou webdir, falhar em segurança e investigar o inventário sem substituir arbitrariamente ficheiros. Confirmar relatório interno r507, não apenas GitHub verde.

Migração ainda não efetuada. O adaptador antigo infra/activate_native_presentation.py e NativePresentationTransaction estão pinados à migração antiga de quatro alvos, incluindo backend/dropin e controller modificado; não reutilizar cegamente para ativar stock. Preparar adaptação mínima da transação existente com backups/rollback dos alvos reais, preservar backend já aprovado, config existente, credenciais e administrador; verificar sessões ativas antes de qualquer janela de manutenção. Próxima validação relevante nas apps oficiais físicas, não mais experiências de presets. Não desinstalar PINK/cofre/backups. Sem novos testes sintéticos iniciados nesta etapa.

## Retoma — 30/11/2026, DirectPlay live compilado; correção mínima na ordem do Stop original

Candidata 48c177895b9af6b406d300753dfd80d8b37ea969: [build 46510409680](https://github.com/martaxi-boss/Vivoapk/actions/runs/46510409680) SUCCESS, [presentation 46510409472](https://github.com/martaxi-boss/Vivoapk/actions/runs/46510409472) SUCCESS. [stock 46510409477](https://github.com/martaxi-boss/Vivoapk/actions/runs/46510409477) FAILURE: finite PASS, native runtime unchanged PASS, live HLS fallback (fixture com DirectPlayProfiles vazio) primeiro canal PASS, janela 16/pico 24/remoção inicial e amostra tardia PASS; segundo Stop falhou. Artefacto 15422762745 descarregado, SHA256 085efaf6ba3265ca11a80c1d617f242220281fc18dc549c8e1cb508a1bff4c18 e CRC confirmados. Diagnóstico interno: status 500, refusal_stages=["native_response"], broken_pipe_logged=true, active_backend_sessions=1, cache_file_count=4. Não é uma falha comprovada de DirectPlay live. A CI anterior não certificou a nova via DirectPlay live em dispositivo físico.

Inspeção da fonte original 83d0d0e7f76e23e2e085c8ff67d28b772d35967d: PlaystateController.ReportPlaybackStopped chama KillTranscodingJobs, TranscodeManager remove/cancela job, chama TranscodingJob.Stop (escreve q no stdin, espera 5 s e termina se necessário, só captura InvalidOperationException), depois elimina cache e regista Stop nativo. A nossa interrupção antecipada do leitor TS via InterruptLiveAsync é uma causa plausível de corrida com stdin do FFmpeg, não uma causa raiz definitivamente provada por stack trace. Corrigido apenas PrivateLiveRecovery.cs em [1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4](https://github.com/martaxi-boss/Vivoapk/commit/1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4): HLS mantém input até Stop original; recuperação normal já retira lease após job sair; interrupção explícita só para DirectPlay live sem encoder, depois de drenar pedidos. Não alterar core, não mascarar HTTP 500, não baixar qualidade, não criar workflows/ensaios novos.

CI automática [build 46518805690](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805690), [stock 46518805646](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805646), [presentation 46518805819](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805819) observada queued/in_progress. Confirmar os resultados antes de instalar. Próxima etapa útil, conforme orientação do utilizador: validar a integração na aplicação oficial real com DirectPlay e a distribuição stock, preservando rollback. Sem alteração na produção nem experimentação adicional de encoder. PINK/cofre/backups preservados.

## Direção definitiva solicitada — 30/11/2026: ligação original primeiro, sem novas experiências de encoder

O utilizador rejeitou a continuação das experiências de presets/conversões e pediu que a integração utilize as capacidades já confirmadas de Jellyfin e Mega OTT: H.264, HEVC/H.265, AAC, MPEG-TS, MP4. Manter a distribuição original, apps oficiais, DNS público único serveriptv.duckdns.org, credenciais e catálogo do fornecedor só na ponte; DNS não substitui autenticação/API de catálogo Xtream nem transporta vídeo. Reutilizar DirectPlay nativo sempre que perfil real do cliente o permita, sem forçar codecs, resolução, fps, bitrate ou inventar leitor, painel, endpoint público ou serviço. HLS nativo existente como fallback para clientes que não podem consumir TS original; remux sem recodificar quando compatível. Não presumir HEVC incompatível com todos os equipamentos a partir do Chromium Linux headless. Não iniciar novos ensaios sintéticos/afinações de encoder. A próxima demonstração relevante é nas apps oficiais reais, sem certificar dispositivos por emulação.

**Alteração concreta na branch existente** [48c177895b9af6b406d300753dfd80d8b37ea969](https://github.com/martaxi-boss/Vivoapk/commit/48c177895b9af6b406d300753dfd80d8b37ea969), 4 ficheiros do plugin, zero alterações de core, backend, player, infra ou presets. Inspeção da fonte oficial pinada 83d0d0e7f76e23e2e085c8ff67d28b772d35967d: Jellyfin.Api/Controllers/VideosController.cs Static=true + MediaProtocol.Http usa FileStreamResponseHelpers.GetStaticRemoteStreamResult, com HttpCompletionOption.ResponseHeadersRead e FileStreamResult; MediaInfoHelper/StreamBuilder selecionam DirectPlay segundo perfil original. O plugin antes impedia DirectPlay de live (NativePrivatePlaybackMode: kind != "live"), restringia o static endpoint a media finita (PrivateNativeProgressive/PrivateLiveRecovery). Agora a mesma funcionalidade NativeProgressivePlayback existente anuncia elegibilidade DirectPlay somente para live nativa, TS contínuo real, container mpegts/ts e URL privada exata loopback /vivoapk/{48hex}/stream.ts de lease já autorizada. Mantém escolha do perfil original, nunca declara compatibilidade de codec por força. A rota pública existente /Videos/{id}/stream?Static=true, os mesmos seletores de dono/device/item/session, validação de entitlements, sanitização de URL interna e lease single-reader; aceita apenas Range inicial bytes=0- quando live. Reutiliza o scope de fonte ligada já existente na TV nativa, não abre nova sessão de fornecedor nem cria cache/FFmpeg para DirectPlay. Mantém caminho HLS e restante media finita anteriores. Não é uma certificação de funcionamento real: confirmar compilação automática e, se instalarmos a candidata, DirectPlay real em app compatível, Stop/limpeza e isolamento. Não remover guardas nem forçar DirectPlay em cliente incompatível.

GitHub CI disparada automaticamente pelo commit: [build 46510409680](https://github.com/martaxi-boss/Vivoapk/actions/runs/46510409680), [stock 46510409477](https://github.com/martaxi-boss/Vivoapk/actions/runs/46510409477), [presentation 46510409472](https://github.com/martaxi-boss/Vivoapk/actions/runs/46510409472), observadas in_progress. Não foi criado novo workflow nem novo ensaio VPS. R506 já terminou transporte success, não usar o resultado para impor preset, não autorizar mudanças de encoder. Produção intocada; instalação atual ainda tem DLL core historicamente modificadas e migração para stock permanece pendente de validação da candidata e rollback, catálogo completo e apps físicas ainda não certificados. PINK/cofre/backups preservados. Não atribuir ao utilizador aprovação de transcodificação universal.

## Retoma — 30/11/2026, r505 identifica limitação de transcodificação Full HD HEVC a 50 fps; ensaio nativo superfast r506

Ferrari/REA [r505 / 46502688482](https://github.com/martaxi-boss/VPS/actions/runs/46502688482) transporte SUCCESS às 20:12:30 UTC, artefacto 15419242345 descarregado e SHA256 ad8c88a922fc403c9fbac0b0e3c6f0a3b97aa0b288c9454a4ba45b345b91ab39 confirmado, CRC exterior e interior válidos. REA exit 0 e relatório completo de 3310 bytes, **completed=false** pela fluidez desktop. DLL 210754f e backend 68f64961 exatos. Login 9.356s. Linha autorizada ativa/ociosa. Ausência dos resíduos r504 verificada. Web oficial desktop: primeiro frame 21.530s; HEVC/AAC 1920x1080 50 fps ~4.794 Mbit/s de origem; 109.018s de avanço em 120.467s reais, 5449 frames contabilizados, 1871 dropped, 11.027s ready<3, 10.024s lentos, buffer médio 2.335s, seis waiting, playbackRate=1, zero erro. Web móvel: primeiro frame 12.905s; HEVC/AAC 1920x1080 50 fps ~4.783 Mbit/s; avanço 20.729s/25.082s, 1040 frames contabilizados/110 dropped, cinco segundos sem dados suficientes, quatro waiting, critério anterior de continuidade passou no ensaio curto. Ambos media/Start/Progress/Stop PASS, 241/56 pedidos de media sem erros, zero page errors. Nenhum dispositivo físico certificado.

FFmpeg original converteu vídeo HEVC→H264 libx264 veryfast, áudio copy, velocidade reportada média 0.885x, máxima 0.907x (40 observações extraídas de logs); encoder médio ~1.915/2.039 cores, picos 2.724/2.661, CPU agregada 77.138% média/98.7% máxima (250 amostras). A transcodificação abaixo do tempo real é uma limitação confirmada nesta amostra, não prova de que toda a rede ou browser esteja isenta de limitações. Buffer insuficiente e drops observados. Não forçar HEVC em clientes incompatíveis, não ocultar redução de qualidade. A reprodução compatível com origem permanece preferencial.

Janela real **PASS**: duas janelas nativas, sequência 0→101 e 0→14, máximo 12 entradas, zero playlists inválidas, ambas eliminaram segmentos iniciais durante reprodução, pico 24 ficheiros/17237908 bytes. Stop real dos dois clientes, cache=0, sessões privadas=0. Quatro reutilizações da fonte vinculada, dois encoders janela, zero erros de media backend. Todas as 12 flags de checks true, stock runtime/web, produção core/serviços/socket/namespace, schema/processos/ficheiros descartáveis limpos. Não voltar a corrigir a cache já aprovada.

Próximo ensaio **r506** submetido pelo commit VPS [f125868](https://github.com/martaxi-boss/VPS/commit/f125868690e033f54358580f4d02e5afeeea2304), request ferrari-requests/job-vivoapk-stock-native-superfast-fullhd-20261130-r506.json. Mesma DLL, backend, servidor/Web oficiais e FFmpeg pinados; exclusivamente no configdir descartável, encoding.xml com EncoderPreset=superfast, restantes opções default (H264Crf=23, threads auto, negociação resolução/fps/bitrate), em vez do preset veryfast selecionado por auto observado. Confirmado upstream fixado 83d0d0e7f76e23e2e085c8ff67d28b772d35967d: EncodingConfigurationStore usa key encoding, EncodingOptions e EncoderPreset suportam superfast, EncodingHelper.GetEncoderParam usa preset explícito; sem patch de DLL ou código do player. Preset mais rápido altera eficiência de compressão/qualidade percebida, não assumir equivalência visual nem aprovar só por resolução. Verifica ausência de resíduos r505 e r504 e enumera apenas contagem de dispositivos de aceleração e permissões (não instala drivers nem ativa hardware). Exige ambos os ensaios reais desktop 120s/móvel 25s comparáveis a HEVC 1080p50, libx264 superfast/audio copy observados, mesma regra de continuidade, velocidade FFmpeg média >=0.98 (tolerância de medição, não prova de margem), janela e Stop/cache zero, relatório compacto e integridade produção. Se não cumprir, investigar configuração/hardware/capacidade real sem baixar resolução/fps nem afirmar qualidade igual. Nenhuma ativação de produção, não alterar PINK/cofre/backups. Depois de fluidez certificada continuam pendentes seek final/Stop anómalo e migração transacional com rollback.

## Retoma — 30/11/2026, r504 confirma janela real; fluidez Full HD ainda não certificada

Ferrari/REA [r504 / 46493931319](https://github.com/martaxi-boss/VPS/actions/runs/46493931319) transporte SUCCESS às 19:23:25 UTC; artefacto 15413881149 descarregado, SHA256 4d120a11070140e9c3e059da98b2d61c8c92d9ede654a478b9199ddbbb70e371 confirmado, CRC ZIP exterior/interior válido. REA exit 0, porém saída JSON interna **completed=false** e truncada após 8190 bytes (duas frames de 4095 bytes; ferramenta não declarou truncated). Não afirmar aprovação integral nem inferir campos finais ausentes. Prefixo confirma candidata 210754f / DLL 9b975ef1febd5f322844569c6f8beaffbdf6399b12f9f8df925675181a30f43d, backend 68f64961, linha ativa/ociosa, login 9.400s, 1 Movie/Series/Season/Episode/TvChannel, arte/informação/20 programas. TV real desktop: primeira imagem ~14.942s, 1920x1080 (diferente da amostra 720p r503), 4755 frames adicionais, áudio descodificado 1599036 bytes observado no diagnóstico, zero page errors, PlaybackInfo200, Start/Progress204 e pedidos media200. Avanço 94.938s em intervalo pedido de 120s; não cumpre mínimo 110s, reason live_continuity_not_verified. Não há erro HTMLVideoElement, mas isso não exclui stalls. Stop e Web mobile não executados devido ao fail-fast. Não presumir causa: pode ser velocidade do encoder, buffer/entrada, browser headless/recursos ou timestamps; medir. CPU encoder observado no fim 1.402–2.650 cores (4 visíveis); sem codec/velocidade final no relatório truncado.

**Janela real aprovada isoladamente:** 135 observações do playlist original, sequência 0→87, máximo 12 entradas, nenhum EVENT/ENDLIST, zero playlists inválidas, segmento inicial desapareceu durante emissão, pico 24 ficheiros TS / 21100556 bytes. Prova que FFmpeg nativo faz a eliminação contínua, mas não aprovação de fluidez, Stop ou todas as qualidades. Flags observadas stock_runtime_unchanged=true, stock_web_unchanged=true, production_core_preserved=true. Flags finais de DB/processos/ficheiros/socket/serviços não recuperáveis do relatório cortado; conferir resíduos r504 antes de novo ensaio. Sem ativação de produção.

Ferrari/REA [r505 / 46502688482](https://github.com/martaxi-boss/VPS/actions/runs/46502688482), VPS commit 5b2efcc707be438504a8e36165ee6b6841f9712e, submetido e observado in_progress. **Sem alterar plugin, backend, qualidade ou critérios de fluidez.** Usa mesma DLL exata, FFmpeg e Jellyfin stock pinados; verifica ausência dos diretórios/schema temporários r504, requer linha autorizada ociosa. Mantém desktop 120s/mobile 25s e critério original, medindo tempo real, avanço, frames descodificados/perdidos, falta de dados/buffer, velocidade de reprodução e eventos; observa codec/fps/bitrate da origem, argumentos allowlist de codec/preset do FFmpeg, carga encoder/browser/host e duração de segmentos distintos vs tempo de produção. Executa Stop e tenta outro cliente mesmo se falhar fluidez, salvo falha de Stop. Não reduzir qualidade, não contornar segurança, não inventar causa. Novo resumo JSON whitelist <=3900 bytes para evitar truncação e preservar flags de limpeza. Confirmar relatório interno e decidir correção com dados; migração continua bloqueada. Produção PINK/cofre/backups não alterados, zero aparelhos físicos certificados.

## Retoma — 30/11/2026, janela contínua aprovada em CI stock; ensaio real r504 submetido

Candidata exata 210754f2468dfb42bed55d06200fd21c55cdf34e. [Stock 46489605913](https://github.com/martaxi-boss/Vivoapk/actions/runs/46489605913) SUCCESS às 19:01:11 UTC; logs confirmam STOCK_PLAYBACK=finite:PASS, STOCK_PLAYBACK=live:PASS, STOCK_CORE_UNCHANGED=PASS, sete NATIVE_STOCK_LIVE_WINDOW_OPTIONS=PASS e sete NATIVE_LIVE_CATALOGUE_OUTAGE_DURING_BOUND_PLAYBACK=PASS. Ensaio contínuo fixture: sequência 16, pico 24 ficheiros TS, segmentos iniciais eliminados durante reprodução, amostra tardia descodificada. Sete ensaios TV com 25 frames vídeo/46 áudio, primeira amostra 2.438–2.742s, Stop 1.550–1.587s. Regressões finitas Direct Play, isolamento, seletor Range, Stop/replay, revogação/abandono e seis famílias de cliente PASS. Artefacto stock 15411582026 digest anunciado sha256:cecdfaa0a56fd685115efdcde11e1466d631e9383fd18389b1d050aba67f26c9 (logs consultados; ZIP não descarregado nesta revisão). [Build 46489606002](https://github.com/martaxi-boss/Vivoapk/actions/runs/46489606002) SUCCESS, zero warnings/erros, 24/24 verificações sintéticas e transformação exata/recusa da janela PASS. [Apresentação 46489605935](https://github.com/martaxi-boss/Vivoapk/actions/runs/46489605935) SUCCESS, incluindo paginação, favoritos, persistência, rollback de metadados, Web desktop/mobile cards, expiração/renovação e isolamento. Tudo isto são fixtures, não certificação de aparelhos físicos ou horas de emissão real.

Artefacto ordinário 15410168761 descarregado e SHA256 17f577a6870a190df147d160f5049804e0264ad096efdf70e6184c66a64f2911/CRC ZIP confirmados. DLL plugin 9b975ef1febd5f322844569c6f8beaffbdf6399b12f9f8df925675181a30f43d; meta.json 253dd2f2e9b2516a4b754874d03ae86d7d27d84e008f93f3a3bd3bfaf8ad4873. Transferência [46493716965](https://github.com/martaxi-boss/Vivoapk/actions/runs/46493716965) SUCCESS, commit 975d04b8fc4f06cfeebb9609a7379711d925a871, verificou origem e os três runs, digest, membros do ZIP, publica e relê blob Git ee925321fc488d4adb2971d4e045f11e67863e23; smoke skipped neste run por ser apenas transferência. Não há deployment. A CI stock compilou separadamente a mesma fonte, não se presume identidade binária sem comparar hashes.

Ferrari/REA [r504 / 46493931319](https://github.com/martaxi-boss/VPS/actions/runs/46493931319), VPS commit 1040606a9ec26d139f79d4903417a6da70474024, submetido e observado queued. Reutiliza backend imutável 68f64961, instala apenas a DLL candidata no diretório descartável, stock server/Web pinados, opt-in VIVOAPK_STOCK_LIVE_WINDOW=1 só no runtime isolado. Web oficial, RTP1 da amostra autorizada, desktop 120s/mobile 25s após primeiro frame. Exige A/V contínuos, Start/Progress/Stop, ausência de HTTP media >=400, no máximo 12 entradas por playlist e 26 ficheiros TS observados, sequência avança >=16 numa janela e segmentos iniciais observados realmente desaparecem enquanto o mesmo encoder continua a servir novas amostras. Observa respostas originais, sem alterar rotas/conteúdo, não emite URLs/stems/credenciais. Pico <=256MiB no teste, zero cache/sessões após Stop; hashes stock e produção intactos. Confirmar JSON interno, não só workflow. Duração limitada: não declarar funcionamento prolongado durante horas/limite absoluto para todos os bitrates. Se passar, fechar gates de seek final/Stop anómalo e preparar migração transacional com rollback; não voltar a DLL core alteradas. Produção PINK/cofre/backups intocados. Nenhum dispositivo físico certificado.

## Retoma — 30/11/2026, TV real stock aprovada; janela contínua de cache ainda por certificar

Ferrari/REA [r503 / 46488142996](https://github.com/martaxi-boss/VPS/actions/runs/46488142996): transporte SUCCESS às 18:50:54 UTC; artefacto 15411530777 descarregado, SHA256 189ff64027809f1344516517d9fc7e380804f9dc7343316ab85b62d17e66145b confirmado, CRC exterior/interior válido. REA exit 0 e JSON interno **completed=true**. Candidata exata 9c18933/DLL 52859f242f207a2694bbb2ae563ab3ffa6f6ca77cddf457669082ab855834323, backend 68f64961, servidor/Web Jellyfin 12.4 originais, linha autorizada ativa/ociosa. Login 9.753s, amostra Movie/Series/Season/Episode/TvChannel, arte/informação e 20 programas. TV Web desktop: primeiro frame 11.470s, 1280x720, 553247 bytes áudio descodificados, 45.008s avanço e 2251 frames adicionais em 45s. Web mobile: 9.693s, 1280x720, 193150 bytes áudio descodificados, 15.008s avanço e 751 frames adicionais em 15s. 82 pedidos de media HTTP200; Start/Progress/Stop204, zero erros de página, 2 negociações HTTP200, 4 reutilizações da fonte live vinculada, nenhuma recusa. Encoder nativo vídeo copy/áudio copy, sem redução de qualidade. Pico transitório 29287016 bytes e 37 segmentos, 160 amostras; depois Stop cache=0, sessões privadas=0, cursores finitos=0, zero órfãos reapados. DB/processos/ficheiros temporários limpos; hashes stock pré/pós iguais, produção/3 DLL/socket/namespace preservados. Junto aos r501/r502 prova reprodução real de filmes/séries/TV em ambiente isolado, não certificação física, catálogo completo ou funcionamento prolongado.

Limitação antes da migração: no código upstream pinado 83d0d0e7f76e23e2e085c8ff67d28b772d35967d, MediaBrowser.MediaEncoding/Transcoding/TranscodeManager.cs EnableSegmentCleaning exige RunTimeTicks conhecido >=5 min; Live TV infinito tem duração ausente. Jellyfin.Api/Controllers/DynamicHlsController.cs gera -hls_playlist_type event -hls_list_size 0. EnableSegmentDeletion/SegmentKeepSeconds não bastam para TV infinita. Os 37 segmentos observados justificam verificar retenção contínua, mas não extrapolar uma taxa por hora como medição. Não falsificar duração, instalar DLL alteradas, criar motor/cache paralelo ou usar remoção genérica de ficheiros.

Candidata experimental [210754f](https://github.com/martaxi-boss/Vivoapk/commit/210754f2468dfb42bed55d06200fd21c55cdf34e) **desligada por defeito** (VIVOAPK_STOCK_LIVE_WINDOW=1 apenas em CI stock). Uma extensão no plugin existente através de IPluginServiceRegistrator decora o registo singleton público ITranscodeManager (confirma tipo upstream e registo único, preserva uma instância original, encaminha todas as operações e disposes). No âmbito já autorizado e vinculado owner/item/device/session/source de TV infinita, rota live.m3u8 e MPEG-TS, troca somente o sufixo de opções EVENT/lista infinita por parâmetros nativos FFmpeg -hls_list_size 12 -hls_delete_threshold 12 -hls_flags delete_segments+temp_file. Sem novos processos ou apagamento manual, sem alteração codec/qualidade/origem. Todo o restante tráfego usa o gestor original. Esta decoração de DI é uma hipótese de integração pela interface pública, **não uma opção documentada do Jellyfin nem aprovação de produção**; confirmar compatibilidade e aceitar a abordagem antes de ativar. Se incompatível, rejeitar a candidata sem modificar o núcleo. CI testa transformação exata/recusa, finite com a mesma decoração, live e falha de catálogo, janela <=12 entradas, <=26 ficheiros TS, sequência avança, ficheiros iniciais eliminados pelo FFmpeg ainda em reprodução, nova amostra descodificada e Stop. [Stock 46489605913](https://github.com/martaxi-boss/Vivoapk/actions/runs/46489605913), [build 46489606002](https://github.com/martaxi-boss/Vivoapk/actions/runs/46489606002) in_progress na revisão. Não repetir prova curta r503 como prova prolongada; se CI passar, utilizar DLL exata em ensaio real oficial mais longo, verificar janela, seek/Stop anómalo e só depois preparar migração transacional com rollback. Sem alteração produção, PINK, backups ou cofre. Ainda sem aparelhos físicos certificados.

## Retoma — 30/11/2026, correção Live TV aprovada em CI stock; ensaio real r503 submetido

Candidata exata 9c18933f6818c45643762a8a083c2232da44fc14. [Stock 46486524323](https://github.com/martaxi-boss/Vivoapk/actions/runs/46486524323) SUCCESS às 18:43:42 UTC; logs confirmam STOCK_PLAYBACK=finite:PASS, STOCK_PLAYBACK=live:PASS, STOCK_CORE_UNCHANGED=PASS, sete NATIVE_LIVE_CATALOGUE_OUTAGE_DURING_BOUND_PLAYBACK=PASS, 25 frames vídeo/46 áudio por ensaio, primeira amostra 2.437–2.746s, Stop 1.548–1.590s. Vistas/arte/guia, isolamento de dois titulares e seis perfis de cliente aprovados com fixtures. Artefacto stock 15410258060 digest anunciado sha256:6e3fad25e858e598c23132889a7e8e06121dff8602541bfb5587edf8f4ba07cf (logs/metadados consultados, ZIP não descarregado nesta revisão). [Build 46486524423](https://github.com/martaxi-boss/Vivoapk/actions/runs/46486524423) SUCCESS, zero warnings/erros, 24/24 verificações sintéticas. [Apresentação 46486524288](https://github.com/martaxi-boss/Vivoapk/actions/runs/46486524288) SUCCESS. Lifecycle histórico 46486524349 FAILURE na preparação de versões pinadas antigas: não é uma regressão de reprodução stock nem prova de aceitação; mantido manual no commit af27c56376d3cec9b167e474017e949bbf74bbc2. Não restaurar DLL adaptadas. A CI stock compilou separadamente a mesma fonte; não afirmar igualdade de binários sem hash de ambos.

Artefacto ordinário 15410690778 descarregado e SHA256 694954314d0832577b4f7646f761e26c1242e2f94a0119e1c2c8a931dd58f09f/CRC ZIP confirmados. DLL plugin 52859f242f207a2694bbb2ae563ab3ffa6f6ca77cddf457669082ab855834323; meta.json 253dd2f2e9b2516a4b754874d03ae86d7d27d84e008f93f3a3bd3bfaf8ad4873. Compare 68f64961..9c18933 confirma zero ficheiros backend alterados. Transferência [46487902717](https://github.com/martaxi-boss/Vivoapk/actions/runs/46487902717) SUCCESS às 18:46:13 UTC, verifica origem/estado dos três runs, digest do artefacto, membros e hashes, cria e relê blob Git 5ab823f2c46ea152f23f67fcdedccec343a67507. Trabalho de transferência exclusivamente no GitHub, sem implantação; o job de stock smoke foi skipped nesse run de transferência (não confundir com nova CI de reprodução). Job de transferência pinado a mensagem exata/branch; não dispara em alterações normais.

Ferrari/REA [r503 / 46488142996](https://github.com/martaxi-boss/VPS/actions/runs/46488142996), VPS commit 49962924a51ae1481ac22e7ba651f59f22ee3bd1, submetido e observado in_progress. Reutiliza backend imutável 68f64961 com hash de 73 ficheiros confirmado no preflight, carrega apenas a DLL candidata e meta do ZIP Git blob hash-pinados em diretório temporário. Jellyfin servidor e Web originais pinados; nenhum core patch/bind. Linha real ativa e ociosa, Web oficial desktop e mobile, RTP1 da amostra autorizada, primeiro frame/áudio, evolução continuada 45s/15s, Stop, cache transitória medida e remoção, zero sessões privadas e nenhum cursor de ficheiro; exige evidência de reutilização da lease live e comparação de manifests stock. O ensaio tem limite de cache 256MiB e duração limitada; não certifica uso prolongado de horas, todo o catálogo nem dispositivos físicos. Não repetir os ensaios reais de filmes/séries já aprovados salvo regressão concreta. Confirmar JSON interno e limpeza, não apenas transporte verde. Produção atual r496 continua intocada; nenhuma instalação, alteração do cofre, remoção de PINK ou reinício. Próxima decisão depende do ensaio real e das regressões de janela/seek/Stop antes de migração transacional com rollback.

## Retoma — 30/11/2026, r502 stock real: episódios aprovados, correção Live TV candidata

Ferrari/REA [r502 / 46485236142](https://github.com/martaxi-boss/VPS/actions/runs/46485236142): transporte SUCCESS às 18:35:00 UTC; artefacto 15408983922 descarregado, SHA256 a7561e2dd08ec5a9c9823d1b8f6dd826f27d6ebb3fc41f2b62a0a9ba190f05fa conferido, CRC dos ZIP exterior/interior válido. REA exit 0 mas JSON interno completed=false. Login Mega autorizado 9.682s, stock 2820 ficheiros e Web 2348 intactos. Web oficial Episode 1280x720 Direct Play: mobile 14.897s, desktop 14.460s, mobile repetido 14.707s até primeiro frame; áudio descodificado, Start/Progress/Stop204 e sem conversão. Três cursores fechados, pending0. A recusa móvel r501 não se repetiu; não afirmar que foi corrigida sem alterar código, nem certificar dispositivos físicos. Filme 4K não repetido (evidência r501 preservada).

Live TV desktop: PlaybackInfo HTTP200, uma fonte MPEGTS infinita, backend hls/open200 e ts-probe200; pedidos media 200/400, segunda negociação404 (guard não allowed). Uma consulta category-items503 depois da negociação/probe e antes de encoder (sem codecs/progresso FFmpeg observados). Não há frame nem áudio Live Web; causa exata ainda por confirmar. A hipótese concreta é reconsulta redundante do catálogo no callback GetMediaSources durante uma sessão já vinculada. Não confundir o 404 subsequente com a causa inicial. Produção/3 DLL/socket/namespace preservados, DB/processos/ficheiros temporários removidos; zero órfãos reapados.

Candidata [9c18933](https://github.com/martaxi-boss/Vivoapk/commit/9c18933f6818c45643762a8a083c2232da44fc14): no próprio plugin, marca o contexto privado da reprodução Live TV apenas depois da validação de owner/item/device/session e recupera a observação tipada da exata lease existente. Sem abertura nova, fallback, resolução de DNS alternativa ou exposição de path privado; as verificações de entitlement no transporte continuam. Nova negociação continua a exigir autorização/catalogo original. Alteração não instalada. Regressão stock simula category-items503 após negociação e exige evidência de reutilização e descodificação/Stop/isolamento; servidor/Web oficiais pinados aos hashes observados. CI stock passa a disparar com alterações ao plugin/testes. Workflow histórico integrado que compilava DLL core modificadas fica manual, sem apagar evidência; não é gate stock. Restantes workflows históricos não certificam núcleo original.

CI [stock 46486524323](https://github.com/martaxi-boss/Vivoapk/actions/runs/46486524323) e [build 46486524423](https://github.com/martaxi-boss/Vivoapk/actions/runs/46486524423) submetidos, ainda sem conclusão nesta revisão. Confirmar marcadores de regressão e hashes, depois ensaio real TV Web desktop/mobile com a candidata exata e distribuição stock intacta. Não repetir episódios/filme reais aprovados sem motivo concreto. Não instalar, restaurar DLL na produção, reiniciar, apagar PINK/backups/cofre, nem declarar dispositivos físicos aprovados antes dos gates pertinentes.

## Retoma — 30/11/2026, r501 stock real parcialmente aprovado; negociação móvel pendente

Ferrari/REA [r501 / 46483996980](https://github.com/martaxi-boss/VPS/actions/runs/46483996980) transporte SUCCESS às 18:28:52 UTC. Artefacto 15407569509 descarregado; SHA256 7fb650308e1af7670f0260cc65e285990f97917cbeea55079e2fb2fbbd185871 confirmado; CRC dos ZIP exterior/interior válido. REA exit 0 mas JSON interno **completed=false** (não aceitar apenas o verde). Plugin/backend exatos 68f64961, linha autorizada ativa/ociosa, login 9.746s; Movie/Series/Season/Episode/TvChannel reais na amostra, imagens/descrições e 20 programas. Jellyfin stock 2820 ficheiros e Web 2348 ficheiros: manifests pré/pós iguais. SHA256 das DLL oficiais Api 6a960ae661b4cd9a902395889892217fecb18a9eca1ed724a7deeb2067964fe5, LiveTv 23a22e68fbcb00b71ad3cc7434ba8efee2f8a8239595f0ccd0a575b3049a311d, Controller ee148a49831f97c5dea8d3e96a6920c2cc7bc11ca9508fb9f437cd02ad978985.

Filme HEVC Main10 3840x2160/AAC via HLS nativo copy/copy: 74 frames vídeo/141 áudio, primeiro sample 19.913s, Stop 2.897s, cache/sessões zero. Direct Play nativo 8 MiB HTTP206, 4.978s corpo, seek prefixo igual, anónimo e dispositivo adulterado recusados. Web oficial desktop Episode 1280x720 Direct Play: primeiro frame 15.212s, áudio descodificado, Start/Progress/Stop204, zero erros de página. **Web mobile Episode seguinte falhou 404**, guard allowed, resposta original HTTP200 mas MediaSources=0, InvalidOperationException em constrain_hls. Não é prova de incompatibilidade estrutural com o stock nem de causa no HLS: o filtro recusou uma negociação vazia. A quarta abertura file/open não criou um quarto cursor observado; status interno da abertura não foi preservado por este harness. Não afrouxar a autorização ou inventar MediaSources. Live Web não alcançado. Todos três cursores observados fechados/pending0; DB, processos e ficheiros temporários removidos, zero órfãos reapados, produção/3 DLL/socket/namespace preservados. Sem certificação física ou alteração de produção.

Ferrari/REA r502 submetido em [VPS commit 4bff65d04ddf860cdf8734663c20fd8701f4466a](https://github.com/martaxi-boss/VPS/commit/4bff65d04ddf860cdf8734663c20fd8701f4466a): mesmo plugin/backend/stock, inicia Web mobile Episode antes de desktop e repete mobile para distinguir primeira negociação de replay; depois TV desktop/mobile se anteriores aprovados. Não repete filme 4K ou transferência já aprovados. Preserva deltas de status de endpoints internos por negociação (só contagens, códigos e duração; sem IDs, URLs, credenciais ou corpos). Ainda não concluído; verificar resultado interno, não apenas GitHub. Não restaurar DLL em produção, não ativar/reiniciar, não apagar PINK/backups/cofre, nem declarar aparelhos físicos aprovados antes dos resultados.

## Retoma — 30/11/2026, compatibilidade stock confirmada em CI e ensaio real submetido

A execução [46482740765](https://github.com/martaxi-boss/Vivoapk/actions/runs/46482740765), commit ebb4a9e0d8df14d7acf22335d7fef81e4d9d1d46, concluiu SUCCESS: STOCK_PLAYBACK=finite:PASS (18:21:49 UTC), STOCK_PLAYBACK=live:PASS (18:22:44 UTC) e STOCK_CORE_UNCHANGED=PASS. As vistas, arte/guia, isolamento de dois titulares, seis perfis de cliente e Stop/limpeza passaram nos cenários de CI com fixtures. Manifestos pré/pós iguais para toda a distribuição oficial Jellyfin 12.4. SHA256 do arquivo servidor descarregado: e835e224571ac9186eed1d2239eeb0e972ab31eb61ade44594289afc94c15875. Artefacto stock-jellyfin-compatibility 15409371247, digest anunciado sha256:59545cee58573c77d586052a946970fb016b7837b3fcb62cd5ad7182d176a26d; logs e metadados consultados, arquivo não descarregado nesta revisão. A comparação 68f64961..ebb4a9e confirma que fontes de plugin/backend são as mesmas do r496. **Isto é compatibilidade sintética, não prova de reprodução da linha real, nem certificação física.**

Dependências históricas identificadas no workflow integrado: Jellyfin.LiveTv.dll (upstream PR 18231, concorrência/cache por pasta e escrita atómica), Jellyfin.Api.dll (janela HLS live), MediaBrowser.Controller.dll (seek HLS finito e Stop com stdin fechado/processo terminado). Não restaurar DLL na produção apenas com o smoke verde: os casos de corrida de catálogo, live prolongado, tail seek e Stop anómalo exigem verificar a aplicabilidade do problema stock e adaptar o plugin por interfaces suportadas, sem patches. O r496 continua a referência operacional com as três DLL alteradas; o resultado stock não autoriza repetir a ativação antiga.

Ferrari/REA [r501 / 46483996980](https://github.com/martaxi-boss/VPS/actions/runs/46483996980), VPS commit 4b89fb96b2835e84a23565e19c93e580da809603, foi submetido; conclusão ainda não confirmada. Reutiliza o ensaio real r493, com plugin/backend exatos 68f64961, distribuição stock isolada (arquivo servidor pinado ao SHA256 comprovado em CI e pacote Web oficial 12.4), FFmpeg pinado existente, subscrição autorizada ativa e ociosa, schema e diretórios temporários próprios, sem bind/substituição das DLL core. Compara manifests stock pré/pós, hashes dos três DLL de produção, serviços, socket e namespace. Não ativar, não reiniciar serviços, não apagar PINK/backups/cofre, não expor segredos. Validar o JSON interno do REA e a limpeza antes de concluir; estado verde do transporte por si só é insuficiente. Se a linha não estiver ociosa, abortar em vez de interromper o cliente. Nenhum aparelho físico certificado. Próxima decisão depende da evidência real e das regressões específicas, não de repetir a CI aprovada.

## Retoma mais recente — 30/11/2026, aceitação visual em produção ainda PENDENTE

O utilizador enviou captura das 17:54 UTC: ecrã oficial Android continua a mostrar Live TV e mosaico antigo VivoAPK — Conteúdos. NÃO dar a apresentação como aceite. Instalação r496 confirmada; r497 (run46477819894) teve transporte SUCCESS mas resultado interno completed=false/production_service_inactive: o check exigia MainPID>0 também a postgresql.service, que está active mas é unidade agregadora sem PID. Não reiniciar por esse falso alarme.

Diagnósticos sem alterações/reinícios:
- r498 [46478754993](https://github.com/martaxi-boss/VPS/actions/runs/46478754993), resposta interna completed=true: login Mega real 17:53:11 UTC; flags nativas true, uma conta Mega, pastas Filmes/Séries criadas, 3749 canais nativos indexados. Sem marcadores de falha/timeout no journal consultado.
- r499 [46479011578](https://github.com/martaxi-boss/VPS/actions/runs/46479011578), resposta interna completed=true às17:58:06: HTTPS200/Jellyfin12.4.0, quatro unidades active (postgresql agregadora MainPID0); duas CollectionFolder reais e correspondentes à conta, preferência Kind5 referencia ambas, Kind4/8 referenciam os dois canais legados. 5427 canais nativos e 1060 programas indexados; último item17:57:56. Contagens globais de BaseItems: 6500 Movie,58 Series,1 Season,10 Episode; não atribuir automaticamente todos estes itens às bibliotecas nativas (podem incluir índice antigo). Sem marcador de conclusão da travessia ou erros no journal consultado.
- A captura é anterior à prova mais recente de publicação; recomendar atualizar/reabrir início do cliente sem logout nem limpar dados. Se continuar igual, validar /Views da conta legítima com consentimento e o contrato de visibilidade, em vez de reinstalar ou repetir ativação. Não presumir cache como causa única. Não certificar importação completa ou aparelhos físicos. Não expor credenciais ou IDs, não remover PINK/backups. Secções seguintes históricas.


## Retoma mais recente — 30/11/2026, PRODUÇÃO ATIVADA

Ferrari/REA r496 [46477353492](https://github.com/martaxi-boss/VPS/actions/runs/46477353492) terminou SUCCESS às 17:49:10 UTC. Artefacto 15406895823 descarregado e SHA256 624d96137dc42b8aec3d44400b4fb16203e8165338cfa33e741cf91ea2bd7afa conferido. Resultado REA interno exit 0: completed=true, production_activation=true, journal_phase=committed, rolled_back=false, snapshot_manifest_retained=true, post_install_health_pass=true, preflight_pass=true, backend_source_verified=true, exact_adapter_source_verified=true, unit_tests=64 e unit_tests_pass=true. Backend source 68f6496116c3ebcc24b222ea716b14bfdd1efd0a, DLL plugin 63e315e53edb1dce960a80387a13918cee4228159edcf041f0c612dec930fdc1, Controller 485fcc9f41dc30072dbd2f7a023e652fd70afb97a715b56b5339fc6594411944. NativePresentation e NativeProgressivePlayback TRUE. Quatro serviços ativos; nginx/postgresql preservados, temporários removidos. Snapshot e journal de reversão preservados. **Não repetir a ativação.**

Próximos passos: verificação pós-instalação independente sem alterações, confirmar acesso via HTTPS, apresentação e catálogo após autenticação legítima nas aplicações oficiais, reprodução e Stop nos dispositivos reais. Não confundir os 13 gates integrados e os ensaios reais Web isolados com certificação em aparelhos físicos ou importação de todo o catálogo. Não apagar PINK, backups ou cofre. Não fundir main divergente automaticamente; seguir commits exatos. Secções seguintes históricas.


## Retoma mais recente — 30/11/2026, ativação submetida

Integrado [46471719442](https://github.com/martaxi-boss/Vivoapk/actions/runs/46471719442) PASSOU às 17:43:01 UTC, 13/13 gates. Artefacto final 15404868037 descarregado e SHA256 cab2c1cdc3cb8ec8fd90189010529fbca0078506fda92a9326bcf97c32aeb49c verificado; quatro DLLs e manifesto correspondem aos pins testados. Revisão independente e autorização exata em commit 92fea28623bea16a3c77431ec3a039c64b24f4f9, gate digest 77dd68df74677388aeaa9624a04b30d908a08134a67e87a5c0bc795ddacb0647; [CI 46477219140](https://github.com/martaxi-boss/Vivoapk/actions/runs/46477219140) aprovado. Relatório: docs/acceptance/native-review-20261130.md.

Ativação autorizada e submetida via Ferrari/REA r496 (VPS commit 232f1abb0b5ef7a31ee4639b2bc319e4b0714801), [run 46477353492](https://github.com/martaxi-boss/VPS/actions/runs/46477353492). Executa testes e preflight novamente, verifica gate root-owned e faz migração transacional com snapshot offline e rollback; não repetir a ativação. **Ainda não confirmar produção nova** sem ler resultado estruturado, journal committed, hashes, flags e serviços saudáveis. Se falhar, verificar rollback/journal antes de qualquer ação. Sem apagar PINK, backups ou cofre; sem fundir main. Secções seguintes históricas. Dispositivos físicos ainda não certificados.


## Retoma mais recente — 30/11/2026, pós-higienização e preparação da ativação

Produção verificada por Ferrari/REA r494, run [46474007494](https://github.com/martaxi-boss/VPS/actions/runs/46474007494):
backend38e8cd6, pluginb24fbfe/DLLb058f358, checkout limpo, sockets HTTP200, quatro serviços ativos e PIDs preservados, NativePresentation e NativeProgressivePlayback desligados. 25+20 revisões de stage; 2902 entradas de cache inspecionadas; zero ficheiros elegíveis apagados, nenhum backup eliminado. Relatório persistente no [VPS](https://github.com/martaxi-boss/VPS/blob/1666bcaa6faf4d474cd8a8b60f2a6f1b9413d5d4/docs/audits/vivoapk-alignment-20261130.md).

Candidata exata: aplicação 68f6496116c3ebcc24b222ea716b14bfdd1efd0a; DLL ordinária 63e315e53edb1dce960a80387a13918cee4228159edcf041f0c612dec930fdc1; Controller corrigido 485fcc9f41dc30072dbd2f7a023e652fd70afb97a715b56b5339fc6594411944. O build46471719043, vistas46471718961, ciclo pinado46472393735 e ensaio real isolado r493/46473359941 passaram. O integrado completo [46471719442](https://github.com/martaxi-boss/Vivoapk/actions/runs/46471719442) ainda estava em curso na verificação. Não confundir prova real em Web com certificação física.

Adaptador de instalação preparado no commit 35d8269a178cb82d3d4d71284285404d6d3ae0bf: quatro alvos transacionais (plugin, configuração, backend-dropin e Controller), pins antigo/novo, manifesto Stop imutável, 73 ficheiros backend e digest completo, verificação de inode dos binários carregados, rollback conjunto. [CI 46474793581](https://github.com/martaxi-boss/Vivoapk/actions/runs/46474793581): 111 testes aprovados. Ferrari r495 [46474932152](https://github.com/martaxi-boss/VPS/actions/runs/46474932152) PASSOU: resultado REA estruturado, exit 0, 52 testes locais aprovados, preflight exato com quatro alvos, fonte do adaptador verificada, administrador/transporte privado preservados, serviços/PIDs inalterados, temporários removidos, zero reinícios/pedidos de media, sem ativação.

Reforço da autorização: commit ad2a6d57f3696ff1ef22fb8680f6cd586c4f40eb, [CI 46476117876](https://github.com/martaxi-boss/Vivoapk/actions/runs/46476117876) PASSOU, 123/123 testes. O adaptador agora exige reviewed-gates.json controlado por root, digest SHA256 revisto e pinado, aplicação/DLL/Controller/backend/manifesto Stop exatos, sete runs aprovados e hash do artefacto integrado final. Erro/rollback durante ativação retorna exit 1. Arquivos Ferrari r493 e r495 reabertos e conferidos (SHA256 db60b6125839aaa88efffc4caf6dd706cc885a83e0dc454e7405401a6c98ac81 e 2af4120a34faa32ee80c86ba783e5ae61cf9dcf7e48dd3d32afb9f05766f578e). O r495 confirma 52 testes, quatro alvos, preservação da produção e remoção de temporários.

REVIEWED_GATE_DIGEST continua None; **NÃO ATIVAR** antes de integrado completo, preflight exato e revisão independente das provas/rollback. Não reduzir qualidade silenciosamente, não apagar PINK/backups/cofre, não fundir main divergente automaticamente. As secções seguintes são histórico.


## Bloqueio atual — Stop nativo Live TV, 30/11/2026

Integrado46463665264 terminou REPROVADO: nove gates passaram (incluindo
finite/progressive com as seis famílias), mas native-presentation-live recebeu
500/native_response no Stop do segundo titular. Não instalar5bf/acf ainda.
Não atribuir a falha ao cursor finito sem prova: o ramo live não o usa.
O teste agora recolhe apenas classes/métodos de exceção, sem mensagens/URLs,
e repete Stop nas duas contas seis vezes com a MESMA DLL ordinária pinada.
Os gates reais de reprodução/catálogo/preflight/rollback continuam válidos,
mas não substituem o integrado completo. r485 confirmou611 filmes/32.074s,
611 IDs/10 páginas estáveis, quatro rollback rounds e preflight real aprovado.
r487 inventariou128 categorias/7859 canais,180 categorias VOD e116 séries;
listagens globais VOD/séries excedem os limites existentes ou são indisponíveis:
a produção deve percorrer categorias, como já faz; não aumentar8MiB/20000.
Produção preservada, apresentação nativa continua desligada.

## Estado atual da retoma — 30/11/2026: transporte original normal validado

Aplicação exata `5bf51b0ef1491d76053804ad4f691b17947d85de`, DLL ordinária
`acf45f951baba747f3f26fbddcabe7f48097cbf8e6898a1ee315b607f126cfbb`.
Backend completo (73 ficheiros) SHA256
`0ef24d225ce66dbc3afbce796b4b03ec9235c2fefbbb1eab86c2aaaf31bb7506`.
Passaram build46463665979, backend46463665146, ponte46463666063,
vistas46463665275 e ciclo exato46464303105 (live/finite/progressive,
Stop pendente, watchdogs, duas contas). Integrado46463665264 ainda em curso
na escrita deste apontamento; verificar conclusão antes da instalação.

O backend normal mantém uma resposta HTTP finita validada, limitada a32MiB,
e consome-a nas janelas existentes de até4MiB; não volta a pedir a mesma
resposta para cada janela sequencial. Mantém as duas verificações atuais de
acesso por janela, pin DNS/TLS/redirect, validador de representação e limites.
Fecha resposta em Stop, revogação, erro, EOF, seek ou20s. Nenhuma alteração
nos bytes, codecs, resolução ou qualidade de origem.383 testes locais passaram.

Prova REAL com pacote normal, sem substituir a fábrica do cursor no ensaio:
r483/run46465014366/evidência
`6566ef7ac007fb0afee203fc3873ec252bff7f9ecd67490cd16f0e4d1c42358a`.
Episódio oficial Web desktop/mobile1280×720, imagem+áudio, primeiro fotograma
9.566s/12.852s (antes28.015s); Start/Progress/Stop204, erros de página0.
Filme original HEVC Main10 SDR3840×2160/AAC: HLS copy/copy com descodificação
A/V17.759s (antes31.540s). Transferência nativa DirectPlay8MiB206 em2.048s,
32.766Mb/s, bytes originais/cabeçalho Matroska/seek igual; anónimo e dispositivo
adulterado recusados. Esta transferência é prova de protocolo, não fotograma
num aparelho físico. Todos4 cursores fecharam sem bytes pendentes, sessões/
cache0, encoders órfãos0, DB/processos/ficheiros de ensaio removidos; produção,
socket e namespace preservados. Cartazes/informações/guia20 programas presentes
na amostra; não confundir com catálogo integral.

Limite independente de hardware: r479/run46458995089 isolou uma amostra HEVC4K
em RAM, sem rede: conversão H264 full4K veryfast0.284×/ultrafast0.549×.
Não prometer este filme4K em tempo real num cliente sem HEVC, nem reduzir
qualidade silenciosamente. O cursor melhora transporte e reprodução original;
não resolve capacidade de CPU para conversão. Os ensaios r475 também reprovaram
conversão sustentada; r481 foi protótipo, r483 confirma o backend normal.

Produção permanece backend38e8cd6/pluginb24fbfe; apresentação nativa desligada.
Ainda sem instalação. Próximos gates: catálogo real/continuação e preparação
exata da migração, preflight somente leitura e rollback com reservas preservadas.
Adaptador repinado para5bf/acf e deve ativar também o transporte original
NativeProgressivePlayback; REVIEWED_GATE_DIGEST continua vazio.10 testes do
adaptador passaram; a aplicação/DLL testada não mudou. Nenhum aparelho físico
certificado. PINK/backups/cofre preservados. Prova estruturada em
`docs/NATIVE_ACCEPTANCE_CURSOR_20261130.json`. Secções seguintes são históricas.


## Retoma verificada — 30/11/2026, após fecho do chat Work

Aplicação exata `59d28172e5639ac6f58bf4aa4894d313ad29aec3`; DLL SHA256
`3a8bb5ce7b65da29f2deee6690a010c7c2be03a4530e0763cb024fe9f34ebe2c`.
Build `46387058724`, integrado completo `46387058674` e vistas nativas
`46387058646` passaram. O ciclo anterior falhado `46387058676` usava a DLL
antiga 47a; não certificava a correção. Pins corrigidos em `5d8dca6`;
`46409591002` passou live, finite e progressive, incluindo Stop com pedido HLS
pendente e watchdogs nativos. `58d2a4c` acrescenta comparação de fontes da
aplicação/backend antes de aceitar uma DLL pinada; 47a é rejeitada e 59d aceite.

Prova REAL oficial Web: r465 / run `46409932051`, evidência
`1085d39c385de3f5ebbeca17bcd73b45985ee735b696e4343d023bff4b168b8a`.
Filme desktop/mobile 3840×2160, TV desktop/mobile 1280×720: fotogramas
apresentados e áudio descodificado, HLS nativo 200, Start/Progress/Stop 204,
zero erros de página, sessões/cache zero, zero encoders órfãos. Isolamento,
limpeza de DB/processos/ficheiros e PIDs/socket/mount de produção preservados.
Harness corrigido para URLs nativas sem distinção de maiúsculas/GUID e quatro
casos esperados; não alterou o leitor nem a seleção de fontes da aplicação.

Rapidez continua REPROVADA: filme 37.123s/31.045s; TV 9.594s/8.624s para
primeiro fotograma, não são medições de aparelhos físicos. r466 registou
revisão funcional com alterações ainda necessárias; equipa Ruflo revision94.
r467 solicita apenas diagnóstico de fases no Episode e Movie Web desktop,
mesma DLL/backend, durações agregadas sem segredos; resultado ainda pendente.

Produção continua backend38e8cd6/pluginb24fbfe, NativePresentation desligado.
Não houve ativação. Continuam pendentes rapidez, catálogo integral, aparelhos
físicos e repin/ensaio final de ativação/rollback. PINK/backups/cofre preservados.
As secções antigas abaixo são histórico e não substituem esta retoma.


## Verificação concreta mais recente — 30/11/2026

Código de aplicação6734f5f/DLL11688c9bb4254314f4798cd89bcc41de1935fb9c9d01413158397b370a78c3ca.
HEAD06a1dae acrescenta testes/documentação; fontes de plugin/backend iguais.
O integrado completo46342201267 e o integrado com os testes novos46344831045
passaram. Ciclo da DLL exata46344831030 passou TV, HLS finito e DirectPlay:
Range original, duas contas, seletores adulterados, Stop/replay, DNS geral/TV,
revogação e recuperação real de negociação sem uso80.175s/abandono81.234s.
O último teste exige marcadores do watchdog nativo, não apenas contagem da cache.
A consulta de episódios usada pelo cliente oficial (IsMissing=false, campos
Chapters/MediaSources/Trickplay) também passou. Isto é prova sintética.

No ensaio REAL oficial Web r451/run46344773709, o episódio aparece na fila e
o botão Reproduzir está ativo/desimpedido; o pedido PlaybackInfo recebe404.
Não houve HTML video nem imagem confirmada. Portanto a reprodução na aplicação
oficial ainda está REPROVADA, apesar do integrado verde. r453 recolhe apenas
forma/consistência do pedido e enum do guard, sem imprimir valores privados,
para corrigir a incompatibilidade exata. Não enfraquecer isolamento para passar.

Produção continua backend38e8cd6/pluginb24fbfe, NativePresentation não ativado,
NativeProgressivePlayback=false por defeito; PINK/backups/cofre preservados.
Arranque finito lento, catálogo integral, aparelhos físicos e repin/rollback da
versão final continuam pendentes. Não instalar esta candidata sem estes gates.
Ver docs/NATIVE_PROGRESSIVE_ACCEPTANCE_20261130.json para provas e limites.


## Atualização verificada — 30/11/2026

Última candidata com CI completo e provas reais:627f0f3fd815be797bae2168c468127d5e9c24b6,
DLL d0bec835c49076196ddd6622d05b7b02c7419d616ab40038a8c9f9eb01d1bccf.
Build46336701355, backend46336701420, vistas46336701453, ponte46336701462 e
integrado completo46336701390 passaram. r435/run46337044576 importou miniatura
REAL do episódio e descodificou20 títulos EPG;8 capturas Web computador/telemóvel
passaram. r439/run46338565973: capturas cifradas recuperadas e verificadas,
miniatura do episódio e guia legível confirmados visualmente em ambos os tamanhos.

r437/run46337745584 passou reprodução real, qualidade original quando compatível,
conversão H264 só quando exigida, dimensões4K/720p, áudio/vídeo, Stop/cache0/grants0
para filme/episódio/TV. Mas o arranque finito permanece23.971–26.813s; TV5.939s.
MinSegments finito JÁ é1. Nenhuma experiência de sondagem, pools/redirecionamentos
ou janelas64KiB resolveu a rapidez; foram rejeitadas, pacing512KiB reposto.

Protótipo2195faf: DirectPlay privado opt-in, desligado por defeito. r441
run46341071937 descodificou filme4K original em8.534s, episódio em23.168s;
conversão H264 continua26.426s. Limpeza/Stop passaram, não é prova de aparelho.
6734f5f/DLL11688c9bb4254314f4798cd89bcc41de1935fb9c9d01413158397b370a78c3ca
ajusta apenas a projeção da origem privada para o seletor dos clientes oficiais:
Path aponta ao endpoint autenticado do próprio Jellyfin com sessão/dispositivo,
IsRemote=false descreve a entrega pelo servidor, compatibilidade decidida pelo
perfil nativo; fallback HLS para perfis incompatíveis. Build46342201271 e
vistas46342201298 passaram. Integrado46342201267 ainda não confirmado completo.
r443/run46342873300 NÃO passou reprodução Web: timeout em desktop-play;
nenhuma imagem HTML confirmada. Limpeza e preservação da produção passaram.
r445 recolhe diagnóstico limitado, sem mudar a aplicação. Gate sintético novo
exercita bytes Range originais, seletores, duas contas, Stop e recusa de replay
no mesmo Jellyfin descartável e seis famílias; código ainda por executar.

Produção INALTERADA: backend38e8cd6/pluginb24fbfe; NativePresentation não ativado.
Adaptador de ativação ainda fixa f1c/ccc49 e REVIEWED_GATE_DIGEST=None. Atualizar
pins/rollback/preflight para a versão concreta apenas depois dos gates. PINK e
backups preservados. Catálogo integral e aparelhos físicos continuam por certificar.
As secções abaixo são histórico: prevalece esta atualização e o documento nativo.


## Migração visual nativa autorizada e em implementação — 29/11/2026

O utilizador autorizou avançar com TV/Filmes/Séries nativos e ferramentas REA/Ferrari.
Ver [estado técnico e portas de aceitação](docs/NATIVE_PRESENTATION_20261129.md).
Candidato de aplicação: `f1c53800f284f3f48d0f93234cf7f3ccdcdead01`,
DLL SHA256 `ccc49fd1f2bad406f67036e72917454c9b8320681013b73748829f7d09ef420e`.
HEAD32a31aa fixa este mesmo código no adaptador e workflow. Passaram build,
backend, interface, ponte privada, lifecycle com DLL exata e integrado completo
46305053480. Não repetir o integrado sem uma alteração ou preocupação nova.

r410/run46305430319 passou8 reproduções REAIS com qualidade, descodificação,
Stop e limpeza; preflight real só de leitura;611 filmes em33.921s com paginação
estável além256; mesmas IDs general/Tizen;4 reversões offline dos3 payloads
preservando reservas novas. O adaptador usa data/data/jellyfin.db,3 referências
no drop-in backend e preserva o drop-in Jellyfin. Ativação continua bloqueada.

A preparação de metadados TV em background foi medida: primeiros bytes TS em
5.431–5.858s, Tizen5.589s; não são tempos de imagem física. Não abre streams nem
cacheia autorização:2 jobs máximos, famílias coalescidas, DB própria, autorização
completa e descritores existentes. Foi reposto pacing/cache integral anterior.
A origem REAL4K HEVC10bit SDR mantém3840x2160 e copy/copy quando compatível;
pedido só H264 converte vídeo, preservando dimensões e áudio compatível.

ARRANQUE FINITO CONTINUA BLOQUEADOR:23.656–28.776s. Análise nativa1000ms foi
confirmada mas não basta. r417/run46307909373 testou probesize2097152 isolado:
filme34.987s/episódio24.014s. Experiência rejeitada, não mudar configuração de
produção. Investigar transporte privado por janelas com autorização antes/depois,
sem reduzir qualidade. Playwright/Chromium privado existente funciona; r419 faz
validação visual real Web computador/telemóvel com capturas cifradas e sem abrir
media. As8 vistas Web reais e navegação passaram no run46309184620; capturas
cifradas aguardam inspeção visual. Catálogo integral e aparelhos físicos por certificar.

Produção permanece backend38e8cd6/pluginb24fbfe; NativePresentation não ativado.
PINK, backups, cofre, logins, DNS e isolamento preservados. Distinguir sempre
código criado, ensaio sintético, ensaio real isolado e versão instalada.

A versão266 anterior passou integrado completo e reprodução REAL de filme,
episódio e TV (r394), com recusa anónima e limpeza total. A falha inicial do
filme era uma limitação MP4: a origem é MKV/HEVC3840x2160. O candidato25 aceita
Matroska, mantém formatos/protocolos limitados e preserva perfil, profundidade e
cor/HDR nativos. Acrescenta um teto conservador de bitrate de vídeo a partir do
bitrate REAL do ficheiro finito, sem inventar áudio nem alterar canais; isto
corrige a recompressão desnecessária que o Jellyfin faz com bitrate desconhecido.
O r396 preservou4K mas usou libx265: não foi prova de cópia. TV real copiou vídeo/
áudio, amostra fria30,570s/preparada5,639s; não são tempos de ecrã físico.

r398 chegou a segmentos reais200 mas o ensaio excedeu o limite cumulativo12MiB
antes de descodificar/parar; as recusas seguintes eram a proteção correta de uma
conta com sessão ainda aberta. r400 corrige SOMENTE o ensaio: um segmento original
com limite32MiB e Stop em finally, compara cópia compatível com conversão H264,
repete episódio/TV, testa reversão e continuidade real até700 filmes. Consultar
os resultados reais, não apenas o sucesso do transporte Ferrari.

Continuidade/atualização,300 filmes/conta sintéticos, duas contas isoladas,
scan/reinício, favoritos, expiração/desativação/renovação, famílias DNS e URLs
nativas já passaram em laboratório. Há recuperação offline de data/config,
políticas/favoritos e DLL/XML/dropin; os três caminhos antigos do backend (3
referências, não2) são retargetados sem mudar outros bytes. A revisão acrescentou
preservação de NOVAS reservas permanentes durante rollback, falha e recuperação:
14 testes locais passaram. O helper de instalação é separado da SHA da aplicação.
Falta fechar as verificações da candidata, ensaio concreto de implantação e
validação das aplicações reais. Preservar PINK, backups, credenciais e transporte.

## Experiência visual rejeitada; expectativa IPTV ainda não satisfeita — 28/11/2026, 23h27

O utilizador rejeitou explicitamente a interface atual: capturas mostram “VivoAPK — Conteúdos1” e depois três pastas Filmes/Séries/TV ao vivo com o mesmo ícone genérico de TV, navegação A–Z e várias camadas. Esperava uma experiência tipo PINK IPTV/Smarters/XCIPTV. Reprodução/qualidade melhoradas não significam que este objetivo de produto esteja concluído. Não apresentar esta organização como acabamento final ou como toda a experiência possível no Jellyfin.

Confirmado na fonte instalada: VivoapkLivePreviewChannel implementa IChannel, gera vivo:live-root/vod-root/series-root como ChannelItemType.Folder/Container e GetChannelImage devolve o recurso genérico. A apresentação vista resulta desta integração de catálogo. Jellyfin tem Live TV/guia via tuners e XMLTV e bibliotecas próprias para multimédia; a integração atual não equivale a essas vistas nativas. Referência oficial: https://jellyfin.org/docs/general/server/live-tv/setup-guide/ .

Prioridade visual a esclarecer/implementar em próximo trabalho autorizado: acesso direto a TV, filmes e séries, logos/capas apropriadas, navegação coerente e guia de programação quando houver dados. Não limitar a correção a trocar três ícones nem afirmar que a app oficial vai ter exatamente o layout/leitor de XCIPTV ou Smarters. Mantendo apps oficiais, a interface continua a ser Jellyfin e varia com o cliente; uma reprodução idêntica de outra app exigiria outro âmbito, contrariando a preferência atual de não criar nova APK/leitor.

Uma migração para Live TV/bibliotecas nativas é estrutural, ainda não implementada nem validada nesta resposta. Não importar uma playlist global indiscriminadamente: preservar catálogo/subscrição/DNS/permissões por utilizador, revogação, proteção de credenciais e o percurso de media já validado. Não remover PINK/backups ou alterar serviços por causa desta queixa sem uma solução concreta testada. Nesta análise apenas foi registada a expectativa e diagnosticada a arquitetura; não houve mudança de interface instalada.

## Qualidade melhorou no aparelho; RTP1 FHD 1080p confirmada — 28/11/2026, 23h18

O utilizador confirmou que a qualidade melhorou e enviou uma captura RTP1; perguntou se já é máxima qualidade e como se distinguem SD/HD/FHD. Esta confirmação física substitui a pendência visual anterior, mas não certifica cópia integral de todos os codecs. Runtime e configurações não foram alterados nesta verificação.

[r365 / 46200301135](https://github.com/martaxi-boss/VPS/actions/runs/46200301135): pedidos reais mais recentes23h07 já tinham orçamento de vídeo~30,54Mbit/s, sem o antigo corte175k. Não havia job ativo no instante da leitura. Fontes recentes720p/50 eSD576p/25 estavam com codec:v copy e sem redução. Não atribuir a captura RTP1 a esses registos TVI: identificar o canal exato antes de concluir a resolução.

[r366 / 46200459899](https://github.com/martaxi-boss/VPS/actions/runs/46200459899): catálogo autorizado da linha contém exatamente as variantes encontradas “PT| RTP 1 FHD” e “PT| RTP 1 HD”. Só metadata; sem abrir/fechar media ou login nativo que pudesse interferir com o utilizador.

[r368 / 46200793546](https://github.com/martaxi-boss/VPS/actions/runs/46200793546), fonte e saída no mesmo log real, correlacionadas com o nome pela biblioteca sem emitir IDs/capacidades:
- PT| RTP 1 FHD recente: fonte HEVC1920×1080@50fps, vídeo5330338bit/s; saída H2641920×1080,libx264,maxrate10660677 e áudio copy. FullHD verdadeiro preservado na resolução, mas existe recompressão/conversão de codec; NÃO chamar cópia bit a bit/original sem perdas nesta variante.
- PT| RTP 1 HD recente: fonte H2641280×720@50fps, vídeo4223576bit/s; saída H2641280×720, vídeo/áudio copy, sem scale.
- PT| CAZA E PESCA FHD: fonte H2641920×1080@25fps; saída1920×1080 com vídeo/áudio copy, sem scale. A ponte não está limitada a720p.
- As conversões antigas com teto175k tinham saída efetiva416×234; a correção da preferência deixou de produzir esse resultado nos registos novos.

O campo scale_present=True significa existência de filtro, NÃO prova redução: a RTP1FHD tem filtro e mantém1920×1080. É obrigatório comparar as dimensões efetivas de entrada/saída. O r367 anterior filtrava apenas codec h264 e por isso deixou source_video vazio na RTP1FHD HEVC; r368 corrigiu a observação, não houve perda/ausência de vídeo.

Etiquetas do fornecedor não garantem resolução: TVI FHD recente veio1280×720, tal como TVI HD; ambas copiadas sem redução [r367 / 46200678216](https://github.com/martaxi-boss/VPS/actions/runs/46200678216). Explicar que o máximo depende da fonte/variante, não da dimensão da captura nem do teto120Mbps. Não inventar1080/4K por upscaling. Para RTP1, selecionar PT| RTP 1 FHD dá a maior definição verificada; a captura isolada não identifica qual variante abriu. Maior fidelidade de codec nesta variante exigiria evitar HEVC→H264 onde a negociação real do cliente permita; não forçar codecs incompatíveis nem anunciar esse passo como implementado.

## Qualidade real ainda pendente no aparelho: limite de 175 kbit/s identificado — 28/11/2026, 22h35

O utilizador confirmou melhor abertura, mas apresentou nova captura TVI muito pixelizada (18h57). NÃO declarar a qualidade física resolvida com base nos ensaios de perfil elevado. Produção continua backend38e/pluginb24/B058; esta investigação não alterou configurações, não iniciou media nem parou transmissões.

**Comparação fechada na mesma reprodução real:** [r364 / 46197349742](https://github.com/martaxi-boss/VPS/actions/runs/46197349742) leu apenas campos tipados dos logs FFmpeg. Fonte real mais recente: H264 High Level41,1280×720@50fps,vídeo3555836bit/s,áudioAAC96205bit/s,total3652041bit/s. Essa mesma conversão usou libx264,maxrate78795,bufsize157590 e scale ativo. Outras duas fontes reais eram2416265/3661653bit/s e foram reduzidas a79494/79716bit/s com scale. Portanto os metadados reais da fonte já incluem vídeo/bitrate corretos; não repetir a antiga correção de inferência de áudio nem atribuir esta pixelização à falta de um codec.

[r360 / 46179022372](https://github.com/martaxi-boss/VPS/actions/runs/46179022372): URLs de media pedidos pela app Android18h58–18h59 continham VideoBitrate79494+AudioBitrate95506=175000 e VideoBitrate78795+AudioBitrate96205=175000; escala/recompressão reais confirmadas. [r361 / 46179215392](https://github.com/martaxi-boss/VPS/actions/runs/46179215392): limite global RemoteClientBitrateLimit0; limites dos utilizadores null. Sem cap de conta/servidor a corrigir nesses campos.

A preferência de qualidade da app é o ponto a verificar/retirar. Fonte oficial Jellyfin Web v12.4: src/scripts/settings/appSettings.js guarda maxbitrate-Video-false e enableautobitratebitrate-Video-false no localStorage; logout não os elimina. src/components/playbackSettings/playbackSettings.js, setMaxBitrateFromField, guarda o limite e desativa Auto ao escolher um valor explícito. A app Android oficialv2.7.3 ExoPlayerPlugin.js passa esses valores em PlayerWebPreferences ao leitor nativo. Passo indicado ao utilizador: Perfil/Definições → Reprodução → Qualidade de vídeo → Qualidade na Internet →120Mbps, guardar, fechar o canal e reabrir TVI. É um teto, não força120Mbps nem aumenta a resolução da fonte. Esta preferência local ainda NÃO foi alterada pelo agente nem confirmada no aparelho. Não substituir por um override global que ignore silenciosamente os limites/capacidades do cliente.

A proveniência exata do valor175000 (deteção automática/persistência/negociação) não ficou provada pelo corpo do POST PlaybackInfo, que não foi capturado. Não afirmar que o utilizador escolheu manualmente175k, nem introduzir uma correção no algoritmo de rede apenas por hipótese. [r363 / 46197240137](https://github.com/martaxi-boss/VPS/actions/runs/46197240137) às22h33: zerojobs ativos e último media ainda18h59; portanto não houve nova reprodução para confirmar a preferência. Os testes /Playback/BitrateTest das18h56 devolveram200 e524288/1048576/4194304bytes; não eram respostas vazias/erros. Os logs de tamanho/segundo não substituem medição de rede no aparelho.

[r362 / 46179722324](https://github.com/martaxi-boss/VPS/actions/runs/46179722324) observou por120s até19h12: sem novos pedidos/jobs e sem confirmação de alteração. Próximo passo necessário: utilizador guardar a preferência local e reabrir; então observar pedido com orçamento suficiente e encoder copy semscale, metadados720p50 e confirmação visual. A reprodução anterior de perfil de ensaio conseguia copy720p50, mas isso não certificou a negociação realmente escolhida pela app. Fecho/arranque já melhorados e preservados; qualidade física continua pendente.

## Produção: fecho rápido validado e instalado — 28/11/2026, 18h50

**Instalado:** backend permanece `38e8cd6df8e05da34cae05b9bbcc67f91a368b04`; plugin agora `b24fbfe6bd259928005a6a1587f07da847a3e145`, DLL `b058f358cdf727b39c0e5d7e35bed6dbc13df5a37b6db58ceae0541f0639240e` (259072bytes). [Ativação r357 / 46177732347](https://github.com/martaxi-boss/VPS/actions/runs/46177732347) committed: mudou exatamente1DLL; oito restantes payloads preservados, backend/PID/nginx/postgresql/admin/chaves/configurações mantidos. Reiniciou apenas Jellyfin para carregar a DLL. Backup privado /srv/projects/Vivoapk/backups/native-upgrade-20261128-fast-stop. Não instalar main nem remover PINK/backups.

Causa do fecho lento: native TranscodingJob.Stop envia q ao FFmpeg e pode esperar dados da leitura privada antes de terminar; depois o Jellyfin aguarda1500ms para DeletePartialStreamFiles. Três ficheiros C# mudaram: PrivateHlsLoopback, PrivateNativeHls, PrivateLiveRecovery. Só depois de autenticar e confirmar owner/device/item/session/source/job exatos e fechar admissão, InterruptLive cancela a leitura TS contínua daquela lease e aborta apenas o respetivo HTTP local. Mantém entrada/grant reservados até Stop nativo e libertação completos. Não mata processos diretamente e não apaga media manualmente. A espera nativa1500ms e a limpeza foram conservadas. Finite/seek/restart e proteção das restantes contas mantidos.

**Validação:** compilação/protocolo [46175717592](https://github.com/martaxi-boss/Vivoapk/actions/runs/46175717592), transporte [46175717633](https://github.com/martaxi-boss/Vivoapk/actions/runs/46175717633) e integrado completo [46175717603](https://github.com/martaxi-boss/Vivoapk/actions/runs/46175717603) SUCCESS para b24, incluindo as dez portas e a interrupção TS exata observada após Stop. Artefacto integrado15276416888: DLL byte por byte igual à compilação inicial, ao staging e ao ensaio real; manifesto SHA256 `6635895cb5d983d6967cc76d60a3b31508ac6c7c38becd2672b75a50038d8a9c`. Não substituir as três DLL nativas upstream com outros artefactos; mantiveram os pins anteriores.

[Reversão exata r354 / 46176122402](https://github.com/martaxi-boss/VPS/actions/runs/46176122402) passou: falha pós-instalação injetada,1DLL restaurada,8componentes e serviços preservados sem ativação. [Ensaio real isolado r353 / 46175994561](https://github.com/martaxi-boss/VPS/actions/runs/46175994561): TVI720p50/H264+AACcopy/1100vídeo+1031áudio,22segmentos/25,2s; Stop TVI1,859s, RTP1HD2,598s, RTP2 1,729s. Três interrupções exatas, núcleo nativo~1,55s, cache0 e ambiente/processos/credenciais temporários removidos. Produção preservada pelo ensaio.

**Prova pública da versão instalada:** [r358 / 46177817256](https://github.com/martaxi-boss/VPS/actions/runs/46177817256), URLs nativas HTTPS e padrão Android2.7.3 com Authorization+ApiKey iguais, perfil compatível/automático, sem alterar autenticação/URLs.

| Etapa | Novo pedido PlaybackInfo → primeiro segmento | Stop desse canal | Cache própria após Stop |
| --- | ---: | ---: | ---: |
| TVI, primeira abertura após reinício nativo |6,43s|2,176s|0|
| RTP1 HD |4,47s|1,785s|0|
| RTP2 |4,16s|1,770s|0|
| TVI reaberta |4,69s|1,761s|0|

Troca completa medida como Stop anterior + primeiro segmento do novo pedido: TVI→RTP1HD6,65s; RTP1HD→RTP2 5,95s; RTP2→TVI6,46s. Referência r348 antes desta correção:9,28/9,09/10,86s. A melhoria do fecho está instalada e comprovada; não continuar a dizer que o fecho demora3–6s na versão atual.

TVI1280×720@50fps, H264/AACcopy,1099vídeo/1031áudio na primeira amostra; reaberturas RTP1/RTP2/TVI descodificadas500+469/550+1031/1100+1031frames. Zero marcadores Packet corrupt/concealing/error while decoding/invalidNAL. Cache própria0 em todas as paragens, logout próprio204 e tokenUsersMe401. Pedidos anónimos e tokens contraditórios recusados. Teste preservou serviços/PIDs/socket/namespace e não certificou apps físicas.

**Limites e próximo ponto de observação:** os tempos acima são do servidor, não imagem no ecrã nem atraso da emissão relativamente ao direto original; navegação e buffer do dispositivo acrescentam tempo. Não anunciar instante, zero delay, igualdade já certificada com PINK ou zapping total4s. A primeira TVI foi6,43s, não4s; reaberturas4,16–4,69s. A preparação de origem entre reinícios do backend continua ativa (descritores privados por até24h/2scopes de origem-conta), mas uma conta nova, origem/credenciais alteradas, expiração/evicção ou ficheiro inválido ainda pode precisar da playlist fria do fornecedor (~24–33s). Nenhum401/403 tem fallback.

O restart do Jellyfin limpa o catálogo/autorização privada em RAM: para confirmar no aparelho, terminar sessão e voltar a entrar uma vez com os mesmos dados Mega; esta atualização não requer nova APK/leitor. A reprodução física anterior foi confirmada pelo utilizador, mas a afinação atual ainda precisa de confirmação física após novo login. A interface das apps oficiais não recebeu autoplay de um canal ao entrar na biblioteca; login/pastas já medidos r338 em1,827s e0,23–0,86s.

**Experiência excluída:** r355 / 46176381204 testou só em RAM do backend descartável a reutilização da mesma conexão/bytes do probe, com fecho após3s se não usada. TVI descodificou, mas surgiu HTTP500 no reporte de início ao mudar para RTP1; não demonstrou equivalência/ganho seguro e NÃO foi integrada no backend nem instalada. A saída terminal ficou incompleta; foram recuperados apenas campos tipados completos para diagnosticar a falha, nunca tratar o ensaio como PASS. Flags completas visíveis confirmaram produção preservada e ambiente/processos temporários removidos. Backend mantém private_ts.py original com conexões sequenciais validadas. Qualquer tentativa futura deve reproduzir/resolver o erro e voltar a passar a sequência toda antes de promoção.

Comparação PINK confirmada na fonte: Media3PlaybackFacade usa XtreamPlaybackUrlFactory, prepara o URL diretamente e playWhenReady=true. XtreamPlaybackUrlFactory usa /live/u/p/id.ts, com legacyRoot explícito /u/p/id. Não há pacote especial de codecs a copiar. No Jellyfin atual, HLS privado continua a fornecer compatibilidade e autenticação; uma entrega progressiva/direta futura exigiria negociação real de capacidades e guardas equivalentes para todas as rotas, sem expor URL/credenciais nem prometer suporte uniforme. Não ativar um atalho não validado apenas para reduzir o contador.

[Observação final só de leitura r359 / 46178123067](https://github.com/martaxi-boss/VPS/actions/runs/46178123067): quatro serviços ativos, backend38e e pluginb24/B058 conferidos, FFmpeg nativo0, ficheiros media em cache0,1ficheiro privado de preparação137534bytes com schema válido. Nenhum processo terminado ou ficheiro apagado pela observação.

## Histórico anterior: preparação automática entre reinícios — 28/11/2026, 18h

**Instalado:** backend `38e8cd6df8e05da34cae05b9bbcc67f91a368b04`; plugin mantém `2852ddc827f95abdad823012a2f6d51ecf96487f`, DLL `c6a641ec52002a36d9df6536f4624640f4527d10d6dc372f8e63320adb4ed6f3`. [Ativação r350 / 46173750667](https://github.com/martaxi-boss/VPS/actions/runs/46173750667) committed: só backend-dropin e media-env mudaram; sete outros componentes permaneceram com bytes/inodes/permissões iguais, Jellyfin/PID/admin/chaves/nginx/postgresql preservados. Não foi preciso reiniciar Jellyfin nem pedir novo login. Backup privado /srv/projects/Vivoapk/backups/native-upgrade-20261128-automatic-entry. Não instalar main nem remover PINK/backups.

Quatro ficheiros runtime mudaram: config.py, private_media_api.py, provider_live.py e novo provider_descriptors.py. Nenhuma alteração C#; o ensaio real usou a DLL efetivamente instalada2852. A melhoria guarda apenas asset IDs e enum/bool da forma de URL realmente emitida pela playlist oficial; HMAC ligado à origem/credenciais/política atuais, diretório0700 e ficheiros0600, máximo24h de reutilização,2contas/4MiB/32768itens por conta. Configuração servidor PRIVATE_LIVE_DESCRIPTOR_DIR=/srv/projects/Vivoapk/run/provider-descriptors. Não guarda URL/domínio/utilizador/password ou autorização. Reconstrói só a rota daquele asset em RAM com credenciais atuais; autorizações de conta/subscrição/DNS/categoria/item e leituras/revogação mantidas.401/403 não têm fallback; miss/expiração/corrupção volta à consulta oficial. Não promete apagar ficheiros precisamente ao expirar; limita a sua reutilização. Primeira importação de uma conta nova ainda pode esperar a playlist fria do fornecedor.

**Verificação:** backend [46171726523](https://github.com/martaxi-boss/Vivoapk/actions/runs/46171726523), transporte [46171726535](https://github.com/martaxi-boss/Vivoapk/actions/runs/46171726535) e integrado nativo completo [46171726514](https://github.com/martaxi-boss/Vivoapk/actions/runs/46171726514) SUCCESS para38e. [Reversão exata r346 / 46173191463](https://github.com/martaxi-boss/VPS/actions/runs/46173191463) passou com dois payloads, falha pós-instalação injetada e bytes antigos restaurados, sem alterar produção.

[Ensaio real isolado r347 / 46173317075](https://github.com/martaxi-boss/VPS/actions/runs/46173317075): primeira TVI720p50 H264/AACcopy,1100vídeo/1032áudio,23segmentos/25,4s; reiniciou só backend descartável, mesmo processo Jellyfin e mesmo tokenUsersMe200. RTP1HD5,09s e RTP2 4,05s desde PlaybackInfo até primeiro segmento; ambas descodificadas/cache0. Apenas1consulta da playlist oficial e2hits dos descritores depois do restart; schema sem URLs/credenciais, cache0 e processos/media/endpoints/chaves temporários removidos. Isto prova reutilização entre processos e preservação de login; não é execução física de apps.

[r338 / 46171217004](https://github.com/martaxi-boss/VPS/actions/runs/46171217004): login nativo real1,827s; quatro pastas de catálogo/biblioteca0,236/0,274/0,233/0,860s. Logout204/tokenUsersMe401. Não foi adicionado autoplay de um canal ao entrar na biblioteca nem alterada a interface de apps oficiais.

**Prova pública instalada:** [r348 / 46173833974](https://github.com/martaxi-boss/VPS/actions/runs/46173833974), HTTPS público e padrão Android2.7.3 com Authorization+query iguais, perfil compatível e URLs nativas originais:

| Etapa | Novo PlaybackInfo → primeiro segmento | Encerramento nativo desse canal | Cache própria após Stop |
| --- | ---: | ---: | ---: |
| TVI, primeira importação com pasta nova vazia |29,54s|4,728s|0|
| RTP1 HD, preparação reutilizada |4,55s|4,867s|0|
| RTP2, preparação reutilizada |4,22s|6,026s|0|
| TVI reaberta |4,83s|3,350s|0|

TVI1280×720@50fps, H264/AACcopy,1100vídeo/1031áudio,24segmentos/26,1s e zero marcadores de corrupção/descodificação. Todas as três reaberturas descodificadas. Logout próprio204/UsersMe401; pedidos anónimos e tokens contraditórios recusados, quatro serviços/PIDs/socket/namespace preservados pelo teste.

**Limites para comunicar com exatidão:** preparação inicial desta conta ficou feita pelo teste público e agora é reutilizada até24h, dentro do limite2contas; não garante primeira imagem instantânea em nova conta/expiração/evicção. Os4,2–4,8s são entrega do primeiro segmento do novo pedido no servidor, não imagem medida no aparelho. Somando o Stop anterior, as trocas medidas foram9,28s TVI→RTP1HD,9,09s RTP1HD→RTP2 e10,86s RTP2→TVI, excluindo navegação/buffer físico. O fecho nativo3–6s NÃO foi corrigido nesta ronda. Não anunciar zapping instantâneo ou total4s. A próxima afinação deve investigar o encerramento nativo sem retirar limpeza, isolamento ou revogação. Apps físicas e diferentes perfis/plataformas continuam sem certificação universal.

Notas do adaptador: r340/r342/r343/r345 foram falhas do ensaio descartável, não da produção (bind de inode, diretório fora da política, socket Unix longo, allowlist C#). Para testes com restart: diretório curto fora de project/run, bind apenas do diretório b/run no namespace descartável e env C# /srv/projects/Vivoapk/run/backend.sock + /srv/projects/Vivoapk/run/media.key. Descritores descartáveis sob project/run. Produção não monta inode individual do socket, confirmado r341/46172109534. r349 parou antes da transação porque o novo diretório herdou setgid2700; r350 normalizou apenas esse diretório vazio, privado, de owner/group conferidos para0700 e ativou os mesmos dois payloads já ensaiados. Nenhuma DLL carregada foi reescrita.

[Observação final só de leitura r351 / 46174125048](https://github.com/martaxi-boss/VPS/actions/runs/46174125048): quatro serviços ativos, backend38e selecionado, FFmpeg nativo0, ficheiros media em cache0,1ficheiro de preparação137534bytes com schema privado válido. Nenhum processo terminado ou ficheiro apagado por esta observação.

## Histórico anterior: qualidade da fonte e mudanças de canal — 28/11/2026, 17h

O utilizador confirmou áudio/vídeo na app Android após a correção anterior. A captura TVI seguinte mostrou degradação forte e motivou esta afinação; a qualidade desta nova versão no aparelho físico ainda requer confirmação.

**Instalado:** plugin e backend `2852ddc827f95abdad823012a2f6d51ecf96487f`, DLL `c6a641ec52002a36d9df6536f4624640f4527d10d6dc372f8e63320adb4ed6f3`. [Ativação r335 / 46169748986](https://github.com/martaxi-boss/VPS/actions/runs/46169748986): committed, chaves/admin/serviços protegidos preservados, sem rollback. Mudaram a DLL e o seletor do backend; sete outros payloads preservados. Backup privado: /srv/projects/Vivoapk/backups/native-upgrade-20261128-quality. Mantidos PINK/backups; não instalar main.

Causa demonstrada: metadados TS tinham vídeo sem BitRate; Jellyfin inferia o débito total apenas do áudio (~93–96kbit/s). A app escolhia vídeo ~78–79kbit/s e a conversão reduzia uma fonte1280×720 para416×234. A correção mede o bitrate dos pacotes de vídeo/áudio num segundo de media, conserva profile/level verdadeiros, evita inferir total de áudio quando o vídeo é desconhecido. Agora H264/AAC compatíveis podem ser copiados em vez de recomprimidos. Outros formatos continuam sujeitos à negociação nativa e às capacidades/limites do aparelho; não anuncia resoluções superiores à fonte.

Arranque: AnalyzeDurationMs1000 em live privado, SegmentLength1/MinSegments1; finite/seek mantidos. O backend reutiliza em RAM URLs exatos emitidos pela playlist oficial, por até300s e no máximo2 contas/32768locators/4MiB por conta. A chave depende de origem/utilizador/password/políticaHTTP; cada hit revalida URL/asset/credenciais/origem. Cada open continua a autorizar subscrição/DNS/categoria/item; leituras e revogação mantêm os checks atuais. Nenhuma autorização é cacheada, nenhum URL é adivinhado, nenhuma recusa401/403 tem fallback automático. Limites da cache são de reutilização; entradas expiradas são descartadas na próxima consulta, não há promessa de eliminação física de RAM por timer.

Comparação PINK: Media3PlaybackFacade prepara a URL do fornecedor diretamente e usa o descodificador do aparelho. Não havia um pacote especial de codecs a copiar. A perda atual vinha do cálculo de bitrate e da recompressão; o percurso Jellyfin mantém agora a fonte H264/AAC compatível por remux.

**Verificações:** [CI integrado exato 46149771416](https://github.com/martaxi-boss/Vivoapk/actions/runs/46149771416) PASS nas dez portas: standard, category, catalog-race, regular-private-hls/file/live-recovery/ts-recovery, native-server-ffmpeg/long-cache/infinite-live. Compilação/unidades [46149771440](https://github.com/martaxi-boss/Vivoapk/actions/runs/46149771440) PASS. Transporte [46149552555](https://github.com/martaxi-boss/Vivoapk/actions/runs/46149552555) e backend [46149552553](https://github.com/martaxi-boss/Vivoapk/actions/runs/46149552553) PASS no mesmo código de aplicação2bdb; o candidato285 acrescentou apenas atualização das asserções de análise no smoke. Bundle exato15266047592 conferido: ZIP íntegro, tamanhos e hashes de todas as DLL/meta; manifesto SHA256 `c9f34bd7afabe701afda6684b97e46d29678649bf54ca85db225b0d573cfce01`. Reversão dos payloads reais [r333 / 46150100973](https://github.com/martaxi-boss/VPS/actions/runs/46150100973) passou sem ativação.

[Ensaio real final exato r334 / 46150183226](https://github.com/martaxi-boss/VPS/actions/runs/46150183226): TVI720p50, H264/AACcopy,1100frames vídeo/1031áudio,20segmentos/26s, zero marcadores de erro de descodificação. RTP1HD5,36s e RTP2 4,56s desde PlaybackInfo ao primeiro segmento, ambos descodificados/cache0. Arranque frio29,18s, do qual open da playlist23,806s. Ambiente isolado, processos/endpoints/chaves/amostras removidos e produção preservada.

**Prova pública da versão instalada:** [r336 / 46169845451](https://github.com/martaxi-boss/VPS/actions/runs/46169845451), URLs originais por HTTPS público com padrão de autenticação Android2.7.3, perfil compatível e limites nativos automáticos, sem forçar bitrate baixo:

| Etapa | Primeiro segmento desde PlaybackInfo | Vídeo / áudio descodificados | Encerramento nativo | Cache própria após Stop |
| --- | ---: | ---: | ---: | ---: |
| TVI, início frio | 36,02s | 1100 / 1031 | 3,116s | 0 |
| RTP1 HD, metadata reutilizada | 4,84s | 1100 / 1031 | 3,194s | 0 |
| RTP2, metadata reutilizada | 4,17s | 800 / 1500 | 5,859s | 0 |

TVI: saída1280×720@50fps, H264/AACcopy,23segmentos/26,9s, sem marcadores Packet corrupt/concealing/error while decoding/invalidNAL. Fonte total2,896Mbit/s, vídeo2,800Mbit/s; playlistmaster200 e todos os caminhos normais autorizados. Pedido anónimo e tokens contraditórios recusados. Logout204/tokenUsersMe401. Serviços/PIDs, socket e namespace preservados pelo teste.

**Limites que continuam reais:** os4–5s medem início do novo pedido PlaybackInfo até primeiro segmento, depois de Stop anterior terminar; não são tempo de imagem no ecrã. Somando Stop anterior, TVI→RTP1HD levou cerca7,96s e RTP1HD→RTP2 cerca7,36s, excluindo navegação e buffer do aparelho. A cache não torna instantânea a primeira playlist fria: neste ensaio PlaybackInfo33,1s e total36,02s. Não anunciar arranque/fecho instantâneo ou zapping total4s. O fecho nativo ainda demora3–6s; fonte Jellyfin12.4 TranscodeManager.KillTranscodingJob aguarda job.Stop e DeletePartialStreamFiles com atraso inicial1500ms, além da libertação privada. Não retirar limpeza nem proteção para esconder essa demora.

Depois do reinício desta instalação, a app deve terminar sessão e voltar a entrar com os mesmos dados Mega para reconstruir catálogo/autorização em RAM. Pedir confirmação da qualidade no aparelho. A reprodução física anterior foi confirmada pelo utilizador; esta nova afinação ainda só tem ensaios de protocolo/descodificação no servidor. Sem certificação universal de canais/aparelhos.


Observação final independente só de leitura [r337 / 46170351791](https://github.com/martaxi-boss/VPS/actions/runs/46170351791): quatro serviços ativos, zero FFmpeg nativos, zero ficheiros de media na cache; nenhuma eliminação nem processo terminado pela observação.

## Histórico: correção da autenticação Android — 28/11/2026

O ecrã preto de PT | RTP 1 HD às 11:57 foi investigado nos pedidos reais. A aplicação oficial Jellyfin for Android 2.7.3 acrescenta Authorization às URLs do próprio servidor, que já contêm ApiKey. A guarda privada anterior recusava a combinação mesmo quando os tokens eram iguais. O candidato `1ca90e166659ffcf299b74ed5c6e607ad22fef62` aceita apenas tokens explícitos e idênticos entre os transportes; duplicados ambíguos, esquemas incompatíveis e tokens contraditórios continuam recusados. Autenticação nativa, dono, item, dispositivo, sessão e subscrição mantêm as verificações existentes.

O [teste integrado completo 46143505858](https://github.com/martaxi-boss/Vivoapk/actions/runs/46143505858) passou as dez portas independentes, incluindo cabeçalho+query iguais, segmento real com ambos, recuperação e abandono, cache longa, filmes e séries. Artefacto exato 15263511786, manifesto SHA256 `5b0bff6ea80aa4a587379d3308771a4c18f139d7c6b8724a546cc7ddf52032e8`; todos os tamanhos e hashes conferidos. DLL do plugin `7de8ff8426e5c0650ec8d87927e8d7469ca6036a7c6a817e990201ad427fc1e7`.

O ensaio real isolado [r309 / 46143933258](https://github.com/martaxi-boss/VPS/actions/runs/46143933258) selecionou RTP1 HD e usou URLs originais com Authorization igual a ApiKey: 10 segmentos, 27,5 s de conteúdo, 1500 fotogramas de vídeo e 1407 blocos de áudio descodificados, pedido contraditório e anónimo recusados, cache zero após parar e ambiente temporário removido. Isto comprova o protocolo e a descodificação no ensaio; não certifica um telemóvel físico.

Após ensaio de reversão [r310 / 46143833649](https://github.com/martaxi-boss/VPS/actions/runs/46143833649), a ativação [r311 / 46145489605](https://github.com/martaxi-boss/VPS/actions/runs/46145489605) terminou committed. Só a DLL do plugin mudou nesta ativação; os outros oito componentes da transação, backend8f, identidade administrativa, chaves e serviços protegidos foram preservados. Backup privado: /srv/projects/Vivoapk/backups/native-upgrade-20261128-native-auth. Não reinstalar main nem remover PINK/backups enquanto a migração física não estiver confirmada.

Ensaios sequenciais pela URL pública HTTPS, sem alterar as URLs de media, com Authorization e ApiKey iguais aos pedidos da aplicação Android2.7.3 (perfil de ensaio H264/AAC/TS até720p, não a execução física da app):

| Canal | Execução | Seg. entregues | Vídeo / áudio descodificados | Reprodução observada | Cache após parar |
| --- | --- | ---: | ---: | ---: | ---: |
| RTP1 HD | [r312d / 46146622881](https://github.com/martaxi-boss/VPS/actions/runs/46146622881) | 7 | 1001 / 939 | 25,4 s | 0 |
| RTP2 | [r313 / 46145947243](https://github.com/martaxi-boss/VPS/actions/runs/46145947243) | 9 | 1350 / 1269 | 26,8 s | 0 |
| RTP3 | [r314 / 46146114525](https://github.com/martaxi-boss/VPS/actions/runs/46146114525) | 10 | 750 / 1409 | 27,0 s | 0 |
| SIC | [r315 / 46146282951](https://github.com/martaxi-boss/VPS/actions/runs/46146282951) | 9 | 1350 / 1268 | 26,0 s | 0 |
| TVI | [r316 / 46146454762](https://github.com/martaxi-boss/VPS/actions/runs/46146454762) | 9 | 1350 / 1268 | 27,2 s | 0 |

Todos estes cinco ensaios finais passaram descodificação de ambas as faixas, pedidos anónimos/contraditórios recusados, Stop204, logout204 e token revogado401; sem reiniciar outros serviços e sem eliminação manual de processos/ficheiros. São amostras curtas destes canais, não certificação de todo o catálogo nem das aplicações iOS/Windows/TV.

**Limitação de arranque RTP1 HD:** o primeiro ensaio público r312b/46145678844 aceitou master200, mas excedeu8s na primeira live.m3u8; foi encerrado sem prova de reprodução. r312c/46145832749 recebeu PlaybackInfo404 antes de começar, logo também não passou. A repetição final r312d usou dispositivo novo e até quatro tentativas limitadas a8s para pedidos de media; precisou de uma repetição. PlaybackInfo22,03s, do início de PlaybackInfo ao primeiro segmento32,13s, depois vídeo e áudio contínuos. Os9,63s até primeiro segmento contam apenas a fase posterior ao master; não representar como arranque total9,63s. RTP2/RTP3/SIC/TVI não precisaram de repetição. A latência RTP1 permanece material para a experiência real e não foi eliminada por esta correção de autenticação.

**Confirmação física pendente:** ADB não tinha dispositivos ligados (r303). Após o reinício de Jellyfin desta instalação, terminar sessão e entrar novamente com o mesmo utilizador/password Mega na app oficial, para reconstruir a autorização e catálogo em RAM; abrir PT | RTP 1 HD de novo e permitir até cerca40s neste primeiro ensaio. Não reinstalar APK nem criar leitor novo. Não declarar o ecrã do telemóvel resolvido antes da confirmação do utilizador.


Observação final só de leitura [r317 / 46146790758](https://github.com/martaxi-boss/VPS/actions/runs/46146790758): quatro serviços ativos, zero FFmpeg nativos e zero ficheiros de media na cache. Nenhum processo terminado nem ficheiro eliminado pela observação.

## Histórico: provas Web com plugin b2 — 28/11/2026

**Produção: plugin `b2e343134824341cd0a663eb333b2e2a82baa4c5`, backend `8f7acfd0e3265e845a4413b6cbc5842106d439d0`.** DLL SHA256 `ad643acc19d7dcaa8afc87974fafe158b84f227f57f6f51fe9e20c339db36fa4`. Instalação r299 [46140521596](https://github.com/martaxi-boss/VPS/actions/runs/46140521596): committed, administrador/chaves/serviços protegidos preservados, backend inalterado. Backup privado `native-upgrade-20261128-finite-ts`. Reversão com os nove payloads reais r298 [46139009393](https://github.com/martaxi-boss/VPS/actions/runs/46139009393) passou; oito ficheiros iguais e só o plugin alterado.

Causa corrigida: o Web selecionava segmentosMP4 para conteúdo finito, mas as rotas nativas privadas implementadas aceitamTS; o filme recebeu media404 apesar de login/PlaybackInfo/playlists200. A negociação agora anuncia `SegmentContainer=ts` para os HLS privados infinitos e finitos, preservando identidade, sessão, token, duração e posição. Não abre rotasMP4/externas nem altera login/catálogo/DNS/recusas do fornecedor. Compilação [46138830095](https://github.com/martaxi-boss/Vivoapk/actions/runs/46138830095), transporte [46138830112](https://github.com/martaxi-boss/Vivoapk/actions/runs/46138830112) e integração completa [46138830090](https://github.com/martaxi-boss/Vivoapk/actions/runs/46138830090) passaram (dez gates: standard/category/catalog-race/HLS/file/live-recovery/TS-recovery/native-FFmpeg/long-cache/infinite-live). Manifesto do bundle exato SHA256 `372f214e0224cfae4ff6a44768626779bcf7069c78f77d972c50b2646f30f034`; componentes e DLL conferidos contra compilação e candidato real.

**Amostras reais no Web oficial instalado, operando login/detalhes/Play por HTTPS público, sem acrescentar cabeçalhos aos pedidos de media:**

| Amostra | Execução | Imagem e áudio | Encerramento |
|---|---|---|---|
| Filme | [r300 / 46140623170](https://github.com/martaxi-boss/VPS/actions/runs/46140623170) | 1280×548; 1,045→15,176s,29→367frames,22560→252275bytes áudio. Avanço20s: alvo35,176s, retoma36,227→42,245s,536→681frames,274245→372483bytes áudio. | Stop204/logout204, token401; um job observado e ausente, cache0. |
| Episódio | [r301 / 46140856395](https://github.com/martaxi-boss/VPS/actions/runs/46140856395) | 1920×1080; 1,047→15,212s,35→460frames,25383→255881bytes áudio; sinal106/140amostras. | Logout204/token401; Stop404 após fecho do navegador. Primeira amostra ainda tinha um job/quatro ficheiros; verificação posterior abaixo confirmou limpeza automática. |
| RTP1 | [r302 / 46141290377](https://github.com/martaxi-boss/VPS/actions/runs/46141290377) | 1280×720; 1,061→15,219s,56→764frames,16419→185337bytes áudio; sinal138/138amostras. | Stop204/logout204, token401; um job observado e ausente, cache0. |

r304 [46141158751](https://github.com/martaxi-boss/VPS/actions/runs/46141158751), observação independente estritamente de leitura após episódio: **zero FFmpeg nativos e zero ficheiros de media na cache**, quatro serviços ativos; nenhum processo terminado nem ficheiro apagado pelo ensaio. Não chamar ao encerramento do episódio uma limpeza imediata ou um Stop204: a remoção foi posterior e não se mediu o prazo exato. Os perfis temporários de navegador foram removidos nos três ensaios. Contadores do Web registaram erros de página/pedidos cancelados sem classificação; a prova é de reprodução e recuperação observadas, não da UI inteira nem de zero erros globais. O avanço20s do filme pode usar buffer já descarregado; não o apresentar como certificação de seek longo sem buffer. O CI separado tem testes de seek de cauda exato.

Ensaio real isolado anterior à instalação r297 [46139074970](https://github.com/martaxi-boss/VPS/actions/runs/46139074970): MovieMP4 finito, pedidoMP4+AACcopy negociadoTS, oito segmentos/25s,576frames e1125blocos áudio H264/AAC realmente descodificados. Anónimo recusado, cache0apósStop e todos os processos/endpoints/chaves/amostras temporários removidos. Pasta fria77,04s; PlaybackInfo23,89s e primeiro segmento27,65s depois: o arranque continua lento, não prometer reprodução instantânea.

**Pendências:** confirmação nas aplicações/aparelhos físicos Android/iOS/Windows/Samsung/LG; duas contas reais distintas e conta realmente expirada não ensaiadas. Duas contas/revogação do CI são sintéticas. r303 [46139765013](https://github.com/martaxi-boss/VPS/actions/runs/46139765013) consultou apenas a disponibilidade do servidorADB privado já existente: lista de dispositivos vazia, zero ações em aparelhos, sem iniciar servidorADB. Aparelhos físicos certificados=0. Manter PINK e backups até validar migração nos aparelhos. Cliente mantém `https://serveriptv.duckdns.org` e username/password MegaOTT.

As secções abaixo são histórico e os seus estados antigos de produção, “em curso” ou falhas Web ficam substituídos por este estado.


## Estado atual: correção instalada e imagem/som no Web oficial aprovados — 28/11/2026

**Produção: plugin `9a9e19756d95f2008caa766f2357d9b81695cdd3`, backend `8f7acfd0e3265e845a4413b6cbc5842106d439d0`.** DLL SHA256 `5cf81f4c8b41ac3b3111b416da5fc894bf9003f985191226f9298085adc075a8`. Instalação r293 [46134394675](https://github.com/martaxi-boss/VPS/actions/runs/46134394675): transação committed, administrador/chaves/serviços protegidos preservados, sem troca do backend. Backup privado `native-upgrade-20261128-live-ts`; reversão com os nove payloads reais passou em r291 [46133209805](https://github.com/martaxi-boss/VPS/actions/runs/46133209805), oito ficheiros iguais e só o plugin alterado.

**Web oficial real, pelo HTTPS público, passou na versão instalada:** r292 [46134500981](https://github.com/martaxi-boss/VPS/actions/runs/46134500981), navegador headless privado a operar login/detalhes/botão Play do Web instalado, sem injetar cabeçalhos nos pedidos de media. RTP1: login200, PlaybackInfo200, sete playlists200, oito segmentos200; vídeo768×432 avançou de1,076420s para15,237333s e30→384fotogramas. Áudio descodificado16611→185596bytes; sinal presente em140/140amostras. `actual_web_video_pass=true`, `actual_web_audio_pass=true`. Stop204, logout204/token revogado401; processo nativo próprio observado e ausente apósStop, cache própria0, perfil temporário do navegador removido; serviços/socket/namespace preservados. DELETE de encoder apósStop devolveu404 por já estar encerrado. O observador contou uma falha de pedido e um erro de página sem os classificar; **não extrapolar esta prova de reprodução para toda a UI nem declarar zero erros globais**.

Causa demonstrada e corrigida: o Web selecionava segmentosMP4 e copiava AAC/ADTS da fonteTS; o muxerMP4 recusava o áudio sem aac_adtstoasc, causando playlist500. A guarda existente serve segmentosTS exatos. A negociação privada agora anuncia `SegmentContainer=ts` na URLHLS nativa das fontes infinitas autenticadas, preservando dono/item/dispositivo/sessão/token. Não modifica negociação de fontes finitas nem abre rotasMP4/externas. Compilação [46132662575](https://github.com/martaxi-boss/Vivoapk/actions/runs/46132662575), transporte [46132662548](https://github.com/martaxi-boss/Vivoapk/actions/runs/46132662548) e integração completa [46132662552](https://github.com/martaxi-boss/Vivoapk/actions/runs/46132662552) passaram. Bundle ordinário exato verificado, manifesto SHA256 `5087ce425f703e3db3c47740e31aa3fea044c96841dd81ca4c498aabefe3b753`; DLL idêntica entre compilação, bundle e produção. Gates completos incluem filmes/episódios/seek, recuperação, duas sessões sintéticas, revogação/isolamento e cache longa/infinita.

Ensaio real isolado pré-instalação r290 [46132904649](https://github.com/martaxi-boss/VPS/actions/runs/46132904649): pedidoMP4+AACcopy negociadoTS,10segmentos/26,7s,750fotogramas e1406blocos áudio descodificados H264/AAC; anónimo recusado, cache0apósStop e temporários/processos/chaves/endpoints removidos. PlaybackInfo24,6s e primeiro segmento2,78s depois: não chamar2,78s arranque total nem prometer arranque instantâneo.

**Pendências externas à prova do servidor/Web:** testar nas aplicações/aparelhos físicos Android, iOS, Windows, Samsung eLG; dois clientes reais distintos e conta de teste realmente expirada não certificados. Contas distintas/revogação do CI são sintéticas. Aparelhos físicos certificados=0. Manter PINK/backups até validação da migração. Cliente mantém `https://serveriptv.duckdns.org` e username/password MegaOTT, sem novo painel de gestão.

As secções anteriores de “em curso”, “não instalado” e falhaWeb abaixo são histórico, substituído por este estado.


## Candidato de URLs originais aprovado com transmissão real — 28/11/2026

Candidato `427a3db831b47e01eb1314992550e45c47798a97`, DLL `12823fb0f467b218692ebe32f825178384aadf07747f41a2d7c057334c17f3c1`. Compilação/autorização [46120371132](https://github.com/martaxi-boss/Vivoapk/actions/runs/46120371132) e transporte/harness [46120371222](https://github.com/martaxi-boss/Vivoapk/actions/runs/46120371222) passaram. CI integrado [46120371147](https://github.com/martaxi-boss/Vivoapk/actions/runs/46120371147) ainda em execução; **não ativado**.

r276 [46120623260](https://github.com/martaxi-boss/VPS/actions/runs/46120623260): Jellyfin nativo temporário, plugin ordinário exato, linha real autorizadaRTP1, EnableLegacyAuthorization=false,21pedidos às URLs originais sem acrescentar cabeçalhos à media,10segmentos/25,4s,750fotogramas/1409blocos áudio descodificados H264/AAC.28validaçõesACTIVE,0falhas de leitura; acesso anónimo recusado, cacheTS0após Stop. Todos os processos/grupos/endpoints/chaves/amostra temporários removidos; produção8f/serviços/socket/namespace preservados. Primeiro segmento2,83s **depois** de PlaybackInfo25,05s; não chamar2,83s arranque total. Evidência `1bb80c370ba2e15a83a186a9d1a5f78cd4baad45b7b48cffcad01a76a8825b2a`.

Alteração funcional limitada a dois ficheiros do plugin; backend byte a byte equivalente a8f. Próximos gates: bundle integrado exato, reversão ensaiada, troca apenas do plugin preservando backend e configuração, teste HTTPS público às URLs originais e teste do leitor Web oficial. Não certificar aparelhos físicos por estes ensaios. O primeiro ensaio de navegador privado r278 falhou em permissões sem tocar na produção; tentativa com o runtime privado existente em curso, sem alterar permissões ou instalar dependências.


## Causa pública confirmada e correção candidata delimitada — 28/11/2026

r273 [46120162441](https://github.com/martaxi-boss/VPS/actions/runs/46120162441), evidência `c8a30c97091f645c58258753f7d75a4e6154d6f1f11795bfa408f0aab53fde4b`: EnableLegacyAuthorization=false; o master nativo usa **ApiKey** moderno. Segmento original sem autorização404/guarddenied. O MESMO segmento com cabeçalho completo do dono:200/281812bytes; com ApiKey moderno e seletores vinculados de dispositivo/sessão/item:200/mesmosbytes,75fotogramas/142blocos áudio descodificados. O ensaio antigo com api_key falhava por usar autorização legada desativada. Não ativar autorização legada nem enfraquecer a guarda. Stop/logout204 e tokenUsersMe401; serviços preservados.

Candidato desta alteração: a integração privada conserva os segmentos e playlists produzidos pelo motor nativo e acrescenta ApiKey e vínculos de dispositivo/sessão/item **apenas às referências TS relativas do job exato já autorizado**. Recusa referências externas, absolutas, de namespace estrangeiro, com query/fragmentos inesperados, índices inválidos, UTF8/limites inválidos. Não altera autenticação, catálogo, DNS, backend, FFmpeg, media finita ou recusas do fornecedor. A regressão de transporte privado passa a consumir as URLs originais sem acrescentar tokens/cabeçalhos; mantém testes de dono estrangeiro, anónimo, cache alheia e segmento sem query com cabeçalho autorizado. Produção continua8f até CI, prova real pública e ativação guardada; aparelhos físicos0.


## Reabertura demonstrada: URLs HLS pela interface pública — 28/11/2026

**Não considerar a reprodução nas aplicações resolvida só com as provas internas anteriores.** A produção permanece8f, sem alterações nesta investigação. r264 [46108099059](https://github.com/martaxi-boss/VPS/actions/runs/46108099059): fonte limpa/DLL exata/serviços sem reinícios/temporários ausentes; sem assinaturas de erro conhecidas na amostra pós01:30. r266 [46108248887](https://github.com/martaxi-boss/VPS/actions/runs/46108248887) testou login, catálogo, PlaybackInfo e HLS pelo HTTPS público/Nginx, preservando as URLs nativas e sem cabeçalhos de token acrescentados aos pedidos de media. Master200 e liveplaylist200; primeiro segmento falhou. r269 [46108509792](https://github.com/martaxi-boss/VPS/actions/runs/46108509792), evidência `e57edc592120d86242540143a4d112d1d4c387fa40807949d0f4cbc1faa66683`: segmento404, corpo vazio, guarda localdenied; sem parâmetro de autorização no segmento. SubscriçãoACTIVE200. Cabeçalho contendo apenas o token também falhou, pelo que ainda falta confirmar os seletores de dispositivo. As provas internas anteriores enviavam cabeçalhos em todos os segmentos e não demonstraram o contrato das URLs usado pelo leitor oficial. Sessão própria parada/logout204, token revogado UsersMe401, serviços/socket/namespace preservados.

Fonte Jellyfin12.4 fixa: GetLivePlaylistText devolve as URLs relativas do FFmpeg; ao contrário do gerador finito, não lhes copia Request.QueryString. A guarda privada exige a identidade autenticada de dispositivo e vínculo dono/item/sessão/job. Fonte oficial JellyfinWeb htmlVideoPlayer/plugin.js, xhrSetup Hls.js, não acrescenta cabeçalhos de token. Investigar propagação estrita da autorização do próprio Jellyfin para os segmentos locais exatos; não alterar recusas do fornecedor nem remover a guarda. Correção e nova prova pública obrigatórias antes de anunciar resolução para aplicações.


## Resultado final desta intervenção — 28/11/2026

**Reprodução real autorizada instalada e demonstrada no servidor Jellyfin, produção8f.** r262 [46092617061](https://github.com/martaxi-boss/VPS/actions/runs/46092617061): RTP1 HEVC/AAC de entrada,34segmentos HLS nativos em85,9s,2400 fotogramas e2250 blocos áudio descodificados;2383/2249 hashes distintos. Último segmento novo aos83,92s. **Dez segmentos.ts eliminados durante reprodução**, contador exclusivo de TS (exclui playlist), máximo25ficheiros próprios observados e0após Stop. Encoder atribuído ao PID filho do Jellyfin/UID/executável FFmpeg fixado, sem eliminar ficheiros de terceiros. SubscriçãoACTIVE200, guard permitido, acesso anónimo recusado, logout204; PIDs de quatro serviços/socket/namespace preservados. Evidência SHA-256 `8d54f1dd3661ac150f469422121c378add84514b73e9212ef56cb4a09576a957`.

Filme e episódio também passaram na produção final (r255/r257 abaixo); RTP2/DNS TV passaram no mesmo candidato (r250). TLS/DNS/público200/rotas privadas404/journalcommitted/limpeza de temporários conhecidos passaram r261. Código ativo é exatamente8f, DLL `e9d9bf...`, FFmpeg099 preservado; commits posteriores no ramo são documentação. Sem nova APK, motor, serviço ou gestão de clientes.

**Aceitação global ainda pendente:** ensaios nos seis aparelhos/aplicações oficiais, dois clientes reais distintos e revogação com conta de teste realmente expirada. Os ensaios sintéticos de isolamento/revogação existentes continuam válidos apenas no âmbito laboratorial. Não declarar compatibilidade física certificada. Arranque finito continua a exigir~30–32s após PlaybackInfo; pasta Movie fria levou71,47s. Não remover PINK/backups antes de confirmar migração nos aparelhos. Nenhuma recusa401/403 foi contornada.

As notas anteriores abaixo são histórico e os seus “em curso” ficam substituídos pelos resultados acima.


## Direto real em produção e acesso público aprovados — 28/11/2026

r259 [46092302558](https://github.com/martaxi-boss/VPS/actions/runs/46092302558): RTP1 autorizado com HEVC/AAC de entrada, HLS nativo,25segmentos/55,5s,2400 fotogramas e2250 blocos áudio descodificados (1904/2250 hashes distintos). Guard permitido, subscriçãoACTIVE200, anónimo recusado, encoder próprio identificado,0ficheiros após Stop/logout204; serviços/socket/namespace preservados. Evidência `7ee272b587105325711a05fffb08d98aeafbe666278c627601b8b46900884fd9`. Uma remoção de ficheiro próprio observada durante reprodução; como o observador incluía a playlist, confirmar com métrica exclusiva de segmentos.ts antes de certificar eliminação progressiva.

r261 [46092312570](https://github.com/martaxi-boss/VPS/actions/runs/46092312570): DNS/TLS válidos, Jellyfin público200/version12.4.0, três rotas privadas404, backend8f e DLL exatos, journalcommitted, temporários conhecidos ausentes,31,93GiB livres, cachetrue/20s/throttlefalse e PIDs preservados. Evidência `79089387ca3f37294e89b8967e932082e771129c4885c0c5bf16bbbb588ed595`. Aparelhos físicos0; concorrência de dois clientes reais e conta real expirada não ensaiadas nesta execução.


## Episódio real aprovado após instalação — 28/11/2026

r257 [46092027906](https://github.com/martaxi-boss/VPS/actions/runs/46092027906), produção8f: Episode nativo,9segmentos/27,5s,810 fotogramas e1164 blocos áudio descodificados H264/AAC. Guard permitido, subscriçãoACTIVE200, acesso anónimo recusado. Encoder próprio identificado,0ficheiros após Stop/logout204, PIDs/socket/namespace preservados. Primeiro segmento32,26s após PlaybackInfo. Evidência SHA-256 `75400c02a28265a967a05bebf7d3cede6abdb92521a504bf39940997e3935901`. Filme e episódio estão validados na versão instalada; cache progressiva e aparelhos físicos continuam gates separados.


## Filme real aprovado após instalação — 28/11/2026

r255 [46091634068](https://github.com/martaxi-boss/VPS/actions/runs/46091634068), produção8f: catálogo Movie nativo, PlaybackInfo permitido, HLS200,7segmentos/25,1s,504 fotogramas e984 blocos áudio descodificados. Acesso anónimo recusado, sessão parada/logout204, encoder nativo atribuído inequivocamente e zero ficheiros próprios após Stop. PIDs dos quatro serviços, socket e namespace preservados. Evidência SHA-256 `f471afea37bd74ddca724e2f59084a5f7c18be18a2ad2370a85a23806a77bf8b`. Pesquisa inicial da pasta71,47s e primeiro segmento30,49s após PlaybackInfo: limitações de latência registadas. Nenhuma eliminação progressiva observada na janela curta de25s; ensaio de55s para essa métrica ainda necessário. Episódio em validação.


## Produção atualizada: teletexto e reprodução finita nativa — 28/11/2026

**Produção ativa: `8f7acfd0e3265e845a4413b6cbc5842106d439d0`**, instalada a partir do ramo autorizado, nunca da main. Instalação Ferrari r254 [46091540692](https://github.com/martaxi-boss/VPS/actions/runs/46091540692) confirmou transação `committed`, administrador, chaves e serviços alheios preservados. Evidência SHA-256 `dd5b4c684e72b89d23276f8f59eaa5837f1b6cf429b19f5ca3348a133f3b778c`. Reversão automática dos nove ficheiros ensaiada com falha injetada em r253 [46091066866](https://github.com/martaxi-boss/VPS/actions/runs/46091066866); sete ficheiros ficaram byte a byte iguais, só mudaram DLL do plugin e seleção do código backend. Backups em `/srv/projects/Vivoapk/backups/native-upgrade-20261128-teletext`. Jellyfin-pink mantido.

Bundle nativo ordinário aprovado: CI [46088866872](https://github.com/martaxi-boss/Vivoapk/actions/runs/46088866872), manifesto SHA-256 `c539edd0671b042826c193076b1bcaec3b35382fd4f68fc91f4ed73501257204`, plugin `e9d9bf5a2260e466a691bc2f38b681c1a577b7595875310c8ed6afad40a9ae8e`. DLLs principais Jellyfin12.4 e FFmpeg099 permanecem iguais. A opção `activation_allowed=false` do manifesto identifica pacote candidato e não concede autorização por si; a instalação usou provas reais e adaptador de transação com pins independentes.

Correções demonstradas: aceitar a pista suplementar dvb_teletext apenas em TS contínuo, mantendo vídeo/áudio separados e rejeitando pistas desconhecidas; usar redirecionamentos finitos autorizados existentes; prazo FFprobe finito 35s/75s e primeira janela 512KiB com adaptação posterior. Sem alterações à autenticação, catálogo, DNS, limites de admissão ou recusas401/403.

Prova real no mesmo candidato: RTP1 HEVC1080/AAC+teletexto → HLS H264/AAC, 1200 fotogramas e1125 blocos áudio descodificados,8segmentos/27,6s (r248 [46089313058](https://github.com/martaxi-boss/VPS/actions/runs/46089313058)). RTP2 com perfil de servidor Tizen e DNS TV esperado:53 verificações de origem,1350 fotogramas/1269 blocos áudio,9segmentos/26,4s (r250 [46090673848](https://github.com/martaxi-boss/VPS/actions/runs/46090673848), evidência `13afcdcaaf14847f33d9488eda295bcd2119f23736bd785509f1ceda0cac2653`). User-Agent fornecedor permaneceu Vivoapk/1.0; nenhuma credencial/DNS privado exposto. Isto valida o perfil no servidor, não uma televisão física.

**Em curso:** repetir filme/episódio na produção instalada e medir eliminação progressiva dos segmentos do próprio FFmpeg. O r241 anterior falhou antes de produzir segmentos e não certificou cache. Reprodução de filmes já foi demonstrada no candidato anterior com código finito idêntico (r235/r237), mas a instalação final requer validação própria. Aplicações físicas certificadas:0; dois clientes reais distintos não ensaiados por existir uma única linha designada. Arranque finito observado antes:~34s até primeiro segmento após PlaybackInfo (~21–27s adicionais); não confundir estes tempos. Retenção nativa existente:20s. Manter PINK e backups até confirmação da migração.

As secções seguintes registam estados históricos; a produção12b mencionada nelas foi substituída pela8f acima.


## RTP1HEVC+teletexto descodificado pelo candidato8f — 28/11/2026

[r248 #46089313058](https://github.com/martaxi-boss/VPS/actions/runs/46089313058), evidência `77ed38de8c63af6cdc3c73b5c1fc476359abed98c1060bc54a25c01413541b8e`: **fonte autorizadaHEVC1080/AAC48kHz/dvb_teletext, saída nativaH264/AAC confirmada porFFprobe,1200frames vídeo/1125áudio descodificados,8segmentos ao longo de27,6s e novo segmento aos25,56s**. É a mesmaRTP1 que falhava emr245. A guarda anónima recusou,54validações privadas devolveramACTIVE, origem302→200 e zero falhas. SourceMediaStreams sóAV, sem mapear teletexto como áudio. Primeiro segmento7,32s após o pedido de reprodução; PlaybackInfo21,79s medido separadamente, sem chamar arranque total7s.

Stop aceite, cacheTS0; toda a instância, amostra, processos/grupos, credenciais e endpoints temporários removidos. Produção12b/4serviços/socket/namespace preservados. A CI8f do backend/plugin/transporte comTS real sintetizado+teletexto e casos inválidos passou. A CI completa8f #46088866872 ainda está a decorrer; a CI completa96f #46086845782 passou, mas é uma baseline anterior à correção do parser e não autoriza instalar8f por si.

Próximo gate: bundle ordinário exato8f, ensaio de rollback dos9ficheiros reais, ativação coordenada12b→8f e ensaios no servidor instalado de filme/episódio e cache progressiva. Não trocar main. Aplicações físicas certificadas continuam0 e a prova de isolamento de duas contas permanece sintética. Não apresentar estes resultados como certificação de6dispositivos.

## Causa demonstrada do novo404: faixa de teletexto DVB — 28/11/2026

[r241 #46087127329](https://github.com/martaxi-boss/VPS/actions/runs/46087127329) falhou antes de reproduzir/medir cache: PlaybackInfo404 com guarda permitida eACTIVE200. [r245 #46087888884](https://github.com/martaxi-boss/VPS/actions/runs/46087888884), evidência `c921be018fd4a1b08832c5eb64517b20e305b2e5de47dfd90a115bacbd5a0188`, reproduziu numa instância nova: **origem302→200; open200/ts-probe200/close204;385024bytes em0,89s**, sem erros de autorização/leitura. FFprobe identificou **HEVC1920×1080, AAC estéreo48kHz e subtitle/dvb_teletext**. A amostra0600 e toda a instância foram removidas; produção12b preservada. Isto não é recusa de autorização, lentidão da origem nem apenas memória antiga da produção.

HEVC/AAC já eram permitidos; PrivateMediaProbe.Parse recusava a emissão inteira por qualquer faixa extra. A correção reconhece **apenas subtitle/dvb_teletext emTS contínuo**, valida índices únicos/limites existentes e conserva a sua identidade numa lista tipada auxiliar. A fonte continua a anunciar/mapear só vídeo e áudio; não promete entrega de teletexto. Qualquer outro tipo/codec extra permanece recusado. Protocolos, formatos, limites, DNS, autenticação, origens e motores ficam iguais.

Regressão operacional acrescentada: TS sintético com PMT/descriptor teletexto e um PES, reconhecido como3tracks pelo FFprobe local; a CI repetirá com FFprobe oficial e bridge real. O harness verifica AV separado do auxiliar, HEVC/AAC+teletexto e rejeição decodec desconhecido/tipo trocado/índice repetido/ausência de áudio. Exigir CI e descodificação realHEVC→H264/AAC no Jellyfin antes de instalar. As provas antigas de TV180,1s e filme/episódio continuam históricas; não certificam a reabertura agora falhada. Não alterar autenticação ou inventar causa401 para este404.

## Fecho por orçamento local reproduzido; isolamento dos cenários de CI — 28/11/2026

[r239 #46086662787](https://github.com/martaxi-boss/VPS/actions/runs/46086662787), evidência `9a69fb48c595266d907c9fa15254b6d014e3c913f86c60c4de68923497c51faf`: reprodução isolada com o backend04657f, SQLite descartável, dados/IO inteiramente sintéticos e **zero pedidos ao fornecedor**. Open200,88leituras206; a89.ª deu404, após429 na admissão interna, contadores[180,180] e registry0. Base temporária eliminada e os4serviços de produção preservados. Portanto um fecho deste tipo pode ser causado pelo limite local, sem recusa externa nem incompatibilidade de formato.

A CI completa04657f [#46085122305](https://github.com/martaxi-boss/Vivoapk/actions/runs/46085122305) falhou na negociação não reproduzida após os cenários de seek. As janelas menores aumentam as validações, e a bateria executava vários cenários independentes na mesma janela60s. Esta alteração **só de testes/documentação** inicia uma contabilização nova entre o par de seeks, cada tail seek e o grupo de negociação abandonada, sempre com registry vazio e exclusivamente na base PostgreSQL localhost/vivoapk_native_private_ci/vivoapk_fixture já protegida pelo fixture. Nunca limpa contadores de uma lease ativa ou da produção; todas as recusas, isolamento, seeks/frames/cache, TTL e abandono continuam obrigatórios. O diagnóstico global passa também a imprimir estadosHTTP e contagens numéricas no ponto de qualquer falha, sem chaves ou credenciais.

**Código de aplicação idêntico a04657f**: nenhuma alteração em backend/app ou no plugin. As provas reaisr235/r237 do filme/episódio continuam aplicáveis ao mesmo código; não repetir esses ensaios isolados sem alteração funcional. Não instalar enquanto o gate completo não passar e o bundle ordinário exato não for verificado. Produção mantém12b e TV real180,1s aprovada.

## Filme e episódio reais no mesmo candidato04657f — 28/11/2026

**Filme:** [r235 #46085318036](https://github.com/martaxi-boss/VPS/actions/runs/46085318036), evidência `ef9ea0a080b9ac0925449bc439bfd1e93f71b7a39f44a5acfd56074f6fadb832`:27s,7segmentos,504frames vídeo/984áudio H.264/AAC; PlaybackInfo27,11s e primeiro segmento33,78s, contra83,03s no candidato d584. **Episódio:** [r237 #46085786628](https://github.com/martaxi-boss/VPS/actions/runs/46085786628), evidência `6140e5398d70746343d047161296bbd2e4992c69eb753f243cad0d5744b72ccb`:26,8s,8segmentos,720vídeo/1034áudio; PlaybackInfo20,99s, primeiro segmento33,58s. Fontes MP4 realmente autorizadas e saída Jellyfin/FFmpeg nativa, sem motor alternativo.

Ambos os ensaios completos recusaram anónimos, observaram apenasHTTP200 noMega e zero falhas de leitura, preservaram produção12b/serviços/socket/namespace e terminaram com cacheTS0 e todos os processos, endpoints, ficheiros e credenciais temporários removidos. As janelas amostradas levaram no máximo2–2,5s. Os limites180/2400 por60s não mudaram. O teste de transporte [#46085122293](https://github.com/martaxi-boss/Vivoapk/actions/runs/46085122293) passou a fonte lenta seguida de fonte rápida, ficheiros completos/seek/isolamento/limpeza, com91leituras contra136 do bloco fixo512KiB.

**Limitações:** arranque finito ainda ronda34s; não chamar instantâneo nem certificar aplicações físicas por estes resultados. R237 observou, sem expor argumentos privados, que o FFmpeg nativo usa analyzeduration=200M/probesize=1G; o probe privado já usa5M/2MiB. Clientes físicos certificados continuam0, e a prova simultânea de contas distintas existente é sintética. Produção continua12b com TV real180,1s; **04657f5f06029a2e0efe717ed17efd50f1243d02 ainda não instalado**. A integração completa #46085122305 continua pendente; exigir sucesso, bundle exato, ensaio de rollback e verificação posterior à instalação. Não repetir o ensaio longoTV sem necessidade.

## Gate finito bloqueado e entrega limitada pela velocidade observada — 27/11/2026

O episódio real no candidato46a passou em [r232 #46070931520](https://github.com/martaxi-boss/VPS/actions/runs/46070931520), evidência `3d41e7fd6eeb372761afb1075c9984ee5ae869e8ad2700f1e47e0a7231deb072`:27,3s,8segmentos,720frames vídeo/1034áudio H.264/AAC, cacheTS0 apósStop e limpeza completa; arranque35,93s ePlaybackInfo21,7s. Produção12b preservada. A integração completa [#46070380530](https://github.com/martaxi-boss/Vivoapk/actions/runs/46070380530) **falhou**, sem gerar bundle ordinário autorizado: o gate regular-private-file encontrou uma única lease ao preparar dois seeks. Os gates anteriores de isolamento, descodificação de duas contas, reabertura, TV e recuperaçãoTS passaram. Não declarar esta versão pronta para instalar.

A janela fixa512KiB multiplica até8vezes as chamadas autenticadas numa fonte rápida. Cada janela executa duas validações frescas, e _authorize_mapping debita o orçamento de catálogo existente180/min. Isto é uma hipótese verificável para o fecho observado; os registos antigos não incluíam o contador necessário para a confirmar. Acrescentados diagnósticos exclusivamente numéricos de estadosHTTP/operações e contadores de admissão ao fixture, sem chaves, utilizadores, URLs ou credenciais.

A correção preserva **o primeiro bloco de cada respostaHTTP em512KiB**, permitindo depois blocos entre512KiB e o teto existente4MiB, calculados pela duração da leitura anterior com alvo1s. Fontes lentas mantêm blocos pequenos; fontes rápidas recuperam blocos grandes. Estado limitado à lease, sem cache de conteúdo, sem novos serviços, sem mudar autenticação, DNS, catálogo, limites de admissão ou validações antes/depois da leitura. TV inalterada. O fixture passa a atrasar o primeiro bloco1,1s e verifica a transição real de bloco pequeno para grande, ficheiros completos e seek. Exigir novamente gate completo e prova real do código alterado antes de qualquer instalação.

## Continuidade real de filme aprovada; correção do arranque em validação — 27/11/2026

[r224 #46069342160](https://github.com/martaxi-boss/VPS/actions/runs/46069342160), evidência `e31ef53abaca22200e56900e7c2b10c450aeaf03e211afc46874e14fa969f04d`: **filme real autorizado no candidato d584, nove segmentos nativos ao longo de28s, segmento novo aos25,83s;648 frames de vídeo e1265 de áudio descodificados**, H.264/AAC. Pedido anónimo recusado, cacheTS0 apósStop, sem falhas de leitura e quotaMega mínima54. Produção/socket/namespace preservados. O stdoutREA foi truncado antes dos campos finais de limpeza; r227 verifica expressamente a ausência dos temporários/processos anteriores e produz JSON compacto completo. Não inventar os campos ausentes emr224.

**Problema de arranque demonstrado:** primeiro segmento aos83,03s. Cada janela4MiB leva11,65–12,13s; ServeFileAsync valida-a por completo antes de enviar cabeçalhos e serializa operações com rotação de grant. Uma leitura já enviada termina mesmo que o leitorHTTP abandone para fazerseek, evitando perder um grant rodado. As leituras antecipadas e mudanças de posição acumulam esperas longas. Esta alteração reduz **só os blocos de entregaHTTP finita para512KiB**, mantendo o teto validado4MiB do backend, limites de tempo, política de autorização/renovação e TV intactos. O fixture existente compara ficheiros completos, seek, dois proprietários, descodificação e limpeza; passa a exigir também todos os pedidos de janela do adapter<=512KiB. A redução de latência ainda exige medição real, não é presumida.

[r225 #46069471138](https://github.com/martaxi-boss/VPS/actions/runs/46069471138) colocou os três ficheiros do bundle nativo d584 verificados na área de estágio, sem ativação. **Produção continua12b**. Não instalar automaticamente esta alteração de latência nem trocar por main; exigir CI e provas reais do candidato exato.

## Filme real já descodificado; continuidade em validação — 27/11/2026

O candidato **`d584f6b5d1b87d966f389b722af161489fc504ad`** passou a CI do plugin [#46065913786](https://github.com/martaxi-boss/Vivoapk/actions/runs/46065913786), do transporte/probe [#46065914064](https://github.com/martaxi-boss/Vivoapk/actions/runs/46065914064) e do servidor nativo completo [#46065913775](https://github.com/martaxi-boss/Vivoapk/actions/runs/46065913775). A regressão de cabeçalhos HTTP atrasados 9s passou. Plugin ordinário SHA256 `65570589875f9936e33c2278c2e1237222fe703d7d508a773f4d4c11f73e4bab`; manifesto `502b7aee5cdb86567bddca39342fe42d946b3f48e9695a8df18ad1bf4a5fc3c7`.

[r222 #46068520812](https://github.com/martaxi-boss/VPS/actions/runs/46068520812), evidência `a6179546bbe76afe1f4e07928dc1ec7031ac56757b79380341eb4ff953b01633`: **filme Mega autorizado MP4 analisado pelo probe nativo, PlaybackInfo e HLS HTTP200; 72 frames de vídeo e 139 de áudio realmente descodificados, H.264/AAC**. Pedido anónimo recusado, sem falhas de leitura/recusas do fornecedor, quota mínima observada 51; cache TS após Stop=0. Produção12b e serviços preservados; todos os processos, endpoints, ficheiros e credenciais temporários removidos.

**Não é ainda aprovação de continuidade de filme:** foi entregue um único segmento, após 71,99s de espera. O controlador iniciou o intervalo de25s antes desse pedido bloqueante, terminando a ronda após a primeira entrega. A revisão r223 exige registar a latência de arranque separadamente e medir25s a partir do primeiro segmento, com pelo menos5 segmentos distintos e imagem/som descodificados. R224 executa essa verificação sem alterar código da aplicação. A falha anterior r215 foi localizada no fixture: meta.json copiado como0444 impedia a escrita pelo Jellyfin; r219 removeu o órfão identificado, r221 recuperou a tarefa e r222 já arrancou com metadados0644 e stderr privado limitado.

Produção continua **12b**, com TV real180,1s aprovada. O candidato d584 ainda não foi instalado. Falta continuidade real de filme/episódio e ativação coordenada; clientes físicos certificados continuam0.

## Causa finita demonstrada e ajuste mínimo de probe — 27/11/2026

[r210 #46064925962](https://github.com/martaxi-boss/VPS/actions/runs/46064925962), evidência `d809347f4c49bb27900fd66c2a55c93ed17f3adbf09012abf4f0b7c779db155c`: filme autorizadoMP4/video-mp4/ISO-BMFF,1.082.177.364bytes; primeira janela4MiB **11,78s**. [r212 #46065513172](https://github.com/martaxi-boss/VPS/actions/runs/46065513172), evidência `5626a55206f92b6ea18b290dd41d475d4333a97b904a963bd59f8fe070bef48a`: episódio autorizadoMP4,747.748.821bytes; janela4MiB **8,4s**. AmbosHTTP206 sem recusa401/403; todas as credenciais/processos/ficheiros efémeros removidos e produção preservada. A amostra inicial512KiB não contém informação suficiente para determinar codecs deMP4 semfaststart; não inventar codecs ou alargar formatos por esse resultado.

O bridge só envia cabeçalhos após validar a janela completa; o probe privado tinha timeout8s, incompatível com ambas as leituras reais, apesar de o backend já limitar cada operação a30s. Esta alteração ajusta **apenas ficheiros finitos** para35s por leitura e75s totais, permitindo também seek ao final doMP4. TV mantém8s/20s, protocolos/URLcap/2MiB deprobesize/64MiB dealocação/64KiB deJSON/formatos/codecs validados inalterados. Autenticação, catálogo, DNS e motores existentes preservados. Produção continua12b com TV real180s aprovada; este novo candidato ainda não instalado.

Regressão significativa acrescentada: o FFprobe oficial analisaMP4 sintético servido por uma capacidade loopback com o primeiro cabeçalhoHTTP atrasado9s; a versão antiga falha aos8s. O teste usa apenasrunner descartável e não certifica conteúdo real. Próximos gates sãoCI do plugin/transporte/servidor e filme/episódio reais. Não repetir o ensaio longo deTV sem mudança relevante.

## TV real certificada no servidor de produção — 27/11/2026

[r205 #46039688080](https://github.com/martaxi-boss/VPS/actions/runs/46039688080), artefacto15220000682, evidência `cc84e3d764265cedda0b70e60ef055f8cc9e7b7cf5bbda3550f079cb2e631c3a`: **RTP1 real na produção12b,180,1s contínuos,63segmentosHLS, segmento novo aos177,8s;2175frames distintos de vídeo e4080de áudio descodificados peloFFmpeg instalado**. ContaMega autenticada, fonteMPEG-TS infinita H.264/AAC, guarda nativa permitida, pedido anónimo recusado e APIs/serviços/namespace/socket preservados. A duração atravessa o limiar nativo150s de renovação. O primeiroStop foi aceite; o finally voltou a tentar parar a sessão já encerrada e recebeu404, sem invalidar a reprodução aprovada. Não repetir este ensaio longo sem mudança relevante.

**Limite da prova de cache:** o controlador não identificou inequivocamente o processo/ficheiros próprios, pelo que não mede limpeza progressiva em produção. A configuração nativa continuatrue/20s, instalada e verificada emr192/r201; a prova real isoladar180 mediu cache0 apósStop. Não misturar estas três afirmações. Clientes físicos certificados continuam0; nenhuma das seis plataformas deve ser declarada certificada por este ensaio do servidor.

O candidato finito **11a4ad7ba9d7d91f7fb7db5143f367bfc6a15cd5** passou backend #46038515252, transporte #46038515174 e integração nativa completa #46038515336. Continua separado da produção12b: falta prova real de filme/episódio e instalação coordenada. Está a prosseguir a validação real com a linha existente; nenhuma credencial ouURL privada é publicada.

## Produção atualizada: release nativa12b instalada — 27/11/2026

[r201 #46038651606](https://github.com/martaxi-boss/VPS/actions/runs/46038651606), artefacto15219391946, evidência `b00021ed849dbaf4d8723be36fe92c0d4cfd83c75a17d9d8ccbc697cb229304b`: **transaction_result=committed, production_activation=true**. Produção passou de r100 para o candidato validado **`12b8c5ba6f4c64462adbb79d2f27501ade42de3d`**, não main. Plugin ordinário instalado SHA256 `78c0aa91021059e18c7495019d95f8a07fa140ff24af11f2124f2c8e24c3a065`; três DLL nativas e FFmpeg mantêm os hashes aprovados. SeleçãoTS+playlist oficial+continuações emitidas+HTTP autorizado explicitamente ativadas; reutilização privada de detalhesMega≤5s, autorizaçãoXtream atual preservada.

Postflight real verificou código/cwd e DLL carregada, identidade/permissões estáveis do administrador, chaves privadas e metadados do plugin, proteções/systemd, UDS/APIs, ausência de exposição privada peloNginx, FFmpeg e política de cachetrue/20s. Backend/Jellyfin reiniciados; Nginx/PostgreSQL preservados. Backup/journal privados `/srv/projects/Vivoapk/backups/native-upgrade-20261127/12b8c5ba6f4c64462adbb79d2f27501ade42de3d`; recuperação exata previamente ensaiada em r199 (9 testes da transação naVPS), sem rollback necessário na instalação. Cofre, monitorr168, cacher192, PINK e backups preservados.

**Ainda não certificar reprodução em produção pelo simples arranque**: está em execução r203, teste realRTP1 de180s para atravessar o limiar de renovação150s, descodificar saída e observar a cache própria. Prova real anterior r180 foi em instância isolada67,1s. Clientes físicos certificados=0.

Correção finita de302 pertence ao candidato separado **`11a4ad7ba9d7d91f7fb7db5143f367bfc6a15cd5`**, ainda não instalado. Backend/Ruff #46038515252 aprovados; integração completa #46038515336 em curso. Filmes/séries reais continuam pendentes. Não confundir a releaseTV instalada com esse candidato finito nem substituir produção por main.

## Continuação autorizada de ficheiros: correção candidata demonstrada — 27/11/2026

[r194 #46036921412](https://github.com/martaxi-boss/VPS/actions/runs/46036921412), evidência `07091d4e4c18162d13c57fef900518245a66e374ed5a875f83ce85601984752f`: filme admitido no catálogo/guarda nativa; `file/open` recebeu **HTTP302** e o leitor antigo recusou `Unexpected media response status`, originando503 privado/404 nativo antes deFFprobe. Zero401/403; não confundir com recusa de autorização.

Este candidato reutiliza o validador existente `provider_redirect_url` também no leitor finito: opção explícita `PRIVATE_MEDIA_FOLLOW_PROVIDER_REDIRECTS`, desligada por defeito, máximo2 saltos emitidos, orçamento15s para a cadeia, DNS/IP públicos fixados em cada salto, ligação anterior fechada antes da seguinte. Sem cookies/Authorization/Referer; apenas headers fixos do produto e Range/If-Match criados pelo servidor. Mantém validação exata206/Content-Range/tamanho/ETag/MIME e limites de bytes/prazo.401/403 e fontes não autorizadas continuam terminais; nenhum motor/leitor/serviço adicional. O comportamento sem opção mantém o pedido único original. A opção finita limita-se a VOD/séries e não altera a entradaTS.

**15 testes locais do transporte e Ruff passaram**: filme/episódio, intervalo/ETag, cadeia/loop/limite/prazo, IP privado, URL inválida/ambígua, HTTP explícito e proibição de downgrade,401/403 sem continuação e Range ignorado sem ler ficheiro inteiro. CI de backend/integração nativa do novo candidato ainda por executar. Ainda não há filme ou episódio real descodificado; próximo piloto irá observar a resposta final autorizada.

ReleaseTV `12b8c5ba6f4c64462adbb79d2f27501ade42de3d` tem integração completa #46033689580, backend #46033689558 e transporte #46033689602 aprovados, artefacto15217156487 SHA256 `2a5800a23b8a903eb8662f30fe561878f9a4524eb0949a5c86ba436fb3ccb71a`; manifesto `8e1e5ff2dd77d4b48bd5b4cb4bcd728d3de935c5947ebdeaf10be5f3c83614df`. Foi preparada na VPS e o ensaio de rollback com nove payloads exatos passou em r199; instalação/validação reais em produção ainda pendentes. Não substituir esta release por main nem tratar a correção finita ainda candidata como instalada.

## Limpeza progressiva nativa instalada em produção — 27/11/2026

[r187 #46035620223](https://github.com/martaxi-boss/VPS/actions/runs/46035620223) demonstrou uma diferença de configuração: `EnableSegmentDeletion=false`, `SegmentKeepSeconds=720` em produção, apesar de a configuração20s ter passado em laboratório. Zero FFmpeg/FFprobe ativos,32,11GiB livres e todas as chaves permanentes corretas.

[r192 #46036590388](https://github.com/martaxi-boss/VPS/actions/runs/46036590388), artefacto15216971600, evidência `b40f2f0dd099b24f52ac992a6cee4ab6c13b50c7bdadd9a4fc6eace6bc8141ba`: **transação committed**. Alterou apenas os dois campos de `jellyfin-server/config/encoding.xml`: limpeza=true, retenção20s; throttling=false e caminhoFFmpeg preservados. Backup privado `/srv/projects/Vivoapk/backups/native-cache-cleaner-20261127-r192`, originais/metadados e journal guardados. Seis testes locais da transação passaram, incluindo falha pós-arranque com reposição exata e preservação de edição alheia. Reiniciou apenas `jellyfin-pink.service`; backend/Nginx/PostgreSQL inalterados e proteções do serviço preservadas. **Nenhum código candidato instalado**: aplicação continua em r100, agora com reparações de monitor r168 e configuração de cache r192.

Filme: r186 confirmou categoria6226 itens devolvida pelo fornecedor em0,74s; importação inicial nativa de três itens visíveis levou59,77s. Os timeouts45s dos pilotos anteriores foram insuficientes para esse arranque frio. `PlaybackInfo` passou a guarda, mas `file/open` devolveu503, antes deFFprobe. O estadoHTTP original do ficheiro ainda está em investigação; não é prova de recusa401 nem de codec incompatível. R191 falhou só na instrumentação temporária, corrigida antes do próximo ensaio. Não reconstruir catálogo/autenticação/DNS por este resultado. RTP1 real contínuo r180 permanece aprovado.

## Reprodução real contínua aprovada em instância isolada — 27/11/2026

[r180 #46033551731](https://github.com/martaxi-boss/VPS/actions/runs/46033551731), artefacto `15216430128`, evidência `a4d4349ee2b2c20f35ecb3b95c58a9925f6f191d9c56de97b0d33354d65f6348`: RTP1 autorizado através de autenticação/catálogo/PlaybackInfo e saída HLS do Jellyfin 12.4; **67,1 s contínuos, 27 segmentos, segmento novo aos 65,07 s; 1650 frames de vídeo e 3095 de áudio descodificados; cache TS=0 após Stop; pedido anónimo recusado**. Origem MPEG-TS infinita H.264/AAC, convertida pelo motor nativo existente. Sem nova APK/leitor/serviço.

A falha de continuidade anterior ficou demonstrada em r178: API Mega HTTP429 com limite60/min e Retry-After28, causada pela repetição de consultas aos detalhes da subscrição. A correção limita a reutilização desses detalhes a **5 s em RAM, por subscrição/contexto**, mantendo verificações Xtream atuais, identidade/DNS/password/expiração e recusa sem dados obsoletos. Respeita Retry-After e não altera autenticação, catálogo ou seleção de DNS públicos.

O piloto usou backend `39f5cbffa2b890916663b5f0411fe8e92e85ec56` e plugin ordinário1e previamente verificado, com código C# idêntico, em namespace temporário privado; todo o resolver apontou ao backend candidato dentro desse namespace. É composição de teste, **não release instalada**. O código de aplicação é igual ao candidato `12b8c5ba6f4c64462adbb79d2f27501ade42de3d`; diferenças posteriores são formatação de testes/documentação. stdout normalizado da evidência r180 foi truncado a8190bytes após os campos explícitos de sucesso: não tratar esse registo como prova completa de todos os campos finais de limpeza. Próximos ensaios usam resumos compactos completos.

Produção continua em r100 `0994990c024b159eebd44528041746f557596d27`, com a reparação privada de monitor r168 preservada. CI backend do candidato12b passou (#46033689558); integração nativa completa ainda em curso. Pendentes: filme/episódio reais, artefacto exato aprovado, ensaio de rollback e instalação coordenada, validação real em produção e aplicações físicas. **Zero plataformas físicas certificadas**. PINK, backups, chaves permanentes e serviço `jellyfin-pink.service` preservados.

## Quota Mega demonstrada e correção privada candidata — 27/11/2026

**Prova real da saída nativa:** [r176 #46028807136](https://github.com/martaxi-boss/VPS/actions/runs/46028807136), evidência SHA-256 `033543dd0eed21d2d5829eaaa0d34cb985aafc8eb77f86819a09b97a68d1d895`: 16 segmentos HLS do Jellyfin entregues e amostra efetivamente descodificada com **122 frames vídeo e 235 áudio**. Não confundir esse PASS de saída real com continuidade: a transmissão terminou ao fim de~32s por UNAVAILABLE.

**Causa precisa [r178 #46029462824](https://github.com/martaxi-boss/VPS/actions/runs/46029462824):** artefacto 15213432862 íntegro, evidência SHA-256 `ec10c580df72148a26b825c9c345a8c851e977d41747a83e6d8eb6b7d46a796e`. A API Mega devolveu `X-RateLimit-Limit:60`, remaining51→0, depois **HTTP429 / Retry-After28**. As verificações repetidas nos pedidos HLS e janelas privadas consumiam a quota; `_authorize_mapping` traduzia essa falha em UNAVAILABLE e retirava o leitor. Não é o limite local180/2400 nem recusa401/403 de media. A resposta429 foi respeitada e a sessão terminou, sem alternativa/repetição.

Correção candidata no mesmo backend: detalhes Mega bem-sucedidos partilhados APENAS entre as verificações privadas, por no máximo5s e até à validade conhecida; estado Xtream, identidade, origem/credenciais, formatos e expiração continuam verificados pelos mecanismos existentes. Login, catálogo público e seleção de DNS não foram reconstruídos. Cache RAM limitada a64 subscrições, cópias isoladas, uma consulta concorrente por ID, sem persistir media/segredos nem reutilizar sucesso expirado após erro. Falhas explícitas não são cacheadas como sucesso; uma conta recusada não invalida outras. Retry-After numérico/data é preservado e a pausa suprime novas consultas privadas até ao prazo. A tarefa de limpeza já existente limpa também estes detalhes e o shutdown elimina-os; sem novo serviço ou motor.

Quinze testes locais passaram: quota60 com duas identidades, concorrência, isolamento, validade/expiração, ausência de fallback após erro, Retry-After e recusa de identidade. Os testes de API mantêm a verificação Xtream imediata e os fixtures agora rejeitam passwords antigas como um fornecedor real. CI completa e ensaio real da correção ainda PENDENTES. Para testar o backend candidato inteiro sem tocar na produção, o piloto usará namespace temporário de montagem privado, com o socket do candidato associado ao caminho fixo do resolver apenas nesse namespace; inode/socket/PIDs da produção terão de permanecer inalterados. Não remover chave permanente do monitor/cofre/backups. Produção de código r100 com correção de configuração r168 mantida.


## Continuidade real: 15 segmentos entregues, encerramento por UNAVAILABLE — 27/11/2026

[r174 #45981545439](https://github.com/martaxi-boss/VPS/actions/runs/45981545439), artefacto 15189652510 íntegro, evidência SHA-256 `e6e595bae8212fe43809a72ea9ecd4e25f68dce4b38b658e5d1abf673fbe840a`: fonte/plugin1e, Jellyfin12.4.0; auth/catálogo/PlaybackInfo/master aprovados; fonte mpegts infinita sem duração, H264768x432 e AAC estéreo48k; **15 segmentos HLS nativos reais entregues**. A continuidade falhou por volta de34s da playlist: callback de autorização devolveu **UNAVAILABLE** (checks anteriores ACTIVE) e o leitor fechou antes de outra leitura. GrantTTL300s, sem media401/403 e sem erro de descodificador demonstrado. Os segmentos desse ensaio não chegaram ao passo final de contagem de frames; não declarar reprodução completa nem imagem/som da SAÍDA certificados com base apenas nesta entrega.

Os dois 302→200 upstream, os vários ts-read200 e os tempos de checks ficaram registados. R172 tinha aprovado master200 após corrigir mistura de credencial na query e nos cabeçalhos do ensaio, conforme helper já aprovado; sem enfraquecer a proteção. Investigar a origem exata de UNAVAILABLE em `_authorize_mapping`: limite local HTTP429/503 ou indisponibilidade da metadata do fornecedor, com números de budgets e classificação tipada/estática, sem novas chamadas adicionais nem ignorar recusas. Não alterar autenticação, DNS ou codec por hipótese. Produção de código continua r100; correção permanente do monitor r168 preservada. Novo ensaio r176 é diagnóstico do mesmo percurso e contará frames da saída assim que existirem segmentos, preservando falha de continuidade se reaparecer.



## Confirmação de subscrição ligada em produção — 27/11/2026

[r164 #45978782285](https://github.com/martaxi-boss/VPS/actions/runs/45978782285) comprovou flags/ambiente/permissões/provider corretos, mas ausência da chave do monitor. [r166 #45979280996](https://github.com/martaxi-boss/VPS/actions/runs/45979280996) confirmou que também faltava no ambiente efetivo do backend e no cofre base. `NativePlaybackAuthorization` exige essa confirmação e recusava antes de chegar ao transporte de media. O erro de paths do piloto era outra lacuna, já corrigida; não explica sozinho todos os 404.

**Correção aplicada e validada [r168 #45979921026](https://github.com/martaxi-boss/VPS/actions/runs/45979921026):** artefacto 15187889960 íntegro, evidência SHA-256 `bb04770dd508afd7a72795eafb955f5458ba501993e66215d3ad9676ae15d485`. Nova chave interna independente, gerada e guardada exclusivamente na VPS: `ENTITLEMENT_MONITOR_KEY` em `/root/project-secrets/VIVOAPK/native-media.env`, ficheiro `/srv/projects/Vivoapk/run/entitlement-monitor.key` owner jellyfinpink/0400. Não publicar os valores. Chave de media existente e credenciais do fornecedor/clientes preservadas. Cofre/runtime coincidem, Jellyfin lê a chave e www-data é recusado; pedido sem chave/errada403; **subscrição da linha real200 ACTIVE**. Cinco testes reais do helper de transação/rollback passaram antes da execução. Backup privado e journal committed em `/srv/projects/Vivoapk/backups/monitor-bootstrap-20261127-r168`. Preservar estes ficheiros permanentes, sobretudo durante higiene/ensaios. Reiniciado apenas vivoapk-backend.service; código continua r100, PIDs de Jellyfin/nginx/postgresql inalterados. Ainda não houve ativação do candidato1e nem saída real Jellyfin certificada. Próximo gate: repetir piloto nativo exato com esta confirmação ativa.



## Diagnóstico do 404 do piloto — configuração de teste — 27/11/2026

[r160 #45977970265](https://github.com/martaxi-boss/VPS/actions/runs/45977970265), artefacto 15187642733 íntegro, evidência SHA-256 `85476be57aa7e8fc2aedbef2191e149ae4942f26c9dc80ad3c8fbfd1539a32b8`: login e catálogo reais aprovados, PlaybackInfo404, nenhuma rota privada observada. A leitura de `NativePrivatePlaybackMode.TryHostPaths` demonstrou a causa na configuração do ensaio: socket e chave têm de ficar DIRETAMENTE em `/srv/projects/Vivoapk/run`, com sufixos `.sock` e `.key`; o piloto fornecia subpastas e chave sem sufixo, deixando Active=false antes de abrir a fonte. Não é evidência de recusa do fornecedor nem incompatibilidade de codecs. A revisão r161 exige cumprir a proteção existente, sem a enfraquecer. Novo ensaio r162 usa nomes efémeros únicos no diretório permitido, chave exclusiva owner0400 e socket0660, remoção final exata, namespace próprio só de loopback e backend na rede/IP habitual. Código executável1e e produção r100 mantidos; resultado integrado ainda pendente.



## Piloto Jellyfin real — falha localizada em PlaybackInfo — 27/11/2026

[r158 #45977288532](https://github.com/martaxi-boss/VPS/actions/runs/45977288532), artefacto 15188071182 íntegro, evidência SHA-256 `04ffc750be191256758b09158ba32fbb5285cb62581068d27a6ad510d3a55e3b`: Jellyfin temporário 12.4.0 real pronto, autenticação Mega real aprovada e RTP1 autorizado presente no catálogo nativo; **PlaybackInfo respondeu 404**, antes de saída HLS entregue. Source/plugin exatos 1e. Não certificar reprodução integrada. Produção/PIDs preservados, processos temporários e chaves/media removidos. A fonte real descodificada em r143 continua válida; a causa deste 404 interno é agora investigada com estados das rotas privadas, respostas upstream e codecs tipados, sem imprimir URLs, credenciais ou corpos. Não atribuir o 404 ao fornecedor antes de localizar a etapa. Os ensaios anteriores r148/r151/r154/r156 eram falhas de preparação do piloto, não de reprodução: PATH, conflito de listeners e readiness prematura sobre HTTP200 sem JSON. O piloto usa namespace temporário só de loopback; backend mantém o percurso/IP normal para o fornecedor.



## RTP1 real aceite e descodificada — 27/11/2026

**CI exata do candidato 1e aprovada:** [integração #45972964003](https://github.com/martaxi-boss/Vivoapk/actions/runs/45972964003), dez gates PASS e COMBINED_LAB_GATE_EXIT=0; [backend #45972964122](https://github.com/martaxi-boss/Vivoapk/actions/runs/45972964122) e [loopback #45972964061](https://github.com/martaxi-boss/Vivoapk/actions/runs/45972964061) PASS. Artefacto normal 15186703397, ZIP SHA-256 `775fa3f128568d983c8bcaac9369b9d97b0867b3572643206be0d17455eddd5b`; plugin normal `c6ddfa1cdb44ee2d4608db8367fdca8ef6e2a5963ea4d9efa75ff88c50f3c27f`; manifest fonte/backend=1e, activation_allowed=false. Validada integridade e hashes dos componentes. Os três DLLs upstream já coincidem com os instalados. O plugin exato é preparado para o piloto real seguinte; não ativado. R148/r151 falharam no arranque isolado antes de media (PATH e conflito de listener), limparam processos/chaves/media e preservaram produção; não são testes de transmissão aprovados. O próximo piloto usa namespace próprio só de loopback, mantendo o backend na mesma rede/IP da VPS.



**Fonte real + FFmpeg nativo aprovados:** [r143 #45973269421](https://github.com/martaxi-boss/VPS/actions/runs/45973269421), artefacto 15186525542, evidência SHA-256 `7acf2b58f03c29de61afb60c4b65fdb53002142d3ddc21636b73f30af70546d0`. Candidato `1e7424cdb257dbf0fe6d9d0f0dd8c26e4f77dbe5`; conta ativa, canal RTP1 autorizado e endereço emitido pela playlist; identificação verdadeira Vivoapk/1.0; fluxo 302→200 no probe e 302→200 na reprodução sequencial. Probe de 385024 bytes, amostra de reprodução de 3762444 bytes apenas em memória, **635 frames de vídeo e 1188 de áudio efetivamente descodificados pelo Jellyfin FFmpeg 8.1.3-2**. source_decode_pass=true; serviços inalterados; sem gravação de media nem emissão de segredos. A revisão r144 está limitada a esta prova.

As duas lacunas de transporte identificadas eram a omissão do User-Agent e o bloqueio de redirects emitidos pela origem. Não foi necessário imitar o PINK/Chrome, trocar DNS/IP/credenciais/túnel ou ultrapassar 401/403. A resposta atual aceite elimina o anterior bloqueio desta fonte nas condições testadas; não demonstra a causa única de todas as recusas históricas.

**Ainda falta** provar a saída real via PlaybackInfo/canal/FFprobe/FFmpeg do Jellyfin e o consumo do HLS nativo; continuidade e concorrência reais; filmes/séries e aplicações físicas. Não confundir a descodificação direta da entrada com reprodução no cliente Jellyfin. Produção r100 preservada enquanto se prepara a validação integrada e a atualização coordenada. Continuar pelo motor existente; não voltar à autenticação, catálogo ou seleção de DNS.


## Redirecionamento do fornecedor observado — 27/11/2026

No [ensaio r141 #45972113080](https://github.com/martaxi-boss/VPS/actions/runs/45972113080), o pedido identificado com o produto verdadeiro Vivoapk/1.0 e o locator RTP1 emitido pela playlist recebeu **302**, em vez da recusa 401 histórica. Artefacto 15185837566 íntegro, evidência SHA-256 `cf35a786b08c8d7910446229c81543562bd0c3eec154ed6c3a394ed71f89a1e0`; active_identity_and_ts_advertised e truthful_media_client_identification_verified=true, sem media descodificada, sem ativação e serviços preservados. Isto não demonstra a causa única dos 401 anteriores; demonstra que existe agora um encaminhamento a processar.

Outra diferença comprovada face ao Media3 do PINK: o adaptador privado rejeita todos os redirects, incluindo este 302 normal emitido pela fonte. O corpo ainda não chegou a FFprobe/FFmpeg; a reprodução real não está certificada. Não encerrar o diagnóstico como dependência exclusiva do fornecedor enquanto esta etapa nativa do transporte ainda falta.

Correção candidata no leitor TS existente, por flag privada de servidor `private_media_follow_provider_redirects`, desligada por defeito e dependente da admissão TS por playlist oficial. Segue no máximo dois encaminhamentos emitidos pela própria origem autorizada; valida protocolo/URI, resolve e fixa IP público por salto, rejeita redes privadas/loopback/userinfo/ciclos/downgrade TLS, fecha a ligação anterior antes da próxima. Não reencaminha cookies, Referer ou cabeçalhos de autenticação. A identificação verdadeira mantém-se fixa. Qualquer 401/403 termina a sessão sem repetição nem fallback. Continua a fornecer apenas TS privado ao Jellyfin/FFmpeg nativo, sem outro motor ou serviço.

Testes novos cobrem os limites de confiança e a política explícita; CI e ensaio real desta nova etapa ainda PENDENTES. A produção r100 não foi alterada. As dez aprovações sintéticas de b2fdd911 e o backend/loopback aprovados de 12c7860c não certificam automaticamente esta nova revisão.


## Identificação HTTP do leitor alinhada — 27/11/2026

A comparação exata confirmou outra diferença ainda não corrigida: o teste Media3 do PINK fornecia User-Agent, enquanto os três leitores privados de media do VivoAPK (ficheiro, HLS e TS) só enviavam Accept/Accept-Encoding. A autenticação, catálogo e descoberta de playlist já se identificavam como Vivoapk/1.0. As provas 401 de 26/11 localizam a resposta da origem mas não excluem esta lacuna do pedido HTTP; não demonstram, por si, a causa interna ou impossibilidade do Jellyfin.

Correção candidata limitada ao cabeçalho omitido: os leitores passam a enviar a identificação verdadeira e fixa `Vivoapk/1.0`, igual à usada no catálogo. Não copiam o User-Agent Chrome do ensaio histórico, não aceitam cabeçalhos do cliente e não inventam Referer/Cookie/Authorization. Sem mudar conta, credenciais, DNS, origem, formato, rota, IP ou túnel. O tratamento terminal de 401/403 e a ausência de fallback permanecem. Referência técnica: [RFC 9110 §10.1.5](https://www.rfc-editor.org/rfc/rfc9110.html#name-user-agent), que recomenda identificar o agente e desencoraja usar tokens de outros produtos.

Acrescentados testes que inspecionam os pedidos reais enviados aos fixtures nos três leitores, incluindo probe/playback TS e manifesto/segmento HLS. A alteração ainda tem de passar CI e validação real; NÃO atribuir o 401 a esta diferença antes de haver prova. A versão b2fdd911 mantém as dez aprovações sintéticas históricas; elas não passam automaticamente a esta nova revisão. Produção r100 preservada, nenhuma instalação/ativação realizada. Não reconstruir login, catálogo ou DNS.


## Histórico de 26/11 — fonte corrigida, recusa então observada

Candidato executável `b2fdd911bdf549d7cca89fb7fbbebe3f64b2ff27`, no ramo existente. Produção preservada em `0994990c024b159eebd44528041746f557596d27`; não promover main nem instalar este candidato enquanto o acesso real continuar recusado.

A investigação adicional demonstrou uma diferença de fonte: a playlist oficial get.php autenticada anuncia o RTP1 num caminho sem /live/ nem extensão. r127 confirmou mesmas credenciais/asset, esquema, hostname e porta efetiva; a diferença da origem bruta era a porta predefinida explícita. direct_source do catálogo vazio. [Metadata r127 #45883974840](https://github.com/martaxi-boss/VPS/actions/runs/45883974840), evidência SHA-256 `a87d857e2b61b58e1f531a8be7a5f17b4cc6fc9b2b153f423e41dbd467ce5b4d`.

**Correção realizada:** modo de servidor `private_live_use_provider_playlist`, desligado por defeito e condicionado à entrada TS privada. Obtém a URL emitida pelo fornecedor ANTES de abrir media; exige mesma origem efetiva, credenciais e asset já autorizados. URL/credenciais ficam em memória secreta do backend; seleção de DNS e revalidação das leases preservadas. Não tenta caminhos adivinhados nem faz fallback após recusa. Mantém FFprobe/FFmpeg nativos. Admissão UDS com prazo de 90 s, mantendo 30 s nas operações de media, porque a metadata demorou 24–26 s a responder.

**Ensaio real da fonte emitida pelo fornecedor:** [r133 #45907668781](https://github.com/martaxi-boss/VPS/actions/runs/45907668781), artefacto 15159020653, ZIP exterior/interior CRC OK, report.status=completed; evidência SHA-256 `0fa7d8cdf34ce39cc14211309bbc8401f6629fbb4234ffa76943172d4bf28f7a`. Conta ativa/TS anunciado, RTP1 autorizado e provider_advertised_locator_selected_before_media=true. Uma resposta upstream **401**, antes do corpo. Sessão terminada, sem alternativa/repetição. source_decode_pass=false, physical_clients_certified=0, production_activation=false, production_unchanged=true, secrets_emitted=false, media_saved=false. R131 falhou na instrumentação sem relatório seguro; NÃO é teste de fornecedor aprovado nem recusado. R133 usa chave independente efémera apenas em memória para a configuração do teste isolado; nenhum segredo de produção foi alterado.

[Backend #45907247248](https://github.com/martaxi-boss/Vivoapk/actions/runs/45907247248), [plugin #45907247244](https://github.com/martaxi-boss/Vivoapk/actions/runs/45907247244) e [transporte privado #45907247270](https://github.com/martaxi-boss/Vivoapk/actions/runs/45907247270): SUCCESS. **[Integração completa #45907247240](https://github.com/martaxi-boss/Vivoapk/actions/runs/45907247240): SUCCESS, dez gates PASS, COMBINED_LAB_GATE_EXIT=0.** Sete gates usam a DLL normal, três usam uma build separada exclusivamente sintética. Artefactos íntegros: candidato 15159207523 (ZIP SHA-256 `0897e7e5c51f890b1b9fadab4d2fc0322b62f091313d420c3494ff3383b8dbe9`) e diagnósticos 15158967943 (`736a91749d3f06ca2ffc6927deae7af6550cb4589bd555ad5996544d71ab5d13`). DLL normal `3b8520d02c9a5f4a28a95b0501474a9d5fbcc738007c83c9ac490ac010fab05e`, manifest.source/backend=b2fdd911 e activation_allowed=false. No gate TS: 42,25 s simultâneos; abandono limpo após 81,39 s sem alterar o segundo processo, que serviu mais 27 segmentos; recuperação e limpeza final PASS. Estes resultados são sintéticos e não mudam os 401 reais. O fecho acrescenta apenas documentação e cobertura do novo módulo provider_live nos triggers de CI, sem mudar código executável nem repetir estes testes.

A diferença de seleção de fonte era real e foi corrigida, mas não resolveu a recusa. Está demonstrado que a URL exata emitida pelo fornecedor também devolveu 401 nesta ligação. A origem HTTP da recusa está localizada; o motivo interno (condições de rede/IP/cliente/linha ou outra política) continua desconhecido. Não atribuir a causa a codecs, HLS/TS ou credenciais erradas sem evidência. Não realizar mais tentativas de media por outras identidades, rotas, DNS ou túneis. Para desbloquear, é necessária informação oficial sobre as condições em que o fornecedor permite reproduzir esta fonte da linha a partir da VPS. Nenhuma mensagem foi enviada ao fornecedor.

**Condições expostas pela API:** [r136 #45908140355](https://github.com/martaxi-boss/VPS/actions/runs/45908140355), artefacto 15159096137, CRCs OK, evidência SHA-256 `d03a271352cf23907ab4db26781cf1a023202799e76afedbb278e0463ef5489a`: conta ativa, 0/2 ligações; nem a resposta Mega nem user_info Xtream expuseram os campos de condições consultados (allowed_ips/allowed_ua/allowed_user_agents/ip_restriction/geoip_lock/is_restreamer). Zero pedidos de media e serviços preservados. A ausência desses campos não demonstra ausência de restrições e não revela o motivo interno do 401.

**Segundo canal independente:** [r137 RTP2 #45908804242](https://github.com/martaxi-boss/VPS/actions/runs/45908804242), artefacto 15158962269, CRCs OK, evidência SHA-256 `42f0e28db771f4d373b0ff8b43fa54e1adf90be98924e8b2a4381e31ad63a1bb`. Mesmo candidato, identidade/origem existentes, item RTP2 autorizado e URL exata da própria playlist selecionada antes da media: primeira resposta 401, sem corpo/descodificação. Não houve repetição de RTP1, alteração de origem/identidade ou fallback. Serviços preservados e zero clientes físicos certificados. Duas recusas independentes não demonstram uma recusa de todo o catálogo; filmes/séries reais continuam sem ensaio certificado.

TV/VOD/séries reais, continuidade/concorrência/revogação reais e Android/Android TV/iOS/Windows/Samsung/LG continuam por certificar. Não remover PINK/backups e nunca desinstalar jellyfin-pink.service. Os registos seguintes são históricos; este estado mais recente prevalece.


## Fonte anunciada pelo fornecedor identificada — 26/11/2026

Nova investigação r122–r128 pelo Ferrari/REA/Ruflo. A playlist oficial get.php, autenticada na origem já atribuída à linha, respondeu 200 e anunciou o RTP1 autorizado num caminho sem /live/ nem extensão. A comparação refinada r127 confirmou mesmas credenciais/asset, esquema, hostname e porta efetiva: a diferença na origem bruta era apenas a porta predefinida explícita. direct_source do catálogo estava vazio. Nenhuma transmissão foi aberta nesta investigação. Evidência SHA-256 `a87d857e2b61b58e1f531a8be7a5f17b4cc6fc9b2b153f423e41dbd467ce5b4d`, [run #45883974840](https://github.com/martaxi-boss/VPS/actions/runs/45883974840). Primeira consulta da playlist excedeu 12 s; repetição limitada recebeu metadados em 24–26 s.

Isto demonstra uma incompatibilidade de seleção da fonte, mas ainda não prova a causa interna dos 401 nem reprodução. A anterior afirmação de que qualquer avanço dependia já exclusivamente do fornecedor foi prematura.

Candidato acrescenta, por configuração exclusiva de servidor e desligada por defeito, seleção do locator TS fornecido pela playlist oficial ANTES da admissão de media. Só admite a mesma origem efetiva, credenciais e asset já autorizados; guarda a URL exclusivamente em memória secreta do backend, sem seguir entradas durante a descoberta. Não inventa nem tenta caminhos legacy como fallback, não troca DNS/UA/túnel, não segue redirects. Os 401/403 continuam terminais. Login/catálogo/DNS/leases e FFmpeg nativo são preservados. Prazo UDS alargado apenas na admissão, para comportar a latência medida da metadata.

Validação sintática e contrato offline mínimo PASS; testes completos e ensaio real desta fonte anunciada ainda PENDENTES. Produção r100 permanece inalterada; não declarar reprodução/plataformas certificadas nem remover PINK/backups.


## Estado confirmado — entrada TS nativa e recusa real — 26/11/2026 18:06 UTC

Produção preservada em `0994990c024b159eebd44528041746f557596d27` (r100). Código candidato executável: `8df4bf687a6dfcd3f66612da304691f312427a88`, ramo `vivoapk/authorized-http-media-20261126`. Não instalado em produção.

### Correção realizada

Entrada MPEG-TS contínua acrescentada ao adaptador privado já existente, sem novo leitor/serviço e sem reconstruir autenticação, catálogo ou seleção de DNS. Configuração explícita no servidor; formato autorizado antes da ligação; amostra limitada e sequencial para FFprobe, seguida de ligação persistente para FFmpeg nativo; memória limitada, isolamento/grants/revalidação existentes. Sem fallback/repetição após 401/403. O default continua HLS. Corrigidos dois defeitos demonstrados no transporte TS: tentativa de modificar Content-Type após início da resposta e disputa na reabertura do leitor. Nenhuma dependência global instalada.

### Validação e limites

- [Backend #45870214552](https://github.com/martaxi-boss/Vivoapk/actions/runs/45870214552): PASS. [Build corrigido #45872376647](https://github.com/martaxi-boss/Vivoapk/actions/runs/45872376647) e [loopback HLS/file #45872376659](https://github.com/martaxi-boss/Vivoapk/actions/runs/45872376659): PASS.
- [Integração #45870214664](https://github.com/martaxi-boss/Vivoapk/actions/runs/45870214664): seis gates anteriores PASS; gate TS inicialmente bloqueado pela colisão de pasta temporária. Após separar a pasta, [#45871824760](https://github.com/martaxi-boss/Vivoapk/actions/runs/45871824760) expôs a escrita tardia do header. Ambas as falhas foram corrigidas.
- **[Integração TS corrigida #45872376651](https://github.com/martaxi-boss/Vivoapk/actions/runs/45872376651): SUCCESS**, ISOLATED_TS_GATE_EXIT=0. Fontes sintéticas MPEG2/MP2, duas tarefas FFmpeg nativas; 42,4 s em simultâneo, 57/45 s de media, caches separadas. Abandono sem Stop: primeira tarefa/cache/lease desapareceram após 82,25 s enquanto a segunda manteve processo e serviu mais 28 segmentos. Restart do encoder, reabertura após abandono/Stop, negação das rotas antigas e limpeza final PASS. Artefacto 15143239331 com CRC verificado, SHA-256 `43f286be0ea985ccc655d401c0cfce0286a6f8bca86aa30a15f178a5f5056235`. Plugin SHA-256 `467710371335bf97146c34b5651f681a114032ef250de50f24ff8a42a5511953`. Estes são resultados de laboratório; não certificam capacidade VPS, media real ou dispositivos físicos.
- [Ferrari/REA/Ruflo r118 #45870728814](https://github.com/martaxi-boss/VPS/actions/runs/45870728814): 33 asserções do contrato TS PASS na VPS sobre fonte sintética, isolamento/limpeza/revogação e 401/403 terminais; serviços preservados. Evidência SHA-256 `abb210eae3b1f4b2acdad2ec9f4b5df13683506224264035358a233bf558d041`. R116 falhou por ausência de pytest; não foi contado como aprovação. Revisão r119/fecho r120 limitados ao contrato.
- O workflow completo fica restaurado para execuções futuras, incluindo diretório próprio TS e triggers do backend relevantes. Este fecho altera somente documentação/workflow; não repete os gates anteriores nem fabrica um bundle instalável aprovado pelo conjunto completo.

### Bloqueio real demonstrado

**[r121 #45871678416](https://github.com/martaxi-boss/VPS/actions/runs/45871678416)**: linha de teste existente, identidade/validade/origem atribuída confirmadas, conta ativa, formato TS anunciado e zero ligações ocupadas. RTP1 encontrada no catálogo e autorizada pelo serviço. UMA ligação explícita ao TS na origem geral atribuída respondeu **HTTP 401 antes do corpo**, antes de FFprobe/FFmpeg. Encerramento imediato; nenhuma tentativa seguinte em canal/DNS/família/rota/UA/túnel. Sem segredos ou media guardados. source_decode_pass=false; production_activation=false; production_unchanged=true; physical_clients_certified=0. Artefacto 15141574692 íntegro, evidência SHA-256 `719e99291b25b2756ebf45ef1a5c7a0bbfac82912a5ff1499a8fbad96bdd6f8a`.

O HLS já tinha devolvido 401 em r108; o ensaio TS novo prova que mudar apenas o formato não resolveu a recusa observada. A origem da resposta HTTP foi identificada; a condição interna do fornecedor que a provoca permanece desconhecida. O login ativo não demonstra permissão efetiva de media nesta ligação. A prova histórica PINK existe, mas não identifica inequivocamente qual combinação canal/extensão venceu. Não afirmar incompatibilidade geral do Jellyfin nem atribuir uma causa interna sem evidência.

Antes de novo ensaio real, esclarecer qual interface e condições de reprodução o fornecedor autoriza para esta linha a partir da VPS. Não procurar contornar a recusa. TV/VOD/séries reais, continuidade prolongada, concorrência/revogação reais e as seis plataformas continuam por certificar. Não remover PINK/backups nem desinstalar jellyfin-pink.service com a migração por concluir.


## Entrada TS privada em implementação — 26/11/2026

Novo candidato no mesmo ramo, ainda NÃO instalado nem certificado: o backend passa a aceitar contrato LIVE MPEG-TS explícito por configuração de servidor (HLS mantém-se por omissão), exige formato anunciado na autenticação e pertença ao catálogo, usa os DNS por plataforma existentes e grants privados. O adaptador existente serve /stream.ts ao FFmpeg nativo e uma amostra separada limitada ao FFprobe, sem novo decoder/serviço, URLs externas nos clientes, ficheiros de media ou fallback após 401/403. Probe e reprodução abrem ligações sequenciais; uma ligação aceite persiste entre janelas limitadas, é encerrada no abandono/restart/expiração. Negação de autorização retira a sessão e não permite reabertura pelo reset. Novos ensaios sintéticos cobrem framing, entradas inválidas/encriptadas, grants/isolamento/revogação e percurso TS privado no servidor Jellyfin real, incluindo recuperação paralela. Resultados ainda pendentes. Nenhum acesso adicional a media Mega nem alteração da produção r100; a implementação não resolve por si a recusa r108. Não promover sem revisão e provas reais autorizadas.

## Investigação atual de reprodução — 26/11/2026, 17:27 UTC

[Ferrari/REA/Ruflo r112](https://github.com/martaxi-boss/VPS/actions/runs/45867836029), pedido `0da06c74d37eec3f2930f3dddd06a171abd44d97`, artefacto 15141750499: CRC exterior/interior OK, report.status=completed, evidência SHA-256 `7051af7f1a023725e018ee8fb099e52e671a0080a822c11c6428fe89e12b0214`. Leitura da linha de teste existente pela API oficial e autenticação Xtream: ambas famílias ativas, HTTP 200, allowed_output_formats presente com TS e HLS, 0/2 ligações ocupadas; identidade/validade e mapping iguais ao fornecedor. Nenhum pedido de media, alteração de subscrição ou segredo emitido; quatro serviços/PIDs inalterados. A ocupação atual não prova a ocupação no r108, e formatos anunciados não garantem acesso à media.

Artefacto r108 reaberto: primeira resposta upstream HLS HTTP 401, nas duas famílias, antes de manifesto/segmentos/FFprobe/FFmpeg. Recusa localizada na resposta da origem; razão interna continua desconhecida. Não atribuir a falta de HLS anunciado, codec ou demuxer; não tentar outro formato/rota/UA/túnel após a recusa. A prova histórica PINK usou Media3 via WireGuard e o teste Extreme percorreu m3u8/ts sem identificar no marcador qual venceu; não afirmar que essa prova certifica exclusivamente TS nem confundir com o XtreamPlaybackUrlFactory de outro caminho PINK.

Candidato de código `e4746d1b` continua validado só com fixtures; CI #45847563775 success/COMBINED_LAB_GATE_EXIT=0 verificada sem repetição. ReadContinuousTsAsync existe, mas o percurso real continua HLS: catálogo → hls/open → loopback /index.m3u8. Falta transporte privado contínuo admitido, consumo/reabertura probe→FFmpeg e validação real de TS, condicionado à interface de media autorizada. Produção permanece `0994990c`, sem deploy/restart. Zero clientes físicos certificados. [Relatório detalhado no ramo candidato](https://github.com/martaxi-boss/Vivoapk/blob/vivoapk/authorized-http-media-20261126/docs/PLAYBACK_PATH_AUDIT_20261126.md).

Bloqueio para aceitação real: confirmar pelo canal oficial do fornecedor a permissão e interface de media para a linha/arquitetura Jellyfin na VPS e a razão do 401. Nenhuma mensagem enviada ao fornecedor. Não pedir credenciais novamente nem reconstruir login/DNS/catálogo. A missão de diagnóstico não equivale à conclusão do projeto.

**Regra vinculativa ATUAL — 25/11/2026: o proprietário confirma expressamente a autorização de passagem e processamento de áudio e vídeo em tempo real pela VPS, para reprodução nas aplicações oficiais Jellyfin.** Esta decisão prevalece sobre todas as regras anteriores de transmissão exclusivamente direta. Os ensaios históricos abaixo não definem a arquitetura atual.
Este documento é a fonte de verdade do funcionamento pretendido para clientes. Ler antes de qualquer alteração ao VivoAPK, ao plugin Jellyfin, aos DNS ou à VPS. O histórico de experiências com Pink IPTV e Vivo Player não altera este contrato.

## Objetivo único: entrada automática dos clientes no Jellyfin

O produto utiliza **a aplicação oficial Jellyfin já existente** em Android, Android TV, iOS, Windows e Smart TV compatível (Samsung Tizen / LG webOS, quando suportadas), em vez da antiga app Pink IPTV. O cliente **não instala o Pink**, não precisa de APK nosso, painel, conta de administração ou intervenção manual do revendedor.

O cliente introduz **apenas**:

1. **Servidor Jellyfin:** `https://serveriptv.duckdns.org`.
2. **Utilizador:** o username da sua subscrição Mega OTT ativa e autorizada.
3. **Password:** a password dessa mesma subscrição Mega OTT.

Fluxo obrigatório:

```text
Aplicação Jellyfin oficial
    → URL público único: https://serveriptv.duckdns.org
    → login normal do Jellyfin com username/password Mega OTT
    → plugin nativo VivoAPK do Jellyfin na VPS
    → backend privado VivoAPK valida a própria subscrição via API Mega OTT + Xtream
    → encontra o DNS oficial completo atribuído pela Mega à subscrição
    → cria/associa automaticamente a identidade restrita Jellyfin desse cliente
    → disponibiliza apenas o catálogo da subscrição (TV / filmes / séries / episódios / EPG)
    → Jellyfin recebe a origem autorizada da própria subscrição e verifica o acesso
    → Jellyfin na VPS usa a reprodução nativa: Direct Stream/remux ou FFmpeg quando necessário
    → entrega áudio e vídeo compatíveis por HTTPS do Jellyfin à aplicação oficial
```

**A VPS pode receber, encaminhar, remultiplexar, descodificar e transcodificar áudio e vídeo em tempo real**, exclusivamente para conteúdos e subscrições autorizados. A preferência é usar a infraestrutura nativa Jellyfin + FFmpeg já existente, não criar outro servidor nem reinstalar Pink. Não guardar canais, filmes ou séries como ficheiros de biblioteca; os segmentos/cache técnicos temporários estritamente necessários à reprodução são permitidos, com limites de espaço e limpeza automática. O URL público e o login atuais mantêm-se.

## Decisão atual de reprodução — Jellyfin + FFmpeg na VPS (25/11/2026)

O proprietário confirma que já tinha solicitado esta alteração: a passagem e compatibilização do áudio e vídeo na VPS é autorizada, precisamente para evitar as incompatibilidades dos leitores oficiais com a origem direta. A regra histórica que proibia retransmissão, remux e transcodificação fica **expressamente substituída**. Não exigir novamente autorização para esta mesma arquitetura.

- Preservar o backend, API Mega OTT, descoberta dos DNS, login, identidade, catálogo, bibliotecas e gestão exclusiva no painel Mega OTT já integrados. Não pedir credenciais de novo nem migrar a base de dados por causa da reprodução.
- Usar os destinos completos atribuídos à subscrição e a autenticação existente; não inventar DNS, grants, formatos ou credenciais. O HTTPS do Jellyfin protege a ligação ao cliente; não confundir com segurança ou disponibilidade da origem do fornecedor. A origem tem de ser autorizada e acessível; não desativar validação TLS nem contornar DRM ou controlos de acesso.
- Integrar a reprodução nativa Jellyfin/FFmpeg com os conteúdos autorizados do VivoAPK. Priorizar remux quando os codecs forem suportados e transcodificar somente quando necessário para o perfil real do cliente. O redirecionamento direto anterior passa a ser experiência histórica, não pré-requisito obrigatório. A inexistência de uma origem HTTPS direta universal não é, por si só, bloqueio do caminho mediado pelo Jellyfin.
- Garantir isolamento por subscrição, revalidação de autorização e expiração, sem exposição de credenciais, URLs privadas ou conteúdo de outro cliente. Não habilitar globalmente a reprodução/transcodificação sem validar as rotas e as permissões de cada conta. Não introduzir alterações de segurança nos clientes ou novos serviços desnecessários.
- Verificar o FFmpeg utilizado pelo Jellyfin, CPU/RAM/rede e espaço temporário; limitar sessões simultâneas e utilização de recursos, preservar rollback e restantes serviços. Não criar ficheiros permanentes nem cache de catálogo com segredos. A utilização de media real requer direitos de reprodução e um ambiente autorizado; não contornar o incidente de segurança da sonda privada anteriormente registado.
- Aceitação: testar media de ensaio legalmente autorizado com imagem e som através do Jellyfin, provar remux/transcodificação e limpeza temporária, testar negação cruzada/expiração, validar a linha existente em segurança, instalar apenas após validação e confirmar reprodução nas seis famílias de clientes. Não certificar por HTTP 200, código compilado ou negociação de formatos sem descodificação/reprodução real.

Esta decisão não autoriza a redistribuição de conteúdos sem direitos, a publicação de segredos, a reinstalação do Pink, aplicações próprias, segundo login ou nova infraestrutura de transmissão fora do Jellyfin existente.

## Gestão exclusiva pelo painel Mega OTT

- **O painel Mega OTT do proprietário é o único painel de gestão de subscrições/clientes.** A aplicação Jellyfin do cliente não deve pedir configurações administrativas.
- O proprietário gere ativações, expirações, DNS e subscrições no próprio painel Mega OTT; o VivoAPK sincroniza/valida automaticamente o estado relevante. Não criar painel adicional de gestão de clientes nem exigir ao proprietário criar manualmente utilizadores Jellyfin.
- O plugin interno utiliza permissões técnicas estritamente necessárias para integrar com o Jellyfin, invisíveis ao cliente. **Nunca solicitar ao cliente credenciais administrativas do Jellyfin**.
- Não pedir ao cliente endereço Xtream, segundo DNS, M3U, playlist, MAC/Device Key, operador ou outra aplicação. O cliente vê apenas o DNS Jellyfin único mais o seu login Mega OTT.

## DNS e protocolo: usar o que já foi fornecido

- **URL visível ao cliente:** `https://serveriptv.duckdns.org`, que é a entrada HTTPS do Jellyfin, não o endereço de media Mega OTT.
- O backend usa as credenciais de API **já existentes no cofre privado da VPS**, não as solicita novamente nem as copia para o GitHub.
- Selecionar os **URLs completos atribuídos à própria subscrição** pela Mega OTT; não inventar ou substituir subdomínios, não tratar a lista de bases DNS como uma whitelist fixa.
- O backend existente suporta `dns_link` para Android, Android TV, Windows e, sujeito a validação, iOS; preserva `dns_link_for_samsung_lg` para Samsung Tizen e LG webOS quando essa origem se aplica ao cliente. A aplicação Jellyfin pode não identificar a plataforma como um leitor Xtream nativo: a seleção e a compatibilidade reais exigem validação.
- As várias bases DNS fornecidas servem **para selecionar a origem correta de cada subscrição**, sem pedir mais endereços ao cliente. A reprodução compatível pode ser entregue pelo Jellyfin/FFmpeg na VPS, conforme a decisão atual.
- A aplicação fala **protocolo Jellyfin** com o servidor; a API Mega OTT / Xtream é usada privadamente pelo VivoAPK para autenticação, autorização e catálogo. Um simples apontamento DNS não converte Xtream automaticamente para o protocolo Jellyfin: **essa tradução pertence ao plugin do servidor**.

## Requisitos funcionais obrigatórios

- Login de cliente automático com username/password Mega OTT (sem segundo registo), sem tocar na conta administrativa já existente do próprio Jellyfin.
- Catálogo automático e **completo para cada subscrição**, com TV, filmes, séries, episódios e guia EPG dentro do que a Mega OTT autoriza e a plataforma suporta.
- Múltiplos clientes simultâneos e isolamento total: nunca revelar itens, IDs reproduzíveis, origens ou credenciais de uma subscrição a outra.
- Renovação, expiração e revogação reconhecidas a partir da Mega OTT sem gestão manual duplicada.
- A reprodução precisa de funcionar nos clientes Jellyfin de destino; testar login, catálogo e imagem+som em plataformas reais. DirectPlay/DirectStream/Transcode no JSON não constituem prova de reprodução. A transmissão temporária pela VPS está autorizada.
- Não introduzir M3U global, tuner partilhado, ficheiros STRM com credenciais, palavras-passe em logs/URL pública ou bases de dados acessíveis a outros clientes.
- Não modificar apps comerciais, contornar DRM/licenças nem supor compatibilidade física sem testes. Reutilizar o código autorizado do antigo Pink apenas como referência de integração e não reinstalar o Pink. Manter cache técnica de reprodução limitada e temporária.

## Infraestrutura e execução

- Projeto: `martaxi-boss/Vivoapk`. Ferramentas: Skill `@motor-universal-linux` (Ferrari + REA + Ruflo) **pela ponte existente GitHub Actions → SSH → VPS**, sem SSH alternativo, nova Skill, novo servidor ou dependências globais.
- Reutilizar o que está efetivamente implementado no backend VivoAPK; uma nova solução incompatível com a integração existente não deve ser criada em paralelo.
- O serviço `jellyfin-pink.service` é o **nome herdado do serviço Jellyfin ativo**, não um pedido para voltar a instalar Pink IPTV. Nunca apagar o Jellyfin por causa do nome.
- Se existirem componentes antigos do Pink ainda ativos, a remoção definitiva é uma operação separada: inventariar consumidores e backups e nunca destruir serviços ou dados que a integração Jellyfin ainda use. O objetivo final é **não depender do Pink IPTV nem ocupar a VPS com o Pink**.

## Histórico técnico — evidências anteriores à decisão atual

**Atenção:** as secções seguintes preservam os resultados e as limitações históricas dos ensaios em modo exclusivamente direto. As referências à proibição de retransmissão, à exigência de HTTPS direto no fornecedor, à ausência de tráfego de vídeo pela VPS ou à obrigatoriedade de grants são históricas, não requisitos atuais. Em caso de conflito, prevalece a decisão Jellyfin + FFmpeg na VPS acima. As provas existentes não demonstram reprodução real em nenhum cliente oficial.

## Estado comprovado versus objetivo — 24/11/2026 (revisto após ativação)

**Instalação efetiva na VPS:** backend VivoAPK permanece na revisão `74b6a02be199a29c305058d2875063eb46c1b61d`; plugin Jellyfin instalado a partir da revisão da `main` `b73bfb7e46761b7bdfa70765f3175c55360929a1`. O binário compilado e instalado coincide com o estágio protegido, cujo SHA-256 é `9f5e0d1746d8ba77411a48860abbaaa3a3d670954215da7f40ec3ba432402272`. Provas Ferrari/REA: [estágio #45320359949](https://github.com/martaxi-boss/VPS/actions/runs/45320359949) com `status=staged`; [ativação #45320503468](https://github.com/martaxi-boss/VPS/actions/runs/45320503468) com `status=plugin_activated`; [verificação independente #45320636863](https://github.com/martaxi-boss/VPS/actions/runs/45320636863) com `status=verified`, integridade da DLL e Jellyfin saudável. O instalador confirmou `admin_preserved=true`, `backend_untouched=true`, `stream_proxy_installed=false`, `pink_modified=false`. Backup da DLL/XML anteriores foi criado pelo mecanismo de upgrade, com rollback previsto; não houve alteração do serviço antigo Pink IPTV.

**Verificação pública pós-instalação sem credenciais:** [Ferrari/REA #45320895824](https://github.com/martaxi-boss/VPS/actions/runs/45320895824) devolveu `status=passed`: HTTPS público válido; Jellyfin 12.4.0, backend VivoAPK, Nginx e PostgreSQL ativos; DLL instalada com SHA-256 da release; ficheiros de backup DLL/XML existentes; configuração com navegação por categorias ativa; backend original preservado. Não foram consultadas credenciais nem descarregados conteúdos multimédia.

**Modelo único e multiplataforma atualmente implementado:** `CategoryNavigation=true` expõe três raízes nativas de **TV ao vivo, Filmes e Séries**, com categorias, temporadas e episódios sob consulta. O plugin usa `IChannel` do Jellyfin, não um tuner Live TV nem o EPG/guia nativo. Há **64 reservas lógicas de subscrição**, não clientes ilimitados; para manter origens distintas, cada reserva possui dois `IChannel` técnicos internos (geral e Samsung/LG), até 128 canais internos. A aplicação Jellyfin usa o mesmo servidor e as mesmas credenciais Mega OTT em Android, Android TV, iOS, Windows, Tizen e webOS. A origem é selecionada pelo perfil identificado nos pedidos; os IDs das fontes de media incluem o slot da subscrição e a família de origem para impedir colisões na cache global do Jellyfin (5 minutos). Não foi criada app própria, playlist M3U global, painel adicional ou retransmissão via VPS.

**Testes de integração efetivos:** [Jellyfin 12.4 descartável #45319868489](https://github.com/martaxi-boss/Vivoapk/actions/runs/45319868489) e [#45319972534](https://github.com/martaxi-boss/Vivoapk/actions/runs/45319972534) / [#45319978728](https://github.com/martaxi-boss/Vivoapk/actions/runs/45319978728) concluíram com sucesso: duas contas fictícias com stream IDs coincidentes, negação de acessos cruzados, fontes separadas, identidade e catálogo após reinício, navegação por filmes/séries/episódios, renovação sintética e administração preservada. O mesmo cliente fictício foi testado com os seis perfis e origens distintas, com a família correta selecionada em `PlaybackInfo`. O vídeo HLS e MP4 sintético foi descodificado diretamente do fornecedor **de teste** com imagem e áudio, sem passar pelo Jellyfin. Esta prova de CI não equivale a reproduzir canais reais nos aparelhos do cliente.

**Linha Mega OTT real:** antes da instalação desta revisão, a autenticação HTTP 200 no Jellyfin e a reserva de um canal tinham sido verificadas em [#45296571291](https://github.com/martaxi-boss/VPS/actions/runs/45296571291). Os seis perfis de autenticação e catálogo do backend passaram no [#45300818198](https://github.com/martaxi-boss/VPS/actions/runs/45300818198); a verificação do Jellyfin anterior à correção [#45301215945](https://github.com/martaxi-boss/VPS/actions/runs/45301215945) revelou a seleção errada da origem para Samsung/LG, motivando esta release. **O login e o `PlaybackInfo` da linha real ainda não foram repetidos após o upgrade; não apresentar a CI como essa prova.** Nunca publicar username/password/token da linha no GitHub ou em logs.

**Limitações e trabalhos ainda NÃO certificados:** reprodução com imagem e som nas apps reais Android, Android TV, iOS, Windows, Samsung Tizen e LG webOS; apresentação real de EPG nativo no Jellyfin; prova física da ausência de tráfego media pela VPS; escalabilidade além das 64 reservas; gestão real de expiração e renovação em sessões longas. No teste de conectividade [#45300671229](https://github.com/martaxi-boss/VPS/actions/runs/45300671229), as duas origens de media atribuídas à linha real eram HTTP e não aceitavam HTTPS normal na porta 443. Isto pode impedir Direct Play em navegadores e algumas Smart TVs por conteúdo misto, mas não demonstra, sozinho, a causa de falhas nos clientes. Não inventar um DNS HTTPS nem criar proxy/relay em violação do contrato. O último teste físico anterior tinha reportado `Source error` no Android, e não foi repetido depois da release.

**Regra de honestidade:** a correção **está instalada e o servidor está verificado**, mas a compatibilidade universal e o playback físico ainda não estão certificados. Não criar novo painel, APK, proxy, modificação DRM ou reinstalação Pink para esconder lacunas.

## Falha física reproduzida em 24/11/2026 — diagnóstico posterior ao upgrade

**Evidência do proprietário às 08:17 (hora de Portugal):** a aplicação Jellyfin entra na biblioteca «VivoAPK — Conteúdos 1», apresenta raízes TV ao vivo/Filmes/Séries, categorias «EU | PORTUGAL ...» e 55 itens de uma categoria portuguesa. O canal «PT | A BOLA TV FHD» aparece no ecrã de reprodução, mas fica a preto e devolve «Source error» a 00:00. A captura é de uma aplicação Android; o objetivo do produto mantém-se **Android, Android TV, iOS, Windows, Samsung Tizen e LG webOS**, e este resultado NÃO certifica as outras plataformas.

**Ferrari/REA depois da captura:** [#45355365080](https://github.com/martaxi-boss/VPS/actions/runs/45355365080), pedido `vivoapk-postdeploy-source-error-20261124-r38`, executou auditoria **só de metadados**: `jellyfin-pink.service` ativo, journal disponível, 35 linhas desde 07:30 UTC, zero exceções, zero `PlaybackInfo` e zero `source error` nas linhas observadas. Ausência destas mensagens no journal **não prova** que o cliente recebeu um manifesto válido, nem que chegou ao CDN; o erro pode ocorrer inteiramente no dispositivo.

**Origem real, provas prévias:** [Ferrari/REA #45180196872](https://github.com/martaxi-boss/VPS/actions/runs/45180196872), para uma linha real autorizada, comprovou que os formatos `/live/.../id.ts` e `/live/.../id.m3u8` do canal português RTP 1 deram primeiro `HTTP 302`, ambos para destino `http` de outro host. A [continuação #45181317350](https://github.com/martaxi-boss/VPS/actions/runs/45181317350) reportou `RequestError` nas tentativas de consultar o redirecionamento; **não valida nem invalida** o fluxo final, porque o limite de bytes da sondagem também pode gerar `RequestError`. O teste TLS [#45300671229](https://github.com/martaxi-boss/VPS/actions/runs/45300671229) constatou origens genérica e Smart TV com HTTP e sem HTTPS funcional na porta 443. Nunca fabricar endereço HTTPS nem passar vídeo pela VPS.

**Compatibilidade a confirmar:** no cliente oficial [jellyfin-android `QueueManager.kt`](https://github.com/jellyfin/jellyfin-android/blob/master/app/src/main/java/org/jellyfin/mobile/player/queue/QueueManager.kt), `MediaProtocol.HTTP` em `DIRECT_PLAY` é entregue ao leitor com `MimeTypes.APPLICATION_M3U8`. A extensão `.m3u8` da URL inicial NÃO demonstra que o redirecionamento final devolva um manifesto HLS com segmentos válidos. Clientes baseados em browser, se receberem HTTP a partir da sessão Jellyfin HTTPS, enfrentam ainda as restrições normais de *mixed content*. Não afirmar causa única sem resposta/erro real da origem final.

**Segurança do diagnóstico:** tentativa de nova sonda privada `vivoapk-rea-redirect-head-only-20261124-r39` foi **bloqueada pela ferramenta** antes de criar o pedido; NÃO executou, nem deve ser contornada por outra forma de transporte. As credenciais privadas não foram publicadas. Não mexer no Jellyfin em produção nem fazer downgrade com base em hipóteses; atualização desta secção é apenas documentação.

**Nova auditoria de acesso após a captura:** [Ferrari/REA #45357114166](https://github.com/martaxi-boss/VPS/actions/runs/45357114166), pedido `vivoapk-playback-nginx-20261124-r40`, confirmou em 200 linhas de Nginx (janela 07:50–08:59 UTC) **4 pedidos `PlaybackInfo` HTTP 200 e 3 pedidos Live TV HTTP 200**. O pedido ao Jellyfin está funcional; o resultado **não prova transferência nem descodificação de media do fornecedor**. O relatório não expôs contas, URLs ou credenciais. Não alterar a origem `dns_link` sem confirmação de HLS/HTTPS válido pelo próprio fornecedor; a API MegaOTT documenta endereços atribuídos por linha e não fornece prova de compatibilidade universal do Jellyfin.

**Corroboração dos pedidos de reprodução (mesma manhã):** [Ferrari/REA #45371776922](https://github.com/martaxi-boss/VPS/actions/runs/45371776922) examinou o log Nginx sem divulgar linhas nem credenciais. [Ferrari/REA #45371975320](https://github.com/martaxi-boss/VPS/actions/runs/45371975320) contou **um login `POST /Users/AuthenticateByName` HTTP 200 às 08:14 e quatro pedidos `POST .../PlaybackInfo` HTTP 200 às 08:16**, imediatamente antes da captura física «Source error» às 08:17. Esta prova elimina um erro HTTP de `PlaybackInfo` no servidor para esses pedidos e mostra que a causa remanescente está **a jusante da resposta de media** (acesso ao destino remoto, redirecionamento, formato HLS, codec, política do leitor ou dispositivo), não necessariamente no CDN. Nenhuma origem ou conta privada foi revelada; nenhuma media foi descarregada por estes testes. Não afirmar que o servidor, por si só, consegue corrigir uma origem HTTP sem HLS válido, nem sugerir relaying via VPS.

**Última validação de respostas:** [Ferrari/REA #45372305264](https://github.com/martaxi-boss/VPS/actions/runs/45372305264) mediu apenas a dimensão das quatro respostas `PlaybackInfo` às 08:16: todas HTTP 200, com **1413, 1445, 1447 e 1447 bytes**. Foram respostas com corpo, mas dimensão e HTTP 200 não atestam um manifesto HLS ou a entrega do stream. A análise confirma falha depois do pedido de reprodução; sem metadados ou bytes media do destino final autorizado, não existe correção segura comprovada para o «Source error». Sem alteração do binário Jellyfin nem da origem Mega OTT nesta ronda.

**Porta de conclusão em aberto:** validar a resposta final dos redirecionamentos da linha com autorização e dados de reprodução privados (código HTTP final, MIME, existência de HLS válido, HTTPS e acessibilidade pelo dispositivo), sem expor credenciais/media no GitHub; se o fornecedor só disponibilizar HTTP ou fluxo não-HLS, confirmar com a Mega OTT uma origem segura e compatível associada à própria linha ou reconhecer a incompatibilidade. Depois repetir reprodução com imagem/som em cada família oficial, mantendo media fora da VPS.

## Investigação de reprodução de 24/11 — regressão confirmada (sem alteração de produção)

A investigação encontrou a prova histórica que impede diagnosticar *todos* os canais como HLS não válido: em 23/11, a **RTP1 autorizada** foi descodificada diretamente pelo Ferrari/REA com vídeo e áudio ([#45206133426](https://github.com/martaxi-boss/VPS/actions/runs/45206133426)); a comparação posterior com cliente Java confirmou **302→200, manifesto HLS válido e segmento MPEG-TS HTTP 200** ([#45218593734](https://github.com/martaxi-boss/VPS/actions/runs/45218593734)). Esses resultados são de RTP1 e não provam a reprodução do canal A BOLA FHD mostrado nas capturas de 24/11 nem o sucesso no telemóvel. Ver [RTP1_ANDROID_PLAYBACK_FIX_20261123.md](docs/RTP1_ANDROID_PLAYBACK_FIX_20261123.md).

A hipótese de qualidade «Automática» limitada a **1,5 Mbps** foi testada em Jellyfin 12.4 descartável, com Mega/HLS **sintéticos**: tanto o perfil de **120 Mbps** como o de **1,5 Mbps** conservaram uma fonte `SupportsDirectPlay=true`, `SupportsTranscoding=false`, sem `TranscodingUrl` e com descodificação HLS direta bem-sucedida. Registos de execução: [integração #45383444723](https://github.com/martaxi-boss/Vivoapk/actions/runs/45383444723) e [compilação #45383445056](https://github.com/martaxi-boss/Vivoapk/actions/runs/45383445056), regressão unida por [PR #14](https://github.com/martaxi-boss/Vivoapk/pull/14). **Isto afasta a hipótese no nosso servidor sintético, mas não simula a implementação nativa real do Jellyfin Android 2.7.3 nem certifica outras plataformas.**

**Resultado técnico:** o backend e o PlaybackInfo responderam 200 no momento do erro físico; RTP1 real demonstrou que há pelo menos um canal HLS válido do fornecedor; o sistema de teste Jellyfin negocia Direct Play mesmo com 1,5 Mbps. A causa concreta de `Source error` na aplicação física continua sem prova e exige o `PlaybackException` / `Caused by` do leitor (ou prova equivalente de resposta HTTP no próprio dispositivo). Não alterar codepaths, URLs de clientes, certificados, DNS, permissões de transcoding, deploy nem encaminhamento de vídeo sem causa observada. Uma correção indiscriminada poderia comprometer seis plataformas e o isolamento de assinantes.

## Correção HLS multicliente instalada e verificada em 24/11/2026

**Incidente físico:** no mesmo Jellyfin oficial, os canais aparecem mas o leitor integrado apresentou `Source error`; a tentativa do proprietário com **Reprodutor Web às 11:35** apresentou «Erro na reprodução — o conteúdo não é suportado por este cliente». São evidências físicas anteriores à instalação desta revisão; **não representam um teste pós-deploy**. A abrangência continua Android, Android TV, iOS, Windows, Samsung Tizen e LG webOS.

**Causa corrigida:** `VivoapkLivePreviewChannel.cs` devolvia uma URL HLS direta `.m3u8` mas com contentor `mpegts` sem metadado HLS. No Jellyfin Web o `isHls()` precisa de `TranscodingSubProtocol=hls` ou `Container=hls` para usar o leitor HLS. O Jellyfin Server 12.4 recusa, contudo, DirectPlay de contentores marcados literalmente `hls` (StreamBuilder.ManifestContainers), mesmo quando a origem é remota; o teste confirmou `SupportsDirectPlay=false` para perfil Web **apenas** HLS. A alternativa `mpegts,hls` também invalidou a negociação nativa nos testes descartáveis. Não alterar núcleo Jellyfin nem forçar vídeo pela VPS.

**Revisão final instalada:** [PR #15](https://github.com/martaxi-boss/Vivoapk/pull/15), merge `dff3145ddb80b4644ce94f5485bb2ee2afe7b6cd`, `DataVersion=vivoapk-native-catalog-root-v15-two-client-direct-hls-profiles`. Cada canal **Live** disponibiliza **duas fontes técnicas para a mesma URL do fornecedor**, sem duplicar canais: `Container=mpegts` para negociação nativa e um descritor de compatibilidade HLS.js com `Container=mp4`, `TranscodingSubProtocol=hls` e ID seguro `hls:<ExternalId>`. Neste segundo descritor, MP4 é a **capacidade de descodificação anunciada pelo Web**, não uma afirmação de que os segmentos HLS reais são MP4. Ambas preservam `Protocol=Http`, `SupportsTranscoding=false`, `SupportsDirectStream=false` no plugin, sem `TranscodingUrl`. Filmes/episódios conservam uma só fonte MP4 sem indicação HLS. A negociação pelo servidor pode definir `SupportsDirectStream=true` quando concede DirectPlay; isto **não** é uma URL de remux ou prova de encaminhamento. O JWT e as credenciais da linha continuam privados.

**CI testada em Jellyfin 12.4 descartável, com Mega e media sintéticos, sem linha privada:**
- Branch: [build #45388728141](https://github.com/martaxi-boss/Vivoapk/actions/runs/45388728141) e [integração #45388728082](https://github.com/martaxi-boss/Vivoapk/actions/runs/45388728082), ambos `success`; repetidos na `main`: [build #45389245518](https://github.com/martaxi-boss/Vivoapk/actions/runs/45389245518) e [integração #45389245556](https://github.com/martaxi-boss/Vivoapk/actions/runs/45389245556), ambos `success`.
- `JELLYFIN_WEB_HLS_JS_MP4_DIRECT_PLAY=PASS`; perfil nativo MPEG-TS `DirectPlay=PASS`; perfil HLS-only `DirectPlay=false` (**restrição do core, assumida**); os seis perfis e as duas contas/famílias de origem isoladas `PASS`; media HLS direto do fornecedor sintético descodificou **49 frames vídeo e 94 áudio**, com **0 pedidos media pelo Jellyfin**; VOD/séries, proteção contra cruzamento de clientes e ausência de credenciais persistidas `PASS`.

**Instalação Ferrari/REA, na ponte original GitHub Actions → SSH → VPS:**
- [preflight #45389381479](https://github.com/martaxi-boss/VPS/actions/runs/45389381479): `preflight_pass` sem alterações.
- [primeira preparação #45389632695](https://github.com/martaxi-boss/VPS/actions/runs/45389632695): workflow `failure` devido a `REA MCP isError=true`, sem relatório `staged`. Não foi repetida. Auditoria posterior [#45389928877](https://github.com/martaxi-boss/VPS/actions/runs/45389928877) confirmou DLL preparada existente, sem ativação; auditoria independente [#45390166445](https://github.com/martaxi-boss/VPS/actions/runs/45390166445) comprovou o `checkout` exato do commit, DLL `stage` igual à DLL `build`, código correto e backend intocado, `status=staged_verified`.
- [ativação protegida #45390358762](https://github.com/martaxi-boss/VPS/actions/runs/45390358762): `plugin_activated`, `changed=true`, `jellyfin_healthy=true`, `admin_preserved=true`, `backend_untouched=true`, `pink_modified=false`, `stream_proxy_installed=false`; o instalador existente fez backup privado e reiniciou **apenas** o Jellyfin.
- [verificação independente #45390548670](https://github.com/martaxi-boss/VPS/actions/runs/45390548670): `status=verified`, `jellyfin_healthy=true`, sem alterações; [pós-teste público #45390604631](https://github.com/martaxi-boss/VPS/actions/runs/45390604631): `status=passed`, igualdade SHA da DLL instalada e compilada, ambos backups presentes, TLS HTTPS 200, Jellyfin 12.4.0 e serviços `jellyfin-pink.service`, `vivoapk-backend.service`, Nginx e PostgreSQL ativos, `CategoryNavigation=true`, backend na revisão anterior preservada. **SHA-256 DLL instalado:** `60630b0ab43d4414739f86b047ed4d62358de8c587b878f1aeb6320e0fa813c2`.

**Limites que permanecem:** nenhum dispositivo físico voltou a reproduzir depois desta instalação; não afirmar que o erro no ExoPlayer ou no Web já desapareceu. Os endereços do fornecedor observados são HTTP e recusavam HTTPS: clientes Web abertos a partir do nosso Jellyfin HTTPS podem continuar sujeitos a bloqueios de conteúdo misto/CORS, que não podem ser corrigidos sem uma origem HTTPS válida **fornecida pela própria Mega OTT**, ou sem retransmissão, esta última expressamente proibida. O canal A BOLA FHD não foi descodificado neste release test; a prova real anterior de imagem/som era RTP1. Sem alteração de DNS, servidor de media, APK, infraestrutura de transmissão ou serviço PINK.

**Próxima aceitação:** no Jellyfin oficial já ligado à linha existente, voltar a testar a **RTP1** e depois o canal que falhava, primeiro com Reprodutor Web e depois com o leitor integrado; reportar imagem/som ou erro real. Repetir depois em Android TV, iOS, Windows, Tizen e webOS. Nunca pedir criação de nova conta, reutilização de password em repositório público ou reinstalação PINK.

## Porta de integração do redirecionador — 25/11/2026

**Não concluído; sem ativação em produção.** O mecanismo 302 foi demonstrado isoladamente pelo Ferrari/REA em [#45604691965](https://github.com/martaxi-boss/VPS/actions/runs/45604691965): 24 frames de vídeo e 47 de áudio para cada fixture MP4 e HLS, 0 bytes de media transportados pelo redirecionador, sem armazenamento persistente. O componente experimental `backend/app/services/redirect_preflight.py` permanece na branch `vivoapk/redirect-preflight-20261125`, commit `47f1a5cfc985fdab4cad0118c3d64676ccfd0d31`: [#45605772209](https://github.com/martaxi-boss/VPS/actions/runs/45605772209), 9/9 testes sintéticos de autorização, expiração, isolamento e destino HTTPS; não é endpoint público, não integra a linha Mega, não prova revogação no fornecedor nem compatibilidade física.

A inspeção de releases oficiais distingue negociação, seleção do leitor e transporte efetivo:
- Android 2.7.3: o leitor integrado força MIME HLS para a fonte HTTP remota; não é adequado a toda fonte progressiva. [REA #45603308692](https://github.com/martaxi-boss/VPS/actions/runs/45603308692).
- Swiftfin 1.7.1: o resolvedor gera a rota estática de vídeo Jellyfin. O servidor 12.4 entrega o corpo da origem remota por essa rota, em vez de redirecionar. [REA #45604691965](https://github.com/martaxi-boss/VPS/actions/runs/45604691965).
- Android TV 0.20.0: o resolvedor da implementação nova exclui fontes remotas e não FILE; a implementação clássica aceita `source.path` remoto em Direct Play. A preferência `playbackRewriteVideoEnabled` é false por omissão na release. Não generalizar o bloqueio do resolvedor experimental ao leitor clássico. Código oficial: [resolvedor novo](https://github.com/jellyfin/jellyfin-androidtv/blob/v0.20.0/playback/jellyfin/src/main/kotlin/mediastream/JellyfinMediaStreamResolver.kt), [clássico](https://github.com/jellyfin/jellyfin-androidtv/blob/v0.20.0/app/src/main/java/org/jellyfin/androidtv/ui/playback/PlaybackManager.kt), [preferência](https://github.com/jellyfin/jellyfin-androidtv/blob/v0.20.0/app/src/main/java/org/jellyfin/androidtv/preference/UserPreferences.kt).
- Tizen/webOS: Jellyfin Web 12.4 não anuncia RemoteVideo nesses perfis; pode selecionar a rota estática do servidor, que normalmente retransmite. [REA #45606384079](https://github.com/martaxi-boss/VPS/actions/runs/45606384079) confirma as condições do código do Web, servidor e novo resolvedor Android TV; ambas as operações saíram com código zero, ZIP íntegro. É auditoria de código, não prova de reprodução.
- Windows: MPV integrado recebe uma URL de reprodução, mas a integração direta e a compatibilidade da origem permanecem por validar.

Não mascarar origem HTTP como FILE, desativar proteções de origem, falsificar contentores ou considerar o redirecionamento sintético como certificação das apps oficiais. A origem autorizada do fornecedor tem de oferecer transporte seguro e formatos compatíveis; o componente deve preservar autorização real sem publicar credenciais. Os testes com a linha privada e dispositivos físicos não foram executados nesta ronda. O serviço Jellyfin/backend e as credenciais permanecem intactos. Nenhuma alteração à arquitetura além da autorização anterior do redirecionador; qualquer mudança dos requisitos sobre clientes ou retransmissão carece de decisão expressa.

## Separação do login da reprodução — candidato 25/11/2026

Clarificação do proprietário: a password que disponibilizou é para a ativação e o login da linha de teste, não deve ser pedida outra password de reprodução. O login e o catálogo existentes mantêm-se. O código atual compõe URLs de media contendo as credenciais; não confundir isso com uma nova password exigida ao cliente. Um redirecionamento por si só não protege uma password que conste da URL de destino.

Candidato na branch `vivoapk/redirect-preflight-20261125`, commit [`e3c3a544`](https://github.com/martaxi-boss/Vivoapk/commit/e3c3a5440b0f067407345e2c9ab14d584238cebe): seleção de origem HTTPS por autorização temporária separada do login, incorporada no callback de reprodução do plugin existente, para conteúdos autorizados. Modo experimental `RequireAuthorizedPlaybackGrant` desligado por omissão; se ativado, ausência de grant válido não pode recorrer ao URL com a password. Contrato interno proposto (não API Mega comprovada): [PLAYBACK_GRANT_CONTRACT_20261125.md](https://github.com/martaxi-boss/Vivoapk/blob/vivoapk/redirect-preflight-20261125/docs/PLAYBACK_GRANT_CONTRACT_20261125.md).

Build do plugin Jellyfin 12.4 e 37/37 verificações sintéticas aprovadas, 0 erros/avisos: [CI #45620102403](https://github.com/martaxi-boss/Vivoapk/actions/runs/45620102403). Revisão de código executada na VPS pelo Ferrari/REA [#45620170012](https://github.com/martaxi-boss/VPS/actions/runs/45620170012): ZIP exterior/interior íntegros, duas operações com exit 0; o backend atual não implementa a emissão dos grants propostos. O gate automático não certifica a reprodução. Nenhum teste físico ou acesso à linha privada nesta ronda, nenhuma instalação nem mudança de produção. **Não ativar o modo experimental até haver um contrato de reprodução autorizado efetivamente suportado pelo fornecedor, e completar a ligação às rotas dos leitores oficiais e os testes reais.** Não voltar a pesquisar leitores alternativos nem reinstalar Pink por iniciativa própria.

## Adaptador das rotas estáticas Jellyfin — 25/11/2026

O proprietário esclareceu que **nunca conseguiu ver a RTP1 a reproduzir no Jellyfin em teste manual**. A descodificação técnica histórica da origem pelo REA não constitui reprodução no cliente. Não marcar qualquer plataforma como validada.

Candidato integrado no plugin existente, branch `vivoapk/redirect-preflight-20261125`, commit [650338a7](https://github.com/martaxi-boss/Vivoapk/commit/650338a76d61b5b29486e0e32ad3e2f8edb9a1a6): filtro MVC `NativeStaticRedirectFilter` para as duas ações nativas de vídeo estático do Jellyfin 12.4. No modo experimental `RequireAuthorizedPlaybackGrant`, valida política de autorização Jellyfin, identidade autenticada, acesso ao item, canal próprio e autorização atual do backend; devolve 302 sem corpo, sem abrir o media. Não reutiliza o cache de fontes de cinco minutos nesta rota nem retorna ao caminho legado se faltar o grant. O modo mantém-se desligado por omissão. Outros itens seguem o fluxo normal.

- Build [#45623080609](https://github.com/martaxi-boss/Vivoapk/actions/runs/45623080609): zero erros/avisos, 37/37 verificações sintéticas.
- Integração [#45623080923](https://github.com/martaxi-boss/Vivoapk/actions/runs/45623080923): Jellyfin 12.4 descartável, backend e contas fictícias. GET/HEAD 302 vazio, autorização nova, recusas sem autorização/de outra conta/sem grant e zero pedidos ao fornecedor de media de ensaio: PASS. ZIP de resultados aberto, CRC íntegro, `native-static-redirect.log` verificado. **O teste não segue o endereço Location reservado, não descodifica media da linha real nem utiliza apps físicas.**
- Ferrari/REA [#45623186406](https://github.com/martaxi-boss/VPS/actions/runs/45623186406): revisão de código e validação de sintaxe do teste, consulta pública Jellyfin 12.4 HTTP 200, dois processos REA exit 0; ZIP exterior e interior íntegros. Gate automático `not_certified`. Não é teste autenticado.

**Produção não alterada.** O backend Mega atual não emite o contrato interno de grant HTTPS proposto; falta confirmação de suporte do fornecedor, tratamento seguro da expiração/cache também para leitores que usam Path, compatibilidade real HLS/VOD e verificação ponta a ponta nos seis clientes. Não ativar o candidato com dados reais sem estas validações. Não repetir como conclusão um teste sintético ou um teste público de conectividade. A execução pública [#45622169877](https://github.com/martaxi-boss/VPS/actions/runs/45622169877) demonstrou a ponte operacional, não confirma que a recusa específica do diagnóstico autenticado anterior tenha desaparecido. Não publicar credenciais nem contornar decisões de segurança.

## Critério final de aceitação

Um cliente novo, sem instalação nem configuração adicional além do Jellyfin oficial, abre a app, introduz `https://serveriptv.duckdns.org`, username e password Mega OTT, vê **automaticamente só a sua subscrição**, reproduz conteúdos autorizados com imagem e som usando a reprodução nativa do Jellyfin e o processamento FFmpeg na VPS quando necessário, e perde/recupera acesso conforme o painel Mega OTT. Repetir com pelo menos duas contas diferentes e clientes de cada plataforma de destino (Android, Android TV, iOS, Windows, Samsung Tizen e LG webOS). Verificar recursos, cache temporária e ausência de armazenamento permanente de media. Não confundir autorização da nova arquitetura com implementação ou instalação concluídas.

**NÃO DESVIAR DESTE OBJETIVO PARA CORREÇÕES APENAS ANDROID, PAINÉIS NOVOS OU REINSTALAÇÃO DO PINK IPTV.**

