# Native Jellyfin presentation — work in progress, 29 November 2026

## Bloqueio atual — Stop nativo Live TV, 30/11/2026

Integrado46463665264 terminou REPROVADO: nove gates passaram (incluindo
finite/progressive com as seis famílias), mas native-presentation-live recebeu
500/native_response no Stop do segundo titular. Não instalar5bf/acf ainda.
Não atribuir a falha ao cursor finito sem prova: o ramo live não o usa.
O teste agora recolhe apenas classes/métodos de exceção, sem mensagens/URLs,
e repete Stop nas duas contas seis vezes com a MESMA DLL ordinária pinada.
Os gates reais de reprodução/catálogo/preflight/rollback continuam válidos,
mas não substituem o integrado completo. r485 confirmou611 filmes/32.074s,
611 IDs/10 páginas estáveis, quatro rollback rounds e preflight real aprovado.
r487 inventariou128 categorias/7859 canais,180 categorias VOD e116 séries;
listagens globais VOD/séries excedem os limites existentes ou são indisponíveis:
a produção deve percorrer categorias, como já faz; não aumentar8MiB/20000.
Produção preservada, apresentação nativa continua desligada.

## Estado atual da retoma — 30/11/2026: transporte original normal validado

Aplicação exata `5bf51b0ef1491d76053804ad4f691b17947d85de`, DLL ordinária
`acf45f951baba747f3f26fbddcabe7f48097cbf8e6898a1ee315b607f126cfbb`.
Backend completo (73 ficheiros) SHA256
`0ef24d225ce66dbc3afbce796b4b03ec9235c2fefbbb1eab86c2aaaf31bb7506`.
Passaram build46463665979, backend46463665146, ponte46463666063,
vistas46463665275 e ciclo exato46464303105 (live/finite/progressive,
Stop pendente, watchdogs, duas contas). Integrado46463665264 ainda em curso
na escrita deste apontamento; verificar conclusão antes da instalação.

O backend normal mantém uma resposta HTTP finita validada, limitada a32MiB,
e consome-a nas janelas existentes de até4MiB; não volta a pedir a mesma
resposta para cada janela sequencial. Mantém as duas verificações atuais de
acesso por janela, pin DNS/TLS/redirect, validador de representação e limites.
Fecha resposta em Stop, revogação, erro, EOF, seek ou20s. Nenhuma alteração
nos bytes, codecs, resolução ou qualidade de origem.383 testes locais passaram.

Prova REAL com pacote normal, sem substituir a fábrica do cursor no ensaio:
r483/run46465014366/evidência
`6566ef7ac007fb0afee203fc3873ec252bff7f9ecd67490cd16f0e4d1c42358a`.
Episódio oficial Web desktop/mobile1280×720, imagem+áudio, primeiro fotograma
9.566s/12.852s (antes28.015s); Start/Progress/Stop204, erros de página0.
Filme original HEVC Main10 SDR3840×2160/AAC: HLS copy/copy com descodificação
A/V17.759s (antes31.540s). Transferência nativa DirectPlay8MiB206 em2.048s,
32.766Mb/s, bytes originais/cabeçalho Matroska/seek igual; anónimo e dispositivo
adulterado recusados. Esta transferência é prova de protocolo, não fotograma
num aparelho físico. Todos4 cursores fecharam sem bytes pendentes, sessões/
cache0, encoders órfãos0, DB/processos/ficheiros de ensaio removidos; produção,
socket e namespace preservados. Cartazes/informações/guia20 programas presentes
na amostra; não confundir com catálogo integral.

Limite independente de hardware: r479/run46458995089 isolou uma amostra HEVC4K
em RAM, sem rede: conversão H264 full4K veryfast0.284×/ultrafast0.549×.
Não prometer este filme4K em tempo real num cliente sem HEVC, nem reduzir
qualidade silenciosamente. O cursor melhora transporte e reprodução original;
não resolve capacidade de CPU para conversão. Os ensaios r475 também reprovaram
conversão sustentada; r481 foi protótipo, r483 confirma o backend normal.

Produção permanece backend38e8cd6/pluginb24fbfe; apresentação nativa desligada.
Ainda sem instalação. Próximos gates: catálogo real/continuação e preparação
exata da migração, preflight somente leitura e rollback com reservas preservadas.
Adaptador repinado para5bf/acf e deve ativar também o transporte original
NativeProgressivePlayback; REVIEWED_GATE_DIGEST continua vazio.10 testes do
adaptador passaram; a aplicação/DLL testada não mudou. Nenhum aparelho físico
certificado. PINK/backups/cofre preservados. Prova estruturada em
`docs/NATIVE_ACCEPTANCE_CURSOR_20261130.json`. Secções seguintes são históricas.


