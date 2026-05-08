//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/plan"
)

// mockProvider is a deterministic provider that returns canned YAML or text
// responses based on the message content. It never makes real LLM calls.
type mockProvider struct {
	// responses maps a substring key to a canned response. When Complete is
	// called, the provider checks messages for the first matching key.
	responses map[string]string
	// fallback is returned when no key matches.
	fallback string
	// failOn causes Complete to return an error when the prompt contains the key.
	failOn string
}

func (m *mockProvider) Name() string { return "mock" }

func (m *mockProvider) Complete(_ context.Context, messages []provider.Message, _ provider.Options) (*provider.Response, error) {
	combined := ""
	for _, msg := range messages {
		combined += msg.Content + "\n"
	}

	if m.failOn != "" {
		for _, msg := range messages {
			if containsSubstring(msg.Content, m.failOn) {
				return nil, fmt.Errorf("mock: intentional failure on %q", m.failOn)
			}
		}
	}

	for key, resp := range m.responses {
		if containsSubstring(combined, key) {
			return &provider.Response{Content: resp, Model: "mock-1"}, nil
		}
	}

	return &provider.Response{Content: m.fallback, Model: "mock-1"}, nil
}

func containsSubstring(s, substr string) bool {
	return len(substr) > 0 && len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// newTestHestia creates a Hestia backed by a temp SQLite DB.
func newTestHestia(t *testing.T) *hestia.Hestia {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	h, err := hestia.New(dbPath)
	if err != nil {
		t.Fatalf("failed to create hestia: %v", err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

// cannedPlanYAML returns a YAML plan wrapped in a fenced code block, which is
// what Athena's GeneratePlan expects from the LLM response.
func cannedPlanYAML() string {
	return "```yaml\n" + `name: test-campaign
version: "1"
description: A test marketing campaign
agents_used:
  - Athena
  - Apollo
  - Hermes
inputs:
  - name: product
    type: string
    required: true
    description: Product name
checkpoints:
  - id: research
    agent: Athena
    action: Market Research
    outputs:
      - research_report
  - id: copy
    agent: Apollo
    action: Write Copy
    depends_on: [research]
    outputs:
      - ad_copy
  - id: distribute
    agent: Hermes
    action: Distribute Content
    depends_on: [copy]
    outputs:
      - distribution_report
` + "```"
}

// testPlanSpec returns a plan.Spec for use with Hermes.ExecutePlan without
// needing the Athena LLM round-trip.
func testPlanSpec() *plan.Spec {
	return &plan.Spec{
		Name:        "test-campaign",
		Version:     "1",
		Description: "A test marketing campaign",
		AgentsUsed:  []string{"Athena", "Apollo", "Hermes"},
		Inputs: []plan.Input{
			{Name: "product", Type: "string", Required: true, Description: "Product name"},
		},
		Checkpoints: []plan.Step{
			{ID: "research", Agent: "Athena", Action: "Market Research", Outputs: []string{"research_report"}},
			{ID: "copy", Agent: "Apollo", Action: "Write Copy", DependsOn: []string{"research"}, Outputs: []string{"ad_copy"}},
			{ID: "distribute", Agent: "Hermes", Action: "Distribute Content", DependsOn: []string{"copy"}, Outputs: []string{"distribution_report"}},
		},
	}
}

// testPlanYAML returns the YAML representation of testPlanSpec() for
// pre-persisting plans (needed by ResumePlan which re-parses YAML).
func testPlanYAML() string {
	return `name: test-campaign
version: "1"
description: A test marketing campaign
agents_used:
  - Athena
  - Apollo
  - Hermes
inputs:
  - name: product
    type: string
    required: true
    description: Product name
checkpoints:
  - id: research
    agent: Athena
    action: Market Research
    outputs:
      - research_report
  - id: copy
    agent: Apollo
    action: Write Copy
    depends_on:
      - research
    outputs:
      - ad_copy
  - id: distribute
    agent: Hermes
    action: Distribute Content
    depends_on:
      - copy
    outputs:
      - distribution_report
`
}

// autoApproveProvider returns a mock provider that gives simple step outputs.
func autoApproveProvider() *mockProvider {
	return &mockProvider{
		fallback: "Step completed successfully. Output: mock result for this step.",
	}
}
