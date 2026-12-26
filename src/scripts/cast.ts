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
  // The size of a cell, in pixels, of the terminal that recorded it.
  cellWidth: number;
  cellHeight: number;
}

/** An image that the output showed, and where. */
interface Shown {
  // The line of the buffer, counted from the top of the scrollback, and the
  // column, of the top left corner of the image.
  line: number;
  col: number;
  // The size of the image in pixels, as it was recorded.
  width: number;
  height: number;
  element: HTMLImageElement;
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

// The title of the window before the output sets one, as the title of a
// terminal that runs bash.
const defaultTitle = "bash";

// imageRE matches the escape sequence that stands for an image in a
// recording: the width and the height in pixels, and the image as base64
// PNG. cmd/record writes it in the place of a Kitty image, followed by the
// moves of the cursor that the terminal made for the image. No terminal knows
// the sequence, so the player cuts it out of the output and draws the image
// over the terminal, at the cursor. See docs/RECORDING.md.
const imageRE = /\x1b\]5379;image;(\d+);(\d+);([A-Za-z0-9+/=]*)\x07/g;

// The size of a cell of a recording that does not give one.
const defaultCell = { width: 9, height: 19 };

// The lines of scrollback of the terminal. An image keeps its line in the
// buffer, which must not drop lines while a recording plays.
const scrollback = 100000;

// titleRE matches the escape sequences that set the title of the window,
// OSC 0 and OSC 2. cmd/record makes bash write them: the command while it
// runs, and bash at the prompt.
const titleRE = /\x1b\][02];([^\x07\x1b]*)(?:\x07|\x1b\\)/g;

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

// The icons of the buttons, in a box of 24 by 24, as on the site of chromedp.
// They take the color of the text of the button.
const icons = {
  play: "M8 5.14v13.72a1 1 0 0 0 1.5.86l11-6.86a1 1 0 0 0 0-1.72l-11-6.86A1 1 0 0 0 8 5.14z",
  pause:
    "M7 5h3a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1zm7 0h3a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1h-3a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z",
  restart:
    "M6 5h2v14H6zM19 6.07v11.86a1 1 0 0 1-1.54.84L9.4 12.84a1 1 0 0 1 0-1.68l8.06-5.93A1 1 0 0 1 19 6.07z",
};

// The speeds that a person can pick, as a factor of the recorded speed.
const speeds = [0.5, 1, 1.5, 2];

