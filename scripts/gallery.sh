#!/usr/bin/env bash
# Draws the charts of gallery/ from live public data, into
# public/charts/gallery/, and copies their files to
# public/downloads/gallery/. Run it in the repository root, with the usql that
# the site documents on the PATH:
#
#   bash scripts/gallery.sh            every chart
#   bash scripts/gallery.sh ice power  the charts of these scripts

set -uo pipefail
cd "$(dirname "$0")/.."

names=("$@")
if [ ${#names[@]} -eq 0 ]; then
  for f in gallery/*.sql; do
    names+=("$(basename "$f" .sql)")
  done
fi

out=public/charts/gallery
downloads=public/downloads/gallery
mkdir -p "$out" "$downloads"
cp gallery/*.sql gallery/charts/*.json "$downloads/"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

draw() {
  local n=$1 dir="$tmp/$1"
  mkdir -p "$dir/.config/usql"
  cp -r gallery/charts "$dir/.config/usql/charts"
  if ! (cd "$dir" && HOME=$dir XDG_CONFIG_HOME=$dir/.config timeout 110 usql -X --uset on_error_stop=true -f "$OLDPWD/gallery/$n.sql" duckdb: >log 2>&1); then
    echo "$n: failed"
    cat "$dir/log"
    return 1
  fi
  cp "$dir"/*.svg "$out/"
  echo "$n: $(cd "$dir" && ls ./*.svg | tr '\n' ' ')"
}

# Every chart has its own source, so all of them draw at the same time.
pids=()
for n in "${names[@]}"; do
  draw "$n" &
  pids+=($!)
done
failed=0
for p in "${pids[@]}"; do
  wait "$p" || failed=1
done
exit $failed
