import { useCallback, useEffect, useMemo, useState } from 'react';
import { api } from '../api';
import { formatMinutes } from '../dates';
import type { Meal } from '../types';
import { MealForm } from './MealForm';

export function MealsView() {
  const [meals, setMeals] = useState<Meal[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [query, setQuery] = useState('');
  const [editing, setEditing] = useState<Meal | 'new' | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      setMeals(await api.listMeals());
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return q ? meals.filter((m) => m.name.toLowerCase().includes(q)) : meals;
  }, [meals, query]);

  return (
    <section className="view">
      <h1 className="view-title">My meals</h1>
      <p className="muted sub">
        {meals.length} meal{meals.length === 1 ? '' : 's'} in the roulette wheel.
        {meals.length > 0 && meals.length < 7 && ' Add a few more so you can fill a whole week.'}
      </p>

      <button className="btn-primary btn-big" onClick={() => setEditing('new')}>
        <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
          <path d="M12 5v14M5 12h14" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" />
        </svg>
        Add a meal
      </button>

      <input
        className="search"
        type="search"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        placeholder="Search meals"
        aria-label="Search meals"
      />

      {error && (
        <div className="alert" role="alert">
          {error}
          <button className="btn-link" onClick={load}>
            Try again
          </button>
        </div>
      )}
      {loading && <p className="center muted pad">Loading…</p>}
      {!loading && !error && shown.length === 0 && (
        <p className="center muted pad">{query ? 'No meals match that.' : 'No meals yet.'}</p>
      )}

      <ul className="meal-list">
        {shown.map((m) => (
          <li key={m.id}>
            <button className="meal-row" onClick={() => setEditing(m)}>
              <span className="meal-row-name">
                {m.name}
                {m.source === 'user' && <span className="chip chip-yours">Yours</span>}
              </span>
              <span className="meal-row-prep">{formatMinutes(m.prep_minutes)}</span>
              <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" className="chev">
                <path d="M9 6l6 6-6 6" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" />
              </svg>
            </button>
          </li>
        ))}
      </ul>

      {editing && (
        <MealForm
          meal={editing === 'new' ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            load();
          }}
        />
      )}
    </section>
  );
}
