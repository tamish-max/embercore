package athena

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock provider
// ---------------------------------------------------------------------------

type mockProvider struct {
	response string
	err      error
}

func (m *mockProvider) Complete(_ context.Context, _ []provider.Message, _ provider.Options) (*provider.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &provider.Response{Content: m.response, Model: "mock"}, nil
}

func (m *mockProvider) Name() string { return "mock" }

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func readExample(t *testing.T, name string) []byte {
	t.Helper()
	// Navigate from packages/engine/agents/athena → repo root → examples/
	path := filepath.Join("..", "..", "..", "..", "examples", name, "plan.yaml")
	data, err := os.ReadFile(path)
	require.NoError(t, err, "failed to read example %s", name)
	return data
}

// ---------------------------------------------------------------------------
// TestParsePlan
// ---------------------------------------------------------------------------

func TestParsePlan(t *testing.T) {
	data := readExample(t, "launch-announcement")
	plan, err := ParsePlan(data)
	require.NoError(t, err)

	assert.Equal(t, "launch-announcement", plan.Name)
	assert.Equal(t, "0.1.0", plan.Version)
	assert.Contains(t, plan.Description, "launch announcement")
	assert.Len(t, plan.AgentsUsed, 4)
	assert.Len(t, plan.Inputs, 5)
	assert.Len(t, plan.Checkpoints, 6)

	// Verify first checkpoint.
	cp0 := plan.Checkpoints[0]
	assert.Equal(t, "research-positioning", cp0.ID)
	assert.Equal(t, "Athena", cp0.Agent)
	assert.Empty(t, cp0.DependsOn)

	// Verify last checkpoint depends on assemble-bundle.
	cpLast := plan.Checkpoints[len(plan.Checkpoints)-1]
	assert.Equal(t, "persist", cpLast.ID)
	assert.Contains(t, cpLast.DependsOn, "assemble-bundle")
}

// ---------------------------------------------------------------------------
// TestParsePlanWeeklyNewsletter
// ---------------------------------------------------------------------------

func TestParsePlanWeeklyNewsletter(t *testing.T) {
	data := readExample(t, "weekly-newsletter")
	plan, err := ParsePlan(data)
	require.NoError(t, err)

	assert.Equal(t, "weekly-newsletter", plan.Name)
	assert.Len(t, plan.Checkpoints, 4)
	assert.Len(t, plan.Inputs, 3)

	// Check dependency chain.
	assert.Empty(t, plan.Checkpoints[0].DependsOn)
	assert.Contains(t, plan.Checkpoints[1].DependsOn, "load-prior-issue")
}

// ---------------------------------------------------------------------------
// TestValidatePlan
// ---------------------------------------------------------------------------

