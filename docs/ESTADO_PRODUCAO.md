# VivoAPK em produção

A [versão 64b61e8](https://github.com/martaxi-boss/Vivoapk/commit/64b61e8d23fa56298a4601f85e704309d0b6d81d) entrou em serviço em 2027-01-01 às 23:07:06 UTC. A base é o Polyfin 0.101.1. A atualização adapta a retoma da versão 0.190.0 e mantém o login Mega OTT, a escolha de leitor do Jellyfin, as legendas e os limites de ligação. O esquema da base de dados manteve as oito migrações.

## Versão validada a aguardar instalação

O [pacote b4759d4](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-b4759d4) passou as [32 tarefas de compatibilidade](https://github.com/martaxi-boss/Vivoapk/pull/74/checks) e as [seis tarefas da versão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53232239333). O [recibo](VALIDATED_RELEASE.json) fixa as somas de verificação do pacote e do executável. A revisão traduz o número da primeira legenda do MKV no Jellyfin Android 2.7.3 e evita pedidos à origem comercial destinados apenas a identificar o vídeo para serviços de legendas.

O [ensaio integrado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53230000861/job/164840594714) confirmou português ao iniciar, ao desligar e voltar a ligar em Auto, a 4 Mbps e a 175 kbps com índice normal. Com as pistas em espera e conversão a 175 kbps, a legenda continua indisponível. O sistema Android pode rodar brevemente no regresso à ficha. Falta a aceitação em aparelhos físicos.

## Continuar a ver

Os [testes de retoma e sessão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348256) verificaram filmes e episódios. Uma saída nos primeiros segundos preserva os 20 minutos guardados. Uma posição atrasada não substitui a sessão mais recente. Uma segunda paragem sem posição não dá o título como visto. Recuar de propósito e retirar o título da lista continuam a funcionar. O regresso imediato do vídeo Web à mesma biblioteca repõe o filtro e a página de «Continuar a ver».

A [primeira validação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53199028431) encontrou três falhas ao sair ou substituir um dispositivo que ainda não tinha iniciado a reprodução. O [pedido 70](https://github.com/martaxi-boss/Vivoapk/pull/70) trata a ausência de sessão e testa também a limpeza repetida e o isolamento entre dispositivos.

## Android e outros clientes

A página corrige o lado dos menus quando o telefone dá meia volta. O [ensaio de comparação](https://github.com/martaxi-boss/Vivoapk/actions/runs/53165957713) documenta o caso. O leitor integrado continua a ser o oficial. Ao regressar à ficha com o dispositivo ao alto, o Android ainda pode passar brevemente pela vertical. O enquadramento do conteúdo e a orientação do sistema são medições distintas.

| Jellyfin Android 2.7.3 no emulador | Reprodução | Regressos sem rotação do sistema | Amostras com conteúdo cortado |
| --- | --- | ---: | ---: |
| [MKV de lado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348269/job/164745820075) | DirectPlay | 3/3 | 0 |
| [MP4 de lado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348269/job/164745820304) | DirectPlay | 3/3 | 0 |
| [MKV com rotação bloqueada](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348269/job/164745820131) | DirectPlay | 3/3 | 0 |
| [MKV ao alto](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348269/job/164745820343) | DirectPlay | 2/3 | 0 |

O [teste integrado](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348269/job/164745819899) confirmou o português depois de desligar e voltar a selecionar a legenda com qualidade automática e a 4 Mbps. A [repetição da seleção de legendas](https://github.com/martaxi-boss/Vivoapk/actions/runs/53208883257/job/164778716761) confirmou três imagens seguidas em português, romeno, polaco e sem texto. Estes testes mediram a seleção manual no leitor.

### Primeira reprodução no Android

Em 2 de janeiro, quatro [ensaios com a versão instalada](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057) leram o texto na imagem antes de abrir o menu do leitor. Cada ensaio começou com uma instalação limpa do Jellyfin 2.7.3 no emulador Android 15, português nas preferências e o mesmo MKV sintético com 32 pistas SubRip e um vídeo PNG no fim.

| Qualidade | Preparação das pistas | Primeiro texto | Desligar | Voltar a escolher Português |
| --- | --- | --- | --- | --- |
| [Auto a 2 Mbps](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057/job/164832735615) | Índice normal | Polaco | Sem texto | Português |
| [Auto a 2 Mbps](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057/job/164832735630) | 32 em espera | Polaco | Sem texto | Português |
| [175 kbps](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057/job/164832735323) | 32 localizadas | Polaco | Sem texto | Português |
| [175 kbps](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057/job/164832735549) | 32 em espera | Sem texto | Sem texto | Sem texto |

Na primeira abertura, a ficha enviou a posição 25, que identifica a pista portuguesa no ficheiro. O leitor integra o vídeo PNG antes do texto. Na sua lista, 25 já corresponde ao polaco e 26 ao português. O [cliente Android](https://github.com/jellyfin/jellyfin-android/blob/9a5f9be6a76da47ca07733b982a12dbd0f75539b/app/src/main/java/org/jellyfin/mobile/player/source/JellyfinMediaSource.kt) usa o número explícito antes da preferência devolvida pelo servidor.

Com a conversão a 175 kbps, o leitor recebe ficheiros externos quando o índice permite localizar as pistas. Ao marcar todas as pistas como pendentes, a simulação impede essa entrega. Todos os ensaios respeitaram o limite de uma ligação e registaram a paragem.

Passaram as [dez verificações de clientes e compatibilidade](https://github.com/martaxi-boss/Vivoapk/pull/70/checks), com 32 tarefas. Incluem reprodução no Android, Android TV, Web, Windows, macOS e Linux, simulação no iPhone e iPad e [quatro perfis de televisão no Chrome](https://github.com/martaxi-boss/Vivoapk/actions/runs/53200348252). Os testes usaram dados e vídeos sintéticos. Falta a aceitação em aparelhos físicos e com a origem comercial.

A [primeira variante](https://github.com/martaxi-boss/Vivoapk/actions/runs/53228401835) só interpretava números e falhou as quatro verificações de idioma. O Jellyfin envia também o número da pista como texto decimal. Seguindo a [leitura de PlayOptions](https://github.com/jellyfin/jellyfin-android/blob/9a5f9be6a76da47ca07733b982a12dbd0f75539b/app/src/main/java/org/jellyfin/mobile/player/interaction/PlayOptions.kt), a segunda variante interpretou ambos os formatos. As três primeiras imagens legíveis mostraram português em [Auto com índice normal](https://github.com/martaxi-boss/Vivoapk/actions/runs/53229129528/job/164837748514), [Auto com as pistas em espera](https://github.com/martaxi-boss/Vivoapk/actions/runs/53229129528/job/164837748509) e [175 kbps com as pistas localizadas](https://github.com/martaxi-boss/Vivoapk/actions/runs/53229129528/job/164837748234). Estes resultados são de laboratório.

## Desempenho e catálogo

A [validação dos vídeos longos](https://github.com/martaxi-boss/Vivoapk/actions/runs/53204402968/job/164758721088) confirmou os intervalos de bytes do vídeo e do avanço, a reprodução direta e o limite de uma ligação por cenário. Os tempos abaixo medem a preparação do servidor em laboratório. O tempo até aparecer imagem também depende da rede e do aparelho.

| Cenário | Primeira preparação | Segunda preparação |
| --- | ---: | ---: |
| MKV com legenda | 306 ms | 7 ms |
| MP4 com legendas desativadas | 1814 ms | 7 ms |
| MP4 com legenda | 1788 ms | 6 ms |

O [ensaio de arranque](https://github.com/martaxi-boss/Vivoapk/actions/runs/53227569057/job/164832735737) localizou duas leituras de 64 KiB destinadas à identificação do vídeo para fornecedores de legendas. A origem comercial só oferece catálogo, metadados e reprodução. Na [comparação isolada](https://github.com/martaxi-boss/Vivoapk/actions/runs/53228401835/job/164835406491), a variante aproveitou os dados disponíveis em memória sem abrir ligações só para calcular esse identificador.

| Vídeo com legendas | Pedidos iniciais da versão instalada | Pedidos da variante | Preparação instalada | Preparação da variante |
| --- | ---: | ---: | ---: | ---: |
| MKV na primeira série | 3 | 2 | 308 ms | 228 ms |
| MP4 com índice no fim, primeira série | 6 | 4 | 1 712 ms | 1 646 ms |
| MP4 com índice no fim, repetição a frio | 6 | 4 | 1 715 ms | 1 646 ms |
| MP4 com índice no início | 4 | 2 | 1 660 ms | 1 505 ms |

As 36 medições incluem o arranque a frio e a repetição, MP4 com e sem legendas e MKV com legenda. Mantiveram reprodução direta, avanço com bytes exatos e máximo de uma ligação por cenário. Na repetição não houve novos pedidos antes da resposta de preparação. Cada pedido à origem simulada tinha 75 ms de espera.

A consulta de pesquisa anterior foi mantida. A [alternativa medida](https://github.com/martaxi-boss/Vivoapk/actions/runs/53195193488) fez uma pesquisa de filmes passar de 149 para 2 778 ms. O [ensaio de referência](https://github.com/martaxi-boss/Vivoapk/actions/runs/53196029088) não justifica uma alteração à pesquisa ou à abertura de temporadas.

## Entrega e recuperação

O [pacote publicado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-64b61e8) passou a [validação completa](https://github.com/martaxi-boss/Vivoapk/actions/runs/53204402968) antes da [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53213786209). A [conferência do recibo](https://github.com/martaxi-boss/VPS/actions/runs/53213954832) confirmou a cópia da versão 47b1b29, seis amostras sem ligações nem processos auxiliares do leitor e sete minutos sem atividade recente. O instalador repetiu a verificação antes da troca e do reinício exclusivo do VivoAPK.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/53214013136) passou os [56 controlos](https://github.com/martaxi-boss/VPS/actions/runs/53214116874). O catálogo manteve 285 071 filmes, 114 053 séries e 41 627 canais. Os ficheiros Web locais e públicos coincidiram com os do código aprovado. O instalador retirou os ficheiros temporários e preservou a [versão anterior](archive/47b1b29/CANDIDATO.json).

A [limpeza no GitHub](https://github.com/martaxi-boss/Vivoapk/actions/runs/53213419921) retirou 36 cópias temporárias repetidas, num total de 1 159 193 465 bytes. As versões publicadas e cada conjunto distinto de ficheiros Tizen foram preservados. Os [dados de instalação](RECIBO_INSTALACAO.json) e o [resultado consolidado](RECIBO_CONSOLIDACAO.json) identificam as revisões e as provas.

A [auditoria de 2 de janeiro](https://github.com/martaxi-boss/VPS/actions/runs/53226618465) e a [conferência do resultado](https://github.com/martaxi-boss/VPS/actions/runs/53226740310) voltaram a validar os 56 controlos. Às 01h01 UTC, o serviço tinha 285 071 filmes, 114 056 séries e 41 627 canais. As nove sondagens locais e públicas receberam HTTP 200. O diário devolveu zero linhas no intervalo consultado, pelo que a auditoria não comprova a experiência dos clientes durante a reprodução.

## Ensaios anteriores de legendas no Android

O Jellyfin Web pode dividir por oito uma velocidade que o aparelho já indica em megabits por segundo. Se o limite ficar abaixo do débito do filme, a conversão pode deixar o nome da faixa no menu enquanto o ficheiro externo de legendas ainda está incompleto.

O ajuste aplica-se a filmes e episódios no leitor integrado do Android. Só atua quando o limite coincide com esse cálculo e uma medição recente do próprio Jellyfin confirma capacidade. Mantém a margem de 30% sobre o débito medido e respeita a capacidade anunciada pela ligação. A qualidade manual, a poupança de dados, as preferências guardadas e os outros leitores mantêm-se.

| Ensaio com o MKV de 32 faixas | Pedido | Português após seleção no leitor |
| --- | ---: | --- |
| Automático antes da correção | 175 kbps | Ausente |
| Automático com a correção | 2 Mbps | Visível |
| Manual a 4 Mbps | 4 Mbps | Visível |
| Manual a 175 kbps com extração pendente | 175 kbps | Ausente |

O [ensaio inicial](https://github.com/martaxi-boss/Vivoapk/actions/runs/53074179979/job/164348467799) e a [repetição](https://github.com/martaxi-boss/Vivoapk/actions/runs/53078825882/job/164363441226) usaram o Jellyfin 2.7.3 no emulador Android 15 e conteúdo sintético. A medição do modo automático simulou uma ligação anunciada de 2 Mbps. O teste confirmou a marca de Português em três imagens seguidas e o desaparecimento do texto ao desligar as legendas. Também confirmou duas faixas portuguesas, a opção de desligar e Inglês no MP4. A conta temporária usou uma ligação de cada vez.

Uma ligação lenta ou uma conversão obrigatória pode deixar a pista indisponível até existir uma legenda externa completa. Na sessão observada no servidor houve conversão e a extração da faixa estava incompleta. A leitura posterior das preferências não comprova o limite que estava em vigor no momento da reprodução. Fica por comprovar a reprodução do filme original no aparelho físico.

## Compatibilidade e ensaios anteriores em LG webOS e Samsung Tizen

Os [quatro perfis de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/53146157401) apresentaram a legenda portuguesa depois de avançar e mantiveram a emissão em direto. O ensaio usa Chrome e os clientes oficiais. Falta a confirmação em televisores. A LG carrega a página do servidor. Num cliente Samsung que incorpore os ficheiros Web, a nova verificação de texto só estará ativa quando o pacote local incluir o ficheiro atualizado.

A correção da revisão c1c8fc7 mantém-se. Os [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53037802585) passaram a regressão com a nova revisão. As observações seguintes descrevem o diagnóstico e os testes da revisão c1c8fc7.

A [auditoria de leitura](https://github.com/martaxi-boss/VPS/pull/679) encontrou reprodução direta com áudio inglês e uma faixa portuguesa ainda sem texto disponível. EN identifica a língua do áudio. A preferência de idioma guardada não permite reconstituir o pedido de cada sessão anterior. O catálogo tinha oito fichas de pessoas sem retrato associado.

A alteração identifica o áudio e mostra a língua das legendas ao receber texto no leitor compatível. Mantém a faixa escolhida ao carregar em Play e ao avançar. Os cartões sem retrato passam a apresentar o nome e a ação Ver ficha. As páginas de TV em memória deixam de desviar a grelha da página visível.

Nos [ensaios de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624), o comando escolheu Desativado e depois Português antes de iniciar um MKV com som inglês 5.1 e 25 legendas. Os quatro perfis enviaram e receberam o índice 6. O texto visível nas capturas estava em português no início e depois do avanço. A tecla de confirmação abriu a ficha de uma pessoa sem fotografia. As capturas de TV ao vivo, Filmes e Séries da LG e das duas Samsung com extensão diferiram apenas no último algarismo do relógio. A aplicação Samsung de origem conservou a grelha nativa.

- Na LG e na Samsung com extensão em Full HD e UHD, a faixa selecionada ainda estava em preparação. O leitor pediu as falas correspondentes à posição do vídeo, sem depender de um cookie do navegador.
- Na aplicação de origem da Samsung, o ensaio usou uma legenda já preparada. O indicador de legendas junto ao título requer a extensão. O [pacote Tizen com a extensão](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624/artifacts/18332629357) está previsto ficar disponível até 7 de janeiro de 2027 às 13h45 UTC. Requer assinatura e instalação locais. O servidor não atualiza o Web incorporado na aplicação Samsung.
- No ensaio separado do MP4 com 30 legendas, o leitor recuperou de dois erros de formato em cada perfil e completou as seis escolhas de legendas.
- A prova usou os clientes oficiais com interfaces de televisão simuladas em Chromium e vídeo de ensaio. A reprodução no equipamento físico com o fornecedor continua pendente.

A [comparação com Polyfin e Jellyfin](PARIDADE_POLYFIN.md) descreve os critérios de entrega. No teste de TV ao vivo o perfil Tizen Full HD demorou cerca de quatro segundos a apresentar movimento. Os perfis webOS e Tizen UHD demoraram cerca de um terço de segundo. Estes valores pertencem ao ensaio simulado.

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
