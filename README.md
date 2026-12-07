# octen-mcp 🔎

Lean MCP server for the [Octen](https://docs.octen.ai) search API: live web, news, business, places, images and page extraction.

## Tools

| Tool | What it does |
|---|---|
| `search` | Web search with highlights (`premier: true` for deeper retrieval) |
| `broad_search` | One question → many sub-queries, searched in parallel |
| `news_search` | News articles + storylines |
| `business_search` | Company / person cards + sources |
| `place_search` | Places near coordinates or in a city |
| `image_search` | Images by text or reference image URL |
| `extract` | URLs → clean markdown/text |

Responses are the API's `data` payload (plus `warning` if any), with nulls and favicons stripped. Monitors, embeddings, generation and video search are intentionally not exposed.

## Install

```sh
go install github.com/denysvitali/octen-mcp@latest
```

Or via Docker (`linux/amd64`, `linux/arm64`):

```sh
docker run -i --rm -e OCTEN_API_KEY ghcr.io/denysvitali/octen-mcp:edge
```

Claude Code:

```sh
claude mcp add octen -e OCTEN_API_KEY=your-key -- octen-mcp
```

Tags: `edge` (main), `X.Y.Z` / `X.Y` (git tags `vX.Y.Z`), `sha-…`.

## Config

Get a key at [octen.ai/platform](https://octen.ai/platform/api-keys) and set `OCTEN_API_KEY` (or `OCTEN_MCP_API_KEY`, or `api-key` in the config file; there's no flag, so it doesn't leak into `ps`).

Other settings via flags, env (`OCTEN_MCP_*`) or `~/.config/octen-mcp/config.yaml`:

```yaml
base-url: https://api.octen.ai
timeout: 90s
log-level: info
http: ""   # e.g. ":8080" to serve Streamable HTTP instead of stdio
```

In HTTP mode, `/healthz` returns `200 ok` for probes. ⚠️ The server uses *your* key for every caller, so don't expose it publicly.

## Dev

```sh
mise install && mise run test && mise run lint
```
