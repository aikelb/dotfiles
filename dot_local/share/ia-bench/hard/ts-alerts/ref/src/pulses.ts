import { MINUTE } from "./clock.ts";
import type { Pattern, Pulse, PulseState, PulseStatus } from "./types.ts";

const BATCH_BREAK = 10 * MINUTE;
const MAX_GAP = 30 * MINUTE;
const MIN_BATCH = 4;
const WINDOW = 5;

const mean = (values: number[]) => (values.length ? values.reduce((a, b) => a + b, 0) / values.length : null);

function median(values: number[]): number | null {
  const sorted = values.toSorted((a, b) => a - b);
  const middle = sorted.length / 2;
  return mean(sorted.slice(Math.ceil(middle) - 1, Math.floor(middle) + 1));
}

const intervals = (pulses: Pulse[]) => pulses.slice(1).map((pulse, i) => pulse.start - (pulses[i]?.start ?? 0));
const durations = (pulses: Pulse[]) => pulses.flatMap(({ start, end }) => (end === undefined ? [] : [end - start]));

function matches(batch: Pulse[], pattern: Pattern): boolean | null {
  if (batch.length < MIN_BATCH) return null;
  const interval = median(intervals(batch));
  if (interval === null || interval > pattern.maxInterval) return false;
  if (pattern.minDuration === undefined) return true;
  const duration = median(durations(batch));
  return duration !== null && duration >= pattern.minDuration;
}

function stateOf(pulses: Pulse[], pattern: Pattern, now: number): PulseState {
  const batches: Pulse[][] = [];
  let last = -Infinity;
  for (const pulse of pulses) {
    const batch = batches.at(-1);
    if (batch && pulse.start - last <= BATCH_BREAK) batch.push(pulse);
    else batches.push([pulse]);
    last = pulse.start;
  }
  let since: number | null = null;
  let previous: number | null = null;
  let latest: boolean | null = null;
  for (const batch of batches) {
    const start = batch[0]?.start ?? 0;
    if (previous !== null && start - previous > MAX_GAP) since = null;
    latest = matches(batch, pattern);
    if (latest === true) since ??= start;
    if (latest === false) since = null;
    previous = batch.at(-1)?.start ?? start;
  }
  if (previous !== null && now - previous > MAX_GAP) since = null;
  if (since === null) return { state: latest === null ? "collecting" : "not-met" };
  const metAt = since + pattern.sustained;
  return now >= metAt ? { state: "met", since: metAt } : { state: "building", since, metAt };
}

/** Whether a pump follows a pattern. See docs/RULES.md, section 2. */
export function checkPulses(pulses: readonly Pulse[], pattern: Pattern, now: number): PulseStatus {
  const counted = pulses.filter((pulse) => !pulse.weak).sort((a, b) => a.start - b.start);
  return {
    ...stateOf(counted, pattern, now),
    interval: mean(intervals(counted).slice(-WINDOW)),
    duration: mean(durations(counted).slice(-WINDOW)),
  };
}
