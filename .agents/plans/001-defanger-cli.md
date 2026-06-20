# Plan: defanger CLI Tool

## Overview
`defanger` is a Go binary that transforms IPs and URLs into their defanged forms, safe to share in security reports. It runs as a one-shot CLI, processes file lists, and optionally starts an HTTP server with a minimal web UI and JSON API — all from a single self-contained binary.

### Flowchart
```mermaid
flowchart TD
    A[User invokes defanger] --> B{"server flag?"}
    B -- yes --> C[Start HTTP server]
    C --> D[Serve web UI at slash]
    C --> E[Serve JSON API at /api]
    B -- no --> F{Input source}
    F -- arg --> G[Single IP or URL from args]
    F -- file flag --> H[Read entries from file line by line]
    G --> I{"Auto-detect: IP or URL?"}
    H --> I
    I -- IP regex match --> J["Defang as IP: 1.1.1.1 to 1[.]1[.]1[.]1"]
    I -- else --> K["Defang as URL: https to hxxps, hostname dots to [.]"]
    J --> L{Output target}
    K --> L
    L -- no out flag --> M[Print to stdout]
    L -- out flag plain --> N[Write plaintext to file]
    L -- out flag json --> O[Write JSON array to file]
```

### Sequence
```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Defanger
    participant FileIO

    User->>CLI: defanger [flags] [input...]
    CLI->>Defanger: detect(input)
    Defanger-->>CLI: type (ip | url)
    CLI->>Defanger: defang(input, type)
    Defanger-->>CLI: defanged string
    CLI->>FileIO: write output (if --out)
    FileIO-->>CLI: done
    CLI-->>User: result

    Note over User,CLI: Server mode
    User->>CLI: defanger --server [--port N]
    CLI->>CLI: http.ListenAndServe
    User->>CLI: GET /api?q=1.1.1.1
    CLI->>Defanger: detect + defang
    Defanger-->>CLI: defanged
    CLI-->>User: {"input":"1.1.1.1","defanged":"1[.]1[.]1[.]1","type":"ip"}
    User->>CLI: GET /
    CLI-->>User: embedded HTML UI
```

## Context
Brand new project. Only `.claude/` exists in the repo root. No existing Go module, no source files. Tech stack confirmed: Go v1.26, stdlib only (no external HTTP framework, no CLI framework beyond stdlib `flag` — ponytail: `flag` pkg covers all needs, cobra is excess for a single-binary tool with two modes).

## Objective
A single `defanger` binary that:
- `defanger 1.1.1.1 https://example.com` → prints defanged output to stdout
- `defanger --file targets.txt` → defangs each line, prints results
- `defanger --file targets.txt --out results.txt --format json` → writes JSON file
- `defanger --server --port 8080` → starts server, `GET /api?q=1.1.1.1` returns `{"input":"...","defanged":"...","type":"ip"}`, `GET /` returns web UI
- All above verified by tests and manual curl/run checks

## References
- `internal/defang/defang.go` — core logic (to be created)
- `internal/defang/defang_test.go` — unit tests (to be created)
- `internal/server/server.go` — HTTP server + API handler (to be created)
- `internal/server/ui.go` — embedded HTML (to be created)
- `main.go` — CLI entry point, flag parsing (to be created)
- `go.mod` — Go 1.26 module (to be created)
- `Dockerfile` — multi-stage, alpine 3.23 runtime (to be created)

## Constraints / Scope

**In scope:**
- Defang IPs (IPv4): `1.1.1.1` → `1[.]1[.]1[.]1`
- Defang URLs: scheme `https` → `hxxps`, `.` in hostname → `[.]` (path dots unchanged)
- CLI: positional args and/or `--file` for input
- Output: stdout (default), `--out <file>` with `--format plain|json`
- Server mode: `--server`, `--port` (default 8080)
- Server API: `GET /api?q=<input>` → JSON response
- Server UI: `GET /` → minimal embedded HTML with input field
- Dockerfile: multi-stage, alpine 3.23 runtime base
- Unit tests for core defang logic

**Out of scope:**
- IPv6 defanging (not requested)
- Bulk file upload via web UI
- Authentication on the server
- HTTPS/TLS for server mode
- Swagger/OpenAPI (server is one endpoint, not a REST API suite)
- Rate limiting

**Non-negotiables:**
- Single self-contained binary (no runtime deps, no external files needed)
- Go v1.26, stdlib only — no external dependencies unless stdlib is genuinely insufficient
- Dockerfile: multi-stage build, alpine 3.23 runtime image

## Tasks

### Task 1: Initialize Go module and project structure
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `go.mod`
- **Objective**: Create `go.mod` for module `github.com/ndkprd/defanger` with Go 1.26, and scaffold directory tree: `internal/defang/`, `internal/server/`.
- **Verification**: `go mod verify` passes; `ls internal/defang internal/server` shows both dirs exist.

