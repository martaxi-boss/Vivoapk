# Native channel listing — shared pagination review (2026-12-05)

Production remains e0e3826 (receipt 15902939565), whose real Android acceptance failed. The read-only VPS receipt 15905480378 (run 47456927667) proves 7610 authorized channels, 0 EPG programmes, no service errors or SQL wait, and an HTTP 200 response of 654488 bytes for the channel grid without Limit. Its device label is not matched by the installed predicate.

## Source comparison

Polyfin v0.101.1 internal/jellyfin/browse.go: Items uses b.paging(r, defaultPageSize), defaultPageSize=100, library.Children/Whole, DTO serialization and QueryResult. Internal/jellyfin/livetv.go uses b.paging(r,-1), Library.ChannelPage, bounds, record of returned channels, the same newItemDto and QueryResult. Live TV has its own native endpoint, not a different authentication or playback engine. The grid request in official Web 12.4 omits Limit; the existing Items default is appropriate for this query's StartIndex and primary-image fields.

## Minimal correction

Remove the name predicate and duplicate page-size constant. Use the existing defaultPageSize for the exact channel grid query, independent of client identity. Preserve explicit limit (including -1), full lineup and explicit guide-enrichment query shapes; the channels-only setting continues to suppress guide enrichment. Leave import, authorization, catalog order, DTOs, channel identifiers, artwork and playback code intact. The query does not communicate a custom local page size; standard size 100 is required. This is a compatibility correction, not a guarantee of rendering or playback.

Tests use the already authenticated fixture device, not a specially accepted app name. They exercise first, subsequent, last and empty page, explicit limit and unlimited list. Earlier EPG lock and logo tests remain. No official client UI modifications. Fixed Programs tab and local landing selection remain separate client behavior.

Production, independent hygiene and real-client acceptance must be recorded only from completed receipts. No new deployment before CI and exact package/rollback validation. No new schema or destructive cleanup required.
