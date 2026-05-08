# Architecture

> **Coming soon.** A detailed architecture doc will ship with Phase 1.

For a high-level overview, see the [README](../README.md#how-it-works).

## High-Level Flow

```
User Goal ──▶ Athena (plan) ──▶ Checkpointed Steps ──▶ Hermes/herald (execute)
                                        │
                                   Hestia (persist)
```

## Packages

| Package           | Language             | Purpose                                 |
| ----------------- | -------------------- | --------------------------------------- |
| `packages/engine` | Go                   | Core execution engine (`herald` binary) |
| `apps/web`        | TypeScript / Next.js | Plan viewer & checkpoint diff UI        |

See [ROADMAP.md](../ROADMAP.md) for the full phase plan.
