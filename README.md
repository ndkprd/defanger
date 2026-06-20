# defanger

IOC defanging utility. Converts IP addresses and URLs into safe-to-share formats for threat intelligence reports, emails, and tickets — per [IETF draft-grimminck-safe-ioc-sharing](https://datatracker.ietf.org/doc/draft-grimminck-safe-ioc-sharing/).

```
10.10.10.10                          →  10[.]10[.]10[.]10
https://evil.example.com/api/v1  →  hxxps://evil[.]example[.]com/api/v1
example.com                      →  example[.]com
```

## Install

**From source** (requires Go 1.26+):

```bash
go install gitlab.com/endekasoft/defanger@latest
```

**Build locally:**

```bash
git clone https://gitlab.com/endekasoft/defanger
cd defanger
go build -o defanger .
```

**Docker:**

```bash
docker build -t defanger .
```

## Usage

### CLI

```bash
# Single input
defanger 10.10.10.10
# 10[.]10[.]10[.]10

# Multiple inputs
defanger 10.10.10.10 https://evil.example.com/path

# From file (blank lines and # comments skipped)
defanger -f targets.txt

# From stdin (piped)
echo "10.10.10.10" | defanger
cat targets.txt | defanger

# stdin via explicit flag
defanger -f -

# JSON output
defanger --format json 10.10.10.10 https://evil.example.com

# Write to file
defanger -f targets.txt --format json -o results.json
```

### Server mode

```bash
defanger --server --port 8080
```

Opens a web UI at `http://localhost:8080` and a JSON API at `/api`.

> **No authentication is implemented.** If you expose the server publicly, add auth at the reverse proxy layer — nginx basic auth or an OIDC proxy (e.g. [oauth2-proxy](https://github.com/oauth2-proxy/oauth2-proxy)) are straightforward options.

```bash
# Single → returns object
curl "http://localhost:8080/api?q=10.10.10.10"
# {"input":"10.10.10.10","defanged":"10[.]10[.]10[.]10","type":"ip"}

curl -G "http://localhost:8080/api" --data-urlencode "q=https://evil.example.com/path"
# {"input":"https://evil.example.com/path","defanged":"hxxps://evil[.]example[.]com/path","type":"url"}

# Batch (repeat q) → returns array
curl -G "http://localhost:8080/api" \
  --data-urlencode "q=10.10.10.10" \
  --data-urlencode "q=https://evil.example.com/path"
# [{"input":"10.10.10.10",...},{"input":"https://evil.example.com/path",...}]
```

### Docker

```bash
# CLI
docker run --rm defanger 10.10.10.10

# Server
docker run --rm -p 8080:8080 defanger --server

# File input
docker run --rm -v "$(pwd)/targets.txt:/targets.txt" defanger --file /targets.txt
```

## Flags

| Flag | Shorthand | Default | Description |
|---|---|---|---|
| `--file <path>` | `-f` | | Input file, one entry per line; `-f -` reads stdin |
| `--out <path>` | `-o` | stdout | Output file |
| `--format <fmt>` | | `plain` | `plain` or `json` |
| `--server` | `-S` | | Start HTTP server |
| `--port <n>` | `-p` | `8080` | Server port |

## Defanging rules

| Input | Output |
|---|---|
| IPv4 (`10.10.10.10`) | All dots → `[.]` |
| URL with scheme | `http`→`hxxp`, `https`→`hxxps`; hostname dots → `[.]` |
| Bare domain | Hostname dots → `[.]` |

Path, query string, and fragment dots are always preserved. `://` is never replaced.

## JSON response shape

```json
{
  "input": "https://evil.example.com",
  "defanged": "hxxps://evil[.]example[.]com",
  "type": "url"
}
```

`type` is `"ip"` for matched IPv4, `"url"` for everything else.

## Docs

Full documentation in [`docs/`](./docs/).

## License

[MIT](./LICENSE)
