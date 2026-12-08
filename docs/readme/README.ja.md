# tgbot

[![CI](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/cloudapp3/tgbot.svg)](https://pkg.go.dev/github.com/cloudapp3/tgbot)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://github.com/cloudapp3/tgbot/blob/master/LICENSE)

[English](../../README.md) | [简体中文](./README.zh-CN.md) | [Español](./README.es.md) | [日本語](./README.ja.md)


軽量・型安全・ランタイム外部依存なしの Go 向け Telegram Bot API SDK。

`tgbot` は、クリーンな抽象化、完全な Bot API カバレッジ、型安全な union デコード、Webhook 対応、そして本番運用しやすいロングポーリングを備えた、Telegram Bot 開発向けのオープンソース Go SDK です。

## なぜ tgbot なのか？

- Telegram Bot API のメソッドと型を幅広くカバー
- Telegram の多態フィールドと結果に対する型安全な union デコードをサポート
- 実行時のサードパーティ依存なし、標準ライブラリのみ使用
- ファイルアップロード用ヘルパー（`file_id`、URL、ローカルパス、`io.Reader`）とストリーミング `Bot.DownloadFile` を提供
- 明示的に有効化するリトライ、Telegram `retry_after`、安全なリクエスト観測
- channel ベースの非同期ロングポーリングと有界アプリケーション分配
- `ext` の PTB 風ルートグループ、middleware、優先度、filter、伝播制御
- 固定 worker、有界 queue、backpressure、明示的な shutdown
- 標準ライブラリだけで動く `tgutil` と `tgbottest` のテストヘルパー

## クイックスタート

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

## インストール

```bash
go get github.com/cloudapp3/tgbot
```

## リクエスト制御と有界分配

リクエストはデフォルトで一度だけ実行されます。副作用のあるメソッドを再試行すると操作が重複し得るため、リトライは `WithRetryPolicy` でのみ有効になります。`RequestObserver` と構造化 debug log は bot token、URL、parameter、body を公開せず、任意の `InputFile.Reader` upload は再試行しません。

`ext.Dispatcher` は固定 worker と有界 queue を使用します。Webhook は `AckAfterProcess`、または明示的に所有する dispatcher と `AckAfterEnqueue` を選択でき、queue が満杯または閉鎖済みなら `503` を返します。完全な例は [`ext/README.md`](../../ext/README.md) を参照してください。

`tgutil` は一般的な constructor を、`tgbottest.NewServer` は並行利用可能なローカル Telegram API テストサーバーを提供します。

## Webhook ルーティング（`ext`）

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

上記の `WebhookHandler` は同期処理を維持します。有界並行処理、route group、middleware、enqueue 後 ACK には `WebhookHandlerWithOptions` と明示的に管理する `Dispatcher` を使用します。

## サンプル

- `examples/quickstart`
- `examples/webhook`
- `examples/commands`
- `examples/async_updates`
- `examples/ext_polling`

## 本番環境での採用事例

- **[VPSHub](https://vpshub.bestcheapvps.org) & [VPSMarket](https://www.bestcheapvps.org)** — VPS 在庫復活のリアルタイム通知および `GetFile` と `Bot.DownloadFile` を用いたディスクレス PNG ベンチマーク画像プロキシ。
- **[vmbench](https://github.com/cloudapp3/vmbench)** — Go 製クロスプラットフォーム VPS ベンチマーク CLI と Telegram シェアカード連携。
- **[KKTT News](https://kktt.net/en-US/news/)** — テック・マーケットニュースの自動要約配信パイプライン。
- **[vmbot](https://github.com/cloudapp3/vmbot)** — tgbot と tgbot/ext を使った Go 製の Telegram グループ向けスパム・広告対策ボット。参加時の CAPTCHA は不要で、単一バイナリで動作します。

コントリビュート歓迎です。まずは [**`good first issue`**](https://github.com/cloudapp3/tgbot/labels/good%20first%20issue) ラベル付きの Issue と [`CONTRIBUTING.md`](../../CONTRIBUTING.md) をご覧ください。

## 公式カバレッジ

この SDK は公式 Telegram Bot API ドキュメント `https://core.telegram.org/bots/api` を基準に検証できます。
`2026-08-27` 時点で、そのページの最新公式リリースは `Bot API 10.3` で、公開日は `2026-08-24` です。

機械可読な [`api/telegram-bot-api.json`](../../api/telegram-bot-api.json) は snapshot path、version、date、圧縮前後の SHA-256 を固定します。

```bash
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## SDK 定義の同期

```bash
go run ./cmd/apigen
```

すでに公式 HTML ページをダウンロード済みの場合:

```bash
go run ./cmd/apigen -html /tmp/telegram_bot_api.html
```

主要ファイル:

- `sdk_types.go`
- `sdk_methods.go`
- `sdk_unions.go`

## 開発

```bash
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p '*_test.py' -v
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## ライセンス

MIT
