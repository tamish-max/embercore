package hestia_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
)

func newTestHestia(t *testing.T) *hestia.Hestia {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "hestia_test.db")
	h, err := hestia.New(dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { h.Close() })
	return h
}

func TestGetRunState(t *testing.T) {
	h := newTestHestia(t)
	ctx := context.Background()

	planID, err := h.SavePlan(ctx, "Campaign", "steps:\n  - research", "brief")
	require.NoError(t, err)

	runID, err := h.StartRun(ctx, planID)
	require.NoError(t, err)

	require.NoError(t, h.RecordCheckpoint(ctx, runID, "step-1", "research", "research output"))
	require.NoError(t, h.RecordCheckpoint(ctx, runID, "step-2", "brand", "brand output"))

	state, err := h.GetRunState(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, "Campaign", state.Plan.Name)
	assert.Equal(t, "running", state.Run.Status)
	assert.Len(t, state.Checkpoints, 2)
	assert.Equal(t, "step-2", state.Run.CurrentStep)
}

func TestResumeRun(t *testing.T) {
	h := newTestHestia(t)
	ctx := context.Background()

	planID, err := h.SavePlan(ctx, "Resume Test", "yaml", "brief")
	require.NoError(t, err)

	runID, err := h.StartRun(ctx, planID)
	require.NoError(t, err)

	// Record two checkpoints, then pause
	require.NoError(t, h.RecordCheckpoint(ctx, runID, "step-1", "research", "out1"))
	require.NoError(t, h.RecordCheckpoint(ctx, runID, "step-2", "brand", "out2"))
	require.NoError(t, h.UpdateRunStatus(ctx, runID, "paused", "step-2"))

	// Resume should pick up from step-2
	state, err := h.ResumeRun(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, "running", state.Run.Status)
	assert.Equal(t, "step-2", state.Run.CurrentStep)
	assert.Len(t, state.Checkpoints, 2)
}

func TestStartRunAtomic(t *testing.T) {
	h := newTestHestia(t)
	ctx := context.Background()

	planID, err := h.SavePlan(ctx, "Atomic Test", "yaml", "brief")
	require.NoError(t, err)

	// StartRun should atomically set plan to "active" and create a "running" run.
	runID, err := h.StartRun(ctx, planID)
	require.NoError(t, err)
	assert.NotEmpty(t, runID)

	// Check plan is active.
	plan, err := h.GetPlan(ctx, planID)
	require.NoError(t, err)
	assert.Equal(t, "active", plan.Status)

	// Check run is running.
	run, err := h.GetRun(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, "running", run.Status)
	assert.Equal(t, planID, run.PlanID)
}

func TestStartRunAtomicBadPlan(t *testing.T) {
	h := newTestHestia(t)
	ctx := context.Background()

	_, err := h.StartRun(ctx, "nonexistent-plan-id")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
