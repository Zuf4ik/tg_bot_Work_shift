import type { Summary } from '../api';
import { hours, money, monthLabel } from '../date';
import { MonthOverview } from '../components/MonthOverview';

interface StatisticsPageProps {
  month: string;
  summary: Summary | null;
  loading: boolean;
  onChangeMonth: (delta: number) => void;
}

export function StatisticsPage({
  month,
  summary,
  loading,
  onChangeMonth,
}: StatisticsPageProps) {
  const totalIncome =
    (summary?.salary ?? 0) +
    (summary?.planned_salary ?? 0);

  const totalHours =
    (summary?.worked_hours ?? 0) +
    (summary?.planned_hours ?? 0);

  return (
    <section className="statistics-page">
      <div className="section-title">
        <h2>Статистика</h2>

        <div className="month-controls">
          <button
            aria-label="Предыдущий месяц"
            onClick={() => onChangeMonth(-1)}
          >
            ‹
          </button>

          <button
            aria-label="Следующий месяц"
            onClick={() => onChangeMonth(1)}
          >
            ›
          </button>
        </div>
      </div>

      <p className="calendar-month">
        {monthLabel(month)}
      </p>

      <MonthOverview month={month} summary={summary} />

      {loading ? (
        <div className="empty-state">
          Загружаем статистику…
        </div>
      ) : summary ? (
        <div className="statistics-details">
          <h3>Доходы</h3>

          <div className="statistics-row">
            <span>Заработано</span>
            <strong>{money(summary.salary)}</strong>
          </div>

          <div className="statistics-row">
            <span>Ожидается</span>
            <strong>{money(summary.planned_salary)}</strong>
          </div>

          <div className="statistics-row">
            <span>Текущая премия</span>
            <strong>{money(summary.bonus)}</strong>
          </div>

          <div className="statistics-row statistics-total">
            <span>Итого с текущей премией</span>
            <strong>
              {money(totalIncome + summary.bonus)}
            </strong>
          </div>

          <h3>Рабочее время</h3>

          <div className="statistics-row">
            <span>Отработано</span>
            <strong>{hours(summary.worked_hours)}</strong>
          </div>

          <div className="statistics-row">
            <span>Запланировано</span>
            <strong>{hours(summary.planned_hours)}</strong>
          </div>

          <div className="statistics-row">
            <span>Всего часов</span>
            <strong>{hours(totalHours)}</strong>
          </div>

          <div className="statistics-row">
            <span>Норма месяца</span>
            <strong>
              {summary.norm_hours === null
                ? 'Не установлена'
                : hours(summary.norm_hours)}
            </strong>
          </div>
        </div>
      ) : (
        <div className="empty-state">
          Статистика недоступна
        </div>
      )}
    </section>
  );
}