# Health

This page is for administrators. It covers what **System › Health** shows, each check it runs, and each warning and error it raises, in the order the page shows them.

## What Health shows

**System › Health** puts problems first, under **To look at**: each one is a tile, marked **Error** or **Warning**, with a link to what fixes it. A new version of Polyfin is a tile there too, when one is out (see [New versions](updates-and-restarts.md#new-versions)). The problems update every 10 seconds, the rest of the page every 30.

Under **Checks**, a tile for each main part tells its state at a glance: **Addons**, **IPTV sources**, **Programme guides**, **Database**, **Transcoder**, **Backups**, **Source cache** and **Stored keys**. A part that is fine says **OK**, and its tile's lines tell the rest; **Addons** says **Recent failures** while an addon that answers again failed a request in the last hour. The other parts are rows under **Other measures**, each with its value, when they apply. A tile or a row opens its details over the page, and has its own address, such as `/admin/system/health#process`, which the problems and notifications link to.

- **Addons**, from the requests Polyfin made to each addon since start, for apps and in the background: its state, last answer, last failure and response time.
  - **Failing** follows the rule of [Addon failing](#addon-failing): two requests in a row failed, the last within the hour, or a check by hand failed. An addon whose last request alone failed says **Answering**, with how many failed and when, such as "1 failure 12 minutes ago", as does one whose failures are more than an hour old. The **Addons** tile says **Failing** while an addon does, and **Recent failures** while one failed a request in the last hour.
  - **Requests by origin**, over the last hour and the last 24 hours: first those users wait for, the plays and pages in apps, then background work: preloading, watchlist checks, catalogs and home rows, ratings, source refreshes, imports, descriptions read (by a [library description refresh](addons-and-libraries.md#library-description-refresh), or for an IPTV source's titles described in the background), and other background work, such as the requests that follow an answer. A bar shows the share of the last hour that was background work, and each origin tells its failed requests. Polyfin counts them in memory, by minute for the hour and by hour for the day, and starts again at each start.
  - **Notices in its answers**: what an addon's answers said instead of something to play over the last 24 hours, such as an addon it gathers refusing it for too many requests, the notices of answers with streams to play included. Each text shows once, with the answers that carried it since when, how many of them went to background work, and when it last came. Texts alike but for their digits, such as a summary whose counts and timings change on every answer, show as one, with the latest of them and every answer that carried one, so that they never push other notices out. One that says a request was refused for its rate ("too many requests", 429, "retry after") is marked **Too many requests**, and the addon shows **Reports rate limits** beside its state for an hour after; it never merges with a text that is not. Polyfin keeps 10 texts per addon at most, the one seen least lately forgotten first, each cut to 300 bytes, with links and what looks like a key hidden. An answer of notices alone is remembered a minute when marked **Too many requests**, and longer otherwise, background work leaving the addon alone for that title for up to a day; the log tells it at most once in 6 hours, its digits ignored as here (see [Title pages](versions.md#title-pages)).
  - While Polyfin's background requests to its server pause, after a refusal for its rate or requests for versions left unanswered, its details say until when (see [How Polyfin paces addons](addons.md#how-polyfin-paces-addons)).
  - **Check**, in its details, asks an addon for its manifest, at most once a minute. It asks where the addon's own requests go: on public addresses only for a member's own addon and for an addon on a public address (see [What an addon may reach](addons.md#what-an-addon-may-reach)).
  - **Check all**, above them, asks every addon that is on for its manifest, as **Check** does. It shows its progress, such as "Checking 3 of 12", then how many it checked.
    - The copies of an address that share their requests are asked once (see [Addon failing](#addon-failing)).
    - It checks up to 4 servers at once, and the addons of one server one after the other, 3 seconds apart: a server often limits the requests of all the addons it serves together.
    - It leaves an addon checked less than a minute ago, by hand or by **Check all**, and the addons of a server that asked to wait, for its catalog pages or Polyfin's background requests. Their row says why: "Checked less than a minute ago", or "Its server asked to wait until 21:40".
    - It starts no check after two minutes: the addons left say "Not checked in time".
    - A refusal for too many requests is a warning at the second in a row, as for any request, not at once as for **Check**: the servers that limit several addons may refuse some of them together.
    - It runs on if you leave the page, and the page shows it again when you come back.
  - An addon whose server asked to wait for its catalog pages says "Its server asked to wait until 21:40" until the wait ends. An addon refused for too many requests by a user's request shows "asked to slow down (too many requests)" too; the server's other addons keep their own state (see [Addons that ask to wait](addons.md#addons-that-ask-to-wait)).
- **IPTV sources** and **Programme guides**.
- **Network shares**, when there are some. Each is **Notified** of its changes by its server, **Polled** by listing its folders again, **At scans only**, or **Not watched**, with why. Polling runs every 2 minutes by default, 30 for S3 buckets, as each folder's settings ask (see [Local folders](local-folders.md#watching-for-changes)).
- The server's parts below.

| Part | What its details show |
|---|---|
| **Transcoder** | GPU, encoders, and conversions against the limit (see [Transcoding](transcoding.md)) |
| **Database** | The database and its size |
| **Source cache** | Use against **Disk space for files being read (GB)**, how long it keeps parts, the files open and kept, the share of the bytes read since the start that came from the disk, and the part torrent pieces take (see [Keeping the files read across restarts](reading-the-sources.md#keeping-the-files-read-across-restarts)) |
| **Image cache** | Use against its 1 GB on disk, the images it keeps there and in memory, and **Clear the image cache** (see [Clearing the image cache](#clearing-the-image-cache)) |
| **Torrents** | While they are on: the route, the torrents playing against **Torrents at once** when it is set, their peers and those reached over uTP, what was shared, and the route's outages the plays went on through in the last 15 minutes, as "Outage at 21:04: the proxy did not answer for 16 s; the play went on" (see [Torrents](torrents.md)) |
| **Disk space** | The cache, recordings and backups folders, and the conversion folder and the folder for files being read when they are other folders than the cache's (see [Folders for conversion, files being read and the cache](configuration.md#folders-for-conversion-files-being-read-and-the-cache)) |
| **Backups** | The last run and its result, the last backup made with its file and size, the next one, each destination's last upload, and the last restore (see [Backups](backups.md)) |
| **Thumbnails (trickplay)** | The queue and paused sources, and the files of local folders by the last result of their images: **Local files with thumbnails**, **Local files that cannot have them** and **Local files that failed** (see [Files of local folders](scrubbing-thumbnails.md#files-of-local-folders)) |
| **Artwork** | The artwork downloads that failed in the last hour, by kind and by server, and the servers waited for (see [Artwork and people](#artwork-and-people)) |
| **People** | Whether a TMDB API key is saved, and how people's lookups on TMDB stand (see [Artwork and people](#artwork-and-people)) |
| **Polyfin** | Memory, goroutines, uptime and version, the server's ID, which apps know the server by, and **Download the goroutines** (below) |
| **Stored keys** | Whether `POLYFIN_SECRET_KEY` encrypts them, how many are stored unencrypted, and which cannot be decrypted with it. No key set is a warning, before any key is stored too; keys that cannot be decrypted are an error (see [stored keys and tokens](configuration.md#stored-keys-and-tokens)) |
| **Known proxies** | While some are listed by host name, the addresses each name resolves to (see [Proxies by name](reverse-proxy.md#proxies-by-name)) |

**Backups** problems:

- a failed backup, or a last backup too old, is a problem. Too old is twice the longest gap between two runs of the **Back up the database** task's triggers, and never less than two days: 48 hours for daily backups, 14 days for weekly ones;
- a destination whose last upload failed is an error;
- a destination whose newest backup is too old, as above, is a warning.

**Download the goroutines** gives a text file of what every goroutine of the server is doing. It holds each one's stack and how long it has waited, as Go prints it when a program crashes.

- When a request never answers, download it while the request still waits, and send it with the report.
- It holds the paths of Polyfin's source files, but no address, token or password.
- Only administrators may download it.

## What Health covers

Health sends no request outside the server, except to the SOCKS5 proxy and the WireGuard server of torrents. It checks them as their kill switch does.

Like Schedule, it covers the server's addons, IPTV sources and guides first. Those users keep under **My sources** follow, each marked with its owner, and their problems count in the summary.

The problems it finds, and those solved, can be sent to webhooks, Discord, ntfy, email, Telegram, Gotify or Pushover (see [Notifications](notifications.md)).

## Warnings and errors

Each problem below shows under **To look at**, most with a link to the setting or page that fixes it.

### Proxies

Both are warnings, with a link to the setting (see [Known proxies](reverse-proxy.md#known-proxies)):

- A local network address sends `X-Forwarded-For` or `X-Real-IP` without being one of the **Known proxies**. It is usually a reverse proxy missing from the list, and the warning names the address to add. Until then, requests through it count as coming from outside the local network, and its clients share one limit of failed sign-ins. The address is named for an hour after its last such request.
- A host name of **Known proxies** resolves to nothing, so it trusts nothing.

### Local network discovery problems

Two warnings, linked to its settings (see [Local network discovery](https-and-networking.md#local-network-discovery)):

- its UDP port is used by another program, such as a Jellyfin server on the same host;
- its answers give an address of Polyfin's container, which apps on the local network cannot reach.

### HTTPS problems on Health

Four problems, linked to its settings (see [HTTPS problems](https-and-networking.md#https-problems)):

- a port it cannot listen on;
- certificate files that cannot be served;
- a failed attempt with Let's Encrypt;
- a certificate that expires within 14 days, an error once it expired.

### Picture subtitles without Tesseract data

A picture subtitle track could not be read into text, as its language has no Tesseract data. This is a warning, one per language (see [Picture subtitles read into text](subtitles.md#picture-subtitles-read-into-text)).

- It names the language and the `.traineddata` file to put in the folder `POLYFIN_TESSDATA_DIR` names.
- While that folder is set and Polyfin carries the language's file in its list, the warning has **Download**. It downloads the file there and checks its SHA-256.
- Otherwise it links to **Turn picture subtitles into text**.
- It goes away once the file is there, and the tracks waiting for it are then read.
- A failed download names why: the folder cannot be written, the download's error, or a SHA-256 that differs. A file whose SHA-256 differs is not kept.
- The warning then tells why its last download failed, the automatic one included.

### Metadata addons all with a language

Every metadata addon of the server has a language. This is a warning naming the first one, with a link to its page (see [Languages](addons.md#languages)).

- They then describe titles in their language for every user, whatever the user's metadata language.
- Keep **Language of its descriptions** at **None** on that addon, or on one more metadata addon.

### Old NVIDIA driver

An NVIDIA GPU's driver is older than the version FFmpeg needs for NVENC. This is a warning naming that version, with a link to **Transcoder** (see [NVIDIA driver](gpus-and-hdr.md#nvidia-driver)).

- Video is converted on another GPU or on the processor until the driver is updated.
- With a driver from 570 to 609, Polyfin downloads an FFmpeg built for it instead.
- A warning tells, with why, when that FFmpeg could not be downloaded, or when NVENC fails with it too.
- Polyfin tries the download again at its next start, or when the conversion settings are saved.

### Failed searches in a local folder

A local folder's files are left unmatched because the search of their titles failed. This is a warning naming the addon that failed most of them and why, with a link to the folder's page. It goes away once the searches go through, which Polyfin retries on its own (see [Failed searches](unmatched-files.md#failed-searches)).

### Addon failing

An addon failed two requests in a row, or a check by hand, within the last hour. This is a warning naming the addon and how its last request failed, such as `Cinemeta: refused the request`, with a link to **Addons**. A user's own addon is marked with its owner. What each failure means is in [What the log and Health say](addons.md#what-the-log-and-health-say).

- **Any request counts:** a catalog page, a description, streams, subtitles, a search or the manifest, for apps or in the background. An addon whose catalogs all fail is told once, not once per catalog. A refusal for too many requests of background work, including the requests that follow an answer, does not: it paces that work (see [How Polyfin paces addons](addons.md#how-polyfin-paces-addons)), and is counted among the failed requests of its origin only.
- **Two in a row:** a single failure is not told, as the next request often goes through: a refusal that passes, or a title the addon cannot give. The second failure in a row, within an hour of the first, tells it. A failure more than an hour after the one before starts the count again. A failed **Check**, in the addon's details, tells it at once: it is the answer the administrator asked for.
- **Cleared:** by the addon's next request that goes through, of any kind: an app's, background work's, **Check**, or **Refresh** on its page.
- **An hour at most:** an addon that nothing asked since its last failure is no longer shown an hour after it, as **Recent failures** on the **Addons** tile ends then too. Its details still show its last failure. Two more failures within the hour show it again.
- **One per address:** the copies of an address share their requests, and are one warning, naming the first, the server's when it has one, with the other copies counted: `Cinemeta (and 2 other copies): refused the request`. A member's own copy of an addon on the local network is apart: its requests may reach public addresses only, so they fare otherwise (see [What an addon may reach](addons.md#what-an-addon-may-reach)). So is a copy whose server's background requests pause for its timeouts, with when the pause ends (see [Addon not answering in time](#addon-not-answering-in-time)).
- **While its server asks to wait:** an addon whose last request, one a user waited for, was refused for too many requests is told "asked to slow down (too many requests)" from that first refusal until its server's wait for its catalog pages ends, or one of its requests goes through. The other addons of that server are not: their details say until when the server asked to wait (see [Addons that ask to wait](addons.md#addons-that-ask-to-wait)).
- **Sent:** as a health problem once two checks five minutes apart found it (see [Health problems](notifications.md#health-problems)). It is told solved once a request of the address goes through: an addon Health no longer shows an hour after its last failure is not told solved while its requests still fail, nor found again when they show it again.
- **What to do:** open the addon in **Addons**. **Requests by origin** tells which work failed, and **Check** asks the addon again at once; **Check all** asks every addon. A refusal by a site in front of several addons, such as one that blocks the server's address for a while, shows on each of them (see [When an addon refuses Polyfin](addons.md#when-an-addon-refuses-polyfin)).

### Search catalog too slow

An addon's search catalog, or a music addon's search, held a search for 3 seconds or more without answering, or its search request timed out. This is a warning naming the addon, with a link to **Addons** (see [Catalog pages](addons-and-libraries.md#catalog-pages) and [Searching music](music.md#searching-music)).

- Searches leave the addon out for 5 minutes, then ask it again. One of its searches that answers meanwhile ends the warning.
- It comes and goes with the searches, so it is not sent as a health problem. The addon's own failure, "did not answer in time", is.

### Addon not answering in time

An addon left 3 requests for versions in a row unanswered within 30 seconds, so Polyfin's background requests to its server pause (see [Addons that do not answer in time](addons.md#addons-that-do-not-answer-in-time)). This is a warning naming the addon and when the pause ends, with a link to its page for a server's addon.

- Plays and opened titles still ask it.
- It is sent as a health problem: the addon "did not answer in time", the same problem as its failure once the pause ends.
- **What to do:** if the addon gathers other addons' versions, turn off there the one that no longer answers, or shorten how long it waits for them. Otherwise, turn the addon off.

### IPTV titles not described

The metadata addons failed, more than once in a row, to describe titles of an Xtream account described in the background (see [Describing titles in the background](iptv-movies-and-series.md#describing-titles-in-the-background)). This is a warning naming the source and counting its titles, such as `Coastline Plus: 3 titles could not be described with the metadata addons, several times in a row. They are tried again at a later description, once their wait has passed.` A server's source links to its page; a user's own source is marked with its owner.

- **Failed:** an addon did not answer, or answered with an error. A title no addon has is not a failure: it counts as not found.
- **Tried again:** each such title at the source's next description once its wait has passed: an hour after its first failure, then 6 hours, a day, and a week from then on. A description comes after the next download while **Describe new titles after each download** is on, else with **Describe titles now**.
- **Cleared:** once those titles are described, found missing, or no longer shown by the source (no longer listed, their category excluded, or grouped under another copy), and while the source does not describe its titles with the metadata addons.
- **What to do:** see in **Addons** whether the source's metadata addon fails other requests too (see [Addon failing](#addon-failing)).

### Smart list without catalogs

Every catalog a smart list drew from was removed with its addon, or dropped by it, so the list lists nothing. This is a warning naming the list, and its owner for a user's own list (see [Removing a source](addons.md#removing-a-source)). It links to the list's editor for a server's list, and to the owner's page for a user's own.

- The list is kept, and its editor shows the same until other catalogs are chosen there (see [Smart lists](smart-lists-and-search.md#smart-lists)).
- It goes away once the list draws from a catalog again.

### Channel airing a removed source

A channel of your titles airs a collection, smart list, series or titles that no longer exist. This is a warning naming the channel, with a link to its page (see [Channels of your titles](live-tv.md#channels-of-your-titles)).

- It goes away once another source is chosen for the channel.

### No addon for a local folder

A local folder's files are left unmatched because no addon of the server describes and searches titles of its kind. This is a warning, with a link to **Content › Sources**, where such an addon is added (see [What a search needs](naming-and-matching.md#what-a-search-needs)).

- Users' own addons, under **My sources**, do not count.
- It goes away once a scan matches those files.

### Incomplete copy of the Custom theme

The copy of the web player's **Custom** theme kept in Polyfin misses some of its files, as after a backup restored on another system or into another data folder. This is a warning with how many are missing (see [Keeping a copy of a theme](themes-and-custom-code.md#keeping-a-copy-of-a-theme)).

- It shows while the **Custom** theme is chosen and its texts load the copy, and links to the copy under **Settings › Web player**.
- Browsers meanwhile load those files from their original addresses, which needs the internet.
- **Update the copy** downloads them again and clears the warning. So does choosing another theme.

### Polyfin Desktop went back a version

A new version's server ended 3 times before it answered, so Polyfin Desktop returned to the previous version. This is a warning (see [Going back to the previous version](desktop.md#going-back-to-the-previous-version)).

- It names the version that did not start, the one put back, and why, as the app's log tells it.
- It links to the server's version, in the details of **Polyfin**.
- It lasts while a version older than the one that did not start runs, and goes once a newer version answers.

### Unwritable folder

Polyfin could not write into the **Conversion folder**, **Folder for files being read** or **Cache folder** when it started, such as when a disk is not mounted. This is a warning naming the folder, with a link to its setting. The data folder's `cache` holds those files until a start finds the folder writable (see [Folders for conversion, files being read and the cache](configuration.md#folders-for-conversion-files-being-read-and-the-cache)).

### Folder left as it is

The **Conversion folder**, **Folder for files being read** or **Cache folder** already held, when Polyfin started, files Polyfin did not make under the name of a folder it empties at each start: `segments`, `torrents`, `guides` or `ocr`. This is a warning naming the folder and what it holds, with a link to its setting.

- Polyfin left these files as they are. The data folder's `cache` holds its own files meanwhile.
- Choose another folder, or move what the warning names elsewhere, then restart Polyfin.
- It goes once the setting names another folder (see [Folders for conversion, files being read and the cache](configuration.md#folders-for-conversion-files-being-read-and-the-cache)).

### Stopped connection

A user's app connection or tracking service stopped, its app or service having refused what Polyfin kept. This is a warning, one per user and app or service, which opens the user's page (see [Stopped connections](notifications.md#stopped-connections)).

- Only that user can connect it again.
- It is not sent as a health problem: the **Connection stopped** notification told it.

### Torrent route down

Torrent streams cannot play. This is an error, naming why, with a link to **Settings › Torrents** (see [Kill switch](torrents.md#kill-switch)):

- the network interface is missing, down or without an address;
- the SOCKS5 proxy does not answer, or refuses its user;
- the WireGuard server does not answer the handshake.

While torrents play through such an outage, the error says so instead, as "The SOCKS5 proxy 192.168.1.5:1080 does not answer. The torrents playing go on for up to 60 s; new ones cannot start". With none playing, it says torrent streams do not play.

### Proxy without UDP

A proxy without `UDP ASSOCIATE` is a warning, with a link to **Settings › Torrents**. Torrents play over TCP, with UDP trackers and the DHT off.

### Torrent stopped while playing

A torrent's route gave no answer, and its peers no byte, for a minute. This is a warning for 15 minutes that tells when and why, as "A torrent stopped while playing at 21:04: the SOCKS5 proxy 192.168.1.5:1080 did not answer" (see [Kill switch](torrents.md#kill-switch)).

- It stays apart from a torrent that did not start in time, which tells of its swarm.
- It does not show while the route still does not answer: the route error tells it then.
- A short outage the plays went on through is no problem: it shows under **Torrents**.

### Host answering an error file

A host answers the same small file, such as an error video, for several different files, each far larger, as a provider's host does while its service is down. This is a warning naming the host, never the link, and since when, as "The host files.example answers an error file instead of the videos, since 20:40" (see [Hosts answering an error file](reading-the-sources.md#hosts-answering-an-error-file)).

It then says what to check: "This often means the account at that service needs attention (a password change, a subscription, a limit reached), that the files asked are not available on it right now, or that the service is down: check it on its site". A changed password, an expired subscription or a daily limit makes some services answer every link with such a video, and some answer one for each file they do not hold yet.

- It shows from the third file answered with that size within 10 minutes. One file answered with another size is no problem.
- It goes as soon as the host answers a file of its own size, and the versions refused meanwhile are tried again at once. Until then, each is left out for a minute after it was refused, then asked at its next play, preparation or preload, and plays if the host answers its file by then, as a host in front of several services does once a file is ready. Nothing asks the host on its own.
- **Content › Versions** shows it too, on the versions from that host.

### Collation version changed

PostgreSQL records, for each database, the version of the collation library that sorts its text. When the system under PostgreSQL brings another version, as a new PostgreSQL image can, text may sort differently, and indexes built under the old version may be out of order. Lookups through them can then miss rows, which hides them, or let a second copy of a row in. This is a warning naming the database and both versions, with the commands that repair it, **Copy the commands** and **How to repair**.

- It shows only when both versions are known and differ. A database with no version recorded, or a system that gives none, as for the C locale, raises none.
- Polyfin Desktop and the image with `POLYFIN_DATABASE=embedded` rebuild the indexes of their own database and record the new version at start, so it does not show there.

To repair it:

1. Back up the database (see [Backups](backups.md)), then stop Polyfin, so that nothing writes meanwhile.
2. Connect to Polyfin's database as its owner, such as with `docker compose exec postgres psql -U polyfin -d polyfin`, and run, in this order, with your database's name:

   ```sql
   REINDEX DATABASE "polyfin";
   ALTER DATABASE "polyfin" REFRESH COLLATION VERSION;
   ```

   The first rebuilds every index in the new order; only then does the second record the new version.
3. Start Polyfin. The warning goes.

#### A duplicated key during REINDEX

An index out of order may have let in two rows with the same key. `REINDEX` then stops with an error such as `could not create unique index "catalog_reach_pkey"` and `Key (…)=(…) is duplicated`. The indexes rebuilt before it stay rebuilt. With Polyfin still stopped:

1. List the copies, reading the table without its indexes, with the table, columns and values the error names:

   ```sql
   SET enable_indexscan = off;
   SET enable_indexonlyscan = off;
   SET enable_bitmapscan = off;
   SELECT ctid, * FROM catalog_reach WHERE (addon_id, catalog_type, catalog_id, genre) = ('…', '…', '…', '…');
   ```

2. Keep one copy and delete the others by their `ctid`. The copy kept holds the key, so the deletion must not cascade to the rows that refer to it. Setting `session_replication_role` needs a superuser, such as the `POSTGRES_USER` of the `postgres` image:

   ```sql
   BEGIN;
   SET LOCAL session_replication_role = replica;
   DELETE FROM catalog_reach WHERE ctid = '(12,3)';
   COMMIT;
   ```

3. Run `REINDEX DATABASE` again, until it ends without an error, then `ALTER DATABASE … REFRESH COLLATION VERSION`.

API details: [Health problems](jellyfin-api.md#health-problems-in-the-admin-api).

## Artwork and people

**Artwork**, a row under **Other measures** in **System › Health**, tells why images stay blank in apps. It needs no **Detailed log (to diagnose a problem)**. Its details show:

- the artwork downloads that failed in the last hour, by kind: **Not found** (`404` or `410`), **Asked to slow down** (`429`, or a `503` with `Retry-After`), **Timed out**, **Server errors** (other `5xx`) and **Other failures**;
- the servers that failed, by host name, the 10 that failed most first. No address is shown;
- the **Servers waited for**: those that asked to wait, asked nothing until then, and those that showed they were overloaded, asked less at once until then (see [Artwork](artwork-and-editing.md#artwork)).

An hour with failures also logs one INFO line, `Artwork downloads failed in the last hour`. It holds the same counts, the 5 servers that failed most and those waited for.

**People**, a row beside it, tells how the photos and biographies of people from TMDB stand (see [Photos and biographies from TMDB](collections-people-and-ratings.md#photos-and-biographies-from-tmdb)):

- whether a **TMDB API key** is saved under **Settings › Content**;
- the people TMDB found and did not find, and those whose last lookup failed;
- the lookups waiting or under way;
- TMDB's last rate limit (`429`) since the server started, with the wait it asked.

Polyfin bundles no TMDB key, unlike Jellyfin, and asks the administrator for one (see [Edit images](artwork-and-editing.md#edit-images)). With no key saved, **People** lists what a key brings, and links to the key's setting under **Settings › Content**:

- people's photos and biographies;
- each title's cast and crew from TMDB in billing order, with photos (see [Cast and crew from TMDB](collections-people-and-ratings.md#cast-and-crew-from-tmdb));
- person pages listing every library title they are credited in;
- the titles TMDB knows each person best for, on their page, beyond the libraries (see [Titles a person is known for](collections-people-and-ratings.md#titles-a-person-is-known-for));
- posters for movies and series whose addon gives none;
- box sets in Silo's apps (see [Box sets](silo-apps.md#box-sets));
- TMDB images in **Edit images**.

API details: [Artwork and people health](jellyfin-api.md#artwork-and-people-health-in-the-admin-api).

## Clearing the image cache

**Clear the image cache**, in the details of **Image cache** in **System › Health**, empties at once the cache of the images Polyfin serves to apps (see [Artwork](artwork-and-editing.md#artwork)). A message tells how many images and bytes it freed, and the cache's size beside it then shows empty.

It is a button rather than a task under **System › Schedule** for two reasons:

- a task could not show what it freed;
- the cache needs no schedule, as it keeps within its limit on its own.

It empties:

- the artwork relayed from the addons' artwork servers, IPTV channel logos and people's photos included, in memory and in the `images` folder of Polyfin's cache folder;
- the copies resized for the apps, and the posters warmed ahead with their sizes, those of local folders included;
- the images Polyfin draws for collections, smart lists and libraries;
- the downloads remembered as failed, which are asked for again at once rather than once their wait ends;
- the images found dead, which titles and people show again.

After clearing:

- each image is downloaded, resized or drawn again at its next request;
- the posters of the libraries' first pages are warmed again by the next run of "Read the libraries' first pages", within the hour;
- an image being downloaded or resized as the cache is cleared is kept once it ends.

It leaves alone:

- the scrubbing thumbnails and chapter images, kept in the database within **Space for images (GB)** in **Settings › Thumbnails (trickplay)**;
- the images uploaded with **Edit images** or chosen for libraries, kept in the database;
- the artwork files of local folders, which stay beside their files;
- the copy of the web player's theme kept in **Settings › Web player**;
- the tags of the pictures that changed behind the same address (see [Pictures that change behind the same address](artwork-and-editing.md#pictures-that-change-behind-the-same-address));
- which titles each generated image shows.

**Compared with Jellyfin**

- Jellyfin's "Clean Cache Directory" task (`DeleteCacheFiles`) runs every 24 hours and deletes the files of its cache folder older than 30 days, its resized images included ([DeleteCacheFileTask.cs, lines 71 to 83](https://github.com/jellyfin/jellyfin/blob/07866611e9d8/Emby.Server.Implementations/ScheduledTasks/Tasks/DeleteCacheFileTask.cs#L71-L83)). Polyfin's image cache keeps within 1 GB instead, the least recently used going first, and is emptied whole by hand.

API details: [Image cache](jellyfin-api.md#image-cache-in-the-admin-api).
