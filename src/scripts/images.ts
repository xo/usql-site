// Draws the images of the live terminal over it (D11), because ghostty-web
// 0.4.0 draws none.
//
// Each image has a marker in the buffer of the terminal: one character of a
// private plane of Unicode, at the top left corner of the image, with the
// blank lines that the image covers below it. The image is where its marker
// is. So it moves when the text scrolls, and it goes away when a command
// clears the screen.

import type { Terminal } from "ghostty-web";
import { KittyImages, pngSize } from "../lib/kitty.mjs";

/** An image, and the column of its marker. */
interface Shown {
  element: HTMLImageElement;
  col: number;
  rows: number;
}

// The markers are in the private plane 15, and start again after its end.
const firstMarker = 0xf0000;
const markers = 0xfffd;

export class TerminalImages {
  private readonly images = new KittyImages();
  private readonly shown = new Map<number, Shown>();
  private readonly layer = document.createElement("div");
  private count = 0;
  private waiting = false;

  constructor(
    private readonly term: Terminal,
    private readonly screen: HTMLElement
  ) {
    this.layer.className = "usql-terminal__images";
    screen.append(this.layer);
    const place = () => this.schedule();
    term.onScroll(place);
    term.onResize(place);
    new ResizeObserver(place).observe(screen);
  }

  /** write writes the output data to the terminal, and shows its images. */
  write(data: Uint8Array): void {
    for (const part of this.images.split(data)) {
      if (typeof part === "string") this.show(part);
      else this.term.write(part);
    }
    this.schedule();
  }

  // show adds an image at the cursor. The cursor then is on the last line of
  // the image, where Kitty leaves it.
  private show(png: string): void {
    const size = pngSize(png);
    const canvas = this.screen.querySelector("canvas");
    if (size === undefined || canvas === null) return;
    const { term } = this;
    const box = canvas.getBoundingClientRect();
    const cell = box.height / term.rows;
    // An image that is larger than the terminal gets smaller, and one line
    // stays free for the prompt.
    const scale = Math.min(1, box.width / size.width, (cell * (term.rows - 1)) / size.height);
    const height = size.height * scale;
    const rows = Math.max(Math.ceil(height / cell), 1);
    const element = document.createElement("img");
    element.src = `data:image/png;base64,${png}`;
    element.alt = "An image that usql drew";
    element.hidden = true;
    element.style.width = `${size.width * scale}px`;
    element.style.height = `${height}px`;
    this.layer.append(element);
    this.prune();
    const marker = firstMarker + (this.count++ % markers);
    this.shown.set(marker, { element, col: term.buffer.active.cursorX, rows });
    term.write(`\x1b[8m${String.fromCodePoint(marker)}\x1b[28m${"\n".repeat(rows - 1)}`);
  }

  // prune removes each image whose marker left the buffer. A program on the
  // alternate screen, such as less, hides the buffer and does not end it.
  private prune(): void {
    const buf = this.term.buffer.active;
    if (buf.type === "alternate") return;
    const left = new Set<number>();
    for (let y = 0; y < buf.length; y++) {
      for (const marker of this.markersOf(y)) left.add(marker);
    }
    for (const [marker, { element }] of this.shown) {
      if (left.has(marker)) continue;
      element.remove();
      this.shown.delete(marker);
    }
  }

  // markersOf returns the markers in the line y of the buffer.
  private markersOf(y: number): number[] {
    const line = this.term.buffer.active.getLine(y);
    if (line === undefined) return [];
    const cols = new Set([...this.shown.values()].map((s) => s.col));
    return [...cols]
      .map((col) => line.getCell(col)?.getCode() ?? 0)
      .filter((code) => this.shown.has(code));
  }

  // schedule places the images before the browser draws the next frame.
  private schedule(): void {
    if (this.waiting || this.shown.size === 0) return;
    this.waiting = true;
    requestAnimationFrame(() => {
      this.waiting = false;
      this.place();
    });
  }

  // place puts each image on its marker, and hides one whose marker is not
  // near the lines that the terminal shows.
  private place(): void {
    const canvas = this.screen.querySelector("canvas");
    if (canvas === null) return;
    const { term } = this;
    const host = canvas.getBoundingClientRect();
    const box = this.screen.getBoundingClientRect();
    Object.assign(this.layer.style, {
      left: `${host.left - box.left}px`,
      top: `${host.top - box.top}px`,
      width: `${host.width}px`,
      height: `${host.height}px`,
    });
    const cell = host.height / term.rows;
    const buf = term.buffer.active;
    const top = buf.length - term.rows - term.viewportY;
    const above = Math.max(0, ...[...this.shown.values()].map((s) => s.rows));
    for (const { element } of this.shown.values()) element.hidden = true;
    for (let y = Math.max(0, Math.floor(top) - above); y < top + term.rows; y++) {
      for (const marker of this.markersOf(y)) {
        const { element, col } = this.shown.get(marker)!;
        element.style.left = `${(col * host.width) / term.cols}px`;
        element.style.top = `${(y - top) * cell}px`;
        element.hidden = false;
      }
    }
  }
}
