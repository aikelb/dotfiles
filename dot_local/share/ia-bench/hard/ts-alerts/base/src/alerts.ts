import { DAY, MINUTE, wallTime } from "./clock.ts";
import type { Alert, AlertSettings, Turn } from "./types.ts";

const HORIZON = 14 * DAY;

/** The alerts to schedule. See docs/RULES.md, section 1. */
export function planAlerts(turns: readonly Turn[], settings: AlertSettings, now: number): Alert[] {
  const alerts: Alert[] = [];
  for (const turn of turns) {
    if (!settings[turn.kind] || turn.time > now + HORIZON) continue;
    for (const lead of settings.leads) {
      const time = turn.time - lead * MINUTE;
      if (time <= now + MINUTE) continue;
      alerts.push({ id: `turn-${turn.time / 1000}-${lead}`, kind: turn.kind, time, lead, at: wallTime(turn.time, settings.timeZone) });
    }
  }
  return alerts.sort((a, b) => a.time - b.time);
}
