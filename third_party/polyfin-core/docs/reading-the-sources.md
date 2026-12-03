# Reading the sources

For administrators: preparing playback, reading and keeping addon and remote storage files, and failing sources.

## Preparing playback in advance

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Prepare playback in advance** | **Settings › Playback** | On | Does the reads a first play waits for before the user presses Play. |

Playback then starts at once, not after a second or two. Polyfin prepares:

- **A title opened in an app:** it analyzes the version a play would read first, again if a later addon answer puts another first. The next one, up to 3, only when the one before fails, or has no analysis after 3 seconds.
- **A title an app asks for:** an app that shows a title without opening it, such as a browser extension, can ask for it to be prepared as if it were opened: a series as its Next Up episode. The listing of its versions counts as part of the preparation, within the limits below. The app can also name one of the user's devices, whose play then starts as below.
- **The play of the title a device opened last:** once that version is analyzed, when the device plays it repackaged or converted, FFmpeg starts, reads the first segment's bytes from the source and nothing past them, makes that segment, then ends; with **Start remote plays faster**, that segment is the first 2-second fast one. Otherwise the first segment's bytes are read (64 MiB at most). Pressing Play goes on from there instead of starting over, also while FFmpeg is still starting. A play over HLS from the start that finds none started for it, as when Play is pressed before the version's analysis ended, has FFmpeg start as `PlaybackInfo` answers, the same way, rather than at the app's first segment request: FFmpeg starts once. A play with another audio track, quality or start position starts its own, and stops it; a title with a resume point has only the bytes where it resumes read. A device that never played on Polyfin is taken to play as its user's last device of the same app and name, such as another Chrome in jellyfin-web.
- **Each prepared version:** its keyframe index and subtitle track positions, which HLS playback needs. Only what the analysis and the index read is fetched: the file's head and its index (see [How reads are served](#how-reads-are-served)).
- **The next episode:** with its versions and subtitles, once the episode playing has 9 minutes left, and its first segment's bytes within the user's budget below.
- **The next track:** as a song or audiobook starts, the next in the app's queue (else the album): its stream, and its analysis if the addon does not describe it.
- **Continue Watching and Next Up:** in the background, once the row is answered, the versions of each row's first 10 movies and episodes. Titles opened there list versions without a placeholder (see [Title pages](versions.md#title-pages)). The first version of each row's first 2 titles is analyzed, and the bytes of the segment its play starts at, where the user stopped, are read within the user's budget below, for instant resumes.
- **The other home rows:** in the background, once the row is answered, the stream lists of the first 3 titles of each row an app asks for: a library's latest titles, and the rows added under **Settings › Web player › Home rows**. For a series, it is the episode its Play starts with, as Next Up picks it. A title opened from them lists its versions at once rather than waiting for the addons, about 1.5 seconds with an addon that gathers others. Only the lists are asked: nothing is analyzed or read, and each addon keeps within the bounds below.

This costs a few source requests, even for titles never played: about 1 to 3 MiB a title opened. A play started for the title opened last costs more when Play does not come: its first segment's bytes, up to a second past where the next segment starts, about 12 MiB for a 1080p file cut every 10 seconds, or 3 MiB with **Start remote plays faster**, and, converted, the conversion of that segment.

| Limit | Value |
|---|---|
| Preparations at once | 2; others wait newest first, so the title opened last goes first |
| Preparations waiting | 4; beyond that, the oldest is skipped |
| Same title and user | Once per 10 minutes, unless it failed |
| Row titles listed at once | 2 over the server, apart from preparations, in the order rows asked |
| First segments read ahead for rows and next episodes | 32 MiB per user an hour; what the cache holds costs nothing, and a segment past the rest of the budget is not read |
| Plays started for a title opened | One per user and device: opening another title stops it, and what it made is removed 30 to 60 seconds after it started when Play did not come. Once Play came, the title opened again starts none for 30 seconds. It never starts while the server converts video, and counts toward **Video conversions at once** only once Play takes it over |

