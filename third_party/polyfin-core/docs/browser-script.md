# Browser script

This page is for anyone with an account on a Polyfin server. It covers the browser script, which adds a Polyfin button to the title pages of IMDb, TMDB, Trakt, Letterboxd and TheTVDB: what the button does, how to install the script in each browser, how it signs in, and what it sends.

## What the button does

On the page of a movie, a series or an episode, the **Polyfin** button sits next to the title. Its menu says whether the title is on your server, then acts on it:

| Entry | What it does |
|---|---|
| **Open in Polyfin** | Opens the title in the web player, in a new tab. |
| **Play** | Plays the title on one of your devices that takes commands, such as a TV app, from where you stopped. A series plays its Next Up episode. **In the web player** opens the title's page there. |
| **Prepare playback** | Asks the server to prepare the title, so that it starts at once (see [Preparing playback in advance](reading-the-sources.md#preparing-playback-in-advance)). |
| **Add to favorites** | Marks the title as a favorite, or removes it. |
| **Add to Watchlist** | Adds the title to your Watchlist playlist, a series as its aired episodes, or removes it. |
| **Add to playlist** | Adds the title to one of your playlists, or to a new one. |
| **Search in Polyfin** | When none of your sources describes the title: searches the web player for its name. |
| **Sign out of Polyfin** | Signs the script out, on this browser. |

The dot on the button gives the answer before you open the menu:

| Dot | Meaning |
|---|---|
| Blue | The title is on your server. |
| Gray | Not on your server, or signed out, or not asked yet (see [What the sites can see](#what-the-sites-can-see)): opening the menu asks. |
| Yellow | The server did not answer. **Try again** asks again. |
| Red | The server had a problem. |

### The five sites

| Site | Pages | How the title is found |
|---|---|---|
| IMDb | Movies, series and episodes | Its IMDb identifier. An episode by its own, and by its series' with its numbers. |
| TMDB | Movies, series and episodes | Its TMDB identifier. An episode by its series' with its numbers. |
| Trakt | Movies, shows and episodes | Its Trakt address, which the server's Trakt app turns into identifiers. |
| Letterboxd | Movies, and the TV mini-series it lists | Its TMDB identifier, else its IMDb one. |
| TheTVDB | Movies, series and episodes | Its TVDB identifier, else its IMDb one. |

- **Trakt:** a signed-out visitor sees no identifiers on Trakt's pages, so the server asks Trakt with its Trakt app, set up under **Settings › Tracking** (see [Setting up the services](tracking.md#setting-up-the-services-administrators)). Without one, the menu says that the server cannot identify Trakt pages.
- **Episodes on TheTVDB:** the page gives only the episode's own TVDB identifier. The server finds it among the episodes its addons list with TVDB identifiers, else through its TMDB key.
- **Other pages** of the five sites, such as people or lists, get no button.

## Installing it

The script runs in a userscript manager: a browser extension that runs small scripts on the pages each one names. Install a manager once in each browser, then the script.

| Browser | Manager | Then |
|---|---|---|
| Chrome, Edge, Brave | Violentmonkey | On the browser's extensions page, open the manager's **Details** and turn on **Allow User Scripts**, then reload the sites' tabs already open. |
| Firefox | Violentmonkey | Nothing more. |
| Safari on Mac, iPhone and iPad | The Userscripts app, from the App Store | Turn its extension on in Safari's settings, and allow it on the five sites, and on your server's address when Safari asks, to install the script. |

- **Tampermonkey:** in its default settings, it runs the script inside the site's page, in the page's own JavaScript, where the page's scripts could reach the script's sign-in and its menu. The script then stays off: in place of the button, it shows **Polyfin is off here: use Violentmonkey**, whose tooltip says why, reads neither its sign-in nor your server's address, and sends nothing. Install it with Violentmonkey instead.
- **Other managers:** the script runs only under a manager that says it keeps the script apart from the page (Violentmonkey, the Userscripts app, Greasemonkey, Tampermonkey in its DOM sandbox); under any other, it stays off the same way.

1. In the admin app, open **My account › Browser script**.
2. Select **Install the browser script**. The manager shows the script and the sites it runs on, and asks you to confirm.
3. Open a title page on one of the five sites, and sign in from the button's menu (see [Signing in](#signing-in)).

![My account's Browser script section: the managers for each browser, Install the browser script and How it works](images/browser-script.webp)

- **The address:** the script calls your server at its **Public address**, in **Settings › Notifications**, when the server has one; else at the address you installed it from. Install it from the address your browser reaches the server at, such as `http://192.168.1.10:8096` at home.
- **Plain HTTP:** the manager makes the script's requests itself, so a server on plain HTTP answers the sites' HTTPS pages.
- **Several servers:** each server's script is a script of its own, as its name space holds the server's identifier.

### Updates

The manager asks the script's address for a newer version, about once a day, and installs it. The script's version is Polyfin's, so the script changes with each Polyfin update. A server built from source, whose version is `dev`, gives a newer version at each start.

- **Safari with a server on `http://`:** the script does not update itself there, as the Userscripts app checks updates over HTTPS only, and stops checking the user's other scripts when that fails. Polyfin gives Safari the script without an update address in that case. After updating Polyfin, install the script again from **My account › Browser script**, or reach your server over HTTPS with a certificate your devices trust.

API details: [Browser script route](jellyfin-api.md#browser-script-route).

## Signing in

The script signs in with Quick Connect only: a password is never typed on another site's page.

1. Open the button's menu and select **Sign in with Quick Connect**. The menu shows a code.
2. Select **Open Polyfin to approve**. The admin app's **Quick Connect** page opens in a new tab.
3. Type the code there, then approve it. The page asks for the code even though the link carries it: a link alone never approves a device.
4. Come back to the site's page: the menu signs in by itself, then looks the title up.

- **Quick Connect off:** while **Allow Quick Connect**, in **Settings › General**, is off, the menu says so. An administrator turns it on.
- **An account refused:** a disabled account, or one outside its allowed hours or network, cannot sign in. The menu says so; an administrator can change it on the user's page.
- **The code:** it ends after 10 minutes. **New code** starts again. While the script sees something hide or cover the menu, the menu shows **Something covers this menu** in place of the code. A page can still draw its own code over the menu (see [What the sites can see](#what-the-sites-can-see)): the approval page is what tells the two apart.
- **The approval page:** for the script's own sign-in, it names Polyfin Companion as the app and shows no **Web page** line, as the script never asks from a web page. A sign-in a web page asked for shows **Web page** with the page's address and a warning that this is not the script's code: do not approve it. Polyfin refuses a web page that asks under a Polyfin name, spaces, invisible characters and letter case aside.
- **Two-step sign-in:** the **Quick Connect** page asks you to confirm who you are before it approves the code.
- **The device:** the script shows under **My account › Devices**, as Polyfin Companion on your browser. Signing it out there, or **Sign out of Polyfin** in the menu, ends its sign-in.

## What it sends, and to whom

The script talks to your Polyfin server only.

| What | Sent to | When |
|---|---|---|
| The identifiers the page gives (IMDb, TMDB, TVDB, or the Trakt address) | Your server | As a title page opens, while you are signed in |
| The actions you choose: play, prepare, favorites, Watchlist, playlists | Your server | When you choose them |
| The Quick Connect secret the server gave with the code | Your server | Every 3 seconds while the code waits for your approval, then once to sign in |
| Your browser's name and a random identifier the script makes once | Your server, with each request | Always: **My account › Devices** shows them |

- **The code:** the script never sends it. The server gives it, and you type it in Polyfin.
- **Your server** may ask Trakt about a Trakt address, with its Trakt app, and its addons and TMDB as for any title it looks up.
- **The token:** the script keeps its sign-in in the manager's storage, which the page's own scripts cannot read. It reads it only where the manager runs it apart from the page (see [Installing it](#installing-it)).
- **The browser's cookies:** Tampermonkey and Violentmonkey send none with the script's requests. The Userscripts app on Safari has no such option: it makes each request from its own extension page, and Safari decides which cookies go with it. Either way Polyfin's sign-in cookie stays behind, as Polyfin keeps it for the admin app's addresses, which the script does not call: the token is the only credential of its requests.

### What the sites can see

The script runs apart from the sites' own scripts, ads included, or not at all (see [Installing it](#installing-it)). A site's page can see:

- the button, so that the script is installed, and where it sits;
- that the menu is open, and the outline of its panel, by testing points of the page;
- what you type in **New playlist**, key by key, as in any field of the page;
- your presses and keys, as it always does.

A site's page cannot see:

- the token, your name, your devices and playlists, or any text of the menu: the menu draws its texts so that a search of the page's text does not find them, while screen readers still read them;
- while the menu is closed, whether you are signed in, or whether a title is on your server: the button keeps the same size whatever the answer, and only its dot's color, out of the page's reach, changes. Once you open the menu, the outline of its panel, which differs between signing in, a missing title and a found one, tells the page as much;
- the script's requests, which the manager makes outside the page.

A site's page cannot act through the menu either: only your own presses and keys act, on the menu as drawn, at least half a second after its entries last changed or moved, or after your last press, with nothing hiding or covering it. In every browser, the script checks that the page did not make the document transparent, filter, clip, mask, move or scale it, nor cover the menu from the document's end or the top layer. In Chrome, Edge and Brave, the browser also tells the script when anything else covers the menu; in Firefox and Safari, a cover the page puts in the top layer from inside its own shadow roots goes unseen.

A site's page can still draw over the menu, as over anything on it: never take what the menu seems to show for granted, the code above all. The menu hides the code while it sees a cover, but a drawing over it shows whatever the page wants. The approval page settles it: the script's own sign-in never shows a **Web page** line, and a code a web page asked for does.

**Pages that change without loading:** IMDb and Trakt, among others, show another title without loading a page. After the first title of a page, the script asks your server about a new title only when you pressed or typed something on the page just before, or went back or forward with the browser's buttons. A page that changes its own address and data gets no lookup, and at most one per press of yours; the dot stays gray until you open the menu.

API details: [Browser script requests](jellyfin-api.md#browser-script-requests).
