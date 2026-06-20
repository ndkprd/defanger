---
title: Contributing
sidebar_position: 7
description: Dev setup, running tests, and conventions for contributing to defanger.
tags: [contributing, testing, development]
---

# Contributing

## Dev setup

Requires Go 1.26+. No external dependencies.

```bash
git clone https://github.com/ndkprd/defanger
cd defanger
go build -o defanger .
```

Verify:

```bash
./defanger 10.10.10.10
# 10[.]10[.]10[.]10
```

## Running tests

```bash
go test ./...
```

Tests live in `internal/defang/defang_test.go`. Three suites:

| Suite | What it covers |
|---|---|
| `TestDefang_Happy` | Standard well-formed inputs: IPv4 variants, HTTPS/HTTP URLs, bare domains |
| `TestDefang_Unhappy` | Edge cases: out-of-range octets, CIDR, IP+port, uppercase schemes, unknown schemes, degenerate strings |
| `TestDefang_InputPreserved` | `Result.Input` always equals original unmodified input |

## Adding test cases

Tests are table-driven. Add a struct entry to the relevant suite in `defang_test.go`:

```go
{"bare domain with query", "example.com/search?q=1.2.3", "url", "example[.]com/search?q=1.2.3"},
```

Fields: `name`, `input`, `wantType` (`"ip"` or `"url"`), `want` (expected defanged string).

## Code conventions

- Stdlib only — no external dependencies.
- `internal/defang` is the only place defanging logic lives. `main.go` and `server.go` call `defang.Defang`, never reimplement it.
- Server uses Go 1.22+ method+pattern routing. New routes follow the same `"METHOD /path"` pattern in `server.go`.
- HTML/CSS/JS stays as an inline string in `ui.go` — no separate `.html` file, no `//go:embed`.
- No IPv6 defanging, no authentication, no TLS, no rate limiting — out of scope per design.

## Project conventions

- Go 1.26, stdlib only
- `go vet ./...` should pass before any PR
- Follow existing table-driven test structure
- Match the existing code style — no new abstractions unless the problem genuinely requires them

## Related

- [Architecture](./architecture.md) — Where each piece of logic lives
- [CLI Reference](./cli.md) — Behavior to verify when changing core logic
