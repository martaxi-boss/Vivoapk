# IPTV movies and series

This page is for administrators who import an IPTV source's movies and series as libraries. To add the source and choose **What to import**, see [IPTV sources](iptv.md).

## Movies and series libraries

### Libraries

Choose how movies and series become libraries:

| Choice | Libraries |
|---|---|
| **One per type: Movies, Series** (default) | A Movies and a Series library named after the source. Each title's category is its genre, by which the library can be narrowed. |
| **One per provider category** | One library per category |

The libraries are ordinary library rows of the source in **Content › Libraries**. Each links to the source's import options: **Its import options**.

- A catalog that appears is added as an enabled library, at the end of the scope's libraries.
- A catalog that goes away loses its library.
- A library turned off in **Content › Libraries** stays off.
- A category the provider adds later is imported.
- With **Live TV channels** off, the source has no Live TV catalog, and its guides are removed. Its line-up keeps its edits for when the channels come back.

### How titles are read

| Source | How titles are found |
|---|---|
| Xtream Codes | The VOD and series lists, through its player API (`get_vod_categories`, `get_vod_streams`, `get_series_categories`, `get_series`), with its live list. Only the types turned on are read. Turning a type on reads its list at once. |
| M3U | Entries are movies or episodes by their address (a `/movie/` or `/series/` path), or by their video file's extension (`mp4`, `mkv`, `avi` and the like). `ts` and `m3u8` stay live. |

