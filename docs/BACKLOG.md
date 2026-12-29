# usql-site backlog

This file records the planned work for the site. Each item names the files it
touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three rules
govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status in
that heading, as in `## W1. Publish the site at usql.app: Done`. The statuses
in use are `Done`, `Dropped` and `Superseded by Wn`. A heading with no status
is open.

These numbers are separate from the `W` numbers of usql. A reference to an
item of usql names the repository, as in "usql's W83".

## W1. Publish the site at usql.app

`.github/workflows/site.yml` runs the local check on every push and pull
request, and publishes `dist/` to GitHub Pages from `main`. `public/CNAME`
holds `usql.app`. A maintainer must:

1. Turn on GitHub Pages for `xo/usql-site`, with "GitHub Actions" as the
   source.
2. Set the variable `PAGES_ENABLED` of the repository to `true`.
3. Point the DNS of `usql.app` at GitHub Pages, and turn on HTTPS.
4. Remove the old site from Netlify.

Open question 1 of [PLAN.md](PLAN.md) asks whether GitHub Pages is the right
host.

## W2. Generate the reference pages from usql: Done

The reference pages list what usql has: the options of the command line, the
meta commands, the settings, the print options, the variables, the
environment variables and the keys of `config.yaml`. `cmd/gen`, which
writes the schemes of W9, will write them as JSON to `src/data/generated/`,
and Astro pages under `src/pages/reference/` will draw them with
`StarlightPage`. The pages are not in the editor, because nobody edits them.

`go.mod` pins the release of usql that the site documents, as usql pins
dburl. usql must export the lists first. The options are in package main
(`cmdline.go`), and the names of the settings are unexported in
`env/list.go`. Open question 4 of [PLAN.md](PLAN.md).

The maintainer decided on 2026-11-29 that usql exports the lists, and that
the site pins usql in `go.mod` (D7). usql exports them from packages that
link no driver: `cmdline.Options` for the options of the command line,
`help.Sections` of `metacmd/help` for the meta commands, and
`env.HelpSections` and `env.HelpEnviron` for the settings, the print
options, the variables, the settings of `\chart`, the named connections and
the environment variables. `cmd/gen` writes `reference-options.json`,
`reference-commands.json`, `reference-settings.json` and
`reference-environment.json` to `src/data/generated/`, and
`TestReferenceIsCurrent` fails when one is out of date. The Astro pages of
`src/pages/reference/` draw them with `StarlightPage`, and are not in the
editor. Each item has an anchor, and `src/lib/reference.mjs` makes the link
check fail on a link to an anchor that does not exist.

When usql pushes the commit that holds the export, move the pin of usql in
`go.mod` to it, run `go mod tidy` and `go run ./cmd/gen`. Until then, the
site builds only with a `go.work` that uses a checkout of usql.

## W3. Sign in to the editor with GitHub

`cms/config.yml` has `base_url: __AUTH_URL__`, and `scripts/prepare.mjs`
fills it from `CMS_AUTH_URL`. It needs a GitHub OAuth application of the `xo`
organization, and a service that exchanges its code for a token, such as
`sveltia/sveltia-cms-auth`. Set `CMS_AUTH_URL` in the workflow when the
service exists. Until then, an editor signs in with a token. Open question 2
of [PLAN.md](PLAN.md).

## W4. Record against database servers: Done

A script names the variables that it needs, such as `USQL_SITE_PG`, and
`files:` writes them into the `config.yaml` of the temporary home as named
connections. The recording then types `usql pg`, and shows no address.
`docs/RECORDING.md` lists the variables. The recordings `connect`,
`postgres`, `mysql` and `passwords` use PostgreSQL 18 and MySQL with the
northwind fixture of dbrun. The step `secret:` types the value of a variable
at the password prompt, which does not show it.

The example URLs of the pages of PostgreSQL, MySQL and SQL Server were run
against their servers on 2026-11-27. The named instance form of SQL Server,
and the pages of Oracle and ClickHouse, were not run.

## W5. Show the chart of a recording: Done

The player draws text and no images. A chart page shows the recording of the
typing, and the chart as the SVG file that the same session writes with
`\chart file=`. Two changes:

