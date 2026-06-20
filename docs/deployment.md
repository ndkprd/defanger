---
title: Deployment
sidebar_position: 6
description: Building and running defanger with Docker in CLI and server modes.
tags: [deployment, docker, container]
---

# Deployment

## Docker

### Build

```bash
docker build -t defanger .
```

Multi-stage build: `golang:1.26-alpine` compiles the binary with `CGO_ENABLED=0 -trimpath -ldflags="-s -w"`. The runtime image is `alpine:3.23` — only the binary is copied over.

### CLI mode (one-shot)

```bash
docker run --rm defanger 10.10.10.10
# 10[.]10[.]10[.]10

docker run --rm defanger https://evil.example.com/path
# hxxps://evil[.]example[.]com/path

docker run --rm defanger --format json 10.10.10.10 evil.example.com
```

### Server mode

```bash
docker run --rm -p 8080:8080 defanger --server
# defanger listening on http://localhost:8080
```

Custom port:

```bash
docker run --rm -p 9000:9000 defanger --server --port 9000
```

### File input via bind mount

```bash
docker run --rm -v "$(pwd)/targets.txt:/targets.txt" defanger --file /targets.txt
```

## Dockerfile reference

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /defanger .

FROM alpine:3.23
COPY --from=builder /defanger /defanger
EXPOSE 8080
ENTRYPOINT ["/defanger"]
```

`EXPOSE 8080` is informational — always pass `-p` when mapping the port.

## Security

The server has **no built-in authentication**. The web UI (`/`) and API (`/api`) are open to anyone who can reach the port. If you expose the server beyond localhost, add auth at the reverse proxy layer:

**nginx basic auth:**

```nginx
location / {
    auth_basic "defanger";
    auth_basic_user_file /etc/nginx/.htpasswd;
    proxy_pass http://defanger:8080;
}
```

**OIDC proxy** (e.g. [oauth2-proxy](https://github.com/oauth2-proxy/oauth2-proxy)):

```yaml
# docker-compose excerpt
services:
  oauth2-proxy:
    image: quay.io/oauth2-proxy/oauth2-proxy
    command:
      - --upstream=http://defanger:8080
      - --provider=oidc
      - --oidc-issuer-url=https://your-idp/.well-known/openid-configuration
      # ... other flags
  defanger:
    image: defanger
    command: ["--server"]
```

## Resource profile

- Binary: ~5 MB (stripped, no debug info)
- Runtime image: ~10 MB total (alpine base + binary)
- Server memory: minimal — single-binary, no connection pooling, no database
- No persistent state — stateless, safe to restart anytime

## Related

- [Quick Start](./quick-start.md) — Local build without Docker
- [API Reference](./api.md) — Endpoints available in server mode
