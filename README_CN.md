# rss-go

[English](./README.md) | [简体中文](./README_CN.md)

`rss-go` 是一个“把任意网站内容转换成 RSS/Atom/JSON Feed”的服务。

你可以通过配置快速生成自己的订阅接口，例如：

- 把没有 RSS 的页面转成可订阅源
- 对源数据做缓存、去重、过滤、HTML 清洗
- 用统一接口输出 `rss` / `atom` / `json`

## 主要功能

- 配置驱动：通过 `config.yaml` 动态声明 feed
- 插件扩展：内置插件 + 本地插件 + 远程 ZIP 插件
- 多格式输出：RSS / Atom / JSON Feed
- 可选缓存：Memory / Redis
- 支持热重载：发送 `SIGHUP` 重新加载配置与插件

## 快速开始

### 1. 环境要求

- （可选）Redis：当你使用 `cache.type=redis`

### 2. 获取可执行文件（推荐）

```bash
# 从 GitHub Release 下载对应平台二进制
# https://github.com/xzzpig/rss-go/releases

chmod +x ./rss-go
```

### 3. 创建配置文件

程序会读取 `config.yaml`（必需），并尝试合并 `config.dev.yaml`（可选，本地覆盖）。

最小可运行示例：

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

### 4. 启动服务

```bash
./rss-go serve
# 或
go run . serve
```

启动后访问：

```text
http://localhost:8080/rss/example
```

## 常用用法

### 指定输出格式

```text
/rss/example?_format=rss
/rss/example?_format=atom
/rss/example?_format=json
```

### 限制条目数量

```text
/rss/example?_count=20
```

### 强制绕过缓存

```text
/rss/example?_force=1
```

也可以通过请求头触发：

```http
Cache-Control: no-cache
```

## 配置与环境变量

配置系统支持环境变量覆盖：

- 前缀：`RSS_`
- 规则：配置键中的 `.` 会转换为 `_`

示例：

- `server.port` → `RSS_SERVER_PORT`
- `http.timeout` → `RSS_HTTP_TIMEOUT`

常见默认值：

- `environment=production`
- `server.port=8080`
- `http.timeout=30s`
- `cache.type=memory`
- `rss.maxcount=30`
- `rss.format=atom`

## 插件说明

### 内置插件

- `builtin.Source`：读取外部 RSS/Atom/JSON
- `builtin.Cache`：缓存 transformer
- `builtin.Distinct`：去重 transformer
- `builtin.Filter`：过滤 transformer
- `builtin.Fetch`：抓取详情 transformer
- `builtin.Html`：HTML 处理 transformer

### 本地插件（扫描模式）

当 `plugin.local.scan=true` 时，程序会扫描 `.rss-plugin.yaml`。

示例：

```yaml
entrypoint: github.com/xzzpig/rss-plugins/v2ex.V2exPlugin
subDir: rss-plugins
parentDir: src/github.com/xzzpig/rss-plugins
```

### 远程 ZIP 插件

在 `plugin.remote.zips` 中配置：

- `url` : zip 地址
- `name`：唯一名称（会保存为 `<name>.zip`）
- `md5`：可选，做完整性校验
- `noProxy`：可选，下载时禁用代理

## CLI 命令

```bash
rss-go serve
rss-go config show
rss-go config valid
rss-go config schema -f json
rss-go config schema -f yaml
```

## Docker 运行

```bash
docker pull ghcr.io/xzzpig/rss-go:main

docker run --rm -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/plugins-local:/app/plugins-local \
  -v $(pwd)/plugins-remote:/app/plugins-remote \
  ghcr.io/xzzpig/rss-go:main
```

容器默认启动命令是：`/app/rss-go serve`。

> 也可以使用 Release 对应的版本标签（如 `ghcr.io/xzzpig/rss-go:vX.Y.Z`）。

## License

MIT（见 `LICENSE`）
