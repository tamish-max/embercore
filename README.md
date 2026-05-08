<div align="center">
  <img alt="embercore logo" src="./assets/logo.png" width="200" />
</div>

<h1 align="center">embercore</h1>

<p align="center">
  <strong>Most AI marketing tools write content. embercore writes your <em>plan</em> — then stops and asks what you think before going further.</strong>
</p>

<p align="center">
  An open-source MCP server that turns a one-page product brief into a complete marketing plan, with mandatory human checkpoints so you stay in control.<br/>
  Five agents, named after Greek gods, each with one job. You approve every stage. Nothing ships without your say.
</p>

<p align="center">
  <a href="https://github.com/embercore-labs/embercore/stargazers"><img src="https://img.shields.io/github/stars/embercore-labs/embercore?style=flat&color=FFD700" alt="GitHub Stars" /></a>
  <a href="https://github.com/embercore-labs/embercore/blob/main/LICENSE"><img src="https://img.shields.io/github/license/embercore-labs/embercore?style=flat&color=green" alt="MIT License" /></a>
  <a href="https://github.com/embercore-labs/embercore/blob/main/CONTRIBUTING.md"><img src="https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=flat" alt="PRs Welcome" /></a>
  <a href="https://github.com/embercore-labs/embercore/discussions"><img src="https://img.shields.io/github/discussions/embercore-labs/embercore?style=flat&color=blue" alt="Discussions" /></a>
  <a href="https://github.com/embercore-labs/embercore/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22"><img src="https://img.shields.io/github/issues/embercore-labs/embercore/good%20first%20issue?color=7057ff" alt="Good First Issues" /></a>
  <a href="https://modelcontextprotocol.io"><img src="https://img.shields.io/badge/MCP-compatible-orange.svg?style=flat" alt="MCP Compatible" /></a>
</p>

<p align="center">
  <a href="#-why-embercore">Why</a> ·
  <a href="#-quick-start">Quick Start</a> ·
  <a href="#-how-it-works">How It Works</a> ·
  <a href="#-the-agents-five-greek-gods-one-job-each">Agents</a> ·
  <a href="#-self-host">Self-Host</a> ·
  <a href="docs/architecture.md">Architecture</a> ·
  <a href="CONTRIBUTING.md">Contributing</a> ·
  <a href="https://github.com/embercore-labs/embercore/discussions">Discuss</a>
</p>

<!-- Demo GIF will be added once Phase 1 ships -->

---

## 🤔 Why embercore

You shipped a product. You have no idea how to market it. Every AI tool either:

- Asks you to describe your audience and then spits out 50 LinkedIn posts (not what you need)
- Demands a $99/mo subscription to an opaque SaaS with your data inside it
- Assumes you already know what an "ICP" or "positioning statement" is

embercore does something different. It **makes the plan before it makes the content**, and it **asks you what you think** before moving on.

- **📋 Plan-first, not draft-first.** Five sequential stages: Research → Brand → UX → GTM → Assemble. Each produces structured artifacts on disk, not a wall of copy.
- **🛑 Human checkpoints (H1–H4).** The pipeline pauses between every stage. You read the summary, then approve, edit, or redirect. Nothing continues without your say.
- **🔑 Bring Your Own Key.** Paste your Anthropic API key. embercore never sees it — it stays in your environment. Zero telemetry.
- **🔓 Fully open source (MIT).** Read every prompt. Fork it. Run it forever. No paid tier, no enterprise edition, no upsell.
- **🏠 Local-first.** Runs in Claude Desktop, Cursor, Copilot CLI, Windsurf — any MCP client. Your data never leaves your machine.
- **🚫 No jargon.** Every decision is explained in plain language. If a marketing term comes up, it gets defined.

---

## ⚡ Quick Start

Two ways to use embercore. Pick one. Both are 3 minutes.

### Option A — Web app (you have a browser, you want a UI)

```bash
git clone https://github.com/embercore-labs/embercore.git
cd embercore
pnpm install
pnpm dev
```

Open <http://localhost:3000>, paste your Anthropic key on the setup screen, drop in your product brief, watch the agents work.

### Option B — MCP server (you have Claude Desktop, Cursor, or Copilot CLI)

```bash
# 1. Build the engine (Go 1.23+ required)
cd packages/engine
make build

# 2. Move it onto your PATH
mv embercore-engine /usr/local/bin/        # macOS / Linux
# Windows: Move-Item embercore-engine.exe "$env:USERPROFILE\bin\"

# 3. Add to your MCP client config (Claude Desktop example)
#    ~/Library/Application Support/Claude/claude_desktop_config.json
```

```jsonc
{
  "mcpServers": {
    "embercore": {
      "command": "embercore-engine",
      "env": { "ANTHROPIC_API_KEY": "sk-ant-..." },
    },
  },
}
```

Restart your client, drop a `product_brief.md` in your working directory, ask the assistant to "run the embercore workflow." See [docs/quickstart.md](docs/quickstart.md) for Cursor and Copilot CLI configs.

---

## 🔄 How It Works