### Task 2: Implement core defang logic
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `internal/defang/defang.go`
- **Objective**: Implement `Detect(input string) string` (returns `"ip"` or `"url"`) and `Defang(input string) (DefangedResult, error)` where `DefangedResult` holds `Input`, `Defanged`, and `Type` fields. IP detection: match `^(\d{1,3}\.){3}\d{1,3}$`. IP defang: replace all `.` with `[.]`. URL defang: replace scheme (`http`→`hxxp`, `https`→`hxxps`), then replace `.` with `[.]` in the hostname only (parse host from URL, defang it, reassemble — path dots unchanged). Per IETF draft-grimminck-safe-ioc-sharing: `://` is NOT replaced.
- **Verification**: `go test ./internal/defang/` passes with table-driven tests covering: plain IPv4 (`1.1.1.1`→`1[.]1[.]1[.]1`), URL with https (`https://evil.example.com/path`→`hxxps://evil[.]example[.]com/path`), URL with http, URL with subdomain dots, URL with path dots (path preserved), bare domain (`example.com`→`example[.]com`).

### Task 3: Implement CLI flag parsing and entry point
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `main.go`
- **Objective**: Parse flags using stdlib `flag`: `--file`, `--out`, `--format` (default `plain`), `--server`, `--port` (default `8080`). Remaining positional args are direct inputs. Validate: if neither args nor `--file` given and not `--server`, print usage and exit 1. Route to server mode or CLI mode accordingly.
- **Verification**: `go build -o defanger .` succeeds; `./defanger` (no args) prints usage and exits 1; `./defanger 1.1.1.1` prints `1[.]1[.]1[.]1`.

### Task 4: Implement file input and output formatting
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `main.go`
- **Objective**: Read `--file` input as newline-delimited entries (skip blank lines and `#` comments). Collect all results (from args + file). If `--out` given, write to file; else print to stdout. For `--format plain`: one defanged value per line. For `--format json`: write a JSON array of objects `[{"input":"...","defanged":"...","type":"..."}]`.
- **Verification**: Create `test_input.txt` with 3 entries (1 IP, 2 URLs); `./defanger --file test_input.txt` prints 3 defanged lines; `./defanger --file test_input.txt --format json --out out.json` writes valid JSON array parseable by `jq`.

### Task 5: Implement HTTP server and JSON API
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `internal/server/server.go`
- **Objective**: Implement `Start(port int)` that registers two handlers: `GET /api` reads `q` query param, defangs it, and returns `{"input":"...","defanged":"...","type":"..."}` with `Content-Type: application/json`. Missing or empty `q` returns 400 with `{"error":"missing q param"}`. `GET /` serves embedded HTML UI.
- **Verification**: `./defanger --server --port 8080 &`; `curl -s "http://localhost:8080/api?q=1.1.1.1"` returns valid JSON with `"type":"ip"`; `curl -s "http://localhost:8080/api"` returns 400; `curl -s http://localhost:8080/` returns HTML containing an `<input>` element.

### Task 6: Implement embedded web UI
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `internal/server/ui.go`
- **Objective**: Embed a single-file HTML page using Go `embed` (or inline string). UI: text input field for IP/URL, submit button, result area that shows defanged output. JS fetches `GET /api?q=<value>` on submit and renders the `defanged` field. No external CDN deps — pure vanilla JS + inline CSS.
- **Verification**: Open `http://localhost:8080/` in browser; type `1.1.1.1`, click submit; result area shows `1[.]1[.]1[.]1` without page reload.

### Task 7: Write Dockerfile
- **Status**: done
- **Date**: 2026-06-20
- **Related file**: `Dockerfile`
- **Objective**: Multi-stage build: `FROM golang:1.26-alpine AS builder` compiles binary with `CGO_ENABLED=0`; `FROM alpine:3.23` as runtime, copies binary, exposes 8080, sets entrypoint to `/defanger`.
- **Verification**: `docker build -t defanger .` succeeds; `docker run --rm defanger 1.1.1.1` prints `1[.]1[.]1[.]1`; `docker run --rm -p 8080:8080 defanger --server` starts and `curl http://localhost:8080/api?q=8.8.8.8` returns JSON.

### Task 8: Write comprehensive test suite
- **Status**: done
- **Date**: 2026-06-20
- **Related files**: `internal/defang/defang_test.go`, `internal/server/server_test.go`, `main_test.go`
- **Objective**: Cover happy paths, edge cases, and unhappy paths across all three layers: core defang logic, HTTP server/routing, and CLI helpers.
- **Verification**: `go test ./...` passes — 87 tests across 3 packages.

## FAQ

