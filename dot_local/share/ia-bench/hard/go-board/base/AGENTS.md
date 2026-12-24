# Loop

The rules of a small arcade game, without graphics: the engine draws what this module decides. Go, standard library only.

- `docs/RULES.md` is the design. Everything here is pure and deterministic: the same input gives the same output, in the
  same order, and the input is never modified. No clocks and no global state.
- Cells are always sorted by row (Y) and then by column (X), unless the rules say something else.
- New behaviour comes with tests, in a new file; the existing tests do not change.
