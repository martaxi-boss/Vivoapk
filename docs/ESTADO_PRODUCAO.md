# Estado de produção — VivoAPK / Jellyfin original

## 4. Estado instalado — confirmado em 01/12/2026 às 17:03 UTC

**Fonte de verdade da produção: o recibo real da VPS e os hashes instalados, não os commits antigos nem uma execução verde isolada.** A correção das múltiplas faixas de um filme real (14 faixas perante o limite anterior de 9) foi instalada pelo mecanismo plugin-only existente. Referência da instalação: [46629198596](https://github.com/martaxi-boss/VPS/actions/runs/46629198596). A leitura independente [46698444824](https://github.com/martaxi-boss/VPS/actions/runs/46698444824), REA exit 0 e completed=true, confirmou o recibo e a DLL coincidentes, uma única instância Jellyfin e a revisão de origem. Os quatro serviços, os sockets e os 75 ficheiros do backend foram confirmados na leitura [46698252924](https://github.com/martaxi-boss/VPS/actions/runs/46698252924); essa operação terminou com exit 1 por referências documentais antigas e uma corrida de leitura em /proc, sem mutações, e não constitui aprovação integral.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0; recibo indica 2820/2348 ficheiros oficiais |
| Plugin | `505c6664139723c83835b7487039ec2183fdd054` |
| SHA256 DLL plugin | `de5a94c4ae5c51ce0c4d95b086a1494fb4daa98b31f260c39876f4834dffbe03` |
| Backend | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador usado no pedido de instalação | `a5e7c52760493e6684be2ded559dfc5c7b56f866` |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `fa79d94828f8dc3d2a13056a2f659e6632c9352b79aea7c97a40b80b7cce4152` |

A revisão operacional do repositório contém a correção de múltiplas faixas e o suporte para snapshot completo da base de dados nativa medido em 2,96 GB. Preservar estes componentes. Não repetir a instalação, não repor o plugin anterior e não confundir correção de admissão dos metadados com aceitação real da reprodução. Os campos históricos de mirror e clean_tree do recibo não são instruções de implantação.

## 5. Única pendência funcional

- Confirmar na aplicação oficial Jellyfin a reprodução de um canal, um filme (incluindo o caso real de múltiplas faixas) e um episódio. Imagem e som reais, sem novo leitor, testes sintéticos ou reinstalação por rotina. Nesta intervenção de higiene não houve testes do player.
- Continuam por confirmar a apresentação das capas das bibliotecas, temporadas/episódios e metadados disponíveis na origem. Diagnóstico anterior: [46548637123](https://github.com/martaxi-boss/VPS/actions/runs/46548637123), [46549508096](https://github.com/martaxi-boss/VPS/actions/runs/46549508096). A comparação [46546052388](https://github.com/martaxi-boss/VPS/actions/runs/46546052388) encontrou três títulos sem cartaz na origem e um título com cartaz válido; não extrapolar a todo o catálogo. As listas nativas foram devolvidas, mas isso não certifica o catálogo completo nem reprodução.
- Corrigir exclusivamente a primeira falha concreta observada na aplicação oficial e no percurso autorizado da transmissão. Não modificar DNS, núcleo, codecs ou mecanismos de autorização sem evidência causal. Não pedir novo login para explicar uma observação anterior; quando houver reinício efetivo, confirmar a sessão atual.

Contrato operacional único: [BOOTSTRAP.md](../BOOTSTRAP.md). Os relatórios anteriores permanecem exclusivamente no histórico Git. Nenhum componente foi reinstalado ou removido para produzir esta atualização documental.

## Higienização física verificada

Higienização de staging concluída em 01/12/2026 — [r517 inventário](https://github.com/martaxi-boss/VPS/actions/runs/46699174322) e [r518 remoção verificada](https://github.com/martaxi-boss/VPS/actions/runs/46700132389). REA exit 0, `completed=true`, 22/26 pastas eliminadas (40.516.890 bytes lógicos; aumento observado de espaço livre 49.483.776 bytes). Permanecem exclusivamente `505c6664139723c83835b7487039ec2183fdd054` (plugin), `7988e572bd520add3129b5110c0b81dce23a1fa2` (backend), `1526f9c4e0f7c359b2c4f1e31caa05fc86518fd4` (helper de recuperação stock) e `68f6496116c3ebcc24b222ea716b14bfdd1efd0a` (helper e caminho rollback). 22 journals encerrados (19 committed, 3 rolled_back), cinco componentes de rollback verificados, quatro serviços ativos, PIDs e hashes de produção e rollback inalterados. Nenhuma instalação/reinício. Espaço livre observado 12.780.130.304 bytes. Não recuperar as 22 árvores eliminadas; preservar as quatro restantes. A limpeza não constitui teste de reprodução. O relatório interno confirmou zero leituras incertas na verificação privilegiada; o REA exterior assinalou duas leituras de ambiente de processos sem permissão durante a sua própria observação. SHA256 do ZIP r518 `85e09c5ede1953bb55de1b2279395ae8d29ca35df0ef3e4fe32d6deaa80816d7`.

Investigação pré-validação de 01/12/2026: consultar exclusivamente a [secção 5 do Bootstrap](../BOOTSTRAP.md#5-investigação-pré-validação--01122026). Leituras reais r519/r520 sem alterações a produção; a correlação dos logs de reprodução é parcial. Não foi certificada reprodução na aplicação final.
