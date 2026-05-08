package store

import (
	"database/sql"
	"fmt"
	"log"
)

// migration holds a versioned DDL script.
type migration struct {
	Version     int
	Description string
	SQL         string
}

var migrations = []migration{
	{
		Version:     1,
		Description: "create core tables",
		SQL: `
CREATE TABLE plans (
	id           TEXT PRIMARY KEY,
	name         TEXT NOT NULL,
	description  TEXT NOT NULL DEFAULT '',
	source_brief TEXT NOT NULL DEFAULT '',
	yaml_content TEXT NOT NULL DEFAULT '',
	status       TEXT NOT NULL DEFAULT 'draft'
	                  CHECK (status IN ('draft','active','completed','failed')),
	created_at   DATETIME NOT NULL,
	updated_at   DATETIME NOT NULL
);

CREATE TABLE checkpoints (
	id          TEXT PRIMARY KEY,
	plan_id     TEXT NOT NULL REFERENCES plans(id),
	step_id     TEXT NOT NULL DEFAULT '',
	agent       TEXT NOT NULL DEFAULT '',
	status      TEXT NOT NULL DEFAULT 'pending'
	                 CHECK (status IN ('pending','running','completed','failed','skipped')),
	input_data  TEXT NOT NULL DEFAULT '',
	output_data TEXT NOT NULL DEFAULT '',
	approved_by TEXT NOT NULL DEFAULT '',
	approved_at DATETIME,
	created_at  DATETIME NOT NULL
);
CREATE INDEX idx_checkpoints_plan_id ON checkpoints(plan_id);

CREATE TABLE runs (
	id           TEXT PRIMARY KEY,
	plan_id      TEXT NOT NULL REFERENCES plans(id),
	status       TEXT NOT NULL DEFAULT 'pending'
	                  CHECK (status IN ('pending','running','paused','completed','failed')),
	current_step TEXT NOT NULL DEFAULT '',
	started_at   DATETIME,
	completed_at DATETIME,
	error        TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_runs_plan_id ON runs(plan_id);

CREATE TABLE artifacts (
	id            TEXT PRIMARY KEY,
	run_id        TEXT NOT NULL REFERENCES runs(id),
	checkpoint_id TEXT NOT NULL DEFAULT '' REFERENCES checkpoints(id),
	type          TEXT NOT NULL DEFAULT '',
	name          TEXT NOT NULL DEFAULT '',
	content       TEXT NOT NULL DEFAULT '',
	created_at    DATETIME NOT NULL
);
CREATE INDEX idx_artifacts_run_id        ON artifacts(run_id);
CREATE INDEX idx_artifacts_checkpoint_id ON artifacts(checkpoint_id);
`,
	},
}

// runMigrations ensures the migrations table exists and applies any pending
// migrations inside a transaction.
func runMigrations(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			version     INTEGER PRIMARY KEY,
			description TEXT    NOT NULL,
			applied_at  DATETIME NOT NULL
		)
	`); err != nil {
		return fmt.Errorf("store: create migrations table: %w", err)
	}

	for _, m := range migrations {
		var exists int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM migrations WHERE version = ?", m.Version,
		).Scan(&exists); err != nil {
			return fmt.Errorf("store: check migration %d: %w", m.Version, err)
		}
		if exists > 0 {
			continue
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("store: begin migration %d: %w", m.Version, err)
		}
		defer func() {
			if rbErr := tx.Rollback(); rbErr != nil && rbErr != sql.ErrTxDone {
				log.Printf("store: rollback migration %d: %v", m.Version, rbErr)
			}
		}()

		if _, err := tx.Exec(m.SQL); err != nil {
			return fmt.Errorf("store: apply migration %d (%s): %w", m.Version, m.Description, err)
		}

		if _, err := tx.Exec(
			"INSERT INTO migrations (version, description, applied_at) VALUES (?, ?, datetime('now'))",
			m.Version, m.Description,
		); err != nil {
			return fmt.Errorf("store: record migration %d: %w", m.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("store: commit migration %d: %w", m.Version, err)
		}
	}

	return nil
}
