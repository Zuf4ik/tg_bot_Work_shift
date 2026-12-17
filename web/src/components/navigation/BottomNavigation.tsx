export type Page = 'calendar' | 'statistics' | 'settings';

interface BottomNavigationProps {
  page: Page;
  disabled?: boolean;
  onChange: (page: Page) => void;
}

const items = [
  { id: 'calendar', label: 'Календарь' },
  { id: 'statistics', label: 'Статистика' },
  { id: 'settings', label: 'Настройки' },
] as const;

function NavigationIcon({ page }: { page: Page }) {
  return (
    <svg
      width="23"
      height="23"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {page === 'calendar' && (
        <>
          <rect x="3" y="5" width="18" height="16" rx="3" />
          <path d="M16 3v4M8 3v4M3 10h18" />
          <path d="M8 14h2M14 14h2M8 17h2" />
        </>
      )}

      {page === 'statistics' && (
        <>
          <path d="M3 3v18h18" />
          <path d="M7 16v-4M12 16V7M17 16v-7" />
        </>
      )}

      {page === 'settings' && (
        <>
          <path d="M4 6h16M4 12h16M4 18h16" />
          <circle cx="8" cy="6" r="2" fill="#121c2c" />
          <circle cx="15" cy="12" r="2" fill="#121c2c" />
          <circle cx="10" cy="18" r="2" fill="#121c2c" />
        </>
      )}
    </svg>
  );
}

export function BottomNavigation({
  page,
  disabled = false,
  onChange,
}: BottomNavigationProps) {
  return (
    <nav
      className="bottom-navigation"
      aria-label="Основная навигация"
    >
      {items.map((item) => (
        <button
          key={item.id}
          type="button"
          disabled={disabled}
          aria-current={page === item.id ? 'page' : undefined}
          className={
            page === item.id
              ? 'navigation-item active'
              : 'navigation-item'
          }
          onClick={() => onChange(item.id)}
        >
          <NavigationIcon page={item.id} />
          <span>{item.label}</span>
        </button>
      ))}
    </nav>
  );
}