// Package plan defines shared plan types used by both Athena (plan generation)
// and Hermes (plan execution).
package plan

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Spec is the top-level plan definition.
type Spec struct {
	Name        string   `yaml:"name" json:"name"`
	Version     string   `yaml:"version" json:"version"`
	Description string   `yaml:"description" json:"description"`
	AgentsUsed  []string `yaml:"agents_used" json:"agents_used"`
	Inputs      []Input  `yaml:"inputs" json:"inputs"`
	Checkpoints []Step   `yaml:"checkpoints" json:"checkpoints"`
}

// Input describes a runtime parameter required by the plan.
type Input struct {
	Name        string `yaml:"name" json:"name"`
	Type        string `yaml:"type" json:"type"`
	Required    bool   `yaml:"required" json:"required"`
	Description string `yaml:"description" json:"description"`
}

// Step is a single checkpoint/action in the plan's execution graph.
type Step struct {
	ID        string   `yaml:"id" json:"id"`
	Agent     string   `yaml:"agent" json:"agent"`
	Action    string   `yaml:"action" json:"action"`
	DependsOn []string `yaml:"depends_on" json:"depends_on"`
	Outputs   []string `yaml:"outputs" json:"outputs"`
}

// Parse unmarshals YAML bytes into a Spec.
func Parse(yamlBytes []byte) (*Spec, error) {
	var spec Spec
	if err := yaml.Unmarshal(yamlBytes, &spec); err != nil {
		return nil, fmt.Errorf("plan: parse: %w", err)
	}
	return &spec, nil
}

// Validate checks a Spec for structural correctness: at least one step,
// no duplicate IDs, valid dependency references, and no cycles.
func Validate(spec *Spec) error {
	if spec == nil {
		return fmt.Errorf("plan: validate: spec is nil")
	}
	if len(spec.Checkpoints) == 0 {
		return fmt.Errorf("plan: validate: at least one checkpoint is required")
	}

	ids := make(map[string]bool, len(spec.Checkpoints))
	for _, s := range spec.Checkpoints {
		if s.ID == "" {
			return fmt.Errorf("plan: validate: step has empty ID")
		}
		if ids[s.ID] {
			return fmt.Errorf("plan: validate: duplicate step ID %q", s.ID)
		}
		ids[s.ID] = true
	}

	for _, s := range spec.Checkpoints {
		for _, dep := range s.DependsOn {
			if !ids[dep] {
				return fmt.Errorf("plan: validate: step %q depends on unknown step %q", s.ID, dep)
			}
		}
	}

	// Cycle detection via topological sort.
	if _, err := TopoSort(spec.Checkpoints); err != nil {
		return err
	}

	return nil
}
