# BOOTSTRAP — VivoAPK: apenas ligação Mega OTT → Jellyfin original

## 1. Ordem definitiva do proprietário — 01/12/2026

**ÚNICO OBJETIVO: pôr o Mega OTT a funcionar no Jellyfin original. A VPS serve exclusivamente para estabelecer a ligação autorizada e assegurar a compatibilidade indispensável. O VivoAPK é apenas o conector/plugin (e o apoio técnico mínimo necessário). Não é um segundo sistema IPTV, um servidor de conteúdos ou um projeto de armazenamento.**

Esta ordem prevalece sobre todos os planos, experiências e instruções anteriores. Não interpretar o histórico como tarefas a retomar. Antes de qualquer intervenção, responder: esta alteração é indispensável para ligar e reproduzir os conteúdos autorizados no Jellyfin original? Se não, não a fazer.

### Experiência obrigatória

1. Abrir a aplicação oficial Jellyfin.
2. Introduzir `https://serveriptv.duckdns.org`, o utilizador Mega OTT e a palavra-passe Mega OTT.
3. Ver automaticamente TV em direto, filmes e séries nas secções originais do Jellyfin, com categorias, cartazes, logótipos, temporadas, episódios e guia TV quando disponíveis na origem.
4. Reproduzir com imagem e som, qualidade original sempre que suportada, arranque e mudança de canal rápidos, no leitor original.

Sem outra conta para o cliente, lista M3U manual, aplicação adicional ou exposição das credenciais e endereço do fornecedor. Preservar autorização, isolamento e expiração de cada subscrição.

**Comportamento IPTV normal (ordem do proprietário):** autenticação única no DNS próprio com as credenciais Mega OTT; catálogo autorizado das três secções disponível conjuntamente e conservado no índice nativo durante a sessão. Abrir a transmissão apenas quando o utilizador escolhe um conteúdo. Não repetir a importação completa, login ou consultas de catálogo desnecessárias na reprodução ou mudança de canal. A passagem preserva os bytes sempre que suportado; evitar processamento, conversões, filas e esperas redundantes. Manter as verificações indispensáveis de autorização, isolamento, expiração e limites do fornecedor. Não confundir o objetivo de arranque rápido e reprodução contínua com uma garantia de latência zero ou disponibilidade da origem.

## 2. Arquitetura única e mínima

```text
Mega OTT — origem única dos conteúdos autorizados
    ↓ ligação sob pedido
VPS — conector/plugin de compatibilidade mínimo
    ↓ endereço público HTTPS DuckDNS
Jellyfin original — apresentação e reprodução nativas
    ↓
Aplicações oficiais Jellyfin
```

O servidor Jellyfin original é indispensável para as suas aplicações oficiais; manter apenas os componentes necessários ao seu funcionamento. O DuckDNS é um endereço, não um tradutor de Xtream. O plugin/conector adapta exclusivamente o necessário às interfaces nativas do Jellyfin. Não recriar funcionalidades que o Jellyfin já possui.

Preservar os bytes e a qualidade da origem quando o perfil do equipamento permite DirectPlay. Qualquer conversão estritamente necessária é decidida pelo motor original Jellyfin. Não impor codecs, resolução, FPS, bitrate, presets ou conversões. A passagem privada mínima não deve tornar-se num segundo motor de reprodução.

**Armazenamento:** o Mega OTT é a única origem de canais, filmes e episódios. A VPS não guarda cópias permanentes dos vídeos, não faz backup de canais, não replica o catálogo num sistema paralelo e não acumula snapshots completos a cada alteração. O índice nativo indispensável do Jellyfin, contas, favoritos, configurações e buffers transitórios limitados não são cópias de conteúdos; conservar apenas o mínimo necessário. O proprietário esclareceu que as imagens primárias disponíveis na origem devem ficar guardadas no armazenamento nativo de imagens/metadados Jellyfin, sem cache paralelo, sem duplicação deliberada e em processamento limitado que preserve a reserva de disco. Não descarregar vídeos, inventar metadados nem repetir pedidos de imagens já guardadas. Preservar os dados de utilizador e a recuperação técnica mínima existente até ser seguro retirá-la.

## 3. Proibições e disciplina de execução

- Não criar APK, leitor, interface, painel, catálogo paralelo, servidor de reprodução, novo serviço, fila, cache ou ponte adicionais.
- Não alterar o núcleo, as DLL oficiais ou a interface Web do Jellyfin. Não recuperar código, binários, protótipos ou árvores antigas de PINK IPTV ou VivoAPK.
- Não reiniciar/reinstalar por rotina, voltar aos testes sintéticos, repetir auditorias genéricas de compatibilidade, mudar DNS ou codecs sem prova de necessidade, ou fazer novas experiências de arquitetura.
- Não voltar ao ciclo de testes sintéticos do player. Não recuperar nem reativar DLL antigas.
- Não acumular backups do catálogo nem introduzir armazenamento permanente de media. Remover apenas resíduos comprovadamente redundantes; proteger contas, favoritos, segredos, configuração e recuperação necessária.
- Corrigir exclusivamente a primeira falha concreta no percurso autorizado da reprodução. Não reduzir a autorização nem contornar recusas do fornecedor.
- Trabalhar na branch operacional `vivoapk/authorized-http-media-20261126`, alinhar `main` como espelho de leitura por árvore idêntica, sem merge de código antigo. Usar a ligação GitHub Actions/Ferrari/REA já existente quando uma intervenção na VPS for necessária. Não criar mecanismos novos.
- Uma compilação verde, um HTTP 200 ou uma validação de codecs não são prova de imagem e som na aplicação oficial.

