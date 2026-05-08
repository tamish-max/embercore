package hermes

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/plan"
)

// executeStep runs one plan step by calling the provider with the appropriate
// prompt, then records the result via Hestia.
func (h *Hermes) executeStep(ctx context.Context, runID string, step plan.Step, inputs map[string]interface{}, priorOutputs map[string]string) (*StepResult, error) {
	start := time.Now()

	prompt := buildPrompt(step, inputs, priorOutputs)

	h.logger.Info("executing step", "step_id", step.ID, "agent", step.Agent, "action", step.Action)

	resp, err := h.provider.Complete(ctx, []provider.Message{
		{Role: "user", Content: prompt},
	}, provider.Options{})
	if err != nil {
		return nil, fmt.Errorf("hermes: provider error: %w", err)
	}

	elapsed := time.Since(start)
	output := resp.Content

	// Record checkpoint via Hestia (best-effort — execution result is primary).
	if h.hestia != nil && runID != "" {
		if cpErr := h.hestia.RecordCheckpoint(ctx, runID, step.ID, step.Agent, output); cpErr != nil {
			h.logger.Warn("failed to record checkpoint", "step_id", step.ID, "error", cpErr)
		}
	}

	return &StepResult{
		StepID:  step.ID,
		Agent:   step.Agent,
		Status:  "completed",
		Output:  output,
		Elapsed: elapsed,
	}, nil
}

// buildPrompt constructs the LLM prompt for a step, including context from
// prior step outputs.
func buildPrompt(step plan.Step, inputs map[string]interface{}, priorOutputs map[string]string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "You are agent %q executing action %q.\n\n", step.Agent, step.Action)

	if len(inputs) > 0 {
		b.WriteString("## Inputs\n")
		for k, v := range inputs {
			fmt.Fprintf(&b, "- %s: %v\n", k, v)
		}
		b.WriteString("\n")
	}

	if len(step.DependsOn) > 0 && len(priorOutputs) > 0 {
		b.WriteString("## Prior Step Outputs\n")
		for _, dep := range step.DependsOn {
			if out, ok := priorOutputs[dep]; ok {
				fmt.Fprintf(&b, "### %s\n%s\n\n", dep, out)
			}
		}
	}

	if len(step.Outputs) > 0 {
		b.WriteString("## Expected Outputs\n")
		for _, o := range step.Outputs {
			fmt.Fprintf(&b, "- %s\n", o)
		}
		b.WriteString("\n")
	}

	b.WriteString("Execute the action and produce the expected outputs.")
	return b.String()
}
