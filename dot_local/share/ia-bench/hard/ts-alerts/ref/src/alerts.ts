import { DAY, HOUR, MINUTE, wallTime } from "./clock.ts";
import type { Alert, AlertSettings, Turn } from "./types.ts";

const HORIZON = 14 * DAY;
const MAX_ADVANCE = 9 * HOUR;
const MAX_PENDING = 56;

function isQuiet(time: number, { quiet, timeZone }: AlertSettings): boolean {
  const wall = wallTime(time, timeZone);
  return quiet.from <= quiet.to ? quiet.from <= wall && wall < quiet.to : wall >= quiet.from || wall < quiet.to;
}

/** The last minute before the quiet hours that contain a time. Goes minute by minute, so clock changes do not matter. */
function beforeQuiet(time: number, settings: AlertSettings, limit: number): number | null {
  for (let t = Math.floor(time / MINUTE) * MINUTE; t > limit; t -= MINUTE) if (!isQuiet(t, settings)) return t;
  return null;
}

/** The alerts to schedule. See docs/RULES.md, section 1. */
export function planAlerts(turns: readonly Turn[], settings: AlertSettings, now: number): Alert[] {
  const alerts: Alert[] = [];
  const leads = [...new Set(settings.leads)].sort((a, b) => b - a);
  for (const turn of turns) {
    if (!settings[turn.kind] || turn.time > now + HORIZON) continue;
    const taken = new Set<number>();
    for (const lead of leads) {
      let time: number | null = turn.time - lead * MINUTE;
      if (time <= now + MINUTE) continue;
      if (!settings.overnight && isQuiet(time, settings)) time = beforeQuiet(time, settings, turn.time - MAX_ADVANCE);
      if (time === null || time <= now + MINUTE || taken.has(time)) continue;
      taken.add(time);
      const id = `turn-${Math.floor(turn.time / 1000)}-${lead}`;
      alerts.push({ id, kind: turn.kind, time, lead, at: wallTime(turn.time, settings.timeZone) });
    }
  }
  const turnOf = (alert: Alert) => Number(alert.id.split("-")[1]);
  return alerts.sort((a, b) => a.time - b.time || turnOf(a) - turnOf(b) || b.lead - a.lead).slice(0, MAX_PENDING);
}
