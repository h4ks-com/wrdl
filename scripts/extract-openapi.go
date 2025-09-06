package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/matheus/wrdl/internal/handlers"
	"github.com/matheus/wrdl/internal/routes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// Create a minimal in-memory database for spec generation
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Create router and API
	router := chi.NewRouter()
	api := humachi.New(router, huma.DefaultConfig("Vocabulary Memorization API", "1.0.0"))

	// Initialize handlers with dummy data
	authHandler := &handlers.AuthHandler{
		DB:        db,
		JWTSecret: "dummy-secret",
	}
	wordHandler := &handlers.WordHandler{
		DB: db,
	}
	langHandler := &handlers.LanguageHandler{
		DB: db,
	}

	// Use the same route registration as main.go - DRY principle
	routes.RegisterRoutes(api, authHandler, wordHandler, langHandler)

	// Get the OpenAPI spec
	spec := api.OpenAPI()

	// Output to file or stdout
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(spec); err != nil {
		log.Fatal("Failed to encode OpenAPI spec:", err)
	}

	fmt.Fprintf(os.Stderr, "OpenAPI spec extracted successfully\n")
}