- A title waiting or being listed is not queued again. One whose versions are still kept (**Keep version lists for (minutes)**) asks nothing.
- All is background work: paced per addon, behind what users open, pausing after a rate refusal (see [How Polyfin paces addons](addons.md#how-polyfin-paces-addons)).
- Torrent versions are left out while no playback runs their torrent. Only a playback joins a swarm, and its first play analyzes it (see [How a torrent starts](torrents.md#how-a-torrent-starts)). Opening the page neither reads nor logs it.

The other home rows ask each stream addon within bounds of its own. Every user of a shared addon shares them; a user's own addon has its own.

| Bound per addon | Value |
|---|---|
| Titles of each row | The first 3 movies, episodes and series |
| Requests at once | 1 |
| Requests | 12 a minute and 120 an hour, the requests asked again after each answer included; past the hour's, the titles waiting are dropped until a row is asked again |
| Order | The first title of every row first, then the second, behind every other background request |
| Titles skipped | A list kept younger than **Keep version lists for (minutes)**, in memory or in the database, even after a restart; a title the addon failed for or had nothing for lately, or is asked for already |
| After a refusal for its rate | The titles waiting are dropped at once; none is asked until the pause of its server ends, as **System › Health** marks it **Too many requests** |

API details: [Preparing a title for apps](jellyfin-api.md#preparing-a-title-for-apps).

## The source cache

FFmpeg, ffprobe and relayed apps read files through the source cache, which keeps fetched blocks on disk for seeks. The files an HLS playlist names are the exception: they are fetched at each request (see [Streams that are HLS playlists](playback.md#streams-that-are-hls-playlists)).

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Disk space for files being read (GB)** | **Settings › Playback** | 10 GB | Cache size. A lower value applies at once. |
| **Folder for files being read** | **Settings › Playback** | The data folder's `cache` | Where blocks go, from the start after it is set (see [Folders for conversion, files being read and the cache](configuration.md#folders-for-conversion-files-being-read-and-the-cache)). |

| Files of | How Polyfin reads them |
|---|---|
| Addons, local folders | Through the cache |
| S3 buckets, rclone remotes | Straight from storage in blocks, over HTTP with ranges |
| SFTP folders | Straight from storage in blocks, over the folder's SSH connection |
| Folders in the container, SMB shares, WebDAV folders | By Polyfin at each request, through its loopback interface (see [network shares](network-shares.md#performance)) |

S3, SFTP and rclone files count against the same disk space, and the per-host limits apply to their storage.

### Connections per host

| Limit | Value |
|---|---|
| Per file | Up to 3 when the host serves each at its own pace: one for the current read, others for what follows |
| Per host, all files | 4 |
| Per host after `429` or `503` | 2, for 10 minutes |
| Per file after a slow-down (`429`, `503`), a refused connection, or no gain from several | 1, for an hour |

Playback reads never wait: repackaging or relay of the version playing, seeks, the chosen version's analysis and first segment, and subtitles read through a file's index.

Background reads wait for a free connection and yield theirs to playback: read-ahead for opened titles, keyframe indexes during analysis, versions analyzed beside the first, scrubbing images, and a file's 2nd and 3rd connections (not opened while the host has none free).

### How reads are served

- Each FFmpeg or app request is served on its own, newest first. A seek is not slowed by the request FFmpeg leaves; an ended request stops what it waited for.
- Only a stream asks its host for the rest of the file: FFmpeg's, a relayed app's, and the analysis of the version a play tries first. Every other read asks for the bytes it needs and no more: an analysis ahead of a play or a keyframe index 1 MiB at first, twice as much each time it reads on in order, up to 16 MiB; a first segment to its end. A host sends what a request asks even once Polyfin stops reading it.
- Read-ahead grows as playback goes on, up to 256 MiB (at most an eighth of the cache).
- While FFmpeg waits for the app, the connection stays open 30 seconds instead of reopening per segment.
- Torrent files are read ahead only during playback. When the last ends, connections close at once, except those serving a waiting read, so a stop leaves the swarm (see [Torrents](torrents.md#only-while-playing)).
- When a stream redirects, as addon resolvers do, Polyfin reads from the final address: connections skip the resolver, and the file cannot change mid-play.
- Apps still get the addon's address. A dead final address sends Polyfin back to the addon's, then to a renewed link.
- An analysis asks for a file 1 MiB at a time, from its head and wherever ffprobe seeks, such as an MP4 index at the end: Polyfin fetches about what ffprobe reads, rather than what fills a connection's buffers. Playlists and manifests are read as each segment asks.
- Polyfin reads 4 keyframe indexes of Matroska and MP4 files at once at most, 2 from one host: a large index takes tens of MiB of memory while read. A play whose index is not read yet waits for its turn; indexes read before, kept in the database, never wait.
- Once the keyframe index is known, Polyfin reads the first segment's bytes (64 MiB at most) before the app asks, for the version `PlaybackInfo` chose. With [Prepare playback in advance](#preparing-playback-in-advance) on, it also reads them for the title a device opened last, and for the first titles of Continue Watching and Next Up and the next episode, within the user's budget.
- For a resume, it reads the file's head, which FFmpeg probes, and the resume segment. A Matroska index is read during analysis.
- Relayed files use the same cache: earlier reads cost no request; seeks fetch only what is missing.
- Before direct play, Polyfin checks the source answers, unless it answered Polyfin at that address within 2 minutes, as after an analysis.

### Keeping the files read across restarts

A title played again, or resumed after a restart or update, reads its kept parts from disk without asking its source.

**Disk space and retention**, under **Settings › Playback**, picks a preset for the fields below, including **Disk space for files being read (GB)**. Changing one makes it **Custom**. Its help shows the free space on the disk of the folder for files being read.

| Preset | Disk space | Kept for | Extra days for each play again | Next episodes preloaded |
|---|---|---|---|---|
| **Off** | 2 GB | Emptied at each start | 0 | Opening and end |
| **Small** (the default) | 10 GB | 3 days | 1 | Opening and end |
| **Everyday** | 50 GB | 14 days | 3 | Opening and end |
| **Large** | 250 GB | 60 days | 7 | Whole files |

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Keep parts read for (days)** | **Settings › Playback** | 3 (0 to 365) | Days a part is kept after its last read, restarts included. 0 empties the cache at each start. |
| **Extra days for each play again** | **Settings › Playback** | 1 (0 to 30) | Added for each play of a title after the first. |

- **Kept:** addon, S3, SFTP and rclone files, by version, whatever link the addon gives next.
- **Not kept:** torrent files, whose pieces are removed on stop by design (see [Torrents](torrents.md)), and files of unknown size, such as live video.
- **Changed links:** a file at the same link reads from disk at once after a restart. For a new link, Polyfin asks the size once: the same size reuses the parts; another size is another file, whose parts are removed (`A source's link now names a file of another size: the blocks kept of it were removed`, at Info). An answer that agrees with neither the parts kept nor the size the addon announced, nor the analysis, is refused instead, and the parts stay (see [Hosts answering an error file](#hosts-answering-an-error-file)).
- **Plays again:** a playback 6 hours or more after the last counts. Each, 8 at most, adds the extra days.
- **Removal order:** titles played once go before titles played again, whether the disk is full or days run out. When full, the oldest-read parts go first, extra days counted; parts read in the last 30 seconds stay. Expired parts go at start and hourly.
- **Crashes:** each file's record of parts is saved 30 seconds after a change, and at stop once parts reach disk. After a crash, the last 30 seconds of reads are fetched again; an unclaimed part is never served.
- **Emptying:** the task "Empty the cache of files being read", under **System › Schedule**, removes every kept part at once, but those of the files being read and those read in the last 30 seconds. The pieces of the torrents playing stay. It runs by hand, or when its triggers say: none by default, and 6 hours apart at least (see [Triggers](administration.md#triggers)). It is rarely needed: the disk space and the days above already bound the cache, and what is played again afterwards is downloaded again. The log tells the bytes it freed (`The cache of files being read was emptied`, at Info).
- **Deleted by hand:** a file's folder deleted from `sources` while Polyfin runs, as to free space, is noticed at its next save or read, and logged once (`A cached source's folder was removed: its blocks are fetched again`, at Warn). Its parts are fetched again as they are read. A record that cannot be saved for another reason is logged once (`A cached source's state could not be saved`, at Warn), tried again twice 30 seconds apart, then once the file is read again.
- **Health:** **System › Health › Source cache** shows space used, retention, files open and kept, and **Read from the disk**: the share of bytes FFmpeg, ffprobe and apps read since start that were read before or kept from before. Fetched bytes count as not from disk on first read, even if read ahead or preloaded, so a first play shows close to 0%.

API details: [Source cache in the admin API](jellyfin-api.md#source-cache-in-the-admin-api).

### Preloading the next episodes

Preloading reads ahead each user's next episodes, so they start from disk, even after a restart.

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Preload the next episodes** | **Settings › Playback** | Off | Turns preloading on. |
| **Episodes per series** | **Settings › Playback** | 1 (3 at most) | Episodes per series, from the one Next Up offers. |
| **Preload whole files** | **Settings › Playback** | Off (on with **Large**) | Whole files instead of opening and end. |
| **Speed limit (Mbit/s)** | **Settings › Playback** | 20 | Average speed. |
| **Free space to keep (GB)** | **Settings › Playback** | 20 | Runs only while the disk of the folder for files being read keeps this free. |

- **When:** every 15 minutes, from 2 minutes after start, while nothing plays in **Home › Now playing**.
- **Whose:** the first 5 Next Up series, latest first, of users who played or started an episode in 14 days.
- **Which version:** the one Play would pick, under the user's parental control, hidden titles, [version order](versions.md#version-order) and quality group. Never a torrent, or a version that failed lately.
- **Addons asked:** only for an episode whose versions are not known, or whose version known cannot be read, its link having expired. Otherwise a pass picks from the versions known, an expired list's too, as Play does, so passes do not ask the addons for the same episodes again every 15 minutes.
- **Addons with nothing for it:** an addon that answered the episode with nothing to play, notices alone included, such as the summary of an addon that gathers other addons whose filters left every stream out, is not asked again for an hour, then 2, 4, 8 and 16 hours after each further such answer, 24 hours at most: 5 times the first day at most, then once a day. Notices alone keep no list, so every pass asked again before. Opening or playing the episode starts the waits again (see [Title pages](versions.md#title-pages)).
- **How much:** the first 128 MiB and last 4 MiB (where many files keep their index), or the whole file. Per pass, at most a quarter of **Disk space for files being read (GB)**, so played parts stay.
- **Subtitle tracks:** while preloading is on, its speed limit and free space to keep also bound the subtitle tracks read into the cache for hosts that answer one range at a time; with it off, their defaults do (see [Tracks read into the source cache](subtitles.md#tracks-read-into-the-source-cache)).

A starting playback stops it within 8 MiB. Its reads are background reads, and are kept like any part, so repeating asks nothing.

**Compared with Jellyfin**

- Polyfin keeps and preloads addon and remote storage files, which a restart would otherwise download again. Jellyfin reads files in place, with no source cache (see [Configuration](configuration.md#folders-for-conversion-files-being-read-and-the-cache)).

### Sources that fail

| Case | What Polyfin does |
|---|---|
| No headers within 15 seconds | Fails. A link that never answered since it was opened, as at its first request, is slow, not broken: the version is skipped for a minute, not 15, as some hosts answer only once a remote service prepared the file, half a minute to a minute and a half after that first request. With **Maximum time to analyze a version** at 15 seconds or less, the analysis runs out first, and counts the same. Within the minute, plays leave the version out, and an analysis of it fails at once without asking the host; after it, the host is asked again. A stream request naming a version analyzed before is not held by that minute: when it would send the app to the source, the check before (10 seconds) asks the host each time, and no headers within it count the same; a host it cannot connect to at all is skipped 15 minutes. A host that answered the file, then sends no headers for it, as after a stall during a play, is skipped 15 minutes too. The log's `A version could not be analyzed`, and the version's try in the title's last plays on **Content › Versions**, say `no headers in time`. |
| Nothing sent for 10 seconds | Reopens; a host silent a few more seconds fails, so waiting segments error in seconds, not two minutes. |
| Slow-down (`429`, `503`), at open or mid-file | Retries up to 4 times, after `Retry-After` (5 seconds at most), else 0.5, 1, then 2 seconds. Reads wait. Then reads fail, and the file is retried 5 seconds later. |
| Wrong-size answer (error page, link to another file, `416` with another size) | Asks once more, renewing the link if the file was known, then fails. Its bytes are never served. An error file a host answers for every link is told apart (see [Hosts answering an error file](#hosts-answering-an-error-file)). |
| Range answered with the whole file (`200`) | Treats ranges as ignored; reads from the start to the part asked. |
| Same, from a host that served a range before | Asks again up to 3 times (4 requests in all), 0.5, 1, then 2 seconds apart: such hosts do this now and then, and reading through would hold a seek for minutes. |
| Announced size off by over 1%, once the addon's sizes proved right | Another file: fails at once. Within 1%, the real size is used. Addons wrong more often than right are not checked, nor are streams whose file name is a release's rather than a video's (no video extension, such as `.mkv` or `.mp4`): their size may be the whole release's, recovery files included, so their answer is taken and never counts against the addon. |
| Source fails during analysis or playback | Skips the version for 15 minutes, or a minute for a link that never answered and sent no headers in time, or that answered an error file and was refused for it (see [Hosts answering an error file](#hosts-answering-an-error-file)); analysis stops at once and the next version is tried within seconds. |
| Answers but not with video | Fails analysis the same way. An empty answer fails at once. |
| A short clip in place of the title, such as the video a provider answers for a release it does not hold or failed to fetch | Fails analysis the same way, and the next version is tried: the clip never plays. A clip is under a tenth of the title's runtime, or under 2 minutes from a file of 50 MB at most and under a tenth of the size the addon announced, which tells it when the runtime is unknown. The clip is not kept: tried again, the version asks its host anew, which may answer the file by then. The log says `the source is a short clip, not the title`. |
| Slow-down during analysis, keyframe index, playback or direct-play check, or an analysis timing out on it | Never skips; retried next play. |
| Keyframe index not served | Retried at the next play. |
| Link renewal fails | Not the file's failure. |

- The log tells what the source answered, never its address.
- A torrent that did not start in time stays listed; only plays that pick no version skip it (see [When torrents do not start](torrents.md#when-torrents-do-not-start)).

`A version could not be analyzed` logs the status, header type and size, and what the first bytes are: a web page, JSON, XML, text, a playlist, a playlist not starting with `#EXTM3U`, or an empty body. Example: `not a playable video: the source answered a web page (HTTP 200, text/html, 2.1 kB)`. With an error status: `source unavailable: HTTP 403, a web page (text/html, 2.1 kB)`. Neither shows the address or bytes.

A page or error usually means the site wants a header the addon does not declare (`proxyHeaders`), such as a player's user agent. Without one, Polyfin sends `Polyfin/<version>`.

API details: [First segment reads for apps](jellyfin-api.md#first-segment-reads-for-apps).

### Hosts answering an error file

A host whose service is down may answer every link with the same short video, an error file, in place of the files asked. A host in front of several services may answer one for some links only, a service down or a file not ready yet, while it serves the others. Polyfin tells it apart from a link that names another file.

- **Found:** one host answers the same size, 50 MB at most, for different files, each more than ten times that size, as their analysis, addon or kept parts tell. From two such files, that size is the host's error file: it is refused at once, whatever the addon's sizes are worth. A real episode is never that small: versions that all answer the same episode under a pack's announced size are no error file.
- **Told:** from three files within 10 minutes, `A host answers an error file instead of the files asked` is logged at Warn, **System › Health** names the host, never the link, and since when, and **Content › Versions** shows it on the versions from that host (see [Host answering an error file](health.md#host-answering-an-error-file)). A host asked nothing for 6 hours is no longer told: nothing tells whether it recovered.
- **Analyzed files:** a version analyzed before reads its file with the size its analysis found, when its addon announced a size within 1% of it. An answer more than 1% off is refused at its first byte, before the host is found answering an error file.
- **Refused versions:** only the answers of that size are refused: a link of the host that answers its own file plays. A version refused for an error file, or for an answer of 50 MB at most under a tenth of its size before the host is found answering one, is skipped for a minute, not 15. It is then asked at its next play, preparation or preload, and plays if its host answers its file by then, as once a file is ready; otherwise it is refused at its first byte again. An error file taken for the file, before its addon's sizes proved right or for a stream named after its release, fails as a short clip instead: that version is skipped 15 minutes, unless its host answers another file meanwhile, and its host is asked anew after them. Each link's error answer counts once against its addon, however often it is asked.
- **What stays:** an error file never removes the parts kept of a file, and once found, a host's error file no longer counts against the sizes its addon announces.
- **Recovery:** as soon as the host answers a file of its own size, the problem goes, and the versions refused meanwhile are tried again at once, not after their minute (`A host answers its files again`, at Info). A file that took the error file for its own, before the host was found answering one, is read anew, and so is one whose analysis found a short clip in place of the title.
- **Analysis of another file:** an analysis the addon's size does not side with, such as one made of an error page, never refuses the file: the file is read as before, and the analysis's size is corrected from it.

### Carrying a play on

A source failing for good mid-play, past the retries above, need not end it.

#### Mirrors

The cache reads on from the version's next mirror, the same file another addon lists (see [Which streams become versions](versions.md#which-streams-become-versions), step 5), from the byte where it stopped.

- Blocks already read stay. A wrong-size answer is no mirror and fails in turn.
- Relayed apps and HLS plays go on without error. The log says `A source failed: reading on from another copy of the file`, at Info.
- The version is marked failed only when its last mirror fails.
- A relayed file with mirrors always goes through the cache, which alone can switch.

#### Another version over HLS

When a version and its mirrors fail, a repackaged or converted HLS play continues from the next version, at the segment the app awaits.

- **Order:** later versions as the user is offered them ([version order](versions.md#version-order) and quality group included), then earlier ones.
- **Playlist:** segments keep numbers and times, with one `#EXT-X-DISCONTINUITY` before the new version's first segment.
- **Video:** converted to the codec, size and frame rate the app received.
- **Audio:** the first track in the same language, copied when alike, else converted to the codec, channels and sample rate the app received.
- **Timing:** shifted by the speech offset when both versions' speech is known (see [Subtitles](subtitles.md)).
- **Signs:** the log says `A play went on from another version: its source failed`; Home's playback **Details** show **Switched version**.

In fragmented MP4 segments, the app keeps its first initialization segment and never reloads the playlist:

- The new video uses that segment's timescale and track order.
- If the first video was copied, it is H.264 High, Main or Baseline at the same size and frame rate. The conversion repeats parameter sets before each keyframe, replacing the copy's in the decoder.
- Converted audio is AAC-LC only, the encoder's sole profile.

#### Limits of the switch

| Limit | Value |
|---|---|
| Search for another version | 40 seconds at most; app requests wait |
| App requests waiting over 20 seconds | Told the server is busy; apps ask again |
| Switches per play | 3 |
| Video conversion | Counts toward [Video conversions at once](transcoding.md#video-conversions-at-once); at the cap, no switch |

Versions skipped:

- torrents, whose swarm starts slower than players wait;
- versions that failed lately;
- MPEG-TS, MPEG program streams, AVI and discs;
- versions over 1% longer or shorter, or of another frame shape (2%): another cut;
- versions whose tracks cannot be converted to the app's.

Plays that never switch, and end when the source fails: copied HDR or 10-bit video; fragmented MP4 with copied HEVC, or H.264 of another profile or odd size; MPEG-TS, MPEG program streams, AVI and discs; Live TV; and **Keep the converted video when the audio track changes** on.

At a switch, the first file's picture subtitles are not burned in, and its embedded text subtitles stop.

#### Plays that cannot be carried on

- Direct play: the app reads the provider's link itself and never asks Polyfin again.
- A relayed file without mirrors.

**Compared with Jellyfin**

- Polyfin carries a play on through mirrors and other versions; in Jellyfin a failed source ends it. Apps need no change: they keep requesting the same session's segments.
- Polyfin keeps VOD media playlists, never reloaded, like Jellyfin ([DynamicHlsPlaylistGenerator.cs, line 58](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.MediaEncoding.Hls/Playlist/DynamicHlsPlaylistGenerator.cs#L58)). An `EVENT` playlist, reloaded to find a new initialization segment, would make every play live in apps, with another start, duration and seeking.
