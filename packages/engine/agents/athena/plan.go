// Package athena implements the planner agent for Embercore. Given a product
// brief it generates a structured YAML plan that orchestrates the other agents.
package athena

import (
	"fmt"
	"strings"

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

// PlanSpec is the top-level plan schema matching the YAML format used across
// all Embercore example plans.
type PlanSpec struct {
	Name        string     `yaml:"name" json:"name"`
	Version     string     `yaml:"version" json:"version"`
	Description string     `yaml:"description" json:"description"`
	AgentsUsed  []string   `yaml:"agents_used" json:"agents_used"`
	Inputs      []InputSpec `yaml:"inputs" json:"inputs"`
	Checkpoints []StepSpec `yaml:"checkpoints" json:"checkpoints"`
}

// InputSpec describes a single input parameter required by a plan.
type InputSpec struct {
	Name        string `yaml:"name" json:"name"`
	Type        string `yaml:"type" json:"type"`
	Required    bool   `yaml:"required" json:"required"`
	Description string `yaml:"description" json:"description"`
}

// StepSpec describes one checkpoint (step) inside a plan.
type StepSpec struct {
	ID        string   `yaml:"id" json:"id"`
	Agent     string   `yaml:"agent" json:"agent"`
	Action    string   `yaml:"action" json:"action"`
	DependsOn []string `yaml:"depends_on" json:"depends_on"`
	Outputs   []string `yaml:"outputs" json:"outputs"`
}

// ParsePlan unmarshals raw YAML bytes into a PlanSpec and validates it.
func ParsePlan(yamlBytes []byte) (*PlanSpec, error) {
	var plan PlanSpec
	if err := yaml.Unmarshal(yamlBytes, &plan); err != nil {
		return nil, fmt.Errorf("athena: parse plan: %w", err)
	}
	if err := ValidatePlan(&plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

// ValidatePlan checks structural invariants:
//   - at least one checkpoint
//   - no duplicate checkpoint IDs
//   - all depends_on references point to existing IDs
//   - no circular dependencies
//   - all agents are in the known set
func ValidatePlan(plan *PlanSpec) error {
	if plan == nil {
		return fmt.Errorf("athena: validate: plan spec is nil")
	}
	if len(plan.Checkpoints) == 0 {
		return fmt.Errorf("athena: validate: plan must have at least one checkpoint")
	}

	ids := make(map[string]int, len(plan.Checkpoints))
	for i, cp := range plan.Checkpoints {
		if _, dup := ids[cp.ID]; dup {
			return fmt.Errorf("athena: validate: duplicate checkpoint id %q", cp.ID)
		}
		ids[cp.ID] = i
	}

	for _, cp := range plan.Checkpoints {
		if !KnownAgents[cp.Agent] {
			return fmt.Errorf("athena: validate: unknown agent %q in checkpoint %q", cp.Agent, cp.ID)
		}
		for _, dep := range cp.DependsOn {
			if _, ok := ids[dep]; !ok {
				return fmt.Errorf("athena: validate: checkpoint %q depends on unknown id %q", cp.ID, dep)
			}
		}
	}

	if err := detectCycle(plan.Checkpoints); err != nil {
		return err
	}

	return nil
}

// detectCycle performs a topological sort to find circular dependencies.
func detectCycle(steps []StepSpec) error {
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)

	idx := make(map[string]int, len(steps))
	for i, s := range steps {
		idx[s.ID] = i
	}

	state := make([]int, len(steps))
	var path []string

	var visit func(i int) error
	visit = func(i int) error {
		if state[i] == visited {
			return nil
		}
		if state[i] == visiting {
			cycle := append(path, steps[i].ID)
			return fmt.Errorf("athena: validate: circular dependency: %s", strings.Join(cycle, " -> "))
		}
		state[i] = visiting
		path = append(path, steps[i].ID)
		for _, dep := range steps[i].DependsOn {
			if j, ok := idx[dep]; ok {
				if err := visit(j); err != nil {
					return err
				}
			}
		}
		path = path[:len(path)-1]
		state[i] = visited
		return nil
	}

	for i := range steps {
		if state[i] == unvisited {
			if err := visit(i); err != nil {
				return err
			}
		}
	}
	return nil
}

// ToYAML marshals a PlanSpec back to YAML bytes.
func ToYAML(plan *PlanSpec) ([]byte, error) {
	data, err := yaml.Marshal(plan)
	if err != nil {
		return nil, fmt.Errorf("athena: to yaml: %w", err)
	}
	return data, nil
}
