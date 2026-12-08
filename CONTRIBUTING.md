# Contributing

## First-time contributors

Looking for a well-scoped task to start with? Check open issues labeled [`good first issue`](https://github.com/cloudapp3/tgbot/labels/good%20first%20issue). Each ticket lists exact target files, standard-library constraints, and acceptance checks.

## Development setup

tgbot supports Go 1.22 and newer. The full verification path also requires Bash, Python 3, `gzip`, and `diff`. Clone the repository and run:

```bash
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p '*_test.py' -v
./scripts/check_generated.sh
go run ./cmd/apicheck
```

Changes should remain formatted with `gofmt` and must not add third-party runtime dependencies without prior discussion.

## Generated SDK files

Do not manually edit `sdk_types.go`, `sdk_methods.go`, or `sdk_unions.go`. Update the generator under `cmd/apigen` and regenerate the SDK instead:

```bash
go run ./cmd/apigen
```

The checked-in Telegram Bot API snapshot makes normal generation deterministic. The scheduled drift workflow separately compares the repository with the live official documentation.

## Pull requests

Keep changes focused and include tests that demonstrate the behavior being changed. Public API changes should document compatibility impact, and changes to polling, dispatch, uploads, or webhooks should include race and cancellation coverage.

After intentionally changing an exported API, review the baseline diff before running `go run ./cmd/apicheck -update`. Additive changes require the same review as removals or signature changes.

Releases use the manual `release` workflow. It verifies the selected commit before creating the requested semantic-version tag and requires matching notes under `docs/releases/`.

Never commit real bot tokens, webhook secrets, `.env` contents, private keys, or captured production updates.
