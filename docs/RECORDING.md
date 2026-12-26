# Recording

A recording is an asciicast v2 file in `public/casts/`. `cmd/record` makes it
from the script of the same name in `recordings/`. Never edit a recording by
hand, and never record one with another program (D5). A file of
`public/charts/` is also made by `cmd/record`, from the `keep` of a script,
and so is a file of `public/downloads/`, from its `downloads`.

## Make a recording

You need Go, CMake, Zig and a C compiler, and the release of usql that the
site documents on your `PATH`. The recorder writes the output to a terminal
of libghostty-vt, the terminal of Ghostty as a library, through the Go
module `go.mitchellh.com/libghostty`. `scripts/record.sh` builds
libghostty-vt the first time, from the version that `go.mod` pins, into
`~/.cache/usql-site/libghostty/`, and then runs the recorder.
`recordings/usql-version` holds the version of that release, as
`usql --version` prints it after `usql `. The recorder runs
`usql --version` before it records. If the version is not the one in the
file, the recorder stops and names both versions.

Run the script, by its name, in the repository root:

```bash
bash scripts/record.sh tour
```

`bash scripts/record.sh -all` makes every recording again. `go run
./cmd/record` alone stops with an error, because the terminal of
libghostty-vt is only in a build with the build tag `ghostty`. For a new release of
usql, do these steps:

