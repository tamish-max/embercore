# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html) once it reaches `1.0.0`. Until then, breaking changes may land in any minor release — pin your versions.

## [Unreleased]

### Added

- **Phase 1 — Core Loop (complete)**
  - **Athena** planner agent — generates structured YAML plans from product briefs with checkpoint ordering, dependency graphs, and agent assignments
  - **Hermes** execution engine — topological step execution with checkpoint gating, pause/resume, and error recovery
  - **Hestia** persistence agent — SQLite (WAL mode) storage for plans, runs, checkpoints, and artifacts; pure-Go driver (no CGo)
  - **Apollo** copy & creative agent — landing pages, email sequences, social posts, ad variants tuned to brand positioning
  - **Hephaestus** builder agent — assembles final deliverables (MDX, HTML) from stage outputs with deterministic fallback templates
  - CLI commands: `embercore plan`, `embercore run`, `embercore resume`, `embercore status`
  - First-class Anthropic + OpenAI provider adapters (BYOK)
  - End-to-end smoke tests with golden fixture plans (`newsletter.yaml`, `launch-campaign.yaml`)
  - MCP server with stdio and streamable HTTP transports; 8 tools exposed (`run_workflow`, `pm_plan`, `run_research`, `run_brand`, `run_ux`, `run_gtm`, `request_approval`, `assemble_plan`)

- **Phase 2 — Marketing Workflows (in progress)**
  - **Web dashboard** (`apps/web`) — Next.js 16 + React 19 + Tailwind CSS 4
    - Dashboard home with stats, active plans, recent activity, and agent status
    - Plan browser with status badges and progress bars
    - Plan detail view with interactive pipeline graph, step inspector, and checkpoint history
    - Agent directory with status indicators
    - Interactive pipeline runner (`/app/plan`) with SSE streaming, checkpoint review, and approve/iterate controls
    - Setup page for BYOK key management (localStorage only)
    - API routes: `/api/run` (SSE), `/api/brief`, `/api/checkpoint`, `/api/artifact`
    - Mobile-responsive sidebar navigation
    - Global error boundary with recovery

- **Documentation**
  - Full architecture guide (`docs/architecture.md`) with data flow diagrams, schema reference, and design decisions
  - Agent reference (`docs/agents.md`) with Go API docs for all five agents
  - Getting started guide (`docs/quickstart.md`) covering CLI, web app, and MCP setup
  - MCP integration guide (`docs/mcp.md`) with client configs for Claude Desktop, Cursor, VS Code, Windsurf
  - Contributing guide (`docs/contributing.md`) with development workflow
  - Glossary (`docs/glossary.md`)
  - 8 Architecture Decision Records (ADRs) in `docs/decisions/`

### Changed

- Rebranded internal references from `helard`/`herald` to Embercore throughout web app
- Updated agent statuses: Apollo and Hephaestus now active (previously "coming soon")
- Renamed web app package from `helard-sketch` to `@embercore/web`

### Fixed

- Next.js build failure caused by `error.tsx` → renamed to `global-error.tsx` with proper `<html>/<body>` wrapper per App Router convention
- Removed unused `StatusBadge` duplicate component in plan detail page
- Added missing `rel="noopener noreferrer"` on external links
- Removed `examples/*` from `pnpm-workspace.yaml` (no `package.json` files in examples)

---

## [0.1.0] — Initial public scaffold

First public, MIT-licensed scaffold of Embercore. Not feature-complete — this release exists so contributors can clone, build, and start sending PRs.

### Added

- Monorepo layout: `apps/`, `packages/`, `docs/`, `assets/`
- `packages/engine` — `herald` execution engine skeleton + initial migrations
- `apps/web` — placeholder web app entry point
- Greek-pantheon agent naming convention (Athena, Apollo, Hestia, Hermes/herald, Hephaestus)
- Top-level docs: `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `ROADMAP.md`, `CHANGELOG.md`
- MIT `LICENSE` (Copyright © 2026 Tamish Mhatre)
- `.gitignore` covering Node, Go, IDE, OS, and secret-prone files (`.env*`, key bundles)
- Issue and pull request templates under `.github/`
- Dependabot configuration for npm, Go modules, and GitHub Actions
- Baseline CI workflow (lint, build, test) + CodeQL + stale bot
- Root `package.json` and `pnpm-workspace.yaml` for workspace tooling
- `.editorconfig`, `.nvmrc`, `.prettierrc`, `.gitattributes` for consistent dev environments
- Example workflows: `launch-announcement`, `weekly-newsletter` with plans + expected outputs
- `CODEOWNERS`, `FUNDING.yml` placeholder
- Embercore logo (`assets/logo.png`)

### Security

- BYOK-by-default: no provider keys are bundled or transmitted to any Embercore-controlled service
- `.gitignore` rules to keep `.env*` and credential files out of commits
- Private vulnerability reporting via GitHub Security Advisories and `security@embercore.dev`

---

[Unreleased]: https://github.com/embercore-labs/embercore/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/embercore-labs/embercore/releases/tag/v0.1.0
