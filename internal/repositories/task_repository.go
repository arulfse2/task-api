package repositories

import (
	"context"
	"database/sql"

	"task-api/internal/domain"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

// GET ALL TASKS
func (repo *TaskRepository) GetAll(
	ctx context.Context,
) ([]domain.Task, error) {

	rows, err := repo.db.QueryContext(
		ctx,
		`SELECT id, title, description, completed, created_at
         FROM tasks ORDER BY id`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tasks := []domain.Task{}

	for rows.Next() {

		var task domain.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// GET TASK BY ID
func (repo *TaskRepository) GetByID(
	ctx context.Context,
	id int,
) (*domain.Task, error) {

	var task domain.Task

	err := repo.db.QueryRowContext(
		ctx,
		`SELECT id, title, description, completed, created_at
         FROM tasks WHERE id = $1`,
		id,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// CREATE TASK
func (repo *TaskRepository) Create(
	ctx context.Context,
	task *domain.Task,
) error {

	return repo.db.QueryRowContext(
		ctx,
		`INSERT INTO tasks (title, description)
         VALUES ($1, $2)
         RETURNING id, completed, created_at`,
		task.Title,
		task.Description,
	).Scan(
		&task.ID,
		&task.Completed,
		&task.CreatedAt,
	)
}

// UPDATE TASK
func (repo *TaskRepository) Update(
	ctx context.Context,
	task *domain.Task,
) error {

	result, err := repo.db.ExecContext(
		ctx,
		`UPDATE tasks
         SET title = $1, description = $2, completed = $3
         WHERE id = $4`,
		task.Title,
		task.Description,
		task.Completed,
		task.ID,
	)

	if err != nil {
		return err
	}

	count, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// DELETE TASK
func (repo *TaskRepository) Delete(
	ctx context.Context,
	id int,
) error {

	result, err := repo.db.ExecContext(
		ctx,
		`DELETE FROM tasks WHERE id = $1`,
		id,
	)

	if err != nil {
		return err
	}

	count, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}
