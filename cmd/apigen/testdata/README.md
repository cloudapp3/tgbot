# Telegram Bot API snapshot

`telegram_bot_api_10.2.html.gz` is a deterministic gzip snapshot of the official
Telegram Bot API documentation used by generator and coverage checks.
Its version, dates, path, and compressed/decompressed SHA-256 digests are pinned
in `api/telegram-bot-api.json`.

- Source: `https://core.telegram.org/bots/api`
- Bot API version: 10.2
- Release date reported by the source: July 14, 2026
- Snapshot fetched: July 19, 2026

Refresh it only when intentionally updating the generated SDK:

```bash
curl -fsSL https://core.telegram.org/bots/api -o /tmp/telegram_bot_api.html
gzip -9 -n -c /tmp/telegram_bot_api.html > cmd/apigen/testdata/telegram_bot_api_10.2.html.gz
# Update api/telegram-bot-api.json with the new version, dates, path, and hashes.
python3 scripts/verify_api_manifest.py
./scripts/check_generated.sh
```
