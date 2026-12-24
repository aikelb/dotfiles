import { beforeEach, expect, setDefaultTimeout, test } from "bun:test";
import type { PGlite } from "@electric-sql/pglite";

import { as, NORTH, open, query, SOUTH, undo } from "./db.ts";

setDefaultTimeout(60_000);
const id = (n: number) => `10000000-0000-0000-0000-${String(n).padStart(12, "0")}`;
const [ANA, BEN, EVA, ROPE, TENT, BIKE, OLD] = [1, 2, 3, 4, 5, 6, 7].map(id) as [string, string, string, string, string, string, string];
let db: PGlite;

beforeEach(async () => {
  db = await open();
  await db.query("INSERT INTO members (id, club_id, name) VALUES ($1, $4, 'Ana'), ($2, $4, 'Ben'), ($3, $5, 'Eva')", [ANA, BEN, EVA, NORTH, SOUTH]);
  await db.query(`INSERT INTO items (id, club_id, name, retired_at) VALUES ($1, $5, 'Rope', NULL), ($2, $5, 'Tent', NULL),
    ($3, $6, 'Bike', NULL), ($4, $5, 'Old', now())`, [ROPE, TENT, BIKE, OLD, NORTH, SOUTH]);
});

type Loan = { club_id: string; item_id: string; member_id: string; starts_at: string; due_at: string; returned_at?: string; fee_cents?: number };
const loan = (starts: string, due: string, more: Partial<Loan> = {}): Loan =>
  ({ club_id: NORTH, item_id: ROPE, member_id: ANA, starts_at: `${starts}Z`, due_at: `${due}Z`, ...more });
async function lend(row: Loan, club: string | null = NORTH) {
  const names = Object.keys(row);
  const sql = `INSERT INTO loans (${names}) VALUES (${names.map((_, i) => `$${i + 1}`)}) RETURNING *`;
  return (await as<Loan & { id: string }>(db, club, sql, Object.values(row)))[0]!;
}
/** The SQLSTATE of the error, or "ok". */
const code = async (promise: Promise<unknown>) => promise.then(() => "ok", (error: { code?: string }) => error.code ?? "error");
const DENIED = "42501", CHECK = "23514", FOREIGN = "23503", EXCLUDED = "23P01";

test("defaults and checks", async () => {
  const row = await lend(loan("2026-05-01T10:00", "2026-05-03T10:00"));
  expect(row).toMatchObject({ fee_cents: 0, returned_at: null });
  expect([Boolean(row.id), Boolean((row as never as { created_at: Date }).created_at)]).toEqual([true, true]);
  const wrong = [loan("2026-06-01", "2026-06-01"), loan("2026-06-02", "2026-06-01"), loan("2026-06-01", "2026-06-02", { fee_cents: -1 }),
    loan("2026-06-02", "2026-06-03", { returned_at: "2026-06-01Z" })];
  for (const each of wrong) expect(await code(lend(each))).toBe(CHECK);
});

test("clubs are isolated", async () => {
  await lend(loan("2026-05-01", "2026-05-02"));
  await lend(loan("2026-05-01", "2026-05-02", { club_id: SOUTH, item_id: BIKE, member_id: EVA }), SOUTH);
  const seen = async (club: string | null) => (await as<{ item_id: string }>(db, club, "SELECT item_id FROM loans")).map((row) => row.item_id);
  expect([await seen(NORTH), await seen(SOUTH), await seen(null)]).toEqual([[ROPE], [BIKE], []]);
  expect(await code(lend(loan("2026-06-01", "2026-06-02", { club_id: SOUTH, item_id: BIKE, member_id: EVA }), NORTH))).toBe(DENIED);
  expect(await code(lend(loan("2026-06-01", "2026-06-02"), null))).toBe(DENIED);
  expect(await as(db, SOUTH, "UPDATE loans SET fee_cents = 1 WHERE item_id = $1 RETURNING id", [ROPE])).toEqual([]);
});

