# VivoAPK em produção

A revisão [878d666](https://github.com/martaxi-boss/Vivoapk/commit/878d666b6fa5ba4a2dc07c559614c0a1ce79f276) apresenta TV ao vivo, Filmes e Séries numa única grelha por biblioteca no Jellyfin Web alojado. O executável anterior ficou guardado para recuperação. A atualização preserva o código do login Mega OTT, da gestão de sessões, da seleção de áudio, das legendas e das quotas do Polyfin.

## O que se vê em cada televisão

| Cliente | Resultado verificado com os clientes Web oficiais e interfaces de TV simuladas |
| --- | --- |
| LG webOS | A aplicação abre o Web da VPS. Depois de voltar a abrir a aplicação, as três bibliotecas usam o painel com categorias. O botão Atualizar aparece uma vez no ecrã inicial. |
| Samsung Tizen com a aplicação de origem | O Web está na televisão. Com o tema do servidor ativado e sintaxe CSS compatível, o teste mostrou os três cartões iniciais e uma única grelha nativa em cada biblioteca. O menu lateral completo requer a extensão local. |
| Samsung Tizen com a extensão, Full HD e UHD | As três grelhas corresponderam às da LG, incluindo as categorias. O [diretório de compilação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809524/artifacts/18324433276) está sem assinatura. O GitHub indica retenção até 7 de janeiro de 2027, às 11h06 UTC. Esta versão ainda precisa de assinatura e instalação no televisor. |

O [ensaio inicial](https://github.com/martaxi-boss/Vivoapk/actions/runs/52949390221) encontrou cinco separadores em Filmes e seis tanto em Séries como em TV. Nos [quatro ensaios de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809524), cada biblioteca manteve uma grelha e nenhum separador extra visível. As capturas de Filmes, Séries e TV foram idênticas entre LG e as duas variantes Samsung com extensão. A opção Favoritos apareceu nos três painéis completos. Continuar a ver apareceu em Filmes e Séries. Nos três perfis com a extensão, as setas e OK permitiram passar das categorias à grelha, abrir os detalhes e recuperar o foco ao regressar.

A [comparação com Polyfin e Jellyfin](PARIDADE_POLYFIN.md) explica a diferença entre o Web local e o alojado. O [recibo](RECIBO_CONSOLIDACAO.json) identifica a versão dos clientes, as capturas, o pacote sem assinatura e os resultados por perfil.

## Instalação verificada

A [validação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52960094080) incluiu a compilação, o PostgreSQL 16, o FFmpeg, o teste de escala, a instalação isolada e a recuperação. Na [instalação](https://github.com/martaxi-boss/VPS/actions/runs/52965286017), passaram 27 verificações. O processo confirmou a ausência de atividade recente dos dispositivos, verificou as ligações e processos auxiliares do VivoAPK e guardou a versão 88ce303. Voltou a verificar a atividade imediatamente antes de reiniciar apenas o serviço do VivoAPK.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/52965524299) passou 38 verificações em 2026-12-31. O executável em memória corresponde ao pacote. O script de menus de 40 479 bytes e o de legendas de 5 698 bytes coincidem com o código validado, tanto na resposta local como na pública. As duas respostas de Branding contêm as regras esperadas para a televisão. O [manifesto](CANDIDATO.json), o [recibo de instalação](RECIBO_INSTALACAO.json) e o [histórico](ARQUIVO.md) identificam os ficheiros e a recuperação.

Às 12:35 UTC, o serviço tinha 3 contas comerciais e 4 dispositivos registados. As 3 fontes ativas tinham sido atualizadas nas últimas 13 horas e indicavam zero erros. A soma das subscrições deu 284 844 registos de filmes, 113 994 de séries e 41 732 de canais. O mesmo título pode constar de várias subscrições.

A consulta de leitura não encontrou chaves sobrepostas, conjuntos sem referência ou associações a um titular incorreto. O PostgreSQL conservou as oito migrações e a aplicação não tinha pedidos em espera por bloqueios. O serviço registava zero reinícios automáticos. O disco tinha 27,82 GB livres. A verificação encontrou 21 diretórios de recuperação e nenhum diretório temporário de instalação.

Na amostra das últimas oito horas, o serviço registou 0 erros e 3 avisos. Houve 3 cancelamentos ao listar o catálogo de TV. A contagem não permite determinar o efeito nos clientes.

## Reprodução e legendas

Os testes desta revisão usaram conteúdo gerado para o efeito. A [verificação anterior com a conta real no Chrome](https://github.com/martaxi-boss/Vivoapk/blob/9fc137852494c53ac6394a18f337ffec027c45aa/docs/ESTADO_PRODUCAO.md) pertence a 88ce303.

| Ambiente | Verificação |
| --- | --- |
| [LG e Samsung](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809524) | Cada perfil reproduziu dois filmes, um episódio e um canal HLS. O teste confirmou a mudança de áudio, a pausa, a retoma, o avanço e o recuo. No MP4 com 30 legendas, o leitor mostrou inglês nas opções 20 e 23, português nas opções 21 e 22, ocultou o texto ao desligar e recuperou o português na 21. As 16 paragens devolveram HTTP 204. Cada ambiente teve no máximo uma ligação à sua origem. |
| [Web de computador, Android e iPhone](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809524/job/163946353083) | Em cada apresentação, cada um dos três cartões abriu a biblioteca correta com um painel. São nove verificações em Chromium. |
| [Jellyfin Android 2.7.3](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809596) | O emulador abriu Filmes e Séries com os filtros novos. O teste observou o texto SubRip no MKV e três leituras consecutivas para cada escolha no MP4 com 30 legendas, incluindo os dois textos em português, a desativação e o inglês. |
| [Simulador de iPhone](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809596/job/163968118605) | O AVPlayer apresentou as duas legendas portuguesas da amostra longa em MPEG-TS e em fMP4. O [outro ensaio](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809575/job/163947733036) confirmou seis amostras de filme e episódio. A interface da aplicação nativa de iOS fica por testar. |
| [Windows, macOS e Linux](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809518) | Os navegadores e o motor do Jellyfin Media Player reproduziram imagem e áudio. As [seis rotas de legendas e os três navegadores](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809529) passaram as verificações de seleção, avanço, regresso e desativação. Os menus nativos de cada sistema podem ser diferentes. |
| [Negociação do servidor](https://github.com/martaxi-boss/Vivoapk/actions/runs/52952809575) | Onze perfis em 66 combinações com 33 escolhas de português. O teste descodificou 144 fotogramas e o tom correto de áudio em cada uma das 24 respostas dos perfis LG e Samsung. |

### Limites observados

No MP4 com 30 legendas, cada perfil de TV registou dois erros de abertura de vídeo com código 4. O leitor recuperou automaticamente nos quatro casos. No direto sintético, a Samsung Full HD precisou de conversão e mostrou movimento ao fim de cerca de 3,98 s. Na LG e na Samsung UHD, houve movimento em 0,33 s com entrega direta. A medição começou com o relógio do leitor em andamento. Em cada perfil houve 68 leituras de som correspondentes ao tom esperado. O resultado depende desta amostra e do perfil comunicado ao leitor.

### Arranque com uma ligação à origem

O mesmo teste usou MKV com 27 legendas e MP4 com 30, em [88ce303](https://github.com/martaxi-boss/Vivoapk/actions/runs/52876493070) e [878d666](https://github.com/martaxi-boss/Vivoapk/actions/runs/52960094080). As seis reproduções receberam os primeiros 2 MiB e os 16 MiB depois do avanço sem diferenças em relação à origem. O pico foi de uma ligação. Os tempos estão em milissegundos. A preparação mede a resposta de PlaybackInfo. Cada primeiro byte é contado desde o respetivo pedido.

| Cenário | Leitura | Preparação anterior | Preparação atual | Primeiro byte | Primeiro byte após avanço | 16 MiB após avanço |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| MKV com legenda | Inicial | 309 | 305 | 11 | 272 | 1903 |
| MKV com legenda | Repetição | 8 | 6 | 6 | 7 | 18 |
| MP4 sem legenda | Inicial | 1674 | 1596 | 6 | 280 | 1909 |
| MP4 sem legenda | Repetição | 7 | 6 | 6 | 6 | 16 |
| MP4 com legenda | Inicial | 1676 | 1570 | 5 | 279 | 1910 |
| MP4 com legenda | Repetição | 6 | 5 | 5 | 8 | 17 |

Cada execução usou uma máquina temporária diferente. Os valores permitem comparar a ordem de grandeza dos tempos. A descodificação da primeira imagem no televisor depende também do equipamento e da rede.

## Aceitação física pendente

- Na LG, fechar e reabrir a aplicação, entrar pelos três cartões, mudar de categoria com o comando, abrir um título e regressar à grelha. Verificar a ausência de Coleções, Emissoras e Programas e a presença de um único botão Atualizar no início.
- Na Samsung, identificar se a aplicação usa o Web original ou o pacote com extensão. Na primeira verificar a grelha nativa e o tema. Na segunda repetir o percurso da LG após a assinatura e instalação. A versão original pode manter os separadores quando o navegador não aceita as regras de estilo.
- Em cada equipamento testar um filme, um episódio e um canal do fornecedor, incluindo áudio nas colunas, legendas, retoma, mudança de posição e libertação da ligação ao fechar. A utilização simultânea da conta continua sujeita à quota.
