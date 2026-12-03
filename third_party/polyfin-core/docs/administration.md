<a id="administration"></a>

# The admin app

This page is for administrators, and for members who manage their own account. It tours Polyfin's admin app: its **Home**, its **System** pages and **Settings**.

Other administration pages:

- [HTTPS and networking](https-and-networking.md): HTTPS, Let's Encrypt and local network discovery;
- [Updates and restarts](updates-and-restarts.md): new versions, **Restart** and **Update now**;
- [Metrics and API keys](metrics-and-api-keys.md): Prometheus, API keys and what Jellyfin apps can administer.

## The admin app

Open the admin app at `/admin/`. From the [web player](web-client.md), it opens in these ways:

- **Administrators:** the dashboard link opens it. jellyfin-web's dashboard pages open their counterpart: users, libraries, logs, scheduled tasks, API keys and playback settings. A task's page opens that task's triggers.
- **Members:** the **Polyfin** entry, which the web player shows them instead of **Dashboard**, opens it.

A user signed in to the web player arrives signed in, as that user. The admin app stays signed in only as long as the web player does. Signing out of the web player, or signing in there as someone else, signs the admin app out too (see [Signing in to the admin app](web-client.md#signing-in-to-the-admin-app)).

### The top bar

A row of big words at the top of every page holds the areas, for administrators:

- **Home** (`/admin/`): what plays now and what needs a look;
- **Content**: **Sources** (`/admin/sources`), **Libraries** (`/admin/libraries`), **Live TV** (`/admin/live-tv`) and **Versions** (`/admin/versions`);
- **Users** (`/admin/users`);
- **System**: **Health**, **Statistics**, **Schedule**, **Logs** and **API keys** (`/admin/system/…`), with a count beside it while Health finds problems: red when one of them is an error, amber when they are all warnings;
- **Settings**, one page per section (`/admin/settings/general`, `/admin/settings/content`…).

The pages of Content and System show as smaller words under the page's title. The account, on the right after **Search** and the web player, opens a panel with **My account**, **My sources** and **Quick Connect** (`/admin/me/…`), the language, a link to Polyfin's source code on GitHub, and **Sign out**.

![The admin app's top bar with the account panel open, numbered 1 to 3](images/top-bar-account-menu.webp)

1: the areas. 2: **Search**, with the **Web player** link beside it. 3: the account panel.

- **Members** see shorter words: **Home**, **My sources**, **My account** and **Quick Connect**. The other pages tell them they may not open them.
- Below 1280 px, **Search** and **Web player** show their icons alone. The areas keep their words in the row down to 768 px.
- Below 768 px, on a phone, the row keeps the logo, search, the web player, the account and a menu button, which carries Health's count. The menu fills the screen: the account, search, the web player, the areas with their pages, then the account's pages, the language and **Sign out**.

### The web player link

When the server serves a web player, the bar has a link to it (see [Back to the web player](web-client.md#back-to-the-web-player)):

| Admin app opened | The link reads | It opens the web player |
|---|---|---|
| From the web player, or inside the Jellyfin apps for Android and iOS | **Web player** with a back arrow, which is a back arrow before the logo on a phone, and **Back to the web player** in the phone menu | In place |
| Any other way | **Web player** with a screen icon, the icon alone below 1280 px | In a new tab |

In the Jellyfin apps, Android's **Back** button and the iOS app's **Home** tab lead back to the web player too.

### Language

The admin app is in English, French, German, Spanish, Italian and Brazilian Portuguese.

- It starts in the first of these the browser prefers. Any Portuguese means Brazilian Portuguese; no match means English.
- To change it for this browser, use the language list at the top of the sign-in and setup pages, or **Language** in the account panel.

### My account

**My account** opens on the account itself. Its sections come in five groups, in the list on the left (a strip on a phone) and down the page, in this order:

| Group | Section | What it holds |
|---|---|---|
| **Account** | **Password** | **Change password** |
| | **Two-step sign-in** | A code from an authenticator app after the password (see [Two-step sign-in](sign-in-and-security.md#two-step-sign-in)) |
| | **Identity provider** | **Link with …**, while the server offers a provider (see [Linking an existing account](sign-in-and-security.md#linking-an-existing-account)) |
| | **Devices** | The apps signed in with the account. Signing out a device asks first. |
| | **Appearance** | **Interface size**: the admin app's size on every browser you sign in with, **Compact**, the default, or **Large**, which keeps a phone's sizes on a computer, a tablet or a TV, easier to read from across a room. A phone shows both alike, and a browser signed out keeps the last size it showed. **Web player theme**: the web player's look on every browser you sign in with (see [Web player theme](themes-and-custom-code.md#theme-per-user)). |
| **What I watch** | **Statistics** | The hours you watched, your most played titles, apps and devices, and your recent playbacks, with **Export CSV** (see [Statistics](statistics.md#my-account)) |
| | **Continue Watching**, **Next Up** and **Hidden titles** | What your apps resume and suggest next, and the titles you hid (see [Continue Watching and Next Up](watch-state.md#continue-watching-and-next-up)) |
| | **Home rows** | Your rows of the web player's home (see [Home rows](home-rows.md#rows-each-user-turns-off)) |
| | **Taste profile** | What your recommendations follow (see [Taste profile](home-rows.md#the-taste-profile)) |
| | **Shared links** | The share links you made, while you may share or have links (see [Share links](invite-and-share-links.md#share-links)) |
| | **Reminders** | The programmes and series you asked to be reminded of from the web player, with **Delete**, shown with the **Live TV** permission (see [Programme reminders](live-tv.md#programme-reminders)) |
| **Languages and sound** | **Languages** | **Metadata language**: the language of titles' names and overviews in your apps (see [Metadata language](watch-state.md#metadata-language)). **Audio region**: the region of the audio you prefer (see [Audio region](watch-state.md#audio-region)). |
| | **Track choices** | Your remembered audio and subtitle choices, with **Forget my track choices** (see [Track choices](watch-state.md#track-choices)) |
| | **Sound** | Ways to make your videos louder (see [Louder sound](loudness.md#louder-sound)) |
| **Services** | **Tracking** | Your tracking services (see [Tracking services](tracking.md)) |
| | **Notifications** | Your notification targets, with **Remind me before** and **Also show reminders on my apps** under them (see [Notifications](notifications.md)) |
| | **Moonfin** | Moonfin's companion and the settings Moonfin's apps synced (see [Moonfin](moonfin.md)) |
| | **Browser script** | The Polyfin button on IMDb, TMDB, Trakt, Letterboxd and TheTVDB, with **Install the browser script** (see [Browser script](browser-script.md)) |
| **Import** | **Import from another server** | Your watch history from a Jellyfin, Emby or Plex server, or Letterboxd (see [Importing your own watch history](moving-to-polyfin.md#importing-your-own-watch-history)) |
| | **Import from an app** | Your watch history from an app such as Stremio or Nuvio (see [Importing from an app](moving-to-polyfin.md#importing-from-an-app)) |

- **Sections not shown:** a section with nothing for you is left out, and so is a group left empty: **Identity provider** without a provider, **Shared links** and **Reminders** as said above, the imports while **Settings › Security** turns them off. **Tracking** shows only the services the server has an app for (see [Connecting your accounts](tracking.md#connecting-your-accounts)); a member on a server with none has no **Tracking** section.
- **The list:** it lights the section in view as the page scrolls. Links to a section, such as `/admin/me/account#tracking` in a notification, open on it. The old anchors of the settings now grouped (`#metadata-language`, `#audio-region`, `#web-theme`, `#interface-size`) still open on their row.
- **Buttons:** **Change password** is the page's one main button. The other sections' buttons, such as **Turn on**, **Connect** or the imports' first step, are plain, until a step is under way.
- **For administrators:** where a note would send a member to an administrator, it tells an administrator what to do, with **Open Sources**: when no addon has a language yet, under **Languages**, and when no metadata addon searches movies, for a Letterboxd import.

### Signing in and search

Sign in to the admin app with the account's name and password. An account with two-step sign-in then gives the code of its authenticator app, or a recovery code.

- Administrators can require two-step sign-in of administrators in **Settings › Security**.
- They can turn it off for a user who lost their phone (see [For administrators](sign-in-and-security.md#for-administrators)).

**Search** finds pages, settings, users and sources by name, with or without accents, and the most common actions by their verb.

- Open it with ⌘K on a Mac, Ctrl K elsewhere, or `/`.
- **Actions:** "invite" finds **Create an invite link**, which opens **Users** with the invite dialog open (`/admin/users?action=invite`). "add" finds **Add a source**, which opens **Content › Sources** with its dialog open (`/admin/sources?add=source`). The verbs work in the admin app's language and in English.
- **Order:** people come before settings, so a name finds its user first. A result that repeats an earlier one on the same page, such as a setting named as its section, is left out.
- Use the arrows and Enter to open a result, and Escape to close the search.

Addresses from before this layout, such as `/admin/health` or `/admin/settings#settings-tracking`, still open the right page.

### When a page fails

A page of the admin app that runs into an error shows **This page could not be shown** in its place. The top bar and the phone menu stay, and so do the smaller words of Content's and System's pages under the title, so another page opens as usual, and leaving the page clears the error. When the app's frame fails too, the message takes the whole window, under the logo.

- **Reload** loads the page again. **Back to the home page** opens **Home**.
- **Polyfin was updated:** a tab left open over an update may ask for a file of the version before, which is gone. The admin app then loads the new version by itself, at most once a minute. When a file is still missing within that minute, the page says **Polyfin was updated** instead of the error, and **Reload** loads the new version.
- **Details for a bug report** unfolds what a report needs: Polyfin's version, the page's address without its query, the browser, and the error with its stack. **Copy the details** copies them, to paste into the [bug report form](https://github.com/moodiness/polyfin/issues/new?template=bug_report.yml) with what you did just before. A browser that does not allow copying, as on a plain `http` address other than `localhost`, gets the details selected instead: copy them with ⌘C on a Mac, or Ctrl C.
- **Language:** when the admin app's language could not load, the message shows in English.

**Compared with Jellyfin**

- None of the admin app's pages exist in Jellyfin's API. They use Polyfin's admin API only.

## Home

**Home** greets you by name, with how many playbacks are under way and how many things need a look. Below, it shows:

- **Now playing**, updated every 3 seconds while something plays, every 15 seconds otherwise (see [Now playing](#now-playing)). The playback under the keyboard or the mouse tints the top of the page with a little of its poster's colour, held toward the room's indigo.
- Then two columns:
  - on the left, **To look at**: a new version, when one is out, with **Release notes**, and **Update now** while an update tool is set (see [New versions](updates-and-restarts.md#new-versions)), then each problem [Health](health.md) found, with a button named after the page that fixes it, as on Health: **Open the source**, **Open the settings**, **Show the details**. Under it, **Recent activity**: the [activity log](#activity-log), which you can filter by kind and search. **All**, **Problems**, **Playback** and **Sign-ins** show as filters, the other kinds under **More**; a kind with no entry is not offered, and an empty log shows neither filters nor search. Its list scrolls in its own box, and loads older events as you reach its end.
  - on the right, **Bandwidth**: what every playback sends to apps and receives from sources, now and over the last 15 minutes to 24 hours, then the video conversions under way, such as "0 under way · no limit". Then **Get started**, until each step of a good setup is done or you dismiss it (see [The Get started card](getting-started.md#the-get-started-card)). Then **Server state**: the graphics card, with **HDR supported** when it converts HDR, the cache and the database, each opening Health, how long Polyfin has run and its version, with **Restart** as a quiet button, and **Update now** while an update tool is set (see [Restart and updates](updates-and-restarts.md#restart-and-updates)). The graphics card's encoders and the server's ID are in Health's details (see [Health](health.md)).

When none of Home's loads answers, as when Polyfin does not answer, one message takes the place of its blocks and says why, with one **Try again** for all of them.

Home reads the server's state, which the conversions under **Bandwidth** and **Server state** show, every 30 seconds while either is on screen: Polyfin looks through the whole library for it. A tab in the background reads nothing until shown again.

Below 1024 pixels wide, Home is one column, in the same order, with **Recent activity** last.

A member's **Home** greets them too, then shows what they play now, as a wide tile on its poster with where it is read from and their quality group, while they play. Its poster and title open the title's page in the web player, as on an administrator's Home (see [Now playing](#now-playing)). Under it come **Quick Connect**, where they type a device's code to approve it, **My sources**, with **Use the server's sources**, and **My account**, with the server's status under it. A member sees their own playbacks only, never another user's, and cannot stop them or send them a message from there.

**Compared with Jellyfin**

- Jellyfin's dashboard puts its activity log in a column beside the server's information, its running tasks and its devices, from 900 pixels wide, with alerts and paths in a third column from 1536 pixels ([index.tsx, lines 109 to 132](https://github.com/jellyfin/jellyfin-web/blob/v12.4/src/apps/dashboard/routes/index.tsx#L109-L132)). Polyfin puts its playbacks first, across the page, and the rest in two columns under them.

### Now playing

**Now playing** shows each playback under way as a tile on its poster. A playback leaves it when its app reports nothing for five minutes, as when a tab closes while it plays (see [Playbacks](statistics.md#playbacks)). For each playback you see:

- the user, the device and the app, the title and the position;
- **How it plays**: **Direct play**, **Remux** (repackaged without conversion), **Video conversion** (the video converted, the audio too or not), **Audio conversion** (the audio alone, which the **Video conversions** under **Bandwidth** leave out), or **Streaming** while Polyfin streams with its encoding stopped, as when the app pauses: how it plays shows again once the app asks for more;
- what the play moves now, and since when it plays.

Each tile shows its buttons at its top right, dimmed until the tile is under the keyboard or the mouse, which also opens it wide; the arrow keys move between tiles:

- **Details**: Jellyfin's reasons, the user's quality group, the resolution and bitrate sent, whether the GPU or the CPU encodes, and the way the play goes, inside the tile;
- **Send a message**, shown on the device for 10 seconds;
- **Stop**, after you confirm it.

Apps that take no remote control show no message or stop button, and the wide tile tells why.

**Details** ends with the way the play goes, as its source sees it. Only administrators see these rows; a member's own tile shows none of them.

- **App’s address**: where the app last reached Polyfin from, as [Known proxies](reverse-proxy.md#known-proxies) resolve it, with **local network** or **internet**. A loopback, private or link-local address is the local network; any other, a carrier-grade NAT or VPN address among them, is the internet. A reverse proxy missing from Known proxies shows its own address for every app, and Health says so; that address is then not told as the local network, since it stands for apps anywhere.
- **Path**: **Through Polyfin**, or **The app reads the source itself** when Polyfin sent the app to the source (see [Who is sent to the source](playback.md#who-is-sent-to-the-source)).
- **Source’s host**: the host name the version is read from, never its port, path or query: an addon's link, an IPTV stream, a network share's server. While Polyfin relays the play, it is the host the [source cache](reading-the-sources.md) reads from, which differs from the link's for a link that redirects; while the app reads the source itself, it is the host of the version's link, which may redirect the app elsewhere. A torrent, a local folder, an S3 bucket and a recording show none.
- **The source sees**: **Polyfin’s network** when the bytes pass through Polyfin, **The app’s network** when the app reads the source itself, and for a torrent the route its connections take, as [Health](health.md) names it: the network interface, the SOCKS5 proxy or the WireGuard server. Polyfin never asks an outside service for its own public address, so it names the network rather than an address.

The poster and the title open the title's page in the web player, as the titles of [Recent activity](#activity-log) do: in a new tab, or in place when you came from the web player or a Jellyfin app. An episode opens its own page, and a channel its channel's page. They stay plain text:

- for a recording;
- for a title your own account does not reach, such as a member's own source or a library hidden from you, even though the user playing it reaches it;
- while Polyfin serves no web player.

The title underlines under the mouse. On the keyboard, **Tab** reaches the tile, then its title, then its buttons.

![Home with two playbacks in Now playing, one with Details open](images/home-now-playing.webp)

The source it describes is the version played:

- When the app names only the title, it is the version the app's last PlaybackInfo chose. jellyfin-web does this when it plays a title's first version as it is.
- When the play went on from another version because its source failed, it is that version, named under **Switched version** (see [Carrying a play on](reading-the-sources.md#carrying-a-play-on)).

When the video sent is smaller than the source, **Smaller than the source** tells what limited it (see [Size of converted video](conversion-quality.md#size-of-converted-video)):

- the GPU's 4K, the processor's 1080p, or HDR converted by the processor;
- the user's quality group, or **Maximum quality of converted video**;
- the bitrate allowed by the app or by the user's **Maximum quality**.

A [converted download](transcoding.md#converted-downloads) shows there too, labeled "Downloading". Its bar tells how far the copy is made.

### Bandwidth

Each tile of **Now playing** tells, under its progress, what the play moves now. It is averaged over the last 10 seconds and shown as a bitrate, in two directions:

- what Polyfin sends the app;
- what the version's source sends Polyfin.

Above the progress bar, the wide tile tells where the version is read from:

- an addon, by its name as installed;
- a torrent, with its addon and the peers connected;
- a local folder, or a network share: a folder whose location is an address such as `smb://` or `s3://`;
- IPTV, for channels, programmes, Replay and the IPTV sources' videos.

A recording made by Polyfin has no source to tell.

**The rate to the app** counts what the media routes answer: a direct play's file, HLS segments, live channels, downloads, share links and DLNA. Answers with an error count for nothing. A direct play's requests count for its device, whatever address the app fetches:

- the device whose token they carry, as the `Authorization` header, `ApiKey` or `api_key`;
- else the device that asked for the address. The `Path` of each media source, which some apps fetch as it is, carries no token. It carries a grant naming the device that asked PlaybackInfo or the item's details for it. So does the play session, for an address of the file as it is (`static=true`) that carries the play session alone.

Other plays count this way:

- a guest's, and a converted download's without a token, count for their play session;
- a DLNA device's count for that device;
- a play whose app Polyfin sent to read the source itself shows "The app reads the source itself" in place of its rate. None of its bytes pass through Polyfin, whatever address the app asked.

**The rate from the source** counts what the source cache and the relays read from the source, the ranges read together with one request included. A torrent's counts what its peers send, as it arrives, rather than what the source cache reads of its pieces: the pieces Polyfin already holds are not received again. Two plays of different files of one torrent at once show its rate on the one that started last. Several plays of the same version share it.

The **Bandwidth** block, on the right of Home, shows the server's totals, refreshed every 3 seconds while something plays, every 15 seconds otherwise:

- what every play sends to apps;
- what Polyfin receives from sources, a version played on several devices counted once.

A play whose app reads the source itself moves nothing through Polyfin: a line under the figures says how many apps do, as their bytes are in neither total nor in the chart.

The figures are bitrates in decimal units (1 Mbps is 1,000,000 bits per second), averaged over the last 10 seconds; the totals are bytes, also decimal (1 GB is 1,000,000,000 bytes). What is sent to apps counts the media routes alone: images, subtitles and the apps' other requests are not in it. What is received counts every read of a source, those made for thumbnails and subtitle tracks included. What a torrent shares with its peers is in neither. They count what Polyfin writes and reads: the network's own counters also show the protocols' overhead, and the bytes a source still sends after Polyfin stops reading a connection.

Under the totals, a chart shows them over the period chosen at its top left: **15 min**, **1 h**, the default, **6 h** or **24 h**. One line is what is sent to apps, the other what is received from sources, each in the colour of its total's arrow. At its top right, after **Total over the period**, are the period's totals, in bytes, since Polyfin started at most. The figures at the top are what moves now.

- Point at the chart or touch it, or reach it with **Tab** and press the arrow keys, to read a moment: its time and both rates. **Home** and **End** go to its first and last moment, and **Escape** hides the reading. A touch keeps its reading until you touch elsewhere. Screen readers read the chart as a slider whose value is the moment read.
- The chart is read again every 10 seconds, every minute for the last 6 hours and every 4 minutes for the last 24 hours, while the block is on screen.
- Polyfin keeps this history in memory: the last hour in steps of 10 seconds, the last day in steps of a minute. It starts empty again when Polyfin restarts, and a time Polyfin was not running or was asleep shows as a gap, read as "Not recorded".

The bytes sent for each playback are kept in its history (see [Statistics](statistics.md#the-history)).

**Compared with Jellyfin**

- Jellyfin's sessions tell the bitrate of a conversion ([TranscodingInfo.cs, lines 37 to 40](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Model/Session/TranscodingInfo.cs#L37-L40)), not what a play moves, nor where its file comes from. Polyfin measures both, and the server's totals.

API details: [Playback bandwidth](jellyfin-api.md#playback-bandwidth-in-the-admin-api).

### Stopping a playback or sending a message

An administrator can act on a playback whose app accepts remote control, as Jellyfin's remote control does:

- **Stop** stops the playback, and asks first;
- **Send a message** shows a message on its app.

An administrator whose **Can control other users' apps** permission was taken away is refused. See [Users](users.md) for permissions.

### Activity log

**Recent activity** on Home shows the last entries of the activity log, and Jellyfin apps can read it. It keeps 30 days, and records:

- sign-ins, naming the device and app, as "sam signed in from Living room TV (Jellyfin Android TV)", or the admin app, with the address they came from: in a Jellyfin app or one of Silo's apps, with a password or Quick Connect; in the admin app, with a password, two-step sign-in, the identity provider, an invite, from the web player, and the first administrator's at setup. Entries written before Polyfin 0.96.0 name no device;
- failed sign-ins: a wrong name, password or two-step code, a disabled account's password, and a sign-in from outside the local network by an account that may not connect from there; and sign-ins with a recovery code. A wrong name, password or code, or a disabled account's password, names the device and app when Polyfin knows them: in a Jellyfin app and the admin app, not in the web player's sign-in with the identity provider. A sign-in refused outside the local network names the address only;
- apps that stay signed in, back online: an app left unused for an hour that asks for anything, or one that comes back from another address after two minutes unused, as "sam is back online on Living room TV (Jellyfin Android TV)", with its address. It is recorded once a request of the app is served: a request refused, from outside the local network or outside the user's allowed hours, records nothing until one is served. An app in use that changes networks, such as a phone moving from Wi-Fi to mobile data, records nothing, nor does an app opened again within the hour;
- sign-outs, naming the device and app and the address the device was last used from:
  - an app that signs out, as "sam signed out of Pixel (Findroid)", and a device a user signs out under **Devices**;
  - a device an administrator signs out, as "alex signed sam out of Pixel (Findroid)";
  - a device unused for the days of **Sign out devices unused for (days)**, as "sam was signed out of Pixel (Findroid), unused for 30 days" (see [Signing out unused devices](sign-in-and-security.md#signing-out-unused-devices));
  - a device signed out by the account's 100-device limit;
  - one entry for an account a new password or disabling signed out, listing its devices, as "The new password of sam signed their devices out";
  - not recorded: an account that reaches its end keeps its devices, refused until a later end date, so only its end is; a deleted account records its deletion only; an app that only closes its connection records nothing;
- two-step sign-in turned on or off, and by which administrator for another user;
- playback start and stop;
- users created, changed or deleted, and accounts that reach their end date (see [Ending an account](users.md#ending-an-account));
- user groups created, changed or deleted. A change names the sections changed, as "Group Kids was changed: Access, Allowed hours" (see [User groups](users.md#user-groups));
- members added to a group, removed, no longer following it in some sections, or following them again, as "sam no longer follows the group Kids for Playback and access: changed from Jellyfin Web";
- the settings of a user or a group reset to their defaults, naming the administrator, as "alex reset the settings of sam to their defaults" (see [Resetting settings to their defaults](users.md#resetting-settings-to-their-defaults));
- settings saved, and the order of the libraries applied to every user (see [The order of libraries](addons-and-libraries.md#the-order-of-libraries));
- addons installed or removed;
- share links made, revoked or expired, and each guest playback through one, as "A guest played Example Movie (2008) through the link shared by alex" (see [Share links](invite-and-share-links.md#share-links));
- restarts and updates asked for, with who asked (see [Restart and updates](updates-and-restarts.md#restart-and-updates)), and database backups restored (see [What a restore does](backups.md#what-a-restore-does));
- saved keys shown, and metrics tokens made, with who did it, never the key (see [Showing a saved key](#showing-a-saved-key)).

In **Recent activity**, **Sign-ins** shows sign-ins, failed sign-ins and sign-outs. **Back online**, under **More**, shows the apps back online, kept apart so that sign-ins stay easy to read. **Server and addons** shows restored backups too. Jellyfin apps read the apps back online as `SessionStarted` and the sign-outs as `SessionEnded`, Jellyfin's types for a session that starts and ends.

In **Recent activity**, the title an entry names (the movie, episode or track of a playback, or the title of a share link) opens its page in the web player, while Polyfin serves it: in a new tab, or in place when you came from the web player or a Jellyfin app. A title removed since, or one your own view does not hold, such as a member's own source, stays plain text, and so do the entries written before Polyfin kept where their title is.

**Recent activity** reads each entry in the language you chose for the admin app, whichever language the server used when it was written: "Connexion de sam depuis Pixel (Findroid)" for an administrator reading in French, "sam hat sich von Pixel (Findroid) aus angemeldet" for one reading in German. Jellyfin apps read it in the server's language, **Language of generated names** in **Settings › General**. Entries written before Polyfin kept them this way stay in the language they were written in.

## Statistics

**System › Statistics** shows how the server is used, with **Export CSV**:

- hours watched and data sent;
- the most played titles;
- how videos play;
- the busiest hours.

See [The Statistics page](statistics.md#the-statistics-page).

## Schedule

**System › Schedule** lists:

- the **Tasks**, with their last run, result, next run and triggers. **Run now** and **Stop** run or stop each one by hand, and **Triggers** changes when it runs on its own (see [Triggers](#triggers));
- **Database backups**, with **Back up now**, each destination's last upload, and **Restore** (see [Backups](backups.md));
- the **Upcoming recordings** (see [Live TV](live-tv.md));
- the **Live TV refreshes**: when the IPTV lists and guides are fetched again (see [IPTV](iptv.md)).

Schedule covers the server's addons, IPTV sources and guides first. Those users keep under **My sources** follow, each marked with its owner.

With a mouse, from 768 px wide, a task shows **Triggers** and **Run now** once the pointer or the keyboard reaches its row; a running task always shows **Stop**.

**Run now** asks first for the tasks whose run cannot be taken back, and its dialog repeats what the task does:

- **They send messages:** Send the weekly summary, Send the month in review, Send the year in review, and Look for versions of watchlist titles, which tells users of the titles it finds versions for.
- **They forget what is still in use:** Forget the version lists and Empty the cache of files being read.

### Scheduled tasks

| Task | When it runs on its own, by default |
|---|---|
| Sign out unused devices | Every hour, for the apps left unused for the days the settings choose |
| Clean the activity log | Every day: deletes the entries older than 30 days |
| Refresh Live TV guides | Polyfin looks every 5 minutes for the IPTV lists and guides due under **Settings › Live TV**. Started by hand, it fetches every list and guide. |
| Read the libraries' first pages | For the libraries older than **Refresh catalogs after (minutes)** |
| Read every collection | Never. Give it a daily trigger to read every collection of the server's collection libraries, then its smart lists, each day (see [Catalog limits and refresh](addons-and-libraries.md#catalog-limits-and-refresh)) |
| Refresh the sources | Every day at 3:30: downloads every addon's manifest again, as **Refresh** on its page does, so that catalogs added or renamed show without it (see [Refreshing every addon on a schedule](addons.md#refreshing-every-addon-on-a-schedule)) |
| Refresh ratings | Only when started: it asks the addons again |
| Forget the version lists | Only when started: every title asks its addons again for its versions (see [Forgetting the version lists](versions.md#forgetting-the-version-lists)) |
| Clean up removed sources | Every hour: deletes what removed sources and dropped catalogs left behind (see [Removing a source](addons.md#removing-a-source)). When an addon or library changes while it runs, it tries again up to twice, after a pause of a second or two; still meeting changes, it leaves the cleanup to its next run, logs `The cleanup of removed sources waits for the next run, as sources changed meanwhile` at Info level, and its run counts as completed |
| Record ended accounts | Every hour |
| Record expired share links | Every 10 minutes while share links are on, also deleting the links that ended more than 30 days ago |
| Scan local folders | Each folder at startup, then every number of hours set in **Settings › Catalogs** |
| Make thumbnails | Every day at 3:00, while thumbnails or chapter images are on: the images the files of local folders lack, one at a time (see [Files of local folders](scrubbing-thumbnails.md#files-of-local-folders)) |
| Delete old recordings | For the recordings older than the days the settings keep them |
| Schedule series recordings | For the new programmes of each series recording |
| Find commercials in recordings | While **Find commercials in recordings** is on, in **Settings › Recordings** |
| Back up the database | Every day at 4:00, while backups are on (see [Backups](backups.md)) |
| Time the graphics card | Every 24 hours, once Polyfin has been quiet for 10 minutes: times the graphics card and the processor's HDR tone mapping again (see [When Polyfin times again](gpus-and-hdr.md#when-polyfin-times-again)). Started by hand, it times as soon as no video is converted. |
| Build taste profiles | Every hour, for the users whose watch data, hidden titles or access changed, and once a day for every user |
| Clean the playback history | For the playbacks older than the days to keep set in **Settings › Playback** |
| Clean the kept subtitle tracks | At start, then every day: deletes the subtitle tracks read from inside files that no playback used for 60 days (see [Text tracks inside files](subtitles.md#text-tracks-inside-files)) |
| Empty the cache of files being read | Never. Rarely needed, as the cache's size and days already bound it (see [Keeping the files read across restarts](reading-the-sources.md#keeping-the-files-read-across-restarts)) |
| Send the weekly summary | At the day and hour set in **Settings › Notifications** |
| Send the month in review | On the 1st, at the hour of the weekly summary |
| Send the year in review | On January 1st, at the hour of the weekly summary |
| Look for versions of watchlist titles | For each title again after the hours set in **Settings › Catalogs** |
| Add the episodes of watchlist series | At start, then every hour: the episodes of the series each user's lists brought, once they are known and one has aired (see [The Watchlist playlist](tracking-imports.md#the-watchlist-playlist)) |

A task that runs every few minutes or hours first runs a few minutes after its interval, at an offset of its own, so that such tasks do not all start in the same second. The tasks that run at start still do then.

- **Last runs:** each task's last run and result are kept, and still show after a restart.
- **Intervals:** an interval counts from the task's last start, kept across restarts. A task every 7 days still runs every 7 days on a server restarted each night.
- **Already running:** a trigger that comes while its task runs is skipped, not queued.

### Triggers

**Triggers**, on a task of **System › Schedule**, opens the list of what starts it on its own. A task may have up to 8 triggers, of four types:

- **Every day:** at a time of the server's time zone, to the minute (daily);
- **Every week:** on a day of the week, at a time (weekly);
- **At an interval:** every number of minutes, hours or days, 28 days at most (interval);
- **At startup:** when Polyfin starts (startup).

**Add a trigger** adds one, **Remove** removes one, and **Save** keeps the list. **Reset to defaults** gives the task its default triggers again.

A task left with no trigger runs only when started by hand, and shows a warning. Record ended accounts and Record expired share links must keep at least one, as the activity log relies on them.

Each task allows some types, and a shortest interval:

| Task | Types | Shortest interval |
|---|---|---|
| Record ended accounts, Record expired share links | interval, startup | 10 minutes |
| Read the libraries' first pages, Add the episodes of watchlist series, Build taste profiles, Clean up removed sources | all four | 15 minutes |
| Look for versions of watchlist titles, Make thumbnails, Time the graphics card, Refresh the sources | daily, weekly, interval | 1 hour |
| Clean the activity log, Clean the playback history, Clean the kept subtitle tracks, Delete old recordings, Find commercials in recordings | all four | 1 hour |
| Read every collection | daily, weekly, interval | 12 hours |
| Refresh ratings | daily, weekly, interval | 24 hours |
| Empty the cache of files being read | all four | 6 hours |
| Back up the database | daily, weekly, interval | 6 hours |

Some tasks are locked: their row says **Fixed schedule**, their dialog tells why, and their triggers cannot change.

- **Their settings set when they run:** Refresh Live TV guides, Scan local folders and Sign out unused devices.
- **Series recordings depend on it:** Schedule series recordings.
- **Sent on their own:** the weekly summary, the month and the year in review, at the day and hour set in **Settings › Notifications**.
- **By hand only:** Forget the version lists.

Jellyfin apps see every task of **System › Schedule**, and can start and stop them. They can change the triggers too, as above, and give a trigger a time limit, which the admin app keeps but does not show.

API details: [Scheduled tasks](jellyfin-api.md#scheduled-tasks-in-the-jellyfin-api).

## Health

**System › Health** shows what needs a look on the server: addons, IPTV sources, network shares, the transcoder, disks, backups, torrents and stored keys. Open it from **System** in the top bar.

- **Home** lists its problems under **To look at**, with a link to it.
- Its problems, and those solved, can be sent to notification targets (see [Notifications](notifications.md)).

See [Health](health.md) for each check, warning and error.

## Logs

**System › Logs** follows the in-memory log, redacted as it is for Jellyfin apps (see [Server logs](#server-logs)). It has a **Level** filter, a search box, **Follow** and **Pause**, and **Download**. Each line shows its time, its level and its message, with its other keys as `key=value` pairs under it; the search reads the whole line, and **Download** gives the lines as written.

What the log hides, on the page and in the downloaded file:

- **Addresses:** an address keeps its host and loses its path and query, with or without a scheme, and inside another address's query.
- **Secrets:** the value of anything named as a token, a key, a secret, a password or a passphrase is replaced with `<redacted>`, in `name=value`, in a header and in JSON, quoted or not. So are `pw`, `sig`, `signature`, `auth` and `code` values, cookies, and what follows `Authorization` or `Bearer`. A `code` of one to three digits, such as a status, stays.
- **Requests:** a request that failed is logged with its route, such as `/admin/api/invite/{token}`, not with its path, which can hold an invite, a share link or an API key.

Two values stay readable, because the log is where an administrator reads them: the PIN of a [forgotten password](metrics-and-api-keys.md#forgotten-password) (`pin`) and the setup code (`setup_code`). Remove those lines before sharing a log.

The log on standard error, such as `docker logs` or the journal of a service, is redacted the same way, line for line, a line of more than 160 KB cut there too. So are the errors Polyfin writes there when it cannot start. A crash's trace is the exception: Go writes it there itself, as it is (see [Crashes](notifications.md#crashes)).

A listing of a library or a collection that takes more than 5 seconds logs "A listing was slow" (Info). The line holds the folder, whether the app asked for every title, how many it got, and where the time went:

- `checked`: the user and the request;
- `read`: the addons and the database;
- `described`: the titles for the app.

A database statement that runs for 500 milliseconds or longer logs "A database statement was slow" (Info), so that a query grown slow, as a library grows, shows in the log:

- `duration`: from sending the statement until its rows are read;
- `sql`: the statement on one line, cut at 300 characters. Its values, sent apart from the statement, are never logged: they can hold passwords or tokens;
- `error`: what PostgreSQL answered, when the statement failed;
- `skipped`: when PostgreSQL is slow for every statement, the log takes 20 such lines at once, then one a second. This counts the lines left out since the last one.

Polyfin also sends some statements together, as a batch, such as the lock and the update that save a listing's titles. PostgreSQL runs them one after the other and answers the first only once the whole batch is done, committed when it does not run inside a transaction, so no statement of a batch can be timed alone. A batch that takes 500 milliseconds or longer logs "A database batch was slow" (Info), once, and none of its statements is logged on its own:

- `duration`: from sending the batch until all its results are read, its commit included;
- `queries`: how many statements the batch held;
- `sql`: its statements in their order, separated by `; `, each on one line and cut at 120 characters, without their values. A statement the batch holds several times is told once, followed by how many times, such as `(3 times)`. Past 8 different statements, the line says how many others there are;
- `error` and `skipped`: as for a statement. Batches and statements share the 20 lines at once.

Copies of rows in bulk, such as a restore's, are not timed.

### Server logs

The server log is kept in memory.

- Apps can download its last 5 MB as one file, `polyfin.log`.
- URLs are reduced to their host, and tokens, keys and passwords are replaced.
- A log that an app uploads is not kept: the server log tells in one line who sent it, from which device, and its size. An upload is 1 MB at most, and a user's apps upload 3 a minute and 20 an hour at most.
- A line of the in-memory log is 160 KB at most: a longer one keeps its start and ends with `… (cut)`.

API details: [Server logs](jellyfin-api.md#server-logs-in-the-jellyfin-api).

## Settings

**Settings** has one page per section, listed on its left, with a search box over all of them (**Search a setting**).

- Each section page saves only its own changes.
- Leaving a page with unsaved changes asks first.
- **Settings › Diagnostics** ends with the `POLYFIN_*` variables in effect, read only. Secrets are hidden, and the database URL shows its host and database only.

See [Configuration](configuration.md) for the variables, and [Web player](web-client.md) for **Settings › Web player**. The identity provider, in **Settings › Security**, is on [Sign-in and security](sign-in-and-security.md#signing-in-with-an-identity-provider). **Rating country**, in **Settings › General**, is on [User limits](user-limits.md#rating-country).

## Showing a saved key

Fields that hold a key or a secret hide it. While you type one, an eye button (**Show key**, **Hide key**) shows what you typed. Once saved, the key shows as dots, with its own eye.

| Where | Who | Keys that can be shown |
|---|---|---|
| **Settings** | Administrators | The server's **PublicMetaDB key**, **TheIntroDB key**, **Trakt client secret**, **Last.fm shared secret** and **Metrics token** |
| **My account › Tracking** | Each user, their own | MDBList and PublicMetaDB API keys, and the **ListenBrainz user token** |

Trakt, Simkl and Last.fm hold tokens or session keys rather than keys, which are never shown.

- The key is fetched from the server when the eye is clicked.
- It is hidden again on a second click, after a minute, or when you leave the page.
- Each time, the activity log records who showed which key, never the key itself.
- The answer is never cached.
- A key that cannot be decrypted with `POLYFIN_SECRET_KEY` counts as not saved, and cannot be shown.

<div class="moved-sections">

<a id="artwork-and-people"></a>*Artwork and people* moved to [Health](health.md#artwork-and-people).

<a id="clearing-the-image-cache"></a>*Clearing the image cache* moved to [Health](health.md#clearing-the-image-cache).

<a id="https"></a>*HTTPS* moved to [HTTPS and networking](https-and-networking.md#https).

<a id="local-network-discovery"></a>*Local network discovery* moved to [HTTPS and networking](https-and-networking.md#local-network-discovery).

<a id="metrics"></a>*Metrics* moved to [Metrics and API keys](metrics-and-api-keys.md#metrics).

<a id="identity-provider"></a>*Identity provider* moved to [Sign-in and security](sign-in-and-security.md#identity-provider-settings).

<a id="new-versions"></a>*New versions* moved to [Updates and restarts](updates-and-restarts.md#new-versions).

<a id="restart-and-updates"></a>*Restart and updates* moved to [Updates and restarts](updates-and-restarts.md#restart-and-updates).

<a id="update-now"></a>*Update now* moved to [Updates and restarts](updates-and-restarts.md#update-now).

</div>
