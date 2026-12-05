# Development

This page is for contributors who change Polyfin's code or its documentation. It covers running Polyfin from source, its tests, the check of updates from older releases, the Jellyfin fixtures, what CI runs and when, following Silo's changes, working on the website, and building and signing Polyfin Desktop's packages.

## Requirements

- Go 1.27.4.
- Node.js 24.
- A PostgreSQL 18 server.
- FFmpeg 9.1 (`ffmpeg` and `ffprobe`), to play titles: the version the image ships and the tests run with.

With `POSTGRES_PASSWORD` set in `.env`, this starts a PostgreSQL server on `127.0.0.1:5432`:

```sh
docker compose -f compose.yaml -f compose.build.yaml up -d postgres
```

## Commands

```sh
export POLYFIN_DATABASE_URL=postgresql://polyfin:password@127.0.0.1:5432/polyfin
make dev                      # builds the admin app, then runs the server on :8096
npm --prefix web run dev      # optional: admin app with hot reload, proxied to :8096
make check                    # formatting, vet and tests
```

`make check` builds the admin app first, as its formatting check needs it.

<a id="the-web-players-script"></a>

### The web player script

`internal/server/webclient/` holds the script Polyfin adds to jellyfin-web's page, written in ES5: a file for each of its 24 parts, from `01-admin-pages.js` to `24-collection-types.js`, numbered as the parts are known, and the core they share, in `core/`. Each file starts with what it does, then what it relies on in jellyfin-web, its anchors.

