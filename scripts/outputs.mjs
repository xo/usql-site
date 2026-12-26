// Runs the examples of the pages and compares what usql prints with the pages.
// Run it in the repository root, with the usql of recordings/usql-version on
// the PATH:
//
//   node scripts/outputs.mjs                # check every page
//   node scripts/outputs.mjs guides/copy    # check one page
//   node scripts/outputs.mjs --write        # write the output into the pages
//
// An example is a block of sql or sh with a block of output directly below it.
// Each example runs in a new directory with the files of the recording that
// the page shows first, after the setup of that recording. A block of sql runs
// on the database that the recording opens. The block of output can say more:
//
//   ```output recording="copy"   the files of recordings/copy.yml
//   ```output static             not run, such as the output of a server
//
// A block with a title, such as sql title="report.sql", is a file that the
// examples below it can read. See docs/CONTENT.md.

import { execFileSync, spawnSync } from "node:child_process";
import {
  cpSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { parse } from "yaml";

const pagesDir = "src/content/docs";
const args = process.argv.slice(2);
const write = args.includes("--write");
const only = args.filter((a) => a !== "--write");

const want = readFileSync("recordings/usql-version", "utf8").trim();
const got = execFileSync("usql", ["--version"], { encoding: "utf8" }).trim();
if (got !== `usql ${want}`) {
  console.error(`the usql on the PATH is "${got}", and the site documents usql ${want}`);
  process.exit(1);
}

const tmp = mkdtempSync(join(tmpdir(), "usql-outputs-"));
process.on("exit", () => rmSync(tmp, { recursive: true, force: true }));

/** env returns the environment of an example: nothing of the user's usql. */
function env(home) {
  return {
    PATH: process.env.PATH,
    HOME: home,
    TERM: "dumb",
    TZ: "UTC",
    LANG: "C.UTF-8",
    SHELL: "/bin/sh",
  };
}

/** run runs a shell command in dir, and returns its output and its errors, in order. */
function run(command, dir) {
  const r = spawnSync("sh", ["-c", `exec 2>&1\n${command}`], {
    cwd: dir,
    env: env(dir),
    encoding: "utf8",
    timeout: 30_000,
  });
  if (r.error) throw new Error(`${command}: ${r.error.message}`);
  return r.stdout;
}

const recordings = new Map();

/** recording returns the directory that the setup of a recording makes, and the database that it opens. */
function recording(name) {
  if (!recordings.has(name)) {
    const script = parse(readFileSync(`recordings/${name}.yml`, "utf8"));
    if (script.needs) throw new Error(`recordings/${name}.yml needs a server: use output static`);
    const dir = join(tmp, "recording", name);
    mkdirSync(dir, { recursive: true });
    for (const [file, text] of Object.entries(script.files ?? {})) {
      mkdirSync(dirname(join(dir, file)), { recursive: true });
      writeFileSync(join(dir, file), text);
    }
    for (const command of script.setup ?? []) run(command, dir);
    const open = script.steps.map((s) => s.type).find((t) => /^usql\b/.test(t ?? ""));
    recordings.set(name, { dir, open: open ?? "usql" });
  }
  return recordings.get(name);
}

/** clean returns output as a page shows it: no spaces at the end of a line, one empty line at most. */
function clean(output) {
  return output
    .replace(/[ \t]+$/gm, "")
    .replace(/\n{3,}/g, "\n\n")
    .replace(/^\n+|\n+$/g, "");
}

/** same reports whether two outputs differ only in the token that each dump makes at random. */
function same(a, b) {
  const mask = (s) => s.replace(/(\\(?:un)?restrict) \w+/g, "$1");
  return mask(a) === mask(b);
}

let count = 0;
const wrong = [];

/** page checks the examples of a page, and returns its text with their output. */
function page(name, text) {
  const cast = /^::cast\[.*\]\{name="([^"]+)"/m.exec(text)?.[1];
  const files = new Map();
  let above;
  return text.replace(
    /^( *)```(\w+)(.*)\n([\s\S]*?)^\1```$/gm,
    (block, indent, lang, meta, body, at) => {
      const code = body.replace(new RegExp(`^${indent}`, "gm"), "");
      const example = above;
      above = { lang, code, end: at + block.length };
      const title = /title="([^"]+)"/.exec(meta)?.[1];
      if (title) files.set(title, code);
      if (lang !== "output" || /\bstatic\b/.test(meta)) return block;
      const where = `${name}:${text.slice(0, at).split("\n").length}`;
      if (
        !example ||
        !["sql", "sh"].includes(example.lang) ||
        text.slice(example.end, at).trim() !== ""
      ) {
        throw new Error(`${where}: no block of sql or sh directly above the output`);
      }
      const from = /recording="([^"]+)"/.exec(meta)?.[1] ?? cast;
      if (!from)
        throw new Error(`${where}: the page has no recording: use output recording="name"`);
      const { dir, open } = recording(from);
      const work = join(tmp, "example", String(count++));
      cpSync(dir, work, { recursive: true });
      for (const [file, content] of files) writeFileSync(join(work, file), content);
      let command = example.code;
      if (example.lang === "sql") {
        writeFileSync(join(work, ".example.sql"), example.code);
        command = `${open} -f .example.sql`;
      }
      const printed = clean(run(command, work));
      if (same(printed, clean(code))) return block;
      wrong.push(where);
      if (!write)
        console.log(`${where}: usql prints\n${printed}\n\nand the page shows\n${clean(code)}\n`);
      const lines = printed.split("\n").map((l) => (l === "" ? "" : indent + l));
      return `${indent}\`\`\`output${meta}\n${lines.join("\n")}\n${indent}\`\`\``;
    }
  );
}

for (const file of readdirSync(pagesDir, { recursive: true }).map(String).sort()) {
  const name = file.replace(/\.md$/, "");
  if (name === file || (only.length > 0 && !only.includes(name))) continue;
  const path = join(pagesDir, file);
  const text = readFileSync(path, "utf8");
  if (!/^ *```output/m.test(text)) continue;
  const next = page(name, text);
  if (write && next !== text) writeFileSync(path, next);
}
console.log(`${count} examples, ${wrong.length} ${write ? "written" : "differ"}`);
if (!write && wrong.length > 0) process.exitCode = 1;