## 4. Estado instalado — confirmado em 01/12/2026 às 20:50 UTC

**A fonte de verdade é a instalação efetiva, o recibo e os hashes.** [r539](https://github.com/martaxi-boss/VPS/actions/runs/46741480473) confirmou internamente `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, recibo atualizado, quatro serviços ativos e recuperação verificada. Importação nativa em blocos instalada, mantendo as correções r530/r536. Zero ensaios do player.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0, 2820/2348 ficheiros oficiais preservados |
| Plugin | `e06b0df74ef58f707cc90db1b1a7c79d0b29e689` |
| SHA256 DLL plugin | `3ea7a89895c41ec3c40fd797fe86a8be3303327595c478daac7d9758309a7b55` |
| Backend | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador | `a8205cf65df68d002cd20f24d3d2fe754041facd` |
| Compilação/autorização | [46741165068](https://github.com/martaxi-boss/Vivoapk/actions/runs/46741165068), sucesso |
| ZIP do plugin | `2d840f396187a009a01bf8b2da4583cae365dc42b05a7f542fcb29ad8081eb33` |
| Blob imutável | `ae41cf557a11d95de3af9d92437bb603f0d48aeb` |
| Validação adaptador | [46741375930](https://github.com/martaxi-boss/Vivoapk/actions/runs/46741375930), sucesso |
| Transação | `2f6ef682f64d93102f6b034c6c421079f5636b0f`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `4e5d6f01f7c9ac98e1814bfa2a550ebcef332da9642204f36ed65391efa07e35` |

A intervenção foi exclusivamente no plugin; backend, qualidade, núcleo, Web e PIDs dos outros três serviços preservados. Adaptador temporário removido. [r540](https://github.com/martaxi-boss/VPS/actions/runs/46741516267) confirmou a eliminação de um snapshot redundante, libertando 3.486.691.328 bytes; espaço livre 21.915.049.984 bytes. Recuperação ativa, recibo, plugin e serviços inalterados pela limpeza. Oito árvores de staging observadas em r539; r540 não removeu árvores de staging. A melhoria da cobertura das imagens, EPG e reprodução ainda não foi comprovada na aplicação oficial; não reinstalar por rotina.

## 5. Importação integral e aceitação no Jellyfin original

**Ordem atualizada do proprietário (01/12/2026):** corrigir a receção integral das três listas principais antes de novos trabalhos de reprodução. O transporte incremental, o protocolo com marcador de conclusão e a gravação nativa em blocos foram preparados no GitHub. A atualização não está instalada nem aceite; os pins da secção 4 continuam a representar a última produção confirmada. Só ativar ambos os componentes depois de compilação, verificações de autorização e proteção do instalador, com recibo confirmado. Preservar login, DNS, player original e a recuperação ativa.

A nova receção usa o socket privado existente e o mesmo isolamento, com orçamento de transferência total de 1 GiB e 240 s por lista, registo individual limitado e blocos nativos de 64. Os limites de 8 MiB/20 000 das rotas antigas não são removidos globalmente. A revisão não elimina categorias ou conteúdos com resultado vazio, rejeitado ou truncado. As três listas precedem o enriquecimento. Sem API de alterações comprovada, a comparação de índices nativos continua a necessitar de uma lista por tipo por sincronização; o intervalo de nova passagem foi ampliado de dez minutos para seis horas. O limite temporal e a cobertura real precisam de confirmação em produção; não afirmar que todos os volumes cabem nesse orçamento.

A verificação de pertença nas consultas individuais de episódios, detalhes e EPG permanece obrigatória até existir uma forma de evitar a repetição sem enfraquecer a autorização. Não confundir a melhoria do catálogo principal com a aceitação funcional de todos os metadados. O estado instalado anterior e a aceitação pendente são preservados abaixo.


A r539 instalou a importação em blocos nativos, reaproveitamento de entradas iguais e hierarquias recentes, e maior progresso de imagens/EPG na fila existente. As listas mantêm-se divididas pelas categorias autorizadas devido aos limites da origem. A r540 retirou um snapshot redundante. Não repetir a instalação nem retomar tentativas anteriores.

DNS/HTTPS, infraestrutura, catálogo e compatibilidade já foram investigados. As correções de negociação, tempos de espera, renovação de sessão, admissão de catálogo e recuperação de Stop estão instaladas na revisão da secção 4. As provas r519–r524 constam do histórico e de [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md); não transformar essas auditorias numa nova lista de experiências.

Validar a reprodução real na instalação atual, utilizando exclusivamente uma subscrição autorizada e o leitor oficial. Confirmar TV em direto e mudança de canal, filme e episódio, imagem/som, qualidade e Stop. Renovar o login nativo se o reinício tiver deixado um token sem sessão de origem. Se falhar, localizar e corrigir apenas a primeira etapa concreta da ligação que falha. Não pedir credenciais no GitHub, não revelar segredos, nem contornar verificações de segurança. A tentativa mais recente de automatizar o login foi bloqueada antes da execução; não houve resultado de reprodução nem nova instalação.

**Verificação da instalação anterior (01/12/2026, 18:12–18:14 UTC):** [r528](https://github.com/martaxi-boss/VPS/actions/runs/46712036297) e [r529](https://github.com/martaxi-boss/VPS/actions/runs/46712322962) terminaram com REA exit 0 e `completed=true`. O recibo, o hash da DLL, os 75 ficheiros do backend, o plugin carregado, os quatro serviços ativos e HTTPS 200 foram confirmados; produção inalterada. Ambas as execuções fizeram zero logins e zero pedidos de media. Não foram encontrados marcadores de reprodução no ficheiro analisado; r528 tinha leitura truncada e r529 não obteve datas interpretáveis. Esta observação não comprova ausência de utilização nem identifica a causa de uma falha. Não repetir auditorias sem uma tentativa real de reprodução. A aceitação continua pendente.

A aceitação final depende da apresentação e reprodução efetivas nas aplicações oficiais pretendidas (Android, iOS, Windows, LG e Samsung, conforme disponibilidade e suporte nos equipamentos). Não afirmar que está resolvido antes de comprovar imagem e som. Questões de escala, manutenção e otimização só entram no trabalho quando forem indispensáveis à ligação, segurança ou funcionamento solicitado. As limitações conhecidas de sessão, capacidade e proteção dos logs permanecem registadas em ESTADO_PRODUCAO.md; não são motivo para reconstruir o sistema.

## 6. Higiene e referência única

- **Higienização atual r540:** um snapshot redundante retirado (3.112.617.828 bytes lógicos); espaço livre de 18.428.358.656 para 21.915.049.984 bytes (+3.486.691.328). Snapshot ativo de 3.146.829.692 bytes lógicos preservado, assim como uma pasta pre-restore. DLL de 390.144 bytes. Zero reinícios na limpeza, recibo e recuperação intactos. Oito árvores de staging observadas na instalação r539; não certificada a necessidade de todas, nem a sua remoção. Não apagar por suposição.
- **Higienização anterior r537:** dois snapshots redundantes de transações encerradas retirados (6.143.272.122 bytes lógicos); espaço livre de 15.545.774.080 para 22.437.027.840 bytes (+6.891.253.760). Snapshot ativo de 3.112.617.828 bytes lógicos preservado, assim como uma pasta pre-restore. DLL de 381.952 bytes. Zero reinícios na limpeza, recibo e recuperação intactos. Sete árvores de staging observadas na instalação r536, sem certificação de remoção destas em r537. Não apagar por suposição.
- r530 instalou apenas o novo plugin, conservando a recuperação técnica anterior e a nova, sem outras remoções. O espaço livre observado após a instalação é 19.173.933.056 bytes, com seis árvores de staging. A limpeza de recuperação redundante deve respeitar as dependências efetivas do recibo e da transação atuais; não apagar por suposição nem acumular novos snapshots.
- A higiene r518 removeu 22/26 árvores desligadas. A verificação r524 confirmou cinco árvores de staging necessárias à produção e recuperação imediata, sem órfãs nem temporárias. Não recuperar as eliminadas. A pasta histórica `source` permanece por referência do serviço base; não é o backend ativo.
- [r526](https://github.com/martaxi-boss/VPS/actions/runs/46709739820) confirmou a eliminação de oito snapshots redundantes, libertando 13.564.723.200 bytes; espaço livre observado 22.864.945.152 bytes. Plugin 377.856 bytes. Serviços e recibo inalterados. Retido temporariamente o snapshot técnico ativo de 3.063.766.433 bytes e uma pasta pre-restore de 1.376.598.380 bytes lógicos e 3.195 ficheiros, classificada em r529 como diferente da recuperação ativa e, por isso, preservada. Espaço livre observado em r529: 22.864.519.168 bytes. A medição global r525 excedeu o tempo limite; não certifica ausência total de media em disco. Não voltar a acumular cópias completas. A proteção contra restauro de snapshots retirados passou [118 verificações](https://github.com/martaxi-boss/Vivoapk/actions/runs/46709981646).
- Preservar o Jellyfin ativo, incluindo o serviço com nome herdado `jellyfin-pink.service`, o backend indispensável, o cofre, as contas e os dados nativos. Nunca apagar outros projetos ou a recuperação necessária por tentativa.
- Antes de uma alteração indispensável na VPS, confirmar o recibo e os hashes atuais; não restaurar versões antigas nem assumir que o código no GitHub é o instalado.
- O histórico Git, [ARQUIVO.md](docs/ARQUIVO.md) e ESTADO_PRODUCAO.md são evidência, não ordens de trabalho. **Este BOOTSTRAP é o contrato operacional único. O objetivo termina na ligação e reprodução autorizadas do Mega OTT no Jellyfin original.**

