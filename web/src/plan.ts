import type { Meal } from './types';

export interface Slot {
  meal: Meal;
  kept: boolean;
  /** Bumped every time the slot gets a new meal, so the card can animate. */
  spin: number;
}

export function freshSlots(meals: Meal[], kept = false): Slot[] {
  return meals.map((meal) => ({ meal, kept, spin: 0 }));
}

export function allKept(slots: Slot[]): boolean {
  return slots.length === 7 && slots.every((s) => s.kept);
}

/** What to ask the server for: replace every unchecked slot. */
export function spinRequest(slots: Slot[]) {
  const indexes = slots.flatMap((s, i) => (s.kept ? [] : [i]));
  return {
    indexes,
    keep: slots.filter((s) => s.kept).map((s) => s.meal.id),
    avoid: indexes.map((i) => slots[i].meal.id),
  };
}

export function applySpin(slots: Slot[], indexes: number[], meals: Meal[]): Slot[] {
  if (meals.length < indexes.length) {
    throw new Error('not enough meals returned');
  }
  const next = slots.slice();
  indexes.forEach((slotIndex, k) => {
    next[slotIndex] = { meal: meals[k], kept: false, spin: slots[slotIndex].spin + 1 };
  });
  return next;
}

export function toggleKept(slots: Slot[], index: number): Slot[] {
  return slots.map((s, i) => (i === index ? { ...s, kept: !s.kept } : s));
}

export function mealIds(slots: Slot[]): number[] {
  return slots.map((s) => s.meal.id);
}

// Unsaved work is kept in the browser so closing the tab doesn't lose it.
const draftKey = (weekStart: string) => `dinner-roulette:draft:${weekStart}`;

export function loadDraft(weekStart: string): Slot[] | null {
  try {
    const raw = localStorage.getItem(draftKey(weekStart));
    if (!raw) return null;
    const slots = JSON.parse(raw) as Slot[];
    return Array.isArray(slots) && slots.length === 7 && slots.every((s) => s?.meal?.id) ? slots : null;
  } catch {
    return null;
  }
}

export function saveDraft(weekStart: string, slots: Slot[]) {
  try {
    localStorage.setItem(draftKey(weekStart), JSON.stringify(slots));
  } catch {
    /* storage unavailable; not critical */
  }
}

export function clearDraft(weekStart: string) {
  try {
    localStorage.removeItem(draftKey(weekStart));
  } catch {
    /* ignore */
  }
}
