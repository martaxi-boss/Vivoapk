# Instalação e recuperação — estado atual

Ler primeiro [BOOTSTRAP.md](../BOOTSTRAP.md) e [ESTADO_PRODUCAO.md](../docs/ESTADO_PRODUCAO.md). O Jellyfin original está instalado; não executar novamente procedimentos de primeiro deployment nem upgrades de piloto.

A última instalação confirmada foi r542 (backend progressivo de 77 ficheiros e plugin conjuntos); r541 preparou o candidato. `activate_artwork_catalogue.py` é o adaptador conjunto fixado ao candidato validado `5d0b5b0` e ao recibo da r541; não é uma ordem de reinstalação automática. `activate_catalogue_plugin.py`, `activate_stock_jellyfin.py` e `activate_native_presentation.py` contêm o adapter da última transação e os seus helpers; os dois últimos são dependências internas, não instruções para repor versões anteriores. Não executar os entrypoints históricos. Os mecanismos de journal, snapshot, transação, verificação de identidade e recuperação mantêm-se. Utilizar somente os pins exatos de uma instalação autorizada; não reutilizar um instalador fixado a uma release antiga para instalar outra.

O backend ativo é o serviço `vivoapk-backend.service`, com fonte de release imutável, e o Jellyfin é `jellyfin-pink.service`. Não confundir o nome herdado deste último com o PINK IPTV. O transporte Ferrari/REA apenas entrega operações administrativas, não participa no fluxo do cliente.

As versões antigas dos instaladores foram retiradas da árvore corrente e permanecem no [histórico](../docs/ARQUIVO.md). Não apagar o cofre, contas, snapshots ou backups. Sem alterações do player, núcleo, FFmpeg ou configurações de qualidade como parte da higiene.
