import { useState, type FormEvent } from 'react';
import { api } from '../api';
import type { Meal } from '../types';
import { Sheet } from './Sheet';

interface Props {
  meal: Meal | null; // null = adding a new one
  onClose: () => void;
  onSaved: () => void;
}

const QUICK_TIMES = [15, 30, 45, 60];

export function MealForm({ meal, onClose, onSaved }: Props) {
  const [name, setName] = useState(meal?.name ?? '');
  const [description, setDescription] = useState(meal?.description ?? '');
  const [prep, setPrep] = useState<number>(meal?.prep_minutes ?? 30);
  const [ingredients, setIngredients] = useState((meal?.ingredients ?? []).join('\n'));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [confirmRemove, setConfirmRemove] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    const input = {
      name: name.trim(),
      description: description.trim(),
      prep_minutes: prep,
      ingredients: ingredients.split('\n').map((s) => s.trim()).filter(Boolean),
    };
    try {
      if (meal) await api.updateMeal(meal.id, input);
      else await api.createMeal(input);
      onSaved();
    } catch (err) {
      setError((err as Error).message);
      setBusy(false);
    }
  }

  async function remove() {
    if (!meal) return;
    if (!confirmRemove) {
      setConfirmRemove(true);
      return;
    }
    setBusy(true);
    setError('');
    try {
      await api.removeMeal(meal.id);
      onSaved();
    } catch (err) {
      setError((err as Error).message);
      setBusy(false);
    }
  }

  return (
    <Sheet
      title={meal ? 'Edit meal' : 'Add a meal'}
      onClose={onClose}
      footer={
        <>
          <button className="btn-primary btn-big" type="submit" form="meal-form" disabled={busy}>
            {busy ? 'Saving…' : meal ? 'Save changes' : 'Add to my meals'}
          </button>
          {meal && (
            <button className="btn-danger-link" type="button" onClick={remove} disabled={busy}>
              {confirmRemove ? 'Tap again to take it out of rotation' : 'Take out of rotation'}
            </button>
          )}
        </>
      }
    >
      <form id="meal-form" className="form" onSubmit={submit}>
        {error && (
          <div className="alert" role="alert">
            {error}
          </div>
        )}

        <label className="field">
          <span>Meal name</span>
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="e.g. Grandma's goulash"
            maxLength={120}
            required
            autoComplete="off"
          />
        </label>

        <fieldset className="field">
          <legend>How long does it take?</legend>
          <div className="time-picks">
            {QUICK_TIMES.map((t) => (
              <button
                type="button"
                key={t}
                className={prep === t ? 'active' : ''}
                aria-pressed={prep === t}
                onClick={() => setPrep(t)}
              >
                {t === 60 ? '1 hr' : `${t} min`}
              </button>
            ))}
          </div>
          <label className="inline-field">
            <span>or</span>
            <input
              type="number"
              inputMode="numeric"
              min={1}
              max={1440}
              value={prep}
              onChange={(e) => setPrep(Math.max(0, Math.round(Number(e.target.value) || 0)))}
              aria-label="Minutes"
            />
            <span>minutes</span>
          </label>
        </fieldset>

        <label className="field">
          <span>
            Short description <em>(optional)</em>
          </span>
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={2}
            maxLength={1000}
            placeholder="What is it, and why do the kids like it?"
          />
        </label>

        <label className="field">
          <span>
            Ingredients <em>(one per line)</em>
          </span>
          <textarea
            value={ingredients}
            onChange={(e) => setIngredients(e.target.value)}
            rows={6}
            placeholder={'1 lb ground beef\n2 cups macaroni\n1 jar pasta sauce'}
          />
        </label>
      </form>
    </Sheet>
  );
}
