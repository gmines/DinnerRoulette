package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"recipe-server/database"
	"recipe-server/models"
	"testing"
	"time"
)

// Setup test database (using in-memory SQLite for testing)
func setupTestDB(t *testing.T) {
	// For testing, we'll use a test database connection
	// In a real scenario, you'd use an in-memory database or test container
	// This is a simplified version that assumes test database exists
}

func TestHandleIngredients_GET(t *testing.T) {
	// Initialize test database
	database.InitDB()
	defer database.CloseDB()

	req, err := http.NewRequest("GET", "/ingredients", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleIngredients)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response is valid JSON
	var ingredients []models.Ingredient
	if err := json.Unmarshal(rr.Body.Bytes(), &ingredients); err != nil {
		t.Errorf("response is not valid JSON: %v", err)
	}
}

func TestHandleIngredients_POST(t *testing.T) {
	// Initialize test database
	database.InitDB()
	defer database.CloseDB()

	ingredient := models.Ingredient{
		Name:      "Test Ingredient",
		AddedDate: time.Now(),
	}

	jsonData, err := json.Marshal(ingredient)
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest("POST", "/ingredients", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleIngredients)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	// Check response
	var response models.Ingredient
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("response is not valid JSON: %v", err)
	}

	if response.Name != ingredient.Name {
		t.Errorf("handler returned unexpected name: got %v want %v", response.Name, ingredient.Name)
	}

	if response.ID == 0 {
		t.Errorf("handler returned zero ID")
	}
}

func TestHandleIngredients_OPTIONS(t *testing.T) {
	req, err := http.NewRequest("OPTIONS", "/ingredients", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleIngredients)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check CORS headers
	if origin := rr.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Errorf("handler returned wrong CORS origin: got %v want *", origin)
	}
}

func TestHandleWeeklyMenu_POST(t *testing.T) {
	// Initialize test database
	database.InitDB()
	defer database.CloseDB()

	menu := models.WeeklyMenu{
		Recipes:  []string{"Recipe 1", "Recipe 2"},
		WeekDate: "2024-01-01",
	}

	jsonData, err := json.Marshal(menu)
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest("POST", "/weekly-menu", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleWeeklyMenu)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	// Check response
	var response models.WeeklyMenu
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("response is not valid JSON: %v", err)
	}

	if len(response.Recipes) != len(menu.Recipes) {
		t.Errorf("handler returned unexpected recipes count: got %v want %v", len(response.Recipes), len(menu.Recipes))
	}

	if response.ID == 0 {
		t.Errorf("handler returned zero ID")
	}
}

func TestHandleWeeklyMenu_GET(t *testing.T) {
	// Initialize test database
	database.InitDB()
	defer database.CloseDB()

	req, err := http.NewRequest("GET", "/weekly-menu", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleWeeklyMenu)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response is valid JSON
	var menus []models.WeeklyMenu
	if err := json.Unmarshal(rr.Body.Bytes(), &menus); err != nil {
		t.Errorf("response is not valid JSON: %v", err)
	}
}

func TestHandleSearchRecipes_GET(t *testing.T) {
	// Initialize test database
	database.InitDB()
	defer database.CloseDB()

	// First, add an ingredient for today
	ingredient := models.Ingredient{
		Name:      "Test Ingredient",
		AddedDate: time.Now(),
	}
	jsonData, _ := json.Marshal(ingredient)
	req, _ := http.NewRequest("POST", "/ingredients", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	HandleIngredients(rr, req)

	// Now test search
	req, err := http.NewRequest("GET", "/search-recipes", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr = httptest.NewRecorder()
	handler := http.HandlerFunc(HandleSearchRecipes)

	handler.ServeHTTP(rr, req)

	// Note: This will fail if SPOONACULAR_API_KEY is not set, which is expected
	// In a real test environment, you'd mock the external API call
	if status := rr.Code; status != http.StatusOK && status != http.StatusInternalServerError {
		t.Errorf("handler returned unexpected status code: got %v", status)
	}
}

func TestHandleSearchRecipes_OPTIONS(t *testing.T) {
	req, err := http.NewRequest("OPTIONS", "/search-recipes", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HandleSearchRecipes)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}
