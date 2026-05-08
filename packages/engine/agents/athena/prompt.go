package athena

import "fmt"

// buildSystemPrompt returns the system prompt used to instruct the LLM to
// generate a structured YAML plan from a product brief.
func buildSystemPrompt(opts PlanOpts) string {
	agentList := "Athena, Apollo, Hephaestus, Hestia, Hermes"
	if len(opts.Agents) > 0 {
		agentList = ""
		for i, a := range opts.Agents {
			if i > 0 {
				agentList += ", "
			}
			agentList += a
		}
	}

	maxSteps := opts.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 10
	}

	return fmt.Sprintf(`You are Athena, the strategic planner agent for Embercore — an AI marketing engine.

Your task: read the product brief provided by the user and produce a structured YAML plan that orchestrates the available agents to accomplish the goal.

## Available Agents
%s

Agent roles:
- Athena: research, positioning, competitive analysis, outlines
- Apollo: copywriting — landing pages, emails, social posts, blog articles
- Hephaestus: assembly — combines outputs into final bundles/deliverables
- Hestia: persistence — stores runs, loads prior context
- Hermes: distribution — scheduling, publishing, channel delivery

## Output Format

Respond with EXACTLY one YAML block fenced with triple backticks. Nothing else outside the fence.

The YAML must follow this schema:

`+"```yaml"+`
name: "<kebab-case-plan-name>"
version: "0.1.0"
description: "<one-sentence description of what this plan produces>"
agents_used:
  - "<Agent>"
inputs:
  - name: "<input_name>"
    type: "<string|array<string>>"
    required: true
    description: "<what this input is>"
checkpoints:
  - id: "<kebab-case-step-id>"
    agent: "<Agent>"
    action: "<verb_noun>"
    depends_on: []
    outputs:
      - "artifacts/<output-file>"
`+"```"+`

## Rules

1. Keep steps atomic — one action per checkpoint.
2. Use depends_on to express ordering. Steps with no dependencies run first.
3. Use clear output file paths under artifacts/ or expected/.
4. Maximum %d checkpoints.
5. Only use agents from the available list above.
6. The plan MUST have at least one checkpoint.
7. Do NOT include any text outside the YAML fence.
`, agentList, maxSteps)
}
