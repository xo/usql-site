// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { cast } from "./src/lib/cast.mjs";
import { highlight } from "./src/lib/highlight.mjs";
import { anchors, isReferenceLink } from "./src/lib/reference.mjs";
import { releases } from "./src/lib/releases.mjs";
import { schemes } from "./src/lib/schemes.mjs";
import { tabs } from "./src/lib/tabs.mjs";
import { terminal } from "./src/lib/terminal.mjs";

// SITE_URL is the address that the build is published at.
const site = process.env.SITE_URL ?? "https://usql.app";

// referenceAnchors are the anchors of the reference pages, for the link check.
const referenceAnchors = anchors();

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: {
    processor: satteri({
      mdastPlugins: [cast(), schemes(), tabs(), releases(), terminal(), highlight()],
    }),
  },
  // The bundle of ghostty-web, which plays the recordings and draws the live
  // terminal, holds its WebAssembly module and is larger than the 500 kB at
  // which Vite warns. A page loads it only when it has a recording (D8) or a
  // live terminal (D11).
  vite: { build: { chunkSizeWarningLimit: 1000 } },
  integrations: [
    starlight({
      title: "usql",
      description: "A universal command line interface for SQL databases.",
      // The full logo of usql, from xo/usql-logo, takes the place of the
      // title in the bar at the top.
      logo: { src: "./src/assets/logo.svg", replacesTitle: true },
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/usql" }],
      // The image that a link to a page shows when it is shared, which
      // scripts/og.mjs draws. Starlight writes the other tags of Open Graph
      // and the card of X from the title and the description of the page.
      head: [
        { tag: "meta", attrs: { property: "og:image", content: new URL("/og.png", site).href } },
        { tag: "meta", attrs: { property: "og:image:width", content: "1200" } },
        { tag: "meta", attrs: { property: "og:image:height", content: "630" } },
        {
          tag: "meta",
          attrs: {
            property: "og:image:alt",
            content: "The logo of usql, and a query in usql with its result",
          },
        },
      ],
      customCss: ["./src/styles/site.css"],
      // The code blocks have the colors of onedark, the default style of the
      // syntax highlighting of usql, and of the terminal of the recordings.
      // transit colors the blocks of the languages that it has a grammar for,
      // with src/lib/highlight.mjs (D9). Expressive Code colors the others
      // with the same theme of Shiki, so that every code block looks the same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: {
        Head: "./src/components/Head.astro",
        Hero: "./src/components/Hero.astro",
      },
      // A link to a page that does not exist stops the build. A link to a file
      // of public/ passes. The editor at /admin/ is a directory of public/
      // that scripts/prepare.mjs makes, so it is named here, and so is the
      // demo at /demo/, which it also makes (W19). The page
      // /start/try/ runs the demo, and links to the packer's page of it at
      // /demo/, which shows the shell in the whole window. The check cannot
      // see the reference pages, which are Astro pages, so src/lib/reference.mjs
      // passes a link to one of them only when the page has its anchor.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            ["/admin", "/admin/", "/demo", "/demo/"].includes(link) ||
            isReferenceLink(link, referenceAnchors),
        }),
      ],
      sidebar: [
        {
          label: "Get started",
          items: [{ autogenerate: { directory: "start" } }],
        },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Recipes", items: [{ autogenerate: { directory: "recipes" } }] },
        { label: "Charts", items: [{ autogenerate: { directory: "charts" } }] },
        { label: "Databases", items: [{ autogenerate: { directory: "databases" } }] },
        // The reference pages are in src/pages/reference/, and not in the
        // editor. cmd/gen writes their data from usql (W2).
        {
          label: "Reference",
          items: [
            { label: "Command line options", link: "/reference/options/" },
            { label: "Meta commands", link: "/reference/commands/" },
            { label: "Settings and variables", link: "/reference/settings/" },
            { label: "Environment variables", link: "/reference/environment/" },
          ],
        },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
  ],
});
