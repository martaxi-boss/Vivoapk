# Native Jellyfin presentation — work in progress, 29 November 2026

The user authorized replacing the test-channel presentation with the official
Jellyfin movie/show libraries and Live TV experience. No new APK/player/theme.
The installed runtime remains backend 38e8cd6 and plugin b24fbfe; the new feature
defaults to false and has NOT been activated in production.

## Latest verified state — real startup remains a release blocker

Repository application candidate: `125b0b0296b2aff2575851c592fd3a53a3c68f3d`;
ordinary DLL `bfd70e1f2674d390c32b6205279b9e634626fd803cc89afdb1e634a282a918a2`.
Later commits only pin the host/workflow or correct the regression fixture.
Production is still backend38e/pluginb24, NativePresentation disabled.

Passed: build46302566619, backend46302566588, native UI46302566589,
exact-DLL live/finite46302716802, corrected private-loopback46302995905,
read-only real host preflight, eight real A/V decode/quality/Stop/cleanup cases,
same native IDs across general/Tizen families,611 real movies in33.908s with
stable pagination, and four exact-payload rollback rounds preserving new slots.
Full integrated125b run46302566587 was still running at this update; verify it.

r406 / run46302842415 evidence SHA256:
`b6395ab735fa35ad112ea866f2086b2fb70cd4e1a241631e3a23736ab04376fa`.
First TS arrived26.035–27.571s for movies,28.586s for the episode,28.870s cold
TV/29.881s TV-family cold and5.827s warm TV. The larger finite windows did NOT
improve startup and are not a validated performance solution. No installation.
The cold locator change also has not established a consistently fast cold path.

r407 left validation pending at revision36. r408 measures only first-segment
bytes/declared and actual duration/keyframes, native numeric input/HLS limits,
and validated origin header/body versus authorization times. No provider URL,
credential, raw command or payload is a diagnostic. Need measured correction
before release; preserve both window entitlement checks and source quality.
Full-provider catalogue completeness, real-source visual screenshots and
physical official clients remain uncertified. Earlier sections are chronological.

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
- Indexing runs outside login/playback: per-owner resumable work queues, pages
  of64, bounded256-entry passes, two-minute deadlines and fair20-second retries.
  Completed catalogues refresh after10minutes; failed traversals never become an
  authoritative empty catalogue. Stale owned metadata is removed only after a
  complete successful traversal. The old50,000-entity ceiling was removed.
- Authorized `/v1/catalog/details` supplies bounded overview/year/runtime.
  Subscriber DTOs hide internal marker/slot tags; stored permission tags remain.
  Enrichment resumes across passes. Provider category20,000-entry/8MiB response
  bounds and the128MiB artwork budget remain; full real-catalogue completeness
  and cold-start latency have not been measured.
- Artwork is fetched by authenticated kind/category/asset identity. Callers
  cannot submit a URL. The backend pins public IPs, refuses redirects and checks
  image signatures/2 MiB size; provider image URLs stay in RAM. The plugin stores
  image bytes under opaque private item IDs, bounded to 128 MiB per subscriber.
- Guide entries come from the owner's authorized EPG; none are invented when
  the provider lacks data.

## Current exact candidate and evidence

Application candidate: `3315e59d7a36ab176f7dfaeac6596871984529f4`.
Ordinary plugin DLL SHA256:
`abf5d7ec1070117e1d5c70f456720758be270a57085dc94e45d9a8d4ba1b62e1`.
Immutable source/plugin staging is not installation. Production remains38e/b24.

