# Gear

Database of a gear rental shop for several clubs. PostgreSQL. No ORM: migrations and queries are SQL files.

- A migration has two parts, `-- +up` and `-- +down`; `down` leaves everything as it was. Existing migrations are never
  changed: a new one gets the next number.
- Every business table has `club_id`. Clubs are isolated by the database, not by the queries: row level security,
  enabled and with a policy for the role `gear_app` that compares `club_id` with `current_club()`, both for reading and
  for writing. Without a club in the transaction, nothing is seen.
- `gear_app` only gets the permissions it needs, table by table.
- References between business tables include `club_id`, so that a row cannot point to another club.
- What the database can guarantee, it guarantees (`CHECK`, `UNIQUE`, `EXCLUDE`), also when two people act at once.
- A query file has one statement, with the parameters `$1`, `$2`… explained in a comment. It does not filter by club.
