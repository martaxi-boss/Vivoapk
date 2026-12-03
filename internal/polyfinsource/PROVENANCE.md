# Polyfin source-cache provenance

Original upstream: moodiness/polyfin v0.100.1, tree 6ef232102a6a6886d6a643713fddb3be09f8895a, MIT (third_party/polyfin/LICENSE).

The original internal/source package, internal/accounts/id.go, internal/bandwidth, internal/diskspace and internal/relayed are extracted unchanged except for module import paths. No full Polyfin server, account service, external downloader or new playback interface is installed. VivoAPK uses the existing container implementation for shared range types. The adapter restricts use to authenticated VOD playback and uses the existing subscription admission/validated range handling. Preloads, cross-start retention and live timeshift remain off.

Restricted adapter: `source.go` adds a writer gate and pre-write quota admission using the original score and eviction functions; `fetch.go` requests one original 1 MiB block at a time; `vivoapk.go` configures one block/chunk, one connection, no read-ahead, no linger, Keep=Credit=0, 2,000,000,000 bytes. This prevents a second upstream connection or speculative full-file downloads. The original source workers, reader, block writes, accounting, discard, close, and startup cleanup remain in use. The original Range and ErrMultiRangeUnsupported definitions are restored to the existing container package.
