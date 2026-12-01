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

## 4. Estado instalado — confirmado em 01/12/2026 às 18:53 UTC

**A fonte de verdade é a instalação efetiva, o recibo e os hashes, não o histórico de experiências.** A sincronização conjunta de TV, filmes, séries, hierarquias e metadados prioritários foi instalada pela transação plugin-only existente em [r530](https://github.com/martaxi-boss/VPS/actions/runs/46719393253): REA exit 0, completed=true, production_activation=true, journal_phase=committed, rolled_back=false, quatro serviços ativos, recibo atualizado e cópias de recuperação verificadas. Zero ensaios do player.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0, 2820/2348 ficheiros oficiais preservados |
| Plugin | `9204a5d8a15ce0bf0d5fb4e8e4996586df0d028c` |
| SHA256 DLL plugin | `387388479f49f772234e7f5fc141ea4e57fac2a9faa8d355b2e0ab069002538c` |
| Backend | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador | `478f7e0ddccc6fecff61eae5bc1cf0c91371d228` |
| Compilação/autorização | [46718883474](https://github.com/martaxi-boss/Vivoapk/actions/runs/46718883474), sucesso |
| ZIP do plugin | `cf9e9e5ce9eb382e4ee8cde4056ae20088f219d941d7fb361bba251cbf00892d` |
| Blob imutável | `04625617bc531c07d3d202c9594d484434777e0c` |
| Validação adaptador | [46719272165](https://github.com/martaxi-boss/Vivoapk/actions/runs/46719272165), sucesso |
| Transação | `f47c671be59fd64652501f95edac133a437672a2`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `8f5dc1df6944423bc0e63a8109098d53c8dd67b035ddae13ce5db52497375214` |

As correções anteriores de negociação e múltiplas faixas permanecem. Backend, qualidade, Web original, núcleo e configurações preservados. Os PIDs dos outros três serviços não mudaram; Jellyfin reiniciado pela instalação protegida. A transação r530 preservou o snapshot técnico, cópias old/new verificadas e o recibo anterior; removeu o adaptador temporário. Seis árvores de staging, espaço livre observado de 19.173.933.056 bytes. A aceitação de imagem e som continua pendente; não repetir a instalação.

## 5. Única ação seguinte: funcionamento real no Jellyfin

A correção de imagens nativas compilada em `63f649b4c7d83c07a3d7ee92fcd0daead0b0e740` não foi ativada em r533; a transação reverteu antes do snapshot. r534 bloqueou a limpeza. r535 confirmou a paragem do serviço com timeout de 90 s perante a espera de 50 s do cliente instalador. Corrigir essa espera, preservar o journal fechado e usar a mesma DLL verificada numa nova transação protegida. Não alterar o núcleo, backend, codecs nem repetir auditorias de compatibilidade. A secção 4 continua a ser a instalação efetiva.

DNS/HTTPS, infraestrutura, catálogo e compatibilidade já foram investigados. As correções de negociação, tempos de espera, renovação de sessão, admissão de catálogo e recuperação de Stop estão instaladas na revisão da secção 4. As provas r519–r524 constam do histórico e de [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md); não transformar essas auditorias numa nova lista de experiências.

Validar a reprodução real na instalação atual, utilizando exclusivamente uma subscrição autorizada e o leitor oficial. Confirmar TV em direto e mudança de canal, filme e episódio, imagem/som, qualidade e Stop. Renovar o login nativo se o reinício tiver deixado um token sem sessão de origem. Se falhar, localizar e corrigir apenas a primeira etapa concreta da ligação que falha. Não pedir credenciais no GitHub, não revelar segredos, nem contornar verificações de segurança. A tentativa mais recente de automatizar o login foi bloqueada antes da execução; não houve resultado de reprodução nem nova instalação.

**Verificação da instalação anterior (01/12/2026, 18:12–18:14 UTC):** [r528](https://github.com/martaxi-boss/VPS/actions/runs/46712036297) e [r529](https://github.com/martaxi-boss/VPS/actions/runs/46712322962) terminaram com REA exit 0 e `completed=true`. O recibo, o hash da DLL, os 75 ficheiros do backend, o plugin carregado, os quatro serviços ativos e HTTPS 200 foram confirmados; produção inalterada. Ambas as execuções fizeram zero logins e zero pedidos de media. Não foram encontrados marcadores de reprodução no ficheiro analisado; r528 tinha leitura truncada e r529 não obteve datas interpretáveis. Esta observação não comprova ausência de utilização nem identifica a causa de uma falha. Não repetir auditorias sem uma tentativa real de reprodução. A aceitação continua pendente.

A aceitação final depende da apresentação e reprodução efetivas nas aplicações oficiais pretendidas (Android, iOS, Windows, LG e Samsung, conforme disponibilidade e suporte nos equipamentos). Não afirmar que está resolvido antes de comprovar imagem e som. Questões de escala, manutenção e otimização só entram no trabalho quando forem indispensáveis à ligação, segurança ou funcionamento solicitado. As limitações conhecidas de sessão, capacidade e proteção dos logs permanecem registadas em ESTADO_PRODUCAO.md; não são motivo para reconstruir o sistema.

## 6. Higiene e referência única

- r530 instalou apenas o novo plugin, conservando a recuperação técnica anterior e a nova, sem outras remoções. O espaço livre observado após a instalação é 19.173.933.056 bytes, com seis árvores de staging. A limpeza de recuperação redundante deve respeitar as dependências efetivas do recibo e da transação atuais; não apagar por suposição nem acumular novos snapshots.
- A higiene r518 removeu 22/26 árvores desligadas. A verificação r524 confirmou cinco árvores de staging necessárias à produção e recuperação imediata, sem órfãs nem temporárias. Não recuperar as eliminadas. A pasta histórica `source` permanece por referência do serviço base; não é o backend ativo.
- [r526](https://github.com/martaxi-boss/VPS/actions/runs/46709739820) confirmou a eliminação de oito snapshots redundantes, libertando 13.564.723.200 bytes; espaço livre observado 22.864.945.152 bytes. Plugin 377.856 bytes. Serviços e recibo inalterados. Retido temporariamente o snapshot técnico ativo de 3.063.766.433 bytes e uma pasta pre-restore de 1.376.598.380 bytes lógicos e 3.195 ficheiros, classificada em r529 como diferente da recuperação ativa e, por isso, preservada. Espaço livre observado em r529: 22.864.519.168 bytes. A medição global r525 excedeu o tempo limite; não certifica ausência total de media em disco. Não voltar a acumular cópias completas. A proteção contra restauro de snapshots retirados passou [118 verificações](https://github.com/martaxi-boss/Vivoapk/actions/runs/46709981646).
- Preservar o Jellyfin ativo, incluindo o serviço com nome herdado `jellyfin-pink.service`, o backend indispensável, o cofre, as contas e os dados nativos. Nunca apagar outros projetos ou a recuperação necessária por tentativa.
- Antes de uma alteração indispensável na VPS, confirmar o recibo e os hashes atuais; não restaurar versões antigas nem assumir que o código no GitHub é o instalado.
- O histórico Git, [ARQUIVO.md](docs/ARQUIVO.md) e ESTADO_PRODUCAO.md são evidência, não ordens de trabalho. **Este BOOTSTRAP é o contrato operacional único. O objetivo termina na ligação e reprodução autorizadas do Mega OTT no Jellyfin original.**

