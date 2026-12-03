# Users and permissions

This page is for administrators. It covers user accounts, groups, and the limits you can set on each user: ratings, genres, libraries, hours, playback and quality.

## Accounts and permissions overview

Each user has their own account, and signs in with a password or Quick Connect, as on Jellyfin. Polyfin keeps watch state, favorites, resume points and Next Up for each user. Each user can be limited to titles up to a rating.

Create a user with **Create a user**, at the top of **Users**. Its form asks for a **Name**, a **Password** and a **Group**. **Advanced options** opens three switches: **Administrator**, **Show on the sign-in screen** and **Identity provider only**, the last of which needs no password.

Each user is a row with their group, last activity and limits. Its state shows only when the account doesn't work as usual: **Disabled**, **Ended** or blocked. Open a row to set the user's limits. The "…" at the end of a row does three things without opening the page: **Disable** (**Enable** for a disabled user), **Reset password** and **Sign out of all devices**, which signs out every Jellyfin app the user has. **Disable** and **Sign out of all devices** ask first, and your own row has no **Disable**.

A user's page starts with a band: their role, state, last activity and, while they play something, what they watch. For a member it says how much of their page follows their group, as "Follows the group Kids in 5 of 7 sections", with **Open the group**. The band's "…" menu holds **Reset to defaults** and **Delete user**. The sections follow, listed on the left under **Account**, **Preferences**, **Limits** and **Activity**.

On a phone, each section is a page of its own. The user's page shows the band and the list of sections, each marked **From the group Kids** where the member follows the group. A section opens alone, with a link back to the list. Changes not saved yet wait in the dock while you move between sections.

