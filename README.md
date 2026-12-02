# VivoAPK — ligação Xtream Codes ↔ API Jellyfin

[BOOTSTRAP.md](BOOTSTRAP.md) é o contrato único. Interface Go especializada baseada em mecanismos comprovados do Polyfin v0.100.1: login Mega OTT com https://serveriptv.duckdns.org nas aplicações oficiais Jellyfin. Sem Jellyfin Server, Polyfin integral, outra APK ou painel.

[Arquitetura](docs/ARQUITETURA_VIVOAPK.md) · [Implementação corrente e divergências](docs/IMPLEMENTACAO_20261202.md) · [Estado de produção](docs/ESTADO_PRODUCAO.md) · [Histórico não executável](docs/ARQUIVO.md).

A arquitetura anterior foi desinstalada em 02/12/2026. Não há novo conector instalado. A CI verifica contrato offline e reprodução de amostras locais, não compatibilidade real. Produção bloqueada até à aceitação definida no BOOTSTRAP.

Fontes alternativas (Jellyfin): a configuração opcional `VIVOAPK_FONTS_DIR` aceita uma pasta absoluta, dedicada e só de leitura com fontes já autorizadas pelo operador. Sem essa configuração (ou se a pasta não existir), a lista é vazia. Não instala, copia nem procura automaticamente fontes no sistema. O limite original de listagem é inferior a 20 MiB.

Branch operacional: vivoapk/authorized-http-media-20261126; main espelha a mesma árvore. Não recuperar instaladores antigos, nem reativar serviços históricos.

WebSocket Jellyfin: transporte original do Polyfin (`github.com/coder/websocket` v1.8.15, fonte local e licença em `third_party/websocket`), sem serviços adicionais nem downloads durante a compilação. O proxy HTTPS terá de preservar o upgrade WebSocket na aceitação.

Preferências nativas Jellyfin utilizam os codecs de configuração e DisplayPreferences do Polyfin e o mesmo estado privado de favoritos/histórico; não criam base de dados, novo diretório ou catálogo permanente.

A Etapa 3 é exclusivamente desenvolvimento/validação local no GitHub. A Etapa 4 reserva-se à instalação de aceitação controlada na VPS, DuckDNS e testes reais Mega OTT/Jellyfin; nenhum resultado CI autoriza entrada em produção. Ver BOOTSTRAP para limites e divergências da revisão.

Revisão integrada de encerramento da Etapa 3: [auditoria, evidências e divergências](docs/IMPLEMENTACAO_20261202.md#etapa-3--auditoria-conjunta-de-encerramento). Um gate cumulativo Contract/Media; validado em #46962948795 para a752d29. Não confundir com aceitação real.

Revisão pós-auditoria: sessão persistente cifrada em `VIVOAPK_STATE_DIR`, capacidade configurável, handoff de análise TS, metadados de áudio e negociação de bitrate; gate cumulativo desta revisão pendente. Consulte BOOTSTRAP para a configuração e limites. Não instalar antes da CI verde.

Fecho da segunda auditoria: arranque TS progressivo, recuperação de mudança, perfis persistentes e proteção por endereço. Configuração e limitações no BOOTSTRAP. Uma revisão cumulativa, CI pendente; sem implantação.

A CI retém o executável exato da revisão candidata com SHA256, proveniência e licenças. A implantação exige a aprovação conjunta e a Etapa 4 explícita.

Correções da terceira auditoria: contrato Android integrado para live TS e `/Search/Hints` sobre o catálogo existente. Gate cumulativo da nova revisão pendente; não instalar sem ambos os jobs verdes e autorização da fase 4.
