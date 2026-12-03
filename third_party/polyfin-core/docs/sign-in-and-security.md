# Sign-in and security

This page covers sign-in and account protection: two-step sign-in, an identity provider, and server-wide security settings. Users read the first part; administrators read all of it.

## Two-step sign-in

Each user can add a second step after their password: a 6-digit code from an authenticator app on their phone, such as their phone's password manager. Once it is on, the password alone signs in nowhere.

### Turning it on

Under **My account › Two-step sign-in**, **Turn on** shows a new key as a QR code and as text, with a link opening an authenticator app on the same device.

- Polyfin draws the QR code itself: the key goes to no other service.
- Scanning it adds the account to the app, named Polyfin.
- It is on only once you enter a code the app shows. An unconfirmed key signs in no one; **Turn on** again makes a new one.

Then come ten recovery codes, shown this once, like `7k2m-q9xd-4tbh-z0ce`. Each signs in once in place of an app code, should the phone be lost.

- A code is 16 letters and digits in four groups, without i, l, o or u, which look like other characters.
- Any case is accepted, with or without dashes, or with spaces in their place.
- Polyfin keeps only their hashes and can never show them again: keep them in a password manager, or printed.
- The section counts the codes left. **New recovery codes** makes ten new ones, voiding the former ones.

**Turn off** and **New recovery codes** first ask for an app code, a recovery code, or the password.

### Signing in with a code

In the admin app, after a right password, the sign-in page asks for the code, or a recovery code in the same field.

