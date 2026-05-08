//go:build e2e

package e2e

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/embercore-labs/embercore/packages/engine/agents/athena"
	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/plan"
)

// fixturesDir returns the absolute path to e2e/fixtures/.
func fixturesDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok, "runtime.Caller failed")
	return filepath.Join(filepath.Dir(thisFile), "fixtures")
}

// --------------------------------------------------------------------------
// 1. Full core loop: Athena → Hestia → Hermes
// --------------------------------------------------------------------------

func TestFullCoreLoop(t *testing.T) {
	ctx := context.Background()

	// Mock provider: returns canned YAML for plan generation, simple text
	// for step execution.
	mp := &mockProvider{
		responses: map[string]string{
			// Athena's GeneratePlan sends the brief as the user message.
			"Launch a new product": cannedPlanYAML(),
		},
		fallback: "Step executed. Output: mock content.",
	}

	h := newTestHestia(t)

	// --- Athena: generate plan ---
	a := athena.New(mp, h)
	spec, err := a.GeneratePlan(ctx, "Launch a new product campaign", athena.PlanOpts{
		Name:    "e2e-campaign",
		Persist: true,
	})
	require.NoError(t, err, "GeneratePlan should succeed")
	require.NotNil(t, spec)
	assert.Equal(t, "e2e-campaign", spec.Name)
	assert.GreaterOrEqual(t, len(spec.Checkpoints), 1, "plan should have at least one step")

	// --- Convert athena.PlanSpec → plan.Spec for Hermes ---
	planSpec := athenaToPlanSpec(spec)

	// --- Hermes: execute plan ---
	engine := hermes.New(mp, h, nil)
	result, err := engine.ExecutePlan(ctx, planSpec, hermes.ExecOpts{AutoApprove: true})
	require.NoError(t, err, "ExecutePlan should succeed")
	require.NotNil(t, result)

	assert.Equal(t, "completed", result.Status)
	assert.Len(t, result.Steps, len(planSpec.Checkpoints))
	for _, sr := range result.Steps {
		assert.Equal(t, "completed", sr.Status, "step %s should complete", sr.StepID)
		assert.NotEmpty(t, sr.Output)
	}

	// --- Verify persistence ---
	state, err := h.GetRunState(ctx, result.RunID)
	require.NoError(t, err)
	assert.Equal(t, "completed", state.Run.Status)
	assert.NotEmpty(t, state.Checkpoints, "checkpoints should be recorded")
}

// --------------------------------------------------------------------------
// 2. Plan persist & retrieve round-trip
// --------------------------------------------------------------------------

func TestPlanPersistAndRetrieve(t *testing.T) {
	ctx := context.Background()
	h := newTestHestia(t)

	yamlContent := `name: round-trip
version: "1"
description: round trip test
checkpoints:
  - id: s1
    agent: Athena
    action: Do stuff
`
	brief := "test brief"

	planID, err := h.SavePlan(ctx, "round-trip", yamlContent, brief)
	require.NoError(t, err)
	require.NotEmpty(t, planID)

	got, err := h.GetPlan(ctx, planID)
	require.NoError(t, err)
	assert.Equal(t, "round-trip", got.Name)
	assert.Equal(t, yamlContent, got.YAMLContent)
	assert.Equal(t, brief, got.SourceBrief)
}

// --------------------------------------------------------------------------
// 3. Checkpoint pause / resume
// --------------------------------------------------------------------------

func TestCheckpointPauseResume(t *testing.T) {
	ctx := context.Background()
	mp := autoApproveProvider()
	h := newTestHestia(t)

	spec := testPlanSpec()

	// Pre-persist the plan with real YAML so ResumePlan can re-parse it.
	yamlContent := testPlanYAML()
	planID, err := h.SavePlan(ctx, spec.Name, yamlContent, spec.Description)
	require.NoError(t, err)

	// Use a handler that rejects (pauses) on the first checkpoint.
	callCount := 0
	pauseOnFirst := func(_ plan.Step, _ string) (bool, string, error) {
		callCount++
		if callCount == 1 {
			return false, "needs review", nil
		}
		return true, "", nil
	}

	engine := hermes.New(mp, h, nil).WithCheckpointHandler(pauseOnFirst)

	result, err := engine.ExecutePlan(ctx, spec, hermes.ExecOpts{PlanID: planID})
	require.NoError(t, err)
	assert.Equal(t, "paused", result.Status, "should pause after first checkpoint rejection")
	assert.NotEmpty(t, result.RunID)

	// Verify at least the first step completed before pausing.
	require.GreaterOrEqual(t, len(result.Steps), 1)
	assert.Equal(t, "completed", result.Steps[0].Status)

	// --- Resume with auto-approve handler ---
	engine2 := hermes.New(mp, h, nil).WithCheckpointHandler(
		func(_ plan.Step, _ string) (bool, string, error) {
			return true, "", nil
		},
	)

	resumed, err := engine2.ResumePlan(ctx, result.RunID)
	require.NoError(t, err)
	assert.Equal(t, "completed", resumed.Status, "should complete after resume")
}

