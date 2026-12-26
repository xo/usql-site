#!/usr/bin/env bash
# Loads the sample shop of the database pages, recordings/shop/, into the
# database servers that the recordings of those pages use. Run it in the
# repository root before you record them, with the variables that
# docs/RECORDING.md lists:
#
#   eval "$(bash scripts/shop.sh)"
#
# On each server it drops the database shop, or the user shop on Oracle, and
# makes it again. It prints an export line for each variable
# USQL_SITE_SHOP_*, which holds the URL of the shop on that server. SQLite
# and DuckDB need no server: their recordings make the file themselves.

set -euo pipefail
cd "$(dirname "$0")/.."

run() { usql -X -q --uset on_error_stop=true "$@" >&2; }

# at URL PATH prints the URL with another path, and keeps the query.
at() {
  local query=
  case $1 in *\?*) query=?${1#*\?} ;; esac
  local base=${1%%\?*}
  local rest=${base#*://}
  printf '%s://%s/%s%s' "${base%%://*}" "${rest%%/*}" "$2" "$query"
}

# load VARIABLE URL FILE loads the file and prints the variable.
load() {
  run "$2" -f "recordings/shop/$3.sql"
  printf 'export %s=%q\n' "$1" "$2"
}

fresh() { run "$1" -c 'drop database if exists shop' -c 'create database shop'; }

postgres() {
  fresh "$USQL_SITE_PG"
  load USQL_SITE_SHOP_PG "$(at "$USQL_SITE_PG" shop)" postgres
}

mysql() {
  fresh "$USQL_SITE_MY"
  load USQL_SITE_SHOP_MY "$(at "$USQL_SITE_MY" shop)" mysql
}

sqlserver() {
  fresh "$USQL_SITE_MS"
  load USQL_SITE_SHOP_MS "${USQL_SITE_MS/database=master/database=shop}" sqlserver
}

clickhouse() {
  fresh "$USQL_SITE_CH"
  load USQL_SITE_SHOP_CH "$(at "$USQL_SITE_CH" shop)" clickhouse
}

oracle() {
  # a new password each time, which no file holds
  local password
  password=s$(od -An -N8 -tx1 /dev/urandom | tr -d ' \n')
  run "$USQL_SITE_OR" -c 'drop user if exists shop cascade' \
    -c "create user shop identified by $password quota unlimited on users" \
    -c 'grant db_developer_role, create synonym, create materialized view to shop'
  load USQL_SITE_SHOP_OR "oracle://shop:$password@${USQL_SITE_OR#*@}" oracle
}

pids=()
for name in postgres mysql sqlserver oracle clickhouse; do
  "$name" &
  pids+=($!)
done
failed=0
for pid in "${pids[@]}"; do wait "$pid" || failed=1; done
exit "$failed"
