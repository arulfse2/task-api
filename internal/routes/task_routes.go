package routes

import (
	"net/http"
	"task-api/internal/handlers"
)

func RegisterTaskRoutes(mux *http.ServeMux, taskHandler *handlers.TaskHandler) {
	mux.HandleFunc("GET /tasks", taskHandler.GetAll)

	mux.HandleFunc("GET /tasks/{id}", taskHandler.GetByID)

	mux.HandleFunc("POST /tasks", taskHandler.Create)

	mux.HandleFunc("PUT /tasks/{id}", taskHandler.Update)

	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.Delete)
}
