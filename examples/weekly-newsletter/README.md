# Example: Weekly Newsletter

A simpler, recurring workflow. Pulls last week's run from Hestia for context, has Athena draft an outline from this week's highlights, lets Apollo write the sections, and asks Hephaestus to assemble the final MDX.

## Inputs

Copy `inputs.example.json` to `inputs.json` and edit:

| Field        | What it is                                            |
| ------------ | ----------------------------------------------------- |
| `week_of`    | ISO date of the Monday the issue covers.              |
| `highlights` | 3–6 short bullets of what shipped, broke, or changed. |
| `cta`        | One call-to-action line for the footer.               |

## Outputs

A single assembled `expected/newsletter.mdx` ready to paste into your sender of choice.

## Agents

| Stage              | Agent          | What it does                                                                              |
| ------------------ | -------------- | ----------------------------------------------------------------------------------------- |
| `load-prior-issue` | **Hestia**     | Loads last week's run from the local SQLite store so Athena can avoid repeating callouts. |
| `outline`          | **Athena**     | Drafts a 3–5 section outline from the highlights and prior context.                       |
| `write-sections`   | **Apollo**     | Writes the actual prose for each outlined section.                                        |
| `assemble`         | **Hephaestus** | Stitches the sections, intro, and CTA into a single MDX file.                             |

## Scheduling

Phase 3 will add scheduled re-runs (see [`ROADMAP.md`](../../ROADMAP.md)). Today this is run-on-demand: you trigger it weekly when you have your highlights ready.

## How to run it

Same shape as every other example. Once Phase 1 is in:

```bash
cd examples/weekly-newsletter
cp inputs.example.json inputs.json
# edit inputs.json

herald plan ./plan.yaml --inputs ./inputs.json
herald run
herald resume
```

Until then, treat `expected/newsletter.mdx` as the preview of a clean run.