## Retoma verificada — 30/11/2026, após fecho do chat Work

Aplicação exata `59d28172e5639ac6f58bf4aa4894d313ad29aec3`; DLL SHA256
`3a8bb5ce7b65da29f2deee6690a010c7c2be03a4530e0763cb024fe9f34ebe2c`.
Build `46387058724`, integrado completo `46387058674` e vistas nativas
`46387058646` passaram. O ciclo anterior falhado `46387058676` usava a DLL
antiga 47a; não certificava a correção. Pins corrigidos em `5d8dca6`;
`46409591002` passou live, finite e progressive, incluindo Stop com pedido HLS
pendente e watchdogs nativos. `58d2a4c` acrescenta comparação de fontes da
aplicação/backend antes de aceitar uma DLL pinada; 47a é rejeitada e 59d aceite.

Prova REAL oficial Web: r465 / run `46409932051`, evidência
`1085d39c385de3f5ebbeca17bcd73b45985ee735b696e4343d023bff4b168b8a`.
Filme desktop/mobile 3840×2160, TV desktop/mobile 1280×720: fotogramas
apresentados e áudio descodificado, HLS nativo 200, Start/Progress/Stop 204,
zero erros de página, sessões/cache zero, zero encoders órfãos. Isolamento,
limpeza de DB/processos/ficheiros e PIDs/socket/mount de produção preservados.
Harness corrigido para URLs nativas sem distinção de maiúsculas/GUID e quatro
casos esperados; não alterou o leitor nem a seleção de fontes da aplicação.

Rapidez continua REPROVADA: filme 37.123s/31.045s; TV 9.594s/8.624s para
primeiro fotograma, não são medições de aparelhos físicos. r466 registou
revisão funcional com alterações ainda necessárias; equipa Ruflo revision94.
r467 solicita apenas diagnóstico de fases no Episode e Movie Web desktop,
mesma DLL/backend, durações agregadas sem segredos; resultado ainda pendente.

Produção continua backend38e8cd6/pluginb24fbfe, NativePresentation desligado.
Não houve ativação. Continuam pendentes rapidez, catálogo integral, aparelhos
físicos e repin/ensaio final de ativação/rollback. PINK/backups/cofre preservados.
As secções antigas abaixo são histórico e não substituem esta retoma.


The user authorized replacing the test-channel presentation with the official
Jellyfin movie/show libraries and Live TV experience. No new APK/player/theme.
The installed runtime remains backend 38e8cd6 and plugin b24fbfe; the new feature
defaults to false and has NOT been activated in production.

## Official Web episode passed; active HLS Stop correction pending

47a993c/13b47672 passed actual official Episode on desktop/mobile with NORMAL
headers/proxy: r461/run46382951100/evidence
`a9f6a91cbca3467a1b17f26c4a5702d04e24c7811c97ebb68e6f73f855facac8`.
Presented1280x720 frames, decoded audio, native206, Start/Progress/Stop204, page
errors0, backend/cache0, own DB/process/files cleanup and production preserved.
The old first_frame_seconds field actually held performance.now milliseconds;
normalized first-frame values24.3853s/23.7934s remain slow. New harness corrects
units; no unsupported claim of a completed latency gate.
Exact47 pinned lifecycle46383096533 passed all3 modes, including browser content
encodings, owned queue positives/foreign negatives and both native80s watchdogs.

r463/run46384516206/evidence
`ac613204ba66bbfb448f1b2aff81202c8e53cde754bacf68f4e9da3f70259a72`
showed actual official Movie3840x2160/audio with required libx264, first frame
37.026s; Start/Progress204 but Stop404 while HLS requests remained pending.
The probe reaped1 orphan encoder before full cleanup; this is NOT accepted Stop
behavior. Mobile Movie and TV were not reached. The harness also needs canonical
case/GUID normalization for owned HLS URLs, not an application selector change.

Correction in source: give all owned HLS requests the same per-binding Stop
cancellation/drain mechanism already used for progressive requests; close that
binding to new media/reports, await at most8s, revalidate exact native source/job,
then retain existing native Stop and private lease retirement. Never cancel a
foreign binding. Restore browser encoding around the rewritten live playlist
buffer as with PlaybackInfo. New generated-source regression stops with a cached
segment response deliberately held under Unix-socket backpressure; live playlist
reads negotiate browser compression. Not yet compiled/accepted or installed.

## Actual official-client compatibility correction — pending exact validation

