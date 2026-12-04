# VivoAPK — pacote, arranque e pré-gate VPS (03/12/2026)

> **HISTÓRICO — NÃO EXECUTAR.** Estado e decisões desta revisão foram substituídos pela [auditoria de 04/12/2026](AUDITORIA_ALINHAMENTO_20261204.md), pelo [BOOTSTRAP](../BOOTSTRAP.md) e pelo [estado efetivo](ESTADO_PRODUCAO.md). Evidências anteriores preservadas abaixo; não são instruções vigentes nem autorização VPS.

**Decisão: pacote e arranque validados; pré-gate de infraestrutura realizado em leitura; instalação NÃO AUTORIZADA.** O serviço existente continua ativo. Nenhum ficheiro, serviço, schema, cofre ou configuração de produção foi modificado nesta fase. A próxima operação de escrita requer autorização expressa e mecanismo Ferrari/REA autorizado.

## Proveniência e validação independente

- Código aprovado: 99191d8c53fdfb0912ddf870cbee97fd99e278f3, CI [#47156975081](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081).
- Artefacto amd64 [#15754165940](https://github.com/martaxi-boss/Vivoapk/actions/runs/47156975081/artifacts/15754165940), ZIP 22363759 bytes; SHA256 30b38d132b3cd11ac2c3731303ab2a5af296c90f8a00108c6b6bf8013639332a.
- Executável ELF amd64: 62685344 bytes, SHA256 e32600ae5b68b18d9a435d0cffd7e66850b98226a54819ccf2b7270b288321a9; versão 0.101.1-vivoapk.99191d8c. Verificados manifesto, todos os hashes, SOURCE_COMMIT e UPSTREAM_COMMIT.
- Web oficial [#15556704676](https://github.com/martaxi-boss/Vivoapk/actions/artifacts/15556704676), ZIP SHA256 0f09534aa80a413768a9c687a80d76c37d54a7229788823a355a4c4c3565d3a0 e manifesto WEB_SHA256SUMS integralmente verificado no runner; FFmpeg/FFprobe pinados 9.1-7-gb19b76de55, arquivo SHA256 85073619134aceab23f39b27e60fc7fed27a59e15b40ad12555b172bf4b595a5.
- [Smoke #47163294102](https://github.com/martaxi-boss/Vivoapk/actions/runs/47163294102), success 17:31:35 UTC; job 144456392811. Executou o binário original sem recompilar, utilizador não privilegiado, PostgreSQL 16 descartável com role sem CREATE DATABASE/ROLE, superuser ou bypass RLS; egress externo bloqueado para o processo. Apenas credenciais de fixture. Dois arranques, healthz, System/Info/Public, identidade persistente, Web oficial, recusa anónima da API privada, superfície admin bloqueada, ledger de três migrações e sentinelas dos schemas antigos intactas. Encerramento limpo e DISPOSABLE_STATE_REMOVED=PASS.
- Tentativa anterior [#47163019619](https://github.com/martaxi-boss/Vivoapk/actions/runs/47163019619) falhou antes do arranque por permissões de travessia da pasta home do runner. Corrigido somente o caminho do teste em b149ac3b589e63f48ad787627510ae3679e4fa6f; nenhum byte do candidato alterado. O runner descartável dessa tentativa também foi limpo.

## Inspeção real de infraestrutura

Evidências [REA #47163199807](https://github.com/martaxi-boss/VPS/actions/runs/47163199807), artefacto 15754713488, e [REA #47163638914](https://github.com/martaxi-boss/VPS/actions/runs/47163638914), artefacto 15754627107. Ambos com relatório interno pass=true, mutations=0, installation_authorized=false. São inspeções, não testes de aceitação de clientes.

| Elemento | Evidência |
| --- | --- |
| Runtime atual | Bridge a0f085a85c69ae7fd1e05732dfe021edf9030a04, 14704800 bytes; hash 18f444a09e07ece0d6b3f8307257ddbdfef522485cbbc19066ede8443550c1fc corresponde ao binário em execução e ao recibo; serviço ativo, NRestarts=0 |
| CPU/RAM/disco | x86_64; MemTotal 7937204 KiB; MemAvailable 6237528 KiB; serviço MemoryMax 2147483648 bytes; disco livre 30298656768 bytes |
| Projeto | 311468032 bytes alocados: connector 14741504, FFmpeg 228986880, Web 63184896, state 8192, sources 4096; cache/segments não encontrados nesses caminhos |
| PostgreSQL | 16.15, autovacuum on; base existente 126016535 bytes; schema vivoapk_catalog 117178368 bytes; role vivoapk restrita, TEMP permitido, CREATE global/public negado; pg_trgm ausente, não instalar extensão sem necessidade e autorização |
| Nginx/HTTPS | Descoberta local e HTTPS 200 com nome, endereço e identidade iguais. O primeiro verificador não reconheceu os upstreams nomeados; a segunda leitura confirmou duas diretivas proxy_pass resolvidas exclusivamente para loopback 18096, HTTP/1.1 e headers Upgrade/Connection definidos. Nenhuma alteração necessária na rota identificada |
| FFmpeg/FFprobe e Web | Ambos os executáveis presentes na versão aprovada; Web index presente. Manter as dependências existentes; não reinstalar globalmente. Hash FFmpeg 5688eddd74230bc53fcb3bf8c1f38b436c9c9b7ed32e916b03710fcf00ac8c3d; FFprobe 272c54aa7fa9a3661343c9e4c6c88543ad5f4e84187c3a3d848230d54e948aa7; index Web f8d7c4eb88b794b9e1de05dfe68da51283ebbdaf70717462400d17d47a186373 |
| Recuperação | Recibo e hash do bridge correspondem; snapshot cifrado 1185 bytes, privado; ambos ficheiros privados de configuração existentes, sem leitura de valores para o relatório; native-state ainda ausente. Unidade ProtectSystem=strict, PrivateTmp=yes, NoNewPrivileges=yes, diretório do projeto autorizado para escrita |

Hashes de referência sem segredos: unidade existente 7b84f0a15583c4266a71d7c0355d2cc562a930c7a72bbd043ed226aa36d5e91a; rota 8f100eebdc3ff0f7d02d34571436416af87c0568a7db9b5d4a0083237b027211; recibo 75313db68215e65e4497bdf59e6cd58b7418ab976e691af1909e1044f330c6ec.

## Preparação condicionada e recuperação — NÃO EXECUTAR sem autorização

Faltam apenas, no âmbito da infraestrutura inspecionada, duas preparações deliberadamente não executadas: schema vivoapk_native, que não existe, e configuração POLYFIN_* do candidato, que não está no ficheiro de ambiente atual. O pré-gate não autoriza produção nem certifica reprodução real. A ausência de pg_trgm não impediu o smoke; desempenho de pesquisa deve ser medido em aceitação.

1. Revalidar hashes do pacote, binário atual, unidade, rota e recibo; verificar espaço e serviço ativo. Se divergirem, parar sem mutações. Guardar cópia privada verificável do executável anterior, unidade, ambiente privado, recibo e estado cifrado (permissões originais; nenhum conteúdo secreto em logs ou Git). Manter snapshot de recuperação até aceitação real.
2. Após autorização, criar apenas schema vivoapk_native no PostgreSQL existente, proprietário vivoapk, search_path isolado e role existente restrita. Preservar vivoapk_catalog/public, não criar outra base/instância/role, não ativar backup/restore global. Usar socket local/peer; validar a ligação efetiva e a autorização antes do arranque.
3. Preparar diretório dedicado /srv/projects/Vivoapk/native-state com propriedade do serviço e permissões privadas, sem reutilizar o estado bridge. Configurar POLYFIN_DATABASE_URL com search_path=vivoapk_native, POLYFIN_LISTEN=127.0.0.1:18096, POLYFIN_DATA_DIR dedicado, POLYFIN_SECRET_KEY persistente de 32 bytes protegido, POLYFIN_FFMPEG/POLYFIN_FFPROBE e POLYFIN_WEB_DIR para os caminhos existentes. Preservar os dois tokens e cofres; fornecer apenas as variáveis autorizadas necessárias; nunca publicar valores. Não alterar proxy, TLS, FFmpeg, Web, PostgreSQL global ou dependências.
4. Substituição controlada no serviço existente, sem segunda instância persistente; confirmar saúde, identidade esperada, isolamento, HTTPS, login autorizado, importação/paginação, TV/filmes/séries, imagens, guia, reprodução, revogação/quotas e limites de recursos. Se falhar, restaurar atomicamente o executável, unidade, ambiente e recibo privados anteriores, reiniciar e verificar saúde/HTTPS e identidade anterior. Não apagar o schema nativo nem estado do candidato para esconder falha; não restaurar PINK nem outra arquitetura. Não migrar ou reativar sessões expiradas; não impor login até autorização e aceitação.
5. Só promover após aceitação real nas aplicações originais e provas. Só depois retirar resíduos bridge comprovadamente dispensáveis; não eliminar recuperação antes de confirmação.

## Higiene

Auxiliares one-shot de smoke retirados da árvore vigente após sucesso, preservados no commit b149ac3b589e63f48ad787627510ae3679e4fa6f. Pedidos REA concluídos retirados da fila versionada do repositório VPS; provas e histórico imutáveis mantidos. Nenhuma limpeza destrutiva de estado de produção. O código aprovado permanece 99191d8c53fdfb0912ddf870cbee97fd99e278f3; as alterações posteriores são de validação/documentação, não uma nova build.
