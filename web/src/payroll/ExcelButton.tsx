import { useState } from 'react';
import type { Summary, Shift } from '../api';
import { monthLabel } from '../date';
import { workbook } from './workbook';
import { reportRows } from './reportRows';

interface Props {
  month: string;
  summary: Summary | null;
  shifts: Shift[];
  loading: boolean;
  failed: boolean;
}

export function ExcelButton({ month, summary, shifts, loading, failed }: Props) {
  const [error, setError] = useState('');
  const ready = !loading && !failed && !!summary && (!summary.month || summary.month === month);

  function download() {
    if (!ready || !summary) return;
    setError('');
    try {
      const file = new Blob([workbook(reportRows(month, summary, shifts))], {
        type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      });
      const url = URL.createObjectURL(file);
      const link = document.createElement('a');
      try {
        link.href = url;
        link.download = 'WorkShift-' + month + '.xlsx';
        document.body.appendChild(link);
        link.click();
      } finally {
        link.remove();
        setTimeout(() => URL.revokeObjectURL(url), 30000);
      }
    } catch {
      setError('Не удалось создать файл. Обнови статистику и повтори.');
    }
  }

  return (
    <div className="wp-export">
      <button type="button" disabled={!ready} onClick={download}>
        <strong>Скачать Excel</strong>
        <span>{loading ? 'Загрузка…' : monthLabel(month)}</span>
      </button>
      {error && <p role="alert">{error}</p>}
      {!loading && !ready && <p>Для экспорта обнови статистику.</p>}
    </div>
  );
}
