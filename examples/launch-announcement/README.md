# Example: Launch Announcement

Ship a product launch in one workflow. This example exercises the full Embercore loop end-to-end: Athena plans the work, you approve, Apollo writes the copy, you approve, Hephaestus assembles the deliverables, Hestia stores everything for later runs.

## What it produces

Three artifacts a small team would otherwise spend a day stitching together:

- A landing-page hero block (`expected/landing-hero.md`)
- A launch announcement email (`expected/launch-email.md`)
- Three platform-tailored social posts (`expected/social-posts.json`)

## Inputs you provide

Copy `inputs.example.json` to `inputs.json` and edit:

| Field          | What it is                                                                         |
| -------------- | ---------------------------------------------------------------------------------- |
| `product_name` | The thing you're launching.                                                        |
| `audience`     | One sentence on who it's for.                                                      |
| `tone`         | Voice cue, e.g. `confident`, `playful`, `dry`.                                     |
| `launch_date`  | ISO date. Used in copy and the email subject.                                      |
| `key_features` | 3–5 bullets. The fewer the better — Apollo writes tighter copy with sharper input. |

## Which agent does what

| Stage                  | Agent          | What it does                                                                                              |
| ---------------------- | -------------- | --------------------------------------------------------------------------------------------------------- |
| `plan`                 | **Athena**     | Reads inputs, drafts the checkpoint graph below, hands off.                                               |
| `research-positioning` | **Athena**     | Pulls a one-paragraph positioning angle from the inputs.                                                  |
| `draft-landing-hero`   | **Apollo**     | Writes the landing hero.                                                                                  |
| `draft-email`          | **Apollo**     | Writes the email, depends on the positioning angle.                                                       |
| `draft-social`         | **Apollo**     | Writes three social posts, one per platform.                                                              |
| `assemble-bundle`      | **Hephaestus** | Bundles everything into the `expected/` shape on disk.                                                    |
| `persist`              | **Hestia**     | Stores the run, artifacts, and checkpoints in the local SQLite store so the next launch can reference it. |

The engine binary that drives all of this is `herald` (Hermes by name, herald by command).

## How to run it

Phase 1 wiring is in flight (see [`ROADMAP.md`](../../ROADMAP.md)). When it ships:

```bash
cd examples/launch-announcement
cp inputs.example.json inputs.json
# edit inputs.json

herald plan ./plan.yaml --inputs ./inputs.json
herald run
# you'll be prompted at each checkpoint — approve, edit, or send back
herald resume
```

Until then, the `expected/` files show what a successful run looks like.

## Customizing

Two safe edits to start with:

1. **Add a checkpoint.** Drop a new entry under `checkpoints:` in `plan.yaml` with a unique `id`, the agent that owns it, and what it `depends_on`. Athena re-plans cleanly as long as the graph is acyclic.
2. **Swap the tone.** Change `tone` in `inputs.json` and re-run. Apollo's outputs shift without touching the plan.

Heavier edits — new artifact types, multi-language output, scheduled re-runs — are Phase 2 and Phase 3 territory.
