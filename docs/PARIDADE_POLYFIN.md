# Como o VivoAPK usa os caminhos do Polyfin

A subscrição e o catálogo são comuns. O perfil enviado pelo leitor determina a entrega. Esta [revisão](https://github.com/martaxi-boss/Vivoapk/commit/88ce3038bf03058860a62edc06155e26091b5d30) conserva a decisão de base do Polyfin e acrescenta um tratamento para a legenda externa incompleta no Web alojado.

| Situação | Entrega |
| --- | --- |
| Aplicação com suporte para a faixa dentro do vídeo | O vídeo leva as legendas incorporadas. O Android mantém a [correspondência da versão 4be1635](https://github.com/martaxi-boss/Vivoapk/blob/bdcdc9513cc128561c8bdf9c7ef591c6e28e1468/docs/archive/4be1635/PARIDADE_POLYFIN.md) para os MKV com vídeo MPNG final. |
| Leitor nativo com legendas na lista HLS | O servidor entrega as variantes WebVTT pelo mecanismo HLS do Polyfin. No iOS a aplicação pode escolher entre o leitor nativo e o leitor Web nas preferências locais. |
| Texto completo ou legível pelo índice | O servidor mantém o ficheiro externo e o formato compatível com o leitor. |
| Web alojado com legenda ainda incompleta durante HLS | O leitor pede apenas os eventos de texto próximos da posição atual, com a autorização da mesma reprodução. As páginas Web já abertas precisam de ser recarregadas para incluir a extensão. |
| Reprodução direta sem extração ativa | Só há mudança para HLS por uma legenda selecionada quando o plano aceita copiar o vídeo e o áudio, preserva a escolha e dispõe de índice. O servidor conserva a reprodução direta nos restantes casos. |

## O que já vem no Polyfin

A [seleção do formato](https://github.com/moodiness/polyfin/blob/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b/internal/playback/decide.go#L857) já distingue legendas incorporadas, ficheiros externos, opções HLS e gravação do texto na imagem. Na [entrega ao Jellyfin](https://github.com/moodiness/polyfin/blob/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b/internal/jellyfin/playback.go#L1466), a versão 0.183.0 ainda omite a entrega como ficheiro externo se o texto incorporado não estiver completo nem puder ser lido pelo índice. A [leitura da faixa inteira](https://github.com/moodiness/polyfin/blob/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b/internal/playback/extracted.go#L305) verifica a cobertura de toda a duração. A [leitura do índice](https://github.com/moodiness/polyfin/blob/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b/internal/playback/indexed.go#L195) trata o contentor Matroska.

Na [base 0.101.1](https://github.com/moodiness/polyfin/tree/0d5f5adbf1f13b9355c74187268a9356531df80e) há 3 643 caminhos de ficheiros. Dos 3 726 na revisão 88ce303, 3 546 conservam o conteúdo original, 97 mudaram e 83 foram acrescentados. Nenhum foi retirado da base. Das diferenças, 55 são testes Go. A comparação por caminho e identificador Git com a revisão 0.183.0 encontrou 1 119 ficheiros comuns com conteúdo diferente. Uma substituição integral alteraria também o login, o processamento comercial e os testes. A versão instalada mantém a integração existente.

## Reprodução em direto

Na revisão instalada, os 78 ficheiros de `internal/hls`, os 15 de `internal/media` e [a decisão de reprodução](https://github.com/martaxi-boss/Vivoapk/blob/88ce3038bf03058860a62edc06155e26091b5d30/third_party/polyfin-core/internal/playback/decide.go#L1063) coincidem com os objetos Git da base 0.101.1. Entre as revisões 0.182.0 e [0.183.0](https://github.com/moodiness/polyfin/tree/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b) do Polyfin, as pastas `internal/hls` e `internal/playback` mantiveram o mesmo conteúdo. A comparação por ficheiro só comprova identidade de código.

| Componente | Efeito observado ou previsto pelo código |
| --- | --- |
| [Jellyfin Web 12.4 para Samsung](https://github.com/jellyfin/jellyfin-web/blob/0a580ce8df89282dfd120b6d5efb8e106da23bd5/src/scripts/browserDeviceProfile.js#L407-L425) | Quando o painel Tizen indica Full HD, o perfil H.264 define [um limite obrigatório](https://github.com/jellyfin/jellyfin-web/blob/0a580ce8df89282dfd120b6d5efb8e106da23bd5/src/scripts/browserDeviceProfile.js#L1437-L1444) de 20 Mbit/s. A taxa da pista de vídeo estava ausente na amostra HLS. |
| [Polyfin 0.183.0](https://github.com/moodiness/polyfin/blob/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b/internal/playback/decide.go#L1070-L1071) e VivoAPK | O motor compara a taxa da pista com a condição do cliente. Um [valor desconhecido](https://github.com/moodiness/polyfin/blob/dc6dcdb7d508341b6c96c42d442ecdc73c98f15b/internal/playback/decide.go#L1118-L1125) falha a condição obrigatória. A taxa global da lista HLS e a da pista são campos diferentes. |
| [Jellyfin Server 12.4](https://github.com/jellyfin/jellyfin/blob/83d0d0e7f76e23e2e085c8ff67d28b772d35967d/MediaBrowser.Model/Dlna/StreamBuilder.cs#L713-L759) | O servidor original também avalia o perfil, os limites e as pistas antes de escolher a entrega. A [cópia de vídeo](https://github.com/jellyfin/jellyfin/blob/83d0d0e7f76e23e2e085c8ff67d28b772d35967d/MediaBrowser.Model/Dlna/StreamBuilder.cs#L872-L891) tem condições próprias. Esta consulta ao código serve de referência funcional. |
| [Ensaio com os clientes oficiais](https://github.com/martaxi-boss/Vivoapk/actions/runs/52942949086) | A Samsung Full HD precisou de conversão. A Samsung UHD e a LG receberam o direto sem conversão. A medição ocorreu em perfis simulados, com o mesmo canal sintético. |

Para avaliar uma redução do atraso, medir a taxa real da variante usada, o tempo até à primeira imagem e a continuidade num televisor Full HD. Manter as restrições do equipamento. Para comparar a velocidade dos servidores é preciso testar a mesma origem, cliente, rede e estado de cache em cada um.

## Porque a lista podia ter uma faixa sem texto

SubRip e MOV_TEXT são formatos de legenda. O texto MOV_TEXT nos MP4 observados é TX3G. O nome mostrado no menu pode continuar a identificar a pista original mesmo quando o navegador recebe o texto transformado. Um registo parcial contém frases mas não representa um ficheiro completo. O [Jellyfin Web 12.4](https://github.com/jellyfin/jellyfin-web/blob/v12.4/src/plugins/htmlVideoPlayer/plugin.js#L1340) pede um endereço para obter eventos de texto.

A extensão Web indica capacidade de atualizar o texto através de uma marca de sessão sem identidade. O acesso continua sujeito à autorização do utilizador, versão e faixa física. A aplicação consulta os eventos já extraídos entre oito segundos antes e sessenta segundos depois da posição do vídeo, com a referência temporal original. A consulta não abre uma segunda ligação ao fornecedor. Ao desligar a faixa ou sair, o leitor termina as atualizações. O suporte depende do leitor e da existência de eventos no intervalo.

Os [resultados](ESTADO_PRODUCAO.md) separam a reprodução com a conta da VPS no Chrome dos ensaios com conteúdo gerado para o efeito. Estes incluem os emuladores Android e Android TV, o simulador de iPhone, navegadores e aplicações em Windows, Linux e macOS, as interfaces oficiais do Jellyfin para LG webOS e Samsung Tizen 8.0 com o comando e as funções do equipamento simulados no Chrome e as respostas do servidor aos perfis LG webOS e Samsung Tizen.
