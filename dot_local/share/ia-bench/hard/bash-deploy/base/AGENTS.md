# Homelab

Deploys small services with Docker Compose on one Linux server.

- Bash 5 and coreutils, with `set -euo pipefail`. No Python, jq or anything that has to be installed.
- Quote everything: paths can have spaces. Messages for people go to stderr, results to stdout.
- Scripts can be run again after any failure: they check before they change, and leave nothing half done.
- `docs/DEPLOY.md` defines the script. The tests are in TypeScript (`bun test test`) and replace `docker`, `curl` and
  `sleep` with fakes that are first in PATH. New behaviour comes with tests, in a new file; the existing tests do not
  change.
