// All dates here are local calendar dates. Weeks run Monday to Sunday.

export const DAY_NAMES = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

export function toISODate(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export function fromISODate(s: string): Date {
  const [y, m, d] = s.split('-').map(Number);
  return new Date(y, m - 1, d);
}

export function addDays(d: Date, n: number): Date {
  const out = new Date(d);
  out.setDate(out.getDate() + n);
  return out;
}

export function mondayOf(d: Date): Date {
  const out = new Date(d.getFullYear(), d.getMonth(), d.getDate());
  const offset = (out.getDay() + 6) % 7; // Mon=0 .. Sun=6
  return addDays(out, -offset);
}

/** From Thursday on, most of this week is gone, so plan the next one. */
export function defaultWeekChoice(today: Date): 'this' | 'next' {
  const dow = today.getDay(); // Sun=0 .. Sat=6
  return dow === 0 || dow >= 4 ? 'next' : 'this';
}

const short = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' });

export function formatShort(d: Date): string {
  return short.format(d);
}

export function weekRangeLabel(weekStart: string): string {
  const start = fromISODate(weekStart);
  return `${formatShort(start)} – ${formatShort(addDays(start, 6))}`;
}

export function formatMinutes(min: number): string {
  if (min < 60) return `${min} min`;
  const h = Math.floor(min / 60);
  const m = min % 60;
  return m ? `${h} hr ${m} min` : `${h} hr`;
}