1. usql: `\chart file=` must work when the terminal draws no images. Today
   `doExecChart` in usql's `handler/handler.go` checks for an encoder before
   it reads the options, and stops with "graphics not supported". Until it
   is fixed, a chart script writes an `init.sql` with `\uset quiet on` and
   `\uset term_graphics kitty`, as `docs/RECORDING.md` says. When usql
   fixes it, remove that `init.sql` from the chart scripts, and the notes
   about the current release from the chart pages.
2. `cmd/record`: `keep:` copies files from the temporary home to
   `public/charts/<name>/` after the recording. Done.

usql dbe1cea writes `\chart file=` with no terminal graphics. The chart
scripts have no `init.sql`, and the chart pages have no note about the
release.

## W6. Charts from a Vega-Lite file: Done

usql reads the directory `charts.path` at startup, and no command uses it.
The guide "Charts from a Vega-Lite file" waits for usql to draw a chart from
a file in that directory, with the result of a query as its data.

On 2026-11-29 usql added `\chart spec=NAME`, which reads `NAME`,
`NAME.json` or `NAME.vl.json` in `charts.path` and sets its data to the rows
of the query. The page `charts/vega-lite` shows it, with the recording
`chart-vega-lite` and two SVG charts.

## W7. Pin the usql of the recordings: Done

`recordings/usql-version` holds the version of usql that the recordings use,
and `cmd/record` stops when `usql --version` on the `PATH` prints another
one. Record every script again for each release with
`go run ./cmd/record -all`. Once W2 pins usql in `go.mod`, take the version
from there.

## W8. Write the guides of the plan: Done

The pages of [PLAN.md](PLAN.md) that are not written yet. Take each from the
README of usql, run every command in the release, and add a recording where
the plan says so.

On 2026-11-27, three agents wrote 14 guides and 10 recordings, with a build
of usql main at 85d27b9 that held the SQLite and DuckDB drivers. What is
left:

