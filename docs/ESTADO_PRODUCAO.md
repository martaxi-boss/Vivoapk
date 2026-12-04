# Estado efetivo — VivoAPK — 04/12/2026

**Estado vigente — 04/12/2026, 18:45:35 UTC:** `9d7bafcac5dd04b566dbc94bb0f131140de7baf2` instalado e ativo; árvore nativa `5c7ed8d574074afdcedf88113e61c52d9855c363`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47393544091), [smoke exato](https://github.com/martaxi-boss/Vivoapk/actions/runs/47398895628), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47399780266) e [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47401033453) SUCCESS. REA [artefacto 15877616152](https://github.com/martaxi-boss/VPS/actions/runs/47401033453/artifacts/15877616152): pass=true, 9/9 verificações, binário ativo SHA256 `8a2f6413abb894b1f0e7c30f965c0dc579aafac1b177996d5e207cfb824d8e29`. Identidade HTTPS, configuração/estado, ledger, recuperação e contagens preservados (1 cliente/1 dispositivo, 163517 filmes, 65748 séries, 7611 canais, 199249 programas); temporários de entrega removidos. Espaço livre após atualização 29303861248 bytes (27,29 GiB). Aceitação real NOT_RUN; sem nova instalação autorizada.

**Fecho técnico — 04/12/2026, 18:56:51 UTC:** [alinhamento canónico](https://github.com/martaxi-boss/Vivoapk/actions/runs/47402881408) SUCCESS (árvore e release exatas, sem rebuild/deploy); [higiene independente](https://github.com/martaxi-boss/VPS/actions/runs/47403017066) SUCCESS, [artefacto 15878318263](https://github.com/martaxi-boss/VPS/actions/runs/47403017066/artifacts/15878318263), pass=true, 18/18 verificações, 0 mutações, 0 staging antes/depois. SHA256 do executável e processo ativos confirmados. Recuperações be7dbdf/0587a3f/c08eab1, HTTPS, PostgreSQL, oito migrações e catálogo preservados. Aceitação real da versão 9d7bafc NOT_RUN; não reinstalar automaticamente.

## Identidade

- Fonte: `9d7bafcac5dd04b566dbc94bb0f131140de7baf2`, árvore `5c7ed8d574074afdcedf88113e61c52d9855c363`.
- SHA256 ZIP: `f778e32bf6c2b84146eef761f126f359996aa10201d4e61bfea3f822416bdbbd`; binário `8a2f6413abb894b1f0e7c30f965c0dc579aafac1b177996d5e207cfb824d8e29`, 63021216 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata be7dbdf e anteriores 0587a3f/c08eab1 verificadas. [Manifesto](CANDIDATO.json).

## Catálogo antes e depois

| Indicador | Antes | Depois |
| --- | ---: | ---: |
| Clientes | 1 | 1 |
| Dispositivos | 1 | 1 |
| Filmes | 163517 | 163517 |
| Séries | 65748 | 65748 |
| Canais | 7611 | 7611 |
| Programas | 199249 | 199249 |

## Correção e aceitação

Correção funcional consolidada: EPG/listagem Live TV, logótipos e preferências nativas, cobertura de 7611 canais e 125 grupos em testes, reprodução HLS sem alteração dos bytes H264/AAC nos ensaios, agrupamento nativo de versões testado (não ativado em produção). A opção Canais no Jellyfin Web é local ao dispositivo; categorias IPTV de fornecedor não estão demonstradas na UI oficial. Não afirmar latência ou aceitação real a partir do CI. [Evidência](CORRECAO_CONSOLIDADA_PRE_VPS_20261204.md).

Medição anterior às 13:08 UTC na versão 0587a3f é histórica. Preservar todos os dados e recuperações.


## Medição independente pós-atualização

Às 18:56:51 UTC, versão ativa 9d7bafc: projeto completo 589303808 bytes alocados; conector nativo 63049728, estado 11149312, cache 40960; schema SQL nativo 438550528 bytes e base inteira 653540375 (não somar o schema à base inteira). Memória atual do serviço 29478912 bytes, pico desde reinício 48640000, limite 2147483648, reinícios 0. Disco livre 29303373824 bytes. Zero staging e zero gravações/backups de estado; três diretórios adicionais não classificados preservados por não se provar que são dispensáveis. Cache Off/2 GB, retenção/timeshift zero, preloads off, atualização 12 h, autovacuum on. 163517 filmes, 65748 séries, 7611 canais, 199249 programas, 3654 IDs mapeados a guia; fonte sem erro. Agrupamento de versões continua desativado: zero TMDB nos títulos, igualdade de nome/ano não prova identidade. Valores instantâneos, sem ensaio de carga ou prova de reprodução real.
