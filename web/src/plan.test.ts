import { addDays, defaultWeekChoice, formatMinutes, mondayOf, toISODate } from './dates';
import { allKept, applySpin, freshSlots, spinRequest, toggleKept } from './plan';
import type { Meal } from './types';

const meal = (id: number): Meal => ({
  id,
  name: `Meal ${id}`,
  description: '',
  ingredients: [],
  prep_minutes: 30,
  source: 'builtin',
  active: true,
});

describe('plan', () => {
  it('spins only unchecked slots and leaves kept ones alone', () => {
    let slots = freshSlots([1, 2, 3, 4, 5, 6, 7].map(meal));
    slots = toggleKept(slots, 0);
    slots = toggleKept(slots, 3);

    const req = spinRequest(slots);
    expect(req.indexes).toEqual([1, 2, 4, 5, 6]);
    expect(req.keep).toEqual([1, 4]);
    expect(req.avoid).toEqual([2, 3, 5, 6, 7]);

    const next = applySpin(slots, req.indexes, [10, 11, 12, 13, 14].map(meal));
    expect(next.map((s) => s.meal.id)).toEqual([1, 10, 11, 4, 12, 13, 14]);
    expect(next[0]).toBe(slots[0]);
    expect(next[1].spin).toBe(1);
    expect(next[1].kept).toBe(false);
  });

  it('throws if the server returns too few meals', () => {
    const slots = freshSlots([1, 2, 3, 4, 5, 6, 7].map(meal));
    expect(() => applySpin(slots, [0, 1], [meal(9)])).toThrow();
  });

  it('knows when every night is checked', () => {
    let slots = freshSlots([1, 2, 3, 4, 5, 6, 7].map(meal));
    expect(allKept(slots)).toBe(false);
    for (let i = 0; i < 7; i++) slots = toggleKept(slots, i);
    expect(allKept(slots)).toBe(true);
    expect(spinRequest(slots).indexes).toEqual([]);
  });
});

describe('dates', () => {
  it('finds Monday for every day of the week', () => {
    const monday = new Date(2026, 10, 30); // Mon Nov 30 2026
    for (let i = 0; i < 7; i++) {
      expect(toISODate(mondayOf(addDays(monday, i)))).toBe('2026-11-30');
    }
    expect(toISODate(mondayOf(addDays(monday, 7)))).toBe('2026-12-07');
  });

  it('defaults to next week from Thursday through Sunday', () => {
    const monday = new Date(2026, 10, 30);
    const choices = [0, 1, 2, 3, 4, 5, 6].map((i) => defaultWeekChoice(addDays(monday, i)));
    expect(choices).toEqual(['this', 'this', 'this', 'next', 'next', 'next', 'next']);
  });

  it('formats prep time', () => {
    expect(formatMinutes(25)).toBe('25 min');
    expect(formatMinutes(60)).toBe('1 hr');
    expect(formatMinutes(480)).toBe('8 hr');
    expect(formatMinutes(75)).toBe('1 hr 15 min');
  });
});
