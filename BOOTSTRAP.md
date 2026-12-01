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

**Armazenamento:** o Mega OTT é a única origem de canais, filmes e episódios. A VPS não guarda cópias permanentes dos vídeos, não faz backup de canais, não replica o catálogo num sistema paralelo e não acumula snapshots completos a cada alteração. O índice nativo indispensável do Jellyfin, contas, favoritos, configurações e buffers transitórios limitados não são cópias de conteúdos; conservar apenas o mínimo necessário. Não descarregar imagens em massa nem inventar metadados. Preservar os dados de utilizador e a recuperação técnica mínima existente até ser seguro retirá-la.

## 3. Proibições e disciplina de execução

- Não criar APK, leitor, interface, painel, catálogo paralelo, servidor de reprodução, novo serviço, fila, cache ou ponte adicionais.
- Não alterar o núcleo, as DLL oficiais ou a interface Web do Jellyfin. Não recuperar código, binários, protótipos ou árvores antigas de PINK IPTV ou VivoAPK.
- Não reiniciar/reinstalar por rotina, voltar aos testes sintéticos, repetir auditorias genéricas de compatibilidade, mudar DNS ou codecs sem prova de necessidade, ou fazer novas experiências de arquitetura.
- Não voltar ao ciclo de testes sintéticos do player. Não recuperar nem reativar DLL antigas.
- Não acumular backups do catálogo nem introduzir armazenamento permanente de media. Remover apenas resíduos comprovadamente redundantes; proteger contas, favoritos, segredos, configuração e recuperação necessária.
- Corrigir exclusivamente a primeira falha concreta no percurso autorizado da reprodução. Não reduzir a autorização nem contornar recusas do fornecedor.
- Trabalhar na branch operacional `vivoapk/authorized-http-media-20261126`, alinhar `main` como espelho de leitura por árvore idêntica, sem merge de código antigo. Usar a ligação GitHub Actions/Ferrari/REA já existente quando uma intervenção na VPS for necessária. Não criar mecanismos novos.
- Uma compilação verde, um HTTP 200 ou uma validação de codecs não são prova de imagem e som na aplicação oficial.

## 4. Estado instalado — confirmado em 01/12/2026 às 17:53 UTC

