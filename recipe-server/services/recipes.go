package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type Recipe struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	URL   string `json:"sourceUrl"`
}

type RecipeSearchResponse struct {
	Results []Recipe `json:"results"`
}

// SpoonacularAPIRecipe represents the actual response structure from Spoonacular API
type SpoonacularAPIRecipe struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Image     string `json:"image"`
	ImageType string `json:"imageType"`
	// Note: findByIngredients doesn't return sourceUrl directly
	// We'll construct it or fetch it separately if needed
}

func SearchRecipes(ingredients []string) ([]Recipe, error) {
	apiKey := os.Getenv("SPOONACULAR_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("SPOONACULAR_API_KEY is not set")
	}

	if len(ingredients) == 0 {
		return []Recipe{}, nil
	}

	// Build query string with proper URL encoding
	queryParts := make([]string, len(ingredients))
	for i, ingredient := range ingredients {
		queryParts[i] = url.QueryEscape(strings.TrimSpace(ingredient))
	}
	query := strings.Join(queryParts, ",")

	apiURL := fmt.Sprintf("https://api.spoonacular.com/recipes/findByIngredients?ingredients=%s&number=10&apiKey=%s", query, apiKey)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recipes: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var apiRecipes []SpoonacularAPIRecipe
	if err := json.NewDecoder(resp.Body).Decode(&apiRecipes); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	// Convert API response to our Recipe format
	recipes := make([]Recipe, len(apiRecipes))
	for i, apiRecipe := range apiRecipes {
		recipes[i] = Recipe{
			ID:    apiRecipe.ID,
			Title: apiRecipe.Title,
			// Construct the recipe URL from the ID
			// Spoonacular recipe URLs follow this pattern: https://spoonacular.com/recipes/{title}-{id}
			URL: fmt.Sprintf("https://spoonacular.com/recipes/%s-%d",
				url.PathEscape(strings.ToLower(strings.ReplaceAll(apiRecipe.Title, " ", "-"))),
				apiRecipe.ID),
		}
	}

	return recipes, nil
}
