import { useState } from 'react';
import type { FormEvent } from 'react';

import type { Shift, ShiftDraft } from '../api';
import { dayInUfa, timeInUfa, moveDay } from '../date';

export type Editor = {
  shift: Shift | null;
  day: string;
};

interface ShiftEditorProps {
  editor: Editor;
  busy: boolean;
  onClose: () => void;
  onSave: (draft: ShiftDraft) => void;
}

function shiftToForm(shift: Shift | null, day: string) {
  return {
    day: shift ? dayInUfa(shift.start_time) : day,
    start: shift ? timeInUfa(shift.start_time) : '09:00',
    end: shift ? timeInUfa(shift.end_time) : '18:00',
    breakMinutes: shift ? String(shift.break_minutes) : '30',
  };
}

function startOfDay(day: string, time: string) {
  return `${day}T${time}:00`;
}

export function ShiftEditor({
  editor,
  busy,
  onClose,
  onSave,
}: ShiftEditorProps) {
  const initial = shiftToForm(editor.shift, editor.day);

  const [day, setDay] = useState(initial.day);
  const [start, setStart] = useState(initial.start);
  const [end, setEnd] = useState(initial.end);
  const [breakMinutes, setBreakMinutes] = useState(
    initial.breakMinutes,
  );
  const [error, setError] = useState('');

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (busy) return;

    setError('');

    const minutes = Number(breakMinutes);

    if (
      !Number.isInteger(minutes) ||
      minutes < 0 ||
      minutes > 360
    ) {
      setError('Перерыв от 0 до 360 минут');
      return;
    }

    const endDay = end <= start
      ? moveDay(day, 1)
      : day;

    const startMinutes =
      Number(start.slice(0, 2)) * 60 +
      Number(start.slice(3, 5));

    const endMinutes =
      Number(end.slice(0, 2)) * 60 +
      Number(end.slice(3, 5)) +
      (endDay === day ? 0 : 1440);

    const duration = endMinutes - startMinutes;

    if (
      duration < 1 ||
      duration > 24 * 60 ||
      duration <= minutes
    ) {
      setError(
        'Длительность должна быть больше перерыва и не больше 24 часов',
      );
      return;
    }

    onSave({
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
        aria-label="Редактирование смены"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="section-title">
          <h2>
            {editor.shift
              ? 'Редактировать смену'
              : 'Новая смена'}
          </h2>

          <button
            className="close-button"
            onClick={onClose}
            disabled={busy}
            aria-label="Закрыть"
          >
            ×
          </button>
        </div>

        <form onSubmit={submit}>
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
              required
              disabled={busy}
              value={breakMinutes}
              onChange={(e) =>
                setBreakMinutes(e.target.value)
              }
            />
          </label>

          {error && (
            <p className="form-error">{error}</p>
          )}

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