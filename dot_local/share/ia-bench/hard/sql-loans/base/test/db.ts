import { readdirSync, readFileSync } from "node:fs";

import { PGlite } from "@electric-sql/pglite";
import { btree_gist } from "@electric-sql/pglite/contrib/btree_gist";

export const NORTH = "00000000-0000-0000-0000-00000000000a";
export const SOUTH = "00000000-0000-0000-0000-00000000000b";

const files = () => readdirSync("migrations").filter((name) => name.endsWith(".sql")).sort();
const part = (name: string, down: boolean) => readFileSync(`migrations/${name}`, "utf8").split(/^-- \+(?:up|down).*$/m)[down ? 2 : 1]!;

/** A new database with all the migrations and two clubs. */
export async function open() {
  const db = await PGlite.create({ extensions: { btree_gist } });
  for (const name of files()) await db.exec(part(name, false));
  await db.query("INSERT INTO clubs (id, name) VALUES ($1, 'North'), ($2, 'South')", [NORTH, SOUTH]);
  return db;
}

/** Undoes the last migrations. */
export async function undo(db: PGlite, count: number) {
  for (const name of files().reverse().slice(0, count)) await db.exec(part(name, true));
}

/** Runs SQL as the application, in a transaction of a club. */
export async function as<T>(db: PGlite, club: string | null, sql: string, params: unknown[] = []) {
  return db.transaction(async (tx) => {
    await tx.exec("SET LOCAL ROLE gear_app");
    if (club) await tx.query("SELECT set_config('app.club_id', $1, true)", [club]);
    return (await tx.query<T>(sql, params)).rows;
  });
}

export const query = (name: string) => readFileSync(`queries/${name}.sql`, "utf8");
