package athena

import (
	"context"
	"fmt"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
)

// Athena is the planner agent. Given a goal or product brief it generates a
// structured YAML plan that orchestrates the other Embercore agents.
type Athena struct {
	provider provider.Provider
	hestia   *hestia.Hestia
}

// PlanOpts controls plan generation behaviour.
type PlanOpts struct {
	Name     string   // plan name (defaults to "untitled-plan")
	Workflow string   // "launch-announcement", "weekly-newsletter", or "custom"
	Agents   []string // which agents to include (default: all five)
	MaxSteps int      // max checkpoints (default: 10)
	Persist  bool     // save to Hestia (default: true if hestia != nil)
}

// New creates an Athena planner. If h is nil, persistence is disabled.
func New(p provider.Provider, h *hestia.Hestia) *Athena {
	return &Athena{provider: p, hestia: h}
}

// GeneratePlan takes a product brief and generates a structured plan. It calls
// the LLM with a planning prompt, parses the YAML output, validates it, and
// optionally persists via Hestia.
func (a *Athena) GeneratePlan(ctx context.Context, brief string, opts PlanOpts) (*PlanSpec, error) {
	if a.provider == nil {
		return nil, fmt.Errorf("embercore: provider is required for GeneratePlan")
	}
	if brief == "" {
		return nil, fmt.Errorf("athena: brief must not be empty")
	}

	name := opts.Name
	if name == "" {
		name = "untitled-plan"
	}

	maxSteps := opts.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 10
	}

	systemPrompt := buildSystemPrompt(opts)

	resp, err := a.provider.Complete(ctx, []provider.Message{
		{Role: "user", Content: brief},
	}, provider.Options{
		System:      systemPrompt,
		Temperature: 0,
		MaxTokens:   4096,
	})
	if err != nil {
		return nil, fmt.Errorf("athena: provider error: %w", err)
	}

	yamlBytes, err := ExtractYAML(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("athena: %w", err)
	}

	plan, err := ParsePlan(yamlBytes)
	if err != nil {
		return nil, err
	}

	// Override name if caller specified one.
	if opts.Name != "" {
		plan.Name = opts.Name
	}

	// Persist if requested and Hestia is available.
	shouldPersist := opts.Persist
	if !shouldPersist && a.hestia != nil && opts.Persist {
		shouldPersist = true
	}

	if shouldPersist && a.hestia != nil {
		yamlOut, err := ToYAML(plan)
		if err != nil {
			return nil, fmt.Errorf("athena: %w", err)
		}
		if _, err := a.hestia.SavePlan(ctx, name, string(yamlOut), brief); err != nil {
			return nil, fmt.Errorf("athena: persist: %w", err)
		}
	}

	return plan, nil
}
