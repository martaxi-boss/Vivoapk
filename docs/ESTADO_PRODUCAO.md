# Estado de produção — VivoAPK / Jellyfin original

## 4. Estado instalado — confirmado em 01/12/2026

[Instalação 46543537883](https://github.com/martaxi-boss/VPS/actions/runs/46543537883) confirmada pelo resultado interno do REA: `exit.code=0`, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, `four_services_active=true`, `plugin_only=true`. Snapshot de metadados, journal anterior e recibo anterior preservados. Os ZIP exterior/interior foram verificados; SHA256 do artefacto exterior `18151f4456ad00bfceb28a7571127b360db5745c2d62fdcfbf83be973dc23f21`.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais 12.4 | 2820/2348 ficheiros oficiais, preservados |
| Plugin de catálogo e imagens | `180fc6e5b03d138f2586e9a12f07615b4c357912` |
| SHA256 DLL do plugin | `205e64684bbcf40102e733dd3510f406c83318f2b14a68fee4f064bd9b15e206` |
| Backend de imagens, sem alteração nesta instalação | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador da transação existente | `fcb984dd95a45ee8e3d410a92d45e0c81b1efb70` |
| Compilação/autorização do plugin | [46543191195](https://github.com/martaxi-boss/Vivoapk/actions/runs/46543191195), PASS |
| Validação do adaptador | [46543365985](https://github.com/martaxi-boss/Vivoapk/actions/runs/46543365985), PASS |
| Transação | `180fc6e5b03d138f2586e9a12f07615b4c357912`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `12ffbeaf07bb6770593a1bdd9212449097d684a19b7fa2b65ef0f6ce945af12f` |

A instalação anterior [46539743777](https://github.com/martaxi-boss/VPS/actions/runs/46539743777) ativou o backend e as referências cifradas de imagens. A nova instalação atualizou apenas a DLL do conector. Núcleo, Web, backend, qualidade de reprodução, configurações e contas foram preservados. Não houve ensaios do player.

## 5. Apresentação rejeitada; nova correção aguarda observação na app

**A captura real do proprietário após a instalação anterior foi rejeitada:** a página inicial mostrava os cartões da biblioteca «Filmes» e dos programas «No ar» com imagens genéricas. Essa captura não mostra a grelha de cartazes dos filmes; não extrapolar a ausência de todas as imagens a partir dela.

A investigação REA confirmou:
- Login renovado em 30/11 às 23:53; a hipótese de falta de login naquele momento foi descartada.
- Às 23:59, existiam 9.990 referências cifradas e 7.212 localizadores nativos; o índice tinha 163.280 filmes e 65.615 séries. Isto demonstra importação em curso, não que todas as imagens estejam disponíveis na origem ou tenham sido descarregadas.
- As duas bibliotecas nativas tinham zero imagens de capa. O gerador original do Jellyfin utiliza cartazes locais para gerar essas capas.
- A importação intercalava pequenos lotes do catálogo com pedidos individuais de descrições, guia e hierarquias. A versão agora instalada regista primeiro as referências do catálogo; a navegação nativa continua a poder obter a hierarquia de uma série pedida.
- O conector agora pede ao `IProviderManager.QueueRefresh` original uma atualização das capas em falta nas duas bibliotecas, com os providers originais. Sem novo serviço, downloader, fila de cartazes ou imagens inventadas.

A tentativa externa de atualização de capas [46542133165](https://github.com/martaxi-boss/VPS/actions/runs/46542133165) parou antes de qualquer pedido de alteração (`queued=0`), porque não havia sessão administrativa ativa. Não foram criadas chaves nem alteradas credenciais. O hook nativo agora instalado dispensa essa operação externa. A consulta agregada [46540995579](https://github.com/martaxi-boss/VPS/actions/runs/46540995579) excedeu o limite e falhou; foi substituída pelas leituras limitadas [46541358682](https://github.com/martaxi-boss/VPS/actions/runs/46541358682), REA exit0. Não repetir a consulta pesada.

**Próxima ação indispensável:** na aplicação oficial Jellyfin, terminar sessão e entrar novamente em `https://serveriptv.duckdns.org` com as credenciais Mega OTT. O reinício da instalação elimina o snapshot Mega OTT e as credenciais mantidas apenas em RAM; o token Jellyfin guardado no cliente não reconstrói esse snapshot. Fechar/reabrir a app não equivale a novo login.

**A criação efetiva das novas capas e a apresentação visual ainda não foram observadas depois desta correção.** Não confundir hook instalado/compilação aprovada com capa gerada ou aceitação real. Observar na app oficial as bibliotecas, grelha de filmes, séries/temporadas/episódios, TV/logótipos/guia conforme a origem e reprodução exclusivamente no player original. Não inventar imagens de programas que a origem não forneça.

Não reinstalar a mesma versão nem repetir higiene/ensaios do player. Investigar apenas falhas concretas observadas na versão atual. O histórico detalhado anterior permanece na revisão Git, não é uma lista de tarefas.


Contrato vigente: [BOOTSTRAP.md](../BOOTSTRAP.md). Execução técnica e preparação dos patches pelo Ferrari/REA; publicação no GitHub e integração de pins pelo conector GitHub. Histórico detalhado da higiene r515 e das instalações anteriores preservado em Git; não executar nova limpeza.
