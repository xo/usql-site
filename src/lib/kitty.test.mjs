import assert from "node:assert/strict";
import test from "node:test";
import { KittyImages, pngSize } from "./kitty.mjs";

const bytes = (s) => new TextEncoder().encode(s);

/** run splits the pieces, and joins the text between two images. */
function run(pieces) {
  const images = new KittyImages();
  const out = [];
  for (const p of pieces.flatMap((s) => images.split(bytes(s)))) {
    const part = typeof p === "string" ? { png: p } : new TextDecoder().decode(p);
    if (typeof part === "string" && typeof out.at(-1) === "string") out[out.length - 1] += part;
    else out.push(part);
  }
  return out;
}

const output =
  "a\x1b[1mb\x1b_Ga=T,f=100,m=1;\x1b\\\x1b_Gm=1;aGVs\x1b\\\x1b_Gm=0;bG8=\x1b\\\nc\x1b]0;t\x07";
const want = ["a\x1b[1mb", { png: "aGVsbG8=" }, "\nc\x1b]0;t\x07"];

test("an image comes out of the output", () => {
  assert.deepEqual(run([output]), want);
});

test("a piece of the output can end at any byte", () => {
  for (let i = 1; i < output.length; i++) {
    assert.deepEqual(run([output.slice(0, i), output.slice(i)]), want, `cut at ${i}`);
  }
  assert.deepEqual(run([...output]), want);
});

test("an image in one sequence", () => {
  assert.deepEqual(run(["\x1b_Ga=T,f=100;QQ==\x1b\\"]), [{ png: "QQ==" }]);
});

test("a command with no PNG image shows nothing", () => {
  assert.deepEqual(run(["a\x1b_Ga=d\x1b\\b\x1b_Ga=T,f=24,s=1,v=1;AAAA\x1b\\c"]), ["abc"]);
});

test("the size of a PNG image", () => {
  const head = Buffer.alloc(24);
  head.write("\x89PNG\r\n\x1a\n", "latin1");
  head.writeUInt32BE(640, 16);
  head.writeUInt32BE(320, 20);
  assert.deepEqual(pngSize(head.toString("base64")), { width: 640, height: 320 });
  assert.equal(pngSize("aGVsbG8="), undefined);
});
