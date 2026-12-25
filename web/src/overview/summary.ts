import type { Summary } from '../api';
import type { Report } from '../payroll/rules';

type WithPayroll = Summary & { payroll?: Report | null };

// Суммы в старом ответе указаны в рублях. В персональном расчёте используются копейки.
export function readOverview(month: string, data: WithPayroll | null) {
  if (!data || (data.month && data.month !== month)) return null;
  const report = data.payroll;
  const actual = report ? report.Actual.Total / 100 : data.salary + data.bonus;
  const planned = report ? report.Forecast.Total / 100 : actual + data.planned_salary;
  const worked = Math.round(60 * (report ? report.Actual.Hours : data.worked_hours));
  const plannedMinutes = Math.round(60 * (report
    ? report.Forecast.Hours
    : data.worked_hours + data.planned_hours));
  const norm = report ? report.Norm : Math.round(60 * (data.norm_hours ?? 0));
  const progress = norm > 0 ? {
    norm, left: norm - worked,
    percent: Math.round(worked / norm * 1000) / 10,
    actualWidth: Math.min(100, 100 * worked / norm),
    planWidth: Math.max(0, Math.min(100, 100 * plannedMinutes / norm) - Math.min(100, 100 * worked / norm)),
  } : null;
  return { actual, planned, worked, plannedMinutes, progress };
}

export function asDuration(minutes: number) {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (!m) return h + ' ч';
  return (h ? h + ' ч ' : '') + m + ' мин';
}
