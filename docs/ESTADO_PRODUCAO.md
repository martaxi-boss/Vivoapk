# Estado efetivo — VivoAPK — 05/12/2026

**Produção — 05/12/2026:** fonte instalada `e0e3826f430cd2d969553190e9547d8809d2864a`, árvore nativa `b3a115535e82d45bad469938ffeb497735b347dc`, binário SHA256 `67b2c83cb3a7ec6a65eee2cce082741c4c2ac67a1a85d3cff169e37855b9a797`. [Instalação](https://github.com/martaxi-boss/VPS/actions/runs/47455614428) 9/9; [higiene independente](https://github.com/martaxi-boss/VPS/actions/runs/47458764212) 14/14, recibo 15906636392: 1 cliente/1 dispositivo, 163561 filmes, 65779 séries, 7610 canais, 0 EPG, zero staging, 29061316608 bytes livres, 57798656 bytes RAM. A aceitação real do Live TV falhou; não declarar resolução. [Correção pendente](https://github.com/martaxi-boss/Vivoapk/actions/runs/47458673549), fonte `021711c4c76ff3444f63b8bc489128bba901b736`, não instalada. `main` é a única referência operacional; o seu código corresponde à versão ativa. As versões anteriores ficam em releases e histórico, não em ramos ativos. Nova instalação apenas após gate.

## Identidade

- Fonte: `e0e3826f430cd2d969553190e9547d8809d2864a`, árvore `b3a115535e82d45bad469938ffeb497735b347dc`.
- SHA256 ZIP: `318c0237099ff8e98af938576057437bfcb06b7ea396380c0c697b02a97c9349`; binário `67b2c83cb3a7ec6a65eee2cce082741c4c2ac67a1a85d3cff169e37855b9a797`, 63025312 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata da1eeae verificada. [Manifesto](CANDIDATO.json).

## Catálogo antes e depois da instalação

| Indicador | Antes | Depois |
| --- | ---: | ---: |
| Clientes | 1 | 1 |
| Dispositivos | 1 | 1 |
| Filmes | 163561 | 163561 |
| Séries | 65779 | 65779 |
| Canais | 7610 | 7610 |
| Programas EPG | 0 | 0 |

## Perfil e aceitação

O pedido real do Jellyfin Web/Android sem Limit corresponde a uma listagem integral; o cliente usa paginação local. A versão instalada usa uma condição de cliente que não abrange o cliente Android observado. Aceitação real FAILED_REPORTED. A correção pendente remove a dependência do nome, sem alterar catálogo/EPG. A escolha de Canais como ecrã predefinido depende do dispositivo; separadores fixos não foram alterados no cliente original. [Diagnóstico e correção](archive/pre-main-20261205/ANDROID_LIVE_PAGING_20261204.md).

## Higiene

O recibo de atualização confirma remoção de temporários, zero programas, catálogo idêntico, recuperação, configuração, HTTPS e serviços partilhados preservados. Higiene independente atual 14/14: espaço livre 29061316608 bytes, RAM 57798656 bytes, zero staging, zero EPG, contagens preservadas. [Versão anterior](archive/da1eeae/ESTADO_PRODUCAO.md).
