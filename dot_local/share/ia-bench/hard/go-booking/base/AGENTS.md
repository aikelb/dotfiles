# Ropes

Places in climbing sessions. Go, standard library only.

- `docs/SPEC.md` defines the behaviour. If the code and the document disagree, the document wins.
- Package `rules` is pure and correct: do not change it. Package `booking` keeps the state.
- Comments explain why, not what. New behaviour comes with tests, in a new file; the existing tests do not change.
