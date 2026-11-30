# Estado de produção — VivoAPK / Jellyfin original

## Instalação confirmada em 30/11/2026

Instalação conjunta confirmada pelo resultado interno do REA em [46539743777](https://github.com/martaxi-boss/VPS/actions/runs/46539743777): `exit.code=0`, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, `four_services_active=true`. ZIP exterior e interior íntegros; SHA256 do artefacto exterior `1194d9622117f529f1c74655822d122c7a2b6ebfd7cbad7680afa4e79afd00be`. O estado verde do transporte não foi usado como prova isolada.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais 12.4 | 2820/2348 ficheiros oficiais, preservados |
| Plugin e backend de catálogo/imagens | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| SHA256 DLL do plugin | `7a71a0a432638993d6f7f31df14c81cf52073c052d08e724a487260fc5a56e01` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador de instalação corrigido | `1bed4288daddc860908e0fe2d84980af770ebe83`, [CI aprovada](https://github.com/martaxi-boss/Vivoapk/actions/runs/46538964314) |
| Hook de segurança, blob Git | `2e5a59ce8ffa15032ca30928aab6c3528093467e` |
| Transação | `2f8a35b8b0cf474854d21418f19e56dacb8b4845`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `9d65258d306b33c17a6553d75f47fc731b133b7dd0470fca543f9bbe03875260` |

A correção de permissões distingue o helper antigo, usado apenas para comparar bytes, do novo helper root-owned sem escrita. Nenhuma proteção do candidato foi removida. A pré-verificação, identidade do hook e três payloads passaram antes da ativação; o snapshot de metadados e o journal da recuperação anterior foram preservados. O recibo anterior foi guardado na transação. Não repetir a instalação.

A versão instalada preserva as referências de imagens recebidas do fornecedor, cifradas e vinculadas à subscrição/plataforma/credencial/item, e usa `ItemImageInfo` nativo, sem filas de cartazes. Não houve testes de player. Não houve amostra local elegível para a verificação de imagem nativa anónima (`anonymous_image_sample_available=false`); não declarar essa verificação aprovada. A validação de saúde/autorização prevista no adaptador passou. Contrato vigente em [BOOTSTRAP.md](../BOOTSTRAP.md).

## Aceitação pendente

**Instalação concluída; aceitação visual e funcional pendente.** A rejeição anterior dizia respeito à apresentação da versão r513. Ainda não existe observação do proprietário que aprove a nova versão.

Na aplicação oficial Jellyfin, usar `https://serveriptv.duckdns.org` e as credenciais Mega OTT. Observar o catálogo real: filmes e cartazes, séries/temporadas/episódios, TV/logótipos/guia quando disponíveis na origem, e reprodução exclusivamente no player original. Não declarar imagens completas nem reprodução aprovada com base no CI ou na instalação.

Se a aplicação mostrar uma falha concreta, investigar apenas essa falha a partir da versão instalada e do contrato atual. Não reinstalar a mesma candidata, repetir higiene, recuperar código antigo ou iniciar ensaios sintéticos do player. A origem pode não fornecer imagens para todos os conteúdos; não inventar dados.



## Recuperação e histórico

A instalação confirmada substitui os pins r513; estes ficam apenas como recuperação, nunca como fonte de novo desenvolvimento. Snapshot de metadados, journal anterior e recibo anterior preservados; não executar limpeza. Higienização r515 já concluída, sem motivo para repetir.

A árvore de trabalho da branch operacional é a fonte de implantação. A main é apenas referência de leitura. Atualizações de documentação não alteram os hashes instalados acima. Histórico detalhado da higiene e da instalação r513 na [revisão anterior](https://github.com/martaxi-boss/Vivoapk/blob/1bed4288daddc860908e0fe2d84980af770ebe83/docs/ESTADO_PRODUCAO.md).

Pedido de transporte: [8ff0592c](https://github.com/martaxi-boss/VPS/commit/8ff0592ce9d468913afbf9bfe98bb7b459f35520). Execução técnica: Ferrari → REA privado → transação existente. Atualização documental: conector GitHub.
