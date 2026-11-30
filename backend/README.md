# Backend VivoAPK — conector Mega OTT

[Contrato vigente](../BOOTSTRAP.md) · [Manifesto instalado](../docs/ESTADO_PRODUCAO.md).

O backend ativo autentica a subscrição Mega OTT, seleciona o DNS autorizado da plataforma (incluindo Samsung/LG), devolve catálogo/metadados e concede as fontes privadas necessárias ao Jellyfin. API privada por socket Unix, sem outra porta pública. A media pode passar pela VPS para preservar a privacidade da origem, sem guardar ficheiros multimédia completos. Não expor credenciais, tokens ou URLs privadas.

A revisão instalada do backend é `68f6496116c3ebcc24b222ea716b14bfdd1efd0a`. Não usar o checkout histórico da VPS nem reconstruir a antiga APK. Não reinstalar por alterações de documentação. A integração de referências a imagens já recebidas da origem é a tarefa pendente, não uma nova experiência do player.
