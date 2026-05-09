---
title: Home
nav_order: 0
description: 'Embercore — open-source AI marketing agent toolkit. Five agents. Human checkpoints. Nothing ships without your say.'
---

<p align="center">
  <img alt="Embercore logo" src="{{ site.baseurl }}/assets/logo.png" width="180" />
</p>

<h2 align="center">embercore</h2>

<p align="center"><strong>Most AI marketing tools write content.<br/>Embercore writes your <em>plan</em> — then stops and asks what you think.</strong></p>

---

## What is Embercore?

An open-source MCP server that turns a one-page product brief into a complete marketing plan. Five agents — named after Greek gods — with human checkpoints at every stage. Nothing ships without your say.

### ✨ Key Features

|     | Feature                | Description                                           |
| --- | ---------------------- | ----------------------------------------------------- |
| 📋  | **Plan-first**         | Research → Brand → UX → GTM → Assemble                |
| 🛑  | **Human checkpoints**  | Pipeline pauses between every stage for your approval |
| 🔑  | **Bring Your Own Key** | Your Anthropic key stays in your environment          |
| 🔓  | **Open source (MIT)**  | Read every prompt. Fork it. Run it forever            |
| 🏠  | **Local-first**        | Runs in Claude Desktop, Cursor, Copilot CLI, Windsurf |

---

## ⚡ Quick Start

```bash
git clone https://github.com/embercore-labs/embercore.git
cd embercore
pnpm install
pnpm dev
```

Open [localhost:3000](http://localhost:3000), paste your Anthropic key, drop in your product brief, and watch the agents work.

👉 **[Full Quick Start Guide](quickstart.md)**

---

## 📚 Documentation

| Guide                                | Description                                |
| ------------------------------------ | ------------------------------------------ |
| [Quick Start](quickstart.md)         | Installation and first run                 |
| [Agents](agents.md)                  | The five Greek-god agents and what they do |
| [Architecture](architecture.md)      | System design and component overview       |
| [MCP Integration](mcp.md)            | Using Embercore as an MCP server           |
| [Troubleshooting](troubleshooting.md) | Common setup, build, MCP, and runtime fixes |
| [Contributing](contributing.md)      | How to contribute to the project           |
| [Development](DEVELOPMENT.md)        | Development setup and workflow             |
| [Glossary](glossary.md)              | Embercore-specific terminology             |
| [Architecture Decisions](decisions/) | ADRs documenting key design choices        |

---

## 🏛 The Agents

| Agent             | Domain              | Output                  |
| ----------------- | ------------------- | ----------------------- |
| 🦉 **Athena**     | Research & Strategy | `01_research.md`        |
| 🎵 **Apollo**     | Brand & Messaging   | `02_brand_messaging.md` |
| 🏠 **Hestia**     | UX & Onboarding     | `03_ux.md`              |
| ⚡ **Hermes**     | Go-to-Market        | `04_go_to_market.md`    |
| 🔨 **Hephaestus** | Final Assembly      | `final_product_plan.md` |

---

<p align="center">
  <a href="https://github.com/embercore-labs/embercore">GitHub</a> · 
  <a href="https://github.com/embercore-labs/embercore/discussions">Discussions</a> · 
  <a href="https://github.com/embercore-labs/embercore/issues">Issues</a>
</p>
