// Package hermes implements the Embercore execution engine. It takes a
// parsed plan and executes its steps in topological order, pausing at
// checkpoints for human approval when configured to do so.
package hermes

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/plan"
)

// Hermes is the plan execution orchestrator.
type Hermes struct {
	provider           provider.Provider
	hestia             *hestia.Hestia
	logger             *slog.Logger
	checkpointHandler  CheckpointHandler
}

// New creates a Hermes engine instance.
func New(p provider.Provider, h *hestia.Hestia, logger *slog.Logger) *Hermes {
	if logger == nil {
		logger = slog.Default()
	}
	return &Hermes{
		provider: p,
		hestia:   h,
		logger:   logger,
	}
}

// ExecOpts configures plan execution.
type ExecOpts struct {
	AutoApprove bool                   // skip checkpoint pauses
	PlanID      string                 // existing plan ID (if already persisted)
	InputData   map[string]interface{} // runtime inputs
}

// ExecResult is the outcome of an execution.
type ExecResult struct {
	RunID  string
	Status string // "completed", "paused", "failed"
	Steps  []StepResult
	Error  error
}

// StepResult captures the result of a single step execution.
type StepResult struct {
	StepID  string
	Agent   string
	Status  string // "completed", "failed", "skipped"
	Output  string
	Elapsed time.Duration
}

// ExecutePlan runs a plan from the beginning. It creates a Run via Hestia,
// then walks the topologically-sorted layers, executing each step and
// pausing at checkpoints when required.
func (h *Hermes) ExecutePlan(ctx context.Context, spec *plan.Spec, opts ExecOpts) (*ExecResult, error) {
	if h.provider == nil {
		return nil, fmt.Errorf("embercore: provider is required for ExecutePlan")
	}
	if h.hestia == nil {
		return nil, fmt.Errorf("embercore: hestia is required for ExecutePlan")
	}
	if err := plan.Validate(spec); err != nil {
		return nil, fmt.Errorf("hermes: %w", err)
	}

	// Persist or reuse plan.
	planID := opts.PlanID
	if planID == "" {
		yamlBytes, yErr := yaml.Marshal(spec)
		yamlContent := spec.Name
		if yErr == nil {
			yamlContent = string(yamlBytes)
		}
		id, err := h.hestia.SavePlan(ctx, spec.Name, yamlContent, spec.Description)
		if err != nil {
			return nil, fmt.Errorf("hermes: %w", err)
		}
		planID = id
	}

	runID, err := h.hestia.StartRun(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("hermes: %w", err)
	}

	h.logger.Info("starting plan execution", "run_id", runID, "plan", spec.Name)

	handler := h.checkpointHandler
	if opts.AutoApprove {
		handler = func(_ plan.Step, _ string) (bool, string, error) {
			return true, "", nil
		}
	}

	result := h.executeLayers(ctx, runID, spec, handler, nil, nil)
	result.RunID = runID

	// Persist final status.
	finalStatus := result.Status
	if finalStatus == "failed" {
		errMsg := ""
		if result.Error != nil {
			errMsg = result.Error.Error()
		}
		if err := h.hestia.UpdateRunStatus(ctx, runID, "failed", errMsg); err != nil {
			h.logger.Warn("failed to update run status", "status", "failed", "error", err)
		}
	} else if finalStatus == "completed" {
		if err := h.hestia.UpdateRunStatus(ctx, runID, "completed", ""); err != nil {
			h.logger.Warn("failed to update run status", "status", "completed", "error", err)
		}
	} else {
		if err := h.hestia.UpdateRunStatus(ctx, runID, "paused", ""); err != nil {
			h.logger.Warn("failed to update run status", "status", "paused", "error", err)
		}
	}

	return result, nil
}

