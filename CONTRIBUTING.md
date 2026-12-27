# Contributing

## Setup

You need Node.js 22.23.4 or later, pnpm, and Go for the build, the local
check, the recordings and `cmd/gen`. Any pnpm works: it downloads and runs
pnpm 12.31.0, the version that `package.json` pins. The Go version is the
one that `go.mod` names. The build runs the Go module `highlight/`, which
colors the code blocks with transit (D9). The recordings also need CMake,
Zig and a C compiler, because `scripts/record.sh` builds libghostty-vt for
the recorder (docs/RECORDING.md).

```bash
pnpm install
pnpm run dev
```

The site uses pnpm only. `package.json` names pnpm in `devEngines`, so npm
refuses to install the packages or to run a script. `pnpm-lock.yaml` is the
only lock file, and `pnpm-workspace.yaml` holds the settings of pnpm.

## The demo

The page `/start/try/` runs the hail shell in the browser, with usql as one
of its commands (W19). The reader presses its button to start it (D11). The
packer's page at `/demo/` runs the same shell in the whole window. The module
`demo/` holds the program. Each build makes it into `public/demo/`, which git
ignores:

1. `go run ./cmd/mkdata`, in `demo/`, runs the scripts of `demo/data/` with
   the sqlite3wasm driver, and writes `northwind.db` and `examples.db`.
2. `go tool web`, which is hail's packer, builds the program for the browser
   with Go, and writes the page, the module and the files of ghostty-web.
   The module holds the drivers sqlite3wasm and duckdbwasm of usql and no
   other, and every applet of hail. GitHub Pages takes no file over 100 MB,
   and gzips the module.
3. `scripts/prepare.mjs` copies `sqlite3.wasm` and `duckdb.wasm` from the Go
   modules of the drivers. A driver fetches its module when usql first opens
   a database of it.

The build of the demo takes about a minute the first time. To skip it, set
`USQL_SITE_NO_DEMO=1`. The button of `/start/try/` then starts nothing, and
the link to `/demo/` finds no page.

To build the demo against a checkout of hail or of usql, put a `go.work` in
`demo/` that uses them. git ignores it.

## Change a page

The repository takes no pull requests and no issues (D10). A person without
write access suggests a change in the discussions of the repository.

Open the page in `src/content/docs/`, or in the editor at
`http://localhost:4321/admin/`. [docs/CONTENT.md](docs/CONTENT.md) says how
a page is written, and [docs/RECORDING.md](docs/RECORDING.md) says how to add
a terminal recording.

## Before you commit

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes. The check runs gofmt,
`go vet`, `go test`, a `go vet` of `test/`, a `go vet` and a `go test` of
`highlight/`, a `go vet` and a `go test` of `demo/`, the tests of the plugins
of `src/lib/`, prettier, `astro check`, the build, and a check of the built
pages. Before it checks `demo/`, it makes the databases that the demo embeds.

## The browser test

The recordings play in a player that draws the terminal with ghostty-web
(D8). The browser test in `test/` builds the site, serves `dist/`, and opens
each page that has a recording in a headless Chrome. For each recording, it
checks the first frame, plays the recording to its end, and seeks with the
keys of the progress bar. It reads the screen from the buffer of the
terminal. It also checks that a page loads nothing from another host, logs no
error, and follows the dark and the light theme. On the page `/start/try/`,
it presses the button of the demo and types into the terminal as a person
does. It gives Chrome the time zone Asia/Tokyo, and checks that the shell
gets it in `TZ`. It runs usql on both databases, dumps one into a DuckDB file, and reads
each result from the buffer of the terminal. At `/demo/`, it checks the time
zone and runs one query.

The local check only vets it, because it needs Chrome. The workflow of
GitHub runs it. To run it yourself, run this in the repository root:

```bash
cd test
USQL_SITE_BROWSER_TEST=1 go test -count=1 .
```

It skips when `USQL_SITE_BROWSER_TEST` is not set, and when it finds no
Chrome. These variables change what it does:

| Variable                | What it does                                                     |
| ----------------------- | ---------------------------------------------------------------- |
| `USQL_SITE_CHROME`      | the path of Chrome, when it is not on the `PATH` by a usual name |
| `USQL_SITE_NO_BUILD`    | uses `dist/` as it is, with no `pnpm run build`                  |
| `USQL_SITE_SCREENSHOTS` | a folder that gets a picture of the first recording of each page |

## Rules

- One commit does one thing.
- A durable choice gets a decision in `docs/decisions/`.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.
- Never commit a password, a token, or the address of a database.

# Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each.

`skills-lock.json` names the source of each skill. The `skills` command, a
package of the npm registry, writes that file, and version 1.7.0 is the one used here. It writes each
skill into two folders. Codex and the other agents read
`.agents/skills/<name>`, and Claude Code reads `.claude/skills/<name>`.

To add a skill or to update one, run this in the repository root:

```bash
pnpm dlx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
```

```bash
pnpm dlx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link. A Windows checkout writes a symbolic link as a text file, and
Claude Code then loads no skill and says nothing. `TestSkillsAreCopies` fails
on a link, on a missing copy, and when the two folders differ. See D1.

`.claude/settings.local.json` holds the Claude Code permissions of one person.
The root `.gitignore` ignores it.