- An episode's name gives its series, season and episode: `S01E02`, `S01 E02`, `1x02` or `Season 1 Episode 2`.
- Episodes whose names give no numbers are numbered by their place.
- Episodes group into series by name, whatever its case.
- Titles are named without the list's dressing: a language or country prefix such as `EN -` or `|FR|`, and quality tags. With **Name titles after the metadata addons**, a title takes its metadata addon's name once opened (see [Names from the metadata addons](#names-from-the-metadata-addons)).
- A year written after a name becomes the title's year.
- Titles keep the provider's identifier. Their item identifiers survive refreshes, changes of order and new credentials.
- So do users' played state, resume points, favorites and next up. Grouping copies of a title changes this for the entries it groups (see [Versions of the same title](#versions-of-the-same-title)).
- When movies or series are imported, an M3U list may reach 400 MB and 400,000 titles.

### In apps

Movies and series are ordinary titles in apps: details, search, latest, genres, continue watching, next up and collections.

- They are newest first in their libraries, which are paged and counted whole.
- **Titles read per movie and series catalog** does not bound them: they are stored, not asked of an addon page by page.
- Listings use only the lists' data.
- An Xtream title's details are asked only when an app opens the title or plays it: `get_vod_info` and `get_series_info`.
- `get_vod_info` gives the overview, cast, director, genres, release date, duration, backdrop, trailer and TMDB id. `get_series_info` gives the seasons and episodes.
- Details are kept until the series changes, or for seven days.
- Details are asked of a provider host at most once a second, as providers ban accounts that send bursts.

### Playback

Each movie or episode has one version: the provider's file. For Xtream, it is `/movie/…` or `/series/…` with its container. With **Group copies of a title as versions**, a title has one version per entry of the provider's list (see [Versions of the same title](#versions-of-the-same-title)).

- The version is labelled with the quality its name gives (4K, FHD, HD, SD), for quality groups.
- It plays, converts, downloads, and takes thumbnails and subtitles as any title's (see [Playback](playback.md) and [Transcoding](transcoding.md)).
- It reaches apps through Polyfin, never from the provider's address, which holds the account (see [Who is sent to the source](playback.md#who-is-sent-to-the-source)).

An MPEG-TS file has no index to cut it by its keyframes. This also holds for addons' MPEG-TS files.

- It plays as it is on apps that take MPEG-TS. Elsewhere it plays only converted.
- Converted, it is cut into a 2-second segment, then one every 4 seconds over its duration. The encoder places a keyframe at each segment's start.
- After a seek, FFmpeg reads from before the time asked, as it lands on the first keyframe after the time it is given. What comes before the segment is left out.
- How far before is kept with the file, for its next playbacks (see [HLS segments](transcoding.md#hls-segments)).
- A user who may not have video converted is told no stream suits.

**Compared with Jellyfin**

- Polyfin plays MPEG-TS files as Jellyfin plays such files.

### Versions of the same title

**Group copies of a title as versions** is an import option of Xtream accounts, off by default. Providers often list a movie or a series more than once, in another quality or category, each entry with the same TMDB id. With the option on, a source's entries of one type that share a TMDB id are one title, whose versions are each entry's file.

- **Which entries:** those the source imports, their type on and their category not left out, that the provider's list gives a TMDB id (`tmdb` or `tmdb_id` in `get_vod_streams` and `get_series`). A TMDB id only in a title's details groups nothing. Entries of two sources are never grouped.
- **The title:** it takes the identifiers of its first entry, the first in the provider's order when the title formed. Libraries, counts, search, latest and genres list it once, with the name, poster and category of its first entry while the provider lists it, else of the entry that joined next. With one library per category, it is in that entry's category's library. Search finds it by that entry's name. With **Name titles after the metadata addons**, it shows the name it learned, and search finds it by that name too (see [Names from the metadata addons](#names-from-the-metadata-addons)).
- **Its versions:** one per entry the provider lists, in the order the entries joined, labelled by quality and category, such as `4K · 4K Movies`, then by name, or by the provider's identifier, when two are alike. The version choice settings order them as any title's (see [Version order](versions.md#version-order)).
- **A series' episodes:** matched by season and episode number. An episode another entry also has plays either file. An episode only one entry has is listed too, and plays that entry's file. An episode without a number, or a second episode of the same numbers in one entry, is listed apart, with its own file.
- **Details:** opening the title asks the provider for the details of each entry not known yet or old (`get_vod_info` or `get_series_info`), at most once a second per host: a title of three entries takes about two seconds more to open the first time. Playing an episode, the watchlist checks and the versions listed ahead ask for them too.
- **When the first entry leaves the list:** the title keeps its identifiers, and what users did with it, while the provider lists two or more of its entries. A title left with one entry the provider lists ends (see **Splitting a title** below), and forms again as the others come back. When the source shows none of them any more, not listed or left out with their category, the title waits for them under the same identifiers, and takes them back as they come.
- **Former identifiers:** an app that opens an entry's former movie, series, season or episode is answered the title, or its season or episode of the same numbers. Once a title splits, an app that opens one of its former episodes is answered the episode of the same numbers that took what users did with it (see **Splitting a title** below), and the title's episode again once the same first entry forms the title again. Nothing else answers them, as for a title the provider no longer lists.

**What users did** with an entry that joins a title goes to the title, its seasons and its episodes of the same numbers, by an import's rules (see [How the data merges with Polyfin's](moving-to-polyfin.md#how-the-data-merges-with-polyfin-data)):

- a played mark is added, the newer resume point is kept, a favorite is set, and a rating is given to a title the user did not rate;
- the entry keeps its played marks, favorites and ratings; its resume points move to the title;
- the first entry's movie or series is the title itself and keeps what users did with it; its episodes give theirs to the title's episodes, which are new items.

**Splitting a title.** Turning the option off makes each entry a title of its own again, under its own identifiers. So does a title whose first entry shows under another TMDB id or none, or that is left with one entry that may be grouped, the others kept apart, of another TMDB id, not listed or left out with their category: a title of two entries ends as soon as one of them does.

- What users did with the title, before and while it was grouped, stays with the first entry's movie or series. Each episode of the title gives what users did with it to the first entry's episode of the same numbers, else to the episode of the first entry, in the order they joined, that has one.
- When the provider no longer lists the first entry, the first entry still listed takes the title's data in its place.
- The other entries find what users did with them before they joined: played marks, favorites and ratings. Their resume points stay with the title.
- Turning the option on again groups them again, as above. An entry that joins a title again gives it again the played marks, favorites and ratings it kept.

**Keep apart.** A provider's TMDB id can be wrong. In **Content › Versions**, a grouped movie, or an episode of a grouped series, lists the title's entries under **Provider entries**, with **Keep apart** on each, and **Group again** on those kept apart (see [Versions of a title](versions.md#versions-of-a-title)).

- An entry kept apart is a title of its own again at once, and stays apart through refreshes and while the option is off. What users did with the title stays with the title.
- Keeping the first entry apart ends the title: that entry keeps the title's identifiers and what users did with the title. The other entries, when two or more, form a new title, under the identifiers of the first of them in the provider's order, and give it what users did with them.
- Keeping apart one of two entries ends the title too: the first entry keeps its identifiers and what users did with the title, and an episode only the other entry has gives what users did with it to that entry's episode.

**What grouping changes for a file**

- Versions are known by their title and their file: an entry's file that becomes a version of the title is a new version, whose analysis, thumbnails, pins and blocks start over. The first entry's movie file stays the same version; its episodes' files do not.
- A title keeps one resume point, whatever version plays (see [Watch state](watch-state.md)). Copies can differ in length, by an intro or a cut.
- Subtitle files users add apply to every version of the title (see [Subtitles](subtitles.md)).

**Compared with Jellyfin**

- Jellyfin groups the files of one movie folder as versions, and **Merge versions** joins items by hand. Polyfin has no **Merge versions**: it groups an IPTV source's entries by their TMDB id.

### Ratings and enrichment

Providers give no content rating, so titles are unrated unless enrichment brings one. A user who blocks unrated movies or series does not see them.

Enrichment is an import option, on by default. It brings the posters, cast and age ratings providers lack.

- It asks only the administrator's own addons, once for each title opened.
- A title the provider gives a TMDB or IMDb identifier is described by the first of the user's addons that describes that identifier.
- The provider's description fills what the addon lacks.
- The title's category and episodes stay the provider's.
- So do its name and its episodes' titles, unless **Name titles after the metadata addons** is on (see below).
- An Xtream account's titles can also be described before anyone opens them (see [Describing titles in the background](#describing-titles-in-the-background)).

### Names from the metadata addons

**Name titles after the metadata addons** is an import option, off by default, beside enrichment, which it needs: while enrichment is off, the option is unavailable. Provider lists often name titles with a brand or a number Polyfin cannot tell from the name, such as `D+ - …`. With the option on, a movie or series takes the name of the metadata addon that describes it.

- **When:** once the title is described with the addon's description, which an app opening it asks for (see [Ratings and enrichment](#ratings-and-enrichment)). It takes no request beyond enrichment's.
- **Where:** the title's details, its libraries, latest, search, sorting by name and the item Polyfin stores. Search finds it by either name, the addon's or the provider's, the titles whose name shown starts with the words first. A listing sorted by name catches up with a new name within a few minutes.
- **Episodes:** each takes the addon's title of the same season and episode number, where the addon has one. The others keep the provider's. Episode titles are not stored: they follow the addon's description Polyfin keeps, and show the provider's again while it has none.
- **Lists mix both names** until their titles are opened, or described in the background (see [Describing titles in the background](#describing-titles-in-the-background)): a title not described yet keeps the provider's name, cleaned as above. Once described, it can move in a listing sorted by name.
- **Which addon:** the one enrichment uses, without a language. A source the server's users share takes names only from the server's own addons that everyone uses: never from an addon whose **Used by** is limited, nor from a user's own addon. A user's own source takes names from that user's addons too.
- **A group of copies** (see [Versions of the same title](#versions-of-the-same-title)) takes the name learned under its first entry's identifiers, and keeps it while the group lasts, even once the provider no longer lists that entry.
- **What stays the provider's:** item identifiers, what users did with the titles, groups and the labels of their versions, the entries **Content › Versions** lists under **Provider entries**, and M3U series, which group their episodes by the provider's names.
- **An administrator's name wins:** a name set with [Edit metadata](artwork-and-editing.md#edit-metadata) shows over the addon's. It also fixes the wrong name a wrong TMDB or IMDb id in the provider's list gives.
- **Off:** turning the option off, or enrichment off, shows the provider's names again. The names learned are kept, and show again when the option is turned back on, without opening the titles again.
- **A name goes** with its title: once the provider no longer lists it, unless it leads a group of copies, or lists it under another TMDB or IMDb id. Turning **Movies** or **Series** off forgets that type's names, but for the first entries of groups of copies, as their titles are no longer imported. Turning **Group copies of a title as versions** off, or keeping a first entry apart, forgets the name of a first entry the provider no longer lists.

### Describing titles in the background

Enrichment describes a title once it is opened, so an Xtream account's libraries mix the provider's names and ratings with the addons' until every title has been opened. Two ways describe them ahead, in the background, as opening each would:

- **Describe titles now**, under **Metadata descriptions** in the **Movies and series** part of the source page's **Summary**, describes the titles that need it once.
- **Describe new titles after each download**, an import option, off by default, does so once the source is added, after each successful download of the list, after a change of the import options or of the groups of copies, and when Polyfin starts. Like **Name titles after the metadata addons**, it needs enrichment: while enrichment is off, it is unavailable, and **Describe titles now** too.
- **Administrators only:** they describe the titles of the server's sources and of their own, and turn the option on. A member sees the counts of their own source, without the button or the switch: its titles are described as they are opened.

**Which titles:**

- **Those with an identifier:** the movies and series whose line in the provider's list gives a TMDB or IMDb id, or whose group of copies does. A group is described once, under its first entry (see [Versions of the same title](#versions-of-the-same-title)).
- **Those that need it:** a title not described yet, one whose identifiers changed in the list, one described before **Name titles after the metadata addons** was on, and one due again. The first time, every title with an identifier.
- **Not found** by any addon: asked again after 30 days, or once its identifiers change.
- **Served by no addon,** such as a title with a TMDB id only when the addons know IMDb ids only: counted as not found, and asked again once the addons change (an addon installed, removed, turned on or off, its **Used by** changed, a user or group on its list deleted included, or its manifest, read again, serving other ids), or once its identifiers change. No addon is asked meanwhile. Adding or changing an IPTV source changes nothing.
- **Failed**, when an addon did not answer: asked again after an hour, then 6 hours, a day, and a week from then on.
- **Not described:** the titles whose list gives no identifier, and an M3U playlist's titles, which never have one. They keep the provider's name and stay unrated, as before.
- **Opened meanwhile:** a title an app opens counts as described, and is not asked again.
- **Listed meanwhile:** a download while titles are described, or a change of the options, describes the titles it brings once the description under way ends, while **Describe new titles after each download** is on. So does **Describe titles now** clicked meanwhile.

**How a title is described:**

- **The same addons as opening it:** a source the server's users share is described by the server's addons that everyone uses, never by one whose **Used by** is limited; a user's own source by that user's addons. The rules of [Names from the metadata addons](#names-from-the-metadata-addons) decide whether the title takes the addon's name.
- **Addons changed meanwhile:** the addons are read again as each title takes its turn: one turned off, removed or limited meanwhile is no longer asked.
- **What is kept:** the name, while **Name titles after the metadata addons** is on, and, for a source the server's users share, the age rating and genres on the title's record, as opening it keeps them. The addon's full description is not kept: the title's page asks for it once opened, as before.
- **Identifiers changed meanwhile:** a title whose identifiers change in the list while it is described keeps nothing of the old ones, neither the name, nor how it went, nor the age rating and genres: it is described again by its new ones.
- **What stays:** item identifiers, groups, what users did with the titles, and a name set with [Edit metadata](artwork-and-editing.md#edit-metadata).

**Its pace:**

- **One title every 2 seconds**, 30 a minute at most, whatever the addons: the pace of a [library description refresh](addons-and-libraries.md#library-description-refresh). 10,000 titles take about 6 hours.
- **What takes a turn:** only a title that asks an addon. A title described from a description kept in the database, or one that no addon serves, asks nothing and takes no turn, so a list with many such titles goes faster, and does not slow a library refresh.
- **Sharing the pace:** one source is described at a time; sources asked for meanwhile wait their turn, in the order they were asked for. A library refresh runs beside it: their titles take turns, one every 2 seconds on the server, so an addon gets one background title every 2 seconds at most from both, and a library refresh asked for during a long description starts at the next turn. While both run, each goes at half the pace.
- **Background work:** its requests are counted under **Descriptions read** in **Requests by origin** (see [What Health shows](health.md#what-health-shows)). Users' requests go first, and an addon's server that refused a request for its rate gets none until its pause ends (see [How Polyfin paces addons](addons.md#how-polyfin-paces-addons)). An addon that answers "too many requests" is waited for as a library refresh waits for it.

**On the source page:**

- **The counts:** the titles described against those with an identifier, those not found by the addons, those without an identifier, and those that failed, tried again at a later description once their wait passed. While a description waits or runs, they follow it every few seconds.
- **Before it starts:** a confirmation tells how many titles it describes and about how long at this pace, rounded up to the minute. Titles that take no turn shorten it; it takes longer when an addon asks to wait, another source runs ahead, or a library refresh shares the pace. While **Name titles after the metadata addons** is on for the source, it also says the titles found take the addon's name.
- **While it runs:** **Waiting to describe the titles** while another source is described, then the titles handled against those to describe, with a bar, and **Stop describing**, in place of **Describe titles now**. A screen reader announces its start and its end, not its progress.
- **When it ends:** the counts above tell the result, the titles that failed included. Polyfin's log says at Info `The description of an IPTV source's titles ended`, with the source's name, the titles described, not found, failed and without an identifier.
- **Stopping:** **Stop describing** stops it, or takes it out of the queue, and the row tells where it stopped, such as "Stopped at 4 of 32". The titles described stay so. With **Describe new titles after each download** on, the next download describes the rest.
- **Enrichment turned off, or the source turned off or removed,** while it runs: it stops at its next title, and its request is forgotten. Once enrichment is back, or the source on again, **Describe new titles after each download**, or **Describe titles now**, starts it again.
- **A restart** does not stop it: a description asked for with **Describe titles now** goes on once Polyfin is back, until it ends or is stopped. So does the description that follows it when **Describe titles now** was clicked again while it ran.
- **Failures:** titles that failed more than once in a row are a warning in **System › Health** while the source describes its titles (see [IPTV titles not described](health.md#iptv-titles-not-described)).

**Parental control:** a source the server's users share learns its titles' age ratings and genres as they are described, not only once opened. Users who block unrated movies or series then see the titles rated meanwhile, and a user's rating limit hides those rated above it (see [Ratings and enrichment](#ratings-and-enrichment)). A user's own source keeps no rating this way.

**Compared with Jellyfin**

- jellyfin-web's **Refresh metadata** on an IPTV library still does nothing, so that a click in an app cannot start a run of hours (see [Library description refresh](addons-and-libraries.md#library-description-refresh)).

