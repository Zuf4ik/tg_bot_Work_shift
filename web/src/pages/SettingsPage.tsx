import { Extras } from '../extras/Extras';
import type { CurrentUser } from '../api';
import { RateSettings } from '../components/settings/RateSettings';
import { TimezoneSettings } from '../components/settings/TimezoneSettings';
import type { TimezoneState } from '../hooks/useTimezone';

interface SettingsPageProps {
  user: CurrentUser | null;
  preview: boolean;
  saving: boolean;
  timezone: TimezoneState;
  onUpdateRate: (rate: number) => Promise<boolean>;
}

export function SettingsPage({
  user,
  preview,
  saving,
  onUpdateRate,
  timezone,
}: SettingsPageProps) {
  return (
    <section className="settings-page">
      <div className="section-title">
        <h2>Настройки</h2>
      </div>

      <div className="settings-profile">
        <div className="settings-avatar">
          {user?.first_name?.[0] || 'W'}
        </div>

        <div>
          <strong>
            {user?.first_name || 'Пользователь'}
          </strong>

          <p>
            {preview
              ? 'Демонстрационный режим'
              : user?.username
                ? `@${user.username}`
                : 'Telegram'}
          </p>
        </div>
      </div>

      <h3 className="settings-heading">
        Оплата труда
      </h3>

      <div className="settings-group">
        {user ? (
          <RateSettings
            key={user.id}
            rate={user.hourly_rate}
            busy={saving}
            onSave={onUpdateRate}
          />
        ) : (
          <p className="hint">
            Данные пользователя пока недоступны.
          </p>
        )}

        <div className="settings-row">
          <div>
            <strong>Вечерняя надбавка</strong>
            <small>22:00 — 00:00</small>
          </div>

          <span>+20%</span>
        </div>

        <div className="settings-row">
          <div>
            <strong>Ночная надбавка</strong>
            <small>00:00 — 07:00</small>
          </div>

          <span>+30%</span>
        </div>
      </div>

      <Extras preview={preview} />

      <h3 className="settings-heading">
        Рабочее время
      </h3>

      <div className="settings-group">
        <TimezoneSettings
          key={timezone.value ?? 'loading'}
          state={timezone}
          busy={saving}
        />

        <div className="settings-row">
          <strong>Перерыв по умолчанию</strong>
          <span>30 мин</span>
        </div>
      </div>

      <h3 className="settings-heading">
        Приложение
      </h3>

      <div className="settings-group">
        <div className="settings-row">
          <strong>Версия</strong>
          <span>1.0 · Beta</span>
        </div>

        <div className="settings-row">
          <strong>Разработчик</strong>

          <a
            href="https://github.com/Zuf4ik"
            target="_blank"
            rel="noopener noreferrer"
          >
            Zuf4ik
          </a>
        </div>

        <div className="settings-row">
          <strong>Исходный код</strong>

          <a
            href="https://github.com/Zuf4ik/tg_bot_Work_shift"
            target="_blank"
            rel="noopener noreferrer"
          >
            GitHub
          </a>
        </div>
      </div>
    </section>
  );
}