package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"

	"taller-code-challenge-ltk/business/usecase"
	"taller-code-challenge-ltk/infrastructure/database"
	"taller-code-challenge-ltk/infrastructure/handlers"
)

func main() {
	db, err := setupDatabase()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	eventsRepo := database.NewEventsRepository(db)
	eventsUsecase := usecase.NewEventsUsecase(eventsRepo)
	eventsHandler := handlers.NewEventsHandler(eventsUsecase)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /events", eventsHandler.Create)
	mux.HandleFunc("GET /events", eventsHandler.GetAll)
	mux.HandleFunc("GET /events/{id}", eventsHandler.GetByID)

	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func setupDatabase() (*sql.DB, error) {
	port, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))
	cfg := database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     port,
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "events_db"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}
	return database.NewPostgresConnection(cfg)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
