# Content

Every page of the site is a Markdown file in `src/content/docs/`, except the
reference pages (see below). The folder of a page is its group in the
sidebar, and its file name is its address: `src/content/docs/guides/connect.md`
is `https://usql.app/guides/connect/`.

## The groups

| Folder                      | Group of the sidebar | Editor collection                  |
| --------------------------- | -------------------- | ---------------------------------- |
| `src/content/docs/index.md` | the home page        | `cms/collections/00-home.yml`      |
| `start/`                    | Get started          | `cms/collections/10-start.yml`     |
| `guides/`                   | Guides               | `cms/collections/20-guides.yml`    |
| `recipes/`                  | Recipes              | `cms/collections/25-recipes.yml`   |
| `charts/`                   | Charts               | `cms/collections/30-charts.yml`    |
| `databases/`                | Databases            | `cms/collections/40-databases.yml` |
| `project/`                  | Project              | `cms/collections/90-project.yml`   |

The Reference group of the sidebar has no folder and no editor collection.
Its pages are in `src/pages/reference/`.

The home page has the sidebar of the other pages and no table of contents.
`src/styles/site.css` keeps its columns the same as on the other pages, so
that nothing moves when a reader goes from page to page.

The top of the home page is `src/components/Hero.astro`. It shows the logo, the
tagline and the buttons of `hero`, and the text and the code of `home`, from the
frontmatter of `index.md`. transit colors the code as a block of `sql`.

To add a group, add three things in one change: the folder, a group in the
`sidebar` of `astro.config.mjs`, and a file in `cms/collections/`. A
collection with no `fields` gets the fields of `cms/fields/page.yml`.

## The frontmatter

```md
---
title: Connect to a database
description: The URLs that usql opens, the short names of the drivers, and named connections.
sidebar:
  order: 1
---
```

`title` is required. `description` is the text that search engines and link
previews show. `sidebar.order` sets the place of the page in its group, from

1. Starlight's schema in `src/content.config.ts` checks the frontmatter, and
   the build stops on a page that does not match it. A new field goes in
   `src/content.config.ts` and in `cms/fields/page.yml` in the same change.

## Write a page

- Follow the `simple-english` skill. One task or one topic for each page.
- Start with what the reader gets, then the steps.
- Show a command in a code block with the language, such as `sh` or `sql`.
  Leave out the `$` prompt, so that the copy button copies a command that
  runs.
- Run every command in the release of usql that the site documents before
  you write it.
- Link to another page by its address, such as `/guides/connect/`. The
  build stops on a link to a page that does not exist, and on a link to a
  heading that the page does not have. A link to a file of `public/`, such
  as `/casts/tour.cast`, passes.
- Do not copy a list of usql's options, commands or settings into a page.
  See rule 5 of `AGENTS.md`.

## Code blocks

A code block of `sql`, `sh` or `json` has the colors of the style `onedark`
of transit, the default style of the syntax highlighting of usql (D9). The
build colors it with a grammar of transit:

| Language       | Grammar of transit                                                                     |
| -------------- | -------------------------------------------------------------------------------------- |
| `sql`          | `usql`, which reads meta commands, variables and SQL. It colors the SQL as PostgreSQL  |
| `sh` or `bash` | `bash`. The block has the frame of a terminal window, as Expressive Code draws a shell |
| `json`         | `json`                                                                                 |

The body of a function in PL/pgSQL or SQL has the colors of its own language, as
in usql. `highlight/go.mod` must have the version of transit that the usql of
`demo/go.mod` has, and a test compares the two.

Write the block with the language and nothing after it:

````md
```sql
\set id 7
select * from orders where id = :id;
```
````

To show what usql prints, write a block of the language `output` directly
below a block of `sql` or `sh`. It has the label "Output" and no copy button.
Do not write the text by hand. Leave the block empty, and let
`scripts/outputs.mjs` run the example and write the text, with the usql of
`recordings/usql-version` on the `PATH`:

```sh
node scripts/outputs.mjs --write guides/copy
```

Without `--write`, the script compares the pages with what usql prints. Run it
for every page when the site moves to a new release of usql:

```sh
node scripts/outputs.mjs
```

Each example runs alone, in a new directory with the files of the first
recording of the page, so an example does not see what the one above it did. A
block of `sql` runs on the database that the recording opens.

| Block                          | What it does                                                             |
| ------------------------------ | ------------------------------------------------------------------------ |
| ` ```output `                  | shows the output of the example above it                                 |
| ` ```output recording="copy" ` | uses the files of `recordings/copy.yml`                                  |
| ` ```output static `           | is not run. Use it for a server or a prompt, and copy it from a real run |
| ` ```sql title="report.sql" `  | is a file that the examples below it can read                            |

A block with more after the language, such as `title="query.sql"`, stays
with Expressive Code, which reads the rest of the line. The other languages,
such as `yaml`, `md` and `txt`, also stay with Expressive Code, because
transit has no grammar for them. Expressive Code uses the theme `one-dark-pro`, so that
every code block looks the same.

## The gallery

`gallery/` holds the charts of the pages "Gallery", "Live prices" and
"Tutorial": one SQL script for each chart, and its Vega-Lite file in
`gallery/charts/`. `scripts/gallery.sh` runs the scripts with the usql on the
`PATH`, all at the same time. It writes the pictures to
`public/charts/gallery/` and copies the files to `public/downloads/gallery/`.

The scripts read live data from the web. So a picture changes when it is drawn
again, and the pages give the date of the pictures. Change the date on the
pages "Gallery" and "Live prices" when you draw them again, and look at each
picture.

The pages show the same code as the files. `src/lib/gallery.test.mjs` fails
when a page and a file differ, so change both together.

Name the source of the data and its license on the page. The picture of the stock
uses the data of Alpha Vantage. The maintainer decided on 2026-12-26 to publish
it, because one picture is not a copy of the live feed.

## The share image

A link to a page of the site shows `public/og.png` when somebody shares it in a
chat or on a social network. The image is the same for every page. The title and
the description beside it come from the frontmatter of the page.

`scripts/og.mjs` draws the image, and nothing else changes it. To change it, edit
the script, run `node scripts/og.mjs` with usql on the `PATH` and the DejaVu fonts
installed, and commit the image. Its list of databases is the same as in the
text at the top of the home page, so change both together. Other sites keep a copy of
the image, so an old one can show for some time.

## Directives

A page holds Markdown and these directives, and nothing else (D4):

| Directive                                      | What it shows                                                                                        |
| ---------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `::cast[caption]{name="tour"}`                 | the recording `public/casts/tour.cast`. An optional `poster="0:12"` shows that frame before it plays |
| `:::note`, `:::tip`, `:::caution`, `:::danger` | Starlight's asides, ended by `:::`                                                                   |
| `::schemes{name="postgres"}`                   | the table of the URL schemes and aliases of one database, from dburl                                 |
| `::databases`                                  | the table of every database, with a link to each page of `databases/`                                |
| `:::tabs`                                      | tabs, one for each choice of the reader, such as a system. See below                                 |
| `::releases`                                   | the notes of every release of usql. See below                                                        |
| `::terminal[label]`                            | a button with the label, which starts the demo of usql in a terminal on the page (D11)               |

[RECORDING.md](RECORDING.md) says how to make a recording.

The build stops on a directive that is wrong, such as a recording that does
not exist or a database that dburl does not know. The editor has a form for
each directive, under its Insert menu.

### Tabs

Use tabs when the reader picks one of several choices and reads only that
one, such as the way to install usql. A `:::tabs` block holds one
`::::tab[label]` section for each tab, and nothing else. A tab has four
colons and ends with `::::`, so that an aside can be in it:

