// The live terminal of the site (D11). A page holds it with the directive
// ::terminal, which src/lib/terminal.mjs turns into a figure with a button.
// When the reader presses the button, this script draws a terminal of
// ghostty-web, the same terminal that plays the recordings, and runs the
// demo in a Web Worker: the hail shell with usql, built to WebAssembly
// (W19). scripts/prepare.mjs builds the demo into public/demo/ with hail's
// packer: main.wasm, the wasm_exec.js of Go, worker.js of hail,
// session.json and theme.json. The module of each driver, sqlite3.wasm and
// duckdb.wasm, is there too. The driver fetches it when usql first opens a
// database of it.
//
// This script does what public/demo/page.js of the packer does, with the
// ghostty-web of the site in place of the copy beside that page. worker.js
// holds the messages between the two. public/demo/ also serves the packer's
// own page, which shows the shell in the whole window.
//
// A page with a terminal prefetches the files of the demo when it is idle,
// so that the shell starts at once when the reader asks, and the first open
// of a database does not wait for its driver. Other pages fetch nothing of
// the demo, because it is large.
//
// window.usqlTerminal is for the browser test in test/ and for a person at
// the console of the browser. Its state is "ready", "loading", "running",
// "exited" or "failed", and its term is the Terminal of ghostty-web once it
// runs.

import type { Terminal } from "ghostty-web";
import { TerminalImages } from "./images";

declare global {
  interface Window {
    usqlTerminal?: { readonly state: string; readonly term?: Terminal };
  }
}

const base = "/demo/";

// The files of the demo that the page prefetches. The worker fetches
// main.wasm and wasm_exec.js, and the drivers fetch their modules, from the
// cache of the browser.
const prefetchFiles = [
  "worker.js",
  "wasm_exec.js",
  "session.json",
  "theme.json",
  "main.wasm",
  "sqlite3.wasm",
  "duckdb.wasm",
];

/**
 * prefetchDemo puts the files of the demo in the cache of the browser. A
 * browser that supports rel=prefetch fetches them at the lowest priority.
 * Safari does not support it, so there a fetch with a low priority takes its
 * place. Nothing is fetched when the reader asks to save data.
 */
function prefetchDemo() {
  const nav = navigator as Navigator & { connection?: { saveData?: boolean } };
  if (nav.connection?.saveData) return;
  const prefetch = document.createElement("link").relList?.supports?.("prefetch") ?? false;
  for (const f of prefetchFiles) {
    const href = base + f;
    if (prefetch) {
      const l = document.createElement("link");
      l.rel = "prefetch";
      l.href = href;
      document.head.append(l);
    } else {
      fetch(href, { priority: "low" } as RequestInit)
        .then((r) => r.body?.pipeTo(new WritableStream()))
        .catch(() => {});
    }
  }
}

/** whenIdle runs f after the page loads, when the browser is idle. */
function whenIdle(f: () => void) {
  const idle = () =>
    "requestIdleCallback" in window
      ? requestIdleCallback(f, { timeout: 5000 })
      : setTimeout(f, 1000);
  if (document.readyState === "complete") idle();
  else window.addEventListener("load", idle, { once: true });
}

/** The session of session.json: a line to show first, and the options. */
interface Session {
  banner?: string;
  options?: Record<string, unknown>;
}

/**
 * withZone gives the shell the time zone of the browser in TZ, such as
 * Asia/Tokyo, when env sets no TZ. This is what page.js of hail's packer does.
 * The browser gives hail no /etc/localtime, and without TZ hail shows the time
 * in UTC. hail has the database of time zones built in, so the name gives the
 * rules of the zone.
 */
function withZone(env: string[]): string[] {
  let zone = "";
  try {
    zone = Intl.DateTimeFormat().resolvedOptions().timeZone || "";
  } catch (err) {
    console.warn("time zone:", err);
  }
  if (zone === "" || env.some((v) => v.startsWith("TZ="))) return env;
  return env.concat(`TZ=${zone}`);
}

