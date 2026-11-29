Warning: truncated output (original token count: 38314)
Total output lines: 725

# BOOTSTRAP — VivoAPK / Jellyfin / Mega OTT

## Migração visual nativa autorizada e em implementação — 29/11/2026

O utilizador autorizou avançar com TV/Filmes/Séries nativos e ferramentas REA/Ferrari.
Ver [estado técnico e portas de aceitação](docs/NATIVE_PRESENTATION_20261129.md).
Há código opt-in `NativePresentation=false` para entidades e coleções nativas,
imagens autorizadas e EPG. Os testes de consultas nativas, navegação de temporadas/
episódios e recusa de IDs alheios já passaram com duas contas sintéticas; o gate
visual completo ainda falhou e está a ser corrigido. Não confundir estes avanços
com instalação ou acabamento final: backend38e/pluginb24 continuam em produção.
Não instalar esta migração antes de validar interface, media, isolamento, scan/
restart, catálogo grande e rollback de metadados/permissões. Preservar PINK/backups.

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

**Produção: plugin `9a9e19756d95f2008caa766f2357d9b81695cdd3`, backend `8f7acfd0e3265e845a4413b6cbc5842106d439d0`.** DLL SHA256 `5cf81f4c8b41ac3b3111b416da5fc894bf9003f985191226f9298085adc075a8`. Instalação r293 [46134394675](https://github.com/martaxi-boss/VPS/actions/runs/46134394675): transação committed, administrador/chaves/serviços protegidos preservados, sem troca do backend. Backup privado `native-upgrade-20261128-live-ts`; reversão com os nove payloads reais passou em r291 [46133209805](https://github.com/martaxi-boss/VPS/actio…18314 tokens truncated… 401. Nenhuma mensagem enviada ao fornecedor. Não pedir credenciais novamente nem reconstruir login/DNS/catálogo. A missão de diagnóstico não equivale à conclusão do projeto.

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

