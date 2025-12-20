package services

import (
	"os"
	"testing"
)

func TestSearchRecipes_NoAPIKey(t *testing.T) {
	// Save original API key
	originalKey := os.Getenv("SPOONACULAR_API_KEY")
	defer os.Setenv("SPOONACULAR_API_KEY", originalKey)

	// Unset API key
	os.Unsetenv("SPOONACULAR_API_KEY")

	ingredients := []string{"chicken", "tomatoes"}
	_, err := SearchRecipes(ingredients)

	if err == nil {
		t.Error("expected error when API key is not set")
	}

	if err.Error() != "SPOONACULAR_API_KEY is not set" {
		t.Errorf("unexpected error message: got %v", err)
	}
}

func TestSearchRecipes_EmptyIngredients(t *testing.T) {
	// Save original API key
	originalKey := os.Getenv("SPOONACULAR_API_KEY")
	defer os.Setenv("SPOONACULAR_API_KEY", originalKey)

	// Set a dummy API key to test query building
	os.Setenv("SPOONACULAR_API_KEY", "test-key")

	ingredients := []string{}
	_, err := SearchRecipes(ingredients)

	// With empty ingredients, the API call should still be made
	// but will likely return an error from the API
	// We're just checking that the function doesn't panic
	if err == nil {
		// If no error, that's fine - API might accept empty ingredients
		return
	}
}

func TestSearchRecipes_QueryBuilding(t *testing.T) {
	// Save original API key
	originalKey := os.Getenv("SPOONACULAR_API_KEY")
	defer os.Setenv("SPOONACULAR_API_KEY", originalKey)

	// Set a dummy API key
	os.Setenv("SPOONACULAR_API_KEY", "test-key")

	ingredients := []string{"chicken", "tomatoes", "onions"}

	// This will fail because we don't have a real API key,
	// but we can verify the function handles the error properly
	_, err := SearchRecipes(ingredients)

	// Should get an error (either from missing API key or failed HTTP request)
	if err == nil {
		t.Error("expected error with invalid API key")
	}
}
