# Contributing to embercore

First — thank you. embercore exists because solo builders deserve marketing tooling that respects them. Every PR, every issue, every typo fix moves that forward.

This guide is meant to make contributing **boring** (in the best way). No surprises, no gotchas, no waiting weeks for a reply.

---

## Before you start

- **Found a bug?** [Open an issue](https://github.com/embercore-labs/embercore/issues/new/choose) using the bug template. Even a one-liner is fine.
- **Have an idea?** [Start a discussion](https://github.com/embercore-labs/embercore/discussions/new?category=ideas) before opening a PR. Saves both of us time if the idea isn't a fit.
- **First time contributing?** Look for the [`good first issue`](https://github.com/embercore-labs/embercore/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) label. These are scoped, documented, and won't require touching the LLM code.
- **Big change?** Open a draft PR early or post in [Discussions › Ideas](https://github.com/embercore-labs/embercore/discussions/categories/ideas) so we can shape it together.

We respond to issues and PRs within **3 working days**. If we don't, ping the issue politely.

---

## Development setup

### Prerequisites

- **Node.js 20+** (use the version in [`.nvmrc`](.nvmrc))
- **pnpm 9+** (`npm install -g pnpm`)
- **Go 1.23+** (only needed if you're touching `packages/engine` or `packages/mcp`)
- An **Anthropic API key** — for any end-to-end testing

### Clone and install

```bash
git clone https://github.com/embercore-labs/embercore.git
cd embercore
pnpm install
```

### Run the web app

```bash
pnpm dev
# → http://localhost:3000
```

### Build & test the engine

```bash
cd packages/engine
make build   # produces ./embercore-engine
make test    # runs go test ./...
make lint    # go vet + gofmt check
```

### Run the full pipeline locally (web app talking to engine)

1. `make build` the engine and put `embercore-engine` somewhere on your PATH.
2. `pnpm dev` the web app.
3. Open <http://localhost:3000>, paste your key, drop a brief, hit run.

---

## Submitting a PR

1. **Fork** the repo and create a branch off `main`. Branch name: `<type>/<short-description>`, e.g. `fix/sse-parser-bug` or `feat/add-newsletter-stage`.
2. **Make the smallest possible change** that solves the problem. If your PR has 600 lines, ask whether it should be three PRs.
3. **Write or update tests** if you're touching code. Engine: `_test.go` next to the file. Web: TODO (we don't have UI tests yet — that's actually a `good first issue`).
4. **Run the linters/formatters** locally:
   ```bash
   pnpm lint               # web
   cd packages/engine && make lint
   ```
5. **Conventional commit** message (see below).
6. **Open the PR** using the template — fill in _What_, _Why_, _How tested_, and the checklist.
7. **Be patient and kind.** Reviews often surface design questions. They are not personal.

### Commit style

We use [Conventional Commits](https://www.conventionalcommits.org/) loosely. Prefixes:

- `feat:` user-visible new functionality
- `fix:` bug fix
- `docs:` README, docs/, comments
- `chore:` tooling, deps, CI, config
- `refactor:` code restructure with no behaviour change
- `test:` adding or fixing tests
- `perf:` measurable performance change

Optional scope: `feat(web): add cancel button on plan page`. PRs are squash-merged, so you don't need to keep your branch's commit history pristine — but the **PR title** becomes the squash commit message, so make that one good.

---

## What we're looking for help with right now

In rough priority order:

1. **Documentation** — quickstarts for less-common MCP clients (Windsurf, Zed, Continue), troubleshooting recipes, screenshots, video walkthroughs.
2. **Web app polish** — accessibility audits, keyboard navigation, dark mode, mobile responsive pass.
3. **Engine resilience** — better retry logic on Anthropic 529s, smarter assemble_plan when context is huge, improved checkpoint UX in stdio mode.
4. **MCP client recipes** — a working Cursor config, a Copilot CLI config, etc.
5. **Prompts** — the marketing prompts in `packages/engine/prompts/` are version one. If you've shipped a successful product, your edits to these prompts will help every future user.
6. **Examples** — more `product_brief.example.md` variants for SaaS, dev tools, consumer apps, marketplaces.
7. **Translations** — once we have a few stable docs, i18n PRs are welcome.

---

## What's out of scope (please don't PR these)

- Agents that **post for the user** (LinkedIn, X, etc.). The "you stay in control" promise is load-bearing.
- A **paid tier**, billing, accounts, analytics. v1 is BYOK forever.
- A **chat-as-front-door** UX. embercore is a workflow tool, not a chatbot.
- **Different LLM providers** before v0.5. Locking on Anthropic for now keeps prompt quality high. Will revisit.

If you disagree with any of these, open a discussion — happy to be wrong.

---

## Code of Conduct

This project follows the [Contributor Covenant 2.1](CODE_OF_CONDUCT.md). By participating, you agree to uphold it. Bad behaviour gets you removed; everyone deserves a civil place to build.

---

## Security

Found a vulnerability? **Do not open a public issue.** See [SECURITY.md](SECURITY.md) for the private disclosure process.

---

## License

By contributing, you agree your contributions will be licensed under the [MIT License](LICENSE) — same as the rest of the project.

---

Thank you. Seriously. ✨
