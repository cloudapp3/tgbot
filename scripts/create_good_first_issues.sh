#!/usr/bin/env bash
# Publish 5 well-scoped "good first issue" tickets to github.com/cloudapp3/tgbot.
# Prerequisites: `gh auth status` authenticated with write access to cloudapp3/tgbot.
# Usage:
#   bash create_good_first_issues.sh --dry-run   # preview titles without creating issues
#   bash create_good_first_issues.sh             # create labels and publish all 5 issues

set -euo pipefail

REPO="${REPO:-cloudapp3/tgbot}"
DRY_RUN=0
if [[ "${1:-}" == "--dry-run" ]]; then
  DRY_RUN=1
fi

create_issue() {
  local title="$1"
  local labels="$2"
  local body="$3"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] %s (%s)\n' "$title" "$labels"
    return 0
  fi

  echo "Creating issue: $title"
  gh issue create --repo "$REPO" --title "$title" --label "$labels" --body "$body"
}

if [[ "$DRY_RUN" -eq 0 ]]; then
  gh label create "good first issue" --repo "$REPO" --color "7057ff" --description "Good for newcomers" --force
  gh label create "enhancement" --repo "$REPO" --color "a2eeef" --description "New feature or request" --force
  gh label create "help wanted" --repo "$REPO" --color "008672" --description "Extra attention is needed" --force
fi

create_issue \
  "tgutil: add EscapeMarkdownV2 and EscapeHTML text escaping helpers" \
  "good first issue,help wanted,enhancement" \
  "$(cat <<'EOF'
### Problem statement

Formatting dynamic user or system strings in Telegram messages with `ParseMode: "MarkdownV2"` or `ParseMode: "HTML"` fails with HTTP 400 when unescaped reserved characters appear in the text. Small, zero-dependency escaping helpers in `tgutil` will save callers from rewriting boilerplate regexes in every bot.

### Proposed solution

Add two pure functions to `package tgutil` (`tgutil/tgutil.go` or `tgutil/format.go`):

1. `EscapeMarkdownV2(text string) string` — prefixes all 18 Telegram MarkdownV2 reserved characters (`_`, `*`, `[`, `]`, `(`, `)`, `~`, `` ` ``, `>`, `#`, `+`, `-`, `=`, `|`, `{`, `}`, `.`, `!`) plus `\` itself with `\`.
2. `EscapeHTML(text string) string` — escapes `&`, `<`, `>`, and `"` matching Telegram's supported HTML subset.

### Acceptance criteria

- [ ] Standard library only (no third-party dependencies).
- [ ] Table-driven unit tests in `tgutil/` covering empty strings, ASCII punctuation, backslashes, CJK characters, and emoji.
- [ ] Update the public API baseline via `go run ./cmd/apicheck -update` and verify `go test -race ./... && go vet ./...`.
EOF
)"

create_issue \
  "examples: add runnable AI streaming reply example (SendMessageDraft + StoppedMessageGeneration)" \
  "good first issue,help wanted,enhancement" \
  "$(cat <<'EOF'
### Problem statement

Many new Go bots stream LLM/agent tokens to Telegram chats. Bot API 10.3 introduced `sendMessageDraft` (including empty-text `"Thinking..."` placeholders) and the `stopped_message_generation` update (`tgbot.UpdateTypeStoppedMessageGeneration`), but `examples/` does not yet show how to wire them together with `ext`.

### Proposed solution

Add a self-contained runnable example at `examples/ai_streaming/main.go` using only the Go standard library and `tgbot` / `tgbot/ext`:

- Register a `/ask` command handler in `ext.Application`.
- Send an initial thinking placeholder / incremental draft updates via `SendMessageDraft` (throttled sensibly so it stays friendly to Telegram rate limits).
- Track active per-chat generation `context.CancelFunc`s in a concurrency-safe map and cancel active generation immediately when an `UpdateTypeStoppedMessageGeneration` update arrives.
- Default to a built-in simulated token stream so anyone can run the example with only `BOT_TOKEN`, with an optional `OPENAI_BASE_URL` / `OPENAI_API_KEY` hook if desired.

### Acceptance criteria

- [ ] Zero third-party dependencies (`go.mod` unchanged).
- [ ] Compiles cleanly under `go test ./...` and `go vet ./...`, and is listed in `README.md` under `Examples`.
- [ ] No public library API changes (`go run ./cmd/apicheck` passes without modifying `api/public-api.txt`).
EOF
)"

