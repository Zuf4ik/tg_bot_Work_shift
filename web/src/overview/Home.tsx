import type { Shift } from '../api';
import type { useCalendar } from '../hooks/useCalendar';
import type { useShifts } from '../hooks/useShifts';
import { ShiftCalendar } from '../components/ShiftCalendar';
import { dayInTimezone, money, timeInTimezone } from '../date';
import { Icon } from './Icon';
import { Overview } from './Overview';
import { asDuration } from './summary';

import { Finance } from '../finance/Finance';
interface Props {
  preview:boolean;
  zone:string;
  data: ReturnType<typeof useShifts>;
  calendar: ReturnType<typeof useCalendar>;
  hidden: boolean;
  onToggle: () => void;
  openDay: (day: string) => void;
}

export function Home({preview,zone,data, calendar, hidden, onToggle, openDay}: Props) {
  const now = Date.now();
  const ordered = [...data.shifts].sort((a,b) => Date.parse(a.start_time) - Date.parse(b.start_time));
  const recent = ordered.filter(x => Date.parse(x.end_time) <= now).slice(-3).reverse();
  const next = ordered.find(x => Date.parse(x.end_time) > now);
  const current = next && Date.parse(next.start_time) <= now;
  const waiting = data.loading || !data.summary;
  function row(shift: Shift, upcoming = false) {
    const {start_time, end_time, timezone} = shift;
    const day = dayInTimezone(start_time, timezone);
    const start = timeInTimezone(start_time, timezone);
    const end = timeInTimezone(end_time, timezone);
    const night = start < '07:00' || start >= '22:00' || day !== dayInTimezone(end_time, timezone);
    const label = new Intl.DateTimeFormat('ru-RU', {
      day:'numeric', month:'long', weekday:'short', timeZone:timezone,
    }).format(new Date(start_time));
    return <button className="ws-row" key={shift.id} onClick={() => openDay(day)}>
      <span className={'ws-symbol ' + (upcoming || night ? 'violet' : '')}>
        {upcoming ? Number(day.slice(-2)) : <Icon name={night ? 'moon' : 'sun'} size={23} />}
      </span>
      <span>{label}<small>{start} – {end}</small>
        {upcoming && <small>Перерыв {shift.break_minutes} мин</small>}
      </span>
      <span>{hidden ? '•••• ₽' : money(shift.salary)}<small>{asDuration(Math.round(shift.hours * 60))}</small></span>
    </button>;
  }
  return <div className="ws-columns ws-home">
    <div className="ws-stack">
      <Overview month={calendar.month} summary={data.summary} loading={data.loading}
        failed={!!data.error && !data.summary} hidden={hidden} onToggle={onToggle} />
      {data.user && data.summary && <Finance key={calendar.month+'-'+data.user.id} month={calendar.month}
        preview={preview} zone={zone} hidden={hidden} summary={data.summary} shifts={data.shifts}/>}
      <section className="ws-box ws-recent">
        <h2>Последние смены<button onClick={() => openDay(calendar.selectedDay)}>Все смены <Icon name="next" size={15} /></button></h2>
        {waiting ? (data.loading ? 'Загрузка…' : 'Нет данных') : recent.length ? recent.map(s => row(s)) :
          <p>В этом месяце ещё нет завершённых смен.</p>}
      </section>
    </div>
    <div className="ws-stack">
      <ShiftCalendar month={calendar.month} selectedDay={calendar.selectedDay} today={calendar.today}
        shifts={data.shifts} onSelectDay={openDay} />
      <section className="ws-box ws-next">
        <h2>{current ? 'Смена сейчас' : 'Ближайшая смена'}</h2>
        {waiting ? (data.loading ? 'Загрузка…' : 'Нет данных') : next ? row(next, true) : <p>В этом месяце больше нет смен в плане.</p>}
      </section>
    </div>
  </div>;
}
