# Estado efetivo — 03/12/2026

## Estado vigente — atualização 03/12/2026

Revisão instalada e ativa para aceitação controlada: `7b8f8e166db571dd69a586a1befd9fa12090d623`. [CI #47045887140](https://github.com/martaxi-boss/Vivoapk/actions/runs/47045887140): Contract e Media aprovados, artefacto 15690780708. [Pacote #47069099696](https://github.com/martaxi-boss/Vivoapk/actions/runs/47069099696): ZIP e TAR verificados, SOURCE_COMMIT e manifesto SHA256 coincidentes. Binário: 9 314 466 bytes, SHA256 `566e0eb978ffa81c582fc25b6a5c1f67db863de280427df8b10f4813cf61cc15`, mesmo tamanho do anterior.

[Primeira tentativa #47069328194](https://github.com/martaxi-boss/VPS/actions/runs/47069328194), artefacto 15701327802: bloqueada em preflight por `public_discovery_failed`; sem instalação, sem reinício e sem resíduos. A causa exata da falha de descoberta inicial não foi registada. [Segunda tentativa #47069631017](https://github.com/martaxi-boss/VPS/actions/runs/47069631017), artefacto 15700952355: prazo HTTPS alinhado com o da ativação anterior e diagnóstico sanitizado; relatório interno `pass=true`, `installed_new=true`, `stage=committed_acceptance_active`, `service_started=true`, `local_discovery=true`, `public_discovery=true`, 200 JSON e identidade/endereço corretos, `official_dependencies_unchanged=true`, `unit_and_route_unchanged=true`, `public_route_changed=false`, `stage_residue_absent=true`. Substituição apenas do conector, sem alteração dos cofres, tokens, Nginx ou DNS. A validação real posterior à atualização permanece pendente: `real_client_acceptance=false`. Não declarar resolvidos todos os 503 sem prova de catálogo real.

As secções abaixo descrevem histórico, não o estado ativo atual.

## Revisão instalada e integridade

O candidato de resolução por subscrição `d2c81da802fe808d6feefd4758cd5dd7225c47c1` foi aprovado no [Contract + Media #46995160449](https://github.com/martaxi-boss/Vivoapk/actions/runs/46995160449), empacotado e verificado no [#46997281321](https://github.com/martaxi-boss/Vivoapk/actions/runs/46997281321), e instalado privadamente no [REA #46997406270](https://github.com/martaxi-boss/VPS/actions/runs/46997406270).

O relatório interno do REA, artefacto 15668865816, confirma `pass=true`, `installed_new=true`, `stage_residue_absent=true`, `official_dependencies_unchanged=true`, `service_started=false`, `public_route_changed=false` e `real_client_acceptance=false`. Binário: 9 314 466 bytes, SHA256 `2d2a83b7ba48c2f4ef639a90d45760171c573bd27ee79abb88f9319e86372251`. Web oficial e FFmpeg preservados; a revisão anterior 164633f foi substituída sem reinstalação de dependências. Nenhum dado do cofre foi exportado.

## Gate privado e aceitação

[Pré-validação privada #46997992201](https://github.com/martaxi-boss/VPS/actions/runs/46997992201), artefacto 15668151634: transporte Ferrari concluído, mas relatório interno `pass=false`, `api_http_status=403`, `subscription_read_negative_lookup=false`, `private_process_exit=1`, `loopback_listener_absent_after=true`, `shared_services_preserved=true`, `permanent_mutations=0`. O token do cofre dedicado foi usado apenas no processo privado para o endpoint oficial; nenhum valor foi exportado. O conector temporário não chegou a arrancar; descoberta local, Web, login e catálogo não foram testados nesta execução. A autorização `subscription_read` ou acesso API da conta deve ser regularizada pelo titular no fornecedor antes de repetir. Não recorrer a outros tokens nem contornar o 403.

**Correção do critério de aceitação (03/12/2026):** a [documentação oficial de autenticação](https://megaott.net/docs/authentication) distingue `user_read` de `subscription_read`. O PINK IPTV histórico utilizava a segunda e o código Go vigente (`internal/bridge/mega.go`) só consulta subscrições por username e ID; não chama `/v1/user`. O token antigo surge no painel do titular com apenas `subscription_read`; o seu 403 em `/v1/user` não demonstra falta de autorização de subscrições. A configuração anterior também devolveu 403 na listagem e pesquisa por username, mas a consulta de subscrições com o novo token não foi executada. O [teste #47000221681](https://github.com/martaxi-boss/VPS/actions/runs/47000221681) parou desnecessariamente em `user_read`; não instalou configuração. Não exigir êxito em `/v1/user` para aceitar a autorização de subscrições, nem considerar uma recusa de subscrição como êxito. Validar o escopo necessário por operação oficial autorizada; não divulgar credenciais ou respostas de clientes. A validação real permanece pendente e não se deve alterar o motor multimédia para resolver este diagnóstico. [Auditoria VPS](https://github.com/martaxi-boss/VPS/blob/34b00d9dd4d836dd81c878a5a68128706727e5cf/docs/vivoapk/ETAPA4_20261202.md).

Continuam obrigatórios: confirmar os DNS reais normal e Samsung/LG de uma subscrição de teste autorizada, autenticação real, catálogo, reprodução e limites de recursos nas aplicações oficiais, validação HTTPS/Nginx/DuckDNS, isolamento e revogação. Não inventar domínios Smart TV nem ativar produção antes da aceitação real. [Contrato Mega OTT](MEGAOTT_RESOLUCAO.md). As revisões documentais posteriores não alteram a identidade do binário.

[Estado anterior e histórico](https://github.com/martaxi-boss/Vivoapk/blob/d2c81da802fe808d6feefd4758cd5dd7225c47c1/docs/ESTADO_PRODUCAO.md).


## Resolução verificada da regressão de autenticação — 03/12/2026

A execução privada corrigida [#47041321751](https://github.com/martaxi-boss/VPS/actions/runs/47041321751) validou diretamente o escopo necessário, sem usar `/v1/user` como gate. O token dedicado respondeu 404 JSON na pesquisa exata por um username sintético inexistente, resultado esperado e autorizado, e 200 JSON na listagem diagnóstica de subscrições. O endpoint de utilizador também respondeu 200 nesta execução, mas permanece apenas diagnóstico e não requisito do VivoAPK.

A causa exata da regressão no nosso procedimento foi a ordem incorreta do gate: [#47000221681](https://github.com/martaxi-boss/VPS/actions/runs/47000221681) abortava num 403 de `/v1/user` antes de executar qualquer operação de `subscription_read`. Esse 403 anterior já não é reproduzível com o secret atualmente autorizado e não demonstra falha do conector, do DuckDNS ou do motor multimédia. Não há evidência suficiente para distinguir propagação da autorização de alteração do valor guardado; não inventar uma causa do lado do fornecedor.

Resultado efetivo: `config_installed=true`, `native_discovery=true`, `service_inactive_after=true`, `loopback_listener_absent_after=true`, `public_route_changed=false` e `real_client_acceptance=false`. A configuração fica privada; o binário permanece `d2c81da`; Nginx/DuckDNS e aplicações Jellyfin originais não foram alterados. O runtime PINK histórico já tinha sido higienizado e não foi recuperado. Produção continua fechada até login e media reais autorizados.


## Confirmação da conta Mega OTT — 03/12/2026

O acesso autorizado ao painel confirmou que os dois tokens permanecem ativos e com os escopos esperados: o histórico PINK apenas com `subscription_read`, e o VivoAPK com `user_read` mais `subscription_read`. O painel mostra utilização recente do VivoAPK compatível com a validação #47041321751. Nenhuma credencial foi copiada ou alterada.

Foram igualmente confirmadas duas linhas M3U ativas. Os IDs existem no sistema Mega OTT e foram observados sem serem persistidos nos repositórios. O antigo ID guardado pelo backend PINK não precisa de ser recuperado: a implementação vigente resolve cada subscrição pelo username exato, recebe o ID autoritativo e usa-o nas revalidações seguintes. Portanto, a higienização do PINK não causou a regressão de autenticação e não deve ser revertida.


## Rota Jellyfin pública corrigida — 03/12/2026

A captura do cliente Jellyfin demonstrou falha anterior à autenticação: nenhuma tentativa alcançava `/System/Info/Public`. A auditoria [#47042864710](https://github.com/martaxi-boss/VPS/actions/runs/47042864710) confirmou DuckDNS resolvido, TLS/Nginx ativos, mas HTTP 502, serviço `vivoapk-bridge` inativo/disabled e ausência de listener local. Portanto, `user_read` e `subscription_read` não participavam nessa falha.

A causa completa era infraestrutura histórica ainda não migrada: `/etc/nginx/conf.d/jellyfin-serveriptv.conf` continuava a usar o upstream `jellyfin_pink_backend` e o socket removido `/srv/projects/jellyfin-server/run/jellyfin.sock`. A ativação protegida [#47043826704](https://github.com/martaxi-boss/VPS/actions/runs/47043826704) arrancou primeiro o conector e confirmou descoberta local; depois substituiu atomicamente apenas o upstream dedicado por `vivoapk_backend` em `127.0.0.1:18096`, validou e recarregou o Nginx e confirmou a descoberta pública HTTPS.

Resultado real: `local_discovery=true`, `public_status=200`, `public_json=true`, `public_discovery=true`, serviço `active/enabled`, Nginx ativo e válido, `public_route_changed=true`, `tokens_changed=false`. A primeira tentativa protegida que ainda recebeu 502 fez rollback completo antes desta correção. DuckDNS, certificados, Web/FFmpeg oficiais e binário `d2c81da` foram preservados. O próximo teste deve ser feito na app Jellyfin original com servidor `https://serveriptv.duckdns.org`.


## Correção de rajadas do catálogo — 03/12/2026

A [auditoria real #47044929928](https://github.com/martaxi-boss/VPS/actions/runs/47044929928) registou autenticação 200 e respostas 503 em Items/detalhes. A saturação da admissão imediata de oito pedidos é uma causa possível, ainda não demonstrada como única causa dos 503 reais. As tentativas [#47045140327](https://github.com/martaxi-boss/Vivoapk/actions/runs/47045140327) e [#47045160729](https://github.com/martaxi-boss/Vivoapk/actions/runs/47045160729) falharam antes dos testes por quebras de linha literais no código Go. A correção mantém as oito operações concorrentes e espera pela capacidade com cancelamento, sem alterar a autenticação, os DNS, o limite de ligações da origem ou o motor de media. O Polyfin v0.100.1 usa contexto por pedido no [router](https://github.com/moodiness/polyfin/blob/v0.100.1/internal/jellyfin/router.go), leitura paginada SQL em [CatalogWindow](https://github.com/moodiness/polyfin/blob/v0.100.1/internal/iptv/vodserve.go) e espera cancelável no [Pacer](https://github.com/moodiness/polyfin/blob/v0.100.1/internal/iptv/pacer.go). Não se trata de copiar um semáforo existente no Polyfin: a adaptação mantém o catálogo RAM do VivoAPK e o gate existente. Testes adicionais exercitam dezasseis pedidos HTTP autenticados de catálogo sobre um gate saturado, reutilização do catálogo e cancelamento sem fuga de capacidade. CI conjunta aprovada em #47045887140 e instalação confirmada em #47069631017; aceitação real posterior ainda pendente. Nenhuma nova dependência ou serviço.
