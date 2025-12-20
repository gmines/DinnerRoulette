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

	// CORS is handled by middleware in main.go, no need to set headers here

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
		log.Println("HandleIngredients GET: Querying database for ingredients")
		rows, err := database.GetDB().Query("SELECT ID, Name, AddedDate FROM Ingredients")
		if err != nil {
			log.Printf("HandleIngredients GET: Database query error: %v", err)
			http.Error(w, fmt.Sprintf("Failed to retrieve ingredients: %v", err), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		// Check for errors from the query
		if err := rows.Err(); err != nil {
			log.Printf("HandleIngredients GET: Rows error: %v", err)
			http.Error(w, fmt.Sprintf("Database rows error: %v", err), http.StatusInternalServerError)
			return
		}

		var ingredients []models.Ingredient
		for rows.Next() {
			var ingredient models.Ingredient
			var addedDateStr string
			if err := rows.Scan(&ingredient.ID, &ingredient.Name, &addedDateStr); err != nil {
				log.Printf("HandleIngredients GET: Scan error: %v", err)
				http.Error(w, fmt.Sprintf("Error scanning ingredients: %v", err), http.StatusInternalServerError)
				return
			}
			// Parse the date string to time.Time
			// MySQL DATETIME formats: "2006-01-02 15:04:05" or "2006-01-02 15:04:05.000000"
			var addedDate time.Time
			var err error
			// Try with microseconds first (MySQL 5.6.4+)
			addedDate, err = time.Parse("2006-01-02 15:04:05.000000", addedDateStr)
			if err != nil {
				// Try standard format
				addedDate, err = time.Parse("2006-01-02 15:04:05", addedDateStr)
				if err != nil {
					// Try format without seconds
					addedDate, err = time.Parse("2006-01-02 15:04", addedDateStr)
					if err != nil {
						// Try just date
						addedDate, err = time.Parse("2006-01-02", addedDateStr)
						if err != nil {
							log.Printf("HandleIngredients GET: Date parse error for '%s': %v", addedDateStr, err)
							// Use current time as fallback
							addedDate = time.Now()
						}
					}
				}
			}
			ingredient.AddedDate = addedDate
			ingredients = append(ingredients, ingredient)
		}

		log.Printf("HandleIngredients GET: Returning %d ingredients", len(ingredients))
		if err := json.NewEncoder(w).Encode(ingredients); err != nil {
			log.Printf("HandleIngredients GET: JSON encode error: %v", err)
			http.Error(w, fmt.Sprintf("Error encoding response: %v", err), http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func HandleWeeklyMenu(w http.ResponseWriter, r *http.Request) {
	// CORS is handled by middleware in main.go, no need to set headers here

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
	// CORS is handled by middleware in main.go, no need to set headers here
	log.Printf("HandleSearchRecipes: Request received - Method: %s, Path: %s, RemoteAddr: %s", r.Method, r.URL.Path, r.RemoteAddr)

	if r.Method != http.MethodGet {
		log.Printf("HandleSearchRecipes: Method not allowed: %s", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("HandleSearchRecipes: Fetching today's ingredients")
	// Fetch ingredients tagged to the current date (MySQL syntax)
	rows, err := database.GetDB().Query("SELECT Name FROM Ingredients WHERE DATE(AddedDate) = CURDATE()")
	if err != nil {
		log.Printf("HandleSearchRecipes: Database query error: %v", err)
		http.Error(w, fmt.Sprintf("Failed to fetch ingredients: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ingredients []string
	for rows.Next() {
		var ingredient string
		if err := rows.Scan(&ingredient); err != nil {
			log.Printf("HandleSearchRecipes: Scan error: %v", err)
			http.Error(w, fmt.Sprintf("Error scanning ingredients: %v", err), http.StatusInternalServerError)
			return
		}
		ingredients = append(ingredients, ingredient)
	}

	log.Printf("HandleSearchRecipes: Found %d ingredients for today: %v", len(ingredients), ingredients)

	if len(ingredients) == 0 {
		log.Println("HandleSearchRecipes: No ingredients found for today")
		// Return empty array instead of error
		json.NewEncoder(w).Encode([]services.Recipe{})
		return
	}

	// Call the recipe search service
	log.Println("HandleSearchRecipes: Calling Spoonacular API")
	recipes, err := services.SearchRecipes(ingredients)
	if err != nil {
		log.Printf("HandleSearchRecipes: Recipe search error: %v", err)
		http.Error(w, fmt.Sprintf("Failed to search recipes: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("HandleSearchRecipes: Found %d recipes", len(recipes))
	json.NewEncoder(w).Encode(recipes)
}
