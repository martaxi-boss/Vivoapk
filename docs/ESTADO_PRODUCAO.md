# Estado efetivo — VivoAPK — 12/12/2026

**Produção — 12/12/2026:** fonte instalada `e3bbd2a0e47eb13b2d4d94597dc3e58123ff7119`, árvore nativa `de8bc3b8e41c2dcb05dcbec0a256620d3faa877c`, binário SHA256 `b7e3fcd71ef8c4e26fa75e85fef0edbda068ffc8c3b1ad4235d3bf805840f44b`. [CI e release](https://github.com/martaxi-boss/Vivoapk/actions/runs/48968724447) 6/6 PASS. [Instalação e higiene Ferrari](https://github.com/martaxi-boss/VPS/actions/runs/48974212422) 18/18 PASS às 12:28:50 UTC, recibo 16616373862: binário ativo, HTTPS, três painéis, contas, configuração, catálogo e recuperação preservados; zero aliases, caminhos antigos e staging. Recuperação 0452f6d disponível. Pedido de instalação retirado. [Auditoria independente 20/20 PASS](https://github.com/martaxi-boss/VPS/actions/runs/48974664122), recibo 16616971807 às 12:33:21 UTC. [Alinhamento GitHub PASS](https://github.com/martaxi-boss/Vivoapk/actions/runs/48974728086); pedidos concluídos retirados. Aceitação física pendente; orientação experimental excluída.

## Identidade

- Fonte: `e3bbd2a0e47eb13b2d4d94597dc3e58123ff7119`; árvore `de8bc3b8e41c2dcb05dcbec0a256620d3faa877c`.
- SHA256 ZIP: `a43531f3d57613971e52108b6847eeb900a9e7a9bcfa4a0e1e02105fecdcfe1c`; binário `b7e3fcd71ef8c4e26fa75e85fef0edbda068ffc8c3b1ad4235d3bf805840f44b`, 63049888 bytes.
- Serviço: vivoapk-bridge.service, schema vivoapk_native, HTTPS existente.
- Recuperação imediata 0452f6d verificada. [Manifesto](CANDIDATO.json) · [Instalação](RECIBO_INSTALACAO.json).

## Aceitação

TV ao vivo localized, single native drawer Atualizar with Material circular refresh icon, suppress duplicate captions only on the three loaded branded native home tiles; preserve native episode artwork fallback, panels and original player. Orientation experiment not integrated. Catálogo antes/depois: 49730 filmes, 11758 séries, 12066 canais, zero EPG, uma conta e três dispositivos. Sem alteração durante o deploy. A auditoria anterior 0452f6d tinha 11756 séries; a diferença de duas séries precede esta instalação. Aceitação física Android/Web de aparência, Continuar a ver e orientação pendente; não alterar reprodução, áudio ou legendas. O protótipo de orientação permanece offline.

## Histórico

0452f6d: recibos arquivados em [archive/0452f6d](archive/0452f6d). Não executar pedidos antigos.

## Aceitação física parcial — 12:37

Nome TV ao vivo aprovado pela captura. Títulos duplicados e imagens de filme/série em Continuar a ver não passaram. Candidato corretivo `6afbc797716cf0b5fd0c46584436affbcf7bb1d0` submetido à validação exata; sem deploy. Versão instalada e3bbd2a mantida. A falha visual é distinta dos gates de infraestrutura aprovados.

Revisão do ensaio 47ff5942b48b15285512c2c8ee514f1ecbb1be8d: substitui 6afbc797716cf0b5fd0c46584436affbcf7bb1d0 (run 48975740825, native/Chromium PASS; PostgreSQL FAIL por fixture de backdrop ausente). Isolar URLs de teste e confirmar efetivamente o fallback de cada imagem. Sem deploy; árvore operacional e3bbd2a intacta.

Revisão do ensaio b4e981e29e9a9b410dda0d5bea100f3af646a748: 48976709743 falhou na verificação de tentativa de download do backdrop de filme; native/Chromium aprovado. Exigir prova diferencial da falha nativa e identidade real dos bytes/ETag do poster. Nenhum Go/JS executável alterado nesta revisão. CI pendente, sem deploy.
