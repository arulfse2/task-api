package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"task-api/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

func Initialize(db *sqlx.DB) error {
	ctx := context.Background()
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin database initialization: %w", err)
	}
	defer tx.Rollback()

	var hasTable bool
	if err := tx.GetContext(ctx, &hasTable, `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = current_schema()
				AND table_name = 'tasks'
		)
	`); err != nil {
		return fmt.Errorf("check tasks table: %w", err)
	}

	if hasTable {
		var idType string
		err := tx.GetContext(ctx, &idType, `
			SELECT udt_name
			FROM information_schema.columns
			WHERE table_schema = current_schema()
				AND table_name = 'tasks'
				AND column_name = 'id'
		`)
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("inspect task ID column: %w", err)
		}
		if err == sql.ErrNoRows || idType != "uuid" {
			log.Println("Resetting tasks table to migrate integer IDs to UUIDs")
			if _, err := tx.ExecContext(ctx, `DROP TABLE tasks`); err != nil {
				return fmt.Errorf("reset tasks table for UUID IDs: %w", err)
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS tasks (
			id UUID PRIMARY KEY,
			title VARCHAR(255) NOT NULL,
			description TEXT,
			completed BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return fmt.Errorf("create tasks table: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `LOCK TABLE tasks IN EXCLUSIVE MODE`); err != nil {
		return fmt.Errorf("lock tasks table before seeding: %w", err)
	}

	var taskCount int64
	if err := tx.GetContext(ctx, &taskCount, `SELECT COUNT(*) FROM tasks`); err != nil {
		return fmt.Errorf("count tasks before seeding: %w", err)
	}
	if taskCount == 0 {
		tasks := []domain.Task{
			{ID: uuid.New(), Title: "Set up the project", Description: "Review the API structure and configuration"},
			{ID: uuid.New(), Title: "Create your first task", Description: "Use POST /tasks to add a task"},
			{ID: uuid.New(), Title: "Explore the task API", Description: "Try listing, updating, and deleting tasks"},
		}
		for _, task := range tasks {
			if _, err := tx.ExecContext(
				ctx,
				`INSERT INTO tasks (id, title, description) VALUES ($1, $2, $3)`,
				task.ID,
				task.Title,
				task.Description,
			); err != nil {
				return fmt.Errorf("seed task %q: %w", task.Title, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit database initialization: %w", err)
	}
	return nil
}
