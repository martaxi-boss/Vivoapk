# Estado efetivo — VivoAPK — 11/12/2026

**Produção — 11/12/2026:** fonte instalada `ca49164ab256cd2671dcbad5ed7f4b2144091795`, árvore nativa `0ad20d562925cc944d2ab4b3573d4bd6743dc254`, binário SHA256 `74f1befa77c439f256469bd3ec17da64622222a7c95fab86de6727e47d8b0678`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48873673742) 6/6 PASS. [Instalação controlada Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48887051748) 10/10 PASS às 22:14:48 UTC: binário ativo, HTTPS, apresentação Web Canais, catálogo inalterado, configuração e serviços preservados, recuperação validada, temporários removidos. Auditoria independente pós-instalação [48887265983](https://github.com/martaxi-boss/VPS/actions/runs/48887265983) 16/16 PASS: binário ativo, apresentação Web Canais local/pública, catálogo preservado, recuperações verificadas, zero aliases, caminhos operacionais antigos e staging. Pedidos de instalação e auditoria retirados do repositório VPS. Teste real Android: navegação de Canais e amostra de vídeo comprovadas por capturas do proprietário às 22:44–22:46; estabilidade, áudio, troca de canal e restantes plataformas ainda por validar. Único ramo operacional `main`.

## Identidade

- Fonte: `ca49164ab256cd2671dcbad5ed7f4b2144091795`; árvore `0ad20d562925cc944d2ab4b3573d4bd6743dc254`.
- SHA256 ZIP: `5c78b5671d456e6bdcdf5ec1565b381e3093543b58e0a5c5da6bd51ba2434ce5`; binário `74f1befa77c439f256469bd3ec17da64622222a7c95fab86de6727e47d8b0678`, 63033504 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata 937214b verificada; [manifesto](CANDIDATO.json) · [instalação](RECIBO_INSTALACAO.json).

## Catálogo e aceitação

**Apresentação Live TV:** a versão instalada aplica a rota nativa Canais (`tab=2`) e apresentação Mega OTT (Live TV) no ponto de extensão Web do Polyfin. O leitor e bundles oficiais Jellyfin mantêm-se. Validação de navegação simulada e atualização/reinício/recuperação PASS; clientes nativos independentes ainda pendentes.

**Aceitação Android — 11/12/2026:** capturas do proprietário confirmam Mega OTT (Live TV), página Canais sem seletor Programas, total 7647, paginação 1–100 e 2301–2400, logótipos e imagem de vídeo no leitor original. Filmes/Séries continuam acessíveis. Não inferir estabilidade contínua, áudio ou libertação das ligações de capturas estáticas. Restantes clientes independentes pendentes. Observações para revisão: Filmes com filtro ativo (936 resultados); Séries com 65995 resultados e títulos visualmente repetidos, possivelmente variantes do fornecedor, não eliminar sem confirmação. O indicador do leitor 00:08/00:11 não comprova falha ou estabilidade. [Regressão adicional aprovada](https://github.com/martaxi-boss/Vivoapk/actions/runs/48887448693). Nenhuma alteração ao executável nesta ronda.

Contagens antes/depois iguais: 164109 filmes, 65970 séries, 7647 canais, 0 EPG, 1 cliente e 2 dispositivos. 8 migrações preservadas. Espaço livre após instalação: 28033581056 bytes. Auditoria independente 16/16 PASS.

[Estado anterior](archive/937214b/ESTADO_PRODUCAO.md).

**Personalização comercial validada — 12/12/2026:** [release aab628a](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-aab628a), [gate 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/48901002764). Imagens nativas TV AO VIVO, FILMES e SÉRIES e projeção dos grupos autorizados aprovadas em testes HTTP; painel Web em simulação, atualização, reinício e recuperação aprovados. Não instalada: produção ca49164 permanece intacta. A ordem exata do fornecedor, aceitação do painel no cliente real e problema de áudio ainda por concluir. Pedido de publicação terminado retirado da árvore ativa.
