import type { ReactNode } from 'react';
import { formatMinutes } from '../dates';
import type { Meal } from '../types';
import { Sheet } from './Sheet';

interface Props {
  meal: Meal;
  subtitle?: string;
  onClose: () => void;
  footer?: ReactNode;
}

export function MealDetails({ meal, subtitle, onClose, footer }: Props) {
  return (
    <Sheet title={meal.name} onClose={onClose} footer={footer}>
      <div className="detail-meta">
        {subtitle && <span className="chip">{subtitle}</span>}
        <span className="chip">
          <ClockIcon /> {formatMinutes(meal.prep_minutes)}
        </span>
        {meal.source === 'user' && <span className="chip chip-yours">Yours</span>}
        {!meal.active && <span className="chip chip-muted">No longer in rotation</span>}
      </div>
      {meal.description && <p className="detail-desc">{meal.description}</p>}
      <h3 className="detail-h">Ingredients</h3>
      {meal.ingredients.length ? (
        <ul className="ingredients">
          {meal.ingredients.map((ing, i) => (
            <li key={i}>{ing}</li>
          ))}
        </ul>
      ) : (
        <p className="muted">No ingredients listed.</p>
      )}
    </Sheet>
  );
}

export function ClockIcon() {
  return (
    <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true" className="inline-icon">
      <circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M12 7v5l3 2" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}
