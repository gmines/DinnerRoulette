import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { api } from '../api';
import type { Meal } from '../types';
import { PlanView } from './PlanView';

vi.mock('../api', () => ({
  api: { getWeek: vi.fn(), spin: vi.fn(), saveWeek: vi.fn() },
  ApiError: class extends Error {},
}));

const mocked = vi.mocked(api);

const meal = (id: number): Meal => ({
  id,
  name: `Meal ${id}`,
  description: `About meal ${id}`,
  ingredients: [`ingredient for ${id}`],
  prep_minutes: 20,
  source: 'builtin',
  active: true,
});

let nextId = 1;
function fakeSpin(count: number) {
  return Promise.resolve(Array.from({ length: count }, () => meal(nextId++)));
}

function renderPlan() {
  return render(
    <PlanView weekStart="2026-11-30" weekChoice="next" onWeekChoice={() => {}} preset={null} onPresetUsed={() => {}} />,
  );
}

beforeEach(() => {
  nextId = 1;
  localStorage.clear();
  mocked.getWeek.mockResolvedValue(null);
  mocked.spin.mockImplementation((count) => fakeSpin(count));
  mocked.saveWeek.mockImplementation(async (weekStart, ids) => ({
    id: 1,
    week_start: weekStart,
    meals: ids.map(meal),
    updated_at: '',
  }));
});

it('spins a full week, re-spins unchecked meals, and saves once all 7 are kept', async () => {
  const user = userEvent.setup();
  renderPlan();

  expect(await screen.findByText('Meal 7')).toBeInTheDocument();
  expect(mocked.spin).toHaveBeenCalledWith(7, [], []);

  // Keep Monday and Tuesday, spin the other 5.
  await user.click(screen.getByRole('button', { name: /keep meal 1 for monday/i }));
  await user.click(screen.getByRole('button', { name: /keep meal 2 for tuesday/i }));
  await user.click(screen.getByRole('button', { name: /spin 5 meals/i }));

  await waitFor(() => expect(screen.getByText('Meal 12')).toBeInTheDocument());
  expect(mocked.spin).toHaveBeenLastCalledWith(5, [1, 2], [3, 4, 5, 6, 7]);
  expect(screen.getByText('Meal 1')).toBeInTheDocument();
  expect(screen.queryByText('Meal 3')).not.toBeInTheDocument();

  // Keep the rest: Spin goes away, Save shows up.
  for (const day of ['wednesday', 'thursday', 'friday', 'saturday', 'sunday']) {
    await user.click(screen.getByRole('button', { name: new RegExp(`for ${day}`, 'i') }));
  }
  expect(screen.queryByRole('button', { name: /spin/i })).not.toBeInTheDocument();
  await user.click(screen.getByRole('button', { name: /save this week/i }));

  expect(mocked.saveWeek).toHaveBeenCalledWith('2026-11-30', [1, 2, 8, 9, 10, 11, 12]);
  expect(await screen.findByText(/saved! dinner is handled/i)).toBeInTheDocument();

  // Unchecking one brings Spin back with the right count.
  await user.click(screen.getByRole('button', { name: /for sunday/i }));
  expect(screen.getByRole('button', { name: /spin 1 meal$/i })).toBeInTheDocument();
});

it('shows meal details and lets you keep from the sheet', async () => {
  const user = userEvent.setup();
  renderPlan();
  await user.click(await screen.findByText('Meal 3'));

  const dialog = screen.getByRole('dialog', { name: 'Meal 3' });
  expect(within(dialog).getByText('About meal 3')).toBeInTheDocument();
  expect(within(dialog).getByText('ingredient for 3')).toBeInTheDocument();
  expect(within(dialog).getByText('20 min')).toBeInTheDocument();

  await user.click(within(dialog).getByRole('button', { name: /keep this one/i }));
  await user.click(within(dialog).getByRole('button', { name: /close/i }));
  expect(screen.getByRole('button', { name: /keep meal 3 for wednesday/i })).toHaveAttribute('aria-pressed', 'true');
});

it('loads a saved week as fully checked', async () => {
  mocked.getWeek.mockResolvedValue({
    id: 1,
    week_start: '2026-11-30',
    meals: [21, 22, 23, 24, 25, 26, 27].map(meal),
    updated_at: '',
  });
  renderPlan();
  expect(await screen.findByText(/this week is saved/i)).toBeInTheDocument();
  expect(mocked.spin).not.toHaveBeenCalled();
});

it('keeps unsaved work across a reload', async () => {
  const user = userEvent.setup();
  const { unmount } = renderPlan();
  await user.click(await screen.findByRole('button', { name: /keep meal 4 for thursday/i }));
  unmount();

  mocked.spin.mockClear();
  renderPlan();
  expect(await screen.findByRole('button', { name: /keep meal 4 for thursday/i })).toHaveAttribute('aria-pressed', 'true');
  expect(mocked.spin).not.toHaveBeenCalled();
});

it('shows the server message when the pool is too small', async () => {
  mocked.spin.mockRejectedValue(new Error("There aren't enough meals to fill the week."));
  renderPlan();
  expect(await screen.findByRole('alert')).toHaveTextContent(/aren't enough meals/i);
});
