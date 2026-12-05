# Estado efetivo — VivoAPK — 05/12/2026

**Estado vigente — 05/12/2026, 00:37:04 UTC:** `e0e3826f430cd2d969553190e9547d8809d2864a` instalado e ativo, árvore nativa `b3a115535e82d45bad469938ffeb497735b347dc`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47451204573), [smoke exato e entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47455408910), [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47455614428) SUCCESS. [Recibo REA 15902939565](https://github.com/martaxi-boss/VPS/actions/runs/47455614428/artifacts/15902939565): pass=true, 9/9 verificações; binário ativo SHA256 `67b2c83cb3a7ec6a65eee2cce082741c4c2ac67a1a85d3cff169e37855b9a797`; 1 cliente/1 dispositivo, 163561 filmes, 65779 séries, 7610 canais, zero programas EPG antes/depois. HTTPS, configuração/estado, oito migrações, recuperação e serviços partilhados preservados; temporários de instalação removidos; 29062361088 bytes livres. Higiene independente da versão anterior [47449965878](https://github.com/martaxi-boss/VPS/actions/runs/47449965878) é histórica; nenhuma nova eliminação necessária nesta atualização. Alinhamento canónico [47456255486](https://github.com/martaxi-boss/Vivoapk/actions/runs/47456255486) SUCCESS: árvore nativa e release exatas, sem rebuild/deploy. Aceitação real da paginação e reprodução NOT_RUN. Sem nova instalação autorizada.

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

O pedido real do Jellyfin Web/Android sem Limit corresponde a uma listagem integral; o cliente usa paginação local. A correção usa 100 para o grid comercial específico, preservando total, ordem, IDs, logótipos da origem e pedidos explicitamente paginados. Teste integrado 7611 canais PASS. Não prova ainda o desbloqueio do telemóvel ou reprodução real. A escolha de Canais como ecrã predefinido depende do dispositivo; separadores fixos não foram alterados no cliente original. [Diagnóstico e correção](ANDROID_LIVE_PAGING_20261204.md).

## Higiene

O recibo de atualização confirma remoção de temporários, zero programas, catálogo idêntico, recuperação, configuração, HTTPS e serviços partilhados preservados. Espaço livre 29062361088 bytes. A medição independente da versão anterior encontra-se no arquivo e não é uma nova medição de RAM ou SQL. [Versão anterior](archive/da1eeae/ESTADO_PRODUCAO.md).
