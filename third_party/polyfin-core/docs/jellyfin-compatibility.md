<a id="jellyfin-compatibility"></a>

# Jellyfin apps

This page is for people who watch Polyfin in a Jellyfin app, and for the administrators who set those apps up. Polyfin targets the Jellyfin 12.4 API, so standard Jellyfin apps sign in, browse, search and play. The page lists the compatible apps, how they sign in and find the server, what they get from Polyfin, and the Jellyfin features Polyfin does without. App developers find the details in [Jellyfin API notes](jellyfin-api.md).

## Compatible apps

Polyfin targets the apps that connect to a Jellyfin server, including:

- Infuse
- Swiftfin
- Findroid
- Streamyfin
- Nuvio
- Strand
- Odin
- VidHub
- Official Jellyfin apps
- Moonfin
- Kodi

Apps reach Polyfin at its address, such as `http://192.168.1.10:8096`. They also reach it under `/jellyfin` at that address, such as `http://192.168.1.10:8096/jellyfin`, where a Jellyfin server behind a reverse proxy often lives: given an address without a path, some apps try it there first. Under `/jellyfin`, in any letter case, the Jellyfin API, its WebSocket at `/jellyfin/socket` and the web player at `/jellyfin/web/` answer as at the root. The admin app, `/healthz` and `/readyz` are at the root only.

## Signing in to apps with Quick Connect

