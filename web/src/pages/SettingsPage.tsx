import { Reports } from '../components/settings/Reports';
import { Reminders } from '../components/settings/Reminders';
import { TemplateSettings } from '../components/ShiftTemplates';
import { PaySettings } from '../payroll/Payroll';
import type { PayState } from '../payroll/usePay';
import { Extras } from '../extras/Extras';
import type { CurrentUser } from '../api';
import { RateSettings } from '../components/settings/RateSettings';
import { TimezoneSettings } from '../components/settings/TimezoneSettings';
import type { TimezoneState } from '../hooks/useTimezone';

interface SettingsPageProps {
  pay: PayState;
  user: CurrentUser | null;
  preview: boolean;
  saving: boolean;
  timezone: TimezoneState;
  onUpdateRate: (rate: number) => Promise<boolean>;
}

export function SettingsPage({
  pay,
  user,
  preview,
  saving,
  onUpdateRate,
  timezone,
}: SettingsPageProps) {
  return (
    <section className="settings-page">
      <div className="ws-stack">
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


      </div>



      <h3 className="settings-heading">
        Рабочее время
      </h3>

      <div className="settings-group">
        <TimezoneSettings
          key={timezone.value ?? 'loading'}
          state={timezone}
          busy={saving}
        />


      </div>

      {user && <Reminders key={user.id} preview={preview}/>}
      {user && <Reports key={user.id} preview={preview} zone={timezone.value}/>}

      <h3 className="settings-heading">
        Приложение
      </h3>

      <div className="settings-group">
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
      </div>
      <div className="ws-stack">
        {user && <TemplateSettings key={user.id} owner={preview?0:user.id} />}
        <PaySettings state={pay} />
        <Extras preview={preview} />
      </div>
    </section>
  );
}
