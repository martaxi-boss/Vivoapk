# Gate único de entrega — VivoAPK

**Estado vigente — 04/12/2026, 14:13:13 UTC:** `be7dbdfe4107374798d5e98710dce01a3b222cd2` instalado e ativo; árvore nativa `0db125bb10e330c6150788344939612316c3e481`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47344528416), [smoke exato](https://github.com/martaxi-boss/Vivoapk/actions/runs/47350709501), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47351361002), [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47351529227) SUCCESS. REA artefacto 15848373901, pass=true, 9/9 verificações; SHA256 binário ativo `2193b39fbd310b3c4da2095e68a519c6847c2041413acf87fd02318e8528ba85`; identidade, configuração, ledger, recuperação e contagens preservados (1 cliente/1 dispositivo, 163517 filmes, 65748 séries, 7611 canais, 199249 programas); temporários de entrega removidos. Sem nova instalação autorizada. Aceitação real be7dbdf NOT_RUN.

A instalação técnica e limpeza dos temporários da atualização estão confirmadas; não repetir esta preparação. A aceitação real be7dbdf permanece por fazer. Para qualquer futura escrita VPS, seguir os gates abaixo, com autorização expressa e novo candidato exato.

## Antes de qualquer escrita VPS (auditoria de leitura solicitada pelo proprietário)

1. Verificar o [manifesto único](CANDIDATO.json), a árvore nativa e os resultados das duas execuções aprovadas. O workflow de consolidação valida novamente a identidade e preserva os ZIP, sem recompilação, sem acesso à VPS e sem declarar produção. Confirmar o [recibo de alinhamento](RECIBO_CONSOLIDACAO.json), a release exata e hashes do [manifesto vigente](CANDIDATO.json). A [preservação histórica c08eab1](archive/c08eab1/RECIBO_CONSOLIDACAO.json) não é o pacote atual. Se expirado ou divergente, parar; não usar automaticamente outro pacote.
2. Inspecionar em leitura os relatórios/infraestrutura através do Ferrari/REA autorizado: serviço atual, espaço e limites RAM/CPU, PostgreSQL existente (role restrita, TEMP, schema dedicado), TLS/proxy loopback, WebSocket, Range, timeouts, logs sem credenciais, hashes do executável e Web/FFmpeg, configuração privada e recuperação. Não criar pedido de escrita, não aceder ao conteúdo de cofres/tokens, não tocar noutros projetos. Evidência antiga não substitui verificação atual.
3. Defeitos demonstrados de código são bloqueantes; não reabrir componentes que passaram sem evidência nova. Limites de comportamento que só podem ser testados em produção controlada ficam na aceitação abaixo. Não chamar a estes testes já realizados nem aprovar instalação por inferência.

## Somente após autorização expressa de preparação/instalação

Usar o mecanismo Ferrari/REA autorizado, com um candidato exato e rollback verificado. Preparar apenas schema/estado/configuração dedicados no PostgreSQL e serviço já existentes. Preservar o serviço anterior e recuperação privada; não copiar catálogo inteiro, não mover segredos para Git, não criar outro servidor ou apagar dados de terceiros. Falhar em segurança perante divergências e restaurar a versão anterior se a substituição não passar.

## Aceitação real única e integrada

| Verificação | Evidência exigida |
| --- | --- |
| Login/seleção DNS | Apps oficiais Android, iOS, Windows, Samsung, LG; mesmo username/password da subscrição; DNS correto, nenhuma origem/credencial no cliente. Expiração, renovação, password inválida. |
| Primeira publicação | Abertura da home antes e depois do catálogo completo; LibraryChanged/atualização da app ou reabertura suportada; sem apresentar catálogo parcial; medir primeira importação e consultas. |
| Catálogo | TV, guia quando fornecido, categorias, cartazes, filmes, séries, episódios, pesquisa/paginação; refresh 12 h, retirada e falha transitória. |
| Estado pessoal | Favoritos/retoma entre origens iguais com equivalência conhecida, sem fuga de IDs ou falsa associação para origens divergentes. |
| Media e quota | Contas autorizadas com quota 1/2/3 conforme fornecedor, duas origens atribuídas; Direct Play/remux, conversão necessária, TV/filme/episódio, troca/seek/Stop, reconexão, expiração/revogação, libertação efetiva. Medir arranque, bitrate/resolução, buffering e concorrência; não aumentar quota ou reduzir qualidade para passar. |
| Recursos e higiene | Base/tabelas/índices/WAL atribuível, cache/temporários, pico de RAM/CPU/disco e rede sob uso; limpeza após Stop/restart e manutenção PostgreSQL. 2 GB é cache de leitura, não teto absoluto. |
| Segurança/recuperação | HTTPS, isolamento entre contas, rotas privadas, segredos, serviço e demais projetos intactos; rollback verificado e limpeza apenas de resíduos próprios autorizados. |

Resultado por teste: PASS / FAIL / NOT_RUN com prova. Nenhuma certificação real da versão 0587a3f existe nesta consolidação. Sem autorização expressa, não executar a secção de preparação. Nunca promover uma versão alternativa só porque a aprovação expirou.
