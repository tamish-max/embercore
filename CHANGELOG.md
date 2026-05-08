# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html) once it reaches `1.0.0`. Until then, breaking changes may land in any minor release — pin your versions.

## [Unreleased]

_Nothing yet._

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
