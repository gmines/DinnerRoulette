import { useCallback, useState } from 'react';
import { HistoryView } from './components/HistoryView';
import { MealsView } from './components/MealsView';
import { PlanView } from './components/PlanView';
import { addDays, defaultWeekChoice, mondayOf, toISODate } from './dates';
import type { Meal } from './types';

type Tab = 'plan' | 'history' | 'meals';

export default function App() {
  const [tab, setTab] = useState<Tab>('plan');
  const [weekChoice, setWeekChoice] = useState<'this' | 'next'>(() => defaultWeekChoice(new Date()));
  const [preset, setPreset] = useState<Meal[] | null>(null);

  const monday = mondayOf(new Date());
  const weekStart = toISODate(weekChoice === 'this' ? monday : addDays(monday, 7));

  const reuse = useCallback((meals: Meal[]) => {
    setPreset(meals);
    setTab('plan');
  }, []);
  const presetUsed = useCallback(() => setPreset(null), []);

  return (
    <div className="app">
      <header className="top">
        <img src="/icon.svg" alt="" width="34" height="34" />
        <span className="brand">Dinner Roulette</span>
      </header>

      <main>
        {tab === 'plan' && (
          <PlanView
            weekStart={weekStart}
            weekChoice={weekChoice}
            onWeekChoice={setWeekChoice}
            preset={preset}
            onPresetUsed={presetUsed}
          />
        )}
        {tab === 'history' && <HistoryView onReuse={reuse} />}
        {tab === 'meals' && <MealsView />}
      </main>

      <nav className="tabs" aria-label="Sections">
        <TabButton current={tab} tab="plan" label="Plan" onSelect={setTab}>
          <path d="M4 6h16M4 12h16M4 18h10" />
        </TabButton>
        <TabButton current={tab} tab="history" label="Past weeks" onSelect={setTab}>
          <circle cx="12" cy="12" r="8.5" />
          <path d="M12 7.5V12l3 2" />
        </TabButton>
        <TabButton current={tab} tab="meals" label="My meals" onSelect={setTab}>
          <circle cx="12" cy="12" r="5" />
          <path d="M3 4v6a2 2 0 0 0 2 2M5 4v16M21 4c-1.5 0-2.5 2-2.5 5s1 4 2.5 4V20" />
        </TabButton>
      </nav>
    </div>
  );
}

function TabButton({
  current,
  tab,
  label,
  onSelect,
  children,
}: {
  current: Tab;
  tab: Tab;
  label: string;
  onSelect: (t: Tab) => void;
  children: React.ReactNode;
}) {
  const active = current === tab;
  return (
    <button className={active ? 'active' : ''} aria-current={active ? 'page' : undefined} onClick={() => onSelect(tab)}>
      <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        {children}
      </svg>
      <span>{label}</span>
    </button>
  );
}
