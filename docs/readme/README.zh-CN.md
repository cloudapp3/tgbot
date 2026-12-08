# tgbot

[![CI](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/cloudapp3/tgbot.svg)](https://pkg.go.dev/github.com/cloudapp3/tgbot)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://github.com/cloudapp3/tgbot/blob/master/LICENSE)

[English](../../README.md) | [简体中文](./README.zh-CN.md) | [Español](./README.es.md) | [日本語](./README.ja.md)


轻量、强类型、零运行时依赖的 Go Telegram Bot API SDK。

`tgbot` 是一个开源 Go SDK，用于构建 Telegram Bot，提供简洁抽象、完整的 Bot API 覆盖、强类型 union 解码、Webhook 支持，以及适合生产环境的长轮询能力。

## 为什么选择 tgbot？

- 完整覆盖 Telegram Bot API 的方法与类型
- 为 Telegram 多态字段和结果提供强类型 union 解码
- 运行时零第三方依赖，仅使用标准库
- 提供文件上传辅助（`file_id`、URL、本地路径、`io.Reader`）与流式文件下载 `Bot.DownloadFile`
- 提供显式启用的重试、Telegram `retry_after` 处理与安全请求观测
- 提供基于 channel 的异步长轮询和有界应用分发
- 在 `ext` 中提供类似 PTB 的路由组、中间件、优先级、过滤器与传播控制
- 固定数量 worker、有界队列、回压与显式 shutdown
- 提供仅依赖标准库的 `tgutil` 与 `tgbottest` 测试辅助包

## 快速开始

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

## 安装

```bash
go get github.com/cloudapp3/tgbot
```

## 请求治理与有界分发

请求默认只执行一次。只有配置 `WithRetryPolicy` 后才会重试，因为对有副作用的方法重试可能造成重复操作。返回的传输层错误、`RequestObserver` 与结构化 debug 日志均会对 bot token 脱敏；JSON 响应采用 `limit + 1` 溢出检测（`ErrResponseTooLarge`，可通过 `WithResponseBodyLimit` 配置），`Bot.DownloadFile` 支持不受 JSON 大小限制的流式下载；任意 `InputFile.Reader` 上传不会重试。

`ext.Dispatcher` 提供固定 worker 和有界队列。Webhook 可使用 `AckAfterProcess` 同步确认，或在显式持有 dispatcher 时使用 `AckAfterEnqueue` 入队后确认；队列已满或 dispatcher 已关闭时返回 `503`。完整示例见 [`ext/README.md`](../../ext/README.md)。

`tgutil` 提供常用消息、文件与键盘构造器，`tgbottest.NewServer` 提供并发安全的本地 Telegram API 测试服务器。

## Webhook 路由（`ext`）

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

上面的 `WebhookHandler` 保持同步处理。需要有界并发、路由组、中间件或入队即 ACK 时，请使用 `WebhookHandlerWithOptions` 和显式拥有的 `Dispatcher`。

## 示例

- `examples/quickstart`
- `examples/webhook`
- `examples/commands`
- `examples/async_updates`
- `examples/ext_polling`

## 生产环境案例

- **[VPSHub](https://vpshub.bestcheapvps.org) 与 [VPSMarket](https://www.bestcheapvps.org)** — 实时 VPS 补货监控频道通知，以及基于 Telegram `file_id`（`GetFile` + `Bot.DownloadFile`）流式反代无损 PNG 跑分分享卡的零磁盘图床服务。
- **[vmbench](https://github.com/cloudapp3/vmbench)** — 跨平台 Go 服务器硬件、三网回程与吞吐体检 CLI，生成在线实测报告与 Telegram 分享卡片。
- **[KKTT News](https://kktt.net/en-US/news/)** — 多源科技与市场资讯聚合终端，基于 `ExponentialRetryPolicy` 自动处理限流并推送结构化简报。
- **[vmbot](https://github.com/cloudapp3/vmbot)** — 基于 tgbot 与 tgbot/ext 构建的免进群验证码、单二进制 Go 群组反灰产/反广告机器人。

如果你的生产项目也在使用 `tgbot`，欢迎提交 PR 添加到列表中。

## 参与贡献

欢迎提交 Issue 与 PR。请保持运行时零第三方依赖（仅使用 Go 标准库），并在提交前运行 `./scripts/check_generated.sh`、`go test -race ./...` 与 `go run ./cmd/apicheck`。

想找一个边界清晰的入门任务？可直接查看带有 [**`good first issue`**](https://github.com/cloudapp3/tgbot/labels/good%20first%20issue) 标签的待办任务，详见 [`CONTRIBUTING.md`](../../CONTRIBUTING.md)。

## 官方覆盖校验

此 SDK 会对照官方 Telegram Bot API 文档进行校验：`https://core.telegram.org/bots/api`。
截至 `2026-08-27`，该页面上的最新官方版本为 `Bot API 10.3`，发布日期为 `2026-08-24`。

机器可读的 [`api/telegram-bot-api.json`](../../api/telegram-bot-api.json) 会固定快照路径、版本、日期以及压缩前后的 SHA-256。

```bash
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## 同步 SDK 定义

```bash
go run ./cmd/apigen
```

如果你已经提前下载了官方 HTML 页面：

```bash
go run ./cmd/apigen -html /tmp/telegram_bot_api.html
```

关键文件：

- `sdk_types.go`
- `sdk_methods.go`
- `sdk_unions.go`

## 开发

```bash
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p '*_test.py' -v
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## 许可证

MIT
