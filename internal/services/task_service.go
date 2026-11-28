package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"task-api/internal/domain"

	"github.com/google/uuid"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository interface {
	GetAll(ctx context.Context) ([]domain.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	Create(ctx context.Context, task *domain.Task) error
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type TaskService struct {
	repository TaskRepository
}

func NewTaskService(repo TaskRepository) *TaskService {
	return &TaskService{
		repository: repo,
	}
}

func (s *TaskService) GetAll(
	ctx context.Context,
) ([]domain.Task, error) {

	return s.repository.GetAll(ctx)
}

func (s *TaskService) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Task, error) {

	task, err := s.repository.GetByID(ctx, id)

	if errors.Is(err, ErrTaskNotFound) {
		return nil, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTaskNotFound
	}

	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) Create(
	ctx context.Context,
	request domain.CreateTaskRequest,
) (*domain.Task, error) {

	title := strings.TrimSpace(request.Title)

	if title == "" {
		return nil, errors.New("title is required")
	}

	if len(title) > 200 {
		return nil, errors.New("title cannot exceed 200 characters")
	}

	task := &domain.Task{
		ID:          uuid.New(),
		Title:       title,
		Description: strings.TrimSpace(request.Description),
		Completed:   false,
	}

	err := s.repository.Create(ctx, task)

	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) Update(
	ctx context.Context,
	id uuid.UUID,
	request domain.UpdateTaskRequest,
) (*domain.Task, error) {

	var titleStr string
	if request.Title != nil {
		titleStr = strings.TrimSpace(*request.Title)
	}

	title := titleStr
	if title == "" {
		return nil, errors.New("title is required")
	}

	if len(title) > 200 {
		return nil, errors.New("title cannot exceed 200 characters")
	}

	var description string
	if request.Description != nil {
		description = strings.TrimSpace(*request.Description)
	}

	var completed bool
	if request.Completed != nil {
		completed = *request.Completed
	}

	task := &domain.Task{
		ID:          id,
		Title:       title,
		Description: description,
		Completed:   completed,
	}

	err := s.repository.Update(ctx, task)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {

	err := s.repository.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTaskNotFound
	}
	return err
}
