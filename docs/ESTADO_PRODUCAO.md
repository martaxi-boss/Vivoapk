# Estado efetivo — VivoAPK — 11/12/2026

**Produção — 11/12/2026:** fonte instalada `ca49164ab256cd2671dcbad5ed7f4b2144091795`, árvore nativa `0ad20d562925cc944d2ab4b3573d4bd6743dc254`, binário SHA256 `74f1befa77c439f256469bd3ec17da64622222a7c95fab86de6727e47d8b0678`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48873673742) 6/6 PASS. [Instalação controlada Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48887051748) 10/10 PASS às 22:14:48 UTC: binário ativo, HTTPS, apresentação Web Canais, catálogo inalterado, configuração e serviços preservados, recuperação validada, temporários removidos. Auditoria independente pós-instalação [48887265983](https://github.com/martaxi-boss/VPS/actions/runs/48887265983) 16/16 PASS: binário ativo, apresentação Web Canais local/pública, catálogo preservado, recuperações verificadas, zero aliases, caminhos operacionais antigos e staging. Pedidos de instalação e auditoria retirados do repositório VPS. Aceitação real dos clientes NOT_RUN; não declarar Live TV resolvido antes de prova real. Único ramo operacional `main`.

## Identidade

- Fonte: `ca49164ab256cd2671dcbad5ed7f4b2144091795`; árvore `0ad20d562925cc944d2ab4b3573d4bd6743dc254`.
- SHA256 ZIP: `5c78b5671d456e6bdcdf5ec1565b381e3093543b58e0a5c5da6bd51ba2434ce5`; binário `74f1befa77c439f256469bd3ec17da64622222a7c95fab86de6727e47d8b0678`, 63033504 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata 937214b verificada; [manifesto](CANDIDATO.json) · [instalação](RECIBO_INSTALACAO.json).

## Catálogo e aceitação

**Apresentação Live TV:** a versão instalada aplica a rota nativa Canais (`tab=2`) e apresentação Mega OTT (Live TV) no ponto de extensão Web do Polyfin. O leitor e bundles oficiais Jellyfin mantêm-se. Validação de navegação simulada e atualização/reinício/recuperação PASS; a interface dos clientes nativos independentes e a reprodução real ainda precisam de aceitação. Nenhum novo teste real solicitado antes de fechar a auditoria técnica.

Contagens antes/depois iguais: 164109 filmes, 65970 séries, 7647 canais, 0 EPG, 1 cliente e 2 dispositivos. 8 migrações preservadas. Espaço livre após instalação: 28033581056 bytes. Auditoria independente 16/16 PASS.

[Estado anterior](archive/937214b/ESTADO_PRODUCAO.md).
