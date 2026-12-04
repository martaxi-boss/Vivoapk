# Estado efetivo — VivoAPK — 04/12/2026

**Estado vigente — 04/12/2026, 13:08 UTC:** `0587a3fcfad2b11eecb59a10f0a347342b3febdf` instalado e ativo; árvore nativa `9bf468a475a8a7e2ca6c0d4fd86d505a01d3db9a`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47332377424), [smoke exato upgrade/rollback](https://github.com/martaxi-boss/Vivoapk/actions/runs/47337868228), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47338860434), [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47339280087) e [higiene pós-atualização](https://github.com/martaxi-boss/VPS/actions/runs/47340844349) SUCCESS. Resultado REA interno exit 0/pass=true, 15/15 checks, nenhum staging, 0 mutações. Aceitação real da versão 0587a3f ainda NOT_RUN.

**Encerramento da higienização — 04/12/2026, 13:12 UTC:** [alinhamento do ramo canónico #47341352929](https://github.com/martaxi-boss/Vivoapk/actions/runs/47341352929) SUCCESS, árvore exata, release e CI verificados; sem rebuild/deploy. [Inventário residual #47341442948](https://github.com/martaxi-boss/VPS/actions/runs/47341442948), artefacto 15844956310, exit 0/pass=true, 0 mutações: binários atual e anterior exatos, serviço ativo, zero staging e symlinks na raiz. Três diretórios adicionais (4096, 4526080 e 8192 bytes alocados) preservados por não estar demonstrado que são dispensáveis; não são staging de entrega. Total residual contabilizado 4538368 bytes. Nenhuma limpeza destrutiva, novo serviço, alteração à base ou reinício. Aceitação real da versão 0587a3f ainda NOT_RUN.

## Evidência e identidade

| Elemento | Valor |
| --- | --- |
| Fonte executável | `0587a3fcfad2b11eecb59a10f0a347342b3febdf` |
| Árvore nativa | `9bf468a475a8a7e2ca6c0d4fd86d505a01d3db9a` |
| Binário SHA256 | `5970f9f32a2c2423498eefe995432fcefa3c3f95f6c66ba8b8017671b0ed32bb` |
| Tamanho binário | 63.008.928 bytes |
| Pacote SHA256 | `6816275affb92ed296366006e89d1706cdedeca747a6a182579123dde86411d9` |
| Serviço | vivoapk-bridge.service (único executável nativo) |
| Recuperação anterior | c08eab1, hash verificado |
| Manifesto | [CANDIDATO.json](CANDIDATO.json) |

Atualização de 12:59:20 UTC confirmada no artefacto 15842566972, 9/9 checks, identidade, configuração, schema, contagens e recuperação preservados. Verificação independente de higiene às 13:08:45 UTC no artefacto 15844203854, 15/15 checks, sem alterações de runtime. PostgreSQL 16.15, autovacuum on, 8/8 migrações e checksums válidos. Nginx/PostgreSQL ativos; serviços retirados inativos. VPS não contém checkout Git do projeto; alinhamento por binário SHA256, proveniência e árvore nativa exatos.

## Catálogo e recursos medidos

| Indicador | Valor |
| --- | ---: |
| Clientes/dispositivos | 1/1 |
| Filmes | 163517 |
| Séries | 65748 |
| Canais/Replay | 7611/309 |
| Canais mapeados EPG | 3654 |
| Programas | 199249 |
| Erros das fontes | 0 |
| Projeto (inclui recuperação, Web e FFmpeg; exclui SQL) | 463253504 bytes |
| Binário/diretório conector nativo alocado | 63037440 bytes |
| Estado nativo | 11149312 bytes |
| Cache | 40960 bytes |
| SQL nativo tabelas/índices | 438444032 bytes |
| Base inteira, inclui legado | 653425687 bytes |
| Disco livre | 29417058304 bytes |
| RAM serviço atual/pico após atualização | 32260096/50630656 bytes |
| Limite RAM | 2147483648 bytes |
| Reinícios automáticos | 0 |
| Staging entrega | 0 |

Cache Off/2 GB, retenção/timeshift 0, preloads off, atualização 12 h, gravação/backups off, PreferDirectPlay true. A redução de cache/RAM ocorreu na atualização anterior; esta medição é instantânea, não teste sob carga. Não somar subtotais. O inventário complementar distinguiu três diretórios adicionais, sem provar que são dispensáveis; preservados.

## Aceitação pendente

Testar na app Jellyfin original: Canais, Programas, transmissão Live TV, troca de canal e Stop, VOD, áudio, legendas, paginação, favoritos e restantes plataformas. Revalidar fluidez, latência, qualidade e recursos sob utilização real. Não inventar EPG ausente ou juntar títulos sem prova. Não reinstalar sem novo defeito demonstrado e autorização.

[Histórico anterior à higienização, imutável](https://github.com/martaxi-boss/Vivoapk/tree/70f51ff304641d0b066dbd77456d49e6c3e68193). Os relatórios anteriores são evidência histórica, não instruções de instalação.