```md
:::tabs
::::tab[macOS]
Markdown for macOS.
::::
::::tab[Linux]
Markdown for Linux.

:::note
An aside in a tab.
:::
::::
:::
```

The first tab is open when the page loads. Do not put a heading in a tab,
because the table of contents of the page lists every heading.

A sync key keeps the choice of the reader. Write it after `:::tabs`, as in
`:::tabs{sync="os"}`, with a-z, 0-9 and `-`. When the reader picks a tab,
every `:::tabs` with the same key opens the tab with the same label, on the
same page and on the next pages that the reader opens. The browser keeps the
label. Give the same key only to tabs with the same labels, such as `macOS`,
`Linux` and `Windows`. The install page uses the key `install`.

### Release notes

`::releases` shows the notes of every release of usql, newest first, under a
heading for each year. `::releases{limit="20"}` shows only the 20 newest.
The notes come from `src/data/generated/releases.json`, which
`go run ./cmd/gen -releases` writes from the releases of usql on GitHub. Do
not copy the notes into a page.

The maintainers write the notes on GitHub, in Markdown. The build shows raw
HTML in them as text, and turns an image into a link to the image, so that
the page loads nothing from another host (D6). A link keeps its target only
when it is an absolute `http`, `https` or `mailto` URL. A heading of the
notes is a level 4 heading or lower, so that the table of contents lists only
the years and the releases.

## The page of a database

The file name of the page of a database in `databases/` is the dialect of
the database in dburl, such as `postgres.md` or `sqlite3.md`. `::databases`
links to the page by that name, and `::schemes{name="..."}` takes the same
name. The dialects are in `src/data/generated/schemes.json`. Each page has the
same headings:

1. `## Connect`, with a short example URL, and the forms of URL that this
   database adds.
2. `## Schemes and aliases`, with `::schemes{name="..."}`.

Do not copy a scheme, an alias or a driver into a page by hand. `cmd/gen`
writes `schemes.json` from the release of dburl that `go.mod` pins. When
`go.mod` moves to another release, run `go run ./cmd/gen`. A test fails until
the file matches.

## The reference pages

The reference pages list the command line options, the meta commands, the
settings and variables, and the environment variables of usql. Nobody
writes them, and the editor does not show them. Each one is an Astro page in
`src/pages/reference/`, which draws a file that `cmd/gen` writes from the
release of usql that `go.mod` pins:

| Page                      | File of `src/data/generated/` |
| ------------------------- | ----------------------------- |
| `/reference/options/`     | `reference-options.json`      |
| `/reference/commands/`    | `reference-commands.json`     |
| `/reference/settings/`    | `reference-settings.json`     |
| `/reference/environment/` | `reference-environment.json`  |

Do not change a fact in a reference page or in its file. If a fact is wrong,
usql must change. When `go.mod` moves to another release of usql, run
`go run ./cmd/gen`. A test fails until the files match.

Each item of a reference page has an anchor, so that a guide can link to
it, as `[border](/reference/settings/#print-border)`:

| Item                        | Anchor                                                                                    |
| --------------------------- | ----------------------------------------------------------------------------------------- |
| An option                   | its long name, as `#command`                                                              |
| An option of a dump         | its name, as `#schema-only`                                                               |
| A meta command              | its name, with `-` for a bracket and `plus` for `+`, as `#copy`, `#d-Sxplus`, `#question` |
| A setting or a print option | its section and its name, as `#usql-pager` or `#print-border`                             |
| A section of the settings   | its name in `config.yaml`, as `#print`                                                    |
| An environment variable     | its name, as `#USQL_PAGER`                                                                |

The link check of the build cannot see an Astro page, so
`src/lib/reference.mjs` checks a link to a reference page. The build fails
when the page or the anchor does not exist.

## Pictures

The editor saves a picture to `public/images/`, and a page shows it as
`![text](/images/name.png)`. Give every picture a text that says what it
shows.
