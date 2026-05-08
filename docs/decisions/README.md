---
title: Architecture Decisions
nav_order: 8
description: 'Architecture Decision Records documenting key design choices in Embercore.'
---

# Architecture Decision Records

This directory contains Architecture Decision Records (ADRs) for the Embercore project. ADRs document significant technical and design decisions along with their context and consequences.

## Index

| ADR                                                      | Title                                   | Status   |
| -------------------------------------------------------- | --------------------------------------- | -------- |
| [ADR-001](./adr-001-go-nextjs-monorepo.md)               | Go + Next.js monorepo                   | Accepted |
| [ADR-002](./adr-002-pure-go-sqlite.md)                   | Pure Go SQLite via modernc.org          | Accepted |
| [ADR-003](./adr-003-byok-provider-pattern.md)            | BYOK provider pattern                   | Accepted |
| [ADR-004](./adr-004-greek-god-agent-naming.md)           | Greek god agent naming                  | Accepted |
| [ADR-005](./adr-005-plan-first-checkpointed-workflow.md) | Plan-first, human-checkpointed workflow | Accepted |
| [ADR-006](./adr-006-mcp-integration-protocol.md)         | MCP as integration protocol             | Accepted |
| [ADR-007](./adr-007-shared-plan-package.md)              | Shared plan package vs per-agent types  | Accepted |
| [ADR-008](./adr-008-functional-options-pattern.md)       | Functional options pattern for agents   | Accepted |

## Format

Each ADR follows a consistent format:

- **Status** — `Proposed`, `Accepted`, `Deprecated`, or `Superseded`
- **Date** — When the decision was made
- **Context** — Why the decision was needed
- **Decision** — What was decided
- **Consequences** — Trade-offs and implications

## Further Reading

- [Glossary](../glossary.md) — Embercore-specific terminology
- [Development Guide](../DEVELOPMENT.md) — Developer onboarding and contribution guide
- [Architecture Overview](../architecture.md) — System architecture diagram
