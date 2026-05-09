---
title: Troubleshooting
nav_order: 4.5
description: 'Fix common Embercore setup, MCP, SQLite, build, and runtime issues.'
---

# Troubleshooting

If Embercore fails to install, start, or finish a workflow, use this page as a quick triage guide before opening an issue.

---

## Quick environment checklist

Confirm the versions Embercore expects:

| Tool | Expected version | Source of truth |
| --- | --- | --- |
| Node.js | `20.x` | `.nvmrc`, root `package.json` |
| pnpm | `9.x` (`pnpm@9.12.3` recommended) | root `package.json` |
| Go | `1.25+` | `packages/engine/go.mod` |

Helpful checks:

```bash
node -v
pnpm -v
go version
```

If those versions do not line up, fix them first. Many install and build failures are version mismatches.

---

## API key errors

Embercore is **BYOK**: you provide your own model credentials locally.

### Required environment variables

| Use case | Required variables | Optional variables |
| --- | --- | --- |
| Anthropic (default) | `ANTHROPIC_API_KEY` | `EMBERCORE_MODEL`, `HERALD_ANTHROPIC_BASE_URL` |
| OpenAI / compatible | `EMBERCORE_PROVIDER=openai`, `OPENAI_API_KEY` | `OPENAI_BASE_URL`, `EMBERCORE_MODEL` |

### Common failures

#### `ANTHROPIC_API_KEY is not set`

- Set the key in your shell, `.env`, or MCP client config.
- If you are launching Embercore from an MCP client, put the key in the client's `env` block. Your shell profile is often **not** inherited.
- The engine only auto-loads `.env` from the directory it starts in. If your `.env` file lives in `packages/engine`, but your client starts the binary elsewhere, the file will not be picked up.

#### `OPENAI_API_KEY is required when EMBERCORE_PROVIDER=openai`

- Set both `EMBERCORE_PROVIDER=openai` and `OPENAI_API_KEY`.
- If you use an OpenAI-compatible proxy, also set `OPENAI_BASE_URL`.
- Double-check that the client config uses the exact variable names above.

#### 401 / invalid key / authentication failed

- Regenerate the provider key and paste it again.
- Remove extra quotes or trailing spaces.
- Verify the key belongs to the provider you selected.
- Test the binary in the same environment your client uses.

Example MCP `env` block:

```json
{
  "mcpServers": {
    "embercore": {
      "command": "embercore-engine",
      "env": {
        "ANTHROPIC_API_KEY": "sk-ant-...",
        "EMBERCORE_PROVIDER": "anthropic"
      }
    }
  }
}
```

---

## Installation issues

### pnpm version mismatch

The workspace expects **pnpm 9** and currently pins `pnpm@9.12.3` in `package.json`.

```bash
corepack enable
corepack prepare pnpm@9.12.3 --activate
pnpm -v
```

If you see lockfile or workspace errors, upgrade/downgrade pnpm before retrying `pnpm install`.

### Wrong Go version

`packages/engine/go.mod` currently requires **Go 1.25.5**. If older docs mention 1.23+, treat `go.mod` as authoritative.

```bash
go version
```

Upgrade Go, then rerun:

```bash
cd packages/engine
go mod download
go build ./...
```

### Wrong Node.js version

The web app expects **Node 20+**, and `.nvmrc` pins `20`.

```bash
nvm use
node -v
```

If `nvm` is unavailable, install Node 20 manually and reopen your shell.

### Missing build tools

- If `pnpm`, `node`, or `go` are not found, fix your `PATH`.
- On Windows, `make` may not exist. Use the Go command directly from `packages/engine`:

```powershell
go build -o embercore-engine.exe .
```

- `modernc.org/sqlite` is a pure-Go dependency, so you should not need a separate SQLite C toolchain.

---

## MCP configuration issues

See the full [MCP Integration Guide](mcp.md) for complete examples. For most clients, the same rules apply.

### Minimal checks

1. The `command` path points to the real binary.
2. The JSON config is valid.
3. Required API keys are present in `env`.
4. You restarted the client after editing the config.

### Claude Desktop / Cursor / VS Code not connecting

Common causes:

- The binary is not on `PATH`.
- The config file points to the wrong path.
- The config uses invalid JSON.
- The engine exits immediately because the API key is missing.

If needed, use an absolute path to the binary instead of just `embercore-engine`.

### Server not starting

Run the binary manually first:

