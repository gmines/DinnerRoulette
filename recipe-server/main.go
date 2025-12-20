package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/rs/cors"

	"recipe-server/database"
	"recipe-server/routes"
)

func withCORS(handler http.Handler) http.Handler {
	// Get allowed origins from environment variable or use defaults
	allowedOriginsEnv := os.Getenv("CORS_ALLOWED_ORIGINS")
	var allowedOrigins []string

	if allowedOriginsEnv != "" {
		// Split by comma if multiple origins are provided
		allowedOrigins = strings.Split(allowedOriginsEnv, ",")
		// Trim whitespace from each origin
		for i, origin := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(origin)
		}
	} else {
		// Default origins for local development and Docker
		allowedOrigins = []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
			"http://localhost:8080",
			"http://127.0.0.1:8080",
		}
	}

	c := cors.New(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	})
	return c.Handler(handler)
}

func main() {
	// Initialize database connection
	database.InitDB()
	defer database.CloseDB()

	// Set up HTTP routes
	http.HandleFunc("/ingredients", routes.HandleIngredients)
	http.HandleFunc("/weekly-menu", routes.HandleWeeklyMenu)
	http.HandleFunc("/search-recipes", routes.HandleSearchRecipes)

	// Wrap the default HTTP handler with CORS middleware
	handler := withCORS(http.DefaultServeMux)

	// Start the server
	log.Println("Starting server on :8080...")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
