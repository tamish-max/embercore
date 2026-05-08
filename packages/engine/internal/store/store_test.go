package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/embercore-labs/embercore/packages/engine/internal/store"
)

func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := store.New(dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func TestMigrations(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "migrate.db")
	s, err := store.New(dbPath)
	require.NoError(t, err)
	defer s.Close()

	// Opening a second time should be idempotent.
	s2, err := store.New(dbPath)
	require.NoError(t, err)
	s2.Close()
}

func TestPlanCRUD(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	// Create
	id, err := s.CreatePlan(ctx, store.Plan{
		Name:        "Launch Campaign",
		Description: "Q3 product launch",
		SourceBrief: "brief content",
		YAMLContent: "steps:\n  - research",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, id)

	// Get
	p, err := s.GetPlan(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Launch Campaign", p.Name)
	assert.Equal(t, "draft", p.Status)
	assert.Equal(t, "brief content", p.SourceBrief)

	// List all
	plans, err := s.ListPlans(ctx, store.ListOpts{})
	require.NoError(t, err)
	assert.Len(t, plans, 1)

	// List with status filter
	plans, err = s.ListPlans(ctx, store.ListOpts{Status: "active"})
	require.NoError(t, err)
	assert.Len(t, plans, 0)

	// Update status
	err = s.UpdatePlanStatus(ctx, id, "active")
	require.NoError(t, err)

	p, err = s.GetPlan(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "active", p.Status)

	// List with status filter after update
	plans, err = s.ListPlans(ctx, store.ListOpts{Status: "active"})
	require.NoError(t, err)
	assert.Len(t, plans, 1)
}

func TestPlanNotFound(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	_, err := s.GetPlan(ctx, "nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestCheckpointLifecycle(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	planID, err := s.CreatePlan(ctx, store.Plan{Name: "Test Plan"})
	require.NoError(t, err)

	// Create checkpoint
	cpID, err := s.CreateCheckpoint(ctx, store.Checkpoint{
		PlanID:    planID,
		StepID:    "step-1",
		Agent:     "research",
		InputData: "input",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, cpID)

	// Verify initial status
	cp, err := s.GetCheckpoint(ctx, cpID)
	require.NoError(t, err)
	assert.Equal(t, "pending", cp.Status)
	assert.Nil(t, cp.ApprovedAt)

	// Transition: pending → running → completed
	require.NoError(t, s.UpdateCheckpointStatus(ctx, cpID, "running"))
	require.NoError(t, s.UpdateCheckpointStatus(ctx, cpID, "completed"))

	cp, err = s.GetCheckpoint(ctx, cpID)
	require.NoError(t, err)
	assert.Equal(t, "completed", cp.Status)

	// Approve
	require.NoError(t, s.ApproveCheckpoint(ctx, cpID, "alice"))
	cp, err = s.GetCheckpoint(ctx, cpID)
	require.NoError(t, err)
	assert.Equal(t, "alice", cp.ApprovedBy)
	assert.NotNil(t, cp.ApprovedAt)

	// List by plan
	cps, err := s.ListCheckpointsByPlan(ctx, planID)
	require.NoError(t, err)
	assert.Len(t, cps, 1)
}

func TestRunLifecycle(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	planID, err := s.CreatePlan(ctx, store.Plan{Name: "Test Plan"})
	require.NoError(t, err)

	// Create run
	runID, err := s.CreateRun(ctx, store.Run{PlanID: planID})
	require.NoError(t, err)
	assert.NotEmpty(t, runID)

	// Verify initial status
	r, err := s.GetRun(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, "pending", r.Status)
	assert.NotNil(t, r.StartedAt)

	// Transition: pending → running → paused → running → completed
	require.NoError(t, s.UpdateRunStatus(ctx, runID, "running", "step-1"))
	require.NoError(t, s.UpdateRunStatus(ctx, runID, "paused", "step-1"))
	require.NoError(t, s.UpdateRunStatus(ctx, runID, "running", "step-2"))
	require.NoError(t, s.UpdateRunStatus(ctx, runID, "completed", "step-2"))

	r, err = s.GetRun(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, "completed", r.Status)
	assert.Equal(t, "step-2", r.CurrentStep)
	assert.NotNil(t, r.CompletedAt)

	// GetLatestRun
	latest, err := s.GetLatestRun(ctx, planID)
	require.NoError(t, err)
	assert.Equal(t, runID, latest.ID)

	// ListRuns
	runs, err := s.ListRuns(ctx, store.ListOpts{})
	require.NoError(t, err)
	assert.Len(t, runs, 1)
}

func TestArtifactCRUD(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	planID, err := s.CreatePlan(ctx, store.Plan{Name: "Test Plan"})
	require.NoError(t, err)
	runID, err := s.CreateRun(ctx, store.Run{PlanID: planID})
	require.NoError(t, err)
	cpID, err := s.CreateCheckpoint(ctx, store.Checkpoint{PlanID: planID, StepID: "s1"})
	require.NoError(t, err)

	// Create artifact
	artID, err := s.CreateArtifact(ctx, store.Artifact{
		RunID:        runID,
		CheckpointID: cpID,
		Type:         "markdown",
		Name:         "research.md",
		Content:      "# Research\nFindings here.",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, artID)

	// Get artifact
	a, err := s.GetArtifact(ctx, artID)
	require.NoError(t, err)
	assert.Equal(t, "research.md", a.Name)
	assert.Equal(t, "markdown", a.Type)

	// List by run
	arts, err := s.ListArtifactsByRun(ctx, runID)
	require.NoError(t, err)
	assert.Len(t, arts, 1)
}

func TestListPagination(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		_, err := s.CreatePlan(ctx, store.Plan{Name: "Plan"})
		require.NoError(t, err)
	}

	plans, err := s.ListPlans(ctx, store.ListOpts{Limit: 2})
	require.NoError(t, err)
	assert.Len(t, plans, 2)

	plans, err = s.ListPlans(ctx, store.ListOpts{Limit: 2, Offset: 3})
	require.NoError(t, err)
	assert.Len(t, plans, 2)
}
