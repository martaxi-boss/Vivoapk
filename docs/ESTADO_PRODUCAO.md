# Estado efetivo — VivoAPK — 04/12/2026

**Estado vigente — 04/12/2026, 14:13:13 UTC:** `be7dbdfe4107374798d5e98710dce01a3b222cd2` instalado e ativo; árvore nativa `0db125bb10e330c6150788344939612316c3e481`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47344528416), [smoke exato](https://github.com/martaxi-boss/Vivoapk/actions/runs/47350709501), [entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47351361002), [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47351529227) SUCCESS. REA artefacto 15848373901, pass=true, 9/9 verificações; SHA256 binário ativo `2193b39fbd310b3c4da2095e68a519c6847c2041413acf87fd02318e8528ba85`; identidade, configuração, ledger, recuperação e contagens preservados (1 cliente/1 dispositivo, 163517 filmes, 65748 séries, 7611 canais, 199249 programas); temporários de entrega removidos. Sem nova instalação autorizada. Aceitação real be7dbdf NOT_RUN.

## Identidade

- Fonte: `be7dbdfe4107374798d5e98710dce01a3b222cd2`, árvore `0db125bb10e330c6150788344939612316c3e481`.
- SHA256 ZIP: `53c0baf2be5d1f9a8537876cbbeb8c002533916a60d57fda83c6fd1aebb6fbac`; binário `2193b39fbd310b3c4da2095e68a519c6847c2041413acf87fd02318e8528ba85`, 63013024 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata 0587a3f e anterior c08eab1 verificadas. [Manifesto](CANDIDATO.json).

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

Correção limitada à listagem Live TV: reutiliza os canais já autorizados para CurrentProgram no mesmo pedido. CI: página de 100 com EPG 1,561 s e sem EPG 1,495 s; página de 1 com EPG 1,525 s vs 3,020 s no ensaio anterior (runs distintos). Não garante latência no Android; logótipos, carregamento inicial e reprodução real continuam a exigir verificação. [Correção](CORRECAO_LATENCIA_CANAIS_20261204.md).

Medição independente de recursos e higiene anterior às 13:08 UTC, versão 0587a3f, não atual: [histórico](https://github.com/martaxi-boss/Vivoapk/blob/20c51722e58b60e64dcd2264f484b7c088b927b1/docs/ESTADO_PRODUCAO.md). Manter configuração, cache, tokens, clientes e recuperação. A operação atual confirmou a remoção dos seus temporários; não foi feito novo levantamento global de recursos.