Jellyfin apps ask for a name and a password, never for a code. An account with [two-step sign-in](sign-in-and-security.md#two-step-sign-in), and an administrator while **Require two-step sign-in for administrators** is on, signs in to them with Quick Connect:

1. In the app, choose Quick Connect on the sign-in screen: it shows a 6-digit code.
2. Sign in to the admin app, with the password and the code of your authenticator app, and enter the app's code on the **Quick Connect** page: in the top bar for members, in the account panel for administrators. A member may also type it in the **Quick Connect** box of their **Home**, which opens that page with it.
3. Check the device the page shows, confirm it is you, and approve it (see [Approving a device](#approving-a-device)).
4. The app signs in as you.

**Allow Quick Connect**, in **Settings › General**, must stay on. Typing the password in the app is refused as a wrong password is, and counts as one toward the client's failed attempts, so that the answer never tells whether the password was right. The apps signed in before two-step sign-in was turned on stay signed in; sign them out under **My account › Devices** if needed. API keys made by administrators keep working. See also [Jellyfin apps](sign-in-and-security.md#jellyfin-apps) under two-step sign-in.

A code is approved once, as in Jellyfin, which refuses a request already authorized: approved, it waits no more on the **Quick Connect** page, and nobody else can take it. The page also takes the 8-digit codes of Silo's TV apps (see [Signing a TV in with a code](silo-apps.md#signing-a-tv-in-with-a-code)).

### Approving a device

The **Quick Connect** page shows the device that waits with a code before anyone approves it:

- **Names:** **Device** and **App** are what the device says of itself. Anyone who reaches the server can ask for a code under any name.
- **Address:** where Polyfin saw the device ask from, marked **Your address**, **Your local network** or **Another network**. A device on another network than yours comes with a warning: approve it only if you started the sign-in yourself, on a device in front of you.
- **Web page:** when a web page asked rather than an app, as a site open in your browser can, the page shows its address, such as `https://www.example.com`, or **A page that hides its address**, with a warning: Polyfin's [browser script](browser-script.md) never asks from a web page, so this is not its code; do not approve it unless you are sure who asked. Polyfin's own pages, at the address the request reached or at the **Public address**, apps and browser extensions show none. Behind a reverse proxy that rewrites `Host`, set the **Public address**, or the web player's own sign-ins show as a web page (see [Reverse proxy](reverse-proxy.md#https-and-the-public-address)). A web page cannot ask under a Polyfin name, spaces, invisible characters and letter case aside: Polyfin refuses it.
- **Links:** a link or a QR code that carries a code, as the one of Silo's TV apps does, opens the page on that device and approves nothing. **Approve and sign in this device** comes once you typed the code the device shows, on the page or in the **Quick Connect** box of a member's **Home**.
- **Two-step sign-in:** an account with it confirms each approval with a code of its authenticator app, a recovery code or its password, since the device signs in without the second step. Other accounts are not asked for their password: an account that signs in through an identity provider may have none.

Polyfin bounds what Quick Connect takes:

- **Wrong codes:** a code no device waits with counts as a wrong password does, toward the failed attempts of the user who entered it and of their address (429 once too many). The page, Jellyfin apps and Silo's apps count them together. A device that waits keeps waiting.
- **Refused codes in the log:** a code the page refuses shows **No device is waiting with this code**. Polyfin logs it at the `info` level as `A Quick Connect code was refused`, with the user, their address and a `reason`, such as `expired or unknown`, `already approved` or `denied or taken back`, named as for sign-ins (see [When a device keeps showing its code](#when-a-device-keeps-showing-its-code)), never with the code. The codes refused to the web player's own Quick Connect page and to Jellyfin apps that approve one are logged alike.
- **Requests:** an address holds 5 requests at a time, an IPv6 address counted by its /64, and a device one. A new request takes the place of the device's last one, or of the address's oldest. Polyfin keeps 1,000 requests in all, and the oldest gives way to a new one: no request is refused because others wait.
- **The secret signs in:** a device that asks for a code receives a secret with it, which no page shows. Once the code is approved, the first device to sign in with that secret is signed in, as itself: Jellyfin for Android TV asks for the code under one device identifier and signs in under another. Until the request expires, that device signs in again with the secret, after a network error for instance, and no other device does.
- **Password change:** a new password signs the account out everywhere, and takes back what the account approved: a device approved before signs in no more with that approval, and asks for a new code. So does disabling the account.

**Compared with Jellyfin**

- Jellyfin has no second step of its own. Polyfin keeps Jellyfin's sign-in as it is for the apps, and asks for the code in the admin app only.
- The web player's own Quick Connect page, and Jellyfin apps that approve a code, send the code alone, as on Jellyfin: the device's address, the typed confirmation and the two-step confirmation are the admin app's. The bounds above hold for them too.
- Jellyfin signs in whoever sends an approved secret, as the device that asked for the code, each time until the request expires. Polyfin signs in the device that sends the secret first, as that device, and then only it.

API details: [Quick Connect for two-step accounts](jellyfin-api.md#quick-connect-for-two-step-accounts).

### When a device keeps showing its code

A device that keeps showing its code once approved, such as Jellyfin for Android TV with "Unable to connect to server" under it, had its sign-in refused, or got no answer within the 30 seconds it waits. Polyfin logs each refusal at the `info` level, at most once a minute for one reason and address, an IPv6 /64 counted as one address, as `A Quick Connect sign-in was refused`, with a `reason`:

- `expired or unknown`: Polyfin no longer holds the request. It lasts 10 minutes, gives way to a newer one of its device or address (see the bounds above), and ends when Polyfin restarts or when **Allow Quick Connect** is turned off.
- `not approved yet`: the device signed in before anyone approved its code.
- `denied or taken back`: the approver's password changed or their account was disabled since, or one of Silo's TV apps had its code turned down.
- `canceled by the app` or `already used`: the request of one of Silo's TV apps, canceled, or used once already.
- `approved for another device`: another device signed in with the secret first.
- `account removed`, `account refused` (disabled, or past its end date) or `network refused` (no remote access, from outside the local network).
- `Quick Connect is off`: **Allow Quick Connect** is off.

A poll of a request Polyfin no longer holds logs `A Quick Connect poll was refused`, with `expired or unknown`, and a poll while **Allow Quick Connect** is off logs it with `Quick Connect is off`. A sign-in that takes longer than 30 seconds is not refused: the device is listed as signed in while the app still shows its code. Start Quick Connect again on the device once the server answers quickly.

## Finding servers on the local network

Jellyfin apps that look for servers on the local network list Polyfin, so its address does not have to be typed: see [Local network discovery](https-and-networking.md#local-network-discovery), and for Docker [Let apps find Polyfin on the local network](installation.md#let-apps-find-polyfin-on-the-local-network).

**Compared with Jellyfin**

- Apps list Polyfin as they list a Jellyfin server with its auto discovery on. **Answer local network discovery**, in **Settings › General**, is on by default, as Jellyfin's is, and **Address on the local network** plays the part of Jellyfin's `PublishedServerUrl`.

API details: [Local network discovery for apps](jellyfin-api.md#local-network-discovery-for-apps).

<a id="the-jellyfin-app-for-android-s-integrated-player"></a><a id="the-jellyfin-app-for-androids-integrated-player"></a>

## The integrated player of the Jellyfin app for Android

The Jellyfin app for Android plays videos with its integrated player, or with the web player in its web view when its "Video player type" setting says "Web player". Its integrated player, from app version 2.4.0 on, plays a version as it is (direct play), from a local folder, a network share, an addon's link or a torrent, as it plays a file of a Jellyfin server: seeking, resuming, playback reports, Now playing and its bandwidth work as for other apps. A disc, an HLS or DASH version and Live TV channels play over Polyfin's HLS.

**Compared with Jellyfin**

- Jellyfin describes its own files as `Protocol` `File` ([BaseItem.cs, line 1231](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Controller/Entities/BaseItem.cs#L1231); [MediaSourceManager.cs, lines 240 to 260](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/MediaSourceManager.cs#L240-L260)), and Polyfin describes its versions so to that player alone.
- Other apps, the web player in the app's web view among them, get `Protocol` `Http` with Polyfin's signed `Path`: the web player needs that address for the grant, the relay and the volume boost.
- A Jellyfin `.strm` item with an http link is `Http` on Jellyfin, and that player fails it, as its developers note ([jellyfin-android #1443](https://github.com/jellyfin/jellyfin-android/issues/1443)). A `.strm` file of a Polyfin folder is described as its other versions are, and plays there as an addon's link does (see [.strm files](local-folders.md#strm-files)).

API details: [Android integrated player for apps](jellyfin-api.md#android-integrated-player-for-apps).

## Infuse

At its Original quality, Infuse plays a version's file as it is (direct play), whatever the server answers, and shows the subtitle tracks inside the file itself, ASS styling included, in its default mode and in Library Mode alike. Polyfin answers it so in both modes: the version plays as it is, each subtitle track inside the file stays in it for Infuse, and subtitle files, those beside a local file and an addon's included, are offered as files, as before. Polyfin reads no subtitle track out of the file for it, and prepares no conversion when the version plays as it is.

- **Picture subtitle files:** a PGS or VobSub file beside a local file, which the user's subtitle preferences pick, is left out of the answer for Infuse rather than burned into a conversion: the version still plays as it is, and Infuse 8.5.11 fetched the PGS file and showed it itself.
- **Transcoding:** a request for a lower quality than Original, with a lower bitrate or with direct play turned off, is answered as for other apps, with a conversion.
- **Limits:** a version above the user's bitrate limit or taller than their quality group (see [Playback and access limits](user-limits.md#playback-and-access-limits) and [Quality groups](user-limits.md#quality-groups)), a disc read from its input, and every version of a user who has their sound converted (see [Louder sound for one user](loudness.md#louder-sound-for-one-user)) are answered as for other apps, with a conversion. If Infuse asks for the file anyway, it is refused above the user's bitrate limit or quality group, as for every app, and a user who has their sound converted hears it as the file has it.
- **Downloads:** Infuse's downloads are answered as other apps are.

API details: [Infuse for apps](jellyfin-api.md#infuse-for-apps).

## What apps get

Jellyfin apps get the rest of what they ask a movie, series and Live TV server for.

### Title pages

A title's page opens as soon as its description is ready, with the versions Polyfin already knows, even from lists that expired, while it asks the stream addons without a current list in the background. The web player adds their versions as each addon answers. Other apps show the versions known when the page opened, and get them all when the user presses Play or opens the page again. See [Title pages](versions.md#title-pages).

API details: [Version list progress for apps](jellyfin-api.md#version-list-progress-for-apps).

### Ratings

With the **MDBList API key for ratings**, in **Settings › Content**, `CommunityRating` carries a movie's or series' IMDb rating from MDBList (0 to 10) and `CriticRating` its critics' score or audience score (0 to 100), as **Critic rating shows** chooses; an administrator's edit still wins. Listings that fit on one page, addons' collections read whole among them, sort by `SortBy=CriticRating` as by `CommunityRating`, titles without one first. Smart lists keep their own order (see [Smart lists](smart-lists-and-search.md#smart-lists)), and playlists theirs unless asked for a sort (see [Playlists](watch-state.md#playlists)). See [Ratings](collections-people-and-ratings.md#ratings).

API details: [Ratings for apps](jellyfin-api.md#ratings-for-apps).

### Volume between songs

With **Even the volume between songs** on, in **Settings › Content** (the default), songs (`Audio`) and albums (`MusicAlbum`) carry `NormalizationGain`, in dB relative to -18 LUFS, in listings and details, once it is known, as on Jellyfin 10.9 and later: the ReplayGain tags of local songs, else their measured loudness (see [Volume between songs](music.md#volume-between-songs)). The stream itself is not changed: apps apply the gain, the song's or the album's as their playback settings choose, and an app that ignores it plays unchanged. The web player takes a song's from the list it plays from, and its album's from the album's details. Music libraries' `LibraryOptions` report `EnableLUFSScan` as measuring is set for their songs. Off, no item carries a gain and nothing is measured.

### Libraries left out of the web player menus

In **Content › Libraries**, **Hide from the web player's top bar** lets an administrator leave any of the server's libraries out of the web player's menus, and each user any of their own: its top bar, the bar's **More** menu and its side menu. The library keeps its row on the home screen, and other apps keep listing it. Live TV catalogs have no such option: their channels go to Live TV.

API details: [Library menu visibility for apps](jellyfin-api.md#library-menu-visibility-for-apps).

### Libraries shown as movies and shows

Apps that list only movies and series, or open a folder as a series, see a library of other videos as movies and series with **Show as** **Movies and shows** in **Content › Libraries**, or as a movies library with **Movies**: see [Other videos as movies and shows](addons-and-libraries.md#other-videos-as-movies-and-shows) and [Show as](addons-and-libraries.md#show-as).

**Compared with Jellyfin**

- Jellyfin never changes a library's type once it is made: it is a `<type>.collection` file written when the library is added ([LibraryManager.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/LibraryManager.cs#L3807-L3849)), and no endpoint or field of the library editor changes it. A type changes by removing the library and adding it again. Polyfin's choice goes further.
- A library made without a content type, the web player's mixed movies and shows, has no `CollectionType` ([LibraryManager.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/LibraryManager.cs#L3844-L3849)), as such a library.
- `/Shows/{id}/Episodes` answers 404 for an item that is not a series ([TvShowsController.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/TvShowsController.cs#L261-L264)), as for a folder of home videos.

API details: [Libraries shown as movies and shows for apps](jellyfin-api.md#libraries-shown-as-movies-and-shows-for-apps).

### Continue Watching and hidden titles

Jellyfin apps have no button to take a title off Continue Watching without marking it played or unplayed, to take a series off Next Up while keeping what was watched, nor to hide a title from one's lists: Jellyfin 12.4 has none of these. The web player gets them in its ⋮ menus, and the admin app's **My account** lists them for the other apps (see [Watch state](watch-state.md#watch-state)). Apps see the result at their next refresh: the title is gone from `/UserItems/Resume`, a series taken off Next Up from `/Shows/NextUp` but when asked for alone (`seriesId`), and a hidden title from every listing; it still opens by its identifier. Apps that keep the live connection (WebSocket) open are told of a `UserDataChanged` for the item, as for any other change.

API details: [Continue Watching, Next Up and hidden titles for apps](jellyfin-api.md#continue-watching-next-up-and-hidden-titles-for-apps).

### Upcoming in a library

The Upcoming tab of a TV library in the web player lists the coming episodes of the series the user follows within the library, and those of the library's first series, followed or not. The Upcoming row of the home screen lists the followed series only (see [Watch state](watch-state.md#watch-state)).

**Compared with Jellyfin**

- Jellyfin lists every episode under the library aired from yesterday on, whoever follows its series ([TvShowsController.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/TvShowsController.cs#L138-L181)). Polyfin looks at the series the user follows within the library and at the library's first 50 series, its first catalog page, as each series needs its description from its addon.

API details: [Continue Watching, Next Up and hidden titles for apps](jellyfin-api.md#continue-watching-next-up-and-hidden-titles-for-apps).

### Home screen sections

In the web player's **Settings › Home**, each user can untick, for a library, "Display in home screen sections such as 'Recently Added Media' and 'Continue Watching'" ([`homeScreenSettings.js`](https://github.com/jellyfin/jellyfin-web/blob/v12.4/src/components/homeScreenSettings/homeScreenSettings.js#L354-L368)). The web player then leaves the library's latest row off the home screen, and, as in Jellyfin 12.4, Next Up and Continue Watching leave out the titles only such libraries list, an episode going with its series ([`TVSeriesManager.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/TV/TVSeriesManager.cs#L71-L74), [`ItemsController.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemsController.cs#L953-L961)). A title another library lists too, such as a show a local folder holds (see [Titles your catalogs list too](local-folders.md#titles-your-catalogs-list-too)), stays. The library itself still opens, and other users are not affected.

- Asked within a library or for one series, as a library's or a series' page asks, Next Up and Continue Watching list its titles all the same, as in Jellyfin.
- The latest titles some apps ask for without naming a library, such as the rows Jellyfin for Android TV adds to the TV's home screen, leave out such libraries too, as in Jellyfin.
- Jellyfin knows every library that holds an item. Polyfin knows, without asking an addon, the library a title is filed under, the local folders that hold it, and the catalog pages it keeps: a title a catalog lists on a page no one opened since the pages were last kept counts as the other libraries' only. A title filed under none of the user's libraries, such as one found by a search, stays.
- A movie or show that several catalogs list stays filed under the library of the catalog that listed it first, whose addon describes it first, as long as that catalog lists it. Polyfin counts a title as no longer listed once it has not seen it in the catalog for 180 days, or no one has read the catalog for 30 days; the next catalog listing it then takes it. A local folder, an IPTV source, or a catalog that only found the title by a search takes it as before, and other videos follow the catalog that listed them last.

API details: [Home screen sections for apps](jellyfin-api.md#home-screen-sections-for-apps).

### Profile pictures

A user changes their own profile picture from their app; an administrator can change anyone's.

- Polyfin accepts a JPEG, PNG or WebP picture of up to 5 MB and keeps it in the database.
- It is scaled down to 512 pixels and stored as JPEG, or PNG when it is transparent.
- A picture whose decoding or scaling down would take more than 160 MB of memory is refused, as a file that is no picture is. A photo of 20 million pixels (5,472 by 3,648) is within that, and so are a progressive JPEG of 8 million pixels, a PNG of 16 bits a channel of 12 million and a lossless WebP of 1,600 by 1,600. Decoding a lossless WebP may take up to 147 MB whatever its size, for the tables it is decoded with. Polyfin scales one picture at a time; the others wait their turn.
- It shows in users, sign-in screens and sessions, and on the admin app's **Users** page.

API details: [Profile pictures for apps](jellyfin-api.md#profile-pictures-for-apps).

### Search and sort in apps

Search, suggestions and some sorts answer from the addons' catalogs, so they differ a little from a Jellyfin server's:

- **Search hints:** they come in a fixed order. Movies and series the addons find come first, then other videos, then episodes known by name, then music, then people.
- **Ranking:** within each kind, titles and music come by how their name matches the search, the name itself first, then the names that start with it, whichever addon found them (see [Order of results](addons-and-libraries.md#order-of-results)). Found artists come so too. Jellyfin also ranks a name that starts with the search as a whole word before one that starts with it otherwise; Polyfin keeps the addons' order there.
- **Titles kept:** a search also finds the movies and shows Polyfin keeps from the addons' catalogs, as libraries and home rows listed them, without asking any addon (see [Titles Polyfin keeps](addons-and-libraries.md#titles-polyfin-keeps)).
- **Late addons:** Polyfin answers within a few seconds without waiting for a late addon, music addons included, so the same search may find more a moment later. An addon that held a search is left out of searches for 5 minutes (see [Searching music](music.md#searching-music)).
- **Movies not out yet:** with **Wait for the digital release** on, a search doesn't find a movie that isn't out at home yet (see [Movies waiting for their digital release](smart-lists-and-search.md#movies-waiting-for-their-digital-release)).
- **The web player's search page** shows its results once every search it sent has answered, the music artists' search first: a slow music addon delays the movies too, by 3 seconds at most while another one answers.
- **Suggestions:** before anything is typed, the web player suggests the user's favorite and liked titles, then titles from the top of each library.
- **At random:** a library listed at random draws among its first 100 titles, or up to 500 when an app asks for more. Each draw is kept for 2 minutes.
- **Rows across libraries:** home rows that list the whole server, such as Odin's rows, Swiftfin's Recently Added and the top of Streamyfin's home, show the titles of the first page of each library, narrowed and sorted as the app asks. Sorted by date added, the titles that came into a catalog's first page lately come first. A grid of the whole server sorted by name, such as the Movies and TV Shows tabs of Swiftfin's Apple TV app, stays empty: the top of each library would pass for the whole catalog.
- **Series by date:** "Date Episode Added" orders series by their latest aired regular episode, and "Date Played" by the last episode the user played through.
- **Sort menu:** a library of an IPTV source's movies or series, or of a local folder, sorts by Name, Date added, Release date, Year, Community rating and Runtime across all its pages. A library of an addon's catalog shows the catalog's order for Name, since apps send the same request for their default and for Name; Name descending sorts by name, and the other sorts sort the titles read of the catalog, more as the rest is read in the background (see [Addon libraries sorted for apps](jellyfin-api.md#addon-libraries-sorted-for-apps)).
- **Genres:** a library whose catalog offers no genre filter offers the genres of its first 100 titles, and its filter keeps those of its first titles that have the genre chosen, up to 500.

API details: [Search hints](jellyfin-api.md#search-hints), [Search suggestions](jellyfin-api.md#search-suggestions), [Titles at random](jellyfin-api.md#titles-at-random), [Listings without a library](jellyfin-api.md#listings-without-a-library), [Series by their latest episode](jellyfin-api.md#series-by-their-latest-episode), [Stored libraries sorted for apps](jellyfin-api.md#stored-libraries-sorted-for-apps), [Library genres without a genre filter](jellyfin-api.md#library-genres-without-a-genre-filter-for-apps).

### Episode orders

A series' "Display order", set in the web player's **Edit metadata**, shows its seasons and episodes in one of its TMDB episode groups, for every user (see [Episode orders](artwork-and-editing.md#episode-orders)). jellyfin-web offers the orders by type ([`metadataEditor.js`, lines 737 to 754](https://github.com/jellyfin/jellyfin-web/blob/v12.4/src/components/metadataEditor/metadataEditor.js#L737-L754), jellyfin-web 12.4); the admin app chooses among a series' groups by name, and where its specials show.

**Compared with Jellyfin**

- Jellyfin reads the first TMDB group of the type for each episode's metadata, the episodes being numbered in that order by their files ([`TmdbClientManager.cs`, lines 182 to 226 and 286 to 297](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Providers/Plugins/Tmdb/TmdbClientManager.cs#L182-L297), Jellyfin 12.4). Polyfin's addons number episodes as aired, so Polyfin moves them to the group's seasons and numbers, as Jellyfin's mapping reads them: the group's part N is season N, its place N episode N+1. Episodes keep their identity: their identifiers, watch state, tracking and streams are those of the addon's numbers.
- Jellyfin refreshes the series' metadata when its order changes ([`ItemUpdateController.cs`, lines 122 to 133](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemUpdateController.cs#L122-L133)); Polyfin shows the new order at once, from TMDB's groups.
- Jellyfin has no place for the specials of an order, nor a choice among several groups of a type: both are Polyfin's own.

API details: [Episode orders for apps](jellyfin-api.md#episode-orders-for-apps).

### Movie recommendations

For each of the last movies the user played, recommendations give the "Because you watched" titles similar to it. They come from the similar titles of title pages, ordered half by the user's taste once their profile is confident (see [Top picks for you](home-rows.md#top-picks-for-you)), without those already played. With **Similar titles** off there are none.

**Compared with Jellyfin**

- Jellyfin's categories for liked titles and for the people of recent movies are left out: each would cost a search of the addons.

API details: [Movie recommendations for apps](jellyfin-api.md#movie-recommendations-for-apps).

### Remote images

The web player's **Edit images** searches TMDB, while the server has a **TMDB API key**, and the server's metadata addons for an item's images, and keeps the one an administrator downloads as an upload. See [Edit images](artwork-and-editing.md#edit-images).

API details: [Remote images for apps](jellyfin-api.md#remote-images-for-apps).

### Trailers, channels and theme media

Trailer items and plugin channels answer empty lists, as on a Jellyfin server without them. Addons give trailers only with their titles: a trailer on a video site is one of the title's `RemoteTrailers`, and a trailer given as a link to the video is one of its local trailers (see [Trailers](addons-and-libraries.md#trailers)).

The extras, local trailers and theme media local folders keep beside their titles are served as Jellyfin serves them (see [Extras and theme media](naming-and-matching.md#extras-and-theme-media)): each is a `Video` item, a `Trailer` item for a local trailer, or `Audio` for a theme song, with its `ExtraType` (`Trailer`, `BehindTheScenes`, `DeletedScene`, `Interview`, `Scene`, `Sample`, `Short`, `Featurette`, `Clip`, `Unknown`, `ThemeSong` or `ThemeVideo`) and its title, or season, as `ParentId`. No listing holds them; they play, with their own user data, as the title's local versions do.

A local trailer, a local folder's or an addon's, is a `Trailer` item of `ExtraType` `Trailer` and `MediaType` `Video`, as Jellyfin resolves a local trailer's file. The title's details count it in `LocalTrailerCount`, and so do listings that ask for it in `Fields`, and `/Items/{id}/LocalTrailers` lists it. Apps play it from the title's Trailer button through `PlaybackInfo` and the media addresses, as they play the title. An addon's local trailer plays its link as the addon's streams play, relayed or sent to its source.

API details: [Extras and theme media for apps](jellyfin-api.md#extras-and-theme-media-for-apps).

### Media addresses and downloads

Polyfin serves a title's streams, subtitles and fonts for the user its address names. That user's parental control, blocked genres, visible libraries and allowed hours apply.

- **Who plays:** the play session or grant Polyfin signed into the address names the user, else the app's access token.
- **For how long:** a play session or grant stands two days, longer while its play goes on, and only while the device it was given to is signed in. After that the app asks PlaybackInfo again.
- **Downloads:** a title's file download serves its first working version, under the same permissions.
- **Smaller copies:** apps that ask for a smaller copy to download, such as Streamyfin, get one while **Converted downloads** is on (see [Converted downloads](transcoding.md#converted-downloads)).

API details: [Who a media URL plays for](jellyfin-api.md#who-a-media-url-plays-for), [Opening streams and downloading files](jellyfin-api.md#opening-streams-and-downloading-files).

### What items tell apps

Apps decide from an item's fields how to show and open it: its type, whether it is a folder, whether it plays as video or audio, whether it can be downloaded or deleted. Polyfin gives these fields as Jellyfin 12.4 gives them for each kind of item, to a user allowed to download and to one who is not, and its tests compare them with the answers of a real Jellyfin server (see [Jellyfin fixtures](development.md#jellyfin-fixtures)).

**Compared with Jellyfin**

- **Pictures:** an item has the pictures its source gives: an addon's artwork, a collection's picture drawn from its titles' posters, Polyfin's emblems for its own views. Jellyfin also draws pictures from frames of its videos and recordings, and from its titles for folders and libraries.
- **Lengths of other videos:** a video of an addon's catalog of other videos has a length once the addon gives one or a play read it.
- **Deleting playlists:** a playlist tells apps it can be deleted (`CanDelete`) only when the user owns it or is an administrator, who alone may delete it. Jellyfin's listings tell it to the users a playlist is shared with too, though its details do not.
- **Library sizes:** a library of an addon's catalog has no `ChildCount`, as the catalog's size is unknown until it is read whole. The Collections and Playlists views and the recordings folder count what they hold, as Jellyfin's views do.
- **Counts in lists:** series, seasons, albums and artists carry their counts in listings that ask for them once Polyfin knows them, from a description an addon gave lately; a listing asks no addon, so a title never opened shows none. Jellyfin always counts its files.
- **Recordings:** a recording is a `Video`, whatever its programme. Jellyfin 12.4 files a series' episode as an `Episode` under a series and a season of its Recordings library, and any other recording, a movie, the news, sports, a children's programme or one of no category, as a `Movie`: library titles it identifies with pictures and similar titles. Polyfin's recordings have neither, so jellyfin-web would show them worse as movies.
- **Albums and audiobooks:** an addon's album has no `ParentId`, where Jellyfin's sits in its artist's folder. An audiobook the addon gives an album links it in `AlbumId`, as a track does.
- **Programmes:** guide programmes carry `IsFolder` `false` and `LocationType` `FileSystem`, which Jellyfin leaves out, and are `MediaType` `Video` in listings as in their details, where Jellyfin's listings say `Unknown`.

API details: [Recordings and timers for apps](jellyfin-api.md#recordings-and-timers-for-apps), [Playlists for apps](jellyfin-api.md#playlists-for-apps).

### What a streamed play sends

The session of a device playing a version Polyfin streams, over HLS or as one file, carries `TranscodingInfo`, as Jellyfin's does: whether the video and the audio are copied (`IsVideoDirect`, `IsAudioDirect`), the codecs, size, bitrate and audio channels sent, the container, the GPU converting the video, and `TranscodeReasons`. The web player's "Playback Info" reads it to say "Direct streaming" when only the audio is converted, rather than "Transcoding", with the target codecs and the reasons (see [Seeing how a play goes](transcoding.md#seeing-how-a-play-goes)). DLNA devices' sessions carry it too. A version played as it is has none.

**Compared with Jellyfin**

- Jellyfin clears it when its transcode ends; Polyfin keeps the last one for the play session until the play stops, as its encodings stop while the player is idle and start again at its next request.
- `Framerate` and `CompletionPercentage`, FFmpeg's progress, are left out, and `HardwareAccelerationType` only names the GPU of a video conversion, `none` for the processor.

API details: [Streamed play information for apps](jellyfin-api.md#streamed-play-information-for-apps).

### Fallback fonts

Fallback fonts come from `POLYFIN_FONTS_DIR`, its subfolders included; the Docker image ships DejaVu (Latin, Greek and Cyrillic), and more fonts can be mounted there for other scripts, such as CJK. See [Environment variables](configuration.md#environment-variables).

**Compared with Jellyfin**

- Jellyfin reads only the top of its folder.

API details: [Fallback fonts for apps](jellyfin-api.md#fallback-fonts-for-apps).

### Subtitle files

On a user's page under **Users**, the **Access** section's **Can manage subtitles** permission is on for administrators and off for other users. Administrators' apps can set it too. See [users](users.md) and [subtitles](subtitles.md).

- With it, a user can add an SRT, WebVTT, ASS or SSA file to a movie or an episode from their app. Every version then offers that file first among its subtitles.
- Only administrators delete such files, as in Jellyfin.
- Addon subtitles and tracks inside files cannot be deleted.
- The subtitle search stays open to every user, as it lists only what every version already offers. Apps show it only with the permission.

**Compared with Jellyfin**

- The permission is Jellyfin's `EnableSubtitleManagement`.
- Jellyfin's subtitle search is not open to every user.

API details: [Subtitle files for apps](jellyfin-api.md#subtitle-files-for-apps).

### Picture subtitles drawn by the app

When the web player is set to draw PGS subtitles itself, a PGS track inside a Matroska file reaches it as a SUP file, as Jellyfin 12.4 serves its raw file. Polyfin reads the track whole through the file's index, as it does for text tracks, and keeps it for later playbacks. The app reads the file by ranges as it plays.

- A track the index does not list block by block, or larger than 32 MB, is not offered as a file.
- DVD (VobSub) tracks are not offered as files. With **Turn picture subtitles into text** on, their text copies are, once read, as are those of PGS tracks (see below).
- A PGS file (`.sup`) beside a local file reaches the app as it is, by ranges. A VobSub pair beside a local file (`.idx` and `.sub`) is burned in, as Jellyfin 12.4 does: it gives VobSub as a file only extracted as Matroska.

API details: [PGS subtitle files for apps](jellyfin-api.md#pgs-subtitle-files-for-apps).

### Text copies of picture subtitles

With **Turn picture subtitles into text** on, in **Settings › Conversion (transcoding)**, apps get a text copy of each PGS or VobSub track once it is read: see [Picture subtitles read into text](subtitles.md#picture-subtitles-read-into-text).

API details: [Text copies of picture subtitles for apps](jellyfin-api.md#text-copies-of-picture-subtitles-for-apps).

### Rewatching, downmix and ratings

- **Rewatching:** starting a played movie, episode or audiobook again keeps its last played date. The date changes once the position passes the start, or at the end. Next Up therefore does not move past an episode only just started.
- **Downmix:** music and audiobooks converted to stereo go through the downmix chosen in the server settings, as converted video does.
- **Ratings that are not numbers:** an addon's IMDb rating of `NaN` or `Infinity` leaves the title without a rating.

API details: [Jellyfin 12.2 details](jellyfin-api.md#jellyfin-12-2-details), [Jellyfin 12.4 details](jellyfin-api.md#jellyfin-12-4-details).

### Refresh metadata

**Refresh metadata** (administrators only) makes Polyfin forget the title's version and subtitle lists, expired ones included, the rating it looked up and its ratings from MDBList, and stop asking addons again for those lists. It asks the addons for the description again at once, and replaces the one it kept only when an addon answers. While the addon that described the title fails, such as when it answers `504`, the title keeps its description, cast and genres, and the log says so (`A title could not be refreshed: it keeps the description the addon gave before`). An addon still asked for one of those lists when the title is refreshed is asked again once it answers: its answer, asked for before the refresh, is not kept.

On a movie or series of a local folder, **Refresh metadata** first matches its files again, as a scan does (see [Identify in the web player](unmatched-files.md#identify-in-the-web-player)).

On a server movie or series library, **Refresh metadata** queues the paced refresh of its titles' descriptions, as **Content › Libraries** does (see [Library description refresh](addons-and-libraries.md#library-description-refresh)), and answers at once.

API details: [Refresh metadata for apps](jellyfin-api.md#refresh-metadata-for-apps).

### Moonfin and its companion

Moonfin's apps look on a server for a companion of their own, Moonbase, a plugin on Jellyfin. Polyfin answers its routes itself while **Serve Moonfin's companion**, in **Settings › Moonfin**, is on, as it is by default:

- each user's settings, synced across their devices, with the administrator's defaults;
- each user's sign-in PIN for the apps' user picker, the same on every device;
- ratings from MDBList and extras from TMDB, with the server's keys, which stay on the server;
- messages from the administrator, each shown to its audience between its dates.

An administrator sets each user apart, on or off, on the user's page. Without the companion, Moonfin's apps hide what depends on it and play as any Jellyfin app. See [Moonfin](moonfin.md).

**Compared with Jellyfin**

- Jellyfin needs Moonbase installed as a plugin, from its repository. Polyfin has no plugins: its own answers stand in for Moonbase's, for the features listed in [What Moonfin gets](moonfin.md#what-moonfin-gets).

API details: [Companion routes for Moonfin](jellyfin-api.md#companion-routes-for-moonfin).

### Administration from Jellyfin apps

API keys, devices, user management, server configuration, the activity log, logs and scheduled tasks are covered in [administration](metrics-and-api-keys.md#api-keys-and-integrations).

### Client addresses behind a reverse proxy

**Known proxies**, in **Settings › Security**, lists the reverse proxies whose forwarded headers name the client of a request, like Jellyfin's own Known proxies setting. See [Known proxies](reverse-proxy.md#known-proxies).

API details: [Client addresses for apps](jellyfin-api.md#client-addresses-for-apps).

### DLNA devices

TVs and players that play over DLNA, without a Jellyfin app, browse and play the libraries of the user an administrator chose for each (see [DLNA](dlna.md)). Their playbacks show in the web player's dashboard and in `/Sessions` like an app's, with the app named `DLNA` and the device's name; Polyfin cannot control them.

API details: [DLNA sessions for apps](jellyfin-api.md#dlna-sessions-for-apps).

### Live TV tuners

The server's HDHomeRun tuners (see [HDHomeRun tuners](iptv.md#hdhomerun-tuners)) are Jellyfin's tuner hosts of type `hdhomerun`. Their channels are listed with the others in Live TV. The web player's tuner pages open the tuner's page in the admin app, or **Add a source** with **HDHomeRun tuner** chosen for a new tuner (see [Dashboard links and single sign-on](web-client.md#dashboard-links-and-single-sign-on)).

API details: [Live TV tuners for apps](jellyfin-api.md#live-tv-tuners-for-apps).

### Backups

The backups page of the web player's dashboard (Jellyfin 10.11 and later) shows the database backups of the backups folder (see [Backups](backups.md)): it lists them, makes one, and restores one. Polyfin's backups hold its database alone, whatever the options asked: Jellyfin's also hold its metadata, trickplay images and subtitles, which Polyfin does not keep on disk.

API details: [Backups for apps](jellyfin-api.md#backups-for-apps).

## Jellyfin features Polyfin does without

These dashboard features answer as a Jellyfin 12.4 on which nothing of the kind is configured:

- plugins, packages and plugin repositories;
- browsing the server's folders;
- library folders and metadata providers;
- Live TV listing providers;
- the startup wizard.

Polyfin never shows the host's folders. To change the server's settings, use the [admin app](administration.md#settings) or the server configuration API.

API details: [Plugins, packages and the startup wizard for apps](jellyfin-api.md#plugins-packages-and-the-startup-wizard-for-apps).

<div class="moved-sections">

<a id="series-by-their-latest-episode"></a>*Series by their latest episode* moved to [Jellyfin API notes](jellyfin-api.md#series-by-their-latest-episode).

<a id="titles-at-random"></a>*Titles at random* moved to [Jellyfin API notes](jellyfin-api.md#titles-at-random).

<a id="who-a-media-url-plays-for"></a>*Who a media URL plays for* moved to [Jellyfin API notes](jellyfin-api.md#who-a-media-url-plays-for).

</div>
