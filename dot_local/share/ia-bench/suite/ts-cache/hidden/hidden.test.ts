import { beforeEach, expect, test } from "bun:test";

import { cached } from "./cache.ts";

let time = 0;
let calls: string[] = [];
beforeEach(() => { time = 1000; calls = []; });
const now = () => time;
const simple = (max = 10, ttl = 100) => cached(async (key: string) => { calls.push(key); return `${key}${calls.length}`; }, { ttl, max, now });
/** A load that ends when the test wants. */
function manual() {
  const ends: { resolve(value: string): void; reject(error: Error): void }[] = [];
  const get = cached((key: string) => { calls.push(key); return new Promise<string>((resolve, reject) => ends.push({ resolve, reject })); }, { ttl: 100, max: 10, now });
  return { get, ends };
}

test("keeps a value until the ttl", async () => {
  const get = simple();
  expect([await get("a"), await get("a"), await get("b")]).toEqual(["a1", "a1", "b2"]);
  time += 99;
  expect([await get("a"), get.size]).toEqual(["a1", 2]);
  time += 1;
  expect(get.size).toBe(0);
  expect(await get("a")).toBe("a3");
});
test("the ttl starts when the load ends", async () => {
  const { get, ends } = manual();
  const first = get("a");
  time += 500;
  ends[0]!.resolve("x");
  await first;
  time += 99;
  expect(await get("a")).toBe("x");
  expect(calls).toHaveLength(1);
});
test("shares a load", async () => {
  const { get, ends } = manual();
  const all = [get("a"), get("a"), get("a")];
  expect([calls, get.size]).toEqual([["a"], 0]);
  ends[0]!.resolve("x");
  expect(await Promise.all(all)).toEqual(["x", "x", "x"]);
});
test("does not keep errors", async () => {
  const { get, ends } = manual();
  const all = [get("a"), get("a")].map((promise) => promise.catch((error: Error) => error.message));
  ends[0]!.reject(new Error("no"));
  expect(await Promise.all(all)).toEqual(["no", "no"]);
  const again = get("a");
  ends[1]!.resolve("yes");
  expect(await again).toBe("yes");
});
test("a load that throws", async () => {
  let fail = true;
  const get = cached((key: string) => { if (fail) throw new Error("now"); return Promise.resolve(key); }, { ttl: 1, max: 1, now });
  let result: Promise<string> | undefined;
  expect(() => { result = get("a"); }).not.toThrow();
  expect(await result!.catch((error: Error) => error.message)).toBe("now");
  fail = false;
  expect(await get("a")).toBe("a");
});
test("the one used longest ago leaves", async () => {
  const get = simple(2);
  await get("a"); await get("b"); await get("a"); await get("c");
  expect(get.size).toBe(2);
  expect(await get("a")).toBe("a1");
  expect(await get("b")).toBe("b4");
});
test("clear while it loads", async () => {
  const { get, ends } = manual();
  const old = get("a");
  get.clear("a");
  const fresh = get("a");
  expect(calls).toHaveLength(2);
  ends[1]!.resolve("fresh");
  expect(await fresh).toBe("fresh");
  ends[0]!.resolve("old");
  expect(await old).toBe("old");
  expect([await get("a"), get.size]).toEqual(["fresh", 1]);
});
test("clear one and all", async () => {
  const get = simple();
  await get("a"); await get("b");
  get.clear("a");
  expect([get.size, await get("b"), await get("a")]).toEqual([1, "b2", "a3"]);
  get.clear();
  expect(get.size).toBe(0);
});
test("undefined is a value too", async () => {
  let count = 0;
  const get = cached(async () => { count++; return undefined; }, { ttl: 10, max: 5, now });
  await get("a"); await get("a");
  expect([count, get.size]).toEqual([1, 1]);
});
