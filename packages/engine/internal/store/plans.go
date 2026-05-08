package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreatePlan inserts a new plan and returns its generated ID.
func (s *Store) CreatePlan(ctx context.Context, p Plan) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	now := time.Now().UTC()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO plans (id, name, description, source_brief, yaml_content, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, p.Name, p.Description, p.SourceBrief, p.YAMLContent, "draft", now, now,
	)
	if err != nil {
		return "", fmt.Errorf("store: create plan: %w", err)
	}
	return id, nil
}

// GetPlan retrieves a plan by ID.
func (s *Store) GetPlan(ctx context.Context, id string) (*Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var p Plan
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, source_brief, yaml_content, status, created_at, updated_at
		 FROM plans WHERE id = ?`, id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.SourceBrief, &p.YAMLContent, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("store: plan %q not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("store: get plan: %w", err)
	}
	return &p, nil
}

// ListPlans returns plans matching the given options.
func (s *Store) ListPlans(ctx context.Context, opts ListOpts) ([]Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	query := "SELECT id, name, description, source_brief, yaml_content, status, created_at, updated_at FROM plans"
	var args []any

	if opts.Status != "" {
		query += " WHERE status = ?"
		args = append(args, opts.Status)
	}

	query += " ORDER BY created_at DESC"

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
		return nil, fmt.Errorf("store: list plans: %w", err)
	}
	defer rows.Close()

	var plans []Plan
	for rows.Next() {
		var p Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.SourceBrief, &p.YAMLContent, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("store: scan plan: %w", err)
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

// UpdatePlanStatus changes the status of a plan.
func (s *Store) UpdatePlanStatus(ctx context.Context, id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	res, err := s.db.ExecContext(ctx,
		"UPDATE plans SET status = ?, updated_at = ? WHERE id = ?",
		status, time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("store: update plan status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("store: plan %q not found", id)
	}
	return nil
}