create_issue \
  "tgutil: add UTF-16 MessageEntity substring extraction helper (EntityText)" \
  "good first issue,help wanted,enhancement" \
  "$(cat <<'EOF'
### Problem statement

Telegram `MessageEntity.Offset` and `MessageEntity.Length` are measured in **UTF-16 code units** rather than UTF-8 byte offsets or Go `rune` indices. Slicing `message.Text[offset : offset+length]` directly in Go corrupts multi-byte CJK text and panics or shifts offsets whenever emoji (UTF-16 surrogate pairs) precede an entity.

### Proposed solution

Add UTF-16-aware entity helpers in `tgutil/entity.go`:

- `EntityText(text string, entity tgbot.MessageEntity) (string, bool)` — returns the exact UTF-8 substring referenced by `entity.Offset` and `entity.Length` using `unicode/utf16`, returning `("", false)` safely when offsets are negative, out of bounds, or split a surrogate pair.
- `UTF16Len(text string) int64` — returns the length of `text` in UTF-16 code units for constructing outbound `MessageEntity` slices.

### Acceptance criteria

- [ ] Standard library `unicode/utf16` only.
- [ ] Unit tests covering ASCII, CJK, multi-codepoint emoji (ZWJ sequences & surrogate pairs), zero-length entities, and malformed/out-of-range offsets.
- [ ] Refresh `api/public-api.txt` via `go run ./cmd/apicheck -update` and pass `go test -race ./...`.
EOF
)"

create_issue \
  "tgutil: add UTF-16-aware long message splitter (SplitMessageText) for 4096-unit limit" \
  "good first issue,help wanted,enhancement" \
  "$(cat <<'EOF'
### Problem statement

Telegram limits text messages to 4,096 characters (measured in UTF-16 code units) and media captions to 1,024 units. Bots forwarding logs, benchmark reports, or long AI answers frequently need a clean splitter that respects paragraph/line boundaries without slicing mid-rune or mid-surrogate-pair.

### Proposed solution

Add `SplitMessageText(text string, maxUTF16Units int) []string` in `tgutil/split.go`:

- When `maxUTF16Units <= 0`, default to `4096`.
- Prefer splitting at `\n\n`, then `\n`, then whitespace within the limit, falling back to a clean rune boundary only when a single token exceeds `maxUTF16Units`.
- Never split inside a UTF-8 multi-byte rune or UTF-16 surrogate pair.

### Acceptance criteria

- [ ] Standard library only.
- [ ] Table-driven tests covering short strings, exact boundary lengths, long single-line tokens, CJK paragraphs, and dense emoji strings.
- [ ] Refresh `api/public-api.txt` via `go run ./cmd/apicheck -update` and pass `go test -race ./...`.
EOF
)"

create_issue \
  "ext: add CaptionFilter and optional caption command matching helpers" \
  "good first issue,help wanted,enhancement" \
  "$(cat <<'EOF'
### Problem statement

`ext.TextFilter()`, `ext.RegexFilter()`, and `Update.Command()` currently inspect `EffectiveMessage().Text` only. When users send a photo, video, or document with a caption (for example uploading a file with `/analyze` in `Message.Caption`), message-tier filters cannot match the caption without custom `FilterFunc` boilerplate.

### Proposed solution

Add additive caption-aware helpers without breaking existing `TextFilter()` behavior:

- `ext.CaptionFilter() ext.Filter` — matches non-callback-carried updates whose `EffectiveMessage().Caption` is non-empty after trimming whitespace.
- `ext.CaptionRegexFilter(pattern *regexp.Regexp) ext.Filter` — matches `EffectiveMessage().Caption` against `pattern` (ignoring callback-carried messages, matching `RegexFilter` semantics).

### Acceptance criteria

- [ ] Callback-carried messages (`Update.CallbackQuery != nil`) are ignored, matching `TextFilter` and `RegexFilter`.
- [ ] Unit tests in `ext/filter_handler_test.go` covering regular media captions, empty captions, text-only messages, and callback queries.
- [ ] Refresh `api/public-api.txt` via `go run ./cmd/apicheck -update` and pass `go test -race ./...`.
EOF
)"

echo "Done."
