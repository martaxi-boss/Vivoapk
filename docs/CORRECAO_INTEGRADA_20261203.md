# Correção integrada das lacunas — 03/12/2026

## Controlo de pedidos HTTP de media — novo candidato, CI pendente

- A CI anterior [#47192431521](https://github.com/martaxi-boss/Vivoapk/actions/runs/47192431521) passou no commit 15e11fe14d4b3e56feb554750d642bb6a50b4698; teste EXACT_SOURCE_RENEWAL_PERSONAL_DATA=PASS, 12 pesquisas concorrentes sem pg_trgm: mediana 190,18 ms, máximo 551,11 ms. Pacote anterior #15769237592, SHA256 e79a494dcf1fe0bdb2b57552534fb81009c42879f41d61190c60f0f54e462173. É evidência histórica, não promovível.
- Mantida a reserva nativa por versão/feed; acrescentada admissão por subscrição a cada abertura de media, incluindo cache/ranges, Direct Play, feed de TV, HLS/DASH, verificações de origem e loopback FFmpeg/ffprobe. O menor limite positivo conhecido entre as origens ativas é aplicado ao grupo. Uma resposta mantém a vaga até EOF/fecho; a espera é limitada a 2 s e revalida o direito. Cancelamento fecha o corpo antes de libertar a vaga. O cache de ficheiro comercial não abre ligações paralelas nem conserva uma ligação ociosa; os bytes e codecs continuam no mecanismo original.
- Fonte comercial removida ou não autorizada é recusada; o namespace UUID reservado não admite redirecionamento ao cliente. Testes novos: handlers HTTP simultâneos entre duas origens, pedido do mesmo ficheiro e cache/Range, independência de subscrições, libertação por EOF, revogação/remoção e limite mínimo no PostgreSQL.
- O limite mede pedidos de media iniciados por este processo (não sockets TCP ociosos, sessões fora do VivoAPK ou contagem interna do fornecedor). Não limita chamadas de catálogo/autenticação nem constitui validação real de HLS, FFmpeg ou Mega OTT. Sem novas tabelas/serviços ou instalação na VPS. **NO-GO VPS**, exige CI, smoke exato, testes reais autorizados e decisão expressa.

## Intervenção complementar — CI aprovada, pacote histórico

- A limpeza nativa remove os itens e as fontes, mas user_data e playback_history usam os identificadores nativos sem FK para items. Na renovação de uma fonte removida o UUID aleatório tornava os dados anteriores invisíveis. A criação privada verificada passa a derivar um UUID opaco da chave nativa, proprietário e endereço Xtream exato, sem tabela adicional nem catálogo retido. O identificador não é aceite do cliente; o percurso exige conta comercial e fonte confinada/initialmente desativada. Uma origem ou credenciais diferentes mantêm outro namespace: não transferir histórico entre DNS ou assumir que IDs do fornecedor coincidem.
- O teste HTTP comercial usa cifragem, remove as duas fontes com CleanRemoved, verifica catálogo retirado e reabre a mesma conta e origens. Deve demonstrar favoritos de filme/série/TV e contagem/posição do filme, IDs iguais, token antigo recusado e nenhuma transferência para o outro DNS.
- O teste de escala acrescenta quatro leitores concorrentes (12 pesquisas) com termos amplos e seletivos, sem pg_trgm no PostgreSQL descartável; compara páginas/contagens e mede latência. Não implica alteração global do PostgreSQL ou uma garantia de desempenho real.
- A quota de ligações físicas continua dependente da medição dos percursos de reprodução com o fornecedor autorizado; a reserva lógica por versão/entitlement não equivale a uma contagem de sockets HTTP. Não declarar aceitação real nem promover o artefacto anterior. **NO-GO VPS**, dois tokens/cofres e serviço existente preservados. 

## Evidência histórica — candidato residual validado no GitHub (03/12/2026)

- Código `526799332033c550b81c1f2361e7abdcfd678ffb`, [CI #47187007975](https://github.com/martaxi-boss/Vivoapk/actions/runs/47187007975) success em native, postgres16 e package, incluindo os novos testes e a suite original.
- [Pacote #15766996957](https://github.com/martaxi-boss/Vivoapk/actions/runs/47187007975/artifacts/15766996957), ZIP 22383799 bytes, SHA256 `9036b9070bb702406cf509dad91e3c40b8dbed314e20fb197fc2a86ad1646eb7`; ELF amd64 62722208 bytes, SHA256 `60f26341f2837cc192817cc454891ae6f580ee5e066fa4d17c2a29cc4a1e5cf4`; versão 0.101.1-vivoapk.52679933. [Smoke #47191061322](https://github.com/martaxi-boss/Vivoapk/actions/runs/47191061322), job 144556396488, success: ZIP e manifestos verificados, dois arranques, identidade persistente, Web oficial, isolamento de schemas antigos, encerramento limpo e DISPOSABLE_STATE_REMOVED=PASS. Auxiliares temporários retirados da árvore vigente; evidência preservada no commit `140ee983cefb44fcd72d5461adb8819691a51124`.
- Catálogo privado sintético: 163466 filmes, 65713 séries e 7611 entradas TV, importação 13,302690057 s, base SQL 131759127 bytes, RSS máximo 427524 KiB. Pesquisa nativa contada por termo seletivo sem pg_trgm: filme 52,721859 ms e série 32,133729 ms, ambos total=1. São medições de fixture em runner, não latência de todos os termos, concorrência de produção ou medições VPS.
- PASS: TestVivoAPKRevocationDuringCatalogueCOPY (revogação com e sem renovação); TestVivoAPKPrivateCatalogue (marcadores de credenciais em tabelas do fixture, remoção das fontes e conta preservada); TestSubscriptionArtworkHTTP (filme, série e canal, duas origens, acesso por tag e autenticação, logout e revogação); TestSubscriptionQuotaAcrossOrigins (reserva e libertação lógica).
- **NO-GO VPS:** resta validar contagem de ligações físicas simultâneas e libertação no fornecedor autorizado, exposição de segredos fora dos percursos e marcadores cobertos, retenção de favoritos/histórico numa renovação com remoção/recriação de fonte, pesquisa com termos comuns e concorrência, EPG e reprodução reais e os cinco clientes oficiais. O smoke não testa o fornecedor nem aplicações reais. Nenhuma escrita na VPS, tokens/cofres e serviço existente preservados. Não promover pacotes históricos nem avançar sem autorização expressa e critérios de aceitação.

Estado: **CI residual consolidada e arranque isolado do candidato 52679933 aprovados. Aceitação comercial/real incompleta. NO-GO VPS.**

## Evidência consolidada — 03/12/2026

- Código candidato `278fc691d1327593f705bd824c5651c4c832ba87`, [CI #47174062949](https://github.com/martaxi-boss/Vivoapk/actions/runs/47174062949): native, postgres16 e package concluídos com success. Todos os passos de integração com role restrita, regressões originais e FFmpeg pinado passaram. A correção em reach_test.go recuperou a compilação dos quatro testes originais sem os eliminar.
- [Artefacto #15760244012](https://github.com/martaxi-boss/Vivoapk/actions/runs/47174062949/artifacts/15760244012), ZIP 22382585 bytes, digest reportado pela CI `d507830401167631080fd4e8948828338f2496bfac75342083d1b66b78922160`. Manifesto do binário, SOURCE_COMMIT, UPSTREAM_COMMIT, LICENSE e ACCEPTANCE verificados no empacotamento; versão 0.101.1-vivoapk.278fc691. Verificação independente do ZIP, de todos os manifestos e do executável concluída: ELF amd64, 62722208 bytes, SHA256 `e50e6c3475519c4961d12c969d3a67656d6f34b7a32b79e9dcf91a5c6ac41040`.
- Teste de fonte privada diferida: 163466 filmes, 65713 séries e 7611 entradas TV, 13,311719785 s, base PostgreSQL 131783703 bytes, RSS máximo 410640 KiB. Dados e origem sintéticos no runner; não representam medição VPS ou tempos reais Mega OTT.
- Testes explícitos aprovados: ciclo de vida, variantes, rotação e reabertura, backoff/restart, sessão nativa, fontes por dispositivo, revogação de pedido, HLS selado, publicação diferida, catálogo privado, quota lógica entre origens, assinatura de imagem, Retry-After de autenticação, schema isolado e guarda de backup.
- [Smoke #47185616310](https://github.com/martaxi-boss/Vivoapk/actions/runs/47185616310) concluído success; job 144536628979. Pacote exato e Web/FFmpeg pinados, egress externo bloqueado, role restrita, dois arranques, identidade persistente, sentinelas antigas preservadas, encerramento limpo e DISPOSABLE_STATE_REMOVED=PASS. Auxiliares one-shot preservados no commit `548d466c248950cf3ed14159340fa8140b5eb77b`. Sem VPS, credenciais reais ou alteração ao código do pacote.

## Revisão residual pós-CI

- A prova da cifragem lê todos os URLs de `iptv_entries` do catálogo sintético; o fluxo de saúde guarda hash do endereço. A cobertura não constitui inspeção exaustiva de tabelas derivadas e logs com todos os tipos de dados de origem.
- `TestSubscriptionQuotaAcrossOrigins` prova a reserva lógica partilhada e isolamento entre subscrições, não o número de ligações físicas simultâneas num fornecedor durante Direct Play/HLS/FFmpeg, sobretudo pedidos simultâneos da mesma versão. Não declarar esta prova completa.
- `TestSubscriptionArtworkTag` prova assinatura, âmbito de item e expiração; a implementação consulta dispositivo/sessão e autorização da fonte e emite cache privado no-store. Falta ensaio HTTP integrado de cartazes/logos antes e após logout/revogação/restart e entre fontes/clientes.
- A publicação faz revalidação após COPY e bloqueia o proprietário até commit; falta teste dedicado com revogação concorrente durante COPY. O teste de escala termina a subscrição depois da publicação, não durante.
- O teste de ciclo de vida usa o registo nativo de contas em PostgreSQL, mas fonte simulada; falta provar retirada real de fontes e retenção de favoritos/histórico/renovação no catálogo SQL nativo. Falta medir latência e planos de pesquisa sem pg_trgm com o perfil de role realista.
- Permanecem pendentes ensaio em dispositivos reais, EPG e reprodução Mega OTT autorizada; não promover o artefacto nem preparar VPS antes de resolver os bloqueios aplicáveis ao GitHub e obter autorização expressa.


## Intervenção residual — implementação validada na CI e smoke

- Corrigida a corrida de revogação/renovação na atualização nativa: a geração da autorização (`subscription_epoch`) observada antes do download tem de corresponder à geração antes e depois do COPY; falhas antigas não devem alterar o backoff de outra geração. Regressão no PostgreSQL descartável bloqueia o COPY com advisory lock e revoga/renova durante a transação.
- Novos ensaios obrigatórios: pesquisa nativa com e sem nomes aprendidos pelo mesmo mecanismo SQL (medição sem extensão pg_trgm em base descartável), inspeção de tabelas derivadas com credenciais sintéticas, retirada SQL da fonte expirada preservando conta e recusa do token anterior; cartazes/logótipos por HTTP nas duas origens, tags, sessão, logout e revogação. A quota lógica acrescenta libertação após Stop; não confundir com contagem de ligações físicas reais.
- A nova CI e o smoke exato passaram; os resultados constam da evidência vigente. O executável 278fc691 é apenas histórico. Mantém-se **NO-GO VPS**.

## Contrato preservado

Jellyfin original, login em https://serveriptv.duckdns.org com username/password Mega OTT fornecidos pelo cliente. DNS normal e Samsung/LG descobertos apenas pela autorização individual. Sem redirect do cliente à origem, outro servidor/player, API alternativa, alteração de tokens ou preparação da VPS. Polyfin v0.101.1 permanece o núcleo. O PostgreSQL existente será utilizado com o schema dedicado e permissões mínimas, apenas após autorização.

## Delta e validação

| Lacuna da auditoria | Implementação candidata | Evidência a obter |
|---|---|---|
| URL Xtream em claro em iptv_entries | Cofre nativo AES-GCM; abertura em leitura, replay e saúde; rejeição de arranque comercial com registos antigos em claro | Fonte privada diferida, inspeção SQL, recuperação do endereço e update de saúde |
| Quota normal/Smart TV | Reserva nativa partilhada pelo proprietário comercial; limite da autorização e do fornecedor; VOD e manifestos/segmentos sujeitos à reserva | Teste entre origens e subscrições, mais regressões de feeds/FFmpeg; confirmar ligações físicas simultâneas na aceitação |
| Imagens sem autorização | Tags autenticadas com âmbito de item, dispositivo e tempo; verificação da sessão e do acesso à origem; sem cache HTTP pública | Teste de alteração de tag/item/expiração; verificar revogação efetiva e clientes que carregam imagens anonimamente |
| Catálogo privado em escala | Fonte pessoal diferida, fixture confinada apenas injetada em testes, cifragem, login nativo, refresh e verificação de cardinalidade | 163466 filmes, 65713 séries e 7611 entradas sintéticas de TV (fixture); medir duração, RSS e base SQL |
| Revogação durante publicação | Verificação final e bloqueio da linha do proprietário comercial durante commit do catálogo | Regressão de autorização e transação; comprovar corrida de revogação durante COPY |
| Retry-After na autenticação | Encaminhamento de 429/503 ao backoff persistente existente | Teste de recusa de autenticação e de persistência/restart |
| Retirada de catálogo | Após revogação definitiva/expiração, desativação e retirada das fontes do utilizador, usando limpeza nativa; não apagar conta; omitir identidades já sem fontes e sessões da revalidação periódica | Teste de ciclo de vida; verificar retenção dos favoritos/histórico e renovação |
| Cache de imagens | Desativada a pasta de cache/aquecimento de imagens em modo comercial; conserva mecanismo nativo de cache RAM limitada | Regressões de cartazes e logos; medir ocupação e respostas |

Não se alteram os testes anteriores para os fazer passar. A suite consolidada mantém Contract/Media, race detector, PostgreSQL 16 no runner e FFmpeg oficial pinado. O teste de escala antigo é substituído por uma via mais exigente de igual cardinalidade, não reduzida. Novos testes explícitos são obrigatórios no gate restrito.

## Limites que não podem ser confundidos com aprovação

- A cifragem referida cobre a coluna URL de entradas de canais identificada na auditoria. Testar também todos os demais campos e logs derivados antes de certificar ausência de segredos. A guarda de arranque recusa dados históricos em claro: nenhuma migração destrutiva desses dados é autorizada.
- Reserva lógica nativa comum a uma versão não é ainda prova de que um fornecedor conte sondagens, ranges e segmentos como uma única ligação física. Testar concorrência, mudança de DNS, Stop e libertação com o fornecedor autorizado.
- Tags de imagens sem cabeçalhos são capacidades temporárias e revogáveis associadas ao dispositivo; aceitação real nas cinco plataformas e testes completos de isolamento/revogação continuam obrigatórios.
- Confirmar transição de estados de catálogo em primeiro login e rotação sem truncamento, latência de pesquisa na escala real e preservação de dados pessoais após retirada/renovação; nenhuma alteração global a PostgreSQL ou índices opcionais sem autorização.
- Não se executou Mega OTT real, apps oficiais reais, VPS nem recuperação de produção. SHA256 e smoke isolado obtidos; concluir revisão residual e comparação com Polyfin antes de decidir o próximo gate. Não reutilizar o pacote histórico. Aprovação explícita para qualquer preparação da VPS.
