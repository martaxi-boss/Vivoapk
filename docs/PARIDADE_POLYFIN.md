# Paridade de mecanismos — VivoAPK / Polyfin

## Referências e método

Base original v0.101.1: `0d5f5adbf1f13b9355c74187268a9356531df80e`. Referência de evolução: [v0.116.0](https://github.com/moodiness/polyfin/releases/tag/v0.116.0). Inventário da base/instalado: 3643/3713 ficheiros; 3550 iguais, 93 modificados, 70 acrescentados, zero removidos. Na evolução upstream: 505 modificados, 312 novos, 1 removido; 47 caminhos com alterações nos dois lados, 26 migrações novas. Não é uma percentagem de paridade funcional. Não realizar merge cego.

Consultar [estado efetivo](ESTADO_PRODUCAO.md) para revisão instalada, candidato e provas. Não manter cópias de estados anteriores neste documento.

| Mecanismo | Decisão técnica vigente |
|---|---|
| Login, grants, revogação e quotas | Preservar integralmente o contrato Mega OTT e associação a dispositivo; #1727 permite tokens sobrepostos, incompatíveis com a rotação comercial atual. Provar concorrência sem alterar login. |
| MOV_TEXT/TX3G | Índice MP4 por ID estável; versão instalada 039d9e3 corrige a negociação do Android integrado 2.7.3 para Embed em MP4/TX3G com layout verificável, usando o leitor Media3 nativo; mantém fallback SRT e Web. Sem alterar bytes de áudio/vídeo. Preservar cache, autorização, Range e limite de ligação. Prova sintética aprovada na versão instalada; aceitação física nos dispositivos reais pendente. |
| Sessões e eventos | Seleção das correções #1719/#1741, proteção da sessão por dispositivo, cancelamento e eventos tardios. Comparar atividade completa restante. |
| Quota | Guardas selecionados #1724. Manter limite físico, FillSubtitles comercial até prova de MP4 longo/esparso, EOF, cancelamento e transições. |
| Dependências | Go e módulos upstream pinados de v0.116.0 na versão instalada. Sem migrações novas. |
| SQL/importação | #1725: comparações antes de upsert de categorias, canais, streams; manter ordenação e overrides. Rotas cifradas e posições exigem comparação própria (nonce não é igualdade). |
| Catálogo | #1703 adaptado à ordem compacta comercial, filtro antes da paginação, lotes de dados pessoais, materialização autorizada. Testes de 50.007 títulos, favoritos, vistos/não vistos, ocultos, série, isolamento e comparador nativo. #1710 e outros formatos de consulta ainda por comparar. |
| Apresentação | Três bibliotecas únicas, canais sem EPG, imagens e histórico conforme contrato; não modificar cliente original. #1713 trata HLS/HDR, não o catálogo: investigar aplicabilidade. |
| VPS | Processo nativo, HTTPS, PostgreSQL dedicado e recuperação. Instalação 19/19 e auditoria física independente 22/22 da versão instalada. |

## Incidente de desempenho — 13/12/2026

A aceitação Android não foi aprovada após a instalação 45a83ac. A investigação atual está consolidada em [estado efetivo](ESTADO_PRODUCAO.md), incluindo as provas e limitações. O leitor MOV_TEXT é uma extensão comercial do mecanismo nativo indexado: na base v0.101.1 e na referência v0.116.0, indexedStreams exige Matroska. A nova chamada síncrona SubtitlesLocated e o prefetch de uma faixa inteira podem competir com a leitura de vídeo; a quota física e o relay são iguais à revisão anterior. O novo Hold em runWarm provém da correção upstream de quota. A causa de cada pausa ainda não está comprovada. Comparação isolada 49106685323 comprovou sobrecarga MP4 mesmo com legendas desativadas (6 vs 287 pedidos à origem; 10 externas, 3 não concluídas em 35 s), mas os primeiros 2 MiB de vídeo foram corretos em ambas as versões. Corrigir incrementalmente a causa, sem reverter melhorias nem substituir os mecanismos funcionais. Não alterar o núcleo, permissões ou quotas sem reprodução comparativa e medição de latência. A versão 039d9e3 reduziu os pedidos de 287/285 a 6 no ensaio MP4 longo, preservando 30 faixas nativas e fallback. Preservar a diferença entre as provas sintéticas e a aceitação real.

## Critérios ainda em aberto

- Versão 039d9e3 aprovada 6/6 e instalada por hash, com recuperação verificada. Gate de associação de fixtures obrigatório para futuros candidatos.
- Histórico/Next Up, pesquisa e outras listagens, escala, memória, WAL e concorrência. Comparar origens e mecanismos antes de mudar.
- Reprodução real MP4 e MKV em Android, iOS, Windows/macOS e TV; texto das legendas, áudio, qualidade, Range e quota. Orientação conforme [contrato](../BOOTSTRAP.md), sem ensaio ativo não autorizado.
- Comparação final por blobs da versão instalada e justificação de cada divergência residual. Não declarar paridade integral antes da prova.