test("a loan cannot point to another club", async () => {
  expect(await code(lend(loan("2026-05-01", "2026-05-02", { item_id: BIKE })))).toBe(FOREIGN);
  expect(await code(lend(loan("2026-05-01", "2026-05-02", { member_id: EVA })))).toBe(FOREIGN);
});

test("an item is in one loan at a time", async () => {
  const first = await lend(loan("2026-05-01", "2026-05-05"));
  expect(await code(lend(loan("2026-05-04", "2026-05-06", { member_id: BEN })))).toBe(EXCLUDED);
  expect(await code(lend(loan("2026-04-30", "2026-05-09")))).toBe(EXCLUDED);
  expect(await code(lend(loan("2026-05-05", "2026-05-06")))).toBe("ok");
  expect(await code(lend(loan("2026-05-01", "2026-05-05", { item_id: TENT })))).toBe("ok");
  await as(db, NORTH, "UPDATE loans SET returned_at = '2026-05-02Z' WHERE id = $1", [first.id]);
  expect(await code(lend(loan("2026-05-02", "2026-05-04")))).toBe("ok");
  // Late: it takes the item until it comes back
  await lend(loan("2026-07-01", "2026-07-02", { returned_at: "2026-07-05Z" }));
  expect(await code(lend(loan("2026-07-04", "2026-07-06")))).toBe(EXCLUDED);
});

test("what the application can do", async () => {
  const { id: loanId } = await lend(loan("2026-05-01", "2026-05-05"));
  const change = (set: string) => code(as(db, NORTH, `UPDATE loans SET ${set} WHERE id = $1`, [loanId]));
  expect(await change("due_at = '2026-05-06Z', returned_at = '2026-05-04Z', fee_cents = 5")).toBe("ok");
  for (const set of [`member_id = '${BEN}'`, `item_id = '${TENT}'`, "starts_at = '2026-04-01Z'", `club_id = '${SOUTH}'`]) expect(await change(set)).toBe(DENIED);
  expect(await code(as(db, NORTH, "DELETE FROM loans"))).toBe(DENIED);
  expect(await code(as(db, NORTH, "TRUNCATE loans"))).toBe(DENIED);
});

test("deleting items, members and clubs", async () => {
  await lend(loan("2026-05-01", "2026-05-05"));
  expect(await code(db.query("DELETE FROM items WHERE id = $1", [ROPE]))).toMatch(/^23(503|001)$/);
  expect(await code(db.query("DELETE FROM members WHERE id = $1", [ANA]))).toMatch(/^23(503|001)$/);
  expect(await code(db.query("DELETE FROM clubs WHERE id = $1", [NORTH]))).toBe("ok");
  expect((await db.query("SELECT FROM loans")).rows).toHaveLength(0);
});

test("the index and the way back", async () => {
  const shape = async () => (await db.query(`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = 'public'
    UNION ALL SELECT tablename, indexname FROM pg_indexes WHERE schemaname = 'public'
    UNION ALL SELECT 'type', typname FROM pg_type WHERE typnamespace = 'public'::regnamespace AND typtype IN ('e', 'd')
    UNION ALL SELECT 'function', proname FROM pg_proc p WHERE pronamespace = 'public'::regnamespace
      AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.objid = p.oid AND d.deptype = 'e') ORDER BY 1, 2`)).rows;
  const { rows } = await db.query<{ first: string[] }>(`SELECT array_agg(a.attname ORDER BY k.n) AS first FROM pg_index i
    CROSS JOIN unnest(i.indkey::int2[]) WITH ORDINALITY k(attnum, n) JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum
    WHERE i.indrelid = 'loans'::regclass AND k.n <= 2 GROUP BY i.indexrelid`);
  expect(rows.some(({ first }) => first[0] === "member_id" || (first[0] === "club_id" && first[1] === "member_id"))).toBe(true);
  await undo(db, 1);
  const after = await shape();
  const { readdirSync } = await import("node:fs");
  expect(readdirSync("migrations").sort()).toEqual(["0001_clubs.sql", "0002_items.sql", "0003_loans.sql"]);
  expect(JSON.stringify(after)).not.toContain("loan");
  expect(after.filter((row) => (row as { table_name: string }).table_name === "items")).toHaveLength(5); // 4 columns and the key
  await undo(await open(), 3);
});

