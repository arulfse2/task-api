package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"task-api/internal/database"
	"task-api/internal/handlers"
	"task-api/internal/repositories"
	"task-api/internal/services"
)

func main() {

	// Load .env file (ignore error in production if relying on real OS env vars)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	db, err := database.ConnectPostgres()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	// Dependency injection
	taskRepository := repositories.NewTaskRepository(db)

	taskService := services.NewTaskService(taskRepository)

	taskHandler := handlers.NewTaskHandler(taskService)

	// Register routes
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"healthy"}`))
	})

	mux.HandleFunc("GET /tasks", taskHandler.GetAll)

	mux.HandleFunc("GET /tasks/{id}", taskHandler.GetByID)

	mux.HandleFunc("POST /tasks", taskHandler.Create)

	mux.HandleFunc("PUT /tasks/{id}", taskHandler.Update)

	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.Delete)

	log.Println("Go API running on port 8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