- Databases in Kubernetes. It needs a cluster to run the commands against.
- Charts from a Vega-Lite file, which waits for W6.
- The recipes.
- The command line options that the guides leave out, such as `-1`, `-o`,
  `-U` and `--dump`, until the move of usql to ox (usql's W83) is released.
- The parts that the bugs of W14 hid, once usql's fixes are released:
  `\copy` with named connections, the `DRIVER PARAMS` form of `\c`, and
  `\dn` and `\d` of an index on DuckDB.

A second round on the same day wrote Passwords, with recordings against
PostgreSQL and MySQL (W4), and five chart pages with eight SVG charts (W5).

On 2026-11-29 one agent wrote Databases in Kubernetes, which it ran on a
kind cluster, the four recipes with two recordings, the command line
options of usql's W83 in the guides, and the parts that W14 hid. The same
day, the page "Charts from a Vega-Lite file" was written (W6). The
Kubernetes guide shows no command for a lost forward, for the operators, or
for `\k --context`, because these were not run.

The recorder types each key on its own, so a script cannot type a key that
sends more than one byte, such as Up. The line-editing recording uses
Ctrl-P.

## W9. A page for each database: Done

`cmd/gen` writes `src/data/generated/schemes.json` from the registry of the
release of dburl that `go.mod` pins, as usql's `gen.go` makes the README
tables. `TestSchemesAreCurrent` fails when the file is out of date.
`src/lib/schemes.mjs` draws two directives from it: `::schemes{name="..."}`,
the schemes, aliases and drivers of one database, and `::databases`, the
table of every database. `src/content/docs/databases/` has the list, and a
page with an example URL for PostgreSQL, MySQL, SQLite, SQL Server, Oracle,
DuckDB and ClickHouse. A page for another database is a new Markdown file
named by its dialect, as `docs/CONTENT.md` says.

The example URLs of the pages of a server were not run against a server.
usql read each of them and chose the right driver, and the connection was
refused. Run each against its server when W4 has them.

## W10. Tabs for each system: Done

`:::tabs`, with one `::::tab[label]` section for each tab, is drawn by
`src/lib/tabs.mjs` with the markup and the look of Starlight's Tabs
component. `src/scripts/tabs.ts` switches the tabs. The editor component in
`cms/editor.js` holds a list of tabs, each with a label and its Markdown.

`:::tabs{sync="key"}` keeps the choice of the reader for every tabs with the
same key, on the page and on the next pages, in the storage of the browser.
A short script in the tabs opens the saved tab before the page shows. The
install page uses `sync="install"`.

## W11. Move the guide of the README to the site

Once the guides are on the site, the README of usql can shrink to an
introduction, the install commands and a link to usql.app. A maintainer
decides it in usql. Open question 3 of [PLAN.md](PLAN.md).

## W12. Release notes: Done

`go run ./cmd/gen -releases` reads the releases of usql from GitHub and
writes `src/data/generated/releases.json`. It is the only mode of `cmd/gen`
that uses the network. `::releases`, on the page `project/releases`, draws
them. The notes are Markdown, and the plugin draws them safely: raw HTML
shows as text, an image becomes a link, and a link keeps its target only
when it is http, https or mailto. `src/lib/releases.test.mjs` checks these
rules, and `scripts/precommit.sh` runs it.

Run `go run ./cmd/gen -releases` after each release of usql. The workflow
does not run it yet.

## W13. Check the links: Done

`starlight-links-validator` runs in the build, so that a link to a page that
does not exist, or to a heading that a page does not have, stops it. A link
to a file of `public/` passes. `astro.config.mjs` excludes `/admin/`, which
`scripts/prepare.mjs` makes.

## W14. Fix the usql bugs found while writing the guides: Done

The agents that wrote the guides of W8 found these with usql main at
85d27b9. On 2026-11-27 they were fixed in usql, each with a test, and the
fixes wait in usql's checkout for a maintainer to commit them. usql's
`docs/RELEASE.md` lists them under "Fixes found while writing usql.app":

- `\copy` with named connections, and `\c DRIVER PARAMS`.
- A bare path that does not exist, which created an empty SQLite file.
- `-W` with a named connection.
- `\set ON_ERROR_STOP`, the `\pset format` error, `\gset` exit codes, and
  the prompt escape `%x`.
- `\timing` lost after `\i` and `init.sql`, the error of the last statement
  of `init.sql`, and `\i` that printed its error twice.
- `\begin -read-only` on SQLite, which is now an error.
- `\pset timezone`, which moved a date.
- Stale row counts on SQLite, and the scale of a DuckDB decimal.
- `\chart bg=`, and a NULL in a series of `\chart`.
- `\dnS` on DuckDB. dbmeta v0.50.1 fixed the other gaps of `\d` and `\dn`
  on DuckDB.

What is left:

1. dburl: `file:` with an absolute path that does not exist opens the
   directory above it as PostgreSQL, so it does not create a SQLite file as
   usql's README says. The dburl session confirmed it on 2026-11-27, and a
   maintainer decides the fix, because it changes how a bare path resolves
   too.
2. usql: an error of a meta command starts with the name of the driver, as
   in `error: sqlite3: \chart: graphics not supported in terminal`, and the
   error of `\chart file=` comes after `writing to` was printed.
3. usql: a meta command after a failed statement resets the exit status of a
   script.
4. usql: a `\o` in a file of `\i` is lost when the file ends.
5. usql: `\chart file=` needs a terminal that draws images (W5).

On 2026-11-29 the five items left were checked against usql 0.0.0-dbe1cea,
and each is fixed. dburl v0.59.0 holds D75, and `go.mod` requires it. The
agent that wrote the last guides found four more, and usql fixed them the
same day: `-1` without `on_error_stop`, `-W` at the end of the input, the
name of a missing file of `-f`, and `\conninfo` after `\c sqlite3 FILE`.
On DuckDB, `\dt` lists the tables of every schema, not only those of the
search path. dbmeta confirmed that its DuckDB model does not fill `Visible`
yet, and the describe page states the behavior as it is.

The missing top border with `\t` and `\pset border 2` is not a bug: psql
18.7 draws the same, and tblfmt matches it. A SQLite `timestamp` that prints
in the time zone of the machine is not a bug either: dburl's D67 sets
`_loc=auto` on purpose, and `?_loc=UTC` in the URL keeps UTC.
`\uset term_graphics bogus` is accepted on purpose, as none.

## W15. Play the recordings in ghostty-web: Done

The maintainer chose on 2026-11-29 to replace asciinema-player with a player
of the site's own, `src/scripts/cast.ts`, which draws the terminal with
ghostty-web (D8). `test/` is a Go module of its own with a browser test,
`test/recordings_test.go`. It opens each page that has a recording in a
headless Chrome with chromedp, plays every recording, and reads the screen
from the buffer of ghostty-web. `.github/workflows/site.yml` runs it. The
step passed on GitHub on 2026-11-29, in 57 s for every recording.

## W16. Drop the workarounds for ghostty-web 0.4.0

`src/scripts/cast.ts` works around four faults of ghostty-web 0.4.0:
`reset()` keeps the old rows, `open()` takes the focus, the terminal takes
every wheel event, and a change of the font size draws the canvas at a pixel
ratio of 1. When a release of ghostty-web fixes one, remove its workaround
and run the browser test in `test/`.

## W17. Follow the layout of chromedp.dev: Done

The maintainer asked on 2026-12-02 for the changes to the layout that the site
of chromedp made after it started from the same layout:

- The bar at the top shows the full logo of usql, from `usql.svg` of
  `xo/usql-logo`, in place of the title. The letters of that file are text in
  the fonts Ubuntu Mono and Noto Mono. `src/assets/logo.svg` is the same logo
  with the letters as paths, so that it needs no font (D6).
- The home page has the sidebar, the menu of a small screen and the columns of
  the other pages. Its "Next" link goes to Install.
- The logo of the home page is 10rem wide at most on a phone.
- The table of contents at the right is 14rem wide, and the column of the
  content is 50rem wide.
- The player has the controls of the player of chromedp, a window around the
  terminal, and a choice of speed.
- The code blocks have the theme `one-dark-pro`.
- The README opens with the logo, the links to its sections and the badges.

The site of chromedp also colors its Go code with transit. The maintainer
asked for the same on 2026-12-02, and D9 records it.

## W18. Record in a terminal that draws Kitty images: Done

The maintainer asked on 2026-12-02 for recordings that show the images of
usql, its logo and its charts, as in Ghostty. `cmd/record` writes the output
to a terminal of libghostty-vt, through `go.mitchellh.com/libghostty`, which
answers the queries of usql as Ghostty does. A Kitty image becomes a
sequence of its own in the recording, and `src/scripts/cast.ts` draws it
over the terminal (docs/RECORDING.md). `scripts/record.sh` builds
libghostty-vt and runs the recorder with the build tag `ghostty`.

In the same change:

- The player is drawn as a terminal window, with the title that the output
  sets. bash in the recorder sets it to the command that runs.
- A script names `downloads`, the files of its example, and the page of the
  recording links to them.
- The chart recordings draw each chart in the terminal, then write its SVG
  file.
- The main buttons and the accent are the blue of the `*` of the usql logo,
  and the home page shows its title only to screen readers.
- usql moved to transit v0.8.0 (usql a21d3d6), and the recordings were made
  again with it.

## W19. A demo of usql in the browser

The maintainer asked on 2026-12-11 for a demo on the site that runs usql in
the browser, in a build of the hail shell, with the sqlite3wasm driver and no
other, and two databases that the page loads. The maintainer decided that
hail links usql into one Go build of its shell (usql's D9).

The work:

- `demo/` is a Go module. Its program calls `sqlite3wasm.Preload` for
  `northwind.db` and `examples.db`, writes both into the files of the shell,
  and starts hail's `app.Main` with the command `usql`. `demo/usql.go`
  adapts the invocation of a hail applet to `cli.Config` of usql.
- `demo/data/` holds the scripts of the databases. `northwind.sql` and
  `northwind-hr.sql` are copies of the SQLite files of dbmeta's fixture
  northwind. `examples.sql` makes the two tables of dbmeta's fixture
  examples. `demo/cmd/mkdata` makes the databases from them.
- `scripts/prepare.mjs` builds the demo into `public/demo/` with hail's
  packer, `go tool web -go -vendor`. `-vendor` writes the files of
  ghostty-web beside the page, so that the page loads nothing from another
  host (D6).
- The home page and the sidebar link to `/demo/`.

On 2026-12-11, the page ran from local checkouts of hail and usql. usql
opened both databases, ran a query, `\dt` and a command of `-c`, and the page
made no request to another host. The module is 74.9 MB, because the build
links only the applets `ls` and `cat` of hail. All the applets add 16 MB.

The same day, `demo/go.mod` moved to the pushed commits, usql 8f708aa and
hail 31bb3ff, and the page built from them ran the same commands.

The browser test in `test/` opens `/demo/` and types into its terminal. It
runs a query and `\dt` on `northwind.db`, quits, and runs usql with `-c` on
`examples.db`. The page of the packer named no icon, so the browser asked
for `/favicon.ico` and logged an error. `scripts/prepare.mjs` now gives the
page the icon of the site.

On 2026-12-12, the maintainer said that the demo felt completely broken.
`id`, `whoami` and `which` were not found, the files showed the owner -1,
and in usql `\!`, `\cd`, `\o FILE` and `\w` failed. These changed:

- The build links every applet of hail, with the tag `applets`. The module
  is 58.4 MB, against 43.2 MB with only `ls` and `cat`, both stripped.
- hail gives the page the files of a Linux system and the user `user`
  (hail's W135 and W136). `demo/main.go` writes `/home/user` and its files
  as that user, so that the shell and usql can write there.
- `demo/system.go` gives usql the files and the runner of the shell, through
  the fields `Files` and `Runner` of `cli.Config` (usql's W94). `\e` uses
  `nano` unless `EDITOR` names another editor.

In the page, built from the local checkouts of usql and of hail at 6b5b27d,
`id` named the user, `\cd`, `\o FILE`, `\w`, `\i`, `\! ls`, a backtick and
`\o | tr` worked, and usql wrote `~/.config/usql` at its first start. `\e`
opened nano, and usql read the file back after nano saved it.

The same day, `demo/go.mod` moved to the pushed commits, usql c291731 and
hail ddfcbbc, and the page built from them ran the same commands. In hail
6b5b27d and before, some keys went to usql while nano ran under `\e`. hail
29ad6d0 gives the keys of the console only to the newest program that reads
them, so nano gets every key, and usql reads again after nano exits.

On 2026-12-12, the maintainer asked for DuckDB in the demo, so that a dump
goes from one database to another in the browser. The build adds the tag
`duckdbwasm`. With DuckDB embedded, the module was 94.9 MB, and GitHub Pages
takes no file over 100 MB. The maintainer then asked that each driver fetch
its module when usql first opens a database of it, and that a path with no
scheme open a file of the shell. These changed:

- sqlite3wasm v0.2.0 and duckdbwasm v0.2.0 fetch their module in the
  browser, and check it against a SHA-256 that they hold (sqlite3wasm's D10
  and duckdbwasm's D12). `scripts/prepare.mjs` copies `sqlite3.wasm` and
  `duckdb.wasm` from the Go modules beside the page. The module of the demo
  is 56.3 MB.
- `demo/main.go` gives both drivers a loader and a saver over the files of
  the shell (sqlite3wasm's D11 and duckdbwasm's D13), in place of a preload.
  A database starts from its file, and a change reaches the file when usql
  closes the database. A DuckDB database is a file too.
- usql gives dburl its files and its directory (dburl v0.61.0, its D81). A
  path such as `northwind.db` opens the file of the shell, and the URL holds
  its absolute path, so the prompt shows `sq:/home/user/northwind.db=>`.

In the page, built from a local usql with these changes, `main.wasm` loaded
with the page, `sqlite3.wasm` at the first open of SQLite, and `duckdb.wasm`
only at `\c dk:`. `usql northwind.db`, `./examples.db` and
`/home/user/examples.db` opened. An insert into `examples.db` was there in
the next usql, and `sq:new.db` made a file. `\dump -target duckdb` of
`examples.db`, then `\c dk:books.duckdb` and `\i`, wrote `books.duckdb`, and
`usql books.duckdb` read its 4 books.

The maintainer then asked that the page fetch the modules before a person
opens a database, so that the first open does not wait. `scripts/prepare.mjs`
adds a `<link rel="prefetch">` for `sqlite3.wasm` and `duckdb.wasm` to the
page. A driver fetches its module from the worker that runs Go, which cannot
use the preloads of the page, but the prefetch leaves the module in the cache
of the browser, where the fetch of the worker finds it. In the browser test,
the server sent each module once, before usql opened a database. After that,
the first open of SQLite took 76 ms and the first open of DuckDB 375 ms. In
the browser pane of the Claude app, `duckdb.wasm` was sent a second time,
because the cache of the pane did not keep 37 MB. Each person who opens the
demo now downloads both modules, 38.8 MB before compression.

A dump of `northwind.db` to DuckDB stops, because DuckDB has no exact type
for a SQLite `numeric` with no precision, and no type for the two columns of
the table `sales_by_country`, which have no declared type. With
`-allow-lossy -allow-text`, the dump writes the prices as `DOUBLE` and the
two columns as `VARCHAR`, and the load works. dbmeta v0.54.1 wrote the
prices as `VARCHAR`. The demo moved to usql 4c0bd76 on 2026-12-13, which
requires dbmeta v0.55.7 (dbmeta's D320).

On 2026-12-13, the maintainer asked that the demo run in a page of the site,
as hail's demo does on hail's site (D11). The page `/start/try/` holds the
directive `::terminal`, a button that starts the shell in a terminal on the
page. The page prefetches the modules of the demo when the browser is idle.
The home page and the sidebar link to it. `/demo/` stays, for the shell in
the whole window. The browser test presses the button, runs the commands of
the demo, and checks that the server sent each of the three modules once.

The same day, the demo moved to hail v0.1.3, which requires ox v0.10.2. The
shell of the page reads `~/.config/hail/config.yaml` from the files of the
page, and writes one with `z: true` when the folder does not exist. So `z`
works in the demo: after `cd /tmp` and `cd`, `z tm` went to `/tmp`. usql's
tests passed with ox v0.10.2.

On 2026-12-25, the demo moved to hail v0.2.0. The packer's page at `/demo/`
now gives the shell the time zone of the browser in `TZ`, as `/start/try/`
does. Before, `/demo/` showed the time in UTC. The browser test checks the time
zone on both pages.

On a phone, the maintainer found that `usql dk:northwind.db` failed. DuckDB
loads its SQLite extension to open a SQLite file, and the module of
duckdbwasm v0.2.0 could load no extension. duckdbwasm v0.3.1 links the
extension, at the maintainer's request. `dk:` now reads `northwind.db`, and
a write to it fails, as duckdbwasm's D14 says. v0.3.0 built the extension
with SQLite 3.38.1, which cannot read the view `quarterly_orders` of
`northwind.db`, because it has a `RIGHT JOIN`. v0.3.1 builds it with SQLite
3.55.0. The module grew from 37.4 MB to 39.6 MB. The browser test reads `northwind.db` with `dk:`, tries a write,
and reads the file again with `sq:`.

What is left:

1. The history file of usql uses the process, so the history stays in memory
   (usql's W94). The pager works since W22.
2. A dump of `northwind.db` to DuckDB needs `-allow-lossy -allow-text`.
   The data of the file decides this, so no release of dbmeta removes it.

## W20. A page for `\erd`: Done

usql c291731 added `\erd`, which draws an entity relationship diagram of the
tables of a schema with zuzu, the renderer of `\chart` (usql's W95). The page
`charts/erd.md` shows it on a SQLite database of a library with four tables.
The recording `erd` draws the diagram in the terminal in Mermaid and in DOT,
writes `library.png`, `library.svg` and `library-dot.svg`, and prints the
Mermaid source. The page shows the three files from `public/charts/erd/`, and
links to `/reference/commands/#erd` for the options. The diagram of Northwind
has 13 tables and is 1690 pixels wide, so its text is too small to read in
the column of a page.

In the same change:

- `go.mod` and `recordings/usql-version` name usql c291731. The reference
  data is generated again, and lists `\erd`.
- Every recording is made again with c291731.
- The home page, "Coming from psql" and "Terminal graphics" name `\erd`.

The page does not say what `size=WxH` gives. In c291731, it scaled a PNG
image to fit and kept its shape, and it did not change an SVG file. Fixed in
usql 4f674a1, which gives an image or an SVG file of exactly WxH. The page
says only that `size` works as for `\chart`.

In c291731, `\erd schema=NAME` with a schema that does not exist printed no
error, and wrote an empty image of 16 by 16 pixels. Fixed in usql 268c549.
`\erd` now stops with `no schema "NAME"`, or with `schema "NAME" has no
tables`, and the page says so.

Then the site moved to usql 1128b3c:

- `go.mod`, `demo/go.mod` and `recordings/usql-version` name usql 1128b3c,
  which requires zuzu v0.13.0. The reference data is generated again, and
  only the version of usql changes.
- Every recording is made again with 1128b3c.

## W21. A tutorial and a gallery of real data: Done

Status: done on 2026-12-26. The maintainer asked for a full tutorial of
Vega-Lite, a gallery with larger charts of real data, and a chart of live
stock prices.

- `charts/tutorial.md` makes one chart of the CO2 in the air in five steps.
- `charts/gallery.md` has eight charts of public data. The charts of the cafe
  stay on their own pages, and its SQL is now on `charts/bar-and-line.md`.
- `charts/live-prices.md` draws candlesticks of the prices of a stock, and of
  the US Treasury yield, which needs no key.

CONTENT.md says how the pictures are made.

Left to do: draw the pictures again with the usql of the release. zuzu v0.14.5
fixed the labels of an axis whose ticks are not round, such as -0.6, 0.4 and
1.4.

## W22. Charts, live data and the pager in the demo

The maintainer asked on 2026-12-26 that the DuckDB examples and the charts work
in the browser, and that `less` is the pager of the demo.

Done:

- `less` is the pager. `demo/session.json` sets `PAGER`, and usql runs the pager
  with the runner of the shell (usql's W105).
- `\chart` draws in the terminal of `/start/try/`. ghostty-web 0.4.0 draws no
  image, so `src/lib/kitty.mjs` takes the images of the Kitty protocol out of the
  output, and `src/scripts/images.ts` draws them over the terminal. The page
  sets `USQL_TERM_GRAPHICS=kitty`. The packer's page at `/demo/` does not, and
  `\chart` says there that the terminal has no graphics.
- The shell has `charts.sql`, which draws a chart of each kind from Northwind,
  and `charts/` with the scripts of the gallery whose data a page can read.
  `demo/cmd/mkdata` copies them from `gallery/`.
- The demo has the chart renderer of usql, so its module grew from 60.2 MB to
  87.1 MB, or from 13.9 MB to 20.4 MB with gzip. GitHub Pages takes no file over
  100 MB.

- DuckDB reads a URL with a request of the browser. duckdbwasm added this for
  the demo. On 2026-12-26, the six scripts of `charts/` drew their charts in
  Chrome.

A browser refuses the data of a server that sends no
`Access-Control-Allow-Origin`. The servers of `ice`, `planets`, `taxi` and `yield`
send none, and the server of `warming` did not answer on that day, so the demo
leaves these scripts out.

## W23. A page for the kinds of charts: Done

usql draws eight kinds of charts (usql's W104). `charts/kinds.md` shows them with
the code of `demo/home/charts.sql`, and `scripts/gallery.sh` draws its pictures.
A test checks that the page and the script are the same.

The candlesticks of `gallery/charts/stock.json` and `yield.json` had labels one
day early west of UTC. They now use `utcFormat`.

## W24. The database pages are alike and show more of usql: Done

The maintainer asked on 2026-12-26 that the pages of PostgreSQL, MySQL, SQLite,
SQL Server, Oracle, DuckDB and ClickHouse be alike, with recordings of the
describe commands and of what is special about each database. Before, only
PostgreSQL and MySQL had a recording.

- Each page has the same sections: connect, the sample database, describe the
  database, run queries, move data, features, and schemes and aliases.
- Each page has four recordings on the same sample shop. `recordings/shop/`
  holds its script for each database, `scripts/shop.sh` loads it into the
  servers, and a reader can download it. The recorder has the key `sources`,
  which copies a file of `recordings/` into the home directory.
- Every command on a page ran in usql 0.22.1 first. The pages leave out what did
  not work: `\sf` and `\dm` on Oracle, `\sf` on MySQL and DuckDB, the output of
  `dbms_output` on Oracle, and that of `print` on SQL Server.
- `guides/configure.md` showed `-U pager=off`, which names a pager program with
  the name `off`. It now shows `-P pager=off`.
- On a page with more than one recording, the browser test plays each one in a
  tab of its own, at twice the speed.

## W25. The pause button of a recording works while it plays: Done

On 2026-12-26 the maintainer found that Firefox on macOS did not pause a
recording that plays. The player put a new icon into the button on every step,
many times each second. A browser drops a click when the element under the
pointer goes away between the press and the release. In Firefox 162, 6 of 10
clicks were lost. The icon now changes only when the player starts or stops, and
no click was lost.

The browser test had tried a lost click again, which hid the fault. It now holds
the button as a person does, and fails when a click is lost.

## W26. The guides show the output of their examples: Done

The maintainer asked on 2026-12-26 that the guides show what usql prints for
each example, with no recording. A block of the language `output` shows it below
the example, with a label and no copy button. `scripts/outputs.mjs` runs the
examples with the usql that the site documents, and writes or checks the text.
The output of a server or a prompt is a copy of a real run.

The examples of a page now run on the files of its recording, so some of them
changed. The page Format the output had two errors, and both are correct now. It
said that a time prints in the RFC3339Nano format by default, but usql prints it
as `psql` does. It did not say that `\pset timezone` changes only a value that has
a time zone.

## W27. The code in a string has its own colors on the site: Done

On 2026-12-26 the maintainer found that the example of "Code in a string" on the
page Syntax highlighting had the color of a string in the body of its function.
`highlight/` had transit v0.13.1, and usql 0.22.1 has v0.14.1. It also had no
grammar for PL/pgSQL and did not read the injection query of PostgreSQL, so the
new version alone changed nothing. `highlight/` now colors a body as usql does. No
other block of the pages changed. A test compares the version of transit with the
one of the demo.

## W28. The packages of the site are updated: Done

On 2026-12-27 the maintainer asked to update every dependency. pnpm, Sveltia CMS,
libghostty and Go 1.27.5 are the new versions. The new libghostty made the
recording `sqlite3-query` again with the same screens. These stay behind:

- hail v0.2.1. With v0.3.1, `main.wasm` grew from 87 MB to 99 MB, and GitHub Pages
  takes no file over 100 MB. The demo moves with hail v0.4.0, which can also
  leave out the applets that a browser cannot use.
- The three font packages, because Sveltia CMS 5.24.0 names their versions
  5.3.x. Version 6 has other names for the files of the icons.
- TypeScript 6, because `@astrojs/check` 0.9.12 does not take version 7.
- transit v0.14.1 in `highlight/`, which follows the usql of the demo. Both move
  with usql v0.22.2.

## W29. The site documents usql v0.22.2: Done

usql v0.22.2 is out since 2026-12-27. The demo, the reference pages, the release
notes and every recording use it, and `highlight/` colors with transit v0.15.1.
The pages show what the release adds:

- `\sf` on MySQL, Oracle and DuckDB, and `\dm` on Oracle.
- The messages of `print` on SQL Server and of `dbms_output` on Oracle.
- `-allow-lossy` for a dump of SQL Server for DuckDB.
- `zero=on` of `\chart`.

hail stays at v0.2.1 until v0.4.0 (W28).

## W30. The demo runs hail v0.4.0: Done

hail v0.4.0 came out on 2026-12-27. Its page hides the second cursor of Firefox,
so `scripts/prepare.mjs` no longer adds a style for it. hail holds every applet
with no tag now, and the module of the demo had 103 MB. GitHub Pages takes no file
over 100 MB, so the tags leave out `rar`, `unrar`, `7z` and `gpgv`, which an SQL
demo does not need. `scripts/prepare.mjs` stops when `main.wasm` has more than
99 MB.
