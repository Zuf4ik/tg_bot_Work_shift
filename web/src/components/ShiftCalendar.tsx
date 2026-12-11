import { monthCells, monthLabel } from '../date';

interface ShiftCalendarProps {
  month: string;
  selectedDay: string;
  today: string;
  daysWithShifts: ReadonlySet<string>;
  onSelectDay: (day: string) => void;
  onChangeMonth: (delta: number) => void;
}

export function ShiftCalendar({
  month, selectedDay, today, daysWithShifts, onSelectDay, onChangeMonth,
}: ShiftCalendarProps) {
  return (
    <section className="calendar-panel" aria-label="Календарь смен">
      <div className="section-title">
        <h2>Календарь смен</h2>
        <div className="month-controls">
          <button type="button" onClick={() => onChangeMonth(-1)} aria-label="Предыдущий месяц">‹</button>
          <button type="button" onClick={() => onChangeMonth(1)} aria-label="Следующий месяц">›</button>
        </div>
      </div>
      <div className="calendar-month">{monthLabel(month)}</div>
      <div className="calendar-grid">
        {['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'].map(day => (
          <span className="weekday" key={day}>{day}</span>
        ))}
        {monthCells(month).map((day, i) => day ? (
          <button
            type="button"
            key={day}
            className={`date-cell${day === selectedDay ? ' selected' : ''}${day === today ? ' today' : ''}`}
            aria-label={`Выбрать ${day}${daysWithShifts.has(day) ? ', есть смены' : ''}`}
            aria-pressed={day === selectedDay}
            onClick={() => onSelectDay(day)}
          >
            <span>{Number(day.slice(-2))}</span>
            {daysWithShifts.has(day) && <i className="date-dot" aria-hidden="true" />}
          </button>
        ) : <span className="date-empty" key={`empty-${i}`} />)}
      </div>
    </section>
  );
}