/**
 * withGraphics tells usql that the terminal draws the images of Kitty, which
 * TerminalImages does. The packer's own page at /demo/ draws none, so
 * session.json does not say it.
 */
function withGraphics(env: string[]): string[] {
  return env.concat("USQL_TERM_GRAPHICS=kitty");
}

/** readJSON fetches a file of the demo, and returns undefined when it fails. */
async function readJSON<T>(name: string): Promise<T | undefined> {
  try {
    const r = await fetch(base + name);
    if (r.ok) return (await r.json()) as T;
  } catch (err) {
    console.warn(`${name}:`, err);
  }
  return undefined;
}

/**
 * catchInsertions sends to typed the text that reaches the screen with no
 * key that ghostty-web handled, as page.js of the packer does.
 *
 * ghostty-web 0.4.0 reads text only from keydown and from the end of a
 * composition. Text that comes with no key it handled is lost otherwise: an
 * on-screen keyboard, dictation, some input methods, a drop, and
 * Input.insertText of the DevTools protocol. ghostty-web cancels each keydown
 * that it sends, and a browser fires no beforeinput for a cancelled key. On a
 * slow machine, Chrome can still fire it, after the keydown and before the
 * keyup. keyTexts holds the text of each key that ghostty-web sent, by its
 * code, from its keydown to its keyup, so that the text never goes twice. A
 * composition and a paste have input types of their own, which ghostty-web
 * handles.
 */
function catchInsertions(screen: HTMLElement, typed: (data: string) => void) {
  const keyTexts = new Map<string, string>();
  window.addEventListener("keydown", (e) => {
    if (e.defaultPrevented && e.key.length === 1) keyTexts.set(e.code || e.key, e.key);
  });
  window.addEventListener("keyup", (e) => keyTexts.delete(e.code || e.key));
  // A key that is down when the page loses the focus sends no keyup.
  window.addEventListener("blur", () => keyTexts.clear());
  const sentByKey = (text: string) => {
    for (const [code, t] of keyTexts) {
      if (t === text) {
        keyTexts.delete(code);
        return true;
      }
    }
    return false;
  };
  // insertReplacementText is left out: the terminal holds no text for an
  // autocorrect to replace, so the corrected word would follow the typed one.
  const insertions = new Set(["insertText", "insertFromDrop"]);
  screen.addEventListener("beforeinput", (e) => {
    if (!insertions.has(e.inputType) || e.isComposing) return;
    e.preventDefault();
    const text = e.data ?? e.dataTransfer?.getData("text/plain") ?? "";
    if (text === "" || sentByKey(text)) return;
    typed(text);
  });
}