r459/run46381048432/evidence
`aef9f7a8a75b690522b69d253a7696a17d1c906dff889cdaa056e69a7b5c26be`
is a causal diagnostic, NOT final acceptance. Same bca/f7a app, actual official
Web and native source; removing Accept-Encoding only at the PRIVATE TEST PROXY's
PlaybackInfo route changed404 to200 and delivered original MP4 through native206.
The real HTML video reached readyState4,1280x720,64.272s,1535978 audio decoded bytes
and8628101 video decoded bytes. Thus browser compression was breaking buffered
JSON projection. The frame callback observer missed the replaced video element,
and native Start with the official NowPlayingQueue was refused404. No final UI
or lifecycle acceptance; cleanup and production preservation passed.

Correction now in source: suppress/restore request Accept-Encoding only while
the guarded PlaybackInfo JSON is buffered/projected; other routes unchanged.
Native tests advertise browser gzip/deflate/br. Accept bounded official QueueItem
reports (Id/PlaylistItemId), validating each distinct ID as a visible playable
managed item in the authenticated owner's active channel sources. No embedded
Item, arbitrary field, foreign/unknown/folder ID or source URL is authorized.
Queue maximum1000, report body262144B; top item/device/play-session binding and
fresh entitlement checks stay mandatory. Parser and two-owner negative/positive
report tests added. Needs compilation, exact-DLL regression and real browser
WITHOUT the diagnostic proxy header change. Both feature defaults stay OFF.

## Verificação concreta mais recente — 30/11/2026

Código de aplicação6734f5f/DLL11688c9bb4254314f4798cd89bcc41de1935fb9c9d01413158397b370a78c3ca.
HEAD06a1dae acrescenta testes/documentação; fontes de plugin/backend iguais.
O integrado completo46342201267 e o integrado com os testes novos46344831045
passaram. Ciclo da DLL exata46344831030 passou TV, HLS finito e DirectPlay:
Range original, duas contas, seletores adulterados, Stop/replay, DNS geral/TV,
revogação e recuperação real de negociação sem uso80.175s/abandono81.234s.
O último teste exige marcadores do watchdog nativo, não apenas contagem da cache.
A consulta de episódios usada pelo cliente oficial (IsMissing=false, campos
Chapters/MediaSources/Trickplay) também passou. Isto é prova sintética.

No ensaio REAL oficial Web r451/run46344773709, o episódio aparece na fila e
o botão Reproduzir está ativo/desimpedido; o pedido PlaybackInfo recebe404.
Não houve HTML video nem imagem confirmada. Portanto a reprodução na aplicação
oficial ainda está REPROVADA, apesar do integrado verde. r453 recolhe apenas
forma/consistência do pedido e enum do guard, sem imprimir valores privados,
para corrigir a incompatibilidade exata. Não enfraquecer isolamento para passar.

Produção continua backend38e8cd6/pluginb24fbfe, NativePresentation não ativado,
NativeProgressivePlayback=false por defeito; PINK/backups/cofre preservados.
Arranque finito lento, catálogo integral, aparelhos físicos e repin/rollback da
versão final continuam pendentes. Não instalar esta candidata sem estes gates.
Ver docs/NATIVE_PROGRESSIVE_ACCEPTANCE_20261130.json para provas e limites.

## Latest verified state — real startup remains a release blocker

6734f5f/11688c real official Web r443/run46342873300/evidence
`cc1e2514123977e5c923eb0e719b7564bf98932cb8f8ee7bd98ab560abbfa028`
reached desktop native Play but timed out without HTML frame proof. This is a
FAILED acceptance, although the Ferrari transport succeeded. Isolated DB,
processes/files and production PIDs/socket/mount were preserved. r444 requested
changes; r445 adds safe player/status diagnostics without changing app code.
Build46342201271 and native views46342201298 passed. No installation.
A new source-tree synthetic opt-in gate now checks exact original native HTTP
Range bytes, anonymous/foreign/invalid access, selector tampering/duplicates,
POST rejection, foreign Stop isolation, own Stop, replay and lease/cache cleanup
for both owners and the existing six client families. Pending CI, not a PASS.

2195faf/8bd550 prototype actual-source r441/run46341071937/evidence
`649fc5f6fa63051fa0e69974319c2818559bf4ad095b67b19813c5d35f1bb033`
passed original-byte DirectPlay Range/negative selectors/A-V decode/Stop/cleanup.
Compatible HEVC4K Movie: first client-proxy bytes7.873s and first decoded video
frame8.534s, original3840x2160, no server encoder. Episode direct decode23.168s
still slow; incompatible H264-only4K request correctly retained native HLS and
required conversion26.426s. This is an isolated FFmpeg client measurement, not
physical display latency or final official-client certification. Feature OFF.

