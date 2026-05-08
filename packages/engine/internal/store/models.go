package store

import "time"

// Plan represents a marketing plan with its YAML definition.
type Plan struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SourceBrief string    `json:"source_brief"`
	YAMLContent string    `json:"yaml_content"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Checkpoint represents a human-review gate within a plan.
type Checkpoint struct {
	ID         string     `json:"id"`
	PlanID     string     `json:"plan_id"`
	StepID     string     `json:"step_id"`
	Agent      string     `json:"agent"`
	Status     string     `json:"status"`
	InputData  string     `json:"input_data"`
	OutputData string     `json:"output_data"`
	ApprovedBy string     `json:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Run tracks a single execution of a plan.
type Run struct {
	ID          string     `json:"id"`
	PlanID      string     `json:"plan_id"`
	Status      string     `json:"status"`
	CurrentStep string     `json:"current_step"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Error       string     `json:"error"`
}

// Artifact stores outputs produced during a run.
type Artifact struct {
	ID           string    `json:"id"`
	RunID        string    `json:"run_id"`
	CheckpointID string    `json:"checkpoint_id"`
	Type         string    `json:"type"`
	Name         string    `json:"name"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
}

// RunState is the composite view returned by GetRunState.
type RunState struct {
	Run         Run          `json:"run"`
	Plan        Plan         `json:"plan"`
	Checkpoints []Checkpoint `json:"checkpoints"`
	Artifacts   []Artifact   `json:"artifacts"`
}

// ListOpts provides filtering and pagination for list queries.
type ListOpts struct {
	Status string `json:"status,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
}
