// Tests of src/lib/highlight.mjs. They run highlight/, so they need Go. Run
// them with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { codeHTML, collect, heroCode, highlight, key, outputHTML, write } from "./highlight.mjs";

/** text returns the text of a block of HTML, as the copy button copies it. */
function text(html) {
  const code = /<code>([\s\S]*)<\/code>/.exec(html)?.[1] ?? "";
  return code
    .replace(/<[^>]+>/g, "")
    .replaceAll("&lt;", "<")
    .replaceAll("&gt;", ">")
    .replaceAll("&#34;", '"')
    .replaceAll("&#39;", "'")
    .replaceAll("&amp;", "&");
}

test("the key of a block is the key of highlight/main.go", () => {
  // TestKey of highlight/main_test.go checks the same key.
  assert.equal(
    key("sql", "select 1;"),
    "sql:354b7196c9ba5fb4b21cf615bb6ec4cd5c07503c34229feef033fc081a8c03f4"
  );
  assert.equal(key("sql", "select 1;\n\n"), key("sql", "select 1;"));
  assert.notEqual(key("sh", "select 1;"), key("sql", "select 1;"));
});

test("the pages have the colors of the transit that usql has", () => {
  // demo/ builds usql, so its go.mod names the version that usql needs.
  const version = (file) => /github\.com\/xo\/transit (v\S+)/.exec(readFileSync(file, "utf8"))?.[1];
  assert.ok(version("demo/go.mod"));
  assert.equal(version("highlight/go.mod"), version("demo/go.mod"));
});

test("every block of sql, sh and json is colored, and keeps its text", () => {
  write();
  for (const language of ["sql", "sh", "json"]) {
    assert.ok(
      collect().some((b) => b.language === language),
      `the pages have a block of ${language}`
    );
  }
  const blocks = collect().filter((b) => ["sql", "sh", "json"].includes(b.language));
  for (const b of blocks) {
    const html = codeHTML(b.language, b.text);
    assert.ok(html, `highlight.json holds the block ${JSON.stringify(b.text)}`);
    assert.equal(text(html), b.text);
  }
});

test("a block of yaml stays with Expressive Code", () => {
  write();
  const blocks = collect().filter((b) => b.language === "yaml");
  assert.ok(blocks.length > 0);
  for (const b of blocks) assert.equal(codeHTML(b.language, b.text), undefined);
});

test("a block that highlight.json does not hold has no HTML", () => {
  assert.equal(codeHTML("sql", "select " + Math.random()), undefined);
});

test("collect holds the code at the top of the home page", () => {
  const code = heroCode(readFileSync("src/content/docs/index.md", "utf8"));
  assert.ok(code, "the home page has no home.code");
  const keys = collect().map((b) => key(b.language, b.text));
  assert.ok(keys.includes(key("sql", code)));
  assert.equal(heroCode("---\ntitle: A page\n---\n\nText.\n"), undefined);
  assert.equal(heroCode("No front matter.\n"), undefined);
});

test("a block of output has its label, its text and no copy button", () => {
  const out = ' a | "b" \n---+-----\n 1 | <2> \n';
  const html = outputHTML(out);
  assert.match(html, /<figcaption[^>]*>Output<\/figcaption>/);
  assert.doesNotMatch(html, /<button/);
  assert.equal(text(html.replaceAll("&quot;", '"')), out.trimEnd() + " ");
});

test("a block of output with more after the language is a block of output too", () => {
  const { code } = highlight();
  const want = { type: "html", value: outputHTML("a") };
  assert.deepEqual(code({ type: "code", lang: "output", meta: "static", value: "a" }), want);
  assert.deepEqual(code({ type: "code", lang: "output", value: "a" }), want);
});
