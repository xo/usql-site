// Takes the images out of the output of the live terminal (D11). usql draws an
// image, such as a chart, with the graphics protocol of Kitty, which
// ghostty-web 0.4.0 does not know. src/scripts/terminal.ts draws the images
// over the terminal instead.
//
// An image is one or more escape sequences, ESC _ G keys ; base64 ESC \. The
// first one has the action a=T, and m=1 says that another one follows. The
// output comes in pieces, and a piece can end inside a sequence.

const ESC = 0x1b;
const start = [ESC, 0x5f, 0x47]; // ESC _ G

/** keysOf reads the keys of a sequence, such as a=T,f=100,m=1. */
function keysOf(text) {
  return Object.fromEntries(text.split(",").map((kv) => kv.split("=")));
}

/**
 * pngSize returns the size of a PNG image, or undefined for another format.
 *
 * @param {string} png the image in base64
 */
export function pngSize(png) {
  // the size is in bytes 16 to 23, which the first 32 characters hold
  const head = atob(png.slice(0, 32));
  if (head.length < 24 || head.slice(1, 4) !== "PNG") return undefined;
  const at = (i) =>
    ((head.charCodeAt(i) << 24) |
      (head.charCodeAt(i + 1) << 16) |
      (head.charCodeAt(i + 2) << 8) |
      head.charCodeAt(i + 3)) >>>
    0;
  return { width: at(16), height: at(20) };
}

/** Splits the output of a terminal into bytes for the terminal and images. */
export class KittyImages {
  #rest = new Uint8Array(0);
  #parts = undefined;

  /**
   * split returns the parts of data in their order: a Uint8Array for the
   * terminal, or the string of a PNG image in base64. It keeps a sequence that
   * data does not end, for the next call.
   *
   * @param {Uint8Array} data
   * @returns {(Uint8Array | string)[]}
   */
  split(data) {
    let buf = data;
    if (this.#rest.length > 0) {
      buf = new Uint8Array(this.#rest.length + data.length);
      buf.set(this.#rest);
      buf.set(data, this.#rest.length);
      this.#rest = new Uint8Array(0);
    }
    const out = [];
    let from = 0;
    for (let i = buf.indexOf(ESC); i !== -1; i = buf.indexOf(ESC, i)) {
      const n = start.findIndex((b, k) => buf[i + k] !== b);
      if (n !== -1 && i + n < buf.length) {
        // another escape sequence
        i++;
        continue;
      }
      // the end is ESC \, and base64 holds no ESC
      const end = n === -1 ? buf.indexOf(ESC, i + start.length) : -1;
      if (end === -1 || end + 1 >= buf.length) {
        this.#rest = buf.slice(i);
        if (i > from) out.push(buf.subarray(from, i));
        return out;
      }
      if (i > from) out.push(buf.subarray(from, i));
      const png = this.#sequence(new TextDecoder().decode(buf.subarray(i + start.length, end)));
      if (png !== undefined) out.push(png);
      i = from = end + 2;
    }
    if (from < buf.length) out.push(buf.subarray(from));
    return out;
  }

  // sequence reads one sequence, and returns the image that it ends.
  #sequence(text) {
    const at = text.indexOf(";");
    const keys = keysOf(at === -1 ? text : text.slice(0, at));
    if (keys.a === "T" && keys.f === "100") this.#parts = [];
    else if (keys.a !== undefined) this.#parts = undefined;
    if (this.#parts === undefined) return undefined;
    this.#parts.push(at === -1 ? "" : text.slice(at + 1));
    if (keys.m === "1") return undefined;
    const png = this.#parts.join("");
    this.#parts = undefined;
    return png === "" ? undefined : png;
  }
}