- **How it is assembled:** `webScriptGroups`, in `internal/server/webclientminify_test.go`, lists the files in the order they run. Each group runs in a function of its own, `;(function () { … })()`, and its files share that function's scope: a file holds the statements of its group's function, indented by two spaces. Most parts are a group of their own. Parts 1 to 10 and 12 share one, which starts with `core/shared.js`, their helpers, and ends with `core/start.js`, which follows the routes for them once each has set itself up.
- **What the page loads:** `webclient.min.js`, the files assembled, then minified, which the server embeds. After a change to a file, run `go generate ./internal/server` to write it again: `TestTheScriptIsServedMinified` fails while it is not the files minified. The script's other tests run on the files assembled; a failure names a file and its line.
- **Adding a part:** write it as the next number, such as `25-<name>.js`: what it does, its anchors, then its code. Add it to `webScriptGroups`, in a group of its own unless it calls the shared helpers, then run `go generate ./internal/server`. `TestTheScriptAssemblesEveryFileOnce` fails on a file the list leaves out.
- **Anchors:** each file lists them under `// Anchors in jellyfin-web:`, one a line, as a kind and a value: `route`, `selector`, `class`, `id`, `global`, `property`, `event`, `storage` or `text`, such as `global: ApiClient.getItems`, `property: notifyRefreshNeeded` or `selector: .collectionItems`. `check-anchors.mjs`, beside the files, describes each kind. A file that relies on nothing in jellyfin-web says `none.` there.
- **The anchor check:** `check-anchors.mjs` looks for every anchor in jellyfin-web's built files, and names each part with the anchors it misses: after a jellyfin-web upgrade, those are the parts to look at. CI runs it on the files of the Dockerfile's `jellyfin-web` stage (see [Continuous integration](#continuous-integration)). Locally, `scripts/packaging/files.sh` takes those files with Docker, into `dist/packaging/files/jellyfin-web`:

  ```sh
  scripts/packaging/files.sh
  node internal/server/webclient/check-anchors.mjs dist/packaging/files/jellyfin-web
  ```

  Files named after the folder, such as `02-versions.js`, are checked alone. `TestWebClientFilesListTheirAnchors` reads every list, and checks them too when `POLYFIN_TEST_JELLYFIN_WEB` names such a folder.

### The browser script

`web/companion/` holds the browser script Polyfin serves at `/companion/polyfin-companion.user.js` (see [Browser script](browser-script.md)). It shares the admin app's package, TypeScript and formatting, without React: one classic script, with no remote code.

- **Its parts:** `src/sites/` reads each site's pages, `badge.ts` draws the button and its menu, `polyfin.ts` signs in and acts through `api.ts`, and `gm.ts` calls the userscript manager's functions and reads, from its `GM_info`, whether it runs the script apart from the page (`main.ts` stays off otherwise). `src/i18n/` holds its English and French texts.
- **The build:** `npm --prefix web run build` builds it after the admin app, into `web/dist/companion/`, which the server embeds with the admin app. The server writes its metadata block and its address in front of it for each request (`internal/server/companion.go`).
- **The tests:** `npm --prefix web test` runs them, with Node's own test runner: the site adapters on small pages in the shape of the five sites' (`test/fixtures/`, see its `README.md`: only what the adapters read, the rest made up), the service against a stand-in server, and the manager's functions. When a site changes its pages, its adapter and its fixtures change together.
- **The script as served:** `served.test.ts` builds the script and runs it after the head the route writes, which `internal/server/testdata/companion-head.user.js` keeps (`go test ./internal/server -run TestCompanionScriptHead -update` writes it again, with `companion-head-safari.user.js`, the head Safari gets from a server on `http://`, without the update lines), as a manager runs it: under Violentmonkey's content world it looks its title up, and in the page's world Tampermonkey gives by default it only shows its line. `browser.test.ts` runs it in Chrome, as a manager's content world, while the page's own scripts try to reach its menu, time its lookups, search its texts and hide or cover its menu. It needs Chrome (`CHROME_PATH`, else the usual install): without one it is skipped, but on CI, where it fails. Chrome resolves no name there, so a page the tests do not serve fails at once, and each DevTools call has 15 seconds.

### French punctuation

French texts set `:`, `;`, `?`, `!` and the inside of `« »` apart with a narrow no-break space (U+202F), written `\u202f`, so that a line never breaks before the sign. After a change of French texts, run from `web/`:

```sh
npx --yes --package=typescript@5.9.3 -- node scripts/french-spacing.mjs
```

- **What it rewrites:** a plain or no-break space before these signs, or after `«`, in the strings of the admin app's French messages (`web/src/i18n/fr`) and of the browser script's (`web/companion/src/i18n/fr.ts`), of the French words of the web player's script (`internal/server/webclient/`), and of the French of each `i18n.Text` and each Go map by language, never code. It then regenerates `webclient.min.js` when the script changed.
- **What it keeps:** a sign with no space before it (`10:30`, `http://`), and a sign a letter or a digit follows, which is syntax rather than punctuation (`Ajoutez :port`).
- **Again:** a second run changes nothing.
- **The checks:** the i18n check (`scripts/i18n-check.mjs`) fails on a French message or a word of the script with a plain or no-break space there, and `TestFrenchSpacing` (in `internal/i18n`) on a Go text; `go generate ./internal/i18n` rewrites the Go texts alone.

## Tests

Some tests need a program or a service, and run only when a variable names it. Without it, they are skipped.

| Tests | Run when |
|---|---|
| Database tests | `POLYFIN_TEST_DATABASE_URL` points to a disposable PostgreSQL database whose role may create databases. |
| Tests that run FFmpeg | `POLYFIN_TEST_FFMPEG` names an `ffmpeg` executable with `ffprobe` beside it. |
| Backup and restore tests | `POLYFIN_TEST_PG_DUMP` and `POLYFIN_TEST_PG_RESTORE` name PostgreSQL 18's `pg_dump` and `pg_restore`. |
| OCR tests | `POLYFIN_TEST_TESSERACT` names a Tesseract executable. They use the data of `POLYFIN_TEST_TESSDATA` when set. |
| The tests that run PostgreSQL's server (`internal/cluster`, `internal/desktop/app`, and the embedded database's in `cmd/polyfin`) | `POLYFIN_TEST_POSTGRES_BIN` names the folder of PostgreSQL 18's server programs. |
| The test of a torrent route's interface going down | `POLYFIN_TEST_TORRENT_INTERFACE` names a dummy interface with an address, with the right to set it down and up (`NET_ADMIN`). |
| SMB share tests | `POLYFIN_TEST_SMB` names a share holding video files (see [SMB shares](#smb-shares)). |
| The check of the web player script's anchors (see [The web player script](#the-web-player-script)) | `POLYFIN_TEST_JELLYFIN_WEB` names a folder of jellyfin-web's built files. Without it, the test only reads the lists. |

- **Databases:** most database tests work in a database of their own, copied from a template database. The template is migrated once and kept for later runs, named `polyfin_template_` followed by a key of the migrations. The migrations' own tests start from an empty database of their own, copied from `polyfin_template_empty`. A few other tests work in a schema of their own.
- **A fast test server:** start the disposable server with `-c fsync=off`, or turn it off on a running one with `ALTER SYSTEM SET fsync = off; SELECT pg_reload_conf();`. Each test database's drop waits for a checkpoint, which otherwise writes every other test database to disk first: with it on, a local run of `internal/jellyfin` spends most of its time waiting. CI's server keeps its data in memory, so it does not wait either.
- **Polyfin Desktop's ports:** `POLYFIN_TEST_POSTGRES_PORT` gives PostgreSQL a port, else the tests take a free one. Both packages read it, so a fixed port needs them tested apart.
- **The desktop app's port:** `POLYFIN_TEST_DESKTOP_PORT` gives the app's tests their listening port, else they take a free one.
- **On CI:** the workflows provide:
  - the database, FFmpeg, `pg_dump` and `pg_restore`, and Tesseract to the test jobs;
  - PostgreSQL's server programs to the Polyfin Desktop jobs;
  - a dummy interface to the torrent route test.

### How the tests run

`make check` runs every package's tests under the race detector (`make test`), the slowest packages first. Then it runs, without the race detector, the time bounds of a large IPTV line-up (`make bounds`).

- The race detector slows that work tenfold.
- Under the race detector, the bounds test gets a tenth of the line-up.

CI runs the tests in four jobs at once:

| Job | Tests |
|---|---|
| `make test-jellyfin-1` | The first half of `internal/jellyfin`, by far the longest package: tests whose name has A to K after `Test`. |
| `make test-jellyfin-2` | The other half of `internal/jellyfin`. |
| `make test-race-1` | The first share of the other packages, balanced with the second by their times on CI. |
| `make test-race-2` | The second share, and every package neither share lists. |

A new package goes to the second share, and a new test of `internal/jellyfin` to the half its name falls in.

### Test times

These four jobs run the tests through `go test -json`, by [gotestsum](https://github.com/gotestyourself/gotestsum), and check each test's time with `scripts/test-times.py`:

- **Over 30 seconds:** a test a pull request adds fails its job, unless `.github/slow-tests.txt` lists it with the reason. Any other test over 30 seconds gets a warning, as every test does outside pull requests: an existing test that a busier runner pushes over the limit fails nothing. A subtest's time counts in its test's.
- **The job's summary:** the tests over 30 seconds, the slowest tests, and the packages whose tests run one after the other. An allowlisted test now under 30 seconds is listed too, so that its line can go.
- **The run's artifacts:** each job keeps `test-times-<job>-<part>`, with go test's events and `durations.tsv`, every test's time. `over-limit.txt` holds the lines the allowlist lacks.

The same check runs on any `go test -json` output. `--base` names the commit whose diff to `HEAD` holds the new tests, which may fail; without it, nothing fails:

```sh
go test -json -race ./internal/lyrics > times.json
python3 scripts/test-times.py --allowlist .github/slow-tests.txt --base origin/main times.json
```

### Tests in parallel

A test calls `t.Parallel()` first, and so does each of its subtests: a package's tests run at once.

- A test that changes state other tests read, such as a package variable, stays sequential and says why.
- So does a test that times waits of a few milliseconds.
- A test that counts goroutines labels its own with `runtime/pprof` labels, and counts those alone. So it runs in parallel too (see `TestPlaysThatGaveUpLeaveNoGoroutineBehind`).
- A test that restores a whole database calls `testdb.LockRestores(t)` after `t.Parallel()`, and runs in parallel: a restore holds thousands of entries of the test server's shared lock table until it commits, and two at once, from any package, overflow CI's (`out of shared memory`). The lock lets one restore run at a time across every test binary.
- A test calling `t.Setenv` or `t.Chdir` cannot run in parallel, and needs no reason.

On a pull request, CI checks the lines it changes in test files with the `paralleltest` and `tparallel` linters: a new test runs in parallel or says why not, and a change inside an older test asks nothing of the rest of its file. A test that stays sequential gives its reason on the line above it, in the comment golangci-lint reads:

```go
// What the test checks.
//
//nolint:paralleltest // swaps the package's clock, which every test reads
func TestSomething(t *testing.T) {
```

`//nolint:paralleltest,tparallel // reason` lets a test's subtests run in turn too. The same check, on the packages of the test files a branch changes:

```sh
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --enable-only paralleltest,tparallel \
  --new-from-rev origin/main ./internal/lyrics/
```

### Panics in tests

A test of what recovers a panic has its fake panic as Go code does, with `panic`, and never through a nil pointer, such as a client's zero value or a service without its database. On Windows, Go recovers such a fault from an exception that Windows dispatches on the goroutine's stack. On a host whose processor state is large, as with the AMX of some of GitHub's Windows runners, that dispatch writes past the end of the stack, and the test binary later crashes in the Go runtime, in any test (golang/go#81238, not fixed in any Go release yet). The same test passes on Linux and macOS.

### Building for 32-bit targets

No image or desktop package is built for 32-bit targets. Polyfin is kept building there, and safe on its playback path, by a CI job that runs beside the others, "32-bit build and playback tests, and 64-bit atomics":

- **Build:** it builds the server for 32-bit ARM (`GOARCH=arm GOARM=7`), and vets every package for 386, tests included. A test's constant past 2^31 where an `int` goes is written `int64(...)`.
- **Tests:** it runs the tests of the playback path as 386 binaries, which the runner runs natively, without FFmpeg: `internal/container`, `source`, `media`, `hls`, `subtitles`, `stremio`, `localfiles`, `remuxdb` and `playback`.
- **Atomics:** it checks every package with one rule of golangci-lint's forbidigo, in `.github/golangci-atomics.yml`: no raw 64-bit function of `sync/atomic`, such as `atomic.AddInt64` or `atomic.LoadUint64`. On a 32-bit target, such a call panics when its value is not 8-byte aligned, as a field after a pointer is not. `atomic.Int64` and `atomic.Uint64` take their place: the compiler aligns them.

A size or offset past 2 GiB is an `int64` on every target, never an `int`; an addon's is decoded as a `stremio.Number64`. The same checks:

```sh
GOOS=linux GOARCH=arm GOARM=7 go build ./...
GOOS=linux GOARCH=386 go vet ./...
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --config .github/golangci-atomics.yml ./...
```

`GOARCH=386 go test ./internal/playback` runs the tests on Linux on amd64; elsewhere, build them with `GOOS=linux GOARCH=386 go test -c` and run them in a `linux/386` container.

### Password and key costs in tests

The tests of `internal/accounts`, `internal/admin`, `internal/backup` and `internal/jellyfin` hash passwords and derive backup keys at a small fraction of the server's cost.

- Their `TestMain` sets it with `accounts.LowerPasswordCostForTests` and `backup.LowerKeyCostForTests`, which panic outside a test binary.
- Another package's tests can call them the same way.
- Under the race detector, the server's cost takes about a quarter of a second for each password, and two seconds for each backup key.
- A password hash records its cost, so it verifies the same way at either cost.
- A backup does not, so a backup sealed in such a binary opens only there.

### SMB shares

The SMB share tests run when `POLYFIN_TEST_SMB` names a share holding video files, with its user and password in the address: `smb://user:password@host:port/share/folder`.

- The user must be allowed to write there: the change notification test adds, renames and removes files in a folder of its own, removed after.
- CI does not run them.
- WebDAV folders are tested against a server in the tests themselves.

### The image

`make image-check` builds the image and checks the version it prints.

`make image-health` then starts it against the PostgreSQL of `IMAGE_DATABASE_URL`, and waits for its health check to report it healthy, as CI does. By default, `IMAGE_DATABASE_URL` is the host's PostgreSQL on port 5432, with the user, password and database `polyfin`.

`make image-health-embedded` starts the same image with `POLYFIN_DATABASE=embedded` and its own database, as CI does too: it must become healthy, stop cleanly at `docker stop` so that the next start needs no recovery, and recover after `docker kill`.

The image's FFmpeg comes from an archive the Dockerfile downloads for each platform, and checks against its SHA-256. CI keeps those archives in its cache, so that an outage of the download fails no run, and builds with them; `make image-check FFMPEG_ARCHIVES=<folder>` does the same with a folder `scripts/ffmpeg-archives.sh fetch <folder>` filled.

The FFmpeg for NVIDIA drivers older than 610 is built from the same archive's build recipe by `scripts/ffmpeg-nvenc13.sh`, with the workflow `ffmpeg-nvenc13`. The recipe's commit is recorded in `scripts/ffmpeg-nvenc13.pin`, beside the release tag the Dockerfile's archive comes from. The workflow builds nothing when the Dockerfile names another tag, or when the recipe's repository answers another commit for the tag. So, when the Dockerfile's FFmpeg changes:

1. Run `scripts/ffmpeg-nvenc13.sh recipe-commit`: it asks the recipe's repository, and prints the new tag and its commit.
2. Read what the recipe changed since the commit recorded before, then put the two lines in `scripts/ffmpeg-nvenc13.pin`, in the same pull request as the Dockerfile's change.

### Updates from older releases

`make upgrade-check` tests updating to the image `make image-check` built from older releases, as their users update. It needs Docker, and network access to pull the releases' images. It runs `scripts/upgradecheck` for each release, with the embedded database and with an external PostgreSQL 18, through these steps:

1. **The release:** its published image starts on an empty database and an empty data volume. 0.71 and 0.72 ran the embedded database from their `aio` image, which the check runs in their place.
2. **The data:** the release makes it through its own APIs, as the admin app and Jellyfin's apps would:
   - the setup, in French, and settings changed from their defaults;
   - a group with its own settings, and three users: one in the group, one with her own settings and a hidden library, one disabled;
   - a home videos folder and a music folder, of tiny files the candidate's FFmpeg makes;
   - three playlists, a collection, and two home rows, one of them turned off by a user;
   - played and favorite marks, a resume point, and a user's display preferences.
3. **The facts:** the check reads them back through the same APIs, and checks that the release kept what it was asked to.
4. **The update:** `docker stop` stops the release, then the candidate starts on the same database and data volume, and must become healthy.
5. **The checks:** every migration the candidate ships is in `schema_migrations`, with its checksum, and the candidate answers the same facts:
   - sign-ins, and the devices and admin session signed in before the update;
   - the server's identity and settings;
   - the users, the group, and the libraries with their items' identifiers;
   - the playlists in their order, the collection and the home rows;
   - what users did, the display preferences, and the status of a few routes.

A failure names the release, the database, the step and the check. Then it lists each fact that differs, with what the release answered and what the candidate answers. When a check cannot read its facts, the end of the server's log follows.

```sh
make image-check
make upgrade-check                              # from the releases below
make upgrade-check UPGRADE_FROM=0.88.0,latest   # from others
go run ./scripts/upgradecheck -help             # every option, such as -databases embedded or -keep
```

- **The releases:** 0.71.0, the first with an embedded database and the oldest database a single-container server can hold; 0.80.0 and 0.85.0, further along the migrations; and `latest`, the newest release tag of the remote `origin` other than the candidate's version. `defaultFrom` in `scripts/upgradecheck/main.go` lists them.
- **Time:** each update takes about 12 seconds, and four run at once (`-parallel`).
- **Before a release:** `make image-check upgrade-check VERSION=<version>` builds the release's image, then updates to it from the releases above, the latest being the one before it.
- **A change on purpose:** when the candidate answers a fact otherwise on purpose, such as a route's status, change what the check reads in `scripts/upgradecheck/checks.go`, in the same pull request, and say so in the release notes under **Upgrading**.
- **Left out:** movies and shows folders, whose titles the metadata addons would have to match online; addons, IPTV sources and torrents; Polyfin Desktop; and the other platform, as the check runs the images of the machine's own.

### A synthetic Xtream Codes provider

This serves a synthetic Xtream Codes provider until interrupted, to try Polyfin by hand with a large line-up:

```sh
POLYFIN_SYNTHETIC_XTREAM=1 go test -run TestServeSyntheticXtream -v -timeout 0 ./internal/iptv
```

| Variable | What it sets | Default |
|---|---|---|
| `POLYFIN_SYNTHETIC_XTREAM` | The number of channels, 54,000 for `1`, with a third as many movies and a twentieth as many series. `library` gives the large library of the bench below. | Unset: the test is skipped. |
| `POLYFIN_SYNTHETIC_XTREAM_SEED` | With `library`, the seed its series lengths and guide are drawn from. | `1` |
| `POLYFIN_SYNTHETIC_XTREAM_ADDR` | The address the provider listens on. | `127.0.0.1:0` |

### The large-library bench

Before each minor release, `docs/scripts/bench/bench.mjs` replays what the web player asks for its home page, its live TV guide and its search, against a library of 8,111 movies, 8,267 series with 1.15 million episodes and 2,360 channels with four days of guide. It fails when a screen is slower than its budget. CI does not run it. `docs/scripts/bench/README.md` tells how to run it.

## Jellyfin fixtures

Jellyfin API responses are checked against the JSON structure of a real Jellyfin 12.4 server, the version Polyfin speaks and whose jellyfin-web the Dockerfile ships. They are recorded in `internal/jellyfin/testdata/jellyfin-12.4/`.

`scripts/jellyfin-fixtures.sh` records them again in one run. It requires Docker, curl, jq, `ffmpeg` and `ffprobe`, and network access for TMDB's metadata and the plugin catalog.

- **Server:** it starts a disposable Jellyfin container from the Dockerfile's image, sets it up, records every answer, then removes it.
- **Inputs:** the playback profiles in `playback/profiles/` are not recordings. The script reads them and leaves them as they are.
- **Another version:** change `version` and the image digest at the top of the script, record, then point `jellyfinFixtures` in `internal/jellyfin/playback_test.go` and the fixture paths of `internal/media` and `internal/playback`'s tests to the new directory.

Most fixtures keep shapes only: values are replaced by their type. `values/items.json` keeps real values, for the fields whose value depends on the item's type, the user's permissions or the request, such as `Type`, `MediaType`, `IsFolder`, `CanDownload` and `CanDelete`. It holds each kind of item Polyfin serves too, in its details and in a listing, for a user allowed to download and one who is not; `scripts/jellyfin-fixtures-values.sh` lists the fields and why apps read them. `TestItemValuesMatchJellyfin` compares Polyfin's answers for the same kinds field by field. A difference fails it unless the test lists it: in `parityGaps` when Polyfin keeps it on purpose, with the reason, and in `parityOpen` while it waits for a decision.

## Continuous integration

`.github/workflows/ci.yml` runs on pull requests, on pushes to `main` and release tags, each night, and when run by hand. Its first job, "Decide what this run tests", chooses the others:

- **Drafts:** a pull request is opened as a draft, whose runs skip every job. CI runs once it is marked ready for review, and on each push after.
- **Pushes to a pull request:** a push cancels the run of the push before.
- **Documentation only:** a pull request that changes only documentation runs nothing more. Documentation means `docs/`, the Markdown files at the top of the repository, the issue, discussion and pull request templates, and the website's workflow. The website's workflow checks and builds the changes to `docs/`, `README.md` and `CONTRIBUTING.md` (see [Website](#website)).
- **macOS:** pull requests skip the macOS jobs. GitHub has few macOS runners, and a job that waits 15 minutes for one fails. They run on pushes to `main`, on release tags, each night and when CI is run by hand.
- **Nightly:** each night at 03:17 UTC, a full run tests `main`, the macOS jobs included. GitHub may start a scheduled run hours late, or drop it when Actions is busy. Running CI by hand on `main` runs the same jobs.

A push to `main` runs nothing more when its pull request's last run tested its tree, and passed.

- The merge set `main` to a commit with the tree of the pull request's head.
- That head descends from `main`'s commit before the push.
- So the pull request's run, which tested the head merged into an earlier `main`, tested this very tree.
- Any doubt, an error of GitHub's API among them, makes a full run.

How the jobs are set up:

- **Go caches:** Go's build and module caches are restored from `main`'s latest run. Only runs on `main` save them, each under a key of its own, so that the next runs start from the latest build. A job's leg with no cache of its own, such as a new leg of a split job, starts from another leg's on the same system.
- **PostgreSQL:** in the Linux test jobs, the tests' PostgreSQL keeps its data in memory.
- **Image tools:** in the Linux test jobs, `pg_dump` and `pg_restore` are the image's, from the Dockerfile's `postgresql-client` stage. Their FFmpeg comes from its `ffmpeg` stage.
- **Tesseract:** the race jobs keep the Tesseract packages apt fetches in a cache, keyed by their checksums, as Ubuntu's mirror sometimes sends them at a few kB/s. A cached package without the checksum apt expects is fetched again, and a cached set that fails to install is fetched in full.
- **Windows:** the Windows tests run in two jobs, balanced by the packages' times on the Windows runner. `internal/playback` and the smaller packages run in one, `internal/localfiles` and `internal/hls` in the other.
- **Polyfin Desktop's packages:** `.github/workflows/desktop-package.yml` builds each package, then installs and smokes it. The CI workflow calls it for each package, so that each test waits for its own package only. Every package embeds the admin app one Linux job builds, through the scripts' `SKIP_WEB=1`: `npm ci` alone takes about a minute and a half on Windows on Arm.
- **The web player script's anchors:** the job that takes Polyfin Desktop's files from the image checks them in its jellyfin-web, in about 2 seconds (see [The web player script](#the-web-player-script)).
- **The admin app's bundle:** after the build, `npm --prefix web run check:bundle` fails when the JavaScript the first page loads, the entry file with the files it imports, passes its gzip budget, or when one file holds the messages of more than one language. The budget is in `web/scripts/check-bundle.mjs`; raise it on purpose, in the change that needs it.
- **The browser script:** `npm --prefix web test` runs its tests (see [The browser script](#the-browser-script)).
- **Updates from older releases:** `.github/workflows/upgrade.yml` builds the native image and runs `make upgrade-check` (see [Updates from older releases](#updates-from-older-releases)). It runs on pull requests that change a migration or the check itself, on each push to `main` but of documentation, and when run by hand, which may name the releases to update from. Drafts skip it, as they skip CI.

## Following Silo

Polyfin answers Silo's apps from Silo's contract, and from the rules its apps apply, at the commits [`internal/silo/followed.json`](../internal/silo/followed.json) records (see [Silo's apps](silo-apps.md#the-contract-followed)).

Each Monday, and when run by hand, the workflow `.github/workflows/silo-follow.yml` runs `scripts/silofollow`. It compares that record with the main branches of Silo-Server/silo-server, silo-apple and silo-android, keeping none of their code:

- **In the contract:** the operations Polyfin's routes serve (`silo.Operations`), with their parameters, request bodies and answers, through the schemas they name. It leaves out descriptions, summaries and examples.
- **In each app:** the files the record lists, through GitHub's compare API.

What the workflow does:

- When something changed, it opens the issue "Silo changed since the commits Polyfin follows", labelled `clients`, with the report. If that issue is open already, it updates it.
- When nothing changed, it does nothing.
- On an error, it fails.
- Its token may only read the repository and write issues.

```sh
go run ./scripts/silofollow                                 # the report for today's main branches
go run ./scripts/silofollow -ref silo-apple=<commit>        # another commit of a repository
DRY_RUN=1 GH_REPO=moodiness/polyfin scripts/silofollow/issue.sh report.md   # what the workflow would open or update
```

| Exit code | Meaning |
|---|---|
| 0 | Nothing changed. |
| 1 | Something changed. |
| 2 | An error. |

- `go run` turns every failure into 1, so the workflow builds the tool first.
- The tool reads `GITHUB_TOKEN` or `GH_TOKEN` when set.
- It waits out GitHub's rate limit, for up to 15 minutes. Without a token, GitHub's 60 requests an hour are enough for a run.

To follow new commits, once the issue is read:

1. Read the app files that changed, and the rules of `internal/silo/silotest` that cite them. Change the rules and Polyfin's answers where the apps changed, citing the code. A rule citing a new file adds its path to the app's `files` in the record.
2. Read the contract's changes, and change Polyfin's answers where they need it.
3. In `followed.json`, set each `commit` to the one read, the report's "now at". Set the contract's `sha256` to the new file's, which system info gives the apps as `contract_digest`: `curl -sL https://raw.githubusercontent.com/Silo-Server/silo-server/<commit>/contracts/api/v2/openapi.json | shasum -a 256`.
4. Run the tool again. It fails when a listed file is not in its app at the commit recorded, or when the SHA-256 is not the contract's.
5. Close the issue. The next change opens a new one.

## Website

The [website](https://moodiness.github.io/polyfin/) is built with [VitePress](https://vitepress.dev/) from `docs/`.

- Each page of this documentation is one of its pages, under `/docs/`. The sidebar follows the sections of the [documentation's index](README.md).
- Links that leave `docs/` open the file on GitHub.
- The landing page is `docs/index.md`, drawn by the theme in `docs/.vitepress/theme/`. Its videos are in `docs/public/videos/`.
- VitePress 1 asks for Vite 5, whose development server has security advisories fixed only in Vite 6.4.3. `docs/package.json` overrides it with Vite 6. The override can go once VitePress asks for a fixed Vite.
- Pages follow the [documentation style guide](../CONTRIBUTING.md#writing-the-documentation).

```sh
npm --prefix docs ci
npm --prefix docs run dev       # the website on http://127.0.0.1:5173/polyfin/, with hot reload
npm --prefix docs run build     # fails on a link to a page that does not exist
npm --prefix docs run check     # anchors (GitHub and site slugs), old anchors and redirects, wording, Settings paths
npm --prefix docs run format    # formats the website's configuration, theme and scripts, and the landing page
```

CI checks and builds the website for each pull request that changes `docs/`, `README.md`, `CONTRIBUTING.md`, `web/src/i18n/en/nav.ts` or the website's workflow. Each push of such a change to `main` publishes it on GitHub Pages (`.github/workflows/pages.yml`).

## Polyfin Desktop packages

This section is for contributors who run Polyfin Desktop from source, build its packages or sign its releases. For using the app, see [Polyfin Desktop](desktop.md).

For development and tests, these variables change where the app runs from. The server never reads them.

| Variable | What it does |
| --- | --- |
| `POLYFIN_DESKTOP_INSTALL_DIR` | Install folder to run the programs from, instead of the app's own. It holds `polyfin` (`polyfin.exe`), `postgresql/bin`, `postgresql/lib`, `postgresql/share`, `jellyfin-web` and `fonts`, as the packages lay them out |
| `POLYFIN_DESKTOP_DATA_DIR` | Data folder, as an absolute path, instead of the system's usual place |
| `POLYFIN_DESKTOP_DATABASE_PORT` | Port of the database, instead of a free one |
| `POLYFIN_DESKTOP_TOOLS` | JSON file of the FFmpeg downloads, instead of the pinned ones: a local server's, for tests |

The other variables, such as `POLYFIN_LISTEN`, reach the server as they are.

`polyfin-desktop -headless` runs the app without the icon, the browser and the login item, and logs to the terminal too. It runs until it is interrupted or `-quit` quits it.

`scripts/desktop-smoke.py` checks that quitting leaves no process. CI runs it on Linux, Windows and macOS. It starts the app twice, with:

- a data folder of its own;
- a local server for FFmpeg;
- a proxy that refuses every request for outside.

It quits the app with `-quit`, except the first start on Linux and macOS, which it interrupts. On Windows, it runs the build without a console, as the packages do:

- the second start runs with the icon, which must show when explorer.exe runs in the session;
- otherwise the app must log that it runs without the icon;
- `DESKTOP_SMOKE_NO_TRAY=1` expects that log even with explorer.exe. CI sets it on Windows on Arm, whose runners' sessions refuse every notification icon, x64 programs' included.

See [Commands](#commands) to build the server and the admin app. The app itself builds with `go build ./cmd/polyfin-desktop`, which needs cgo on macOS, for the menu bar.

### Building the packages

The scripts of `scripts/packaging` build the packages into `dist/packages`, as CI does. They use the version in `VERSION`, or `dev` without one. Each needs Go, Node.js for the admin app, Python 3 and Docker:

| Script | Builds | Where |
| --- | --- | --- |
| `macos.sh arm64`, `macos.sh x64` | The `.dmg` for Apple silicon or Intel | On a Mac |
| `windows.sh x64` | The Windows x64 installer, with NSIS | On Linux or macOS |
| `windows.sh arm64` | The Windows arm64 installer, with NSIS | On Windows on Arm, in Git Bash |
| `linux.sh amd64`, `linux.sh arm64` | The `.deb` and the AppImage | On Linux or macOS |

Each takes PostgreSQL 18 from a pinned build:

| System | PostgreSQL build |
| --- | --- |
| Windows x64, macOS | EnterpriseDB's binaries, which postgresql.org links |
| Linux | A build from PostgreSQL's source made by `postgresql-linux.Dockerfile`, on Ubuntu 22.04 with ICU, which runs from any folder |
| Windows on Arm | A build from the same source by `postgresql-windows.sh`, as EnterpriseDB makes none |

For Windows on Arm, `postgresql-windows.sh`:

- applies PostgreSQL's upstream change for Visual Studio on Arm (`postgresql-msvc-arm64.patch`);
- builds with Meson and Visual Studio 2022's ARM64 build tools, with ICU's own ARM64 build and zlib;
- puts Visual Studio's runtime beside the programs;
- then makes a cluster with ICU, and restores a backup made with `pg_dump`.

`windows.sh arm64` runs it, and keeps the build in `dist/packaging/postgresql-windows-arm64` while its inputs stay the same. It needs:

- Visual Studio 2022 with the ARM64 build tools;
- a native Perl, such as Strawberry Perl;
- Ninja and NSIS, as GitHub's `windows-11-arm` runners have them;
- Docker, only when `POLYFIN_DESKTOP_FILES` names no folder made by `files.sh`.

jellyfin-web and the fonts come from the Docker image's stages, through `files.sh`. On a Mac without Docker, give `POLYFIN_DESKTOP_FILES` the folder that `files.sh` made elsewhere. `POLYFIN_DESKTOP_FILES_CACHE` names a buildx cache its build takes its layers from and keeps them in, as CI's `type=gha,scope=desktop-files`. Every download is checked against its checksum, and kept in `~/.cache/polyfin-packaging`.

`scripts/packaging/test.sh <package>` tests a package on the system it is for:

1. it installs or opens the package, and checks what it holds;
2. it runs `desktop-smoke.py --installed` on the installed app, which then finds its programs itself;
3. it removes the package.

- **CI:** it runs on Windows, macOS and Linux runners for every package, before a release gets them.
- **On Windows:** it also checks that the version info of `polyfin.exe` and `polyfin-desktop.exe` is the package's. `windows.sh` adds that info, with Polyfin's icon, using go-winres.
- **It changes the system it runs on:** run it on a throwaway machine or container.

### The release signing key

The release workflow signs each release's manifest with the private key in the secret `POLYFIN_RELEASE_SIGNING_KEY`, kept in the repository's environment `release`.

- **Renewal:** `.github/workflows/desktop-manifests.yml` renews the manifests of the 10 latest releases every Monday with that key, each only once its signature checks.
- **Tool:** both workflows use `cmd/polyfin-release-sign`.
- **Public keys:** the app carries the two public keys of `releaseKeys`, in `internal/desktop/update/manifest.go`.
- **Environment:** three jobs read the key, and each names the environment `release`: the release's `Check the release signing key`, which runs nothing else, its job that signs the manifest, and the renewal. The environment accepts the tags `v*` and the branch `main` only, so a job that does not name it, or a run of another branch, never gets the key.

A release stops at its job `Check the release signing key` while the secret is missing, or while its public key is not one the app carries. The packages it would publish could never be installed by an update.

Once, on a computer you trust, before the first release with signed manifests:

1. Make two key pairs: `go run ./cmd/polyfin-release-sign keygen -out release.key`, then `go run ./cmd/polyfin-release-sign keygen -out spare.key`. Each writes its private key to the file, readable by you only, and prints its public key.
2. Put both public keys in `releaseKeys`, separated by a comma, and commit them.
3. Store the signing key as the environment's secret: `gh secret set POLYFIN_RELEASE_SIGNING_KEY --env release < release.key`, or paste the file's line under the repository's Settings › Environments › release. Then remove `release.key`, or keep it offline.
4. Keep `spare.key` offline, never in the repository's secrets.

`polyfin-release-sign` also checks keys and manifests:

- `go run ./cmd/polyfin-release-sign key`, with the secret's value in `POLYFIN_RELEASE_SIGNING_KEY`, checks a key and prints its public key;
- `verify -in <manifest> [packages]` checks a manifest as the app does.

To change the signing key, such as when it may have leaked:

1. Store `spare.key` as the secret.
2. Make a new spare with `keygen`.
3. Put its public key in `releaseKeys`, in place of the old signing key's.
4. Release.

Apps of earlier releases accept the spare's signatures, as they carry its key. The new release no longer accepts the old key; apps that do not update meanwhile still accept it.

GitHub stops the scheduled workflows of a repository without activity for 60 days. Run the `Polyfin Desktop manifests` workflow by hand then, before the manifests expire.
