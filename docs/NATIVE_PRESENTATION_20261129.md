# Native Jellyfin presentation — work in progress, 29 November 2026

The user authorized replacing the test-channel presentation with the official
Jellyfin movie/show libraries and Live TV experience. No new APK/player/theme.
The installed runtime remains backend 38e8cd6 and plugin b24fbfe; the new feature
defaults to false and has NOT been activated in production.

## Implementation

- `VivoapkNativePresentation` creates standard Movie, Series, Season, Episode,
  LiveTvChannel and LiveTvProgram entities and real private CollectionFolders.
- Standard native queries, cards and show navigation are used. Responses are
  not replaced with fabricated library DTOs.
- Movie/episode playback retains the source ChannelId and canonical private
  media descriptor. Native TV uses one guarded dynamic media source provider.
- Permanent subscriber slots plus native blocked-tag permissions isolate global
  Live TV metadata. Rights are applied before authentication returns a token.
- Physical metadata-only show/season folders allow native client location
  filters and the ordinary scanner to recognize shows without credential STRMs.
- Indexing runs outside login/playback, with a two-minute job budget and a
  50,000-entity ceiling. Large-catalogue continuation/refresh remains unfinished.
- Artwork is fetched by authenticated kind/category/asset identity. Callers
  cannot submit a URL. The backend pins public IPs, refuses redirects and checks
  image signatures/2 MiB size; provider image URLs stay in RAM. The plugin stores
  image bytes under opaque private item IDs, bounded to 128 MiB per subscriber.
- Guide entries come from the owner's authorized EPG; none are invented when
  the provider lacks data.

## Verified evidence and failures

- Native build/protocol checks pass, including the existing 24 protocol checks.
- Backend artwork/catalogue checks: 24 tests pass; broader artwork/catalogue/
  media-origin/URL checks: 60 tests pass. This does not certify image rendering.
- [291bdc3 native gate](https://github.com/martaxi-boss/Vivoapk/actions/runs/46209475075)
  and [71e37cb native gate](https://github.com/martaxi-boss/Vivoapk/actions/runs/46209757575)
  prove both accounts have their own Movie, Series, Season, Episode and seven
  native TV channels; library-scoped movie/show queries and ordinary Seasons/
  Episodes APIs pass. Direct foreign item IDs are denied.
- Those workflows are NOT green: the browser gate first selected a hidden
  sidebar label; after that fix, the movie screen rendered but the pathless
  Series was excluded by the official client's location filter. Metadata-only
  real show/season directories address that second issue and must be re-tested.
- [REA source stage r372](https://github.com/martaxi-boss/VPS/actions/runs/46208859469)
  staged exact source 2edfc668 with hashes and Python parse checks, preserving
  production service identities and changing no installed runtime. The tool
  evidence SHA256 is 171f98f877e136f959a89922460b0fa612004680412afc8e5e08d3f7a0b33aab.
  It is source evidence, not a deployed/native-playback certification.
- Ruflo team `vivoapk-native-ux-20261129`: design approved; implementation was
  explicitly returned for changes (r373); validation is pending. The same host
  reasons through the roles; no independent LLM agents were launched.

## Required before promotion

1. Finish desktop/mobile official-client navigation, real image and guide tests.
2. Run native Movie/Episode and native TV PlaybackInfo → original returned HLS
   routes → decoded audio/video → Stop/cache cleanup; deny foreign/anonymous
   requests. New native gates are added to the existing disposable media CI.
3. Prove catalogue scan/restart durability, large-catalogue continuation, expiry,
   revocation and device-family routing using the new native IDs.
4. Stage current exact artifacts, review meaningful UI screenshots and perform
   authorized real-source playback measurements in an isolated runtime.
5. Back up/restore the affected native metadata and per-user policies as well as
   binaries/configuration; the old binary-only rollback is insufficient for this
   structural migration. Preserve PINK, other projects and all working transport.

No zero-delay, physical-device playback, complete catalogue, final professional
presentation, production activation or final acceptance has been certified.
