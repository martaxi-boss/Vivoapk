# Smoke exato — atualização e recuperação 04/12/2026

Execução isolada em runner GitHub, sem acesso ao runtime da VPS. Novo candidato 0587a3fcfad2b11eecb59a10f0a347342b3febdf, CI 47332377424 SUCCESS em native/postgres16/package. Artefacto 15841484344, ZIP SHA256 6816275affb92ed296366006e89d1706cdedeca747a6a182579123dde86411d9. Não recompilar.

Reutiliza a validação de arranque anterior, mas confirma também a passagem do binário exato atualmente instalado c08eab1a6a01437e3be9d70e17915c0b487157ec (artefacto 15800365917, SHA256 d15270330531a9c9c99e6be180ed8dbe37c584630efce64a8334c0ca98a9d5ae) para o novo, reinício do novo e retorno ao antigo no mesmo schema e estado de teste. Valida checksums internos dos dois pacotes, identidade persistente, as oito migrações e respetivo ledger inalterado, Web oficial e FFmpeg pinados, restrições de rede e privilégios, sentinelas e remoção de estado descartável. Sem credenciais reais, alterações de produção, deploy ou promessa de aceitação real. Rollback do fixture não equivale à certificação do rollback na VPS com dados de produção.

A execução tem de passar antes de preparar a atualização autorizada. Candidato novo continua separado da produção.