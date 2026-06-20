---
title: API Reference
sidebar_position: 4
description: HTTP server endpoints, request/response shapes, and error codes.
tags: [api, http, server, reference]
---

# API Reference

Start the server:

```bash
defanger --server --port 8080
```

## Endpoints

### GET /api

Defang a single IP or URL.

**Query parameter:**

| Param | Required | Description |
|---|---|---|
| `q` | Yes | IP address or URL to defang |

**Success — 200 OK:**

```
GET /api?q=10.10.10.10
```
```json
{
  "input": "10.10.10.10",
  "defanged": "10[.]10[.]10[.]10",
  "type": "ip"
}
```

```
GET /api?q=https%3A%2F%2Fevil.example.com%2Fpath
```
```json
{
  "input": "https://evil.example.com/path",
  "defanged": "hxxps://evil[.]example[.]com/path",
  "type": "url"
}
```

**`type` values:**

| Value | Meaning |
|---|---|
| `ip` | Matched IPv4 pattern `^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$` |
| `url` | Everything else (URLs with scheme, bare domains, edge cases) |

**Error — 400 Bad Request** (missing `q`):

```
GET /api
```
```json
{
  "error": "missing q param"
}
```

**Error — 500 Internal Server Error** (malformed input that fails URL parse):

```json
{
  "error": "defang \"...\": ..."
}
```

All responses have `Content-Type: application/json`.

---

### GET /

Serves the embedded web UI. No parameters.

Returns `text/html; charset=utf-8`. The UI fetches `/api` via JavaScript — no page reload needed.

**Other paths** return HTTP 404. There is no catch-all or redirect.

---

## curl examples

```bash
# Defang an IP
curl "http://localhost:8080/api?q=10.10.10.10"

# Defang a URL (URL-encode the value)
curl "http://localhost:8080/api?q=$(python3 -c 'import urllib.parse; print(urllib.parse.quote("https://evil.example.com/path"))')"

# Or with curl's --data-urlencode workaround
curl -G "http://localhost:8080/api" --data-urlencode "q=https://evil.example.com/path"

# Missing q → 400
curl -i "http://localhost:8080/api"
```

## Related

- [CLI Reference](./cli.md) — Same defanging logic via command line
- [Deployment](./deployment.md) — Running the server in Docker
