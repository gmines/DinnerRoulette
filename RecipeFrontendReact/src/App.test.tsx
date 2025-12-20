import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import '@testing-library/jest-dom';
import App from './App';
import * as api from './api';

// Mock the API module
jest.mock('./api');

const mockFetchIngredients = api.fetchIngredients as jest.MockedFunction<typeof api.fetchIngredients>;
const mockAddIngredient = api.addIngredient as jest.MockedFunction<typeof api.addIngredient>;
const mockSearchRecipes = api.searchRecipes as jest.MockedFunction<typeof api.searchRecipes>;

describe('App Component', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockFetchIngredients.mockResolvedValue([]);
  });

  it('renders the app header', () => {
    render(<App />);
    expect(screen.getByText('Recipe Finder')).toBeInTheDocument();
    expect(screen.getByText('Add ingredients and discover recipes!')).toBeInTheDocument();
  });

  it('loads ingredients on mount', async () => {
    const mockIngredients = [
      { id: 1, name: 'Chicken', added_date: '2024-01-01T00:00:00Z' },
      { id: 2, name: 'Tomatoes', added_date: '2024-01-01T00:00:00Z' },
    ];
    mockFetchIngredients.mockResolvedValue(mockIngredients);

    render(<App />);

    await waitFor(() => {
      expect(mockFetchIngredients).toHaveBeenCalledTimes(1);
    });

    expect(screen.getByText('Chicken')).toBeInTheDocument();
    expect(screen.getByText('Tomatoes')).toBeInTheDocument();
  });

  it('allows adding a new ingredient', async () => {
    mockAddIngredient.mockResolvedValue({
      id: 1,
      name: 'New Ingredient',
      added_date: '2024-01-01T00:00:00Z',
    });
    mockFetchIngredients.mockResolvedValue([
      { id: 1, name: 'New Ingredient', added_date: '2024-01-01T00:00:00Z' },
    ]);

    render(<App />);

    const input = screen.getByPlaceholderText('Enter ingredient name (e.g., chicken, tomatoes)');
    const addButton = screen.getByText('Add Ingredient');

    fireEvent.change(input, { target: { value: 'New Ingredient' } });
    fireEvent.click(addButton);

    await waitFor(() => {
      expect(mockAddIngredient).toHaveBeenCalledWith('New Ingredient');
    });

    await waitFor(() => {
      expect(mockFetchIngredients).toHaveBeenCalled();
    });
  });

  it('shows error message when adding ingredient fails', async () => {
    mockAddIngredient.mockRejectedValue(new Error('Failed to add ingredient'));

    render(<App />);

    const input = screen.getByPlaceholderText('Enter ingredient name (e.g., chicken, tomatoes)');
    const addButton = screen.getByText('Add Ingredient');

    fireEvent.change(input, { target: { value: 'Test' } });
    fireEvent.click(addButton);

    await waitFor(() => {
      expect(screen.getByText('Failed to add ingredient.')).toBeInTheDocument();
    });
  });

  it('allows searching for recipes', async () => {
    const mockRecipes = [
      { id: 1, title: 'Chicken Recipe', sourceUrl: 'https://example.com/recipe1' },
      { id: 2, title: 'Tomato Recipe', sourceUrl: 'https://example.com/recipe2' },
    ];
    mockFetchIngredients.mockResolvedValue([
      { id: 1, name: 'Chicken', added_date: '2024-01-01T00:00:00Z' },
    ]);
    mockSearchRecipes.mockResolvedValue(mockRecipes);

    render(<App />);

    await waitFor(() => {
      expect(screen.getByText('Chicken')).toBeInTheDocument();
    });

    const searchButton = screen.getByText('Search Recipes');
    fireEvent.click(searchButton);

    await waitFor(() => {
      expect(mockSearchRecipes).toHaveBeenCalledTimes(1);
    });

    await waitFor(() => {
      expect(screen.getByText('Chicken Recipe')).toBeInTheDocument();
      expect(screen.getByText('Tomato Recipe')).toBeInTheDocument();
    });
  });

  it('shows message when no recipes found', async () => {
    mockFetchIngredients.mockResolvedValue([
      { id: 1, name: 'Chicken', added_date: '2024-01-01T00:00:00Z' },
    ]);
    mockSearchRecipes.mockResolvedValue([]);

    render(<App />);

    await waitFor(() => {
      expect(screen.getByText('Chicken')).toBeInTheDocument();
    });

    const searchButton = screen.getByText('Search Recipes');
    fireEvent.click(searchButton);

    await waitFor(() => {
      expect(screen.getByText("No recipes found for today's ingredients.")).toBeInTheDocument();
    });
  });

  it('disables search button when no ingredients', () => {
    mockFetchIngredients.mockResolvedValue([]);

    render(<App />);

    const searchButton = screen.getByText('Search Recipes');
    expect(searchButton).toBeDisabled();
  });

  it('allows adding ingredient by pressing Enter', async () => {
    mockAddIngredient.mockResolvedValue({
      id: 1,
      name: 'Enter Ingredient',
      added_date: '2024-01-01T00:00:00Z',
    });
    mockFetchIngredients.mockResolvedValue([
      { id: 1, name: 'Enter Ingredient', added_date: '2024-01-01T00:00:00Z' },
    ]);

    render(<App />);

    const input = screen.getByPlaceholderText('Enter ingredient name (e.g., chicken, tomatoes)');

    fireEvent.change(input, { target: { value: 'Enter Ingredient' } });
    fireEvent.keyPress(input, { key: 'Enter', code: 'Enter', charCode: 13 });

    await waitFor(() => {
      expect(mockAddIngredient).toHaveBeenCalledWith('Enter Ingredient');
    });
  });

  it('shows empty state when no ingredients', () => {
    mockFetchIngredients.mockResolvedValue([]);

    render(<App />);

    expect(
      screen.getByText("No ingredients added today. Add some ingredients to search for recipes!")
    ).toBeInTheDocument();
  });
});