test("overdue", async () => {
  await lend(loan("2026-05-01", "2026-05-03T12:00", { member_id: BEN, item_id: TENT }));
  await lend(loan("2026-05-01", "2026-05-03T12:00"));
  await lend(loan("2026-04-01", "2026-04-02T12:00", { returned_at: "2026-04-09Z" }));
  await lend(loan("2026-05-01", "2026-05-02", { club_id: SOUTH, item_id: BIKE, member_id: EVA }), SOUTH);
  const run = (now: string) => as<{ loan_id: string }>(db, NORTH, query("overdue"), [now]);
  const rows = await run("2026-05-05T11:00Z");
  const due_at = new Date("2026-05-03T12:00Z");
  expect(rows).toEqual([
    { loan_id: expect.any(String), item: "Rope", member: "Ana", due_at, days_late: 1 },
    { loan_id: expect.any(String), item: "Tent", member: "Ben", due_at, days_late: 1 },
  ] as never);
  expect(await run("2026-05-03T12:00Z")).toEqual([]);
  expect((await run("2026-05-03T13:00Z")).map((row) => (row as never as { days_late: number }).days_late)).toEqual([0, 0]);
});

test("monthly income", async () => {
  const pay = (starts: string, fee_cents: number, more = {}) => lend(loan(starts, starts.replace(/T.*/, "T23:59:59"), { fee_cents, ...more }));
  await pay("2026-01-31T23:30", 100); // winter: still January
  await pay("2026-04-30T22:59", 7);
  await pay("2026-04-30T23:30", 20, { item_id: TENT }); // summer: May already
  await pay("2026-05-10T10:00", 3);
  await pay("2026-05-10T10:00", 1000, { club_id: SOUTH, item_id: BIKE, member_id: EVA }).catch(() => undefined);
  await lend(loan("2026-05-10", "2026-05-11", { fee_cents: 1000, club_id: SOUTH, item_id: BIKE, member_id: EVA }), SOUTH);
  const rows = await as(db, NORTH, `WITH q AS (${query("monthly_income").replace(/;\s*$/, "")}) SELECT month::text, cents::text, pg_typeof(month)::text AS t, pg_typeof(cents)::text AS u FROM q`, ["2026-05-31", 5]);
  const month = (name: string, cents: string) => ({ month: name, cents, t: "date", u: "bigint" });
  expect(rows).toEqual([month("2026-01-01", "100"), month("2026-02-01", "0"), month("2026-03-01", "0"), month("2026-04-01", "7"), month("2026-05-01", "23")]);
});

test("available", async () => {
  await lend(loan("2026-05-01", "2026-05-05"));
  await lend(loan("2026-05-10", "2026-05-20", { returned_at: "2026-05-12Z" }));
  await lend(loan("2026-05-04", "2026-05-06", { item_id: TENT, member_id: BEN }));
  const run = async (from: string, to: string) => (await as<{ name: string }>(db, NORTH, query("available"), [`${from}Z`, `${to}Z`])).map((row) => row.name);
  expect(await run("2026-05-05", "2026-05-10")).toEqual(["Rope"]);
  expect(await run("2026-05-04", "2026-05-05")).toEqual([]);
  expect(await run("2026-05-01", "2026-05-04")).toEqual(["Tent"]);
  expect(await run("2026-05-12", "2026-05-13")).toEqual(["Rope", "Tent"]);
  expect(await run("2026-04-01", "2026-06-01")).toEqual([]);
});
