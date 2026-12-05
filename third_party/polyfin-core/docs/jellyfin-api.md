# Jellyfin API notes

This page is for developers of apps that talk to Polyfin, and for anyone scripting its admin app. Polyfin answers the Jellyfin 12.4 API, so a Jellyfin app works unchanged. The notes below list where Polyfin answers differently, and the routes it adds.

- **Routes:** Jellyfin's own routes keep their Jellyfin names. Polyfin's additions live under `/Polyfin/`, and the admin app's under `/admin/api/`.
- **Order:** each section follows the user page that links to it. That page explains the feature; this one, how apps see it.
- **Comparisons:** a **Compared with Jellyfin** block names the Jellyfin 12.4 source it was checked against.

## Signing in and finding servers

Apps sign in with a name and password, or with Quick Connect, as on Jellyfin. These notes cover two-step sign-in, API keys, local network discovery and the client address behind a proxy.

### Quick Connect for two-step accounts

- `/Users/AuthenticateByName` answers 401 for such an account, as for a wrong password; `/Users/AuthenticateWithQuickConnect` signs it in once a request is approved.
- `/Users/AuthenticateWithQuickConnect` signs in the `DeviceId` of its own `Authorization` header, whichever `DeviceId` asked for the request: the secret is what signs in. The first `DeviceId` to sign in with an approved secret keeps it until the request expires, and another one then gets 404, as an unknown secret does; of devices that send the secret at once, one signs in. Every secret the account approved, used or not, gets 404 too once a new password, or its being disabled, signed it out everywhere: the request then stands as not approved.
- `POST /QuickConnect/Initiate` keeps the client address of the request. An address holds 5 requests, an IPv6 address counted by its /64, and a `DeviceId` one, a new request taking the place of the device's last one, or of the address's oldest; of 1,000 requests in all, the oldest gives way to a new one. It no longer answers 503.
- `POST /QuickConnect/Initiate` also keeps the web page that asked, from its `Origin` header: an `http` or `https` origin, or `null`, other than Polyfin's own, which is the `Host` the request reached or the **Public address**'s. `X-Forwarded-Host` does not count, even from a known proxy, as a page's own request can carry it. A request without `Origin`, from a browser extension (`chrome-extension://…` and the like) or from Polyfin's own pages keeps none. A web page's request whose `Client` holds `polyfin`, compared on its letters and digits after NFKC and case folding (so that spaces, format characters such as a zero-width space, punctuation and full-width letters make no difference), answers 403: the browser script asks through its userscript manager, never from a page.
- `POST /QuickConnect/Authorize` counts a code no request waits with as a failed sign-in of its user and of the client address: 429 with `Retry-After` once too many, as `/Users/AuthenticateByName` answers, and a pending request stays pending. The admin app's routes and Silo's count the same codes with it.
- `GET /admin/api/quick-connect/{code}` answers the pending request: `deviceName`, `appName`, `appVersion`, `requestedAt`, the `address` it was opened from, `network` (`own` for the caller's address, `local` when both are on the local network, else `other`), `site`, the web page that asked (empty for an app), and `identity`, true when the approval asks who the caller is. 404 `unknown_code` for a code no request waits with, 429 `too_many_attempts` once too many.
- `POST /admin/api/quick-connect` takes `{"code", "confirmation"}`, the code a second time as the person typed it: 400 `unconfirmed_code` without it, or with another. For an account with two-step sign-in it also takes `"identity": {"code"}` or `{"password"}`: 403 `identity_required` without, 400 `invalid_code` or 403 `wrong_password`. 204 once approved.

### Two-step sign-in for apps

- `POST /admin/api/session` answers `{"user": …}` without a second step, `{"twoStep": "code"}`, or `{"twoStep": "setup", "setup": {"secret", "uri", "qr"}}` for an administrator setting it up, with an HttpOnly cookie for the step. `POST /admin/api/session/two-step` with `{"code"}` then opens the session (`invalid_code`, or 401 `two_step_expired`), with `recoveryCodes` after a setup.
- `GET /admin/api/account/two-step` answers `on`, `recoveryCodes` (those left), `unreadable` and `required`. `POST …/two-step/setup` answers the key, its `otpauth://` address and its QR code as rows of `0` and `1`; `POST …/two-step/confirm` with `{"code"}` turns it on and answers the recovery codes. `POST …/two-step/recovery-codes` and `POST …/two-step/off` take `{"code"}` or `{"password"}`.
- `POST /admin/api/users/{id}/two-step/off`, for administrators, answers the user, whose `twoStep` tells whether it is on.
- The codes follow RFC 6238: HMAC-SHA-1, 30-second steps, 6 digits, a 160-bit key.
- A recovery code holds 80 random bits, in lowercase Crockford base32. Polyfin stores its SHA-256 hash: at 80 bits, a copy of the database does not let anyone search it out.

### Wrong password blocking for apps

- Jellyfin apps read the limit (-1 when there is none) and the count in the user's policy, as `LoginAttemptsBeforeLockout` and `InvalidLoginAttemptCount`. The count is the highest among the addresses that sent wrong passwords for the account.
- The limit is the server's, so a policy an app posts does not change it, nor the count.
- `POST /Users/AuthenticateByName` from a blocked address answers 401, as for a wrong password, unless its `DeviceId` is one the account signed in from before. `POST /Users/Password` then answers 403 to the right `CurrentPw` too, as `PUT /admin/api/account/password` does (`wrong_password`).
- `PUT /admin/api/account/password` answers 429 `too_many_attempts` once the client, or the user from any client, sent too many wrong current passwords, as the sign-in does.
- `POST /Users/AuthenticateByName` and `POST /Users/ForgotPassword/Pin` sent with `Sec-Fetch-Site: cross-site` count their failures toward a limit of the client address of their own, apart from its other sign-ins and from the admin app's: past it they answer 429 with `Retry-After`, and the other sign-ins of the address are not refused. They still count toward the block of the account and the server's wrong PINs (see [Failed attempts](sign-in-and-security.md#failed-attempts)).

### Identity provider sign-in for apps

- `GET /admin/api/status` answers `provider`, `{"name", "start"}`, or `null` without a provider or a public address. `start` is `<public address>/admin/api/provider/start`, to which the admin app adds `?app=admin` and the web player `?app=web`.
- `GET /admin/api/provider/callback` is the redirect URI. It sends the browser to `/admin/`, signed in, or `/admin/?provider=<error>`; for the web player, to `/web/?polyfinProvider=signed-in` or `/web/?polyfinProvider=<error>`. The errors are `provider_refused`, `provider_no_account`, `account_disabled`, `outside_allowed_hours`, `outside_local_network`, `too_many_attempts`, `provider_state`, `provider_failed`, `provider_off`, `provider_unreachable` and `internal`. `provider_no_account` answers someone no account is linked to, whether an account has their name or none does.
- `POST /admin/api/provider/web`, with the ticket's cookie and the device in a `MediaBrowser` `Authorization` header (`Client`, `Device`, `DeviceId`, `Version`), signs that device in once and answers `{"accessToken", "userId", "serverId", "serverName"}`; 401 `invalid_credentials` without a valid ticket, 403 `account_disabled`, `outside_local_network` or `outside_allowed_hours`.
- `GET /admin/api/account/provider` answers `{"linked"}`, whether the signed-in user's account is linked to them at the provider. `POST /admin/api/account/provider/link` starts its link and answers `{"address"}`, the provider's page for the browser to open; 409 `provider_link_taken` when the account is linked already, 409 `provider_off`, 502 `provider_unreachable`. The callback then sends the browser to `/admin/me/account?providerLink=linked#provider`, or with `providerLink=<error>`: the errors above, and `provider_link_taken` when the person is linked to another account. It opens no session.
- A user's `providerOnly` tells whether they sign in through the provider only; `POST /admin/api/users` and `PATCH /admin/api/users/{id}` take it. Their `providerLinked` tells whether the account is linked to someone at the provider. `providerLinkEmail`, empty for none, lets it be linked at the next sign-in of the person whose verified email it is: `PATCH /admin/api/users/{id}` takes it, empty to take it back; 409 `provider_link_refused` for an administrator or an account with two-step sign-in, 400 `invalid_provider_link_email` for no email address, 409 `provider_link_email_taken` for an email another account waits for.

### API keys in the Jellyfin API

- Keys are managed through `/Auth/Keys`. A key made there is made by the administrator who asks, and a key made with another key by that key's maker. Each key's `UserId` stays empty, as in Jellyfin: a key acts for no user.
- Send the key as the token of the `Authorization` header. `X-Emby-Token` works only with legacy authorization. The `ApiKey` query parameter, and `api_key`, count on the routes that take a token in the address only (see [Tokens in addresses](#tokens-in-addresses)).
- A user is named with `userId` or `/Users/{id}/…`. Without one, `/Users/Me` answers 400, as in Jellyfin.
- The streams, subtitles, attachments and downloads take the key as they take an access token, as `ApiKey` or `api_key` in the address too. They play for the user `userId` names, else for the server. HLS playlists and segments read the play session PlaybackInfo gave the key's caller (see [Who a media URL plays for](#who-a-media-url-plays-for)).
- `/Auth/Keys` lists a key made from a Jellyfin app in full only on the next listing, then its identifier. `DELETE /Auth/Keys/{key}` accepts the identifier as well as the key.
- A key stands with the administrator who made it (see [API keys](metrics-and-api-keys.md#api-keys)). Once it is revoked, the key, the keys made with it and the play sessions and grants given to their callers answer as an unknown token: 401, and 404 on subtitles. In the admin API, `GET /admin/api/api-keys` gives each key's `madeBy`, the maker's name, `null` for a key made before Polyfin recorded makers.

### Tokens in addresses

A token in the address, as `ApiKey` or `api_key` in any letter case, with legacy authorization or without, is read only on the routes apps load without their own headers:

- the streams of videos and audio tracks, their HLS playlists and segments, live channels and recordings under way: `/Videos/{itemId}/{file}`, `/Videos/{itemId}/hls1/…`, `/Videos/{itemId}/live/…`, `/Videos/{itemId}/hls/…`, `/Audio/{itemId}/{file}`, `/Audio/{itemId}/universal`, `/Audio/{itemId}/hls1/…` and `/LiveTv/LiveRecordings/{recordingId}/stream`;
- subtitles and attachments: `/Videos/{itemId}/{mediaSourceId}/Subtitles/…` and `/Videos/{itemId}/{mediaSourceId}/Attachments/{index}`;
- downloads: `/Items/{itemId}/Download` and `/Items/{itemId}/File`;
- scrubbing thumbnails, `/Videos/{itemId}/Trickplay/{width}/{file}`, which jellyfin-web and Streamyfin load with `ApiKey`, and the subtitle fonts, `/FallbackFont/Fonts` and `/FallbackFont/Fonts/{name}`, which jellyfin-web's subtitle renderer loads with it;
- images: `/Items/{itemId}/Images/…`, `/Users/{userId}/Images/…` and `/UserImage`, and Moonfin's TMDB thumbs, `/Moonfin/Tmdb/Thumb`, which it loads as images with `ApiKey`;
- the WebSocket, `/socket`, which jellyfin-web, Streamyfin and Moonfin open with `ApiKey` in its address, and Odin with `api_key`;
- `POST /Sessions/Playing/Stopped`, which Moonfin's web app sends as its page closes, with the browser's beacon, which carries no header.

Every other route reads the `Authorization` header, and the legacy headers with legacy authorization, and answers a token in the address as a request without a token: 401. An address seen in a log, a browser's history or a `Referer` then opens no account, session, setting or administration route.

The media addresses Polyfin gives carry no token, for a user's access token as for an API key: the `Path` and the subtitle and attachment `DeliveryUrl`s carry a grant, the `TranscodingUrl` the play session, and the tile addresses of `tiles.m3u8` a grant. They play media alone, and end as [Who a media URL plays for](#who-a-media-url-plays-for) tells.

**Compared with Jellyfin**

- Jellyfin 12.4 reads `ApiKey` on every route, and `api_key` with legacy authorization only, and writes the caller's token into `DeliveryUrl`s, `TranscodingUrl`s and tile addresses. A tool that sends its key in the address to another route, such as `/Sessions`, sends it in the `Authorization` header instead.

### Device bounds for apps

- A sign-in keeps the `Client`, `Device` and `Version` of the `Authorization` header up to 256 bytes each and the `DeviceId` up to 1,024, counted once decoded. A longer value reads as not sent: `/Users/AuthenticateByName`, `/Users/AuthenticateWithQuickConnect` and `/QuickConnect/Initiate` answer 400, as to a header that names no device, and `POST /admin/api/provider/web` answers 400 `invalid_request`. Nothing is stored, and the password is not read.
- A signed-in request is served for the device its token signed in, whatever its header names. A device signed in under longer values before these bounds keeps its token.
- `POST /Sessions/Capabilities` and `POST /Sessions/Capabilities/Full` take up to 64 `PlayableMediaTypes` and 64 `SupportedCommands`, of 64 bytes each, more than Jellyfin's media types and commands make. Past a bound the answer is 400: the device keeps the capabilities it had, and the `DeviceProfile` sent along is not kept.
- A user keeps 100 devices signed in. One more sign-in signs out the device whose last activity is the oldest, never the one signing in: its token answers 401, its WebSocket closes and it leaves its SyncPlay group, as after `POST /Sessions/Logout`. A user who held more devices before the bound is brought down to it by their next sign-in.

### Local network discovery for apps

- Polyfin listens on UDP port 7359, IPv4 and IPv6. A datagram that holds `who is JellyfinServer?`, in any letter case, as Jellyfin 12.4 reads it, gets one answer, sent to its sender: `{"Address":"http://192.168.1.10:8096","Id":"<server ID>","Name":"<server name>","EndpointAddress":null}`. Polyfin answers Emby's `who is EmbyServer?` the same way, which Jellyfin 12.4 leaves unanswered.
- `Id` and `Name` are those of `/System/Info/Public`. `Address` is **Address on the local network** when set, as Jellyfin's `PublishedServerUrl`. Otherwise it is `http://`, the address of the server's interface that reaches the sender, and Polyfin's HTTP port.
- Only senders on the local network are answered: private IPv4 ranges, IPv6 unique local addresses, link-local addresses and loopback. Jellyfin answers any sender.
- `LocalAddress` of `/System/Info/Public` and `/System/Info` is **Address on the local network** when set, as Jellyfin gives its `PublishedServerUrl` there, and otherwise the address the request reached: over the HTTPS Polyfin serves itself, `https://` and the HTTPS port included (see [HTTPS](https-and-networking.md#https)).
- While Polyfin serves HTTPS, discovery answers keep the HTTP address: a certificate for a public name does not match the server's address on the local network, and HTTP is never redirected there. Jellyfin, too, announces its HTTP address unless `PublishedServerUrl` says otherwise. To announce HTTPS, set **Address on the local network** to an `https://` address whose name the certificate holds.

### Client addresses for apps

- A session's `RemoteEndPoint`, and `IsLocal` and `IsInNetwork` of `/System/Endpoint`, follow the client's address: the one the proxy names for a request from a known proxy, the connection's otherwise. `IsInNetwork` is false for a request that carries `X-Forwarded-For`, `X-Real-IP` or `Forwarded` without coming from a known proxy (see [Known proxies](reverse-proxy.md#known-proxies)).

### Remote access for apps

- jellyfin-web's user editor shows "Allow remote connections to this server" only when the server's network configuration allows remote access. `GET /System/Configuration/network` answers Jellyfin's `NetworkConfiguration` with `EnableRemoteAccess` true, the server's port, local discovery and Known proxies, and Jellyfin's defaults for the rest.

### Admin app sign-in from the web player for apps

- The token goes to `POST /admin/api/session/jellyfin`, in the `Authorization` header only, never in the URL.
- The web player's links to the admin app carry `?from=web`, which the admin app takes out of the address as it opens.

### Admin app inside the Jellyfin mobile apps

- The admin app tells it runs in a Jellyfin app by the objects the app puts on every page of its web view: `window.NativeInterface` in the Android app, `window.ExpoAppInfo` in the iOS app. Neither app names itself in its user agent.
- In those apps, it sets what they call on the page: `window.NavigationHelper.goBack()`, which the Android app calls on **Back** ([WebappFunctionChannel.kt, line 25](https://github.com/jellyfin/jellyfin-android/blob/v2.7.3/app/src/main/java/org/jellyfin/mobile/webapp/WebappFunctionChannel.kt#L25)), and `window.Emby.Page` with `goHome()`, `back()` and `canGoBack()`, which the iOS app calls on its **Home** tab ([ExpoRouterShim.staticjs, lines 6 to 31](https://github.com/jellyfin/jellyfin-expo/blob/v1.8.0.5/assets/js/ExpoRouterShim.staticjs#L6-L31)). On the web player's pages, jellyfin-web and the Android app's own plugin set them.
- Since version 2.7.3, the Android app hands any new tab to the system browser, the server's own pages included ([JellyfinWebChromeClient.kt, lines 40 to 67](https://github.com/jellyfin/jellyfin-android/blob/v2.7.3/app/src/main/java/org/jellyfin/mobile/webapp/JellyfinWebChromeClient.kt#L40-L67)), so links that must stay in the app open in place. The iOS app loads a new tab in its own view.
- A tab that came from the web player keeps `polyfin.cameFromWebClient` in its session storage.

## Users and permissions

Administrators manage users in the admin app, under `/admin/api/users` and `/admin/api/groups`. Jellyfin apps read and set the same limits through the user policy.

### User groups for apps

- `GET /admin/api/groups` lists the groups, sorted by name: `id`, `name` and `memberCount`.
- `POST /admin/api/groups` creates one from `name` and `copyFrom`, a user's `id`, or null or left out for a new user's settings; it answers 201 with the group. `GET /admin/api/groups/{id}` answers the group: `id`, `name`, `memberCount`, and the fields of a user's JSON the group holds: `videoTranscoding`, `audioTranscoding`, `downloads`, `personalAddons`, `collectionManagement`, `subtitleManagement`, `canShare`, `maxPlaybacks`, `maxBitrate`, `qualityGroup`, `localFirst`, `syncPlay`, `liveTv`, `remoteControl`, `liveTvManagement`, `parentalControl`, `hiddenLibraries`, `blockedGenres` and `accessSchedules`.
- `PATCH /admin/api/groups/{id}` takes `name` and any of those fields, as `PATCH /admin/api/users/{id}` takes them, with the same errors, and answers the group. `DELETE /admin/api/groups/{id}` deletes it (204).
- `GET /admin/api/groups/{id}/members` lists the members, sorted by name: `id`, `name` and `ownSections`. `POST /admin/api/groups/{id}/members` with `userIds` adds those users, all of them or none, and answers the members.
- A user's JSON has `groupId` and `groupName`, null for none, and `ownSections`: the sections in which the member keeps their own values, of `access`, `playback`, `parental`, `libraries`, `genres`, `hours` and `channels`, empty without a group. `PATCH /admin/api/users/{id}` takes `groupId`, a group's `id` or `""` for none, and `ownSections`, the whole list: a section left out follows the group again and takes its values, a section added keeps the group's current values. A field the group holds, sent with another value than the group's in a section the member follows, is 409 `follows_group`, unless the same change adds the section to `ownSections`; another section name is 400 `invalid_own_sections`. `POST /admin/api/users` and `POST /admin/api/invites` take `groupId`.
- Errors: 409 `admin_cannot_join_group` for an administrator joining, or added, or created in a group; 400 `invalid_group` for a group that does not exist; 400 `invalid_name` and 409 `name_taken` for a group's name, from 1 to 64 characters, unique without regard to case; 400 `invalid_copy_from` for a user to copy who does not exist; 404 `not_found` for a group or a user to add that does not exist.

### Resetting to defaults for apps

- `GET /admin/api/users/{id}/defaults` answers the fields of a user's JSON a group holds (see [User groups](users.md#user-groups)) as **Reset to defaults** would set them, changing nothing. `POST /admin/api/users/{id}/reset` sets them and answers the user. The reset sets only the member's own sections. Both are 409 `follows_group` for a member who follows their group in every section, and 404 `not_found` for a user who does not exist.
- `GET /admin/api/groups/{id}/defaults` and `POST /admin/api/groups/{id}/reset` do the same for a group; the reset answers the group, and is 404 `not_found` for a group that does not exist.
- `POST /admin/api/account/preferences/reset`, for any user signed in to the admin app, resets their own preferences and answers 204. Their Jellyfin apps then read a new user's `Configuration` in `GET /Users/{id}` and `GET /Users/Me`, and `GET /DisplayPreferences/{id}` answers the defaults it gives a user who never saved any. It also records when, which `GET /Polyfin/WebTheme` answers as `PreferencesReset`, for the settings jellyfin-web keeps in each browser (see [Web player theme loading](#web-player-theme-loading-for-apps)).

### Account end dates for apps

- `GET /admin/api/users` and `PATCH /admin/api/users/{id}` answer `endsOn`, a `YYYY-MM-DD` date in the server's time zone or null for never, `endsAt`, the exact time an invite link gave the account to end (RFC 3339) or null, and `ended`, true once either has come. At most one of `endsOn` and `endsAt` is set. `PATCH` takes `endsOn`, a date or null, which clears `endsAt`; anything else is 400 `invalid_ends_on`, and a date for an administrator, or for a user made one in the same change, is 409 `administrator_cannot_end`. A change without `endsOn` keeps `endsAt` as it is.
- An ended account signs in as a disabled one does: 403 from `/Users/AuthenticateByName`, Quick Connect and `POST /admin/api/session` (`account_disabled`), and `denied` to a Silo TV's poll. Its access tokens answer 401, and its policy's `IsDisabled` is true.

### Visible libraries for apps

- Apps read and set this as the policy's `EnableAllFolders` and `EnabledFolders`.
- Jellyfin keeps the libraries shown, while Polyfin keeps those hidden. That way a library added later shows even when an app chose the libraries.

### Live TV access for apps

- The `/LiveTv` routes answer 403, as Jellyfin's do without `EnableLiveTvAccess`.
- Live TV channels listed with `Fields=MediaSources` or `MediaStreams` carry the placeholder source their details start with; the lineup is read only for their details and PlaybackInfo.

### Live TV channels per user for apps

- `GET /admin/api/live-tv/channel-choices`, for administrators, answers every group (`key`, `name`, `source`, `channels`) and a page of channels (`key`, `name`, `number`, `group`), with `total`; `q` searches channels by name or number, `group` keeps one group's, repeated `key` the channels named, and `offset` and `limit` (100, at most 500) page them.
- The user's and the group's JSON hold `liveTvChannels`: `mode` (`all`, `only` or `except`), `groups`, `channels`, `hideNewGroups` and `knownGroups`. `PATCH` takes the first four; saving with `hideNewGroups` sets `knownGroups` to the groups the server's sources have then, and had before. A rule that is not valid, or lists more than 10,000 groups or channels, is 400 `invalid_live_tv_channels`.

### Quality groups for apps

- PlaybackInfo reports the conversion of a taller version as Jellyfin reports a resolution limit (`VideoResolutionNotSupported`), describing its video at the size sent.

### Local files first per user for apps

- The user's JSON in `/admin/api/users` and a group's hold `localFirst`, which `PATCH` takes.

### Conversion permissions for apps

- With conversion off, PlaybackInfo picks the next version that plays without conversion.
- Without the user's **Can download** permission, `/Items/{id}/Download` answers 403.
- Administrators' Jellyfin apps set the same permissions through the user policy (`EnableVideoPlaybackTranscoding`, `EnableAudioPlaybackTranscoding`, `EnableContentDownloading`). The admin API's user and group JSON carry the first two apart, as `videoTranscoding` and `audioTranscoding`, which `PATCH` takes one at a time.
- The policy shows the user's own permissions, whatever the server's switches.

### Profile pictures for apps

- `/UserImage`, and the older `/Users/{id}/Images/{type}`.
- The picture of a user on the sign-in screen loads without credentials, by identifier alone, as in Jellyfin.
- The picture of a user left out of `GET /Users` for others (see [Other users for apps](#other-users-for-apps)) loads with its `tag`, the user's `PrimaryImageTag` or a session's `UserPrimaryImageTag`, or with the credentials of the user themselves or of an administrator. Without either, it answers 404, as for a user without a picture.

### Other users for apps

- `GET /Users` and `GET /Users/{id}` answer an administrator, and an API key, every user in full. Anyone else reads their own user in full, and of another user only `Name`, `Id`, `ServerId` and `PrimaryImageTag`.
- The rest of such a user is a new account's, the same for everyone: `HasPassword` true, the whole `Policy` and `Configuration` with a new user's values, and neither `LastLoginDate` nor `LastActivityDate`. Every key of a user's JSON is there but the two dates.
- A user hidden from the sign-in screen, a disabled one and one whose account ended are left out of that list. `GET /Users/{id}` answers 404 for them, as for a user who does not exist. `isHidden` and `isDisabled` filter what is left.
- `GET /Users/Public`, the sign-in screen's list, describes its users the same way.
- `GET /Users/Me` and the sign-in answers are the caller's own, in full.
- `GET /LiveTv/Info` names in `EnabledUsers`, to anyone but an administrator, the caller alone, when Live TV is enabled for them.
- Sharing a playlist, `POST /Playlists/{id}/Users/{userId}`, with a user left out of that list answers 404 `"User not found"`, as for a user who does not exist. An administrator's playlist is shared with any user.

**Compared with Jellyfin**

- Jellyfin answers every user in full to any user signed in, and the users of the sign-in screen in full to anyone ([`UserController.cs`, lines 91 to 142](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/UserController.cs#L91-L142)). Outside its dashboard, which administrators alone open, jellyfin-web shows only their names and pictures.
- Jellyfin names every user Live TV is enabled for in `EnabledUsers`, to any user signed in ([`LiveTvManager.cs`, lines 1212 to 1215](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.LiveTv/LiveTvManager.cs#L1212-L1215)), and serves every user's picture to anyone.

### Metadata language for apps

- Jellyfin sets a metadata language per library, and its apps send none per user: Polyfin reads the user's own, and the server configuration's `PreferredMetadataLanguage` stays `en`.
- Images come without a user. An image asked for with the tag of a user's language gets that image.

### Audio region for apps

- The user's JSON in `/admin/api/users` holds `audioRegion`, a BCP 47 tag (`fr-CA`, `es-419`, `pt-BR`) or empty, and `audioRegions`, the tags offered; `PATCH /admin/api/users/{id}` takes `audioRegion`.
- `GET /admin/api/account/audio-region` answers the caller's own as `{"region": "fr-CA", "regions": [...]}`, and `PUT` with `{"region": "..."}` changes it. A tag not offered is 400 `invalid_audio_region`.
- Jellyfin's `AudioLanguagePreference` has no region, and Jellyfin apps neither show nor send this setting.

### Track choices for apps

- `GET /admin/api/account/track-choices` answers `{"titles": n}`, the number of series and movies with a choice of the user signed in to the admin app.
- `DELETE /admin/api/account/track-choices` forgets them, answering 204.

### Web player theme per user for apps

- A user's JSON in the admin API has `webTheme`, `lumaaglaass`, `none` or `custom`, empty for the server's, and `webThemeLocked`, `true` while **Let them change it** is off; `PATCH /admin/api/users/{id}` sets them. A theme not offered is `400 invalid_web_theme`.
- `GET /admin/api/web-themes`, for any user signed in to the admin app, answers `serverTheme` and `themes`, those a user may be given: `lumaaglaass` and `none`, and `custom` while the Custom theme has a text.
- `GET /admin/api/account/web-theme` answers the caller's `webTheme`, `locked`, and the same `serverTheme` and `themes`; `PUT` with `{"webTheme": "none"}` changes it, `403 web_theme_locked` while **Let them change it** is off.

## Moving to Polyfin

Imports read another server or app with that side's own API, and report through the admin API. These notes list both the routes and the requests Polyfin sends.

### Server import for apps

- The admin API serves the import to administrators:
  - `POST /admin/api/jellyfin-import/users` lists a server's users, given `kind` (`jellyfin`, the default, `emby` or `plex`), `address`, and `apiKey`, or `account` with `name` and `password`. It answers `server` with its `kind`, and `keyOwner`, the user the key belongs to or who signed in, `null` for a server's key. An account the server refuses is `jellyfin_sign_in_refused`, and one it does not let sign in `jellyfin_sign_in_forbidden`.
  - `POST /admin/api/jellyfin-import` takes the same, creates the accounts and starts the import. An entry's `jellyfinPassword`, given with `watchData`, has the import sign in as that user. Connected as a user, another user's watch data needs it: without it, the answer is `jellyfin_key_owner_only`. A password the server refuses is `jellyfin_password_refused`, an account it does not let sign in `jellyfin_sign_in_forbidden`, and a sign-in that opens another user's session `jellyfin_other_user`. Each names the `jellyfinId`, and comes before anyone is created. `ratings`, `collections` and `playlists`, each `true` when left out, choose the extras (see [Ratings, collections and playlists](moving-to-polyfin.md#ratings-collections-and-playlists)).
  - `GET /admin/api/jellyfin-import` reads the import, and `POST /admin/api/jellyfin-import/stop` stops it. The import names its `server.kind`, `startedBy` (`id` and `name`), `own`, set for a user's import of their own watch history, and `extras` (`ratings`, `collections`, `playlists`), what it brings. Each user names what was read: `read` (the items with watch data, and the titles of the collections and playlists), for Plex `sections`, `listed` and `history` (`null` for Jellyfin and Emby), and `matched`; what was done: `played`, `resumed`, `favorites`, `ratings`, `watchlist`, `collections` and `playlists` (those created), `listTitles` (the titles added to collections and playlists an earlier import brought), `upToDate` (the marks, resume points, favorites and ratings Polyfin already had, and the collections and playlists an earlier import brought that held every title found) and `undated` (the resume points without a date, not added); `unmatchedCount`, the titles not found, kept under the source `jellyfin`, `emby` or `plex` of the import-titles routes (see "Titles an import did not find") with the `reason` `no_identifier`, `not_found`, `not_in_library`, `other_episode_order` or `episode_not_placed`; `skipped`, the collections and playlists not created, each with its `kind` (`collection` or `playlist`) and `name`; `problem`; and `nothingAdded`, `null` unless the user's import ended without a problem and added nothing: `up_to_date`, `nothing_played`, `no_sections`, `plex_owner_nothing_watched` or `plex_no_history`.
  - While any import runs, starting another is `jellyfin_import_running` (409).
  - The key and passwords are never answered back.
- Polyfin reads Jellyfin with `GET` requests, sending the key or session token as `Authorization: MediaBrowser Token="…"`: `/System/Info/Public`, `/Users`, `/Users/Me` (which Jellyfin answers a server's key with an error, and a user's key with that user), and `/Users/{id}/Items` with `Recursive`, `IncludeItemTypes`, `Filters` (`IsPlayed`, `IsResumable`, `IsFavorite`, and `Likes` for the ratings) and `Fields=ProviderIds`, then the episodes' series by `Ids`, which gives each one's `DisplayOrder`. For each series with an episode to place, it lists the series' episodes once, a page at a time: `ParentId` set to the series, `Recursive=true`, `IncludeItemTypes=Episode`, `Fields=ProviderIds` and `EnableUserData=false`, reading `PremiereDate`. For the collections, it lists `IncludeItemTypes=BoxSet`, then each one's titles with `ParentId`; for the playlists, `IncludeItemTypes=Playlist`, then each one's entries with `GET /Playlists/{id}/Items?UserId=…`, as that user sees them.
- It signs in with `POST /Users/AuthenticateByName`, naming itself and a device of its own in the `Authorization` header as Jellyfin's apps do, and signs out with `POST /Sessions/Logout`.

### Emby and Plex import for apps

- The import's API is Jellyfin's, with `kind` set to `emby` or `plex`. Plex takes its owner's token as `apiKey`, and no `account` nor `jellyfinPassword`. With the owner signed in to Plex, `plexOwner` `true` reads each account with its own token, and an entry's `plexPin` is a Home profile's PIN; a PIN Plex refuses is `plex_profile_pin_refused` with the entry's `jellyfinId`, and an account that does not own the server `plex_not_owner`.
- `POST /admin/api/jellyfin-import/plex/sign-in`, `POST /admin/api/jellyfin-import/plex/sign-in/poll` and `DELETE /admin/api/jellyfin-import/plex/sign-in` sign the administrator in to Plex as a user's own sign-in does (see [Plex, signing in](moving-to-polyfin.md#plex-signing-in)), whether or not users may import from another server. `POST /admin/api/jellyfin-import/plex/owner` takes the connection (`kind` `plex`, `address`, `apiKey`) and answers `accounts`, each account but the owner's by its identifier: `all`, `pin` (a Home profile with a PIN: everything with it, plays only without) or `plays`. The import takes the sign-in over: once it starts, the sign-in has ended.
- With the owner signed in, Polyfin also asks plex.tv `GET /api/v2/resources?includeHttps=1&includeRelay=1` with the account's token, to find the server among those it owns; `GET /api/servers/{machineIdentifier}/shared_servers`, in XML, whose `SharedServer` entries give each account's `userID`, the identifier `/accounts` lists it by, and its `accessToken`; `GET /api/v2/home/users`, whose `id` is that same identifier; and, for a profile, `POST /api/v2/home/users/{uuid}/switch?pin=…`, then `GET /api/v2/resources` with the profile's token for its own token for the server. An account read with its own token is read as a user's own import reads it, never `/accounts` nor the history.
- Emby is read under `/emby` when the address does not end with it, else at the address given, with the key in `X-Emby-Token`. The requests are Jellyfin's, but for `/Users/Me`, which Emby does not have: a key is taken only when `GET /Auth/Keys` lists it among the server's API keys. Lists ask for `Fields=ProviderIds,UserDataPlayCount,UserDataLastPlayedDate`, without which Emby leaves the play count and date out; a series' episodes ask for `Fields=ProviderIds,PremiereDate`. Signing in sends the app and device in `X-Emby-Authorization`.
- Plex is read in JSON (`Accept: application/json`), with the token in `X-Plex-Token` and Polyfin's device in `X-Plex-Client-Identifier`: `/identity`, `/`, `/accounts` (account 1 is the owner, account 0 nobody), `/library/sections`, each movie and show section's `/library/sections/{key}/all` with `type=1` or `type=2` and `includeGuids=1`, the show sections' episodes with `type=4` and `includeGuids=1`, once per import, for the owner and the accounts read from the history alike, reading `originallyAvailableAt`, and `/status/sessions/history/all?accountID=…&sort=viewedAt:desc` for the other accounts, a page at a time with `X-Plex-Container-Start` and `X-Plex-Container-Size`. A history row whose `accountID` is not the one asked is left out, and one without a `ratingKey`, a title deleted from the libraries, is listed as `not_in_library` once per title. The collections come from each movie and show section's `/library/sections/{key}/collections`, then `/library/collections/{ratingKey}/children`; the playlists of an account read with its own token from `/playlists?playlistType=video`, then `/playlists/{ratingKey}/items`. A collection's or playlist's title that no library section lists is `not_in_library`.

### Own watch history import for apps

- `GET /admin/api/account/server-import` answers `enabled`, `letterboxd` (whether a Letterboxd export may be imported), `searchable` (whether a metadata addon of the server searches movies), `collections` (whether the user may manage collections, and so bring a server's), and `import`, the user's latest import running or ended, from a server or Letterboxd (`kind` `letterboxd`), `null` when none.
- `POST /admin/api/account/server-import` takes `kind` (`jellyfin` or `emby`), `address`, `name` and `password`, and `ratings`, `collections` and `playlists`, each `true` when left out, and answers `import`; `collections` is ignored for a user who may not manage collections. A refused name or password is `jellyfin_sign_in_refused`, an account the server does not let sign in `jellyfin_sign_in_forbidden`, a member's server on a local network, or redirecting there, `403` `private_network`, as for their addons; the other address errors are those of the administrator's import. For Plex it takes `kind` `plex`, `server` and `watchlist` (see [Plex, signing in](moving-to-polyfin.md#plex-signing-in)). A Letterboxd export is sent as described below.
- Polyfin sends the sign-in, the items requests and the sign-out of the administrator's import, never `/Users`.

### Plex sign-in for apps

- `POST /admin/api/account/server-import/plex/sign-in` starts the caller's sign-in, dropping the one they held, and answers `link`, Plex's sign-in page with the PIN's code, and `expiresAt`.
- `POST /admin/api/account/server-import/plex/sign-in/poll` answers 202 and `pending` until Plex signs the caller in, then the account: `name`, `profiles` (`id`, `name`, `managed`, `protected`), `profile`, the one read, and `servers` (`id`, the machine identifier, `name`, `owned`, `preselected`). An expired or ended sign-in is `plex_sign_in_ended` (409).
- `POST /admin/api/account/server-import/plex/profile` takes `profile` and `pin`, and answers the account; a PIN Plex refuses is `plex_profile_pin_refused`.
- `DELETE /admin/api/account/server-import/plex/sign-in` drops the sign-in and signs it out.
- `POST /admin/api/account/server-import` with `kind` `plex`, `server` and `watchlist` (by default `true`), and `ratings`, `collections` and `playlists` as for Jellyfin, starts the import; a server the account does not reach is `plex_unknown_server`, one none of whose addresses answers as it `plex_server_unreachable` (the sign-in is kept), a member's server that answers at none of its public addresses and has one on a local network, which only an administrator's import asks, `403` `private_network` (the sign-in is kept), and plex.tv failing `plex_tv_failed` or `plex_tv_unreachable`.
- Polyfin asks plex.tv, with its client identifier in `X-Plex-Client-Identifier` and `X-Plex-Product` `Polyfin`: `POST /api/v2/pins?strong=true`, `GET /api/v2/pins/{id}` once a second at most, `GET /api/v2/user`, `GET /api/v2/home/users`, `POST /api/v2/home/users/{uuid}/switch?pin=…`, `GET /api/v2/resources?includeHttps=1&includeRelay=1`, and `DELETE /api/v2/users/signout`; and Plex's Discover service `GET /library/sections/watchlist/all?includeGuids=1`, 100 items a page, and `GET /library/metadata/{ratingKey}?includeGuids=1`. The server is read as the owner's import reads it, with the server's token, but neither `/accounts` nor the history.

### Letterboxd import for apps

- `POST /admin/api/account/server-import`, or `/admin/api/users/{id}/server-import` for an administrator, takes the export as `multipart/form-data`: `kind` (`letterboxd`), `file`, and `watchlist`, `ratings` and `likesAsFavorites` (`true` or `false`, by default `true`, `true` and `false`).
- It answers `import`: `movies`, `searched`, `added` (`played`, `watchlist`, `ratings`, `favorites`), `unmatchedCount` and `unmatched` (`name`, `year`, `link`, `reason`: `not_found`, `ambiguous` or `search_failed`).
- `GET /admin/api/users/{id}/server-import` answers `searchable` and the user's Letterboxd `import`.

### App connections for apps

- `GET /admin/api/account/app-import` also answers `connections`, each with its `app`, `account` (`null` when the app gives none), `connectedAt`, `connectedBy` (`id` and `name`, `null` once that account is deleted), `problem` (`sign_in_refused`, or `null`), `paused`, `importing`, `lastImport` (`at`, `read`, `played`, `resumed`, `watchlist`, `unmatched` and `problem`: `unreachable`, `rate_limited`, `unexpected`, `profile_missing`, `profile_locked` (a Stremio profile asking for a PIN Polyfin does not have), `sign_in_refused`, `internal`, or `null`) and `nextImportAt`, the last import, or the connection, plus the interval set (`null` while stopped or paused), and `importEveryMinutes`, the interval, and `secretKey`, whether the server has `POLYFIN_SECRET_KEY`: without it, what a connection signs in with is stored unencrypted. What a connection signs in with is never answered.
- The sign-in routes take `stayConnected`; the account read answers it back, and the import of it saves the connection.
- `POST /admin/api/account/app-connections/{app}/import` imports at once, and answers `connection`. A connection stopped is `app_connection_stopped`, none `app_not_connected`, and the setting off for a user `server_imports_disabled`.
- `DELETE /admin/api/account/app-connections/{app}` disconnects, even with the setting off, and answers `204`.
- An administrator's routes are the same under `/admin/api/users/{id}`, and answer the user's connections under `/admin/api/users/{id}/app-import`.

### Titles an import did not find

- Each import keeps the titles it did not find, per account and source (`nuvio`, `stremio`, `trakt`, `simkl`, `letterboxd` for the import by name and year, `jellyfin`, `emby`, `plex`), with what each would have imported. A title linked to its IMDb or TMDB title gets that at once, and each later import of the source imports it as that title.
- `GET /admin/api/account/import-titles` answers `sources`, each with its `source`, `notFound`, the titles not linked, and `linked`, sorted by source, only the sources with titles kept.
- `GET /admin/api/account/import-titles/{source}` answers `titles`, each with its `key`, `kind` (`movie`, `series` or `episode`), `name` (the series' for an episode), `year` (`null` when unknown), `ids`, what the source names it by, `season` and `episode` (`0` but for an episode), `reason`, and `link`, `null` when not linked, else `kind` (`movie` or `series`), `imdb` (`""` when none), `tmdb` (`0` when none), `name`, `year` (`null` when unknown), `linkedAt` and `linkedBy` (`id` and `name`, `null` once that account is deleted). The episodes of a series share its `key`, and one link covers them all.
- `PUT /admin/api/account/import-titles/{source}/links` takes `key` and `target`, an IMDb or TMDB identifier or address, and answers `link`. A target that is neither is `invalid_target`, a movie for a series or a series for a movie `kind_mismatch`, a TMDB identifier no title has `target_not_found`, and a key the list does not have `not_found`.
- `DELETE /admin/api/account/import-titles/{source}/links` takes `key`, and answers `204`, or `not_found` when the title has no link. What the link imported stays.
- An administrator's routes are the same under `/admin/api/users/{id}`, for the user `{id}`.

### Nuvio import for apps

- `GET /admin/api/account/app-import` answers `enabled`, `addonsAllowed`, and `import`, the import into the user's account running or the last one, `null` when none.
- `POST /admin/api/account/app-import/nuvio` takes `backend` (empty for Nuvio's own), `email`, `password` and `stayConnected`, and answers `key`, `app`, `stayConnected`, and `profiles`, each with its `id`, `name`, counts (`entries`, `played`, `resumes`, `library`) and `addons`, each with its `index`, `name` and `address`, redacted to its host. A refused email or password is `nuvio_sign_in_refused`, an invalid address `invalid_nuvio_address`, a member's backend on a local network, or redirecting there, `403` `private_network`, as for their addons, a backend that does not answer `nuvio_unreachable`, something else answering `not_nuvio`, a backend asking to wait too long `nuvio_rate_limited`, and a backup of another version `nuvio_backup_unsupported`, with its `version`.
- `POST /admin/api/account/app-import` takes `key`, `profile` and `addons`, the indexes of the addons to add, and answers `import`.
- An administrator's routes are the same under `/admin/api/users/{id}/app-import`, for the user `{id}`.
- An import names its `app`, `profile`, `user` and `startedBy` (`id` and `name`), `state` (`running`, `done` or `failed`), its counts (`read`, `played`, `resumed`, `watchlist`: the titles added to the Watchlist, `unmatchedCount`), `unmatched` (`id`, `name`, `type`, `season`, `episode`, `reason`), and `addons` (`name`, `address`, `installed`, `problem`).
- Polyfin reads Nuvio's public configuration at `GET {backend}/.well-known/nuvio` for its publishable key, signs in with `POST {backend}/auth/v1/token?grant_type=password`, reads the account with one `POST {backend}/rest/v1/rpc/sync_export_account_backup`, which must answer `format` `nuvio_account_backup` and `version` 1, and signs out with `POST {backend}/auth/v1/logout?scope=local`, which ends its own session only. A connection renews its session with `POST {backend}/auth/v1/token?grant_type=refresh_token` before each read, and keeps the new refresh token, the old one being refused from then on. The key goes in the `apikey` header and the session's token in `Authorization: Bearer …`, never in an address. A `429` or `503` answer with `Retry-After` is waited for.

### Stremio import for apps

- `POST /admin/api/account/app-import/stremio/link` asks for a link code, and answers `code` and `link`, the address to approve it at, never a key. A user waits for one code at a time, for 5 minutes.
- `POST /admin/api/account/app-import/stremio/link/poll` takes `stayConnected`, answers `202` and `pending` until the code is approved, then reads the account, signs out unless asked to stay connected, and answers it as `…/nuvio` does. A code expired, already used, or never asked for is `stremio_link_expired`.
- `POST /admin/api/account/app-import/stremio/password` takes `email`, `password` and `stayConnected`, and `POST /admin/api/account/app-import/stremio/key` takes `key` and `stayConnected`; both answer the account read. A refused email or password is `stremio_sign_in_refused`, a refused key `stremio_key_refused`, Stremio not answering `stremio_unreachable`, and an answer Polyfin does not read `stremio_unexpected`.
- Each profile of the account read has `locked` `true` when it asks for its PIN: it has no counts nor addons until `POST /admin/api/account/app-import/stremio/unlock` opens it, which takes `key`, the account held, `profile`, its `id`, and `pin`, and answers the account held again, the profile read. A wrong PIN is `stremio_pin_refused`, a profile that is not the account's or asks for no PIN `invalid_request`, and the account no longer held `app_import_expired`. Importing a profile still locked is `invalid_request`.
- An unmatched series whose episodes could not be read has the `reason` `episode_list`.
- Polyfin asks for a link code with `GET https://link.stremio.com/api/v2/create?type=Create` and polls it with `GET https://link.stremio.com/api/v2/read?type=Read&code=…`, signs in with `POST https://api.strem.io/api/login` (`email`, `password`, `facebook` `false`), reads the account's email and profiles with `POST https://api.strem.io/api/getUser` (`premiumPrefs.userProfiles`, each with its `_id`, `name`, `isMaster` and `hasPin`), opens a profile's session with `POST https://api.strem.io/api/premiumPrefs/authenticateProfile` (`type` `AuthenticateProfile`, `profileId`, `pin`, `null` for none), which answers its `authKey`, reads the library with `POST https://api.strem.io/api/datastoreGet` (`collection` `libraryItem`, `ids` `[]`, `all` `true`) and the addons with `POST https://api.strem.io/api/addonCollectionGet` (`update` `true`), with the account's key or the profile's, and signs out with `POST https://api.strem.io/api/logout` the keys it obtained, never a key pasted. Keys and PINs go in bodies, `authKey` and `pin`, never in an address.

### Connected account import interval for apps

- `GET /admin/api/settings` answers `importEveryMinutes`, in minutes, its choices in `bounds`. `PUT` takes one of them; any other is `invalid_import_every_minutes`.

## Invites and share links

Invite links create accounts; share links let a guest watch one title without one. Both are admin API routes, with public pages for the guest.

### Invite links for apps

- The admin API serves the links to administrators:
  - `GET /admin/api/invites` lists them, the newest first: `id`, `maxUses`, `uses`, `expiresAt` (null for never), `createdAt`, `revokedAt`, `model`, `group` and `createdBy` (each `id` and `name`, or null; `createdBy` is null once that user is deleted, `group` once that group is), `state`: `active`, `used_up`, `expired` or `revoked`, and `accountsEndInDays` (null for never).
  - `POST /admin/api/invites` creates one from `maxUses` (1 by default, up to 100), `expiresInDays` (7 by default, up to 365, `null` for never), `modelUserId` (null or left out for a new user's settings), `groupId` (null or left out for none) and `accountsEndInDays` (up to 365, null or left out for never). It answers 201 with the link as listed, plus its `token` and its `url`, which is null without a public address: the link is then `/admin/invite/<token>` on the server's address. The token is never answered again. Errors: `invalid_invite_uses`, `invalid_invite_expiry`, `invalid_invite_model`, `invalid_group` and `invalid_invite_account_end`.
  - `POST /admin/api/invites/{id}/revoke` revokes one, and answers it.
- The guest's page uses two routes that need no session:
  - `GET /admin/api/invite/{token}` answers `serverName` while the link may create an account.
  - `POST /admin/api/invite/{token}` with `name` and `password` creates the account. It answers 201 with `user` (`id`, `name`, `isAdministrator`, `imageTag`) and `webClient`. Without the web player (`webClient` false), the answer opens an admin session, as signing in does. With it, the page signs in with `POST /Users/AuthenticateByName` as jellyfin-web does, naming jellyfin-web's app and device, and keeps the session where jellyfin-web 12.4 reads it, in `jellyfin_credentials` in the browser's local storage.
  - A token that is no link's answers 404 `invite_unknown`, and a link used up, expired or revoked 410 `invite_used_up`, `invite_expired` or `invite_revoked`. A refused name or password answers as creating a user does: `invalid_name`, `invalid_password` or `name_taken`. Too many failures answer 429 `too_many_attempts`, with `Retry-After`.

### Share links for apps

- The admin API serves a user's own links: `GET /admin/api/account/share-links` answers `allowed` (whether the user may make one now) and `links`; each link has `id`, `user` (`id`, `name`), `item` (`id`, `kind`: `movie` or `episode`, `name`), `maxViewers`, `createdAt`, `expiresAt`, `revokedAt`, `plays` and `state`: `active`, `expired` or `revoked`. `POST /admin/api/account/share-links` makes one from `itemId`, `expiresInHours` (1, 24 by default, 168 or 720) and `maxViewers` (1 by default, up to 5), and answers 201 with the link, its `token` and its `url` (null without a public address: the link is then `/share/<token>`). Errors: 403 `share_links_off`, 400 `not_shareable`, `invalid_share_expiry` or `invalid_share_viewers`, 404 `not_found`. `POST /admin/api/account/share-links/{id}/revoke` revokes one.
- `GET /admin/api/account/share-titles?search=…` finds movies and series to share, `GET /admin/api/account/share-titles/{id}` describes one title and `GET /admin/api/account/share-titles/{id}/episodes` lists a series' episodes.
- Administrators: `GET /admin/api/users/{id}/share-links` and `POST /admin/api/share-links/{id}/revoke`. Users carry `canShare`, and the settings `shareLinks`.
- The guest's page uses `GET /share/{token}`, `GET /share/{token}/image/primary` and `…/backdrop`, `POST /share/{token}/play` (whose JSON body may give `position`, in seconds, to start at, and which answers `session`, or `error`: `limit`, `viewers`, `hours`, `busy` or `unavailable`), `GET /share/{token}/play/{session}/master.m3u8` with its playlists and segments, and `POST /share/{token}/play/{session}/progress` and `…/stop`. A link that opens nothing answers 404 `unknown`, or 410 `expired`, `revoked`, `off` or `unavailable`. The page carries the link's ID as `data-link`, and keeps the guest's position in the browser's `localStorage` as `polyfin.share.<link ID>`: `{"position": seconds, "savedAt": milliseconds}`.

### Share button for apps

- The script asks `GET /Polyfin/Items/{id}/Share`, with the web player's token. It answers `{"Shareable": true, "Url": "/admin/me/account?share=<id>#shared-links"}` when the title may be shared, and `{"Shareable": false, "Url": null}` otherwise.

## Libraries, search and sort

Libraries come from addons' catalogs, read a page at a time. Listings, search and sorting answer from those pages, so some answers differ from a Jellyfin library scanned whole.

### Library menu visibility for apps

- `GET /Polyfin/UserViews` lists the views `/UserViews` gives the caller, in the same order, as `{"Items": [{"Id": <the view's Id>, "HideInMenus": <true when the web player's menus leave it out>, "Catalog": <true for a library that lists an addon's catalog whose titles Polyfin does not store>}]}`.
- Polyfin's own Live TV, Playlists and Collections views are never left out, and never `Catalog`. Libraries of collections, of music, of local folders and of IPTV sources are not `Catalog` either. The Watchlist is a playlist, not a view: `/UserViews` does not list it. Every user has a Watchlist playlist from the start, so `/UserViews` lists the Playlists view for everyone.
- The web player's Polyfin script opens a `Catalog` library on its default screen, not on Suggestions, from the title of its home row (see [Libraries and home page](web-client.md#libraries-and-home-page)).

### Libraries shown as movies and shows for apps

- The library is a `CollectionFolder` without `CollectionType`. `/Items?ParentId=<library>&Recursive=true&IncludeItemTypes=Movie,Series` lists its titles as `Series` and `Movie` items, and `IncludeItemTypes=Movie` or `Series` alone lists them with a `TotalRecordCount` of that kind alone, as for an `anime` library (see [What catalogs list](addons-and-libraries.md#what-catalogs-list)).
- `/Shows/{id}/Seasons`, `/Shows/{id}/Episodes`, `/Shows/NextUp`, `/UserItems/Resume`, `PlaybackInfo` and the streams answer them as other series, episodes and movies.
- The `Id`s of a catalog of other videos' titles are not those of the folders and videos they were: switching gives users' data to the new items, and the former ones answer 404. Titles typed movies and series, and those of a movie or series catalog, keep their `Id`s.

### Show as for apps

- A library shown as movies and shows is a `CollectionFolder` without `CollectionType`. A movie or series catalog's library shown so lists `Movie` and `Series` items, and a title of another type as a folder or a video; `IncludeItemTypes` lists and counts the kinds asked for. Item `Id`s are those of the same titles as listed.
- An `anime` catalog's library shown as shows is a `CollectionFolder` of `CollectionType` `tvshows`, shown as movies a `movies` one. It still lists and counts exactly the kinds `IncludeItemTypes` asks for, and `/Items/Latest` keeps both kinds. Item `Id`s and user data do not change with the choice.
- A library of other videos shown as movies is a `CollectionFolder` of `CollectionType` `movies`. It lists the `Movie` and `Series` items of movies and shows, with the same `Id`s: `IncludeItemTypes=Movie` lists and counts its movies alone, and `/Items/Latest` keeps both kinds. Switching between movies and shows and movies keeps `Id`s and user data; switching from or to home videos changes them (see [Other videos as movies and shows](#other-videos-as-movies-and-shows-for-apps)).
- The admin API's libraries carry `showAs`, one of `showAsChoices` (`home_videos`, `listed`, `movies_and_shows`, `shows`, `movies`), or null while no one chose, saved with `PUT /admin/api/scopes/{scope}/libraries`. A library saved with `showAs` null keeps the one it has. `showAsChoices` is empty for the catalogs that offer none, and a `showAs` the catalog does not offer is refused with `invalid_library`.

### Other videos as movies and shows for apps

- The library is a `CollectionFolder` without `CollectionType`. Its titles are `Series` and `Movie` items: `/Items?ParentId=<library>&Recursive=true&IncludeItemTypes=Movie,Series` lists them, `IncludeItemTypes=Movie` or `Series` alone lists and counts that kind only (see [What catalogs list](addons-and-libraries.md#what-catalogs-list)), and `/Shows/{id}/Seasons`, `/Shows/{id}/Episodes` and `/Shows/NextUp` answer a show as any other.
- The `Id` of a title and of its videos changes when the choice is switched; a title's `Id` stays when its details gain or lose videos.

### Libraries of mixed kinds for apps

- A library whose titles are of several kinds, such as an `anime` library or one shown as movies and shows, lists and counts only the kinds a listing asks for. `/Items?ParentId=<library>&Recursive=true&IncludeItemTypes=Series` reads the catalog's first 500 titles, or its **Maximum titles** when lower, keeps its shows, and answers them a page at a time with a `TotalRecordCount` that counts them alone, so that apps page through them to the end. A title whose details are not known after 5 seconds has no kind yet: it is left out until they are, and the listing tells that more may follow.
- Jellyfin counts and pages the items of the types asked for in the same query ([ItemsController.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemsController.cs#L381-L394), [L626-L629](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemsController.cs#L626-L629)); Polyfin counts them among the titles it reads, so a catalog longer than 500 titles counts its first 500.
- A library shown as movies and shows answers the apps that ask for `Movie` or `Series` alone each kind with its own count. Apps that list only movies and shows ask libraries for `Movie` and `Series` items only.

### Folders of videos for apps

- A folder is a `Folder` item (`IsFolder` true) with `ChildCount`, `RecursiveItemCount` and `UserData.UnplayedItemCount`; its videos are `Video` items whose `ParentId` is the folder, and `/Items?ParentId=` lists them. A title without videos is a `Video` item of the library. The library's `CollectionType` is `homevideos`.
- `/Items?ParentId=<library>&Recursive=true&IncludeItemTypes=Video` lists the videos through the folders, and tells more may follow while a folder's details are not known yet. `IncludeItemTypes=Folder` with `searchTerm` searches folders.
- A title keeps its item when its details gain or lose videos: it is listed as a folder or a video as they tell.
- A folder's videos listed with `IncludeItemTypes`, `ExcludeItemTypes`, `MediaTypes` or `Filters=IsFolder` count only those kept in `TotalRecordCount`, as Jellyfin counts a folder's children.
- A folder plays nothing itself: its `PlaybackInfo`, `/Videos/{id}/stream` and `/Items/{id}/Download` answer 400, as Jellyfin's do for an item without media sources (see [Opening streams and downloading files](#opening-streams-and-downloading-files)). It is no series: `/Shows/{id}/Seasons` and `/Shows/{id}/Episodes` answer 404, as Jellyfin's do ([TvShowsController.cs, lines 261 to 263 and 351 to 355](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/TvShowsController.cs#L261-L355)). Apps open it with `/Items?ParentId=`, and play it as jellyfin-web does, through its videos.

### Folders of videos sorting for apps

- A folder lists its videos in the order its addon gives them, whatever `SortBy` asks, unless the listing is `Recursive` and names item types, as jellyfin-web's **Videos** view does: Jellyfin sorts a folder's children as asked, and jellyfin-web asks a folder's page for them by name.
- A folder of a home videos library answers `/Shows/{id}/Episodes` and `/Shows/{id}/Seasons` with 404 in Jellyfin ([TvShowsController.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/TvShowsController.cs#L261-L264)) as in Polyfin; shown as a show, the title answers them.

<a id="libraries-by-name-for-silo-s-apps"></a><a id="libraries-by-name-for-silos-apps"></a>

### Libraries by name for Silo apps

Silo's apps sort a library by title and jump to a letter (see [Title order and A to Z](silo-apps.md#title-order-and-a-to-z)). Polyfin's answers to them read two routes of its own, which take `ParentId`, a library, with `IncludeItemTypes`, `Recursive` and `Genres` as `/Items` does, and `SortOrder`. Another parent answers 404, a hidden library 401, and a library whose titles Polyfin does not store, an addon's catalog or a library of collections, 501.

- `GET /Polyfin/NameOrder` lists a page of the library's titles by name, from `StartIndex`, `Limit` of them, as `/Items` answers, with `Fields`. `TotalRecordCount` is the number of titles sorted.
- `GET /Polyfin/NameOrder/Letters` answers `Total`, `Whole` (the order holds the whole library), `Letters`, each a `Letter` (A to Z or `#`), its `Count` and the `Position` of its first title, and `Runs`, the blocks of consecutive titles of one letter, each a `Letter` and a `Position`.
- The order is that of every title of an IPTV source's movies or series, or of a local folder, up to 50,000 and the library's maximum, by sort name without regard to case or accents, within the user's parental control and blocked genres, without the titles they hid. It is kept 30 minutes after the last listing that read it, one order for the users who see the library alike (the same limits, addons, metadata language and hidden titles), for every kind of title: each listing keeps the kinds its `IncludeItemTypes`, `ExcludeItemTypes`, `MediaTypes` and `Filters` ask for. A change to what a stored library lists sorts it again at the next listing: a folder's scan, a link to a title, an IPTV source's refresh or new options, an addon or library changed, or a metadata edit. A listing that reads an order whose titles were read more than 2 minutes before answers from it, and the order is sorted again in the background, so that what no change counts, such as a name read since in the user's language or a rating, shows within one listing. Two orders are sorted at once on the server at most, the others waiting their turn, and a sort stops once no listing waits for it.
- Once Polyfin started and read the libraries' first pages, it sorts by name the server's stored and addon libraries each user sees, one at a time, so that the first listings after a restart find their order rather than wait for it: about 200 ms for a library of 10,000 titles. Each library waits until the apps' requests leave the server free for a second, so that the first screens of the apps that come back after a restart are not slowed; a server never free that long sorts them a minute after the first pages were read. The orders sorted ahead take at most half of what the orders may keep. Every hour, the orders no listing read for 30 minutes are dropped.
- `/Items` lists the same order by name, and the library's other orders, as jellyfin-web's Sort menu asks (see [Stored libraries sorted for apps](#stored-libraries-sorted-for-apps)).

### Stored libraries sorted for apps

jellyfin-web's Sort menu orders a library by Name, Date added, Release date, Year, Community rating or Runtime. A library whose titles Polyfin stores, an IPTV source's movies or series or a local folder, comes in that order on every page:

- A listing with a library as `ParentId`, `Recursive=true` and title types, such as `IncludeItemTypes=Movie`, whose first `SortBy` is `SortName`, `DateCreated`, `PremiereDate`, `ProductionYear`, `CommunityRating` or `Runtime`, pages through the library's order by that key, ascending or descending as its first `SortOrder` asks, from `StartIndex`, `Limit` titles. `/Users/{userId}/Items` answers the same. `TotalRecordCount` counts the titles the listing keeps.
- Titles of one value come by name, in the direction the listing's `SortOrder` gives `SortName` when a later `SortBy` names it, else in the first key's. The other keys change nothing.
- `DateCreated` sorts by the date each title gives as its own `DateCreated`, on every listing and on its page: an IPTV source's title the date its provider gives, a local folder's the date of its latest file, a home video when it was recorded. A title its provider gives no date gives its premiere date once it is out, as a title is added once it is out: one released next year, as one without a premiere date, gives none and sorts as no date, so it never leads the titles added last. A series' seasons and episodes carry the series' date. Titles of one date keep the order the library's source lists them in, the latest added first. `ProductionYear` is a title's year, else its premiere date's. `Runtime` is how long a local folder's movie file plays; an IPTV source's lists give none. `CommunityRating` is the rating the provider lists, MDBList's when its key is set, or an administrator's edit.
- As in Jellyfin, a title without a value comes first in ascending order and last in descending order.
- The order holds what the order by name for Silo's apps above holds: every title up to 50,000 and the library's maximum, within the user's parental control and blocked genres, and the listing's rating filters, without the titles they hid. Each order is kept as the order by name is, sorted from it, unless what the library lists changes first, as above, and two orders are sorted at once on the server at most.
- A library of collections keeps its catalog's order past its first page: a listing that fits on its first page is sorted as asked. An addon's catalog is sorted as [Addon libraries sorted for apps](#addon-libraries-sorted-for-apps) tells.

### Addon libraries sorted for apps

A library of an addon's catalog is read a page at a time, so its Sort menu works on the titles Polyfin has read of the catalog:

- **Name** shows the catalog's order. Apps send the same request for their default order and for Name (`SortBy=SortName`, ascending), and a popular or trending catalog's own order is what it is for; its first page stays as fast as before.
- **Name, descending** sorts the titles by name.
- **Date added, Release date, Year, Community rating and Runtime** (`DateCreated`, `PremiereDate`, `ProductionYear`, `CommunityRating`, `Runtime` as the first `SortBy`) sort the titles by that key, ascending or descending, as stored libraries do above. A title's `DateCreated` is its date added, as [Dates added of catalog titles](#dates-added-of-catalog-titles) describes it, the same in every listing and on its page; titles of one date added keep the catalog's order.
- A sorted listing first reads the titles it reaches in the catalog's order, as a listing in that order reads them, so a library sorted before it was ever opened shows titles at once. Then the rest of the catalog is read in the background, up to the most titles the library lists, after the pages users wait for. Until it is read, the listing sorts the titles read so far: `TotalRecordCount` counts them and `X-Polyfin-Partial-Total` is `true`. The next listings sort more of it, then all of it.
- Once the catalog is read whole, or up to the most titles the library lists, the order is kept as a stored library's is above, while the catalog's pages stay as they are: a page the addon gives anew, a metadata edit, or an addon or library changed sorts again. A user under parental control or with blocked genres has the pages read so far sorted, without the reading in the background. After a restart, the library is sorted ahead from the pages kept, as stored libraries are above, asking the addon for no page it does not keep.

### Dates added of catalog titles

An addon's catalog gives no date added: Polyfin notes when it first saw each title in each catalog of the user's libraries (see [New in your libraries](home-rows.md#new-in-your-libraries)), and a title tells one date added, the same as its `DateCreated` in a library's listings, sorted by date added or not, in its details, in the listings without a library and in the favorites, playlists and other lists sorted by `DateCreated`, whenever `Fields` asks for it.

- **The day:** the day Polyfin first saw the title in one of the catalogs of the user's libraries, the earliest, in UTC, even in a library whose catalog listed it later. The titles of a new server's first read of the catalogs, page after page seconds apart, are all of that day. A library hidden from the user no longer counts, so hiding the library that listed a title first can move its date later.
- **The time of day** follows the title's release week, around noon UTC, so that an app sorting titles by `DateCreated` itself, as some do for their rows of the titles added last, gets the newest releases of a day first. Each week from 1 January 1900 to the end of 2136 takes a second of its own, from 10:16:57 to 13:43:03 UTC, a later week a later second, and the titles released in one week share it. A title released before 1900 takes the first week's second, one after 2136 the last week's. Around noon, the date shown is the UTC day in every time zone from UTC-10:00 to UTC+10:00; farther east or west, an app showing local dates may show the day before or after.
- **No release date, or one to come:** a title without a release date, or released after today, takes 10:16:56 UTC, the second before the first week's, after the titles of its day already out. It moves to its release week's second once it is out.
- **Its own date:** a title of an IPTV source or a local folder keeps the date its source gives, else its premiere date once it is out (see [Stored libraries sorted for apps](#stored-libraries-sorted-for-apps)). A catalog title Polyfin never saw in a catalog of the user's libraries, such as one found by a search, tells its release date once it is out, and no date while it is to come.
- Sorting by `DateCreated` compares these dates, whatever the title's source, so that the dates a sorted listing tells go down, or up, page after page.

### Libraries hidden from the top bar for apps

- The web player's Polyfin script reads the choice from `GET /Polyfin/UserViews` (see [Libraries left out of the web player menus](jellyfin-compatibility.md#libraries-left-out-of-the-web-player-menus)) and hides the library's links with a style. `/UserViews` and every other answer list the library as before.

### Titles local folders hold for apps

- `/Items?ParentId=<library>` and `/Items/Latest?ParentId=<library>` leave the titles out; the title's own requests, search, `/Shows/NextUp` and `/UserItems/Resume` answer it as before, under the same `Id`.
- The admin API's libraries carry `skipLocal`, saved with `PUT /admin/api/scopes/{scope}/libraries`, and `skippable`, which tells the catalogs that take it. `skipLocal` on another catalog is refused with `invalid_library`.

### Library images for apps

- The library's image is its Primary image: `/UserViews` and `/Items` give its tag in `ImageTags`, `/Items/{id}/Images/Primary` serves it, and `/Library/VirtualFolders` names the library as its `PrimaryImageItemId`.
- The automatic image is looked up again with the catalog's pages, after **Refresh catalogs after (minutes)**. Its tag changes with the title it comes from. `/UserViews` never waits for it: until it is found, the library shows the image found last, or none.
- A generated image's tag changes with the library's name and with the titles it shows (see [Generated images](artwork-and-editing.md#generated-images)). `/UserViews` never waits for it: it comes from the pages Polyfin keeps.
- The smart lists shown as libraries, and playlists, give each user the tag of their own image, wide, with a `PrimaryImageAspectRatio` of 16:9 (see [Images of Polyfin's views](artwork-and-editing.md#images-of-polyfin-s-views)). Image requests name no user, so `/Items/{id}/Images/Primary` finds it by the `tag` the app sends, after a restart too. Without a tag, or with a tag that is none of that list's images, it answers 404.
- The Live TV, Replay, Collections and Playlists views give the tag of their emblem, the same for every user, served as a 1,920 × 1,080 JPEG.

### Library listings without a limit

- A listing of a library, of an addon's collection or of a collection made by users that sets no `limit`, as jellyfin-web's collection pages ask, lists up to 500 titles, or the library's maximum when lower. For a library or an addon's collection, the titles kept from earlier listings answer at once when they make the whole listing. Otherwise the listing waits for the addons 3 seconds at most, or 1 second when the titles kept fill a page of 100, then lists those read by then, and at least the first page of each catalog. It reads the rest in the background, for the next listing. A listing with a `limit` lists as many as it asks, within the library's maximum.

### Collections from addons for apps

- A collection library has no `CollectionType`, unlike Jellyfin's Collections view of collections made by users, which keeps `boxsets`. jellyfin-web and Streamyfin leave `boxsets` libraries out of their rows of latest items. For the apps chosen under **Apps that show collection libraries by collection**, whose `Client` in their authorization matches one of the names in any letter case, its `CollectionType` is `boxsets` wherever it is described: `/UserViews`, `/Users/{userId}/Views`, its own description, `/Items?Ids=`, `/Library/MediaFolders`, `/Library/VirtualFolders` and the listing of the root folder. Requests made with an API key never are. Its listings are the same for every app: `IncludeItemTypes=BoxSet&Recursive=true` lists its collections, and a collection with `IncludeItemTypes=Movie,Series&Recursive=true` its titles.
- `/admin/api/settings` holds the setting as `collectionLibraryApps`, a list of app names, and `GET /admin/api/settings/apps` answers the apps to choose among, `{"apps": [...]}`: the names the signed-in devices of every user give, each once whatever its letter case, by name.
- A collection without a poster gets `Primary` and `Thumb` tags in `ImageTags` once its generated images are known. `/Items/{id}/Images/Primary` serves a 1,000 × 1,500 JPEG and `/Items/{id}/Images/Thumb` a 1,920 × 1,080 one, resized as other artwork is. `/admin/api/settings` holds the setting as `generateImages`.
- `/Items/Latest` lists its collections, `BoxSet` items.
- A listing that asks for `Folder` items keeps them, as jellyfin-web lists a library without type by its folders, movies and series.
- A `Recursive` listing of a collection library that asks only for titles (no `BoxSet` or `Folder`), such as `IncludeItemTypes=Movie,Series`, lists the titles of its collections, merged one of each catalog in turn as a collection lists them, as Jellyfin lists the movies and series within a mixed library's folders. Apps that make a library's home row so show its titles. Other listings of the library list its collections. Such a listing takes the filters of what the user did, `Filters=IsPlayed`, `IsUnplayed`, `IsFavorite` or `IsResumable` and `isPlayed` or `isFavorite`, as a library of titles does: it lists the titles kept, in pages, with a `TotalRecordCount` that counts them.
- An addon's collection lists the titles of the catalogs it and the collections within it group, merged one of each in turn, never those collections. A collection that groups other collections, listed whole on its first page, is ordered by premiere date. A `Recursive` listing that asks only for titles (no `BoxSet` or `Folder`) and fits on its first page, as Streamyfin's collection pages ask, is sorted by its `sortBy`.
- A listing narrowed by `IncludeItemTypes` reads only the catalogs whose titles it keeps, by the catalog's type, movie or series: `IncludeItemTypes=Movie` lists a collection's movies, page after page, with a total that counts them alone, and `IncludeItemTypes=BoxSet` lists none, with a total of 0, as an addon's collection holds no collection. A collection library listed by its collections lists none for `Movie` or `Series` without `Recursive`, out of 0, and a movie or series library none for the other type.
- A listing of collections across the server (`IncludeItemTypes=BoxSet` without `ParentId`), as Strand asks for its shelves, lists every collection of the user's collection libraries, each once, with the collections made by users, sorted by name. jellyfin-web asks the same for its **Add to collection** dialog, where only collections made by users take a title: it gets those alone.

### Collections made by users for apps

- The **Collections** view has CollectionType `boxsets`. A listing of BoxSets across the server includes user collections, and for apps other than jellyfin-web the addons' collections too (see [Collections from addons](collections-people-and-ratings.md#collections-from-addons)).
- Hidden titles do not count in `ChildCount`, `RecursiveItemCount` or the played count.
- Without the permission, `POST /Collections` and `POST` or `DELETE /Collections/{id}/Items` answer an empty 403, as in Jellyfin, administrators included.
- Delete a collection with `DELETE /Items/{id}`, as in Jellyfin. Users without permission get 401. It leaves every collection that held it.
- A missing name, or a title the user may not see, answers 400.
- `ids` in `POST /Collections` and `POST /Collections/{id}/Items` may name collections made by users, and smart lists shown as collections, as well as titles. `DELETE /Collections/{id}/Items` takes them out. A collection the user is not shown, one that would hold itself at any depth, or nesting deeper than four levels, answers 400 and adds nothing.
- `/Items?ParentId={collection}` lists the collections inside it as `BoxSet` items among its titles, by `PremiereDate`, a collection's being its earliest title's, then in the collection's own order. A collection whose display order an administrator set to **Chosen order** lists in its own order alone, as do its home rows and channels (see [Collections in the admin app](collections-people-and-ratings.md#collections-in-the-admin-app)); its `DisplayOrder` stays `PremiereDate`. Each collection inside has its own `ChildCount`, `RecursiveItemCount`, `UserData` and `ImageTags`; its `ParentId` stays the Collections view. A collection inside that the user is not shown is left out, and out of the outer one's counts.
- With `Recursive=true`, the listing also brings the titles of the collections inside, each once, as apps ask for to play a collection.
- The outer collection's `ChildCount` counts the collections inside it as one item each. Its `RecursiveItemCount`, played count, genres, rating, premiere date and Primary image take theirs into account.

### Types of a collection for apps

The web player's [type filter on collection pages](web-client.md#type-filter-on-collection-pages) asks which types a collection holds, then lists the type chosen alone.

- `GET /Polyfin/Items/{id}/CollectionTypes` answers `{"Types": [...]}`: the Jellyfin types of the entries `/Items?ParentId={id}` lists for the user, each once, by name, such as `["BoxSet", "Movie", "Series"]`.
  - A collection made by users tells the types of all its entries the user sees, the collections inside it included.
  - A smart list shown as a collection, or an addon's collection, tells those of its listing without a limit, as jellyfin-web asks it. When that listing stops at its 500 titles, a movie or a series past them counts too.
  - An item that is not a collection answers `[]`, and one the user cannot see 404.
- `/Items?ParentId={collection}` with `IncludeItemTypes` keeps that type before the listing's bound of 500 titles: a collection's 500 series, for example, rather than the series among its first 500 titles.

### Filters by age rating for apps

`/Items` and `/Users/{userId}/Items` narrow their titles by age rating as Jellyfin does, on top of the user's [parental control](user-limits.md#parental-control). One of Jellyfin's official apps sends `maxOfficialRating` for its screensaver's age limit, and apps' filters send `officialRatings`.

- A title is judged by the rating parental control judges it by: its rating for the server's [Rating country](user-limits.md#rating-country), or the one an administrator set, the custom rating first. Seasons and episodes are judged by their series' rating, as Jellyfin's inherit it ([BaseItem.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Controller/Entities/BaseItem.cs#L724-L742)).
- `maxOfficialRating` and `minOfficialRating` keep the titles rated at most, or at least, that rating, scored under the Rating country, and the titles without a rating ([BaseItemRepository.TranslateQuery.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/BaseItemRepository.TranslateQuery.cs#L690-L707)). A rating Polyfin cannot score filters nothing. Unlike Jellyfin, a `maxOfficialRating` above the user's own limit never shows them more.
- `hasParentalRating=false` keeps only the titles without a rating, unless a lowest or highest rating applies, asked or the user's own, or the user's parental control hides some unrated titles; `hasParentalRating=true` changes nothing ([L709-L758](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/BaseItemRepository.TranslateQuery.cs#L709-L758)).
- `officialRatings`, separated by `|`, keeps the titles whose official rating is one of them, and `hasOfficialRating` those with or without one. The official rating is the one the title shows, not the custom rating. Seasons and episodes have none, unless an administrator rated them or their series.
- The filters apply to a folder's listing, the titles of a collection or playlist made by users, titles asked by `ids`, searches and listings by what the user did. `TotalRecordCount` counts the titles kept, and a listing pages through them, as a limited user's listing does (see [Ratings looked up for limited users](user-limits.md#ratings-looked-up-for-limited-users)).
- `maxOfficialRating` also hides a collection or playlist made by users none of whose titles it keeps, as a limited user's are hidden (see [What a limited user sees](user-limits.md#what-a-limited-user-sees)), as in Jellyfin ([BaseItemRepository.QueryBuilding.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/BaseItemRepository.QueryBuilding.cs#L663-L688)). It hides a collection from an addon whose catalogs' first pages hold no title it keeps, or whose own rating is above it, and a smart list shown as a collection that keeps no title under it. A hidden collection's details and listing answer 404. The other filters judge titles, not whether a collection shows.
- `/Items/Filters` lists in `OfficialRatings` the official ratings of the first 2,000 titles the user sees in the folder, judged as `officialRatings` judges them, by score under the Rating country, those Polyfin cannot score last by name. Only ratings Polyfin already knows are listed: none is looked up for it, so a library browsed little lists few. Unlike Jellyfin, seasons and episodes add none of their own, as `officialRatings` finds none in them, and the ratings are not sorted as text.

### Smart lists for apps

- A list shown as a library is a `CollectionFolder` in `/UserViews`, after the libraries. Its `CollectionType` is `movies` or `tvshows` when all its catalogs are of that type; otherwise it has none. `/Items?ParentId=` lists its titles and `/Items/Latest?ParentId=` gives its home row.
- A list shown as a collection is a `BoxSet` in the **Collections** view, by name with the collections made by users. The view shows once such a list exists.
- The collections listing across the server lists it, except for jellyfin-web's **Add to collection** dialog. `POST` and `DELETE /Collections/{id}/Items` answer an empty `403`.
- The admin API serves the lists under `/admin/api/scopes/{scope}/smart-lists`. A list's `rules` and `exclude` are each a group of rules (`{"field": "group", "match": "all" | "any", "rules": [...]}`); a list sent without `exclude` has none. A rule's `field` is `genre`, `year`, `released`, `homeRelease`, `rating`, `votes`, `language`, `runtime`, `contentRating`, `person`, `studio`, `type`, `rank` or `state`; `released` takes `min` and `max` in days from today, negative in the past; `homeRelease` takes `value` `released`, `upcoming` or `both`, and `max` days, from 1 to 36,500. `sort` is `catalog`, `premiere`, `latestEpisode`, `seasonPremiere`, `rating`, `name` or `random`. `.../catalogs` gives the catalogs a list may draw from, the languages its rules may name and the `contentRatings` a rule may set as the highest. `POST .../preview` answers `titles`, `listed`, `unknown` (titles waiting for their description, votes, studios or home release) and `complete` (whether every catalog answered in time).

### Movies waiting for their digital release for apps

- A movie listed by a smart list of upcoming titles carries its future day as `PremiereDate`, as Jellyfin's episodes not aired yet do.
- Its `PlaybackInfo` answers no source with `ErrorCode` `NotAllowed`, Jellyfin's "Playback of the item is not allowed" ([PlaybackErrorCode.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Model/Dlna/PlaybackErrorCode.cs#L8-L11)), rather than the `NoCompatibleStream` Jellyfin answers for an item without a source ([MediaInfoHelper.cs, line 108](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Helpers/MediaInfoHelper.cs#L103-L109)): the movie has no source because it is not out, not because the app cannot play it.

### Searches in plain words for apps

- `/Items?searchTerm=` lists the collection first, a `BoxSet`, when the request keeps `BoxSet` items, as jellyfin-web's search asks for its Collections row with `IncludeItemTypes=BoxSet` and as a search without type filters does, and has no `ParentId`. `/Search/Hints` does not list it.
- `/Items?ParentId=` lists its titles, in their order. Another user cannot reach it.
- `POST /UserFavoriteItems/{id}` (or `/Users/{userId}/FavoriteItems/{id}`) saves it as the user's own smart list and answers its `UserData` with `IsFavorite` set; `DELETE` deletes the list. The refusal is an empty `403`, as is the save of a user who has 100 smart lists already. `UserData.IsFavorite` tells whether a list saved from it exists.

### Root folder, counts and suggestions for apps

- `/Items/Root` is the user's root folder; its children are the user's views. Each view's `ParentId` is the root folder, as Jellyfin's libraries have it, but for the Live TV and Playlists views, which are `UserView` items without a parent, as Jellyfin's are.
- The Collections and Playlists views and the recordings folder give their `ChildCount`: what their listing lists for the user. A library of an addon's catalog has none, as its size is unknown until the catalog is read whole.
- `/Items?ids=` lists every item the details route describes: the library's items, and what Polyfin makes itself (playlists, collections, recordings, the root folder, its own views, home rows' folders), a version by its own identifier as its title, and genres and studios. Its type filters apply to them all.
- Listings asked for `ChildCount` or `RecursiveItemCount` give them for series, seasons, albums, artists and folders of videos once Polyfin knows them, as their details do: a series once one of the user's addons has described it lately, an album or artist once its addon has listed its tracks or albums. Unknown, they are left out: a listing asks no addon for them.
- `/Items/Counts` counts each library's first page of titles, plus one when more follow, as genre and studio pages count, as far as Polyfin keeps them: it asks the addons nothing. The user's favorites are counted exactly with `isFavorite=true`.
- `/Items/Suggestions` returns titles picked at random among the first page of each library, those the user's taste profile ranks first coming first once it is confident (see [Top picks for you](home-rows.md#top-picks-for-you)).

### Search hints

Search hints answer from the same search as the main item search, in this order:

1. the movies and series the addons find, and those Polyfin keeps (see [Titles Polyfin keeps](addons-and-libraries.md#titles-polyfin-keeps));
2. the other videos and folders they find, such as those of addons of videos;
3. the episodes Polyfin knows by name from series already opened (addons search titles, not episodes);
4. what the music addons find;
5. the people credited in titles the user reaches.

All results stay within the user's libraries, parental control and blocked genres. Channels and programmes, which the item search also finds (see [Searching](live-tv.md#searching)), are left out of search hints. Within each of the groups above, titles and music are ranked by how their name matches the term (see [Order of results](addons-and-libraries.md#order-of-results)).

- `/Search/Hints` answers from the same search as `/Items`, without its channels and programmes. Its searches run together: it takes the time of the slowest.
- `/Items?searchTerm=` lists the titles, then the music, each ranked so.
- `/Artists?searchTerm=` lists the artists the music addons find ranked so, the name searched first, then the names that start with it, then the others, unless `sortBy` asks another order.
- `/Studios?searchTerm=` reads only the catalog pages Polyfin keeps, and asks no addon.

**Compared with Jellyfin**

- Jellyfin ranks every kind together; Polyfin keeps the order above.
- Jellyfin searches its own library and answers at once. Polyfin asks the addons' search catalogs and answers 0.3 seconds after the first source in the order found titles, without waiting for slower addons (see [Catalog pages](addons-and-libraries.md#catalog-pages)): the same search finds their titles a moment later.

### Search suggestions

Before anything is typed, the web player's search page shows Suggestions: the user's favorite and liked titles first, then movies and series from the top of each of the user's libraries, in their catalog's order: the most popular first in a popular catalog. The libraries are mixed, one title of each in turn, and the picks change each time the page opens, each library giving one of its next two titles at random. They stay within the user's libraries, parental control and blocked genres, without the titles they hid. Above them, the web player lists the user's recent searches (see [Recent searches](web-client.md#recent-searches)).

- `/Items` without `ParentId` answers such suggestions when it asks `Recursive=true` for `Movie`, `Series` or `MusicArtist` only, sorted by `Random`, alone or with `IsFavoriteOrLiked`, which puts favorite and liked titles first. Its next pages, asked within 2 minutes, follow the same picks. Other listings without a `ParentId` are in [Listings without a library](#listings-without-a-library).
- `/Items/Suggestions` still picks at random among the first page of each library, as Jellyfin picks at random, the titles the user's taste profile ranks first coming first once it is confident (see [Top picks for you](home-rows.md#top-picks-for-you)).

**Compared with Jellyfin**

- Jellyfin picks suggestions at random among everything; Polyfin picks among the first page of each library, from its top, as a remote catalog puts its titles forward.

### Titles by provider identifiers for apps

An app finds a movie, a series or an episode by the identifiers other services give it, as a browser extension does on a title's page on another site.

- `/Items?AnyProviderIdEquals=` (or `/Users/{userId}/Items`) takes up to 50 comma-separated `provider.id` values, the provider in any letter case: `imdb.tt0120000`, `tmdb.313`, `tvdb.81818`. Values that do not parse are skipped; more than 50 answer `400`, a validation problem on `AnyProviderIdEquals`.
- `imdb.` and `tmdb.` name a movie or a series, `tvdb.` a series: Polyfin keeps no TVDB identifier of movies. TMDB numbers movies and series apart, so `IncludeItemTypes=Movie` or `Series` tells which; with both or neither, both are tried.
- `<provider>.<series>:<season>:<episode>` names an episode of that series, such as `tmdb.1366:1:2`: by TMDB's numbers for `tmdb.` and `trakt.`, as their pages give them (Trakt numbers episodes as TMDB does), and by the addon's for `imdb.` and `tvdb.`.
- With `IncludeItemTypes` naming `Episode`, `imdb.` and `tvdb.` values without numbers also name an episode by its own identifier. A TVDB one is found among the episodes Polyfin listed; otherwise, and for an IMDb one, through TMDB when the server has a [TMDB key](collections-people-and-ratings.md#tmdb-key). An app sends every identifier a page gives in one request: each title comes once.
- `trakt.<slug>`, the last part of a Trakt page's address, names the movie or show of that slug, and `trakt.<slug>:<season>:<episode>` an episode of the show. The server's [Trakt app](tracking.md#trakt) gives their IMDb, TMDB and TVDB identifiers, which are then looked up as above. Trakt is asked 4 slugs at a time, none after the lookup's 3 seconds; its answer is kept a day per slug, and a failure a minute. Without a Trakt app, these values are skipped, and the answer tells `"TraktLookup": false` beside `Items`, so that an app can tell why a Trakt page finds nothing. The field is absent otherwise.
- The answer is a `QueryResult` of the titles the user reaches: those their libraries list, or that one of their addons describes, within parental control and blocked genres, and without the titles they hid. A title only other users' own addons list is, to this user, as unknown as any. `IncludeItemTypes`, `Fields`, `EnableUserData`, `StartIndex` and `Limit` apply. `ParentId` and `SearchTerm` are not read: the user's whole reach is searched. An empty list means that none of the values names a title of theirs.
- A title Polyfin has no record of yet is found when one of the user's addons describes it, an episode among the episodes of its series. Polyfin then records it, with the description's name, and `/Items/{id}` opens it. A title only one of the user's own addons describes is recorded as held by that addon: other users find and open it only as their own addons describe it, and their lookups leave its record as it is. A value that names nothing leaves nothing behind.
- Finding the titles waits 3 seconds in all for Trakt, the addons, asked as imports ask them, TMDB and the numbering of a series' episodes: a title or an episode a slow source gives is found by the next lookup. The titles found are then described as item details describe them: one a catalog listed, whose description is not kept, waits for its addon as `/Items/{id}` does.

**Compared with Jellyfin**

- Jellyfin 12.4 has no `AnyProviderIdEquals` ([ItemsController.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemsController.cs)); Emby takes it, and apps send it `imdb.` and `tmdb.` values. Polyfin also finds titles none of the user's libraries list, and episodes.

### Titles at random

An app that lists a library's titles at random, as the home carousel of the [LumaaGlaass](themes-and-custom-code.md#lumaaglaass) theme picks its slides, and as the web player's shuffle of a library plays, gets them drawn among the library's first 100 titles, in their catalog's order, rather than its first catalog page alone. The carousel's picks reach well past a library's first titles, and change from one page load to the next.

- The titles drawn among are those the user may see: within their parental control and blocked genres, without the titles they hid, a title hidden after the draw leaving it at once. A collection library gives the titles of its collections, as its other listings of titles do.
- A listing that asks for more than 100, from its first title, draws among as many, up to 500, the most a listing that asks for no limit gets. A library's **Maximum titles** bounds its draws too (see [Genre and maximum](addons-and-libraries.md#genre-and-maximum)).
- A draw is kept for 2 minutes, so that the pages an app asks for one after the other follow one order and list each title once. A listing after that draws anew.
- The listing's total is the number of titles drawn among: pages past it are empty.
- A library's first 100 titles are read as a listing of 100 reads them, a few catalog pages, and kept with the other pages read (see [Catalog pages](addons-and-libraries.md#catalog-pages)). While they are being read, a listing waits for them at most 3 seconds, then draws among those read so far, without keeping that draw, and the rest is read in the background for the next one.
- Smart lists keep their own sort (see [Smart lists](smart-lists-and-search.md#smart-lists)).

- A listing of a library with `ParentId`, `Recursive=true` and only title types, such as `IncludeItemTypes=Movie,Series`, whose first `SortBy` is `Random`, is answered from the draw; the keys after `Random` change nothing.
- `TotalRecordCount` is the number of titles drawn among.

**Compared with Jellyfin**

- Jellyfin sorts the whole library at random, anew for each request ([`OrderMapper.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/OrderMapper.cs#L55), applied by [`BaseItemRepository.QueryBuilding.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/BaseItemRepository.QueryBuilding.cs#L306-L341), Jellyfin 12.4), so the pages of one listing may repeat or skip titles. Polyfin keeps each draw 2 minutes so that its pages do not.
- Polyfin stops at a library's first 100 titles: a remote catalog is read a page at a time from its addon, and reaching its end, which may be thousands of titles away, would cost as many requests to the addon for every user's home page. 100 titles are a few pages, which listings read anyway.

### Listings without a library

Some apps fill their home rows with listings of the whole server: Odin's rows, Swiftfin's Recently Added and the top of its Apple TV app's home, the top of Streamyfin's home, and the rows Jellyfin for Android TV adds to the TV's own home screen. A remote catalog cannot be listed whole, so Polyfin answers them from the top of each of the user's libraries: the titles of their first page, 100 at most, as the search suggestions are (see [Search suggestions](#search-suggestions)). They stay within the user's libraries, their own addons' included when they browse them, parental control and blocked genres, without the titles and libraries they hid.

- **Movies and series:** `/Items` without `ParentId`, with `Recursive=true`, `IncludeItemTypes` of `Movie` and `Series` only, a `Limit` and a `SortBy`, lists the titles of the first page of each library, each once.
  - `Filters=IsUnplayed`, or `IsPlayed=false`, keeps those the user did not play, a series being played once all its episodes are. `MinCommunityRating` keeps those rated at least that, `MinPremiereDate` and `MaxPremiereDate` those released within these dates, a title without a rating or a release date left out by them, as in Jellyfin; `ImageTypes` keeps those with one of these images. `NameStartsWith`, `NameLessThan`, `NameStartsWithOrGreater` and the rating filters, such as `MaxOfficialRating`, apply as in a library. A number or a date Polyfin cannot read, such as `6,8`, narrows nothing.
  - The titles are sorted as asked, titles that compare equal keeping their libraries' order, a library's first titles first. By `DateCreated`, a title's date is its date added (see [Dates added of catalog titles](#dates-added-of-catalog-titles)), the date it tells: a catalog title's day, in UTC, then its release week, so that the titles of the first read of the catalogs, page after page seconds apart, count as added together, and come by their release dates, the newest first in descending order, those to come last. So, on a new server, the newest releases of the libraries' first pages come first, and the titles that came into a catalog's first page later come before them, as on the **New in your libraries** home row (see [New in your libraries](home-rows.md#new-in-your-libraries)).
  - With `Fields=DateCreated`, each title tells its date added, as in its library's listings and its details.
  - At random (`Random` among the `SortBy` keys), the libraries are mixed as for the search suggestions, each giving one of its next two titles in turn. A listing from its first title draws anew; its next pages, asked within 2 minutes, follow that draw and list each title once.
  - `TotalRecordCount` counts the titles the listing keeps: pages past it are empty.
- **What the user played:** such a listing whose first `SortBy` is `DatePlayed`, of `Movie`, `Series`, `Episode` or `Video` items and without a state filter, lists what the user played or started, as `Filters=IsPlayed` and `Filters=IsResumable` list them, sorted as asked: with `SortOrder=Descending`, as Odin asks, the last played first.
- **First episodes:** `IncludeItemTypes=Episode` with `ParentIndexNumber` and `IndexNumber`, as apps ask for each series' first episode, lists the episode at that place of the series of the first page of each library, the episodes of a library's series together. It takes the same `SortBy` and filters as movies and series, the rating and dates being the episode's: `Filters=IsUnplayed` keeps an episode the user did not play.
  - It lists the episodes of the first 50 of those series whose episodes Polyfin keeps, the series the user dropped on a tracking service left out, and never waits for an addon. The other series' descriptions are read in the background, the libraries' top series first, 4 at a time, and a later listing lists their episodes too.
- **Latest:** `/Items/Latest` without `parentId` lists the latest titles of each of the user's libraries, as `/Items/Latest?parentId=` lists them, one library after the other in turn: the first of each, then the second of each, each title once, up to `Limit`.
  - The libraries the user left out of their home screen sections (`LatestItemsExcludes`) are left out, as in Jellyfin, and so are music and audiobook libraries (see [Home screen sections for apps](#home-screen-sections-for-apps)).
  - `IncludeItemTypes`, `IsPlayed` and the user's `HidePlayedInLatest` apply as within a library. Without `IncludeItemTypes`, it lists movies, series, episodes and videos, not collections or folders.
- **Sorted by name:** a listing of movies and series, or of first episodes, sorted by name (`SortBy=SortName` or `Name` first, or no `SortBy`), as the A to Z grids of the Movies and TV Shows tabs of Swiftfin's Apple TV app ask, answers none. A grid sorted by name stands for the whole catalog, with its letters to jump to; the top of each library shown that way would pass for it, and every other title would seem missing.
- **Others:** listings without a `ParentId` that ask for no `Limit`, as an app reading a whole library would, without `Recursive=true`, of other types, or of episodes without a place, answer none, as before. So does one narrowed both by a state filter that leaves titles out, such as `Filters=IsUnplayed`, `IsPlayed=false` or `IsFavorite=false`, and by genres, studios, tags or years, which the top of each library cannot answer. A state filter that lists the user's titles, such as `Filters=IsFavorite`, lists them as before, without the genre; without a state filter, genres, studios, tags and years are answered as before (see [Genre, studio and year pages](addons-and-libraries.md#genre-studio-and-year-pages)).

**Compared with Jellyfin**

- Jellyfin lists every title of the server, sorted and counted whole ([`ItemsController.cs`, lines 286 to 443](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemsController.cs#L286-L443), Jellyfin 12.4). Polyfin lists the top of each library: a row of the titles added last shows those that came into a catalog's first page lately, then its newest releases.
- Jellyfin sorts every item by `DatePlayed`, those never played after the others ([`OrderMapper.cs`, lines 32 to 48](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/OrderMapper.cs#L32-L48)). Polyfin lists only those played or started, and counts them alone.
- Jellyfin's latest without a library are the items added last across the libraries, episodes grouped by series ([`UserViewManager.cs`, lines 228 to 433](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/UserViewManager.cs#L228-L433)). An addon's titles are never added: Polyfin takes each library's latest, its catalog's first titles, in turn. A listing of episodes alone answers none.

### Series by their latest episode

The web player's TV shows tab sorts a series library by "Date Episode Added" and "Date Played" ([`tvshows.js`, lines 249 to 268](https://github.com/jellyfin/jellyfin-web/blob/v12.4/src/apps/legacy/controllers/shows/tvshows.js#L249-L268), jellyfin-web 12.4). Polyfin answers both:

- "Date Episode Added" orders the series by their latest regular episode that has aired, as their descriptions date it, the latest first. Specials (season 0) and episodes to come do not count. A series without a dated episode comes last, the first in ascending order.
- "Date Played" orders them by the last time the user played an episode of theirs through, the latest first; series never played come last.
- As for a listing at random (see [Titles at random](#titles-at-random)), the series are sorted among the library's first 100, or as many as the listing asks for from its first title, up to 500, within the user's parental control and blocked genres, without the titles they hid. The order is kept 2 minutes, so that the pages of one listing follow it, and the listing's total is the number of series sorted.
- A series whose description Polyfin does not keep yet has it read in the background, at most 50 at each listing: it comes as a series without episodes meanwhile, and the order is not kept until every description is read.
- Smart lists keep their own sort (see [Smart lists](smart-lists-and-search.md#smart-lists)), which may also be by the latest episode or the latest season premiere.

- A listing of a library with `ParentId`, `Recursive=true` and `IncludeItemTypes=Series` alone, whose first `SortBy` is `DateLastContentAdded`, `SeriesDatePlayed` or `DatePlayed`, is answered so.
- `SortOrder` applies to every key, as in Jellyfin, and the keys after the first, then the name, order the series of one date.

**Compared with Jellyfin**

- Jellyfin orders series by `DateLastMediaAdded`, when their latest episode was added to the library ([`OrderMapper.cs`, line 61](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/OrderMapper.cs#L61), Jellyfin 12.4). An addon's episodes are never added: they air. Polyfin takes the day the latest regular episode aired in its place.
- `SeriesDatePlayed` is, as in Jellyfin, the latest date the user played one of the series' episodes through ([`OrderMapper.cs`, lines 78 to 87](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/OrderMapper.cs#L78-L87)); `DatePlayed` the date the user last played the series itself ([lines 32 to 48](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Item/OrderMapper.cs#L32-L48)).
- Jellyfin sorts the whole library; Polyfin its first titles, as for titles at random, since a remote catalog is read a page at a time.

### Episodes through their series for apps

- `/Items?ParentId=<series>&Recursive=true&IncludeItemTypes=Episode` lists every episode of the series, specials included, in its order (see [Episode orders for apps](#episode-orders-for-apps)), sorted by `SortBy` when it is given. `TotalRecordCount` counts them all.
- With a library as `ParentId`, the same listing gives the episodes of the library's series, series by series in the library's order, each series' episodes in its order, whatever `SortBy` asks: its pages would mix otherwise. Its series are read 10 at a time until the page asked for is filled, and 50 at most for one listing, so that a page never asks the addons for the whole catalog. While series are left, `TotalRecordCount` counts the episodes read and one more, so that apps ask for the next page, and `X-Polyfin-Partial-Total` is `true`.
- Other parents, and listings that ask for other types too, are listed as before.

**Compared with Jellyfin**

- Jellyfin lists a library's episodes from its database, all of them, sorted as asked. Polyfin reads them from the addons, a few series at a time.

### Library genres without a genre filter for apps

A library's genres are the options of its catalog's genre filter, which its addon narrows the catalog to. A library whose catalog offers none is narrowed by its titles' own genres (see [Genres within a library](addons-and-libraries.md#genres-within-a-library)):

- `/Genres`, `/Items/Filters` and `/Items/Filters2` with `ParentId`, such a library, list the genres of its first 100 titles that `IncludeItemTypes` keeps, each once, by name.
- `/Items` with `ParentId`, a library, and `Genres` or `GenreIds` its catalog does not offer, lists its titles that have any of them, among its first 100, or as many as the listing asks for from its first title, up to 500. They come in the catalog's order, or as `SortBy` asks, `Random` shuffling them. `TotalRecordCount` is their number.
- With `Studios`, `StudioIds` or `Years` its catalog does not offer, a listing lists nothing, as before.

**Compared with Jellyfin**

- Jellyfin narrows the whole library by its titles' genres, any of those asked ([`ItemsController.cs`, lines 425 to 429](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemsController.cs#L425-L429), Jellyfin 12.4); Polyfin its first titles, as for titles at random, since a remote catalog is read a page at a time.

### Live TV in item search

- `/Items` with `searchTerm` finds channels asked as `TvChannel` or `LiveTvChannel`, and programmes asked as `LiveTvProgram`, `Program` or `TvProgram`, filtered by `isMovie`, `isSeries`, `isNews`, `isKids` and `isSports`. It finds at most `limit` of each.
- A search that names no type finds channels, and programmes only when it sets one of those five filters. A search that names types finds programmes only when one of them is a programme type.
- Search hints leave channels and programmes out.

### Years, groupings, artwork and viewing

- `/Years` lists the years the year pages offer (catalogs whose genre filter offers years).
- `/UserViews/GroupingOptions` lists the movie and series libraries.
- `/Items/{id}/Images` lists a title's artwork.
- `/Sessions/Viewing` records the item an app shows, which `/Sessions` gives as `NowViewingItem`.

## Titles and metadata

A title's details come from metadata addons, local files and TMDB. These notes cover the fields and routes that differ from Jellyfin's.

### Ratings for apps

- `/Polyfin/Items/{id}/Ratings` answers a title's `CommunityRating`, `CriticsScore` and `AudienceScore` (null when it has none, all null without a key) and `Pending` while MDBList is being asked about it.
- In a title's details, a movie's or series' `CommunityRating` is the IMDb rating from MDBList, else the addon's, from 0 to 10. `CriticRating` is the score **Critic rating shows** picks, the critics' score or the audience score, from 0 to 100.

### Ratings on posters for apps

- `GET /Polyfin/Items/Ratings?Ids=<id>,<id>…`, with the user's token, answers `{"Enabled": true, "Items": [{"Id", "CommunityRating", "CriticsScore", "AudienceScore"}]}`: for each movie or series named that the user may see and that has a rating, the scores from 0 to 10 and 0 to 100, `null` for those it lacks. It reads 100 identifiers at most. While **Show ratings on posters** is off, or **Badges on posters** is on, it answers `{"Enabled": false, "Items": []}` and reads nothing.

### Similar titles for apps

- `/Items/{id}/Similar`, `/Movies/{id}/Similar`, `/Shows/{id}/Similar`, `/Trailers/{id}/Similar` and `/Albums/{id}/Similar` answer the same list, whichever is asked: a movie's items are of `Type` `Movie`, a series' `Series` and an album's `MusicAlbum`. Other items answer an empty list (see [Similar titles](addons-and-libraries.md#similar-titles)).
- `excludeArtistIds` leaves out the albums of those artists, as jellyfin-web asks on an album's page. `limit` defaults to 50.
- With **Similar titles** off, every Similar route answers an empty list. An unknown title is still not found.
- Jellyfin lists a series' series and an album's albums of its genres, less those of `excludeArtistIds` ([SeriesSimilarItemsProvider.cs, line 46](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/SimilarItems/SeriesSimilarItemsProvider.cs#L46), [MusicAlbumSimilarItemsProvider.cs, lines 41 to 47](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/SimilarItems/MusicAlbumSimilarItemsProvider.cs#L41-L47)). For a movie it lists movies, and trailers and Live TV programmes too while **Enable external content in suggestions** is on, its default ([MovieSimilarItemsProvider.cs, lines 116 to 120](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/SimilarItems/MovieSimilarItemsProvider.cs#L116-L120)). Polyfin lists movies only. It has no `/Artists/{id}/Similar`.

### Studios for apps

- A title's `Studios` give each studio's `Id`, the identifier of its name, whatever its case. `/Items/{id}`, `/Users/{userId}/Items/{id}` and `/Studios/{name}` answer it as a `Studio` item, with its `MovieCount` and `SeriesCount`, and `ImageTags` `Thumb` and `Primary` when it has a logo. Its `UserData` gives `IsFavorite`, which `POST /UserFavoriteItems/{id}` and `DELETE` set.
- `/Items` with `studioIds`, or `studios` (names separated by `|`), and no `parentId`, lists the studio's titles: the catalogs', then those whose TMDB details name it, then TMDB's most popular (see [Studio pages](collections-people-and-ratings.md#studio-pages)). `TotalRecordCount` counts them all, or, while the catalogs have more, those read plus one. The counts of a studio's item are those of a first page.
- `/Studios` lists the studios of the first 2,000 titles of each movie or series library the user reaches, of `parentId` only when given, sorted by name, each with `MovieCount`, `SeriesCount`, `ImageTags` and `UserData`. It takes `searchTerm` (the name contains it, whatever the case), `nameStartsWith`, `nameLessThan`, `nameStartsWithOrGreater`, `isFavorite`, `startIndex` and `limit`, all of them without a limit. A `parentId` that is no such library lists none.
- `/Items/{id}/Images/Thumb` answers the studio's logo on a 960 by 540 PNG, and `/Images/Primary` on a 600 by 600 one, resized for smaller asks as other artwork. With `margin=narrow`, a Polyfin parameter, the plate leaves a sixteenth of each side free around the logo rather than an eighth, for a logo shown small; it is kept apart from the other. A studio of no logo answers `404`. As every item image, they need no credentials.
- Jellyfin's `/Studios` lists the studios of its library items, and their images are wide only ([StudiosController.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/StudiosController.cs), [StudiosImageProvider.cs, lines 54 to 56](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Providers/Plugins/StudioImages/StudiosImageProvider.cs#L54-L56)). Polyfin's ignores `includeItemTypes` and `excludeItemTypes`.

### Tags for apps

- A movie's or series' `Tags` are the streaming services TMDB lists for it in the Rating country, unless an administrator set its tags (see [Streaming services from TMDB](collections-people-and-ratings.md#streaming-services-from-tmdb)). They show in its details, `/Items/{id}` and `/Users/{userId}/Items/{id}`; a library's listing gives the tags an administrator set only.
- `/Items` with `tags` (names separated by `|`) and no `parentId` lists the service's titles, as its page does (see [Service pages](collections-people-and-ratings.md#service-pages)). jellyfin-web asks it with `IncludeItemTypes=tag`: as in Jellyfin, an item type that is none of Jellyfin's is ignored ([CommaDelimitedArrayModelBinder.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/ModelBinders/CommaDelimitedArrayModelBinder.cs)).
- `/Items/Filters` and `/Items/Filters2` with a library's `parentId` give, in `Tags`, the tags of its first 100 titles, sorted by name. `/Items` with that `parentId` and `tags` keeps those of its first titles that have one of them, as for genres the library's catalog does not offer, unless its catalog offers the name as a genre option.

### Artwork requests for apps

- An image its artwork server does not have (`404` or `410`) answers `404`, and an artwork server that fails otherwise (no answer, a `5xx`) makes it answer `502`. An artwork server that answered `429`, or `503`, with a `Retry-After` has its images answer `503` at once, with a `Retry-After` of the time left.
- An app asking for an image much smaller than the original (`maxWidth`, `maxHeight`, `fillWidth`, `fillHeight`, `width` or `height`) gets it resized, as a JPEG, or a PNG when it was one. An image of more than 16.7 million pixels (4,096 by 4,096), or whose resize to that size would hold more than 256 MiB of memory, is answered as it is.
- An image asked for with its `tag` may be kept by the app for good: the tag changes with the image.
- A wide poster gets a `PrimaryImageAspectRatio` of 16:9 and a square one 1:1. Other posters keep 2:3. These shapes hold for a `Video` that is an addon's title without videos too (see [Folders of videos](addons-and-libraries.md#folders-of-videos)). The videos a folder lists, and a local folder's home videos, get 16:9.
- Jellyfin measures a Primary image kept on its disk, and gives a remote one the shape of the item's type ([DtoService.cs, lines 1849 to 1879](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Dto/DtoService.cs#L1849-L1879)).
- With **Badges on posters** on, an image's tag is the image's own followed by what the badges show and Polyfin's signature: when a rating changes, the tag changes. A tag Polyfin did not sign draws nothing. Turned off, an app that asks with a badged tag still gets the image without badges, with a cache lifetime of a week.
- With **Poster address template** empty, the addons' posters show with their own tags.
- A title not yet looked up on TMDB gives a poster tag of its own; a title TMDB has no poster of answers `404` that once, then gives no tag. A lookup that does not end within 5 seconds answers `404` that time.

### Episode orders for apps

- `DisplayOrder` is kept from `POST /Items/{id}` on a series, as Jellyfin keeps it ([`ItemUpdateController.cs`, lines 412 to 415](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/ItemUpdateController.cs#L412-L415)), and given back in the series' `DisplayOrder` ([`DtoService.cs`, lines 1207 to 1210](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Dto/DtoService.cs#L1207-L1210)). Empty or absent is aired.
- In an order, `/Shows/{id}/Seasons` lists the group's seasons, with identifiers of their own, which `/Items/{id}`, `/Items?ParentId=` and `/Shows/{id}/Episodes?seasonId=` take; `seasonId` also takes a season of the addon's. An episode's `ParentIndexNumber`, `IndexNumber`, `SeasonId`, `SeasonName` and `ParentId` are those of the order; its `Id` is the same in every order.
- `/Shows/{id}/Episodes?season=` filters by the order's season number.
- Listings sort by `SortBy=IndexNumber` and `ParentIndexNumber`: an episode's number and season where it shows, a season's number. An episode's `SortName` is its season and number, padded to three and four digits, then its name in lower case, `001 - 0002 - pilot`, as Jellyfin names episodes, so `SortBy=SortName` lists a season's episodes in order too. A sort name set in the metadata editor replaces it, and `SortBy=SortName` sorts every item by the sort name set, else by its name.

### Movie recommendations for apps

- `/Movies/Recommendations`.

### Remote images for apps

- Listing the providers and their images, and downloading one, are for administrators, as the rest of Edit images is: anyone else gets `403`.
- `/Items/{id}/RemoteImages/Providers` lists `TMDB` and `Addons` with their `SupportedImages`: both for movies and series, `TMDB` alone (Primary) for seasons, episodes and people, none for other items or without a key.
- `/Items/{id}/RemoteImages` answers a `RemoteImageResult` for `type` (every type when left out), `providerName`, `includeAllLanguages`, `startIndex` and `limit`. An addon's image has its addon's name as `ProviderName`. `Url` and `ThumbnailUrl` are Polyfin addresses, signed for the item, which apps load without credentials.
- `POST /Items/{id}/RemoteImages/Download?type=&imageUrl=` takes an `imageUrl` that is a `Url` Polyfin listed for the item and type (400 otherwise); `providerName` is ignored.

### Edit images and Identify for apps

- Downloading an image from an address Polyfin did not list for the item and image type answers `400`. An upload of another image type, or of anything that is not a JPEG, PNG or WebP picture, answers `400`; Jellyfin keeps any uploaded image file as sent.
- Applying an **Identify** result to a title only addons list fails as a failed identification does in Jellyfin (`500`). Applied to a title of a local folder, it answers `204` as Jellyfin does.
- The **Identify** searches, `POST /Items/RemoteSearch/{type}`, are for administrators as applying a result is (`403` otherwise): they search the server's addons, not the user's.
- `POST /Items/{id}` keeps `ProviderIds.Tmdb` of a movie or series and `ProviderIds.Tvdb` of a series, for every source (see [Edit metadata](artwork-and-editing.md#edit-metadata)). An empty value, or the source's own, removes the edit. A value that is not a positive whole number within a 32-bit integer, or a movie's `Tvdb`, is ignored, the other fields still save, and the answer is `204`. A `tmdb:` title's `Tmdb` and a `tvdb:` title's `Tvdb` stay as they are. Seasons' and episodes' identifiers are not kept: an episode's `ProviderIds` are those its addon gives (see [Where the other identifiers come from](addons.md#where-the-other-identifiers-come-from)).
- Creating a collection with a missing name, or an identifier that is not one: Jellyfin creates the collection and then fails with `500`; Polyfin answers `400` and changes nothing.

### Extras and theme media for apps

- `/Items/{id}/LocalTrailers` lists a movie's, series' or season's local trailers, a local folder's by name, then the addons' video links in their description's order, and `/Items/{id}/SpecialFeatures` its other extras, theme media left out, both as arrays of items; the `/Users/{userId}/Items/{id}/…` forms jellyfin-web calls answer the same. A local trailer is of `Type` `Trailer`, as in Jellyfin.
- `/Items/{id}/ThemeSongs` and `/Items/{id}/ThemeVideos` answer a `ThemeMediaResult`, and `/Items/{id}/ThemeMedia` both, with no soundtrack songs. With `inheritFromParent=true`, a season without any gets its series', and an episode its season's, else its series'; `OwnerId` is the item they were found on. `sortBy=Random` shuffles them.
- An item's details give `LocalTrailerCount`, the addons' video links included, and `SpecialFeatureCount`; `RemoteTrailers` are the addons' trailers on video sites (see [Trailers](addons-and-libraries.md#trailers)).
- A listing gives each item the `RemoteTrailers`, `LocalTrailerCount` and `SpecialFeatureCount` its details give when `Fields` asks for them, a listing by `Ids` included, as Odin opens a title's page. It asks no addon. A title's trailers come from the description Polyfin keeps of it, else from the listing's own: its catalog's, or for an IPTV title, its source's, unless an addon's description that completes it gives trailers. The counts come from the extras of the user's local folders and the kept description. The titles' records, their kept descriptions and their local extras are read for the whole page, in one statement each. The descriptions read are kept in memory as far as there is room beside what it holds, so the next listings of the same titles read none of them, and a long listing never pushes out of memory those the title pages read.

### Refresh metadata for apps

- `POST /Items/{id}/Refresh` answers `204` at once, as Jellyfin's does once it queued the refresh ([ItemRefreshController.cs, lines 58 to 92](https://github.com/jellyfin/jellyfin/blob/07866611e9d8/Jellyfin.Api/Controllers/ItemRefreshController.cs#L58-L92); [ProviderManager.cs, lines 1136 to 1162](https://github.com/jellyfin/jellyfin/blob/07866611e9d8/MediaBrowser.Providers/Manager/ProviderManager.cs#L1136-L1162)), and `404` for an item the user cannot reach.
- On a library, `metadataRefreshMode` or `imageRefreshMode` set to `Default` or `FullRefresh` starts the refresh; the replace options are ignored.
- `regenerateTrickplay=true` with `FullRefresh` as either mode, the full refresh Jellyfin needs for it ([TrickplayProvider.cs, lines 101 to 104](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Providers/Trickplay/TrickplayProvider.cs#L101-L104)), makes again, in the background, the scrubbing thumbnails and chapter images of the local folders' files of the item, or of every title under a series, a season or a local folder's library (see [Files of local folders](scrubbing-thumbnails.md#files-of-local-folders)). Other versions keep theirs.

### Library refresh from Jellyfin apps

- **Modes:** the refresh starts when the metadata or image refresh mode is "Scan for new and updated files" (`Default`) or a full refresh (`FullRefresh`), what jellyfin-web sends. Without a mode, `None` in Jellyfin, or with `ValidationOnly`, which ask no metadata provider, it starts nothing. Images come with the descriptions, so an image mode starts it too.
- **Ignored:** "Replace all metadata" (`replaceAllMetadata`) and "Replace existing images" (`replaceAllImages`). `regenerateTrickplay` acts on the local folders' files only, as above.
- **Libraries that do not offer it:** a collection, music or IPTV library, a smart list, or a user's own library answers as before, `204` with nothing refreshed, as Jellyfin answers for any item it queues. A library the user cannot see answers `404`, as Jellyfin answers for an item it does not find.
- jellyfin-web's three modes send `MetadataRefreshMode=Default`, `FullRefresh`, and `FullRefresh` with `ReplaceAllMetadata`.

### Local files in the Jellyfin API

Through the Jellyfin API, an episode only a file holds is an `Episode` of its series like the others, `Name` its file's without extension, without `Overview`, its `Id` made from the series' identifier and its season and number, as an addon's episode's; an episode without an image has a `Primary` image tag, its frame, which `/Items/{id}/Images/Primary` serves. Through the Jellyfin API, a local file is a media source of its title like any other, its `Name` the folder's name and its `Path` its file name. A Blu-ray disc's `Path` is its disc folder's name with the `.m2ts` extension, such as `Nosferatu (1922).m2ts`, or `Nosferatu (1922) - Disc 1.m2ts` for a folder named after the disc's number, and `Box - DISC02 - title 2.m2ts` for a title other than its main one. A playlist's media source, as a DVD's, has `SupportsDirectPlay` and `SupportsDirectStream` false, PlaybackInfo offers it only with a `TranscodingUrl`, and its download answers 400. A DVD's `Path` is its disc folder's name with its main title's `.VOB` extension, such as `Nosferatu (1922).VOB`, or `Box - DISC02 - title 2.VOB` for a title other than its main one; its media source has `SupportsDirectPlay` and `SupportsDirectStream` false, PlaybackInfo offers it only with a `TranscodingUrl`, and its download answers 400. A disc image's `Path` is its file name, such as `Nosferatu (1922).iso`, or `Box - title 2.iso` for a title other than its main one, and its media source plays as a DVD's does. A title of a show's disc is a media source of its episodes, named as a disc's title other than its main one: `Season 01 - Disc 2 - title 1.m2ts`, `Season 01 - Disc 1 - title 3.VOB` or `Disc 1 - title 2.iso`. A share's files are served the same way.

### Local artwork in the Jellyfin API

A title's local artwork is one of its images like the addons': its `ImageTags`, `BackdropImageTags` and `/Items/{id}/Images` list it by tags that change when the image's size or modification time changes, and `/Items/{id}/Images/{type}` serves it, resized as apps ask, from the folder or the share. Besides `Primary`, `Backdrop`, `Logo`, `Thumb` and `Banner`, a local image may be an `Art` or a `Disc` image. No path of the server's shows: `/Items/{id}/Images` gives no `Path`.

### Plain videos in the Jellyfin API

Through the Jellyfin API, a plain video of a movies folder is a `Movie` item of the folder's library, and one of a shows folder a `Series` with its `Season` and `Episode` items (see [Plain videos](unmatched-files.md#plain-videos)). They have no `Overview`, `OfficialRating` nor `ProviderIds`; a plain movie's or series' `ProductionYear` is the year its name gives, and an episode's `Name` its file's, without extension. Their identifiers are those of other titles, made from the plain video's own (`polyfin-plain:…`), which an app never needs. An item of a plain video whose file is gone or was renamed answers 404, as Jellyfin answers for an item that is gone. One matched since answers `/Items/{id}` and `/Users/{userId}/Items/{id}` with the title it became, or its season or episode of the same numbers, whose `Id` is the title's own, not the identifier asked; it answers 404 to everything else, and lists never show it. `POST /Items/RemoteSearch/Apply/{id}` on a plain movie, series, season or episode links its unit to the result's `ProviderIds.Imdb` and answers 204, 400 for a result without an IMDb identifier, 404 for a plain video matched already, and 500 for any other item; administrators only (403 otherwise). The admin API lists the files as before, among the unmatched files of the folder.

### Home videos in the API

A home videos folder's `kind` is `homevideos` in the admin API, added with `"kind": "homevideos"`; it takes no `useArtwork`, its artwork always showing. Its `files` and `matched` count its videos, `unmatched` is 0, and `datedBy` counts them by where their dates come from: `{"nfo", "created", "file"}` (zero for other folders). Its unmatched list is empty, and its `titles` and `links` routes answer 404. Through the Jellyfin API, its library's `CollectionType` is `homevideos`, and its titles have `Type` and `MediaType` `Video`, `PremiereDate` and `ProductionYear` from their date, `Overview` from their NFO file's plot, no `ProviderIds`, and a `Primary` image, the poster beside them or a frame; they answer `IncludeItemTypes=Video`, never `Movie`. In the playback history and the statistics, their `kind` is `video`.

## Watch state and home rows

Polyfin adds routes for what Jellyfin 12.4 has no route for: taking a title off Continue Watching or Next Up, hiding it, and the watchlist. Apps see the result in Jellyfin's own listings.

### Continue Watching, Next Up and hidden titles for apps

- `DELETE /Polyfin/UserItems/{id}/Resume` takes the item off Continue Watching, a series or a season its episodes, a folder of videos its videos, and answers its `UserItemData`.
- `POST /Polyfin/UserItems/{id}/Hidden` hides a movie, a home video, a series or a folder of videos (see [Folders of videos](addons-and-libraries.md#folders-of-videos)), a season or an episode standing for its series and a video for its folder, and `DELETE` shows it again; both answer 204.
- `GET /Polyfin/UserItems/Hidden` lists the hidden titles, the latest hidden first, as a listing describes them.
- `DELETE /Polyfin/UserItems/{id}/NextUp` takes a series off the user's Next Up, a season or an episode standing for its series, and `POST` puts it back; both answer 204, and 400 for an item that is neither a series nor in one. The series stays off until one of its episodes is played after the removal or one is released after it (see [Continue Watching and Next Up](watch-state.md#continue-watching-and-next-up)).
- `/Shows/Upcoming?parentId=<library>` lists the coming episodes of the series the user follows within the library, and those of the library's first 50 series, its first catalog page, followed or not, whose descriptions Polyfin keeps; hidden and dropped series stay out. It answers at once: the descriptions not kept are read in the background, paced as background work, 4 at a time, and the next answer lists them. Without `parentId` it lists the followed series only (see [Upcoming in a library](jellyfin-compatibility.md#upcoming-in-a-library)).

### Unmarking without DELETE for apps

- Each `DELETE` of a mark also answers as a `POST` to its address followed by `/Delete`, as an Emby server does: `POST /UserPlayedItems/{id}/Delete` marks the item unplayed, `POST /UserFavoriteItems/{id}/Delete` takes it off the favorites, and `POST /UserItems/{id}/Rating/Delete` clears its like, each with the same answer. So do `/Users/{userId}/PlayedItems/{id}/Delete`, `/Users/{userId}/FavoriteItems/{id}/Delete` and `/Users/{userId}/Items/{id}/Rating/Delete`. VidHub unmarks this way; Jellyfin 12.4 has no such routes.
- A rating from 6.5 reads as liked in `UserData.Likes` and in the `Likes` filter, a lower one as disliked, as Jellyfin reads it ([UserItemData.cs](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Controller/Entities/UserItemData.cs#L13)). Liking an item rates it 10, disliking it 1.

### Home screen sections for apps

- The choice is the user's `Configuration.LatestItemsExcludes`, a list of library identifiers.
- `/Shows/NextUp` and `/UserItems/Resume` apply it when they have no `parentId`, and `/Shows/NextUp` when it has no `seriesId` either.
- `/Items/Latest` without a `parentId` lists the latest titles of each library in turn, and leaves out these libraries too (see [Listings without a library](#listings-without-a-library)).

### Display preferences for apps

- `GET` and `POST /DisplayPreferences/{id}?client=` read and keep what an app saves of a view, or of its own settings, for each user, identifier and `client`, as on Jellyfin. Polyfin bounds what it keeps; apps keep a few kilobytes under a short `client`, as jellyfin-web does under `emby`.
- A `client` over 64 bytes is answered 400, with an error for `client`, by both routes.
- A body over 64 KiB is answered 413. Home sections add to the ones already kept: when the whole would pass 64 KiB, the answer is 400 and what was kept stays.
- A user keeps 250 of them, each identifier for each `client` counting as one. One more takes the place of the one saved longest ago, which then reads as never saved.

### Home rows for apps

- `GET /Polyfin/HomeRows` answers the user's rows, in order, as `{"Items": [...]}`: each with its `Id`, its `Name`, its `Place` (`Top`, `AfterResume`, `AfterNextUp` or `Bottom`), its `Kind` (`Catalog`, `Collection`, `BecauseYouWatched`, `New`, `NowAvailable`, `StillWaiting`, `Trakt`, `TopPicks`, `Watchlist`, `FavoritePlaylists` or `Playlist`) and its first `Items`, as `BaseItemDto`, 20 unless `Limit` asks for up to 100. `Fields` asks for their fields, as listings do.
- Each row also gives its `RowId`, the row's identifier in the admin API, which a Because you watched or My playlists row's folders share; its `Note`, and `NoteBy`, the name of the administrator who signs it, both left out without a note; `Suggested`, true for a row shown to chosen users, and `New`, true while such a row's user did not see it.
- `POST /Polyfin/HomeRows/{RowId}/Seen` records that the user saw a row shown to chosen users; `POST /Polyfin/HomeRows/{RowId}/Hidden` turns a row off for the user, as **My account › Home rows** does, and `DELETE` turns it on again. They answer 204, and 404 for a row not shown to the user, or, for `Seen`, shown to everyone (see [Suggesting titles to users](home-rows.md#suggesting-titles-to-users)).
- A row's `Id` is a folder: `/Items?ParentId=` lists the whole row, up to 500 titles, and `/Items/{Id}` describes it.
- A row of the three playlist kinds also gives its playlist's `PlaylistId`, which its name opens. `FavoritePlaylists` answers one row for each favorite playlist, named after it, each with its own `Id`. A series with several entries in the playlist comes once, as its `Series` item, at its first entry's place; `/Items?ParentId=` lists the row the same way.
- The admin API names the two watchlist kinds `available` and `waiting`. Its rows carry a `schedule`, with `startDate` and `endDate` (`YYYY-MM-DD`, empty for none), `days` (0 for Sunday to 6) and `startHour` and `endHour` (0 to 23 and 1 to 24, both null for all day), and `shownNow`. They carry `note` (300 characters at most), `notify` (refused for a row shown to everyone) and `leavePlayed` (for the kinds `catalog`, `collection`, `new`, `watchlist` and `playlist` only), and in answers, for a row shown to chosen users, `counts`: `users`, `told` and `seen`.
- `GET /admin/api/home-rows/preview/{userId}` answers the preview: `rows`, each with its folder's `id`, its `rowId`, `name`, `kind`, `place` and `titles` (`id`, `kind`, `name`, `year` and `posterId`).

### Playlists for apps

- `POST /Playlists`, `POST /Playlists/{id}/Items` and an `Ids` update take a series as its aired episodes of regular seasons and a season as its aired episodes, in order; other kinds are added as themselves (see [Playlists](watch-state.md#playlists)).
- A playlist holds at most 10,000 entries and its `Name` 500 characters, and a user owns at most 200 playlists, their Watchlist aside (see [Playlists](watch-state.md#playlists)). `POST /Playlists`, `POST /Playlists/{id}/Items` and `POST /Playlists/{id}` answer what would pass a limit with 400 and the validation problem body, whose `errors` name `Name`, `Ids` or `UserId`, and keep nothing of the request: entries are never added in part. A playlist that held more entries before the limit is listed whole, and takes an `Ids` update of no more entries than it holds.
- `GET /Playlists/{id}/Items` lists the entries in the playlist's order, each with its `PlaylistItemId`.
- `/Items?ParentId=<playlist>` lists them in the playlist's order without `SortBy`, or with `SortBy=None`. With a `SortBy`, they follow it, as a folder's children do: the standard fields, and `Random`, which jellyfin-web's Shuffle asks for, a new order each time.
- A playlist's `Name` is the viewer's: see [Watchlist for apps](#watchlist-for-apps) for the Watchlist playlist's.
- The Playlists view is a `UserView` of `CollectionType` `playlists`, as Jellyfin's. A playlist listed with `Fields=CanDownload`, `Chapters` or `RecursiveItemCount` carries them, as its details do: `false`, an empty list and its number of entries.

### Watchlist for apps

- Each user's Watchlist is one of their playlists, a `Playlist` of `MediaType` `Video`, listed, played, shared, edited and deleted with Jellyfin's playlist routes (see [The Watchlist playlist](tracking-imports.md#the-watchlist-playlist)). `/UserViews` has no Watchlist view.
- The titles imports and lists bring add only what is left to watch: a movie the user has not started or played, a series' or a season's aired episodes they have not played. Jellyfin's playlist routes and `POST /Polyfin/UserItems/{itemId}/Watchlist` add everything, as Jellyfin does.
- Its `Name`, while it keeps the default one, is "Watchlist" in the viewer's language, followed by its owner's name in brackets for anyone else, such as `Watchlist (Alice)`. Setting an empty name brings the default back.
- `POST /Playlists/{id}/Items` adds at the top unless `position` is given; an item already there keeps its place. What a user it is shared with to edit adds counts as the owner's own.
- `/Items?ParentId=<playlist>` and `/Playlists/{id}/Items` leave out the titles the viewer hid.
- `POST /Polyfin/UserItems/{itemId}/Watchlist` puts a movie or an episode at the top of the user's Watchlist playlist, a series its aired episodes of regular seasons, a season its own aired episodes, on the user's own list, even when another list holds them: they then stay when that list no longer holds them. A series none of whose episodes aired yet gets them once, when one airs. An item already there keeps its place. It makes the playlist again when the user deleted it. `DELETE` takes a movie or an episode off, a series all its entries, a season its own entries. Both answer 204, and 400 for an item that is none of these. The web player's "Add to Watchlist" and "Remove from Watchlist" send them (see [Card menus](web-client.md#card-menus)).
- `GET /Polyfin/UserItems/Watchlist` answers `{"PlaylistId", "Items": [{"Id", "SeriesId", "SeasonId", "AddedAt"}]}`: the playlist's identifier, empty while the user deleted it, and its entries, started or not, in its order, each a movie or an episode, `SeriesId` and `SeasonId` an episode's series and season (both left out for a movie), and `AddedAt` the latest date a list holding it gives. A series is on the Watchlist while an entry has its `SeriesId`, a season while one has its `SeasonId`. The web player asks it once as an item's menu opens, to choose between its two entries; Silo's apps list the playlist with `/Items?ParentId=<PlaylistId>`.
- `GET /admin/api/account/tracking` answers, for each service, `watchlist` (Trakt and Simkl) and `importWatchlist`, and `lastImport.watchlist`, the titles added. `PATCH /admin/api/account/tracking/{service}` takes `importWatchlist`, besides `importHistory`, and answers `not_found` for a service without a watchlist.

## Music, audiobooks and podcasts

Music libraries come from music addons and local folders. Jellyfin music apps browse them with Jellyfin's routes, and scrobbles follow the playback reports apps already send.

### Music libraries for apps

- Music libraries have CollectionType `music`. Audiobook tracks are `AudioBook` items; podcast episodes are `Audio` items.
- Jellyfin music apps browse `/Artists`, `/Artists/AlbumArtists`, and `/Items` by `parentId`, `artistIds` or `albumIds`, with Jellyfin's sorting and paging.
- The latest albums, search and search hints go through the addons' `/search`. Artwork comes from the addons (see [Artwork](music.md#artwork)).
- A song's or audiobook's `AlbumPrimaryImageTag` is the tag of its album's Primary image, as on Jellyfin, which apps draw for a song without its own.

### Music playback for apps

- A track whose addon gives no stream (it cannot be reached, answers an HTTP error other than `404`, or gives no stream address) does not play: `PlaybackInfo` answers `NoCompatibleStream`, as for a title none of whose versions plays.
- Tracks and audiobooks carry `CanDownload` in details, and in listings asked with `Fields=CanDownload`: `true` when the user has **Can download** and `/Items/{id}/Download` serves the track's stream as one file. A listing knows no stream of most tracks and asks no addon for it, so there it follows the permission alone.
- `/Items/{id}/Download` refuses a track whose stream is an HLS playlist or a DASH manifest with `400`, as other versions that are not one file, and its `CanDownload` is `false` once that stream is known.

### Song lyrics for apps

- `GET /Audio/{itemId}/Lyrics` answers Jellyfin's `LyricDto`. Synced lines have `Text`, `Start` in ticks and an empty `Cues`; plain lines have only `Text`, which apps tell plain lyrics by. `Metadata` gives the song's `Artist`, `Album`, `Title`, `Length` and `IsSynced`.
- A song without lyrics answers `404`, as in Jellyfin.
- Songs carry `HasLyrics`, `true` once their lyrics are known, in listings as in details.
- `GET /Audio/{itemId}/RemoteSearch/Lyrics` answers Jellyfin's `RemoteLyricInfoDto` list: each result's `Id`, `ProviderName` (`LRCLIB`) and `Lyrics`, a `LyricDto` whose `Metadata` describes the song LRCLIB has them for. `POST /Audio/{itemId}/RemoteSearch/Lyrics/{lyricId}` chooses a result and answers the song's new `LyricDto`; an identifier that is no result, and lyrics LRCLIB no longer has, answer `404`.
- `DELETE /Audio/{itemId}/Lyrics` removes the lyrics Polyfin keeps for the song and answers `204`, whether it had lyrics or not, as Jellyfin answers whether it deleted a lyrics file or found none.
- `POST /Audio/{itemId}/Lyrics?fileName={name}` uploads a lyrics file, as jellyfin-web sends it: its text as the body, `text/plain`. Files named `.lrc`, `.elrc` or `.txt` are taken, and the answer is the song's new `LyricDto`. Like Jellyfin, it answers `400` without `fileName`, without a body, for a name without an extension, and for a file it cannot read: another extension, text that is not UTF-8 or holds control characters other than tabs and line breaks, or no line of text. A body over 1 MiB answers `413`.
- These four answer `403` to users other than administrators and API keys, as Jellyfin answers users without the permission to manage lyrics, and `404` for an item that is no song the user sees. Users' `Policy.EnableLyricManagement` is `true` for administrators.

### Scrobbles from playback reports

- There is nothing to add. Polyfin follows the reports apps send for songs: `POST /Sessions/Playing`, `/Sessions/Playing/Progress` and `/Sessions/Playing/Stopped` (and the older `/PlayingItems` ones).
- Send `PositionTicks` and `IsPaused` as playback goes, every few seconds as Jellyfin's apps do, and a new start for each play of a song, repeats included.
- The scrobble goes out with the first report past the threshold, or the stop.

## Versions and PlaybackInfo

A title's versions are the streams its addons and folders list. PlaybackInfo picks among them as Jellyfin picks among media sources, with the differences below.

### Direct play and media source paths for apps

- Direct play answers with a `302` redirect to the provider URL. A request a browser makes to open the address as a page (`Sec-Fetch-Mode: navigate` or `Sec-Fetch-Dest: document`) is relayed instead.
- Every answer of the API carries `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`: relayed artwork, streams and the files of relayed playlists, uploaded images, profile pictures, subtitles and attachments among them. Apps, `<img>` and `<video>` elements ignore it. A share link's page sets its own.
- Media sources are `Protocol` `Http`, their `Path` Polyfin's signed address, except for the Jellyfin app for Android's integrated player, which plays a version as it is only from a source described as a file: PlaybackInfo describes its versions that are one file as `Protocol` `File` (see [The integrated player of the Jellyfin app for Android](jellyfin-compatibility.md#the-integrated-player-of-the-jellyfin-app-for-android)).

### Version picking in PlaybackInfo for apps

- Unreadable or unplayable versions are left out of the versions `PlaybackInfo` lists only when the app has not picked a version.
- A `MediaSourceId` equal to the item's own identifier picks no version: `PlaybackInfo` tries the versions in order, as without one, and answers with the version chosen alone, under its own identifier unless it is the first. Any other `MediaSourceId` plays that version or nothing. With **Prefer versions the app plays without conversion**, the item's own identifier from a device whose profile Polyfin already knew picks the first version, the one its version menu showed first (see [Prefer versions the app plays without conversion](versions.md#prefer-versions-the-app-plays-without-conversion)).
- A `PlaybackInfo` naming the item's own identifier from a device that already plays the item, as jellyfin-web asks again to switch tracks, starts from the version the device plays, whichever version is first by then (a failure, a late addon answer or a pin may have moved another first), and applies the `AudioStreamIndex` and `SubtitleStreamIndex` named to that version only. When that version is no longer offered, the play chooses as above, with the user's track preferences rather than the indexes named, which were another version's. The version played is the one its play session names, else its media source, else the device's last `PlaybackInfo` choice for the item.
- Elsewhere, the item's own identifier as a media source (the `mediaSourceId` of `/Videos/{id}/stream` with a play session, or from a device with no choice for the item (see below), subtitle and attachment URLs, playback reports) stands for the first version the item's details and `PlaybackInfo` list, after leaving out the versions that failed lately and those the [version order](versions.md#version-order) rules or the user's quality group leave out, and past the torrents that did not start lately, which a play picking no version passes over. A version that fails thus passes the identifier to the next one, wherever its addon is in the addons' order, and the next one's own identifier keeps naming it. With **Prefer versions the app plays without conversion**, it is the first of the order made for the device the request's token belongs to; a media URL with no token stands for the server's order.
- A `/Videos/{id}/stream` request for the item alone, with no play session and no version named (no `mediaSourceId` or `tag`, or the item's own identifier there), as Infuse and external players send it, and as apps that build the address from item details send it, plays the device's choice for the item: the version its last `PlaybackInfo` for the item chose, or the version its last such play of the item started with. A device keeps a choice for each item it plays, for a day. A request from the file's start (no `Range`, or one from byte 0) keeps the choice while the item still offers it to the user: not once it failed, or once the version order rules or the user's quality group leave it out, nor a torrent that did not start lately, nor a version above the user's bitrate limit. It then plays the version above, which becomes the choice. A request further into the file keeps the choice whatever its state, so that a play keeps, as it seeks, the version it started with. A device with no choice for the item gets the version above. Jellyfin plays the item's first version there.
- `/Videos/{id}/stream` and `/Audio/{id}/stream` read the version from `tag`, where Polyfin's own addresses put the version's tag (the `ETag` of its media source, in item details and `PlaybackInfo`), then from `mediaSourceId`. A value that names neither the item nor one of its versions, as the item's own `Etag` an app building the address itself sends as `tag`, is passed over for the other one, then for the version the item stands for: Jellyfin reads the version from `mediaSourceId` alone, and takes `tag` as a cache tag. On `/Videos/{id}/stream`, a version of another item that Polyfin still lists, or one the user may not play, answers `400`; an identifier it no longer remembers is passed over as any value that names nothing, and the item's own version plays, within the user's limits: never the other item's file.
- A movie's or an episode's `/Videos/{id}/stream` request with no play session, from the file's start (no `Range`, or one from byte 0), that would send the app to a version's source, analyzes that version first when it was never analyzed, as `PlaybackInfo` would: the app is never sent to a host that answers bytes that are no video, a short clip or an error file in place of the title, refuses it, or asks to slow down, which the source's first byte, checked before any redirect, does not tell. A request for the item alone, or naming the item's own identifier, then plays the next version the item offers, analyzed in turn, within **Versions tried when one does not work**; a request naming the version answers `502 Bad Gateway`, as it does when the host does not answer, and so does such a request for a version whose analysis failed lately. Requests further into the file, as players send while they play and seek, requests of a play session, and versions Polyfin relays are served as before. The analysis is kept, for the play's `PlaybackInfo` and the next plays.
  - A version whose link never answered and sent no headers in time, or whose analysis ran out of time first, fails such a request for a minute, not 15 (see [Sources that fail](reading-the-sources.md#sources-that-fail)).
- A version Polyfin relays, rather than sending the app to its source, answers `502 Bad Gateway` when its host sends no headers within 15 seconds, rather than holding the request: a link that answers later is no longer waited for. At a request from the file's start, such a version, and one whose source fails before any of the file was sent, as a torrent that did not start, count as failed (see [Sources that fail](reading-the-sources.md#sources-that-fail)): an app trying again for the item alone gets the next version meanwhile. A source that fails once the file is under way, or at a request further into it, marks nothing.
- `StartTimeTicks` in the query or the body tells where an HLS play starts, so that Polyfin reads ahead from there.

### Direct play redirects for apps

- `/Videos/{id}/stream`, `/Audio/{id}/stream`, `/Items/{id}/Download` and `/Items/{id}/File` answer the `302` only for a user who may be sent to the version's source (see [Who is sent to the source](playback.md#who-is-sent-to-the-source)). Other users get `200` or `206` from Polyfin, byte ranges and `HEAD` included, whatever the address's grant asks: the rule is read at each request. So does a request over `http` to a stream route for an `https` source from a player that refuses redirects across protocols, known by its client name (Findroid) or by a User-Agent that starts with `Dalvik/` or `Java/`.
- For those users, a version that is an HLS playlist is answered on the stream route with its lines replaced by Polyfin's addresses, once it is analyzed. It answers `404` before its analysis and on the download routes, as a DASH manifest does on all of them.
- `/admin/api/settings` holds the setting as `sendToSource`: `owners`, `everyone` or `none`; another value answers `400` with `invalid_send_to_source`, and a `PUT` that leaves it out keeps it. It replaces `sendAppsToSource`, a boolean, which the server no longer reads: `true` became `everyone`, `false` `owners`.

### Device profile values for apps

- Polyfin reads the JSON bodies apps send as Jellyfin 12.4 reads them: property names in any letter case, a string field also from a number or a boolean, taken as its JSON text, and a number field also from a string that holds a number, or that is empty for a field that may be null. A boolean must be `true` or `false`, in Jellyfin too.
- A device profile may therefore carry `MaxAudioChannels`, `MinSegments` or a condition's `Value` as `"2"`, as jellyfin-web sends them, or as `2`, as an app that sends numbers does, to `PlaybackInfo` and to `POST /Sessions/Capabilities/Full` alike.
- A `PlaybackInfo` body Polyfin cannot read answers 400 `The JSON value could not be converted.`, as from Jellyfin. The server logs it once as a warning, with the app, the device and the reason, never the body.

**Compared with Jellyfin**

- Jellyfin's API reads bodies with [`JsonDefaults.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.Extensions/Json/JsonDefaults.cs#L29-L48) (`AllowReadingFromString`) and [`JsonStringConverter.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.Extensions/Json/Converters/JsonStringConverter.cs), applied in [`ApiServiceCollectionExtensions.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server/Extensions/ApiServiceCollectionExtensions.cs#L137-L156).
- Jellyfin also reads an enumeration, such as a profile's `Type` or a condition's `Property`, from its number; Polyfin reads those fields as names only.

### Watch together invitations for apps

- `GET /Polyfin/SyncPlay/Invitees`, from a session in a SyncPlay group, answers `{"GroupId", "Items": [{"Id", "Name"}]}`: the session's group and the users it may invite, by name. They are the other users who have the web player open (a live connection signed in as jellyfin-web), are neither disabled, ended nor hidden from the sign-in screen, may join groups, are inside their allowed hours, may play every title of the group's queue, and are not in the group. The others are left out without a reason. A session out of any group gets 403.
- `POST /Polyfin/SyncPlay/Invitations` with `{"GroupId", "UserId"}` invites one of them to the caller's own group and answers 204. A `GroupId` other than the session's group answers 403, a user the group may not invite 404. A user may be invited once a minute, by anyone: sooner, it answers `429 Too Many Requests` with `Retry-After` in seconds.
- The invitee's web players get a `PolyfinSyncPlayInvite` message on their live connections, its `Data` `{"Id", "State": "Invited", "GroupId", "GroupName", "HostName", "ItemId", "ItemName", "SeriesName", "ExpiresAt"}`, `SeriesName` for an episode only. Other apps get nothing: the Jellyfin SDKs fail on a message type they don't know.
- An invitation lasts 5 minutes, or until its group ends. A new invitation to the same group replaces the one before. Invitations live in memory, like the groups.
- The invitee joins with Jellyfin's `POST /SyncPlay/Join`, from any session. `POST /Polyfin/SyncPlay/Invitations/{id}/Decline` declines, answering 204, or 404 for an invitation that ended or is someone else's.
- When an invitation ends, the invitee's web players get the same message with its `Id`, `GroupId` and `State`: `Joined` once one of the invitee's sessions joined the group, `Declined`, `Expired`, or `Ended` when the group ended. The script closes the prompt then, on every device.

### Version list progress for apps

- Item details (`/Items/{id}`, `/Users/{userId}/Items/{id}`) describe the versions known when asked, an expired list's included. With none known, they describe one placeholder source under the title's own identifier, which plays the first version. `PlaybackInfo` waits for every addon asked for the first time, or asked again because its list expired, joining the requests the details started, but never for an addon asked again after an answer. Once an addon gave a version to play, it waits at most 5 seconds for each next answer: an addon slower than that is left out of the play, and its versions reach the next ones (see [How Play waits for addons](versions.md#how-play-waits-for-addons)).
- `GET /Polyfin/Items/{id}/Versions` answers `{"Pending": <addons still asked for the title, for the first time or again>, "Count": <media sources the details would list now>, "Known": <versions known now>, "AddVersions": <whether the web player adds versions to a page already open>}`, with the authentication and access checks of item details. For a title whose details were not asked lately, it asks the user's addons for the title's streams in the background, as item details do, which join the requests under way: an app that asks it as a title's page opens has the stream lists sooner than from the details, which first wait for the title's description. An addon to be asked again counts from its first answer until it is no longer asked. `Count` includes the placeholder; `Known` leaves it out, so it is `0` until a version is known, old versions of an expired list included. Both drop when the versions an addon's new answer lacked are no longer listed. Items other than movies and episodes answer `0` for all three. Polyfin also pushes it on the live connections (WebSockets) of the user's jellyfin-web, the app signed in as `Jellyfin Web`, as it changes, for 2 minutes after the details or this endpoint were last asked, in a `PolyfinVersions` message whose `Data` is `{"ItemId": <the identifier the page was opened with>, "Pending": …, "Count": …, "Known": …, "AddVersions": …, "Tracks": …}`. Until a push told a page of a version, each change is pushed at once; after it, the changes of a quarter of a second are pushed together. `Tracks` is `true` when a version of the title was analyzed, or described by RemuxDB once the details had stopped waiting for it, since the last push: the tracks the details list for it may have changed. Other apps get no such message: the Jellyfin SDKs some apps are built on fail on a message type they do not know. `AddVersions` is **Add versions to an open title's page**, under **Settings › Web player**. Polyfin's web player script listens to it, and polls at once when a title's page opens, then every second while `Pending` is above `0`, every 10 seconds once a push came, for at most 150 seconds. The 150 seconds cover a first answer (at most 30 seconds) and both requests that follow it (10 and 30 seconds later, at most 30 seconds each). When `Count` is above what the version menu lists, or differs from it once `Pending` is `0`, the script asks for the item's details (`/Users/{userId}/Items/{id}`) and lists their media sources in the menu. When `AddVersions` is `false`, it does so only while the menu lists the placeholder alone, a single source under the title's own identifier named after the title. Each media source's `ETag` is its version's own identifier, the first one's included. When the version selected loses its identifier, to a source listed first or as Polyfin names it otherwise, the script finds it by the `ETag` it listed it with, else as the one source with its name, and its size when both are known, and selects it under its new identifier before reloading the page's details, which jellyfin-web then keeps selected. A push with `Tracks` has the script ask for the item's details a second later, once no video plays and none of the page's menus has focus, a push heard during a video waiting for the page to show again; when the media source selected lists other tracks there than the Video, Audio and Subtitles menus, by `Index`, the script reloads the page's details, then has jellyfin-web fill the track menus as picking the version does, and picks again the audio and subtitle tracks the user picked, by name. It holds the play buttons while `Known` is `0`, searching while `Pending` is above `0`, with no source once it is `0`. Its first answer may come before the details asked any addon, so it takes no source from it, only from the next. Before any answer, it holds them as searching when the version menu lists a single source whose identifier is the title's own, the placeholder, from the page's first render. It holds them as searching for 30 seconds at most from the page's opening, and not at all once its first request fails.
- `POST /Polyfin/Items/{id}/Versions/Search` asks the user's stream addons again for a movie or an episode, as [Refresh metadata](jellyfin-compatibility.md#refresh-metadata) does for its streams only: each addon's stream list for the title is dropped, the saved one included, its follow-ups stop, and the addons are asked in the background, as item details ask them. Addons still asked for the title are left to answer. It has the checks of `GET /Polyfin/Items/{id}/Versions` and answers the same progress, `Pending` counting the addons now asked. A user may ask once every 20 seconds for a title; sooner, it answers `429 Too Many Requests` with `Retry-After` in seconds. Items other than movies and episodes ask nothing and answer `0` for all three.
- With **Prepare playback in advance** on, `GET /UserItems/Resume`, `GET /Users/{userId}/Items/Resume` and `GET /Shows/NextUp` queue the first 10 movies and episodes of their answer before answering, and never wait for them. Each queued title is listed waiting for every addon and joining any request already under way. The first 2 then have their first version analyzed.
- With **Prepare playback in advance** on, `GET /Items/Latest`, `GET /Users/{userId}/Items/Latest` and `GET /Polyfin/HomeRows` (each row) have the first 3 titles of their answer listed ahead before answering, and never wait for them: a movie's or an episode's stream lists, and for a series those of the episode its Play starts with, the one Next Up offers or its first. Only the stream lists are asked, of each addon within its bounds (see [Preparing playback in advance](reading-the-sources.md#preparing-playback-in-advance)): a title whose list from an addon is kept, or that the addon is asked for already, asks it nothing.

### Version descriptions from RemuxDB for apps

- Item details and listings describe a version not analyzed yet with the tracks RemuxDB found, numbered as ffprobe numbers them, after the subtitle files as usual. These `MediaStreams` lack what only an analysis reads, such as `TimeBase` and `CodecTag`; the version has no chapters nor attachments yet. `PlaybackInfo` always answers from the analysis.

### Version names for apps

- Only `MediaSources[].Name` changes. `Id` and `ETag` stay, so the web player keeps a picked version selected.
- With **Version names** on **Short**, `Name` is the short name Polyfin writes (see [Version names](versions.md#version-names)), for movies and episodes, the same in item details, listings and `PlaybackInfo`. On **As the addon writes them**, it is the addon's name. Either may end with how the app plays it, or, for a version whose tracks are unknown, how it likely plays it, estimated from its labels.

### Version badges for apps

- `GET /Polyfin/Items/{itemId}/Badges?language=fr` answers `{"Show": <the Version badges setting>, "Versions": [{"Id", "ETag", "Name", "Badges"}]}`, with the authentication and access checks of item details; an unknown item answers `404 Not Found`. `Versions` lists the versions known now, as item details list them; `Id` is the identifier details give the version's media source, so the version the item was opened as has the opened identifier; `ETag` is the version's own identifier. Items other than movies and episodes answer `"Versions": []`.
- `GET /Polyfin/Playback/Badges?language=fr` answers `{"Show", "ItemId", "Name", "Badges"}` for what the caller's own device plays: the version played, or the one the play went on with after another failed. When it plays nothing Polyfin knows, `ItemId` and `Name` are empty and `Badges` is `[]`.
- `Name` in both is always the addon's own name, whatever **Version names** says.
- `Badges` are `[{"Kind", "Text", "Label"}]` in the order of `Kind`: `resolution`, `range`, `codec`, `audio`, `channels`, `edition`, `language` (see [Badges](versions.md#badges)). `Text` is the short text shown ("4K", "DV", "FR"); `Label` the full words for screen readers and tooltips ("4K Ultra HD", "Dolby Vision", "Audio: French").
- `language` is the language of the words; when missing or not one Polyfin speaks, it is the server language.

### Versions as media sources

- Versions are Jellyfin media sources.

### Versions a user may not play for apps

- A refused version answers as a missing one on every path: PlaybackInfo, the stream, HLS, downloads, subtitles and attachments.

### Android integrated player for apps

- The integrated player reads `Protocol` to play a source as it is ([QueueManager.kt, lines 342 to 367](https://github.com/jellyfin/jellyfin-android/blob/v2.7.3/app/src/main/java/org/jellyfin/mobile/player/queue/QueueManager.kt#L342-L367)): for `File`, it builds `/Videos/{id}/stream?static=true&playSessionId=&mediaSourceId=&deviceId=` and reads it as one file, with its token in the `Authorization` header; for `Http`, it loads `Path` as an HLS playlist, whatever it holds.
- PlaybackInfo answers `Protocol` `File` when the request comes from the client `Jellyfin for Android` with a `DeviceProfile` named `Jellyfin for Android`, the integrated player's ([DeviceProfileBuilder.kt, lines 165 and 166](https://github.com/jellyfin/jellyfin-android/blob/v2.7.3/app/src/main/java/org/jellyfin/mobile/player/deviceprofile/DeviceProfileBuilder.kt#L165-L166)), for every version that is one file. `Path` stays Polyfin's signed address, which that player does not read. Item details and listings keep `Http`.
- The app is told by the `Authorization` header of the PlaybackInfo request itself, not by its sign-in: an app updated since it signed in keeps its token, and Polyfin keeps the name and version it signed in with.
- Before 2.7.0, the app and that profile were named `Jellyfin Android` ([Constants.kt, line 11, at v2.6.4](https://github.com/jellyfin/jellyfin-android/blob/v2.6.4/app/src/main/java/org/jellyfin/mobile/utils/Constants.kt#L11)). Versions 2.6.3 and 2.6.4 read `Protocol` and send their token as 2.7.3 does, and get `File` too.
- Versions 2.4.0 to 2.6.2 read `Protocol` the same way and build the same address ([MediaQueueManager.kt, lines 146 to 156, at v2.4.0](https://github.com/jellyfin/jellyfin-android/blob/v2.4.0/app/src/main/java/org/jellyfin/mobile/player/source/MediaQueueManager.kt#L146-L156); [QueueManager.kt, lines 210 to 220, at v2.6.2](https://github.com/jellyfin/jellyfin-android/blob/v2.6.2/app/src/main/java/org/jellyfin/mobile/player/queue/QueueManager.kt#L210-L220)), but send no token with it, in a header or in the address: their player sends only its user agent ([AppModule.kt, lines 82 to 105, at v2.6.2](https://github.com/jellyfin/jellyfin-android/blob/v2.6.2/app/src/main/java/org/jellyfin/mobile/app/AppModule.kt#L82-L105)), and their SDK's `getVideoStreamUrl` adds no credentials by default. They get `File` too, and their play session, the one credential that address carries, makes Polyfin relay the version rather than send the player to the source, which may be a redirect from http to https that the player refuses. Its bytes count for the device that asked PlaybackInfo, in Now playing and in the history, as with the token.
- Versions before 2.4.0 build the file's address without the play session ([MediaQueueManager.kt, lines 140 to 149, at v2.3.0](https://github.com/jellyfin/jellyfin-android/blob/v2.3.0/app/src/main/java/org/jellyfin/mobile/player/source/MediaQueueManager.kt#L140-L149)), which tells Polyfin no user. They keep `Http`.
- The address the app builds is served as `Path` is: the play session is a signed grant for the user, the header's token, or before 2.6.3 the play session itself, makes Polyfin relay the source rather than redirect the player, so that a redirect from http to https, which the player refuses, never comes, and byte ranges are answered with 206.

### iOS native player profile for apps

- The native player is told by its device profile's `Name`, `iOS 11+ Native Profile`, `iOS 13+ Native Profile` or `iOS 13+ Native Profile + fMP4` (jellyfin-expo 1.8.0.5's [`utils/profiles`](https://github.com/jellyfin/jellyfin-expo/tree/v1.8.0.5/utils/profiles)), with the client `Jellyfin iOS` or `Jellyfin iPadOS` in the request's `Authorization` header; both are required.
- Its `TranscodingProfile`s with `Protocol` `http` and `Context` `Streaming` are read as HLS, with the `Container`, `MinSegments` and `BreakOnNonKeyFrames` of its first HLS video profile.

### Infuse for apps

- Infuse 8.5.11 in its Direct Mode, the client `Infuse-Direct`, sends a `DeviceProfile` with no `DirectPlayProfiles`, no `CodecProfiles` and no `ContainerProfiles`, its `SubtitleProfiles` `vtt`, `ass` and `ssa` with `Method` `External`, and at its Original quality a `MaxStreamingBitrate` equal to the profile's `MaxStaticBitrate`, 200000000. At its Original quality it then plays the source's `Path`, `/Videos/{id}/stream.mkv?static=true`, whatever `PlaybackInfo` answers. It asked for no `TranscodingUrl`, nor for the `DeliveryUrl` of a track inside the file, whose tracks it reads itself. Its Transcoding option, from Infuse 8.5, asks the server for a conversion.
- In its Library Mode, the client `Infuse-Library`, Infuse 8.5.11 sends the same `PlaybackInfo` body and `DeviceProfile`, and at its Original quality it too plays the source's `Path` after an HLS answer.
- A `PlaybackInfo` whose `Authorization` header names the client `Infuse-Direct` or `Infuse-Library`, or, with no `Authorization` header in the `MediaBrowser` or `Emby` scheme, its `X-Emby-Authorization` header (a token there signs the request in only with legacy authorization), with a `MaxStreamingBitrate` not below its profile's `MaxStaticBitrate` (or either left out), is decided as if its profile played any file as it is, and took each subtitle track inside the file embedded: `SupportsDirectPlay` and `SupportsDirectStream` `true`, no `TranscodingUrl`, each track inside the file `DeliveryMethod` `Embed` with no `DeliveryUrl`, subtitle files `External` as before. A subtitle file that profile takes neither way, as a PGS or VobSub file beside a local file that the user's preferences pick, is left out rather than refusing the file. No track is read out of the file for it and no HLS encoding starts ahead of its play.
- Item details, version names, the version order and the play started early as details open use the same decision, for the client the request's own header names, whatever client its token signed in with.
- The profile's own decision stands, as for any app, when the version does not play as it is: above `MaxStreamingBitrate` or the user's bitrate limit, taller than the user's quality group, a disc read from its input, and for a user who has their sound converted. A `MaxStreamingBitrate` below the profile's `MaxStaticBitrate`, or `EnableDirectPlay` `false`, gets the usual answer too, as Jellyfin apps ask for a lower quality. `/Videos/{id}/stream` keeps its own checks.
- The clients `Infuse-Download` and `Infuse` (before Infuse 7.7) are decided as other apps are.

### Scrubbing thumbnails for apps

- Apps get images as Jellyfin gives them: the item's `Trickplay` field, by media source and width.
- During a first play, a version's set lists the thumbnails made so far: its `ThumbnailCount` covers the start of the version, and grows. Tiles past it are not found.
- `Trickplay` is keyed as the item's `MediaSources` name the versions (the first under the title's own identifier), and limited to the versions the user is offered under their quality group.
- Tiles are served at `/Videos/{itemId}/Trickplay/{width}/tiles.m3u8` and `{index}.jpg`, which follow parental control, blocked genres and allowed hours. They take the token in the header or as `ApiKey`. The tile addresses of `tiles.m3u8` carry a grant, `PolyfinGrant`, where Jellyfin's carry the caller's token: it serves the tiles for the user it was given for alone (403 for another `userId`), and ends as other grants do (see [Who a media URL plays for](#who-a-media-url-plays-for)).
- `/Library/VirtualFolders` gives a local folder's library of videos `EnableTrickplayImageExtraction` while **Thumbnails when moving through a title** is on, as its files get thumbnails before any play; every other library has it false.
- Chapters carry an `ImageTag`, served by `/Items/{itemId}/Images/Chapter/{index}` without credentials, like all images.

## Streams and conversion

Polyfin plays a version as it is, relays it, repackages it or converts it. These notes cover the media URLs, the HLS playlists and segments, and what a play reports.

### Who a media URL plays for

Polyfin serves a title's streams, subtitles and attached fonts for the user a media URL names: by the play session or grant Polyfin signed into it, else by the caller's access token or API key. That user's parental control, blocked genres, visible libraries and allowed hours apply, and addon subtitles come synced to the version they play (see [Addon subtitles synced to the version](subtitles.md#addon-subtitles-synced-to-the-version)).

A play session or grant stands for a time, and for the device it was given to:

- **Two days:** it stands 48 hours after PlaybackInfo or the item's details gave it. Apps ask PlaybackInfo for each play, so each play has its own: a movie paused one evening goes on the next.
- **While its play goes on:** past the two days, it stands as long as the app keeps asking with it, with never an hour between two requests. A channel left on is not cut. After an hour without a request, it is over.
- **While its device is signed in:** the play sessions and grants given to a device end when it signs out, when it is signed out under **Devices** or as an unused device, and when a password change signs it out. The user's other devices play on. The files a relayed HLS playlist names end with the device of the request that asked for the playlist.
- **With an API key:** the play session and grants an API key's caller is given name the key and no device, so no sign-out ends them: revoking the key does, at once, whether an administrator revokes it or its maker's account takes it back (see [API keys](metrics-and-api-keys.md#api-keys)). They stand two days and no longer, in use or not, and so do the files of a playlist asked with one. A play of more than two days asks PlaybackInfo again.
- **Once it is over:** the address answers 401, and the app asks PlaybackInfo, or the item, again. An address that also carries a valid access token or API key is served for it, as one whose play session Polyfin did not sign. HLS playlists and segments read the play session alone.
- **Upgrading:** the play sessions and grants given by earlier versions tell no time, and are refused. An app playing while the server is upgraded asks PlaybackInfo again; an address saved in an external player is read again from the item.
- The addresses given to DLNA devices are signed apart, and play on the DLNA routes only (see [Playing](dlna.md#playing)).

The token is read as on any request: from the `Authorization` header, from the `ApiKey` or `api_key` query parameter, which the media routes take with legacy authorization or without (see [Tokens in addresses](#tokens-in-addresses)), and with legacy authorization from the legacy headers. Some apps sign the addresses they build themselves with `api_key`.

- Polyfin's own media URLs carry no token: a grant or the play session, which play media alone. An app that builds its own media URLs adds its token as `ApiKey`.
- A token in an address never reaches the log: request paths are logged without their query, and the values of `api_key`, `ApiKey` and other tokens are hidden in log lines.

An API key in the place of the token plays as other requests made with it (see [API keys in the Jellyfin API](#api-keys-in-the-jellyfin-api)):

- **Naming a user:** with `userId`, the address plays for that user, under their rules. A user who does not exist, is disabled, is past their end date, is outside their allowed hours, or may not connect from outside the local network and is asked for from there, gets nothing: a stream answers 401, a subtitle 404.
- **Naming none:** the address plays for the server, which sees the server's libraries, without the users' own sources.
- **Relayed:** a stream a key's caller plays is relayed, never sent on to its source: asked with the key, or with the play session or `Path` given to the key's caller, with or without the key beside it. A player sent on could pass the address, and the key or grant in it, to the source's host in the `Referer` of the next request. Plays made with what was given to a key's caller count as the key's use.
- **The addresses Polyfin gives:** an API key's caller gets addresses that never carry the key, as a device's never carry its token. Its play session, its `Path`, its subtitle and attachment addresses and the tile addresses of `tiles.m3u8` carry a grant for the user it named, or for no user, naming the key. Revoking the key ends them at once, and another key does not stand for them.
- An unknown or revoked key gets what a request without a token gets.

**Compared with Jellyfin**

- Jellyfin 12.4 reads `api_key` only with legacy authorization ([`AuthorizationContext.cs`, lines 108 to 110](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Server.Implementations/Security/AuthorizationContext.cs#L108-L110)), but serves the streams, subtitles and attachments without checking who asks, for example the subtitle streams ([`SubtitleController.cs`, lines 208 and 294](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/SubtitleController.cs#L208)). Polyfin needs to know who plays, and refuses them to a caller it does not know. It reads `api_key` on every route that takes a token in the address.

### Opening streams and downloading files

Sources need no opening. A title's file download serves its first working version, as the download route does, under the same permissions. Apps that ask for a smaller copy to download, such as Streamyfin, get one while **Converted downloads** is on: see [Converted downloads](transcoding.md#converted-downloads).

- `/LiveStreams/Open` answers 400, as Jellyfin does without an open token; `/LiveStreams/Close` answers 204.
- `/Items/{id}/File` serves the first working version.
- PlaybackInfo, `/Videos/{id}/stream` and `/Items/{id}/Download` answer 400 `Error processing request.` for an item that plays nothing itself, such as a folder of videos, a series, a season or a collection, as Jellyfin does for an item without media sources ([MediaSourceManager.cs, lines 383 to 393](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Library/MediaSourceManager.cs#L383-L393), answered 400 by [ExceptionMiddleware.cs, line 127](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Middleware/ExceptionMiddleware.cs#L127)). No addon is asked for streams of it. An item that does not exist, or that the user may not see, answers 404.
- `/Videos/{id}/stream.mp4` and `/Videos/{id}/stream.ts` convert only for the `TranscodingUrl` of a converted download: with `static=true`, or without a play session and a `videoCodec`, or with **Converted downloads** off, they serve the version as it is.

**Compared with Jellyfin**

- Jellyfin does not ask for these permissions for its own files.

### Preparing a title for apps

- `POST /Polyfin/Items/{id}/Prepare` does what opening a title's details does with **Prepare playback in advance** on, for an app that shows the title without opening it, such as a browser extension (see [Preparing playback in advance](reading-the-sources.md#preparing-playback-in-advance)). One preparation is queued, which lists the title's versions, analyzes the first, and reads its keyframe index and where its subtitle tracks sit. Its limits are those of any preparation, the listing included: 2 at once, 4 waiting, once per title and user per 10 minutes. Asking again while it waits or runs queues nothing more.
- **What is prepared:** a movie or an episode as itself, from a version when the identifier is a version's. A series as its Next Up episode, else its first aired episode of a regular season. A season as the series' Next Up episode when it is one of the season's, else the season's first aired episode.
- **`DeviceId`:** optional, one of the user's devices, by the `DeviceId` that `/Sessions` gives it. Once the version is analyzed, its play is also started for that device, as when the device opens the title's details: under the app the device signed in as, with the device profile of its last `PlaybackInfo`, and the play it had started for another title stops.
  - Whether an `https` source is relayed to the device depends on how the device reaches Polyfin (see [Direct play redirects for apps](#direct-play-redirects-for-apps)): that is taken from the device's last `PlaybackInfo` since the server started, not from the app asking. A device that sent none since then has only the first segment's bytes of an `https` source read, and FFmpeg does not start.
  - Without `DeviceId`, nothing starts for any device, the caller's included.
- **Answers:**
  - `202` once the preparation is queued, or waits or runs already; the device named last while it waits or runs is the one whose play starts once it ends;
  - `204` with nothing to do: the setting off, a series without an aired episode, a title whose first version is analyzed already, as the version lists Polyfin keeps tell without asking any addon, or a title prepared for the user within the last 10 minutes. With `DeviceId`, the play of a title analyzed already still starts for that device;
  - `400` for an item Polyfin does not prepare, such as a folder, a channel, a replay or a song;
  - `403` for a `DeviceId` that is not one of the user's devices;
  - `404` for an item the user does not reach, or a request made with an API key that names no user.
- Jellyfin 12.4 has no such route.

### First segment reads for apps

- `PlaybackInfo` for a version played over HLS starts reading the bytes of its first segment; with `StartTimeTicks`, those of the segment the app resumes at.

### Torrent start progress

- `GET /Polyfin/Playback/Starting`, signed in, tells how the start of the play of the caller's own session goes: `Stage` (`""` when its play waits for no torrent, `peers`, `details`, `pieces`, or `failed`), `PeersFound`, `PeersConnected`, `Received` and `Waiting` (bytes: those received since the torrent started, and those the reads under way still wait for), and `Failure` for `failed` (`no_peers`, `silent`, `refused`, `no_trackers`, `no_udp`, `route`, `at_cap` or `info_refused`). It tells the torrents the session's latest PlaybackInfo tries, then the one it chose for 3 minutes; never another user's or another session's.

### Lower quality menu for apps

- PlaybackInfo's media source says `SupportsTranscoding: true` for a version played as it is under the conditions above, with no `TranscodingUrl`, as from Jellyfin: a `TranscodingUrl` comes only with a source not played as it is.
- A lower `MaxStreamingBitrate` in a new PlaybackInfo, as jellyfin-web sends it, gives the `TranscodingUrl` of the conversion.

### Adaptive quality playlists for apps

- The master playlist lists the first quality first, then the lower ones, each with its own `BANDWIDTH` (its video's peak with the audio sent), `AVERAGE-BANDWIDTH` (its video's bitrate with the audio sent), `RESOLUTION` and `CODECS`, and says `#EXT-X-INDEPENDENT-SEGMENTS`. Every quality is cut on the same plan, with a keyframe forced at each segment's start, so segment n covers the same time in each, and an app may switch at any segment.
- The first quality's media playlist is `main.m3u8`, its segments under `hls1/main/`, as with one quality. The lower ones' are `hls1/main1/main.m3u8` and `hls1/main2/main.m3u8`, their segments beside them under `hls1/main1/` and `hls1/main2/`, in the same play session and with the same query.
- Asking for one quality never stops another: an app may ask for the same segment of two qualities at once, and gets both.

### Converted download streams for apps

- A device profile whose video `TranscodingProfile` has `Protocol` `http` and `Container` `mp4` or `ts` gets, when the version does not direct play, a `TranscodingUrl` of the form `/videos/{id}/stream.mp4?…`, with `TranscodingSubProtocol` `http`, as from Jellyfin. Polyfin sends one fragmented MP4 file, or MPEG-TS for `ts`, as FFmpeg writes it, without `Content-Length` and without byte ranges: a request with a `Range` header gets the whole file (200).
- The Jellyfin iOS app's native player never gets one: its plays go over HLS (see [Two players in the Jellyfin iOS app](transcoding.md#two-players-in-the-jellyfin-ios-app)).
- `startTimeTicks` starts the copy later; the file then starts at zero.
- The `TranscodingUrl` stands for the user PlaybackInfo answered, through its play session. With another user's token, it is refused (403).
- `DELETE /Videos/ActiveEncodings?playSessionId=` stops it.
- `/Items/{id}/Download` and `/Videos/{id}/stream?static=true` keep serving the file as it is, under the quality group rule. So does a `TranscodingUrl` kept from before the setting was turned off.

### Conversion cap answers for apps

- At the cap, `PlaybackInfo` answers `NoCompatibleStream` when no version plays without conversion.
- An HLS request that would start one more conversion answers `503`, as when Live TV is at its cap.

### HLS segment cutting for apps

Repackaged and converted plays of files are cut into HLS segments on the source's own keyframes:

- The first segment ends on the first keyframe at least 2 seconds in, and each next one on the first keyframe at least 4 seconds after its start. A file with a keyframe every 2 seconds plays its first segment after 2 seconds of picture; one with a keyframe every 10 seconds gets 10-second segments.
- An MPEG-TS file of a local folder or a network share (`.ts`, `.m2ts`, `.mts`, `.m2t`, `.tp`, `.trp`) has no keyframe index either: Polyfin reads its keyframes once, with ffprobe reading the whole file, as Jellyfin's keyframe extraction does. It does so in the background when the title's details open, with [Prepare playback in advance](reading-the-sources.md#preparing-playback-in-advance), else at the file's first play over HLS, which waits for the read 5 seconds at most: about what a recording of an hour or two takes on a local SSD. A play that comes before the read is done plays converted and cut every few seconds, and keeps that cut to its end, while the read goes on, 3 minutes at most; its version is named "(converted)" meanwhile. The keyframes are kept in the database, as a file's index is, and the next plays cut the file on them as other files are: its video is copied when the app takes its codec, a user who may not have video converted plays it, and a seek lands where asked, Polyfin starting FFmpeg a segment early as below. A file whose keyframes cannot be read within 3 minutes, or are unusable, as in a file joined from recordings whose times go back where the next one starts, plays converted and cut every few seconds, as before, and is not read again for 6 hours.
- An addon's MPEG-TS file, a local MPEG-TS file whose keyframes could not be read, an MPEG program stream (`.mpg`, `.mpeg`, `.vob`) or an AVI file, which have no keyframe index Polyfin reads, is converted and cut the same way: 2 seconds, then every 4 seconds, even when the app takes its video, as browsers take H.264. Its segments count from its start, whatever time its first packet tells, such as an hour into a broadcast, and a seek lands where asked, however far apart its keyframes are. An AVI file's index lists its frames in decoding order, without the times they show at, which B-frames reorder: its video could not be copied with the right times even with an index. A user who may not have video converted is not offered such a file over HLS, and its version's name says so (see [Version names](versions.md#version-names)). Apps that play the file as it is, such as Android TV and Swiftfin for MPEG-TS, need no segments (see [Video files](naming-and-matching.md#video-files)).
- A Blu-ray disc is cut on the keyframes its clips' information files list, and its video copied when the app takes it; a DVD is converted and cut every few seconds, as an MPEG-TS file is. See [Local folders](discs.md#blu-ray-discs).
- A Matroska or MP4 file's index is read up to 1,048,576 keyframes: 4 hours 51 minutes of video whose every frame is a keyframe at 60 frames a second, or 12 days with a keyframe every second. A file whose index lists more, or more than the file has bytes, has an unreadable keyframe index: it plays as it is on an app that takes it so, and is not offered over HLS (see [Skipped versions](playback.md#skipped-versions)).
- Polyfin makes segments up to **Seconds prepared ahead** past the last one the app asked for, then waits for the app.
- An app asking for a segment whose source stopped sending anything for 20 seconds gets `503` at once, rather than waiting minutes. Its next request waits for the same conversion, which goes on when the source answers again. A source that fails for good reads on from a mirror of its file, or else the play goes on from another version of the title, at the same time and with the same segment numbers, converted into what the app plays (see [Carrying a play on](reading-the-sources.md#carrying-a-play-on)); when neither can, its conversion ends, and the next request answers `503` too.
- Repackaging or conversion stops when its app stops its play session (`/Sessions/Playing/Stopped`, or `DELETE /Videos/ActiveEncodings`), and once its app has asked nothing of it for 3 minutes, as when a player stays paused; it starts again at the next request.
- Once a device asks for the segments of a version in a new play session, as an app retrying a play that failed to start does, its older sessions of that version stop after 15 seconds without a request, as their stop would, rather than 3 minutes. A session still asking, or waiting for a segment, goes on: two players of one device, such as two browser tabs or an app switching quality, both play. One already idle when the new session asks stops at once, and a converted video it kept with **Keep the converted video when the audio track changes** is taken over by the new session (see [Changing the audio track](transcoding.md#changing-the-audio-track)). An older session asking again later starts again, as after any idle stop.
- An app may play another title without stopping the one before, as an app that sends no stop does, or one that crashed and started again. As it reports the new title, the repackaging and conversions of the play sessions its device reported for the title before stop, as its stop would have stopped them, and they no longer read their source, a torrent's swarm included (see [Torrents](torrents.md#only-while-playing)). A report of the same title played again, as for another audio track, stops nothing: the app stops what it leaves itself, or the new session's segment requests do, for the same version (see above). Only the device's latest playback changes its title: a start, or a report of its latest play session, or of one it never reported before. A late report of a play session of the title it left, such as a progress sent before the switch that arrives after it, stops nothing. The playbacks of the user's other devices, of DLNA devices, of guests through share links and of converted downloads go on.

- `EXT-X-TARGETDURATION` is the longest segment, rounded up.
- After a seek, FFmpeg probes 2 MB of the file's head, which the analysis already read, rather than 5 MB; conversions burning subtitles in, files cut every few seconds and discs probe as usual.
- After a seek in an MPEG-TS file, an MPEG program stream, an AVI file or a disc, FFmpeg starts at the previous segment's start, as its MPEG-TS and MPEG program stream readers land on the first keyframe after the time asked, and an AVI file's keyframe may show after the time it is listed at; what comes before the segment asked is left out, without being converted. A seek to the second segment reads the file from its start.
- When FFmpeg still lands past the segment's start, as in a file with a keyframe every 10 seconds, it starts again further back: as much further back as it went past the time asked, so at least twice as far, until it lands before the segment or reads the file from its start. Each try costs an FFmpeg start; the frames read before the segment are decoded but not converted.
- Polyfin keeps that distance with the file, in its database: the playback's later seeks, and those of the next playbacks of the same file, by any user and after a restart too, start as far back, and land where asked with one FFmpeg start. It knows a local file by its folder, path, size and modification time, so that a file that changed learns the distance again; an addon's file by its version, which follows the file by its name and size, else its link (see [Playback](playback.md)); an IPTV catch-up programme by its channel, whose programmes usually come from the same encoder; a recording by itself. A playback that needs to start further back keeps the larger distance; a shorter one never replaces it. Files FFmpeg lands in where asked, such as Matroska and MP4 files, never use it.

**Compared with Jellyfin**

- Jellyfin cuts every file but a Matroska one into segments of equal length when it repackages it, FFmpeg ending each on the next keyframe, so that their lengths in the playlist are approximate ([DynamicHlsPlaylistGenerator.cs, lines 37 to 47](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.MediaEncoding.Hls/Playlist/DynamicHlsPlaylistGenerator.cs#L37-L47); [EncodingOptions.cs, line 63](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Model/Configuration/EncodingOptions.cs#L63)), and copies the video of an MPEG-TS file or an MPEG program stream when the app takes its codec ([`DynamicHlsController.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/DynamicHlsController.cs#L1853-L1866)). Polyfin's segments are exact, of the lengths its playlist gives, which, without an index, needs the video converted. So it copies the video of a local MPEG-TS file only once it has read the file's keyframes, which Jellyfin reads from the whole file only in its scheduled keyframe extraction, and does not use for MPEG-TS files ([`FfProbeKeyframeExtractor.cs`](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.MediaEncoding.Keyframes/FfProbe/FfProbeKeyframeExtractor.cs#L28-L33); [DynamicHlsPlaylistGenerator.cs, line 30](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.MediaEncoding.Hls/Playlist/DynamicHlsPlaylistGenerator.cs#L30)). An addon's MPEG-TS file is not read whole, and plays converted. Both convert the H.264 of an AVI file ([EncodingHelper.cs, lines 2630 to 2636](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Controller/MediaEncoding/EncodingHelper.cs#L2630-L2636)), and the MPEG-2 and MPEG-4 Part 2 video no browser plays.
- Jellyfin stops repackaging or a conversion one minute after its last segment request or playback report naming its play session, and never because its device started another title: a conversion left without a stop runs on for that minute. Polyfin keeps a paused conversion 3 minutes, stops at once that of a title its device left, and stops after 15 seconds without a request that of a version its device plays in a newer session.

### Fast start segments for apps

- **Playlist:** an `#EXT-X-DISCONTINUITY` comes before the first segment after the fast ones, and before the first fast one when the play resumes past the start. In fragmented MP4, the fast segments have their own initialization segment, `-2.mp4`, which an `#EXT-X-MAP` names after the discontinuity, `-1.mp4` naming the others'.
- A play PlaybackInfo starts with fast segments has `FastStartTicks`, where it starts, last in its `TranscodingUrl`; every request of the play cuts it the same way.

### Audio track switching for apps

Apps change the audio track of a converted video by playing it again: jellyfin-web asks `PlaybackInfo` for the new track, stops the old play session with `DELETE /Videos/ActiveEncodings`, and loads the new stream from the same position; Jellyfin Android TV, Swiftfin and Streamyfin stop the player and play again too. Without the setting below, the new session converts the video again from the keyframe before the position, though the picture has not changed, and the segments already made are deleted.

The stream checks the track its `AudioStreamIndex` names as `PlaybackInfo` does, whatever `allowAudioStreamCopy` says: a track the URL's `AudioCodec` does not take, that HLS segments in its `SegmentContainer` do not carry (DTS or TrueHD in MPEG-TS), or with more channels than `TranscodingMaxAudioChannels` is converted rather than copied, as for a URL kept from before the app switched tracks, or edited. A user who may not have audio converted is refused it (`400`).

- **Video and audio apart:** a converting FFmpeg makes the video alone, and a second FFmpeg the audio track played, copied or converted as before, cut at the same segment times. The audio's FFmpeg reads the file through the source cache, as the video's does, and makes no segment the video has not reached, nor further than **Seconds prepared ahead**. With [several qualities](transcoding.md#adaptive-quality), one audio FFmpeg serves them all.
- **Joined as served:** each segment joins the video and the audio of the same times, copying both, in fragmented MP4 (one initialization segment holding both tracks) and in MPEG-TS (the audio's packets interleaved with the video's). Apps see the same endpoints, master playlist, `CODECS` and segment numbers as before.
- **Kept video:** the converted video is known by its user, device, version, segment format and conversion (codec, size, bitrate, tone mapping, burned subtitle, quality), not by its play session or audio track. Once its play session stops, it is kept 30 seconds, its FFmpeg waiting where it was. A new play session asking for the same video takes it over, with the segments made: its track's FFmpeg starts at the segment the app asks for, the old track's stops, and the first segment after the change comes once its audio is made, without converting the picture again.
- **Late stops:** jellyfin-web sends the old session's `DELETE` again once the new stream plays; it stops nothing the new session took over.

**Why the audio stays inside the segments:** HLS can carry audio tracks as renditions of their own, which a player switches between without reloading the stream. Jellyfin's master playlists list subtitle renditions only, and its apps never switch audio inside a converted stream: they ask for a new one, as above. Separate audio renditions would go unused, and players that take only the main playlist's segments would play no sound. Keeping each segment whole, its audio joined as it is served, works with every app as it is.

**Live TV channels** switch the same way, without the kept video:

- `PlaybackInfo` of a channel plays the `AudioStreamIndex` the app names, when the source tried has that audio track: the source named by `MediaSourceId`, or, without one, as Swiftfin plays a channel again, each source in turn. jellyfin-web posts both in the body; the Android apps and Android TV too. A track the source lacks leaves the user's.
- When the app names no track, the user's audio language chooses, then the server's **Default audio language**, then the flagged track, then the first, as for videos; while the user's `PlayDefaultAudioTrack` is on, as for new users, the flagged track comes before their own language. Remembered track choices do not apply to channels. A track so chosen that would need a conversion the user or the server may not make gives way to the stream's own; a track the app names does not.
- The answer's `DefaultAudioStreamIndex` is the track played. Its `TranscodingUrl` carries it as `AudioStreamIndex`, and its HLS stream is a new FFmpeg run of the channel with that track, from the live edge: each channel's live stream and pause buffer are kept by audio track, and a new play session's playlist starts at the newest segments (see [Audio tracks](live-tv.md#audio-tracks)).
- jellyfin-web's Chrome and Firefox profiles take no secondary audio track as it is (`IsSecondaryAudio`): a channel they played as it is, asked for another track, is answered over HLS with it.

### Streamed play information for apps

- `GET /Sessions` fills `TranscodingInfo` once the play session's first encoding opened its source, from the play session the app reported in `/Sessions/Playing`; nothing for a play reported as `DirectPlay`.

## Subtitles and skip buttons

Subtitles come from addons, from files beside local videos and from tracks inside the files. Skip buttons read Jellyfin's media segments.

### Subtitle files for apps

- Add: `POST /Videos/{id}/Subtitles`.
- Delete: `DELETE /Videos/{id}/Subtitles/{index}`; addon subtitles and embedded tracks answer 400.

### Subtitle deliveries in PlaybackInfo for apps

- `PlaybackInfo` tells how each subtitle of the version it chose reaches the app, for its device profile: `DeliveryMethod` `External` with a `DeliveryUrl`, `Embed`, `Hls`, `Encode`, or `Drop` for one the app does not get.
- Without a device profile, the version plays as it is: its subtitle files are `External`, at a `DeliveryUrl` in their own format (`.srt`, `.vtt`, `.ass`, `.ssa`, or `.sup` for a PGS file), and the tracks inside the file are `Embed`. A VobSub pair gets neither.
- The other versions listed when no `MediaSourceId` is named, and offered as they are (`SupportsDirectPlay`), tell the same for the profile sent: a subtitle file the profile takes as a file is `External` with its `DeliveryUrl`, and a track inside the file it takes embedded is `Embed`. A track the profile takes only read out of the file, or burned in, gets its delivery once `PlaybackInfo` names that version.
- A `DeliveryUrl` is `/Videos/{itemId}/{mediaSourceId}/Subtitles/{index}/0/Stream.{format}?PolyfinGrant=...`, with a grant given to the caller where Jellyfin writes the caller's token as `ApiKey`. The same address without the start position, `/Videos/{itemId}/{mediaSourceId}/Subtitles/{index}/Stream.{format}`, serves the same file. Either is served for the grant, for a user's access token or an API key, as `ApiKey`, as `api_key` or in the `Authorization` header, or for the answer's play session as `playSessionId`, and answers 404 without (see [Who a media URL plays for](#who-a-media-url-plays-for)). An API key's caller gets a grant naming its key.
- Item details list the subtitle files the subtitle addons gave so far, asking the others in the background, and the tracks inside a version once it is analyzed. `PlaybackInfo` waits at most a second for the subtitle addons, and lists every track of the version it plays: an app building its subtitle menu from the `PlaybackInfo` answer lists them all.
- A version's `MediaStreams` are numbered 0, 1, 2 and so on in their order, as Jellyfin numbers them, for a file whose tracks are numbered in order: jellyfin-web reads the subtitle a play starts with at the place `DefaultSubtitleStreamIndex` gives. A stream Polyfin does not list between two tracks, such as an attachment, leaves its number unused, where Jellyfin numbers the streams again. They list the subtitle files first, then the tracks: the title's files, those users added then the addons', followed by the version's own.
- Once the user's list of a title's subtitle files is kept, a file the subtitle addons give for the title later comes after the tracks, among the text copies of picture subtitles, each in the order it was first listed (see [Text copies of picture subtitles for apps](#text-copies-of-picture-subtitles-for-apps)). The list is kept by the user's first `PlaybackInfo`, by item details that had every addon's answer, and by what Polyfin prepares ahead for the user: a title's details opened, the next episode, a preload or an early start (see [Preparing playback in advance](reading-the-sources.md#preparing-playback-in-advance)). A first play may thus already list a file past the tracks.
- The indexes an answer gave keep naming the same subtitles, in the next answers and at their `DeliveryUrl`, for as long as that list is kept (see [Where subtitles come from](subtitles.md#where-subtitles-come-from)). The `DeliveryUrl` of a file or a text copy listed past the tracks names its version by the version's own identifier, so it keeps serving it when the title's identifier comes to stand for another version. Three cases move indexes: a version not analyzed yet lists such files right after its own files until its tracks are known; the files inside a torrent are listed at its first play, before its tracks (see [Subtitle files inside torrents](subtitles.md#subtitle-files-inside-torrents)); and while a copy is not listed, as with **Turn picture subtitles into text** off, what came after it takes the indexes from its own on. Each copy comes back at its place once listed again.

**Compared with Jellyfin**

- Without a device profile in the request, Polyfin answers as for an app playing the version as it is: files `External`, tracks inside `Embed`, as jellyfin-web reads a subtitle without a delivery. Polyfin never falls back to the profile of the device's capabilities. Jellyfin 12.4 decides with that profile instead, and with none tells no delivery ([MediaInfoController.cs, lines 140 to 217](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/MediaInfoController.cs#L140-L217)).
- Polyfin fully decides only the version it chose, for the profile sent, and tells the other versions listed as played as they are. Jellyfin 12.4 decides every listed media source for the profile ([MediaInfoHelper.cs, lines 493 to 516](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Helpers/MediaInfoHelper.cs#L493-L516)).
- Jellyfin lists every subtitle file before the tracks and numbers the streams again when it finds a new file, which moves the indexes of the tracks and of the files after it ([FFProbeVideoInfo.cs, lines 233 to 238](https://github.com/jellyfin/jellyfin/blob/v12.4/MediaBrowser.Providers/MediaInfo/FFProbeVideoInfo.cs#L233-L238)). Polyfin lists a file that comes once the list is kept past the tracks, so that no index an app was given moves, and still numbers the streams in order.
- Jellyfin serves subtitles to anyone ([SubtitleController.cs, line 208](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Controllers/SubtitleController.cs#L208)); Polyfin needs the caller.

### PGS subtitle files for apps

- `GET /Videos/{id}/{mediaSourceId}/Subtitles/{index}/0/Stream.pgssub` (or `.sup`) answers `application/octet-stream` and supports `Range`.

### Text copies of picture subtitles for apps

- The copy is one more subtitle `MediaStream`, after the version's tracks so that no index moves. Copies and the files the subtitle addons give late follow the tracks in the order each user's answers first listed them.
- `Codec` is `subrip`; `IsTextSubtitleStream`, `SupportsExternalStream` and `IsExternal` are true; `Language`, `IsForced` and `IsHearingImpaired` are the original's.
- `Title` is the original's title or language followed by "(OCR)", and `DisplayTitle` reads like `English (OCR) - SUBRIP - External`.
- It is served as other text subtitles are: `DeliveryMethod` `External` in the format asked (`.vtt`, `.srt`, `.ass` or `.js`), or `Hls`.
- When `PlaybackInfo` names no subtitle track, or names the version's `DefaultSubtitleStreamIndex` as the item gives it (jellyfin-web always sends it back), the default choice ranks the original, and gives the copy's index for a profile that would have the original burned in (`Encode`). Another track the app asks for is delivered as asked, the original still burned in when asked.
- A copy is listed from the first `PlaybackInfo` after it is read; no index of an earlier answer changes.

### Fallback fonts for apps

- `/FallbackFont/Fonts`.

### Media segments for apps

- Turned off, `/MediaSegments/{id}` lists none.
- Turned on, the media sources of movies and episodes say `HasSegments: true` while a database is asked, when the version's own chapters name an intro, a recap, a preview or credits (see [Segments of each version](skip-segments.md#segments-of-each-version)), or when an intro or credits were found in the audio of an episode's local file (see [Intros and credits found in the audio of local episodes](skip-segments.md#intros-and-credits-found-in-the-audio-of-local-episodes)). The media source of a recording says it when commercial breaks were found in it (see [Commercials of recordings](skip-segments.md#commercials-of-recordings)). jellyfin-web asks for segments only then, by the identifier of the version it plays, which `/MediaSegments/{id}` takes as well as the title's. The title's identifier stands for its first version.
- `/MediaSegments/{id}` answers Jellyfin's `MediaSegmentDto` list, in ticks, filtered by `includeSegmentTypes`, repeated or comma-separated. Apps choose what to do with each type; the server has no setting per type.
- `GET /Polyfin/MediaSegments/{id}` lists the same segments, every type, each with its `Type`, `StartTicks` and `EndTicks` and where it comes from, which Jellyfin's segments do not tell: `Found`, `database`, `chapters` or `audio`, absent for the commercials of recordings; `Database`, the database of a `database` segment, as `POLYFIN_SEGMENTS` names it; and `Confidence`, from 0 to 1, the database's own rating of the segment, which only SkipDB gives. Credits split around a scene keep where they come from. [Silo's apps](silo-apps.md#skip-markers) get them this way.
- `/MediaSegments/{id}` lists the credits of such a version as several `Outro` segments, one before each scene and one after the last when they go on after it.

## Live TV, recordings and DLNA

Channels, the programme guide, recordings and HDHomeRun tuners use Jellyfin's Live TV routes. Reminders and DLNA devices are Polyfin's own.

### Channel start and PlaybackInfo timing

- The 20 seconds, with the analysis, stay within what the Android apps' client gives PlaybackInfo: 30 seconds in all. An HLS stream whose files keep coming is analyzed past 8 seconds, but never past 28 seconds from the request (see [Starting a channel](live-tv.md#starting-a-channel)).
- While it waits, PlaybackInfo sends its answer's status after 5 seconds, then a space every 5 seconds, which JSON allows before the answer. Swiftfin gives up on an answer after 20 seconds without a byte.

### Programme guide fields for apps

- Programmes from either guide give apps their episode title and their season and episode numbers, as Jellyfin's do.
- XMLTV programmes the guide marks previously shown, and not new, are repeats (`IsRepeat`), as Jellyfin reads XMLTV guides.
- `/LiveTv/GuideInfo` still answers the seven days Jellyfin's guide spans.
- `/LiveTv/Programs/Recommended?isAiring=true` answers from the channel and guide pages Polyfin keeps, and never waits for an addon. A page it lacks is fetched in the background, once for every request that needs it meanwhile, and listed from the next request. jellyfin-web's home fills none of its rows before this request answers (see [On Now](live-tv.md#on-now)).
- `/LiveTv/Programs/Recommended?isAiring=true` with a `limit` lists the programmes airing now on the first channels by number, and reads no further than Jellyfin does: `TotalRecordCount` counts at most 200 programmes, or four times the limit when higher, as Jellyfin counts those it read ([LiveTvManager.cs, lines 289 to 301](https://github.com/jellyfin/jellyfin/blob/v12.4/src/Jellyfin.LiveTv/LiveTvManager.cs#L289-L301)).
- `/LiveTv/Programs/Recommended?isAiring=true` lists the programmes of the user's favorite channels (`UserData.IsFavorite` on the channel) first, then the others', each by channel number. With the user's **Favorite channels only**, it lists the favorites' programmes alone, or, when they give none, every channel's. Either way it is one listing: `startIndex`, `limit` and `TotalRecordCount` page and count it as before. The Live TV pages of jellyfin-web, Android TV, Swiftfin and Streamyfin send this request too, and follow the same rule (see [On Now](live-tv.md#on-now)).
- `GET /admin/api/account/on-now` answers the caller's choice as `{"favoritesOnly": false, "available": true}`, `available` telling whether they have the **Live TV** permission, and `PUT` with `{"favoritesOnly": true}` changes it. A body without `favoritesOnly` is 400 `invalid_request`. Jellyfin has no such setting, and Jellyfin apps neither show nor send it.
- `/LiveTv/Programs/Recommended` gives an XMLTV programme of channels that share a guide channel once, its `ChannelId` the first of them that plays, favorites first, then by number, as `/LiveTv/Programs` gives it on that channel (see [Channels that share a guide channel](live-tv.md#channels-that-share-a-guide-channel)). Apps play a recommended programme's `ChannelId`. `/LiveTv/Programs` still gives each channel its own.
- `/LiveTv/Programs`, posted or not, and `/LiveTv/Programs/Recommended` follow `EnableImages` and `EnableUserData`, both on unless `false`, as Jellyfin's do ([DtoExtensions.cs, lines 57 to 81](https://github.com/jellyfin/jellyfin/blob/v12.4/Jellyfin.Api/Extensions/DtoExtensions.cs#L57-L81)). Without images, a programme has no `ImageTags` nor `BackdropImageTags`, and keeps an empty `ImageBlurHashes`, as in Jellyfin ([DtoService.cs, lines 1143 to 1175](https://github.com/jellyfin/jellyfin/blob/v12.4/Emby.Server.Implementations/Dto/DtoService.cs#L1143-L1175)). Without user data, it has no `UserData`. jellyfin-web's guide asks for neither.

### Programme reminder routes

Polyfin's own routes, under the Live TV permission:

- `GET /Polyfin/Reminders` lists the user's reminders and series reminders.
- `GET /Polyfin/Reminders/Programs/{programId}` tells how a programme stands (`Started`, `ReminderId`, `SeriesReminderId`, `Reaches`, `BeforeMinutes`). It answers 204 with nothing, without the permission too, for an item that is no programme of the user's guide or for a user without Live TV, as the web player's script asks it of every page.
- `POST /Polyfin/Reminders` with `ProgramId`, `Series` and `Language` sets one.
- `DELETE /Polyfin/Reminders/{id}` deletes a reminder or a series reminder.

### Recordings and timers for apps

- Guide programmes show their timers (`TimerId`, `SeriesTimerId`).
- A recording under way can be followed at `/LiveTv/LiveRecordings/{id}/stream`. Unlike Jellyfin, it needs a signed-in user's credentials or play session, like Polyfin's other media.
- Recordings are listed under `/LiveTv/Recordings`, and the folder at `/LiveTv/Recordings/Folders`.
- A recording is a `Video` item of the recordings folder, whatever its programme. Jellyfin 12.4 makes its recordings library titles: an `Episode` of a `Series` and a `Season` for a series' episode, a `Movie` for any other programme, identified with pictures and similar titles. Polyfin's recordings have neither, and jellyfin-web shows them better as videos (see [What items tell apps](jellyfin-compatibility.md#what-items-tell-apps)).
- A finished recording carries `CanDownload` in its details, and in listings asked with `Fields=CanDownload`: `true` when the user has **Can download** and `/Items/{id}/Download` serves its file. A recording under way has no file yet, and one taller than the user's quality group is refused: both are `false`.
- A timer or series timer asked for a programme Polyfin does not know answers 404 (`Timers/Defaults`) or 400 (`SeriesTimers`), where Jellyfin fails with 500.
- `POST /LiveTv/Timers/{id}` changes the timer the route names, not the one in the body.

### Replay view for apps

- The Replay view is a `CollectionFolder` of `CollectionType` `folders`, with the same identifier on every server, listed in `/UserViews` after Live TV. Apps open it as a folder list; it has no Latest row.
- Its folders are `Folder` items. Its programmes are `Video` items with `ChannelId`, `StartDate`, `EndDate`, `RunTimeTicks`, and `DateCreated` set to the air time. They play through `PlaybackInfo` and the video stream and HLS routes, as movies do.
- `/UserItems/Resume` lists them with movies and episodes, as Jellyfin lists its other videos there.

### Live TV tuners for apps

- `/LiveTv/TunerHosts/Types` lists HDHomeRun (`hdhomerun`), as Jellyfin names it; M3U tuners are not offered, as IPTV sources are added in the admin app.
- `/LiveTv/Tuners/Discover` (and Jellyfin's `/LiveTv/Tuners/Discvover`) lists the tuners that answer discovery, as Jellyfin's `TunerHostInfo`: `Type`, `Url`, `DeviceId`, `FriendlyName`, `TunerCount`, without an `Id`. With `newDevicesOnly=true`, those already added are left out. Administrators only.
- `POST /LiveTv/TunerHosts` adds a tuner from its `Url`, with `ImportFavoritesOnly`, and answers it with its `Id`; with the `Id` of a tuner, it changes its address and `ImportFavoritesOnly`. The tuner is read first: one that does not answer is refused (500), and so is one already added (400). Another `Type` answers 404, as in Jellyfin. Administrators only.
- `DELETE /LiveTv/TunerHosts?id=` removes the tuner, and answers 204 for an identifier that is not a tuner's, as Jellyfin does, leaving other IPTV sources be.
- `/System/Configuration/livetv` is Jellyfin's `LiveTvOptions`: the recordings' paddings in `PrePaddingSeconds` and `PostPaddingSeconds`, and, to administrators, the recordings folder in `RecordingPath` (null while recording is off) and the tuners in `TunerHosts`; its other settings are Jellyfin's defaults. A member gets no folder or tuner there, as they are of the server's own disk and local network. Polyfin's recording and guide settings are changed in the admin app (see [Live TV](live-tv.md)), not through this route.
- Settings Polyfin's tuners do not have take Jellyfin's defaults: `AllowStreamSharing` is true, as a channel's stream is always shared between its viewers.

### DLNA sessions for apps

- A DLNA playback is listed in `/Sessions` under its user, with `Client` `DLNA`, `DeviceName` the device's name, `DeviceId` `dlna-` and the device's ID, `RemoteEndPoint` its address, `NowPlayingItem` and `PlayState`, until two minutes after the device last asked for anything. `SupportsRemoteControl` and `SupportsMediaControl` are false, and a listing with `controllableByUserId` leaves it out.
- `PositionTicks` is how far the device read, as Polyfin infers it: devices report nothing. For a file sent as it is, that is the share of the file's bytes sent during the playback, wherever they are in it. A DLNA playback counts against the user's **Playbacks at once**, as an app's does.

## Silo apps

Silo's apps use their own API, under `/api/v2/`. These notes cover what Polyfin answers there.

### Silo box sets API

- `UserLibrary.box_sets_enabled` is true on the libraries of movies, and `box_sets` true in `GET /api/v2/catalog/search/capabilities`, while the key is saved. `GET /api/v2/catalog/box-sets/{id}` needs `library_id` (422 without), and answers 404 for a box set the library does not show the user; `GET /api/v2/catalog/items/{id}/box-set` answers `{}` for a movie in none, and 404 for a season or an episode. `group=box_set` is answered as without it, in `GET /api/v2/catalog` and `POST /api/v2/catalog/query`, as Silo's contract has had since it dropped it. Without the key, the three operations answer 404, as on a server without box sets. A box set's artwork is at `/api/v2/artwork/box-sets/{id}/Primary` and `Backdrop`, at the width the app asks, as titles' artwork is at `/api/v2/artwork/{id}/{kind}`.

### Silo TV sign-in with a code

- `GET /api/v2/auth/device/capability` answers the `state` `available` with `cancel` while Quick Connect is on, `disabled` otherwise. `remote_playback_handoff`, `jellyfin_quick_connect`, `opened_signal` and `session_binding` are false.
- `POST /api/v2/auth/device/start` answers 201 with a `user_code` written `4821-7730`, `verification_uri` ending in `/activate`, `verification_uri_complete` with `?code=48217730`, `expires_in` 600 and `interval` 5. A remote playback's start (`client_purpose` `remote_playback`, or `temporary`) is 501 `capability_unsupported`; with Quick Connect off, every operation below is 404. A start is not refused for the requests that wait: it takes the place of its device's last request, of its address's oldest past 5, or of the oldest of 1,000 (see [Quick Connect for two-step accounts](#quick-connect-for-two-step-accounts)).
- `POST /api/v2/auth/device/poll` answers `pending` with `expires_at`, then `approved` with `tokens` once, `consumed` after. `denied` and `canceled` end it too; a request that expired, or never was, is 404.
- `POST /api/v2/auth/device/cancel` withdraws a request pending or approved but not collected, and answers its state.
- `GET /api/v2/auth/device?code=`, `POST /api/v2/auth/device/approve` and `POST /api/v2/auth/device/deny` need a signed-in session (401 without). A code no TV waits with is 404 `not_found`, and counts as a failed sign-in of its user and of the client address, with the Jellyfin API's and the admin app's: 429 `rate_limited` with `Retry-After` once too many. One already decided is 409 `already_decided`. The lookup's `ip_address_hint` is the address the TV's start came from.
- `GET /activate?code=` leads to `/admin/me/quick-connect?code=`, which shows the request and approves it once its code is typed.
- Polyfin's tests check these answers against the rules the apps apply to them, read from their code at the commits named in [The contract followed](silo-apps.md#the-contract-followed).

## Moonfin apps

Moonfin's apps call routes of their own, under `/Moonfin/`, for the companion Polyfin serves them (see [Moonfin](moonfin.md)). These notes cover what Polyfin answers there.

### Companion routes for Moonfin

- Every route needs a signed-in user, from where they may connect and within their allowed hours, as the Jellyfin API's routes do. To a user the companion is not served to, every route answers 404, as a server without it does. An API key, which has no user, gets 400.
- `GET /Moonfin/Ping` answers `installed`, `version` (Polyfin's), `serverName`, `settingsSyncEnabled` (true), and `defaultSettings`: the Global defaults, with those of the device's kind over them when `profile` is `tv`, `desktop` or `mobile`. `mdblistAvailable` follows the server's MDBList key. `tmdbThumbsSupported`, `tmdbDetailsSupported`, `tmdbPersonLinksSupported` and `tmdbReviewsSupported` follow its TMDB key. `clientLogSupported`, `messagesSupported` and `pinSupported` are true. Every other feature flag is false, `tmdbAvailable` included, as Polyfin serves no custom rows.
- Settings:

| Method | Path | What it does |
|---|---|---|
| GET, HEAD | `/Moonfin/Settings` | The caller's envelope (`schemaVersion`, `lastUpdated`, `lastUpdatedBy`, `syncEnabled`, and the `global`, `desktop`, `mobile` and `tv` profiles), 404 without one |
| POST | `/Moonfin/Settings` | Saves a whole envelope, `{"settings", "mergeMode", "clientId"}`: merged profile by profile with `mergeMode` `merge` or none, replacing the one kept with any other |
| DELETE | `/Moonfin/Settings` | Forgets the caller's settings |
| GET | `/Moonfin/Settings/Resolved/{profile}` | The caller's settings as a device of that profile takes them, defaults included; `{}` for a user with neither |
| POST | `/Moonfin/Settings/Profile/{profile}` | Merges `{"profile", "clientId"}` into that profile. A null value sets nothing, and an empty API key keeps the one kept. |
| DELETE | `/Moonfin/Settings/Profile/{profile}` | Forgets a device profile; `global` answers 400 |
| GET | `/Moonfin/Settings/Stream` | Server-sent events: `data: {"type":"settingsUpdated"}` when a save changed the caller's settings, `data: {"type":"messagesChanged"}` when a message meant for the caller was saved, deleted, moved, or reached its start or end, a comment every 30 seconds otherwise |
| GET | `/Moonfin/Defaults` | The Global defaults |
| GET, POST | `/Moonfin/Settings/{userId}` | Another user's envelope, read or saved as above, for administrators (403 otherwise) |

- A save answers `{"Success": true, "Created", "UserId"}`. A profile other than `global`, `desktop`, `mobile` and `tv`, in any letter case, answers 400. A body past 1 MB, or settings past 1 MB once saved, answer 413.
- `GET /Moonfin/MdbList/Ratings` (`type` `movie` or `show`, `tmdbId`) answers `{"success": true, "ratings": [...]}`, each rating `{"source", "value", "score"}` for `imdb`, `tomatoes`, `tomatoes_audience` and `metacritic`, from the scores Polyfin keeps. A title not kept yet is asked about in the background and answers `success` false meanwhile, as does a server without the key.
- `GET /Moonfin/Tmdb/Reviews`, `PersonLinks`, `Details`, `EpisodeRating`, `SeasonRatings` and `NextEpisode` answer TMDB's data in the shapes the apps read, with `success` true, or `success` false and an `error` without the server's key or for a title TMDB does not know. `GET /Moonfin/Tmdb/Thumb` redirects to a titled backdrop, 404 without one. Bad parameters answer 400.
- `POST /Moonfin/ClientLog/Document` takes an app's report as `/ClientLog/Document` does (see [Server logs in the Jellyfin API](#server-logs-in-the-jellyfin-api)). `GET /Moonfin/Themes` answers `[]`. `GET /Moonfin/Games/Libraries` answers `[]` too: Polyfin serves no retro games, and without this answer the apps would take a library whose name holds `game`, `rom` or `emulat` for a game library.
- `GET /Moonfin/Messages` answers `{"items": [...]}`, the administrator's messages meant for the caller that show now, in the administrator's order (see [Server messages](moonfin.md#server-messages)). Each has `id`, `title`, `body` (Markdown), `color` (`white`, `blue`, `green`, `yellow` or `red`), `delivery` (`inbox` or `popup`), `createdUtc`, and `actionLabel` and `actionUrl` when it has a link button. Whom else a message is meant for, and its dates, are not given.
- Sign-in PINs (see [Sign-in PINs](moonfin.md#sign-in-pins)), four digits, named in the body in any letter case:

| Method | Path | What it does |
|---|---|---|
| GET | `/Moonfin/Pin` | `{"enabled"}`: whether the caller has a PIN |
| PUT | `/Moonfin/Pin` | Sets the caller's PIN, `{"pin", "currentPin"}`, the current one required when they have one. Answers `{"enabled": true}` |
| DELETE | `/Moonfin/Pin` | Removes the caller's PIN, with `{"currentPin"}` (or `pin`). Answers `{"enabled": false}` |
| POST | `/Moonfin/Pin/Verify` | Checks `{"pin"}`: `{"valid"}`, true or false, or 404 `{"error": "No PIN is set"}` |
| PUT, DELETE | `/Moonfin/Users/{userId}/Pin` | Sets a user's PIN, `{"pin"}`, or removes it, without the current one, for administrators (403 otherwise, 404 for an unknown user). Setting one starts the user's wrong guesses again |

- A PIN that is not four digits answers 400 `{"error": "A PIN is exactly four digits"}`, before any check. A wrong `currentPin` answers 403 `{"error": "The current PIN is wrong"}` and counts as a wrong guess, as a wrong PIN to verify does. Past five wrong guesses in a row, each makes the next wait 30 seconds longer, up to 15 minutes: the guess that starts a wait, and every guess while it lasts, answer 429 with `Retry-After` and `{"error": "Too many attempts", "retryAfterSeconds"}`. No answer holds a PIN or its hash.
- On Silo's API, `GET /api/v2/settings/plugins` lists, while the companion is served to the user, one installation with `id` `moonfin` and `plugin_id` `moonfin.moonbase`, with no routes, settings or files. `/api/v2/plugin-content/plugins/moonfin/Moonfin/...` answers as `/Moonfin/...` does for the same session, query and body included; another installation or path answers 404.

### Moonfin in the admin API

- A user's JSON has `moonfin`, `on`, `off` or empty for the server's, and `moonfinLocked`, true while **Let them change it** is off; `PATCH /admin/api/users/{id}` sets them, and another value is `400 invalid_moonfin`. The settings' JSON has `moonfin`, **Serve Moonfin's companion**.
- A user's synced settings are told as `{"synced", "settings", "profiles", "updatedAt", "updatedBy"}`: `GET /admin/api/users/{id}/moonfin`, and `DELETE` to forget them (204), for administrators.
- `GET /admin/api/account/moonfin` answers the caller's `moonfin`, `locked`, `serverDefault` and `sync`. `PUT` with `{"moonfin"}` changes it, `403 moonfin_locked` while locked. `DELETE /admin/api/account/moonfin/settings` forgets the caller's synced settings (204).
- A user's PIN is told as `{"set", "wrongGuesses", "waitUntil"}`, `waitUntil` null unless the next guess waits: `GET /admin/api/users/{id}/moonfin/pin`, `PUT` with `{"pin"}` to set a new one, which starts the wrong guesses again, and `DELETE` to remove it, for administrators. `GET /admin/api/account/moonfin/pin` answers the caller's; `PUT` with `{"pin", "currentPin"}` sets it and `DELETE` with `{"currentPin"}` removes it, the current one required when they have one. A PIN that is not four digits is `400 invalid_moonfin_pin`, a wrong current one `403 wrong_moonfin_pin`, counted as on the companion's routes, and a guess while the next one waits `429 moonfin_pin_wait` with `Retry-After`.
- `GET /admin/api/moonfin/defaults` answers the defaults by profile, `profiles`, and the users with synced settings, `users`, each with `id`, `name` and `sync`. `PUT /admin/api/moonfin/defaults/{profile}` replaces one profile's defaults with a JSON object of 256 KB at most (`400 invalid_moonfin_defaults` otherwise), and `POST /admin/api/moonfin/defaults/{profile}/copy` with `{"userId", "profile"}` takes them from that user's profile (`404 moonfin_settings_not_found` when it holds none). Both leave out a user's own API keys and hidden titles, and answer as the `GET` does.
- `POST /admin/api/moonfin/apply` with `{"reset"}` writes the defaults into every synced user's settings, merged or replacing them, and answers `{"users"}`, how many.
- `GET /admin/api/moonfin/messages` answers `{"messages": [...]}`, every message in order, each with `id`, `title`, `body`, `color`, `delivery`, `audience` (`all`, `users` or `admins`), `users` (identifiers, for `users`), `start` and `end` (RFC 3339, empty for no bound), `linkLabel`, `linkUrl`, `createdAt`, `updatedAt`, and `state`, `scheduled`, `shown` or `ended` at the time. `POST` with those fields adds one first (201), `PATCH /admin/api/moonfin/messages/{id}` changes one in its place, and `DELETE` deletes it (204). A title or a body is needed, within 120 and 2,000 characters, `users` needs one user at least, `end` comes after `start`, and a link button has a label of 60 characters at most and an `http` or `https` address: `400 invalid_moonfin_message` otherwise. A 51st message answers `409 too_many_moonfin_messages`. `PUT /admin/api/moonfin/messages/order` with `{"ids"}` puts them in that order, the others after, and answers as the `GET` does. These routes are for administrators.

## Browser script

Polyfin serves the browser script itself, and the script calls the Jellyfin API as an app does (see [Browser script](browser-script.md)).

### Browser script route

- `GET /companion/polyfin-companion.user.js`, at the root only, without signing in, answers the script as `text/javascript`. `HEAD` answers its headers alone.
- The script starts with a metadata block, written for each request:

| Key | Value |
|---|---|
| `@name` | `Polyfin Companion` |
| `@namespace` | `polyfin-` and the server's identifier, as `/System/Info/Public` gives it |
| `@version` | Polyfin's version, without a leading `v` or build metadata. A build of no release, such as `dev`, gives `0.0.0-dev.` and the UTC time the server started, `YYYYMMDDHHMMSS`. |
| `@description`, `@description:fr` | What the script does, in English and French |
| `@match` | `https://www.imdb.com/*`, `https://www.themoviedb.org/movie/*` and `/tv/*`, `https://app.trakt.tv/*`, `https://letterboxd.com/film/*`, `https://thetvdb.com/series/*` and `/movies/*`: IMDb and Trakt whole, as they open a title from any of their pages without loading a page |
| `@connect` | The host of the address below |
| `@grant` | `GM.xmlHttpRequest`, `GM_xmlhttpRequest`, `GM.getValue`, `GM.setValue` and `GM.deleteValue` |
| `@inject-into`, `@sandbox` | `content` and `DOM`: the script runs apart from the page's own scripts. Where the manager's `GM_info` tells it runs in the page's world (Tampermonkey's `sandboxMode` other than `dom`, `raw` as its default settings give, Violentmonkey's `injectInto` `page`, or a manager the script does not know), the script reads neither its sign-in nor the server's values below, and sends no request. |
| `@noframes`, `@run-at` | The top page only, once it is loaded (`document-idle`) |
| `@icon` | `/admin/polyfin.png` at the address below |
| `@updateURL`, `@downloadURL` | This route, at the address below. Left out for Safari when the address is `http`: a `User-Agent` with `Safari/` and none of `Chrome/`, `Chromium/`, `CriOS/`, `FxiOS/`, `EdgiOS/`, `Edg/` or `OPR/`. The Userscripts app fetches an `http` update address over `https`, and stops its whole update check when that fails. |

- **The address** is the **Public address** of **Settings › Notifications** when set, else the request's: `https` on a TLS connection, or when a known proxy sends `X-Forwarded-Proto: https`, and the `Host` header's host and port. An address the block cannot hold as it is, anything but `http` or `https` with a plain host, a port and a plain path, is answered `400`.
- After the block comes one statement, `const polyfinServer = {"address", "id", "version"};`, its values as JSON, then the built script. The semicolon ends the statement: the built script starts with `(`.
- The answer has `Cache-Control: no-cache` and an `ETag`, so that managers see a newer version at once. `If-None-Match` answers `304`. For an `http` address it also has `Vary: User-Agent`, as Safari's answer differs.
- The built file is not served elsewhere: `/admin/companion/` answers `404`.

### Browser script requests

- Every request goes through the userscript manager, so no CORS applies, with `anonymous` set: Tampermonkey and Violentmonkey then send no cookie of the browser's. The Userscripts app has no such option and leaves cookies to Safari; Polyfin's sign-in cookie, kept for `/admin`, is never among them. The `Authorization` header names `Polyfin Companion` as the client, the browser as the device, a random identifier the script keeps as the device's, and the script's version.
- Sign-in is Quick Connect's: `GET /QuickConnect/Enabled`, `POST /QuickConnect/Initiate`, `GET /QuickConnect/Connect?secret=` every 3 seconds, then `POST /Users/AuthenticateWithQuickConnect`. The code itself is never sent. The approval link is `/admin/me/quick-connect?code=`, which shows the request and approves nothing until the code is typed. `POST /Sessions/Logout` signs out.
- A title is looked up, while signed in, with `GET /Users/{userId}/Items` and `AnyProviderIdEquals`, its kind in `IncludeItemTypes`: for the first title of a page load, then, when the site changes the page without loading one, only after the user's own press or key, or the browser's back and forward; otherwise when the menu opens. `"TraktLookup": false` in the answer tells a server without a Trakt app; the script then says it cannot identify Trakt pages.
- The menu's actions call `/UserFavoriteItems/{itemId}`, `/Polyfin/UserItems/Watchlist` and `/Polyfin/UserItems/{itemId}/Watchlist`, `/Playlists`, `/Polyfin/Items/{itemId}/Prepare`, `/Sessions?ControllableByUserId=` and `/Sessions/{sessionId}/Playing`. A series plays its `/Shows/NextUp` episode, else its first.
- A `401` ends the script's sign-in.

## Server administration from Jellyfin apps

The web player's dashboard and other Jellyfin apps reach the server's administration through Jellyfin's routes. Polyfin answers them for what it has, and as an empty Jellyfin server for the rest.

### Device list in the Jellyfin API

- Devices are at `/Devices`.

### Server configuration in the Jellyfin API

- Configuration: `/System/Configuration`.
- Libraries: `/Library/MediaFolders`.
- Storage: `/System/Info/Storage` lists the cache folder, the conversion folder's segments as the transcoding folder, and, while recording is on, the recordings folder.
- The authentication providers are available too.

### Server logs in the Jellyfin API

- Server log: `/System/Logs`.
- Uploaded app logs: `/ClientLog/Document`, 1 MB at most. It answers 200 with a `FileName`, as Jellyfin does, and keeps no file: the server log tells the name, the user, the device and the size. A user's apps upload 3 logs a minute and 20 an hour; past them it answers `429 Too Many Requests` with `Retry-After` in seconds.

### Scheduled tasks in the Jellyfin API

- Tasks are at `/ScheduledTasks`, every one listed, none hidden, each with its `Triggers`. A task's last run is kept across restarts.
- `POST /ScheduledTasks/{id}/Triggers` takes the task's whole list of triggers, as Jellyfin does, and answers 204. Types are `DailyTrigger`, `WeeklyTrigger` (`DayOfWeek` as a name, such as `Monday`, or 0 to 6 from Sunday), `IntervalTrigger` and `StartupTrigger`. `MaxRuntimeTicks` sets a time limit, from 1 minute to 7 days: only this endpoint takes one.
- A wrong list answers 400 before anything is saved: more than 8 triggers, a type the task does not take, a time of day not in whole minutes, an interval under the task's shortest or over 28 days, or no trigger for `RecordEndedAccounts` or `RecordExpiredShareLinks` (see [Triggers](administration.md#triggers) for each task's limits).
- A locked task answers 204 to its unchanged list, and 400 to any other.
- A trigger that comes while its task runs is skipped. An interval counts from the task's last start, kept across restarts.

### Scheduled tasks in the admin API

- `GET /admin/api/tasks` lists the tasks with `id`, `key`, `name`, `description`, `category`, `state`, `last` and `next`, and:
  - `triggers`: the current triggers, each `{"type": "daily" | "weekly" | "interval" | "startup"}` with `time` (minutes from midnight, daily and weekly), `day` (0 to 6 from Sunday, weekly), `interval` (minutes) and `maxRuntime` (minutes) as they apply;
  - `defaultTriggers`: the task's defaults;
  - `custom`: true once an administrator changed them;
  - `limits`: `locked` (empty, or `settings`, `recordings`, `notifications` or `byHand`, why the triggers cannot change), `types`, `minInterval` and `maxInterval` (minutes, 40320 at most), `maxTriggers` (8) and `keepOne` (true when the task needs a trigger);
  - `effect`: what a run cannot take back, which the admin app asks about before **Run now**: `sends` (the three summaries, Look for versions of watchlist titles), `forgets` (Forget the version lists, Empty the cache of files being read), or empty.
- `PUT /admin/api/tasks/{id}/triggers` with `{"triggers": [...]}` replaces them, and answers the task. It answers 400 with `task_locked` or `invalid_triggers`, and 404 with `not_found`. A `maxRuntime` the admin app does not show is kept as sent.
- `DELETE /admin/api/tasks/{id}/triggers` gives the task its defaults again, and answers the task.

### Backups for apps

- Administrators only, as in Jellyfin. While backups are off, `/Backup` lists nothing, `/Backup/Create` answers 403, and `/Backup/Restore` answers 404.
- `GET /Backup` lists the backups of the folder, newest first, as `BackupManifestDto`: `DateCreated` (when the backup was made), `Path` (the file name, such as `polyfin-20261005-040000.dump`; Jellyfin gives the archive's full path), `ServerVersion` (the Jellyfin version of `/System/Info`), `BackupEngineVersion` (`1.0.0`, Polyfin's format), and `Options` with only `Database` true. The backups made before a restore are listed too.
- `POST /Backup/Create` runs **Back up the database** at once, sends the backup to the destinations, and answers its manifest. The options of the body are ignored.
- `GET /Backup/Manifest?path=` answers the manifest of the backup of the folder named `path`, and 404 for any other path.
- `POST /Backup/Restore` with `ArchiveFileName`, a file name `/Backup` lists, restores it as the admin app does, and answers 204: Polyfin backs the current database up, stops, restores it and starts again, answering 503 meanwhile. It answers 404 for a backup the folder does not have, and 400 for a file that is not a backup of Polyfin's database, a backup of a newer Polyfin, a server without `pg_restore`, a restore already under way, and a backup holding stored keys the current `POLYFIN_SECRET_KEY` cannot decrypt, as apps cannot show that warning: the admin app restores those.
- An encrypted backup (`.dump.enc`, see [Encrypting the backups](backups.md#encrypting-the-backups)) is listed by `/Backup` like the others, but `POST /Backup/Restore` refuses it with 400 and the text `This backup is encrypted: restore it from Polyfin's admin app, which asks for its passphrase.`, as apps cannot ask for one. Jellyfin answers only 204 or 404 there ([BackupController.cs](https://github.com/jellyfin/jellyfin/blob/07866611e9d8/Jellyfin.Api/Controllers/BackupController.cs#L57-L70)): its backups have no passphrase.

### Plugins, packages and the startup wizard for apps

- Answers go to administrators only where Jellyfin requires one.
- `/Plugins`, `/Packages`, `/Repositories`, `/Environment/Drives`, `/Environment/DirectoryContents` and `/Library/PhysicalPaths` list nothing.
- `/Libraries/AvailableOptions` lists no provider (Jellyfin also lists its own, its NFO reader and saver among them).
- `/System/Configuration/MetadataOptions/Default` and `/LiveTv/ListingProviders/Default` are Jellyfin's defaults.
- `/Startup/Configuration` and `/Startup/User` show the server name, language and earliest administrator; setup is always complete.
- Writes are refused as Jellyfin refuses them for what does not exist (an unknown plugin or package, path, or listing provider).
- Writes Jellyfin would perform answer 403: saving plugin repositories, and the wizard's configuration, remote access and first user. Change server settings through `/System/Configuration` instead.
- `/Environment/ValidatePath` answers 404 for every path.

## Web player themes and branding

The web player loads its theme, custom CSS and custom JavaScript through Jellyfin's branding routes and Polyfin's own script.

### Web player theme loading for apps

- The page describes the themes in its head, before Polyfin's script, as JSON in `<script type="application/json" id="polyfinWebThemes">`: `Cookie`, the name of the cookie the script names the theme it shows in, `polyfinWebTheme_<server ID>`; `Theme`, the server's theme; and `Themes`, the `Css` and `Js` addresses of each theme that has some, relative to the page.
- The script writes the theme's `<link rel="stylesheet" id="polyfinWebThemeCss">` and its `<script defer>` while the page is parsed, and takes its stylesheet away once jellyfin-web shows the same, loaded. A theme changed at once has its stylesheet at the end of `<body>`. The script keeps what it knows in the browser's storage under `polyfinWebTheme`, and drops what jellyfin-web kept in IndexedDB when the stylesheet differs from the last load's.
- jellyfin-web's SDK asks for the branding with `fetch` and `credentials: 'omit'`, without the browser's cookies: the script sends the page's cookies with jellyfin-web's requests to `/Branding/Configuration` and `/Branding/Css`, and with no other, so that the branding gives the CSS of the theme the page shows.
- `GET /Polyfin/WebTheme`, with the user's token, answers `{"Theme": "none", "UserTheme": "none"}`: the theme the web player shows the user, and their own, empty while they keep the server's. An API key gets the server's. Once the user has reset their preferences, it adds `PreferencesReset`, the time of their last reset, such as `"2026-11-22T10:00:00.123456Z"`.
- When `PreferencesReset` differs from the one the browser applied for the user, kept under `polyfinPreferencesReset`, the script removes what jellyfin-web keeps in the browser's storage for the user (the names starting with their ID and `-`, such as `<id>-appTheme` and `<id>-customCss`), LumaaGlaass's copy of its settings (`lumaaglaass-settings:<server ID>:<user ID>`) and what jellyfin-web kept in IndexedDB. It loads the page again when it removed something.

### Branding CSS for apps

- Served at `/Branding/Css` and `/Branding/Css.css` (`text/css`, empty when there is none), and in `CustomCss` of `/Branding/Configuration`: with the cookie `polyfinWebTheme_<server ID>`, the CSS of the theme it names, `lumaaglaass`, `none` or `custom`; else, with a user's token, the CSS of their theme; with an API key, the server's; otherwise none.
- With the cookie, `/Branding/Configuration` gives the **Custom CSS** as the web player's page loads it, `@import url('custom.css?v=<hash>');`, relative to the web player's address; `/Branding/Css` gives it as written.
- `/web/custom.css` serves **Custom CSS**, while it is set, as `text/css`, cached for a year at the address with the hash of its content, and revalidated at any other.

### Branding configuration for apps

- Set with `POST /System/Configuration/branding`; read with `GET /System/Configuration/branding`.

### Custom JavaScript for apps

- The tag is `<script src="custom.js?v=<hash>" defer></script>` for the Custom theme, and `<script src="polyfin/themes/lumaaglaass/<version>/loader.js" defer></script>` for LumaaGlaass, whose loader is the text the **Custom JavaScript** field shows for it.
- `/web/custom.js` is served as `application/javascript`, while **Custom JavaScript** is set, whatever the server's theme. It is cached for a year at the address with the hash of its content, which changes with it, and revalidated at any other address.
- Without a script, there is no tag; without **Custom JavaScript**, no `/web/custom.js`.

### Theme copy for apps

- `GET /admin/api/settings/theme-copy` answers the copy, `copy`, null for none, with its `savedAt`, `size` in bytes, `files` (each with its `address`, the `text` that named it in the texts, its `name`, `kind` and `size`) and `unsaved` (each with its `address`, `reason` and a `detail` for some); `missing`, the names of its files not in its folder; `outside`, the addresses the texts load from elsewhere; and `limits`.
- `POST` keeps a copy, or makes it again, and `DELETE` removes it, both answering the same.
- Refusals: `409 theme_copy_running` while another copy is being made; `400 theme_copy_nothing` when the texts load nothing from elsewhere; `422 theme_copy_failed`, with `unsaved`, when no file could be saved; `409 custom_texts_changed` when the texts changed while the files were downloaded; `404 not_found` to remove no copy.
- The reasons are `private_address`, `not_http`, `unavailable` (with the HTTP status), `timeout`, `wrong_type` (with the type sent), `too_large`, `total_too_large`, `too_many_files`, `too_deep` and `built_at_run_time`.

## Admin app settings and health

The admin app reads and saves the settings at `/admin/api/settings`, and the health page at `/admin/api/health`. A refused setting answers 400 with an error code.

### Playback bandwidth in the admin API

- Each playback of `GET /admin/api/sessions` has `device`, with its `name`, `app`, `appVersion`, `address`, the client address the device or the guest playing through a share link last reached Polyfin from, as [Known proxies](reverse-proxy.md#known-proxies) resolve it, and `local`, true when that address is on the local network (loopback, private or link-local) and is not a reverse proxy missing from Known proxies; `bandwidth`, with `sent` and `received` in bytes per second, and `redirected`; and `origin`, or null when not known, with:
  - `kind` (`addon`, `torrent`, `localFolder`, `networkShare` or `iptv`) and `name`;
  - for a torrent, `peers`;
  - `host`, the host name the version is read from, with no port, path, query or credentials: an addon's link, an IPTV stream or a network share's server. While Polyfin relays the play, it is the host the source cache reads from, where a link that redirects sent it; while `redirected`, the host of the version's link. It is empty for a torrent, a local folder and an S3 bucket;
  - for a torrent, `route`, how its connections go out (`interface`, `proxy` or `wireguard`, empty when none is set), and `routeName`, the network interface's name, the SOCKS5 proxy's address or the WireGuard server's, as Health names them.
- `GET /admin/api/sessions` answers an administrator every playback, and a member only their own, without the guests playing through their share links. A member is told no address: `device.address` and `origin.host`, `route` and `routeName` are empty, and `device.local` false. Stopping a playback and sending it a message stay the administrators'.
- `GET /admin/api/bandwidth`, for administrators, answers the server's totals: `sent` and `received`, in bytes per second, and `redirected`, the playbacks whose app reads the source itself, which neither counts.
- `GET /admin/api/bandwidth/history?range=15m|1h|6h|24h`, for administrators, answers what every playback moved over the range, `1h` when none is given: `step`, in seconds (10 for `15m` and `1h`, 60 for `6h`, 240 for `24h`), `end`, when the last step ended (the step under way is left out), and `sent` and `received`, the bytes of each step, the oldest first, at most 360 of them. A step Polyfin did not record, before it started or while it was asleep, is null. Polyfin keeps this history in memory, the last hour in steps of 10 seconds and the last day in steps of a minute, and loses it when it stops. Another range answers `400 invalid_range`.

### Health problems in the admin API

`GET /admin/api/health/problems` lists:

- an addon whose requests failed as `addon`, with `name`, `owner` for a user's own, `failure`, `until` while the background requests to its server pause for its timeouts, and `copies`, the other copies of its address whose requests it shares, left out when none (see [Addon failing](health.md#addon-failing));
- a data folder in the system's temporary folder as `data_folder_temporary`, with `path`, the folder, and `moveTo`, the default folder its files are to be moved to;
- a data folder that another account of the system can change as `data_folder_shared`, with `path`, `failure` (`owner` or `mode`) and `command`, the command that mends it;
- a picture subtitle language as `subtitle_ocr_language`, with `name`, `file`, `download` true when it can be downloaded, and `error`;
- a return to the previous version of Polyfin Desktop as `desktop_rolled_back`, with `name`, the version that did not start, `previous` and `error`;
- a collation version of the database that changed as `collation_version`, with `name`, the database, `previous`, the version PostgreSQL recorded, `version`, the one the system provides now, and `kind`, the locale provider (`libc`, `icu` or `builtin`);
- an unwritable folder as `folder_unwritable`, with `folder` (`conversion`, `reading` or `cache`), `path` and `error`;
- a folder left as it is as `folder_occupied`, with `folder` (`conversion`, `reading` or `cache`), `path`, and `name`, what it holds that Polyfin did not make (`segments`, `torrents`, `guides` or `ocr`);
- titles of an Xtream account the metadata addons failed to describe more than once in a row, while the source describes its titles, as `iptv_descriptions`, with `name`, `owner` for a user's own, and `titles`, how many (see [IPTV titles not described](health.md#iptv-titles-not-described));
- torrent streams that cannot play as `torrent_route`, with `failure` and `name`, and `grace`, the seconds the torrents playing go on for, while they ride the outage out;
- a torrent that stopped while it played as `torrent_stopped`, with `at`, `failure` (`proxy_unreachable`, `proxy_refused`, `interface_missing`, `interface_down`, `interface_no_address`, `wireguard_endpoint`, `wireguard_down`, `wireguard_handshake`, or `route` for another failure) and `name`, the interface, proxy or WireGuard server;
- a host answering an error file instead of the videos as `host_error_file`, with `host`, its name only, and `at`, when it started. `GET /admin/api/titles/{id}/versions` gives it on each stream from that host as `hostErrorFile`, with `host` and `since`, `null` for none.

Also:

- `GET /admin/api/health` gives the end of the wait an addon's server asked for its catalog pages as the addon's `catalogsWaitUntil`, `null` when none runs, on each addon of that server, its `failure` its own; `failuresInRow`, the failures in a row its last request ends, and `byHand`, whether that request was a check by hand; and lists the torrent outages in `torrents.outages`, oldest first, each with `at` and `seconds`.
- `POST /admin/api/health/addons/check-all`, for administrators, starts a Check all, unless one runs, and answers it; `GET /admin/api/health/addons/check-all` answers the last one, or the one under way. A Check all has `running`, `startedAt`, `finishedAt` (`null` while it runs), `total`, the addresses it checks, `checked`, those checked so far, and `addons`, each enabled Stremio and Eclipse addon with `id` and `state` (`queued`, `checking`, `checked` or `skipped`). One skipped has `reason`: `checked_lately` (checked by hand or by Check all less than a minute ago), `server_waits`, with `until` (its server asked to wait), or `out_of_time` (Check all starts no check after two minutes).
- `GET /admin/api/health` gives, for each addon, `hour` and `day`, its requests of the last hour and of the last 24 hours, each origin once with `origin` (`apps` for those users wait for, then `preload`, `watchlists`, `catalogs`, `ratings`, `refresh`, `imports`, `descriptions` and `other` for background work), `requests` and `failures`; `notices`, the latest first, each with `text` (links and keys hidden; the latest of the texts alike but for their digits, which make one notice), `rateLimited`, `answers`, `background`, `firstAt` and `lastAt`; and `backgroundPause`, with `until` and `reason` (`rate_limited` or `timeout`), `null` when the background requests to its server do not pause.
- `GET /admin/api/health/goroutines`, for administrators only, answers the goroutines file of **Download the goroutines**.
- `POST /admin/api/health/languages/{language}/download`, for administrators, with the language's Tesseract code such as `fin`, answers 204 once the file is kept; 404 `tessdata_unknown_language` for a language Polyfin has no file for; 409 `tessdata_no_folder` without `POLYFIN_TESSDATA_DIR`; 500 `tessdata_folder` for a folder that cannot be written and 502 `tessdata_download` for a download that failed, each with the cause in `detail`; and 502 `tessdata_checksum` for a file whose SHA-256 differs.
- `/admin/api/settings` holds the automatic download of Tesseract data as `subtitleOcrDownload`, and the folders as `conversionFolder`, `readingFolder` and `cacheFolder`, with `cacheFolderDefault`. A `PUT` with a folder Polyfin cannot write into answers 400 `invalid_conversion_folder`, `invalid_reading_folder` or `invalid_cache_folder`.

### Artwork and people health in the admin API

- `GET /admin/api/health` gives them as `artwork`, with `failed`, `kinds` (`not_found`, `rate_limited`, `timeout`, `server_error`, `other`), `hosts` (`host`, `failed`), `waiting` and `spared` (`host`, `until`);
- and `people`, with `keySaved`, `found`, `notFound`, `failing`, `waiting`, `limitedAt` (`null` for none) and `limitWait` (seconds, `0` for none).

### Image cache in the admin API

- `GET /admin/api/health` gives the cache as `images`: `files` and `used` (bytes) on disk, `limit`, `memoryImages` and `memoryBytes`.
- `POST /admin/api/health/images/clear`, for administrators, empties it and answers what it freed in the same shape.

### Source cache in the admin API

- `GET /admin/api/health` gives the cache as `cache`: `used`, `limit`, `sources` (files open), `kept` (files with parts kept), `hits` and `misses` (bytes read since the start that were read before or kept from before the start, and bytes read for the first time since they were fetched), `days` and `torrents`. `GET /admin/api/settings` gives `sourceCachePreset`, `sourceCacheDays`, `sourceCacheCreditDays`, each preset's values as `sourceCachePresetLimits`, and `readingFree`, the bytes free on the disk of the folder for files being read. A `PUT` that sets `cacheSizeGb`, `sourceCacheDays`, `sourceCacheCreditDays` or `preloadWholeFiles` to another value than its preset's, without a preset, makes it `custom`. When the cache is emptied on its own is the schedule of the task `EmptySourceCache` (see [Scheduled tasks in the admin API](#scheduled-tasks-in-the-admin-api)).

### Local network discovery in the admin API

- `GET /admin/api/health/problems` lists the warning of a port it cannot listen on as `discovery_port`, with `port`, and the warning of a container's address as `discovery_address`, with `address`, the address announced.
- `/admin/api/settings` holds the settings as `localDiscovery` and `localAddress`. A `PUT` whose address is not an `http` or `https` URL, or has a user, query or fragment, answers 400 `invalid_local_address`.
- For tests, `POLYFIN_DISCOVERY_PORT` changes the UDP port, which Jellyfin apps never use.

### HTTPS settings in the admin API

- `/admin/api/settings` holds the settings as `httpsMode` (`off`, `files` or `letsencrypt`), `httpsPort`, `httpsRedirect`, `httpsCertificate`, `httpsPrivateKey`, `acmeHosts`, `acmeEmail`, `acmeTerms` and `acmeChallenge` (`http-01` or `tls-alpn-01`).
- A `PUT` with files that cannot be served answers 400 `https_certificate_missing`, `https_private_key_missing`, `https_certificate_unreadable`, `https_private_key_unreadable` or `https_files_mismatch`. Let's Encrypt without a host name answers `invalid_acme_hosts`, and without the terms agreed to `acme_terms_required`.
- `GET /admin/api/health/problems` lists `https_port`, with `port`, `https_files`, with `failure` (`missing`, `unreadable` or `mismatch`) and `file`, `https_renewal`, with `error`, and `https_expiry`, with `expires`.

### Identity provider settings in the admin API

- `/admin/api/settings` holds `providerIssuer`, `providerAllowHttp`, `providerName`, `providerClientId`, `providerClientSecretSet` (the secret itself is only sent, never answered, empty to remove it), `providerUserClaim`, `providerCreateAccounts`, `providerAdminClaim`, `providerAdminValue`, and `providerRedirectUri`, read-only, empty without a public address.
- Settings refused answer 400 `invalid_provider`, an `http://` issuer off Polyfin's machine among them while `providerAllowHttp` is off.

### Metrics settings in the admin API

- `/admin/api/settings` holds the setting as `metrics`, and `metricsTokenSet` tells whether the token was made; no answer holds the token.
- `POST /admin/api/settings/secrets/metricsToken/reveal` answers it, and `POST /admin/api/settings/metrics-token` makes a new one and answers the settings.

### Known proxies in the admin API

- In `/admin/api/settings`, `knownProxies` lists the addresses and networks first, then the names. A `PUT` with an entry that is no address, network or host name, or with more than 64 entries, answers 400 `invalid_known_proxies`.
- `GET /admin/api/health` lists the names under `proxyNames`, each with its `addresses`, sorted, and `resolvedAt`.
- `GET /admin/api/health/problems` warns of a name that resolves to nothing as `proxy_name_unresolved`, with `name`.

### Statistics and history routes

The admin API serves the statistics, the history and the CSV, everyone's to administrators and one's own to every user:

| Everyone's (administrators) | One's own |
|---|---|
| `GET /admin/api/statistics` | `GET /admin/api/account/statistics` |
| `GET /admin/api/history` | `GET /admin/api/account/history` |
| `GET /admin/api/history/export` | `GET /admin/api/account/history/export` |

- Every route takes `period`: `7d`, `30d` (the default), `year` or `all`. The administrators' routes also take `user`, a user's ID, to keep that user's playbacks; the own routes ignore it.
- The statistics take `timeZone`, an IANA name such as `Europe/Paris`, UTC by default, which days, months and hours of the week are counted in. They answer `period`, `since` (null for all), `unit` (`day` or `month`), `plays`, `played`, `sent` (the bytes sent to the apps), `received` (the bytes the whole server read from sources on the days of the period, reads the source cache answered left out; null for one user's statistics), and:
  - `users`: `id`, `name`, `plays`, `played`;
  - `buckets`: each day or month with playbacks, `start` as `YYYY-MM-DD`, `played`, and `users` (`id`, `played`);
  - `movies`, `series`, `channels`: `id`, the latest `name`, `plays`, `users` (how many played it), `played`, and, in everyone's statistics only, `byUser`: who played it, the one who played longest first, each with `id`, `name`, `shared`, `plays` and `played`. The guests of share links come as one line, `shared` true with an empty `id` and `name`;
  - `apps` (`name`, `shared`), `devices` (`name`, `app`, `shared`) and `methods` (`method`: `direct_play`, `direct_stream`, `video_conversion` for a conversion of the video, the audio too or not, `audio_conversion` for a conversion of the audio alone, `conversion` for the conversions kept before Polyfin told them apart, or empty when no report told), each with `plays` and `played`. `shared` is true for the app and device of guests' playbacks through share links, which the admin app names "Shared link" and "Web browser" in its language;
  - `hours`: 168 numbers, the seconds watched in each hour of the week from Monday 0:00;
  - `historyEnabled` and `historyDays`, the settings.

  Times are in seconds, pauses left out.
- The history takes `limit` (1 to 100, 20 by default) and `start`, and answers `items`, the latest first, and `total`. Each item has `id`, `user` (`id`, `name`), `item` (`id`, `kind`: `movie`, `episode`, `channel`, `recording` or `replay`, `name`, and `seriesName`, `season`, `episode`, `channelName`, null when they do not apply), `app`, `device`, `startedAt`, `endedAt`, `played`, `position`, `method`, `converted` (for a conversion, `video` and `audio`, whether each was converted; null otherwise, and for the conversions kept before Polyfin told them apart), `shared`, `sent`, the bytes sent to the app, 0 when none were counted, and `linked`, true when the item's page opens in the web player for the reader: the web player is served and the reader still reaches the item.
- The export answers `text/csv` with a header line: `started_at`, `ended_at` (RFC 3339, UTC), `user`, `kind`, `title`, `series`, `season`, `episode`, `channel`, `app`, `device`, `played_seconds`, `position_seconds`, `method`, `shared`, `sent_bytes` (empty when none were counted), `video_converted` and `audio_converted` (`true` or `false` for a conversion, empty otherwise and for the conversions kept before Polyfin told them apart). A name that a spreadsheet would read as a formula starts with an apostrophe.
- Errors: `invalid_period`, `invalid_user`, `invalid_time_zone`, `invalid_limit` (400). A member asking for everyone's gets 403.
- `GET /admin/api/settings` answers `playbackHistory` and `playbackHistoryDays`, which `PUT` takes; a number of days out of bounds is `invalid_playback_history_days`.

### DLNA routes in the admin API

- Settings: `/admin/api/settings` holds `dlna`, `dlnaName`, `dlnaNewDevicesUser` (a user's ID, or `null` for no one) and `dlnaMarkPlayed`; a `PUT` naming a user that does not exist answers 400 `invalid_dlna_user`, a name longer than 256 bytes 400 `invalid_dlna_name`.
- `GET /admin/api/dlna/devices` lists the devices, the latest seen first: `id`, `name`, `manufacturer`, `model`, `address`, `userAgent`, `clientInfo`, `userId` (or `null`), `userName`, `blocked`, `profile` (empty, `builtin:` and a built-in profile's name, or an added profile's ID), `matchedProfile` (the name of the profile it gets now), `firstSeen` and `lastSeen`.
- `PATCH /admin/api/dlna/devices/{id}` changes `userId`, `blocked` and `profile`, each kept when left out, and answers the device; `DELETE` forgets it.
- `GET /admin/api/dlna/profiles` lists the profiles, built-in ones first: `id`, `name`, `builtin`, and `createdAt` for added ones. `GET /admin/api/dlna/profiles/{id}` answers a profile's XML. `POST /admin/api/dlna/profiles`, with the XML as its body, adds one (201), and `PUT /admin/api/dlna/profiles/{id}` replaces it; XML that is not a profile answers 400 `invalid_dlna_profile`, with why in `message`. `DELETE` removes it, and the devices forced to it get theirs chosen again.
- `GET /admin/api/health/problems` lists the warning of a port Polyfin cannot listen on as `dlna_port`, with `port`.
- For tests, `POLYFIN_DLNA_PORT` changes the UDP port, which devices never use.

### Channels of your titles in the admin API

- The admin app's routes, for administrators: `GET` and `POST /admin/api/live-tv/channels`, `GET`, `PUT` and `DELETE /admin/api/live-tv/channels/{id}`, `GET /admin/api/live-tv/channels/choices` for the collections and smart lists, and `GET /admin/api/live-tv/channels/titles?q=` for movies and series.
- A `PUT` that changes the sources, the blocks or the shuffle, or sets `rebuild`, reads the titles again and starts the schedule again today.

## Addons in the admin API

Administrators add addons to the server's scope, and users to their own, under `/admin/api/scopes/{scope}`. These notes cover the answers about addons and libraries.

### Addons added to a scope for apps

- The answer to `POST /admin/api/scopes/{scope}/addons` tells `enabledLibraries`, how many of the addon's catalogs became libraries, and `libraryLimit`, 20 when some of its catalogs did not become libraries because the scope had that many libraries already that add a home row, absent otherwise. TV catalogs are not counted and always become libraries. An Eclipse addon's `music.rows` counts its catalog rows: with none, "My music" is its library (see [My music](music.md#my-music)).
- A catalog of `GET /admin/api/scopes/{scope}/libraries` has `new`: true for a TV catalog that is not a library, which its addon added after it was installed (see [Catalogs added later](addons.md#catalogs-added-later)). `PUT` takes `shownNew`, the catalogs the saving page showed as new (`addonId`, `catalogType`, `catalogId`), and sets `new` to false for those only.
- An addon's JSON, from `GET /admin/api/scopes/{scope}/addons` and every answer about an addon or an IPTV source, has `network`: `local` or `public`, where Polyfin found the source when it last read it, empty while that is not told; a local folder is `local` (see [What an addon may reach](addons.md#what-an-addon-may-reach)).

### Used by in the admin API

- An addon's JSON, from `GET /admin/api/scopes/{scope}/addons` and every answer about an addon, has `usedBy`: `mode`, `everyone` or `listed`, with `groups` and `users`, the identifiers listed, empty for everyone and for a user's own addon. `PATCH /admin/api/scopes/shared/addons/{id}` takes `usedBy`; `POST /admin/api/scopes/shared/addons`, `POST /admin/api/scopes/shared/iptv` and `POST /admin/api/scopes/shared/folders` take it too, everyone when left out. Lists given with `everyone` are not kept. 400 `invalid_used_by` answers an unknown mode or identifier, a group or a user that does not exist, and any `usedBy` for a user's own addon (`scopes/me`). Only administrators reach the server's scope.
- `PUT /admin/api/groups/{id}/sources/{source}` lists the group in the server source's `usedBy`, and `DELETE` on the same path takes it off; the rest of the list stays, so changes made at once all count. Both answer the source, the same again when nothing changed, and only a change goes to the activity log. 409 `used_by_everyone` answers a source used by everyone, left unchanged; 404 `not_found` a group, or a server source, that does not exist. Only administrators may call them.

### Removing an addon in the admin API

- `GET /admin/api/scopes/{scope}/addons/{id}/removal` tells what removing the source loses, with the same rights as its `DELETE`: `homeRows`, the home rows on its catalogs and collections; `libraries`, its enabled libraries; `hiddenLibraries`, the users who have one of its libraries hidden; `recordings`, the timers and series recordings on its channels. 404 `not_found` answers a source that does not exist. What removal deletes is on [Removing a source](addons.md#removing-a-source).

### Library description refresh for apps

- `GET /admin/api/scopes/shared/libraries` tells, for each library, `refreshable` and `refresh`, the last refresh since the server started, null for none: `state` (`queued`, `running`, `done`, `stopped` or `failed`), `titles`, `done`, `notFound` (always `0`: a refresh counts a title no addon has as failed), `failed`, `startedAt` and `endedAt`. `refreshable` is true for an enabled movie or series library of an addon or a local folder, and for an enabled collection library of an addon. A collection library's `titles` counts its collections too. `done` counts the titles read again, and those read again since the refresh was asked, such as by an earlier library in the queue. `POST /admin/api/scopes/shared/libraries/refresh` with `addonId`, `catalogType` and `catalogId` starts it (`202`, with the refresh; `400` `library_not_refreshable` for a library that does not offer it), and `POST /admin/api/scopes/shared/libraries/refresh/stop` with the same body stops it (`204`; `404` when none is waiting or running). Both are for administrators. A refresh and the IPTV title descriptions below run side by side, their titles taking turns at one pace.

### IPTV title descriptions in the admin API

See [Describing titles in the background](iptv-movies-and-series.md#describing-titles-in-the-background).

- `GET /admin/api/scopes/{scope}/iptv/{id}/descriptions` tells how describing an IPTV source's titles stands, for an administrator and, on `scopes/me`, for a member's own source: `titles`, those whose list gives a TMDB or IMDb id, `described`, `notFound`, no addon serving them included, `failed`, `noId`, those whose list gives none, and `waiting`, those to describe now, a group of copies counting once; `pace`, the seconds between two titles that ask an addon, the others taking no turn; and `run`, the last description since the server started, null for none, with the fields of a library refresh's `refresh`. While a run waits or runs, the counts may be up to 5 seconds old. `404` `not_found` answers an identifier that is no IPTV source of the scope.
- `POST /admin/api/scopes/{scope}/iptv/{id}/descriptions` starts it, after the runs queued before it (`202`, with the run; one already waiting is left as it is, one running runs again once it ends, while titles are left). `400` `titles_not_described` answers a source that is not an enabled Xtream account, or does not describe its titles with the metadata addons; `404` `not_found` an unknown source.
- `POST /admin/api/scopes/{scope}/iptv/{id}/descriptions/stop` stops it, or takes it out of the queue (`204`; `404` when none is waiting or running).
- Both `POST` routes are for administrators: a member gets `403` `forbidden`, their own sources included.
- An IPTV source's `options`, in an addon's JSON and in `POST /admin/api/scopes/{scope}/iptv` and `PATCH /admin/api/scopes/{scope}/iptv/{id}`, has `describeAfterDownload`. It is for Xtream accounts only: `400` `invalid_options` answers it on for another kind. Only administrators turn it on: a member gets `403` `forbidden`.

## Local folder and share routes

A local folder or network share is a source of kind `local` in the admin API. These routes add, scan and match its files.

### Local folders in the admin API

The admin app's folder form names paths for the system Polyfin runs on, which it learns from `GET /admin/api/status`: its `system` is `container` in a container, else `linux`, `macos` or `windows`.

A local folder or network share is an addon of kind `local` in the admin API, listed with the other sources (`GET /admin/api/scopes/shared/addons`), its `folder` field describing its path or address, kind (`movies`, `shows`, `music` or `homevideos`), last scan, error, counts and links, `useArtwork`, whether its titles show the artwork beside its files (see [Artwork](naming-and-matching.md#artwork)), `readExtras`, whether its scans read the extras beside its titles, and `extras`, how many its last scan found (see [Extras and theme media](naming-and-matching.md#extras-and-theme-media)). `links` lists the units linked by hand, `[{"unit", "imdbId", "described"}]`, `described` false when no metadata addon of the server described the title as the folder's kind when the unit's files were last matched to it. `unlistedEpisodes` counts the episodes its files hold that their show's metadata addon does not list, as the shows were last described (see [Episodes the metadata addon does not list](episode-numbering.md#episodes-the-metadata-addon-does-not-list)), which `GET …/folders/{id}/unlisted` lists. `episodes` lists the episodes given by hand to the titles of shows' discs: `[{"path", "disc", "discPath", "number", "episode"}]`, `disc` the disc's kind as in the unmatched files (empty while an image is gone), `discPath` its folder or image, `number` the title's and `episode` such as `S01E05` or `S01E05-E06`. `matchedBy` counts its matched files by how they were matched: `{"name", "nfo", "search", "year", "numerals", "yearNumerals", "link"}`, `year`, `numerals` and `yearNumerals` those a looser rule matched (see [Looser matches](naming-and-matching.md#looser-matches)): a title of the year before or after, one named alike once numerals are read, or both. `searchFailed` counts the files left unmatched as their titles' searches failed (see [Failed searches](unmatched-files.md#failed-searches)), `searchFailure` tells the addon that failed most of them and why, `{"addon", "failure"}` (null when none did), and `searchRetryAt` when the folder is scanned again to search them again (null when it is not to be); `failure` is `unreachable`, `timeout`, `private_network`, `rate_limited`, `server_error`, `http_error` or `invalid_response`, or `failed` with an empty `addon` for a failure that is no addon's. `noSearch` counts the files left unmatched with `reason` `no_search`, as no addon of the server describes and searches titles of the folder's kind. `absoluteEpisodes` counts the files named by an absolute number that are versions of the catalog's episodes of their places (see [Absolute episode numbers](episode-numbering.md#absolute-episode-numbers)), and `unmappedEpisodes` the files their show's numbering could not place (see [How show files are numbered](episode-numbering.md#how-show-files-are-numbered)). `followLinks` tells whether a folder in the container follows the symbolic links leading out of it, and `skippedLinks` counts those its last scan skipped, `{"out", "fenced", "broken", "unreadable"}`: leading out of it while it follows none, into a folder some of its users do not use, nowhere or round in a loop, and to what Polyfin cannot read (see [Symbolic links](local-folders.md#symbolic-links)). For a music folder, `files` counts its tracks, `matched` those in an album, `unmatched` those left out, and `albums` and `artists` its albums and their artists; its unmatched files are the tracks left out, with `reason` `no_title` or `no_album`. For a share, `share` is `"smb"` or `"webdav"` (empty for a local folder), `user` its user, and `passwordSet` whether a password is stored; the password itself is never answered. `error` is `missing`, `unreadable`, `not_folder`, for a folder following its links `too_deep`, `too_many_folders` or `too_many_files`, or for a share `unreachable` or `refused`; empty after a scan that could read the folder. The administrator routes are listed under [Local folder routes](#local-folder-routes).

### Local folder routes

| Route | What it does |
|---|---|
| `POST /admin/api/scopes/shared/folders` | adds a folder: `{"name", "path", "kind"}`, `kind` being `movies`, `shows`, `music` or `homevideos`, and for a share `"user"` and `"password"`; `path` is a path in the container or a share's address; `"useArtwork": false` adds a movies or shows folder whose artwork its titles do not show, `"readExtras": false` one whose scans read no extras, `"followLinks": true` a folder in the container that follows the symbolic links leading out of it. An S3 bucket also takes `"endpoint"` and `"region"`, its `user` and `password` being its access key and secret key; an SFTP folder `"privateKey"` and `"passphrase"`; an rclone remote `"rcloneRemote"`; those three `"pollMinutes"`, from 0 to 1,440, their kind's default when left out |
| `POST /admin/api/scopes/shared/folders/rclone-remotes` | lists the remotes of an rclone instance, `{"address", "user", "password"}`, `address` such as `http://rclone:5572`; with `"folder"`, a folder's identifier, and no `password`, the one stored for that folder when `address` is that rclone folder's own instance, else none: `{"remotes": […], "error"}`, `error` `unreachable` or `refused` when rclone could not tell them |
| `PATCH /admin/api/scopes/shared/folders/{id}` | changes its `name`, `path`, `user`, `password`, `endpoint`, `region`, `privateKey`, `passphrase`, `rcloneRemote`, `pollMinutes`, `useArtwork`, `readExtras` (applied at the next scan), `followLinks` (applied at once to the files served, and scanned at once) or `kind`; `"acceptHostKey"`, the fingerprint the folder's `offeredHostKey` gave, accepts the host key an SFTP server offers in place of the one saved, and is refused with `offered_host_key_changed` (409), nothing accepted, when the server now offers another key or none; a new path or address forgets the files found; a `password`, `privateKey` or `passphrase` left out keeps the stored one, an empty one removes it, but a `path` on another server, port or kind of share, or an S3 `endpoint` on another server, removes those left out; a new `kind` (`movies`, `shows`, `music` or `homevideos`, else `invalid_folder_kind`) keeps the folder's identifier and its library's, stops its scan under way, forgets its files, links and discs' episodes, and scans it again |
| `POST /admin/api/scopes/shared/folders/{id}/scan` | starts a scan (202) |
| `GET /admin/api/scopes/shared/folders/{id}/unmatched` | `{"total", "files": [{"path", "unit", "title", "year", "size", "reason", "search", "disc", "discTitle"}]}`; `search` is, for `reason` `search_failed`, the addon that failed the search and why, `{"addon", "failure"}` as the folder's `searchFailure` gives them, and `null` for other files. `disc` is `"bluray"` for a Blu-ray disc's playlist or stream and `"dvd"` for a DVD, its `unit` the disc folder, or for a title other than a disc's main one the disc folder, `#` and its playlist's or title's number (`Box/DISC02#00002`), `"dvd_image"` or `"bluray_image"` for a disc image, its `unit` the image, or for a title other than its main one the image, `#` and its number (`Box.iso#00002`), and `null` for other files. A DVD's or an image's title other than its main one has as `path` its disc's file with `#` and its number (`Box/VIDEO_TS/VTS_02_1.VOB#2`, `Box.iso#2`), which links take as any path. A title of a show's disc has as `unit` its show's folder, as `reason` `disc_episode` while its show is matched, and `discTitle` `{"discPath", "number", "length", "episode", "suggested"}`: its disc's folder or image, its number, how long it plays in seconds (null when unknown), its episodes and those suggested, such as `S01E05` (null for none); `discTitle` is null for other files. A disc's titles follow one another, in the order of their numbers. A matched show's file whose name gives no episode has as `reason`, rather than `unreadable_name`, why: `no_season` (`E05` or `Episode 5` outside a season's folder), `air_date` or `no_episode_number`; `number` is the absolute number of an `absolute_number` file, null for other files |
| `GET /admin/api/scopes/shared/folders/{id}/looser` | lists the units a looser rule matched (see [Looser matches](naming-and-matching.md#looser-matches)), by unit, at most 1,000: `{"total", "units": [{"unit", "path", "files", "title", "year", "imdbId", "name", "titleYear", "rule"}]}`; `unit` is what an unlink names (a file, a show's folder, a disc's folder), `path` its first file and `files` how many it has, `title` and `year` what its name was read as (`year` null when it gives none), `imdbId`, `name` and `titleYear` the title it was matched to, and `rule` `year` (a title of the year before or after), `numerals` (named alike once numerals are read) or `year_numerals` (both) |
| `GET /admin/api/scopes/shared/folders/{id}/unlisted` | lists the shows whose files hold episodes their metadata addon does not list, as the shows were last described (see [Episodes the metadata addon does not list](episode-numbering.md#episodes-the-metadata-addon-does-not-list)), by name: `{"shows": [{"imdbId", "name", "unit", "described", "catalogFirst", "catalogLast", "seasons": [{"season", "files", "catalog"}]}]}`; `unit` is the first of its files' units, a show's folder or a file. `files` are, as ranges `[first, last]` of numbers that follow one another, the numbers its files hold in that season that the addon does not list, and `catalog` those the addon lists in the season, empty when it has no such season. `catalogFirst` and `catalogLast` are the addon's first and last episodes, `{"season", "episode"}`, specials left out unless it lists only specials, null when it lists none. `described` is false for a show last described by an older Polyfin, whose addon's numbers are not known until an app opens it again: `catalog` is then empty and `catalogFirst` and `catalogLast` null. Seasons whose files hold no such episode are left out. `numbering` and `group` tell how the show's files are numbered, as `/shows` gives them |
| `GET /admin/api/scopes/shared/folders/{id}/shows` | lists the shows a shows folder holds, by name (see [How show files are numbered](episode-numbering.md#how-show-files-are-numbered)): `{"shows": [{"imdbId", "name", "unit", "files", "numbering", "group", "mapped", "unmapped": [{"path", "season", "episode", "lastEpisode", "absolute", "listed": {"season", "episode"}, "reason"}]}]}`; `numbering` is `catalog`, `per_season`, `continuing`, `absolute` or `order`, `group` the TMDB episode group of `order`, empty otherwise, `files` how many files the show has and `mapped` how many of them the numbering mapped to the catalog's episodes. `unmapped` lists the files it could not place, by path: the season and episodes they tell, `absolute` the absolute number a name telling one alone gives (null otherwise), `listed` the episode of their own they are listed as, and `reason` why: `outside_season`, `beyond_catalog`, `not_in_order`, `not_listed`, `no_order` or `no_catalog` |
| `PUT /admin/api/scopes/shared/folders/{id}/shows/{imdbId}/numbering` | says how a show's files are numbered, `{"numbering", "group"}`, `numbering` as `/shows` gives it and `group` the TMDB episode group of `order`, one of those `/groups` lists, and places them at once, what users did with their episodes following them. Answers the folder; `invalid_numbering` (400) for another numbering or an `order` without a group, `unknown_episode_group` (400) for a group the series does not have, `no_tmdb_key` (409) without a TMDB key, `episode_groups_unreachable` (502) when TMDB could not tell the series' groups, 404 for a show the folder does not hold |
| `GET /admin/api/scopes/shared/folders/{id}/shows/{imdbId}/groups` | lists the series' TMDB episode groups a show's files may be numbered in: `{"groups": [{"id", "name", "type", "episodes", "seasons"}], "lookup"}`, as `GET /admin/api/titles/{id}/episode-order` gives them; `lookup` is `no_key` without a TMDB key, `unknown` for a series TMDB does not know or no metadata addon describes, `failed` when TMDB could not be asked, empty otherwise |
| `GET /admin/api/scopes/shared/folders/{id}/titles?query=…&year=…` | searches the metadata addons for titles of the folder's kind: `{"titles": [{"imdbId", "name", "year", "kind", "posterId"}]}`, at most 10, only titles with an IMDb identifier, those of `year` (optional) first; `kind` is `movie` or `show`, and `posterId` the item whose Primary image (`/Items/{posterId}/Images/Primary`) is the poster, null without one. When some addons fail, it answers the titles the others found; when none found any as addons failed, it answers 502, `addon_unreachable` when an addon could not be reached, `title_search_failed` otherwise |
| `PUT /admin/api/scopes/shared/folders/{id}/links` | links `{"path", "imdbId"}`; `path` is a file, a show's folder or a disc's folder |
| `DELETE /admin/api/scopes/shared/folders/{id}/links?path=…` | removes a link; for a unit a looser rule matched, without a link, removes that match for good: the unit is matched again by the exact rule only, through every scan. Answers the folder; 404 for a unit with neither |
| `PUT /admin/api/scopes/shared/folders/{id}/episodes` | gives titles of shows' discs their episodes, `{"episodes": [{"path", "episode"}]}`, at most 1,000: `path` a title's, as the unmatched files give it, `episode` as a file's name gives it (`S01E05`, `s1e5`, `S01E05-E06`, `S01E05E06`), an empty one removing those given. Answers the folder; `invalid_episode` (400) for an episode written otherwise, 404 for a path that is no title of a show's disc |

### Share addresses the admin API refuses

An address that is not `smb://host[:port]/share[/path]`, `http(s)://host/path`, `s3://bucket[/prefix]` (without a port), `sftp://host[:port][/path]` or `rclone://host[:port][/path]`, or that holds a user or password, is refused with `invalid_share_address`; a user longer than 256 characters or a password longer than 1,024 with `invalid_share_user`; an S3 bucket without an `http(s)://` endpoint, or with a region longer than 64 characters or holding spaces, with `invalid_share_endpoint`; a private key that cannot be read, or opened with its passphrase, with `invalid_share_key`; an rclone remote empty, longer than 128 characters or holding `:` or `/` with `invalid_rclone_remote`; `pollMinutes` out of 0 to 1,440 with `invalid_poll_minutes`. A folder's `folder` field gives `endpoint`, `region`, `rcloneRemote`, `privateKeySet` and `passphraseSet`, never the key nor the passphrase, `hostKey` and `offeredHostKey`, the SHA-256 fingerprints of the SFTP host key saved and of another one its server offers, and `pollMinutes`, null for the other folders; `error` may be `host_key_changed`. On **System › Health**, the problem of a folder (`code` `folder`) carries its error as `failure`, and `share` for a share. A folder that cannot be watched is a problem of its own (`code` `folder_unwatched`): for a local folder, its `failure` is `watch_limit` (on Linux, the limit of watches, ENOSPC), `instance_limit` (on Linux, the limit of watchers or of open files, EMFILE), `open_files_limit` (on macOS, the limit of open files, EMFILE) or `failed`, the only one on Windows; for a share, which carries `share`, it is `unreachable`, `refused`, `host_key_changed` or `failed`. A share's password the key cannot decrypt is listed among the stored secrets as `{"folder": name}`.

### Network share watching in the health API

`GET /admin/api/health` lists the enabled shares under `shares`, each with its `id`, `name`, `share` (`smb`, `webdav`, `s3`, `sftp` or `rclone`), `pollMinutes` (null for SMB and WebDAV, 0 for a folder listed only at its scans, which is not watched), and `watch`: `notified`, `polled`, or empty while it is not watched. A polled share's `polled` tells why: `webdav`, `s3`, `sftp` or `rclone`, `unsupported` (the SMB server refuses change notifications), `silent` (it did not tell of a change a listing found), `failed` (its notifications were lost, and are asked for again), or empty while they are asked for. A notified share's `polled` is `partial` when its server missed a change in one of its folders, and its folders are listed every 2 minutes too. `unwatched` is the share's `folder_unwatched` failure, and `watchFolders` whether **Watch folders and shares for changes** is on.

## Jellyfin 12.2 and 12.4 details

Polyfin follows changes Jellyfin made in 12.2 and 12.4 to fields and filters that apps read.

<a id="jellyfin-12-2-details"></a><a id="jellyfin-122-details"></a>

### Jellyfin 12.2 details

- **Codec tags:** each track's `CodecTag` is the tag ffprobe reads, such as `avc1` or `mp4a` in MP4. Matroska's empty tags are left out, and live channels report none. Attached files report theirs as they are, `[0][0][0][0]` in Matroska. Direct play checks a profile's `VideoCodecTag` conditions against the file's tag.
- **Rewatching:** starting a played movie, episode or audiobook again does not change its last played date. The date changes once the position passes the start, or when the title is played to the end. Next Up therefore does not move past an episode that was only just started. `/Shows/NextUp` with `enableRewatching=true` also lists, for a series played again, the played episode after the one played last, as Jellyfin 12.4 does (see [Continue Watching and Next Up](watch-state.md#continue-watching-and-next-up)).
- **Letter filters:** `nameStartsWith`, `nameLessThan` and `nameStartsWithOrGreater` ignore letter case. They narrow people, music, favorites and other personal lists, and playlists. Movie and series libraries come from addons' catalogs, so they are not narrowed.
- **People counts:** `/Persons` counts only the people it can list.
- **Downmix:** music and audiobooks converted to stereo go through the downmix chosen in the server settings, as the audio of converted video does.

<a id="jellyfin-12-4-details"></a><a id="jellyfin-124-details"></a>

### Jellyfin 12.4 details

- **Ratings that are not numbers:** a `CommunityRating` or `CriticRating` that is not a finite number is none, as Jellyfin 12.4 keeps none. An addon's IMDb rating of `NaN` or `Infinity` leaves the title without a rating. Sent to the metadata editor (`POST /Items/{id}`), `"NaN"`, `"Infinity"`, `"-Infinity"` or a number too large for a float is taken as no value: the answer is 204, and the field follows the addon again. Gains (`NormalizationGain`) are always finite numbers.
- **Videos without a frame size:** a video track ffprobe gives no width or height, as a live stream probed early may be, takes its `AspectRatio` from ffprobe's display aspect ratio alone, and has none without one, as in Jellyfin 12.4, whose probe of such a track failed before. Jellyfin reports an unknown display aspect ratio as `0:1`; Polyfin leaves it out, with or without a frame size.
