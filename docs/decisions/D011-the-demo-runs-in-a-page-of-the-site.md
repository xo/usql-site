# D11. The demo runs in a page of the site

Status: Decided.

The maintainer decided on 2026-12-13 that the demo of usql runs in a page of
the site, `/start/try/`, as the demo of hail runs on hail's site. Before, the
sidebar linked to `/demo/`, a page of its own that hail's packer writes, with
the shell in the whole window and none of the site around it.

The page is Markdown, as every page is (D4). The directive
`::terminal[label]` puts a button on it with the label.
`src/lib/terminal.mjs` turns the directive into a figure. When the reader
presses the button, `src/scripts/terminal.ts` draws a terminal of
ghostty-web in the figure and runs the demo in a Web Worker. The editor has a
form for the directive.

## Why

The page has the sidebar, the search and the theme of the site, so the reader
does not leave the site to try usql. The text of the page says what runs, and
lists commands to try, next to the shell.

The shell starts only when the reader asks. The demo is large, and a page
that starts it at once uses the processor and the memory of a reader who
only came to read.

## How

The terminal uses the build of the demo in `public/demo/` (W19). It reads
`session.json` for the first line and the options of the shell, and
`theme.json` for the colors. It runs `worker.js` of the packer, which loads
`wasm_exec.js` and `main.wasm`. It uses the ghostty-web of the site, which
Vite bundles, as the recordings do (D8). Nothing comes from another host
(D6).

A page with a terminal prefetches the files of the demo when the browser is
idle, with the module of each driver. So the shell starts at once when the
reader presses the button, and the first open of a database does not wait for
its driver. A page with no terminal fetches nothing of the demo.

`/demo/` stays. The page links to it for a reader who wants the shell in the
whole window, and old links to it still work.

The browser test in `test/` presses the button and types into the terminal
as a person does. It checks that the server sent each module once, which
proves that the shell and the drivers got the prefetched copies.