// --------------------------------------------------------------------------
// 4. Step failure handling
// --------------------------------------------------------------------------

func TestStepFailureHandling(t *testing.T) {
	ctx := context.Background()
	h := newTestHestia(t)

	// Provider that fails when it sees the "Write Copy" action prompt.
	mp := &mockProvider{
		fallback: "Step done.",
		failOn:   "Write Copy",
	}

	spec := testPlanSpec()

	engine := hermes.New(mp, h, nil)
	result, err := engine.ExecutePlan(ctx, spec, hermes.ExecOpts{AutoApprove: true})
	require.NoError(t, err, "ExecutePlan itself should not error; failure is in result")
	require.NotNil(t, result)

	assert.Equal(t, "failed", result.Status)

	// First step (research) should have completed.
	require.GreaterOrEqual(t, len(result.Steps), 2)
	assert.Equal(t, "completed", result.Steps[0].Status)
	assert.Equal(t, "failed", result.Steps[1].Status)

	// Steps after the failure should not appear (execution halted).
	assert.LessOrEqual(t, len(result.Steps), 2, "should not execute steps after failure")
}

// --------------------------------------------------------------------------
// 5. Golden fixture parsing & validation
// --------------------------------------------------------------------------

func TestGoldenFixtures(t *testing.T) {
	fixtures := []struct {
		file       string
		name       string
		stepCount  int
		agents     []string
		hasDeps    bool // at least one step with depends_on
	}{
		{
			file:      "launch-campaign.yaml",
			name:      "launch-campaign",
			stepCount: 5,
			agents:    []string{"Athena", "Apollo", "Hermes"},
			hasDeps:   true,
		},
		{
			file:      "newsletter.yaml",
			name:      "weekly-newsletter",
			stepCount: 3,
			agents:    []string{"Athena", "Apollo", "Hephaestus"},
			hasDeps:   true,
		},
	}

	dir := fixturesDir(t)

	for _, tc := range fixtures {
		t.Run(tc.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, tc.file))
			require.NoError(t, err)

			// Parse via plan.Parse (shared types used by Hermes)
			spec, err := plan.Parse(data)
			require.NoError(t, err, "plan.Parse should succeed")
			assert.Equal(t, tc.name, spec.Name)
			assert.Len(t, spec.Checkpoints, tc.stepCount)

			// Validate via plan.Validate
			err = plan.Validate(spec)
			require.NoError(t, err, "plan.Validate should succeed")

			// Parse via athena.ParsePlan (validates known agents)
			aSpec, err := athena.ParsePlan(data)
			require.NoError(t, err, "athena.ParsePlan should succeed")
			assert.Equal(t, tc.name, aSpec.Name)
			assert.Len(t, aSpec.Checkpoints, tc.stepCount)

			// Verify agent names appear
			agentSet := make(map[string]bool)
			for _, step := range spec.Checkpoints {
				agentSet[step.Agent] = true
			}
			for _, expected := range tc.agents {
				assert.True(t, agentSet[expected], "expected agent %q in plan", expected)
			}

			// Verify dependency graph
			if tc.hasDeps {
				hasDep := false
				for _, step := range spec.Checkpoints {
					if len(step.DependsOn) > 0 {
						hasDep = true
						break
					}
				}
				assert.True(t, hasDep, "fixture should have at least one dependency")
			}

			// Topological sort should succeed (no cycles)
			layers, err := plan.TopoSort(spec.Checkpoints)
			require.NoError(t, err, "TopoSort should succeed")
			assert.GreaterOrEqual(t, len(layers), 2, "should have multiple layers (dependencies)")
		})
	}
}

// --------------------------------------------------------------------------
// Helpers
// --------------------------------------------------------------------------

// athenaToPlanSpec converts an athena.PlanSpec to the shared plan.Spec that
// Hermes.ExecutePlan requires.
func athenaToPlanSpec(a *athena.PlanSpec) *plan.Spec {
	steps := make([]plan.Step, len(a.Checkpoints))
	for i, cp := range a.Checkpoints {
		steps[i] = plan.Step{
			ID:        cp.ID,
			Agent:     cp.Agent,
			Action:    cp.Action,
			DependsOn: cp.DependsOn,
			Outputs:   cp.Outputs,
		}
	}
	inputs := make([]plan.Input, len(a.Inputs))
	for i, inp := range a.Inputs {
		inputs[i] = plan.Input{
			Name:        inp.Name,
			Type:        inp.Type,
			Required:    inp.Required,
			Description: inp.Description,
		}
	}
	return &plan.Spec{
		Name:        a.Name,
		Version:     a.Version,
		Description: a.Description,
		AgentsUsed:  a.AgentsUsed,
		Inputs:      inputs,
		Checkpoints: steps,
	}
}
