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

## Higienização pela regra única — confirmada em 30/11/2026

- GitHub: revisão operacional limpa `8706040a9a148d4b069ab81598f4b6e3228edb64`, main espelho `e8bc35267c61f9d3b14207873b912969b160b67c`, árvore comum `8c305265e231319ce2c2f21eed48a7c7ef07c4c7`. Retirados 59 ficheiros históricos do VivoAPK (incluindo três workflows de player), 74 pedidos antigos no repositório VPS. Histórico preservado sem force-push/merge. Ficheiros compiláveis do plugin e todos os ficheiros backend exceto README idênticos às revisões instaladas. Verificações de compilação/autorização, backend e segurança de instalação passaram (46530762646, 46530762499, 46530762590). Nenhum ensaio integrado do player executado.
- [r514](https://github.com/martaxi-boss/VPS/actions/runs/46531039382): alinhamento, hashes e saúde passaram; arquivo bloqueado por permissão do destino (completed=false, exit1), nenhum diretório movido. [r515](https://github.com/martaxi-boss/VPS/actions/runs/46531221686): relatório interno completed=true, exit0, CRC ZIP exterior/interior válidos, SHA256 `7d579335aa25d88d65861609300adaa29981ba50c57270f9139c31ba8fbf9cdd`. Servidor 2820/Web 2348 stock, plugin e DLL carregadas, backend 73 ficheiros, encoding e health confirmados; uma instância Jellyfin, quatro serviços ativos e PID inalterados. Dois snapshots/journals r508/r513 preservados. Sem reinício, instalação ou teste de player.
- 369 ficheiros do diretório de compilação desligado `/srv/projects/Vivoapk/jellyfin-auth` (37.773.550 bytes) movidos para arquivo privado de recuperação, com mapa de origem e destino. Arquivo, não eliminação nem espaço libertado. O checkout histórico `/srv/projects/Vivoapk/source` (2.341.714 bytes) permanece devido à referência em `/etc/systemd/system/vivoapk-backend.service`; backend ativo continua na revisão imutável 68f64961, não nesse checkout. Não modificar o serviço só para apagar uma pasta. Cofre, snapshots e releases protegidos; espaço livre observado 28.974.530.560 bytes.
- Recibo de alinhamento na VPS `/srv/projects/Vivoapk/ACTIVE_RELEASE.json`, SHA256 `89895f37ea4b18055115b570b0b45f58cbb178d2fa6623e7162d68fc9fbaa0a5`, fixa o snapshot limpo e os pins reais. Atualizações documentais posteriores não alteram a produção.

**Estado:** higiene e alinhamento confirmados; apresentação de catálogo rejeitada nas capturas reais, ligação de imagens/metadados pendente conforme a regra única. Não repetir higiene nem ensaios do player como etapa seguinte.
