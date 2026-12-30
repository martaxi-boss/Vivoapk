# Paridade com Polyfin e Jellyfin

Base Polyfin v0.101.1, revisão 0d5f5adbf1f13b9355c74187268a9356531df80e. A árvore de 82fcd73 tem 3 715 entradas. Das 3 643 originais, 3 548 mantêm o mesmo conteúdo e 95 mudaram. Há 72 novas entradas. Estes valores incluem testes.

## Decisão de reprodução

- O ficheiro internal/playback/decide.go coincide com a base e com v0.116.0. O índice original em internal/playback/indexed.go limita a pesquisa a Matroska, incluindo na revisão e7989b6 de 30 de dezembro. O índice TX3G local usa o ID da faixa, preservando a quota e os limites de leitura.
- O cliente integrado Jellyfin Android 2.7.3 seleciona legendas incorporadas por posição e externas por identificador. O perfil externo aceita SubRip e WebVTT. O Media3 1.8.0 reconhece TX3G no leitor MP4. Conservar a distinção entre o codec da origem e o formato do ficheiro entregue.
- Um índice pendente ou uma extração parcial não prova que exista uma legenda integral. Uma legenda desativada não deve originar dezenas de leituras no fornecedor. Testar com uma ligação, várias faixas, cache fria, retoma, troca e procura no vídeo.
- Preservar login Mega OTT, autorização por dispositivo, revogação, ligações físicas, reprodução direta, controlo de sessões, limites do armazenamento e versões de recuperação.

Consultar o [estado efetivo](ESTADO_PRODUCAO.md) para os resultados. Manter as provas de laboratório separadas da validação em equipamento real.
