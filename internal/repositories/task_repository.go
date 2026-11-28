package repositories

import (
	"context"
	"database/sql"

	"task-api/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type TaskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

func (repo *TaskRepository) GetAll(ctx context.Context) ([]domain.Task, error) {
	tasks := make([]domain.Task, 0)
	if err := repo.db.SelectContext(ctx, &tasks, `
		SELECT id, title, COALESCE(description, '') AS description,
			completed, created_at, updated_at
		FROM tasks
		ORDER BY id
	`); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (repo *TaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var task domain.Task
	if err := repo.db.GetContext(ctx, &task, `
		SELECT id, title, COALESCE(description, '') AS description,
			completed, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`, id); err != nil {
		return nil, err
	}

	return &task, nil
}

func (repo *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	return repo.db.QueryRowxContext(ctx, `
		INSERT INTO tasks (id, title, description)
		VALUES ($1, $2, $3)
		RETURNING completed, created_at, updated_at
	`, task.ID, task.Title, task.Description).Scan(
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
}

func (repo *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
	return repo.db.QueryRowxContext(ctx, `
		UPDATE tasks
		SET title = $1, description = $2, completed = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING updated_at
	`, task.Title, task.Description, task.Completed, task.ID).Scan(&task.UpdatedAt)
}

func (repo *TaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := repo.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
