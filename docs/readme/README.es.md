# tgbot

[![CI](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/cloudapp3/tgbot/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/cloudapp3/tgbot.svg)](https://pkg.go.dev/github.com/cloudapp3/tgbot)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://github.com/cloudapp3/tgbot/blob/master/LICENSE)

[English](../../README.md) | [简体中文](./README.zh-CN.md) | [Español](./README.es.md) | [日本語](./README.ja.md)


Un SDK ligero y fuertemente tipado de Telegram Bot API para Go, sin dependencias de ejecución de terceros.

`tgbot` es un SDK open source de Go para construir bots de Telegram con abstracciones limpias, cobertura completa de Bot API, decodificación tipada de unions, soporte para webhooks y long polling listo para producción.

## ¿Por qué tgbot?

- Cobertura completa de métodos y tipos de Telegram Bot API
- Decodificación tipada de unions para campos y resultados polimórficos de Telegram
- Cero dependencias de runtime de terceros; solo usa la biblioteca estándar
- Helpers de subida de archivos (`file_id`, URL, ruta local, `io.Reader`) y descarga en streaming con `Bot.DownloadFile`
- Reintentos opt-in con `retry_after` de Telegram y telemetría segura
- Long polling asíncrono con despacho de aplicación acotado
- Grupos de rutas, middleware, prioridades, filtros y control de propagación en `ext`
- Workers fijos, cola acotada, backpressure y apagado explícito
- Helpers de prueba de biblioteca estándar en `tgutil` y `tgbottest`

## Inicio Rápido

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

## Instalación

```bash
go get github.com/cloudapp3/tgbot
```

## Gobierno de solicitudes y despacho acotado

Cada solicitud se ejecuta una sola vez por defecto. Los reintentos solo se activan con `WithRetryPolicy`, ya que repetir un método con efectos laterales puede duplicar la operación. `RequestObserver` y los logs estructurados no exponen el token, la URL, los parámetros ni el body; las subidas desde un `InputFile.Reader` arbitrario nunca se reintentan.

`ext.Dispatcher` usa workers fijos y una cola acotada. Un webhook puede usar `AckAfterProcess`, o `AckAfterEnqueue` con un dispatcher gestionado explícitamente; una cola llena o cerrada responde `503`. Consulta [`ext/README.md`](../../ext/README.md) para los ejemplos completos.

`tgutil` aporta constructores comunes y `tgbottest.NewServer` un servidor Telegram API local y seguro para concurrencia.

## Enrutamiento Webhook (`ext`)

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

El `WebhookHandler` anterior sigue siendo síncrono. Para concurrencia acotada, grupos, middleware o ACK tras encolar, usa `WebhookHandlerWithOptions` y un `Dispatcher` con ciclo de vida explícito.

## Ejemplos

- `examples/quickstart`
- `examples/webhook`
- `examples/commands`
- `examples/async_updates`
- `examples/ext_polling`

## Usado en Producción

- **[VPSHub](https://vpshub.bestcheapvps.org) y [VPSMarket](https://www.bestcheapvps.org)** — Alertas de stock de VPS en tiempo real y proxy de imágenes de benchmark sin disco en local mediante `GetFile` y `Bot.DownloadFile`.
- **[vmbench](https://github.com/cloudapp3/vmbench)** — CLI multiplataforma en Go para pruebas de hardware y red en VPS con tarjetas compartibles en Telegram.
- **[KKTT News](https://kktt.net/en-US/news/)** — Agregador de noticias tecnológicas y de mercado que publica resúmenes automatizados en canales de Telegram.
- **[vmbot](https://github.com/cloudapp3/vmbot)** — Bot de Go contra el spam y la publicidad en grupos de Telegram, sin CAPTCHA de entrada y en un solo binario, basado en tgbot y tgbot/ext.

¿Quieres contribuir? Revisa los issues con la etiqueta [**`good first issue`**](https://github.com/cloudapp3/tgbot/labels/good%20first%20issue) y consulta [`CONTRIBUTING.md`](../../CONTRIBUTING.md).

## Cobertura Oficial

Este SDK se verifica contra la documentación oficial de Telegram Bot API en `https://core.telegram.org/bots/api`.
A fecha de `2026-08-27`, la versión oficial más reciente en esa página es `Bot API 10.3`, publicada el `24 de agosto de 2026`.

[`api/telegram-bot-api.json`](../../api/telegram-bot-api.json) fija de forma legible por máquinas la ruta del snapshot, versión, fechas y hashes SHA-256 comprimido y descomprimido.

```bash
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## Sincronizar definiciones del SDK

```bash
go run ./cmd/apigen
```

Si ya descargaste la página HTML oficial:

```bash
go run ./cmd/apigen -html /tmp/telegram_bot_api.html
```

Archivos principales:

- `sdk_types.go`
- `sdk_methods.go`
- `sdk_unions.go`

## Desarrollo

```bash
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p '*_test.py' -v
./scripts/check_generated.sh
go run ./cmd/apicheck
```

## Licencia

MIT