```bash
cd packages/engine
go build -o embercore-engine .
./embercore-engine
```

If that fails, fix the startup error before debugging the client.

### HTTP / remote MCP connection errors

If you run HTTP mode:

```bash
embercore-engine -http -addr :8080
```

Then verify the server is reachable:

```bash
curl http://localhost:8080/mcp
```

If you get connection refused:

- Confirm the process is still running.
- Check the port and firewall rules.
- Try `-addr 0.0.0.0:8080` when exposing the server to another machine.

### Checkpoints auto-approving unexpectedly

That is expected in non-interactive stdin or HTTP mode. If you want manual checkpoint review, run Embercore through an interactive stdio-capable client.

---

## SQLite and database issues

Embercore uses SQLite locally.

- The CLI defaults to `~/.embercore/data.db`.
- You can override the CLI path with `--db <path>`.
- Workflow outputs and checkpoint artifacts are written to `./output/` in the current working directory.

### Permission errors

If you see permission denied errors:

- Make sure your home directory and current project directory are writable.
- Avoid running from a read-only folder.
- If you override `--db`, choose a path your user can write to.

### Path issues

If Embercore cannot find `product_brief.md` or prior stage artifacts:

- Run commands from the intended project directory.
- Confirm `product_brief.md` is in that directory.
- Confirm prior outputs exist in `./output/`.

### `database is locked`

Usually this means multiple processes are using the same SQLite file.

- Stop other Embercore runs that point at the same DB.
- Close DB viewers or editors that may keep the file open.
- Retry after the other process exits.
- If needed, use a separate DB path with `--db` for isolated runs.

### Stale session or lock issues

Embercore tracks workflow progress in `./output/.session.meta.json` and uses lock files in `./output/`.

If a crash leaves the workflow stuck:

1. Make sure no Embercore process is still running.
2. Inspect `./output/` for stale `.lock` files.
3. Retry the workflow.
4. If the session metadata is corrupted, delete `./output/.session.meta.json` and start the workflow again.

---

## Build failures

### TypeScript / web build errors

From the repo root:

```bash
pnpm install
pnpm lint
pnpm build
```

If TypeScript or Next.js fails:

- Recheck Node and pnpm versions.
- Make sure you ran `pnpm install` from the repo root, not only inside `apps/web`.
- If dependencies are inconsistent, remove `node_modules` and reinstall.

### Go build errors

From `packages/engine`:

```bash
go mod download
go test ./...
go build ./...
```

If Go compilation fails:

- Recheck your Go version.
- Run `go env GOMOD` and confirm you are inside `packages/engine`.
- If module downloads are corrupted, try `go clean -modcache` and rerun `go mod download`.

### Dependency conflicts

Mixed tool versions are the usual cause.

- Use Node 20.
- Use pnpm 9.
- Use Go 1.25+.
- Reinstall dependencies after switching versions.

---

## Runtime errors

### Agent timeouts

Long model calls use a timeout controlled by `HERALD_TIMEOUT_SECONDS`.

If long stages fail with timeout errors:

- Increase `HERALD_TIMEOUT_SECONDS`.
- Retry on a faster or less congested provider.
- Check whether a custom provider base URL is slow or unstable.

### Provider rate limiting

The Anthropic client retries rate-limit style failures automatically, but repeated `429`, `529`, or `rate limit` errors usually mean you need to wait and retry.

Try the following:

- Pause and rerun later.
- Reduce concurrent use of the same provider account.
- Switch to a model or provider with more available capacity.

### Checkpoint failures

Useful checkpoint-related variables:

| Variable | Purpose |
| --- | --- |
| `CHECKPOINT_TIMEOUT_MINUTES` | Auto-approve if no human input arrives in time |
| `MAX_ITERATIONS_PER_STAGE` | Caps how many iterate loops a stage can run |

If the workflow behaves unexpectedly:

- If checkpoints never wait, your client is non-interactive.
- If checkpoints time out, increase `CHECKPOINT_TIMEOUT_MINUTES`.
- If a stage keeps re-running, lower or inspect `MAX_ITERATIONS_PER_STAGE` and review the notes you are sending back.

---

## Still stuck?

When opening an issue, include:

- Your OS
- `node -v`, `pnpm -v`, and `go version`
- Whether you are using CLI, stdio MCP, or HTTP MCP
- The exact error message
- Whether the failure happens in startup, build, or runtime

That makes troubleshooting much faster.
