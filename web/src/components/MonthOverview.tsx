import type { Summary } from '../api';
import { hours, money, monthLabel } from '../date';

interface MonthOverviewProps {
  month: string;
  summary: Summary | null;
}

export function MonthOverview({ month, summary }: MonthOverviewProps) {
  const norm = summary?.norm_hours ?? 0;
  const worked = summary?.worked_hours ?? 0;
  const progress = norm > 0 ? Math.min(100, Math.max(0, worked / norm * 100)) : 0;

  return (
    <section className="stats-card" aria-label="Доход и рабочие часы">
      <div className="stats-head">
        <span>Заработано за месяц</span>
        <span className="month-tag">{monthLabel(month)}</span>
      </div>
      <div className="salary">{money(summary?.salary ?? 0)}</div>
      <div className="stats-line">
        <span>Отработано <strong>{hours(worked)}{norm > 0 ? ` из ${hours(norm)}` : ''}</strong></span>
        <span>{norm > 0 ? `${progress.toFixed(1)}%` : 'Норма не указана'}</span>
      </div>
      <div className="progress-track" role="progressbar" aria-label="Выполнение нормы" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(progress)}>
        <div className="progress-fill" style={{ width: `${progress}%` }} />
      </div>
      <div className="stat-grid">
        <div><small>Плановые часы</small><strong>{hours(summary?.planned_hours ?? 0)}</strong></div>
        <div><small>Ожидается по сменам</small><strong>{money(summary?.planned_salary ?? 0)}</strong></div>
        <div><small>Норма месяца</small><strong>{norm > 0 ? hours(norm) : '—'}</strong></div>
        <div><small>Премия</small><strong>{money(summary?.bonus ?? 0)}</strong></div>
      </div>
    </section>
  );
}
