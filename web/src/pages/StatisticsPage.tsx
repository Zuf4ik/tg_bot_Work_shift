import { useState } from 'react';
import type { Shift, Summary } from '../api';
import { dayInTimezone, money, monthCells } from '../date';
import { asDuration, readOverview } from '../overview/summary';

interface Props {
  month: string;
  summary: Summary | null;
  loading: boolean;
  shifts: Shift[];
}

export function StatisticsPage({month, summary, loading, shifts}: Props) {
  const [plan, setPlan] = useState(false);
  const view = readOverview(month, summary);
  if (loading || !summary || !view) return <div className="ws-wait">{loading ? 'Загрузка…' : 'Нет данных'}</div>;
  const days = monthCells(month).filter(Boolean).length;
  const blocks = Array<number>(Math.ceil(days / 7)).fill(0);
  const now = Date.now();
  for (const s of shifts) {
    if (!plan && Date.parse(s.end_time) > now) continue;
    const day = dayInTimezone(s.start_time, s.timezone);
    if (day.slice(0, 7) !== month) continue;
    const i = Math.floor((Number(day.slice(-2)) - 1) / 7);
    blocks[i] += Math.round(s.salary * 100);
  }
  const max = Math.max(1, ...blocks);
  return <section className="ws-box ws-stat">
    <div className="ws-switch">
      <button aria-pressed={!plan} onClick={() => setPlan(false)}>Факт</button>
      <button aria-pressed={plan} onClick={() => setPlan(true)}>С планом</button>
    </div>
    <p>{plan ? 'Прогноз начислений' : 'Начислено за месяц'}</p>
    <strong className="ws-amount">{money(plan ? view.planned : view.actual)}</strong>
    <p>{asDuration(plan ? view.plannedMinutes : view.worked)} · {view.progress ? 'Норма ' + asDuration(view.progress.norm) : 'Без нормы'}</p>
    {!('payroll' in summary && summary.payroll) && <p>Включена текущая премия {money(summary.bonus)}</p>}
    <h2>Оплата смен по датам</h2>
    <p>По дню начала смены, без месячных начислений</p>
    {blocks.map((v, i) => <div className="ws-band" key={i}>
      <span>{i*7+1}–{Math.min(days, (i+1)*7)}</span>
      <div><i style={{width: v / max * 100 + '%'}} /></div>
      <strong>{money(v / 100)}</strong>
    </div>)}
  </section>;
}