Official Web source inspection found a required compatibility delta before
client tests: playbackmanager uses Path for sole HTTP DirectPlay; its generic
static URL lacks PlaySessionId. Expose the server-owned authenticated API URL as
client Path, IsRemote=false (delivery is through Jellyfin), and only the native
profile-approved DirectPlay method for this negotiation. The internal provider
source remains remote and private; codec, resolution and original bytes are
unchanged. Public URI uses the current server origin/path-base, never provider
DNS; HLS fallback remains for incompatible profiles/new negotiations. Match
client's exact owner/item/device/session before serving. Test normal official
Web/TV selection plus Stop before enabling anything in production.


Verified candidate627f0f3/d0bec835: build46336701355, backend46336701420,
native views46336701453, private bridge46336701462 and full integrated
46336701390 passed. Actual-source r435/run46337044576 imported the selected
provider episode's own image; r439/run46338565973 private decryption and visual
inspection confirmed its thumbnail on desktop AND mobile, and readable guide.
Eight captures, no client errors/overflow,20/20 provider programme titles decoded.

Current actual media r437/run46337745584/evidence
`efa34d7a4e35873fc6895c0b3f9d4823e190a043c5dfb7e64ee52b3ba7e89f85`
passed Movie4Kcopy, required-H2644K conversion, Episode720pcopy and TV720pcopy,
real A/V decode, Stop/cache0/grants0 and production preservation. First TS
26.813/26.596/23.971/5.939s respectively. Finite MinSegments is ALREADY1,
SegmentLength3, native max_delay5000000; changing a missing minimum is not a fix.

New unmeasured prototype: NativeProgressivePlayback defaults FALSE and also
requires established trusted private-playback host opt-in. For a finite source
that Jellyfin itself marks DirectPlay after client-profile negotiation, expose
only its normal authenticated `/Videos/{item}/stream?Static=true` endpoint.
The provider URL stays in the private loopback lease. Bind exact owner/item/
device/session/source/container; refuse selector substitution and HLS requests
for a progressive binding. Retain fresh before/after backend window checks.
Limit overlapping requests to2, cancel this binding's requests on exact Stop,
and retain the existing unused/abandoned watchdog. Send X-Accel-Buffering:no.
Unsupported clients and disabled trials retain the existing HLS path. No new
player, APK, public provider URL, byte cache or changed server/core/drop-in.
This prototype still needs compilation, negative tests and isolated actual A/V,
Range, Stop, revocation and abandonment measurements; NEVER claim it installed.

Pinned official source review: jellyfin/jellyfin83d0d0e7f76e23e2e085c8ff67d28b772d35967d
VideosController.cs blob29a92cdb906792a095217728f783e016efc5739e,
MediaInfoHelper.cs and FileStreamResponseHelpers.cs. Native static remote proxy
forwards Range and original response type/status; native device-profile builder
sets SupportsDirectPlay only for its selected compatible method. Existing
HLS default, DNS/customer isolation, PINK/backups and production remain intact.


Current delta: implement actual episode thumbnails via the existing authenticated
artwork endpoint with optional numeric episode_id and owned series as asset_id.
The provider parent/category must match, then exactly one episode in that show's
bounded detail must match. Only its internally resolved image is fetched, with
the same DNS pinning/no redirects/image signatures/2MiB bounds. Client URLs are
still forbidden. Native episodes enter a separate bounded enrichment queue;
priority channel/show metadata, movies and episodes all progress within a
four-request pass.39 focused backend source-tree tests passed; new plugin and
actual-source image validation remain pending.

r431/run46335210265 confirmed the actual selected episode HAS info.movie_image;
it was not previously imported. Corrected bfee612 desktop/mobile Channels and
Guide captures were decrypted, integrity-checked and visually inspected:
programme text is now readable. Visual correction verified only in isolation.

r433/run46335631532/evidence
`b3c2a0590918b73c103ea8ec63ebddc5f3853eb78408dcf5673acaa2249507f5`
rejects the64KiB candidate450ba75: first TS Moviecopy27.157s/H26427.368s,
Episode31.219s; quality/decode/Stop/cleanup passed, speed did not. Restore512KiB
initial/minimum windows and original pacing in this delta. No speculative cache,
redirect reuse, smaller probe or64KiB tuning is promoted. Finite startup remains
a release blocker; current production and PINK/backups are preserved.


