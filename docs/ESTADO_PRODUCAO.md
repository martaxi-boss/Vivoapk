# VivoAPK em produção

A [revisão 88ce303](https://github.com/martaxi-boss/Vivoapk/commit/88ce3038bf03058860a62edc06155e26091b5d30) mantém o servidor e o login Mega OTT. Quando o Jellyfin Web alojado no servidor pede uma legenda que o Polyfin ainda está a extrair, pode receber as frases relativas ao momento em reprodução, incluindo após um avanço ou um recuo.

## Verificação do serviço

A [validação e publicação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52876493070) concluiu seis trabalhos. A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/52881433816) passou 22 verificações. Apenas o serviço VivoAPK reiniciou. A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/52882346192) passou 30 verificações. Confirmou o executável em memória, a resposta local e pública, a base de dados, a limpeza e a recuperação da revisão 4be1635.

O [manifesto](CANDIDATO.json), o [recibo de instalação](RECIBO_INSTALACAO.json) e as [provas por ambiente](RECIBO_CONSOLIDACAO.json) permitem verificar a origem da versão. A [comparação com Polyfin](PARIDADE_POLYFIN.md) explica a decisão de entrega.

## Reprodução autenticada no navegador

Antes da instalação, o Chrome mostrava a opção de português mas não carregava texto num MKV com 29 faixas SubRip. Num episódio MP4 de 55 min 04 s, a mudança entre duas pistas portuguesas MOV_TEXT deixou o leitor sem um endereço de legenda utilizável. Um MKV curto com o ficheiro já extraído forneceu 306 eventos.

Depois da instalação, o Chrome carregou 15 eventos iniciais do MKV e mostrou texto português após a retoma, um avanço do minuto 42 ao 56 e o regresso ao minuto 41. No ecrã, as faixas 21, 22 e 23 corresponderam a polaco, português e romeno. Repor a opção portuguesa voltou a apresentar português.

No episódio de 55 min 04 s, apareceram legendas portuguesas nas duas opções MOV_TEXT, 24 e 25. Foi possível mudar, desativar, voltar a ativar e reabrir com português. No filme de controlo, os mesmos 306 eventos continuaram disponíveis e o texto português surgiu aos 14 min 23 s. Num novo arranque, o vídeo avançou de 15 min 13 s para 16 min 20 s sem tocar no leitor. O texto continuou a aparecer depois do primeiro minuto. O Chrome registou quatro avisos de falta temporária de dados nos primeiros 22 segundos e recuperou sem intervenção. No final, fechei a reprodução.

## Ensaios com conteúdo sintético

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

- O teste autenticado decorreu em Chrome. A validação de navegadores com dados sintéticos não certifica aplicações autónomas de computador nem equipamentos físicos. Android TV, LG e Samsung foram verificados por perfil.
- O episódio de 54 min 24 s com 30 pistas foi representado em ensaio sintético. O episódio reproduzido na conta tinha 55 min 04 s.
- O leitor registou avisos HLS recuperáveis de carregamento. A reprodução retomou sem intervenção.

A [versão anterior](archive/4be1635/ESTADO_PRODUCAO.md) conserva a análise da troca de idiomas no Android. A atualização não altera a ordem dessas legendas nem as preferências locais dos equipamentos.
