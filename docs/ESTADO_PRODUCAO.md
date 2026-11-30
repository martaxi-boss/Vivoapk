# Estado de produção — VivoAPK / Jellyfin original

Instalação confirmada em 30/11/2026, relatório interno r513: completed=true, production_activation=true, journal_phase=committed, four_services_active=true, metadata_snapshot_retained=true, rolled_back=false, plugin_only=true, REA exit0.

| Componente | Referência instalada |
|---|---|
| Jellyfin 12.4 servidor | 2820 ficheiros oficiais; r508 |
| Jellyfin Web | 2348 ficheiros oficiais |
| Plugin | `ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34` |
| SHA256 DLL plugin | `8be9da78a2f08d2b27a7ca423c0022562310e4218f9b7c895da05c374207df81` |
| Backend | `68f6496116c3ebcc24b222ea716b14bfdd1efd0a` |
| Digest backend, 73 ficheiros | `0ef24d225ce66dbc3afbce796b4b03ec9235c2fefbbb1eab86c2aaaf31bb7506` |
| FFmpeg, qualidade e serviços | Preservados no r513 |
| Última instalação | [r513](https://github.com/martaxi-boss/VPS/actions/runs/46526947629) |
| Reposição oficial do núcleo | [r508](https://github.com/martaxi-boss/VPS/actions/runs/46521593674) |
| Snapshot/rollback | Preservado; journal committed |

Relatório r513 SHA256 `5c5abcdf186aa0eab03f777dea5e264e0d5042c61a47f5b10c0de858470f6087`. A candidata foi compilada e verificada em [46524972914](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524972914); as verificações anteriores de apresentação e compatibilidade são histórico, não instruções para repetir ensaios. Não reinstalar ficheiros históricos.

A referência operacional é [BOOTSTRAP.md](../BOOTSTRAP.md). Documentos novos não alteram a DLL ou o backend instalado. Comparar a fonte compilável do plugin e os ficheiros executáveis/backend com as revisões imutáveis acima, excluindo README e arquivos retirados. O manifesto anterior e a auditoria anterior estão na [revisão arquivada](https://github.com/martaxi-boss/Vivoapk/blob/3675ae0c3bda2c87e0f3355854bc48a5927b2ec7/docs/ESTADO_PRODUCAO.md).

**Aceitação visual rejeitada após r513.** A app oficial mostra 163.256 filmes e numerosos cartazes ausentes; alguns cartazes existem. Não declarar importação completa. O player original não deve voltar a ser objeto de experimentação. A tarefa pendente é exclusivamente a ligação de catálogo/metadados e imagens conforme a origem.
