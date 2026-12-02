# D9. The code has the colors of transit

Status: Decided.

The maintainer decided on 2026-12-02 that the code blocks of the site are
colored with the style `onedark` of `xo/transit`, as the site of chromedp
colors its Go code. Transit is a port of tree-sitter to Go. Each of its
grammars has a highlight query, and its module `styles` gives a color to each
capture of the query. usql colors its input with the same grammars, and
`onedark` is the default style of its syntax highlighting.

## How it works

- `highlight/` is a program that colors a code block with transit. It is a
  Go module of its own, with transit v0.8.0. It keeps the grammars that only
  the site needs, such as `bash` and `json`, out of the root `go.mod`.
- `scripts/prepare.mjs` runs before each build. `src/lib/highlight.mjs`
  collects every code block of the pages and of the release notes, runs
  `highlight/`, and writes `src/data/generated/highlight.json`. The build
  makes the file again, and the repository does not hold it. The key of a
  block is the language of its fence and the SHA-256 of its text.
- A block of `sql` is read with the grammar `usql` of transit, which reads
  meta commands, variables and SQL. Its injection query gives each SQL
  statement to the language `sql`, which the program parses with the grammar
  of PostgreSQL, as usql does with no connection. A variable such as `:id`
  is replaced with a name of the same length before the statement is parsed,
  as usql does. The shell command of `\!` goes to the grammar `bash`.
- A block of `sh` or `bash` is read with the grammar `bash`, and a block of
  `json` with the grammar `json`.
- The program finds the color of a capture with
  `Style.LookupLanguage(capture, language)`. A color for the language, such
  as `keyword.sql` or `string.bash`, wins over the color of the capture
  alone. That gives the SQL the colors that `onedark` has for SQL.
- The Satteri plugin of `src/lib/highlight.mjs`, and the plugin of the
  release notes, show each block that `highlight.json` holds in the frame of
  Expressive Code, with a copy button of `src/scripts/code.ts`. A block of a
  shell has the frame of a terminal window.
- A block that the file does not hold keeps the colors of Expressive Code,
  so a page that the dev server reloads still builds.

Transit has no grammar for YAML or Markdown, and `txt` and `text` are plain
text. Blocks of these languages stay with Expressive Code. Expressive Code
uses the theme `one-dark-pro` of Shiki, so every code block of the site
looks the same.
