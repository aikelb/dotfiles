#!/usr/bin/env bash
# Changes the version of one or several services. See docs/DEPLOY.md.
set -euo pipefail

ROOT=${ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}
STATE=${STATE:-$HOME/.local/state/deploy}
ATTEMPTS=5

usage() {
  echo "$1" >&2
  echo "Usage: deploy.sh [--dry-run] [--keep N] <service>=<tag>..." >&2
  exit 2
}

# The value of the last TAG= line of a file, without quotes.
current_tag() {
  local line tag=
  while IFS= read -r line || [[ -n $line ]]; do
    [[ $line == TAG=* ]] && tag=${line#TAG=}
  done <"$1"
  tag=${tag%$'\r'}
  if [[ $tag == \"*\" || $tag == \'*\' ]] && ((${#tag} >= 2)); then tag=${tag:1:-1}; fi
  printf '%s' "$tag"
}

# Writes the tag in place: the file keeps its owner and permissions.
write_tag() {
  local file=$1 tag=$2 new
  new=$(TAG_LINE="TAG=$tag" awk '
    { line[NR] = $0; if (/^TAG=/) last = NR }
    END {
      if (last) line[last] = ENVIRON["TAG_LINE"]; else line[++NR] = ENVIRON["TAG_LINE"]
      for (i = 1; i <= NR; i++) print line[i]
    }' "$file"; printf x)
  new=${new%x}
  # awk always ends with a line break: take it away if the file had none and its last line stays
  if [[ -s $file && -n $(tail -c 1 "$file") ]] && grep -q '^TAG=' "$file"; then new=${new%$'\n'}; fi
  printf '%s' "$new" >"$file"
}

compose() { docker compose -f "$ROOT/services/$service/compose.yml" "$@" >&2; }

healthy() {
  local file=$ROOT/services/$service/health url= attempt
  [[ -f $file ]] || return 0
  IFS= read -r url <"$file" || true
  for ((attempt = 1; attempt <= ATTEMPTS; attempt++)); do
    if curl -fsS --max-time 3 "$url" >/dev/null; then return 0; fi
    if ((attempt < ATTEMPTS)); then sleep 2; fi
  done
  return 1
}

record() {
  printf '%s\t%s\t%s\t%s\t%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$service" "${old:-none}" "$tag" "$1" >>"$STATE/history.tsv"
}

# Undoes the service in progress, if there is one, and ends.
backup='' started=
abort() {
  local code=$1
  trap '' INT TERM
  if [[ -n $backup ]]; then
    cat "$backup" >"$ROOT/services/$service/.env"
    record failed
    if [[ -n $started ]] && ! compose up -d; then
      echo "$service: could not roll back" >&2
    else
      echo "$service: rolled back to ${old:-none}" >&2
    fi
  fi
  exit "$code"
}

save_backup() {
  local folder=$STATE/backups/$service stamp name copies
  mkdir -p "$folder"
  stamp=$(date -u +%Y%m%dT%H%M%S)
  for ((copies = 0; ; copies++)); do
    printf -v name '%s/%s-%03d' "$folder" "$stamp" "$copies"
    [[ -e $name ]] || break
  done
  cp "$ROOT/services/$service/.env" "$name"
  copies=("$folder"/*)
  if ((${#copies[@]} > keep)); then rm -f -- "${copies[@]:0:${#copies[@]}-keep}"; fi
  backup=$name
}

deploy() {
  save_backup
  started=
  write_tag "$ROOT/services/$service/.env" "$tag"
  compose config -q || abort 1
  compose pull -q || abort 1
  started=yes
  compose up -d || abort 1
  healthy || abort 1
  backup=
  record ok
}

dry='' keep=5 requests=()
while (($#)); do
  case $1 in
    --dry-run) dry=yes ;;
    --keep)
      [[ ${2-} =~ ^[1-9][0-9]*$ ]] || usage "--keep needs a number from 1"
      keep=$2
      shift
      ;;
    -*) usage "Unknown option: $1" ;;
    *) requests+=("$1") ;;
  esac
  shift
done
((${#requests[@]})) || usage "No services"
declare -A seen=()
for request in "${requests[@]}"; do
  [[ $request =~ ^([a-z0-9-]+)=([A-Za-z0-9_][A-Za-z0-9_.-]{0,127})$ ]] || usage "Not a service and a tag: $request"
  service=${BASH_REMATCH[1]}
  [[ -f $ROOT/services/$service/compose.yml && -f $ROOT/services/$service/.env ]] || usage "Unknown service: $service"
  [[ -z ${seen[$service]-} ]] || usage "Twice the same service: $service"
  seen[$service]=yes
done

if [[ -z $dry ]]; then
  mkdir -p "$STATE"
  exec 9>"$STATE/lock"
  flock -n 9 || { echo "Another deploy is running" >&2; exit 75; }
  trap 'abort 130' INT
  trap 'abort 143' TERM
fi
for request in "${requests[@]}"; do
  service=${request%%=*} tag=${request#*=}
  old=$(current_tag "$ROOT/services/$service/.env")
  if [[ $old == "$tag" ]]; then
    echo "$service: already at $tag"
    continue
  fi
  [[ -n $dry ]] || deploy
  echo "$service: ${old:-none} -> $tag"
done
