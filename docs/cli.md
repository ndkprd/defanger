---
title: CLI Reference
sidebar_position: 3
description: All flags, input modes, and output formats for the defanger CLI.
tags: [cli, flags, reference]
---

# CLI Reference

## Synopsis

```
defanger [flags] [input...]
```

Positional args and `--file` can be combined. Args are processed first, then file entries.

## Flags

| Flag | Shorthand | Default | Description |
|---|---|---|---|
| `--file <path>` | `-f` | _(none)_ | Input file — one entry per line; blank lines and `#` comments skipped; use `-` for stdin |
| `--out <path>` | `-o` | stdout | Write output to file instead of stdout |
| `--format <fmt>` | | `plain` | Output format: `plain` or `json` |
| `--server` | `-S` | false | Start HTTP server with web UI and API |
| `--port <n>` | `-p` | `8080` | Port for server mode |

## Input

Input can come from positional args, `--file`, stdin, or any combination. At least one is required (unless `--server`). Positional args are processed first, then file entries, then stdin.

**Positional args:**
```bash
defanger 10.10.10.10 https://evil.example.com
```

**File input** (`targets.txt`):
```
# Malware C2 servers
10.10.10.10
https://evil.example.com/payload
example.com
```
```bash
defanger -f targets.txt
```

**Stdin (piped automatically):**
```bash
echo "10.10.10.10" | defanger
cat targets.txt | defanger
cat targets.txt | defanger --format json
```

**Stdin via explicit flag** (useful in scripts where `-` is conventional):
```bash
defanger -f -
```

**Combined** (args processed first, then file, then stdin):
```bash
defanger 10.10.10.10 -f targets.txt
```

## Output formats

### plain (default)

One defanged value per line:

```bash
defanger 10.10.10.10 https://evil.example.com
```
```
10[.]10[.]10[.]10
hxxps://evil[.]example[.]com
```

### json

Array of objects with `input`, `defanged`, and `type` fields:

```bash
defanger --format json 10.10.10.10 https://evil.example.com
```
```json
[
  {
    "input": "10.10.10.10",
    "defanged": "10[.]10[.]10[.]10",
    "type": "ip"
  },
  {
    "input": "https://evil.example.com",
    "defanged": "hxxps://evil[.]example[.]com",
    "type": "url"
  }
]
```

### Writing to a file

```bash
defanger -f targets.txt --format json -o results.json
```

`--format` applies regardless of whether output goes to stdout or `--out`.

## Defanging rules

| Input type | Detection | Transformation |
|---|---|---|
| IPv4 | Matches `^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$` | All dots → `[.]` |
| URL with scheme | Contains `://` | Scheme: `http`→`hxxp`, `https`→`hxxps`; hostname dots → `[.]`; path preserved |
| Bare domain/IP | Everything else | Hostname dots → `[.]`; path preserved |

**What is preserved:**
- Path dots (`/api/v1.0` stays `/api/v1.0`)
- Query string dots (`?v=1.2.3` stays `?v=1.2.3`)
- Fragment dots (`#section.1` stays `#section.1`)
- `://` separator (not replaced)
- Port numbers (`:8080` untouched)
- Unknown schemes (`ftp://`, `sftp://`) pass through with only hostname dots replaced

**Edge cases:**
- IPv4 with port (`10.10.10.10:8080`) → treated as URL type
- CIDR (`10.0.0.0/24`) → treated as URL type, dots in address still replaced
- Already-defanged input → processed as-is (best-effort, no detection)
- Uppercase scheme (`HTTPS://`) → normalized to lowercase by Go's `url.Parse`, then defanged

## Examples

```bash
# Single IP
defanger 10.10.10.10
# → 10[.]10[.]10[.]10

# HTTPS URL with subdomains and path
defanger https://sub.evil.example.com/api/v1.0
# → hxxps://sub[.]evil[.]example[.]com/api/v1.0

# Bare domain
defanger example.com
# → example[.]com

# URL with port
defanger https://example.com:8080/path
# → hxxps://example[.]com:8080/path

# FTP (unknown scheme — hostname still defanged)
defanger ftp://files.example.com/pub
# → ftp://files[.]example[.]com/pub

# JSON output to stdout
defanger --format json 10.10.10.10 evil.example.com

# Stdin pipe
cat targets.txt | defanger

# Stdin to JSON file
cat targets.txt | defanger --format json -o results.json
```

## Related

- [API Reference](./api.md) — HTTP server for the same operations
- [Architecture](./architecture.md) — How detect and defang work internally
