# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). Detailed release
notes live under [`docs/releases/`](./docs/releases).

## [Unreleased]

### Added

- `Bot.Me` returns the bot's own `User`, fetching it once with getMe and
  caching the result for the process lifetime.
- `UpdateTypeStoppedMessageGeneration` with typed payload access for the Bot
  API 10.3 `stopped_message_generation` update, included in
  `AllUpdateTypes`.

### Changed

- Generated SDK aligned with Telegram Bot API 10.3 (August 24, 2026); the
  pinned docs snapshot moved to `cmd/apigen/testdata/telegram_bot_api_10.3.html.gz`
  and the public API baseline grew to 4,551 entries.

### Fixed

- `Update.EffectiveMessage()` now resolves the message behind a callback query,
  including command extraction via `Update.Command()`.
- `ext.NewCommandHandler` only matches a command when its name equals the
  handler's command; commands addressed to another bot (for example
  `/start@OtherBot`) are rejected once the bot's own username is resolvable,
  and unresolvable usernames keep prior behavior. Mention resolution is bounded
  by a short timeout and shares one cached getMe across handlers.
- Message-tier `ext` primitives (`NewMessageHandler`, `NewCommandHandler`,
  `TextFilter`, `RegexFilter`, `CommandFilter`) ignore updates whose message is
  only carried behind a callback query, so tapping an inline button no longer
  re-runs chat-command handlers; explicit callback handling is unchanged.
- `Application.WebhookHandler` logs a warning when constructed with an empty
  secret token, which disables `X-Telegram-Bot-Api-Secret-Token` validation.
- README and `ext/README.md` examples handle construction errors and no longer
  call `ListenAndServe` with its error discarded; translations drop the link to
  an unreachable documentation site.

## [0.2.0] - 2026-07-19

See [`docs/releases/v0.2.0.md`](./docs/releases/v0.2.0.md) for the full notes.

### Changed

- Generated SDK aligned with Telegram Bot API 10.2.
- Batch methods (`SendMediaGroup`, `ForwardMessages`, `CopyMessages`,
  `GetUserPersonalChatMessages`) return slices, matching the official API.
- Methods documented as returning `Message | True` now return `MessageOrBool`
  instead of `any`; inspect with `AsMessage()` / `AsBool()`.
- Upload-capable fields in generated `Input*` structs use `InputFile`.
- Long polling waits without issuing `getUpdates` until a sink exists, keeps
  offset semantics conservative, and closes subscription channels on
  `Unsubscribe()`.
- Default request deadlines: 30s ordinary calls, `getUpdates.timeout + 5s` long
  polling, 10m multipart uploads; caller deadlines are preserved.
- Multipart bodies stream through `io.Pipe`; interrupted uploads abort without
  waiting on a blocked source reader.
- Added retry governance (`WithRetryPolicy`, request observers), safe telemetry
  redaction, and `tgbottest` fake API server improvements.

### Breaking

- The changes above are source-incompatible for v0.1.0 callers where noted;
  see the release notes for migration guidance.

## [0.1.0] - 2026-03-07

See [`docs/releases/v0.1.0.md`](./docs/releases/v0.1.0.md).

### Added

- Initial public release: full Telegram Bot API coverage as of Bot API 9.x-era
  docs snapshot, typed union decoding, file upload helpers, async long polling
  with subscriptions, `ext` routing with webhook/polling integration,
  `cmd/apigen` sync tooling, five runnable examples, and localized READMEs.

[Unreleased]: https://github.com/cloudapp3/tgbot/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/cloudapp3/tgbot/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/cloudapp3/tgbot/releases/tag/v0.1.0
