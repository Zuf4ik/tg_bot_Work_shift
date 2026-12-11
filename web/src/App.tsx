import { useEffect, useMemo, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { client, hasTelegramSession, telegram } from './api';
import type { CurrentUser, Shift, ShiftDraft, Summary } from './api';
import { currentDay, currentMonth, dayInUfa, hours, money, moveDay, moveMonth, timeInUfa } from './date';
import { MonthOverview } from './components/MonthOverview';
import { ShiftCalendar } from './components/ShiftCalendar';

const today = currentDay();
const startOfDay = (day: string, time: string) => `${day}T${time}:00`;

// Только для просмотра дизайна вне Telegram. Демоданные никогда не отправляются на сервер.
function demoData(month: string): Shift[] {
  const dates = [`${month}-03`, `${month}-12`, `${month}-20`];
  return dates.map((day, i) => ({
    id: i + 1 + Number(month.replace('-', '')) * 100,
    start_time: `${day}T16:00:00+05:00`,
    end_time: `${i === 2 ? moveDay(day, 1) : day}T${i === 2 ? '00:00' : '23:00'}:00+05:00`,
    break_minutes: 30, hourly_rate: 300,
    hours: i === 2 ? 7.5 : 6.5,
    salary: i === 2 ? 2370 : 2040,
  }));
}

function demoSummary(month: string, shifts: Shift[]): Summary {
  const now = Date.now();
  const thisMonth = shifts.filter(shift => dayInUfa(shift.start_time).startsWith(month));
  const completed = thisMonth.filter(shift => new Date(shift.end_time).getTime() <= now);
  const planned = thisMonth.filter(shift => new Date(shift.end_time).getTime() > now);
  return {
    month,
    worked_hours: completed.reduce((total, shift) => total + shift.hours, 0),
    planned_hours: planned.reduce((total, shift) => total + shift.hours, 0),
    salary: completed.reduce((total, shift) => total + shift.salary, 0),
    planned_salary: planned.reduce((total, shift) => total + shift.salary, 0),
    norm_hours: 160, // Только демонстрационный пример. Настоящая норма поступает из Go API.
    bonus: 0,
  };
}

function toDemoShift(id: number, draft: ShiftDraft, hourlyRate: number): Shift {
  const start = `${draft.start_time}+05:00`;
  const end = `${draft.end_time}+05:00`;
  const totalHours = (Date.parse(end) - Date.parse(start)) / 3_600_000 - draft.break_minutes / 60;
  return {
    id,
    start_time: start,
    end_time: end,
    break_minutes: draft.break_minutes,
    hourly_rate: hourlyRate,
    hours: totalHours,
    // В деморежиме не имитируем реальные ночные коэффициенты и доплаты.
    salary: Math.round(totalHours * hourlyRate * 100) / 100,
  };
}

function shiftToForm(shift: Shift | null, day: string) {
  return {
    day: shift ? dayInUfa(shift.start_time) : day,
    start: shift ? timeInUfa(shift.start_time) : '09:00',
    end: shift ? timeInUfa(shift.end_time) : '18:00',
    breakMinutes: shift ? String(shift.break_minutes) : '30',
  };
}

type Editor = { shift: Shift | null; day: string };

export default function App() {
  const [month, setMonth] = useState(currentMonth);
  const [selectedDay, setSelectedDay] = useState(today);
  const [user, setUser] = useState<CurrentUser | null>(null);
  const [shifts, setShifts] = useState<Shift[]>([]);
  const [summary, setSummary] = useState<Summary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [editor, setEditor] = useState<Editor | null>(null);
  const [saving, setSaving] = useState(false);
  const demoMonths = useRef(new Map<string, Shift[]>());
  const demoNextId = useRef(900000);

  const preview = !hasTelegramSession;

  useEffect(() => {
    telegram?.ready();
    telegram?.expand();
  }, []);

  async function load(targetMonth: string) {
    setError('');
    if (preview) {
      if (!demoMonths.current.has(targetMonth)) demoMonths.current.set(targetMonth, demoData(targetMonth));
      const sample = demoMonths.current.get(targetMonth) ?? [];
      setUser({id:0, first_name:'Демо',username:'',hourly_rate:300});
      setShifts(sample);
      setSummary(demoSummary(targetMonth, sample));
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const [person, entries, monthSummary] = await Promise.all([client.me(),client.shifts(),client.summary(targetMonth)]);
      setUser(person);
      setShifts(entries);
      setSummary(monthSummary);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Ошибка загрузки');
    } finally { setLoading(false); }
  }

  useEffect(() => { void load(month); }, [month]);

  const selectedShifts = useMemo(() => shifts.filter(s => dayInUfa(s.start_time) === selectedDay)
    .sort((a,b) => a.start_time.localeCompare(b.start_time)),[shifts, selectedDay]);
  const daysWithShifts = useMemo(() => new Set(shifts.map(s => dayInUfa(s.start_time))), [shifts]);

  async function save(draft: ShiftDraft) {
    if (!editor) return;
    if (preview) {
      const targetMonth = draft.start_time.slice(0, 7);
      const nextShift = toDemoShift(editor.shift?.id ?? ++demoNextId.current, draft, user?.hourly_rate ?? 300);
      if (editor.shift) {
        const originalMonth = dayInUfa(editor.shift.start_time).slice(0, 7);
        const prior = demoMonths.current.get(originalMonth) ?? [];
        demoMonths.current.set(originalMonth, prior.filter(shift => shift.id !== editor.shift?.id));
      }
      const target = demoMonths.current.get(targetMonth) ?? demoData(targetMonth);
      demoMonths.current.set(targetMonth, [...target, nextShift]);
      setEditor(null);
      setSelectedDay(draft.start_time.slice(0, 10));
      if (targetMonth === month) void load(month);
      else setMonth(targetMonth);
      return;
    }
    setSaving(true);setError('');
    try {
      if (editor.shift) await client.edit(editor.shift.id, draft);
      else await client.add(draft);
      setEditor(null);
      await load(month);
    } catch (e) { setError(e instanceof Error ? e.message : 'Не удалось сохранить смену'); }
    finally {setSaving(false)}
  }
  async function remove(shift: Shift) {
    if (!window.confirm(preview ? 'Убрать демосмену?' : 'Удалить эту смену? Действие необратимо.')) return;
    if (preview) {
      const targetMonth = dayInUfa(shift.start_time).slice(0, 7);
      demoMonths.current.set(targetMonth, (demoMonths.current.get(targetMonth) ?? []).filter(item => item.id !== shift.id));
      void load(month);
      return;
    }
    setError('');
    try { await client.remove(shift.id);await load(month); }
    catch (e) { setError(e instanceof Error ? e.message : 'Не удалось удалить смену'); }
  }

  function changeMonth(delta: number) {
    const m=moveMonth(month,delta);
    setMonth(m);
    setSelectedDay(`${m}-01`);
    setEditor(null);
  }

  return <div className="app-shell">
    <header className="app-header">
      <div className="brand"><div className="brand-icon">W</div><div><div className="brand-name">WorkShift</div><div className="brand-caption">Учёт смен и заработка</div></div></div>
      <div className="avatar" title={user?.first_name || 'Telegram'}>{user?.first_name?.[0] || '•'}</div>
    </header>

    {preview && <div className="notice">Демо-режим: можно попробовать добавление, изменение и удаление смен. Данные не отправляются на сервер и исчезнут после обновления страницы.</div>}
    {error && <div role="alert" className="error"><span>{error}</span><button aria-label="Закрыть ошибку" onClick={()=>setError('')}>×</button></div>}

    <MonthOverview month={month} summary={summary} />
    <ShiftCalendar
      month={month}
      selectedDay={selectedDay}
      today={today}
      daysWithShifts={daysWithShifts}
      onSelectDay={setSelectedDay}
      onChangeMonth={changeMonth}
    />

    <section className="shifts-section">
      <div className="section-title"><h2>{new Intl.DateTimeFormat('ru-RU',{day:'numeric',month:'long',timeZone:'UTC'}).format(new Date(`${selectedDay}T00:00:00Z`))}</h2><span className="muted">{selectedShifts.length} смен</span></div>
      {loading ? <div className="empty-state">Загружаем данные…</div> : selectedShifts.length === 0 ? <div className="empty-state"><span>☕</span>На эту дату смен нет</div> : selectedShifts.map(shift=><article className="shift-card" key={shift.id}>
        <div className="shift-symbol">◷</div>
        <div className="shift-info"><strong>{timeInUfa(shift.start_time)} — {timeInUfa(shift.end_time)}</strong><small>{hours(shift.hours)} · Перерыв {shift.break_minutes} мин</small></div>
        <div className="shift-side"><strong>{money(shift.salary)}</strong><button className="link-button" onClick={()=>setEditor({shift,day:selectedDay})}>Изменить</button><button className="link-button danger-text" onClick={()=>void remove(shift)}>Удалить</button></div>
      </article>)}
      <button className="add-button" disabled={!user?.hourly_rate} onClick={()=>setEditor({shift:null,day:selectedDay})}><span>＋</span> Добавить смену</button>
      {!preview && user && user.hourly_rate<=0 && <p className="hint">Сначала укажи часовую ставку через Telegram-бота.</p>}
    </section>
    <footer>WorkShift · Telegram Mini App · Часовой пояс Уфа (UTC+5)</footer>
    {editor && <ShiftEditor key={`${editor.shift?.id ?? 'new'}-${editor.day}`} editor={editor} busy={saving} onClose={()=>setEditor(null)} onSave={save}/>}
  </div>;
}

function ShiftEditor({editor, busy, onClose, onSave}: {editor:Editor;busy:boolean;onClose:()=>void;onSave:(draft:ShiftDraft)=>void}) {
  const initial = shiftToForm(editor.shift,editor.day);
  const [day,setDay]=useState(initial.day);
  const [start,setStart]=useState(initial.start);
  const [end,setEnd]=useState(initial.end);
  const [breakMinutes,setBreakMinutes]=useState(initial.breakMinutes);
  const [error,setError]=useState('');
  const submit=(e:FormEvent)=>{
    e.preventDefault();
    const minutes=Number(breakMinutes);
    if (!Number.isInteger(minutes)|| minutes<0 || minutes>360) {setError('Перерыв от 0 до 360 минут');return}
    const endDay=end<=start?moveDay(day,1):day;
    const startMinutes=Number(start.slice(0,2))*60+Number(start.slice(3,5));
    const endMinutes=Number(end.slice(0,2))*60+Number(end.slice(3,5))+(endDay===day?0:1440);
    if (endMinutes-startMinutes>24*60 || endMinutes-startMinutes<=minutes) {setError('Длительность должна быть больше перерыва и не больше 24 часов');return}
    onSave({start_time:startOfDay(day,start),end_time:startOfDay(endDay,end),break_minutes:minutes});
  };
  return <div className="modal-backdrop" onClick={onClose}><section className="editor" role="dialog" aria-modal="true" aria-label="Редактирование смены" onClick={e=>e.stopPropagation()}>
    <div className="section-title"><h2>{editor.shift?'Редактировать смену':'Новая смена'}</h2><button className="close-button" onClick={onClose} aria-label="Закрыть">×</button></div>
    <form onSubmit={submit}>
      <label>Дата<input type="date" min="2020-01-01" max="2036-12-31" required value={day} onChange={e=>setDay(e.target.value)}/></label>
      <div className="form-two"><label>Начало<input type="time" required value={start} onChange={e=>setStart(e.target.value)}/></label><label>Окончание<input type="time" required value={end} onChange={e=>setEnd(e.target.value)}/></label></div>
      <p className="hint">Если окончание раньше начала, считаем переход на следующий день.</p>
      <label>Перерыв, минут<input type="number" min="0" max="360" required value={breakMinutes} onChange={e=>setBreakMinutes(e.target.value)}/></label>
      {error && <p className="form-error">{error}</p>}
      <button className="add-button" type="submit" disabled={busy}>{busy?'Сохраняем…':'Сохранить смену'}</button>
    </form>
  </section></div>;
}
