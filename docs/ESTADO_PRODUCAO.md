# VivoAPK em produção

A [revisão debb9d1](https://github.com/martaxi-boss/Vivoapk/commit/debb9d188bacf103009787c62ef1704d92f60c31) está instalada. Fechar completamente a aplicação e voltar a abri-la para carregar os menus atualizados. Não é preciso instalar outro APK.

## Telemóveis e tablets

A orientação do formulário de entrada mantém-se. Ao abrir o Início com sessão iniciada e o aparelho na vertical, o VivoAPK pede a posição horizontal à aplicação. O menu lateral permite desligar ou voltar a ligar **Horizontal automático**. A escolha fica guardada neste dispositivo. Ao terminar a sessão, o VivoAPK liberta a orientação que pediu.

Na horizontal, TV ao vivo, Filmes e Séries aparecem na mesma linha, com a imagem inteira. Se o sistema mantiver o ecrã na vertical, em ecrãs estreitos a TV ao vivo ocupa a primeira linha e os outros dois cartões aparecem lado a lado na segunda. Os restantes carrosséis continuam a permitir deslocação.

No iPhone, manter «Bloquear rotação» ativo nas definições do Jellyfin Mobile para o pedido nativo. O iPad, alguns tablets Android e os navegadores podem manter a orientação escolhida pelo sistema. A aplicação continua a controlar a reprodução.

O [ensaio Android](https://github.com/martaxi-boss/Vivoapk/actions/runs/52993553789/job/164086243902) usou a aplicação oficial 2.7.3 em Android 15 emulado. Nos dois logins, passou de 1080 × 1920 para 1920 × 1080. Filmes, Séries e vídeo abriram na horizontal. Nos [dez ensaios de apresentação](https://github.com/martaxi-boss/Vivoapk/actions/runs/52993553464/job/164081910848) em Chromium, os três cartões ficaram visíveis. O teste da comunicação com o iOS simulou o sistema operativo. A rotação nos aparelhos físicos e a reprodução com o fornecedor aguardam confirmação.

## Verificação do servidor

O [pacote testado](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-debb9d1) passou a [validação completa](https://github.com/martaxi-boss/Vivoapk/actions/runs/52998618350), incluindo PostgreSQL restrito, FFmpeg, escala, atualização e recuperação em ambiente isolado. A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53004482485) passou 30 verificações. Seis amostras registaram zero ligações, processos auxiliares e dispositivos com atividade nos sete minutos anteriores. O instalador voltou a verificar a inatividade imediatamente antes de reiniciar apenas o VivoAPK. Preservou o executável c1c8fc7 e as contagens do catálogo.

A [auditoria independente](https://github.com/martaxi-boss/VPS/actions/runs/53005363631) passou 41 verificações. Às 17h07 UTC, o executável ativo correspondia ao testado, a cópia de recuperação estava disponível e os ficheiros temporários da entrega já tinham sido retirados. As respostas local e pública continham o mesmo código de menus, o mesmo código de legendas Web e a mesma apresentação de TV. O [recibo de consolidação](RECIBO_CONSOLIDACAO.json) e o [registo da instalação](RECIBO_INSTALACAO.json) identificam as provas e a versão de recuperação.

## LG webOS e Samsung Tizen

A correção da revisão c1c8fc7 mantém-se. Os [quatro perfis de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/52993553464) passaram a regressão com a versão móvel. As observações seguintes descrevem o diagnóstico e os testes da revisão c1c8fc7.

A [auditoria de leitura](https://github.com/martaxi-boss/VPS/pull/679) encontrou reprodução direta com áudio inglês e uma faixa portuguesa ainda sem texto disponível. EN identifica a língua do áudio. A preferência de idioma guardada não permite reconstituir o pedido de cada sessão anterior. O catálogo tinha oito fichas de pessoas sem retrato associado.

A alteração identifica o áudio e mostra a língua das legendas ao receber texto no leitor compatível. Mantém a faixa escolhida ao carregar em Play e ao avançar. Os cartões sem retrato passam a apresentar o nome e a ação Ver ficha. As páginas de TV em memória deixam de desviar a grelha da página visível.

Nos [ensaios de TV](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624), o comando escolheu Desativado e depois Português antes de iniciar um MKV com som inglês 5.1 e 25 legendas. Os quatro perfis enviaram e receberam o índice 6. O texto visível nas capturas estava em português no início e depois do avanço. A tecla de confirmação abriu a ficha de uma pessoa sem fotografia. As capturas de TV ao vivo, Filmes e Séries da LG e das duas Samsung com extensão diferiram apenas no último algarismo do relógio. A aplicação Samsung de origem conservou a grelha nativa.

- Na LG e na Samsung com extensão em Full HD e UHD, a faixa selecionada ainda estava em preparação. O leitor pediu as falas correspondentes à posição do vídeo, sem depender de um cookie do navegador.
- Na aplicação de origem da Samsung, o ensaio usou uma legenda já preparada. O indicador de legendas junto ao título requer a extensão. O [pacote Tizen com a extensão](https://github.com/martaxi-boss/Vivoapk/actions/runs/52974813624/artifacts/18332629357) está previsto ficar disponível até 7 de janeiro de 2027 às 13h45 UTC. Requer assinatura e instalação locais. O servidor não atualiza o Web incorporado na aplicação Samsung.
- No ensaio separado do MP4 com 30 legendas, o leitor recuperou de dois erros de formato em cada perfil e completou as seis escolhas de legendas.
- A prova usou os clientes oficiais com interfaces de televisão simuladas em Chromium e vídeo de ensaio. A reprodução no equipamento físico com o fornecedor continua pendente.

A [comparação com Polyfin e Jellyfin](PARIDADE_POLYFIN.md) descreve os critérios de entrega. No teste de TV ao vivo o perfil Tizen Full HD demorou cerca de quatro segundos a apresentar movimento. Os perfis webOS e Tizen UHD demoraram cerca de um terço de segundo. Estes valores pertencem ao ensaio simulado.

## Ficheiro longo e ligação única

Nos seis cenários de regressão do servidor, o perfil Android manteve uma ligação de cada vez à origem e o conteúdo recebido coincidiu com os bytes esperados no início da reprodução e após o avanço. Os tempos estão em milissegundos. Os testes correram em máquinas temporárias diferentes.

| Ficheiro | Acesso | PlaybackInfo anterior | PlaybackInfo atual | Primeiro byte | Primeiro byte ao avançar | Leitura de 16 MiB ao avançar |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| MKV com legenda | Inicial | 294 | 311 | 15 | 274 | 1915 |
| MKV com legenda | Repetição | 4 | 9 | 9 | 9 | 23 |
| MP4 sem legenda | Inicial | 1492 | 1682 | 8 | 279 | 1920 |
| MP4 com legenda reativada | Repetição | 4 | 8 | 8 | 8 | 23 |
| MP4 com legenda | Inicial | 1493 | 1690 | 8 | 279 | 1922 |
| MP4 com legenda | Repetição | 4 | 8 | 9 | 10 | 21 |

## Teste no televisor

Fechar e reabrir a aplicação na LG. Escolher Português na ficha de um MKV com som inglês antes de carregar em Play. Verificar as falas no início, depois de avançar e ao retomar. Desligar as legendas e confirmar que o texto desaparece. Confirmar também que OK abre a ficha de uma pessoa sem fotografia. Na Samsung, repetir o percurso após instalar a versão assinada com extensão. A aceitação no equipamento real com o fornecedor continua pendente.
