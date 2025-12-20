import {
  fetchIngredients,
  addIngredient,
  fetchWeeklyMenus,
  addWeeklyMenu,
  searchRecipes,
} from './api';

// Mock fetch globally
global.fetch = jest.fn();

describe('API Functions', () => {
  beforeEach(() => {
    (fetch as jest.Mock).mockClear();
  });

  describe('fetchIngredients', () => {
    it('should fetch ingredients successfully', async () => {
      const mockIngredients = [
        { id: 1, name: 'Chicken', added_date: '2024-01-01T00:00:00Z' },
        { id: 2, name: 'Tomatoes', added_date: '2024-01-01T00:00:00Z' },
      ];

      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: true,
        json: async () => mockIngredients,
      });

      const result = await fetchIngredients();

      expect(fetch).toHaveBeenCalledWith('http://localhost:8080/ingredients');
      expect(result).toEqual(mockIngredients);
    });

    it('should throw error when fetch fails', async () => {
      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: false,
        status: 500,
      });

      await expect(fetchIngredients()).rejects.toThrow('Failed to fetch ingredients');
    });
  });

  describe('addIngredient', () => {
    it('should add ingredient successfully', async () => {
      const mockIngredient = {
        id: 1,
        name: 'New Ingredient',
        added_date: '2024-01-01T00:00:00Z',
      };

      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: true,
        json: async () => mockIngredient,
      });

      const result = await addIngredient('New Ingredient');

      expect(fetch).toHaveBeenCalledWith('http://localhost:8080/ingredients', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ name: 'New Ingredient' }),
      });
      expect(result).toEqual(mockIngredient);
    });

    it('should throw error with error message when add fails', async () => {
      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: false,
        status: 400,
        text: async () => 'Invalid input',
      });

      await expect(addIngredient('Test')).rejects.toThrow('Failed to add ingredient: Invalid input');
    });
  });

  describe('fetchWeeklyMenus', () => {
    it('should fetch weekly menus successfully', async () => {
      const mockMenus = [
        {
          id: 1,
          recipes: ['Recipe 1', 'Recipe 2'],
          week_date: '2024-01-01',
        },
      ];

      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: true,
        json: async () => mockMenus,
      });

      const result = await fetchWeeklyMenus();

      expect(fetch).toHaveBeenCalledWith('http://localhost:8080/weekly-menu');
      expect(result).toEqual(mockMenus);
    });

    it('should throw error when fetch fails', async () => {
      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: false,
        status: 500,
      });

      await expect(fetchWeeklyMenus()).rejects.toThrow('Failed to fetch weekly menus');
    });
  });

  describe('addWeeklyMenu', () => {
    it('should add weekly menu successfully', async () => {
      const mockMenu = {
        id: 1,
        recipes: ['Recipe 1', 'Recipe 2'],
        week_date: '2024-01-01',
      };

      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: true,
        json: async () => mockMenu,
      });

      const result = await addWeeklyMenu(['Recipe 1', 'Recipe 2'], '2024-01-01');

      expect(fetch).toHaveBeenCalledWith('http://localhost:8080/weekly-menu', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          recipes: ['Recipe 1', 'Recipe 2'],
          weekDate: '2024-01-01',
        }),
      });
      expect(result).toEqual(mockMenu);
    });

    it('should throw error when add fails', async () => {
      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: false,
        status: 400,
      });

      await expect(addWeeklyMenu([], '2024-01-01')).rejects.toThrow('Failed to add weekly menu');
    });
  });

  describe('searchRecipes', () => {
    it('should search recipes successfully', async () => {
      const mockRecipes = [
        { id: 1, title: 'Recipe 1', sourceUrl: 'https://example.com/1' },
        { id: 2, title: 'Recipe 2', sourceUrl: 'https://example.com/2' },
      ];

      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: true,
        json: async () => mockRecipes,
      });

      const result = await searchRecipes();

      expect(fetch).toHaveBeenCalledWith('http://localhost:8080/search-recipes');
      expect(result).toEqual(mockRecipes);
    });

    it('should throw error with error message when search fails', async () => {
      (fetch as jest.Mock).mockResolvedValueOnce({
        ok: false,
        status: 500,
        text: async () => 'Internal server error',
      });

      await expect(searchRecipes()).rejects.toThrow('Failed to search recipes: Internal server error');
    });
  });
});

