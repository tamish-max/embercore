# Security Policy

We take security seriously. Embercore is local-first and BYOK by design — your keys, prompts, and outputs stay on your machine — but bugs happen. If you find one, please tell us privately first.

## Supported Versions

Embercore is pre-1.0 and moves fast. Only the latest `main` and the most recent tagged release receive security fixes.

| Version       | Supported          |
| ------------- | ------------------ |
| `main`        | ✅                 |
| latest tag    | ✅                 |
| older tags    | ❌                 |

## Reporting a Vulnerability

**Please do not open a public GitHub issue for security problems.**

Report privately via either of these channels:

1. **Preferred — GitHub private advisory:** [Open a draft advisory](https://github.com/embercore-labs/embercore/security/advisories/new). This keeps the report private until a fix ships.
2. **Email:** `security@embercore.dev` — PGP optional, plain text fine.

Please include:

- A clear description of the issue and impact
- Steps to reproduce (PoC, repo, or minimal code sample)
- Affected version / commit SHA
- Your assessment of severity (low / medium / high / critical)
- Whether you'd like public credit when the fix ships

### What to expect

| Stage                  | Target                                                |
| ---------------------- | ----------------------------------------------------- |
| Acknowledgement        | Within **72 hours**                                   |
| Triage + severity call | Within **7 days**                                     |
| Fix or mitigation plan | Within **30 days** for high/critical; best-effort otherwise |
| Public disclosure      | Coordinated with you, after a fix is available        |

We follow [coordinated disclosure](https://en.wikipedia.org/wiki/Coordinated_vulnerability_disclosure). We will credit reporters in the advisory and `CHANGELOG.md` unless you prefer to remain anonymous.

## Scope

In scope:

- The `embercore` monorepo (`apps/*`, `packages/*`, `docs/*`)
- Official release artifacts published by `embercore-labs`
- Default configuration, example workflows, and MCP server endpoints

Out of scope:

- Third-party LLM providers (OpenAI, Anthropic, etc.) — report directly to them
- Vulnerabilities in user-supplied prompts, plugins, or forks
- Issues requiring physical access to the user's machine
- Social engineering of maintainers or contributors
- Rate limiting on public docs / marketing pages

## Hardening Reminders for Self-Hosters

- Never commit `.env`, API keys, or provider tokens. `.gitignore` covers the common cases — double-check before pushing.
- Run the engine and MCP server behind a trusted network boundary; they assume a single-user trust model.
- Pin dependency versions (`pnpm-lock.yaml`, `go.sum`) and review Dependabot PRs before merging.
- Rotate any key that has ever touched a shared logfile, terminal recording, or screen share.

## Safe Harbor

We will not pursue legal action against researchers who:

- Make a good-faith effort to follow this policy
- Avoid privacy violations, data destruction, and service disruption
- Do not exploit the issue beyond what is necessary to demonstrate it
- Give us reasonable time to fix before public disclosure

Thank you for helping keep Embercore and its users safe. 🔥
