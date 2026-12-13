# Paridade de mecanismos: VivoAPK / Polyfin

**Convergência Polyfin — 13/12/2026, pedido integrado de validação (não instalado):** candidato [85cb65a](https://github.com/martaxi-boss/Vivoapk/commit/85cb65a18a046710c262ffbf807d0a196dfda828), árvore nativa `4b5a73c6118f0a8413516c9ad02e73c4c057b5fa`, substitui apenas o pedido de validação anterior já concluído. O candidato MOV_TEXT [36e41e6](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-36e41e6) passou 6/6 jobs no [run 49049738265](https://github.com/martaxi-boss/Vivoapk/actions/runs/49049738265), incluindo PG16, FFmpeg, pacote, smoke de upgrade/rollback e publicação, ZIP SHA256 b4fe86df3e6ba9f1df9bf5904cd663e8134aca27e5e3c078b7ef761af9e5b292; preservado para recuperação/aceitação física, não instalado. O novo pacote reúne 15 provas obrigatórias adicionais e recupera as três comparações SQL antes de upsert do [PR #1725](https://github.com/moodiness/polyfin/pull/1725) para categorias, canais e streams (sem migrações, preservar ordenação e overrides), mais testes PostgreSQL por xmin da linha nativa e da comercial selada. Identificou-se a dependência de [#1710](https://github.com/moodiness/polyfin/pull/1710) em [#1703](https://github.com/moodiness/polyfin/pull/1703): as listagens IsUnplayed excluem para além de 2.000 de forma incorreta na base; o backport original acede a order.items, mas a nossa ordem comercial usa order.commercial.titles, não os registos completos. Não aplicar cegamente; adaptar o mecanismo original a chaves compactas, dados de utilizador lidos em lote e materializar só a página autorizada; teste de mais de 50.000 títulos, favoritos, vistos/não vistos, data de visualização, isolamento e memória. A escrita diferencial das rotas comerciais cifradas e migrações de posições ficam separadas (os snapshots privados já reutilizam metadados idênticos; o nonce não pode ser tratado como igualdade de rota). Login, credenciais, associação de origem e tabelas de subscrição intactos. Sem instalação, sem ramos extra. A nova revisão precisa passar todos os testes; não confundir com a aprovação anterior. Auditoria física 19/20 e aceitação em dispositivos pendentes.

Data: 13/12/2026. Estado: investigação e preparação, não aceitação.
## Referências imutáveis
- Base original v0.101.1: 0d5f5adbf1f13b9355c74187268a9356531df80e.
- Instalado: b4e981e29e9a9b410dda0d5bea100f3af646a748, árvore 6d9d4683d0a30c82b20a5a2251421fda07db8f7f.
- Referência de evolução: [v0.116.0](https://github.com/moodiness/polyfin/releases/tag/v0.116.0), 12/12/2026.
- Pedido único de validação MOV_TEXT: 36e41e6c90109b7895227a0ce0be185d467bb8b1, [run 49049738265](https://github.com/martaxi-boss/Vivoapk/actions/runs/49049738265).
- Revisão integrada preparada: 8aae8a4f87e8c2f082f3f5a04e13436aea22f741, árvore 5c744b05be77748b0fb99977e4f58d37ce0836c1. Sem release, instalação ou CI própria.
## Inventário
3643 ficheiros da base, 3703 instalados, 3562 iguais, 81 modificados, 60 acrescentados, zero removidos. 47 caminhos modificados nos dois lados entre a base e v0.116.0. 26 novas migrações upstream. Não é uma percentagem de equivalência funcional.
## Razões das diferenças
| Área | Razão técnica | Decisão |
|---|---|---|
| Login e ciclo de vida Mega OTT | Autenticação em fornecedor autorizado, subscrição e fonte por dispositivo, rotação de autorização | Preservar integralmente o método atual. Não alterar contas ou credenciais. |
| Autorização/grants/relay | Origem e credenciais confidenciais; só fontes e catálogos permitidos; revogação e limite contratado | Preservar a associação comercial; recuperar equivalentes upstream onde provados. |
| Importação e PostgreSQL | Projeção privada e reutilização de conjuntos idênticos por cliente, publicação transacional e limpeza após revogação | Comparar #1725; não substituir tabelas/views sem testes de isolamento, escala e rollback. |
| Quota de ligações | Subscrição comum às origens normal/Smart TV; limite físico de corpos HTTP e retenção lógica | Preservar limite físico comprovado; guards de preload/warm/OCR preparados; restante #1724 em revisão. |
| Catálogo e apresentação | Três bibliotecas, Canais sem Programas, ordem da origem e apresentação comercial previamente pedida | Manter contrato visual; reavaliar adaptações quando houver equivalente nativo. |
| Capas e continuar a ver | Recuperação de imagem de origem em falta, dados pessoais sem mistura | Preservar prova HTTP e teste físico; evitar duplicar fallback upstream. |
| MOV_TEXT/TX3G | Limitação da extração MP4 original e do leitor Android integrado; SRT funciona | Exceção de compatibilidade, não de login. Candidato com índice MP4 e transporte nativo SRT/WebVTT. Gate sintético aprovado, aceitação física pendente. |
| Sessões e revogação | Correções oficiais #1719 ausentes na base antiga | Preparação com testes nativos e de dispositivo selado; escritor respeita cancelamento da lease. |
| Eventos de reprodução | Correções upstream #1741 para stops/progressos tardios | Backport do tracker preparado; atividade completa e estado de sessão continuam a exigir comparação. |
| Dependências | Atualizações de segurança e compatibilidade oficiais | Blobs go.mod, go.sum e Dockerfile iguais à v0.116.0 preparados; validação integral pendente. |
| VPS | HTTPS/Nginx, processo nativo, Postgres isolado, recuperação | Manter; última auditoria física 19/20, não resolvida. |
## Critérios de fecho
1. Candidato MOV_TEXT: resultado integral, recibo/binário, prova física em filme e episódio MP4, controlo MKV, alternância de 12 faixas e áudio, quota 1 e versões/Range.
2. Revisão integrada: executar suite nativa + PostgreSQL restrito + FFmpeg, exigir os 13 testes adicionais (cinco de propriedade, seis de eventos, revogação de bytes e preload); sem skips de provas obrigatórias. Rever fixtures e resultados, não afirmar compilação ainda.
3. Quota e autorização: confirmar uma ligação física durante reprodução/legendas, MP4 longo/esparso, transições filmes/séries/TV, EOF e cancelamento. Não retirar FillSubtitles sem prova equivalente. Comparar versão nativa #1724 com o limite comercial físico; não relaxar o limite.
4. Catálogo e desempenho: comparar #1725, #1710, #1713 e pesquisa/Next Up, testar IDs/paginação, conteúdo removido, concorrência, memória e WAL. Não importar funcionalidades sem necessidade, nem ativar EPG/programas no perfil comercial.
5. Login simultâneo: primeiro teste de concorrência da implementação atual; não aplicar #1727 cegamente, pois rotação de dispositivo/fonte é requisito comercial.
6. Validação física do Jellyfin original em Android, iOS, Windows/macOS e TV; rever a extensão Web e resolver a verificação local exata na VPS. Conservar recibos, rollback, main único e limpeza física seletiva.
7. Comparação final por blobs da versão efetivamente instalada, justificar cada divergência residual. Não fechar esta auditoria nem declarar paridade integral até à prova final.
