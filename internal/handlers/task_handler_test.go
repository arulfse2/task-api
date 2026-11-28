package handlers_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"task-api/internal/domain"
	"task-api/internal/handlers"
	"task-api/internal/routes"
	"task-api/internal/services"

	"github.com/google/uuid"
)

func TestTaskRoutesCRUD(t *testing.T) {
	handler, _ := newTaskAPI()

	createResponse := performRequest(handler, http.MethodPost, "/tasks", `{"title":"  Learn Go  ","description":"  Build an API  "}`)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /tasks status = %d, want %d; body: %s", createResponse.Code, http.StatusCreated, createResponse.Body)
	}

	var created domain.Task
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("created task has an empty UUID")
	}
	if created.Title != "Learn Go" || created.Description != "Build an API" {
		t.Fatalf("created task has untrimmed fields: %+v", created)
	}

	getResponse := performRequest(handler, http.MethodGet, "/tasks/"+created.ID.String(), "")
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET /tasks/{id} status = %d, want %d", getResponse.Code, http.StatusOK)
	}

	updateResponse := performRequest(handler, http.MethodPut, "/tasks/"+created.ID.String(), `{"title":"Learn GORM","description":"Migrate the API","completed":true}`)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /tasks/{id} status = %d, want %d; body: %s", updateResponse.Code, http.StatusOK, updateResponse.Body)
	}

	var updated domain.Task
	if err := json.NewDecoder(updateResponse.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated task: %v", err)
	}
	if updated.ID != created.ID || updated.Title != "Learn GORM" || !updated.Completed {
		t.Fatalf("updated task = %+v", updated)
	}

	listResponse := performRequest(handler, http.MethodGet, "/tasks", "")
	if listResponse.Code != http.StatusOK {
		t.Fatalf("GET /tasks status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	var tasks []domain.Task
	if err := json.NewDecoder(listResponse.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode task list: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != created.ID {
		t.Fatalf("task list = %+v, want the created task", tasks)
	}

	deleteResponse := performRequest(handler, http.MethodDelete, "/tasks/"+created.ID.String(), "")
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /tasks/{id} status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}

	missingResponse := performRequest(handler, http.MethodGet, "/tasks/"+created.ID.String(), "")
	if missingResponse.Code != http.StatusNotFound {
		t.Fatalf("GET deleted task status = %d, want %d", missingResponse.Code, http.StatusNotFound)
	}
}

func TestTaskRoutesRejectInvalidUUID(t *testing.T) {
	handler, _ := newTaskAPI()

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/tasks/not-a-uuid"},
		{method: http.MethodPut, path: "/tasks/not-a-uuid", body: `{"title":"Updated"}`},
		{method: http.MethodDelete, path: "/tasks/not-a-uuid"},
	}
	for _, test := range tests {
		t.Run(test.method, func(t *testing.T) {
			response := performRequest(handler, test.method, test.path, test.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	handler, _ := newTaskAPI()

	response := performRequest(handler, http.MethodPost, "/tasks", `{"title":"   "}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST /tasks status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func newTaskAPI() (http.Handler, *memoryTaskRepository) {
	repository := &memoryTaskRepository{tasks: make(map[uuid.UUID]domain.Task)}
	service := services.NewTaskService(repository)
	taskHandler := handlers.NewTaskHandler(service)

	mux := http.NewServeMux()
	routes.RegisterTaskRoutes(mux, taskHandler)
	return mux, repository
}

func performRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

type memoryTaskRepository struct {
	tasks map[uuid.UUID]domain.Task
}

func (repo *memoryTaskRepository) GetAll(context.Context) ([]domain.Task, error) {
	tasks := make([]domain.Task, 0, len(repo.tasks))
	for _, task := range repo.tasks {
		tasks = append(tasks, task)
	}
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID.String() < tasks[j].ID.String()
	})
	return tasks, nil
}

func (repo *memoryTaskRepository) GetByID(_ context.Context, id uuid.UUID) (*domain.Task, error) {
	task, ok := repo.tasks[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return &task, nil
}

func (repo *memoryTaskRepository) Create(_ context.Context, task *domain.Task) error {
	now := time.Now()
	task.CreatedAt = now
	task.UpdatedAt = now
	repo.tasks[task.ID] = *task
	return nil
}

func (repo *memoryTaskRepository) Update(_ context.Context, task *domain.Task) error {
	existing, ok := repo.tasks[task.ID]
	if !ok {
		return sql.ErrNoRows
	}
	task.CreatedAt = existing.CreatedAt
	task.UpdatedAt = time.Now()
	repo.tasks[task.ID] = *task
	return nil
}

func (repo *memoryTaskRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := repo.tasks[id]; !ok {
		return sql.ErrNoRows
	}
	delete(repo.tasks, id)
	return nil
}
