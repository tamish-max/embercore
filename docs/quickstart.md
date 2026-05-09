---
title: Quick Start
nav_order: 1
description: 'Choose the fastest Embercore quickstart for dashboard users, MCP users, or contributors.'
---

# Quick Start

Pick the path that matches how you want to use Embercore.

| Path                                                                          | Best for                              | Time to first value |
| ----------------------------------------------------------------------------- | ------------------------------------- | ------------------- |
| [Path 1 — Use the Web Dashboard](#path-1--use-the-web-dashboard-fastest)      | Product builders who want the UI      | ~5 minutes          |
| [Path 2 — Use as MCP Server](#path-2--use-as-mcp-server-for-ai-power-users)   | Claude / Cursor / Copilot power users | ~5–10 minutes       |
| [Path 3 — Contribute to Embercore](#path-3--contribute-to-embercore-for-devs) | OSS contributors                      | ~10–15 minutes      |

---

## Path 1 — Use the Web Dashboard (fastest)

**Prerequisites**

- [Node.js](https://nodejs.org/) 20+
- [pnpm](https://pnpm.io/) 9+
- Anthropic API key

**Clone, install, set env, run**

```powershell
git clone https://github.com/embercore-labs/embercore.git
cd embercore
pnpm install
$env:ANTHROPIC_API_KEY = "sk-ant-..."
pnpm dev
```

**First value**

1. Open [http://localhost:3000/setup](http://localhost:3000/setup)
2. Paste your API key
3. Open [http://localhost:3000/app/plan](http://localhost:3000/app/plan)
4. Paste a 5–10 line product brief
5. Click **Run plan →**

Example brief:

```md
# Product Brief

We launched an AI note-taking app for small product teams.
It turns customer calls into searchable summaries and action items.
Our target buyer is a PM at a 10–100 person SaaS company.
We compete with manual note-taking and generic meeting bots.
We want a clearer ICP, messaging, and launch plan for the next 90 days.
```

---

## Path 2 — Use as MCP Server (for AI power users)

**Prerequisites**

- [Go](https://go.dev/dl/) 1.23+
- Anthropic API key
- An MCP client such as Claude Desktop, Cursor, or VS Code

**Build the engine**

```powershell
git clone https://github.com/embercore-labs/embercore.git
cd embercore
cd packages\engine
go mod download
make build
$env:ANTHROPIC_API_KEY = "sk-ant-..."
```

**MCP config example**

```json
{
  "mcpServers": {
    "embercore": {
      "command": "C:\\path\\to\\embercore\\packages\\engine\\embercore-engine.exe",
      "env": {
        "ANTHROPIC_API_KEY": "sk-ant-..."
      }
    }
  }
}
```

**First invocation**

1. Add the config to Claude Desktop / Cursor / VS Code
2. Restart the MCP client
3. Ask your assistant:

```text
Use Embercore to run the full marketing workflow for ./product_brief.md.
```

For more client-specific configs and tool details, see [MCP Integration](mcp.md).

---

## Path 3 — Contribute to Embercore (for devs)

**Prerequisites**

- [Go](https://go.dev/dl/) 1.23+
- [Node.js](https://nodejs.org/) 20+
- [pnpm](https://pnpm.io/) 9+
- Anthropic API key
- Git + GitHub CLI (recommended)

**Fork, clone, install, test**

```powershell
gh repo fork embercore-labs/embercore --clone=false
git clone https://github.com/<your-user>/embercore.git
cd embercore
git remote add upstream https://github.com/embercore-labs/embercore.git
pnpm install
cd packages\engine
go mod download
make test
make lint
cd ..\..
pnpm lint
```

**Next docs**

- [Development Guide](DEVELOPMENT.md)
- [Docs Contributing Guide](contributing.md)
- [Root CONTRIBUTING.md](../CONTRIBUTING.md)

---

## Next steps

- [README](../README.md)
- [MCP Integration](mcp.md)
- [Development Guide](DEVELOPMENT.md)
- [Contributing](contributing.md)