**Last activity** is the user's last request from a Jellyfin app, a [Silo app](silo-apps.md) or the admin app, to the minute. It reads **Never** for a user not seen yet, such as one imported from another server. A Jellyfin app signs in once and keeps its sign-in for months, so every request counts, not only sign-ins. Share-link guests, API keys and DLNA devices don't count as the user's activity. The user's own Jellyfin apps, and administrators', get the same time as the user's last activity date (see [What users see of each other](#what-users-see-of-each-other)).

The app the last activity came from follows the time, as in "Last activity: 3 minutes ago · Jellyfin Android TV": the name a Jellyfin or Silo app gives itself, or **Admin app**. It tells a user who watches every night on the TV from one who opened the admin app once. It changes only with the time, so a request that leaves the time as it was leaves the app too. After the upgrade that brings it, users already active show the app of their most recently active device, or none when they have no device left. The admin API gives it as `lastActivityApp`, `Polyfin admin` for the admin app and empty when unknown; Jellyfin apps don't get it.

| Section | What it sets | Saved |
|---|---|---|
| **Name and password** | Name, password | Name: with **Save**. Password: **Reset password**, in its own dialog |
| **Access** | Administrator, Can sign in, end date, permissions | Switches: at once. **Administrator**, either way, and turning **Can sign in** off ask first: making someone an administrator takes them out of their group, and turning sign-in off signs out their devices. **Ends on**: **Save date** (see [Ending an account](#ending-an-account)) |
| **Metadata language** · **Web player theme** · **Audio region** | Per-user choices (see [Metadata language](watch-state.md#metadata-language), [Web player theme](themes-and-custom-code.md#theme-per-user), [Audio region](watch-state.md#audio-region)) | At once, as chosen |
| **Playback and access** | Playbacks at once, maximum quality, conversion, torrents and more | With **Save** |
| **Parental control** | Highest rating allowed | With **Save** |
| **Visible libraries** · **Blocked genres** · **Allowed hours** | What the user sees, and when | With **Save** |
| **Live TV channels** | The channels the user sees | With **Save** |
| **Shared links** | The share links the user made (see [Share links](invite-and-share-links.md#share-links)) | |
| **Devices** | Signed-in devices | Signing out a device asks first |

The sections saved with **Save** keep their changes until then: a changed row shows its saved value as "was …", and a dock under the section list counts the changes, with **Discard changes** and **Save**, which saves them all together. On a phone, the dock is a bar along the bottom. A section with an error, such as allowed hours that end before they start, keeps the page from saving until it is fixed.

![A member's page in Users, with its sections listed on the left and Name and password open](images/user-page.webp)

Administrators can set most of these from a Jellyfin app too. Each section below says where a setting lives.

- **Groups** give several accounts the same limits at once (see [User groups](#user-groups)).
- **Reset to defaults**, in the "…" menu of the band, puts the limits back to a new user's (see [Resetting settings to their defaults](#resetting-settings-to-their-defaults)).

Other ways to bring users and their history in, listed under **Imports and downloads** on **Users** with **Turn off downloads for everyone**:

- **Import from another server** brings the accounts of a Jellyfin, Emby or Plex server over, with what each user watched (see [Moving to Polyfin](moving-to-polyfin.md)).
- Users can import their own watch history too (see [Importing your own watch history](moving-to-polyfin.md#importing-your-own-watch-history)).
- **Import from an app** brings what users watched in an app built on addons, such as Stremio or Nuvio (see [Importing from an app](moving-to-polyfin.md#importing-from-an-app)).
- An invite link lets people create their own account, so you need not choose a password for each (see [Invite links](invite-and-share-links.md#invite-links)).
- Each user can connect their own tracking accounts (see [Tracking services](tracking.md)).

### What users see of each other

Jellyfin apps list the server's users in a few places, such as the sign-in screen and the pictures of a SyncPlay group's members.

- An administrator's apps read every user in full: role, limits, hours and last activity.
- A member's apps read the member's own user in full. Of the others, they get the name and the profile picture of the users with **Show on the sign-in screen** on. They get nothing of the users without it, of disabled users, or of users whose account ended: not their identifier either, in Live TV's information or when sharing a playlist, which answers as for a user who does not exist.
- The sign-in screen gets the same names and pictures, without signing in.
- The profile picture of a user a member gets nothing of loads only for those whose apps were given it with the user: the user themselves, administrators, and those who see the user's sessions.

So a member's app cannot tell who is an administrator, what another user's limits and hours are, or when they last used the server. In the web player's SyncPlay menu, a group shows the pictures of its members who are on the sign-in screen.

API details: [Other users](jellyfin-api.md#other-users-for-apps).

### Deleting a user

**Delete user**, in the "…" menu of a user's band, deletes the account with its devices, sessions and everything kept for it. It asks first. Deleting the user from a Jellyfin app does the same.

Polyfin also ends, in the background, what it opened for that user at apps and services outside Polyfin:

| What Polyfin opened or holds | What it does |
|---|---|
| Stremio auth keys it got by a link code or a password, for a connection or for an account held while the user chose what to import | Signs them out |
| A Stremio key the user pasted | Forgets it only, as signing it out would sign their browser out |
| Nuvio sessions it opened, its own only, for a connection (see [Staying connected](moving-to-polyfin.md#staying-connected)) or for an account held while the user chose what to import | Signs them out |
| Trakt and Simkl tokens of their tracking connections | Revokes them |
| Keys they typed for MDBList, PublicMetaDB and ListenBrainz, and their Last.fm session key | Forgets them (see [Tokens and keys](tracking.md#tokens-and-keys)) |

- The deletion never waits for an app or a service, and does not fail when one fails or does not answer.
- Polyfin logs a session it could not sign out, without its key or token.
- That session stays valid there until it expires, or the user signs it out there.

Stopping Polyfin also signs out the sessions it opened for accounts held while users choose what to import. It waits 5 seconds at most.

## User groups

A group gives several accounts, such as a family's children, the same limits. A change to the group reaches every member at once.

**Users › Groups** lists the groups and their member counts. **Create a group** asks for a **Name** and **Settings of**: a new user, as with **Create a user**, or a user whose settings the group copies at creation.

A group's page holds the limit sections of a user's page:

- **Access**: **Can convert video (transcoding)**, **Can convert audio (transcoding)**, **Can download**, **Can add their own addons**, **Can manage collections**, **Can manage subtitles**, **Can share titles** and **Can play torrent streams**. **Administrator**, **Show on the sign-in screen**, **Can sign in** and **Ends on** stay each user's own;
- **Playback and access**, with the **Quality group** and the two options of [Louder sound](loudness.md#louder-sound);
- **Parental control**, **Visible libraries**, **Blocked genres**, **Allowed hours** and **Live TV channels**.

As on a user's page, the **Access** switches save at once, and the group's name and the other sections with the dock's **Save**. The **Sources** switches save at once too (see [Server sources a group uses](#server-sources-a-group-uses)). The page lists the **Members** second, with **Add members**. The band's "…" menu holds **Reset to defaults** (see [Limits of a group](#limits-of-a-group)) and **Delete group**. The help of each row speaks of the group's members. On a phone, as on a user's page, each section is a page of its own.

### Members

- A user is in one group at most, set with **Group** in the **Access** section of their page. The default is **No group**.
- Joining asks first, as the group's values replace the user's.
- Adding a user from another group moves them.
- Administrators cannot join a group, as their permissions differ. A member made administrator leaves it and keeps its values.
- **Users** shows each user's group and filters by group.
- Users made by **Create a user** or **Create an invite link** can join a named group and follow it (see [Invite links](invite-and-share-links.md#invite-links)).

### Following the group

A member follows their group section by section. Each of the seven sections of their page, **Access**, **Playback and access**, **Parental control**, **Visible libraries**, **Blocked genres**, **Allowed hours** and **Live TV channels**, has a **Values** list beside its title: **From the group Kids**, the default, or **Own for this user**. The band says once how many sections follow the group.

In a section that takes its values from the group:

- the rows show the group's values read only: their names and help stay readable, and only their controls are dimmed;
- a group change reaches the member at once, as saving their page would;
- their signed-in apps get the new limits from their next request, downloads and allowed hours included;
- a member whose **Access** follows a group that may not share titles loses their share links.

In a section that is **Own for this user**, the member keeps the group's current values, their page can change them, and later group changes to that section pass them by. The other sections keep following.

- **Changing:** the **Values** list is a change like the others, saved with the dock's **Save**, and shows "was …" until then. Going back to **From the group** shows the group's values, each marked with the member's own one, before saving. In **Access**, which saves at once, going back asks first.
- **Everywhere:** **Follow the group everywhere**, in **Access**, makes every section follow again, after asking. It shows when at least one section is own.
- **Listed:** in **Users**, the member's row reads **Group Kids, own settings**, and their band says how many sections follow the group. The group's **Members** list names their own sections, as "Own: Playback and access, Visible libraries".

Leaving with **No group**, or deleting the group, keeps the members' values as their own. Joining or moving to another group follows it everywhere. An invite link naming a deleted group creates accounts in no group.

#### Giving one member more or less

A section is the smallest unit a member can keep as their own. For example:

- **Live TV for one member:** make **Playback and access** own for them, and turn **Live TV** on or off. Their other playback settings, such as the quality, then stop following the group too.
- **A library for one member:** make **Visible libraries** own, and show or hide it. The group's later changes to its hidden libraries then pass them by.
- **A source for one member:** a Live TV or anime source, such as an IPTV source, a tuner or an addon, can be given to single members without making any section their own. List the members by name in the source's **Used by**, beside or without their group (see [Server sources a group uses](#server-sources-a-group-uses)). They keep following the group for everything else. A member cannot lose that way a source their group gets.

**Turn off downloads for everyone** (see [Transcoding](transcoding.md)) also turns **Can download** off on every group, so members keep following.

### Server sources a group uses

Each server source is used by everyone, or only by some groups and users (see [Who uses a server addon](addons.md#who-uses-a-server-addon)). The source keeps the setting, and a group's page shows it from the group's side.

**Sources**, on a group's page, lists the server's sources, one switch each: an addon, an IPTV source, a tuner or a local folder.

- A switch is on when the group gets the source. Turning it on ticks the group in the source's **Used by**; turning it off unticks it. It saves at once, and the rest of the list stays as it is.
- A source used by everyone is shown on and locked, with **Change who uses it on its page**: limit it there first, to **Only these groups and users**.
- Members' own sources are not listed: they belong to their owner alone.

The rules are the source's, wherever they are changed:

- A user uses a limited source when they or their group are ticked, following the group or not.
- A new user in no group uses no limited source.
- Deleting a group removes it from every source's list.
- A source a user does not use gives them nothing: no library, title only it knows, version, subtitle or channel. **Visible libraries**, by contrast, only hides libraries and leaves their titles reachable.

**Compared with Jellyfin**

- Jellyfin has no groups and no addons. Its closest setting, "Library access", is Polyfin's **Visible libraries**. jellyfin-web still lists the libraries of a source the user does not use, ticked or not; ticking them grants nothing.

### Groups and Jellyfin apps

- `GET /Users` and `GET /Users/{id}` show the values that apply to a member: the group's in the sections they follow.
- `POST /Users/{id}/Policy`, from an administrator's app, changes fields no group holds as for any user, such as `IsAdministrator`, `IsDisabled` and `IsHidden`.
- Sending a group-held field with a value other than the group's makes its section **Own for this user**, and only that section: the member keeps following the group in the others. The policy is kept whole; nothing sent is lost.
- The activity log then says, for example, "sam no longer follows the group Kids for Playback and access: changed from Jellyfin Web".
- A policy sent back as read, with only `IsDisabled` changed for instance, leaves the member following.
- A hidden library the server no longer has is not a change while **Visible libraries** follows the group, as apps cannot name it.
- Jellyfin has no groups: apps show neither the group nor the sections a member follows.

The activity log records groups created, changed (naming the sections) and deleted, and members added, removed, no longer following or following again, naming the sections (see [Activity log](administration.md#activity-log)).

API details: [User groups](jellyfin-api.md#user-groups-for-apps).

## Resetting settings to their defaults

An administrator can put a user's or group's limits back to a new user's settings in one step. Each user can restore the server's defaults for their own choices.

<a id="a-user-s-limits"></a><a id="a-users-limits"></a>

### Limits of a user

**Reset to defaults**, in the "…" menu of a user's band, gives the limit sections the settings **Create a user** gives: **Access** permissions, **Playback and access** with the **Quality group**, **Parental control**, **Visible libraries**, **Blocked genres** and **Allowed hours**. It asks first, listing the sections that change, and the settings that change in **Access** and **Playback and access**, or saying nothing changes.

- Administrators get **Can control other users' apps**, **Can manage collections**, **Can manage subtitles** and **Can record Live TV** on, as **Create a user** does with **Administrator**. Other users get them off.
- Kept: name and password, **Administrator**, **Show on the sign-in screen**, **Can sign in**, **Ends on**, the group, **Metadata language**, **Web player theme**, **Audio region**, the user's own addons, connections and tracking accounts, and everything they watched.
- Signed-in apps get the new limits from their next request, as after saving.
- A new user may not share titles, so the user loses their share links (see [Share links](invite-and-share-links.md#share-links)).
- A member following their group everywhere has no **Reset to defaults** in their menu: the group's page resets them.
- A member with own sections gets a new user's settings in those sections only. The sections that follow the group keep its values, and the own ones stay own.
- The activity log records it, as "alex reset the settings of sam to their defaults".

<a id="a-group-s-limits"></a><a id="a-groups-limits"></a>

### Limits of a group

**Reset to defaults**, in the "…" menu of a group's band, gives the group's sections the values **Create a group** gives from a new user's settings.

- It asks first, listing what changes and how many members follow the group, as they get the change at once.
- Members keep their values in the sections that are own for them.
- The group keeps its name and members.
- The activity log records "alex reset the settings of the group Kids to their defaults".

### Your own preferences

**Reset my preferences**, at the top of **My account**, asks first, then restores the server's defaults for the user's own choices:

- **Metadata language** goes back to **The server's** (see [Metadata language](watch-state.md#metadata-language));
- **Web player theme** goes back to the server's, unless the administrator turned off **Let them change it** (see [Web player theme](themes-and-custom-code.md#theme-per-user));
- **Audio region** goes back to **None** (see [Audio region](watch-state.md#audio-region));
- every **Home rows** row shows again (see [Home rows](home-rows.md#home-rows));
- track choices on series and movies are forgotten (see [Track choices](watch-state.md#track-choices));
- **Remove from Continue Watching also takes the series off Next Up** turns off (see [Continue Watching and Next Up](watch-state.md#continue-watching-and-next-up));
- **Favorite channels only** turns off: On Now lists every channel again, the favorites first (see [On Now](live-tv.md#on-now));
- preferences Jellyfin apps saved in the account are forgotten: audio and subtitle languages, subtitle mode, home screen (library order, hidden libraries and the sections of jellyfin-web's "Settings › Home"), display preferences such as each library's sorting and view, and LumaaGlaass's own settings;
- the settings jellyfin-web keeps in each browser are forgotten the next time the web player loads there: its "Settings › Display" choices, such as the display theme, the user's custom CSS, the screensaver and the backdrops, its subtitle appearance, and its copies of the account's preferences. When the browser had some, the page loads again, once.

Signed-in apps read the new user's preferences from their next request. A web player page left open applies the reset when it loads again. Settings another app keeps on its device stay.

It never touches watch history, favorites, resume points, hidden titles, series taken off Next Up, connections, tracking accounts, imports, or the administrator's limits.

**Compared with Jellyfin**

- Jellyfin has no such button. jellyfin-web's only resets are a user's password, which an administrator's "Reset Password" empties ([UserPasswordForm.tsx, lines 116 to 137](https://github.com/jellyfin/jellyfin-web/blob/c06cb17b274c/src/components/dashboard/users/UserPasswordForm.tsx#L116-L137)), the filters of a library ([LibraryToolbar.tsx, lines 128 to 152](https://github.com/jellyfin/jellyfin-web/blob/c06cb17b274c/src/apps/modern/features/libraries/components/LibraryToolbar.tsx#L128-L152), and [filterdialog.js, lines 302 to 309](https://github.com/jellyfin/jellyfin-web/blob/c06cb17b274c/src/components/filterdialog/filterdialog.js#L302-L309) in the older views), and an item's metadata, whose "Reset" in the metadata editor empties the form before saving ([metadataEditor.js, lines 305 to 341](https://github.com/jellyfin/jellyfin-web/blob/c06cb17b274c/src/components/metadataEditor/metadataEditor.js#L305-L341)). In Jellyfin, an administrator resets each limit by hand, and a user each preference.
- Jellyfin apps see a reset user's new policy in `GET /Users` and `GET /Users/{id}`. Log entries use Jellyfin's `UserPolicyUpdated`, about the user, for a user's reset, and Polyfin's `GroupChanged` for a group's.

API details: [Resetting to defaults](jellyfin-api.md#resetting-to-defaults-for-apps).

## Ending an account

**Ends on** closes an account on a date, such as after a friend's weekend, so nobody must remember to delete it. Set it in the **Access** section of the user's page, then choose **Save date**.

- The date follows the server's time zone.
- The default, **Never**, clears it.
- An account an invite link created with **Accounts end** ends instead at an exact time, that many days of 24 hours after its creation, to the minute (see [Invite links](invite-and-share-links.md#invite-links)). A date saved here, or **Never**, replaces that time; other changes to the account keep it.

From its end the account is refused like a disabled one, but signs out less:

| | Disabled | Ended |
|---|---|---|
| Can sign in (Jellyfin apps, Silo's apps, Quick Connect with a Silo TV's code, admin app) | No | No |
| Its devices and admin sessions | Signed out | Kept, but refused until the account comes back |
| What the account has | Kept | Kept, its devices included |
| Undo | Turn **Can sign in** back on | A later date, or **Never**: the account comes back as it was |

- **Users** shows each end date, as "Ends on October 20, 2026", and **Ended** once passed, as does the user's page. An exact end shows its time too, in your browser's time zone, as "Ends on November 9, 2026 at 6:40 PM".
- An hourly scheduled task logs each ended account once, within the hour, as "The account of sam ended" (see [Scheduled tasks](administration.md#scheduled-tasks)). Given a later end, it is logged again on reaching it.
- Jellyfin apps see an ended account as disabled. Jellyfin has no end date: an app sending back the policy it read leaves **Can sign in** on, and only the admin app changes the date.
- An administrator's account never ends, so the last administrator is never locked out. Administrators cannot get an end date, and becoming one clears it.
- Live TV recordings, new episode notifications, the weekly summary and imports from an app stop, as for a disabled account.
- Its devices still count as unused for **Sign out devices unused for (days)** (see [Signing out unused devices](sign-in-and-security.md#signing-out-unused-devices)).

API details: [Account end dates](jellyfin-api.md#account-end-dates-for-apps).

## User limits

Parental control, blocked genres, visible libraries, allowed hours, remote access, playback and access limits and quality groups are on [User limits](user-limits.md).

## DLNA devices

DLNA TVs and players cannot sign in. Each shows the libraries of the user an administrator chose for it under **Settings › DLNA**, or of **No one** until then (see [DLNA](dlna.md#devices-and-users)). **Show new devices the libraries of** sets the user for newly seen devices, **No one** by default.

A device browses and plays as its user, under their visible libraries, blocked genres, parental control, hidden titles, allowed hours, **Playbacks at once**, **Maximum quality**, quality group, **Can convert video (transcoding)** and **Can convert audio (transcoding)**.

- Its playbacks show under the user in **Now playing** on **Home** and count in their statistics.
- Deleting the user leaves the device showing **No one**'s libraries.
- **Blocked** gives it nothing at all.

<div class="moved-sections">

<a id="taste-profile"></a>*Taste profile* moved to [Home rows](home-rows.md#the-taste-profile).

<a id="invite-links"></a>*Invite links* moved to [Invite and share links](invite-and-share-links.md#invite-links).

<a id="share-links"></a>*Share links* moved to [Invite and share links](invite-and-share-links.md#share-links).

<a id="louder-sound"></a>*Louder sound* moved to [Loudness](loudness.md#louder-sound).

<a id="how-an-app-s-titles-are-matched"></a>*How app titles are matched* moved to [Moving to Polyfin](moving-to-polyfin.md#how-app-titles-are-matched).

<a id="how-often-connected-accounts-are-imported"></a>*How often connected accounts are imported* moved to [Moving to Polyfin](moving-to-polyfin.md#how-often-connected-accounts-are-imported).

<a id="how-titles-are-matched"></a>*How titles are matched* moved to [Moving to Polyfin](moving-to-polyfin.md#how-titles-are-matched).

<a id="importing-from-an-app"></a>*Importing from an app* moved to [Moving to Polyfin](moving-to-polyfin.md#importing-from-an-app).

<a id="importing-your-own-watch-history"></a>*Importing your own watch history* moved to [Moving to Polyfin](moving-to-polyfin.md#importing-your-own-watch-history).

<a id="letterboxd"></a>*Letterboxd* moved to [Moving to Polyfin](moving-to-polyfin.md#letterboxd).

<a id="moving-from-emby-and-plex"></a>*Moving from Emby and Plex* moved to [Moving to Polyfin](moving-to-polyfin.md#moving-from-emby-and-plex).

<a id="moving-from-jellyfin"></a>*Moving from Jellyfin* moved to [Moving to Polyfin](moving-to-polyfin.md#moving-from-jellyfin).

<a id="nothing-imported"></a>*Nothing imported?* moved to [Moving to Polyfin](moving-to-polyfin.md#nothing-imported).

<a id="nuvio"></a>*Nuvio* moved to [Moving to Polyfin](moving-to-polyfin.md#nuvio).

<a id="plex-signing-in"></a>*Plex, signing in* moved to [Moving to Polyfin](moving-to-polyfin.md#plex-signing-in).

<a id="progress-and-limits"></a>*Progress and limits* moved to [Moving to Polyfin](moving-to-polyfin.md#progress-and-limits).

<a id="ratings-collections-and-playlists"></a>*Ratings, collections and playlists* moved to [Moving to Polyfin](moving-to-polyfin.md#ratings-collections-and-playlists).

<a id="signing-in-to-plex-as-the-owner"></a>*Signing in to Plex as the owner* moved to [Moving to Polyfin](moving-to-polyfin.md#signing-in-to-plex-as-the-owner).

<a id="staying-connected"></a>*Staying connected* moved to [Moving to Polyfin](moving-to-polyfin.md#staying-connected).

<a id="stremio"></a>*Stremio* moved to [Moving to Polyfin](moving-to-polyfin.md#stremio).

<a id="signing-in-with-an-identity-provider"></a>*Signing in with an identity provider* moved to [Sign-in and security](sign-in-and-security.md#signing-in-with-an-identity-provider).

<a id="two-step-sign-in"></a>*Two-step sign-in* moved to [Sign-in and security](sign-in-and-security.md#two-step-sign-in).

<a id="users-own-addons"></a>*Users' own addons* moved to [Sign-in and security](sign-in-and-security.md#users-own-addons).

<a id="web-player-theme"></a>*Web player theme* moved to [Themes and custom code](themes-and-custom-code.md#theme-per-user).

<a id="connections-from-outside-the-local-network"></a>*Connections from outside the local network* moved to [User limits](user-limits.md#connections-from-outside-the-local-network).

<a id="live-tv-channels"></a>*Live TV channels* moved to [User limits](user-limits.md#live-tv-channels).

<a id="audio-region"></a>*Audio region* moved to [Watch state and preferences](watch-state.md#audio-region).

<a id="continue-watching-and-next-up"></a>*Continue Watching and Next Up* moved to [Watch state and preferences](watch-state.md#continue-watching-and-next-up).

<a id="metadata-language"></a>*Metadata language* moved to [Watch state and preferences](watch-state.md#metadata-language).

<a id="watch-state"></a>*Watch state* moved to [Watch state and preferences](watch-state.md#watch-state).

</div>
