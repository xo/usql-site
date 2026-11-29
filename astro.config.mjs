// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { cast } from "./src/lib/cast.mjs";
import { anchors, isReferenceLink } from "./src/lib/reference.mjs";
import { releases } from "./src/lib/releases.mjs";
import { schemes } from "./src/lib/schemes.mjs";
import { tabs } from "./src/lib/tabs.mjs";

// SITE_URL is the address that the build is published at.
const site = process.env.SITE_URL ?? "https://usql.app";

// referenceAnchors are the anchors of the reference pages, for the link check.
const referenceAnchors = anchors();

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: { processor: satteri({ mdastPlugins: [cast(), schemes(), tabs(), releases()] }) },
  // The bundle of ghostty-web, which plays the recordings, holds its
  // WebAssembly module and is larger than the 500 kB at which Vite warns. A
  // page loads it only when it has a recording (D8).
  vite: { build: { chunkSizeWarningLimit: 1000 } },
  integrations: [
    starlight({
      title: "usql",
      description: "A universal command line interface for SQL databases.",
      logo: { src: "./src/assets/logo.svg" },
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/usql" }],
      editLink: { baseUrl: "https://github.com/xo/usql-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      components: { Head: "./src/components/Head.astro" },
      // A link to a page that does not exist stops the build. A link to a file
      // of public/ passes. The editor at /admin/ is a directory of public/
      // that scripts/prepare.mjs makes, so it is named here. The check cannot
      // see the reference pages, which are Astro pages, so src/lib/reference.mjs
      // passes a link to one of them only when the page has its anchor.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/admin" || link === "/admin/" || isReferenceLink(link, referenceAnchors),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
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
