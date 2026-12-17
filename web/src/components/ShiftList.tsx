import type { Shift } from '../api';
import { ShiftCard } from './ShiftCard';

interface ShiftListProps {
  selectedDay: string;
  shifts: Shift[];
  loading: boolean;
  canAdd: boolean;
  showRateHint: boolean;
  onAdd: () => void;
  onEdit: (shift: Shift) => void;
  onDelete: (shift: Shift) => void;
}

export function ShiftList({
  selectedDay,
  shifts,
  loading,
  canAdd,
  showRateHint,
  onAdd,
  onEdit,
  onDelete,
}: ShiftListProps) {
  const formattedDate = new Intl.DateTimeFormat(
    'ru-RU',
    {
      day: 'numeric',
      month: 'long',
      timeZone: 'UTC',
    },
  ).format(new Date(`${selectedDay}T00:00:00Z`));

  return (
    <section className="shifts-section">
      <div className="section-title">
        <h2>{formattedDate}</h2>

        <span className="muted">
          {shifts.length} смен
        </span>
      </div>

      {loading ? (
        <div className="empty-state">
          Загружаем данные…
        </div>
      ) : shifts.length === 0 ? (
        <div className="empty-state">
          <span>☕</span>
          На эту дату смен нет
        </div>
      ) : (
        shifts.map((shift) => (
          <ShiftCard
            key={shift.id}
            shift={shift}
            onEdit={onEdit}
            onDelete={onDelete}
          />
        ))
      )}

      <button
        className="add-button"
        disabled={!canAdd}
        onClick={onAdd}
      >
        <span>＋</span> Добавить смену
      </button>

      {showRateHint && (
        <p className="hint">
          Сначала укажи часовую ставку через Telegram-бота.
        </p>
      )}
    </section>
  );
}