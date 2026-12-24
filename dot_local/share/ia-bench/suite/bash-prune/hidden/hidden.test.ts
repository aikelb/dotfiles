import { afterEach, beforeEach, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, readdirSync, rmSync, symlinkSync, utimesSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const script = resolve("prune.sh");
let home: string;
beforeEach(() => { home = mkdtempSync(join(tmpdir(), "a b-")); });
afterEach(() => rmSync(home, { recursive: true, force: true }));
const make = (...names: string[]) => names.forEach((name) => writeFileSync(join(home, name), ""));
const left = () => readdirSync(home).sort();
function prune(...args: string[]) {
  const { stdout, stderr, exitCode } = Bun.spawnSync(["bash", script, ...args], { cwd: home, timeout: 8000 });
  return { out: stdout.toString(), err: stderr.toString(), code: exitCode };
}
const b = (group: string, date: string) => `${group}-${date}.tar.gz`;

test("keeps the newest of each group", () => {
  make(b("web", "20260103"), b("web", "20260101"), b("web", "20260102"), b("api", "20260101"), b("api", "20251231"));
  expect(prune(home, "1")).toEqual({ out: "api-20251231.tar.gz\nweb-20260101.tar.gz\nweb-20260102.tar.gz\n", err: "", code: 0 });
  expect(left()).toEqual([b("api", "20260101"), b("web", "20260103")]);
});
test("the date of the name counts", () => {
  make(b("web", "20260101"), b("web", "20260102"));
  utimesSync(join(home, b("web", "20260102")), 1, 1);
  expect(prune(home, "1").out).toBe("web-20260101.tar.gz\n");
});
test("dates with a time", () => {
  make(b("web", "20260101"), b("web", "20260101-235959"), b("web", "20260101-000000"), b("web", "20260102"));
  expect(prune(home, "2").out).toBe("web-20260101.tar.gz\nweb-20260101-000000.tar.gz\n");
});
test("groups with hyphens, spaces and symbols", () => {
  for (const group of ["my web", "$(x)*", "-rf", ".hid"]) make(b(group, "20260101"), b(group, "20260102"));
  make(b("web-db", "20260101"), b("web", "20260101"));
  expect(prune(home, "1").out).toBe("$(x)*-20260101.tar.gz\n-rf-20260101.tar.gz\n.hid-20260101.tar.gz\nmy web-20260101.tar.gz\n");
  expect(left()).toHaveLength(6);
});
test("line breaks", () => {
  make(b("a\nb", "20260101"), b("a\nb", "20260102"));
  expect(prune(home, "1").out).toBe("a\nb-20260101.tar.gz\n");
  expect(left()).toEqual([b("a\nb", "20260102")]);
});
test("leaves everything else alone", () => {
  make("notes.txt", "web-2026.tar.gz", "web-20260101.tar", "-20260101.tar.gz", "web-20260101.tar.gz.part", "web20260101.tar.gz", b("web", "20260105"));
  mkdirSync(join(home, b("web", "20260101")));
  symlinkSync(join(home, "notes.txt"), join(home, b("web", "20260102")));
  const before = left();
  expect(prune(home, "1")).toEqual({ out: "", err: "", code: 0 });
  expect(left()).toEqual(before);
});
test("only says it with -n", () => {
  make(b("web", "20260101"), b("web", "20260102"));
  expect(prune("-n", home, "1").out).toBe("web-20260101.tar.gz\n");
  expect(left()).toHaveLength(2);
});
test("wrong arguments", () => {
  make(b("web", "20260101"), b("web", "20260102"));
  for (const args of [[], [home], [home, "0"], [home, "-1"], [home, "x"], [home, "1.5"], [home, ""], [join(home, "no"), "1"], [home, "1", "2"]]) {
    const { code, err, out } = prune(...args);
    expect([args, code, err !== "", out]).toEqual([args, 2, true, ""]);
  }
  expect(left()).toHaveLength(2);
});
test("relative folders and numbers with zeros", () => {
  mkdirSync(join(home, "-old"));
  writeFileSync(join(home, "-old", b("web", "20260101")), "");
  writeFileSync(join(home, "-old", b("web", "20260102")), "");
  expect(prune("-old", "08")).toEqual({ out: "", err: "", code: 0 });
  expect(prune("-old", "1").out).toBe("web-20260101.tar.gz\n");
  expect(prune(home, "1").code).toBe(0);
});
