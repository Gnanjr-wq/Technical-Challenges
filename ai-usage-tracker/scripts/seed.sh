#!/usr/bin/env bash
set -euo pipefail
base_url="${API_URL:-http://localhost:8080}"
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
seed_file() {
  local file="$1" expected="$2" count=0
  while IFS= read -r payload || [[ -n "$payload" ]]; do
    [[ -z "$payload" ]] && continue
    status="$(curl -sS -o "$tmp" -w '%{http_code}' -X POST "$base_url/events" -H 'Content-Type: application/json' --data-binary "$payload")"
    echo "HTTP $status (esperado $expected): $(cat "$tmp")"
    if [[ "$status" != "$expected" ]]; then
      echo "Falha no seed." >&2; return 1
    fi
    count=$((count + 1))
  done < "$script_dir/$file"
  echo "$count eventos verificados ($expected)."
}
seed_file seed-valid.jsonl 201
seed_file seed-invalid.jsonl 400
