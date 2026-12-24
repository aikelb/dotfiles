Write `status.sh`, a Bash 5 script that uses only coreutils, `curl` and what Bash has. It checks several web pages at once:

    status.sh [-t SECONDS] [-j JOBS] < list

- Each line of the standard input is `<name> <url> [<expected>]`, separated by spaces or tabs. Empty lines and the ones
  that start with `#` (also after spaces) are ignored. The last line may lack the line break.
- `<expected>` are the valid codes, separated by commas, `200` by default. An `x` is any digit: `2xx,301`.
- For each page it runs `curl -sS -o /dev/null -w '%{http_code}' --max-time SECONDS <url>`, at most JOBS at the same time.
  SECONDS is 5 and JOBS is 4 by default; both are whole numbers from 1.
- It prints a line for each page, in the order of the list and whatever order they end in: `ok <name> <code>` or
  `FAIL <name> <code>`. If curl fails, `FAIL <name> error`, whatever curl has printed. What curl writes on stderr is
  not shown.
- It exits with 0 if all are ok, with 1 if any fails, and with 2, before asking for any page, with an explanation on
  stderr, if an option or a line is wrong: fewer than 2 fields, more than 3, or an `<expected>` that is not a list of
  codes of 3 characters.
- It leaves no temporary files behind.
