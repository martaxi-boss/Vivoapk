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
- Antes de qualquer intervenção, confirmar a referência ativa e a capacidade real da VPS. Investigar primeiro o código original e as provas da aplicação; não instalar experiências, não repetir testes de reprodução e não acumular árvores temporárias. Um resultado verde do workflow não substitui o resultado interno do REA. Higienização apenas de resíduos comprovadamente redundantes, sem tocar em dados ativos, outros projetos ou recuperação necessária.
- Não acumular backups do catálogo nem introduzir armazenamento permanente de media. Remover apenas resíduos comprovadamente redundantes; proteger contas, favoritos, segredos, configuração e recuperação necessária.
- Corrigir exclusivamente a primeira falha concreta no percurso autorizado da reprodução. Não reduzir a autorização nem contornar recusas do fornecedor.
- Trabalhar na branch operacional `vivoapk/authorized-http-media-20261126`, alinhar `main` como espelho de leitura por árvore idêntica, sem merge de código antigo. Usar a ligação GitHub Actions/Ferrari/REA já existente quando uma intervenção na VPS for necessária. Não criar mecanismos novos.
- Uma compilação verde, um HTTP 200 ou uma validação de codecs não são prova de imagem e som na aplicação oficial.

## 4. Estado instalado — confirmado em 01/12/2026 às 21:39 UTC

