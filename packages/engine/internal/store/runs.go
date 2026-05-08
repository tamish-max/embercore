package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// StartRunAtomic sets the plan to active and creates a run in "running" status,
// all within a single transaction.
func (s *Store) StartRunAtomic(ctx context.Context, planID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("store: begin start-run tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // committed below on success

	now := time.Now().UTC()

	res, err := tx.ExecContext(ctx,
		"UPDATE plans SET status = ?, updated_at = ? WHERE id = ?",
		"active", now, planID,
	)
	if err != nil {
		return "", fmt.Errorf("store: update plan status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return "", fmt.Errorf("store: plan %q not found", planID)
	}

	runID := uuid.New().String()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO runs (id, plan_id, status, current_step, started_at)
		 VALUES (?, ?, ?, ?, ?)`,
		runID, planID, "running", "", now,
	)
	if err != nil {
		return "", fmt.Errorf("store: create run: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("store: commit start-run tx: %w", err)
	}
	return runID, nil
}

// CreateRun inserts a new run and returns its generated ID.
func (s *Store) CreateRun(ctx context.Context, r Run) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	now := time.Now().UTC()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO runs (id, plan_id, status, current_step, started_at)
		 VALUES (?, ?, ?, ?, ?)`,
		id, r.PlanID, "pending", r.CurrentStep, now,
	)
	if err != nil {
		return "", fmt.Errorf("store: create run: %w", err)
	}
	return id, nil
}

// GetRun retrieves a run by ID.
func (s *Store) GetRun(ctx context.Context, id string) (*Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.getRun(ctx, id)
}

func (s *Store) getRun(ctx context.Context, id string) (*Run, error) {
	var r Run
	var startedAt, completedAt sql.NullTime
	err := s.db.QueryRowContext(ctx,
		`SELECT id, plan_id, status, current_step, started_at, completed_at, error
		 FROM runs WHERE id = ?`, id,
	).Scan(&r.ID, &r.PlanID, &r.Status, &r.CurrentStep, &startedAt, &completedAt, &r.Error)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("store: run %q not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("store: get run: %w", err)
	}
	if startedAt.Valid {
		r.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		r.CompletedAt = &completedAt.Time
	}
	return &r, nil
}

// GetLatestRun returns the most recent run for a plan.
func (s *Store) GetLatestRun(ctx context.Context, planID string) (*Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var r Run
	var startedAt, completedAt sql.NullTime
	err := s.db.QueryRowContext(ctx,
		`SELECT id, plan_id, status, current_step, started_at, completed_at, error
		 FROM runs WHERE plan_id = ? ORDER BY started_at DESC LIMIT 1`, planID,
	).Scan(&r.ID, &r.PlanID, &r.Status, &r.CurrentStep, &startedAt, &completedAt, &r.Error)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("store: no runs for plan %q", planID)
	}
	if err != nil {
		return nil, fmt.Errorf("store: get latest run: %w", err)
	}
	if startedAt.Valid {
		r.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		r.CompletedAt = &completedAt.Time
	}
	return &r, nil
}

// UpdateRunStatus updates a run's status and current step.
func (s *Store) UpdateRunStatus(ctx context.Context, id, status, currentStep string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	q := "UPDATE runs SET status = ?, current_step = ?"
	args := []any{status, currentStep}

	if status == "completed" || status == "failed" {
		q += ", completed_at = ?"
		args = append(args, time.Now().UTC())
	}

	q += " WHERE id = ?"
	args = append(args, id)

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("store: update run status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("store: run %q not found", id)
	}
	return nil
}

// ListRuns returns runs matching the given options.
func (s *Store) ListRuns(ctx context.Context, opts ListOpts) ([]Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	query := "SELECT id, plan_id, status, current_step, started_at, completed_at, error FROM runs"
	var args []any

	if opts.Status != "" {
		query += " WHERE status = ?"
		args = append(args, opts.Status)
	}

	query += " ORDER BY started_at DESC"

	if opts.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, opts.Limit)
	}
	if opts.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, opts.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list runs: %w", err)
	}
	defer rows.Close()

	var runs []Run
	for rows.Next() {
		var r Run
		var startedAt, completedAt sql.NullTime
		if err := rows.Scan(&r.ID, &r.PlanID, &r.Status, &r.CurrentStep, &startedAt, &completedAt, &r.Error); err != nil {
			return nil, fmt.Errorf("store: scan run: %w", err)
		}
		if startedAt.Valid {
			r.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			r.CompletedAt = &completedAt.Time
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}
