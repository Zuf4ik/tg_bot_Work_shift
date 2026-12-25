import type { Summary } from '../api';
import { money } from '../date';
import { Icon } from './Icon';
import { readOverview, asDuration } from './summary';
import './overview.css';

interface OverviewProps {
  month: string;
  summary: Summary | null;
  loading: boolean;
  failed: boolean;
  hidden: boolean;
  onToggle: () => void;
}

export function Overview({ month, summary, loading, failed, hidden, onToggle }: OverviewProps) {
  const snapshot = readOverview(month, summary);
  if (failed) return null;
  if (loading || !snapshot) {
    return <div className="ws-wait" role="status">Загружаем сводку…</div>;
  }
  const { actual, planned, worked, progress } = snapshot;
  const display = (amount: number) => hidden ? '••••• ₽' : money(amount);
  const percent = progress?.percent.toLocaleString('ru-RU');
  return (
    <div className="ws-overview">
      <section className="ws-earnings" aria-label="Начисления за месяц">
        <div className="ws-amount-label">
          Заработано за месяц
          <button type="button" onClick={onToggle} aria-pressed={hidden}
            aria-label={hidden ? 'Показать суммы' : 'Скрыть суммы'}>
            <Icon name={hidden ? 'off' : 'eye'} size={19} />
          </button>
        </div>
        <strong className="ws-amount">{display(actual)}</strong>
        <div className="ws-forecast">Прогноз на месяц<strong>{display(planned)}</strong></div>
      </section>
      <section className="ws-norm" aria-label="Норма часов">
        <div className="ws-norm-line">
          <h2>{progress ? 'Норма часов' : 'Отработано'}</h2>
          <strong>{asDuration(worked)}{progress && <span> / {asDuration(progress.norm)}</span>}</strong>
        </div>
        {progress ? <>
          <div className="ws-progress" role="progressbar" aria-label="Выполнение нормы"
            aria-valuenow={Math.min(progress.percent, 100)} aria-valuetext={percent + '%'}>
            <i style={{width: progress.actualWidth + '%'}} />
            <i style={{width: progress.planWidth + '%'}} />
          </div>
          <div className="ws-norm-line ws-caption">
            <span>{percent}% выполнено</span>
            <span>{progress.left === 0 ? 'Норма выполнена' :
              (progress.left > 0 ? 'Осталось ' : 'Сверх нормы ') + asDuration(Math.abs(progress.left))}</span>
          </div>
        </> : <div className="ws-caption">Норма на этот месяц не задана</div>}
      </section>
    </div>
  );
}
