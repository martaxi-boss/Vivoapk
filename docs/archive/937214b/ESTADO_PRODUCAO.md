# Estado efetivo — VivoAPK — 11/12/2026

**Produção — 11/12/2026:** fonte instalada `937214bbf8b4bf826029364f0f97e749a19a847f`, árvore nativa `fd39177b034686255fe0b0dc204c896ccdd19478`, binário SHA256 `8d753415e106d776a34e90c250694fbaea34125fa329cf667c1315f07e22956e`. [CI, smoke, recuperação e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48864193282) 6/6 PASS. Instalação manual pelo proprietário via ConnectBot, comprovada por resultado terminal: hashes do pacote, executável instalado e processo ativo OK; HTTPS, Nginx, PostgreSQL e recuperação verificados. [Recibo](RECIBO_INSTALACAO.json). Auditoria independente pós-instalação [48871084072](https://github.com/martaxi-boss/VPS/actions/runs/48871084072), 14/14 PASS: binário ativo exato, HTTPS local/público, PostgreSQL/Nginx, recuperação imediata e anterior, zero aliases, zero staging, zero caminhos legados operacionais; catálogo 1 cliente, 2 dispositivos, 164109 filmes, 65970 séries, 7647 canais, zero EPG e 8 migrações, igual à última auditoria pré-instalação. Aceitação real da navegação Live TV FAILED_REPORTED_LIVE_TV_LANDING; reprodução dos canais ainda não comprovada. `main` é o único ramo operacional.

## Identidade

- Fonte: `937214bbf8b4bf826029364f0f97e749a19a847f`, árvore `fd39177b034686255fe0b0dc204c896ccdd19478`.
- SHA256 ZIP: `92c8db2d6f378d4c6f9ad7b24ce7a5957b6510e1d4242e9e7f4e94c4ff4100c9`; binário `8d753415e106d776a34e90c250694fbaea34125fa329cf667c1315f07e22956e`, 63025312 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata e0e3826 com SHA256 confirmado na instalação. [Manifesto](CANDIDATO.json).

## Catálogo e aceitação

**Validação de apresentação Live TV — 11/12/2026:** [gate canónico 6/6 PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/48873673742); [release validada](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-ca49164), fonte `ca49164ab256cd2671dcbad5ed7f4b2144091795`. O candidato abre a rota nativa Canais (`tab=2`) e apresenta Mega OTT (Live TV) através do ponto de extensão Web do Polyfin. Teste de navegação simulado, arranque, atualização, reinício e recuperação aprovados. Não instalado; aceitação real Web/Android e clientes nativos independentes pendente. Pedido de publicação concluído retirado da árvore ativa; manifesto conserva a release exata. A versão em produção não mudou.

A versão atual elimina a dependência do nome do cliente na paginação dos canais; utiliza o mecanismo de paginação comum existente, preservando pedidos integrais e limites explícitos. CI e teste isolado completos PASS; a captura Android de 11/12 revelou abertura em Programas. Reprodução dos canais não comprovada. Não declarar Live TV resolvido até à aceitação real.

Contagens SQL e higiene independente pós-instalação verificadas às 20:39:41 UTC. Mantidas as contagens da última auditoria pré-instalação. [Estado anterior](archive/e0e3826/ESTADO_PRODUCAO.md).

**Higiene anterior à instalação — 11/12/2026:** [auditoria de caminhos](https://github.com/martaxi-boss/VPS/actions/runs/48863365758) 10/10 e [higiene física](https://github.com/martaxi-boss/VPS/actions/runs/48864675257) 6/6; retirados 113 pedidos, 11 workflows, 32 scripts/testes e 42 branches históricas comuns do PINK. Duas referências reservadas de assinatura/custódia preservadas. Não confundir estas medições com auditoria da nova versão.
