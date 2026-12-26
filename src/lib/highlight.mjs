// The code blocks of the pages, colored by the grammars of transit and its
// style onedark (D9). scripts/prepare.mjs calls write before each build: it
// collects every code block of the pages and of the release notes, runs the
// program highlight/, and writes src/data/generated/highlight.json.
// highlight/ colors the languages that it has a grammar for and leaves out
// the others. The Satteri plugin of this file, and the plugin of the release
// notes, then show each block that the file holds with its colored lines. A
// block that the file does not hold, such as a block of yaml or a page that
// the dev server reloads, keeps the colors of Expressive Code. See
// docs/CONTENT.md.

import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { markdownToMdast } from "satteri";
import { parse } from "yaml";

// The root of the repository, where the build and the tests run.
const root = pathToFileURL(process.cwd() + "/");
const outFile = "src/data/generated/highlight.json";

/** normalize returns a text without its last newlines, as a code block holds it. */
export function normalize(text) {
  return text.replace(/\n+$/, "");
}

/**
 * key returns the key of a block in highlight.json: the language of its
 * fence, a colon, and the SHA-256 of its text. highlight/main.go computes the
 * same key.
 */
export function key(language, text) {
  return `${language}:${createHash("sha256").update(normalize(text)).digest("hex")}`;
}

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** files returns the paths of the files under dir, relative to the root, with the extension. */
function files(dir, ext) {
  const path = fileURLToPath(new URL(dir, root));
  if (!existsSync(path)) return [];
  return readdirSync(path, { recursive: true })
    .map(String)
    .filter((f) => f.endsWith(ext))
    .map((f) => join(dir, f));
}

/** codeNodes appends the code nodes of an mdast tree that have a language to out. */
function codeNodes(node, out) {
  if (node.type === "code" && node.lang) out.push(node);
  for (const child of node.children ?? []) codeNodes(child, out);
  return out;
}

/** heroCode returns the code of "home" in the front matter of a page, or undefined. */
export function heroCode(md) {
  const front = /^---\n([\s\S]*?)\n---\n/.exec(md);
  return front ? parse(front[1])?.home?.code : undefined;
}

/**
 * collect returns every code block of the pages and of the release notes
 * that has a language, once, and the code at the top of the home page. It parses the Markdown with the parser of the
 * build, so a block has the text that the plugins see.
 */
export function collect() {
  const blocks = new Map();
  const add = (md, features) => {
    for (const node of codeNodes(markdownToMdast(md, { position: false, features }), [])) {
      blocks.set(key(node.lang, node.value), { language: node.lang, text: normalize(node.value) });
    }
  };
  for (const f of files("src/content/docs/", ".md")) {
    const md = readFileSync(fileURLToPath(new URL(f, root)), "utf8");
    add(md, { directive: true, frontmatter: true });
    const code = heroCode(md);
    if (code) blocks.set(key("sql", code), { language: "sql", text: normalize(code) });
  }
  // The notes of the releases, with the features that src/lib/releases.mjs
  // reads them with.
  const releases = new URL("src/data/generated/releases.json", root);
  if (existsSync(releases)) {
    for (const r of JSON.parse(readFileSync(releases, "utf8")).releases) {
      add(r.body, { gfm: { footnotes: false }, frontmatter: false });
    }
  }
  return [...blocks.values()];
}

/**
 * write runs highlight/ with every code block of the pages, and writes
 * highlight.json. It returns the number of blocks that highlight/ colored.
 */
export function write() {
  const out = execFileSync("go", ["run", "."], {
    cwd: fileURLToPath(new URL("highlight/", root)),
    input: JSON.stringify(collect()),
    env: { ...process.env, GOWORK: "off" },
    maxBuffer: 64 << 20,
  });
  writeFileSync(fileURLToPath(new URL(outFile, root)), out);
  cache = undefined;
  return Object.keys(JSON.parse(String(out)).blocks).length;
}

let cache;

/** data returns highlight.json, or undefined when no build has written it. */
function data() {
  if (cache === undefined) {
    const file = new URL(outFile, root);
    cache = existsSync(file) ? JSON.parse(readFileSync(file, "utf8")) : null;
  }
  return cache ?? undefined;
}

/** lines returns the colored lines of a code block as HTML, or undefined. */
export function lines(language, text) {
  return data()?.blocks[key(language, text)];
}

// The languages of a shell. Expressive Code draws a block of one of them in
// the frame of a terminal, with a bar at the top, and so does codeHTML.
const terminals = new Set(["sh", "bash"]);

/**
 * codeHTML returns a code block with the colors of transit, or undefined
 * when highlight.json does not hold it. The block has the frame and the copy
 * button of Expressive Code, and src/scripts/code.ts copies the text.
 */
export function codeHTML(language, text) {
  const colored = lines(language, text);
  if (!colored) return undefined;
  const terminal = terminals.has(language);
  return (
    `<figure class="usql-code${terminal ? " usql-code--terminal" : ""} not-content">` +
    (terminal
      ? `<figcaption class="usql-code__bar"><span class="sr-only">Terminal window</span></figcaption>`
      : "") +
    `<pre class="usql-code__pre" data-language="${escape(language)}" tabindex="0"><code>${colored.join("\n")}</code></pre>` +
    `<div class="usql-code__copy"><span class="usql-code__feedback" aria-live="polite"></span>` +
    `<button type="button" title="Copy to clipboard" aria-label="Copy to clipboard"></button></div>` +
    `</figure>`
  );
}

/**
 * outputHTML returns a block of the language output: what usql prints for the
 * block above it. It has the label Output and no copy button, so that a reader
 * does not take it for something to run.
 */
export function outputHTML(text) {
  return (
    `<figure class="usql-code usql-code--output not-content">` +
    `<figcaption class="usql-code__label">Output</figcaption>` +
    `<pre class="usql-code__pre" tabindex="0"><code>${escape(normalize(text))}</code></pre>` +
    `</figure>`
  );
}

/**
 * The Satteri plugin that shows a code block with the colors of transit
 * (D9), and a block of the language output with outputHTML. A block that highlight.json does not hold stays with Expressive Code,
 * and so does a block with more than a language after its fence, such as
 * title="query.sql", because Expressive Code reads it.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function highlight() {
  return {
    name: "usql-highlight",
    code(node) {
      // The words after output are for scripts/outputs.mjs.
      if (node.lang === "output") return { type: "html", value: outputHTML(node.value) };
      if (!node.lang || node.meta) return;
      const html = codeHTML(node.lang, node.value);
      if (html) return { type: "html", value: html };
    },
  };
}
