# VivoAPK em produção

A [revisão 88ce303](https://github.com/martaxi-boss/Vivoapk/commit/88ce3038bf03058860a62edc06155e26091b5d30) mantém o servidor e o login Mega OTT. Quando o Jellyfin Web alojado no servidor pede uma legenda que o Polyfin ainda está a extrair, pode receber as frases relativas ao momento em reprodução, incluindo após um avanço ou um recuo.

## Verificação do serviço

A [validação e publicação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52876493070) concluiu seis trabalhos. A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/52881433816) passou 22 verificações. Apenas o serviço VivoAPK reiniciou. A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/52882346192) passou 30 verificações. Confirmou o executável em memória, a resposta local e pública, a base de dados, a limpeza e a recuperação da revisão 4be1635.

O [manifesto](CANDIDATO.json), o [recibo de instalação](RECIBO_INSTALACAO.json) e as [provas por ambiente](RECIBO_CONSOLIDACAO.json) permitem verificar a origem da versão. A [comparação com Polyfin](PARIDADE_POLYFIN.md) explica a decisão de entrega.

## Reprodução autenticada no navegador

Antes da instalação, o Chrome mostrava a opção de português mas não carregava texto num MKV com 29 faixas SubRip. Num episódio MP4 de 55 min 04 s, a mudança entre duas pistas portuguesas MOV_TEXT deixou o leitor sem um endereço de legenda utilizável. Um MKV curto com o ficheiro já extraído forneceu 306 eventos.

Depois da instalação, o Chrome carregou 15 eventos iniciais do MKV e mostrou texto português após a retoma, um avanço do minuto 42 ao 56 e o regresso ao minuto 41. No ecrã, as faixas 21, 22 e 23 corresponderam a polaco, português e romeno. Repor a opção portuguesa voltou a apresentar português.

No episódio de 55 min 04 s, apareceram legendas portuguesas nas duas opções MOV_TEXT, 24 e 25. Foi possível mudar, desativar, voltar a ativar e reabrir com português. No filme de controlo, os mesmos 306 eventos continuaram disponíveis e o texto português surgiu aos 14 min 23 s. Num novo arranque, o vídeo avançou de 15 min 13 s para 16 min 20 s sem tocar no leitor. O texto continuou a aparecer depois do primeiro minuto. O Chrome registou quatro avisos de falta temporária de dados nos primeiros 22 segundos e recuperou sem intervenção. No final, fechei a reprodução.

## Televisão em direto na conta

No dia 31 de dezembro de 2026, abri dois canais sucessivamente no Jellyfin Web da VPS. O leitor indicou áudio português. Fechei cada canal antes de iniciar outro e confirmei que não ficou nenhum vídeo em reprodução. A observação foi curta e não mediu a saída das colunas.

| Canal | Observação no Chrome |
| --- | --- |
| RTP 1 FHD | O vídeo chegou em 1920 × 1080. Após um aviso inicial de carregamento, a imagem avançou. A pausa manteve o contador em 14,897 s e a retoma fez avançar até 18,815 s. |
| RTP 2 FHD | O nome indicava FHD e o vídeo chegou em 768 × 432. O leitor mostrou H.264 e AAC estéreo a 48 kHz em cópia direta, com mudança do contentor TS para HLS. Registei 14 fotogramas perdidos e zero corrompidos perto dos 18 s. A reprodução avançou até aos 22,787 s. |

A resolução da RTP 2 corresponde à amostra recebida. A aplicação conservou o nome original do catálogo. O ensaio não determina se a origem muda de qualidade noutros horários.

## Reprodução com imagem e áudio medidos

Criei um filme MKV com SubRip e um episódio MP4 com MOV_TEXT, com vídeo em movimento, duas faixas de áudio AAC a 440 e 880 Hz e duas legendas portuguesas identificáveis. O ensaio de direto usa uma lista HLS local que avança a cada dois segundos. Os navegadores também receberam fragmentos MP4 à medida que a reprodução avançava. As máquinas temporárias só receberam amostras sintéticas. As credenciais de produção permaneceram fora destes testes.

