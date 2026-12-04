# Estado efetivo — VivoAPK — 04/12/2026

**Estado vigente — 04/12/2026, 21:46:09 UTC:** `674ccc18f60ba01e42260ad9a71e50f36be6e1da` instalado e ativo, árvore nativa `67ad88607f1011543a6c032e9449cc0a4395b7b0`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47418378186/attempts/2), [smoke exato](https://github.com/martaxi-boss/Vivoapk/actions/runs/47431183645), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47431403245) e [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47431728767) SUCCESS. [Recibo REA 15891874313](https://github.com/martaxi-boss/VPS/actions/runs/47431728767/artifacts/15891874313): pass=true, 9/9 verificações; binário ativo SHA256 `eb61978aaa2cb020ec52756c1e14f731c0b17de1432a10db8a9d7f6a96ed5811`. Contagens idênticas antes/depois (1 cliente/1 dispositivo, 163517 filmes, 65748 séries, 7611 canais, 199249 programas); HTTPS, configuração/estado, oito migrações, recuperação e serviços partilhados preservados; temporários removidos. Disco livre 29257773056 bytes. [Alinhamento canónico 47432237237](https://github.com/martaxi-boss/Vivoapk/actions/runs/47432237237) SUCCESS, sem rebuild/deploy; aceitação real 674ccc1 NOT_RUN, incluindo logótipos e reprodução Live TV. Sem nova instalação autorizada.

**Histórico:** a versão 9d7bafc passou a instalação e higiene independente 18/18 ([47403017066](https://github.com/martaxi-boss/VPS/actions/runs/47403017066)), mas apresentou regressão Live TV no Android. O recibo anterior permanece em [arquivo 9d7bafc](archive/9d7bafc/RECIBO_CONSOLIDACAO.json). As medições anteriores não são medições da versão atual. O novo candidato corrige a consulta de Programas sem categorias, não comprova ainda a causa nem resolução dos logótipos reais.

## Identidade

- Fonte: `674ccc18f60ba01e42260ad9a71e50f36be6e1da`, árvore `67ad88607f1011543a6c032e9449cc0a4395b7b0`.
- SHA256 ZIP: `97154e30405d38940c244fdf498488d8d9d8f6f09b7f2dfcd0670873facc6dc7`; binário `eb61978aaa2cb020ec52756c1e14f731c0b17de1432a10db8a9d7f6a96ed5811`, 63021216 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata 9d7bafc e anteriores be7dbdf/0587a3f/c08eab1 verificadas. [Manifesto](CANDIDATO.json).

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


## Medição histórica da versão anterior 9d7bafc

Às 18:56:51 UTC, versão ativa 9d7bafc: projeto completo 589303808 bytes alocados; conector nativo 63049728, estado 11149312, cache 40960; schema SQL nativo 438550528 bytes e base inteira 653540375 (não somar o schema à base inteira). Memória atual do serviço 29478912 bytes, pico desde reinício 48640000, limite 2147483648, reinícios 0. Disco livre 29303373824 bytes. Zero staging e zero gravações/backups de estado; três diretórios adicionais não classificados preservados por não se provar que são dispensáveis. Cache Off/2 GB, retenção/timeshift zero, preloads off, atualização 12 h, autovacuum on. 163517 filmes, 65748 séries, 7611 canais, 199249 programas, 3654 IDs mapeados a guia; fonte sem erro. Agrupamento de versões continua desativado: zero TMDB nos títulos, igualdade de nome/ano não prova identidade. Valores instantâneos, sem ensaio de carga ou prova de reprodução real.

[Regressão real e evidência da correção](REGRESSAO_REAL_LIVETV_20261204.md).