/** icon returns an SVG element with the path of an icon. */
function icon(name: keyof typeof icons): SVGSVGElement {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("focusable", "false");
  const path = document.createElementNS(ns, "path");
  path.setAttribute("d", icons[name]);
  svg.append(path);
  return svg;
}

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
  return {
    cols: header.width,
    rows: header.height,
    frames,
    duration: time,
    cellWidth: header.cell?.width > 0 ? header.cell.width : defaultCell.width,
    cellHeight: header.cell?.height > 0 ? header.cell.height : defaultCell.height,
  };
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

  private cast: Cast = {
    cols: 0,
    rows: 0,
    frames: [],
    duration: 0,
    cellWidth: defaultCell.width,
    cellHeight: defaultCell.height,
  };
  // The images that the output showed, and the layer over the terminal that
  // holds them.
  private shown: Shown[] = [];
  private imageLayer: HTMLElement | undefined;
  // The index of the next frame to write.
  private next = 0;
  // The value of performance.now() at time 0, while the player plays.
  private origin = 0;
  // The speed, as a factor of the recorded speed.
  private speed = 1;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private screenElement: HTMLElement | undefined;
  private toggleButton: HTMLButtonElement | undefined;
  private progress: HTMLInputElement | undefined;
  private timeLabel: HTMLElement | undefined;
  private titleLabel: HTMLElement | undefined;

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
    // The bar of a terminal window, above the terminal: its buttons, and the
    // title that the output sets.
    const top = document.createElement("div");
    top.className = "usql-cast__top";
    top.setAttribute("aria-hidden", "true");
    const dots = document.createElement("span");
    dots.className = "usql-cast__dots";
    dots.append(...[0, 1, 2].map(() => document.createElement("i")));
    const title = document.createElement("span");
    title.className = "usql-cast__title";
    title.textContent = defaultTitle;
    this.titleLabel = title;
    top.append(dots, title);
    const screen = document.createElement("div");
    screen.className = "usql-cast__screen";
    const host = document.createElement("div");
    host.className = "usql-cast__term";
    // ghostty-web makes the element focusable when it has no tabindex.
    host.tabIndex = -1;
    screen.append(host);
    const layer = document.createElement("div");
    layer.className = "usql-cast__images";
    layer.setAttribute("aria-hidden", "true");
    screen.append(layer);
    this.imageLayer = layer;
    const caption = this.figure.querySelector("figcaption")?.textContent?.trim() || this.name;
    const start = this.button("usql-cast__start", `Play the recording: ${caption}`, "play", () =>
      this.play()
    );
    start.append("Play the recording");
    screen.append(start);
    const controls = this.controls();
    target.replaceChildren(top, screen, controls);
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
      scrollback,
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
    host.setAttribute("aria-label", `Terminal recording: ${caption}`);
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
    this.origin = performance.now() - (this.time * 1000) / this.speed;
    this.setState("playing");
    this.tick();
  }

  /** pause stops at the position. */
  pause(): void {
    if (this.state !== "playing") return;
    clearTimeout(this.timer);
    this.time = Math.min(this.now(), this.cast.duration);
    this.setState("paused");
  }

  /** setSpeed plays at speed times the recorded speed, from the position. */
  setSpeed(speed: number): void {
    if (this.state === "playing") {
      this.time = Math.min(this.now(), this.cast.duration);
      this.origin = performance.now() - (this.time * 1000) / speed;
    }
    this.speed = speed;
    if (this.state === "playing") {
      clearTimeout(this.timer);
      this.tick();
    }
  }

  // now returns the position on the timeline of the recording while the
  // player plays.
  private now(): number {
    return ((performance.now() - this.origin) / 1000) * this.speed;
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
    this.setTitle(defaultTitle);
    this.shown = [];
    this.imageLayer?.replaceChildren();
    // The range input can give the end as a shorter decimal than the
    // duration, such as 20.423 for 20.423000000000002, which would leave out
    // the last frames. A time within a millisecond of the end is the end.
    const end = this.cast.duration;
    this.time = t >= end - 0.001 ? end : Math.max(t, 0);
    this.feed(this.time);
    if (this.state === "playing") {
      clearTimeout(this.timer);
      this.origin = performance.now() - (this.time * 1000) / this.speed;
      this.tick();
    } else {
      this.setState(this.next >= this.cast.frames.length ? "ended" : "paused");
    }
  }

  // tick writes the frames that are due, and waits for the next one.
  private tick = (): void => {
    const { frames, duration } = this.cast;
    const now = this.now();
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
    const wait = Math.min((frames[this.next].time - now) / this.speed, 0.25);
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
    if (data === "") return;
    let title: string | undefined;
    for (const m of data.matchAll(titleRE)) title = m[1];
    if (title !== undefined) this.setTitle(title);
    let last = 0;
    for (const m of data.matchAll(imageRE)) {
      this.write(data.slice(last, m.index));
      this.show(Number(m[1]), Number(m[2]), m[3]);
      last = m.index + m[0].length;
    }
    this.write(data.slice(last));
    this.placeImages();
  }

  // write writes data to the terminal. ghostty-web 0.4.0 throws a RangeError
  // on an empty write.
  private write(data: string): void {
    if (data !== "") this.term?.write(data);
  }

  // show adds an image of width by height pixels at the cursor.
  private show(width: number, height: number, png: string): void {
    const term = this.term;
    if (term === undefined || this.imageLayer === undefined) return;
    const buf = term.buffer.active;
    const element = document.createElement("img");
    element.src = `data:image/png;base64,${png}`;
    element.alt = "";
    element.decoding = "async";
    this.imageLayer.append(element);
    this.shown.push({
      line: buf.length - term.rows + buf.cursorY,
      col: buf.cursorX,
      width,
      height,
      element,
    });
  }

  // placeImages puts each image on its line and column, at the size of the
  // cells of the terminal as it is drawn. An image that scrolled up and off
  // the screen is cut off by the layer.
  private placeImages(): void {
    const term = this.term;
    const layer = this.imageLayer;
    const canvas = this.screenElement?.querySelector("canvas");
    if (term === undefined || layer === undefined || canvas == null || this.shown.length === 0) {
      return;
    }
    const host = canvas.getBoundingClientRect();
    const box = this.screenElement!.getBoundingClientRect();
    layer.style.left = `${host.left - box.left}px`;
    layer.style.top = `${host.top - box.top}px`;
    layer.style.width = `${host.width}px`;
    layer.style.height = `${host.height}px`;
    const cw = host.width / term.cols;
    const ch = host.height / term.rows;
    // The image keeps its shape, and stays inside the cells that it covered
    // in the terminal of the recorder, whose cells have another shape.
    const scale = Math.min(cw / this.cast.cellWidth, ch / this.cast.cellHeight);
    const top = term.buffer.active.length - term.rows;
    for (const img of this.shown) {
      const s = img.element.style;
      s.left = `${img.col * cw}px`;
      s.top = `${(img.line - top) * ch}px`;
      s.width = `${img.width * scale}px`;
      s.height = `${img.height * scale}px`;
    }
  }

  // setTitle shows title in the bar of the window.
  private setTitle(title: string): void {
    if (this.titleLabel !== undefined) this.titleLabel.textContent = title || defaultTitle;
  }

  // fit sets the font size, so that the terminal fills the width of the
  // column.
  private fit(): void {
    const term = this.term;
    const screen = this.screenElement;
    if (term === undefined || screen === undefined) return;
    const width = screen.clientWidth - 2 * parseFloat(getComputedStyle(screen).paddingLeft);
    const size = fitFontSize(width, term.cols);
    if (size === term.options.fontSize) {
      this.placeImages();
      return;
    }
    term.options.fontSize = size;
    // ghostty-web 0.4.0 sizes the canvas for a pixel ratio of 1 after a
    // change of the font, and the text is blurred on a screen of a higher
    // ratio. Sizing the canvas again and drawing every row fixes it.
    if (term.renderer !== undefined && term.wasmTerm !== undefined) {
      term.renderer.resize(term.cols, term.rows);
      term.renderer.render(term.wasmTerm, true, term.viewportY, term);
    }
    this.placeImages();
  }

  private setState(state: State): void {
    this.state = state;
    this.figure.dataset.state = state;
    // The icon changes only here, and not in update, which runs many times
    // each second. A browser drops a click when the element under the pointer
    // goes away between the press and the release of the button.
    if (this.toggleButton !== undefined) {
      const playing = state === "playing";
      this.toggleButton.replaceChildren(icon(playing ? "pause" : "play"));
      this.toggleButton.setAttribute("aria-label", playing ? "Pause" : "Play");
      this.toggleButton.title = playing ? "Pause" : "Play";
    }
    this.update();
  }

  // update shows the position and the time in the controls.
  private update(): void {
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

  // controls makes the bar under the terminal: play from the start, play or
  // pause, the position, the time and the speed.
  private controls(): HTMLElement {
    const bar = document.createElement("div");
    bar.className = "usql-cast__controls";
    this.toggleButton = this.button("usql-cast__btn usql-cast__toggle", "Play", "play", () =>
      this.toggle()
    );
    const restart = this.button(
      "usql-cast__btn usql-cast__restart",
      "Play from the start",
      "restart",
      () => {
        this.seek(0);
        this.play();
      }
    );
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
    const speed = document.createElement("select");
    speed.className = "usql-cast__speed";
    speed.setAttribute("aria-label", "Speed");
    for (const s of speeds) {
      const o = document.createElement("option");
      o.value = String(s);
      o.textContent = `${s}×`;
      o.selected = s === this.speed;
      speed.append(o);
    }
    speed.addEventListener("change", () => this.setSpeed(Number(speed.value)));
    bar.append(restart, this.toggleButton, progress, time, speed);
    return bar;
  }

  // button makes a button with an icon and a label for screen readers.
  private button(className: string, label: string, name: keyof typeof icons, onClick: () => void) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = className;
    b.setAttribute("aria-label", label);
    b.title = label;
    b.append(icon(name));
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
