// The pages of the charts show the files of gallery/. This test stops a page
// that shows other code than the file that drew its picture.

import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";

const root = new URL("../../", import.meta.url);
const read = (path) => readFileSync(new URL(path, root), "utf8");
const page = (name) => read(`src/content/docs/charts/${name}.md`);

/** blocks returns the code of each block of the language in the page. */
function blocks(text, lang) {
  return [...text.matchAll(new RegExp(`^\`\`\`${lang}\\n([\\s\\S]*?)^\`\`\``, "gm"))].map(
    (m) => m[1]
  );
}

const scripts = readdirSync(new URL("gallery/", root))
  .filter((f) => f.endsWith(".sql"))
  .map((f) => f.slice(0, -4));

test("a page shows each script of the gallery", () => {
  const shown = [...blocks(page("gallery"), "sql"), ...blocks(page("live-prices"), "sql")];
  for (const name of scripts.filter((n) => n !== "co2")) {
    assert.ok(shown.includes(read(`gallery/${name}.sql`)), `no page shows gallery/${name}.sql`);
  }
});

test("the tutorial shows each of its files", () => {
  const text = page("tutorial");
  const shown = blocks(text, "json");
  for (const n of [1, 2, 3, 4, 5]) {
    assert.ok(
      shown.includes(read(`gallery/charts/co2-${n}.json`)),
      `the tutorial differs from co2-${n}.json`
    );
  }
  // co2.sql has the size and the file of each picture, so only its table is
  // the same as in the page
  const table = read("gallery/co2.sql").split("\n\n")[0] + "\n";
  assert.ok(blocks(text, "sql").includes(table), "the tutorial makes another table than co2.sql");
});

test("the page of the prices shows its Vega-Lite file", () => {
  assert.ok(blocks(page("live-prices"), "json").includes(read("gallery/charts/stock.json")));
});

test("the downloads are the files of the gallery", () => {
  for (const name of scripts) {
    assert.equal(read(`public/downloads/gallery/${name}.sql`), read(`gallery/${name}.sql`));
  }
  for (const f of readdirSync(new URL("gallery/charts/", root))) {
    assert.equal(read(`public/downloads/gallery/${f}`), read(`gallery/charts/${f}`));
  }
});

test("the page of the kinds shows the script of the demo", () => {
  const shown = blocks(page("kinds"), "sql");
  const parts = read("demo/home/charts.sql").split("\n\n").slice(1);
  assert.equal(parts.length, 7);
  for (const part of parts) {
    const sql = part.trimEnd().replace(/^--.*\n/, "") + "\n";
    assert.ok(shown.includes(sql), `the page does not show:\n${sql}`);
  }
});
