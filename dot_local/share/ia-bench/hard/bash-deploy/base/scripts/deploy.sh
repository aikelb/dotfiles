#!/usr/bin/env bash
# Changes the version of a service. See docs/DEPLOY.md.
set -euo pipefail

ROOT=${ROOT:-$(cd "$(dirname "$0")/.." && pwd)}
STATE=${STATE:-$HOME/.local/state/deploy}

for arg in "$@"; do
  service=${arg%%=*}
  tag=${arg#*=}
  dir=$ROOT/services/$service
  old=$(grep TAG= $dir/.env | cut -d= -f2)
  mkdir -p $STATE/backups/$service
  cp $dir/.env $STATE/backups/$service/$(date +%s)
  sed -i "s/TAG=.*/TAG=$tag/" $dir/.env
  docker compose -f $dir/compose.yml pull -q
  docker compose -f $dir/compose.yml up -d
  if [ -f $dir/health ]; then
    curl -fsS --max-time 3 $(cat $dir/health)
  fi
  echo "$service: $old -> $tag"
done
