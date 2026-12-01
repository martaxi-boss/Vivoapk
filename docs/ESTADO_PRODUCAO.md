# Estado de produção — VivoAPK / Jellyfin original

## 4. Estado instalado — confirmado em 01/12/2026

[Instalação 46546849308](https://github.com/martaxi-boss/VPS/actions/runs/46546849308) confirmada pelo resultado interno REA: `exit.code=0`, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, `four_services_active=true`, `plugin_only=true`. Snapshot de metadados, journal anterior e recibo anterior preservados. CRC dos ZIP exterior/interior válido; SHA256 do artefacto exterior `e41f49bee279ecc3003a1e665140861afe4fafedff14c89f2cf84ebb32508dcf`.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais 12.4 | 2820/2348 ficheiros oficiais, preservados |
| Plugin | `643819777d23262ea8e0723594850f0baccb0e56` |
| SHA256 DLL plugin | `685e9b83ceda65bd0c5fb4c128913066e7d625a9fa9c6cddbd1fbd3f342f8060` |
| Backend, preservado nesta instalação | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador existente | `58934465fe5f31294853cd174f71cf07d5f36bda` |
| Compilação/autorização | [46546521000](https://github.com/martaxi-boss/Vivoapk/actions/runs/46546521000), PASS |
| Validação adaptador | [46546769857](https://github.com/martaxi-boss/Vivoapk/actions/runs/46546769857), PASS |
| Transação | `643819777d23262ea8e0723594850f0baccb0e56`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `5c26cae5cc4f2ec0fa4d0fae51a66c8479bfcfc1ec4ad423850f2f748bff3d4e` |

A versão mantém a prioridade de registo das referências do catálogo antes de pedidos individuais de detalhes. Corrige o bloqueio de metadados apenas dos containers de biblioteca Filmes/Séries (`collection.IsLocked=false`) para permitir os providers originais de capas; as entidades de filmes/séries mantêm o bloqueio de metadados e as permissões das contas não foram alteradas. A atualização de capas usa a fila original do `IProviderManager`, com prioridade High, sem novo renderer, downloader ou serviço. A geração efetiva das novas capas ainda precisa de observação na app.

Núcleo, Web, backend, qualidade de reprodução, contas, favoritos e configurações foram preservados. Zero ensaios do player. Não repetir a instalação.

## 5. Apresentação rejeitada e diagnóstico real dos cartazes

As quatro capturas reais do proprietário em 01/12, 00:21–00:22, mostram a página inicial ainda genérica e uma grelha mista de cartazes/imagens em falta. **A apresentação continua sem aceitação final.** O login às 00:21 foi confirmado; não atribuir estas capturas a falta de novo login. Na leitura [46545026609](https://github.com/martaxi-boss/VPS/actions/runs/46545026609), havia 47.032 referências, ambas as bibliotecas sem capa e três avisos de sincronização. Isso não prova importação completa nem explica todos os itens vazios.

Foi comparada a origem dos mesmos títulos, com vinculação exata ao proprietário e autenticação normal pelo backend existente. [Listagem autorizada 46545736109](https://github.com/martaxi-boss/VPS/actions/runs/46545736109) e [fichas detalhadas 46546052388](https://github.com/martaxi-boss/VPS/actions/runs/46546052388): REA exit0, respostas reais, sem URLs privadas ou credenciais publicadas.

| Exemplo das capturas | Resposta Mega OTT verificada |
|---|---|
| 2K_Love_Story | Campos de cartaz vazios na listagem e ficha detalhada |
| Lovenia | Campos de cartaz vazios na listagem e ficha detalhada |
| Anissa | Campos de cartaz vazios na listagem e ficha detalhada |
| 2 Hearts | Referência emitida, imagem válida obtida, HTTP 200, 69.162 bytes; cartaz local e visível na captura |

Estas provas aplicam-se aos quatro exemplos, não a todos os itens sem imagem. Não afirmar que os três primeiros cartazes se perderam na importação, que vão surgir por esperar mais, nem preencher com imagens inventadas. Não presumir o resultado desses mesmos títulos noutros clientes sem comparação. A tentativa de diagnóstico por sessão HTTP nativa [46545466307](https://github.com/martaxi-boss/VPS/actions/runs/46545466307) falhou ao obter contexto utilizável; não significa que o cliente não estivesse autenticado. Os testes posteriores da origem declaram expressamente `native_http_access_tested=false`; não substituem a aceitação final na aplicação.

O Jellyfin original não interpreta Xtream nativamente. O DuckDNS fornece o endereço; o conector faz a adaptação de autenticação/catálogo/metadados para interfaces nativas. Os outros clientes não foram testados nesta ronda. Preservar esta distinção sem usar a complexidade como aceitação de um resultado incompleto.

**Próxima ação indispensável após esta nova instalação:** terminar sessão e entrar novamente na aplicação oficial Jellyfin com `https://serveriptv.duckdns.org` e as credenciais Mega OTT. O reinício elimina o snapshot Mega OTT e as credenciais guardadas apenas em RAM; o token Jellyfin já guardado no cliente não reconstrói esse snapshot. Esta necessidade de login após reinício não é a causa dos três cartazes vazios na origem.

Observar na aplicação oficial as capas das bibliotecas, os restantes cartazes, séries/temporadas/episódios, TV/logótipos/guia conforme a origem e reprodução exclusivamente no player original. Investigar apenas falhas concretas restantes; não repetir higiene nem ensaios sintéticos. Não declarar catálogo completo, novas capas geradas ou apresentação aprovada antes dessa observação.


Contrato vigente: [BOOTSTRAP.md](../BOOTSTRAP.md). Preparação e execução técnica pelo Ferrari/REA; integração de pins e publicação pelo conector GitHub. Histórico das instalações anteriores e higiene r515 preservado em Git; não é uma lista de trabalhos a repetir.
