import { expect, test } from "bun:test";

import { planAlerts } from "../src/alerts.ts";
import type { AlertSettings, Pattern, Pulse, Turn } from "../src/types.ts";

const M = 60_000;
const base: AlertSettings = {
  high: true, low: true, leads: [0], overnight: false, timeZone: "Atlantic/Canary", quiet: { from: "22:00", to: "08:00" },
};
const at = (month: number, day: number, hour: number, minute = 0) => Date.UTC(2026, month - 1, day, hour, minute);
const high = (time: number): Turn => ({ kind: "high", time });
const show = (alerts: { time: number; lead: number }[]) => alerts.map((a) => `${new Date(a.time).toISOString().slice(5, 16)} ${a.lead}`);

test("quiet hours follow the winter and the summer clock", () => {
  // In January the wall says the same as UTC; in July, one hour more
  const winter = [high(at(1, 10, 7, 59)), high(at(1, 10, 8)), high(at(1, 10, 21, 59))];
  expect(show(planAlerts(winter, base, at(1, 9, 23)))).toEqual(["01-10T08:00 0", "01-10T21:59 0"]);
  const summer = [high(at(7, 10, 6, 59)), high(at(7, 10, 7)), high(at(7, 10, 20, 59))];
  expect(show(planAlerts(summer, base, at(7, 9, 23)))).toEqual(["07-10T07:00 0", "07-10T20:59 0"]);
});

test("brings a night alert forward to the evening", () => {
  expect(show(planAlerts([high(at(1, 10, 3))], base, at(1, 9, 12)))).toEqual(["01-09T21:59 0"]);
  expect(show(planAlerts([high(at(1, 9, 22))], base, at(1, 9, 12)))).toEqual(["01-09T21:59 0"]);
  // 9 hours before 06:59 is 21:59: not less than 9 hours
  expect(show(planAlerts([high(at(1, 10, 6, 59))], base, at(1, 9, 12)))).toEqual([]);
  expect(show(planAlerts([high(at(1, 10, 6, 58))], base, at(1, 9, 12)))).toEqual(["01-09T21:59 0"]);
  // The evening has passed
  expect(planAlerts([high(at(1, 10, 3))], base, at(1, 9, 21, 58))).toEqual([]);
  expect(planAlerts([high(at(1, 10, 3))], base, at(1, 9, 23))).toEqual([]);
});

test("the nights when the clock changes", () => {
  // 29 March: 01:00 becomes 02:00. 25 October: 02:00 becomes 01:00
  expect(show(planAlerts([high(at(3, 29, 5))], base, at(3, 28, 12)))).toEqual(["03-28T21:59 0"]);
  expect(show(planAlerts([high(at(3, 29, 7))], base, at(3, 28, 12)))).toEqual(["03-29T07:00 0"]);
  expect(show(planAlerts([high(at(10, 25, 4))], base, at(10, 24, 12)))).toEqual(["10-24T20:59 0"]);
  expect(show(planAlerts([high(at(10, 25, 7))], base, at(10, 24, 12)))).toEqual([]);
  expect(show(planAlerts([high(at(10, 25, 8))], base, at(10, 24, 12)))).toEqual(["10-25T08:00 0"]);
});

test("alerts of a turn that end together leave only the largest lead", () => {
  const turn = high(at(1, 10, 1));
  expect(show(planAlerts([turn], { ...base, leads: [0, 30, 60, 30] }, at(1, 9, 12)))).toEqual(["01-09T21:59 60"]);
  const early = { ...base, leads: [0, 240] };
  expect(show(planAlerts([turn], early, at(1, 9, 12)))).toEqual(["01-09T21:00 240", "01-09T21:59 0"]);
});

test("quiet hours inside a day, and none", () => {
  const nap = { ...base, quiet: { from: "14:00", to: "16:30" } };
  const turns = [high(at(1, 10, 13, 59)), high(at(1, 10, 15)), high(at(1, 10, 16, 30)), high(at(1, 10, 23))];
  expect(show(planAlerts(turns, nap, at(1, 9, 23)))).toEqual(["01-10T13:59 0", "01-10T13:59 0", "01-10T16:30 0", "01-10T23:00 0"]);
  expect(planAlerts([high(at(1, 10, 3))], { ...base, quiet: { from: "08:00", to: "08:00" } }, at(1, 9, 23))).toHaveLength(1);
});

test("overnight, kinds, repeated leads and horizon", () => {
  const now = at(1, 1, 12);
  const turns: Turn[] = [high(at(1, 2, 3)), { kind: "low", time: at(1, 2, 9) }, high(now + 14 * 1440 * M), high(now + 14 * 1440 * M + 1000)];
  const settings = { ...base, low: false, overnight: true, leads: [30, 0, 30] };
  expect(show(planAlerts(turns, settings, now))).toEqual(["01-02T02:30 30", "01-02T03:00 0", "01-15T11:30 30", "01-15T12:00 0"]);
});

