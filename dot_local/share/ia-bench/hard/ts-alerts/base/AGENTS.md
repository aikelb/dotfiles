# Tideline

Alerts for people who work by the sea, and a check of the vibrations of the pumps. TypeScript with bun, no dependencies.

- `docs/RULES.md` defines the behaviour. If the code and the document disagree, the document wins.
- All functions are pure: they receive `now` and never read the clock or the time zone of the machine. Input is never
  modified.
- Times are milliseconds since 1970 (`number`). Time zones only through `Intl`.
- Strict types: no `any`, no `!`. New behaviour comes with tests, in a new file; the existing tests do not change.
