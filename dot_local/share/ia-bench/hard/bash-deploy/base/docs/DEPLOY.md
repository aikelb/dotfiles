# scripts/deploy.sh

    deploy.sh [--dry-run] [--keep N] <service>=<tag>...

Changes the version of one or several services. The configuration comes from the environment:

- `ROOT` has a folder `services/<name>` for each service, with `compose.yml`, `.env` and, sometimes, `health`. By
  default, the parent folder of the script.
- `STATE` is where the script keeps its files; it is created if needed. By default, `$HOME/.local/state/deploy`.

## 1. Arguments

1.1 A service name has lower case letters, digits and hyphens. A tag starts with a letter, a digit or `_`, followed by
up to 127 letters, digits, `_`, `.` or `-`. `--keep` is a number from 1; 5 by default.
1.2 Everything is checked before anything is touched: with a wrong option or argument, no arguments, a service without
`compose.yml` or `.env`, or the same service twice, it explains it on stderr and exits with 2.

## 2. One at a time

2.1 If another deploy with the same `STATE` is running, exits with 75 at once. A deploy that was killed does not block
the following ones.

## 3. Each service, in the order given

3.1 The current version is the value of the last line `TAG=...` of `.env`, without quotes around it. If it is already
the requested one, prints `<service>: already at <tag>` and does nothing else for it.
3.2 Copies `.env` to `$STATE/backups/<service>/<time>`, and deletes the oldest copies of that service so that at most N
are left. `<time>` sorts by age, and two copies in the same second do not overwrite each other.
3.3 Writes the new tag in `.env`: replaces that last `TAG=` line with `TAG=<tag>`, or adds one at the end if there is
none. Not a byte of the other lines changes (comments, blank lines, order, values), and the file keeps its permissions.
3.4 Runs, with `docker compose -f <ROOT>/services/<service>/compose.yml`: `config -q`, `pull -q` and `up -d`.
3.5 If there is a file `health`, its first line is a URL. It is asked with `curl -fsS --max-time 3 <url>` until it
answers well, up to 5 times, with `sleep 2` between attempts, but not after the last one.
3.6 Prints `<service>: <old> -> <new>` (`none` if there was no tag).

## 4. When something fails

4.1 If a step of 3.4 or 3.5 fails, `.env` goes back to exactly what it was and, if `up` had been tried, `up -d` runs
again with it. It prints `<service>: rolled back to <old>` on stderr and exits with 1, without starting the services
that were left. If that last `up` fails, it says `<service>: could not roll back` instead.
4.2 The same happens if the script receives INT or TERM in the middle, but the exit code is 130 or 143.

## 5. History

`$STATE/history.tsv` gets a line for each service that changed or tried to: time (`2026-05-01T10:00:00Z`), service, old
tag, new tag, and `ok` or `failed`, separated by tabs.

## 6. Dry run

`--dry-run` makes the checks of section 1, prints for each service `<service>: <old> -> <new>` or
`<service>: already at <tag>`, and changes nothing: it runs no docker nor curl, and creates no files or folders.
