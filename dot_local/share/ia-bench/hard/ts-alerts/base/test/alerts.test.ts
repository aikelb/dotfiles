import { expect, test } from "bun:test";

import { planAlerts } from "../src/alerts.ts";

const settings = {
  high: true, low: false, leads: [30], overnight: true, timeZone: "Atlantic/Canary", quiet: { from: "22:00", to: "08:00" },
};

test("warns before the high tides", () => {
  const now = Date.UTC(2026, 0, 10, 9);
  const time = Date.UTC(2026, 0, 10, 12);
  expect(planAlerts([{ kind: "high", time }, { kind: "low", time: time + 1 }], settings, now)).toEqual([
    { id: `turn-${time / 1000}-30`, kind: "high", time: time - 30 * 60_000, lead: 30, at: "12:00" },
  ]);
});
