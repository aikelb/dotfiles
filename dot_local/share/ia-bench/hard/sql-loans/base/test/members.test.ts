import { expect, test } from "bun:test";

import { as, NORTH, open, query, SOUTH } from "./db.ts";

test("each club sees its members", async () => {
  const db = await open();
  await db.query("INSERT INTO members (club_id, name) VALUES ($1, 'Ana'), ($2, 'Anabel')", [NORTH, SOUTH]);
  const names = async (club: string | null) => (await as<{ name: string }>(db, club, query("members"), ["ANA"])).map((row) => row.name);
  expect([await names(NORTH), await names(SOUTH), await names(null)]).toEqual([["Ana"], ["Anabel"], []]);
}, 30_000);
