# Arquitetura VivoAPK — contrato atual

**NO-GO VPS.** [Auditoria de alinhamento de 04/12](AUDITORIA_ALINHAMENTO_20261204.md) · [Estado efetivo e artefacto](ESTADO_PRODUCAO.md) · [BOOTSTRAP](../BOOTSTRAP.md).

App oficial Jellyfin (Android/iOS/Windows/Samsung/LG) ↔ HTTPS/Nginx/DuckDNS ↔ único serviço VivoAPK (núcleo Polyfin v0.101.1 integrado) ↔ origem Xtream individual Mega OTT autorizada. PostgreSQL existente, schema dedicado vivoapk_native e role restrita. Sem Jellyfin Server/Polyfin separado, outro leitor, APK ou painel.

- Um ID imutável de subscrição e um utilizador comercial; DNS normal ou Smart TV selecionado no login, fonte vinculada à sessão nativa, quota agregada. Não expor origem ou credenciais.
- Fonte nativa privada por DNS; listas completas iguais da mesma conta partilham armazenamento VOD/TV/EPG, mas não IDs, detalhes, estado de saúde ou dados pessoais entre origens. Divergência conserva listas próprias. Esta limitação consta da auditoria.
- Catálogo SQL nativo, categorias/paginação/pesquisa, importação inicial diferida, atualização transacional de 12 h, revalidação 15 min e revogação. EPG temporário, publicação atómica, uma importação comercial de EPG por processo, Replay nativo. Detalhes a pedido com TTL nativo ainda a corrigir/alinhamento.
- Cache de leitura Off/2 GB, retenção e timeshift zero, preloads completos/próximos episódios desligados; Direct Play/cópia/remux antes de conversão; bytes de media passam pela VPS; HTTP na origem só autorizado e não cifrado por DuckDNS. Sem gravação, backups nativos, trickplay, capítulos ou downloads convertidos.

Não executar ordens antigas. Nenhuma instalação sem fecho das lacunas e autorização expressa. [Descrição anterior preservada](https://github.com/martaxi-boss/Vivoapk/blob/617470d42711b1070350c5e12ff3cc51558e5a71/docs/ARQUITETURA_VIVOAPK.md).
