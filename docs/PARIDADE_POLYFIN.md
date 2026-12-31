# Como o VivoAPK usa os caminhos do Polyfin

A subscrição e o catálogo são comuns. O perfil enviado pelo leitor determina a entrega. Esta [revisão](https://github.com/martaxi-boss/Vivoapk/commit/88ce3038bf03058860a62edc06155e26091b5d30) conserva a decisão de base do Polyfin e acrescenta um tratamento para a legenda externa incompleta no Web alojado.

| Situação | Entrega |
| --- | --- |
| Aplicação com suporte para a faixa dentro do vídeo | O vídeo leva as legendas incorporadas. O Android mantém a [correspondência da versão 4be1635](archive/4be1635/PARIDADE_POLYFIN.md) para os MKV com vídeo MPNG final. |
| Leitor nativo com legendas na lista HLS | O servidor entrega as variantes WebVTT pelo mecanismo HLS do Polyfin. No iOS a aplicação pode escolher entre o leitor nativo e o leitor Web nas preferências locais. |
| Texto completo ou legível pelo índice | O servidor mantém o ficheiro externo e o formato compatível com o leitor. |
| Web alojado com legenda ainda incompleta durante HLS | O leitor pede apenas os eventos de texto próximos da posição atual, com a autorização da mesma reprodução. As páginas Web já abertas precisam de ser recarregadas para incluir a extensão. |
| Reprodução direta sem extração ativa | Só há mudança para HLS por uma legenda selecionada quando o plano aceita copiar o vídeo e o áudio, preserva a escolha e dispõe de índice. O servidor conserva a reprodução direta nos restantes casos. |

## O que já vem no Polyfin

A [seleção do formato](https://github.com/moodiness/polyfin/blob/bd0ddd2a04d127c8a31b6b9e96757a52e0ac9d42/internal/playback/decide.go#L857) já distingue legendas incorporadas, ficheiros externos, opções HLS e gravação do texto na imagem. Na [entrega ao Jellyfin](https://github.com/moodiness/polyfin/blob/bd0ddd2a04d127c8a31b6b9e96757a52e0ac9d42/internal/jellyfin/playback.go#L1451), a versão 0.182.0 ainda omite a entrega como ficheiro externo se o texto incorporado não estiver completo nem puder ser lido pelo índice. A [leitura da faixa inteira](https://github.com/moodiness/polyfin/blob/bd0ddd2a04d127c8a31b6b9e96757a52e0ac9d42/internal/playback/extracted.go#L295) verifica a cobertura de toda a duração. A [leitura do índice](https://github.com/moodiness/polyfin/blob/bd0ddd2a04d127c8a31b6b9e96757a52e0ac9d42/internal/playback/indexed.go#L157) trata o contentor Matroska.

Na [base 0.101.1](https://github.com/moodiness/polyfin/tree/0d5f5adbf1f13b9355c74187268a9356531df80e) há 3 643 caminhos de ficheiros. Dos 3 726 na revisão 88ce303, 3 546 conservam o conteúdo original, 97 mudaram e 83 foram acrescentados. Nenhum foi retirado da base. Das diferenças, 55 são testes Go. A comparação por caminho e identificador Git com a revisão 0.182.0 encontrou 1 108 ficheiros comuns com conteúdo diferente. Uma substituição integral alteraria também o login, o processamento comercial e os testes. A versão instalada mantém a integração existente.

## Porque a lista podia ter uma faixa sem texto

SubRip e MOV_TEXT são formatos de legenda. O texto MOV_TEXT nos MP4 observados é TX3G. O nome mostrado no menu pode continuar a identificar a pista original mesmo quando o navegador recebe o texto transformado. Um registo parcial contém frases mas não representa um ficheiro completo. O [Jellyfin Web 12.4](https://github.com/jellyfin/jellyfin-web/blob/v12.4/src/plugins/htmlVideoPlayer/plugin.js#L1340) pede um endereço para obter eventos de texto.

A extensão Web indica capacidade de atualizar o texto através de uma marca de sessão sem identidade. O acesso continua sujeito à autorização do utilizador, versão e faixa física. A aplicação consulta os eventos já extraídos entre oito segundos antes e sessenta segundos depois da posição do vídeo, com a referência temporal original. A consulta não abre uma segunda ligação ao fornecedor. Ao desligar a faixa ou sair, o leitor termina as atualizações. O suporte depende do leitor e da existência de eventos no intervalo.

Os [resultados](ESTADO_PRODUCAO.md) separam a reprodução com a conta da VPS no Chrome dos ensaios com conteúdo gerado para o efeito. Estes incluem os emuladores Android e Android TV, o simulador de iPhone, navegadores e aplicações em Windows, Linux e macOS, as interfaces oficiais do Jellyfin para LG webOS e Samsung Tizen 8.0 com o comando e as funções do equipamento simulados no Chrome e as respostas do servidor aos perfis LG webOS e Samsung Tizen.
