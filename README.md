# tgbot

[![CI](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/cloudapp3/tgbot.svg)](https://pkg.go.dev/github.com/cloudapp3/tgbot)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://github.com/cloudapp3/tgbot/blob/master/LICENSE)

[English](./README.md) | [简体中文](./docs/readme/README.zh-CN.md) | [Español](./docs/readme/README.es.md) | [日本語](./docs/readme/README.ja.md)

> **Sibling SDK:** [cloudapp3/tgbot-rs](https://github.com/cloudapp3/tgbot-rs) — the Rust implementation, generated from the same documentation pipeline and Bot API snapshot governance.

A lightweight, strongly typed Telegram Bot API SDK for Go with zero third-party runtime dependencies.

`tgbot` is an open-source Go SDK for building Telegram bots with clean abstractions, full Bot API coverage, typed union decoding, webhook support, and production-friendly long polling.

## Why tgbot?

- Full Telegram Bot API method and type coverage
- Strongly typed union decoding for polymorphic Telegram fields and results
- Zero third-party runtime dependencies (standard library only)
- File upload helpers (`file_id`, URL, local path, `io.Reader`) and streaming `Bot.DownloadFile`
- Opt-in retries with bounded backoff, Telegram `retry_after`, and safe request telemetry
- Async long polling with channel subscriptions and bounded application dispatch
- PTB-style routing groups, middleware, priorities, filters, and propagation control in `ext`
- Fixed-size dispatcher workers with queue backpressure and explicit shutdown
- Standard-library test helpers in `tgutil` and `tgbottest`

## Quick Start

```go
package main

import (
    "context"
    "log"

    "github.com/cloudapp3/tgbot"
)

func main() {
    bot, err := tgbot.NewBot("<BOT_TOKEN>")
    if err != nil {
        log.Fatal(err)
    }

    _, err = bot.SendMessage(context.Background(), &tgbot.SendMessageParams{
        ChatID: int64(123456789),
        Text:   "hello from tgbot",
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

## Install

```bash
go get github.com/cloudapp3/tgbot
```

## Request Governance

Requests are attempted exactly once by default. Retries are explicit because a
lost response from a side-effecting Telegram method can make a retry duplicate
the operation.

```go
bot, err := tgbot.NewBot(
    "<BOT_TOKEN>",
    tgbot.WithRetryPolicy(tgbot.ExponentialRetryPolicy{
        MaxAttempts:  3,
        InitialDelay: 200 * time.Millisecond,
        MaxDelay:     5 * time.Second,
        Jitter:       0.2,
    }),
    tgbot.WithRequestObserver(func(event tgbot.RequestEvent) {
        log.Printf("method=%s attempt=%d status=%d api_code=%d duration=%s err=%v",
            event.Method, event.Attempt, event.StatusCode, event.APIErrorCode, event.Duration, event.Err)
    }),
)
```

Returned transport errors, observer events, and debug logs redact the bot token;
observer and debug events also exclude request URLs, parameters, and bodies.
JSON responses use `limit + 1` overflow detection (`ErrResponseTooLarge`,
configurable via `WithResponseBodyLimit`), while `Bot.DownloadFile` streams raw
file content directly. Arbitrary `InputFile.Reader` uploads are never retried;
JSON, file ID, URL, local-path, and `DownloadFile` requests can be retried.

## Webhook Routing (`ext`)

```go
package main

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/cloudapp3/tgbot"
    "github.com/cloudapp3/tgbot/ext"
)

func main() {
    bot, err := tgbot.NewBot("<BOT_TOKEN>")
    if err != nil {
        log.Fatal(err)
    }
    app, err := ext.NewApplication(bot)
    if err != nil {
        log.Fatal(err)
    }

    app.AddHandler(ext.NewCommandHandler("start", func(ctx context.Context, c *ext.Context) error {
        msg := c.EffectiveMessage()
        if msg == nil || msg.Chat == nil {
            return nil
        }
        _, err := c.Bot.SendMessage(ctx, &tgbot.SendMessageParams{
            ChatID: msg.Chat.ID,
            Text:   "welcome",
        })
        return err
    }))

    mux := http.NewServeMux()
    mux.Handle("/telegram/webhook", app.WebhookHandler("<SECRET_TOKEN>"))
    server := &http.Server{
        Addr:              ":8080",
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
        ReadTimeout:       15 * time.Second,
        WriteTimeout:      45 * time.Second,
        IdleTimeout:       60 * time.Second,
    }
    log.Fatal(server.ListenAndServe())
}
```

For bounded concurrent processing or enqueue-first webhook acknowledgement, use
an explicitly owned `ext.Dispatcher`. Queue saturation and closed dispatchers
return `503` in `AckAfterEnqueue` mode. See [`ext/README.md`](./ext/README.md).

## Test Helpers

- `tgutil` provides small message, upload, button, and keyboard constructors.
- `tgbottest.NewServer` provides a concurrency-safe fake Telegram API with FIFO
  responses and isolated JSON/multipart request snapshots.

## Examples

- `examples/quickstart`
- `examples/webhook`
- `examples/commands`
- `examples/async_updates`
- `examples/ext_polling`
- `examples/ai_streaming` — Set `BOT_TOKEN`, run `go run ./examples/ai_streaming` and send `/ask` in a private chat. Stop the simulated answer mid-draft or let it finish to receive a permanent message.

## Used in Production

- **[VPSHub](https://vpshub.bestcheapvps.org) & [VPSMarket](https://www.bestcheapvps.org)** — Real-time VPS restock alert channels and a zero-disk benchmark image proxy that streams uncompressed PNG share cards by Telegram `file_id` via `GetFile` and `Bot.DownloadFile`.
- **[vmbench](https://github.com/cloudapp3/vmbench)** — Cross-platform Go VPS hardware, routing, and throughput checkup CLI publishing verified benchmark reports and Telegram share cards.
- **[KKTT News](https://kktt.net/en-US/news/)** — Multi-source tech and market news aggregator pushing structured story briefings to Telegram channels with `ExponentialRetryPolicy` rate-limit handling.
- **[vmbot](https://github.com/cloudapp3/vmbot)** — Zero-captcha, single-binary Go Telegram group anti-spam and anti-ad bot built on tgbot and tgbot/ext.

Using `tgbot` in production? Open a pull request to add your project here.

## Contributing

Contributions are welcome. Keep runtime dependencies at zero (Go standard library only) and run `./scripts/check_generated.sh`, `go test -race ./...`, and `go run ./cmd/apicheck` before opening a pull request.

Looking for a self-contained starter task? Browse open [**`good first issue`**](https://github.com/cloudapp3/tgbot/labels/good%20first%20issue) tickets, and see [`CONTRIBUTING.md`](./CONTRIBUTING.md) for development details.

## Official Coverage

This SDK is verified against the official Telegram Bot API documentation at `https://core.telegram.org/bots/api`.
As of `2026-08-27`, the latest official release on that page is `Bot API 10.3`, published on `August 24, 2026`.

The machine-readable [`api/telegram-bot-api.json`](./api/telegram-bot-api.json)
pins the source snapshot path, release identity, fetch date, and compressed and
decompressed SHA-256 digests.

```bash
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## Sync SDK Definitions

```bash
go run ./cmd/apigen
```

If you already downloaded the official HTML page:

```bash
go run ./cmd/apigen -html /tmp/telegram_bot_api.html
```

Key files:

- `sdk_types.go`
- `sdk_methods.go`
- `sdk_unions.go`

## Development

```bash
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p '*_test.py' -v
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## License

MIT
