import { Icon } from '../../overview/Icon';

const items = [
  ['home', 'Главная', 'home'],
  ['calendar', 'Календарь', 'calendar'],
  ['statistics', 'Статистика', 'stats'],
  ['settings', 'Настройки', 'settings'],
] as const;
export type Page = typeof items[number][0];

interface Props {
  page: Page;
  disabled: boolean;
  waiting: boolean;
  onChange: (page: Page) => void;
  onAdd: () => void;
}

export function BottomNavigation({page, disabled, waiting, onChange, onAdd}: Props) {
  function tab([id, label, icon]: typeof items[number]) {
    return <button key={id} disabled={disabled} aria-current={page === id ? 'page' : undefined}
      onClick={() => onChange(id)}><Icon name={icon} />{label}</button>;
  }
  return <nav className="ws-nav" aria-label="Разделы">
    {items.slice(0, 2).map(tab)}
    <button className="ws-mobile-add" disabled={waiting} aria-label="Добавить смену" onClick={onAdd}>
      <Icon name="plus" size={26} />
    </button>
    {items.slice(2).map(tab)}
  </nav>;
}
