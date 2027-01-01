# VivoAPK em produção

A [revisão e9d3d3d](https://github.com/martaxi-boss/Vivoapk/commit/e9d3d3de498b94041b781d477478d3b297381185) está instalada desde 2027-01-01. A aplicação oficial continua a usar o leitor escolhido pelo utilizador. A alteração é servida pelo VivoAPK quando o Jellyfin carrega a página do servidor.

## Legendas no Android

O Jellyfin Web pode dividir por oito uma velocidade que o aparelho já indica em megabits por segundo. Se o limite ficar abaixo do débito do filme, a conversão pode deixar o nome da faixa no menu enquanto o ficheiro externo de legendas ainda está incompleto.

O ajuste aplica-se a filmes e episódios no leitor integrado do Android. Só atua quando o limite coincide com esse cálculo e uma medição recente do próprio Jellyfin confirma capacidade. Mantém a margem de 30% sobre o débito medido e respeita a capacidade anunciada pela ligação. A qualidade manual, a poupança de dados, as preferências guardadas e os outros leitores mantêm-se.

| Ensaio com o MKV de 32 faixas | Pedido | Texto em português |
| --- | ---: | --- |
| Automático antes da correção | 175 kbps | Ausente |
| Automático com a correção | 2 Mbps | Visível |
| Manual a 4 Mbps | 4 Mbps | Visível |
| Manual a 175 kbps com extração pendente | 175 kbps | Ausente |

O [ensaio inicial](https://github.com/martaxi-boss/Vivoapk/actions/runs/53074179979/job/164348467799) e a [repetição](https://github.com/martaxi-boss/Vivoapk/actions/runs/53078825882/job/164363441226) usaram o Jellyfin 2.7.3 no emulador Android 15 e conteúdo sintético. A medição do modo automático simulou uma ligação anunciada de 2 Mbps. O teste confirmou a marca de Português em três imagens seguidas e o desaparecimento do texto ao desligar as legendas. Também confirmou duas faixas portuguesas, a opção de desligar e Inglês no MP4. A conta temporária usou uma ligação de cada vez.

Uma ligação lenta ou uma conversão obrigatória pode deixar a pista indisponível até existir uma legenda externa completa. Na sessão observada no servidor houve conversão e a extração da faixa estava incompleta. A leitura posterior das preferências não comprova o limite que estava em vigor no momento da reprodução. Fica por comprovar a reprodução do filme original no aparelho físico.

## Apresentação horizontal

O manifesto Web pede a orientação horizontal. Se o sistema mantiver uma janela vertical, a página orienta o conteúdo completo. No Android, o leitor integrado liberta a orientação ao fechar. Tanto no MKV como no MP4, o primeiro «Voltar» mostrou uma rotação ao regressar à ficha. Os regressos à biblioteca e ao Início mantiveram-se na horizontal. No leitor Web do mesmo APK, os três regressos mantiveram-se na horizontal no ensaio MKV. A [prova adicional](https://github.com/martaxi-boss/Vivoapk/actions/runs/53083033326/job/164382111218) confirmou o sinal de áudio e o texto em português no MKV de 29 faixas.

O [ensaio dos clientes](https://github.com/martaxi-boss/Vivoapk/actions/runs/53078825888) verificou as pistas de texto e a orientação em simuladores da Apple. Os [testes de televisão](https://github.com/martaxi-boss/Vivoapk/actions/runs/53078825880) abrangem perfis LG webOS e Samsung Tizen. A verificação física fica em aberto.

## Instalação e recuperação

O [pacote](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-e9d3d3d) passou a [validação integral](https://github.com/martaxi-boss/Vivoapk/actions/runs/53081377242), incluindo os testes PostgreSQL, as seis leituras de ficheiros longos com avanço e uma única ligação, o arranque, a atualização e a recuperação em ambiente isolado.

A [instalação](https://github.com/martaxi-boss/VPS/actions/runs/53087369542) preservou a versão ab7b0ae. Confirmou a ausência de atividade recente, ligações e processos auxiliares antes da troca e voltou a confirmar a disponibilidade antes de reiniciar apenas o VivoAPK. A [verificação independente](https://github.com/martaxi-boss/VPS/actions/runs/53087603775) confirmou o executável, a recuperação, o manifesto e os ficheiros servidos localmente e por HTTPS. O [manifesto de produção](CANDIDATO.json), o [recibo de instalação](RECIBO_INSTALACAO.json) e o [relatório de consolidação](RECIBO_CONSOLIDACAO.json) guardam a proveniência.

## LG webOS e Samsung Tizen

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
