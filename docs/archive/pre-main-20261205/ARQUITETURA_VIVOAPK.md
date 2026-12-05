# Arquitetura VivoAPK — contrato consolidado

Apps Jellyfin originais (Android/iOS/Windows/Samsung/LG) ↔ HTTPS/Nginx/DuckDNS ↔ único serviço VivoAPK (núcleo Polyfin v0.101.1 integrado) ↔ Mega OTT/Xtream autorizado. PostgreSQL existente, schema dedicado vivoapk_native, role restrita. Sem Jellyfin Server/Polyfin separado, outro leitor, APK ou painel.

- Um ID imutável de subscrição; DNS normal ou Smart TV selecionado no login e vinculado à sessão; quota agregada. Não expor origem/credenciais; seleção pela identificação do cliente, não atestado de hardware.
- Catálogo SQL nativo, categorias/paginação/pesquisa, importação inicial diferida e publicação atómica, atualização 12 h, revalidação 15 min e revogação. Notificação LibraryChanged; a primeira vista espera até 3 s e pode estar vazia até à publicação. Detalhes comerciais TTL 12 h. EPG temporário/atómico e Replay nativo.
- Dados físicos iguais reutilizados apenas quando equivalência e autorização são comprovadas; IDs e rotas permanecem por origem; favoritos/retoma são projetados sobre equivalentes conhecidos, sem inventar IDs ou equivalências.
- Cache de leitura Off/2 GB, retenção/timeshift zero, sem preloads completos/próximos episódios; Direct Play/cópia/remux antes de conversão; bytes passam pela VPS; HTTP na origem só explicitamente autorizado e não cifrado por DuckDNS. Sem gravação, backups nativos, trickplay, capítulos ou downloads convertidos.
- A árvore nativa ativa é byte a byte a da fonte 9d7bafc validada; o bridge antigo não integra a árvore consolidada nem o pacote. [Manifesto](CANDIDATO.json), [estado](ESTADO_PRODUCAO.md), [aceitação](ACEITACAO_20261204.md). Instalação técnica confirmada; [aceitação real pendente](POS_INSTALACAO_20261204.md).
