// Package hestia provides the memory agent for Embercore. It wraps the
// SQLite store with higher-level workflows for plan management, run
// execution tracking, and checkpoint-based resume.
package hestia

import (
	"context"
	"fmt"

	"github.com/embercore-labs/embercore/packages/engine/internal/store"
)

// Hestia is the memory agent — a thin wrapper composing store operations
// into common workflow patterns.
type Hestia struct {
	*store.Store
}

// New creates a Hestia instance backed by a SQLite database at dbPath.
func New(dbPath string) (*Hestia, error) {
	s, err := store.New(dbPath)
	if err != nil {
		return nil, fmt.Errorf("hestia: %w", err)
	}
	return &Hestia{Store: s}, nil
}

// SavePlan creates a plan with initial metadata.
func (h *Hestia) SavePlan(ctx context.Context, name, yamlContent, brief string) (string, error) {
	id, err := h.CreatePlan(ctx, store.Plan{
		Name:        name,
		YAMLContent: yamlContent,
		SourceBrief: brief,
	})
	if err != nil {
		return "", fmt.Errorf("hestia: save plan: %w", err)
	}
	return id, nil
}

// StartRun creates a new run for the given plan and sets the plan to active.
func (h *Hestia) StartRun(ctx context.Context, planID string) (string, error) {
	if err := h.UpdatePlanStatus(ctx, planID, "active"); err != nil {
		return "", fmt.Errorf("hestia: start run: %w", err)
	}

	runID, err := h.CreateRun(ctx, store.Run{PlanID: planID})
	if err != nil {
		return "", fmt.Errorf("hestia: start run: %w", err)
	}

	if err := h.UpdateRunStatus(ctx, runID, "running", ""); err != nil {
		return "", fmt.Errorf("hestia: start run: %w", err)
	}

	return runID, nil
}

// RecordCheckpoint creates a completed checkpoint for a run.
func (h *Hestia) RecordCheckpoint(ctx context.Context, runID, stepID, agent, output string) error {
	run, err := h.GetRun(ctx, runID)
	if err != nil {
		return fmt.Errorf("hestia: record checkpoint: %w", err)
	}

	cpID, err := h.CreateCheckpoint(ctx, store.Checkpoint{
		PlanID:     run.PlanID,
		StepID:     stepID,
		Agent:      agent,
		OutputData: output,
	})
	if err != nil {
		return fmt.Errorf("hestia: record checkpoint: %w", err)
	}

	if err := h.UpdateCheckpointStatus(ctx, cpID, "completed"); err != nil {
		return fmt.Errorf("hestia: record checkpoint: %w", err)
	}

	if err := h.UpdateRunStatus(ctx, runID, "running", stepID); err != nil {
		return fmt.Errorf("hestia: record checkpoint: %w", err)
	}

	return nil
}

// GetRunState returns the full state tree for a run: the run itself,
// its plan, all checkpoints, and all artifacts.
func (h *Hestia) GetRunState(ctx context.Context, runID string) (*store.RunState, error) {
	run, err := h.GetRun(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("hestia: get run state: %w", err)
	}

	plan, err := h.GetPlan(ctx, run.PlanID)
	if err != nil {
		return nil, fmt.Errorf("hestia: get run state: %w", err)
	}

	cps, err := h.ListCheckpointsByPlan(ctx, run.PlanID)
	if err != nil {
		return nil, fmt.Errorf("hestia: get run state: %w", err)
	}

	arts, err := h.ListArtifactsByRun(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("hestia: get run state: %w", err)
	}

	return &store.RunState{
		Run:         *run,
		Plan:        *plan,
		Checkpoints: cps,
		Artifacts:   arts,
	}, nil
}

// ResumeRun finds the last completed checkpoint and returns the state
// needed to resume execution from that point.
func (h *Hestia) ResumeRun(ctx context.Context, runID string) (*store.RunState, error) {
	state, err := h.GetRunState(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("hestia: resume run: %w", err)
	}

	// Find the last completed checkpoint to set the current step.
	lastStep := ""
	for _, cp := range state.Checkpoints {
		if cp.Status == "completed" {
			lastStep = cp.StepID
		}
	}

	if err := h.UpdateRunStatus(ctx, runID, "running", lastStep); err != nil {
		return nil, fmt.Errorf("hestia: resume run: %w", err)
	}

	// Re-fetch to get updated run state.
	return h.GetRunState(ctx, runID)
}