func TestValidatePlan(t *testing.T) {
	t.Run("nil plan", func(t *testing.T) {
		err := ValidatePlan(nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "nil")
	})

	t.Run("empty checkpoints", func(t *testing.T) {
		err := ValidatePlan(&PlanSpec{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "at least one checkpoint")
	})

	t.Run("duplicate checkpoint IDs", func(t *testing.T) {
		err := ValidatePlan(&PlanSpec{
			Checkpoints: []StepSpec{
				{ID: "a", Agent: "Athena", Action: "do_x"},
				{ID: "a", Agent: "Apollo", Action: "do_y"},
			},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate")
	})

	t.Run("missing depends_on target", func(t *testing.T) {
		err := ValidatePlan(&PlanSpec{
			Checkpoints: []StepSpec{
				{ID: "a", Agent: "Athena", Action: "do_x", DependsOn: []string{"nonexistent"}},
			},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown id")
	})

	t.Run("circular dependency", func(t *testing.T) {
		err := ValidatePlan(&PlanSpec{
			Checkpoints: []StepSpec{
				{ID: "a", Agent: "Athena", Action: "do_x", DependsOn: []string{"b"}},
				{ID: "b", Agent: "Apollo", Action: "do_y", DependsOn: []string{"a"}},
			},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "circular")
	})

	t.Run("unknown agent", func(t *testing.T) {
		err := ValidatePlan(&PlanSpec{
			Checkpoints: []StepSpec{
				{ID: "a", Agent: "Zeus", Action: "do_x"},
			},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown agent")
	})

	t.Run("valid plan", func(t *testing.T) {
		err := ValidatePlan(&PlanSpec{
			Checkpoints: []StepSpec{
				{ID: "a", Agent: "Athena", Action: "research"},
				{ID: "b", Agent: "Apollo", Action: "write", DependsOn: []string{"a"}},
			},
		})
		assert.NoError(t, err)
	})
}

// ---------------------------------------------------------------------------
// TestToYAML (round-trip)
// ---------------------------------------------------------------------------

func TestToYAML(t *testing.T) {
	original := &PlanSpec{
		Name:        "test-plan",
		Version:     "0.1.0",
		Description: "A test plan",
		AgentsUsed:  []string{"Athena", "Apollo"},
		Inputs: []InputSpec{
			{Name: "topic", Type: "string", Required: true, Description: "The topic"},
		},
		Checkpoints: []StepSpec{
			{ID: "step-1", Agent: "Athena", Action: "research", Outputs: []string{"artifacts/research.md"}},
			{ID: "step-2", Agent: "Apollo", Action: "write", DependsOn: []string{"step-1"}, Outputs: []string{"artifacts/draft.md"}},
		},
	}

	yamlBytes, err := ToYAML(original)
	require.NoError(t, err)

	roundTrip, err := ParsePlan(yamlBytes)
	require.NoError(t, err)

	assert.Equal(t, original.Name, roundTrip.Name)
	assert.Equal(t, original.Version, roundTrip.Version)
	assert.Equal(t, original.Description, roundTrip.Description)
	assert.Equal(t, original.AgentsUsed, roundTrip.AgentsUsed)
	assert.Len(t, roundTrip.Inputs, 1)
	assert.Len(t, roundTrip.Checkpoints, 2)
	assert.Equal(t, original.Checkpoints[1].DependsOn, roundTrip.Checkpoints[1].DependsOn)
}

// ---------------------------------------------------------------------------
// TestExtractYAML
// ---------------------------------------------------------------------------

func TestExtractYAML(t *testing.T) {
	t.Run("valid yaml block", func(t *testing.T) {
		input := "Here is the plan:\n\n```yaml\nname: test\nversion: \"0.1.0\"\n```\n\nDone!"
		got, err := ExtractYAML(input)
		require.NoError(t, err)
		assert.Contains(t, string(got), "name: test")
	})

	t.Run("yml fence", func(t *testing.T) {
		input := "```yml\nname: test\n```"
		got, err := ExtractYAML(input)
		require.NoError(t, err)
		assert.Contains(t, string(got), "name: test")
	})

	t.Run("no yaml block", func(t *testing.T) {
		_, err := ExtractYAML("just some text with no code fences")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "no")
	})

	t.Run("empty yaml block", func(t *testing.T) {
		_, err := ExtractYAML("```yaml\n\n```")
		require.Error(t, err)
	})

	t.Run("raw yaml without fences", func(t *testing.T) {
		input := "name: raw-plan\nversion: \"0.1.0\"\ndescription: A raw plan\n"
		got, err := ExtractYAML(input)
		require.NoError(t, err)
		assert.Contains(t, string(got), "name: raw-plan")
	})

	t.Run("raw yaml with leading whitespace", func(t *testing.T) {
		input := "\n  name: indented\n  version: \"1.0\"\n"
		got, err := ExtractYAML(input)
		require.NoError(t, err)
		assert.Contains(t, string(got), "name: indented")
	})
}

// ---------------------------------------------------------------------------
// TestGeneratePlanNilProvider
// ---------------------------------------------------------------------------

func TestGeneratePlanNilProvider(t *testing.T) {
	a := New(nil, nil)
	_, err := a.GeneratePlan(context.Background(), "some brief", PlanOpts{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider is required")
}

// ---------------------------------------------------------------------------
// TestGeneratePlan
// ---------------------------------------------------------------------------

func TestGeneratePlan(t *testing.T) {
	cannedYAML := `Here is your plan:

` + "```yaml" + `
name: "test-launch"
version: "0.1.0"
description: "Launch plan for test product"
agents_used:
  - "Athena"
  - "Apollo"
inputs:
  - name: "product_name"
    type: "string"
    required: true
    description: "Name of the product"
checkpoints:
  - id: "research"
    agent: "Athena"
    action: "draft_positioning"
    depends_on: []
    outputs:
      - "artifacts/positioning.md"
  - id: "draft-copy"
    agent: "Apollo"
    action: "write_landing_hero"
    depends_on:
      - "research"
    outputs:
      - "artifacts/landing.md"
` + "```" + `

This plan covers the basics.`

	mock := &mockProvider{response: cannedYAML}
	a := New(mock, nil)

	plan, err := a.GeneratePlan(context.Background(), "Launch our new product X", PlanOpts{})
	require.NoError(t, err)
	assert.Equal(t, "test-launch", plan.Name)
	assert.Len(t, plan.Checkpoints, 2)
	assert.Equal(t, "Athena", plan.Checkpoints[0].Agent)
}

// ---------------------------------------------------------------------------
// TestGeneratePlanWithPersist
// ---------------------------------------------------------------------------

func TestGeneratePlanWithPersist(t *testing.T) {
	cannedYAML := "```yaml\n" +
		"name: \"persisted-plan\"\n" +
		"version: \"0.1.0\"\n" +
		"description: \"A plan that gets persisted\"\n" +
		"agents_used:\n  - \"Athena\"\n" +
		"inputs: []\n" +
		"checkpoints:\n" +
		"  - id: \"step-1\"\n" +
		"    agent: \"Athena\"\n" +
		"    action: \"research\"\n" +
		"    depends_on: []\n" +
		"    outputs:\n      - \"artifacts/out.md\"\n" +
		"```"

	mock := &mockProvider{response: cannedYAML}

	// Create Hestia with a temp DB.
	dbPath := filepath.Join(t.TempDir(), "test.db")
	h, err := hestia.New(dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { h.Close() })

	a := New(mock, h)
	plan, err := a.GeneratePlan(context.Background(), "persist me", PlanOpts{
		Name:    "persisted-plan",
		Persist: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "persisted-plan", plan.Name)

	// Verify the plan was saved via Hestia by listing plans.
	plans, err := h.ListPlans(context.Background(), store.ListOpts{})
	require.NoError(t, err)
	require.Len(t, plans, 1)
	assert.Equal(t, "persisted-plan", plans[0].Name)
}
