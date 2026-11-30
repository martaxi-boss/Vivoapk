# Manifesto da produção — VivoAPK / Jellyfin original

Atualizado em 30/11/2026 após confirmação do relatório interno r513 (exit 0, completed=true, production_activation=true, journal_phase=committed, four_services_active=true, rolled_back=false).

| Componente | Revisão / estado |
|---|---|
| Jellyfin | 12.4 original; 2820 ficheiros |
| Jellyfin Web | 2348 ficheiros originais |
| Plugin | `ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34` |
| DLL plugin SHA256 | `8be9da78a2f08d2b27a7ca423c0022562310e4218f9b7c895da05c374207df81` |
| Backend | `68f6496116c3ebcc24b222ea716b14bfdd1efd0a`, 73 ficheiros |
| Digest backend | `0ef24d225ce66dbc3afbce796b4b03ec9235c2fefbbb1eab86c2aaaf31bb7506` |
| Reposição oficial | Jellyfin.Api.dll, Jellyfin.LiveTv.dll, MediaBrowser.Controller.dll |
| FFmpeg e configuração | Existentes, sem mudança de preset ou qualidade |
| Instalação | [r513](https://github.com/martaxi-boss/VPS/actions/runs/46526947629), plugin apenas sobre [r508](https://github.com/martaxi-boss/VPS/actions/runs/46521593674) |
| Snapshot/rollback | Preservado, journal committed |
| CI candidata | [build](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524972914), [stock](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524972908), [apresentação](https://github.com/martaxi-boss/Vivoapk/actions/runs/46524973056) |

Artefacto da instalação: SHA256 `5c5abcdf186aa0eab03f777dea5e264e0d5042c61a47f5b10c0de858470f6087`. ZIP e relatório REA verificados. A branch operacional contém os mesmos fontes de produto; revisões de documentação ou ferramentas de instalação não alteram a DLL em produção.

A branch main anterior (`3e8abda2b922e24541ee5449c257757b2e9f9385`) estava divergente da operacional (256 commits de avanço e 128 do outro lado, sem fast-forward). Preservar os dois históricos; não implantar main nem misturar automaticamente código antigo. Os workflows históricos de núcleo modificado são retirados da árvore operacional e continuam recuperáveis pelo commit `3c7f3b429a02e0c2ead43d4f820039663c386a53`.

A auditoria r509/r510/r511 confirmou alinhamento e realizou higiene seletiva. Não confundir instalação e validações de CI com reprodução em dispositivo físico, nem afirmar catálogo completo. PINK/cofre/backups protegidos. Não há novo player ou serviço de vídeo.


## Estado de produção confirmado — atualização de catálogo r513 (30/11/2026)

[r513 / 46526947629](https://github.com/martaxi-boss/VPS/actions/runs/46526947629) SUCCESS e relatório interno completed=true, production_activation=true, journal_phase=committed, four_services_active=true, metadata_snapshot_retained=true, rolled_back=false, plugin_only=true, REA exit0. Artefacto 15430316713, SHA256 5c5abcdf186aa0eab03f777dea5e264e0d5042c61a47f5b10c0de858470f6087, ZIP exterior/interior CRC válidos. Plugin efetivamente instalado: ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34, DLL SHA256 8be9da78a2f08d2b27a7ca423c0022562310e4218f9b7c895da05c374207df81, adapter e36d606d937f4cae2bfe0827ce832a2fdf897c0b. Preservados servidor oficial 2820 ficheiros, Web 2348, backend 68f64961, FFmpeg e configuração qualidade, snapshot e mecanismo de recuperação. r512 tinha sido bloqueado antes de alterações; r513 concluiu com sucesso.

A próxima aceitação é na aplicação oficial, com novo login da conta Mega OTT (sessão de catálogo anterior em RAM não sobrevive ao restart). Abrir Filmes, Séries e uma série concreta, verificar temporadas/episódios; abrir TV em direto e reproduzir. A contagem de r510 é anterior à atualização, não certificar a importação completa com ela. Cartazes continuam sujeitos ao orçamento e disponibilidade do fornecedor. Não iniciar outro ciclo de testes sintéticos ou alterar motor de reprodução sem um problema real identificado. Manifesto atualizado. Preservar todos os backups e credenciais; não eliminar PINK até aceitação do proprietário.



## Auditoria de produção e higienização — r509 / r510 / r511 (30/11/2026)

**Alinhamento confirmado:** r509 [46522788591](https://github.com/martaxi-boss/VPS/actions/runs/46522788591), artefacto SHA256 01df2d01a5665adb8d232c9b7a2154667a870792bf2f7b29699c3652062db3ae, CRC válido. Todos os pins core/plugin/backend/Web e bibliotecas carregadas corresponderam, incluindo 2820 ficheiros servidor, 2348 Web, backend 73 ficheiros, configuração encoder intacta, um Jellyfin, zero FFmpeg/FFprobe, zero resíduos r501–506, cache vídeo 0 bytes, snapshot de rollback presente, quatro serviços ativos, unidades antigas PINK backend/VPN not-found/inactive. A consulta antiga de imagens excedeu o orçamento e o relatório r509 terminou completed=false (OperationalError), sem alteração da produção; não ocultar essa limitação.

**Higiene VPS confirmada:** [r510 / 46523339599](https://github.com/martaxi-boss/VPS/actions/runs/46523339599) completed=true, exit0, SHA256 f2bad5cbb25e59396f17fe1af56a6c7b7fe4026c875daa22f1291ff09d34ca20. Eliminou 12 diretórios bin/obj gerados em checkouts antigos, 2662020 bytes, zero referências não verificadas, preservou snapshot e plugin; sem restart. [r511 / 46523660598](https://github.com/martaxi-boss/VPS/actions/runs/46523660598) completed=true, exit0, SHA256 e5da7e6a23b43461e92a5e60a378180855ffd7b7d852a2d73727639f76808eaf. Eliminou 31 versões de pacotes NuGet regeneráveis (156672451 bytes), zero referências ativas/incertas, preservou dotnet-home e snapshot, serviços inalterados. Total 159334471 bytes libertados; espaço livre 30770278400 bytes. Não apagar backups, stages de rollback, cofre, tool runtime compartilhado, nem checkout histórico /srv/projects/Vivoapk/source (HEAD 74b6a02be199a29c305058d2875063eb46c1b61d, não é o backend ativo). Build-cache restante 35623849 bytes preservado por prudência; não é componente de reprodução. Cache media 0 bytes.

**GitHub:** branch operacional commit 23f3e07bd0a1b587c930cc8e01fb3ad75c63fde7 atualizou README, arquitetura, manifesto e retirou dois workflows históricos de núcleo modificado. A árvore jellyfin-auth SHA 3a42445a6aab902370cf5df875d2b4aa36ccf451 corresponde à fonte instalada 1526f9c4; árvore backend 87f748a5eab9a26c1af9194bed394351803b943e corresponde à fonte instalada 68f64961. Não recompilar por alterações documentais. Main anterior divergente (256/128 commits) marcada não implantável no commit ac0362f7de2d5bdf3eda91e8765fb529fe23a820; sem merge/reset. VPS commit 5c21cfa1feb153061de02a7141436fb974e8c2f7 retirou 498 pedidos históricos até r492 (13498818 bytes na árvore atual), zero restantes nesse intervalo, preservados no histórico. Run 46523206587 falhou na validação porque índice Markdown estava na pasta de pedidos; não chegou a SSH. Corrigido em f044751ac7cb6b35c437598cb1a4e64ea6483cc1, índice fora dos pedidos em docs/VIVOAPK-HISTORICO-FERRARI.md. Nenhuma execução antiga reativada. Os README internos de código e ferramentas de migração antigas ficam como histórico; manifesto operacional tem precedência. Não utilizar fonte de main ou checkout VPS antigo para instalar.

**LIMITE REAL antes de teste físico:** r510 contagem de entidades nativas indexadas (não total de catálogo autorizado confirmado): LiveTvChannel 7859, Movie 163256, Series 65615, Season 504; nenhuma linha Episode encontrada na consulta. Imagens associadas: 1502 canais, 1382 filmes; 2884 ficheiros, 134217533 bytes, praticamente teto de 128 MiB por dono definido no código. Não observada conclusão integral do percurso de catálogo nos logs desde r508. A fila atual indexa em lotes até 256, com categorias/entradas antes das temporadas/episódios; cursores em RAM recomeçam no login após restart. Isso pode explicar a incompletude; não inventar causa única sem confirmação. Não declarar importação completa, apresentação profissional completa ou revogação contínua de contas. Config ativa NativePresentation, NativeProgressivePlayback, NativePrivatePlayback, CategoryNavigation, PilotLiveChannels; MonitorEntitlements=false; 1 slot reservado. O plugin mantém classes de nome piloto usadas para origem/autorizações; build normal exclui VIVOAPK_NATIVE_PLAYBACK_LAB. A ponte privada e o decorador ITranscodeManager para HLS fallback são código nosso ativo, não funções fornecidas apenas por DNS. Jellyfin core e Web são originais; aplicação física DirectPlay ainda por testar. Não introduzir outra APK, serviço, FFmpeg ou afinação de qualidade. Próxima prioridade funcional é catálogo nativo completo/temporadas/episódios/imagens com mínimo conector, não mais experiências de encoder.