**A fonte de verdade é a instalação efetiva, o recibo e os hashes.** [r541](https://github.com/martaxi-boss/VPS/actions/runs/46749964729) preparou o backend; [r542](https://github.com/martaxi-boss/VPS/actions/runs/46750818216) confirmou internamente REA exit 0, `completed=true`, `production_activation=true`, `journal_phase=committed`, `rolled_back=false`, recibo atualizado, quatro serviços ativos e recuperação verificada. Backend e plugin progressivos estão ativos; zero ensaios do player.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0, 2820/2348 ficheiros oficiais preservados |
| Plugin e backend | `5d0b5b0503762546e1d810875aabc90aa155fed4` |
| SHA256 DLL plugin | `6356fcccff1d5e462c59cfee55c15f30df61d4feda0a09ea75ebda9a56a21a17` |
| Digest backend, 77 ficheiros | `bc133963f2de2567bb324678900c5b0d2c48c2b371b6e472aa15a50f059a3cbf` |
| Adaptador | `a1faebb90b442f00aa5288d5e8676282ff648cde` |
| Compilação/autorização | [46749569734](https://github.com/martaxi-boss/Vivoapk/actions/runs/46749569734), sucesso |
| Validação backend | [46749569897](https://github.com/martaxi-boss/Vivoapk/actions/runs/46749569897), sucesso |
| ZIP do plugin | `34f9000e54853e3bbc6fcc7f5aeb48d839c98e7850d59e155e53116444482899` |
| Blob imutável | `a24cdb226f92fd5d2aa9592348f3ce4ddbd0f68e` |
| Validação adaptador | [46750674947](https://github.com/martaxi-boss/Vivoapk/actions/runs/46750674947), sucesso |
| Transação | `e9cba951d8022274918b0885dcc5e214bab2b0e0`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `c68f3f3d6b79b441b9658e6b7afbf8c19c0a6532f90c9ce92fa0ae46df99380d` |

Núcleo e Web oficiais preservados, adaptador temporário removido, manifesto e cópias de controlo da recuperação ativa verificados; journal anterior preservado. Espaço livre após r542: 18.251.087.872 bytes. A verificação de acesso anónimo à nova rota privada passou. O relatório não certificou a amostra de imagem nativa (anonymous_native_artwork_denied=false, sem demonstração de acesso indevido). Aceitação do catálogo completo, imagens/EPG e reprodução real continua pendente. Não reinstalar por rotina.

**Bloqueio operacional r545 (01/12/2026, 21:54 UTC):** [execução GitHub](https://github.com/martaxi-boss/VPS/actions/runs/46753938007) verde na infraestrutura, mas o relatório REA devolveu `completed=false`, `production_activation=false`, `reason=snapshot_space_or_budget`, `rolled_back=false`, quatro serviços ativos, journal anterior intacto e adaptador temporário removido. A correção de imagens candidata `c8f2d2ad041fa08c94023d9499fc8c7fd047f67e` passou [compilação e autorização](https://github.com/martaxi-boss/Vivoapk/actions/runs/46753385821); o adaptador `684ff9e8acb7eb518832b099ac9c159c11a478ac` passou [proteções](https://github.com/martaxi-boss/Vivoapk/actions/runs/46753806658). Não foi instalada. O estado ativo continua r542. A reserva exigida inclui 8 GiB livres mais três vezes o tamanho lógico do snapshot e 256 MiB. Não baixar essa proteção, repetir a instalação sem capacidade comprovada ou criar novos snapshots por rotina. A remoção de recuperação redundante anteriormente solicitada foi bloqueada pela verificação de segurança; manter os dados intactos até existir classificação segura e execução permitida.

## 5. Importação integral e aceitação no Jellyfin original

**Ordem atualizada do proprietário (01/12/2026):** corrigir a receção integral das três listas principais antes de novos trabalhos de reprodução. O transporte incremental, o protocolo com marcador de conclusão e a gravação nativa em blocos estão instalados em r542, com recibo confirmado. A aceitação funcional ainda está pendente. Não repetir a implantação. Preservar login, DNS, player original e a recuperação ativa.

A nova receção usa o socket privado existente e o mesmo isolamento, com orçamento de transferência total de 1 GiB e 240 s por lista, registo individual limitado e blocos nativos de 64. Os limites de 8 MiB/20 000 das rotas antigas não são removidos globalmente. A revisão não elimina categorias ou conteúdos com resultado vazio, rejeitado ou truncado. As três listas precedem o enriquecimento. Sem API de alterações comprovada, a comparação de índices nativos continua a necessitar de uma lista por tipo por sincronização; o intervalo de nova passagem foi ampliado de dez minutos para seis horas. O limite temporal e a cobertura real precisam de confirmação em produção; não afirmar que todos os volumes cabem nesse orçamento.

A verificação de pertença nas consultas individuais de episódios, detalhes e EPG permanece obrigatória até existir uma forma de evitar a repetição sem enfraquecer a autorização. Não confundir a melhoria do catálogo principal com a aceitação funcional de todos os metadados. O estado instalado é o da secção 4; a aceitação permanece pendente.


A r539 instalou a importação em blocos nativos, reaproveitamento de entradas iguais e hierarquias recentes, e maior progresso de imagens/EPG na fila existente. Esse método anterior foi substituído na r542 pela receção incremental das três listas principais. A r540 retirou um snapshot redundante. Não repetir a instalação nem retomar tentativas anteriores.

DNS/HTTPS, infraestrutura, catálogo e compatibilidade já foram investigados. As correções de negociação, tempos de espera, renovação de sessão, admissão de catálogo e recuperação de Stop estão instaladas na revisão da secção 4. As provas r519–r524 constam do histórico e de [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md); não transformar essas auditorias numa nova lista de experiências.

Validar a reprodução real na instalação atual, utilizando exclusivamente uma subscrição autorizada e o leitor oficial. Confirmar TV em direto e mudança de canal, filme e episódio, imagem/som, qualidade e Stop. Renovar o login nativo se o reinício tiver deixado um token sem sessão de origem. Se falhar, localizar e corrigir apenas a primeira etapa concreta da ligação que falha. Não pedir credenciais no GitHub, não revelar segredos, nem contornar verificações de segurança. A tentativa mais recente de automatizar o login foi bloqueada antes da execução; não houve resultado de reprodução nem nova instalação.

**Verificação da instalação anterior (01/12/2026, 18:12–18:14 UTC):** [r528](https://github.com/martaxi-boss/VPS/actions/runs/46712036297) e [r529](https://github.com/martaxi-boss/VPS/actions/runs/46712322962) terminaram com REA exit 0 e `completed=true`. O recibo, o hash da DLL, os 75 ficheiros do backend, o plugin carregado, os quatro serviços ativos e HTTPS 200 foram confirmados; produção inalterada. Ambas as execuções fizeram zero logins e zero pedidos de media. Não foram encontrados marcadores de reprodução no ficheiro analisado; r528 tinha leitura truncada e r529 não obteve datas interpretáveis. Esta observação não comprova ausência de utilização nem identifica a causa de uma falha. Não repetir auditorias sem uma tentativa real de reprodução. A aceitação continua pendente.

A aceitação final depende da apresentação e reprodução efetivas nas aplicações oficiais pretendidas (Android, iOS, Windows, LG e Samsung, conforme disponibilidade e suporte nos equipamentos). Não afirmar que está resolvido antes de comprovar imagem e som. Questões de escala, manutenção e otimização só entram no trabalho quando forem indispensáveis à ligação, segurança ou funcionamento solicitado. As limitações conhecidas de sessão, capacidade e proteção dos logs permanecem registadas em ESTADO_PRODUCAO.md; não são motivo para reconstruir o sistema.

## 6. Higiene e referência única

**Inventário r546 — 01/12/2026, 21:59 UTC:** [relatório](https://github.com/martaxi-boss/VPS/actions/runs/46754670750) com `completed=true`, zero mutações, zero reinícios, zero logins/pedidos de media, recibo e DLL r542 inalterados e quatro serviços ativos. Espaço livre: 17.846.816.768 bytes; tamanho lógico nativo: 3.300.487.548 bytes; reserva do instalador: 18.759.832.692 bytes; défice: 913.015.924 bytes. O tamanho nativo está dentro do limite do motor de snapshots. Existem dois snapshots completos com manifestos válidos: ativo r542 `e9cba951d8022274918b0885dcc5e214bab2b0e0` (3.537.661.952 bytes alocados) e anterior r539 `2f6ef682f64d93102f6b034c6c421079f5636b0f` (3.537.649.664 bytes alocados). Os outros onze snapshots inventariados estão retirados, sem os dois payloads. Dez árvores de staging; candidato compilado `c8f2d2ad041fa08c94023d9499fc8c7fd047f67e` ocupa 421.888 bytes alocados. Uma pasta pre-restore preservada. O inventário confirma identidade e manifestos, mas não exclui todas as dependências ou referências de processos ao snapshot anterior. A higienização física anterior foi bloqueada pela verificação de segurança; nenhum snapshot foi removido nesta execução. Não insistir em operações bloqueadas, não reduzir a reserva de segurança e não repetir a ativação até existir espaço comprovado. A r542 continua instalada; r545 permanece candidata.

- **Higienização anterior r540:** um snapshot redundante retirado (3.112.617.828 bytes lógicos); espaço livre de 18.428.358.656 para 21.915.049.984 bytes (+3.486.691.328). Snapshot então ativo de 3.146.829.692 bytes lógicos preservado, assim como uma pasta pre-restore. DLL de 390.144 bytes. Zero reinícios na limpeza, recibo e recuperação intactos. Oito árvores de staging observadas na instalação r539; não certificada a necessidade de todas, nem a sua remoção. Não apagar por suposição.
- **Higienização anterior r537:** dois snapshots redundantes de transações encerradas retirados (6.143.272.122 bytes lógicos); espaço livre de 15.545.774.080 para 22.437.027.840 bytes (+6.891.253.760). Snapshot ativo de 3.112.617.828 bytes lógicos preservado, assim como uma pasta pre-restore. DLL de 381.952 bytes. Zero reinícios na limpeza, recibo e recuperação intactos. Sete árvores de staging observadas na instalação r536, sem certificação de remoção destas em r537. Não apagar por suposição.
- r530 instalou apenas o novo plugin, conservando a recuperação técnica anterior e a nova, sem outras remoções. O espaço livre observado após a instalação é 19.173.933.056 bytes, com seis árvores de staging. A limpeza de recuperação redundante deve respeitar as dependências efetivas do recibo e da transação atuais; não apagar por suposição nem acumular novos snapshots.
- A higiene r518 removeu 22/26 árvores desligadas. A verificação r524 confirmou cinco árvores de staging necessárias à produção e recuperação imediata, sem órfãs nem temporárias. Não recuperar as eliminadas. A pasta histórica `source` permanece por referência do serviço base; não é o backend ativo.
- [r526](https://github.com/martaxi-boss/VPS/actions/runs/46709739820) confirmou a eliminação de oito snapshots redundantes, libertando 13.564.723.200 bytes; espaço livre observado 22.864.945.152 bytes. Plugin 377.856 bytes. Serviços e recibo inalterados. Retido temporariamente o snapshot técnico ativo de 3.063.766.433 bytes e uma pasta pre-restore de 1.376.598.380 bytes lógicos e 3.195 ficheiros, classificada em r529 como diferente da recuperação ativa e, por isso, preservada. Espaço livre observado em r529: 22.864.519.168 bytes. A medição global r525 excedeu o tempo limite; não certifica ausência total de media em disco. Não voltar a acumular cópias completas. A proteção contra restauro de snapshots retirados passou [118 verificações](https://github.com/martaxi-boss/Vivoapk/actions/runs/46709981646).
- Preservar o Jellyfin ativo, incluindo o serviço com nome herdado `jellyfin-pink.service`, o backend indispensável, o cofre, as contas e os dados nativos. Nunca apagar outros projetos ou a recuperação necessária por tentativa.
- Antes de uma alteração indispensável na VPS, confirmar o recibo e os hashes atuais; não restaurar versões antigas nem assumir que o código no GitHub é o instalado.
- O histórico Git, [ARQUIVO.md](docs/ARQUIVO.md) e ESTADO_PRODUCAO.md são evidência, não ordens de trabalho. **Este BOOTSTRAP é o contrato operacional único. O objetivo termina na ligação e reprodução autorizadas do Mega OTT no Jellyfin original.**

