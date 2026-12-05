# Playback

How a title plays in Jellyfin apps, how analysis picks a working version, chapters, and Watch together.

See also [Versions](versions.md), [Audio and subtitle tracks](audio-and-subtitle-tracks.md), [Reading the sources](reading-the-sources.md) and [Scrubbing thumbnails](scrubbing-thumbnails.md).

## How a title plays

Polyfin handles sign-in, accounts, browsing, metadata, source choice and playback state. Apps get Polyfin's stream URLs, signed for the user, never the addons' URLs:

```mermaid
flowchart TD
  A["App presses Play"] --> P["Polyfin picks<br>a version and<br>signs a URL"]
  P --> Q{"Can the app<br>play the file<br>as it is and<br>reach the source?"}
  Q -->|"yes"| D["Direct play:<br>the app reads<br>the source"]
  Q -->|"plays it, cannot<br>reach it, or may not<br>be sent to it"| R["Relay: Polyfin<br>reads the source<br>and passes it on"]
  Q -->|"cannot play it<br>as it is"| F["FFmpeg reads<br>through the<br>source cache"]
  F --> RP["Repackage:<br>tracks copied<br>into HLS"]
  F --> CV["Convert:<br>video or audio<br>re-encoded<br>into HLS"]
```

| Mode | When | What the server does |
|---|---|---|
| Direct play | The app plays the version as it is, and its user may be sent to the source (see [Who is sent to the source](#who-is-sent-to-the-source)) | Redirects to the provider's URL; the stream skips the server |
| Relay | The app cannot reach the source: request headers, local network address, torrent, or unfollowable redirect. Or its user may not be sent to it: an IPTV source, a server addon played by a user who is not an administrator, or any source when **Send apps to the source** is **No one** | Reads the stream and passes it on |
| Repackage or convert | The app cannot play the file as it is | FFmpeg reads through the source cache; Polyfin serves HLS. See [Transcoding](transcoding.md) |

The mode decides server bandwidth.

- **Opened in a browser:** a stream's address opened as a page in a browser, a link followed or an address typed, is relayed rather than redirected. Apps and the web player's video are redirected as before.
- **Relayed types:** a relayed stream keeps the type its source gives it only when that is a media type, such as `video/mp4` or `audio/aac`. Anything else is passed on as `application/octet-stream`.

API details: [Direct play and media source paths for apps](jellyfin-api.md#direct-play-and-media-source-paths-for-apps).

### Streams that are HLS playlists

An addon's stream may be an HLS playlist rather than one file. A finished playlist, which ends with `#EXT-X-ENDLIST`, plays as a file of its length. A video an addon lists among other titles whose playlist has no end plays live (see [Live videos](versions.md#live-videos)).

- **Every file through Polyfin:** ffprobe, FFmpeg and relayed apps get the playlist with each address it names replaced by Polyfin's: variant and rendition playlists, segments, keys (`EXT-X-KEY`) and initialization sections (`EXT-X-MAP`). Polyfin fetches each with the headers the addon declares (`proxyHeaders`), within the source's address rules. Relative addresses are read from the playlist's own.
- **Refused:** a playlist that names an address that is not HTTP is refused, and so is a line FFmpeg would read otherwise than Polyfin wrote it: an inline key (`data:`) that holds a quote or a backslash, or a tag of more than 4095 bytes cut within an address. The stream fails rather than being read past Polyfin.
- **Byte ranges:** a segment or a section named with `EXT-X-BYTERANGE` is fetched as that range.
- **Still finished:** the playlist keeps its tags, `#EXT-X-ENDLIST` included, so it keeps its duration and seeking.
- **Bounds:** a playlist names up to 50,000 addresses, its segments, keys, sections and other playlists together, and holds up to 32 MB once each is replaced by Polyfin's. A longer one is not relayed: the stream fails, and an app that asked for the playlist receives a `502`. A day of 4-second segments names 21,600 addresses.
- **Played as it is:** an app that plays HLS, such as jellyfin-web, gets the playlist. It is sent to the source when it can reach it itself, and relayed as above otherwise.
- **Over HLS:** Polyfin reads no keyframe index from a playlist. It is cut every few seconds, and its video is converted, as for addon MPEG-TS files (see [Version names](versions.md#version-names)).
- **Bitrate and size:** apps get the bitrate of the variant Polyfin plays, the first the master playlist lists: its `AVERAGE-BANDWIDTH` when given, else its `BANDWIDTH`. A playlist of one variant gets the bitrates ffprobe finds in its tracks, or its segments' bytes over its duration when `EXT-X-BYTERANGE` gives them all; otherwise its bitrate is unknown. The size is not sent: it is unknown. A conversion's bitrate then follows the source's, as for a file (see [Bitrate of converted video](conversion-quality.md#bitrate-of-converted-video)).
- **Not kept:** the files a playlist names are fetched at each request, outside the source cache. A seek fetches its segment again.
- **Media only:** a file a playlist names keeps the type its source gives it only when that is a media type: video, audio, a playlist, WebVTT subtitles or a picture. Anything else is passed on as `application/octet-stream`. A file that is a web page is not relayed: the app receives a `502`.

## Versions and analysis

A title's details list each addon stream as a version (see [Title pages](versions.md#title-pages)). On first play, Polyfin analyzes a version with ffprobe in a few seconds and keeps the result. Like a Jellyfin server, it then tells the app whether it can play the version as it is.

### Addon order of versions

Versions keep the addons' order: the server's sources as in **Content › Sources**, folders included, then the user's own addons. The [version order](versions.md#version-order) settings can reorder them, also by source, or hide some. Picking or playing a version never moves it.

### Skipped versions

When the app picked no version, Polyfin skips and leaves out of its list any version that cannot be read, does not play on the app, or needs HLS but has an unreadable keyframe index. The rest keep their order from the chosen one, for apps that let the user pick there.

### Analysis timing

Up to 3 versions are analyzed at once, taken in order. When a later one is ready, Polyfin waits 3 more seconds for earlier ones, then plays it. A silent source thus costs 3 seconds, not the whole analysis. Unfinished analyses continue in the background for the next play.

### What FFmpeg may open

ffprobe and FFmpeg read a stream at an address of Polyfin's own, on the server's loopback interface. Polyfin fetches the bytes with the headers the source needs, within the source's address rules, and tells them what they may open there:

- **Protocols:** HTTP to Polyfin's address, and for an HLS playlist its encrypted segments and inline keys. They open no file, no other port and no TLS connection of their own.
- **One file:** a file is read by the container its bytes tell, among those that hold one file or one stream. A file whose bytes are a DASH manifest, a list of files to join or a session description (SDP) is not read as one: its analysis fails with `not a playable video`.
- **Playlists and manifests:** FFmpeg's HLS and DASH readers are used only where Polyfin found a playlist or a manifest, and rewrote its addresses.
- **Other hosts:** Polyfin's address is also FFmpeg's HTTP proxy, and answers for itself alone. An address a playlist or a manifest would still name is refused there instead of being fetched. FFmpeg skips its proxy for the hosts the server's `no_proxy` environment variable names.
- **Picture subtitles burned in:** a PGS file or a VobSub pair is read with FFmpeg's PGS and VobSub readers alone, whatever its bytes: a file of another kind, such as a manifest or a playlist, fails the conversion. FFmpeg reads Polyfin's copy of it from the disk, or the file at Polyfin's address when it could not be copied, and a pair's `.sub` file not copied at Polyfin's address too.
- **Files on the server's disk**, those of local folders that scans read (videos, songs, their covers and frames) and recordings, are read by their path with the file protocol alone, and by the containers of one file, as above: a file whose bytes are a playlist or a list of files to join is not read as one, and the files it names are not read in its place.
- **Discs** are read by their path, with FFmpeg's own disc readers.

### Which version plays

The title's page plays the version the app sends. Most apps (the web player, Android TV, Swiftfin) send the title's identifier, which names the first version, so Polyfin chooses among all versions. Only a version picked in the version menu, under its own identifier, plays alone.

### Other app features

- Saved playback preferences (audio and subtitle languages, subtitle mode) pick the default tracks; otherwise the server's [default languages](audio-and-subtitle-tracks.md#default-audio-and-subtitle-languages) apply. See [Subtitles](subtitles.md).
- Apps that keep titles for offline viewing can download movies and episodes whose versions they were shown: the version's file under its name, sent to the source or relayed, or a smaller copy with [Converted downloads](transcoding.md#converted-downloads).
- Jellyfin apps' dashboards show active playback.
- Apps can control one another (play, pause, seek, messages) if the controlled app keeps Jellyfin's live connection (WebSocket) open.
- Skip intro, recap and credits buttons come from four community databases, the version's chapters and, for local folders' episodes, their audio (see [The four databases](skip-segments.md#the-four-databases)). The databases get only titles' IDs, episode numbers and runtimes.
- **Describe versions from RemuxDB** shows versions' tracks before play, from what the community database [RemuxDB](https://remuxdb.1632022.xyz) found in the same files. It gets only titles' IDs. See [Tracks from RemuxDB](versions.md#tracks-from-remuxdb).

**Compared with Jellyfin**

- Jellyfin 12.4 lists first the version an app opens, so jellyfin-web's menu reorders after a pick. Polyfin keeps the menu as it was.
- Jellyfin's PlaybackInfo lists unreadable and unplayable versions too.
- If the app names no audio track and none is flagged default, Polyfin checks the first track against the app's profile. An undecodable track is converted, and drops "(direct play)".
  - Jellyfin 12.4 checks no audio then, and plays the file as it is ([`StreamBuilder.cs`, lines 675 to 707](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Model/Dlna/StreamBuilder.cs#L675-L707) and [1362 to 1372](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Model/Dlna/StreamBuilder.cs#L1362-L1372)).
  - jellyfin-web never hits this on Jellyfin, which always lists tracks. An unanalyzed Polyfin version lists none, so jellyfin-web names no track, and browsers played AC-3, E-AC-3 or DTS silently. Channels too.
- Video without audio is logged at Info once per version as "A version has no audio track", with the number of tracks found.

API details: [Version picking in PlaybackInfo for apps](jellyfin-api.md#version-picking-in-playbackinfo-for-apps).

## Who is sent to the source

Direct play sends the app to the source's own address. That address can hold what the source was set up with: the key of an addon, or the name and password of an IPTV account. So by default Polyfin sends an app there only when its user owns the source, and relays the version to everyone else. A setting chooses who is sent:

| The version comes from | Owners only (default) | Everyone | No one |
|---|---|---|---|
| An IPTV source, the server's or a user's own | Never. Polyfin builds these addresses from the account: channels, movies, episodes and past programmes are relayed, for administrators too | Every user | Never |
| An addon of the server, or a `.strm` file of a local folder or network share | An administrator only. Other users get the version relayed | Every user | Never, administrators included |
| A user's own addon | That user | Every user | Never, that user included |

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Send apps to the source** | **Settings › Playback** | Owners only | **Owners only**, **Everyone** or **No one**, as the table above shows. A server where it was a switch keeps its choice: on became **Everyone**, off **Owners only**. |

- **Owners only:** the default. An addon's address is told only to the users who set it up, and an IPTV account's to no one.
- **Everyone:** sends every app to the source it can reach, whoever the user and whatever the source, IPTV included. It saves the server's bandwidth, but users who play from a source see its address, with any key, account name or password in it.
- **No one:** relays every play through the server, administrators' and addon owners' included. A provider account that may only be used from one address then sees only the server's, for every play: analysis, conversions and direct play alike. The cost is the server's bandwidth for every direct play, which no longer skips the server.
- **What relaying costs:** the stream passes through the server, which downloads it from the source and uploads it to the app. Each of those plays uses the server's bandwidth while it lasts (see [Bandwidth](administration.md#bandwidth)).
- **What plays the same:** a relayed file seeks and resumes as before, by byte ranges, read through the source cache once the version is analyzed (see [Reading the sources](reading-the-sources.md)). A relayed HLS stream has each address it names replaced by Polyfin's (see [Streams that are HLS playlists](#streams-that-are-hls-playlists)). A relayed MPEG-TS channel is read from the channel's one connection, shared by everyone who watches it (see [How a channel plays](live-tv.md#how-a-channel-plays)).
- **What may not play:** a source that answers the users' addresses and refuses the server's no longer plays for them. Choose **Everyone**, or use a source that answers the server.
- **Playlists:** a playlist's lines are addresses too. For a user who is not sent to the source, administrators included with **No one**, a version that is an HLS playlist is relayed only with its lines replaced: it cannot be downloaded, and is refused until its first analysis, which a play makes. A DASH manifest is not passed on as it is: it plays converted.
- **At each request:** the rule is read when the stream is asked for, not when its address is given. Changing the choice, or taking an administrator's rights away, applies to the addresses apps already hold.
- **Not concerned:** DLNA devices, Silo apps and guests of shared links always play through Polyfin, whatever the choice. Local files, network shares and torrents are never sent anywhere. A `.strm` file is the exception: it names a remote address, which counts as a server addon's link (see [.strm files](local-folders.md#strm-files)).
- **Players that refuse a change of protocol:** some players never follow a redirect from `http` to `https`: Findroid's, and those on Android's default HTTP stack or the JDK's (their requests' User-Agent starts with `Dalvik/` or `Java/`). When such a player reaches Polyfin over `http`, an `https` source is relayed to it even for a user who is sent to the source. Over `https`, and for every other player, the choice above applies.

API details: [Direct play redirects for apps](jellyfin-api.md#direct-play-redirects-for-apps).

## Chapters

Analysis also reads chapters, which apps show and let you skip through. Apps get the chapters of the version opened or played; an unplayed version has none yet.

- Chapters named intro, recap, preview or credits also give skip buttons (see [Segments of each version](skip-segments.md#segments-of-each-version)).
- Chapter images are off unless you turn them on (see [Scrubbing thumbnails and chapter images](scrubbing-thumbnails.md)).
- Chapters are always sent; they come with the first-play analysis, so never delay playback.

## Watching together

Watch together (SyncPlay in Jellyfin), the web player first, plays titles in step across devices and users. Each person joins from their own device: nobody can add someone else to a group, but the web player can invite them.

1. One person opens the SyncPlay menu, the people icon at the top of the web player, and chooses "Create a new group".
2. The others open the same menu on their own device and join that group, named after the person who created it.
3. Whoever then plays a title starts it for everyone. Pause, Play and seeking also act for the whole group.

**From a title's page:** "Watch together" in the ⋮ menu of a movie or an episode does the first step with that title.

- It creates a group, or uses the one the device is already in, and opens the title paused at its start.
- It then lists the people you can invite. Tick some and choose "Invite", or choose "Skip": a message then says how the others join, as it does when nobody can be invited. Once they are in, press Play: it starts for everyone at once.
- Choosing "Watch together" again while the group plays that title opens the list again.
- It shows to users whose **Watch together** access is Create and join (see [Watch together](user-limits.md#watch-together)), in a web player that offers SyncPlay.
- A message says why it can't start: SyncPlay turned off for the user, an access that only joins groups, a title with no source yet, or a group where someone can't play the title.

**Invitations:**

- The list shows the people who could join now: another user with the web player open, whose **Watch together** access is Create and join or Join only, inside their **Allowed hours**, who can play the title, and not in the group yet. Disabled and ended accounts, and accounts not shown on the sign-in screen, are left out. Nobody is told why someone is missing.
- Who can play the title follows their parental control, blocked genres and addons, as joining does. A library hidden from someone's **Visible libraries** leaves them in the list: its titles stay reachable (see [Visible libraries](user-limits.md#visible-libraries)).
- An invitation shows a prompt in the invitee's web player, on every device where it is open: who invites, and the title. Other Jellyfin apps get nothing.
- "Join" joins the group, as joining from the SyncPlay menu does: the title opens paused, until the host presses Play. "Not now" declines.
- Joining or declining on one device closes the prompt on the invitee's other devices.
- An invitation lasts 5 minutes, or until the group ends. A person can be invited once a minute.
- The group stays listed in everyone's SyncPlay menu, so the others can still join from there.

API details: [Watch together invitations for apps](jellyfin-api.md#watch-together-invitations-for-apps).

How groups behave:

- Any member can set what plays (up to 5,000 entries), play, pause and seek.
- Groups start and resume on Polyfin's clock, slightly ahead so every app is ready.
- Groups wait up to 30 seconds for loading or buffering apps.
- Every user may create and join groups, but only users who can see everything a group plays can join it. The SyncPlay menu lists a group to users who can see what it plays: the title playing and the titles queued after it, of which the first 50 are checked. Nothing hidden from a member is queued.
- A user keeps up to 3 groups they created. Creating another ends the oldest one that only their own devices are in. When other people are in all three, the new group is refused until one of them ends.
- A session leaves when its app disconnects or is signed out (by the app, a password change, or an administrator).
- A group ends once everyone has left it, and when Polyfin restarts. A group where no app has its live connection open ends after 5 minutes. A new watch together then starts with a new group.
- Apps need Jellyfin's live connection (WebSocket) open.
- Some Jellyfin apps don't support SyncPlay, so they can neither create nor join a group. The web player does, and so do the Jellyfin apps that show it, on computers and phones.

**Compared with Jellyfin**

- Like Jellyfin, Polyfin keeps the groups in memory.
- Jellyfin has no "Watch together" entry: its web player starts a group from the SyncPlay menu only.
- Jellyfin has no invitations: everyone finds the group in the SyncPlay menu.

<div class="moved-sections">

<a id="default-audio-and-subtitle-languages"></a>*Default audio and subtitle languages* moved to [Audio and subtitle tracks](audio-and-subtitle-tracks.md#default-audio-and-subtitle-languages).

<a id="regional-audio"></a>*Regional audio* moved to [Audio and subtitle tracks](audio-and-subtitle-tracks.md#regional-audio).

<a id="remembered-track-choices"></a>*Remembered track choices* moved to [Audio and subtitle tracks](audio-and-subtitle-tracks.md#remembered-track-choices).

<a id="carrying-a-play-on"></a>*Carrying a play on* moved to [Reading the sources](reading-the-sources.md#carrying-a-play-on).

<a id="keeping-the-files-read-across-restarts"></a>*Keeping the files read across restarts* moved to [Reading the sources](reading-the-sources.md#keeping-the-files-read-across-restarts).

<a id="preloading-the-next-episodes"></a>*Preloading the next episodes* moved to [Reading the sources](reading-the-sources.md#preloading-the-next-episodes).

<a id="sources-that-fail"></a>*Sources that fail* moved to [Reading the sources](reading-the-sources.md#sources-that-fail).

<a id="when-images-are-made"></a>*When images are made* moved to [Scrubbing thumbnails](scrubbing-thumbnails.md#when-images-are-made).

<a id="label-rules"></a>*Label rules* moved to [Versions](versions.md#label-rules).

<a id="live-videos"></a>*Live videos* moved to [Versions](versions.md#live-videos).

<a id="local-files-first-for-some-users"></a>*Local files first for some users* moved to [Versions](versions.md#local-files-first-for-some-users).

<a id="title-pages"></a>*Title pages* moved to [Versions](versions.md#title-pages).

<a id="version-names"></a>*Version names* moved to [Versions](versions.md#version-names).

<a id="version-order"></a>*Version order* moved to [Versions](versions.md#version-order).

<a id="versions-of-a-title"></a>*Versions of a title* moved to [Versions](versions.md#versions-of-a-title).

<a id="versions-of-another-title"></a>*Versions of another title* moved to [Versions](versions.md#versions-of-another-title).

<a id="which-streams-become-versions"></a>*Which streams become versions* moved to [Versions](versions.md#which-streams-become-versions).

</div>
