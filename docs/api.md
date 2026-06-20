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

Defang one or more IPs or URLs.

**Query parameter:**

| Param | Required | Description |
|---|---|---|
| `q` | Yes (repeat for batch) | IP address or URL to defang; repeat the param for multiple entries |

**Single input — 200 OK** (returns object):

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

**Batch input — 200 OK** (returns array):

```
GET /api?q=10.10.10.10&q=https%3A%2F%2Fevil.example.com%2Fpath&q=example.com
```
```json
[
  {
    "input": "10.10.10.10",
    "defanged": "10[.]10[.]10[.]10",
    "type": "ip"
  },
  {
    "input": "https://evil.example.com/path",
    "defanged": "hxxps://evil[.]example[.]com/path",
    "type": "url"
  },
  {
    "input": "example.com",
    "defanged": "example[.]com",
    "type": "url"
  }
]
```

Empty `q` values are silently ignored. On batch error, the first failing entry aborts with 400 and returns a single error object (no partial results).

**`type` values:**

| Value | Meaning |
|---|---|
| `ip` | Matched IPv4 pattern `^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$` |
| `url` | Everything else (URLs with scheme, bare domains, edge cases) |

**Error — 400 Bad Request** (missing `q` or invalid input):

```
GET /api
```
```json
{
  "error": "missing q param"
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
# Single IP
curl "http://localhost:8080/api?q=10.10.10.10"

# Single URL (URL-encode the value)
curl -G "http://localhost:8080/api" --data-urlencode "q=https://evil.example.com/path"

# Batch — repeat q
curl -G "http://localhost:8080/api" \
  --data-urlencode "q=10.10.10.10" \
  --data-urlencode "q=https://evil.example.com/path" \
  --data-urlencode "q=example.com"

# Missing q → 400
curl -i "http://localhost:8080/api"
```

## Related

- [CLI Reference](./cli.md) — Same defanging logic via command line
- [Deployment](./deployment.md) — Running the server in Docker
