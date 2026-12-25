// Makes public/og.png, the image that a link to a page of the site shows when
// it is shared. At the left are the logo of usql and what usql is. At the
// right is the query of the recording "tour" and its result, in a terminal
// window. usql runs the query, so the result is its real output. highlight/
// colors the query, as it colors the code blocks (D9). Run the script in the
// root of the repository, with usql on the PATH and the DejaVu fonts
// installed, and commit the image:
//
//   node scripts/og.mjs

import { execFileSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import sharp from "sharp";

const width = 1200;
const height = 630;

// The query of recordings/tour.yml, on more lines.
const database = "books.db";
const query = `select a.name, count(*) as books,
  min(b.published) as first
from authors a
join books b on b.author_id = a.id
group by a.name
order by books desc;`;

/** escape returns s with the characters that SVG reads replaced. */
function escape(s) {
  return s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

const result = execFileSync("usql", ["-X", "-c", query, `sq:${database}`], {
  cwd: "public/downloads/tour",
  encoding: "utf8",
  env: { ...process.env, PAGER: "cat" },
});

const highlighted = execFileSync("go", ["run", "."], {
  cwd: "highlight",
  input: JSON.stringify([{ language: "sql", text: query }]),
  encoding: "utf8",
  env: { ...process.env, GOWORK: "off" },
});
const [colored] = Object.values(JSON.parse(highlighted).blocks);

// The lines of the terminal, as in the recording: the query after the green
// prompt of usql, and then the result.
const prompt = (end) => `<tspan fill="#98c379">sq:${database}${escape(end)}</tspan> `;
const lines = [
  ...colored.map(
    (line, i) =>
      prompt(i === 0 ? "=>" : "->") +
      line
        .replaceAll(/<span style="color:(#[0-9a-f]+)">/g, '<tspan fill="$1">')
        .replaceAll("</span>", "</tspan>")
  ),
  ...result.trimEnd().split("\n").map(escape),
  "",
  prompt("=>"),
];

// The window of the terminal has the colors of the player of the recordings
// (src/styles/site.css), and is in the middle of the height.
const win = { x: 560, width: 580, bar: 36, pad: 22, line: 27 };
win.height = win.bar + 2 * win.pad + lines.length * win.line;
win.y = Math.round((height - win.height) / 2);
const code = lines
  .map((line, i) => {
    const y = win.y + win.bar + win.pad + 19 + i * win.line;
    return `<text x="${win.x + win.pad}" y="${y}" xml:space="preserve">${line}</text>`;
  })
  .join("\n");
const dots = ["#ff5f57", "#febc2e", "#28c840"]
  .map((fill, i) => {
    const cx = win.x + 20 + i * 20;
    return `<circle cx="${cx}" cy="${win.y + win.bar / 2}" r="6" fill="${fill}"/>`;
  })
  .join("");

// The logo, with its letters as paths, so that it needs no font.
const logo = (await readFile("src/assets/logo.svg", "utf8")).replace(
  /^<svg[^>]*?(viewBox="[^"]*")[^>]*>/,
  '<svg xmlns="http://www.w3.org/2000/svg" x="60" y="82" width="400" height="135" $1>'
);

const sans = "font-family:DejaVu Sans, sans-serif";
const mono = "font-family:DejaVu Sans Mono, monospace";
const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
<rect width="100%" height="100%" fill="#1b1d23"/>
${logo}
<text x="62" y="290" fill="#56b6c2" style="${sans};font-size:36px">One command line</text>
<g fill="#abb2bf" style="${sans};font-size:26px">
<text x="62" y="352">for PostgreSQL, MySQL, SQLite,</text>
<text x="62" y="390">SQL Server, Oracle, DuckDB</text>
<text x="62" y="428">and many other databases.</text>
</g>
<text x="62" y="560" fill="#7f848e" style="${mono};font-size:24px">usql.app</text>
<clipPath id="window"><rect x="${win.x}" y="${win.y}" width="${win.width}" height="${win.height}" rx="10"/></clipPath>
<g clip-path="url(#window)">
<rect x="${win.x}" y="${win.y}" width="${win.width}" height="${win.height}" fill="#282c34"/>
<rect x="${win.x}" y="${win.y}" width="${win.width}" height="${win.bar}" fill="#2c313a"/>
<rect x="${win.x}" y="${win.y + win.bar - 1}" width="${win.width}" height="1" fill="#181a1f"/>
${dots}
</g>
<g fill="#abb2bf" style="${mono};font-size:18px">
${code}
</g>
</svg>`;

await sharp(Buffer.from(svg)).png({ compressionLevel: 9 }).toFile("public/og.png");
console.log("og: wrote public/og.png");
