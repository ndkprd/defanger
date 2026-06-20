---
title: Architecture
sidebar_position: 5
description: Code structure, component responsibilities, and data flow through defanger.
tags: [architecture, internals, design]
---

# Architecture

Single Go binary. No external dependencies — stdlib only.

## Package layout

```
defanger/
├── main.go                   # Entry point: flag parsing, CLI orchestration
├── go.mod                    # Module: github.com/ndkprd/defanger, Go 1.26
├── Dockerfile                # Multi-stage build → alpine:3.23 runtime
└── internal/
    ├── defang/
    │   ├── defang.go         # Core logic: detect + defang
    │   └── defang_test.go    # Table-driven tests (happy + unhappy paths)
    └── server/
        ├── server.go         # HTTP mux, /api handler, JSON responses
        └── ui.go             # Embedded HTML UI (inline string constant)
```

## Component responsibilities

| File | Responsibility |
|---|---|
| `main.go` | Parse flags, read file input, route to server or CLI path, write output |
| `internal/defang/defang.go` | Detect type (ip/url), apply defang transformation, return `Result` |
| `internal/server/server.go` | HTTP server, `/api` and `/` handlers, JSON encoding |
| `internal/server/ui.go` | Inline HTML/CSS/JS for the web UI |

## Data flow

### CLI mode

```mermaid
flowchart TD
    A[User: defanger flags inputs] --> B{--server?}
    B -- no --> C{Input source}
    C -- positional args --> D[inputs slice]
    C -- --file --> E[readLines: skip blanks + comments]
    E --> D
    D --> F["defang.Defang(input) per entry"]
    F --> G[Result: input, defanged, type]
    G --> H{--format?}
    H -- plain --> I[one defanged string per line]
    H -- json --> J[JSON array of Result objects]
    I --> K{--out?}
    J --> K
    K -- no --> L[stdout]
    K -- yes --> M[file]
```

### Server mode

```mermaid
sequenceDiagram
    participant Client
    participant server.go
    participant defang.go

    Client->>server.go: GET /api?q=10.10.10.10
    server.go->>server.go: r.URL.Query().Get("q")
    server.go->>defang.go: defang.Defang("10.10.10.10")
    defang.go-->>server.go: Result{input, defanged, type}
    server.go-->>Client: 200 {"input":"10.10.10.10","defanged":"10[.]10[.]10[.]10","type":"ip"}

    Client->>server.go: GET /
    server.go-->>Client: 200 text/html (uiHTML constant)

    Client->>server.go: GET /api (no q)
    server.go-->>Client: 400 {"error":"missing q param"}
```

## Defang logic (`internal/defang/defang.go`)

`Defang(input string) (Result, error)` is the single exported function. It:

1. Calls `detect(input)` — returns `"ip"` if input matches `^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`, else `"url"`
2. For `"ip"`: `strings.ReplaceAll(input, ".", "[.]")`
3. For `"url"`:
   - If no `://`: calls `defangBare` — prepends `http://`, parses host, defangs host dots, reassembles without scheme
   - If has `://`: calls `url.Parse`, defangs `u.Scheme` (`http`→`hxxp`, `https`→`hxxps`), defangs `u.Host` dots, returns `u.String()`
4. Returns `Result{Input: original, Defanged: d, Type: t}`

Path, query, and fragment dots are never touched — only `u.Host` is modified.

## HTTP server (`internal/server/server.go`)

Uses Go 1.22+ method+pattern routing (`"GET /api"`, `"GET /{$}"`). The `/{$}` pattern matches only the root path exactly, so `/foo` returns 404.

The web UI (`ui.go`) is an inline `const string` — no file embedding, no external assets, no CDN dependencies.

## Related

- [CLI Reference](./cli.md) — How flags map to the data flow
- [API Reference](./api.md) — HTTP endpoint details
- [Contributing](./contributing.md) — Running tests, adding cases
