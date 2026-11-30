# Plugin de ligação Jellyfin — estado atual

[Contrato vigente](../BOOTSTRAP.md) · [Manifesto instalado](../docs/ESTADO_PRODUCAO.md).

A DLL ativa foi compilada contra Jellyfin 12.4 e instalada no r513, fonte `ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34`. Autenticação Mega OTT, catálogo e fontes autorizadas através das interfaces Jellyfin. O núcleo, Web e motor de reprodução são originais. A aceitação visual está pendente por falta de cartazes.

Manter a fonte compilável ativa e os limites de autorização e isolamento. Nomes históricos em classes não são licença para voltar a ativar pilotos ou modos de laboratório. O modo `VIVOAPK_NATIVE_PLAYBACK_LAB` não está incluído na compilação normal; não o ativar. Os harnesses/ensaios integrados de player foram retirados da árvore operacional e não devem ser recuperados. A compilação normal e verificações de autorização não iniciam um player.
