# D7. The reference is generated from usql

Status: Decided.

Proposed on 2026-11-27. The reference pages, which list the options, the meta
commands, the settings, the variables and the schemes of usql, are generated
from usql and dburl. A person does not write them. The maintainer decided on
2026-11-29 that usql exports the lists, and that the site pins usql in its
`go.mod` and generates the reference pages from them.

## Why

usql adds and changes options, commands and settings in most releases. A
list that a person copies goes stale the day usql changes, and nothing tells
the reader that it is wrong. usql follows the same rule for its README, whose
tables of drivers its `gen.go` makes from dburl.

## How

`cmd/gen` writes the lists as JSON to `src/data/generated/`, and the Astro
pages of `src/pages/reference/` draw them (usql-site W2). `go.mod` pins the
release of usql that the site documents. The lists come from packages of usql
that link no driver: `cmdline` for the options of the command line,
`metacmd/help` for the meta commands, and `env` for the settings, the
variables and the environment variables. The site does not read the output
of `usql --help`, which is text for a person and can change its layout.
