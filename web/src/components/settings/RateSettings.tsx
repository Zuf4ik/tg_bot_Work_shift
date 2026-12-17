import { useState } from 'react';
import type { FormEvent } from 'react';

interface RateSettingsProps {
  rate: number;
  busy: boolean;
  onSave: (rate: number) => Promise<boolean>;
}

export function RateSettings({
  rate,
  busy,
  onSave,
}: RateSettingsProps) {
  const [value, setValue] = useState(String(rate || ''));
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (busy) return;

    setError('');
    setSuccess(false);

    const nextRate = Number(value.replace(',', '.'));

    if (
      !Number.isFinite(nextRate) ||
      nextRate <= 0 ||
      nextRate > 10000
    ) {
      setError('Укажи ставку больше 0 и не выше 10 000 ₽');
      return;
    }

    const saved = await onSave(nextRate);

    if (saved) {
      setSuccess(true);
    }
  }

  return (
    <form className="rate-settings" onSubmit={submit}>
      <label htmlFor="hourly-rate">
        Часовая ставка
      </label>

      <div className="rate-input">
        <input
          id="hourly-rate"
          type="number"
          inputMode="decimal"
          min="0.01"
          max="10000"
          step="0.01"
          required
          disabled={busy}
          value={value}
          onChange={(e) => {
            setValue(e.target.value);
            setSuccess(false);
            setError('');
          }}
          placeholder="Введите ставку"
        />

        <span>₽/ч</span>
      </div>

      <p className="hint">
        Новая ставка применяется к новым сменам.
        Ранее сохранённые смены не изменяются.
      </p>

      {error && (
        <p className="form-error">{error}</p>
      )}

      {success && (
        <p className="settings-success" role="status">
          Ставка успешно сохранена
        </p>
      )}

      <button
        type="submit"
        className="add-button"
        disabled={busy}
      >
        {busy ? 'Сохраняем…' : 'Сохранить ставку'}
      </button>
    </form>
  );
}