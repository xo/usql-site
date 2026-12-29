// Runs before `astro dev` and `astro build`. It makes public/admin/, the web
// editor of the site, from cms/ and from the Sveltia CMS package of
// package.json, and the colors of the code blocks of the pages:
//
// 1. Removes public/admin/, which an earlier run made.
// 2. Writes public/admin/config.yml: cms/config.yml, with one collection for
//    each file of cms/collections/, in file name order. A collection with no
//    fields gets the fields of cms/fields/page.yml. CMS_AUTH_URL fills in the
//    sign-in service. Without it, base_url is left out, and an editor signs
//    in with a GitHub token.
// 3. Copies cms/admin.html, cms/editor.js, the script of Sveltia CMS and its
//    chunks. The script loads its fonts from cdn.jsdelivr.net. They are
//    copied from their npm packages, and the script points at the copies.
// 4. Writes src/data/generated/highlight.json: the code blocks of the pages,
//    colored by the program highlight/ with transit (D9). See
//    src/lib/highlight.mjs.
// 5. Builds the demo into public/demo/ (W19): the databases, with
//    demo/cmd/mkdata, then the page and the module, with hail's packer.
//    USQL_SITE_NO_DEMO=1 skips the demo, for a quick build.
//
//   node scripts/prepare.mjs

import { cp, mkdir, readdir, readFile, rm, stat, writeFile } from "node:fs/promises";
import { execFileSync } from "node:child_process";
import { join } from "node:path";
import { parse, stringify } from "yaml";
import { write as writeHighlight } from "../src/lib/highlight.mjs";

const root = new URL("..", import.meta.url).pathname;
const adminDir = join(root, "public", "admin");
const sveltiaDir = join(root, "node_modules", "@sveltia", "cms", "dist");

await rm(adminDir, { recursive: true, force: true });

// config.yml
const config = parse(await readFile(join(root, "cms", "config.yml"), "utf8"));
const authURL = process.env.CMS_AUTH_URL ?? "";
if (authURL === "") {
  delete config.backend.base_url;
} else {
  config.backend.base_url = authURL.replace(/\/$/, "");
}
const pageFields = parse(await readFile(join(root, "cms", "fields", "page.yml"), "utf8"));
config.collections = [];
const files = (await readdir(join(root, "cms", "collections"))).filter((f) => f.endsWith(".yml"));
for (const file of files.sort()) {
  const collection = parse(await readFile(join(root, "cms", "collections", file), "utf8"));
  if (!collection?.name) throw new Error(`cms/collections/${file} has no name`);
  if (!collection.files && !collection.fields) collection.fields = pageFields;
  config.collections.push(collection);
}
await mkdir(adminDir, { recursive: true });
const header = "# Made by scripts/prepare.mjs from cms/. Do not edit.\n";
await writeFile(join(adminDir, "config.yml"), header + stringify(config, { lineWidth: 0 }));
await cp(join(root, "cms", "admin.html"), join(adminDir, "index.html"));
await cp(join(root, "cms", "editor.js"), join(adminDir, "editor.js"));

