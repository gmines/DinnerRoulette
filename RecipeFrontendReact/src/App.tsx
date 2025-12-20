import React, { useState, useEffect } from 'react';
import { addIngredient, fetchIngredients, searchRecipes } from './api';
import './App.css';

interface Ingredient {
	id: number;
	name: string;
	added_date: string;
}

interface Recipe {
	id: number;
	title: string;
	sourceUrl: string;
}

const App: React.FC = () => {
	const [ingredient, setIngredient] = useState('');
	const [ingredients, setIngredients] = useState<Ingredient[]>([]);
	const [recipes, setRecipes] = useState<Recipe[]>([]);
	const [message, setMessage] = useState('');
	const [loading, setLoading] = useState(false);
	const [searching, setSearching] = useState(false);

	useEffect(() => {
		loadIngredients();
	}, []);

	const loadIngredients = async () => {
		try {
			setLoading(true);
			const data = await fetchIngredients();
			// Ensure data is always an array
			setIngredients(Array.isArray(data) ? data : []);
		} catch (error) {
			setMessage('Failed to load ingredients.');
			console.error(error);
			// Set to empty array on error to prevent null reference
			setIngredients([]);
		} finally {
			setLoading(false);
		}
	};

	const handleAddIngredient = async () => {
		if (!ingredient.trim()) {
			setMessage('Please enter an ingredient name.');
			return;
		}

		try {
			await addIngredient(ingredient.trim());
			setMessage('Ingredient added successfully!');
			setIngredient('');
			await loadIngredients();
		} catch (error) {
			setMessage('Failed to add ingredient.');
			console.error(error);
		}
	};

	const handleSearchRecipes = async () => {
		try {
			setSearching(true);
			setMessage('');
			const data = await searchRecipes();
			setRecipes(data);
			if (data.length === 0) {
				setMessage('No recipes found for today\'s ingredients.');
			}
		} catch (error) {
			setMessage('Failed to search recipes. Make sure you have added ingredients today.');
			console.error(error);
		} finally {
			setSearching(false);
		}
	};

	const handleKeyPress = (e: React.KeyboardEvent<HTMLInputElement>) => {
		if (e.key === 'Enter') {
			handleAddIngredient();
		}
	};

	return (
		<div className="app">
			<header className="app-header">
				<h1>Recipe Finder</h1>
				<p>Add ingredients and discover recipes!</p>
			</header>

			<main className="app-main">
				<section className="ingredient-section">
					<h2>Add Ingredient</h2>
					<div className="input-group">
						<input
							type="text"
							value={ingredient}
							onChange={e => setIngredient(e.target.value)}
							onKeyPress={handleKeyPress}
							placeholder="Enter ingredient name (e.g., chicken, tomatoes)"
							className="ingredient-input"
						/>
						<button 
							onClick={handleAddIngredient} 
							disabled={loading}
							className="add-button"
						>
							Add Ingredient
						</button>
					</div>
					{message && (
						<div className={`message ${message.includes('successfully') ? 'success' : 'error'}`}>
							{message}
						</div>
					)}
				</section>

				<section className="ingredients-list-section">
					<h2>Today's Ingredients ({ingredients?.length || 0})</h2>
					{loading ? (
						<p>Loading ingredients...</p>
					) : !ingredients || ingredients.length === 0 ? (
						<p className="empty-state">No ingredients added today. Add some ingredients to search for recipes!</p>
					) : (
						<ul className="ingredients-list">
							{ingredients.map(ing => (
								<li key={ing.id} className="ingredient-item">
									{ing.name}
								</li>
							))}
						</ul>
					)}
				</section>

				<section className="recipe-search-section">
					<button 
						onClick={handleSearchRecipes} 
						disabled={searching || ingredients.length === 0}
						className="search-button"
					>
						{searching ? 'Searching...' : 'Search Recipes'}
					</button>
					{recipes.length > 0 && (
						<div className="recipes-section">
							<h2>Found Recipes ({recipes.length})</h2>
							<div className="recipes-grid">
								{recipes.map(recipe => (
									<div key={recipe.id} className="recipe-card">
										<h3>{recipe.title}</h3>
										{recipe.sourceUrl && (
											<a 
												href={recipe.sourceUrl} 
												target="_blank" 
												rel="noopener noreferrer"
												className="recipe-link"
											>
												View Recipe →
											</a>
										)}
									</div>
								))}
							</div>
						</div>
					)}
				</section>
			</main>
		</div>
	);
};

export default App;
