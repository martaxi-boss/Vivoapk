# BOOTSTRAP — contrato operacional único

Vigente em 13/12/2026. O estado atual encontra-se exclusivamente em [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md). Os JSON de produção e validação são a fonte de verdade; não copiar instruções de commits, pedidos ou relatórios históricos.

## Arquitetura e limites

- Repositórios: `martaxi-boss/Vivoapk` (main único) e `martaxi-boss/VPS`. Cliente Jellyfin original → HTTPS/Nginx/DuckDNS em `https://serveriptv.duckdns.org` → núcleo Polyfin → Mega OTT/Xtream autorizado.
- Núcleo único: `third_party/polyfin-core/cmd/polyfin`. Base Polyfin v0.101.1, MIT; referência de evolução v0.116.0. Reutilizar os mecanismos originais de importação, SQL, pesquisa, categorias, paginação, metadados, atualização, sessões, negociação de formatos, reprodução e limpeza. Comparar por blobs e testes antes de alterar.
- Adaptar apenas autenticação e autorização comercial, descoberta de origem, isolamento e quotas e as incompatibilidades comprovadas. Não reintroduzir o backend anterior, duplicar importadores, instalar outro servidor/leitor/APK ou alterar componentes partilhados.
- Preservar login Mega OTT, API `subscription_read`, tokens/cofres atuais, pesquisa exata por username/ID, descoberta de DNS por subscrição e por dispositivo, validade/expiração/revogação, rotação de token e quota. Não exigir `user_read`, substituir a password do cliente pela da API, inventar subdomínios, divulgar credenciais ou contornar recusas do fornecedor.
- Nginx/TLS/DuckDNS, certificados, Web/FFmpeg oficiais, PostgreSQL isolado e privilégios mínimos permanecem protegidos. Usar exclusivamente os mecanismos autorizados GitHub Actions/Ferrari/REA; não contornar guardas.

## Produto

Três painéis únicos: TV ao vivo (Canais, sem Programas), Filmes, Séries. Ordem e categorias da origem, paginação integral, pesquisa, favoritos, Continuar a ver, imagens e temporadas/episódios; Atualizar único com ícone circular. Perfil comercial sem EPG, Replay, gravações, agendamentos, playlists ou A seguir no ecrã inicial. Não duplicar títulos, apagar por nome, alterar IDs ou ativar serviços ocultos. Manter as capacidades nativas partilhadas sem as ativar no perfil comercial.

Atualização automática de 12 h, mais atualização autenticada por dispositivo; usar refresh/Backoff/Due original (5 min, 15 min, 1 h, Retry-After). Atualização atómica, exclusão de registos obsoletos, retenção do último catálogo completo apenas enquanto autorizado. Não guardar media, segredos em claro ou imagens em massa. Compartilhar dados entre origens somente com equivalência e autorização comprovadas. Margem indicativa de 2–3 GB por catálogo distinto, medir PostgreSQL/índices/WAL e autovacuum; não truncar catálogo nem executar VACUUM FULL sem autorização.

Cache: perfil Off; leitura de ficheiros 2 GB; persistência e retenção adicional 0 dias; Live TV buffer 0 minutos; pré-carregar próximos episódios e ficheiros completos desativado. Limpar segmentos e temporários próprios conforme o mecanismo original. Não apagar cache ativa, cofres, configurações ou recuperação. Direct Play/cópia/remux antes de transcodificar; preservar resolução, bitrate e áudio da origem quando compatíveis.

## Trabalho e publicação

1. Ler manifesto instalado, pedido vigente e último resultado real antes de iniciar. Só um candidato/pedido de cada vez. Não reexecutar pedidos concluídos.
2. Investigar causa, comparar mecanismo upstream e testar regressão. Partir da última revisão aprovada completa, incluindo fixtures e workflows, não só da árvore Go. O recibo de candidato aprovado não instalado fica em docs/VALIDATED_RELEASE.json e é consumido na consolidação após a instalação verificada. Criar docs/PENDING_RELEASE.json só para um candidato novo e retirar após publicação confirmada.
3. Antes de lançar CI, comparar o diff cumulativo inteiro: código, testes, workflows, scripts, dependências e manifestos. O gate automático verify_candidate_contract.py exige implementação MP4, fixture positiva por hash fixado e igualdade de toda a árvore .github com main; não existe ramo de expectativa negativa. Mudanças deliberadas ao teste exigem nova prova, atualização explícita do hash e testes negativos do gate. Native CI só recebe o candidato exato através do fluxo canónico; a versão instalada é verificada pela auditoria de alinhamento, sem recompilação.
4. Gate integral: dependências pinadas, build, race detector, PostgreSQL 16 restrito, FFmpeg oficial, provas de media/Range/seek/Stop, contrato, segurança, escala, smoke e rollback; publicação com hash exato. CI verde não equivale a instalação. Instalar exclusivamente com autorização e recuperação verificável; manter main alinhada com a versão instalada.
5. Higienização no mesmo trabalho: remover código, fixtures, YAMLs, pedidos, ligações e documentação substituídos; não deixar ramos, diretórios ou ensaios obsoletos na árvore ativa. Manter apenas recibos e manifestos necessários à recuperação/proveniência e as suítes de regressão atuais. Não reescrever histórico nem eliminar evidência/rollback indispensável. Não mexer em outros projetos.
6. Depois da validação, auditar alinhamento do binário/árvore, caminhos, serviços, recursos, PostgreSQL e Web local/pública. Testar Jellyfin real em Android, iOS, Windows/macOS e TV, áudio, legendas, transições e libertação de ligações. Declarar pendente o que não foi comprovado.

## Requisitos físicos pendentes

- MOV_TEXT/TX3G em filmes e episódios no Android integrado e Web oficial; controlo MKV/SUBRIP, 12 faixas e duas faixas de áudio, quota 1, MP4 longo/esparso, troca de faixa e qualidade. Não retirar FillSubtitles comercial sem prova equivalente.
- Orientação móvel em paisagem por defeito na abertura, navegação e reprodução, com escolha persistente e reversível, proporções corretas; não afetar TV/desktop. Usar preferência oficial do Android quando disponível. A rotação antes da ligação ao servidor não tem mecanismo comprovado no APK intacto; não forçar CSS ou criar APK próprio. Estudo/ensaio anterior não integrado foi retirado da árvore operacional.
- Comparação final com Polyfin e aceitação física conforme [PARIDADE_POLYFIN.md](docs/PARIDADE_POLYFIN.md).
