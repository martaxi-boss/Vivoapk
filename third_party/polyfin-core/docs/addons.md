# Addons

This page is for administrators, and for users who add their own addons. Polyfin gets its content from Stremio addons and Eclipse music addons. It covers adding addons, who uses each source, which streams play, how addons are asked, giving an addon a name of its own, removing a source, what to do when one fails, how Polyfin keeps to addons' request limits, and the order and languages of sources.

Each addon has a role:

- **Metadata addons:** they give catalogs and metadata.
- **Stream addons:** they give streams and subtitles.

Any addon that speaks the standard Stremio protocol works. Music addons are on [Music, audiobooks and podcasts](music.md). What catalogs become is on [Libraries](addons-and-libraries.md).

## Server addons

A server addon is shared with every user. To add one:

1. Open **Content › Sources**, then **Add a source**.
2. Under **Kind of source**, keep **Stremio addon**, the first choice.
3. Paste its **Manifest address**, copied from the addon's configure page. Later, **Configure** on the addon's page opens that page again (see [Configuring an addon](#configuring-an-addon)).
4. In **Content › Libraries**, choose which of its catalogs become libraries in Jellyfin apps.

Polyfin turns some catalogs on for you:

- **Collection catalogs** first, when the addon has some.
- **Otherwise, movie, series and TV catalogs.** Catalogs of other types stay off, such as a cloud store's `other` catalog or a sports addon's `sport` catalogs. Turn them on in **Content › Libraries** (see [What catalogs list](addons-and-libraries.md#what-catalogs-list)).
- **Up to 20 libraries in all**, counting every addon, so that home screens do not fill up. A user's own addons count the user's own libraries under **My sources** the same way. TV catalogs are not counted: their channels go to Live TV and add no home row, so an addon's TV catalogs always become libraries, even when the server has 20 libraries already.

These are a starting point: you can turn on any number of catalogs. The message that confirms the addon was added says when it got fewer libraries than it would have:

- the server already has 20 libraries, or reached 20 with this addon's catalogs: those left over stay off, its TV catalogs being on;
- or none of its catalogs was turned on, as for an addon whose catalogs are all of other types.

The message then says that its catalogs can be turned on in **Content › Libraries**. For a user's own addon, it says **My sources**.

Only administrators can add an addon hosted on a local network address (see [What an addon may reach](#what-an-addon-may-reach)).

API details: [Addons added to a scope](jellyfin-api.md#addons-added-to-a-scope-for-apps).

### Catalogs added later

An addon may list more catalogs later. Polyfin reads them when it downloads the manifest again: **Refresh** on the addon's page, a new address, or the scheduled refresh of sources. Such a catalog never becomes a library on its own, whatever its type, and the libraries you chose stay as they are.

A TV catalog added later is marked **New** under **Available catalogs** in **Content › Libraries**, or **My sources** for a user's own addon. A notice at the top of the page names it with its addon, and **Add** (**Add all** for several) adds it at the end of the libraries: save, and its channels appear in Live TV. A catalog stays marked new until you save the libraries from a page that showed it, added or not; one a refresh marks after the page was opened keeps its mark. A new catalog the addon renames keeps its mark. Catalogs of other types added later are listed under **Available catalogs** without a mark.

When a server updates to the version with these marks, every TV catalog of an addon that is not a library, and that can be listed, is marked **New** once: one its addon added before, one left off at install once the server had 20 libraries, and one turned off on purpose. Save the libraries to clear the marks, with or without them.

## What an addon may reach

Polyfin asks an addon for its catalogs and streams, then downloads what its answers name: posters, logos, videos and subtitle files. Where the addon is decides where those may be. The same holds for an [IPTV source](iptv.md) and what its list names.

| The source | Polyfin reaches |
|---|---|
| The server's, or an administrator's own, on a local network address | The source itself on the local network only. What it names anywhere: on the local network or on the internet. |
| The server's, or an administrator's own, on a public address | The source itself, and what it names, on public addresses only, redirects included. |
| A user's own | The source itself, and what it names, on public addresses only, redirects included. |

- **Naming local addresses:** to let a source name addresses of the local network, add it by its local address, such as `http://192.168.1.20:7000/manifest.json`. A source on a public address reaches public addresses only: a poster, a stream or a subtitle file it names on the local network is refused.
- **Local addresses:** loopback, private, link-local and unique local addresses, and the range of carrier-grade NAT (`100.64.0.0/10`). A list that is a file of the server counts as local.
- **Where a source is:** what Polyfin connected to when it last read the manifest or the list, not what a host name resolves to. It is told when the source is added, when its address changes and at each refresh. A name that leads to both is read on the local network when the source answers there, else on the internet.
- **Redirects:** a source on the local network is asked on the local network only. When its manifest or its answers redirect to a public address, add it by that address instead.
- **What you enter yourself:** a guide's address, a logo or a stream added to a channel and an image's address are yours, whatever the source. An administrator's may be on the local network.
- **The source's page:** **Network** tells where Polyfin found the source, for the server's sources and an administrator's own: under **Details** for an addon, beside the address of its list for an IPTV source.
- **Sources added earlier:** a source added before Polyfin kept this is located when Polyfin starts: by its address when that is an IP address or a file, else by reading it. Until it is read, it counts as on a public address.

## Personal addons

Each user can add their own addons and libraries under **My sources**. A user can also turn the server's sources off for themselves, with **Use the server's sources**.

Each user plays only versions from their own sources:

- their addons under **My sources**;
- the server's addons, while **Use the server's sources** is on.

Polyfin refuses any other version, even by its identifier or from a saved link. When several sources list the same file, the user gets the link of the first of their own sources that lists it. That link keeps only the mirrors their sources list (see [Which streams become versions](versions.md#which-streams-become-versions)).

- Share-link guests play as the user who shared the title.
- DLNA devices play as the user whose libraries they show.

A user's own addon changes nothing for the other users. Titles, episodes and channels are the same items for everyone, known by the identifier their addon gives them, and an own addon may name one that a server addon lists:

- **Titles and channels a server addon lists:** they keep the server addon's name, texts, artwork, type and rating, for everyone, the own addon's owner included. The owner's libraries and searches still list them as their addon names them; opening one shows the server addon's title.
- **Titles only an own addon lists:** they are their owner's. Asked by their identifier, they answer other users as titles that do not exist, unless one of that user's addons describes them. The pages of a person, a genre or a studio do not list them to other users, and a person only such titles credit is not found. Administrators, who can edit every item, still open and list them. Once a server addon lists the same title, it is the server's.
- **Episodes and seasons:** an own addon's description takes an episode only from a series its owner's own addons hold: not from a series a server addon lists, nor from one no server addon lists yet, such as one an import recorded, nor from another user's. Nor does it change, for anyone, what is kept of the episodes and seasons of a series a server addon describes: the episodes' names, overviews, images, numbers and runtimes, and the seasons' posters. The same holds when an own addon completes the description of a server IPTV source's series. Its owner still reads their own addon's description of the series in its episode lists. The runtime Polyfin keeps of an episode is the one that tells a short clip from the episode (see [Which streams become versions](versions.md#which-streams-become-versions)).
- **Libraries shown as movies and shows:** switching an own library between home videos and movies and shows moves its owner's played marks, favorites, ratings and resume points, no one else's.

**Compared with Jellyfin**

- An item outside a user's access answers as one that does not exist, as in Jellyfin ([`MediaInfoController.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/MediaInfoController.cs#L171-L175), Jellyfin 12.4).

API details: [Versions a user may not play](jellyfin-api.md#versions-a-user-may-not-play-for-apps).

## Who uses a server addon

Every server source has a **Used by** setting: a Stremio or Eclipse addon, an IPTV source, a tuner or a local folder. Set it on the source's page under **Content › Sources**, or in **Add a source**. A group's page gives the group its sources too (see [From a group page](#from-a-group-page)).

| Choice | Who gets the source |
|---|---|
| **Everyone** (default) | Every user, including users created later. |
| **Only these groups and users** | The users ticked, and the members of the groups ticked. |

- Sources made before this setting existed are on **Everyone**, so nothing changes until an administrator limits one.
- A group member who keeps some sections as their own still belongs to the group, and gets its sources. To give one member a source their group does not get, list them by name beside the group (see [Giving one member more or less](users.md#giving-one-member-more-or-less)).
- Administrators are users like others here. An administrator left out still manages the source under **Content › Sources**. The source's page warns that their own apps will not use it.

### From a group page

**Sources**, on a group's page under **Users › Groups**, shows the same setting from the group's side: one switch per server source, on when the group gets it. Members' own sources are not listed.

- **On or off:** turning a switch on ticks the group in the source's **Used by**, and turning it off unticks it. Each switch saves at once. The rest of the list stays as it is, so two switches turned one after the other both count, even turned on two pages at once.
- **Used by everyone:** such a source is shown on and locked, as every group gets it. **Change who uses it on its page** opens the source, to choose **Only these groups and users** there first.
- **Activity log:** each change is recorded as a change of the source's **Used by**, naming the whole list.

### What a user without the source misses

For a user who does not use a source, it is gone from everything their apps read:

- **Lists:** its libraries, the home rows of its catalogs, search results, smart list titles, new arrivals and Live TV channels.
- **Titles only it knows:** they answer as titles that do not exist. This holds when opened by identifier, from Continue Watching, favorites, a playlist, a people page or a saved link.
- **Titles another source knows too:** they stay, with the versions the user's own sources list. An example is a movie known by its IMDb identifier.
- **Its data:** its descriptions, translations and subtitles.
- **Its versions:** the versions it lists, and the mirrors it adds to another source's version. A version's identifier, or a saved URL, opens nothing.

Its versions are refused on every path:

- playback, the stream, HLS, downloads and converted downloads;
- subtitles and attachments;
- the Watchlist's availability checks;
- share links, which play as the user who shared them;
- DLNA devices, which play as the user they show;
- Live TV.

What Polyfin keeps of a listing stays each user's own:

- A version remembered from another user's listing keeps the mirrors that user's sources found, for the users who have them.
- A library listed in random order is drawn again once who uses its source changes.

Background work uses every server source, such as reading catalogs ahead or warming posters. So do requests made with an API key.

### Rules of Used by

- **New users:** a new user in no group gets none of the sources limited to others.
- **Deleting:** deleting a group or a user removes them from every **Used by** list.
- **Empty lists:** a source whose list empties is used by no one, never by everyone.
- **Groups:** the setting belongs to the source, not to the group's sections. It is not part of **Reset to defaults**. A member uses the same sources whatever sections they keep as their own.
- **Own addons:** a user who may add their own addons can still add the same addon under **My sources**, at a public address. To prevent it, turn **Can add their own addons** off for them or their group (see [Users' own addons](sign-in-and-security.md#users-own-addons)).
- **Own sources:** a user's own sources have no **Used by**. They belong to their owner alone.
- **Local addresses:** a limited source stays a server source, so it may keep a local network address.

The activity log records each change, such as "alex limited the addon Stream Two to Family, sam" or "alex made the addon Stream Two used by everyone".

**Compared with Jellyfin**

- Polyfin limits who uses each addon, and Jellyfin has no addons. Jellyfin's closest settings are a user's "Library access" (`EnabledFolders`, which Polyfin maps to **Visible libraries**) and "Channel access" for channel plugins (`EnableAllChannels`, `EnabledChannels`). Jellyfin checks them in [Channel.cs, lines 26 to 45](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Controller/Channels/Channel.cs#L26-L45), with the fields of [UserPolicy.cs, lines 164 to 182](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Model/Users/UserPolicy.cs#L164-L182).
- Polyfin does not map addons to Jellyfin channels. **Used by** lives on the source, so a policy jellyfin-web posts cannot change it.
- jellyfin-web's "Library access" still lists the libraries of a source a user does not use, as the server's libraries. Ticking them grants nothing.

API details: [Used by in the admin API](jellyfin-api.md#used-by-in-the-admin-api).

## Which streams play

| An addon lists | It plays |
|---|---|
| A link to a video, over `http` or `https` | Always |
| A torrent: an `infoHash`, with its `fileIdx` and `sources` | Only while **Play torrent streams** is on in **Settings › Torrents**, for users with **Can play torrent streams** (see [Torrents](torrents.md)) |
| A web page (`externalUrl`) | Never |
| A YouTube video (`ytId`) | Never |

A torrent that cannot play is left out of the versions. So a title whose addons list only torrents has no version then.

Polyfin never takes streams from a video site itself: it plays only what an addon or a source lists. So a YouTube video or a web page an addon lists stays unplayable, and a title's trailer plays in its site's own player, with that site's ads and rules. An addon that lists `http` links plays them as it plays any link, and the addon, with the administrator who installs it, answers for them.

A stream's address often holds the key the addon was configured with. So Polyfin sends an app to that address only for the addon's owner: an administrator for a server addon, the user for their own. Other users get the stream through the server, which uses its bandwidth. **Send apps to the source** in **Settings › Playback** changes this: **Everyone** sends every user to the address, and **No one** relays every play, the owner's included, so that a provider account that may only be used from one address sees only the server's, at the cost of the server's bandwidth for every direct play (see [Who is sent to the source](playback.md#who-is-sent-to-the-source)). A player that never follows a redirect from `http` to `https`, such as those on Android's default HTTP stack, gets an `https` stream through the server when it reaches Polyfin over `http`, whoever its user.

Every rule from an addon's streams to a title's versions, in the order Polyfin applies them, is in [Which streams become versions](versions.md#which-streams-become-versions).

### Stremio addons that list music

A Stremio addon's catalogs are video libraries, whatever they list: songs, radio stations or concerts. A catalog of `movie` lists its songs as movies, and one of another type, such as `music`, lists them as videos once turned on (see [What catalogs list](addons-and-libraries.md#what-catalogs-list)).

- **Streams with sound only** do not play there: Polyfin plays an addon's streams as videos, and a stream without a video track is not one. Apps say the title cannot be played.
- **Music apps** do not find them: they ask for songs, albums and artists, and these libraries have none.
- **Why:** a Stremio manifest does not tell songs from other titles, as addons type them `movie`, `music` or a type of their own, and Stremio's format has no fields for a song's artist or album.

Music comes from [Eclipse music addons](music.md#music-addons) and [local music folders](music.md#music-folders), with albums, artists and search.

## Identifiers addons accept

A stream addon's manifest says which identifiers it lists streams for (`idPrefixes`, for each resource and type):

| Prefix | Database |
|---|---|
| `tt` | IMDb |
| `tmdb:` | TMDB |
| `kitsu:`, `mal:`, `anidb:` | An anime database: Kitsu, MyAnimeList or AniDB |

Polyfin asks for a movie or an episode by its own identifier when the addon takes it. Otherwise, it asks by the first of its other identifiers that the addon takes, in this order:

1. its IMDb identifier;
2. its TMDB identifier;
3. its anime's Kitsu, MyAnimeList, then AniDB identifier, from the [anime mapping](tracking.md#anime) that tracking uses.

Asked by another identifier, a title's type is `movie` or `series`. This holds even when its catalog types it otherwise, as some anime catalogs do (`anime`). Such a title is also asked by its own identifier with that type, when the addon takes only that type.

### How episodes are asked for

Polyfin names an episode as Stremio addons do:

| By | The episode is | Example, season 2, episode 3 |
|---|---|---|
| IMDb or TMDB | The series' identifier, with season and number | `tt…:2:3`, `tmdb:…:2:3` |
| An anime database | The entry's identifier, with the number the anime gives it | `kitsu:<id>:3` |

Anime databases make each season, or part of a season, an entry of its own. Its episodes are numbered from 1. So `kitsu:<id>:3` uses the id of the entry for that season.

### When the series is numbered otherwise

A stream addon asked by `tt…:2:3` or `tmdb:…:2:3` reads season 2, episode 3 as that identifier's numbering has it. The metadata addon that lists the series may number it otherwise: in TVDB's order, a season split in two or two seasons merged, specials counted among the regular episodes, or one absolute run. Asked with the metadata addon's numbers, such an addon finds another episode, or none.

So when Polyfin asks for an episode by its series' IMDb or TMDB identifier, it pairs the series' episodes with those of the other numbering, as [tracking](tracking.md#what-gets-sent) does: by the day they aired and their names. It then asks with the numbers the same episode has there.

| Asked by | The other numbering |
|---|---|
| `tmdb:…` | TMDB's, the one tracking services use. It comes from TMDB's own video identifiers, a server addon describing the series as `tmdb:<id>`, or TMDB with a [TMDB key](collections-people-and-ratings.md#what-a-key-brings). |
| `tt…` | The one the server's metadata addons give the series described by its IMDb identifier. These are the numbers Polyfin asks for when it lists the series by that identifier. |

- **Only a sure pair changes the numbers.** An episode keeps its own numbers when the two numberings agree, when nothing numbers the series otherwise yet, or when the pairing leaves the episode alone.
- **Videos without an episode number** are never paired.
- **A series listed by its IMDb or TMDB identifier** is asked by that identifier with its own numbers: its metadata addon names the episodes so.
- **Nothing waits on TMDB or an addon.** The pairs come from what Polyfin keeps: TMDB's numbering of the series, kept 7 days and shared with tracking, and the description of its IMDb identifier, kept as other descriptions are. When one is missing, Polyfin asks for it in the background, and the series' next request uses it. Meanwhile, its episodes keep their own numbers.
- **Each series' pairs are kept in memory for an hour**, for all its episodes, then read again from what is kept. A new TMDB numbering of the series, or a new TMDB identifier, replaces them at once.

### Where the other identifiers come from

**A title named by IMDb or TMDB:**

- It has the identifiers its description gives: `imdb_id`, TMDB's and, for a series, TVDB's. Episodes keep their season and number, unless the series is [numbered otherwise](#when-the-series-is-numbered-otherwise).
  - TMDB's comes from an administrator's [edit](artwork-and-editing.md#edit-metadata), else from `_tmdbId` or a `tmdb:<id>` identifier, else from `moviedb_id`. A series' TVDB identifier comes from an edit, else from `_tvdbId`, else from `tvdb_id`. Each may be a number or a text. A title named `tmdb:<id>` or `tvdb:<id>` keeps that identifier.
  - A `moviedb_id` that is not a positive number is left out. So is one equal to a TVDB identifier of the description: a metadata addon was seen to copy a series' TVDB identifier there, which names another title on TMDB. A movie's `tvdb_id` is left out too.
  - With a [TMDB key](collections-people-and-ratings.md#what-a-key-brings), Polyfin checks each `moviedb_id` in the background: about four lookups a second, shared with credits and artwork, a title's page first, then a daily pass for the rest. TMDB is asked which title has the title's IMDb identifier. A wrong `moviedb_id` is replaced by TMDB's identifier of the title, else dropped: TMDB does not know it, or lists another IMDb identifier for it. A title without an IMDb identifier is judged by its year, within one year. `_tmdbId` and edited identifiers are never checked; an edit always wins.
  - Verdicts are kept for good and still apply once the key is removed. A different `moviedb_id` the addon gives later is checked anew. Without a key, nothing is checked.
  - Once corrected, apps, tracking services, imports and segment databases use the corrected identifier. Marks already sent or imported stay.
  - Titles already kept get these identifiers as their descriptions are read again. A library's [description refresh](addons-and-libraries.md#library-description-refresh) reads them all at once.
- An episode's own `moviedb_id` and `tvdb_id`, given on its video as a number or a text, are its `Tmdb` and `Tvdb` in Jellyfin apps (`ProviderIds`). One that is not a positive number is left out, and they are not checked against TMDB. The series keeps its own identifiers, and an episode's page links to no site by them.
- A movie's anime entry is the one the mapping gives for its IMDb or TMDB identifier.
- An episode's anime entry is the one that holds its TVDB season and number, as for [AniList and MyAnimeList](tracking.md#finding-the-entry).
- The series' TVDB identifier comes from its description. Otherwise it comes from its IMDb identifier's entries, when they agree.

**Titles an anime catalog names:** `kitsu:<id>`, `mal:<id>` or `anidb:<id>`.

- It has the other anime databases' identifiers of the same entry, with the same episode number.
- Through the mapping, a movie also has its IMDb and TMDB identifiers.
- An episode also has its series' IMDb identifier, with its season and episode on TVDB.
- An episode is never asked by TMDB, whose seasons may be split otherwise.
- An episode is not asked by IMDb when the anime is numbered as TVDB's absolute numbering.

### Titles not asked by a mapped identifier

- **Ambiguous entries:** an identifier from the mapping is used only when one entry alone matches. A movie two entries claim is not asked by any anime identifier. Nor is a series whose entries point to different TVDB series.
- **Specials and unplaced episodes:** they are asked only by the identifiers their description gives.
- **Before the mapping loads:** until its lists are read, titles are asked only by their own identifiers and those of their description.
- **Other sources:** only Stremio addons are asked by other identifiers. IPTV sources and local folders list their own titles. Home videos and other videos belong to their folder alone.

### What Polyfin keeps of the answers

- Each addon's streams are kept under what it was asked. Its versions are renewed by asking the same again.
- **Refresh** forgets them, with the title's other lists.
- The streams of every addon merge into the title's versions. The same file listed twice is one version (see [Which streams become versions](versions.md#which-streams-become-versions)).
- At the `Debug` log level, each request for streams logs `An addon is asked for streams`. The line names the addon, the type and the identifier asked.

## Manifest addresses

Manifest addresses usually hold your addon settings or keys. Polyfin never shows them in full. To change one, use **Replace the address** in the source's more-actions menu, or the new install link of **Once configured** (see [Configuring an addon](#configuring-an-addon)). The libraries follow the new manifest as they do at a refresh (see [Refreshing an addon](#refreshing-an-addon)). It also forgets the addon's version lists, so that each title asks it again (see [Forgetting the version lists](versions.md#forgetting-the-version-lists)).

- **What the page shows:** the address's scheme and host only, such as `https://addon.example/…/manifest.json`, as **Manifest address** under **Details**.
- **In Replace the address and Once configured:** the field names that address as the current one, kept while the field is empty. **Replace** turns on once a new address is pasted.
- **Not given back:** the admin app never shows a saved address in full. A configurable addon's configure page, which **Configure** opens, usually gives its install link again.

With `POLYFIN_SECRET_KEY` set, Polyfin stores them encrypted, and the addresses of IPTV sources and guides too (see [Addon and source addresses](configuration.md#addon-and-source-addresses)).

### The list of sources

**Content › Sources** and **My sources** list the sources in two groups:

- **Needs attention:** the sources with a problem, first, such as an addon that does not answer, a list that failed to download or a folder that cannot be read.
- **In their order:** the others, in the order of sources (see [The order of sources](#the-order-of-sources)). Without a problem, the list shows this group alone, untitled.

Each row has its switch, and up and down arrows that move it among the sources of its kind of owner. The arrows show on the open row and on the row under the mouse or the keyboard, and always on a touch screen. A row under **Needs attention** has none: its page's **Order** moves it. Below 1024 px, where a row opens a page of its own, the page's **Order** moves the source too.

### The page of a source

Each source has its own page: select its row in **Content › Sources** or **My sources**, and the page opens beside the list, with the row lit.

- **A problem first:** a source that does not work shows its alert first, before any of its settings, with what fixes it: **Refresh**, **Download again** or **Scan now** to read it again, and **Replace the address**, **Edit the address**, **Edit the account** or **Edit the folder** to change it.
- **Details:** read-only details, such as the version, the address and **Network**, are label and value pairs in one panel.
- **Settings:** an addon's **Name**, the **Enabled** switch, **Used by** and **Order**, its place in the order. **Order** says what it decides, and links to **Settings › Version choice** for the order of versions.
- **Remove**, in the more-actions menu, asks first (see [Removing a source](#removing-a-source)).

**Add a source** keeps **Cancel** and its action in the dialog's footer. The address `/admin/sources?add=source` opens the list with the dialog open, as the search's **Add a source** does (see [Signing in and search](administration.md#signing-in-and-search)).

### Configuring an addon

An addon whose manifest says it is configurable has a **Configure** button, next to **Refresh** on its page. Polyfin follows Stremio's rule:

- **Which addons:** Stremio and Eclipse addons whose manifest sets `behaviorHints.configurable`, at an address ending in `manifest.json`. IPTV sources, tuners and local folders never have the button.
- **Which page:** the manifest address with `manifest.json` replaced by `configure`, its query kept, in a new tab.
- **Who sees it:** whoever may replace the address. Administrators see it on server addons, in **Content › Sources**, and each user on their own addons, in **My sources**. A user never configures a server addon, and an administrator who opens a user's own addon sees no button.
- **The link:** the button opens a Polyfin link, `/admin/configure/…`, signed for you and that addon. It needs no session, so it works from any browser or app, such as a phone's browser while the admin app runs in another app. Until it is used, whoever holds the link can open the configure page with it, so share it with nobody. It is valid for 10 minutes, and never past a restart of Polyfin. The addon's page renews it while it is open, and after each use.
- **Continue:** the link opens a Polyfin page that names the addon, in quotation marks, and then the host of its configure page. A name longer than 64 characters is cut there. Select **Continue** to go on: Polyfin then checks again that you may still replace the address, and that the addon still has a configure page, and opens it. The link works once; a link opened by a program, such as a messenger showing a preview, only shows this page.
- **A link that no longer opens:** an expired link, one already used, one made before Polyfin restarted, or one that was changed or is no longer yours to use, shows a short page in your browser's language, telling you to go back to Polyfin and select **Configure** again. So does an account disabled or ended since.
- **Privacy:** the full address stays on the server until you select **Continue**. The server then sends your browser on to the configure page, without telling it where you came from. No page of the admin app and no log holds the address or the link.
- **No button yet:** addons added before Polyfin kept the mark have it read in the background after the upgrade, one at a time, so the button may take a few minutes to show. An addon whose server asked to wait (see [Addon request limits](#addon-request-limits)), or whose read failed, is read again at the next start. Once the reads end, the log says `Read the configure hint of the addons stored without it`, with how many were read, how many have a configure page, how many were skipped and how many failed. Only the mark is read: the addon's catalogs, version and **Last refresh** stay as they are. **Refresh** reads it at once.

The addon's page then shows **Once configured**, for when you come back from the configure page:

- **A new install link:** most configure pages give one. Paste it under **New install link**, then select **Replace**. It works as **Replace the address** does: the libraries are kept, and the addon's version lists are forgotten.
- **The address didn't change:** some addons keep your settings on their side and change only their manifest. This runs **Refresh everything** at once, without asking again (see [Refreshing an addon](#refreshing-an-addon)).
- **Close:** changes nothing.

## Giving an addon a name of its own

A Stremio or Eclipse addon is named by its manifest. You can give it a name of its own instead, such as "Family streams" for two copies of one addon configured differently:

- **Server addons:** administrators name them, on the addon's page in **Content › Sources**.
- **Personal addons:** each user names their own, on the addon's page in **My sources**, even while their own addons are turned off for them. An administrator who opens a user's own addon sees it read-only and cannot rename it.

Type the name in the **Name** row at the top of the addon's page, then save with the unsaved dock. The row shows the manifest's name while it is empty and, once the addon has a name of its own, what its manifest calls it.

- **Length:** 1 to 64 printable characters. Spaces at either end are dropped.
- **Back to the manifest's name:** empty the row, or type the manifest's name, and save. The addon then follows its manifest again, including a new name a later version gives it.
- **Refresh:** **Refresh**, **Refresh everything** and **Replace the address** keep the name you chose.
- **Same names:** two addons may share a name.

The name shows wherever Polyfin names the addon: the admin app, Health and its notifications, the activity log, library names and short version names in Jellyfin apps, provider names, Silo and metrics. Searching the list of sources finds an addon by either name.

The server log names the addon `Chosen (Manifest)`, the name you chose then its manifest's, so a log line can still be matched to the addon's manifest. An addon without a name of its own shows its manifest's name alone.

The activity log records each change, such as "alex renamed the addon Stream Two to Family streams".

IPTV sources, tuners and local folders have no **Name** row: they are named in their own settings, in the form their more-actions menu opens.

## Refreshing an addon

An addon's page, in **Content › Sources** or **My sources**, reads the addon again in two ways. Neither changes the names, images or settings of the libraries it keeps, their home rows or the libraries users hid. A library whose catalog is gone is removed, and a library whose catalog took a new identifier follows it (see [A catalog with a new identifier](#a-catalog-with-a-new-identifier)).

**Refresh**, in the page's header, downloads the addon's manifest again:

- Libraries whose catalog is still in it keep their place and settings, and so do those whose catalog took a new identifier.
- Libraries whose catalog is gone are deleted at once, with their place and settings and, for Live TV, their guides and channel choices. Within the hour, the task "Clean up removed sources" deletes the rest, as for a removed source: users' hidden libraries, smart list entries, catalog home rows on it and the titles' record of it (see [Removing a source](#removing-a-source)).
- The message after the refresh names the libraries that followed a new identifier and those removed. **Refresh everything** and **Replace the address** tell the same.
- New catalogs wait under **Content › Libraries** to be turned on. Unlike an install, a refresh turns none on.
- Catalog pages, descriptions and version lists stay as they are kept.

**Refresh everything**, in the more-actions menu, asks first. **The address didn't change**, under **Once configured**, runs it without asking (see [Configuring an addon](#configuring-an-addon)). It downloads the manifest as **Refresh** does, then has what Polyfin keeps of the addon asked for again as it is next needed, never all at once:

- **Catalog pages:** they count as old. Each still shows at once and is read again in the background when shown. The hourly task "Read the libraries' first pages" reads every first page again within the hour (see [Catalog pages](addons-and-libraries.md#catalog-pages)).
- **Descriptions:** they count as old. Each is read again in the background when its title is shown. The titles the addon had no description of lately are asked of it again (see [Titles an addon doesn't describe](addons-and-libraries.md#catalog-pages)).
- **Page sizes:** the page lengths Polyfin learned from the addon, and which of its catalogs it pages by number, are forgotten, and learned again from its next pages.
- **Version lists:** they are forgotten, as the task "Forget the version lists" does for every addon. Each title asks the addon again when opened or played. Pins and blocks stay.

Deep pages and titles no one opens stay as they are kept until someone opens them.

Other tools read parts of an addon again:

| Tool | Where | What it does |
|---|---|---|
| **Refresh descriptions** | The menu of a server movie, series or collection library, in **Content › Libraries** | Reads every kept title's description again now, one title every 2 seconds, with progress on the row. A collection library's collections come first (see [Library description refresh](addons-and-libraries.md#library-description-refresh)). |
| **Replace the address** | The source's more-actions menu, or **Once configured** after **Configure** | Downloads the manifest from a new address, with libraries kept, followed and removed as at a refresh, and forgets that addon's version lists (see [Manifest addresses](#manifest-addresses)). |
| "Forget the version lists" | **System › Schedule** | Forgets every addon's version lists (see [Forgetting the version lists](versions.md#forgetting-the-version-lists)). |
| "Refresh the sources" | **System › Schedule** | Downloads every addon's manifest again, daily at 3:30 by default (see [Refreshing every addon on a schedule](#refreshing-every-addon-on-a-schedule)). |
| **Refresh catalogs after (minutes)** | **Settings › Catalogs** | Sets how old a catalog page may get before Polyfin reads it again (see [Catalog limits and refresh](addons-and-libraries.md#catalog-limits-and-refresh)). |

Removing the addon and adding it again is never needed to refresh it, and costs more:

- It loses what [Removing a source](#removing-a-source) lists: libraries with their names, images and settings, home rows, hidden libraries and scheduled recordings.
- Everything is read again cold: libraries and collections wait for the addon, and many users browsing at once send it many requests together.
- The new addon turns on its default catalogs, as any install does.

### Refreshing every addon on a schedule

Catalog pages are read again on their own, as **Refresh catalogs after (minutes)** says. An addon's manifest is not: a catalog its configuration adds, renames or removes shows only once the manifest is downloaded again. The scheduled task "Refresh the sources", under **Library** in **System › Schedule**, does that for every Stremio and Eclipse addon, daily at 3:30 by default, on new servers and on those upgraded alike. **Triggers** may change when it runs: every day or week at other times, or at an interval of 1 hour at least (see [Triggers](administration.md#triggers)).

Each run does for each addon what **Refresh** on its page does, one addon at a time:

- **Whose addons:** the server's, then each user's own under **My sources**. A user's own addons are skipped while **Allow users' own addons** or the user's **Can add their own addons** is off, or while parental control or blocked genres apply to the user, as their own **Refresh** would be refused (see [Users' own addons](sign-in-and-security.md#users-own-addons)).
- **What each may reach:** as its owner's own **Refresh** would. A member's own addon is read from public addresses only (see [What an addon may reach](#what-an-addon-may-reach)).
- **Catalogs added and renamed:** new catalogs wait under **Content › Libraries** to be turned on, and a library whose catalog took a new identifier follows it, as at a refresh.
- **Catalogs gone:** an addon having trouble for a moment may answer a manifest that lacks some catalogs, so one run never removes a library. A run that finds the catalog of a library missing keeps that manifest aside, the addon and its libraries as they were, new catalogs included. A later run, at least 30 minutes after the first that found it missing, removes the library if the catalog is still missing: with the default trigger, the next night's. A catalog back in between starts over. **Refresh** on the addon's page still removes such a library at once.
- **Addons that fail:** an addon that does not answer, answers an error, or answers as another kind of addon is left as it is, and the run goes on with the next.

The log tells what each run did. `Sources refreshed` gives how many addons were refreshed (`refreshed`), kept aside for a catalog missing (`held`), left after a failure (`failed`) and skipped as their owner's own addons are off (`skipped`). Each failure is logged once, with its addon and error, and each addon kept aside with the libraries whose catalog is missing.

### A catalog with a new identifier

An addon may give a catalog a new identifier: a new version renames it, or a new configuration puts its settings in it. When the manifest downloaded again lists a catalog gone and a new one that are the same, the library of the one gone follows the new one. They are the same when they have:

- the same type;
- the same name, spaces at either end and case left aside;
- the same extra properties (genre, year, skip and the like) by name, each required or not alike. The choices of a genre list may differ.

The pair must also be the only one: when two catalogs gone, or two new catalogs, of that type share the name, none follows. A catalog whose name changed too, or whose type or extra properties changed, counts as removed, and the new one waits under **Content › Libraries** to be turned on.

A library that follows keeps everything:

- **Its identifier in Jellyfin apps:** what names it there stays, such as users' hidden libraries, apps' view settings, its uploaded image and its edits. Users who hid it still do not see it.
- **Its settings:** place, name in apps, genre, maximum, hide in menus and the others.
- **What names its catalog:** its home rows, its place in smart lists, Live TV channel limits on its channel groups, its guides with their channel choices and programmes, the titles it listed first, and the catalog pages and new arrivals Polyfin keeps of it.

A catalog may follow new identifiers more than once: its library keeps the identifier it had first. If the addon later brings back a catalog under an identifier a library followed away from, that catalog makes a library of its own, with an identifier of its own: the library that followed keeps its own.

## Removing a source

**Remove** asks before it deletes the source. Once it has counted them, the question also lists what will be lost: home rows, libraries with their names, images and settings, the hidden libraries of users, and scheduled recordings.

Removing a source deletes what belongs to it:

- **Libraries:** its libraries, with their names, images and settings.
- **Home rows:** the rows of **Settings › Web player › Home rows** on its catalogs and collections.
- **Live TV:** its channels, with their pending timers, series timers and series reminders. Recordings already made are kept.
- **IPTV movies and series:** an IPTV source's titles, with their seasons and episodes.
- **Smart lists:** its catalogs leave every smart list. A list left with none is kept and lists nothing: **System › Health** and the list's editor show it (see [Smart list without catalogs](health.md#smart-list-without-catalogs)).
- **Users' choices:** the hidden libraries and the Jellyfin apps' view settings of its libraries, and the Live TV channel limits naming its channels.
- **Health:** its health records.

What it leaves:

- **Titles it listed first:** they are released. The next catalog that lists them takes them. Until then, they keep the artwork the source gave them: that of a user's own addon is still downloaded from public addresses only.
- **Channels of your titles:** a channel airing a removed collection, smart list, series or titles stays, and Health shows it (see [Channel airing a removed source](health.md#channel-airing-a-removed-source)).
- **Adding it again:** the source gets new libraries. Home rows, library settings and hidden libraries are not restored: users who had one of its libraries hidden see the new ones.
- **Sources removed another way:** the hourly task "Clean up removed sources" does the same for a user deleted with their own sources, a catalog an addon dropped, or a delete made in the database (see [Scheduled tasks](administration.md#scheduled-tasks)).

## Addons that fail

### How Polyfin asks an addon

Polyfin asks an addon at the address it was added with, under the header `User-Agent: Polyfin/<version>`. An Eclipse addon also gets its settings in the query (see [Music addon settings](music.md#music-addon-settings)).

An address may have a `?` part after `manifest.json`, where some addons keep your token: `https://addon.example/manifest.json?token=…`. Polyfin asks for each resource in place of `manifest.json`, and keeps that part:

| Addon | Request |
|---|---|
| Stremio | The part comes after the resource, as Stremio sends it: `https://addon.example/stream/movie/tt1.json?token=…` |
| Eclipse | The part joins its settings and the request's own parameters: `https://addon.example/search?token=…&q=…` |

For an Eclipse addon, a setting replaces a parameter of the address with the same name. The request's own parameters (`q`, `skip`) replace both.

### How long Polyfin waits for an addon

| Request | Answered within |
|---|---|
| Streams (`/stream/…`) | 30 seconds |
| Anything else: manifest, catalog pages, descriptions, subtitles, artwork, Eclipse requests | 15 seconds |

- **Why streams get longer:** an addon that gathers other addons' streams answers once the slowest of them answered, or once its own limit for them ran out, often 15 seconds itself.
- **No answer in time:** the request fails, and Health says "did not answer in time" (see below).
- **A play** does not wait that long for an addon once another gave a version to play (see [How Play waits for addons](versions.md#how-play-waits-for-addons)).
- **Repeated timeouts:** an addon that leaves 3 stream requests in a row unanswered has Polyfin's background requests paused (see [Addons that do not answer in time](#addons-that-do-not-answer-in-time)).
- **TV catalogs too large or too slow:** a TV catalog whose whole list is larger than 8 MiB or slower than 15 seconds, and that offers from 1 to 30 genres, its sections, is read one section at a time instead, for a day, each answer smaller and quicker. One that offers more than 30 genres is read whole only, unless it requires a genre: that one is always read by its first 30 genres (see [TV catalogs with sections](live-tv.md#tv-catalogs-with-sections)).

### How much of an answer Polyfin reads

An answer may weigh up to 8 MiB once uncompressed; a larger one is an invalid response. Within an answer, Polyfin reads each list up to a number of entries:

| List | Read |
|---|---|
| A title's streams, or its subtitles | The first 5,000 |
| A catalog page's titles | The first 50,000 |
| A title's videos: a series' episodes, a channel's programmes | The first 50,000 |
| Any other list of a title or a stream, such as genres, cast, trailers or trackers | The first 2,000 |

- **Longer lists:** a list is cut at its number, and the answer is not refused. The title keeps its first versions, the series its first episodes, and the next catalog page is asked from where the cut one ended.
- **Lists within lists:** the lists of one answer together are also bounded by the memory their entries take, 8 MiB for streams or subtitles and 32 MiB for a catalog page or a description. That is more than 8 MiB of real titles decode to, so it only cuts answers made of nearly empty entries.
- **Empty entries:** a stream that tells nothing, with no link, name or text, is left out. So is a subtitle without a web address. A stream Polyfin cannot play but that says something, such as an addon's notice, is kept (see [Which streams play](#which-streams-play)).
- **Long texts:** a name is kept up to 1 KiB and an overview up to 64 KiB, cut between two characters. Names are those of titles, episodes, collections, catalogs and addons, and also genres, people and their roles, trailers, a title's other short texts such as its status, language, dates and age ratings, and a stream's name, title, file name and binge group; overviews are those of titles, episodes, streams and addons. A list of names given as one text, such as `"cast": "A, B"`, is read up to 2,000 names as a list is. A name or an overview stored before this bound stays as it was until its addon describes the title again.
- **Long addresses:** an address is never cut, as a cut one would lead elsewhere. One longer than 16 KiB, more than web servers take in a request, is left out: a title's poster, background, logo or season poster, an episode's thumbnail, a person's photo, a trailer, an addon's logo, and a stream's link, web page, YouTube video, NZB link, info hash, tracker or subtitle. A stream left with nothing to tell is then left out as an empty one is.

### What the log and Health say

An addon that answers with an error was reached. The log and **System › Health** tell what it answered:

| The addon | Health says | The log's error |
|---|---|---|
| Answers `401`, `403` or another error but `404` and `429` | refused the request | `addon refused the request: HTTP 403`, with the addon's reason when it gives one: `addon refused the request: HTTP 403 (Unavailable)` |
| Answers `429`, or `503` with `Retry-After` | asked to slow down (too many requests), for a request a user waits for or a check; a request of background work refused so only paces that work (see [How Polyfin paces addons](#how-polyfin-paces-addons)) | `addon asked to slow down: HTTP 429`, or `addon asked to wait: HTTP 503, retry after 30s` |
| Answers `500` or another server error | answered with a server error | `addon failed: HTTP 502` |
| Cannot be reached | could not be reached | `addon unreachable: ...` |
| Does not answer in time, or does not finish setting up its secure connection in that time: 30 seconds for streams, 15 for anything else | did not answer in time | `addon did not answer within 30s`, or `within 15s` |

The reason of a refusal is the `error` or `message` of the addon's JSON answer. A short plain-text answer is the reason too. Polyfin puts it on one line and cuts it at 120 characters. It replaces with `<redacted>` anything that looks like an address, a token or a key.

Other places that tell of a failure:

- **Libraries:** a library whose addon fails shows nothing in the apps. The log tells each such request as `Browsing failed`, with the addon's name, the catalog and the error: `addon=Songs catalog=top error="addon refused the request: HTTP 403 (Unavailable)"`.
- **Music search:** a music addon whose search fails logs `A music addon could not search`, with its name. The apps get the other addons' results.
- **The Check button:** **Check**, in **System › Health**, asks for the manifest only. An addon that answers its manifest but refuses its catalogs or searches shows as answering, until the apps ask it for them again. A failed check is a warning at once, where other requests need two failures in a row (see [Addon failing](health.md#addon-failing)). **Check all** asks every addon for its manifest in the same way, a server's addons one after the other (see [Health](health.md)).

### When an addon refuses Polyfin

A refusal comes from the addon, or from the site behind it. Polyfin cannot change it. Common causes:

- the token in the addon's address has expired;
- the addon refuses requests from servers;
- the addon refuses apps other than its own.

Check that the same address works in the addon's own app, on the same network as Polyfin. Or ask the addon's author.

Some addons serve only their own app. That app adds to each request an access key, which its account server gives signed-in users only. Such an addon answers its manifest, and refuses everything else, usually with `403`. Polyfin cannot use it, and does not pose as another app.

### Testing an addon outside Polyfin

Ask the addon for a search or a catalog from the Polyfin machine, as Polyfin asks. Put the addon's address, up to `/manifest.json`, in place of `<address>`:

```
curl -i -A "Polyfin/<version>" "<address>/search?q=test"
curl -i -A "Polyfin/<version>" "<address>/catalog/movie/top.json"
```

- The first line is for an Eclipse addon.
- The second is for a Stremio addon, with a type and a catalog its manifest lists.
- For an address with a `?` part, put that part after the resource. For an Eclipse addon, join it with `&` to the addon's own parameters.

A `200` with results means Polyfin gets them too. A `401` or `403` shows the addon's reason in its body.

## Addon request limits

Public addons limit how many requests one server may send them. Polyfin keeps to their limits when it reads catalogs, and paces the requests it sends on its own.

### Addons that ask to wait

Public addons limit how often one server may ask them. Polyfin keeps to what they ask:

| Rule | What Polyfin does |
|---|---|
| At most 8 pages at once | Asks one addon's server for at most 8 catalog pages at a time, over all listings, refreshes and users. The others wait their turn. |
| The wait it asks for | After "too many requests" (HTTP 429), or 503 with `Retry-After`, asks for no catalog page until the wait (`Retry-After`) ends, 15 minutes at most. |
| No `Retry-After` | Waits 5 seconds, then twice as long each time it refuses again after a wait. |
| Failed refreshes | A page whose refresh failed, for any reason, is not read again for a minute. The page kept shows meanwhile. |

- **Shared limit:** users' own copies of an addon, and the addons one server serves, share its 8.
- **TV catalogs read by section:** the pages of each section are catalog pages like any other: they share the 8 and wait as the addon asks. A catalog has 30 sections at most, and a section never read lists no channels while its addon's server waits (see [TV catalogs with sections](live-tv.md#tv-catalogs-with-sections)).
- **Searches** are not counted. A search asks each search catalog once a term, and searches are bounded where they are made.
- **Requests under way:** those sent before it refused still get their answers. The others are not sent.

While Polyfin waits:

- The pages kept still show, and none is read again.
- A page never read, such as another genre or a page further down, cannot be listed. A listing shows the titles before it as the whole listing, and its total counts them only.
- A listing that would start past them fails as before, and so does a library whose first page was never read. Apps show their error.
- Once the wait ends, the next visit reads the rest.
- Searches are still asked, one request a term. [Local folders](unmatched-files.md#failed-searches) wait as the addon asks.
- **Watchlist checks:** they ask no stream of an addon whose server waits. A check the addon answers "too many requests" starts its server's wait too (see [Now available and Still waiting](tracking-imports.md#now-available-and-still-waiting)). Title pages and playback ask for streams as before.

What the log and Health say:

- The log says once, at Info, that the addon asked to wait. It names the catalog, the page (`skip`, `genre`) and the wait: `An addon asked to wait: no catalog page is asked of its server until the wait ends`.
- With **Detailed log (to diagnose a problem)**, each refresh that failed otherwise says which page.
- **System › Health › Addons** shows the addon refused, when a user's request was, as "asked to slow down (too many requests)" until the wait ends or one of its requests goes through. Every addon of that server says "Its server asked to wait until" the end of the wait.

The same is true of a page that cannot be read for another reason, such as a server error: a listing shows the titles before it. A longer **Refresh catalogs after (minutes)** has an addon asked less often.

**Compared with Jellyfin**

- A Polyfin listing may lack titles because a remote source refused them. Jellyfin lists its own database, so its listings never do. Polyfin's count then covers only the titles it could read, so that apps page through what is there rather than ask for titles it cannot give.

### How Polyfin paces addons

Besides what users open, Polyfin asks addons for streams and descriptions on its own:

- the titles of Continue Watching and Next Up, listed ahead;
- the first titles of the other home rows, listed ahead within each addon's own bounds (see [Preparing playback in advance](reading-the-sources.md#preparing-playback-in-advance));
- the next episodes, prepared or preloaded;
- the Watchlist checks;
- descriptions read again, or in a user's language;
- the titles of an Xtream account described in the background (see [Describing titles in the background](iptv-movies-and-series.md#describing-titles-in-the-background));
- links renewed for scrubbing images;
- the second and third requests that follow each stream answer (see [Title pages](versions.md#title-pages)).

Some addons limit how many requests one address may send, commonly 10 stream requests per 15 seconds and 15 descriptions per 5 seconds. They answer the others with a notice, often with HTTP 200, not 429. So these background requests take their turn, by the server an addon is reached at. Its users' own copies, and the other addons it serves, share that turn.

| Requests | At once, at most | None while |
|---|---|---|
| Background streams | 2 | 8 stream requests went to the server in the last 15 seconds |
| Background descriptions | 2 | 12 descriptions were asked of the server in the last 5 seconds |
| Ratings looked up for a limited user's listing | 4 | the server asked Polyfin to wait (see below) |

- **In order:** background requests take their turn in the order they came. The requests asked again after an answer wait behind the others: a title's first answer comes before another title's longer one.
- **Users first:** what a user waits for is never queued: opening a title, playback info, a play. It is sent at once, joining a request for the same title already under way. It counts in these figures, which leave it room below such limits.
- **Ratings for limited users:** the descriptions a limited user's listings ask for their ratings (see [Ratings looked up for limited users](user-limits.md#ratings-looked-up-for-limited-users)) have a lane of their own: the listing waits a few seconds for them, so they neither wait behind background requests nor are held to their figures, but go 4 at a time to each server. They count in those figures, as what users open does.
- **No double asking:** a background request that waited uses the answer a user's request brought meanwhile.

After a refusal for its rate, an addon's server gets no background request for a while:

- **Refusals that count:** HTTP 429, 503 with `Retry-After`, or notices alone that say so ("rate limit", "too many requests"), including a description written as a title.
- **The pause:** as long as `Retry-After` asks, 15 minutes at most. Without it, a minute, when the refused title is asked again anyway.
- **Meanwhile:** requests users wait for are still sent. The ratings limited users' listings look up are not: they wait for the pause to end, or are looked up by a later listing. Watchlist checks skip the addon, and check its titles at their next hour.
- **The log:** it says once per pause, at Info, `An addon refused a request for its rate: Polyfin's background requests to its server pause`, with the addon and the wait.
- **Health:** **System › Health › Addons** shows the pause until it ends, the notices the addon's answers carried, rate limits marked, and its requests of the last hour and day by origin, so that a limit background work reaches shows at a glance (see [What Health shows](health.md#what-health-shows)).

An addon that answers a title with nothing to play, an empty answer or notices that are no refusal, such as the summary of an addon that gathers other addons, gets no background request for that title for an hour, then 2, 4, 8, 16 and 24 hours after each further such answer. Opening or playing the title starts the waits again (see [Title pages](versions.md#title-pages)).

There is nothing to set. An addon without limits only has Polyfin's background work spread over a few more seconds. A home page with 20 titles of Continue Watching and Next Up has them listed within about half a minute from one such addon, with their follow-ups after.

### Addons that do not answer in time

An addon that leaves 3 requests for streams in a row unanswered within 30 seconds, background requests and users' alike, has its server's background requests paused. An addon gathering other addons' streams that waits for one that no longer answers would otherwise be asked again by every listing ahead, and ask its own addons again each time, until they refuse it.

- **The pause:** 5 minutes, then twice as long each time 3 more go unanswered after a pause: 10, 20, then 30 minutes at most. The requests under way when it started count for nothing.
- **Lifted:** by the server's first answer to a stream request, even a refusal. The next run of timeouts pauses 5 minutes again.
- **Meanwhile:** as after a refusal, users' requests still go: opening a title, a play, **Ask addons again**, **Try again**, [Refresh metadata](jellyfin-compatibility.md#refresh-metadata) and **Analyze now**. Background descriptions from the server wait too, and watchlist checks skip the addon.
- **Health:** a warning names the addon and when the pause ends, with a link to its page (see [Addon not answering in time](health.md#addon-not-answering-in-time)).
- **The log:** it says once per pause, at Info, `An addon did not answer requests for streams in time: Polyfin's background requests to its server pause`, with the addon and the wait.

Continue Watching and Next Up listed ahead asked an addon that never answers 8 times a minute, as fast as the pace lets them. They now ask it 4 times, then wait for the pause to end.

What to do: if the addon gathers other addons' streams, turn off there the one that no longer answers, or lower how long it waits for them. Otherwise, turn the addon off.

## The order of sources

The order of **Content › Sources** comes first. Each user's own addons follow, in their order under **My sources**. This order decides:

- which addon describes a title: the first that knows it;
- the order of the addons' subtitles;
- the order of search results;
- the order of a title's versions, addon after addon. **Order versions by**, in **Settings › Version choice**, can say otherwise (see [Version order](versions.md#version-order)).

## Languages

A title's name, overview and images come from the addon that describes it. They are in the language set on that addon's configure page, which lives in its manifest address.

To let users read titles in their own language:

1. Add the same metadata addon once more for each language.
2. Configure each copy in its language, on the addon's configure page.
3. Name the language in **Language of its descriptions**, on the copy's page under **Content › Sources**. It is **None** by default.

Leave **Language of its descriptions** at **None** on the metadata addon the server had first, the one the copies come from. Do so whatever language its configure page sets, even one that is not the server's. Name a language only on the extra copies. The addons left at **None** give every user the titles' facts and episodes.

Each user then picks a **Metadata language** among those languages, under **My account › Languages**. An administrator can set it on the user's page under **Users** (see [Users](watch-state.md#metadata-language)). **The server's** is the default.

### What a user with a language sees

- **Title pages:** the description of the server's addon in that language. That is the name, overview, poster, backdrop and logo, and the episodes' names, overviews and images.
- **Lists:** libraries, collections, smart lists, search results and home rows show the name and poster in that language, once Polyfin keeps that description. Until then, they show the catalog's. Polyfin reads the descriptions in the background, a few at a time.
- **Search:** it also asks the search catalogs of the addons in that language, so a title is found by its name in that language too.
- **Titles with no description in the language:** they show the server's description.
- **Parental control:** users under parental control or blocking genres get their language too.

What does not change:

- A title's genres, ratings, people, versions, subtitles and identifiers stay those of the addons without a language. The first is the one whose catalog listed it.
- A title's age rating is the one for the server's **Rating country**, whatever the users' languages and whatever country the addon itself was set up for: Polyfin picks it among the ratings the addon gives (see [Rating country](user-limits.md#rating-country)).
- Genre pages, blocked genres, parental control, hidden titles and smart lists judge every user alike.
- Library names stay the administrator's, and generated images keep them.

### Addons with a language

- An addon with a language describes titles for the users of that language only. This holds even when its catalogs are libraries, unless no addon without a language describes them.
- An addon with a language and no library of its own only describes titles.
- Only the server's Stremio addons take a language.

When no addon without a language describes a title, the addons with a language describe it for every user, facts and episodes included. Those in the user's language come first, then the order of the sources. Search, people search and similar titles work the same way: when no addon without a language offers the search or catalogs they need, the addons with a language serve every user.

So a server whose metadata addons all have a language works as if they had none. **System › Health** warns about it (see [Health](administration.md#health)). Where an addon without a language describes the title, none of this applies.

Each language costs one more request per title. The addon in that language is asked once for each title opened or shown. Its descriptions are kept and refreshed as every description is (see [Catalog pages](addons-and-libraries.md#catalog-pages)). Catalogs are read once, whatever the languages.
