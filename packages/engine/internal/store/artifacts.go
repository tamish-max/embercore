package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreateArtifact inserts a new artifact and returns its generated ID.
func (s *Store) CreateArtifact(ctx context.Context, a Artifact) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	now := time.Now().UTC()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO artifacts (id, run_id, checkpoint_id, type, name, content, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, a.RunID, a.CheckpointID, a.Type, a.Name, a.Content, now,
	)
	if err != nil {
		return "", fmt.Errorf("store: create artifact: %w", err)
	}
	return id, nil
}

// GetArtifact retrieves an artifact by ID.
func (s *Store) GetArtifact(ctx context.Context, id string) (*Artifact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var a Artifact
	err := s.db.QueryRowContext(ctx,
		`SELECT id, run_id, checkpoint_id, type, name, content, created_at
		 FROM artifacts WHERE id = ?`, id,
	).Scan(&a.ID, &a.RunID, &a.CheckpointID, &a.Type, &a.Name, &a.Content, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("store: artifact %q not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("store: get artifact: %w", err)
	}
	return &a, nil
}

// ListArtifactsByRun returns all artifacts for a run ordered by creation time.
func (s *Store) ListArtifactsByRun(ctx context.Context, runID string) ([]Artifact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_id, checkpoint_id, type, name, content, created_at
		 FROM artifacts WHERE run_id = ? ORDER BY created_at ASC`, runID,
	)
	if err != nil {
		return nil, fmt.Errorf("store: list artifacts: %w", err)
	}
	defer rows.Close()

	var artifacts []Artifact
	for rows.Next() {
		var a Artifact
		if err := rows.Scan(&a.ID, &a.RunID, &a.CheckpointID, &a.Type, &a.Name, &a.Content, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: scan artifact: %w", err)
		}
		artifacts = append(artifacts, a)
	}
	return artifacts, rows.Err()
}
