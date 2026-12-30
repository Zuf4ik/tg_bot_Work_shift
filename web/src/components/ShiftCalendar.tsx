import { isHolidayRU } from '../payroll/rules';
import './holiday.css';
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
  const holidays = new Set(monthCells(month).filter(day => {
    if (!day) return false;
    const [y, m, d] = day.split('-').map(Number);
    return isHolidayRU(y, m, d);
  }));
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
            title={holidays.has(day) ? 'Праздник · двойная ставка с 00:00 до 24:00' : undefined}
            aria-label={day + (holidays.has(day) ? ', праздничный день, двойная ставка' : '') + (done.has(day) ? ', отработано' : '') + (planned.has(day) ? ', в плане' : '')}
            aria-current={day === today ? 'date' : undefined}
            aria-pressed={day === selectedDay} onClick={() => onSelectDay(day)}>
            {holidays.has(day) && <span className="ws-double" aria-hidden="true">×2</span>}
            {Number(day.slice(-2))}
            <span className="ws-dots" aria-hidden="true">
              {done.has(day) && <i />}{planned.has(day) && <i className="ws-future" />}
            </span>
          </button>
        ) : <span key={i} />)}
      </div>
      <div className="ws-key"><i />Отработано<i className="ws-future" />В плане</div>
      {holidays.size > 0 && (
        <div className="ws-double-key">×2 · Двойная ставка в праздничные часы</div>
      )}
    </section>
  );
}
