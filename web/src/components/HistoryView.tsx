import { useCallback, useEffect, useState } from 'react';
import { api } from '../api';
import { DAY_NAMES, mondayOf, toISODate, weekRangeLabel } from '../dates';
import type { Meal, Week } from '../types';
import { MealDetails } from './MealDetails';

interface Props {
  onReuse: (meals: Meal[]) => void;
}

export function HistoryView({ onReuse }: Props) {
  const [weeks, setWeeks] = useState<Week[]>([]);
  const [page, setPage] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [open, setOpen] = useState<{ meal: Meal; day: string } | null>(null);

  const loadPage = useCallback(async (p: number) => {
    setLoading(true);
    setError('');
    try {
      const res = await api.listWeeks(p);
      setWeeks((prev) => (p === 1 ? res.weeks : [...prev, ...res.weeks]));
      setHasMore(res.has_more);
      setPage(p);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadPage(1);
  }, [loadPage]);

  const thisMonday = toISODate(mondayOf(new Date()));

  return (
    <section className="view">
      <h1 className="view-title">Past weeks</h1>

      {error && (
        <div className="alert" role="alert">
          {error}
          <button className="btn-link" onClick={() => loadPage(page || 1)}>
            Try again
          </button>
        </div>
      )}

      {!loading && !error && weeks.length === 0 && (
        <div className="empty">
          <p>No saved weeks yet.</p>
          <p className="muted">Once you save a week on the Plan tab, it shows up here.</p>
        </div>
      )}

      <ul className="week-list">
        {weeks.map((w) => (
          <li key={w.id} className="week-card">
            <div className="week-card-head">
              <h2>{weekRangeLabel(w.week_start)}</h2>
              {w.week_start === thisMonday && <span className="chip chip-keep">This week</span>}
            </div>
            <ol className="week-meals">
              {w.meals.map((m, i) => (
                <li key={i}>
                  <button className="week-meal" onClick={() => setOpen({ meal: m, day: DAY_NAMES[i] })}>
                    <span className="week-day">{DAY_NAMES[i].slice(0, 3)}</span>
                    <span className="week-meal-name">{m.name}</span>
                  </button>
                </li>
              ))}
            </ol>
            <button className="btn-outline" onClick={() => onReuse(w.meals)}>
              Use this week again
            </button>
          </li>
        ))}
      </ul>

      {loading && <p className="center muted pad">Loading…</p>}
      {!loading && hasMore && (
        <button className="btn-outline btn-wide" onClick={() => loadPage(page + 1)}>
          Load older weeks
        </button>
      )}

      {open && <MealDetails meal={open.meal} subtitle={open.day} onClose={() => setOpen(null)} />}
    </section>
  );
}