// The fonts of Sveltia CMS, by the address that its script loads them from.
// If a new version of Sveltia CMS asks for another font, the build stops
// here: add its npm package to package.json and a line here.
const fonts = [
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/source-sans-3:vf@5.3.2/latin-wght-normal.woff2",
    "@fontsource-variable/source-sans-3/files/source-sans-3-latin-wght-normal.woff2",
  ],
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/source-sans-3:vf@5.3.2/latin-wght-italic.woff2",
    "@fontsource-variable/source-sans-3/files/source-sans-3-latin-wght-italic.woff2",
  ],
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/noto-mono@5.3.1/latin-400-normal.woff2",
    "@fontsource/noto-mono/files/noto-mono-latin-400-normal.woff2",
  ],
  [
    "https://cdn.jsdelivr.net/fontsource/fonts/material-symbols-outlined:vf@5.3.13/latin-wght-normal.woff2",
    "@fontsource-variable/material-symbols-outlined/files/material-symbols-outlined-latin-wght-normal.woff2",
  ],
];
let script = await readFile(join(sveltiaDir, "sveltia-cms.js"), "utf8");
await mkdir(join(adminDir, "fonts"), { recursive: true });
for (const [url, file] of fonts) {
  const name = file.split("/").pop();
  if (!script.includes(url)) throw new Error(`cms: sveltia-cms.js no longer loads ${url}`);
  script = script.replaceAll(url, `/admin/fonts/${name}`);
  await cp(join(root, "node_modules", file), join(adminDir, "fonts", name));
}
const left = script.match(/https:\/\/cdn\.jsdelivr\.net\/fontsource\/[^`"')]+/);
if (left) throw new Error(`cms: sveltia-cms.js loads a font that is not served here: ${left[0]}`);
await writeFile(join(adminDir, "sveltia-cms.js"), script);

// The script loads its chunks from the directory that it is in, and from
// unpkg.com only when they are not there.
await cp(join(sveltiaDir, "chunks"), join(adminDir, "chunks"), {
  recursive: true,
  filter: (src) => !src.endsWith(".map"),
});

// The colors of the code blocks of the pages, from the program highlight/
// (D9).
const colored = writeHighlight();
console.log(`highlight: colored ${colored} code blocks with transit`);

console.log(
  `cms: wrote public/admin/ with ${config.collections.length} collections` +
    (authURL === "" ? ", and sign-in with a token" : `, and sign-in through ${authURL}`)
);

// The demo: the hail shell with usql, in the browser (W19). The packer builds
// the module with Go, with the tags of GOFLAGS: only the drivers sqlite3wasm
// and duckdbwasm of usql, its chart renderer, and the applets of hail. GitHub
// Pages takes no file over 100 MB, so the tags leave out large applets that
// the demo does not need. -vendor writes the files of ghostty-web beside the
// page, so that it loads nothing from another host (D6). The module of each
// driver, SQLite and DuckDB, goes beside the page too, from the Go module of
// the driver. The driver fetches it when usql first opens a database of it,
// and checks it against the SHA-256 that the driver holds.
if (process.env.USQL_SITE_NO_DEMO === "1") {
  console.log("demo: skipped, because USQL_SITE_NO_DEMO is 1");
} else {
  const demoDir = join(root, "demo");
  const run = (args, env = {}) =>
    execFileSync("go", ["-C", demoDir, ...args], {
      stdio: "inherit",
      env: { ...process.env, ...env },
    });
  await rm(join(root, "public", "demo"), { recursive: true, force: true });
  run(["run", "./cmd/mkdata"]);
  run(
    [
      "tool",
      "web",
      "-go",
      "-vendor",
      "-pkg",
      ".",
      "-session",
      "session.json",
      "-o",
      join(root, "public", "demo"),
    ],
    {
      GOFLAGS:
        "-tags=no_drivers,sqlite3wasm,duckdbwasm,charts," +
        "no_applet_rar,no_applet_unrar,no_applet_7z,no_applet_gpgv",
    }
  );
  const { size } = await stat(join(root, "public", "demo", "main.wasm"));
  if (size > 99_000_000) {
    throw new Error(
      `demo: main.wasm has ${size} bytes, and GitHub Pages takes no file over 100 MB`
    );
  }
  const modules = [
    ["github.com/xo/sqlite3wasm", "sqlite3.wasm"],
    ["github.com/xo/duckdbwasm", "duckdb.wasm"],
  ];
  for (const [mod, file] of modules) {
    const dir = execFileSync("go", ["-C", demoDir, "list", "-m", "-f", "{{.Dir}}", mod], {
      encoding: "utf8",
    }).trim();
    await cp(join(dir, "wasm", file), join(root, "public", "demo", file));
  }
  // The page of the packer names no icon, so a browser asks for
  // /favicon.ico, which the site does not have. The page gets the icon of
  // the site. The page also asks the browser to prefetch the module of each
  // driver, SQLite first, while the person reads the page. The driver
  // fetches its module from the worker that runs Go, which cannot use the
  // preloads of the page, but it gets the copy that the prefetch left in
  // the cache of the browser. So the first open of a database does not wait
  // for the download.
  const page = join(root, "public", "demo", "index.html");
  const html = await readFile(page, "utf8");
  if (!html.includes("</head>")) throw new Error("demo: index.html has no </head>");
  const links = [
    '<link rel="icon" href="/favicon.svg" type="image/svg+xml">',
    ...modules.map(([, file]) => `<link rel="prefetch" href="${file}">`),
  ];
  await writeFile(page, html.replace("</head>", links.join("\n") + "\n</head>"));
  console.log("demo: wrote public/demo/");
}
