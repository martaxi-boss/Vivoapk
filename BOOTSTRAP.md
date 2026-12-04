# BOOTSTRAP — VivoAPK (contrato vigente, 04/12/2026)

## Estado único — correções de alinhamento

**NO-GO VPS.** Ramo de trabalho `vivoapk/alignment-fixes-20261204`; candidato de correções ainda sem resultado de CI/smoke aprovado. Não promover main/bridge nem instalar qualquer artefacto antigo. [Auditoria de origem](docs/AUDITORIA_ALINHAMENTO_20261204.md) · [Estado efetivo e evidências históricas](docs/ESTADO_PRODUCAO.md).

| Lacuna | Estado do ramo de trabalho |
| --- | --- |
| L1 Identidade pessoal | Projeção de estado nativo por registos conhecidos, catálogos fisicamente iguais e proprietário autorizado; detalhes atuais de episódios comparados independentemente; última alteração explícita prevalece. IDs/rotas separados. Notificações nativas agora filtradas por dispositivo/fonte verificada e equivalência, sem enviar IDs de origem divergente. Sem prova de contraparte ainda não materializada, sincronização completa entre clientes reais ou aceitação real. |
| L2 Concorrência SQL | Ordem source → owner corrigida no login comercial; regressão de bloqueio preparada. |
| L3 Privacidade | Cifra de detalhes, cartazes, fundos, trailers, logótipos, EPG e arte dos registos derivados. Fingerprints versionados e comparação de EPG por HMAC; prova de leitura/refresh e eventual migração de dados legados ainda necessárias. |
| L4 Prontidão/TTL | TTL comercial 12 h, epoch/versão na publicação de detalhes, espera limitada e LibraryChanged nativo após a primeira publicação. Outros utilizadores conservam o TTL upstream. |
| L5 Media/quota | Epoch de autorização ligado ao trabalho de media; bloqueio de abertura obsoleta; pré-carregamento especulativo desativado para clientes comerciais. Validação integrada da quota, revogação e libertação de recursos necessária. |
| L6 Espaço | Migração incremental de autovacuum local nas tabelas de snapshots VOD/TV/EPG e rotas. Medições integradas, WAL e espaço real ainda não demonstrados. |
| L7 Gate real | NO-GO. CI consolidada autorizada apenas em runner isolado; smoke do novo artefacto, autorização expressa para escrita na VPS e testes reais continuam obrigatórios. |

