// ==UserScript==
// @name            Polyfin Companion
// @namespace       polyfin-0123456789abcdef0123456789abcdef
// @version         0.95.0
// @description     A Polyfin button on the title pages of IMDb, TMDB, Trakt, Letterboxd and TheTVDB: find the title in your Polyfin, play it, prepare it, or add it to your lists.
// @description:fr  Un bouton Polyfin sur les pages de titres d’IMDb, TMDB, Trakt, Letterboxd et TheTVDB : retrouvez le titre dans votre Polyfin, lisez-le, préparez-le ou ajoutez-le à vos listes.
// @match           https://www.imdb.com/*
// @match           https://www.themoviedb.org/movie/*
// @match           https://www.themoviedb.org/tv/*
// @match           https://app.trakt.tv/*
// @match           https://letterboxd.com/film/*
// @match           https://thetvdb.com/series/*
// @match           https://thetvdb.com/movies/*
// @connect         192.168.1.10
// @grant           GM.xmlHttpRequest
// @grant           GM_xmlhttpRequest
// @grant           GM.getValue
// @grant           GM.setValue
// @grant           GM.deleteValue
// @inject-into     content
// @sandbox         DOM
// @noframes
// @run-at          document-idle
// @icon            http://192.168.1.10:8096/admin/polyfin.png
// @updateURL       http://192.168.1.10:8096/companion/polyfin-companion.user.js
// @downloadURL     http://192.168.1.10:8096/companion/polyfin-companion.user.js
// ==/UserScript==

const polyfinServer = {"address":"http://192.168.1.10:8096","id":"0123456789abcdef0123456789abcdef","version":"0.95.0"};

