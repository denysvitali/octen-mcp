# octen-mcp

Go MCP server (official `modelcontextprotocol/go-sdk`) wrapping the Octen search API. Sibling of `x-mcp`; keep the two structurally aligned.

- Toolchain via `mise` (`mise.toml`); tasks: `build`, `test`, `lint`, `fmt`.
- `cmd/` cobra+viper CLI (env prefix `OCTEN_MCP_`; API key also read from `OCTEN_API_KEY`, never a flag). Logs go to stderr — stdout is the stdio transport.
- `internal/octen/` HTTP client (POST JSON, `x-api-key`, envelope `code` 0 = ok) and response shaping.
- `internal/tools/` MCP tools. Inputs are flat and minimal; handlers map them to the API's nested bodies. Keep descriptions short.
- API docs: `https://docs.octen.ai/llms.txt` (append `.md` to any page). Monitors (stateful, billed), embeddings, generation, video (invite-only), pulse/design/answer are intentionally not exposed.
- Commit and push to `main` often. CI (`.github/workflows/ci.yml`) lints, tests, then publishes a multi-arch image to `ghcr.io/denysvitali/octen-mcp` (`edge` on main, semver on `v*` tags).