- Regra comercial: uma conta/subscrição, mesmos dados de login em todos os dispositivos, DNS normal/Smart TV selecionado pelo dispositivo, limite agregado de ligações conforme fornecedor. Não confundir deduplicação física com identidade lógica.
- Política: importação VOD/TV a cada 12 h, revalidação comercial a cada 15 min, importação inicial diferida pelo scheduler nativo, EPG TEMP transacional, uma importação comercial de EPG por processo e autovacuum local nas tabelas de snapshots VOD/TV/EPG e rotas.
- Regressões de cifragem, bloqueios, TTL, revogação, equivalência/divergência do estado pessoal e primeira publicação preparadas no código. O ramo de trabalho foi incluído no workflow consolidado exclusivamente para validação isolada. A API GitHub não retornou runs/check-runs no commit 7bedaa4c22c78abd33a1026c50051b5066e37fa5; não confundir configuração do trigger com execução. Não promover enquanto não houver resultado comprovado. A validação não autoriza deploy.
- Referência histórica **não promover**: código `844ebc1c1e1b1370b3032c8de61a14deb788d947` no ramo `vivoapk/native-preflight-20261203`, núcleo Polyfin v0.101.1, [CI #47225509827](https://github.com/martaxi-boss/Vivoapk/actions/runs/47225509827) e [smoke #47232679470](https://github.com/martaxi-boss/Vivoapk/actions/runs/47232679470) aprovados exclusivamente em ambiente isolado. 3581/3643 ficheiros upstream idênticos nessa revisão, 62 modificados, 37 novos, zero removidos; não recalculado para o ramo atual. Binário histórico 62804128 bytes. Catálogo sem EPG 147053591 bytes em dois DNS iguais; ensaio separado EPG+TV 613907479 bytes, pico nas seis importações 1863826455 bytes, staging permanente 57344 bytes. Não somar como medição integrada nem garantir capacidade real. Artefacto #15784667237 e SHA em ESTADO_PRODUCAO.
- VPS, bridge ativo, tokens/cofres e restantes serviços não alterados no ramo de correções. Não apagar evidências de recuperação nem declarar aprovação com base em código ainda não testado.

## Arquitetura e limites da autorização

- App Jellyfin original (Android, iOS, Windows, Samsung e LG) ↔ HTTPS/Nginx/DuckDNS `https://serveriptv.duckdns.org` ↔ VivoAPK ↔ Mega OTT/Xtream autorizado. Login com as credenciais individuais Mega OTT, sem revelar o DNS do fornecedor.
- Código original de referência: [Polyfin v0.101.1](https://github.com/moodiness/polyfin/tree/v0.101.1), commit `0d5f5adbf1f13b9355c74187268a9356531df80e`, árvore `cddbce60ace4de8d3d0ea007f64939bfa7e21ce5`, MIT. Reutilizar os mecanismos originais de importação Xtream, SQL, pesquisa/paginação, bibliotecas e apresentação Jellyfin, categorias, canais, filmes, séries, episódios, imagens/metadados, atualização, sessões, negociação de formatos, reprodução e limpeza. Não recriar funcionalidades que já existam na referência. Documentar a origem e cada adaptação necessária.
- Adaptar somente o necessário para Mega OTT, autenticação/descoberta por subscrição e DNS, proteção da origem, isolamento e gestão dos clientes, e dependências estritamente necessárias. Não instalar Jellyfin Server ou instância Polyfin separada, outra APK, leitor, interface/painel, novo servidor PostgreSQL ou componentes adicionais não autorizados. Não restaurar PINK IPTV. Alterações estruturais fora desta autorização exigem discussão prévia.
- Repositórios operacionais: `martaxi-boss/Vivoapk` (branch candidata vivoapk/native-preflight-20261203; main/bridge apenas recuperação enquanto a aceitação estiver pendente) e `martaxi-boss/VPS`; `martaxi-boss/pink-iptv` exclusivamente histórico. Implantação só pelos mecanismos autorizados de GitHub Actions/Ferrari/REA/Motor Universal, com recuperação segura e validação integrada. Não usar outras rotas para contornar guardas ou acesso a segredos.

## Catálogo persistente e atualização

- Utilizar o PostgreSQL existente, base isolada e privilégios mínimos próprios do VivoAPK. Preservar SQL original do Polyfin: importação por fonte, transações, índices, reconciliação, paginação e detalhes, com autorização por subscrição. Não persistir media, credenciais em claro, cartazes/logótipos em massa ou catálogos duplicados sem necessidade. Obter imagens da origem quando necessário. Não partilhar catálogos quando não estiver comprovado que os direitos de acesso e a composição são idênticos; revalidar autorização antes de servir dados retidos.
- Margem inicial indicativa 2–3 GB por catálogo distinto incluindo atualização, não um limite de truncamento. Medir a ocupação real por base/tabelas/índices e espaço transitório, incluindo WAL quando atribuível; não somar o espaço de outras aplicações ao VivoAPK. Conservar o último catálogo completo e autorizado perante falhas transitórias, não em caso de expiração/revogação.
- Atualização automática a cada 12 horas: adicionar/remover títulos, canais, categorias, episódios e atualizar imagens/referências e metadados. Reutilizar [refresh/Backoff/Due do Polyfin](https://github.com/moodiness/polyfin/blob/v0.101.1/internal/iptv/iptv.go): retentativas 5 min, 15 min, depois 1 hora, respeitando Retry-After; atualização transacional e exclusão de registos obsoletos. Não apresentar um catálogo incompleto a meio da sincronização. Não substituir por TTL de catálogo RAM ou outro agendador inventado.
- Verificar manutenção automática PostgreSQL/autovacuum e reutilização de espaço; não executar VACUUM FULL, apagar bases de terceiros ou mudar configuração global sem autorização.

## Cache e qualidade

Configuração autorizada no mecanismo original (não confundir limite de leitura com disco total):
- Perfil Off; cache de leitura de ficheiros 2 GB; persistência entre reinícios 0 dias e retenção adicional 0.
- Buffer para recuar em Live TV 0 minutos; pré-carregar próximos episódios **desativado**; pré-carregar ficheiros completos **desativado**. Aplicar estes valores explicitamente, mesmo se a combinação for apresentada como Custom por um perfil.
- Eliminar segmentos desnecessários durante o play, temporários após terminar/abandonar, conversões abandonadas e pastas temporárias dedicadas ao iniciar, segundo os mecanismos originais. Controlar quota da cache e remover resíduos de catálogos retirados. Não eliminar cofres, configurações ou mecanismos de recuperação.
- Preservar resolução, bitrate e áudio da origem quando compatíveis; Direct Play/cópia/remux antes de transcodificar; conversão só quando tecnicamente necessária. Não reduzir qualidade ou comprometer funcionalidade para alcançar uma meta de tamanho. Sem arquivos permanentes de media, sem painel de teste.

## Autenticação e segurança

Preservar API Mega OTT, `subscription_read` como escopo necessário, os dois tokens existentes e respetivos cofres, pesquisa exata por username/ID, descoberta dos DNS e subdomínios atribuídos às subscrições (incluindo os específicos Samsung/LG, sem adivinhar nomes), validação de validade, expiração/revogação, isolamento de sessão e quotas de ligações. Não exigir `user_read` nem utilizar a password devolvida pela API para substituir a introduzida pelo cliente. Não divulgar tokens, credenciais, endereços de origem ou IDs privados; não contornar recusas do fornecedor.
Manter as proteções vigentes de login, proxy loopback, autorização, tamanho/respostas, origem/redirects, ligações, persistência privada cifrada de sessões e revogação. Preservar Nginx/TLS/DuckDNS, certificados/ACME, Web/FFmpeg oficiais e serviços partilhados. Troço HTTP só quando explicitamente permitido e não fica cifrado por DuckDNS.

## Gate obrigatório e higienização

Uma revisão integrada: comparação com fonte original, migração, configuração, testes de contrato, segurança/isolamento, PostgreSQL (transações/rollback/restart, consultas paginadas, atualização completa, Retry-After, expiração, espaço, concorrência), cache/limpeza e media reais de teste. Preservar as suítes Contract e Media, race detector, FFmpeg oficial pinado, testes de formato/Range/seek e regressões anteriores. CI verde não equivale a produção: validar artefacto exato, SHA256, proveniência e licenças; antes da instalação garantir recuperação segura do executável e estado/schema dedicados. Instalar exclusivamente via gate autorizado e conservar a possibilidade de rollback. Não criar backups de catálogos integrais desnecessários nem copiar segredos para Git.
Higienizar código substituído, dependências e rotas/painéis de teste, resíduos próprios e ficheiros temporários, com guardas de caminho; não apagar histórico de recuperação, cofres, segredos ou serviços partilhados. Alinhar GitHub e VPS e medir projeto, base SQL, cache, RAM e recursos em uso. Certificar login real, biblioteca/categorias/cartazes/EPG, TV, filme/episódio, qualidade, rapidez, seek/Stop, isolamento/revogação e os cinco clientes oficiais; marcar como pendente o que não tiver sido realmente testado. Não declarar produção pronta só com CI verde.

## Histórico (não executar)

[BOOTSTRAP anterior completo](https://github.com/martaxi-boss/Vivoapk/blob/99191d8c53fdfb0912ddf870cbee97fd99e278f3/BOOTSTRAP.md) · [Estado anterior](https://github.com/martaxi-boss/Vivoapk/blob/99191d8c53fdfb0912ddf870cbee97fd99e278f3/docs/ESTADO_PRODUCAO.md) · [Auditoria anterior](https://github.com/martaxi-boss/Vivoapk/blob/38f32fac35ba6d68bb70c5c6c28514cd55490111/docs/AUDITORIA_PRE_INSTALACAO_20261203.md) · [Provas VPS anteriores](https://github.com/martaxi-boss/VPS/blob/0c2a1d694e52608677b33559f11ca49180fafcdf/docs/vivoapk/ETAPA4_20261202.md). Histórico preservado no Git; não executar tarefas antigas.

[Histórico integral de decisões e evidências até 04/12/2026](https://github.com/martaxi-boss/Vivoapk/blob/617470d42711b1070350c5e12ff3cc51558e5a71/BOOTSTRAP.md).
