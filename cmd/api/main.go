package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"

	"task-api/internal/database"
	"task-api/internal/handlers"
	"task-api/internal/repositories"
	"task-api/internal/routes"
	"task-api/internal/services"
)

func main() {

	if err := loadEnvironment(); err != nil {
		log.Fatal(err)
	}

	db, err := database.ConnectPostgres()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	if err := database.Initialize(db); err != nil {
		log.Fatal("Database initialization failed:", err)
	}

	// Dependency injection
	taskRepository := repositories.NewTaskRepository(db)

	taskService := services.NewTaskService(taskRepository)

	taskHandler := handlers.NewTaskHandler(taskService)

	// Register routes
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"healthy"}`))
	})

	routes.RegisterTaskRoutes(mux, taskHandler)

	log.Println("Go API running on port 8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func loadEnvironment() error {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	envFile := ".env"
	if appEnv != "" {
		if strings.ContainsAny(appEnv, `/\`) {
			return fmt.Errorf("APP_ENV must not contain path separators")
		}
		envFile = ".env." + appEnv
	}

	if err := godotenv.Load(envFile); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("%s not found; using process environment variables", envFile)
			return nil
		}
		return fmt.Errorf("load %s: %w", envFile, err)
	}

	log.Printf("Loaded environment from %s", envFile)
	return nil
}
