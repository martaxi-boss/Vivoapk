# Ensaio isolado Android — ponte NativeShell

**Estado: protótipo executável offline, não integrado, sem deploy.** Autorização do proprietário para avançar com o ensaio controlado em 12/12/2026. Não autoriza instalação em produção, alteração do cliente oficial ou substituição do candidato anterior.

O protótipo reutiliza exclusivamente a assinatura da ponte oficial NativeShell.enableFullscreen()/disableFullscreen() (Jellyfin Android v2.7.3). É intencionalmente separado do código executável e não é servido pelo Polyfin. Não existe nenhum listener, temporizador, alteração de player, configuração de VPS ou ativação automática real. Apenas o orquestrador de teste pode fornecer as confirmações de telefone Android real, sessão autenticada, painel seguro, ausência do leitor/atividade nativa e entrada inicial. Estas confirmações não são inferidas de DOM, foco, viewport, user-agent, resize ou playbackstop Web. A chamada nativa não confirma rotação nem propriedade do fullscreen; o retorno automático do leitor continua bloqueado até encontrar sinal inequívoco. O protótipo não é uma solução pronta para produção.

## Reproduzir

```sh
node docs/ensaios/orientacao-android/probe.test.cjs
```

34/34 verificações em JavaScript com bridge e armazenamento simulados passaram nesta intervenção. O mesmo código de teste está preservado neste diretório. A simulação verifica pré-condições, exclusão de desktop/TV/iOS, telefone/versão/escopo aprovados, uma única chamada por entrada confirmada, preferência persistente, ausência de reativação/repetição e falhas seguras. Não demonstra a orientação física, nem que as confirmações requeridas possam ser obtidas automaticamente no APK oficial. O estado atual não satisfaz ainda os gates O01–O14 do plano.

## Próximo gate

Confirmar versão Jellyfin no telefone do proprietário, criar ambiente de aceitação isolado sem alterar serviço/candidato em curso e provar a entrada e retorno nativos no aparelho. Não integrar se não existir sinal seguro de ciclo de vida. Para uma aplicação oficial intacta, a abertura antes de carregar a Web do servidor continua fora de controlo. Nenhuma distribuição Android própria foi autorizada. Depois do ensaio, integrar apenas se aprovado; caso contrário retirar o protótipo experimental e preservar apenas a evidência necessária, sem acumular branches/resíduos.
