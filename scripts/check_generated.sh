#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
manifest="$repo_root/api/telegram-bot-api.json"
pinned_snapshot=$(PYTHONDONTWRITEBYTECODE=1 python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["snapshot"]["path"])' "$manifest")
snapshot=${1:-"$repo_root/$pinned_snapshot"}
work_dir=$(mktemp -d)
trap 'rm -rf "$work_dir"' EXIT

PYTHONDONTWRITEBYTECODE=1 python3 "$repo_root/scripts/verify_api_manifest.py" \
	--repo-root "$repo_root" \
	--manifest "$repo_root/api/telegram-bot-api.json"

gzip -dc "$snapshot" >"$work_dir/telegram_bot_api.html"

cd "$repo_root"
go run ./cmd/apigen -html "$work_dir/telegram_bot_api.html" -out "$work_dir/generated"

for file in sdk_types.go sdk_methods.go sdk_unions.go; do
	diff -u "$file" "$work_dir/generated/$file"
done

python3 scripts/verify_telegram_bot_api_coverage.py --html "$work_dir/telegram_bot_api.html"
