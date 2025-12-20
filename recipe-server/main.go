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
	// Get allowed origins from environment variable
	allowedOriginsEnv := os.Getenv("CORS_ALLOWED_ORIGINS")
	
	var corsOptions cors.Options
	
	if allowedOriginsEnv != "" {
		// Split by comma if multiple origins are provided
		allowedOrigins := strings.Split(allowedOriginsEnv, ",")
		// Trim whitespace from each origin
		for i, origin := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(origin)
		}
		corsOptions = cors.Options{
			AllowedOrigins: allowedOrigins,
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Content-Type"},
			AllowCredentials: false,
		}
	} else {
		// Default: Allow all origins for development using AllowedOriginFunc
		// In production, you should set CORS_ALLOWED_ORIGINS to specific origins
		corsOptions = cors.Options{
			AllowedOriginFunc: func(origin string) bool {
				return true // Allow all origins
			},
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Content-Type", "Authorization"},
			AllowCredentials: false,
		}
	}

	c := cors.New(corsOptions)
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
