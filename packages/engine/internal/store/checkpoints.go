package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreateCheckpoint inserts a new checkpoint and returns its generated ID.
func (s *Store) CreateCheckpoint(ctx context.Context, cp Checkpoint) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	now := time.Now().UTC()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO checkpoints (id, plan_id, step_id, agent, status, input_data, output_data, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, cp.PlanID, cp.StepID, cp.Agent, "pending", cp.InputData, cp.OutputData, now,
	)
	if err != nil {
		return "", fmt.Errorf("store: create checkpoint: %w", err)
	}
	return id, nil
}

// GetCheckpoint retrieves a checkpoint by ID.
func (s *Store) GetCheckpoint(ctx context.Context, id string) (*Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var cp Checkpoint
	var approvedAt sql.NullTime
	err := s.db.QueryRowContext(ctx,
		`SELECT id, plan_id, step_id, agent, status, input_data, output_data,
		        approved_by, approved_at, created_at
		 FROM checkpoints WHERE id = ?`, id,
	).Scan(&cp.ID, &cp.PlanID, &cp.StepID, &cp.Agent, &cp.Status,
		&cp.InputData, &cp.OutputData, &cp.ApprovedBy, &approvedAt, &cp.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("store: checkpoint %q not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("store: get checkpoint: %w", err)
	}
	if approvedAt.Valid {
		cp.ApprovedAt = &approvedAt.Time
	}
	return &cp, nil
}

// ListCheckpointsByPlan returns all checkpoints for a plan ordered by creation time.
func (s *Store) ListCheckpointsByPlan(ctx context.Context, planID string) ([]Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, plan_id, step_id, agent, status, input_data, output_data,
		        approved_by, approved_at, created_at
		 FROM checkpoints WHERE plan_id = ? ORDER BY created_at ASC`, planID,
	)
	if err != nil {
		return nil, fmt.Errorf("store: list checkpoints: %w", err)
	}
	defer rows.Close()

	var cps []Checkpoint
	for rows.Next() {
		var cp Checkpoint
		var approvedAt sql.NullTime
		if err := rows.Scan(&cp.ID, &cp.PlanID, &cp.StepID, &cp.Agent, &cp.Status,
			&cp.InputData, &cp.OutputData, &cp.ApprovedBy, &approvedAt, &cp.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: scan checkpoint: %w", err)
		}
		if approvedAt.Valid {
			cp.ApprovedAt = &approvedAt.Time
		}
		cps = append(cps, cp)
	}
	return cps, rows.Err()
}

// UpdateCheckpointStatus changes the status of a checkpoint.
func (s *Store) UpdateCheckpointStatus(ctx context.Context, id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	res, err := s.db.ExecContext(ctx,
		"UPDATE checkpoints SET status = ? WHERE id = ?", status, id,
	)
	if err != nil {
		return fmt.Errorf("store: update checkpoint status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("store: checkpoint %q not found", id)
	}
	return nil
}

// ApproveCheckpoint marks a checkpoint as approved.
func (s *Store) ApproveCheckpoint(ctx context.Context, id, approvedBy string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		"UPDATE checkpoints SET approved_by = ?, approved_at = ? WHERE id = ?",
		approvedBy, now, id,
	)
	if err != nil {
		return fmt.Errorf("store: approve checkpoint: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("store: checkpoint %q not found", id)
	}
	return nil
}
