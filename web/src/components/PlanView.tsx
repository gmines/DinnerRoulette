import { useCallback, useEffect, useState } from 'react';
import { api } from '../api';
import { addDays, DAY_NAMES, formatMinutes, formatShort, fromISODate, weekRangeLabel } from '../dates';
import {
  allKept,
  applySpin,
  clearDraft,
  freshSlots,
  loadDraft,
  mealIds,
  saveDraft,
  spinRequest,
  toggleKept,
  type Slot,
} from '../plan';
import type { Meal } from '../types';
import { MealDetails } from './MealDetails';

interface Props {
  weekStart: string;
  weekChoice: 'this' | 'next';
  onWeekChoice: (c: 'this' | 'next') => void;
  /** Meals from "Use this week again"; applied once, then cleared. */
  preset: Meal[] | null;
  onPresetUsed: () => void;
}

// Slots are tagged with the week they belong to so a stale render can never
// write one week's plan into another week's draft.
interface PlanState {
  weekStart: string;
  slots: Slot[];
}

const MIN_SPIN_MS = 650;
const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

export function PlanView({ weekStart, weekChoice, onWeekChoice, preset, onPresetUsed }: Props) {
  const [plan, setPlan] = useState<PlanState | null>(null);
  const [savedIds, setSavedIds] = useState<string | null>(null);
  const [busy, setBusy] = useState<'loading' | 'spinning' | 'saving' | null>('loading');
  const [error, setError] = useState('');
  const [reload, setReload] = useState(0);
  const [openIndex, setOpenIndex] = useState<number | null>(null);
  const [justSaved, setJustSaved] = useState(false);

  // "Use this week again": stash it as this week's draft, then reload.
  useEffect(() => {
    if (!preset) return;
    saveDraft(weekStart, freshSlots(preset, true));
    onPresetUsed();
    setReload((n) => n + 1);
  }, [preset, weekStart, onPresetUsed]);

  useEffect(() => {
    let cancelled = false;
    setPlan(null);
    setBusy('loading');
    setError('');
    setJustSaved(false);
    setOpenIndex(null);

    (async () => {
      try {
        const saved = await api.getWeek(weekStart);
        if (cancelled) return;
        setSavedIds(saved ? mealIds(freshSlots(saved.meals)).join(',') : null);

        const draft = loadDraft(weekStart);
        let slots: Slot[];
        if (draft) slots = draft;
        else if (saved) slots = freshSlots(saved.meals, true);
        else slots = freshSlots(await api.spin(7, [], []));
        if (!cancelled) setPlan({ weekStart, slots });
      } catch (e) {
        if (!cancelled) setError((e as Error).message);
      } finally {
        if (!cancelled) setBusy(null);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [weekStart, reload]);

  // Keep a draft whenever the plan differs from what's saved.
  useEffect(() => {
    if (!plan) return;
    const clean = allKept(plan.slots) && mealIds(plan.slots).join(',') === savedIds;
    if (clean) clearDraft(plan.weekStart);
    else saveDraft(plan.weekStart, plan.slots);
  }, [plan, savedIds]);

  const slots = plan?.slots ?? [];
  const keptCount = slots.filter((s) => s.kept).length;
  const toSpin = 7 - keptCount;
  const complete = allKept(slots);
  const isSaved = complete && mealIds(slots).join(',') === savedIds;

  const toggle = useCallback((i: number) => {
    setJustSaved(false);
    setPlan((p) => (p ? { ...p, slots: toggleKept(p.slots, i) } : p));
  }, []);

  async function spin() {
    if (!plan) return;
    const { indexes, keep, avoid } = spinRequest(plan.slots);
    setBusy('spinning');
    setError('');
    try {
      const [meals] = await Promise.all([api.spin(indexes.length, keep, avoid), wait(MIN_SPIN_MS)]);
      setPlan((p) => (p && p.weekStart === plan.weekStart ? { ...p, slots: applySpin(p.slots, indexes, meals) } : p));
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(null);
    }
  }

  async function save() {
    if (!plan) return;
    setBusy('saving');
    setError('');
    try {
      const week = await api.saveWeek(plan.weekStart, mealIds(plan.slots));
      setSavedIds(week.meals.map((m) => m.id).join(','));
      clearDraft(plan.weekStart);
      setJustSaved(true);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(null);
    }
  }

  const start = fromISODate(weekStart);
  const open = openIndex !== null ? slots[openIndex] : null;

  return (
    <section className="view plan-view">
      <div className="week-switch" role="group" aria-label="Which week">
        {(['this', 'next'] as const).map((c) => (
          <button
            key={c}
            className={weekChoice === c ? 'active' : ''}
            aria-pressed={weekChoice === c}
            onClick={() => onWeekChoice(c)}
          >
            {c === 'this' ? 'This week' : 'Next week'}
          </button>
        ))}
      </div>
      <p className="week-range">{weekRangeLabel(weekStart)}</p>

      {busy === 'loading' && <p className="center muted pad">Spinning up your week…</p>}

      {error && (
        <div className="alert" role="alert">
          {error}
          {!plan && (
            <button className="btn-link" onClick={() => setReload((n) => n + 1)}>
              Try again
            </button>
          )}
        </div>
      )}

      {plan && (
        <>
          {!complete && (
            <p className="hint">
              <strong>Tap the circle</strong> on meals you like. Spin to swap the rest.
            </p>
          )}
          <ol className="days">
            {slots.map((slot, i) => {
              const rolling = busy === 'spinning' && !slot.kept;
              return (
                <li key={i} className={`day-card${slot.kept ? ' kept' : ''}${rolling ? ' rolling' : ''}`}>
                  <button className="day-main" onClick={() => setOpenIndex(i)} disabled={rolling}>
                    <span className="day-label">
                      <span className="day-name">{DAY_NAMES[i].slice(0, 3)}</span>
                      <span className="day-date">{formatShort(addDays(start, i))}</span>
                    </span>
                    <span className="day-meal" key={slot.spin}>
                      <span className="meal-name">{rolling ? '…' : slot.meal.name}</span>
                      {!rolling && <span className="meal-prep">{formatMinutes(slot.meal.prep_minutes)}</span>}
                    </span>
                  </button>
                  <button
                    className="keep-btn"
                    onClick={() => toggle(i)}
                    disabled={busy !== null}
                    aria-pressed={slot.kept}
                    aria-label={`Keep ${slot.meal.name} for ${DAY_NAMES[i]}`}
                  >
                    <svg viewBox="0 0 24 24" width="26" height="26" aria-hidden="true">
                      <path d="M5 12.5l4.5 4.5L19 7.5" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
                    </svg>
                  </button>
                </li>
              );
            })}
          </ol>

          <div className="action-bar">
            {!complete ? (
              <button className="btn-primary btn-big" onClick={spin} disabled={busy !== null}>
                <DiceIcon />
                {busy === 'spinning' ? 'Spinning…' : `Spin ${toSpin} meal${toSpin === 1 ? '' : 's'}`}
              </button>
            ) : isSaved ? (
              <div className="saved-note" role="status">
                <strong>{justSaved ? 'Saved! Dinner is handled.' : 'This week is saved.'}</strong>
                <span>Want a change? Uncheck a meal to spin it again.</span>
              </div>
            ) : (
              <button className="btn-keep btn-big" onClick={save} disabled={busy !== null}>
                {busy === 'saving' ? 'Saving…' : 'Save this week'}
              </button>
            )}
          </div>
        </>
      )}

      {open && openIndex !== null && (
        <MealDetails
          meal={open.meal}
          subtitle={DAY_NAMES[openIndex]}
          onClose={() => setOpenIndex(null)}
          footer={
            <button
              className={open.kept ? 'btn-keep btn-big' : 'btn-outline btn-big'}
              onClick={() => toggle(openIndex)}
              disabled={busy !== null}
              aria-pressed={open.kept}
            >
              {open.kept ? 'Keeping this one ✓' : 'Keep this one'}
            </button>
          }
        />
      )}
    </section>
  );
}

function DiceIcon() {
  return (
    <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true">
      <rect x="3.5" y="3.5" width="17" height="17" rx="4" fill="none" stroke="currentColor" strokeWidth="2.2" />
      <circle cx="8.5" cy="8.5" r="1.6" fill="currentColor" />
      <circle cx="15.5" cy="15.5" r="1.6" fill="currentColor" />
      <circle cx="12" cy="12" r="1.6" fill="currentColor" />
    </svg>
  );
}
