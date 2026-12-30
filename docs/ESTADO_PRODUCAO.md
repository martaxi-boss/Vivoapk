# VivoAPK em produção

A versão [`67d0f24`](https://github.com/martaxi-boss/Vivoapk/commit/67d0f24fd4fca4c3eb8dd0570fe667c16289a495) passou a validação, foi instalada por GitHub Actions e foi verificada na VPS em 2026-12-30 20:28 UTC. A comparação por SHA-256 confirmou o mesmo executável no pacote publicado, no disco e no processo em execução. A cópia recuperável anterior é 82fcd73.

- [Validação e publicação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52828147686) com os seis trabalhos concluídos, incluindo PostgreSQL, ensaio de atualização e recuperação.
- [Instalação](https://github.com/martaxi-boss/VPS/actions/runs/52833240001) com 21 verificações aprovadas e reinício apenas do serviço VivoAPK. A verificação confirmou as mesmas contagens de utilizadores, dispositivos, filmes, séries e canais antes e depois da atualização.
- [Auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/52833600331) com 26 verificações aprovadas em 26. Identidade local e pública, Web, PostgreSQL, recuperação e caminhos antigos verificados. Sem aliases antigos, diretórios de entrega temporária ou checkout do projeto na VPS.
- [Manifesto ativo](CANDIDATO.json), [recibo de instalação](RECIBO_INSTALACAO.json), [provas técnicas](RECIBO_CONSOLIDACAO.json) e [comparação com Polyfin](PARIDADE_POLYFIN.md).

## Como verificar no telemóvel

- **iPhone ou iPad com Jellyfin Mobile 1.8.0.5** — Nas definições de reprodução da aplicação, ativar **Usar reprodutor nativo** e **Preferir fMP4 em HLS**. Reabrir a aplicação. É uma escolha local e o leitor nativo vem desligado na [configuração inicial desta versão](https://github.com/jellyfin/jellyfin-expo/blob/78bc20a0a63aec2b0f96d7ed2eaea4a2f9f9d40f/stores/SettingStore.ts). No modo Web, um episódio longo pode ainda depender de uma extração externa incompleta.
- **Android com Jellyfin 2.7.3** — Usar o leitor integrado, parar a reprodução anterior e abrir de novo o episódio. Não é necessário reinstalar a aplicação.
- Selecionar cada uma das duas opções portuguesas numa parte com diálogo. Avançar alguns minutos, verificar se o texto muda com as falas e desligar as legendas. Parar e repetir com um filme SubRip.

## Casos que motivaram a correção

O MKV de controlo tinha SubRip na faixa portuguesa 6, com SRT armazenado. No MP4, as faixas portuguesas 21 e 22 só tinham extrações parciais. O vídeo tinha 30 pistas TX3G, cinco áudios E-AC-3 e uma capa PNG no fim. [A leitura técnica](https://github.com/martaxi-boss/VPS/actions/runs/52819688189) separou a capa de um segundo vídeo. [Os dados sobre a origem](https://github.com/martaxi-boss/VPS/actions/runs/52823530320) confirmaram atualização recente e áudio 5.1 no episódio. A nova leitura após a instalação também encontrou uma origem ativa, com atualização nas últimas 13 horas e sem erro registado. Estes dados registam o estado do servidor, sem testar uma sessão do cliente no fornecedor.

**Android.** O teste com o [APK oficial Jellyfin 2.7.3 no emulador](https://github.com/martaxi-boss/Vivoapk/actions/runs/52831863257) usou uma conta descartável e um MP4 sintético 1080p com áudio 5.1. O controlo pelo menu nativo abriu as duas pistas portuguesas, desligou o texto e mudou para inglês. O teste lê o texto no ecrã em três imagens consecutivas por seleção e mede o máximo de ligações simultâneas à origem sintética. O estado inicial desligado pedido pela aplicação foi respeitado. O [teste do descodificador](https://github.com/martaxi-boss/Vivoapk/actions/runs/52821740052) verificou ainda a seleção da pista 34 e o regresso à 21 após avanço.

**iOS e iPadOS.** O servidor anuncia as opções de texto no manifesto HLS, mesmo com as legendas inicialmente desligadas, nos perfis nativos testados. Na [verificação com o MP4 em 1080p](https://github.com/martaxi-boss/Vivoapk/actions/runs/52831863257), os dois perfis tinham a seleção desligada, mantiveram o áudio 2 e ofereceram as 30 opções. A leitura dos segmentos WebVTT confirmou frases diferentes em português nas pistas 21 e 22. Este ensaio verifica a entrega pelo servidor.

**Leitor Apple.** No [simulador de iPhone com iOS 26.2](https://github.com/martaxi-boss/Vivoapk/actions/runs/52833069443/job/163548445686), o AVPlayer abriu os seis conjuntos de teste com o áudio e o vídeo originais do ensaio. Reconheceu as 12 opções com a seleção inicialmente desligada e devolveu o texto português acentuado durante a reprodução. O [segundo teste no AVPlayer](https://github.com/martaxi-boss/Vivoapk/actions/runs/52831863257/job/163552760562) confirmou 30 faixas e duas frases distintas em português, em MPEG-TS e em fMP4. A [análise da transição](PARIDADE_POLYFIN.md) regista uma sobreposição de 64 ms nos pacotes de áudio desse modo. O ensaio usa uma aplicação de prova em iOS com as listas e os segmentos de teste servidos localmente, sem as credenciais de sessão nos endereços. Não abrange a navegação no Jellyfin de um iPhone físico.

## Ensaios de compatibilidade

Os [66 casos de negociação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52833069443) cruzam 11 perfis com um filme MKV, um filme MP4 e um episódio MP4. Cada caso foi aberto com a seleção desligada e com a faixa portuguesa escolhida. O ensaio verificou o texto da pista selecionada para as 33 escolhas e a preservação da seleção desligada nas restantes 33. Os três títulos de teste têm áudio AAC e 12 pistas cada. Os [perfis adicionais](../.github/tests/client-profiles/README.md) documentam as capacidades simuladas.

| Perfil testado | MKV com SubRip | MP4 com MOV_TEXT |
| --- | --- | --- |
| Jellyfin iOS e iPadOS, HLS em TS ou fMP4 | WebVTT por HLS | WebVTT por HLS |
| Swiftfin nativo | WebVTT por HLS | Incorporada |
| Swiftfin e dois perfis de Android TV | Incorporada | Incorporada |
| Jellyfin Desktop, perfil comum a Windows, macOS e Linux | Incorporada | Incorporada |
| Jellyfin Web 12.4, Safari e simulações de LG webOS e Samsung Tizen | Externa | Externa |

## Arranque e avanço com uma ligação

Tempos em milissegundos na execução de laboratório. O primeiro byte é medido depois de abrir o fluxo. Estas medições não representam o tempo total até à primeira imagem no telemóvel ou o débito real do Mega OTT.

| Ficheiro | Estado | PlaybackInfo | Primeiro byte | Primeiro byte após avanço |
| --- | --- | ---: | ---: | ---: |
| MKV com legenda | Primeira leitura | 300 | 9 | 280 |
| MKV com legenda | Repetição | 5 | 4 | 5 |
| MP4 sem legenda | Primeira leitura | 1656 | 4 | 283 |
| MP4 sem legenda | Repetição | 4 | 4 | 4 |
| MP4 com legenda | Primeira leitura | 1656 | 4 | 281 |
| MP4 com legenda | Repetição | 4 | 3 | 4 |

As seis leituras preservaram os bytes do vídeo e os intervalos pedidos após avanço, com o máximo de uma ligação simultânea na origem de teste.

## Limites da validação

A aceitação física continua pendente. Confirmar no conteúdo real a permanência da pista depois de fechar o menu, sincronização após avanço, regresso a uma sessão, mudança de episódio e libertação da ligação ao parar. A versão da aplicação, a modalidade do leitor, o suporte do dispositivo e as pistas que cada ficheiro oferece condicionam o resultado. O cliente pode iniciar com a opção de legendas desligadas. Não é necessário instalar um APK personalizado.
