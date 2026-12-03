# Site page fixtures

Each file is a small page in the shape of one of the five sites' title pages, as `sites.test.ts`, `served.test.ts` and `browser.test.ts` read them. The shapes come from pages seen on 2026-11-30. Each page was then cut down to what the adapters in `src/sites/` read: the meta tags and JSON-LD they parse, the elements their selectors find, the element the badge goes beside, and the elements around them. Scripts, styles, images, synopses, cast and crew, reviews and ratings are gone. Everything left is made up: the titles (Example Movie, Example Series, Example Mini Series, Example Episode, A Made-up Game), their years and dates, their IMDb ids (`tt0007101` to `tt0007105`), TMDB ids (91xx) and TheTVDB ids (92xx), the slugs in the sites' addresses, and every summary, fact and name.

| File | Site and page kind | What the adapter reads |
|---|---|---|
| `imdb/movie.html` | IMDb, a movie's title page | `imdb:pageConst`, the `Movie` JSON-LD, the title block and the facts list after it (the badge's place). An empty block keeps the page as tall as IMDb's, so that the document covers the window, as the Chrome tests' covers and masks of the document need |
| `imdb/series.html` | IMDb, a series' title page | The same, `TVSeries` |
| `imdb/mini-series.html` | IMDb, a mini series' title page | The same, `TVSeries` |
| `imdb/episode.html` | IMDb, an episode's title page | The same, `TVEpisode`, the series link and the season and episode numbers |
| `imdb/video-game.html` | IMDb, a video game's title page | A `VideoGame` JSON-LD, which gets no lookup |
| `imdb/challenge.html` | IMDb's bot challenge, served at a title's address | Nothing: no meta, no JSON-LD |
| `tmdb/movie.html` | TMDB, a movie's page | The `Movie` JSON-LD with its IMDb `sameAs`, a `WebSite` block, the header's actions list (the badge's place) |
| `tmdb/series.html` | TMDB, a series' page | The same, `TVSeries` with `startDate` |
| `tmdb/mini-series.html` | TMDB, a mini series' page | The same |
| `tmdb/episode.html` | TMDB, an episode's page (the season's list with the episode opened) | The `TVEpisode` JSON-LD, the opened episode's title (the badge's place) |
| `tmdb/challenge.html` | TMDB's browser check, served at a title's address | Nothing: no JSON-LD, no place for the badge |
| `trakt/movie.html` | Trakt, a movie's page | The `Movie` JSON-LD and the title heading (the badge's place) |
| `trakt/series.html` | Trakt, a show's page | The `TVSeries` JSON-LD and the title heading |
| `trakt/mini-series.html` | Trakt, a mini series' page | The same |
| `trakt/episode.html` | Trakt, an episode's drawer over its show's page | The show's `TVSeries` JSON-LD and the title heading |
| `letterboxd/movie.html` | Letterboxd, a movie's page | The JSON-LD in its comment wrapper, the body's TMDB attributes, the TMDB and IMDb links, the masthead's name, year and production info (the badge's place) |
| `letterboxd/mini-series.html` | Letterboxd, a mini series' page, which it lists as a movie | The same; the TMDB link names it a TV show while the body's attributes do not |
| `tvdb/series.html` | TheTVDB, a series' page | The toolbox's favorite button (kind and id; the badge's place), the title, the "First Aired" fact, the IMDb and TMDB links |
| `tvdb/mini-series.html` | TheTVDB, a mini series' page | The same |
| `tvdb/movie.html` | TheTVDB, a movie's page | The same, with "Released" |
| `tvdb/episode.html` | TheTVDB, an episode's page | The same, with "Originally Aired" and the episode's IMDb link |

When a site changes its pages, change the fixture in the same way: keep only what the adapter reads, and make up the rest.