Next finite-window candidate (not yet built/measured): initial and minimum
validated windows64KiB rather than512KiB. The measured one-second adaptive
target and4MiB maximum remain; both fresh entitlement checks, framing, owner
grants, reader bounds and backpressure are unchanged. The finite harness now
checks slow reads can shrink below512KiB and never below64KiB. No speed claim.

Backend correction bfee612 passed full backend CI46333758261 and actual-source
run46334205844:20/20 provider EPG titles decoded, eight desktop/mobile official
Web assertions passed. Corrected encrypted captures await host visual inspection.
The episode's generic thumbnail is observed; supplier image presence has not yet
been verified, so do not attribute it to absent upstream data.

r429/run46334632936 continuation/pool experiment was rejected: Movie27.473s,
Episode28.372s despite reducing connections to3/2. Actual Episode7.34MB fetched,
4.19MB unique requested bytes and3.15MB overlap; zero strong ETags in either
source. No unverifiable byte cache or ineffective transport was promoted.


30 November visual correction: all eight private captures were decrypted and
inspected. The native layout, posters, real series/season navigation and channel
logos render, but programme names in Channels and Guide were Base64. Therefore
r419 is NOT final visual acceptance despite passing automatic assertions.
`backend/app/clients/catalog.py` now decodes bounded canonical UTF-8 Base64
EPG titles once, preserves plain text, strips markup and rejects control/oversize
values.31 focused source-tree tests passed. This correction still requires CI
and an actual-source guide rerun; it is not installed. The episode thumbnail is
a generic native placeholder; actual upstream image presence is not yet known.

r421/run46332627300 tested per-file pinned keepalive in isolation:26.019s Movie,
22.697s Episode, original dimensions/decoding/Stop and all cleanup preserved.
This does not resolve startup; no pool implementation was promoted. r423's
smaller typed-probe experiment did not reach media because its disposable native
catalogue stayed empty during the50-second wait; it proves no speed improvement.
Its encrypted capture readback passed SHA/MAC/decryption/ZIP checks. Production
services, source, PINK and backups remain unchanged.

Repository application candidate: `f1c53800f284f3f48d0f93234cf7f3ccdcdead01`;
ordinary DLL `ccc49fd1f2bad406f67036e72917454c9b8320681013b73748829f7d09ef420e`.
Repository HEAD32a31aa pins the same application in host tooling/workflows.
Production remains backend38e/pluginb24; NativePresentation is disabled.

Passed: build46305053499, backend46305053519, native UI46305053571,
private loopback46305053470, exact-DLL live/finite46305263080,
full integrated46305053480, read-only real host preflight, eight real A/V
quality/decode/Stop/cleanup cases, same native IDs across general/Tizen,
611 real movies in33.921s with stable pagination beyond256, and four exact
three-payload rollback rounds preserving newly reserved slots.

r410/run46305430319 evidence SHA256:
`aa70e0483f801329e6524f3408df435e3620e549a599b3b7711a860473fb0ba3`.
First TS arrived23.656–28.776s for finite media; prepared TV5.431–5.858s,
including Tizen5.589s. Both source families prepared metadata without opening
media streams. These are isolated first-byte measurements, not physical display
latencies. Actual4K HEVC10bit SDR source was copied when compatible; H264-only
requests required conversion without reducing3840x2160 dimensions.

The old larger-window/early-locator-tail experiment125b did not accelerate
finite playback and was reverted. Native analysis1000ms is now actually applied
but does not alone fix startup. r417/run46307909373 additionally tested the
trusted isolated FFmpeg probesize2097152: Movie34.987s and Episode24.014s,
so this host configuration is rejected and must not alter the production
server drop-in or the three-payload transaction.

r417 evidence SHA256:
`ae1fc3b5579c6c186711ca5110023a5d2b011a327b612595625d80af3a8d2736`.
Existing private Playwright/Chromium launched successfully; no browser was
installed. r419 runs real-source official Web desktop/mobile visual validation
with private credentials via stdin and encrypted screenshot readback. Programmatic checks passed all eight views, real season/episode navigation,
loaded artwork and20 provider programmes, without page errors or horizontal
overflow. Run46309184620/evidence
`af16e9f6d698764401ee907f90a9c1827277fe8d164a180b56a89e16193c8677`.
Encrypted captures223808bytes/SHA256
`b4a62862cfaf7da43d49448e63952cf35afc2318b1c4fa5785f2c525819a1bd6`
await private readback and visual inspection. Real finite startup, full-provider catalogue completeness and
physical official clients remain release blockers. Earlier sections below are
chronological; do not interpret older successful synthetic checks as deployment.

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
