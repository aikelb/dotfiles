#!/usr/bin/env bash
# surfaces.sh - cheap, read-only scan of a change for the lens skill.
#
# Usage (from the repository root):
#   surfaces.sh                 working tree (staged + unstaged) against HEAD, plus untracked files
#   surfaces.sh <base>          merge-base(<base>, HEAD) .. HEAD
#   surfaces.sh <base> <head>   merge-base(<base>, <head>) .. <head>
#   surfaces.sh A..B            the two trees A and B, as given
#
# Reads Git only. Never checks out, writes, or runs project code.
# Output is a set of leads for the reviewer, not findings.
# Portable: bash 3.2 and BSD userland (macOS) as well as GNU.

set -u
LC_ALL=C
export LC_ALL

die() { echo "surfaces.sh: $*" >&2; exit 1; }
git rev-parse --git-dir >/dev/null 2>&1 || die "not inside a Git repository"

MODE=""
BASE=""
HEAD_REF=""
case "${1:-}" in
  "") MODE="worktree"; BASE="HEAD" ;;
  *..*) MODE="range"; BASE="${1%%..*}"; HEAD_REF="${1##*..}" ;;
  *) MODE="branch"; HEAD_REF="${2:-HEAD}"
     BASE=$(git merge-base "$1" "$HEAD_REF" 2>/dev/null) || die "no merge base between $1 and $HEAD_REF" ;;
esac

if [ "$MODE" = "worktree" ]; then
  DIFF_ARGS="HEAD"
  HEAD_SHA="worktree"
else
  git rev-parse --verify -q "$BASE^{commit}" >/dev/null || die "unknown base: $BASE"
  git rev-parse --verify -q "$HEAD_REF^{commit}" >/dev/null || die "unknown head: $HEAD_REF"
  DIFF_ARGS="$BASE $HEAD_REF"
  HEAD_SHA=$(git rev-parse --short "$HEAD_REF")
fi
BASE_SHA=$(git rev-parse --short "$BASE")

TMP=$(mktemp -d "${TMPDIR:-/tmp}/lens-scan.XXXXXX") || die "mktemp failed"
trap 'rm -rf "$TMP"' EXIT

# shellcheck disable=SC2086
git diff --no-color --find-renames --name-status $DIFF_ARGS > "$TMP/status"
# shellcheck disable=SC2086
git diff --no-color --find-renames --numstat $DIFF_ARGS > "$TMP/numstat"
# shellcheck disable=SC2086
git diff --no-color --find-renames -U0 $DIFF_ARGS > "$TMP/patch"
if [ "$MODE" = "worktree" ]; then
  git ls-files --others --exclude-standard > "$TMP/untracked"
  while IFS= read -r f; do printf 'A\t%s\n' "$f"; done < "$TMP/untracked" >> "$TMP/status"
else
  : > "$TMP/untracked"
fi

# Added lines only (no +++ headers), with the file they belong to.
awk '/^\+\+\+ /{f=substr($0,7); next} /^\+/{print f "\t" substr($0,2)}' "$TMP/patch" > "$TMP/added"
# Untracked files count as fully added (text files only, capped per file).
while IFS= read -r f; do
  [ -f "$f" ] || continue
  if grep -Iq . "$f" 2>/dev/null; then head -n 2000 "$f" | awk -v f="$f" '{print f "\t" $0}'; fi
done < "$TMP/untracked" >> "$TMP/added"

LOCK_RE='(^|/)(package-lock\.json|npm-shrinkwrap\.json|yarn\.lock|pnpm-lock\.yaml|bun\.lockb?|go\.sum|Cargo\.lock|poetry\.lock|uv\.lock|Pipfile\.lock|composer\.lock|Gemfile\.lock|mix\.lock|pubspec\.lock|Podfile\.lock)$'
GEN_RE='(^|/)(dist|build|vendor|node_modules|\.next|coverage)/|\.min\.(js|css)$|(_gen|\.gen|\.pb|_pb2|\.generated)\.[a-z]+$|(^|/)generated/'

# ---------- header ----------
echo "== scope"
case "$MODE" in
  worktree) echo "mode: working tree vs HEAD ($BASE_SHA), staged + unstaged + untracked" ;;
  range)    echo "mode: range $BASE_SHA..$HEAD_SHA (two trees)" ;;
  branch)   echo "mode: merge-base $BASE_SHA .. $HEAD_SHA" ;;
esac
if [ "$MODE" != "worktree" ]; then
  echo "commits: $(git rev-list --count "$BASE..$HEAD_REF")"
  git log --no-color --format='  %h %s' "$BASE..$HEAD_REF" | head -n 30
fi