**Q: Bare domain with no scheme — what is the expected output?**
The IP regex `^(\d{1,3}\.){3}\d{1,3}$` is anchored and won't match `example.com`, so it falls into the URL defang path. But there is no scheme to replace (`http`→`hxxp`). Should `example.com` produce `example(.)com` (just dot-replace), or should it be treated as an error/unknown type, or should a third type (`"domain"`) be returned?

**A:** Bare domains fall into URL path — dot-replace only, type returns `"url"`. No error, no third type. `example.com` → `example[.]com`.

---

**Q: Already-defanged input — should it be re-defanged or passed through?**
If the user passes `hxxps[://]example[.]com` (already defanged in a different style), the scheme won't match `https` so only dot-replacement would trigger. Is this expected behavior (best-effort), or should the tool detect and reject/warn on already-defanged input?

**A:** Best-effort, no detection. Tool is one-directional — garbage in, defanged garbage out. Don't add detection logic.

---

**Q: URLs with ports — is the port colon replaced?**
For `https://example.com:8080/path`, the plan says `://` → `(:)//`, but doesn't address the `:8080` port separator. Should the output be `hxxps(:)//example(.)com:8080/path` (port colon left alone) or `hxxps(:)//example(.)com(:)8080/path` (all colons replaced)?

**A (updated):** `://` is NOT replaced at all — IETF standard only replaces scheme and hostname dots. Port colon also untouched. Output: `hxxps://example[.]com:8080/path`.

---

**Q: Paths with dots — is dot-replacement in paths intended?**
The scope says `.` in domain/path → `(.)`. This means `/api/v1.0` becomes `/api/v1(.)0`. Is this intentional, or should dot-replacement apply only to the hostname portion and not to path segments?

**A (updated):** Replace dots in hostname ONLY, not path. Per IETF draft-grimminck-safe-ioc-sharing: "Replace every period in domain names and IP addresses." Path dots (`/api/v1.0`) are preserved. `https://evil.example.com/api/v1.0` → `hxxps://evil[.]example[.]com/api/v1.0`.

---

**Q: IPv4 with port — how should `192.168.1.1:8080` be handled?**
The anchored IP regex won't match it (due to `:8080`), so it falls through to URL defang. Should the tool treat it as `type:"ip"` (stripping or ignoring the port for detection purposes), or is falling through to URL defang acceptable behavior?

**A:** Falls through to URL defang. Acceptable behavior. Don't add port-stripping logic for IP detection — out of scope.

---

**Q: CIDR notation — how should `10.0.0.0/24` be handled?**
The anchored IP regex won't match (due to `/24`). Should CIDR be detected and defanged as IP type (replacing only the dots in the address), or is it out of scope and falls through to URL-style defang?

**A:** Out of scope. Falls through to URL defang. `10.0.0.0/24` → `10[.]0[.]0[.]0/24` is fine.

---

**Q: `--format json` with stdout (no `--out`) — is JSON output to stdout supported?**
Task 4 says "If `--out` given, write to file; else print to stdout" and "For `--format json`: write a JSON array". Is `./defanger --format json 1.1.1.1` (no `--out`) valid and should it print JSON to stdout, or is `--format` only meaningful when `--out` is also given?

**A:** Yes, `--format json` to stdout is valid. `./defanger --format json 1.1.1.1` prints JSON array to stdout. `--format` controls shape of output regardless of destination.

---

**Q: Combining `--file` and positional args — what is the ordering?**
Task 4 confirms both are collected together. Should positional args be processed first (appearing first in output), then file entries? Or file entries first? This matters for deterministic output in tests.

**A:** Args first, then file entries. Positional args appear first in output.

---

**Q: Unmatched routes in server mode — what is the behavior for paths other than `/` and `/api`?**
Should the server return 404 for `/foo`, silently redirect to `/`, or use a catch-all that also serves the UI?

**A:** Return 404. Standard HTTP behavior. No catch-all, no redirect.

---

**Q: `go:embed` vs inline string — where does the HTML file live?**
Task 6 says "using Go `embed` (or inline string)" but the References section lists `internal/server/ui.go` and no `.html` file. If `//go:embed` is used, an `internal/server/ui.html` (or similar) file must exist at build time. Should the HTML be a separate embedded file (requiring an unlisted file to be created), or stored as a raw string literal inside `ui.go`?

**A:** Inline raw string literal inside `ui.go`. No separate `.html` file — simpler, fewer files, ponytail-approved.

---

**Q: `golang:1.26-alpine` Docker image — does this tag exist?**
Go 1.26 may not have an official Docker Hub image at the time of implementation. Should the Dockerfile use `golang:1.26-alpine` speculatively (and fail if the tag doesn't exist yet), or fall back to `golang:1.25-alpine` as the builder stage if 1.26 is unavailable?

**A:** Check Docker Hub at implementation time. Use `golang:1.26-alpine` if tag exists; fall back to `golang:1.25-alpine` if not. Update `go.mod` Go version to match whichever is used.
