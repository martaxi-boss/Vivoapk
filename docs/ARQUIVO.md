# Arquivo e recuperação — NÃO EXECUTAR ORDENS ANTIGAS

A referência vigente é `vivoapk/release-candidate-20261204`, fonte `674ccc18f60ba01e42260ad9a71e50f36be6e1da` ([manifesto](CANDIDATO.json)). O código bridge da raiz, módulo Go antigo, dependências e workflow de build bridge permanecem no histórico e no main; não os promover. A árvore ativa contém apenas o núcleo nativo aprovado.

- [Manifesto 9d7bafc](archive/9d7bafc/CANDIDATO.json) e [recibo](archive/9d7bafc/RECIBO_CONSOLIDACAO.json), recuperação imediata; [release exata](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-9d7bafc).
- [Manifesto be7dbdf](archive/be7dbdf/CANDIDATO.json) e [recibo](archive/be7dbdf/RECIBO_CONSOLIDACAO.json), recuperação anterior; [release exata](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-be7dbdf).
- [Manifesto 0587a3f](archive/0587a3f/CANDIDATO.json) e [recibo](archive/0587a3f/RECIBO_CONSOLIDACAO.json), recuperação anterior; [release exata](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-0587a3f).
- [Manifesto c08eab1 original](archive/c08eab1/CANDIDATO.json) e [recibo de consolidação original](archive/c08eab1/RECIBO_CONSOLIDACAO.json), byte a byte; pacote de recuperação preservado [release c08eab1](https://github.com/martaxi-boss/Vivoapk/releases/tag/vivoapk-acceptance-c08eab1).
- [Estado anterior do ramo canónico](https://github.com/martaxi-boss/Vivoapk/tree/70f51ff304641d0b066dbd77456d49e6c3e68193): preserva os workflows históricos e a documentação integral. O antigo workflow de consolidação fixava o hash de c08eab1; retirado da operação e substituído por verificação de alinhamento sem deploy.
- Ramos exact-smoke/delivery são isolados e históricos para reprodução da prova; não constituem canais alternativos de produção.
- [Main histórico](https://github.com/martaxi-boss/Vivoapk/tree/main), recuperação, licenças, tokens/cofres e catálogos preservados. Não eliminar a recuperação antes de aceitação e decisão do proprietário.