// ResumePlan resumes a paused run from the last completed checkpoint.
func (h *Hermes) ResumePlan(ctx context.Context, runID string) (*ExecResult, error) {
	if h.provider == nil {
		return nil, fmt.Errorf("embercore: provider is required for ResumePlan")
	}
	if h.hestia == nil {
		return nil, fmt.Errorf("embercore: hestia is required for ResumePlan")
	}
	state, err := h.hestia.ResumeRun(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("hermes: %w", err)
	}

	spec, err := plan.Parse([]byte(state.Plan.YAMLContent))
	if err != nil {
		return nil, fmt.Errorf("hermes: %w", err)
	}

	// Collect already-completed step IDs and their outputs.
	completedSteps := make(map[string]bool)
	priorOutputs := make(map[string]string)
	for _, cp := range state.Checkpoints {
		if cp.Status == "completed" {
			completedSteps[cp.StepID] = true
			priorOutputs[cp.StepID] = cp.OutputData
		}
	}

	handler := h.checkpointHandler

	result := h.executeLayers(ctx, runID, spec, handler, completedSteps, priorOutputs)
	result.RunID = runID

	if result.Status == "completed" {
		if err := h.hestia.UpdateRunStatus(ctx, runID, "completed", ""); err != nil {
			h.logger.Warn("failed to update run status", "status", "completed", "error", err)
		}
	} else if result.Status == "failed" {
		errMsg := ""
		if result.Error != nil {
			errMsg = result.Error.Error()
		}
		if err := h.hestia.UpdateRunStatus(ctx, runID, "failed", errMsg); err != nil {
			h.logger.Warn("failed to update run status", "status", "failed", "error", err)
		}
	}

	return result, nil
}

// executeLayers walks topo-sorted layers and executes steps, skipping those
// already completed. seedOutputs provides prior step outputs for resumed runs.
func (h *Hermes) executeLayers(ctx context.Context, runID string, spec *plan.Spec, handler CheckpointHandler, completedSteps map[string]bool, seedOutputs map[string]string) *ExecResult {
	layers, err := plan.TopoSort(spec.Checkpoints)
	if err != nil {
		return &ExecResult{Status: "failed", Error: fmt.Errorf("hermes: %w", err)}
	}

	priorOutputs := make(map[string]string)
	// Seed priorOutputs from completed checkpoints if resuming.
	for k, v := range seedOutputs {
		priorOutputs[k] = v
	}
	if completedSteps == nil {
		completedSteps = make(map[string]bool)
	}

	var allResults []StepResult

	for _, layer := range layers {
		for _, step := range layer {
			if completedSteps[step.ID] {
				allResults = append(allResults, StepResult{
					StepID: step.ID,
					Agent:  step.Agent,
					Status: "completed",
					Output: priorOutputs[step.ID],
				})
				continue
			}

			sr, execErr := h.executeStep(ctx, runID, step, nil, priorOutputs)
			if execErr != nil {
				sr = &StepResult{
					StepID: step.ID,
					Agent:  step.Agent,
					Status: "failed",
				}
				allResults = append(allResults, *sr)
				return &ExecResult{
					Status: "failed",
					Steps:  allResults,
					Error:  fmt.Errorf("hermes: step %q failed: %w", step.ID, execErr),
				}
			}

			allResults = append(allResults, *sr)
			priorOutputs[step.ID] = sr.Output

			// Checkpoint approval gate.
			if handler != nil {
				approved, feedback, hErr := handler(step, sr.Output)
				if hErr != nil {
					return &ExecResult{
						Status: "failed",
						Steps:  allResults,
						Error:  fmt.Errorf("hermes: checkpoint handler error at step %q: %w", step.ID, hErr),
					}
				}
				if !approved {
					h.logger.Info("checkpoint rejected", "step", step.ID, "feedback", feedback)
					return &ExecResult{
						Status: "paused",
						Steps:  allResults,
					}
				}
			} else {
				// No handler — pause the run.
				h.logger.Info("pausing at checkpoint (no handler)", "step", step.ID)
				return &ExecResult{
					Status: "paused",
					Steps:  allResults,
				}
			}
		}
	}

	return &ExecResult{
		Status: "completed",
		Steps:  allResults,
	}
}