1. Put the new release first on your `PATH`.
2. Write its version to `recordings/usql-version`.
3. Run `bash scripts/record.sh -all`.
4. Run `node scripts/outputs.mjs`, which compares the output on the pages with
   what the release prints. [CONTENT.md](CONTENT.md#code-blocks) explains it.
5. Review the changes to the recordings, to `public/charts/` and to the pages
   before you stage them.

## Write a script

```yaml
# What the recording shows, and the page that shows it.
title: A first session with usql
size: 100x26
files:
  books.sql: |
    create table books (id integer primary key, title text not null);
setup:
  - usql -X -q -f books.sql sq:books.db
steps:
  - type: usql books.db
  - wait: "=> "
  - type: \dt
  - wait: "=> "
  - sleep: 1.5s
  - type: \q
  - wait: "$ "
```

| Key         | What it does                                                                                                                                                              |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `title`     | the title of the recording                                                                                                                                                |
| `size`      | the size of the terminal, as `COLSxROWS`. The default is `100x26`                                                                                                         |
| `needs`     | the variables of the environment that the script needs                                                                                                                    |
| `files`     | files to write into the home directory before the recording. `${NAME}` is the value of the variable `NAME` of `needs`                                                     |
| `sources`   | files of `recordings/` to copy into the home directory before the recording, each as `NAME: PATH`. Nothing in them is replaced                                            |
| `setup`     | commands to run with `sh -c` before the recording. They are not recorded                                                                                                  |
| `steps`     | what to type, in order                                                                                                                                                    |
| `keep`      | files of the home directory to copy to `public/charts/<name>/` after the recording, such as the SVG file of a chart                                                       |
| `downloads` | files of the home directory to copy to `public/downloads/<name>/` after `setup`, such as the database and the SQL of the example. The page of the recording links to them |

Each step has one key:

| Step           | What it does                                                                                                                  |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `type: TEXT`   | types the text, then Enter                                                                                                    |
| `keys: TEXT`   | types the text with no Enter. `\t` is Tab and `\x1b` is Escape                                                                |
| `wait: TEXT`   | waits until the terminal shows the text, for up to 20 seconds                                                                 |
| `sleep: 1.5s`  | waits, so that the reader can read                                                                                            |
| `secret: NAME` | types the value of the variable `NAME` of `needs`, then Enter, at a prompt that does not show it, such as the password prompt |

Wait for the prompt (`"=> "`, or `"$ "` for the shell) after each command,
and end the script at the shell prompt.

## What the recorder does

1. It makes a new temporary directory, and uses it as the home directory and
   the working directory. No configuration, history or `init.sql` of yours
   reaches the recording.
2. It writes `files`, and runs `setup`.
3. It copies each file of `downloads` out of the home directory, before the
   recording changes it.
4. It starts `bash` in a pseudo-terminal of `size`, with the prompt `$ ` and
   `TERM=xterm-256color`. Only `PATH` comes from your environment. bash sets
   the title of the window to the command that runs, and to `bash` at the
   prompt.
5. It writes the output to a terminal of libghostty-vt, which answers the
   questions of the programs as Ghostty does. A cell of the terminal is 9 by
   19 pixels. So usql finds that the terminal draws Kitty images, and draws
   its logo and its charts.
6. It types each step at a fixed speed, and records what the terminal shows.
   A Kitty image becomes an image sequence in the recording (see below).
7. It stops when the recording shows the value of a variable of `needs`, and
   writes `public/casts/<name>.cast` when it does not.
8. It removes `public/charts/<name>/`, and copies each file of `keep` into
   it. It does the same with `public/downloads/<name>/` and `downloads`. It
   stops when a file is missing, or holds the value of a variable of
   `needs`.

## Images

No terminal of a browser draws Kitty images, ghostty-web included. So the
recorder puts each image that the output shows in a sequence of its own:
`ESC ] 5379 ; image ; WIDTH ; HEIGHT ; PNG BEL`, where `PNG` is the image as
base64. After it come the line feeds and the move of the cursor that
libghostty-vt made for the image. The header of the recording holds the size
of a cell, in `cell`. The player cuts the sequence out of the output, and
draws the image over the terminal at the cursor, at the size in cells that
it had in the terminal of the recorder. The image moves up with the lines as
the output scrolls. The other sequences of the Kitty graphics protocol, such
as the queries, are not in the recording.

The player shortens every pause to 2 seconds at most.

## A database server

A script that needs a server names a variable in `needs`, and writes it into
the configuration of usql as a named connection, so that the recording types
a name and shows no address:

```yaml
needs: [USQL_SITE_PG]
files:
  .config/usql/config.yaml: |
    connections:
      pg: ${USQL_SITE_PG}
steps:
  - type: usql pg
```

Start the server only with dbmeta's `dbrun`, with `DBMETA_OWNER_NAME=usql`.
Run it in the `test` directory of a checkout of `xo/dbmeta`:

```bash
DBMETA_OWNER_NAME=usql go run ./cmd/dbrun start postgres-18
```

Load the sample data with `dbrun fixture northwind <selector>`. The
recordings use these variables, each with the URL that `dbrun dsn` prints,
pointed at the database of the northwind fixture:

| Variable                  | What it holds                                     |
| ------------------------- | ------------------------------------------------- |
| `USQL_SITE_PG`            | PostgreSQL 18                                     |
| `USQL_SITE_MY`            | MySQL                                             |
| `USQL_SITE_PG_NOPASSWORD` | PostgreSQL 18, with no password in the URL        |
| `USQL_SITE_PG_PASSWORD`   | the password of that user, for the `secret:` step |

The seven database pages with recordings, from PostgreSQL to ClickHouse, use
the same sample shop. Its scripts are in `recordings/shop/`, one for each
database, and each page has four recordings: `NAME-describe`, `NAME-query`,
`NAME-data` and `NAME-more`. When you change one, make the same change for
the other databases, so that the pages stay alike. SQLite and DuckDB need no
server. For the others, set these variables to the URL that `dbrun dsn`
prints:

| Variable       | What it holds |
| -------------- | ------------- |
| `USQL_SITE_PG` | PostgreSQL 18 |
| `USQL_SITE_MY` | MySQL         |
| `USQL_SITE_MS` | SQL Server    |
| `USQL_SITE_OR` | Oracle        |
| `USQL_SITE_CH` | ClickHouse    |

Then load the shop. The script drops the database `shop` of each server, or
the user `shop` of Oracle, and makes it again. It prints the variables
`USQL_SITE_SHOP_*` that the recordings need. Load the shop again before each
time that you record, because some recordings change it:

```bash
eval "$(bash scripts/shop.sh)"
```

Oracle takes many seconds for a describe command on a new server, so the
setup of `oracle-describe` runs one first.

Read the owner that `dbrun` reports. If another owner started the container,
do not load, change or drop anything in it. Stop the containers that you
started when you are done. Never write the address or the password of a
server into a script or a page.

## A chart

A chart page shows the recording, where usql draws each chart in the
terminal, and the chart as an SVG file that the same session writes with
`\chart ... file=NAME.svg`. A chart is 800 by 600 pixels unless `size` says
otherwise, which is 32 rows of the terminal, so a script that draws one uses
the size `100x40`. Name the file in `keep`:

```yaml
size: 100x40
steps:
  - type: \chart title='Cups sold'
  - wait: "=> "
  - sleep: 2.5s
  - type: \chart title='Cups sold' file=sales.svg
  - wait: 'Wrote chart to file "sales.svg".'
keep:
  - sales.svg
```

The page shows the file as a picture:

```md
![A bar chart of the cups of coffee, tea and cocoa sold each month](/charts/chart-bar-line/sales.svg)
```

`\chart file=` needs no terminal graphics, so it works with `-f` too,
where usql turns the terminal graphics off.

## Show a recording

Add the directive to the page, on a line of its own:

```md
::cast[What the recording shows]{name="tour"}
```

The build stops when the recording does not exist.

`src/scripts/cast.ts` plays the recording in a terminal of ghostty-web (D8).
The terminal is in a window, whose bar shows the title that the output sets.
The figure shows the last frame, dimmed, until a reader presses play. A
directive with `poster="0:12"` shows the frame at that time instead. The
controls play from the start, play and pause, move to a position, and set
the speed from 0.5× to 2×. When the script names `downloads`, the figure
links to each file under the caption. After a new
recording, or a change to the player, run the browser test that
[CONTRIBUTING.md](../CONTRIBUTING.md) describes. It plays every recording of
every page.
