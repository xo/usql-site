#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh

set -uo pipefail
cd "$(dirname "$0")/.."

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l cmd internal test highlight demo)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

step gofmt gofmt_clean
step "go vet" go vet ./cmd/... ./internal/...
step "go test" go test ./cmd/... ./internal/...
# test/ is a module of its own. Its browser test needs Chrome and runs only
# when USQL_SITE_BROWSER_TEST is set, so the check only vets it here.
step "go vet test" go -C test vet ./...
# highlight/ is a module of its own, so that transit stays out of the root
# go.mod (D9).
step "go vet highlight" go -C highlight vet ./...
step "go test highlight" go -C highlight test ./...
# The demo embeds the databases of demo/data/, which git ignores, so a
# clean checkout has none until demo/cmd/mkdata makes them.
step "demo data" go -C demo run ./cmd/mkdata
step "go vet demo" go -C demo vet ./...
step "go test demo" go -C demo test ./...
step "node test" node --test "src/lib/*.test.mjs"
step prettier pnpm exec prettier --check .
# astro check renders the pages before the build makes the demo in
# public/demo/, so it skips the check of the demo that src/lib/terminal.mjs
# makes. The build makes the demo first, and that check runs then.
step "astro check" env USQL_SITE_NO_DEMO=1 pnpm exec astro check
step build pnpm --silent run build
step "third-party loads" node scripts/check-dist.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
