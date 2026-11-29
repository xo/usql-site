// Plays each recording figure that src/lib/cast.mjs made, in a terminal of
// ghostty-web. ghostty-web is the terminal of Ghostty built to WebAssembly,
// with the API of xterm.js. Vite bundles it and its WebAssembly module, and
// the page loads it only when it has a recording. See D8.
//
// A recording is an asciicast v2 file of public/casts/. The first line is a
// header with the size of the terminal. Each other line is an event,
// [time, code, data], and the player writes the data of each "o" event to
// the terminal at its time. A pause between two events is 2 seconds at most.
//
// Before a person plays it, a figure shows its poster: the frame at the time
// that data-poster names, or the last frame. The player never starts by
// itself, and its cursor does not blink, so nothing moves on the page until
// a person presses play.
//
// window.usqlCasts is for the browser test in test/ and for a person at the
// console of the browser. It holds one entry for each figure, in the order
// of the page, and changes nothing:
//
//   usqlCasts.players[i].name      the name of the recording, such as "tour"
//   usqlCasts.players[i].state     "loading", "poster", "playing", "paused",
//                                  "ended" or "error"
//   usqlCasts.players[i].time      the position, in seconds
//   usqlCasts.players[i].duration  the length, in seconds
//   usqlCasts.players[i].term      the Terminal of ghostty-web
//   usqlCasts.players[i].screen()  the text of the rows of the screen
//
// The figure also holds the state in data-state.

import type { ITheme, Terminal } from "ghostty-web";

/** The state of a player. */
type State = "loading" | "poster" | "playing" | "paused" | "ended" | "error";

/** The output of one event, at its time on the timeline of the player. */
interface Frame {
  time: number;
  data: string;
}

/** A recording, ready to play. */
interface Cast {
  cols: number;
  rows: number;
  frames: Frame[];
  duration: number;
}

/** What window.usqlCasts shows of a player. */
interface PlayerView {
  readonly name: string;
  readonly state: State;
  readonly time: number;
  readonly duration: number;
  readonly term: Terminal | undefined;
  screen(): string;
}

declare global {
  interface Window {
    usqlCasts?: { readonly players: readonly PlayerView[] };
  }
}

// The longest pause, in seconds, between two events.
const idleTimeLimit = 2;

const fontFamily =
  'ui-monospace, SFMono-Regular, Menlo, Consolas, "Liberation Mono", "DejaVu Sans Mono", monospace';

// The font sizes, in pixels, that the player picks from to fit the width of
// the terminal to the column of the page.
const maxFontSize = 15;
const minFontSize = 6;

// The 16 colors of the terminal, in the order of the variables
// --usql-cast-color-0 to --usql-cast-color-15 of src/styles/site.css.
const colorKeys: (keyof ITheme)[] = [
  "black",
  "red",
  "green",
  "yellow",
  "blue",
  "magenta",
  "cyan",
  "white",
  "brightBlack",
  "brightRed",
  "brightGreen",
  "brightYellow",
  "brightBlue",
  "brightMagenta",
  "brightCyan",
  "brightWhite",
];

const icons = {
  play: '<svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M8 5v14l11-7z"/></svg>',
  pause:
    '<svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M6 5h4v14H6zm8 0h4v14h-4z"/></svg>',
  restart:
    '<svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M12 4V0L7 5l5 5V6a6 6 0 1 1-6 6H4a8 8 0 1 0 8-8z"/></svg>',
};

/** parseCast reads an asciicast v2 file. */
function parseCast(text: string): Cast {
  const lines = text.split("\n").filter((line) => line.trim() !== "");
  const header = JSON.parse(lines[0] ?? "null");
  if (header?.version !== 2 || !(header.width > 0) || !(header.height > 0)) {
    throw new Error("the file is not an asciicast v2 file");
  }
  const frames: Frame[] = [];
  let last = 0;
  let time = 0;
  for (const line of lines.slice(1)) {
    const [at, code, data] = JSON.parse(line) as [number, string, string];
    time += Math.min(Math.max(at - last, 0), idleTimeLimit);
    last = at;
    if (code === "o" && data !== "") frames.push({ time, data });
  }
  return { cols: header.width, rows: header.height, frames, duration: time };
}

