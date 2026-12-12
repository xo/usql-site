// A Markdown plugin for the live terminal of the site (D11). A page holds it
// with a leaf directive on a line of its own:
//
//   ::terminal[Run usql in your browser]
//
// The label is the text of the button. The plugin turns the directive into
// a figure with the button, a status line and an empty screen, which
// src/scripts/terminal.ts fills when the reader presses the button. The
// terminal runs the demo that scripts/prepare.mjs builds into public/demo/
// (W19). The build stops when public/demo/ does not hold it, unless
// USQL_SITE_NO_DEMO is 1, which skips the demo for a quick build.

import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";

const demoDir = new URL("../../public/demo/", import.meta.url);

/** The files of the demo that the terminal loads. */
export const demoFiles = ["main.wasm", "wasm_exec.js", "worker.js", "session.json"];

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return s
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** checkDemo throws when public/demo/ lacks a file of the demo. */
function checkDemo(where) {
  if (process.env.USQL_SITE_NO_DEMO === "1") return;
  for (const f of demoFiles) {
    if (!existsSync(new URL(f, demoDir))) {
      throw new Error(
        `${where}: public/demo/${f} does not exist. Run node scripts/prepare.mjs, ` +
          "which builds the demo"
      );
    }
  }
}

/**
 * The Satteri plugin that turns ::terminal directives into figures.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function terminal() {
  return {
    name: "usql-terminal",
    leafDirective(node, ctx) {
      if (node.name !== "terminal") return;
      const where = ctx.fileURL ? fileURLToPath(ctx.fileURL) : "a page";
      checkDemo(where);
      const label = ctx.textContent(node).trim() || "Run usql in your browser";
      return {
        type: "html",
        value:
          `<figure class="usql-terminal not-content">` +
          `<button type="button" class="usql-terminal__start sl-link-button primary">${escape(label)}</button>` +
          `<p class="usql-terminal__status" role="status" hidden></p>` +
          `<div class="usql-terminal__screen" hidden></div>` +
          `<noscript><p>The live terminal needs JavaScript.</p></noscript>` +
          `</figure>`,
      };
    },
  };
}
