# apigen

`apigen` syncs this SDK with the official Telegram Bot API documentation page.

## Usage

From repository root:

```bash
go run ./cmd/apigen
```

If you already downloaded the official HTML page, use it directly:

```bash
go run ./cmd/apigen -html /tmp/telegram_bot_api.html
```

To also emit the language-neutral intermediate representation consumed by
sibling emitters such as
[cloudapp3/tgbot-rs](https://github.com/cloudapp3/tgbot-rs):

```bash
go run ./cmd/apigen -html <docs.html> -ir /tmp/telegram-bot-api-ir.json
```

The IR (`"ir_version": 1`) deterministically serializes every parsed type,
method, parameter, return expression, and detected union root. Names are kept
in documentation style (`type_expr: "Integer or String"`), so each emitter owns
its own naming/type mapping.

Key files:

- `sdk_types.go`
- `sdk_methods.go`
- `sdk_unions.go`

The bundled source snapshot is described by the machine-readable
`api/telegram-bot-api.json` manifest. Validate the snapshot identity and the
generated SDK with:

```bash
./scripts/check_generated.sh
```

Public Go API changes are checked separately. After intentionally changing the
exported API, review the diff and refresh its baseline with:

```bash
go run ./cmd/apicheck -update
go run ./cmd/apicheck
```
