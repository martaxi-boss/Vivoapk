# Gate único de entrega — VivoAPK

**Estado consolidado — 04/12/2026, 11:16 UTC:** produção c08eab1 ativa e confirmada; aceitação Android parcial (filmes, séries, áudio e legendas funcionais; Replay em reprodução). Canais/Programas bloqueados, paginação ordenada VOD limitada a 50.000, EPG/metadados e restantes clientes pendentes. Correção Live TV 8493d4a em validação, não instalada. [Auditoria consolidada](AUDITORIA_CONSOLIDADA_20261204.md).

**Atualização — primeira aceitação Android:** login/importação e reprodução VOD/Replay observados; áudio e legendas testados; Canais e Programas bloqueados, qualidade pendente. [Evidência e diagnóstico](ACEITACAO_ANDROID_20261204.md). As medições de arranque abaixo são históricas.

**Atualização 04/12/2026:** pré-instalação e instalação técnica concluídas. [Recibo pós-instalação](POS_INSTALACAO_20261204.md) confirma 13/13 checks. As duas secções de preparação abaixo são históricas para esta versão, não ordens a repetir. Executar somente os testes reais autorizados ainda pendentes.

## Antes de qualquer escrita VPS (auditoria de leitura solicitada pelo proprietário)

1. Verificar o [manifesto único](CANDIDATO.json), a árvore nativa e os resultados das duas execuções aprovadas. O workflow de consolidação valida novamente a identidade e preserva os ZIP, sem recompilação, sem acesso à VPS e sem declarar produção. Confirmar o [recibo](RECIBO_CONSOLIDACAO.json), retenção efetiva e hashes internos do artefacto #15825234795. Se expirado ou divergente, parar; não usar automaticamente outro pacote.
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

Resultado por teste: PASS / FAIL / NOT_RUN com prova. Nenhuma certificação real existe nesta consolidação. Sem autorização expressa, não executar a secção de preparação. Nunca promover uma versão alternativa só porque a aprovação expirou.
