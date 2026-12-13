# Paridade de mecanismos — VivoAPK / Polyfin

## Referências e método

Base original v0.101.1: `0d5f5adbf1f13b9355c74187268a9356531df80e`. Referência de evolução: [v0.116.0](https://github.com/moodiness/polyfin/releases/tag/v0.116.0). Inventário da base/instalado: 3643/3703 ficheiros; 3562 iguais, 81 modificados, 60 acrescentados. Na evolução upstream: 505 modificados, 312 novos, 1 removido; 47 caminhos com alterações nos dois lados, 26 migrações novas. Não é uma percentagem de paridade funcional. Não realizar merge cego.

Consultar [estado efetivo](ESTADO_PRODUCAO.md) para revisão instalada, candidato e provas. Não manter cópias de estados anteriores neste documento.

| Mecanismo | Decisão técnica vigente |
|---|---|
| Login, grants, revogação e quotas | Preservar integralmente o contrato Mega OTT e associação a dispositivo; #1727 permite tokens sobrepostos, incompatíveis com a rotação comercial atual. Provar concorrência sem alterar login. |
| MOV_TEXT/TX3G | Índice MP4 por ID estável; entregar SRT ao Android e WebVTT/TrackEvents ao Web, sem alterar bytes de áudio/vídeo. Preservar cache, autorização, Range e limite de ligação. Prova sintética aprovada no pacote anterior; aceitar candidato vigente após gate completo e dispositivos reais. |
| Sessões e eventos | Seleção das correções #1719/#1741, proteção da sessão por dispositivo, cancelamento e eventos tardios. Comparar atividade completa restante. |
| Quota | Guardas selecionados #1724. Manter limite físico, FillSubtitles comercial até prova de MP4 longo/esparso, EOF, cancelamento e transições. |
| Dependências | Go e módulos upstream pinados de v0.116.0 no candidato. Sem migrações novas. |
| SQL/importação | #1725: comparações antes de upsert de categorias, canais, streams; manter ordenação e overrides. Rotas cifradas e posições exigem comparação própria (nonce não é igualdade). |
| Catálogo | #1703 adaptado à ordem compacta comercial, filtro antes da paginação, lotes de dados pessoais, materialização autorizada. Testes de 50.007 títulos, favoritos, vistos/não vistos, ocultos, série, isolamento e comparador nativo. #1710 e outros formatos de consulta ainda por comparar. |
| Apresentação | Três bibliotecas únicas, canais sem EPG, imagens e histórico conforme contrato; não modificar cliente original. #1713 trata HLS/HDR, não o catálogo: investigar aplicabilidade. |
| VPS | Processo nativo, HTTPS, PostgreSQL dedicado e recuperação. Última auditoria física 20/20 da versão instalada; não certifica candidato. |

## Critérios ainda em aberto

- Candidato 45a83ac aprovado 6/6; instalação só autorizada e por hash. Gate de associação de fixtures obrigatório para futuros candidatos.
- Histórico/Next Up, pesquisa e outras listagens, escala, memória, WAL e concorrência. Comparar origens e mecanismos antes de mudar.
- Reprodução real MP4 e MKV em Android, iOS, Windows/macOS e TV; texto das legendas, áudio, qualidade, Range e quota. Orientação conforme [contrato](../BOOTSTRAP.md), sem ensaio ativo não autorizado.
- Comparação final por blobs da versão instalada e justificação de cada divergência residual. Não declarar paridade integral antes da prova.
