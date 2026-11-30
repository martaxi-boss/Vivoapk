# Manifesto da produção — VivoAPK / Jellyfin original

Atualizado em 30/11/2026 após confirmação do relatório interno r508 (exit 0, completed=true, production_activation=true, journal_phase=committed, four_services_active=true, rolled_back=false).

| Componente | Revisão / estado |
|---|---|
| Jellyfin | 12.4 original; 2820 ficheiros |
| Jellyfin Web | 2348 ficheiros originais |
| Plugin | `1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4` |
| DLL plugin SHA256 | `18eb541225688f4a910507d638c44ebae983300b70d4d9ae27186f9693ee0f24` |
| Backend | `68f6496116c3ebcc24b222ea716b14bfdd1efd0a`, 73 ficheiros |
| Digest backend | `0ef24d225ce66dbc3afbce796b4b03ec9235c2fefbbb1eab86c2aaaf31bb7506` |
| Reposição oficial | Jellyfin.Api.dll, Jellyfin.LiveTv.dll, MediaBrowser.Controller.dll |
| FFmpeg e configuração | Existentes, sem mudança de preset ou qualidade |
| Instalação | [r508](https://github.com/martaxi-boss/VPS/actions/runs/46521593674) |
| Snapshot/rollback | Preservado, journal committed |
| CI candidata | [build](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805690), [stock](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805646), [apresentação](https://github.com/martaxi-boss/Vivoapk/actions/runs/46518805819) |

Artefacto da instalação: SHA256 `a758e9e055e06167d68b4af9228cd47d427a9d3e716b6da0e1078f8049f9aa72`. ZIP e relatório REA verificados. A branch operacional contém os mesmos fontes de produto; revisões de documentação ou ferramentas de instalação não alteram a DLL em produção.

A branch main anterior (`3e8abda2b922e24541ee5449c257757b2e9f9385`) estava divergente da operacional (256 commits de avanço e 128 do outro lado, sem fast-forward). Preservar os dois históricos; não implantar main nem misturar automaticamente código antigo. Os workflows históricos de núcleo modificado são retirados da árvore operacional e continuam recuperáveis pelo commit `3c7f3b429a02e0c2ead43d4f820039663c386a53`.

**Pendente:** auditoria de inventário e catálogo r509; não confundir instalação e validações de CI com reprodução em dispositivo físico, nem afirmar catálogo completo. PINK/cofre/backups protegidos. Não há novo player ou serviço de vídeo.
