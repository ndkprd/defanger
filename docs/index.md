---
title: defanger
sidebar_label: Overview
sidebar_position: 1
description: IOC defanging utility — converts IPs and URLs into safe-to-share formats per IETF draft-grimminck-safe-ioc-sharing.
tags: [defanger, ioc, security, cli]
---

# defanger

IOC defanging utility. Converts IP addresses and URLs into defanged forms safe for sharing in threat intelligence reports, emails, and tickets without triggering clickable links.

Follows [IETF draft-grimminck-safe-ioc-sharing](https://datatracker.ietf.org/): dots become `[.]`, schemes become `hxxp`/`hxxps`, path dots are preserved.

```
10.10.10.10               → 10[.]10[.]10[.]10
https://evil.com/path → hxxps://evil[.]com/path
```

## Modes

| Mode | How to invoke |
|---|---|
| CLI (one-shot) | `defanger 10.10.10.10` |
| CLI (file batch) | `defanger --file targets.txt` |
| HTTP server | `defanger --server` |

## In This Section

- [Quick Start](./quick-start.md) — Get running in 2 minutes
- [CLI Reference](./cli.md) — All flags, input/output options, examples
- [API Reference](./api.md) — HTTP server endpoints and response shapes
- [Architecture](./architecture.md) — Code structure and data flow
- [Deployment](./deployment.md) — Docker build and run
- [Contributing](./contributing.md) — Dev setup, tests, conventions
