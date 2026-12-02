# D8. The recordings play in ghostty-web

Status: Proposed. Amends D5.

Proposed on 2026-11-29. The maintainer chose the change on that date. The
site plays its recordings in a small player of its own,
`src/scripts/cast.ts`, which draws the terminal with ghostty-web. It replaces
asciinema-player, which D5 named. ghostty-web is the terminal of Ghostty
built to WebAssembly, with the API of xterm.js. The recordings stay asciicast
v2 files, which `cmd/record` writes.

## Why

ghostty-web is the terminal that the other xo projects use in a browser, such
as hail. It reads the escape codes of usql as Ghostty does, so a recording
looks as it does in a terminal.

The player keeps the screen in a buffer that a program can read. The browser
test in `test/` opens each page that has a recording in a headless Chrome,
plays the recording, and reads the screen from that buffer. The test checks
the text of the screen and not its pixels, so a change of the font or of the
colors does not break it.

The player is one small file. It writes the output of each event at its
time, shortens every pause to 2 seconds, and seeks by writing the output from
the start again.

## How

Vite bundles ghostty-web from `node_modules`. The WebAssembly module of
ghostty-web 0.4.0 is inside its JavaScript file, so the build serves no
separate `.wasm` file. A page loads the bundle only when it has a recording,
and nothing comes from another host (D6).

`src/styles/site.css` holds the colors of the terminal, the same dark colors
in both themes of the site. The controls take the colors of the theme. The
player has the look of the player of chromedp.dev: a window with three dots
above the terminal, a button "Play the recording" over the first frame, and
round icon buttons under it, with the position, the time and the speed.
The bar of the window shows the title that the output sets.

ghostty-web draws no Kitty images. The recorder writes each image of the
output as a sequence of its own, and the player draws it over the terminal,
at the cursor (docs/RECORDING.md). The recorder makes the recording with a
terminal of libghostty-vt, so usql draws its images as it does in Ghostty.

## Costs

The terminal is a canvas. A reader can select text with the mouse and copy it,
but the text is not in the HTML of the page. A screen reader reads the caption
of the figure, and not the screen.

The bundle of ghostty-web holds its WebAssembly module, and it is the largest
file that a page with a recording loads.

ghostty-web 0.4.0 has faults that the player works around. Each one has a
comment in `src/scripts/cast.ts`. Check them when ghostty-web changes.
