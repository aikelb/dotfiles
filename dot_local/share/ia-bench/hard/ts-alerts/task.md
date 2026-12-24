Two things, both defined in docs/RULES.md:

1. `planAlerts`, in src/alerts.ts, was written before most of section 1. Make it follow the whole section.
2. Implement section 2 in a new file, src/pulses.ts, that exports
   `checkPulses(pulses: readonly Pulse[], pattern: Pattern, now: number): PulseStatus`.

The types in src/types.ts do not change. Our tool chain runs with any time zone, so do not depend on the one here.
