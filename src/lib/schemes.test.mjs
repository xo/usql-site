// Tests of src/lib/schemes.mjs. Run them with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { test } from "node:test";
import { mainFirst } from "./schemes.mjs";

test("mainFirst puts PostgreSQL first, then the main databases, then the rest", () => {
  const all = ["athena", "clickhouse", "hive", "mysql", "postgres", "trino"].map((name) => ({
    name,
  }));
  const main = new Set(["clickhouse", "mysql", "postgres"]);
  const got = mainFirst(all, (db) => main.has(db.name)).map((db) => db.name);
  assert.deepEqual(got, ["postgres", "clickhouse", "mysql", "athena", "hive", "trino"]);
});