- [Ordinary build](https://github.com/martaxi-boss/Vivoapk/actions/runs/46272934434): passed.
- [Complete integrated gate](https://github.com/martaxi-boss/Vivoapk/actions/runs/46272934427): passed.
- [Independent exact-DLL native lifecycle](https://github.com/martaxi-boss/Vivoapk/actions/runs/46300960735): passed, live and finite. Initial quick run failed before playback because its disposable database name disagreed with the fixture; only workflow configuration changed.
- [Native presentation](https://github.com/martaxi-boss/Vivoapk/actions/runs/46272934437): passed.
  Two synthetic accounts,300 movies each, standard libraries, show/season/episode
  queries, artwork, native channels/favourites/guide, foreign direct-ID denial.
  Official Web desktop and proper Android mobile UA/touch emulation captured
  Movies, Series/detail/episodes, Channels and Guide. Modern LibraryViewMenu is
  used, including Portuguese “Guia TV”. No official client code was modified.
  Scan and actual restart preserve identities, permissions and favourites;
  offline data/config snapshot round-trip restores them. Expiry/disabled denies,
  renewal restores the same native IDs. Failed refresh keeps known items;
  successful refresh adds/renames/removes only the correct owner's stale items.
- [Full integrated media](https://github.com/martaxi-boss/Vivoapk/actions/runs/46257859081): passed.
  Native Movie/Episode/TV PlaybackInfo → original HLS URLs → actual audio/video
  decoding → Stop/cache cleanup, foreign/anonymous denial. Android, Android TV,
  iOS, Windows, Tizen and webOS identities exercise distinct synthetic general/TV
  DNS origin families. These are server fixtures, not physical-device playback.
- [Rollback infrastructure](https://github.com/martaxi-boss/Vivoapk/actions/runs/46264893561): passed.
  Helper commit `f267d263a22e43786271071fe22a410abe473707` follows the application
  candidate without changing its code. Full offline metadata/config snapshot,
  plugin/config/backend-dropin journal, failed-postflight restoration, interrupted
  recovery and explicit rollback; protects permanent subscriber reservations and
  refuses unrelated later administrator changes. Nine transaction tests pass
  locally and in CI. This is a trusted-host library, not a production adapter;
  concrete production payload rehearsal and activation remain outstanding.

## Authorized real-source evidence; validation still blocked

[r377](https://github.com/martaxi-boss/VPS/actions/runs/46257076200) authenticated
the private authorized line against general and Samsung/LG families, active/idle
and distinct authoritative hosts. Credentials were neither printed nor committed.

[r384](https://github.com/martaxi-boss/VPS/actions/runs/46264985796), exact8be
ordinary DLL, separate private PostgreSQL schema, backend and loopback-only
Jellyfin namespace: imported Movie/Series/Season/Episode/channel, supplier artwork,
information and20 programmes. Metadata was intentionally restricted to a small
sample; this is not full-catalogue validation. Real TV supplied H2641280×720@50
and AAC;100 video/94 audio frames decoded. Through-first-sample38.110s includes
negotiation and fetching up to two segments; it is not a player startup metric
and does not establish the requested fast playback. Stop2.357s, zero TS cache
and zero private backend sessions. Movie PlaybackInfo then returned404:
`completed=false`. Episode was not reached. The workflow being green only proves
transport execution; do not accept it as complete real playback.

All temporary processes/files and the isolated database namespace were removed;
production service PIDs, backend socket and host namespace were preserved.
Earlier startup failures were temporary plugin manifest permissions: immutable
staged meta.json0444 must become owner-writable0644 in the disposable runtime,
as required by official PluginManager.SaveManifest. Candidate DLL unchanged.

Ruflo `vivoapk-native-ux-20261129`: design and implementation approved; validation
returned for corrections at revision14 after r385 review. r386 diagnoses Movie404
with sanitized request phases, item existence and backend status counters. The
same host performs the roles; no autonomous model agents were launched.

## Required before promotion

1. Diagnose and resolve real Movie404, then pass real Movie/Episode/TV decoding,
   source quality negotiation, authorization, Stop and cleanup for the exact DLL.
2. Evaluate real catalogue warmup/continuation and artwork budgets; do not claim
   complete large-source enrichment from a300-item synthetic catalogue.
3. Rehearse the concrete production adapter and exact three payload changes with
   full metadata/policy/binary rollback and protected production service checks.
4. Install only the concrete validated release; verify official apps on actual
   devices before claiming final product acceptance. Preserve PINK/backups.

Installed remains backend `38e8cd6df8e05da34cae05b9bbcc67f91a368b04` and plugin
`b24fbfe6bd259928005a6a1587f07da847a3e145`, DLL
`b058f358cdf727b39c0e5d7e35bed6dbc13df5a37b6db58ceae0541f0639240e`.
NativePresentation remains false by default and has NOT been activated.
No final acceptance or physical-device certification of the new presentation.

## Subsequent real-source diagnosis (29 November)

[r388](https://github.com/martaxi-boss/VPS/actions/runs/46265874724): real Episode
also decoded88 video/130 audio frames, Stop2.882s, cache/private sessions0;
TV decoded100/94, Stop1.992s. Movie remained visible200 and privately admitted200
but PlaybackInfo returned404. All temporary resources removed; production intact.

[r392](https://github.com/martaxi-boss/VPS/actions/runs/46266610070) established
from512 authorized bytes: the same movie is genuine Matroska, extensionmkv,
MIMEvideo/x-matroska. `PrivateHlsLoopback.ProbeAsync` only admitted video/mp4;
`PrivateMediaProbe` additionally forced MOV input and only accepted MOV output.
Thus failure occurs before FFprobe, without a provider authorization failure.

The correction extends the finite probe to MP4/MOV and Matroska/WebM with an
explicit demuxer whitelist and actual-byte autodetection. Known embedded text
tracks are typed ancillary metadata; the existing private pipeline still
advertises video/audio only. Unknown formats/tracks remain refused. Account,
route, entitlement, range, process, byte and deadline checks are retained.
A genuine generated MKV plus embedded SubRip now exercises the protected private
lease, two-owner isolation, multi-window/tail seeking and decoded-frame equality;
the episode and delayed finite fixture retain MP4 regression coverage.
This correction is code awaiting new CI and exact-artifact real-source validation;
the earlier8be green gates do not certify this new application candidate.

## Exact Matroska candidate266: real media passed; copy optimization pending

Candidate `266af0673cb03325369c2cbf4fda89cff758ab08`, ordinary DLL SHA256
`4f5e5002a83f33181a2e3138b844363c657716af5cf883d966f8a31d6d5bd505`:
[build/protocol](https://github.com/martaxi-boss/Vivoapk/actions/runs/46267082905)
and [native presentation](https://github.com/martaxi-boss/Vivoapk/actions/runs/46267082912)
passed. [Protected loopback MKV/SubRip+MP4 regression](https://github.com/martaxi-boss/Vivoapk/actions/runs/46266993926)
passed on parent2bc, whose sole difference is a test-variable naming correction.
Full native integrated run266 is46267082902; inspect its final status separately.

[r394](https://github.com/martaxi-boss/VPS/actions/runs/46267320923) staged exact266
and passed real native Movie/Episode/TV decoding and anonymous denial. Movie
source HEVC3840x2160@25/AAC,74video/141audio; episode88/130; TV100/94. Each Stop
left cache/private sessions0; all isolated schema/process/file cleanup and
protected production identities passed. The H264-only test profile required
video conversion for the HEVC movie. This is real-source server proof, not
physical-device or full-catalogue certification.

[r396](https://github.com/martaxi-boss/VPS/actions/runs/46267947572) used a declared
HEVC-capable profile. Actual decoded dimensions stayed3840x2160, but native
command used libx265+audio copy, so this copy gate FAILED. Finite source video
bitrate was null; pinned upstream EncodingHelper.CanStreamCopyVideo refuses a
finite video with unknown bitrate whenever the native request has a bitrate
limit. TV used video/audio copy at1280x720@50: cold sample30.570s versus warm
sample5.639s; warm PlaybackInfo2.571s. These are server sample/request timings,
not first physical display times. Production unchanged and all cleanup passed.

The next correction supplies a conservative finite-video rate ceiling only
when the actual finite container rate is known: container rate minus known
audio rates, retaining unknown audio/subtitles/overhead in the ceiling. It does
not invent an audio rate, overwrite a known video rate, infer a channel bitrate
from audio, or bypass the client's bitrate/codec limits. The internal observation
marks inferred ceilings separately. Missing/inconsistent totals stay unknown.
This correction requires new build/protocol, native/integrated and exact real
copy validation; do not transfer266 results to a new DLL without checking.

The compatibility metadata correction also retains FFprobe's actual finite
profile/level, pixel format/bit depth and colour primaries/transfer/space/range.
These fields pass into native MediaStream so Jellyfin can distinguish Main10/HDR
from an8-bit/SDR client's capabilities while deciding copy versus conversion.
Unknown levels stay unknown, invalid token references are refused; HDR is not
inferred from resolution or the HEVC codec name. Added typed native projection
regressions for Main10/HDR10, SDR/unknown level and rejected arbitrary pixel data.
This does not certify Dolby Vision or every HDR/device combination.

## Current exact application candidate and rollback hardening

Application pin `25c89e9fc53abcb175b932108fb409169505974f`, DLL SHA256
`d11c86cd45f8c4a27c8a77dfd76a7c4a60eee0a8be62290e881c22e36c0353e1`.
[Build/protocol/model projection](https://github.com/martaxi-boss/Vivoapk/actions/runs/46269184261)
and [native desktop/mobile acceptance](https://github.com/martaxi-boss/Vivoapk/actions/runs/46269184252)
passed. Full integrated current gate is46269184267; require its actual final
conclusion. Build25 includes only test-process Jellyfin runtime dependencies;
the installable plugin continues excluding host-owned assemblies.

r398 staged this exact DLL. Movie returned original HLS segments200 but the
fixture's12MiB cumulative buffer was too small for two4K segments. Failure before
Stop left its own binding active, correctly denying subsequent negotiations.
This is a sampling/cleanup harness defect, not evidence to weaken admission or
reduce source quality. r400 uses one original segment, explicit32MiB truncation
refusal and Stop in finally. It also rehearses3 actual backend source references
and checks bounded real catalogue continuation/pagination. Inspect inner results.

Rollback helper now retains legitimate new slot reservations even when restoring
the old metadata snapshot/configuration; never recycle an account slot created
during the migration. Original saved config bytes remain intact in the private
backup. It revalidates final quiesced controls against intervening administrator
changes.14 transaction regressions pass locally, covering committed rollback,
failed postflight, old-slot repair plus new-slot retention, interrupted recovery
and a slot reassignment during stop that must not be overwritten. This helper
revision does not change application25/DLLd11; stage/pin helpers separately.

## Real-catalogue latency and full-gate Stop diagnostic

r400 exact25 confirmed actual compatible HEVC Main10 video/audio copy at
3840x2160; H264-only used libx264+audio copy with dimensions retained. Episode and
TV also decoded/copied, all Stop results0 cache/grants; inner completed=true.
The normalized terminal report truncated after6143chars, so retain only complete
captured fields and obtain a compact complete report on the next exact artifact.
The exact3-payload rehearsal passed both automatic and explicit metadata/policy/
favourite/control restoration, with protected production unchanged. Online
inventory: data555 entries/26,277,648bytes; config7 entries/12,116bytes, not a
consistent production backup.

The no-media real catalogue trial selected611 genuine entries. It reached256
in8.908s and512 in125.169s;611 was not reached within the225-second poll budget.
The64-per-pass image/detail enrichment consumed the continuation window. The
next code gives pending catalogue work priority (at most4 enrichment items
while pages remain), with a separate priority queue for channel/show enrichment.
It retains fair owner scheduling and full64-item enrichment once indexing ends.

Integrated25 failed native live Stop for the second synthetic owner after valid
media decoding; it must not be promoted on real playback/UI success alone.
The fixture now sends the official playback-start report before fetching media
and records fixed Stop status/guard/cache/grant/refusal-stage diagnostics. Added
server logs identify binding/job/inflight/native-response refusal without IDs,
source paths or credentials. No Stop authorization condition has been weakened.
Require a fresh exact-artifact full green result and corrected real continuation.

## Exact3315 follow-up and deployment adapter

REA r402 / run46300971764 exercises the exact ordinary candidate against the
existing authorized source in isolated backend/Jellyfin/schema/namespaces. Six
media cases cover general/Tizen families with identical native IDs, source4K
copy/copy versus required H264 conversion, Episode/TV decoding, Stop/grant/cache
cleanup. A separate real category trial observes continuation beyond256 (up to
700); it does not certify the entire provider catalogue. Four exact-payload
rollback rounds include added permanent slot reservations. Results must be read
in full before promotion. r401 left revision30/validation pending.

`infra/activate_native_presentation.py` prepares a concrete three-file adapter:
plugin DLL, opt-in XML and three backend-source substitutions. Its default is
read-only preflight; activation remains blocked pending independent gate review.
Offline data/config snapshots and original controls are retained. Recovery uses
the original private baseline even if services are down. Administrator discovery
uses existing administrator permissions rather than a fixed account name; stable
identity/password/permissions/preferences are protected, while activity counters
may change. Eight host-adapter unit tests and14 migration tests pass locally;
real host preflight and activation have not yet run. No physical client is
certified by these server-side or emulated-client results.

## Measured startup follow-up (r404)

r402 passed all six real quality/owner-family cases,611-item continuation in
33.981s, and four reservation-safe rollback rounds. The sanitized exact record
is `NATIVE_ACCEPTANCE_3315_20261129.json`; installed production remains38e/b24.

r404 / run46301810470 passed four real repeated media cases and complete cleanup.
Movie negotiation took4.694/3.584s, but first segment reads took20.937/19.382s;
56 finite window operations accumulated58.127s (max1.99s each). Cold TV open
spent29.571s selecting provider metadata; subsequent TV first TS arrived5.934s.
No first-frame/physical-client claim follows from these server measurements.
The read-only deployment preflight failed before changing anything because the
adapter used data/jellyfin.db; the established host path is data/data/jellyfin.db.
The adapter and fixture now use that exact path; real preflight must repeat.

The next application change stops a cached provider lookup after the selected
channel's complete received block, retaining only observed positive metadata;
misses reload and current membership/DNS/credentials checks remain mandatory.
It no longer waits for the unrelated playlist tail. Finite delivery keeps small
initial probing, then uses the existing4MiB window ceiling after successful
probe, adapting toward four seconds rather than one second of operation time.
Both entitlement checks per window remain. Larger buffered files, credential
caches and media format/quality changes are not introduced. New tests exercise
an unread delayed playlist tail, partial-cache misses and conflicting target
routes in received metadata. Fresh build/integrated/real timing gates are
required; these changes have not been installed or proven faster yet.

## r408 diagnosis and next measured correction

r408/run46303961084 completed with production unchanged. The finite native
FFmpeg command really used analyzeduration200M/probesize1G although the lease
had already passed a typed probe. One4K copied segment was18,508,412 bytes and
spanned6.48s of video; the declared playlist segment was3s. The diagnostic's
format duration0 means unavailable, not an actual zero-duration segment.
Provider file network reads totalled38,688,390 bytes/29.904s; first-byte/header
responses were typically0.23–0.39s. TV provider-list headers took22.537s before
its first body byte; the selected target was seen22.603s. Earlier stopping of
playlist parsing cannot remove that provider-side preparation delay.

The following delta restores the original finite pacing and complete bounded
positive locator cache (the125b experiments were not faster). Already-probed
native sources explicitly limit the encoder's second analysis to1000ms; codecs,
resolution, frame rate and source bytes remain unchanged. The native guide can
opt into background preparation via prepare_live=true (default false for other
callers). After a successful authorized EPG read, at most two coalesced metadata
jobs reauthorize the actual channel for general/TV DNS families in separate DB
scopes. They only prepare the existing RAM/signed route descriptors, never open
media or reserve a stream. The requesting family is prepared first; normal
playback continues to recheck current membership, DNS, credentials and expiry.
Failed optional preparation cannot fail the guide; completed tracking is bounded
128 and five minutes, and shutdown refuses queued/new work.

Focused backend tests, including admission/coalescing/failure retry/shutdown,
both-family fresh authorization and absence of media admission, pass locally.
Fresh compiled-plugin, full regression and actual source measurements remain
required. The125b full integrated gate46302566587 has now passed, but its startup
problem still disqualifies it as a final performance solution. No activation.
