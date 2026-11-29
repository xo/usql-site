// Tests of src/lib/reference.mjs. Run them with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { test } from "node:test";
import { anchors, configKeysID, dumpOptionsID, isReferenceLink, release } from "./reference.mjs";

test("anchors has each page and the anchors that the pages draw", () => {
  const pages = anchors();
  assert.deepEqual([...pages.keys()], ["options", "commands", "settings", "environment"]);
  for (const [page, id] of [
    ["options", "command"],
    ["options", "general-options"],
    ["options", dumpOptionsID],
    ["options", "schema-only"],
    ["commands", "copy"],
    ["commands", "question"],
    ["commands", "informational"],
    ["settings", configKeysID],
    ["settings", "print"],
    ["settings", "print-border"],
    ["settings", "usql-pager"],
    ["environment", "USQL_PAGER"],
  ]) {
    assert.ok(pages.get(page)?.has(id), `${page} has no anchor ${id}`);
  }
  assert.ok(!pages.get("commands")?.has(""), "a second form of a command has an anchor");
});

test("isReferenceLink passes a page and an anchor that it has", () => {
  const pages = new Map([["settings", new Set(["print-border"])]]);
  for (const link of [
    "/reference/settings/",
    "/reference/settings",
    "/reference/settings/#print-border",
  ]) {
    assert.ok(isReferenceLink(link, pages), link);
  }
  for (const link of [
    "/reference/settings/#print-bogus",
    "/reference/bogus/",
    "/guides/configure/",
    "/reference/settings/x/",
  ]) {
    assert.ok(!isReferenceLink(link, pages), link);
  }
});

test("release names a release, and not a build of a go.work file", () => {
  assert.equal(release("v0.20.0"), "usql v0.20.0");
  assert.equal(release("(devel)"), "the usql that the site documents");
});
