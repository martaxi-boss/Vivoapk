# VivoAPK em produção

A revisão [4be1635](https://github.com/martaxi-boss/Vivoapk/commit/4be1635cd256b323b5ccc556b6c14789792e51b9) corrige a seleção de legendas SubRip no leitor integrado do Jellyfin para Android 2.7.3 quando um MKV tem uma segunda faixa de vídeo PNG depois das legendas. A aplicação instalada no telemóvel continua a ser a oficial.

- A [validação e publicação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52851557211) concluiu seis trabalhos.
- A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/52857929271) passou 21 verificações. Apenas o serviço do VivoAPK foi reiniciado. A versão anterior ficou disponível para recuperação.
- A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/52858214362) passou 28 verificações, incluindo executável ativo, catálogo, serviço Web local e público, recuperação e limpeza.
- [Manifesto ativo](CANDIDATO.json), [recibo de instalação](RECIBO_INSTALACAO.json), [provas técnicas](RECIBO_CONSOLIDACAO.json) e [comparação com Polyfin](PARIDADE_POLYFIN.md).

## Fecho da revisão em 30 de dezembro de 2026

O utilizador indicou que as legendas parecem corrigidas e pediu o fecho desta revisão. A versão `4be1635` fica como referência para a próxima intervenção. O fecho mantém o executável instalado, o login Mega OTT, as configurações e as cópias de recuperação.

A [verificação do código e dos recibos](https://github.com/martaxi-boss/Vivoapk/actions/runs/52860600812) confirmou o alinhamento com a VPS. A limpeza retirou [dois ramos do VivoAPK](https://github.com/martaxi-boss/Vivoapk/actions/runs/52860600929) e [cinco ramos da VPS](https://github.com/martaxi-boss/VPS/actions/runs/52858460294) depois de confirmar as integrações.

## Porque aparecia outro idioma

No MKV de 1 h 20 min 06 s, o servidor encontrou uma faixa H.264, um áudio E-AC-3, 29 legendas SubRip e um vídeo PNG com etiqueta MPNG no fim. A [verificação das amostras guardadas](https://github.com/martaxi-boss/VPS/actions/runs/52846980113) confirmou polaco, português e romeno nos fluxos 21, 22 e 23, respetivamente. A [segunda consulta](https://github.com/martaxi-boss/VPS/actions/runs/52847711282) confirmou o tipo de vídeo adicional. Ambas usaram a base de dados em modo de leitura.

A APK 2.7.3 escolhe uma faixa incorporada pela posição entre os fluxos internos. Neste MKV o segundo vídeo conta antes do texto no leitor. O servidor descrevia o vídeo no fim, tal como o FFmpeg. O leitor acabava por mostrar a legenda anterior.

| Escolha no menu | Fluxo físico | Posição na resposta Android | Antes | Depois |
| --- | ---: | ---: | --- | --- |
| Polaco | 21 | 22 | Faixa anterior | Polaco |
| Português | 22 | 23 | Polaco | Português |
| Romeno | 23 | 24 | Português | Romeno |

A [reprodução de controlo](https://github.com/martaxi-boss/Vivoapk/actions/runs/52849044973) e o [ensaio corrigido](https://github.com/martaxi-boss/Vivoapk/actions/runs/52850140067) usaram marcadores sintéticos e o menu nativo. A leitura automática dos fotogramas distingue o idioma efetivamente visível. O servidor conserva os índices do ficheiro para extração e entrega. A resposta adaptada é específica do leitor. Os idiomas, a origem e o login mantêm-se. Um PNG marcado como capa num MP4 segue o percurso habitual.

## Confirmação no equipamento

- **Android** — Parar a sessão anterior e voltar a abrir o filme no leitor integrado. A partir de 56 min 30 s, selecionar português, avançar para 57 min 07 s e confirmar que o texto continua em português. Alternar entre romeno, polaco, português e desligado. Voltar a abrir o título e confirmar a escolha se a memória de legendas estiver ativa.
- **iPhone ou iPad com Jellyfin Mobile 1.8.0.5** — Nas definições de reprodução da aplicação, ativar **Usar reprodutor nativo** e **Preferir fMP4 em HLS**. Reabrir a aplicação. É uma escolha local e o leitor nativo vem desligado na [configuração inicial desta versão](https://github.com/jellyfin/jellyfin-expo/blob/78bc20a0a63aec2b0f96d7ed2eaea4a2f9f9d40f/stores/SettingStore.ts). No modo Web, um episódio longo pode ainda depender de uma extração externa incompleta.

## Ensaios de compatibilidade

O [teste de perfis](https://github.com/martaxi-boss/Vivoapk/actions/runs/52850140102) cobre 66 combinações e 11 perfis. Os testes Apple recorrem ao AVPlayer em simulador iOS. O controlo Android em MP4 inclui as duas faixas portuguesas MOV_TEXT, desligado e inglês. O formato de origem é independente do idioma.

| Perfil testado | MKV com SubRip | MP4 com MOV_TEXT |
| --- | --- | --- |
| Jellyfin iOS e iPadOS, HLS em TS ou fMP4 | WebVTT por HLS | WebVTT por HLS |
| Swiftfin nativo | WebVTT por HLS | Incorporada |
| Swiftfin e dois perfis de Android TV | Incorporada | Incorporada |
| Jellyfin Desktop, perfil comum a Windows, macOS e Linux | Incorporada | Incorporada |
| Jellyfin Web 12.4, Safari e simulações de LG webOS e Samsung Tizen | Externa | Externa |

## Arranque e avanço com uma ligação

Tempos em milissegundos na origem sintética. A latência da origem comercial pode variar.

| Ficheiro | Estado | PlaybackInfo | Primeiro byte | Primeiro byte após avanço |
| --- | --- | ---: | ---: | ---: |
| MKV com legenda | Primeira leitura | 313 | 15 | 272 |
| MKV com legenda | Repetição | 9 | 9 | 10 |
| MP4 sem legenda | Primeira leitura | 1678 | 8 | 281 |
| MP4 sem legenda | Repetição | 8 | 8 | 9 |
| MP4 com legenda | Primeira leitura | 1695 | 7 | 278 |
| MP4 com legenda | Repetição | 7 | 8 | 10 |

As seis leituras preservaram os bytes do vídeo e os intervalos pedidos após avanço, com o máximo de uma ligação simultânea na origem de teste.

## Limites

O retorno do utilizador é favorável. Não há confirmação individual de cada idioma, título e dispositivo físico após a instalação. O ensaio no emulador valida o tipo de ficheiro e o comportamento da aplicação, sem carregar o filme do cliente. Esta correção não altera etiquetas incorretas que possam existir noutros ficheiros da origem.
