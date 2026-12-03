# Arquitetura VivoAPK — estado vigente e destino autorizado

## Ativo (não confundir com o destino)

App oficial Jellyfin ↔ HTTPS/Nginx/DuckDNS ↔ conector Go VivoAPK ↔ resolução Mega OTT por subscrição ↔ origem Xtream individual autorizada. VPS com 7b8f8e1 ativo em aceitação controlada. O código fdccb62 ainda usa snapshots de catálogo em RAM e TTL de 15 minutos. O componente SQL VOD inicial existe em `internal/polyfiniptv`, sem ligação ao conector ativo. Sem nova instalação nesta revisão.

## Destino autorizado em 03/12/2026

Mesma topologia e autenticação. O conector deve reutilizar diretamente o catálogo, importação Xtream, pesquisa/paginação, sincronização, reprodução, sessões e limpeza originais de Polyfin v0.100.1. PostgreSQL já existente na VPS, base isolada do VivoAPK; índices e metadados apenas. Atualização transacional 12h com Backoff original, preservação do último catálogo autorizado. Cache de leitura Off/2 GB, retenção 0, timeshift 0 e ambos os preloads desligados. Qualidade original quando compatível, sem dados de media permanentes.

A adaptação fica limitada ao login Mega OTT, autorização individual, DNS/proteção da origem e dependências necessárias. Nenhum novo servidor PostgreSQL, servidor Jellyfin, Polyfin integral ou interface alternativa foi autorizado. Ver [BOOTSTRAP](../BOOTSTRAP.md) para todas as regras e [estado efetivo](ESTADO_PRODUCAO.md) para provas. 
