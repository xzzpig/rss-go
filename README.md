# rss-go

[English](./README.md) | [简体中文](./README_CN.md)

`rss-go` is a service that "converts any website content into RSS/Atom/JSON Feed".

You can quickly generate your own subscription interface through configuration, for example:

- Convert pages without RSS into subscribable feeds
- Cache, deduplicate, filter, and clean HTML for source data
- Output `rss` / `atom` / `json` via a unified interface

## Key Features

- Configuration-driven: Dynamically declare feeds through `config.yaml`
- Plugin extension: Built-in plugins + Local plugins + Remote ZIP plugins
- Multi-format output: RSS / Atom / JSON Feed
- Optional caching: Memory / Redis
- Hot reload support: Send `SIGHUP` to reload configuration and plugins

## Quick Start

### 1. Requirements

- (Optional) Redis: When using `cache.type=redis`

### 2. Get Executable (Recommended)

```bash
# Download the binary for your platform from GitHub Release
# https://github.com/xzzpig/rss-go/releases

chmod +x ./rss-go
```

### 3. Create Configuration File

The program reads `config.yaml` (required) and attempts to merge `config.dev.yaml` (optional, local override).

Minimal runnable example:

```yaml
environment: production
server:
  port: 8080

cache:
  type: memory

rss:
  format: atom
  maxCount: 30
  feeds:
    - plugin: builtin.Source
      feed: rss
      path: /example
      config:
        url: https://github.com/xzzpig/rss-go/commits/main.atom

plugin:
  local:
    storeDir: ./plugins-local
    scan: false
  remote:
    storeDir: ./plugins-remote
```

### 4. Start Service

```bash
./rss-go serve
# or
go run . serve
```

Access after starting:

```text
http://localhost:8080/rss/example
```

## Common Usage

### Specify Output Format

```text
/rss/example?_format=rss
/rss/example?_format=atom
/rss/example?_format=json
```

### Limit Item Count

```text
/rss/example?_count=20
```

### Force Bypass Cache

```text
/rss/example?_force=1
```

Can also be triggered via request header:

```http
Cache-Control: no-cache
```

## Configuration and Environment Variables

The configuration system supports environment variable overrides:

- Prefix: `RSS_`
- Rule: `.` in configuration keys will be converted to `_`

Example:

- `server.port` → `RSS_SERVER_PORT`
- `http.timeout` → `RSS_HTTP_TIMEOUT`

Common default values:

- `environment=production`
- `server.port=8080`
- `http.timeout=30s`
- `cache.type=memory`
- `rss.maxcount=30`
- `rss.format=atom`

## Plugin Description

### Built-in Plugins

- `builtin.Source`: Read external RSS/Atom/JSON
- `builtin.Cache`: Cache transformer
- `builtin.Distinct`: Deduplication transformer
- `builtin.Filter`: Filter transformer
- `builtin.Fetch`: Fetch details transformer
- `builtin.Html`: HTML processing transformer

### Local Plugins (Scan Mode)

When `plugin.local.scan=true`, the program will scan for `.rss-plugin.yaml`.

Example:

```yaml
entrypoint: github.com/xzzpig/rss-plugins/v2ex.V2exPlugin
subDir: rss-plugins
parentDir: src/github.com/xzzpig/rss-plugins
```

### Remote ZIP Plugins

Configure in `plugin.remote.zips`:

- `url`: zip address
- `name`: unique name (will be saved as `<name>.zip`)
- `md5`: optional, for integrity check
- `noProxy`: optional, disable proxy when downloading

## CLI Commands

```bash
rss-go serve
rss-go config show
rss-go config valid
rss-go config schema -f json
rss-go config schema -f yaml
```

## Running with Docker

```bash
docker pull ghcr.io/xzzpig/rss-go:main

docker run --rm -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/plugins-local:/app/plugins-local \
  -v $(pwd)/plugins-remote:/app/plugins-remote \
  ghcr.io/xzzpig/rss-go:main
```

The default container startup command is: `/app/rss-go serve`.

> You can also use version tags corresponding to Releases (e.g., `ghcr.io/xzzpig/rss-go:vX.Y.Z`).

## License

MIT (see `LICENSE`)

