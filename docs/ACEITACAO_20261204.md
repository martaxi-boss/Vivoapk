# Gate único de entrega — VivoAPK

**Estado vigente — 04/12/2026, 13:08 UTC:** `0587a3fcfad2b11eecb59a10f0a347342b3febdf` instalado e ativo; árvore nativa `9bf468a475a8a7e2ca6c0d4fd86d505a01d3db9a`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47332377424), [smoke exato upgrade/rollback](https://github.com/martaxi-boss/Vivoapk/actions/runs/47337868228), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47338860434), [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47339280087) e [higiene pós-atualização](https://github.com/martaxi-boss/VPS/actions/runs/47340844349) SUCCESS. Resultado REA interno exit 0/pass=true, 15/15 checks, nenhum staging, 0 mutações. Aceitação real da versão 0587a3f ainda NOT_RUN.

A instalação e a higienização técnica estão confirmadas; não repetir esta preparação. A aceitação real 0587a3f permanece por fazer. Para qualquer futura escrita VPS, seguir os gates abaixo, com autorização expressa e novo candidato exato.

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
