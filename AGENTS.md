# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Commands

```bash
# build
go build -o defanger .

# run all tests
go test ./...

# run tests for a single package
go test ./internal/defang/
go test ./internal/server/

# run a single test by name
go test ./internal/defang/ -run TestDefang_Happy
go test -run TestReadLines_FileNotFound .

# run server
./defanger --server --port 8080

# CLI one-shot
./defanger 1.1.1.1 https://evil.example.com
./defanger --file targets.txt --format json --out out.json
```

No external dependencies — stdlib only. No `go mod tidy` needed unless new imports are added.

## Architecture

```
main.go                     CLI entry point; flag parsing, file I/O, output formatting
internal/defang/defang.go   Core defang logic (the only stateful-free logic)
internal/server/server.go   HTTP mux, /api handler, /ui handler
internal/server/ui.go       Web UI as a raw string literal (uiHTML const)
```

**Data flow:**
1. `main` collects inputs (positional args and/or `--file`)
2. Each input passes through `defang.Defang(input)` → `Result{Input, Defanged, Type}`
3. Results rendered as plain (one defanged value per line) or JSON array

**Server mode** (`--server`) bypasses all CLI logic; `server.Start(port)` owns the process from that point. Same `defang.Defang` function is called per request.

## Defanging Rules

Per IETF `draft-grimminck-safe-ioc-sharing`:
- IPv4 (exact pattern `^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`): replace all `.` → `[.]`
- URLs with scheme: replace `http`→`hxxp` / `https`→`hxxps`; replace `.` in **hostname only** via `net/url` parse+reassemble; `://` is NOT replaced
- Bare inputs (no `://`): prepend fake `http://`, parse host, defang host dots only, reassemble without scheme
- Path, query, and fragment dots are **always preserved**
- Unknown schemes (ftp, sftp, hxxps…) pass through unchanged; only host dots are replaced

## Key Behaviors to Preserve

- `://` is never replaced — this is intentional and spec-compliant
- `url.Parse` normalises scheme to lowercase (HTTPS → https → hxxps)
- `u.Host` includes the port (`example.com:8080`); port colon is never touched
- Go 1.22+ ServeMux method patterns: `"GET /api"` and `"GET /{$}"` — unknown paths get 404, wrong methods get 405 automatically

## CI

`.gitlab-ci.yml` includes a shared Go/Docker pipeline from `endekasoft/ci` and runs `go test ./...` in `.pre` stage using `golang:1.26-alpine`.
