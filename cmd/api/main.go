package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/matheus/wrdl/internal/db"
	"github.com/matheus/wrdl/internal/handlers"
	authmiddleware "github.com/matheus/wrdl/internal/middleware"
	"github.com/matheus/wrdl/internal/routes"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get configuration from environment
	dbPath := getEnv("DB_PATH", "./data/wrdl.db")
	jwtSecret := getEnv("JWT_SECRET", "your-super-secret-jwt-key")
	port := getEnv("PORT", "8080")
	corsOrigins := getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173")

	// Ensure data directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatal("Failed to create data directory:", err)
	}

	// Initialize database
	database, err := db.Init(dbPath)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Create router
	router := chi.NewRouter()

	// Add middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.RealIP)
	router.Use(middleware.RequestID)

	// CORS middleware
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", corsOrigins)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// Auth middleware
	router.Use(authmiddleware.AuthMiddleware(database, jwtSecret))

	// Create Huma API
	api := humachi.New(router, huma.DefaultConfig("Vocabulary Memorization API", "1.0.0"))

	// Initialize handlers
	authHandler := &handlers.AuthHandler{
		DB:        database,
		JWTSecret: jwtSecret,
	}
	wordHandler := &handlers.WordHandler{
		DB: database,
	}
	langHandler := &handlers.LanguageHandler{
		DB: database,
	}

	// Register all routes using shared function
	routes.RegisterRoutes(api, authHandler, wordHandler, langHandler)

	fmt.Printf("Starting server on port %s\n", port)
	fmt.Printf("OpenAPI JSON available at: http://localhost:%s/openapi.json\n", port)
	fmt.Printf("API Documentation available at: http://localhost:%s/docs\n", port)

	log.Fatal(http.ListenAndServe(":"+port, router))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