/** start runs the demo in the figure. */
async function start(figure: HTMLElement, view: { state: string; term?: Terminal }) {
  const button = figure.querySelector<HTMLButtonElement>(".usql-terminal__start");
  const status = figure.querySelector<HTMLElement>(".usql-terminal__status");
  const screen = figure.querySelector<HTMLElement>(".usql-terminal__screen");
  if (!button || !status || !screen) return;
  const say = (text: string) => {
    status.textContent = text;
    status.hidden = text === "";
  };
  button.disabled = true;
  view.state = "loading";
  say("Loading usql…");
  const [ghostty, session, colors] = await Promise.all([
    import("ghostty-web"),
    readJSON<Session>("session.json"),
    readJSON<Record<string, unknown>>("theme.json"),
  ]);
  await ghostty.init();
  // The colors of onedark, the default style of hail and of usql, stay
  // where theme.json gives no color.
  const theme: Record<string, string> = {
    background: "#282c34",
    foreground: "#abb2bf",
    cursor: "#abb2bf",
    cursorAccent: "#282c34",
  };
  for (const key of Object.keys(theme)) {
    const c = colors?.[key];
    if (typeof c === "string") theme[key] = c;
  }
  screen.style.background = theme.background;
  screen.hidden = false;
  button.hidden = true;
  const term = new ghostty.Terminal({
    cursorBlink: true,
    fontFamily: 'ui-monospace, "SF Mono", Menlo, Consolas, "DejaVu Sans Mono", monospace',
    fontSize: 14,
    scrollback: 5000,
    theme,
  });
  const fit = new ghostty.FitAddon();
  term.loadAddon(fit);
  term.open(screen);
  fit.fit();
  fit.observeResize();
  view.term = term;
  const images = new TerminalImages(term, screen);

  const worker = new Worker(base + "worker.js");
  let running = false;
  const startSession = () => {
    running = true;
    worker.postMessage({
      type: "start",
      runtime: base + "wasm_exec.js",
      module: base + "main.wasm",
      options: {
        ...session?.options,
        env: withGraphics(
          withZone(Array.isArray(session?.options?.env) ? (session?.options?.env as string[]) : [])
        ),
        cols: term.cols,
        rows: term.rows,
      },
    });
  };
  worker.onmessage = (e: MessageEvent) => {
    const msg = e.data;
    switch (msg.type) {
      case "output":
        say("");
        view.state = "running";
        // ghostty-web 0.4.0 throws a RangeError on an empty write.
        if (msg.data.length > 0) images.write(msg.data);
        break;
      case "exit":
        running = false;
        view.state = "exited";
        term.write(`\r\n[exit status ${msg.status}. Press a key for a new shell.]\r\n`);
        break;
      case "log":
        term.write(`\x1b[31m${String(msg.text).replace(/\n/g, "\r\n")}\x1b[0m\r\n`);
        break;
      case "error":
        running = false;
        view.state = "failed";
        say("");
        term.write(`\r\n\x1b[31m[${msg.message}]\x1b[0m\r\n`);
        break;
    }
  };
  worker.onerror = (e) => {
    view.state = "failed";
    say(`usql did not start: ${e.message}`);
  };

  // ghostty-web copies a selection when the mouse lets it go. Ctrl-C with a
  // selection only clears it, as in a terminal emulator. Otherwise Ctrl-C
  // goes to the shell as an interrupt. ghostty-web takes true from this
  // handler to mean that the page handled the key.
  term.attachCustomKeyEventHandler((e: KeyboardEvent) => {
    const c = e.code === "KeyC" || e.key === "c" || e.key === "C";
    if (e.type === "keydown" && e.ctrlKey && !e.altKey && c && term.hasSelection()) {
      navigator.clipboard?.writeText(term.getSelection()).catch(() => {});
      term.clearSelection();
      return true;
    }
    return false;
  });
  const typed = (data: string) => {
    if (!running) {
      startSession();
      return;
    }
    if (data === "\x03") worker.postMessage({ type: "interrupt" });
    else worker.postMessage({ type: "input", data });
  };
  term.onData(typed);
  catchInsertions(screen, typed);
  term.onResize(({ cols, rows }: { cols: number; rows: number }) => {
    worker.postMessage({ type: "resize", cols, rows });
  });
  if (session?.banner) term.write(session.banner.replace(/\r?\n/g, "\r\n"));
  startSession();
  term.focus();
}

const figures = document.querySelectorAll<HTMLElement>("figure.usql-terminal");
if (figures.length > 0) {
  whenIdle(prefetchDemo);
  // The page also loads the module of ghostty-web ahead, which start imports
  // again from the cache of modules.
  whenIdle(() => void import("ghostty-web").catch(() => {}));
}
for (const figure of figures) {
  const view = { state: "ready" as string, term: undefined as Terminal | undefined };
  window.usqlTerminal = view;
  figure.querySelector(".usql-terminal__start")?.addEventListener("click", () => {
    start(figure, view).catch((err) => {
      view.state = "failed";
      const status = figure.querySelector<HTMLElement>(".usql-terminal__status");
      if (status) {
        status.textContent = `usql did not start: ${err instanceof Error ? err.message : err}`;
        status.hidden = false;
      }
    });
  });
}
