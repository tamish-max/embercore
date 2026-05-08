---
title: 'ADR-006: MCP as Integration Protocol'
parent: Architecture Decisions
---

# ADR-006: MCP as Integration Protocol

**Status:** Accepted  
**Date:** 2026-05-09

## Context

Embercore's engine needs to be invocable by external AI assistants, IDEs, and automation tools. We considered three integration approaches:

1. **REST API** — Standard HTTP endpoints. Well-understood, but requires a running server, port management, and HTTP client boilerplate.
2. **gRPC** — High-performance binary protocol. Excellent for service-to-service, but heavy tooling (protobuf codegen), poor browser support, and unfamiliar to most AI tool ecosystems.
3. **MCP (Model Context Protocol)** — Emerging standard for AI tool integration. Stdio-based transport, JSON-RPC messaging, tool-oriented interface. Designed specifically for LLM ↔ tool communication.

## Decision

We use **MCP (Model Context Protocol)** as the primary integration protocol, implemented via **`github.com/mark3labs/mcp-go` v0.51.0**.

### Transport: stdio (default) + HTTP (optional)

The engine binary supports two modes (`main.go`):

```go
// Default: stdio MCP server (for AI assistant integration)
// With -http flag: HTTP server on -addr (default :8080)
```

- **stdio** is the default — the engine reads JSON-RPC from stdin and writes to stdout. This is the universal MCP transport that works with Claude Desktop, VS Code extensions, and any MCP-aware client.
- **HTTP** mode (`-http -addr :8080`) is available for the web dashboard and direct API consumers.

### Tool-based interface

The engine registers 8 MCP tools in `buildServer()`:

| Tool               | Purpose                               | Handler                     |
| ------------------ | ------------------------------------- | --------------------------- |
| `run_workflow`     | Execute a full plan-first workflow    | `tools/run_workflow.go`     |
| `pm_plan`          | Generate a marketing plan via Athena  | `tools/pm_plan.go`          |
| `run_research`     | Execute a research task               | `tools/run_research.go`     |
| `run_brand`        | Execute brand/positioning work        | `tools/run_brand.go`        |
| `run_ux`           | Execute UX-related tasks              | `tools/run_ux.go`           |
| `run_gtm`          | Execute go-to-market tasks            | `tools/run_gtm.go`          |
| `request_approval` | Checkpoint approval gate              | `tools/request_approval.go` |
| `assemble_plan`    | Assemble outputs into final artifacts | `tools/assemble_plan.go`    |

Each tool is a self-contained handler that receives structured input, invokes the appropriate agent(s), and returns structured output — all over JSON-RPC.

### Protocol conventions

- **stdout is reserved** for MCP protocol messages. All logging goes to stderr (`internal/logger/` uses `slog` with stderr output).
- **Approval flow** uses `request_approval` as a tool call — the AI assistant can present the checkpoint to the user and relay the decision back.

## Consequences

**Benefits:**

- **Universal compatibility** — Any MCP-aware AI assistant (Claude, Cursor, Windsurf, custom agents) can invoke Embercore tools without custom integration code
- **Zero configuration** — stdio transport requires no port binding, service discovery, or network setup
- **Single binary** — The MCP server is the engine binary itself, no sidecar needed
- **Composable** — External AI systems can chain Embercore tools with other MCP tools naturally
- **Progressive enhancement** — HTTP mode adds web dashboard support without changing the tool interface

**Trade-offs:**

- MCP is an emerging protocol — ecosystem is growing but not yet ubiquitous
- stdio transport is inherently single-client (one process ↔ one engine)
- Debugging stdio is harder than inspecting HTTP requests (mitigated by stderr logging)
- Tool interface is less discoverable than a REST API with OpenAPI docs

**Related decisions:**

- [ADR-001](./adr-001-go-nextjs-monorepo.md) — The static Go binary is the MCP server
- [ADR-005](./adr-005-plan-first-checkpointed-workflow.md) — `request_approval` tool implements the checkpoint pattern over MCP
