# Estado efetivo — VivoAPK — 04/12/2026

**Estado vigente — 04/12/2026, 23:48:22 UTC:** `da1eeaef9f198c47174e872792716e9ad9185604` instalado e ativo, árvore nativa `14fa55ff7e1508cdbbbb531c3a9bfed16e0ed302`. [CI](https://github.com/martaxi-boss/Vivoapk/actions/runs/47439071842), [smoke exato e entrega](https://github.com/martaxi-boss/Vivoapk/actions/runs/47449331664) e [atualização VPS](https://github.com/martaxi-boss/VPS/actions/runs/47449571103) SUCCESS. [Recibo REA 15902115939](https://github.com/martaxi-boss/VPS/actions/runs/47449571103/artifacts/15902115939): pass=true, 9/9 verificações; binário ativo SHA256 `6a7329fa888bb77c5ffd5614deea3cca49619b549dceb2176d40f32775fd299a`. Contagens idênticas antes/depois (1 cliente/1 dispositivo, 163561 filmes, 65779 séries, 7610 canais, 205966 programas EPG antigos ainda armazenados no instante da instalação); HTTPS, configuração/estado, oito migrações, recuperação e serviços partilhados preservados; temporários de instalação removidos. Disco livre 28930228224 bytes. Higiene independente [47449965878](https://github.com/martaxi-boss/VPS/actions/runs/47449965878), recibo [15902441205](https://github.com/martaxi-boss/VPS/actions/runs/47449965878/artifacts/15902441205): SUCCESS, 13/13, 205966 programas e 3653 associações automáticas eliminados, zero programas restantes, contagens protegidas iguais, zero staging, 28929892352 bytes livres. Alinhamento canónico [47450072109](https://github.com/martaxi-boss/Vivoapk/actions/runs/47450072109): SUCCESS, árvore nativa e release exatas. Aceitação real da nova versão e desaparecimento dos separadores fixos NOT_RUN. Sem nova instalação autorizada.

## Identidade

- Fonte: `da1eeaef9f198c47174e872792716e9ad9185604`, árvore `14fa55ff7e1508cdbbbb531c3a9bfed16e0ed302`.
- SHA256 ZIP: `2c00e979307591cfdc9e2a9644b78a88bf08d255091d964df911b5f0e6e2e13a`; binário `6a7329fa888bb77c5ffd5614deea3cca49619b549dceb2176d40f32775fd299a`, 63025312 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata 674ccc1 verificada. [Manifesto](CANDIDATO.json).

## Catálogo antes e depois da instalação

| Indicador | Antes | Depois |
| --- | ---: | ---: |
| Clientes | 1 | 1 |
| Dispositivos | 1 | 1 |
| Filmes | 163561 | 163561 |
| Séries | 65779 | 65779 |
| Canais | 7610 | 7610 |
| Programas EPG antigos | 205966 | 205966 |

## Perfil e aceitação

Canais sem dependência do EPG, sem Replay/Playlists/gravações/agendamentos e sem secções de programas no início. Teste integrado com 7611 canais, EPG bloqueado e logótipos da origem PASS. O teste não certifica navegação, reprodução real ou elementos fixos dos clientes. A instalação preservou o EPG histórico; a higiene posterior eliminou 205966 programas e 3653 associações automáticas, com zero programas restantes. A definição da fonte e os dados de utilizador, incluindo a playlist armazenada, foram preservados para recuperação; as funções comerciais correspondentes continuam desativadas. A alocação física SQL ficou igual após DELETE; autovacuum permite reutilizar o espaço sem VACUUM FULL. Preservar filmes, séries, contas, sessões, tokens, configurações e recuperações.

[Histórico da versão 674ccc1](archive/674ccc1/ESTADO_PRODUCAO.md).

## Higiene e alinhamento verificados

- 13/13 verificações, zero staging; 28,93 GB livres; projeto 715370496 bytes; estado 11149312 bytes; cache 40960 bytes.
- GitHub/VPS alinhados por hash e árvore nativa: run 47450072109 SUCCESS. Esta atualização documental não muda o executável.
