import type { Meal, MealInput, Week, WeekPage } from './types';

const BASE = '/api';

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message);
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(BASE + path, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError("Can't reach the server. Check your connection and try again.", 0);
  }
  if (!res.ok) {
    let msg = 'Something went wrong. Please try again.';
    try {
      const data = await res.json();
      if (typeof data?.error === 'string') msg = data.error;
    } catch {
      /* not JSON */
    }
    throw new ApiError(msg, res.status);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const api = {
  listMeals: () => request<Meal[]>('GET', '/meals'),
  createMeal: (m: MealInput) => request<Meal>('POST', '/meals', m),
  updateMeal: (id: number, m: MealInput) => request<Meal>('PUT', `/meals/${id}`, m),
  removeMeal: (id: number) => request<void>('DELETE', `/meals/${id}`),

  spin: (count: number, keep: number[], avoid: number[]) => {
    const q = new URLSearchParams({ count: String(count) });
    if (keep.length) q.set('keep', keep.join(','));
    if (avoid.length) q.set('avoid', avoid.join(','));
    return request<Meal[]>('GET', `/meals/spin?${q}`);
  },

  /** Resolves to null when nothing is saved for that week yet. */
  getWeek: async (weekStart: string): Promise<Week | null> => {
    try {
      return await request<Week>('GET', `/weeks/${weekStart}`);
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) return null;
      throw e;
    }
  },
  saveWeek: (weekStart: string, mealIds: number[]) =>
    request<Week>('PUT', `/weeks/${weekStart}`, { meal_ids: mealIds }),
  listWeeks: (page: number) => request<WeekPage>('GET', `/weeks?page=${page}`),
};
