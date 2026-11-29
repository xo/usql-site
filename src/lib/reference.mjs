// The facts of the reference pages of src/pages/reference/. cmd/gen writes
// the files of src/data/generated/reference-*.json from the release of usql
// that go.mod pins (D7). Each item of a file has an id, which is its anchor
// on its page.
//
// The pages are Astro pages and not Markdown, so the link check of the build
// cannot see them. isReferenceLink tells it which links to them are good: a
// link to a page, or to an anchor that the page has.

import { readFileSync } from "node:fs";

/** read returns the content of a file of src/data/generated. */
function read(name) {
  return JSON.parse(readFileSync(new URL(`../data/generated/${name}`, import.meta.url), "utf8"));
}

/** dumpOptionsID is the anchor of the options of a dump on the options page. */
export const dumpOptionsID = "options-of-a-dump";

/** configKeysID is the anchor of the keys of config.yaml on the settings page. */
export const configKeysID = "keys-of-config-yaml";

/**
 * anchors returns the anchors of each reference page, by the name of the
 * page in its path, as options for /reference/options/.
 *
 * @returns {Map<string, Set<string>>}
 */
export function anchors() {
  const options = read("reference-options.json");
  const commands = read("reference-commands.json");
  const settings = read("reference-settings.json");
  const environment = read("reference-environment.json");
  /** @type {(items: { id: string }[]) => string[]} */
  const ids = (items) => items.map((i) => i.id).filter((id) => id !== "");
  return new Map([
    [
      "options",
      new Set([
        dumpOptionsID,
        ...ids(options.sections),
        ...options.sections.flatMap((/** @type {any} */ s) => ids(s.options)),
        ...ids(options.dump),
      ]),
    ],
    [
      "commands",
      new Set([
        ...ids(commands.sections),
        ...commands.sections.flatMap((/** @type {any} */ s) => ids(s.commands)),
      ]),
    ],
    [
      "settings",
      new Set([
        configKeysID,
        ...ids(settings.sections),
        ...settings.sections.flatMap((/** @type {any} */ s) => ids(s.entries)),
      ]),
    ],
    ["environment", new Set(ids(environment.variables))],
  ]);
}

const linkRE = /^\/reference\/([a-z]+)\/?(?:#(.*))?$/;

/**
 * isReferenceLink reports whether link names a reference page, or an anchor
 * that the page has, as /reference/settings/#print-border.
 *
 * @param {string} link
 * @param {Map<string, Set<string>>} pages the anchors of the pages
 */
export function isReferenceLink(link, pages) {
  const m = linkRE.exec(link);
  if (!m) {
    return false;
  }
  const ids = pages.get(m[1]);
  return ids !== undefined && (m[2] === undefined || m[2] === "" || ids.has(m[2]));
}

/**
 * release returns the words that name the release of usql in version, for
 * the first line of a page. A build against a usql of a go.work file has the
 * version (devel).
 *
 * @param {string} version
 */
export function release(version) {
  return version.startsWith("v") ? `usql ${version}` : "the usql that the site documents";
}
