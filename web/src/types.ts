export interface Meal {
  id: number;
  name: string;
  description: string;
  ingredients: string[];
  prep_minutes: number;
  source: 'builtin' | 'user';
  active: boolean;
}

export interface MealInput {
  name: string;
  description: string;
  ingredients: string[];
  prep_minutes: number;
}

export interface Week {
  id: number;
  week_start: string; // YYYY-MM-DD, a Monday
  meals: Meal[]; // 7, Monday first
  updated_at: string;
}

export interface WeekPage {
  weeks: Week[];
  has_more: boolean;
}
