interface AppHeaderProps {
  firstName?: string;
}

export function AppHeader({ firstName }: AppHeaderProps) {
  return (
    <header className="app-header">
      <div className="brand">
        <div className="brand-icon">W</div>

        <div>
          <div className="brand-name">WorkShift</div>
          <div className="brand-caption">
            Учёт смен и заработка
          </div>
        </div>
      </div>

      <div
        className="avatar"
        title={firstName || 'Telegram'}
      >
        {firstName?.[0] || '•'}
      </div>
    </header>
  );
}