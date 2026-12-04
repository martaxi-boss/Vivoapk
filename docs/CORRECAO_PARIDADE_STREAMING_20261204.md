# Streaming and Live TV parity corrections — 04/12/2026

Base 2d21b37 (Live TV SQL and compact VOD pagination). Production remains c08eab1; no installation or restart. Original Polyfin codec decisions, demux/remux, FFmpeg and media code preserved.

Changes:
- Preserve the exact accepted signed playback grant on a commercial playlist root when its version, user, device and signed time match. Token-only clients use a bounded volatile grant cache per exact scope; every media request continues to recheck the native grant and entitlement.
- Preserve randomized AES-GCM encryption, cache only ciphertext by a domain-separated keyed digest of the target and grant, no provider URLs in cache keys or persistent state. 32768 entries / 16 MiB budget and 4096 grants / 2 MiB budget, 15-minute sliding idle; old ciphertext remains decryptable after eviction/restart. Stable identity is for retained window; capacity eviction/restart can reissue a URI, not a claim of unlimited stability. Reject unnamed rewritten HLS addresses rather than silently emit broken playlists.
- Optional current-program enrichment on commercial channel list has a 5s child deadline. Only its own timeout may degrade, after fresh device/account/epoch/policy checks; other failures propagate. Native noncommercial path unchanged. No fabricated guide data.
- CI additions: rolling HLS playlists with overlapping segment/map/key, simultaneous name generation and cross-grant checks; scoped stable child grants; real sealed HTTP fixture 7611 channels/3654 current programmes, no-limit list, no-EPG page, favourites, GET/POST guide and recommendations, logout.
- Still required: verify CI, package and smoke; full sustained streaming through the exact official apps with authorized sources, quota/channel switching and real quality/resource measurements. No guarantee about the provider/network; no increase of quotas or new services. No edits to runtime, database, credentials, DNS, FFmpeg, or VPS. No deployment until gate.


Additional combined gate: production HLS relay over a real local fixture (12 rolling playlist reloads, 24 concurrent-pair segment deliveries, exact bytes and range response, single physical connection, idle switch across source identities, revocation); root grant/URI builder assertions on native authenticated device; EPG deadline/recovery exercised with a disposable SQL lock. These are authored tests, not PASS claims.

## Correction after CI #47330933997

Native SUCCESS; commercial Live HTTP fixture PASS (7611 channels, 3654 current programmes, timeout and recovery). The only failed commercial integration was TestVivoAPKCommercialHLSRelayContinuity: HTTP 200, all 3760 bytes delivered, but "http: read on closed response body". Job 145034075624. Root cause: commercial physicalBody closed and released the underlying response on the first EOF; native buffered Peek consumed that EOF and Copy could read the closed origin again. Preserve the terminal read error for subsequent reads, still close/release exactly once, and keep Close able to interrupt blocked reads. Preserve unexpected EOF rather than converting actual truncation into success. Added TestVivoAPKPhysicalBodyTerminalReads and retained the original failing relay gate unchanged. No change to quotas, native media algorithms, credentials, or runtime. Pending CI confirmation.
