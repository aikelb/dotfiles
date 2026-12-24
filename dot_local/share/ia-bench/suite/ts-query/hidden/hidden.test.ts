import { expect, test } from "bun:test";

import { DEFAULTS, format, parse } from "./query.ts";

const some = (more = {}) => ({ ...DEFAULTS, ...more });
test("defaults", () => {
  expect(DEFAULTS).toEqual({ q: "", tags: [], page: 1, sort: "name", archived: false });
  for (const search of ["", "?", "?other=1", "&&"]) expect(parse(search)).toEqual(DEFAULTS);
});
test("reads everything", () => {
  const all = { q: "a b&c", tags: ["x", "ñ"], page: 3, sort: "date", archived: true };
  expect(parse("?q=+a%20b%26c+&tag=x&tag=%C3%B1&page=3&sort=date&archived=1")).toEqual(all as never);
  expect(parse("q=a&page=3")).toEqual(some({ q: "a", page: 3 }));
});
test("wrong values", () => {
  for (const page of ["0", "-1", "1.5", "1e3", "0x10", "", "+2", "%202", "abc", "9".repeat(400)]) expect(parse(`?page=${page}`).page).toBe(1);
  expect(parse("?page=007").page).toBe(7);
  expect(parse("?sort=Date&archived=true&q=%E0%A4%A")).toMatchObject({ sort: "name", archived: false });
});
test("tags and repeated ones", () => {
  expect(parse("?tag=b&tag=+a&tag=&tag=b&tag=+&tag=A").tags).toEqual(["b", "a", "A"]);
  expect(parse("?q=1&q=2&page=x&page=4&sort=date&sort=name&archived=0&archived=1")).toEqual(some({ q: "1", sort: "date" }));
});
test("writes", () => {
  expect(format(DEFAULTS)).toBe("");
  expect(format(some({ page: 2, archived: true, sort: "date", tags: ["b", " a ", "b", ""], q: " x y " }))).toBe("?q=x+y&tag=b&tag=a&sort=date&archived=1&page=2");
  for (const page of [0, -3, 2.5, NaN, Infinity]) expect(format(some({ page }))).toBe("");
});
test("keeps the other parameters", () => {
  expect(format(some({ page: 2 }), "?z=1&q=old&a=%26&tag=t&z=2&page=9")).toBe("?page=2&z=1&a=%26&z=2");
  expect(format(DEFAULTS, "q=old")).toBe("");
  expect(format(DEFAULTS, "?tab=x")).toBe("?tab=x");
});
test("there and back", () => {
  const filters = some({ q: "50% +ñ=?#", tags: ["a&b", "c d"], page: 12 });
  expect(parse(format(filters as never))).toEqual(filters);
});
test("nothing shared", () => {
  parse("").tags.push("x");
  expect([DEFAULTS.tags, parse("").tags]).toEqual([[], []]);
  const tags = Object.freeze(["b", "b"]) as string[];
  format(some({ tags }));
  expect(tags).toEqual(["b", "b"]);
});
