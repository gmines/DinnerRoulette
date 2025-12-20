// src/api.ts

// Use relative URL to go through nginx proxy, or fallback to direct backend URL
const BACKEND_SERVER_URL = process.env.REACT_APP_BACKEND_URL || '/api';

// Fetch all ingredients
export async function fetchIngredients() {
  try {
    console.log('Fetching ingredients, backend URL:', BACKEND_SERVER_URL);
    const response = await fetch(`${BACKEND_SERVER_URL}/ingredients`);
    console.log('Response status:', response.status);
    if (!response.ok) {
      throw new Error('Failed to fetch ingredients');
    }
    const data = await response.json();
    console.log('Parsed data:', data, 'Type:', typeof data, 'IsArray:', Array.isArray(data));
    // Ensure we always return an array
    if (data === null || data === undefined) {
      console.warn('Response data is null/undefined, returning empty array');
      return [];
    }
    return Array.isArray(data) ? data : [];
  } catch (error) {
    console.error('Fetch error:', error);
    if (error instanceof TypeError && error.message.includes('fetch')) {
      throw new Error(`Network error: Cannot connect to backend at ${BACKEND_SERVER_URL}. Is the backend running?`);
    }
    // If JSON parsing fails, return empty array
    if (error instanceof SyntaxError) {
      console.error('JSON parse error, returning empty array');
      return [];
    }
    throw error;
  }
}

// Add a new ingredient
export const addIngredient = async (name: string) => {
  try {
    console.log('Adding ingredient, backend URL:', BACKEND_SERVER_URL);
    const response = await fetch(`${BACKEND_SERVER_URL}/ingredients`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ name }),
    });
    console.log('Response status:', response.status, response.statusText);
    if (!response.ok) {
      const errorText = await response.text();
      console.error('Backend error:', errorText);
      throw new Error(`Failed to add ingredient: ${errorText}`);
    }
    return response.json();
  } catch (error) {
    console.error('Fetch error:', error);
    if (error instanceof TypeError && error.message.includes('fetch')) {
      throw new Error(`Network error: Cannot connect to backend at ${BACKEND_SERVER_URL}. Is the backend running?`);
    }
    throw error;
  }
};

// Fetch weekly menus
export async function fetchWeeklyMenus() {
  const response = await fetch(`${BACKEND_SERVER_URL}/weekly-menu`);
  if (!response.ok) {
    throw new Error('Failed to fetch weekly menus');
  }
  return response.json();
}

// Add a new weekly menu
export async function addWeeklyMenu(recipes: string[], weekDate: string) {
  const response = await fetch(`${BACKEND_SERVER_URL}/weekly-menu`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ recipes, weekDate }),
  });
  if (!response.ok) {
    throw new Error('Failed to add weekly menu');
  }
  return response.json();
}

// Search recipes based on ingredients (uses today's ingredients)
export async function searchRecipes() {
  try {
    console.log('Searching recipes, backend URL:', BACKEND_SERVER_URL);
    const response = await fetch(`${BACKEND_SERVER_URL}/search-recipes`);
    console.log('Search recipes response status:', response.status, response.statusText);
    if (!response.ok) {
      const errorText = await response.text();
      console.error('Search recipes error response:', errorText);
      throw new Error(`Failed to search recipes: ${errorText}`);
    }
    const data = await response.json();
    console.log('Search recipes result:', data);
    return Array.isArray(data) ? data : [];
  } catch (error) {
    console.error('Search recipes fetch error:', error);
    throw error;
  }
}