```
  product_brief.md  (your 1-page input)
         │
         ▼
  ┌────────────────────────────────────────────────┐
  │  Athena      → 01_research.md         ──[H1]   │
  │  Apollo      → 02_brand_messaging.md  ──[H2]   │
  │  Hestia      → 03_ux.md               ──[H3]   │
  │  Hermes      → 04_go_to_market.md     ──[H4]   │
  │  Hephaestus  → final_product_plan.md           │
  └────────────────────────────────────────────────┘
         │
         ▼
  output/  (every artifact, plain Markdown, on your disk)
```

Each `[H#]` is a checkpoint. The pipeline blocks until you approve, edit, or send it back to iterate. The final plan is assembled only after all four are green.

State lives at `.embercore-state/` so a crashed run resumes from the last completed stage.

---

## 🏛 The Agents (five Greek gods, one job each)

| Agent                     | Greek archetype                       | Stage                                             | Output                  |
| ------------------------- | ------------------------------------- | ------------------------------------------------- | ----------------------- |
| **Athena**                | goddess of wisdom & strategic warfare | Research, ICP, competitive landscape              | `01_research.md`        |
| **Apollo**                | god of light, music, prophecy         | Brand voice, positioning, messaging pillars       | `02_brand_messaging.md` |
| **Hestia**                | goddess of hearth & home              | Onboarding flow, screens, UX wireframes           | `03_ux.md`              |
| **Hermes** _(aka herald)_ | messenger of the gods                 | Go-to-market: social, B2B outreach, channels      | `04_go_to_market.md`    |
| **Hephaestus**            | divine smith, master craftsman        | Assembly of the final plan from all prior outputs | `final_product_plan.md` |

Why named agents? Because "Stage 3" is forgettable and "Hestia just finished your onboarding flow" is not. The mapping is documented in [docs/agents.md](docs/agents.md), the prompts in [`packages/engine/prompts/`](packages/engine/prompts/), and the implementation in [`packages/engine/tools/`](packages/engine/tools/).

---

## 🔑 BYOK + Privacy

- Your Anthropic key is set in your shell environment (or your MCP client config). It never touches an embercore server because **there is no embercore server** — there's just code running on your machine.
- The web app stores nothing server-side. Briefs and plans live in browser `localStorage` (and on disk under `output/`).
- Zero telemetry. Zero analytics. We can't see you using embercore — and that's the point.
- Engine logs are local-only and elide secrets by default. See [`packages/engine/internal/logger`](packages/engine/internal/logger).

---

## 🏠 Self-Host

Everything is self-host by default — there is no hosted version to switch _from_. That said:

- **Web app:** Deploy `apps/web` to Vercel, Netlify, Cloudflare Pages, or any Node host. Point users at it. They paste their own key.
- **MCP engine:** Ship the `embercore-engine` binary alongside any MCP client. No daemon, no server.
- **Air-gapped?** Set `ANTHROPIC_BASE_URL` to point at an internal proxy. The engine doesn't care.

See [docs/architecture.md](docs/architecture.md) for the full picture.

---

## 🤝 Contributing

We mean it when we say PRs welcome. The repo is fresh, the surface is small, and there is a list of [good first issues](https://github.com/embercore-labs/embercore/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) that don't require touching the LLM code.

Before you open a PR, please skim:

- [CONTRIBUTING.md](CONTRIBUTING.md) — dev setup, PR flow, commit style
- [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) — Contributor Covenant 2.1
- [SECURITY.md](SECURITY.md) — how to report vulnerabilities privately

Talk to us in [Discussions](https://github.com/embercore-labs/embercore/discussions) — that's where roadmap conversations and design questions live.

---

## 🗺 Roadmap

The short version (full detail in [ROADMAP.md](ROADMAP.md)):

- **S0 — OSS launch** _(now)_ Repo public, scaffolding complete, web + engine working
- **S1 — Web MVP polish** Landing page, hosted demo, better error handling
- **S2 — Drafts module** Per-artifact generators (X thread, Reddit post, cold email, demo script)
- **S3 — Distribution** MCP marketplace listings, awesome-list PRs, video walkthroughs

**Phase 2 is gated.** Hosted/Stripe/teams only happens if Phase 1 gets traction. The default forever-future for embercore is "OSS, BYOK, runs on your machine."

---

## 📄 License

MIT — see [LICENSE](LICENSE). Use it for anything. Sell things you build with it. Just don't sue us.

---

## 🙏 Acknowledgements

- Built on the [Model Context Protocol](https://modelcontextprotocol.io) by Anthropic.
- Engine uses [`mark3labs/mcp-go`](https://github.com/mark3labs/mcp-go) and the official [`anthropics/anthropic-sdk-go`](https://github.com/anthropics/anthropic-sdk-go).
- Web app is [Next.js](https://nextjs.org) + [Tailwind CSS v4](https://tailwindcss.com).
- Inspiration on what a great OSS launch looks like: Cal.com, Supabase, PostHog, Plausible, Documenso, Inbox Zero, Trigger.dev.
- Names: the Hellenes, ~3000 years ago.

<div align="center">
  <sub>Built by <a href="https://github.com/tamish-max">Tamish Mhatre</a> and <a href="https://github.com/embercore-labs/embercore/graphs/contributors">contributors</a>. Star the repo if it saved you an afternoon of marketing-tab hell.</sub>
</div>
