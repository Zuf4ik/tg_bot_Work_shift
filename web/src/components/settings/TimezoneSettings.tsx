import { useState } from 'react';
import type { FormEvent } from 'react';
import type { TimezoneState } from '../../hooks/useTimezone';

const timezones = [
  { value: 'UTC', label: 'UTC+0' },
  { value: 'Europe/Kaliningrad', label: 'UTC+2 — Калининград' },
  { value: 'Europe/Moscow', label: 'UTC+3 — Москва' },
  { value: 'Europe/Samara', label: 'UTC+4 — Самара' },
  { value: 'Asia/Yekaterinburg', label: 'UTC+5 — Уфа, Екатеринбург' },
  { value: 'Asia/Omsk', label: 'UTC+6 — Омск' },
  { value: 'Asia/Novosibirsk', label: 'UTC+7 — Новосибирск' },
  { value: 'Asia/Irkutsk', label: 'UTC+8 — Иркутск' },
  { value: 'Asia/Yakutsk', label: 'UTC+9 — Якутск' },
  { value: 'Asia/Vladivostok', label: 'UTC+10 — Владивосток' },
  { value: 'Asia/Magadan', label: 'UTC+11 — Магадан' },
  { value: 'Asia/Kamchatka', label: 'UTC+12 — Камчатка' },
];



interface Props {
  state: TimezoneState;
  busy: boolean;
}

export function TimezoneSettings({ state, busy }: Props) {
  const [value, setValue] = useState(state.value ?? '');
  const [manual, setManual] = useState(
    !timezones.some((tz) => tz.value === state.value),
  );

  const currentLabel =
    timezones.find((tz) => tz.value === state.value)?.label
    ?? state.value;

  const changed = value.trim() !== state.value;

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (busy || state.saving || !value.trim() || !changed) {
      return;
    }

    void state.save(value.trim());
  }


  
  if (state.loading) {
    return <p className="hint">Загрузка часового пояса…</p>;
  }

  if (!state.value) {
    return (
      <div className="rate-settings">
        <p className="form-error">{state.error}</p>

        <button
          className="add-button"
          onClick={state.reload}
        >
          Повторить
        </button>
      </div>
    );
  }

  return (
    <form className="rate-settings" onSubmit={submit}>
      <label htmlFor="timezone">Часовой пояс</label>

      <div className="timezone-current">
        <span>Сейчас установлено</span>
        <strong>{currentLabel}</strong>
      </div>

      <select
        id="timezone"
        className="timezone-select"
        value={manual ? 'custom' : value}
        disabled={busy}
        onChange={(e) => {
          const next = e.target.value;

          setManual(next === 'custom');
          setValue(next === 'custom' ? '' : next);
        }}
      >
        {timezones.map((tz) => (
          <option key={tz.value} value={tz.value}>
            {tz.label}
          </option>
        ))}

        <option value="custom">Другой часовой пояс</option>
      </select>

      {manual && (
        <input
          className="timezone-select"
          aria-label="Название часового пояса IANA"
          placeholder="Europe/Berlin"
          value={value}
          maxLength={128}
          disabled={busy}
          required
          onChange={(e) => setValue(e.target.value)}
        />
      )}

      <p className="hint">
        Часовой пояс выбирается вручную и не зависит от VPN.
      </p>

      {state.error && (
        <p className="form-error">{state.error}</p>
      )}
      {changed ? (
        <button
          type="submit"
          className="add-button"
          disabled={busy || !value.trim()}
        >
          {state.saving
            ? 'Сохраняем…'
            : 'Сохранить часовой пояс'}
        </button>
      ) : state.saved && (
        <p className="settings-success" role="status">
          ✓ Часовой пояс сохранён
        </p>
      )}
    </form>
  );
}