/** parsePoster returns the time in seconds of data-poster="npt:M:SS". */
function parsePoster(poster: string | undefined): number | undefined {
  const m = /^npt:(\d+):(\d{2})$/.exec(poster ?? "");
  return m === null ? undefined : Number(m[1]) * 60 + Number(m[2]);
}

/** clock formats seconds as M:SS. */
function clock(seconds: number): string {
  const s = Math.floor(seconds);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

/** themeOf reads the colors of the terminal from the variables of figure. */
function themeOf(figure: HTMLElement): ITheme {
  const style = getComputedStyle(figure);
  const color = (name: string) => style.getPropertyValue(`--usql-cast-${name}`).trim();
  const theme: ITheme = {
    foreground: color("foreground"),
    background: color("background"),
    cursor: color("foreground"),
    cursorAccent: color("background"),
  };
  colorKeys.forEach((key, i) => {
    theme[key] = color(`color-${i}`);
  });
  return theme;
}

const measure = document.createElement("canvas").getContext("2d");

/**
 * fitFontSize returns the largest font size at which cols columns fit in
 * width pixels. ghostty-web makes a column as wide as the letter M, rounded
 * up, and the player measures it the same way.
 */
function fitFontSize(width: number, cols: number): number {
  if (measure === null) return minFontSize;
  for (let size = maxFontSize; size > minFontSize; size -= 0.5) {
    measure.font = `${size}px ${fontFamily}`;
    if (Math.ceil(measure.measureText("M").width) * cols <= width) return size;
  }
  return minFontSize;
}

/** A player in a figure. */
class Player {
  readonly figure: HTMLElement;
  readonly name: string;
  state: State = "loading";
  time = 0;
  term: Terminal | undefined;

  private cast: Cast = { cols: 0, rows: 0, frames: [], duration: 0 };
  // The index of the next frame to write.
  private next = 0;
  // The value of performance.now() at time 0, while the player plays.
  private origin = 0;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private screenElement: HTMLElement | undefined;
  private toggleButton: HTMLButtonElement | undefined;
  private progress: HTMLInputElement | undefined;
  private timeLabel: HTMLElement | undefined;

  constructor(figure: HTMLElement) {
    this.figure = figure;
    this.name = (figure.dataset.cast ?? "").replace(/^.*\//, "").replace(/\.cast$/, "");
    this.setState("loading");
  }

  get duration(): number {
    return this.cast.duration;
  }

  /** load fetches the recording, draws the terminal and shows the poster. */
  async load(ghostty: typeof import("ghostty-web")): Promise<void> {
    const res = await fetch(this.figure.dataset.cast as string);
    if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
    this.cast = parseCast(await res.text());
    const { cols, rows } = this.cast;

    const target = this.figure.querySelector<HTMLElement>(".usql-cast__player");
    if (target === null) throw new Error("the figure has no .usql-cast__player");
    const screen = document.createElement("div");
    screen.className = "usql-cast__screen";
    const host = document.createElement("div");
    // ghostty-web makes the element focusable when it has no tabindex.
    host.tabIndex = -1;
    screen.append(host);
    const start = this.button("usql-cast__start", "Play", icons.play, () => this.play());
    screen.append(start);
    const controls = this.controls();
    target.replaceChildren(screen, controls);
    this.screenElement = screen;

    const width = screen.clientWidth - 2 * parseFloat(getComputedStyle(screen).paddingLeft);
    const term = new ghostty.Terminal({
      cols,
      rows,
      fontFamily,
      fontSize: fitFontSize(width, cols),
      theme: themeOf(this.figure),
      cursorBlink: false,
      disableStdin: true,
      smoothScrollDuration: 0,
    });
    // open() focuses the terminal, and the page would scroll to it. A
    // recording takes no input, so it never takes the focus.
    term.focus = () => {};
    term.open(host);
    this.term = term;
    // open() makes the element an editable text box. It is a picture of a
    // terminal, which takes no input.
    host.removeAttribute("contenteditable");
    host.removeAttribute("aria-multiline");
    host.setAttribute("role", "img");
    const caption = this.figure.querySelector("figcaption")?.textContent?.trim();
    host.setAttribute("aria-label", `Terminal recording: ${caption || this.name}`);
    if (term.textarea !== undefined) {
      term.textarea.tabIndex = -1;
      term.textarea.readOnly = true;
      term.textarea.inputMode = "none";
      term.textarea.setAttribute("aria-hidden", "true");
    }

    // ghostty-web takes every turn of the wheel over the terminal, and the
    // page would not scroll. The player stops the event before it reaches
    // ghostty-web, so the page scrolls.
    screen.addEventListener("wheel", (e) => e.stopPropagation(), { capture: true });
    // A click on the terminal plays or pauses it, unless the click selected
    // text to copy.
    screen.addEventListener("click", (e) => {
      if ((e.target as Element).closest("button") !== null || term.hasSelection()) return;
      this.toggle();
    });
    new ResizeObserver(() => this.fit()).observe(screen);

    const poster = parsePoster(this.figure.dataset.poster);
    this.seek(poster ?? this.cast.duration);
    this.setState("poster");
  }

  /** fail shows that the recording did not load, and keeps the link to it. */
  fail(err: unknown): void {
    console.error(`recording ${this.name}:`, err);
    this.setState("error");
  }

  /** screen returns the text of the rows of the screen. */
  screen(): string {
    if (this.term === undefined) return "";
    const buf = this.term.buffer.active;
    const lines: string[] = [];
    for (let i = Math.max(0, buf.length - this.term.rows); i < buf.length; i++) {
      lines.push(buf.getLine(i)?.translateToString(true) ?? "");
    }
    return lines.join("\n");
  }

  /** play plays from the position, or from the start after the end. */
  play(): void {
    if (this.term === undefined || this.state === "playing") return;
    if (this.state === "poster" || this.state === "ended") this.seek(0);
    this.origin = performance.now() - this.time * 1000;
    this.setState("playing");
    this.tick();
  }

  /** pause stops at the position. */
  pause(): void {
    if (this.state !== "playing") return;
    clearTimeout(this.timer);
    this.time = Math.min((performance.now() - this.origin) / 1000, this.cast.duration);
    this.setState("paused");
  }

  toggle(): void {
    if (this.state === "playing") this.pause();
    else this.play();
  }

  /**
   * seek shows the frame at time t. A terminal cannot go back, so the
   * player clears it and writes the output from the start up to t.
   */
  seek(t: number): void {
    if (this.term === undefined) return;
    // RIS, the full reset of the terminal, clears the screen and the lines
    // that scrolled off it. The reset() of ghostty-web 0.4.0 makes a new
    // terminal that still shows the rows of the old one.
    this.term.write("\x1bc");
    this.next = 0;
    // The range input can give the end as a shorter decimal than the
    // duration, such as 20.423 for 20.423000000000002, which would leave out
    // the last frames. A time within a millisecond of the end is the end.
    const end = this.cast.duration;
    this.time = t >= end - 0.001 ? end : Math.max(t, 0);
    this.feed(this.time);
    if (this.state === "playing") {
      clearTimeout(this.timer);
      this.origin = performance.now() - this.time * 1000;
      this.tick();
    } else {
      this.setState(this.next >= this.cast.frames.length ? "ended" : "paused");
    }
  }

  // tick writes the frames that are due, and waits for the next one.
  private tick = (): void => {
    const { frames, duration } = this.cast;
    const now = (performance.now() - this.origin) / 1000;
    this.feed(now);
    if (this.next >= frames.length) {
      this.time = duration;
      this.setState("ended");
      return;
    }
    this.time = Math.min(now, duration);
    this.update();
    // The wait is a quarter of a second at most, so that the progress bar
    // and the time move.
    const wait = Math.min(frames[this.next].time - now, 0.25);
    this.timer = setTimeout(this.tick, Math.max(wait, 0) * 1000);
  };

  // feed writes the output of the frames up to time t in one write.
  private feed(t: number): void {
    const { frames } = this.cast;
    let data = "";
    while (this.next < frames.length && frames[this.next].time <= t) {
      data += frames[this.next].data;
      this.next++;
    }
    // ghostty-web 0.4.0 throws a RangeError on an empty write.
    if (data !== "") this.term?.write(data);
  }

  // fit sets the font size, so that the terminal fills the width of the
  // column.
  private fit(): void {
    const term = this.term;
    const screen = this.screenElement;
    if (term === undefined || screen === undefined) return;
    const width = screen.clientWidth - 2 * parseFloat(getComputedStyle(screen).paddingLeft);
    const size = fitFontSize(width, term.cols);
    if (size === term.options.fontSize) return;
    term.options.fontSize = size;
    // ghostty-web 0.4.0 sizes the canvas for a pixel ratio of 1 after a
    // change of the font, and the text is blurred on a screen of a higher
    // ratio. Sizing the canvas again and drawing every row fixes it.
    if (term.renderer !== undefined && term.wasmTerm !== undefined) {
      term.renderer.resize(term.cols, term.rows);
      term.renderer.render(term.wasmTerm, true, term.viewportY, term);
    }
  }

  private setState(state: State): void {
    this.state = state;
    this.figure.dataset.state = state;
    this.update();
  }

  // update shows the state, the position and the time in the controls.
  private update(): void {
    if (this.toggleButton !== undefined) {
      const playing = this.state === "playing";
      this.toggleButton.innerHTML = playing ? icons.pause : icons.play;
      this.toggleButton.setAttribute("aria-label", playing ? "Pause" : "Play");
    }
    if (this.progress !== undefined) {
      this.progress.max = String(this.cast.duration);
      this.progress.value = String(this.time);
      this.progress.setAttribute(
        "aria-valuetext",
        `${clock(this.time)} of ${clock(this.cast.duration)}`
      );
    }
    if (this.timeLabel !== undefined) {
      this.timeLabel.textContent = `${clock(this.time)} / ${clock(this.cast.duration)}`;
    }
  }

  // controls makes the bar under the terminal: play or pause, play from the
  // start, the position, and the time.
  private controls(): HTMLElement {
    const bar = document.createElement("div");
    bar.className = "usql-cast__controls";
    this.toggleButton = this.button("usql-cast__toggle", "Play", icons.play, () => this.toggle());
    const restart = this.button("usql-cast__restart", "Play from the start", icons.restart, () => {
      this.seek(0);
      this.play();
    });
    const progress = document.createElement("input");
    progress.type = "range";
    progress.className = "usql-cast__progress";
    progress.min = "0";
    progress.step = "any";
    progress.setAttribute("aria-label", "Position in the recording");
    progress.addEventListener("input", () => this.seek(Number(progress.value)));
    this.progress = progress;
    const time = document.createElement("span");
    time.className = "usql-cast__time";
    this.timeLabel = time;
    bar.append(this.toggleButton, restart, progress, time);
    return bar;
  }

  private button(className: string, label: string, icon: string, onClick: () => void) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = className;
    b.setAttribute("aria-label", label);
    b.innerHTML = icon;
    b.addEventListener("click", onClick);
    return b;
  }
}

/** view returns what window.usqlCasts shows of p. */
function view(p: Player): PlayerView {
  return Object.freeze({
    name: p.name,
    get state() {
      return p.state;
    },
    get time() {
      return p.time;
    },
    get duration() {
      return p.duration;
    },
    get term() {
      return p.term;
    },
    screen: () => p.screen(),
  });
}

const figures = document.querySelectorAll<HTMLElement>("figure.usql-cast[data-cast]");

if (figures.length > 0) {
  const players = [...figures].map((figure) => new Player(figure));
  window.usqlCasts = Object.freeze({ players: Object.freeze(players.map(view)) });
  try {
    const ghostty = await import("ghostty-web");
    await ghostty.init();
    await Promise.all(players.map((p) => p.load(ghostty).catch((err) => p.fail(err))));
  } catch (err) {
    for (const p of players) p.fail(err);
  }
}
