# Polyfin v0.100.1 — SQL migration components

Reference tree `6ef232102a6a6886d6a643713fddb3be09f8895a`, MIT (see `third_party/polyfin/LICENSE`). This is the first functional database component, **not yet the active bridge catalog**. No production configuration or database migration is authorised by its CI alone.

- `upstream.go`: source-extracted `Title`, `listing`, `episodeEntry`, `storeTitles` (vod.go); `Fold` (names.go); `likePattern` (lineup.go); `Backoff`, `Due` (iptv.go); catalog helpers, count/page SQL and scan (vodserve.go); group/name SQL (groups.go, titlenames.go). Only account ID becomes pgtype.UUID, service receives a transaction and returns Title for later Jellyfin adaptation rather than Stremio.Meta.
- `schema.sql`: original VOD table definitions and indexes (0040, 0290, 0291); iptv_sources limited to relevant original fields, because this connector uses its authenticated Mega OTT source identity rather than the original addon registration. No provider credentials or media addresses stored by registration.
- `store.go`: thin transaction/schema adapter: all three validated Xtream lists are replaced together; repeatable-read count/page; old rows kept on failure; original Backoff/Due; stale completion rejected. Complete lists and opaque source ID must come from the authorised session boundary, never HTTP request parameters. Credentials/URL headers prohibited; image reference validation remains an integration gate. No production wiring, scheduler, Xtream on-demand details or client acceptance claimed yet.
- `store_test.go`: synthetic fixture scopes in disposable PostgreSQL 16 only; check original paging/search/categories, duplicate handling, rollback, stale cleanup, retry schedule, persistence on pool restart and scope isolation.
- Exact pgx/v5 and x/text versions from the reference, with pinned sums and build-only Go toolchain; no new VPS server or runtime dependency installation.

## Live TV and complete snapshot

- `derive.go`, `lineup_names.go`, `reconcile.go`: original derive, country/quality names, loadOptions/loadEntries, reconcileLineup, stable ChannelItemID from groups.go, and supporting XMLTV name parser (`internal/polyfinxmltv/names.go`). Source ID adapted to pgtype.UUID; its hex prefix remains original. No alternative reconciliation system.
- `live.go`: original storeList/entryKey and channel/category SQL. Xtream entry input contains only provider IDs and metadata; URL, headers, catchup source and protection are not supplied. Original storage columns retained but filled with non-secret empty values. No M3U/tuner import or custom sources exposed.
- `schema_live.sql`: original live tables and column additions from migrations 0034, 0036, 0040, 0065, 0134, 0169. Guide FK uses dedicated authenticated source instead of Polyfin's unrelated libraries table; actual EPG import still pending. No guide URL with credentials stored.
- Schema upgrade 1→2 is transactional, no drop of VOD rows. ReplaceSnapshot replaces the previous VOD-only write API, commits live and VOD lists together using the original storeList/storeTitles/reconcileLineup. Tests exercise full rollback after bad live data, stable channel identity, removed categories/streams, isolation and failure retention.
- Not wired to the active bridge yet. Existing Jellyfin HMAC IDs must be mapped at the authenticated adapter rather than silently replaced. Actual scheduler, EPG reads, details, cache and acceptance remain gated.

## Native Jellyfin SQL projection

The existing keyed client IDs are written onto the original title and live entry rows, indexed by authenticated source. Schema 3 adds only those columns and subscription expiration. `jellyfin.go` adapts original `shownTitle`, `notGroupedAway`, `shownSQL`, `channelJoins`, `Fold`, `likePattern` to the native Jellyfin count/page, identity, parent, genre and year queries. The cross-library projection is not a second table or RAM catalogue. Existing provider groups, original channels, user marks and HMAC item identity remain authoritative. This component will be wired in the following same-batch bridge commit; no production installation authorised by this change alone.
