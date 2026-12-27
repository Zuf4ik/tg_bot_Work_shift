import { ShiftTemplates } from './ShiftTemplates';
import { useState } from 'react';
import type { FormEvent } from 'react';

import type { Shift, ShiftDraft } from '../api';
import {
  dayInTimezone,
  timeInTimezone,
  moveDay,
} from '../date';

export type Editor = {
  shift: Shift | null;
  day: string;
};

interface ShiftEditorProps {
  templateOwner?: number;
  defaultBreak?: number;
  editor: Editor;
  busy: boolean;
  timezone: string;
  onClose: () => void;
  onSave: (draft: ShiftDraft) => void;
  onError: (message: string) => void;
}

function shiftToForm(shift: Shift | null, day: string) {
  return {
    day: shift
      ? dayInTimezone(shift.start_time, shift.timezone)
      : day,

    start: shift
      ? timeInTimezone(shift.start_time, shift.timezone)
      : '09:00',

    end: shift
      ? timeInTimezone(shift.end_time, shift.timezone)
      : '18:00',

    breakMinutes: shift
      ? String(shift.break_minutes)
      : '30',
  };
}

function startOfDay(day: string, time: string) {
  return `${day}T${time}:00`;
}

export function ShiftEditor({
  templateOwner,
  defaultBreak = 30,
  editor,
  timezone,
  busy,
  onClose,
  onSave,
  onError,
}: ShiftEditorProps) {
  const initial = shiftToForm(editor.shift, editor.day);

  const [extraIDs,setExtraIDs]=useState<string[]>([]);
  const [day, setDay] = useState(initial.day);
  const [start, setStart] = useState(initial.start);
  const [end, setEnd] = useState(initial.end);
  const [breakMinutes, setBreakMinutes] = useState(editor.shift ? initial.breakMinutes : String(defaultBreak));

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (busy) return;

    if (!day || !start || !end || !breakMinutes.trim()) {
      onError('Заполни все обязательные поля.');
      return;
    }

    if (day < '2020-01-01' || day > '2036-12-31') {
      onError('Дата смены должна быть в пределах 2020–2036 годов.');
      return;
    }

    const minutes = Number(breakMinutes);

    if (
      !Number.isInteger(minutes) ||
      minutes < 0 ||
      minutes > 360
    ) {
      onError('Перерыв должен составлять от 0 до 360 минут.');
      return;
    }

    const endDay = end <= start
      ? moveDay(day, 1)
      : day;

    if (endDay > '2036-12-31') {
      onError('Дата окончания смены выходит за допустимый период.');
      return;
    }

    const startMinutes =
      Number(start.slice(0, 2)) * 60 +
      Number(start.slice(3, 5));

    const endMinutes =
      Number(end.slice(0, 2)) * 60 +
      Number(end.slice(3, 5)) +
      (endDay === day ? 0 : 1440);

    const duration = endMinutes - startMinutes;

    if (duration < 1 || duration > 24 * 60) {
      onError(
        'Продолжительность смены должна быть от 1 минуты до 24 часов.',
      );
      return;
    }

    if (duration <= minutes) {
      onError(
        'Перерыв не может быть больше или равен продолжительности смены.',
      );
      return;
    }

    onSave({
      ...(!editor.shift && extraIDs.length ? {extra_ids:extraIDs} : {}),
      start_time: startOfDay(day, start),
      end_time: startOfDay(endDay, end),
      break_minutes: minutes,
    });
  }

  return (
    <div
      className="modal-backdrop"
      onClick={() => !busy && onClose()}
    >
      <section
        className="editor"
        role="dialog"
        aria-modal="true"
        aria-label={editor.shift ? 'Редактирование смены' : 'Новая смена'}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="section-title">
          <h2>
            {editor.shift
              ? 'Редактировать смену'
              : 'Новая смена'}
          </h2>

          <button
            type="button"
            className="close-button"
            onClick={onClose}
            disabled={busy}
            aria-label="Закрыть"
          >
            ×
          </button>
        </div>

        {templateOwner !== undefined && (
          <ShiftTemplates key={templateOwner} owner={templateOwner} busy={busy}
            existing={!!editor.shift} selected={extraIDs} clear={()=>setExtraIDs([])}
            start={start} end={end} pause={breakMinutes}
            apply={item => {
              setExtraIDs(editor.shift ? [] : item.extras);
              setStart(item.start);
              setEnd(item.end);
              setBreakMinutes(String(item.minutes));
            }} />
        )}

        <form onSubmit={submit} noValidate>
          <div className="timezone-current">
            <span>Часовой пояс смены</span>
            <strong>{timezone}</strong>
          </div>
          <label>
            Дата

            <input
              type="date"
              min="2020-01-01"
              max="2036-12-31"
              required
              disabled={busy}
              value={day}
              onChange={(e) => setDay(e.target.value)}
            />
          </label>

          <div className="form-two">
            <label>
              Начало

              <input
                type="time"
                required
                disabled={busy}
                value={start}
                onChange={(e) => setStart(e.target.value)}
              />
            </label>

            <label>
              Окончание

              <input
                type="time"
                required
                disabled={busy}
                value={end}
                onChange={(e) => setEnd(e.target.value)}
              />
            </label>
          </div>

          <p className="hint">
            Если окончание раньше начала или совпадает с ним,
            считаем переход на следующий день.
          </p>

          <label>
            Перерыв, минут

            <input
              type="number"
              min="0"
              max="360"
              step="1"
              required
              disabled={busy}
              value={breakMinutes}
              onChange={(e) =>
                setBreakMinutes(e.target.value)
              }
            />
          </label>

          <button
            className="add-button"
            type="submit"
            disabled={busy}
          >
            {busy
              ? 'Сохраняем…'
              : 'Сохранить смену'}
          </button>
        </form>
      </section>
    </div>
  );
}
