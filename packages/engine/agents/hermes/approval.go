package hermes

import "github.com/embercore-labs/embercore/packages/engine/plan"

// CheckpointHandler is called at each checkpoint pause.
// Return true to approve and continue, false to reject/pause.
type CheckpointHandler func(step plan.Step, output string) (approved bool, feedback string, err error)

// WithCheckpointHandler sets a custom handler for checkpoint pauses.
// If not set, ExecutePlan pauses the run and returns status "paused".
func (h *Hermes) WithCheckpointHandler(handler CheckpointHandler) *Hermes {
	h.checkpointHandler = handler
	return h
}
