// Package athena implements the planner agent for Embercore. Given a product
// brief it generates a structured YAML plan that orchestrates the other agents.
package athena

import (
	"fmt"

	"github.com/embercore-labs/embercore/packages/engine/plan"
	"gopkg.in/yaml.v3"
)

// KnownAgents is the set of agent names the planner recognises.
var KnownAgents = map[string]bool{
	"Athena":      true,
	"Apollo":      true,
	"Hephaestus":  true,
	"Hestia":      true,
	"Hermes":      true,
}

// PlanSpec is an alias for plan.Spec — the canonical plan type lives in the
// plan/ package. Athena re-exports it for backward compatibility.
type PlanSpec = plan.Spec

// InputSpec is an alias for plan.Input.
type InputSpec = plan.Input

// StepSpec is an alias for plan.Step.
type StepSpec = plan.Step

// ParsePlan unmarshals raw YAML bytes into a PlanSpec and validates it,
// including Athena-specific checks (known agents).
func ParsePlan(yamlBytes []byte) (*PlanSpec, error) {
	spec, err := plan.Parse(yamlBytes)
	if err != nil {
		return nil, fmt.Errorf("athena: parse plan: %w", err)
	}
	if err := ValidatePlan(spec); err != nil {
		return nil, err
	}
	return spec, nil
}

// ValidatePlan runs structural validation via the plan package and then
// checks Athena-specific invariants (all agents must be in KnownAgents).
func ValidatePlan(p *PlanSpec) error {
	if p == nil {
		return fmt.Errorf("athena: validate: plan spec is nil")
	}
	// Structural validation (duplicates, deps, cycles).
	if err := plan.Validate(p); err != nil {
		return fmt.Errorf("athena: %w", err)
	}
	// Athena-specific: all agents must be recognised.
	for _, cp := range p.Checkpoints {
		if !KnownAgents[cp.Agent] {
			return fmt.Errorf("athena: validate: unknown agent %q in checkpoint %q", cp.Agent, cp.ID)
		}
	}
	return nil
}

// ToYAML marshals a PlanSpec back to YAML bytes.
func ToYAML(p *PlanSpec) ([]byte, error) {
	data, err := yaml.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("athena: to yaml: %w", err)
	}
	return data, nil
}
