---
title: Quick Start
sidebar_position: 2
description: Get defanger running in under 2 minutes.
tags: [quickstart, install]
---

# Quick Start

## Prerequisites

- Go 1.26+ (for building from source)
- Or Docker (for container usage)

## Build from source

```bash
git clone https://github.com/ndkprd/defanger
cd defanger
go build -o defanger .
```

## Run it

**Defang a single IP:**
```bash
./defanger 10.10.10.10
# 10[.]10[.]10[.]10
```

**Defang a URL:**
```bash
./defanger https://evil.example.com/path
# hxxps://evil[.]example[.]com/path
```

**Defang multiple inputs at once:**
```bash
./defanger 10.10.10.10 https://evil.example.com
# 10[.]10[.]10[.]10
# hxxps://evil[.]example[.]com
```

**Start the web UI + API server:**
```bash
./defanger --server
# defanger listening on http://localhost:8080
```

Open `http://localhost:8080` in a browser. Paste an IP or URL, click **Defang**.

## Docker (no Go required)

```bash
docker build -t defanger .
docker run --rm defanger 10.10.10.10
# 10[.]10[.]10[.]10
```

## Related

- [CLI Reference](./cli.md) — All flags and output formats
- [Deployment](./deployment.md) — Docker in server mode, port mapping
