# Estado efetivo — VivoAPK — 12/12/2026

**Produção — 12/12/2026:** fonte instalada `ad8e7e505d4859e20f8b722072a4b89583ef12e9`, árvore nativa `952c211040ee96dacf4e6ef0ae7d85283c2cfa18`, binário SHA256 `9deb066d299eee302909692489cf72886eff47560cbd71575e1f8e671255be83`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48920486093) 6/6 PASS. [Instalação e higiene Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48957135637) 16/16 PASS às 09:21:09 UTC: binário ativo, HTTPS, extensão Web exata Canais/Filmes/Séries, contas, catálogo, configuração, serviços e recuperação preservados; temporários removidos, zero aliases/caminhos antigos/staging. 189007 filmes, 71872 séries, 13680 canais, zero EPG, 1 conta e 3 dispositivos antes/depois iguais. Recuperação a5510e5 verificada. [Auditoria independente 18/18 PASS](https://github.com/martaxi-boss/VPS/actions/runs/48957387557) e [alinhamento da produção PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/48957445894). Pedidos de instalação, publicação e auditoria concluídos retirados. Aceitação real Android/Web pendente; áudio e legendas fora desta intervenção. Único ramo operacional `main`.

## Identidade

- Fonte: `ad8e7e505d4859e20f8b722072a4b89583ef12e9`; árvore `952c211040ee96dacf4e6ef0ae7d85283c2cfa18`.
- SHA256 ZIP: `eed69030ebfc1958b49fb469c0a7e387b99c0236fd9e4ed4b2d4debf69d57bf9`; binário `9deb066d299eee302909692489cf72886eff47560cbd71575e1f8e671255be83`, 63041696 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata a5510e5 verificada; [manifesto](CANDIDATO.json) · [instalação](RECIBO_INSTALACAO.json).

## Aceitação

Web: Canais, Filmes e Séries numa extensão única; categorias e estado nativos, detalhes/reprodução originais, atualização autenticada por dispositivo. CI e recibo de instalação não certificam a interface no cliente. Testar Android/Web e clientes independentes, reprodução real e atualização do catálogo. Só depois investigar a regressão das legendas. Áudio funcional nos canais confirmado na versão anterior; [histórico](archive/a5510e5/ESTADO_PRODUCAO.md). Sem alterações ao motor de reprodução ou legendas nesta etapa.