| Ambiente | Verificação |
| --- | --- |
| [Android e Android TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52889989166) | O Media3 correu num telemóvel emulado com API 35 e numa imagem de televisão API 36 com Leanback. Medi a amplitude e a frequência do PCM antes da saída de som. Em cada título, o teste selecionou A, mudou para B, avançou ao segundo 18, desligou o texto, pausou, retomou ao segundo 4 com A e fechou. Em direto o relógio avançou 7,118 s no telemóvel e 7,110 s na TV, contando a deslocação da janela HLS. |
| [LG webOS e Samsung Tizen](https://github.com/martaxi-boss/Vivoapk/actions/runs/52890964555/job/163742584704) | O servidor de teste correu a revisão instalada. Cada perfil pediu dois filmes e um episódio com português, inglês, legendas desligadas e regresso ao português. A primeira faixa de áudio permitiu 12 entregas diretas. A segunda originou 12 entregas HLS. O FFmpeg descodificou 144 fotogramas e o tom correto em cada uma das 24 respostas. O teste verificou o texto externo selecionado e 24 confirmações HTTP 204 ao parar. Os perfis não executam a interface, o comando nem os circuitos de som dos televisores. |
| [Samsung Tizen 8.0 Full HD](https://github.com/martaxi-boss/Vivoapk/actions/runs/52942256656/job/163911098687), [Samsung UHD](https://github.com/martaxi-boss/Vivoapk/actions/runs/52942256656/job/163911098423) e [LG webOS](https://github.com/martaxi-boss/Vivoapk/actions/runs/52942256656/job/163911098797) | Cada aplicação oficial iniciou sessão em modo TV e reproduziu dois filmes, um episódio e um canal HLS. No filme MKV com SubRip e no episódio MP4 com MOV_TEXT, o teste mudou entre duas legendas portuguesas, desligou e voltou a ligar o texto, fez pausa, retomou, avançou ao segundo 21 e recuou ao 4. A mudança de áudio produziu os tons de 440, 880 e 440 Hz. Na Samsung, o botão combinado do Smart Remote pausou e retomou o episódio. O servidor confirmou as quatro paragens por perfil com HTTP 204. Cada ambiente usou no máximo uma ligação à sua origem de teste. |
| [Jellyfin Android TV 0.20.3](https://github.com/martaxi-boss/Vivoapk/actions/runs/52894573769/job/163754520426) | Instalei o APK oficial no emulador Android TV 36. A primeira tentativa de login numa conta local de teste deu HTTP 200. Abri um filme MKV com 29 faixas SubRip em reprodução direta. Usei a tecla de legendas e as setas do comando virtual para percorrer a lista. A leitura do ecrã confirmou três imagens com português, três sem texto e três novamente com português. O leitor fechou e o máximo observado foi uma ligação à origem. O episódio e o direto foram testados em separado no Media3. |
| [Simulador de iPhone](https://github.com/martaxi-boss/Vivoapk/actions/runs/52899251188/job/163769971132) | O AVPlayer abriu duas versões MP4 de cada título. Cada versão tinha uma faixa de som e duas faixas de texto portuguesas, cada uma com uma variante forçada. Selecionei as opções normais com o vídeo em andamento. Em cada reprodução confirmei o texto, a pausa, a retoma sem legendas, a reativação e a frase correspondente depois de avançar ao segundo 18 e recuar ao segundo 4. Medi os tons de 440 e 880 Hz por vídeo. Nas quatro janelas de oito segundos, as 1 536 000 amostras corresponderam ao tom esperado. Com pausas e mudanças de posição incluídas, o teste classificou entre 88,40% e 89,49% das amostras de cada reprodução. Nenhuma foi atribuída à outra faixa. No direto HLS, confirmei 79 imagens descodificadas e um avanço de 7,021 s. Não medi o áudio do direto no iPhone. O ensaio usou o AVPlayer sem percorrer a interface do Jellyfin para iOS. |
| [Edge no Windows, Chrome em Linux e macOS](https://github.com/martaxi-boss/Vivoapk/actions/runs/52892622189) | Com a extensão da versão instalada, os navegadores reproduziram amostras MP4 do filme e do episódio, fizeram pausa, retomaram, avançaram, recuaram e trocaram as legendas. Também receberam fragmentos MP4 progressivamente. Para mudar o áudio, o teste abriu outra versão do mesmo vídeo. O tom medido correspondeu à faixa nas 495 leituras do Windows, 500 de Linux e 367 de macOS. São leituras ao longo das reproduções. |
| [Jellyfin Media Player 1.12.0 nos três sistemas](https://github.com/martaxi-boss/Vivoapk/actions/runs/52892622189) | Abri a aplicação oficial em cada sistema. Um script no próprio leitor controlou o libmpv com ficheiros locais e um canal HLS de teste. Verificou a mudança de imagem, o nível e a frequência do som, a troca das faixas de áudio e de texto, a desativação, a pausa, a retoma, o regresso às faixas iniciais, o avanço, o recuo e a passagem para o título seguinte. O teste não percorreu os menus nem usou a conta da VPS. |

Na [matriz das televisões](https://github.com/martaxi-boss/Vivoapk/actions/runs/52942256656), a Samsung usa o Jellyfin Web 12.4 incluído na compilação para Tizen. A LG usa a versão 12.4 alojada no servidor de teste. O Chrome descodifica a imagem e o som. Os perfis simulam as funções dos televisores e as teclas dos comandos. A interface tem 1920 × 1080 píxeis. A indicação UHD identifica o painel comunicado à aplicação. O canal de teste tem 320 × 180 píxeis.

Nos três perfis, os títulos começaram com as legendas desligadas. A seleção de português foi manual no leitor. No filme MP4 com 30 legendas MOV_TEXT, a leitura do ecrã confirmou inglês nos índices 20 e 23, português no 21 e outro texto em português no 22. A seta do comando passou do 21 para o 22. Ao desligar, o texto desapareceu. Ao voltar ao 21, reapareceu a primeira frase portuguesa.

O [Chrome 158](https://github.com/martaxi-boss/Vivoapk/actions/runs/52940442295/job/163905036522) falhou ao voltar a abrir a lista de segmentos do direto convertido. O ambiente agora usa o Chrome for Testing 161.0.8219.4, que inclui a [correção do Chromium](https://github.com/chromium/chromium/commit/c7a0e047344279300b2dd726ec763e41c21421d9). Os três perfis usam as definições de reprodução de origem. No filme de 30 legendas, o Jellyfin recuperou automaticamente de duas tentativas de abertura com erro 4 em cada perfil.

Na Samsung Full HD, o perfil exige uma taxa de vídeo que o canal de teste não indica. O servidor converteu o canal. A partir do início da medição com o relógio do leitor em andamento, houve som aos 3,098 s e mudança de imagem aos 3,983 s. Na Samsung UHD e na LG, o servidor entregou o canal diretamente. Nos dois casos houve som aos 0,111 s e mudança de imagem aos 0,332 s. O teste separa o arranque, limitado a dez segundos de medição, de três intervalos seguidos com pelo menos 7,5 s de reprodução no total observado. Nos três perfis, as 68 leituras de áudio nesses intervalos confirmaram o tom esperado e houve movimento em cada intervalo.

A medição de frequência deteta silêncio persistente ou uma pista errada nos intervalos observados. Não equivale a ouvir as colunas, a validar a sincronização labial de diálogo nem a medir a estabilidade durante horas. O resultado de um perfil refere-se à resposta enviada pelo servidor. A reprodução com a conta real está identificada separadamente.

Os ambientes ficam definidos no GitHub Actions e são recriados em máquinas temporárias. As amostras geradas para transferir entre as máquinas têm retenção de um dia. Os ensaios não instalaram emuladores nem guardaram vídeos na VPS.

## Outros ensaios com conteúdo sintético

| Ambiente | Verificação |
| --- | --- |
| [Jellyfin para Android 2.7.3 no emulador API 35](https://github.com/martaxi-boss/Vivoapk/actions/runs/52875725410) | MKV com vídeo PNG final, português, polaco, romeno e desligado. MP4 com 5 áudios E-AC-3 e 30 faixas TX3G, duas opções portuguesas, inglês e desligado. Três observações consecutivas por escolha. |
| [AVPlayer no simulador de iPhone](https://github.com/martaxi-boss/Vivoapk/actions/runs/52875725410) | As duas faixas portuguesas do MP4 de 30 legendas chegaram por HLS em MPEG-TS e fMP4. |
| [Matriz de clientes](https://github.com/martaxi-boss/Vivoapk/actions/runs/52875725513) | 11 perfis em 66 casos, incluindo Android TV, Desktop, Swiftfin, Safari, webOS e Tizen. Cada perfil recebeu um filme MKV, um filme MP4 e um episódio, com as legendas desligadas e com português escolhido. |
| [Endereços de legenda do Web](https://github.com/martaxi-boss/Vivoapk/actions/runs/52877856683) | Seis pedidos de reprodução autenticados e isolados. A leitura usou a autorização de reprodução na posição de 606 segundos e confirmou a pista física certa, a hora e a paragem de cada sessão. |
| [Edge no Windows e Chrome em Linux e macOS](https://github.com/martaxi-boss/Vivoapk/actions/runs/52877856683) | O código da extensão foi testado em elementos HTML de vídeo reais com respostas sintéticas. Avanço, pedido repetido, regresso, desativação e remoção do perfil temporário. |

## Arranque e avanço com uma ligação

O [ensaio de media longo](https://github.com/martaxi-boss/Vivoapk/actions/runs/52876493070/job/163694561254) manteve o limite de uma ligação à origem. O teste confirmou a integridade dos bytes iniciais e após o avanço. Os três tempos em milissegundos medem fases separadas de um servidor de ensaio. A reprodução num dispositivo com rede comercial inclui outros atrasos.

| Cenário | Execução | Informação de reprodução | Primeiro byte | Primeiro byte após avanço |
| --- | --- | ---: | ---: | ---: |
| MKV com legenda | Antes da reutilização | 309 | 13 | 274 |
| MKV com legenda | Repetição | 8 | 7 | 8 |
| MP4 com início sem legenda | Antes da reutilização | 1674 | 8 | 274 |
| MP4 com início sem legenda | Repetição | 7 | 6 | 7 |
| MP4 com legenda | Antes da reutilização | 1676 | 7 | 280 |
| MP4 com legenda | Repetição | 6 | 7 | 8 |

## Limites de aceitação

- Só usei a conta de produção no Chrome. Faltam a reprodução nos equipamentos físicos e a audição nas respetivas saídas de som. Falta testar a aplicação instalada com o comando físico nos televisores LG e Samsung. O Chrome executa os clientes Web com interfaces de hardware simuladas. Só um teste nas televisões pode confirmar a reprodução nos sistemas webOS e Tizen dos modelos utilizados.
- O episódio de 54 min 24 s com 30 pistas foi representado em ensaio sintético. O episódio reproduzido na conta tinha 55 min 04 s.
- O leitor registou avisos HLS recuperáveis de carregamento. A reprodução retomou sem intervenção.

A [versão anterior](archive/4be1635/ESTADO_PRODUCAO.md) conserva a análise da troca de idiomas no Android. A atualização não altera a ordem dessas legendas nem as preferências locais dos equipamentos.
