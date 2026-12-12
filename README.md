<div align="center">
  <img src="https://raw.githubusercontent.com/xo/usql-logo/main/usql.png" alt="usql logo" height="120">
</div>

<div align="center">
  <a href="https://usql.app" title="usql.app">usql.app</a> |
  <a href="#run-it" title="Run it">Run it</a> |
  <a href="#check-a-change" title="Check a change">Check a change</a> |
  <a href="#layout" title="Layout">Layout</a>
</div>

<br/>

The documentation site of [usql](https://github.com/xo/usql), at
[usql.app](https://usql.app).

[![Site Build][site-ci-status]][site-ci]
[![Discord Discussion][discord-status]][discord]

The site is static. [Astro](https://astro.build) and
[Starlight](https://starlight.astro.build) build it.
The pages are Markdown files in this repository. People edit them in the
browser at `https://usql.app/admin/`, which is
[Sveltia CMS](https://sveltiacms.app). The repository takes no pull requests
and no issues. Suggest a change in its discussions (D10).

## Run it

You need Node.js 22.23.4 or later, pnpm and Go. Any pnpm works: it downloads
and runs pnpm 12.26.0, the version that `package.json` pins. The build runs Go
to color the code blocks with transit. The recordings also need CMake, Zig and
a C compiler. The site uses pnpm only, and npm refuses to install it.

```bash
pnpm install
pnpm run dev
```

The site is at `http://localhost:4321/`, and the editor is at
`http://localhost:4321/admin/`. Choose "Work with Local Repository" in the
editor to edit the files of your checkout. `pnpm run build` writes the site to
`dist/`.

## Check a change

```bash
bash scripts/precommit.sh
```

Read the last line for the verdict.

## Layout

| Path                                             | What it holds                                                              |
| ------------------------------------------------ | -------------------------------------------------------------------------- |
| `src/content/docs/`                              | the pages, one Markdown file each                                          |
| `src/lib/`                                       | the Markdown plugins, such as the one for recordings                       |
| `src/scripts/`, `src/components/`, `src/styles/` | the player of the recordings, and the look of the site                     |
| `cms/`                                           | the web editor. `scripts/prepare.mjs` makes `/admin/` from it              |
| `recordings/`                                    | the scripts of the terminal recordings                                     |
| `public/casts/`                                  | the recordings, which `cmd/record` makes from the scripts                  |
| `public/downloads/`                              | the files of the examples of the recordings, which `cmd/record` copies     |
| `cmd/record/`                                    | the Go program that makes the recordings                                   |
| `docs/`                                          | the plan, the backlog, the decisions, and how to write, record and publish |

Read `AGENTS.md` and `CONTRIBUTING.md` before you change anything.

[site-ci]: https://github.com/xo/usql-site/actions/workflows/site.yml "Site Build"
[site-ci-status]: https://github.com/xo/usql-site/actions/workflows/site.yml/badge.svg "Site Build"
[discord]: https://discord.gg/WDWAgXwJqN "Discord Discussion"
[discord-status]: https://img.shields.io/discord/829150509658013727.svg?label=Discord&logo=Discord&colorB=7289da&style=flat-square "Discord Discussion"
