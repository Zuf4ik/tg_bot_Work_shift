import type { Shift } from '../api';
import { dayInTimezone, monthCells } from '../date';

interface Props {
  month: string;
  selectedDay: string;
  today: string;
  shifts: Shift[];
  onSelectDay: (day: string) => void;
}

export function ShiftCalendar({month, selectedDay, today, shifts, onSelectDay}: Props) {
  const done = new Set<string>();
  const planned = new Set<string>();
  const now = Date.now();
  for (const shift of shifts) {
    const days = Date.parse(shift.end_time) <= now ? done : planned;
    days.add(dayInTimezone(shift.start_time, shift.timezone));
  }
  return (
    <section className="calendar-panel" aria-label="Календарь смен">
      <h2>Календарь смен</h2>
      <div className="calendar-grid">
        {['Пн','Вт','Ср','Чт','Пт','Сб','Вс'].map(d => <span className="weekday" key={d}>{d}</span>)}
        {monthCells(month).map((day, i) => day ? (
          <button type="button" key={day}
            className={['date-cell', day === selectedDay && 'selected', day === today && 'today'].filter(Boolean).join(' ')}
            aria-label={day + (done.has(day) ? ', отработано' : '') + (planned.has(day) ? ', в плане' : '')}
            aria-current={day === today ? 'date' : undefined}
            aria-pressed={day === selectedDay} onClick={() => onSelectDay(day)}>
            {Number(day.slice(-2))}
            <span className="ws-dots" aria-hidden="true">
              {done.has(day) && <i />}{planned.has(day) && <i className="ws-future" />}
            </span>
          </button>
        ) : <span key={i} />)}
      </div>
      <div className="ws-key"><i />Отработано<i className="ws-future" />В плане</div>
    </section>
  );
}