# ---------- size ----------
FILES=$(awk 'END{print NR}' "$TMP/status")
LOCK_RE="$LOCK_RE" GEN_RE="$GEN_RE" awk -F'\t' '
  BEGIN { lock=ENVIRON["LOCK_RE"]; gen=ENVIRON["GEN_RE"] }
  { f=$3; if ($1=="-") { bin++; next }
    if (f ~ lock) { lk += $1+$2; next }
    if (f ~ gen)  { gn += $1+$2; next }
    a += $1; d += $2 }
  END { printf "lines: +%d -%d (excluded: lockfiles %d, generated %d, binary files %d)\n", a, d, lk, gn, bin }
' "$TMP/numstat" > "$TMP/size"
UNTRACKED_LINES=0
if [ -s "$TMP/untracked" ]; then
  UNTRACKED_LINES=$(awk -F'\t' 'NR==FNR{u[$0]=1; next} ($1 in u){n++} END{print n+0}' "$TMP/untracked" "$TMP/added")
fi
echo "== size"
echo "files: $FILES (untracked: $(awk 'END{print NR}' "$TMP/untracked"), +$UNTRACKED_LINES lines)"
cat "$TMP/size"
CHANGED=$(awk '{gsub(/[+-]/,"",$2); gsub(/[+-]/,"",$3); print $2+$3}' "$TMP/size")
CHANGED=$((CHANGED + UNTRACKED_LINES))

# ---------- files by area ----------
echo "== files by top-level directory (status counts)"
awk -F'\t' '{ p=$NF; split(p, a, "/"); top=(index(p,"/")?a[1]"/":"(root)"); s=substr($1,1,1); c[top" "s]++; t[top]++ }
  END { for (k in t) { line=sprintf("%-28s %4d", k, t[k]); for (x in c) { split(x, b, " "); if (b[1]==k) line=line "  " b[2] ":" c[x] }; print line } }' "$TMP/status" | sort

# ---------- new directories ----------
echo "== new directories (did not exist at base)"
if [ "$MODE" = "worktree" ]; then REF_BASE="HEAD"; else REF_BASE="$BASE"; fi
awk -F'\t' '$1 ~ /^[AR]/{p=$NF; n=split(p,a,"/"); d=""; for(i=1;i<n;i++){d=(d==""?a[i]:d"/"a[i]); print d}}' "$TMP/status" | sort -u > "$TMP/dirs"
: > "$TMP/newdirs"
while IFS= read -r d; do
  git cat-file -e "$REF_BASE:$d" 2>/dev/null || echo "$d" >> "$TMP/newdirs"
done < "$TMP/dirs"
# keep only the top-most new directory of each chain
awk '{ for (i in seen) if (index($0, i"/")==1) next; seen[$0]=1; print }' "$TMP/newdirs" > "$TMP/newtop"
if [ -s "$TMP/newtop" ]; then sed 's/^/  /' "$TMP/newtop" | head -n 40; else echo "  none"; fi

# ---------- surfaces ----------
flag() { # name, path regex, added-line regex (may be empty)
  local name="$1" pre="$2" lre="$3" files="" hits=""
  if [ -n "$pre" ]; then
    files=$(RE="$pre" awk -F'\t' 'BEGIN{re=ENVIRON["RE"]} $NF ~ re {print $NF}' "$TMP/status" | head -n 12)
  fi
  if [ -n "$lre" ]; then
    hits=$(grep -E -- "$lre" "$TMP/added" 2>/dev/null | cut -f1 | sort | uniq -c | sort -rn | head -n 8 | awk '{print $2" ("$1")"}')
  fi
  if [ -n "$files" ] || [ -n "$hits" ]; then
    echo "[x] $name"
    [ -n "$files" ] && echo "$files" | sed 's/^/    file: /'
    [ -n "$hits" ] && echo "$hits" | sed 's/^/    lines in: /'
  else
    echo "[ ] $name"
  fi
}
echo "== surfaces (leads to confirm by reading)"
flag "data: migrations / schema" \
  '(migrat|schema|/sql/|\.sql$|prisma/|alembic/|db/structure|models?/)' \
  '(CREATE|ALTER|DROP) (TABLE|INDEX|POLICY|TYPE|VIEW)|add_column|create_table|AddField|CreateModel'
flag "dependencies" \
  '(^|/)(package\.json|go\.mod|Cargo\.toml|requirements[^/]*\.txt|pyproject\.toml|Pipfile|Gemfile|composer\.json|mix\.exs|pubspec\.yaml|Package\.swift|Podfile|build\.gradle(\.kts)?)$' ''
flag "runtime: services, containers, jobs, CI, proxy" \
  '(^|/)(Dockerfile[^/]*|[^/]*compose[^/]*\.ya?ml|Procfile|Caddyfile|nginx[^/]*\.conf|[^/]*\.service|[^/]*\.timer|crontab|fly\.toml|render\.yaml|vercel\.json|netlify\.toml)$|^\.github/workflows/|^\.gitlab-ci|(^|/)(deploy|infra|ops|k8s|helm|terraform)/' \
  'cron\.|schedule\(|setInterval\(|go func|new Worker\(|queue\.(add|push)|BackgroundTasks|celery|sidekiq|river\.|asynq'
