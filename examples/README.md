# Examples

Worked examples of Embercore workflows. Each one is a portable plan plus sample inputs plus the artifacts you should expect when the engine runs it.

## What an "example" is here

An Embercore example is three things in one folder:

1. A `plan.yaml` — the declarative checkpoint graph Athena would produce for this workflow
2. An `inputs.example.json` — realistic sample inputs you can copy to `inputs.json` and edit
3. An `expected/` directory — the artifacts Apollo and Hephaestus would produce on a successful run

Examples are **versioned alongside the engine**. If a `plan.yaml` here references a checkpoint shape, that shape is what the matching engine release understands.

## Running one (Phase 1, soon)

The core loop ships in Phase 1 — see [`ROADMAP.md`](../ROADMAP.md). Once it lands, running an example will look roughly like this:

```bash
cd examples/launch-announcement
cp inputs.example.json inputs.json
# edit inputs.json with your product details

herald plan ./plan.yaml --inputs ./inputs.json
herald run                 # pauses at each checkpoint for your review
herald resume              # continue after you approve
```

Until then, treat the `expected/` files as a preview of what the workflow produces, and the `plan.yaml` as the contract Athena will hit.

## BYOK reminder

Embercore never ships your keys anywhere. Set `ANTHROPIC_API_KEY` (or whichever provider you prefer once adapters land) in your shell or your MCP client config. Examples in this folder do not contain or require any real keys.

## Available examples

| Example                                         | What it does                                                                                                         |
| ----------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| [`launch-announcement/`](./launch-announcement) | End-to-end product launch: landing hero, email, three social posts. Shows the full plan → checkpoint → execute loop. |
| [`weekly-newsletter/`](./weekly-newsletter)     | Recurring newsletter draft assembled from highlights. Shorter graph, demonstrates Hestia loading prior-week context. |

## Adding your own

Examples are documentation as much as fixtures. If you've built a workflow that worked for you, open a PR — the bar is "another contributor can read it and adapt it in under ten minutes." See [`CONTRIBUTING.md`](../CONTRIBUTING.md).
