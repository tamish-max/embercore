# Roadmap

A living document. No dates — we ship when it's good. Order is roughly priority, not strict sequence. Track real-time progress in [GitHub Projects](https://github.com/orgs/embercore-labs/projects) and [Issues](https://github.com/embercore-labs/embercore/issues).

> **Legend:** ✅ shipped · 🚧 in progress · 🧭 next up · 💭 exploring · ❄️ deferred

---

## Phase 0 — Foundations ✅

- ✅ Monorepo scaffold (`apps/`, `packages/`, `docs/`)
- ✅ Engine rebrand (`herald`)
- ✅ MIT license + OSS docs (README, CONTRIBUTING, CoC, SECURITY)
- ✅ BYOK + local-first architecture
- ✅ `.editorconfig`, `.nvmrc`, root `package.json`, `pnpm-workspace.yaml`
- ✅ Issue + PR templates, Dependabot, basic CI

## Phase 1 — Core Loop ✅

The end-to-end **plan → checkpoint → execute** loop with one provider, one workflow.

- ✅ **Athena** (planner) — turns a goal into a checkpointed plan
- ✅ **Hermes / herald** (engine) — executes plan steps, manages checkpoint state
- ✅ **Hestia** (memory) — local SQLite store for checkpoints, runs, artifacts
- ✅ First-class OpenAI + Anthropic adapters (BYOK)
- ✅ CLI: `embercore plan`, `embercore run`, `embercore resume`
- ✅ Web app: plan viewer + checkpoint diff
- ✅ End-to-end smoke tests + golden fixtures

## Phase 2 — Marketing Workflows 🧭

The reason the project exists: kill the marketing-tab tax.

- ✅ **Apollo** (copy + creative) — landing pages, email sequences, ad variants
- ✅ **Hephaestus** (builder) — assembles deliverables (MDX, HTML, Figma JSON)
- ✅ Web dashboard with full pipeline runner, agent directory, plan browser
- 💭 Workflow templates: launch announcement, weekly newsletter, paid-ad batch
- 💭 Asset import (brand kit, past campaigns) → reusable context bundles
- 💭 Human-in-the-loop review queue with one-click revisions

## Phase 3 — MCP & Integrations 💭

Make Embercore a first-class citizen in agent ecosystems.

- 💭 **MCP server** exposing tools: `plan.create`, `checkpoint.list`, `run.resume`, `artifact.read`
- 💭 Reference MCP clients: Claude Desktop, Cursor, Continue
- 💭 Webhooks + outbound events (`checkpoint.completed`, `run.failed`)
- 💭 Plugin API for custom agents and tools
- 💭 Local provider adapters: Ollama, llama.cpp, LM Studio

## Phase 4 — Collaboration 💭

Single-player → small-team without losing local-first.

- 💭 Shared checkpoint bundles (export / import a run)
- 💭 Optional self-hosted sync server (BYO Postgres + S3)
- 💭 Per-workspace policy: model allowlist, max spend, redaction rules
- 💭 Audit log of agent actions

## Phase 5 — Hardening & 1.0 ❄️

- ❄️ Stable plugin + MCP API contract
- ❄️ Comprehensive provider matrix (cost, latency, quality benchmarks)
- ❄️ Security audit + fuzz testing of plan executor
- ❄️ Versioned migrations for the local store
- ❄️ Tagged `v1.0.0` release with semver commitment

---

## Won't Build (for now)

To stay focused, these are explicitly **out of scope** until 1.0:

- Hosted multi-tenant SaaS (self-host only)
- Built-in analytics / telemetry beacons
- Vendor-locked model routing or a proprietary "Embercore model"
- Visual no-code workflow builder
- Mobile apps

If you need any of these, fork freely — that's what MIT is for.

---

## How to Influence the Roadmap

1. **👍 reactions** on existing issues — we sort by reaction count.
2. **Open a discussion** in [GitHub Discussions](https://github.com/embercore-labs/embercore/discussions) before filing big proposals.
3. **Send a PR** — the fastest way to move something from 💭 to 🚧.

See [CONTRIBUTING.md](CONTRIBUTING.md) for the contribution flow.
