import type { Shift } from '../api';
import { hours, money, timeInTimezone } from '../date';

interface ShiftCardProps {
  shift: Shift;
  onEdit: (shift: Shift) => void;
  onDelete: (shift: Shift) => void;
}

export function ShiftCard({
  shift,
  onEdit,
  onDelete,
}: ShiftCardProps) {
  return (
    <article className="shift-card">
      <div className="shift-symbol">◷</div>

      <div className="shift-info">
        <strong>
          {timeInTimezone(shift.start_time, shift.timezone)}
          {' — '}
          {timeInTimezone(shift.end_time, shift.timezone)}
        </strong>

        <small>
          {hours(shift.hours)} · Перерыв{' '}
          {shift.break_minutes} мин
        </small>

        <small>{shift.timezone}</small>
      </div>

      <div className="shift-side">
        <strong>{money(shift.salary)}</strong>

        <button
          className="link-button"
          onClick={() => onEdit(shift)}
        >
          Изменить
        </button>

        <button
          className="link-button danger-text"
          onClick={() => onDelete(shift)}
        >
          Удалить
        </button>
      </div>
    </article>
  );
}