- No session exists until it is entered. The step belongs to the browser that entered the password, and ends after 5 minutes: the password is then asked again. A password change ends it too, with the account's sessions.
- The activity log records each sign-in with a recovery code.
- The app's code changes every 30 seconds. Polyfin also accepts those of the 30 seconds before and after, for a phone clock a little off.
- Each code is accepted once: entered again, even within its 30 seconds, it is refused.
- Wrong codes count as wrong passwords toward the client's failed attempts (429 once too many). They also count toward the account's, whatever the client, with the same limit.
- A right password between wrong codes does not reset them. They do not count toward **Block an account after this many wrong passwords**.
- Each code counts toward the limit on arrival, before checking, as passwords, PINs and tokens do. Of codes sent at once, those past the limit are refused unchecked.
- The key is encrypted when the server has a `POLYFIN_SECRET_KEY`, and stored as is otherwise, like other stored keys, and never shown again once set up (see [Stored keys and tokens](configuration.md#stored-keys-and-tokens)).

Turning it on or off keeps open sessions, in the admin app and Jellyfin apps. Sign out devices you no longer trust under **My account › Devices**.

### Jellyfin apps

Jellyfin apps, the web player included, cannot ask for a code. An account with two-step sign-in signs in to them:

- with Quick Connect, approved on the admin app's **Quick Connect** page, which asked for the code at sign-in and asks for it again, or for the password, at each approval (see [Signing in to apps with Quick Connect](jellyfin-compatibility.md#signing-in-to-apps-with-quick-connect));
- or through an identity provider in the web player (see [Signing in with an identity provider](#signing-in-with-an-identity-provider)).

The password alone is refused there as a wrong password. Administrators' API keys work as before. For such an account, the web player opens no admin app session unless it signed in through the identity provider: the admin app asks for the password and code (see [Signing in to the admin app](web-client.md#signing-in-to-the-admin-app)).

<a id="silo-s-apps"></a><a id="silos-apps"></a>

### Apps by Silo

Silo's apps cannot ask for a code either.

- Silo's TV apps sign in with their own code, also a Quick Connect request. An account with two-step sign-in approves it on the admin app's **Quick Connect** page, which `/activate` leads to, and confirms the approval there (see [Signing a TV in with a code](silo-apps.md#signing-a-tv-in-with-a-code)).
- Silo's phone, tablet and Mac apps take a password only, refused for such an account as a wrong password.

### For administrators

**Require two-step sign-in for administrators**, under **Settings › Security**, off by default, makes the second step a must for administrators:

- one without it sees the QR code right after their password, and gets a session and recovery codes once an app code confirms it;
- their password alone signs in to no Jellyfin app, set up or not: Quick Connect does;
- they cannot turn theirs off under **My account**;
- open sessions stay until they sign out.

A user who lost their phone and recovery codes asks an administrator. **Turn off two-step sign-in**, on their page under **Users**, turns it off after a confirmation.

- The activity log records who turned it off for whom.
- The user then signs in with their password alone, and sets it up again from **My account**, or right after their password if required.
- An administrator turns their own off from **My account**.

A forgotten-password reset by PIN from a Jellyfin app changes the password only: two-step sign-in stays on (see [Forgotten password](metrics-and-api-keys.md#forgotten-password)). A PIN is made only for a client on the local network, as its connection or a known proxy tells it, and the app's answer never holds it: an administrator reads it in the log or on the user's page under **Users**. Behind a reverse proxy, the proxy must be listed under **Known proxies** and set `X-Forwarded-For` or `X-Real-IP` itself (see [Known proxies](reverse-proxy.md#known-proxies)).

A database restored under another `POLYFIN_SECRET_KEY` holds keys the current key cannot read. Their users still sign in with a recovery code, and **My account** says so. An administrator can turn theirs off, and **System › Health** names them (see [Stored keys and tokens](configuration.md#stored-keys-and-tokens)).

API details: [Two-step sign-in](jellyfin-api.md#two-step-sign-in-for-apps).

<a id="identity-provider"></a>

## Identity provider settings

People can sign in to the admin app and the web player with an OpenID Connect provider, set in the **Identity provider** part of **Settings › Security**. Changes apply at once, without a restart. [Signing in with an identity provider](#signing-in-with-an-identity-provider) covers the sign-in.

To set it up:

1. Set **Public address**, in **Settings › Notifications**, to the address people open Polyfin at: the sign-in starts and ends there.
2. At the provider, register Polyfin as a client, confidential or public, with the authorization code flow and the **Redirect URI** the part shows, `<public address>/admin/api/provider/callback`, exactly.
3. Fill in **Issuer** and **Client ID**, and **Client secret** for a confidential client, then save. The sign-in pages show their button once the issuer, client ID and public address are set.

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Issuer** | **Settings › Security** | Empty, off | The provider's issuer, exactly as its discovery document gives it, without a query or fragment. Polyfin reads `<issuer>/.well-known/openid-configuration`. It is an `https://` address, or an `http://` one on the machine Polyfin runs on (`localhost`, `127.0.0.1`, `[::1]`), unless **Allow an http:// issuer** is on. |
| **Allow an http:// issuer** | **Settings › Security** | Off | Accepts an issuer, and endpoints, at `http://` addresses off Polyfin's machine. See the warning below. |
| **Button name** | **Settings › Security** | Empty | What the buttons say after "Sign in with", up to 64 bytes. Empty shows the issuer's host name. |
| **Client ID** | **Settings › Security** | Empty, off | The ID the provider gave Polyfin's client. |
| **Client secret** | **Settings › Security** | Empty | A confidential client's secret, sent with HTTP Basic authentication, or in the form when the provider lists only `client_secret_post`. Encrypted when the server has a `POLYFIN_SECRET_KEY`, and stored as is otherwise, and never shown again. |
| **Claim naming the user** | **Settings › Security** | `preferred_username` | The ID token's claim an account made by **Create accounts** is named after; the verified email when the claim is no valid name. A name never links an existing account (see [Which account signs in](#which-account-signs-in)). |
| **Create accounts** | **Settings › Security** | Off | Creates an account, signing in through the provider only, for someone no account is linked to, when no account has their name. Off, they are refused. |
| **Administrators' claim**, **Administrators' value** | **Settings › Security** | Empty | Both set, someone whose claim is the value, or a list holding it, becomes an administrator on sign-in. With the claim `groups`, Polyfin asks for the `groups` scope when the provider lists it. Both empty, the default, the provider makes nobody an administrator. |

**Use HTTPS.** Polyfin reaches the provider, for its discovery document, its keys and its tokens, at `https://` addresses only, or at `http://` ones on its own machine, which no network carries and no proxy is asked for. The discovery document must give such endpoints too, and a redirect from an `https://` address to an `http://` one elsewhere is not followed. **Allow an http:// issuer** accepts `http://` anywhere. Over `http://`, the provider's answers, its keys and tokens among them, cross the network unprotected: turn it on only for a provider on a network you fully trust. Serve Polyfin's public address over HTTPS too, whenever the sign-in leaves such a network: the browser carries the codes between Polyfin and the provider.

A provider whose discovery document lists `http://` endpoints off Polyfin's machine, behind an `https://` or local issuer, does not sign in: give it `https://` endpoints, or turn on **Allow an http:// issuer**.

**Choose the administrators' claim with care.** It makes administrators of whoever the provider says holds the value. Pick a claim only the provider's administrators set, such as a group, never one people choose for themselves at the provider, such as `preferred_username`, `name` or `email`.

Polyfin asks for the scopes `openid`, `profile` and `email`, the last two when the provider lists them or lists no scope.

- A provider unreachable when someone starts to sign in is logged as a warning, with its issuer, and the browser comes back with an error.
- A refused ID token is logged with the check it failed, never with the token.

API details: [Identity provider settings](jellyfin-api.md#identity-provider-settings-in-the-admin-api).

## Signing in with an identity provider

Once an administrator sets up a provider (see [Identity provider](#identity-provider-settings)), the admin app and web player sign-in pages get a **Sign in with …** button named after it. It leads to the provider's page, which asks for its password and own second step, then back to Polyfin, signed in:

- in the admin app, the button sits under **Sign in**. The browser returns to the admin app's home, with a session lasting as a password one does;
- in the web player, Polyfin's script adds the button first on jellyfin-web's sign-in page. The browser returns signed in as its own device, as with a password: it shows under **My account › Devices**, and signing out signs it out.

The sign-in starts and ends at the **Public address** (**Settings › Notifications**), which the button needs. A web player opened at another address comes back at the public one.

### Which account signs in

Someone signing in through the provider gets the account linked to them. The link is the provider's issuer and the person's subject (`sub`), which never change there, kept on the account: it holds whatever their name or email becomes at the provider.

A name never gives someone an existing account: the provider does not vouch for it, and a person may choose theirs there. The first time someone signs in, no account is linked to them yet:

1. the account you allowed to be linked to their email is linked to them, and they are signed in, when the ID token says the email is verified (`email_verified` true) (see [Linking an existing account](#linking-an-existing-account));
2. otherwise, an account that bears their name, as the **Claim naming the user** claim (`preferred_username` by default) or as their verified email, ignoring case, stays as it is, and the sign-in is refused. The sign-in page says the same as when no account has the name, so it does not tell which names exist;
3. when no account has either name, **Create accounts** makes a new one, named after the claim, or the email when the claim is no valid name. It has the permissions of an account created under **Users** without a group, and **Identity provider only** set. With **Create accounts** off, the default, the sign-in is refused.

- An email the provider does not vouch for, or says nothing of, names no account.
- Changing the issuer under **Settings › Security** starts the links over: each account is linked again, in one of the two ways below.

### Linking an existing account

An account that existed before its owner first signs in through the provider is linked in one of two ways:

- **From My account:** the owner signs in to the admin app with their password, and their code with two-step sign-in, then presses **Link with …** under **My account › Identity provider**. The provider's page asks them to sign in, and the browser comes back with the account linked. Administrators and accounts with two-step sign-in are linked this way only.
- **From the user's page:** an administrator gives, under **Link at the next provider sign-in** on the user's page under **Users**, the email the person has at the provider. The next person who signs in through the provider with that email, which the provider says is verified, gets the account, and the field empties once the link is made. The account's name plays no part.

Give an email only when the account is that person's, and only with a provider that verifies the emails it vouches for.

- Whoever holds the account's password keeps it: set **Identity provider only**, or reset the password, when someone else may know it.
- It is not offered for an administrator, nor for an account with two-step sign-in. It ends when a member becomes one, and the email is free again.
- One email waits for one account at a time. Emails match regardless of the case of their ASCII letters alone, `A` to `Z`.

A link from **My account** starts at the **Public address**, where the provider answers. Opened at another address, the page names that address instead of the button.

- The link opens no session and gives no rights. The administrators' group grants at the next sign-in through the provider.
- A person is linked to one account, and an account to one person. A second link is refused.
- The user's page shows **Identity provider link** as **Linked** once it is made, and **My account** says **Linked**.

With **Administrators' claim** and **Administrators' value** set, someone whose claim holds the value, such as a `groups` claim listing `polyfin-admins`, becomes an administrator on sign-in, unless the account is disabled. The group only grants: removing someone from it at the provider does not demote them. They stay an administrator until you turn **Administrator** off on their page under **Users**.

As with a password, these are refused (see [Connections from outside the local network](user-limits.md#connections-from-outside-the-local-network)):

- a disabled or ended account;
- a sign-in outside the account's allowed hours, or from outside the local network without remote access.

### Accounts without a password

**Identity provider only**, on a user's page under **Users** and when creating one, limits the account to the provider.

- Its password, even the right one, is refused as a wrong password, in the admin app and Jellyfin apps.
- It counts toward the client's failed attempts, not the account's, so nobody can block it with passwords.
- An account created so needs no password: Polyfin gives it one nobody knows.
- Turning it off lets the password sign in again: set one first.

### Two-step sign-in and the provider

Polyfin skips its own two-step code after the provider, which asked for its own second step, as Jellyfin's SSO plugins leave it to the provider.

- An administrator required to use two-step sign-in signs in through the provider without setting it up.
- A web player signed in through the provider also opens the admin app without a code, unlike one signed in with Quick Connect (see [Signing in to the admin app](web-client.md#signing-in-to-the-admin-app)).

Likewise, the block after wrong passwords blocks passwords only (see [Blocking after wrong passwords](#blocking-after-wrong-passwords)). An account someone is guessing the password of still signs in through the provider, which checked its own credentials, from the blocked address too.

<a id="jellyfin-apps-1"></a>

### Jellyfin apps and the provider

Jellyfin apps cannot open the provider's page. They use Quick Connect: the app shows a code, approved on the admin app's **Quick Connect** page or the web player's own, opened through the provider (see [Signing in to apps with Quick Connect](jellyfin-compatibility.md#signing-in-to-apps-with-quick-connect)). An account with a password may also type it in the app, unless it is provider only.

### How the sign-in is kept safe

- Polyfin uses the authorization code flow with PKCE (S256), a state and a nonce, each 32 random bytes.
- The state also goes in a browser cookie, and is taken once, within 10 minutes. A replayed, made up or expired state, or one brought back by another browser, is refused.
- The ID token must be signed with RS256 or ES256 by a key of the provider's JWKS, from the issuer set, exactly, for the client ID set, with the sign-in's nonce.
- Its expiry must not have passed nor its issue time be in the future, with 2 minutes allowed either way for clock drift.
- A token naming a key the JWKS lacks makes Polyfin refetch the keys, at most once every 30 seconds.
- The discovery document must name the issuer set, exactly. Polyfin keeps it an hour, and the keys until a token needs another.
- The redirect URI is built from the public address, and must be registered at the provider exactly as **Settings › Security** shows it.
- The issuer, its endpoints and its keys are reached over `https://`, or `http://` on Polyfin's own machine, unless **Allow an http:// issuer** is on. A redirect from such an address to an `http://` one elsewhere fails the sign-in (see [Identity provider](#identity-provider-settings)).
- The token request, which holds the code, the verifier and, in the form, the client secret for some providers, goes to the token endpoint's host only, or to one of its subdomains: a 307 or 308 from there to another host fails the sign-in.
- Each return from the provider counts toward the client's failed attempts as a password sign-in: a refused state, code or token counts as a wrong password. Once too many, the browser comes back with "Too many attempts". A return to a browser that began no sign-in there, or that a page of another site has the browser send, is refused and counts nothing.
- Someone whose account is refused counts as no wrong guess.
- No token, code, state or secret is logged or sent back.
- The browser gets its device's Jellyfin access token, as a password sign-in gives it, through a one-time ticket valid 2 minutes, in a cookie the page cannot read.
- The client secret is encrypted when the server has a `POLYFIN_SECRET_KEY`, and stored as is otherwise (see [Stored keys and tokens](configuration.md#stored-keys-and-tokens)).
- The activity log records sign-ins, refused ones with the name the provider gave, and accounts created.

**Compared with Jellyfin**

- Jellyfin has no OpenID Connect sign-in of its own: plugins add it, with their own sign-in page. Polyfin's script adds the button to jellyfin-web's sign-in page rather than redirecting `/web/` to the provider. jellyfin-web keeps its sign-in in the browser, unseen by the server, so a redirect would also send there people already signed in, or wanting their password or Quick Connect.
- Polyfin finds accounts by provider link only, links an existing account at a sign-in only to the verified email an administrator gave for it, and makes administrators from a group. It never takes administrators back, so a provider's change cannot leave the server without one.

API details: [Identity provider sign-in](jellyfin-api.md#identity-provider-sign-in-for-apps).

## Security settings

<a id="known-proxies"></a>

**Settings › Security** holds the eight settings below, the identity provider and HTTPS (see [HTTPS](https-and-networking.md#https)). **Settings › Diagnostics** holds a ninth. All apply at once, without a restart. **Signing secret**, under them, is not a setting: its button makes a new signing secret, which restarts Polyfin (see [The signing secret](configuration.md#the-signing-secret)).

| Setting | Where | Default | What it does |
|---|---|---|---|
| **Allow users' own addons** | **Settings › Security** | On | Lets users add their own addons and make their own smart lists under **My sources**. |
| **Users may import their watch history from another server or app** | **Settings › Security** | On | Shows under **My account** the imports from a Jellyfin, Emby or Plex server, a Letterboxd export and an app (see [Importing your own watch history](moving-to-polyfin.md#importing-your-own-watch-history) and [Importing from an app](moving-to-polyfin.md#importing-from-an-app)). |
| **Allow share links** | **Settings › Security** | Off | Lets users with **Can share titles** give a movie or episode to someone without an account, through an expiring link (see [Share links](invite-and-share-links.md#share-links)). Off, every link is refused but kept. |
| **Import connected accounts every** | **Settings › Security** | 6 h (or 15 min, 30 min, 1 h, 2 h, 3 h, 12 h, 24 h) | How often apps users stay connected to, and watch histories from tracking services, are imported again (see [How often connected accounts are imported](moving-to-polyfin.md#how-often-connected-accounts-are-imported)). |
| **Block an account after this many wrong passwords** | **Settings › Security** | 0, never (or 3 to 20) | Blocks an address's sign-ins to an account for 15 minutes after that many wrong passwords in a row from it. |
| **Require two-step sign-in for administrators** | **Settings › Security** | Off | Administrators must enter an authenticator app code after their password (see [Two-step sign-in](#two-step-sign-in)). |
| **Sign out devices unused for (days)** | **Settings › Security** | 0, never (or 1 to 365 days) | Signs out Jellyfin apps unused for that many days. |
| **Known proxies** | **Settings › Security** | None (up to 64 addresses, networks or host names) | Reverse proxies whose `X-Forwarded-For` or `X-Real-IP` header names their requests' client (see [Known proxies](reverse-proxy.md#known-proxies)). |
| **Identity provider** | **Settings › Security** | None | An OpenID Connect provider for signing in to the admin app and web player (see [Signing in with an identity provider](#signing-in-with-an-identity-provider) and [Identity provider](#identity-provider-settings)). |
| **Detailed log (to diagnose a problem)** | **Settings › Diagnostics** | Off | Logs at the `debug` level until turned off (see [Detailed log](configuration.md#detailed-log)). |

### Users' own addons

Under **My sources**, users set up their own addons' catalogs as administrators do under **Content › Libraries**: which are libraries, their order, names, images, genres and maximums, and whether the web player's top bar shows them. See [The order of libraries](addons-and-libraries.md#the-order-of-libraries), [Library images](artwork-and-editing.md#library-images), [Genre and maximum](addons-and-libraries.md#genre-and-maximum) and [Libraries hidden from the top bar](addons-and-libraries.md#libraries-hidden-from-the-top-bar). Their image addresses must be public: only administrators can use local network addresses.

A server source limited to some groups and users keeps others from it (see [Who uses a server addon](addons.md#who-uses-a-server-addon)). A user allowed their own addons can still add the same addon under **My sources**, at a public address. To prevent it, turn **Can add their own addons** off for them or their group.

Users also make their own smart lists under **My sources**, with **Add a smart list**, as administrators make the server's (see [Smart lists](smart-lists-and-search.md#smart-lists)).

- A user's list may draw from their own addons' catalogs, and from the server's while they use the server's sources.
- Only they see it, as one of their libraries or in the Collections view.
- Rules on what was played, started or marked favorite follow what they did, in their lists as in the server's.

The **Access** section of a user's page under **Users** also holds **Can add their own addons**, on by default. It covers the user's own smart lists too. While it or **Allow users' own addons** is off, or while parental control or blocked genres apply to the user (see [Parental control](user-limits.md#parental-control)):

- the user's own addons and smart lists are kept but not used: their apps show only the server's addons, libraries and smart lists;
- **My sources** says why. It offers neither **Add a source** nor **Add a smart list**, and lists the kept smart lists with **Delete** only;
- their addons and smart lists cannot be added, changed, refreshed or turned on: 403 `personal_addons_disabled` while a switch is off, `parental_control_own_sources` under parental control or blocked genres. They can still be turned off, removed or deleted.

They come back once both switches are on, and parental control and blocked genres no longer apply. See [Addons and libraries](addons-and-libraries.md).

### Failed attempts

Polyfin counts each client's failed attempts by its address: wrong passwords, codes and PINs, and unknown tokens of invite and share links. No setting changes these limits.

| What is counted | Limit | Past the limit |
|---|---|---|
| The failed attempts of a client address | 10 in 15 minutes | Every attempt from the address is refused (429), the right password included. |
| The wrong two-step codes for an account, whatever the client | 10 in 15 minutes | Every code for the account is refused, the right one included. |
| The wrong password reset PINs, whatever the client | 10 in 15 minutes | Every PIN is refused, the right one included. |

- **When a limit lifts:** once the oldest of the ten failures is 15 minutes old.
- **A sign-in does not restart the count:** a right password, code or PIN leaves the failures before it counted, until each is 15 minutes old. A client that signs in to its own account between wrong passwords for another is refused all the same.
- **IPv6:** the addresses of one /64 count as one client, as one client holds them all. The devices of a network that share a /64 share its count. Each IPv4 address counts alone.
- **Reset PINs:** a PIN names no account, so every client guesses at the same PINs, and wrong ones count for the whole server. A PIN refused past the limit stays valid for its 30 minutes: enter it again later. An administrator can also set a new password on the user's page under **Users** (see [Forgotten password](metrics-and-api-keys.md#forgotten-password)).
- **Other sites' pages:** the Jellyfin API answers pages of any site, for the web apps served elsewhere. Wrong passwords and PINs that a page of another site has the browser send there (`Sec-Fetch-Site: cross-site`) count apart, with the same limit: past it, such attempts from the address are refused (429), and the address's own sign-ins, in apps and in the admin app, are not. They still count toward the block of the account (see [Blocking after wrong passwords](#blocking-after-wrong-passwords)) and toward the server's wrong PINs. A web app served on another site than Polyfin's counts its failures there too.
- **Many addresses:** Polyfin counts the failures of 100,000 addresses at most. Past that, the address whose last failure is the oldest is forgotten first, so that nobody is refused because many others failed.
- **Behind a reverse proxy:** list the proxy under **Known proxies**, in **Settings › Security**. Otherwise every client counts as the proxy (see [Known proxies](reverse-proxy.md#known-proxies)). The proxy must set `X-Forwarded-For` or `X-Real-IP` itself: through a known proxy that sets neither and passes on what its client sent, each client names the address its attempts count at.

### Blocking after wrong passwords

After that many wrong passwords in a row from one address, from a Jellyfin app or the admin app, the account refuses the password sign-ins of that address for 15 minutes. The right password then gets a wrong password's answer there. Other addresses sign in to the account as before, so wrong passwords from one address do not keep the account's owner out from elsewhere.

- **Addresses:** an IPv6 address counts with its whole /64 network, which one client holds. Behind a reverse proxy missing from **Known proxies**, every client has the proxy's address, and one block is everyone's (see [Known proxies](reverse-proxy.md#known-proxies)).
- **Devices already used:** a Jellyfin app the account signed in from before still signs in from a blocked address, with the right password. A wrong password from it is refused and counted. The admin app names no device, so it follows the address alone.
- **Password changes:** the current password given to change one's password counts as a password at sign-in does, in the admin app and in Jellyfin apps. While the address is blocked, the right one is refused too.
- **How many addresses:** Polyfin keeps the wrong passwords of 64 addresses per account. One more replaces the address whose last wrong password is the oldest.

The count of an address restarts after:

- a sign-in from it, or its right current password at a password change;
- a new password, set by an administrator or by the user, for every address;
- **Unblock** on the user's page under **Users**, which shows until when the account's latest block lasts, and ends every block of the account;
- setting the limit to 0, for every account.

Each block is told once to notification targets that chose **Account blocked** (see [Blocked accounts](notifications.md#blocked-accounts)):

- the server's and administrators' own targets get a link to the user's page with **Unblock**;
- the user's own targets get until when, and the last attempt's address and app.

Attempts from a client refused for a while after too many failed sign-ins from its address (429) never reach the account and are not told: they come constantly from all over the internet. A sign-in from a device the account never used is told to the user (see [Sign-ins on new devices](notifications.md#sign-ins-on-new-devices)).

**Compared with Jellyfin**

- Jellyfin disables the account until an administrator enables it. Polyfin only blocks one address for a while, so nobody can keep an account's owner out with wrong passwords, the last administrator included.

API details: [Wrong password blocking](jellyfin-api.md#wrong-password-blocking-for-apps).

### Signing out unused devices

Polyfin signs out Jellyfin apps unused for that many days, at startup and hourly. It closes their connections and removes them from SyncPlay groups, as any sign-out does. Admin app sessions are not affected. The [activity log](administration.md#activity-log) records each app signed out, as "sam was signed out of Pixel (Findroid), unused for 30 days".

### Signed-in devices per user

A user keeps up to 100 Jellyfin apps signed in at once. When one more signs in, Polyfin signs out the one used longest ago, by its last activity, as any sign-out does, and the [activity log](administration.md#activity-log) records it. An app that is playing reports its progress, so it is not the one chosen while another was left unused.

A browser in a private window, or one that clears its storage, signs in as a new device each time: such devices are the first the limit signs out. To sign out a device before that, use **Devices** on the user's page under **Users**, or **My account › Devices**.

Apps name themselves and their device when they sign in. Polyfin refuses a sign-in whose app name, device name or version is longer than 256 bytes, or whose device identifier is longer than 1,024.

API details: [Device bounds for apps](jellyfin-api.md#device-bounds-for-apps).

## Tokens in addresses

Jellyfin apps send their sign-in token with each request, in a header. For what a player or a browser loads on its own, without that header, some put the token in the address: streams, subtitles, images, downloads and the WebSocket. Polyfin reads a token in an address on those routes only. Anywhere else it counts for nothing, so an address seen in a log, a browser's history or another site's `Referer` opens no account, session, setting or administration page.

The media addresses Polyfin gives apps carry no token at all, but a grant: it plays that user's media and nothing else, and ends when the device signs out, when the password changes, or two days after it was given once nothing plays with it (see [Who a media URL plays for](jellyfin-api.md#who-a-media-url-plays-for)).

An API key also stands with the administrator who made it: a new password, being disabled, no longer being an administrator or a deleted account revokes the keys they made (see [Who a key belongs to](metrics-and-api-keys.md#who-a-key-belongs-to)).

API details: [Tokens in addresses](jellyfin-api.md#tokens-in-addresses).