**A fonte de verdade é a instalação efetiva, o recibo e os hashes, não o histórico de experiências.** A correção focalizada do conector foi instalada pela transação plugin-only existente em [r523](https://github.com/martaxi-boss/VPS/actions/runs/46707508181): REA exit 0, completed=true, production_activation=true, journal_phase=committed, rolled_back=false, quatro serviços ativos. [r524](https://github.com/martaxi-boss/VPS/actions/runs/46708202178) confirmou independentemente DLL carregada, recibo, backend, rollback, HTTPS 200 e higiene. Zero ensaios do player.

| Componente | Referência instalada |
|---|---|
| Jellyfin servidor e Web originais | 12.4.0, 2820/2348 ficheiros oficiais preservados |
| Plugin | `e837cc600b8742ed476aa572a33bed141920d45d` |
| SHA256 DLL plugin | `3c434794cb705869c19cda0fc3a1e37ee2a7bcb412cc6c665d39acb33ca40482` |
| Backend | `7988e572bd520add3129b5110c0b81dce23a1fa2` |
| Digest backend, 75 ficheiros | `691722ed6b0412c1b31d48df4fd15732292e48da5829c6f323c5f623a18da849` |
| Adaptador | `99097289b480efc084e6ff9d5ef73378895686e5` |
| Compilação/autorização | [46707050118](https://github.com/martaxi-boss/Vivoapk/actions/runs/46707050118), 0 avisos, 0 erros, 25/25 auth/monitor, restantes invariantes aprovadas |
| ZIP do plugin | `77ca51decc97bc34bcc0fed284f078aa922e82f3cab637dea4a5af78b4474bc9` |
| Blob imutável | `8735669b83cb8de5a01a375912fac7bda468a043` |
| Validação adaptador | [46707346085](https://github.com/martaxi-boss/Vivoapk/actions/runs/46707346085), 114 verificações |
| Transação | `8663cd765d402007cf0a542db7cf63de4e60e07f`, committed |
| Recibo VPS | `/srv/projects/Vivoapk/ACTIVE_RELEASE.json` |
| SHA256 recibo | `06b858f0cb60fb6da0cd59028870473fbebcfda29e84a60f8323a68afddffcee` |

A correção anterior de múltiplas faixas permanece. Backend, qualidade, Web original, núcleo e configurações preservados. Os PIDs dos outros três serviços não mudaram; o Jellyfin foi reiniciado pela instalação protegida. A transação preservou o snapshot, cópias old/new verificadas e recibo anterior. Não repetir a instalação.

## 5. Única ação seguinte: funcionamento real no Jellyfin

DNS/HTTPS, infraestrutura, catálogo e compatibilidade já foram investigados. As correções de negociação, tempos de espera, renovação de sessão, admissão de catálogo e recuperação de Stop estão instaladas na revisão da secção 4. As provas r519–r524 constam do histórico e de [ESTADO_PRODUCAO.md](docs/ESTADO_PRODUCAO.md); não transformar essas auditorias numa nova lista de experiências.

Validar a reprodução real na instalação atual, utilizando exclusivamente uma subscrição autorizada e o leitor oficial. Confirmar TV em direto e mudança de canal, filme e episódio, imagem/som, qualidade e Stop. Renovar o login nativo se o reinício tiver deixado um token sem sessão de origem. Se falhar, localizar e corrigir apenas a primeira etapa concreta da ligação que falha. Não pedir credenciais no GitHub, não revelar segredos, nem contornar verificações de segurança. A tentativa mais recente de automatizar o login foi bloqueada antes da execução; não houve resultado de reprodução nem nova instalação.

**Verificação posterior à instalação (01/12/2026, 18:12–18:14 UTC):** [r528](https://github.com/martaxi-boss/VPS/actions/runs/46712036297) e [r529](https://github.com/martaxi-boss/VPS/actions/runs/46712322962) terminaram com REA exit 0 e `completed=true`. O recibo, o hash da DLL, os 75 ficheiros do backend, o plugin carregado, os quatro serviços ativos e HTTPS 200 foram confirmados; produção inalterada. Ambas as execuções fizeram zero logins e zero pedidos de media. Não foram encontrados marcadores de reprodução no ficheiro analisado; r528 tinha leitura truncada e r529 não obteve datas interpretáveis. Esta observação não comprova ausência de utilização nem identifica a causa de uma falha. Não repetir auditorias sem uma tentativa real de reprodução. A aceitação continua pendente.

A aceitação final depende da apresentação e reprodução efetivas nas aplicações oficiais pretendidas (Android, iOS, Windows, LG e Samsung, conforme disponibilidade e suporte nos equipamentos). Não afirmar que está resolvido antes de comprovar imagem e som. Questões de escala, manutenção e otimização só entram no trabalho quando forem indispensáveis à ligação, segurança ou funcionamento solicitado. As limitações conhecidas de sessão, capacidade e proteção dos logs permanecem registadas em ESTADO_PRODUCAO.md; não são motivo para reconstruir o sistema.

## 6. Higiene e referência única

- A higiene r518 removeu 22/26 árvores desligadas. A verificação r524 confirmou cinco árvores de staging necessárias à produção e recuperação imediata, sem órfãs nem temporárias. Não recuperar as eliminadas. A pasta histórica `source` permanece por referência do serviço base; não é o backend ativo.
- [r526](https://github.com/martaxi-boss/VPS/actions/runs/46709739820) confirmou a eliminação de oito snapshots redundantes, libertando 13.564.723.200 bytes; espaço livre observado 22.864.945.152 bytes. Plugin 377.856 bytes. Serviços e recibo inalterados. Retido temporariamente o snapshot técnico ativo de 3.063.766.433 bytes e uma pasta pre-restore de 1.376.598.380 bytes lógicos e 3.195 ficheiros, classificada em r529 como diferente da recuperação ativa e, por isso, preservada. Espaço livre observado em r529: 22.864.519.168 bytes. A medição global r525 excedeu o tempo limite; não certifica ausência total de media em disco. Não voltar a acumular cópias completas. A proteção contra restauro de snapshots retirados passou [118 verificações](https://github.com/martaxi-boss/Vivoapk/actions/runs/46709981646).
- Preservar o Jellyfin ativo, incluindo o serviço com nome herdado `jellyfin-pink.service`, o backend indispensável, o cofre, as contas e os dados nativos. Nunca apagar outros projetos ou a recuperação necessária por tentativa.
- Antes de uma alteração indispensável na VPS, confirmar o recibo e os hashes atuais; não restaurar versões antigas nem assumir que o código no GitHub é o instalado.
- O histórico Git, [ARQUIVO.md](docs/ARQUIVO.md) e ESTADO_PRODUCAO.md são evidência, não ordens de trabalho. **Este BOOTSTRAP é o contrato operacional único. O objetivo termina na ligação e reprodução autorizadas do Mega OTT no Jellyfin original.**