test("keeps the 56 that sound first, sorted", () => {
  const now = at(1, 1, 12);
  const turns = Array.from({ length: 60 }, (_, i) => high(now + (120 + 60 * i) * M)).reverse();
  const plan = planAlerts(turns, { ...base, overnight: true, leads: [0, 60] }, now);
  expect(plan).toHaveLength(56);
  expect(show(plan).slice(0, 4)).toEqual(["01-01T13:00 60", "01-01T14:00 0", "01-01T14:00 60", "01-01T15:00 0"]);
  expect(turns[0]?.time).toBe(now + (120 + 60 * 59) * M);
});

test("keep: id and local time of the turn", () => {
  const time = at(7, 10, 11);
  const [alert] = planAlerts([high(time)], { ...base, leads: [60] }, at(7, 9, 23));
  expect(alert).toEqual({ id: `turn-${time / 1000}-60`, kind: "high", time: time - 60 * M, lead: 60, at: "12:00" });
  expect(planAlerts([high(time)], base, time - M)).toEqual([]);
});

const pattern: Pattern = { maxInterval: 5 * M, minDuration: M, sustained: 60 * M };
const T = at(1, 1, 0);
/** Pulses that start every `every` minutes from a minute, and last `lasts`. */
const run = (from: number, count: number, every = 5, lasts = 1): Pulse[] =>
  Array.from({ length: count }, (_, i) => ({ start: T + (from + i * every) * M, end: T + (from + i * every + lasts) * M }));
const check = async (pulses: Pulse[], minute: number, p = pattern) =>
  (await import("../src/pulses.ts")).checkPulses(pulses, p, T + minute * M);

test("pulses: collecting, building and met", async () => {
  expect(await check([], 0)).toEqual({ state: "collecting", interval: null, duration: null });
  expect(await check(run(0, 3), 12)).toEqual({ state: "collecting", interval: 5 * M, duration: M });
  expect(await check(run(0, 4).reverse(), 16)).toEqual({ state: "building", since: T, metAt: T + 60 * M, interval: 5 * M, duration: M });
  expect(await check(run(0, 13), 60)).toMatchObject({ state: "met", since: T + 60 * M });
  expect(await check(run(0, 13), 90)).toMatchObject({ state: "met" });
  expect(await check(run(0, 13), 90.1)).toMatchObject({ state: "not-met" });
});

test("pulses: medians, not means", async () => {
  const pulses = [0, 5, 10, 19].map((m) => ({ start: T + m * M, end: T + (m + 1) * M }));
  expect(await check(pulses, 20)).toMatchObject({ state: "building", interval: (19 / 3) * M });
  const even = [0, 4, 8, 14, 20].map((m) => ({ start: T + m * M, end: T + (m + 1) * M })); // 4 4 6 6: 5
  expect(await check(even, 20)).toMatchObject({ state: "building" });
  expect(await check(even, 20, { ...pattern, maxInterval: 4.9 * M })).toMatchObject({ state: "not-met" });
});

test("pulses: durations, weak ones and unfinished ones", async () => {
  expect(await check(run(0, 5, 5, 0.5), 21)).toMatchObject({ state: "not-met", duration: 0.5 * M });
  expect(await check(run(0, 5, 5, 0.5), 21, { maxInterval: 5 * M, sustained: M })).toMatchObject({ state: "met" });
  expect(await check(run(0, 5).map(({ start }) => ({ start })), 21)).toMatchObject({ state: "not-met", duration: null });
  const weak = run(0, 6).map((pulse, i) => ({ ...pulse, weak: i % 2 === 1 }));
  expect(await check(weak, 30)).toMatchObject({ state: "collecting", interval: 10 * M });
});

test("pulses: batches and gaps", async () => {
  expect(await check([...run(0, 4), ...run(40, 1), ...run(65, 4)], 81)).toMatchObject({ state: "met", since: T + 60 * M });
  expect(await check([...run(0, 4), ...run(46, 4)], 62)).toMatchObject({ state: "building", since: T + 46 * M });
  expect(await check([...run(0, 4), ...run(45, 4)], 61)).toMatchObject({ state: "met" });
  expect(await check([...run(0, 4), ...run(30, 4, 8), ...run(70, 4)], 86)).toMatchObject({ state: "building", since: T + 70 * M });
  expect(await check([...run(0, 4), ...run(30, 4, 8)], 55)).toMatchObject({ state: "not-met" });
  expect(await check([...run(0, 4, 8), ...run(40, 2)], 46)).toMatchObject({ state: "collecting" });
});

test("pulses: the averages use the last five", async () => {
  const status = await check([...run(0, 4, 9, 3), ...run(60, 5, 2)], 70);
  expect(status.interval).toBeCloseTo(((33 + 2 * 4) / 5) * M, 3);
  expect(status.duration).toBeCloseTo(M, 3);
});