flag "contracts: routes, endpoints, public API" \
  '(openapi|swagger|\.proto$|graphql|routes?[./])' \
  '(router|app|r|mux|e|api|group)\.(Get|Post|Put|Patch|Delete|get|post|put|patch|delete|route|Handle|HandleFunc)\(|huma\.(Register|Get|Post|Put|Patch|Delete)|@(Get|Post|Put|Patch|Delete|app\.route)|export (async )?function (GET|POST|PUT|PATCH|DELETE)\b'
flag "security-sensitive" \
  '(auth|session|token|passw|crypt|secret|permission|policy|acl|rbac|csrf|cors|oauth|webauthn|passkey)' \
  '(password|secret|token|api[_-]?key|jwt|bcrypt|argon|hmac|sha(1|256)|md5|cookie|SameSite|Set-Cookie|Access-Control|innerHTML|dangerouslySetInnerHTML|eval\(|exec\(|shell=True|os\.system|raw\(|\$queryRawUnsafe|fmt\.Sprintf\("(SELECT|INSERT|UPDATE|DELETE))'
flag "performance-sensitive" '' \
  '(for .* range .*(Query|Exec|Get|Find)|\.map\(async|await .* in .*for|forEach\(async|SELECT \*|LIMIT|OFFSET|findMany\(|\.all\(\)|N\+1|cache|Cache|memo|useEffect\()'
flag "config / environment" \
  '(^|/)(\.env[^/]*|[^/]*\.env\.example|config[^/]*\.(ya?ml|toml|json|ts|js|go|py)|settings[^/]*\.py)$' \
  '(Getenv|getenv|LookupEnv|process\.env|import\.meta\.env|os\.environ|ENV\[|env\(|envconfig:|env:")'
flag "tests" '(_test\.go|\.test\.[jt]sx?|\.spec\.[jt]sx?|(^|/)tests?/|(^|/)e2e/|test_[^/]*\.py)$' ''

# ---------- env var candidates ----------
echo "== env var candidates in added lines (names only, confirm declared/read)"
{
  grep -oE '(Getenv|getenv|LookupEnv|process\.env|import\.meta\.env|environ(\.get)?|ENV|env|envconfig:|env:)[^A-Za-z0-9_]{1,4}[A-Z][A-Z0-9_]{2,}' "$TMP/added" \
    | grep -oE '[A-Z][A-Z0-9_]{2,}$'
  awk -F'\t' '$1 ~ /(^|\/)\.env[^\/]*$|\.env\.example$|compose[^\/]*\.ya?ml$/ {print $2}' "$TMP/added" \
    | grep -oE '^[[:space:]-]*[A-Z][A-Z0-9_]{2,}[=:]' | grep -oE '[A-Z][A-Z0-9_]{2,}'
} 2>/dev/null | grep -vE '^(NODE_ENV|PATH|HOME|PWD|USER|TMPDIR|SHELL|CI|DEV|PROD|MODE|SSR|BASE_URL)$' | sort | uniq -c | sort -rn | awk '{print "  "$2" ("$1")"}' > "$TMP/env"
if [ -s "$TMP/env" ]; then head -n 40 "$TMP/env"; else echo "  none"; fi

# ---------- markers left behind ----------
echo "== markers in added lines"
M=$(grep -cE '(TODO|FIXME|HACK|XXX|console\.log\(|debugger;|fmt\.Print(ln|f)?\(|print\(|\.only\(|\.skip\(|t\.Skip\()' "$TMP/added" 2>/dev/null || true)
echo "  ${M:-0} (TODO/FIXME/debug prints/skipped tests)"

# ---------- tier ----------
echo "== suggested tier"
STRUCT=0
if RE='(migrat|schema|\.sql$|Dockerfile|compose[^/]*\.ya?ml$|package\.json$|go\.mod$|Cargo\.toml$|pyproject\.toml$|requirements[^/]*\.txt$|^\.github/workflows/)' awk -F'\t' 'BEGIN{re=ENVIRON["RE"]} $NF ~ re {found=1} END{exit !found}' "$TMP/status"; then STRUCT=1; fi
[ -s "$TMP/newtop" ] && STRUCT=1
if [ "$FILES" -gt 40 ] || [ "$CHANGED" -gt 2000 ]; then TIER="L"
elif [ "$FILES" -le 10 ] && [ "$CHANGED" -le 400 ] && [ "$STRUCT" -eq 0 ]; then TIER="S"
else TIER="M"; fi
echo "  $TIER  (files $FILES, changed lines $CHANGED, structural change: $([ $STRUCT -eq 1 ] && echo yes || echo no))"
