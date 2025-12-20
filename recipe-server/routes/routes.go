package routes

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"recipe-server/database"
	"recipe-server/models"
	"recipe-server/services"
	"time"
)

func HandleIngredients(w http.ResponseWriter, r *http.Request) {
	// Log incoming request for debugging
	log.Printf("HandleIngredients: Method=%s, Path=%s, Origin=%s", r.Method, r.URL.Path, r.Header.Get("Origin"))
	
	// Add CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		// Handle preflight request
		log.Println("HandleIngredients: Handling OPTIONS preflight request")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == http.MethodPost {
		// Add a new ingredient
		var ingredient models.Ingredient
		if err := json.NewDecoder(r.Body).Decode(&ingredient); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		ingredient.AddedDate = time.Now()

		query := "INSERT INTO Ingredients (Name, AddedDate) VALUES (?, ?)"
		result, err := database.GetDB().Exec(query, ingredient.Name, ingredient.AddedDate)
		if err != nil {
			log.Printf("HandleIngredients POST: Database error: %v", err)
			http.Error(w, "Failed to add ingredient", http.StatusInternalServerError)
			return
		}
		log.Printf("HandleIngredients POST: Successfully added ingredient: %s", ingredient.Name)

		// Get the inserted ID
		id, err := result.LastInsertId()
		if err != nil {
			http.Error(w, "Failed to get ingredient ID", http.StatusInternalServerError)
			return
		}
		ingredient.ID = int(id)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(ingredient)
	} else if r.Method == http.MethodGet {
		// Retrieve all ingredients
		rows, err := database.GetDB().Query("SELECT ID, Name, AddedDate FROM Ingredients")
		if err != nil {
			http.Error(w, "Failed to retrieve ingredients", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var ingredients []models.Ingredient
		for rows.Next() {
			var ingredient models.Ingredient
			if err := rows.Scan(&ingredient.ID, &ingredient.Name, &ingredient.AddedDate); err != nil {
				http.Error(w, "Error scanning ingredients", http.StatusInternalServerError)
				return
			}
			ingredients = append(ingredients, ingredient)
		}
		json.NewEncoder(w).Encode(ingredients)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func HandleWeeklyMenu(w http.ResponseWriter, r *http.Request) {
	// Add CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		// Handle preflight request
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == http.MethodPost {
		// Add a new weekly menu
		var menu models.WeeklyMenu
		if err := json.NewDecoder(r.Body).Decode(&menu); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}

		// Convert Recipes slice to JSON string for MySQL storage
		recipesJSON, err := json.Marshal(menu.Recipes)
		if err != nil {
			http.Error(w, "Failed to serialize recipes", http.StatusInternalServerError)
			return
		}

		query := "INSERT INTO WeeklyMenus (Recipes, WeekDate) VALUES (?, ?)"
		result, err := database.GetDB().Exec(query, string(recipesJSON), menu.WeekDate)
		if err != nil {
			http.Error(w, "Failed to add weekly menu", http.StatusInternalServerError)
			return
		}

		// Get the inserted ID
		id, err := result.LastInsertId()
		if err != nil {
			http.Error(w, "Failed to get menu ID", http.StatusInternalServerError)
			return
		}
		menu.ID = int(id)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(menu)
	} else if r.Method == http.MethodGet {
		// Retrieve all weekly menus
		rows, err := database.GetDB().Query("SELECT ID, Recipes, WeekDate FROM WeeklyMenus")
		if err != nil {
			http.Error(w, "Failed to retrieve weekly menus", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var menus []models.WeeklyMenu
		for rows.Next() {
			var menu models.WeeklyMenu
			var recipesJSON string
			if err := rows.Scan(&menu.ID, &recipesJSON, &menu.WeekDate); err != nil {
				http.Error(w, "Error scanning weekly menus", http.StatusInternalServerError)
				return
			}
			// Parse JSON string back to slice
			if err := json.Unmarshal([]byte(recipesJSON), &menu.Recipes); err != nil {
				http.Error(w, "Error parsing recipes", http.StatusInternalServerError)
				return
			}
			menus = append(menus, menu)
		}
		json.NewEncoder(w).Encode(menus)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func HandleSearchRecipes(w http.ResponseWriter, r *http.Request) {
	// Add CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		// Handle preflight request
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Fetch ingredients tagged to the current date (MySQL syntax)
	rows, err := database.GetDB().Query("SELECT Name FROM Ingredients WHERE DATE(AddedDate) = CURDATE()")
	if err != nil {
		http.Error(w, "Failed to fetch ingredients", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ingredients []string
	for rows.Next() {
		var ingredient string
		if err := rows.Scan(&ingredient); err != nil {
			http.Error(w, "Error scanning ingredients", http.StatusInternalServerError)
			return
		}
		ingredients = append(ingredients, ingredient)
	}

	// Call the recipe search service
	recipes, err := services.SearchRecipes(ingredients)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to search recipes: %v", err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(recipes)
}
